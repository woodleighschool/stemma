package woodstar

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"

	"github.com/woodleighschool/stemma/internal/woodstar/api"
	"github.com/woodleighschool/stemma/plugin"
)

// Index only once a removal is possible. A released pin can wait until the
// next run. The server refuses deletes if a new pin arrived after discovery.
func (d *Destination) externalPins(ctx context.Context, remote *api.Client, cfg api.Config) (map[int64]bool, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if pins, ok := d.pins[cfg]; ok {
		return pins, nil
	}
	pins, err := remote.ExternalPins(ctx)
	if err != nil {
		return nil, err
	}
	if d.pins == nil {
		d.pins = make(map[api.Config]map[int64]bool)
	}
	d.pins[cfg] = pins
	return pins, nil
}

// prune applies retention to the software's whole family as the repository
// holds it. It keeps the current package and the newest others, and leaves any
// package a target, requirement or update pins.
func (d *Destination) prune(ctx context.Context, remote *api.Client, request plugin.ReconcileRequest[api.Config], metadata metadata, observed api.Observation, planned desired) ([]string, error) {
	retention := metadata.controls.Retention
	if retention == nil || observed.Software == nil {
		return nil, nil
	}
	others := family(observed.Software.Packages, metadata.version)
	candidates := others[min(retention.Keep-1, len(others)):]
	if len(candidates) == 0 {
		return nil, nil
	}
	// A plan must account for both the pins the publication creates and the
	// pins it releases. Apply has already read back the published package.
	apply := request.Method == "apply"
	if apply {
		planned.targets = observed.Software.Targets
		planned.pkg = packagePatch(observed.Package)
	}
	pending, known := metadata.pendingPins()
	if !known {
		return nil, nil
	}
	local := localPins(planned, others)
	candidates = slices.DeleteFunc(candidates, func(item api.Package) bool { return local[item.ID] || pending[item.Version] })
	if len(candidates) == 0 {
		return nil, nil
	}
	protected, err := d.externalPins(ctx, remote, request.Config)
	if err != nil {
		return nil, err
	}
	var removed []string
	for _, old := range candidates {
		if protected[old.ID] {
			continue
		}
		if apply {
			err := remote.DeletePackage(ctx, old.ID)
			// A new reference can arrive after discovery.
			var status api.StatusError
			if errors.As(err, &status) && status.Status == http.StatusConflict {
				continue
			}
			if err != nil {
				return removed, err
			}
		}
		removed = append(removed, old.Version)
	}
	return removed, nil
}

func localPins(planned desired, others []api.Package) map[int64]bool {
	pins := map[int64]bool{}
	for _, include := range planned.targets.Include {
		if include.Package.Strategy == "specific" && include.Package.PackageID != nil {
			pins[*include.Package.PackageID] = true
		}
	}
	for _, field := range []string{"requires", "update_for"} {
		var refs []api.Reference
		if len(planned.pkg[field]) != 0 {
			_ = json.Unmarshal(planned.pkg[field], &refs)
		}
		for _, ref := range refs {
			pins[ref.PackageID] = true
		}
	}
	for _, item := range others {
		for _, refs := range [][]api.Relationship{item.Requires, item.UpdateFor} {
			for _, ref := range refs {
				pins[ref.PackageID] = true
			}
		}
	}
	return pins
}

// family lists the software's packages other than the version, newest first
// by creation.
func family(items []api.Package, version string) []api.Package {
	var others []api.Package
	for _, item := range items {
		if item.Version != version {
			others = append(others, item)
		}
	}
	slices.SortFunc(others, func(a, b api.Package) int {
		return cmp.Or(b.CreatedAt.Compare(a.CreatedAt), cmp.Compare(b.ID, a.ID))
	})
	return others
}
