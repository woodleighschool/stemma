package woodstar

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/woodleighschool/stemma/plugin"
)

// Native reads a package back as the declaration that set it, whatever names
// and shapes the importer stores it under.
func TestNativeReadsAsTheDeclaration(t *testing.T) {
	declared := map[string]any{
		"name": "Example", "version": "1.0", "installer_type": "copy_from_dmg",
		"RestartAction": "RequireRestart", "RestartActionForUninstall": "RequireLogout", "OnDemand": true, "unattended_install": true,
		"blocking_applications": []any{"Example"}, "blocking_applications_with_launch_args": map[string]any{"Helper": []any{"--quiet"}},
		"installer_environment":    map[string]any{"MODE": "managed"},
		"preinstall_alert":         map[string]any{"alert_title": "Close Example", "ok_label": "Continue"},
		"receipts":                 []any{map[string]any{"packageid": "test.example", "version": "1.0", "installed_size": 2048}},
		"installs":                 []any{map[string]any{"type": "application", "path": "/Applications/Example.app", "CFBundleIdentifier": "test.example", "CFBundleShortVersionString": "1.0", "minosversion": "14.0"}},
		"installer_choices_xml":    []any{map[string]any{"choiceIdentifier": "helper", "choiceAttribute": "selected", "attributeSetting": 1}},
		"items_to_copy":            []any{map[string]any{"source_item": "Example.app", "destination_path": "/Applications"}},
		"force_install_after_date": "2026-10-01T10:00:00Z",
	}
	if err := plugin.ValidateSchema(raw(pkginfoSchema()), raw(declared)); err != nil {
		t.Errorf("schema rejected native pkginfo: %v", err)
	}
	if err := plugin.ValidateSchema(raw(pkginfoSchema()), json.RawMessage(`{"download_on_low_data":null}`)); err == nil {
		t.Error("schema allowed clearing download_on_low_data")
	}
	var m metadata
	if err := m.importFields(declared); err != nil {
		t.Fatal(err)
	}
	native := nativeFields(m.pkg, nil)
	for key, value := range declared {
		if key == "name" {
			continue
		}
		var got, want any
		if err := json.Unmarshal(native[key], &got); err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		_ = json.Unmarshal(raw(value), &want)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s = %s, want %s", key, native[key], raw(value))
		}
	}
}
