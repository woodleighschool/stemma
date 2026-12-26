package woodstar

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/woodleighschool/stemma/internal/woodstar/api"
	"github.com/woodleighschool/stemma/plugin"
)

func TestValidationDoesNotContactDestination(t *testing.T) {
	request := plugin.ReconcileRequest[api.Config]{Method: "validate", Config: api.Config{URL: "https://woodstar.test", APIKey: "synthetic-key"}, Identity: plugin.Identity{Resource: plugin.ResourceReference{Kind: "MacSoftware", Name: "example"}}}
	// Validation never contacts the destination, so label names are only checked for shape.
	request.Metadata = json.RawMessage(`{"targets":{"include":[{"label_name":"Staff","actions":["optional_installs","managed_updates"]}],"exclude":[{"label_name":"Loaners"}]}}`)
	if _, err := new(Destination).Handle(t.Context(), request); err != nil {
		t.Fatal(err)
	}
	for _, metadata := range []string{
		`null`, `{"software":{}}`, `{"package":{}}`,
		`{"targets":null}`, `{"targets":[]}`, `{"targets":{"include":null}}`, `{"targets":{"exclude":null}}`, `{"targets":{"unknown":true}}`,
		// Native label ids and package pins cannot be declared.
		`{"targets":{"include":[{"label_id":7,"actions":["managed_installs"]}]}}`,
		`{"targets":{"include":[{"label_name":"Staff","package":{"strategy":"latest"},"actions":["managed_installs"]}]}}`,
		`{"targets":{"exclude":[{"label_id":9}]}}`,
		`{"targets":{"include":[{"label_name":"Staff"}]}}`,
		`{"targets":{"include":[{"label_name":"Staff","actions":["install"]}]}}`,
		`{"targets":{"exclude":[{"label_name":" "}]}}`,
		// The minimum derives from the software, and preparation selects the application.
		`{"pkginfo":{"minimum_os_version":"13.0"}}`,
		`{"derive":{"app":{"subject":"app"}}}`,
	} {
		t.Run(metadata, func(t *testing.T) {
			request.Metadata = json.RawMessage(metadata)
			if _, err := new(Destination).Handle(t.Context(), request); err == nil {
				t.Fatal("accepted invalid controls")
			}
		})
	}
}

// TestValidationChecksTheNameBeforePreparation covers the name Munki would
// read as a name and a version: the resource's own, unless pkginfo names it.
func TestValidationChecksTheNameBeforePreparation(t *testing.T) {
	request := plugin.ReconcileRequest[api.Config]{Method: "validate", Identity: plugin.Identity{Resource: plugin.ResourceReference{Kind: "MacSoftware", Name: "epson-scan-2"}}, Metadata: json.RawMessage(`{}`)}
	if _, err := new(Destination).Handle(t.Context(), request); err == nil || !strings.Contains(err.Error(), "Munki version suffix") {
		t.Fatalf("resource name ending in a version: %v", err)
	}
	request.Metadata = json.RawMessage(`{"pkginfo":{"name":"Epson Scan 2"}}`)
	if _, err := new(Destination).Handle(t.Context(), request); err != nil {
		t.Fatal(err)
	}
}

// Validation of a prepared artifact answers with the declaration it will
// publish, without connection settings.
func TestValidationReportsWhatItWillPublish(t *testing.T) {
	selected := plugin.Subject{Kind: "app", Path: "Example.app", App: &plugin.AppFacts{BundleID: "test.example", Version: "1.0", Build: "100"}}
	request := plugin.ReconcileRequest[api.Config]{
		Method: "validate", Prepared: true,
		Identity:  plugin.Identity{Resource: plugin.ResourceReference{Kind: "MacSoftware", Name: "Example"}},
		Metadata:  json.RawMessage(`{"pkginfo":{"category":"Media","unattended_install":false,"blocking_applications":[]},"targets":{"include":[{"label_name":"Staff","actions":["optional_installs"]}]}}`),
		Artifact:  withApplication(installerFixture(t, "Example.dmg", "first installer", "1.0"), selected),
		MinimumOS: &plugin.MinimumOS{Version: "14.0", Origin: "app.minimum_os"},
	}
	response, err := new(Destination).Handle(t.Context(), request)
	if err != nil {
		t.Fatal(err)
	}
	var published struct {
		Pkginfo map[string]any  `json:"pkginfo"`
		Targets json.RawMessage `json:"targets"`
	}
	if err := json.Unmarshal(response.Metadata, &published); err != nil {
		t.Fatal(err)
	}
	pkginfo := published.Pkginfo
	installs, _ := pkginfo["installs"].([]any)
	if pkginfo["name"] != "Example" || pkginfo["version"] != "1.0" || pkginfo["category"] != "Media" || pkginfo["minimum_os_version"] != "14.0" || pkginfo["uninstall_method"] != "remove_copied_items" || len(installs) != 1 || !strings.Contains(string(published.Targets), "Staff") {
		t.Fatalf("published metadata = %s", response.Metadata)
	}
	if response.Origins["pkginfo.category"] != "explicit" || response.Origins["pkginfo.version"] != "artifact.version" || response.Origins["pkginfo.installs"] != "app.installed_path" {
		t.Fatalf("origins = %v", response.Origins)
	}
	blocking, ok := pkginfo["blocking_applications"].([]any)
	if pkginfo["unattended_install"] != false || !ok || len(blocking) != 0 {
		t.Fatalf("explicit clears = %s", response.Metadata)
	}
	request.MinimumOS = nil
	response, err = new(Destination).Handle(t.Context(), request)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(response.Metadata, &published); err != nil {
		t.Fatal(err)
	}
	if value, exists := published.Pkginfo["minimum_os_version"]; !exists || value != nil {
		t.Fatalf("withdrawn minimum OS = %s", response.Metadata)
	}
	// Before preparation there is nothing derived to report.
	request.Prepared, request.Artifact = false, plugin.Artifact{}
	if response, err := new(Destination).Handle(t.Context(), request); err != nil || len(response.Metadata) != 0 {
		t.Fatalf("unprepared validation = %s: %v", response.Metadata, err)
	}
}

// suiteApplication is an application a suite's package installs.
func suiteApplication(name, version string) plugin.Subject {
	return plugin.Subject{ID: "Payload/" + name + ".app", Kind: "app", Path: "Payload/" + name + ".app", InstalledPath: "/Applications/" + name + ".app", App: &plugin.AppFacts{BundleID: "test.suite." + name, Name: name, Version: version}}
}

// A suite's package is detected by every application its installs lists,
// while its version stays what the declaration states.
func TestInstallsListsInspectedApplications(t *testing.T) {
	draw, graph := suiteApplication("Draw", "26.1"), suiteApplication("Graph", "8.3")
	installer := installerFixture(t, "Suite.pkg", "suite installer", "1.0")
	installer.Facts = plugin.Facts{Subjects: []plugin.Subject{draw, graph}}
	request := plugin.ReconcileRequest[api.Config]{
		Method: "validate", Prepared: true, Artifact: installer,
		Identity: plugin.Identity{Resource: plugin.ResourceReference{Kind: "MacSoftware", Name: "Suite"}},
		Metadata: raw(map[string]any{"pkginfo": map[string]any{"version": draw.App.Version, "installs": []any{draw, graph, map[string]any{"type": "file", "path": "/Library/Suite/licence"}}}}),
	}
	response, err := new(Destination).Handle(t.Context(), request)
	if err != nil {
		t.Fatal(err)
	}
	var published struct {
		Pkginfo struct {
			Version  string           `json:"version"`
			Installs []map[string]any `json:"installs"`
		} `json:"pkginfo"`
	}
	if err := json.Unmarshal(response.Metadata, &published); err != nil {
		t.Fatal(err)
	}
	installs := published.Pkginfo.Installs
	if published.Pkginfo.Version != "26.1" || len(installs) != 3 || installs[0]["path"] != "/Applications/Draw.app" || installs[1]["CFBundleIdentifier"] != "test.suite.Graph" || installs[1]["CFBundleShortVersionString"] != "8.3" || installs[2]["type"] != "file" {
		t.Fatalf("published = %s", response.Metadata)
	}
	request.Metadata = raw(map[string]any{"pkginfo": map[string]any{"installs": []any{plugin.Subject{ID: "PackageInfo", Kind: "package", Package: &plugin.PackageFacts{Identifier: "test.suite"}}}}})
	if _, err := new(Destination).Handle(t.Context(), request); err == nil || !strings.Contains(err.Error(), "installs item 1: expected a native installs item or an inspected application") {
		t.Fatalf("a package under installs: %v", err)
	}
}

func TestDerivedFieldsFollowTheCurrentEvidence(t *testing.T) {
	fixture, connection := serveFixture(t)
	selected := plugin.Subject{Kind: "app", Path: "Example.app", App: &plugin.AppFacts{BundleID: "test.example", Version: "1.0", Build: "100", MinimumOS: "14.0"}}
	request := plugin.ReconcileRequest[api.Config]{
		Method: "apply", Prepared: true, Config: connection,
		Identity:  plugin.Identity{Resource: plugin.ResourceReference{Kind: "MacSoftware", Name: "Example"}},
		Artifact:  withApplication(installerFixture(t, "Example.dmg", "first installer", "1.0"), selected),
		MinimumOS: &plugin.MinimumOS{Version: "14.0", Origin: "app.minimum_os"},
	}
	apply := func() map[string]any {
		t.Helper()
		if _, err := new(Destination).Handle(t.Context(), request); err != nil {
			t.Fatal(err)
		}
		return fixture.version("1.0")
	}
	pkg := apply()
	installs, _ := pkg["installs"].([]any)
	if len(installs) != 1 {
		t.Fatalf("installs=%v", installs)
	}
	app, _ := installs[0].(map[string]any)
	if app["path"] != "/Applications/Example.app" || app["bundle_identifier"] != "test.example" || app["bundle_version"] != "100" || pkg["minimum_os_version"] != "14.0" {
		t.Fatalf("derived package=%v", pkg)
	}

	// No run remembers what an earlier one derived, so a field derivation owns
	// is cleared as soon as the software stops supplying it.
	request.MinimumOS = nil
	if pkg = apply(); pkg["minimum_os_version"] != nil || fixture.uploadCount() != 1 || fixture.packageCount() != 1 {
		t.Fatalf("withdrawn evidence: package=%v uploads=%d packages=%d", pkg, fixture.uploadCount(), fixture.packageCount())
	}
	assertFixtureConverged(t, fixture, request)

	request.Artifact = installerFixture(t, "Example.pkg", "package installer", "1.0")
	request.Artifact.Facts.Subjects = []plugin.Subject{
		{Kind: "container", Installer: &plugin.InstallerFacts{RestartAction: "RequireRestart"}},
		{Kind: "package", Package: &plugin.PackageFacts{Identifier: "test.example", Version: "1.0", InstalledSize: 128, HasPayload: true}},
	}
	pkg = apply()
	copies, _ := pkg["items_to_copy"].([]any)
	receipts, _ := pkg["receipts"].([]any)
	if len(copies) != 0 || len(receipts) != 1 || number(pkg["installed_size"]) != 128 || pkg["restart_action"] != "RequireRestart" {
		t.Fatalf("DMG to PKG metadata: %v", pkg)
	}
	request.Artifact = withApplication(installerFixture(t, "Example.dmg", "disk image installer", "1.0"), plugin.Subject{Kind: "app", Path: "Example.app", App: &plugin.AppFacts{BundleID: "test.example", Version: "1.0"}})
	pkg = apply()
	copies, _ = pkg["items_to_copy"].([]any)
	receipts, _ = pkg["receipts"].([]any)
	if len(copies) != 1 || len(receipts) != 0 || number(pkg["installed_size"]) != 0 || pkg["restart_action"] != nil {
		t.Fatalf("PKG to DMG metadata: %v", pkg)
	}
	assertFixtureConverged(t, fixture, request)
}

func TestDerivationClearsOnlyTheFieldsItOwns(t *testing.T) {
	for _, test := range []struct {
		name, metadata string
		want           []string
	}{
		{"no evidence", `{}`, []string{"pkginfo.RestartAction", "pkginfo.installed_size", "pkginfo.installs", "pkginfo.minimum_os_version", "pkginfo.receipts", "pkginfo.uninstall_method", "pkginfo.uninstallable"}},
		// Declared receipts are the detection, and removal still derives from them.
		{"declared detection", `{"pkginfo":{"receipts":[{"packageid":"example.app","version":"1"}]}}`, []string{"pkginfo.RestartAction", "pkginfo.installed_size", "pkginfo.minimum_os_version"}},
		{"declared removal", `{"pkginfo":{"uninstallable":true,"uninstall_method":"uninstall_script","uninstall_script":"#!/bin/sh\nexit 0"}}`, []string{"pkginfo.RestartAction", "pkginfo.installed_size", "pkginfo.installs", "pkginfo.minimum_os_version", "pkginfo.receipts", "pkginfo.uninstall_method", "pkginfo.uninstall_script"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			fixture, connection := serveFixture(t)
			installer := installerFixture(t, "Example.pkg", "synthetic installer bytes", "1.0")
			fixture.software = map[string]any{"id": json.Number("1"), "name": "Example", "targets": map[string]any{"include": []any{}, "exclude": []any{}}}
			fixture.objects[40], fixture.names[40] = []byte("synthetic installer bytes"), installer.Filename
			// Every field a PKG's derivation owns holds a value, alongside two it never supplies.
			fixture.setPackage(map[string]any{
				"id": json.Number("5"), "version": "1.0", "installer_type": "pkg", "installer_object_id": json.Number("40"),
				"receipts":       []any{map[string]any{"package_id": "example.app", "version": "1"}},
				"installed_size": 2048, "restart_action": "RequireRestart", "minimum_os_version": "13.0",
				"installs":      []any{map[string]any{"type": "application", "path": "/Applications/Example.app", "bundle_identifier": "example.app", "bundle_short_version": "1"}},
				"uninstallable": true, "uninstall_method": "removepackages",
				"notes": "Operator note", "unattended_install": true,
			})
			response, err := new(Destination).Handle(t.Context(), plugin.ReconcileRequest[api.Config]{Method: "plan", Prepared: true, Config: connection, Identity: plugin.Identity{Resource: plugin.ResourceReference{Kind: "MacSoftware", Name: "Example"}}, Metadata: json.RawMessage(test.metadata), Artifact: installer})
			if err != nil {
				t.Fatal(err)
			}
			if got := fieldPaths(response); !slices.Equal(got, test.want) || fixture.writes() != 0 {
				t.Fatalf("planned=%v, want %v (writes=%d)", got, test.want, fixture.writes())
			}
		})
	}
}

// withApplication records the application a MacSoftware preparation selected.
func withApplication(artifact plugin.Artifact, app plugin.Subject) plugin.Artifact {
	evidence, _ := json.Marshal(plugin.MacOSEvidence{Application: &app})
	artifact.Evidence = map[string]json.RawMessage{plugin.EvidenceMacOS: evidence}
	artifact.Facts = plugin.Facts{Subjects: []plugin.Subject{app}}
	return artifact
}
