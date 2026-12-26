package woodstar

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/invopop/jsonschema"
	"github.com/woodleighschool/stemma/internal/munki"
	"github.com/woodleighschool/stemma/internal/woodstar/api"
)

type alert struct {
	Title       string `json:"alert_title,omitempty"`
	Detail      string `json:"alert_detail,omitempty"`
	OKLabel     string `json:"ok_label,omitempty"`
	CancelLabel string `json:"cancel_label,omitempty"`
}

type choice struct {
	Identifier string `json:"choiceIdentifier" jsonschema:"required,minLength=1"`
	Attribute  string `json:"choiceAttribute,omitempty"`
	Setting    int32  `json:"attributeSetting"`
}

func pkginfoSchema() *jsonschema.Schema {
	schema := munki.MetadataSchema()
	for _, key := range []string{"minimum_os_version", "icon_name", "icon_hash", "catalogs"} {
		schema.Properties.Delete(key)
	}
	munki.ConfigureRelationships(schema)
	r := jsonschema.Reflector{DoNotReference: true, RequiredFromJSONSchemaTags: true}
	schema.Properties.Set("apple_item", &jsonschema.Schema{Type: "boolean"})
	schema.Properties.Set("force_install_after_date", &jsonschema.Schema{AnyOf: []*jsonschema.Schema{{Type: "string", Format: "date-time"}, {Type: "null"}}})
	schema.Properties.Set("installer_item_hash", &jsonschema.Schema{Type: "string", Pattern: "^[0-9a-f]{64}$"})
	schema.Properties.Set("installer_environment", &jsonschema.Schema{Type: "object", AdditionalProperties: &jsonschema.Schema{Type: "string"}})
	item := r.Reflect(choice{})
	item.ID = ""
	schema.Properties.Set("installer_choices_xml", &jsonschema.Schema{Type: "array", Items: item})
	message := r.Reflect(alert{})
	message.ID = ""
	for _, key := range []string{"preinstall_alert", "preuninstall_alert"} {
		schema.Properties.Set(key, &jsonschema.Schema{AnyOf: []*jsonschema.Schema{message, {Type: "null"}}})
	}
	for key, field := range schema.Properties.FromOldest() {
		if field.Type == "string" && !slices.Contains([]string{"name", "version", "installer_type", "download_on_low_data", "installer_item_hash"}, key) {
			schema.Properties.Set(key, &jsonschema.Schema{Description: field.Description, AnyOf: []*jsonschema.Schema{field, {Type: "null"}}})
		}
	}
	return schema
}

func textValue(value json.RawMessage) string {
	var text string
	_ = json.Unmarshal(value, &text)
	return text
}

// importFields splits the declaration into sparse title and package patches.
// An omitted list is unmanaged. Empty lists explicitly replace what is there.
func (m *metadata) importFields(values map[string]any) error {
	fields, err := object(raw(values))
	if err != nil {
		return err
	}
	m.name, err = nativeName(textValue(fields["name"]))
	if err != nil {
		return err
	}
	delete(fields, "name")
	if digest, ok := fields["installer_item_hash"]; ok {
		hash := textValue(digest)
		decoded, err := hex.DecodeString(hash)
		if err != nil || len(decoded) != 32 || hash != strings.ToLower(hash) {
			return errors.New("installer_item_hash must be a lowercase SHA-256 digest")
		}
		if m.installer.SHA256 != "" && hash != m.installer.SHA256 {
			return errors.New("pkginfo installer_item_hash does not match installer")
		}
		delete(fields, "installer_item_hash")
	}
	m.version = strings.TrimSpace(textValue(fields["version"]))
	if m.version != "" {
		fields["version"] = raw(m.version)
	}
	if _, present := fields["installer_type"]; !present {
		fields["installer_type"] = raw("pkg")
	}
	if err := validateNative(fields); err != nil {
		return fmt.Errorf("pkginfo: %w", err)
	}
	if textValue(fields["installer_type"]) == "nopkg" {
		fields["installer_object_id"] = raw(nil)
	}
	m.software = api.Fields{}
	for _, key := range []string{"category", "description", "developer", "display_name"} {
		if value, present := fields[key]; present {
			m.software[key] = value
			delete(fields, key)
		}
	}
	m.references = map[string][]string{}
	for _, field := range []string{"requires", "update_for"} {
		if value, ok := fields[field]; ok {
			var links []string
			if err := json.Unmarshal(value, &links); err != nil || links == nil {
				return fmt.Errorf("%s must be a list of references", field)
			}
			for i, link := range links {
				name, version, exact := strings.Cut(link, "--")
				name, err = nativeName(name)
				if err != nil {
					return fmt.Errorf("%s reference: %w", field, err)
				}
				version = strings.TrimSpace(version)
				if exact && version == "" {
					return fmt.Errorf("%s reference has a blank version", field)
				}
				links[i] = versionedName(name, version)
			}
			m.references[field] = links
			delete(fields, field)
		}
	}
	if string(fields["RestartAction"]) == `"None"` {
		fields["RestartAction"] = raw(nil)
	}
	rename(fields, nativeNames, true)
	for key, renames := range nativeItemNames {
		if value, ok := fields[key]; ok {
			fields[key] = renameItems(value, renames, true)
		}
	}
	if value := fields["force_install_after_date"]; len(value) > 0 && string(value) != "null" {
		var date time.Time
		if err := json.Unmarshal(value, &date); err != nil {
			return fmt.Errorf("force_install_after_date: %w", err)
		}
		fields["force_install_after_date"] = raw(date.UTC().Truncate(time.Microsecond))
	}
	if err := importObjects(fields); err != nil {
		return err
	}
	m.pkg = fields
	return nil
}

func importObjects(fields api.Fields) error {
	for _, key := range []string{"preinstall_alert", "preuninstall_alert"} {
		if data, ok := fields[key]; ok {
			if string(data) == "null" {
				fields[key] = raw(map[string]bool{"enabled": false})
				continue
			}
			message, err := object(data)
			if err != nil {
				return fmt.Errorf("%s: %w", key, err)
			}
			rename(message, alertNames, true)
			message["enabled"] = raw(true)
			fields[key] = raw(message)
		}
	}
	for _, pair := range []struct{ field, key, value string }{
		{"installer_environment", "name", "value"},
		{"blocking_applications_with_launch_args", "application", "arguments"},
	} {
		data, ok := fields[pair.field]
		if !ok {
			continue
		}
		entries, err := object(data)
		if err != nil {
			return fmt.Errorf("%s: %w", pair.field, err)
		}
		list := make([]api.Fields, 0, len(entries))
		seen := map[string]bool{}
		for _, name := range slices.Sorted(maps.Keys(entries)) {
			trimmed := strings.TrimSpace(name)
			if trimmed == "" || seen[trimmed] {
				return fmt.Errorf("%s needs distinct nonblank names", pair.field)
			}
			seen[trimmed] = true
			list = append(list, api.Fields{pair.key: raw(trimmed), pair.value: entries[name]})
		}
		fields[pair.field] = raw(list)
	}
	hasArguments := hasEntries(fields["blocking_applications_with_launch_args"])
	if blockers, ok := fields["blocking_applications"]; ok || hasArguments {
		fields["blocking_applications_none"] = raw(string(blockers) == "[]" && !hasArguments)
	}
	return nil
}

// nativeNames maps editable package fields to the native pkginfo fields
// holding them, and nativeItemNames does the same for list members.
var (
	nativeNames = map[string]string{
		"restart_action": "RestartAction", "restart_action_for_uninstall": "RestartActionForUninstall", "on_demand": "OnDemand",
		"blocking_applications_none": "blocking_applications",
	}
	nativeItemNames = map[string]map[string]string{
		"receipts":              {"package_id": "packageid"},
		"installs":              {"bundle_identifier": "CFBundleIdentifier", "bundle_name": "CFBundleName", "bundle_short_version": "CFBundleShortVersionString", "bundle_version": "CFBundleVersion", "minimum_os_version": "minosversion"},
		"installer_choices_xml": {"choice_identifier": "choiceIdentifier", "choice_attribute": "choiceAttribute", "attribute_setting": "attributeSetting"},
	}
)

var alertNames = map[string]string{"title": "alert_title", "detail": "alert_detail"}

// The same alias table translates writes to Woodstar and reads back to pkginfo.
func rename(fields api.Fields, aliases map[string]string, toAPI bool) {
	for from, to := range aliases {
		if from == "blocking_applications_none" {
			continue
		}
		if toAPI {
			from, to = to, from
		}
		if value, ok := fields[from]; ok {
			fields[to] = value
			delete(fields, from)
		}
	}
}

func renameItems(value json.RawMessage, aliases map[string]string, toAPI bool) json.RawMessage {
	var items []api.Fields
	if err := json.Unmarshal(value, &items); err != nil {
		return value
	}
	for _, item := range items {
		rename(item, aliases, toAPI)
	}
	return raw(items)
}

// nativeFields describes the administrative state in the author's vocabulary.
func nativeFields(fields api.Fields, names map[api.Reference]string) api.Fields {
	values := api.Fields{}
	for key, value := range fields {
		value = canonical(key, value)
		switch key {
		case "installer_object_id", "blocking_applications_none":
			continue
		case "blocking_applications":
			if string(fields["blocking_applications_none"]) != "true" && string(value) == "[]" {
				value = raw(nil)
			}
		case "blocking_applications_with_launch_args", "installer_environment":
			name, contents := "name", "value"
			if key == "blocking_applications_with_launch_args" {
				name, contents = "application", "arguments"
			}
			var entries []api.Fields
			_ = json.Unmarshal(value, &entries)
			m := api.Fields{}
			for _, entry := range entries {
				m[textValue(entry[name])] = entry[contents]
			}
			value = raw(m)
		case "preinstall_alert", "preuninstall_alert":
			entry, _ := object(value)
			value = raw(nil)
			if string(entry["enabled"]) == "true" {
				delete(entry, "enabled")
				rename(entry, alertNames, false)
				value = raw(entry)
			}
		case "requires", "update_for":
			var refs []api.Reference
			_ = json.Unmarshal(value, &refs)
			list := make([]string, len(refs))
			for i, ref := range refs {
				list[i] = names[ref]
				if list[i] == "" {
					list[i] = string(raw(ref))
				}
			}
			value = raw(list)
		}
		if renames := nativeItemNames[key]; renames != nil {
			value = renameItems(value, renames, false)
		}
		values[key] = value
	}
	rename(values, nativeNames, false)
	return values
}

// Check the common pkginfo contract before creating a title or reserving any
// storage. Woodstar also accepts null to clear optional strings in a patch.
func validateNative(fields api.Fields) error {
	switch textValue(fields["installer_type"]) {
	case "pkg", "copy_from_dmg", "nopkg":
	default:
		return errors.New("unsupported installer_type")
	}
	if data, ok := fields["installer_choices_xml"]; ok {
		var entries []choice
		if err := decode(data, &entries); err != nil {
			return fmt.Errorf("installer_choices_xml: %w", err)
		}
		for _, entry := range entries {
			if strings.TrimSpace(entry.Identifier) == "" {
				return errors.New("installer_choices_xml requires choiceIdentifier")
			}
		}
	}
	common := api.Fields{}
	for key, value := range fields {
		switch key {
		case "version", "installer_type", "installer_choices_xml", "apple_item", "force_install_after_date", "installer_environment", "preinstall_alert", "preuninstall_alert":
			continue
		case "catalogs", "icon_name", "icon_hash":
			return fmt.Errorf("%s requires separate repository management", key)
		}
		if string(value) != "null" {
			common[key] = value
		}
	}
	native, err := munki.DecodeMetadata(raw(common))
	if err != nil {
		return err
	}
	if native.BlockingApplications != nil {
		for _, app := range *native.BlockingApplications {
			if strings.TrimSpace(app) == "" {
				return errors.New("blocking_applications requires nonblank application names")
			}
		}
	}
	return nil
}
