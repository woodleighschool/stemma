// Package woodstar publishes prepared installers through the administrative API.
package woodstar

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"sync"

	"github.com/woodleighschool/stemma/internal/woodstar/api"
	"github.com/woodleighschool/stemma/plugin"
)

// Destination shares the remote reference snapshot across publications in one run.
type Destination struct {
	mu   sync.Mutex
	pins map[api.Config]map[int64]bool
}

// Register exposes the transport through Stemma's shared operation registry.
func Register(registry *plugin.Registry) error {
	return plugin.Register(registry, plugin.Operation{
		Name: "woodstar", Kind: "reconcile", SideEffects: "remote", Methods: []string{"validate", "plan", "apply"},
		RequiresInspection: true,
		Content:            &plugin.ContentContract{Formats: []string{"pkg", "dmg"}, SourceFree: true},
		MetadataSchema:     raw(metadataSchema()),
	}, new(Destination).Handle)
}

// Handle plans without writes or applies the fields supplied by a destination.
func (d *Destination) Handle(ctx context.Context, request plugin.ReconcileRequest[api.Config]) (plugin.ReconcileResponse, error) {
	if request.Method != "validate" && request.Method != "plan" && request.Method != "apply" {
		return plugin.ReconcileResponse{}, fmt.Errorf("unsupported method %q", request.Method)
	}
	cfg, metadata, err := readRequest(request)
	if err != nil {
		return plugin.ReconcileResponse{}, err
	}
	response := plugin.ReconcileResponse{Origins: metadata.origins, Metadata: metadata.effective}
	if request.Method == "validate" {
		return response, nil
	}
	remote := api.New(cfg)
	defer func() { _ = remote.Close() }()
	done := plugin.Stage(ctx, "Observing destination", plugin.Detail(metadata.name+" "+metadata.version))
	observed, err := remote.Observe(ctx, metadata.name, metadata.version)
	done(err)
	if err != nil {
		return response, err
	}
	if err := resolveReferences(ctx, remote, &metadata); err != nil {
		return response, err
	}
	if err := resolveTargets(ctx, remote, &metadata, observed.Software); err != nil {
		return response, err
	}
	planned, err := plan(metadata, observed)
	if err != nil {
		return response, err
	}
	intended := describe(metadata, observed, planned)
	switch {
	case request.Method == "plan":
		intended.report(&response)
	case planned.pending():
		if planned.icon && metadata.icon.Path == "" {
			return response, errors.New("missing leased icon")
		}
		if planned.content && request.Artifact.Path == "" {
			response.Content = &plugin.ContentRequest{Artifact: true}
			return response, nil
		}
		written, err := apply(ctx, remote, metadata, planned, intended, &observed)
		written.report(&response)
		if err != nil {
			return response, err
		}
	default:
		intended.report(&response)
	}
	response.Removed, err = d.prune(ctx, remote, request, metadata, observed, planned)
	return response, err
}

// apply makes the intended publication. It writes the package, then the
// software, then the icon, and returns the part of the publication written
// before any failure.
func apply(ctx context.Context, remote *api.Client, metadata metadata, planned desired, intended publication, observed *api.Observation) (written publication, runErr error) {
	written = publication{version: intended.previous, previous: intended.previous}
	if observed.Software == nil {
		// Targets can select a package that does not exist until the next write,
		// so the title starts with only its name.
		created, err := remote.CreateSoftware(ctx, metadata.name)
		if err != nil {
			return written, err
		}
		observed.Software = created
		written.software = []plugin.FieldChange{titleChange(created.Name)}
	}
	var uploaded int64
	if planned.content {
		id, err := remote.Upload(ctx, metadata.installer)
		if err != nil {
			return written, err
		}
		uploaded = id
	}
	if planned.savePackage || planned.content {
		if err := savePackage(ctx, remote, metadata, uploaded, observed); err != nil {
			// The repository refuses to delete an installer a package references.
			if uploaded != 0 {
				remote.ReleaseUpload(ctx, uploaded)
			}
			return written, err
		}
	}
	written.version, written.installer, written.pkg = intended.version, intended.installer, intended.pkg
	if planned.saveSoftware {
		if err := saveSoftware(ctx, remote, metadata, observed); err != nil {
			return written, err
		}
	}
	written.software = intended.software
	if planned.icon {
		if err := publishIcon(ctx, remote, metadata.icon, observed.Software.ID); err != nil {
			return written, err
		}
	}
	written.icon = intended.icon
	done := plugin.Stage(ctx, "Verifying publication", plugin.Detail(metadata.name+" "+metadata.version))
	defer func() { done(runErr) }()
	readback, err := remote.Observe(ctx, metadata.name, metadata.version)
	if err != nil {
		return written, err
	}
	*observed = readback
	remaining, err := plan(metadata, readback)
	if err != nil {
		return written, err
	}
	if remaining.pending() {
		return written, errors.New("destination changed during publication; re-plan before retrying")
	}
	return written, nil
}

// savePackage creates the package with its whole desired state, or patches the
// fields the declaration supplies onto the package the repository holds.
func savePackage(ctx context.Context, remote *api.Client, metadata metadata, objectID int64, observed *api.Observation) (runErr error) {
	done := plugin.Stage(ctx, "Saving package", plugin.Detail(metadata.version))
	defer func() { done(runErr) }()
	var saved *api.Package
	var writeErr error
	mutation := maps.Clone(metadata.pkg)
	if objectID != 0 {
		mutation["installer_object_id"] = raw(objectID)
	}
	if observed.Package == nil {
		// POST omits optional values. On PATCH null clears the previous value.
		for key, value := range mutation {
			if string(value) == "null" {
				delete(mutation, key)
			}
		}
		mutation["software_id"] = raw(observed.Software.ID)
		saved, writeErr = remote.CreatePackage(ctx, mutation)
	} else {
		saved, writeErr = remote.UpdatePackage(ctx, observed.Package.ID, mutation)
	}
	if writeErr != nil {
		if err := recoverWrite(ctx, remote, metadata, "package", observed, writeErr); err != nil {
			return err
		}
		saved = observed.Package
	}
	artifact := metadata.installer
	if saved.ID <= 0 || textValue(metadata.pkg["installer_type"]) == "nopkg" && saved.InstallerFile != nil || saved.Software.ID != observed.Software.ID || saved.Version != metadata.version || (artifact.SHA256 != "" && (saved.InstallerFile == nil || saved.InstallerFile.SHA256 != artifact.SHA256)) {
		return errors.New("saved package does not match the intended identity and installer")
	}
	observed.Package = saved
	return nil
}

func saveSoftware(ctx context.Context, remote *api.Client, metadata metadata, observed *api.Observation) (runErr error) {
	done := plugin.Stage(ctx, "Saving software", plugin.Detail(metadata.name))
	defer func() { done(runErr) }()
	saved, err := remote.UpdateSoftware(ctx, observed.Software.ID, metadata.software)
	if err != nil {
		return recoverWrite(ctx, remote, metadata, "software", observed, err)
	}
	observed.Software = saved
	return nil
}

func publishIcon(ctx context.Context, remote *api.Client, icon plugin.Artifact, softwareID int64) (runErr error) {
	done := plugin.Stage(ctx, "Publishing icon", plugin.Detail(icon.Filename))
	defer func() { done(runErr) }()
	var content bytes.Buffer
	if err := verifyArtifact(ctx, icon, &content); err != nil {
		return fmt.Errorf("icon: %w", err)
	}
	return remote.SetIcon(ctx, softwareID, icon.Filename, content.Bytes())
}

// recoverWrite accepts a write whose reply was lost once the repository holds
// its result, which the publication's native identity finds again.
func recoverWrite(ctx context.Context, remote *api.Client, metadata metadata, resource string, observed *api.Observation, writeErr error) error {
	recovered, err := remote.Observe(ctx, metadata.name, metadata.version)
	if err != nil || recovered.Software == nil {
		return writeErr
	}
	remaining, err := plan(metadata, recovered)
	if err != nil || resource == "software" && remaining.saveSoftware || resource == "package" && (remaining.savePackage || remaining.content) {
		return writeErr
	}
	*observed = recovered
	return nil
}
