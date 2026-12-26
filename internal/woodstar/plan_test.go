package woodstar

import (
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/woodleighschool/stemma/internal/woodstar/api"
	"github.com/woodleighschool/stemma/plugin"
)

func TestPlanComparesScriptTextAcrossJSONEncoders(t *testing.T) {
	const field = "installcheck_script"
	observed := api.Fields{field: json.RawMessage(`"test -f /tmp/ready && echo ready > /dev/null\n"`)}
	desired := api.Fields{field: raw("test -f /tmp/ready && echo ready > /dev/null\n")}
	if changes := changedFields(desired, observed, desired); len(changes) != 0 {
		t.Errorf("JSON escaping proposed a script update: %v", changes)
	}
	desired[field] = raw("test -f /tmp/ready && echo ready > /dev/null")
	if changes := changedFields(desired, observed, desired); !slices.Equal(changes, []string{field}) {
		t.Errorf("a real change to the script disappeared: %v", changes)
	}
}

func TestPlanRejectsPaddedArtifactFilename(t *testing.T) {
	declared := metadata{name: "Example", version: "1.0", installer: plugin.Artifact{Filename: " Example.pkg", Version: "1.0", Size: 1, SHA256: strings.Repeat("a", 64)}}
	if err := json.Unmarshal(json.RawMessage(`{"version":"1.0","installer_type":"pkg"}`), &declared.pkg); err != nil {
		t.Fatal(err)
	}
	if _, err := plan(declared, api.Observation{}); err == nil {
		t.Fatal("accepted a filename that changes during upload")
	}
}

func TestCreationReportsInitialMetadataAndAppliesIt(t *testing.T) {
	fixture, connection := serveFixture(t)
	fixture.labels = map[string]int64{"Staff": 7}
	request := plugin.ReconcileRequest[api.Config]{
		Method: "plan", Prepared: true, Config: connection,
		Identity: plugin.Identity{Resource: plugin.ResourceReference{Kind: "MacSoftware", Name: "Example"}},
		Metadata: json.RawMessage(`{
			"pkginfo":{"name":"Example","version":"1.0","installer_type":"nopkg","display_name":"Example","description":" Managed description ","unattended_install":false,"supported_architectures":[]},
			"targets":{"include":[{"label_name":"Staff","actions":["managed_installs"]}]}
		}`),
	}
	planned, err := new(Destination).Handle(t.Context(), request)
	if err != nil {
		t.Fatal(err)
	}
	if planned.Version != "1.0" || planned.Previous != "" || len(planned.Uploads)+len(planned.Removed) != 0 || fixture.writes() != 0 {
		t.Fatalf("initial plan=%+v writes=%d", planned, fixture.writes())
	}
	// New software has only initial values, normalized and naming labels as
	// the declaration does: a display name equal to the name is none.
	want := map[string]string{
		"pkginfo.name": `"Example"`, "pkginfo.display_name": `""`, "pkginfo.description": `"Managed description"`,
		"pkginfo.installer_type": `"nopkg"`, "pkginfo.unattended_install": `false`, "pkginfo.supported_architectures": `[]`,
		"targets.include": `[{"label_name":"Staff","actions":["managed_installs"]}]`,
	}
	initial := map[string]string{}
	for _, field := range planned.Fields {
		if field.Before != nil {
			t.Errorf("initial field %s: before=%s", field.Field, field.Before)
		}
		initial[field.Field] = string(field.After)
	}
	if !maps.Equal(initial, want) {
		t.Fatalf("initial fields=%v, want %v", initial, want)
	}

	request.Method = "apply"
	if _, err := new(Destination).Handle(t.Context(), request); err != nil {
		t.Fatal(err)
	}
	if title := fixture.title(); title["description"] != " Managed description " || !strings.Contains(string(raw(title["targets"])), `"label_id":7`) {
		t.Fatalf("created software lost metadata or targets: %v", title)
	}
	if pkg := fixture.version("1.0"); pkg["installer_type"] != "nopkg" {
		t.Fatalf("created package=%v", pkg)
	}
	assertFixtureConverged(t, fixture, request)

	request.Method = "plan"
	request.Metadata = json.RawMessage(`{"pkginfo":{"name":"Example","version":"1.0","installer_type":"nopkg","description":"Updated","unattended_install":true}}`)
	updated, err := new(Destination).Handle(t.Context(), request)
	if err != nil {
		t.Fatal(err)
	}
	wantFields := []plugin.FieldChange{
		{Field: "pkginfo.description", Before: raw("Managed description"), After: raw("Updated")},
		{Field: "pkginfo.unattended_install", Before: raw(false), After: raw(true)},
	}
	if updated.Version != "1.0" || updated.Previous != "1.0" || !reflect.DeepEqual(updated.Fields, wantFields) {
		t.Fatalf("existing publication=%+v", updated)
	}
}

// A new version replaces the software's newest other package, so its fields
// compare with that package, and retention removes it.
func TestVersionBumpReplacesThePreviousPackage(t *testing.T) {
	fixture, connection := serveFixture(t)
	request := plugin.ReconcileRequest[api.Config]{
		Method: "apply", Prepared: true, Config: connection,
		Identity: plugin.Identity{Resource: plugin.ResourceReference{Kind: "MacSoftware", Name: "Example"}},
		Metadata: json.RawMessage(`{"pkginfo":{"unattended_install":true},"retention":{"keep":1}}`),
		Artifact: packageInstaller(t, "first build", "1.0", 100),
	}
	if _, err := new(Destination).Handle(t.Context(), request); err != nil {
		t.Fatal(err)
	}
	request.Artifact = packageInstaller(t, "second build", "2.0", 120)
	want := plugin.ReconcileResponse{
		Version: "2.0", Previous: "1.0", Removed: []string{"1.0"},
		Uploads: []plugin.Upload{{Name: plugin.UploadInstaller, Filename: "Example.pkg", After: request.Artifact.SHA256}},
		Fields: []plugin.FieldChange{
			{Field: "pkginfo.installed_size", Before: raw(100), After: raw(120)},
			{Field: "pkginfo.receipts", Before: json.RawMessage(`[{"installed_size":100,"packageid":"test.example","version":"1.0"}]`), After: json.RawMessage(`[{"installed_size":120,"packageid":"test.example","version":"2.0"}]`)},
		},
	}
	request.Method = "validate"
	preview, err := new(Destination).Handle(t.Context(), request)
	if err != nil {
		t.Fatal(err)
	}
	want.Metadata, want.Origins = preview.Metadata, preview.Origins
	for _, method := range []string{"plan", "apply"} {
		request.Method = method
		response, err := new(Destination).Handle(t.Context(), request)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(response, want) {
			t.Fatalf("%s=%+v, want %+v", method, response, want)
		}
	}
	if versions := fixture.versions(); !slices.Equal(versions, []string{"2.0"}) {
		t.Fatalf("versions=%v", versions)
	}
	assertFixtureConverged(t, fixture, request)
}

// Other bytes under a published version replace its installer in place, and
// the fields derived from those bytes follow them.
func TestSameVersionReplacesContentInPlace(t *testing.T) {
	fixture, connection := serveFixture(t)
	request := plugin.ReconcileRequest[api.Config]{
		Method: "apply", Prepared: true, Config: connection,
		Identity: plugin.Identity{Resource: plugin.ResourceReference{Kind: "MacSoftware", Name: "Example"}},
		Artifact: packageInstaller(t, "first build", "1.0", 100),
	}
	if _, err := new(Destination).Handle(t.Context(), request); err != nil {
		t.Fatal(err)
	}
	first := request.Artifact.SHA256
	request.Artifact = packageInstaller(t, "rebuilt", "1.0", 110)
	want := plugin.ReconcileResponse{
		Version: "1.0", Previous: "1.0",
		Uploads: []plugin.Upload{{Name: plugin.UploadInstaller, Filename: "Example.pkg", Before: first, After: request.Artifact.SHA256}},
		Fields: []plugin.FieldChange{
			{Field: "pkginfo.installed_size", Before: raw(100), After: raw(110)},
			{Field: "pkginfo.receipts", Before: json.RawMessage(`[{"installed_size":100,"packageid":"test.example","version":"1.0"}]`), After: json.RawMessage(`[{"installed_size":110,"packageid":"test.example","version":"1.0"}]`)},
		},
	}
	request.Method = "validate"
	preview, err := new(Destination).Handle(t.Context(), request)
	if err != nil {
		t.Fatal(err)
	}
	want.Metadata, want.Origins = preview.Metadata, preview.Origins
	for _, method := range []string{"plan", "apply"} {
		request.Method = method
		response, err := new(Destination).Handle(t.Context(), request)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(response, want) {
			t.Fatalf("%s=%+v, want %+v", method, response, want)
		}
	}
	if fixture.packageCount() != 1 || fixture.uploadCount() != 2 {
		t.Fatalf("packages=%d uploads=%d", fixture.packageCount(), fixture.uploadCount())
	}
	assertFixtureConverged(t, fixture, request)
}

// packageInstaller leases a package that installs one receipt.
func packageInstaller(t *testing.T, body, version string, installedSize int64) plugin.Artifact {
	t.Helper()
	installer := installerFixture(t, "Example.pkg", body, version)
	installer.Facts.Subjects = []plugin.Subject{{Kind: "package", Package: &plugin.PackageFacts{Identifier: "test.example", Version: version, InstalledSize: installedSize, HasPayload: true}}}
	return installer
}

func TestPartialAlertUpdateAndEquivalentDeadlineConverge(t *testing.T) {
	fixture, connection := serveFixture(t)
	fixture.software = map[string]any{"id": json.Number("1"), "name": "Example"}
	fixture.setPackage(map[string]any{
		"version": "1", "installer_type": "nopkg",
		"force_install_after_date": "2026-10-01T10:00:00.123456+10:00",
		"preinstall_alert":         map[string]any{"enabled": true, "title": "Keep", "detail": "Old", "ok_label": "Continue"},
	})
	request := plugin.ReconcileRequest[api.Config]{
		Method: "plan", Prepared: true, Config: connection, Identity: plugin.Identity{Resource: plugin.ResourceReference{Kind: "MacSoftware", Name: "Example"}},
		Metadata: json.RawMessage(`{"pkginfo":{"installer_type":"nopkg","version":"1","force_install_after_date":"2026-10-01T00:00:00.123456778Z","preinstall_alert":{"alert_detail":"New"}}}`),
	}
	for _, method := range []string{"plan", "apply"} {
		request.Method = method
		response, err := new(Destination).Handle(t.Context(), request)
		if err != nil || !slices.Equal(fieldPaths(response), []string{"pkginfo.preinstall_alert"}) {
			t.Fatalf("%s: %v, %v", method, response.Fields, err)
		}
		if string(response.Fields[0].After) != `{"alert_detail":"New","alert_title":"Keep","ok_label":"Continue"}` {
			t.Errorf("%s: omitted alert fields lost: %s", method, response.Fields[0].After)
		}
	}
	assertFixtureConverged(t, fixture, request)
}

func TestNormalizedPackageDoesNotDrift(t *testing.T) {
	fixture, connection := serveFixture(t)
	fixture.software = map[string]any{"id": json.Number("1"), "name": "Example"}
	// The API trims package paths and omits zero-valued optional members.
	fixture.setPackage(map[string]any{
		"version": "1", "installer_type": "nopkg", "package_path": "Pkg/App.pkg",
		"receipts": []any{map[string]any{"package_id": "com.example.app", "version": "1"}},
	})
	request := plugin.ReconcileRequest[api.Config]{Config: connection, Identity: plugin.Identity{Resource: plugin.ResourceReference{Kind: "MacSoftware", Name: "Example"}}}
	setPkginfo(t, &request, `{"version":"1","installer_type":"nopkg","package_path":" Pkg/App.pkg ","receipts":[{"packageid":"com.example.app","version":"1","optional":false,"installed_size":0}]}`)
	assertFixtureConverged(t, fixture, request)
	// The explicit false still owns the member if the server value changes.
	fixture.setPackage(map[string]any{"id": json.Number("1"), "version": "1", "installer_type": "nopkg", "package_path": "Pkg/App.pkg", "receipts": []any{map[string]any{"package_id": "com.example.app", "version": "1", "optional": true}}})
	request.Method = "apply"
	response, err := new(Destination).Handle(t.Context(), request)
	if err != nil || !slices.Equal(fieldPaths(response), []string{"pkginfo.receipts"}) {
		t.Fatalf("clear: %+v %v", response.Fields, err)
	}
	assertFixtureConverged(t, fixture, request)
}

func TestSwitchToNoPkgReleasesInstallerInPlace(t *testing.T) {
	fixture, connection := serveFixture(t)
	request := plugin.ReconcileRequest[api.Config]{Method: "apply", Config: connection, Identity: plugin.Identity{Resource: plugin.ResourceReference{Kind: "MacSoftware", Name: "Example"}}, Artifact: installerFixture(t, "Example.pkg", "package content", "1")}
	setPkginfo(t, &request, `{}`)
	if _, err := new(Destination).Handle(t.Context(), request); err != nil {
		t.Fatal(err)
	}
	first := fixture.version("1")
	id := first["id"]
	if first["installer_file"] == nil {
		t.Fatal("expected attached installer")
	}
	request.Artifact = plugin.Artifact{}
	setPkginfo(t, &request, `{"version":"1","installer_type":"nopkg"}`)
	for _, method := range []string{"plan", "apply"} {
		request.Method = method
		response, err := new(Destination).Handle(t.Context(), request)
		if err != nil || !slices.Contains(fieldPaths(response), "pkginfo.installer_type") || len(response.Uploads) != 0 {
			t.Fatalf("%s: %v, %v", method, response, err)
		}
	}
	if item := fixture.version("1"); item["id"] != id || item["installer_file"] != nil || item["installer_object_id"] != nil {
		t.Fatalf("package after detach: %v", item)
	}
	assertFixtureConverged(t, fixture, request)
}

func TestInvalidPackageFailsBeforeMutation(t *testing.T) {
	for _, fields := range []string{
		`{"installed_size":-1}`, `{"receipts":[{"packageid":"example","installed_size":-1}]}`,
		`{"installs":[{"type":"application","path":"  "}]}`, `{"installer_choices_xml":[{"choiceIdentifier":" ","attributeSetting":0}]}`,
		`{"blocking_applications":["  "]}`, `{"blocking_applications_with_launch_args":{"App":null}}`,
		`{"installer_type":"other"}`, `{"supported_architectures":["ppc"]}`,
	} {
		t.Run(fields, func(t *testing.T) {
			fixture, connection := serveFixture(t)
			request := plugin.ReconcileRequest[api.Config]{Config: connection, Identity: plugin.Identity{Resource: plugin.ResourceReference{Kind: "MacSoftware", Name: "Example"}}, Artifact: installerFixture(t, "Example.pkg", "package content", "1")}
			setPkginfo(t, &request, fields)
			for _, method := range []string{"plan", "apply"} {
				request.Method = method
				if _, err := new(Destination).Handle(t.Context(), request); err == nil || fixture.writes() != 0 {
					t.Errorf("%s: %v, %d writes", method, err, fixture.writes())
				}
			}
		})
	}
}

func TestOmittedAlertAndButtonLabelsAreAlreadyClear(t *testing.T) {
	fixture, connection := serveFixture(t)
	fixture.software = map[string]any{"id": json.Number("1"), "name": "Example"}
	fixture.setPackage(map[string]any{"version": "1", "installer_type": "nopkg", "preinstall_alert": map[string]any{"enabled": true, "title": "Keep"}})
	request := plugin.ReconcileRequest[api.Config]{Config: connection, Identity: plugin.Identity{Resource: plugin.ResourceReference{Kind: "MacSoftware", Name: "Example"}}}
	setPkginfo(t, &request, `{"version":"1","installer_type":"nopkg","preinstall_alert":{"ok_label":""},"custom_action_labels":{"install":""}}`)
	assertFixtureConverged(t, fixture, request)
}

func TestEmptyListsCannotSatisfyInstallerRequirements(t *testing.T) {
	for _, rawList := range []string{"null", "[ ]"} {
		for _, fields := range []api.Fields{
			{"installer_type": raw("copy_from_dmg"), "items_to_copy": json.RawMessage(rawList)},
			{"uninstallable": raw(true), "uninstall_method": raw("removepackages"), "receipts": json.RawMessage(rawList)},
		} {
			if validatePackage(fields) == nil {
				t.Errorf("accepted %s", raw(fields))
			}
		}
	}
}
