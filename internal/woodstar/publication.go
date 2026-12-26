package woodstar

import (
	"bytes"
	"cmp"
	"encoding/json"
	"maps"
	"slices"
	"strings"

	"github.com/woodleighschool/stemma/internal/woodstar/api"
	"github.com/woodleighschool/stemma/plugin"
)

// publication is the version clients get from a run, the one they got
// before, and the bytes and fields that change between them.
type publication struct {
	version, previous string
	installer, icon   *plugin.Upload
	software, pkg     []plugin.FieldChange
}

// describe compares the declaration with what its publication replaces: the
// software in place, and the package holding its version, else the
// software's newest other package.
func describe(metadata metadata, observed api.Observation, planned desired) publication {
	result := publication{version: metadata.version, icon: iconUpload(metadata.icon, observed)}
	replaced := observed.Package
	if replaced == nil && observed.Software != nil {
		if others := family(observed.Software.Packages, metadata.version); len(others) > 0 {
			replaced = &others[0]
		}
	}
	if replaced != nil {
		result.previous = replaced.Version
	}
	if planned.content {
		result.installer = &plugin.Upload{Name: plugin.UploadInstaller, Filename: metadata.installer.Filename, After: metadata.installer.SHA256}
		if observed.Package != nil && observed.Package.InstallerFile != nil {
			result.installer.Before = observed.Package.InstallerFile.SHA256
		}
	}
	result.software = softwareFields(metadata, observed, planned.targets)
	result.pkg = packageFields(metadata, replaced, planned.pkg)
	return result
}

// report fills a response with the publication.
func (p publication) report(response *plugin.ReconcileResponse) {
	response.Version, response.Previous = p.version, p.previous
	for _, upload := range []*plugin.Upload{p.installer, p.icon} {
		if upload != nil {
			response.Uploads = append(response.Uploads, *upload)
		}
	}
	response.Fields = slices.Concat(p.software, p.pkg)
	slices.SortFunc(response.Fields, func(a, b plugin.FieldChange) int { return strings.Compare(a.Field, b.Field) })
}

func titleChange(name string) plugin.FieldChange {
	return plugin.FieldChange{Field: "pkginfo.name", After: raw(name)}
}

// softwareFields compares the software's managed fields, and each target list
// the declaration replaces, with what the software holds.
func softwareFields(metadata metadata, observed api.Observation, next api.Targets) []plugin.FieldChange {
	var changes []plugin.FieldChange
	before := titleFields(observed.Software)
	current := heldTargets(observed.Software)
	if observed.Software == nil {
		changes = append(changes, titleChange(metadata.name))
	}
	after := titlePatch(metadata)
	for _, key := range changedFields(metadata.software, before, after) {
		changes = append(changes, pkginfoChange(key, before, after))
	}
	declared := metadata.controls.targets
	if declared == nil {
		return changes
	}
	versions := map[int64]string{}
	if observed.Software != nil {
		for _, item := range observed.Software.Packages {
			versions[item.ID] = item.Version
		}
	}
	heldIncludes, heldExcludes := declaredTargets(current, metadata.labelNames, versions)
	includes, excludes := declaredTargets(next, metadata.labelNames, versions)
	for _, list := range []struct {
		field                      string
		managed                    bool
		current, next, held, named any
	}{
		{"targets.include", declared.Include != nil, current.Include, next.Include, heldIncludes, includes},
		{"targets.exclude", declared.Exclude != nil, current.Exclude, next.Exclude, heldExcludes, excludes},
	} {
		if !list.managed || before != nil && bytes.Equal(raw(list.current), raw(list.next)) {
			continue
		}
		change := plugin.FieldChange{Field: list.field, After: raw(list.named)}
		if before != nil {
			change.Before = raw(list.held)
		}
		changes = append(changes, change)
	}
	return changes
}

// packageFields compares the package's managed fields with the package the
// publication replaces, in native pkginfo terms.
func packageFields(metadata metadata, replaced *api.Package, next api.Fields) []plugin.FieldChange {
	names := maps.Clone(metadata.referenceNames)
	if names == nil {
		names = map[api.Reference]string{}
	}
	before := packagePatch(replaced)
	if replaced != nil {
		for _, reference := range slices.Concat(replaced.Requires, replaced.UpdateFor) {
			names[api.Reference{SoftwareID: reference.SoftwareID, PackageID: reference.PackageID}] = versionedName(reference.SoftwareName, reference.PackageVersion)
		}
	}
	after := next
	keys := changedFields(metadata.pkg, before, after)
	if len(keys) == 0 {
		return nil
	}
	var nativeBefore map[string]json.RawMessage
	if before != nil {
		nativeBefore = nativeFields(before, names)
	}
	nativeAfter := nativeFields(after, names)
	var changes []plugin.FieldChange
	for _, key := range keys {
		field := cmp.Or(nativeNames[key], key)
		if slices.ContainsFunc(changes, func(change plugin.FieldChange) bool { return change.Field == "pkginfo."+field }) {
			continue
		}
		change := pkginfoChange(field, nativeBefore, nativeAfter)
		changes = append(changes, change)
	}
	return changes
}

// pkginfoChange reports a pkginfo field's values. Without a replaced object
// there is no value before.
func pkginfoChange(key string, before, after map[string]json.RawMessage) plugin.FieldChange {
	change := plugin.FieldChange{Field: "pkginfo." + key, After: after[key]}
	if before != nil {
		change.Before = before[key]
	}
	return change
}

// iconUpload reports a declared icon whose bytes the software does not
// publish, naming the icon it replaces.
func iconUpload(icon plugin.Artifact, observed api.Observation) *plugin.Upload {
	if icon.SHA256 == "" {
		return nil
	}
	var current *api.File
	if observed.Software != nil && observed.Software.IconObjectID != nil {
		current = observed.Software.IconFile
	}
	if current != nil && current.SHA256 == icon.SHA256 && current.SizeBytes == icon.Size {
		return nil
	}
	upload := plugin.Upload{Name: plugin.UploadIcon, Filename: icon.Filename, After: icon.SHA256}
	if current != nil {
		upload.Before = current.SHA256
	}
	return &upload
}
