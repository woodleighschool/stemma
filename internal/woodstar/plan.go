package woodstar

import (
	"bytes"
	"encoding/json"
	"errors"
	"maps"
	"strings"
	"time"

	"github.com/woodleighschool/stemma/internal/woodstar/api"
)

// desired includes unmanaged fields that can affect validation or retention.
// Writes use only the sparse patches on metadata.
type desired struct {
	targets      api.Targets
	pkg          api.Fields
	saveSoftware bool
	savePackage  bool
	icon         bool
	content      bool
}

func (d desired) pending() bool { return d.saveSoftware || d.savePackage || d.icon || d.content }

func plan(m metadata, observed api.Observation) (desired, error) {
	var result desired
	before := titleFields(observed.Software)
	result.targets = heldTargets(observed.Software)
	if patch, ok := m.software["targets"]; ok {
		var targets api.Targets
		if err := json.Unmarshal(patch, &targets); err != nil {
			return result, err
		}
		if targets.Include != nil {
			result.targets.Include = targets.Include
		}
		if targets.Exclude != nil {
			result.targets.Exclude = targets.Exclude
		}
		if err := validateTargets(result.targets); err != nil {
			return result, err
		}
	}
	result.saveSoftware = !bytes.Equal(raw(result.targets), raw(heldTargets(observed.Software))) || len(changedFields(m.software, before, titlePatch(m))) > 0
	current := packagePatch(observed.Package)
	result.pkg = api.Fields{}
	maps.Copy(result.pkg, current)
	// PATCH merges nested objects but replaces whole lists. A partial alert
	// update must retain the title and labels already on the server.
	for key, value := range m.pkg {
		held := current[key]
		if len(value) > 0 && value[0] == '{' && len(held) > 0 && held[0] == '{' {
			fields, err := object(held)
			if err != nil {
				return result, err
			}
			if err := json.Unmarshal(value, &fields); err != nil {
				return result, err
			}
			value = raw(fields)
		}
		result.pkg[key] = value
	}
	if err := validatePackage(result.pkg); err != nil {
		return result, err
	}
	result.savePackage = observed.Package == nil || len(changedFields(m.pkg, current, result.pkg)) > 0
	result.icon = iconUpload(m.icon, observed) != nil
	if textValue(result.pkg["installer_type"]) == "nopkg" {
		// Changing a file-backed version to nopkg detaches the installer in
		// the same patch. The package ID and any references to it survive.
		result.savePackage = result.savePackage || observed.Package != nil && observed.Package.InstallerFile != nil
		return result, nil
	}
	if err := validateArtifact(m.installer); err != nil {
		return result, err
	}
	var file *api.File
	if observed.Package != nil {
		file = observed.Package.InstallerFile
	}
	result.content = file == nil || file.SHA256 != m.installer.SHA256 || file.SizeBytes != m.installer.Size
	return result, nil
}

func heldTargets(title *api.SoftwareDetail) api.Targets {
	var targets api.Targets
	if title != nil {
		targets = title.Targets
	}
	if targets.Include == nil {
		targets.Include = []api.Include{}
	}
	if targets.Exclude == nil {
		targets.Exclude = []api.LabelRef{}
	}
	return targets
}

func validateTargets(targets api.Targets) error {
	labels := map[int64]bool{}
	for _, include := range targets.Include {
		if labels[include.LabelID] {
			return errors.New("duplicate target label")
		}
		labels[include.LabelID] = true
	}
	for _, exclude := range targets.Exclude {
		if labels[exclude.LabelID] {
			return errors.New("duplicate or overlapping target label")
		}
		labels[exclude.LabelID] = true
	}
	return nil
}

func hasEntries(value json.RawMessage) bool {
	var entries []json.RawMessage
	return json.Unmarshal(value, &entries) == nil && len(entries) > 0
}

func validatePackage(pkg api.Fields) error {
	copyItems := hasEntries(pkg["items_to_copy"])
	if textValue(pkg["installer_type"]) == "copy_from_dmg" && !copyItems {
		return errors.New("copy_from_dmg requires items_to_copy entries")
	}
	if string(pkg["uninstallable"]) != "true" {
		return nil
	}
	switch textValue(pkg["uninstall_method"]) {
	case "removepackages":
		if !hasEntries(pkg["receipts"]) {
			return errors.New("removepackages requires receipts")
		}
	case "remove_copied_items":
		if !copyItems {
			return errors.New("remove_copied_items requires items_to_copy entries")
		}
	case "uninstall_script":
		if strings.TrimSpace(textValue(pkg["uninstall_script"])) == "" {
			return errors.New("uninstall_script requires uninstall_script")
		}
	default:
		return errors.New("uninstallable requires uninstall_method")
	}
	return nil
}

func titleFields(title *api.SoftwareDetail) api.Fields {
	if title == nil {
		return nil
	}
	return titlePatch(metadata{name: title.Name, software: api.Fields{"display_name": raw(title.DisplayName), "description": raw(title.Description), "developer": raw(title.Developer), "category": raw(title.Category)}})
}

func titlePatch(m metadata) api.Fields {
	fields := api.Fields{}
	for key, data := range m.software {
		if key == "targets" {
			continue
		}
		value := strings.TrimSpace(textValue(data))
		if key == "display_name" && value == m.name {
			value = ""
		}
		fields[key] = raw(value)
	}
	return fields
}

func packagePatch(pkg *api.Package) api.Fields {
	if pkg == nil {
		return nil
	}
	fields := maps.Clone(pkg.Fields)
	if fields == nil {
		fields = api.Fields{}
	}
	for field, refs := range map[string][]api.Relationship{"requires": pkg.Requires, "update_for": pkg.UpdateFor} {
		values := make([]api.Reference, len(refs))
		for i, ref := range refs {
			values[i] = ref.Reference
		}
		fields[field] = raw(values)
	}
	return fields
}

// Woodstar returns zero values for cleared scalars, and may omit empty lists.
// Normalize key order and string escaping without rounding identifiers.
func canonical(key string, value json.RawMessage) json.RawMessage {
	if len(value) == 0 || string(value) == "null" {
		switch key {
		case "installs", "items_to_copy", "receipts", "requires", "update_for", "supported_architectures", "blocking_applications", "blocking_applications_with_launch_args", "installer_environment", "installer_choices_xml":
			return raw([]string{})
		case "unattended_install", "unattended_uninstall", "uninstallable", "on_demand", "blocking_applications_none", "blocking_applications_manual_quit_only", "precache", "autoremove", "apple_item":
			return raw(false)
		case "installed_size":
			return raw(0)
		case "installer_type":
			return raw("pkg")
		case "download_on_low_data":
			return raw("auto")
		case "preinstall_alert", "preuninstall_alert":
			return raw(map[string]bool{"enabled": false})
		case "custom_action_labels":
			return raw(map[string]string{})
		case "force_install_after_date":
			return raw(nil)
		default:
			return raw("")
		}
	}
	switch key {
	case "installer_type", "uninstall_method", "restart_action", "restart_action_for_uninstall", "download_on_low_data", "minimum_munki_version", "minimum_os_version", "maximum_os_version", "package_path":
		return raw(strings.TrimSpace(textValue(value)))
	case "blocking_applications", "supported_architectures":
		var entries []string
		if json.Unmarshal(value, &entries) == nil {
			for i, name := range entries {
				entries[i] = strings.TrimSpace(name)
			}
			return raw(entries)
		}
	case "preinstall_alert", "preuninstall_alert", "custom_action_labels":
		if fields, err := object(value); err == nil {
			maps.DeleteFunc(fields, func(_ string, data json.RawMessage) bool { return string(data) == `""` })
			return raw(fields)
		}
	case "receipts", "installs", "items_to_copy", "installer_choices_xml":
		return canonicalItems(value)
	case "force_install_after_date":
		var date time.Time
		if json.Unmarshal(value, &date) == nil {
			return raw(date.UTC().Truncate(time.Microsecond))
		}
	}
	if value[0] == '[' || value[0] == '{' || value[0] == '"' {
		var normalized any
		decoder := json.NewDecoder(bytes.NewReader(value))
		decoder.UseNumber()
		if decoder.Decode(&normalized) == nil {
			return raw(normalized)
		}
	}
	return value
}

func changedFields(managed, before, after api.Fields) []string {
	var changed []string
	for key, declared := range managed {
		switch {
		case key == "version" || key == "installer_object_id" || key == "targets":
		case before == nil && string(declared) == "null":
		case before == nil || !bytes.Equal(canonical(key, before[key]), canonical(key, after[key])):
			changed = append(changed, key)
		}
	}
	return changed
}

// The package API omits zero-valued optional members of list items. Compare
// what the server persists without dropping explicit clears from the PATCH.
func canonicalItems(value json.RawMessage) json.RawMessage {
	var items []api.Fields
	if json.Unmarshal(value, &items) != nil {
		return value
	}
	for _, item := range items {
		for field, entry := range item {
			switch field {
			case "package_id", "type", "path", "source_item", "destination_path", "choice_identifier":
				item[field] = raw(strings.TrimSpace(textValue(entry)))
			case "attribute_setting":
				// Required even when zero.
			default:
				switch string(entry) {
				case `""`, "0", "false":
					delete(item, field)
				}
			}
		}
	}
	return raw(items)
}
