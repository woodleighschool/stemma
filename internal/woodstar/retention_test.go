package woodstar

import (
	"encoding/json"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/woodleighschool/stemma/internal/woodstar/api"
	"github.com/woodleighschool/stemma/plugin"
)

func TestRetentionCoversTheWholeRemoteFamily(t *testing.T) {
	fixture, connection := serveFixture(t)
	fixture.labels = map[string]int64{"Staff": 7}
	// An operator pinned 1.1; omitted targets leave that pin unchanged.
	fixture.software = map[string]any{"id": json.Number("1"), "name": "Example", "targets": map[string]any{
		"include": []any{map[string]any{"label_id": 7, "package": map[string]any{"strategy": "specific", "package_id": 22}, "actions": []any{"managed_installs"}}},
		"exclude": []any{},
	}}
	// All these packages predate this publication. Creation orders the family, then id:
	// 1.2 and 1.1 share a time, and the migrated 2.0 has the highest id and
	// version yet is among the oldest.
	for _, seeded := range []struct {
		id      int
		version string
		hour    int
	}{{20, "0.5", 6}, {21, "1.0", 9}, {22, "1.1", 10}, {23, "1.2", 10}, {24, "0.9", 11}, {25, "2.0", 8}, {26, "0.8", 7}} {
		fixture.setPackage(map[string]any{"id": json.Number(strconv.Itoa(seeded.id)), "version": seeded.version, "installer_type": "nopkg", "created_at": time.Date(2026, time.March, 1, seeded.hour, 0, 0, 0, time.UTC).Format(time.RFC3339)})
	}
	fixture.packages[23]["requires"] = []any{map[string]any{"software_id": 1, "package_id": 21}}
	fixture.packages[23]["update_for"] = []any{map[string]any{"software_id": 1, "package_id": 20}}
	// Another title pins 2.0 between discovery and deletion.
	fixture.held = map[int64]bool{25: true}
	metadata := map[string]any{"pkginfo": map[string]any{"installer_type": "nopkg", "version": "3.0"}, "retention": plugin.Retention{Keep: 3}}
	request := plugin.ReconcileRequest[api.Config]{Method: "plan", Prepared: true, Config: connection, Identity: plugin.Identity{Resource: plugin.ResourceReference{Kind: "MacSoftware", Name: "Example"}}, Metadata: raw(metadata)}
	var previous string
	run := func(method string) []string {
		t.Helper()
		request.Method = method
		response, err := new(Destination).Handle(t.Context(), request)
		if err != nil {
			t.Fatal(err)
		}
		previous = response.Previous
		return response.Removed
	}
	family := []string{"0.5", "0.8", "0.9", "1.0", "1.1", "1.2", "2.0"}

	// 3.0 keeps the two newest others, 0.9 and 1.2, and replaces 0.9. Of the
	// rest 1.1 is pinned and 1.0 and 0.5 are referenced by 1.2.
	if planned := run("plan"); !slices.Equal(planned, []string{"2.0", "0.8"}) || previous != "0.9" || fixture.writes() != 0 || !slices.Equal(fixture.versions(), family) {
		t.Fatalf("planned=%v previous=%s writes=%d versions=%v", planned, previous, fixture.writes(), fixture.versions())
	}
	if pruned := run("apply"); !slices.Equal(pruned, []string{"0.8"}) || !slices.Equal(fixture.versions(), []string{"0.5", "0.9", "1.0", "1.1", "1.2", "2.0", "3.0"}) {
		t.Fatalf("pruned=%v versions=%v", pruned, fixture.versions())
	}
	// An intervening pin is neither a removal nor a failure.
	if pruned := run("apply"); len(pruned) != 0 {
		t.Fatalf("repeated pruning=%v", pruned)
	}

	// Declared targets follow the latest package, which releases the pinned one.
	metadata["targets"] = map[string]any{"include": []any{map[string]any{"label_name": "Staff", "actions": []string{"managed_installs"}}}}
	request.Metadata = raw(metadata)
	if planned := run("plan"); !slices.Equal(planned, []string{"1.1", "2.0"}) || fixture.version("1.1") == nil {
		t.Fatalf("planned=%v versions=%v", planned, fixture.versions())
	}
	if pruned := run("apply"); !slices.Equal(pruned, []string{"1.1"}) || !slices.Equal(fixture.versions(), []string{"0.5", "0.9", "1.0", "1.2", "2.0", "3.0"}) {
		t.Fatalf("pruned=%v versions=%v", pruned, fixture.versions())
	}
}

func TestPruneReportsOnlyCompletedDeletes(t *testing.T) {
	fixture, connection := serveFixture(t)
	fixture.software = map[string]any{"id": json.Number("1"), "name": "Example"}
	for _, v := range []string{"1", "2", "3"} {
		fixture.setPackage(map[string]any{"version": v, "installer_type": "nopkg"})
	}
	fixture.failDelete = 1
	request := plugin.ReconcileRequest[api.Config]{
		Method: "apply", Prepared: true, Config: connection,
		Identity: plugin.Identity{Resource: plugin.ResourceReference{Kind: "MacSoftware", Name: "Example"}},
		Metadata: json.RawMessage(`{"pkginfo":{"installer_type":"nopkg","version":"3"},"retention":{"keep":1}}`),
	}
	result, err := new(Destination).Handle(t.Context(), request)
	if err == nil || !slices.Equal(result.Removed, []string{"2"}) || !slices.Equal(fixture.versions(), []string{"1", "3"}) {
		t.Fatalf("prune: %+v, versions=%v, %v", result, fixture.versions(), err)
	}
}

func TestRetentionProtectsPendingRelationshipsWithoutScanningTheRepository(t *testing.T) {
	fixture, connection := serveFixture(t)
	fixture.software = map[string]any{"id": json.Number("1"), "name": "Native"}
	for _, version := range []string{"1", "2"} {
		fixture.setPackage(map[string]any{"version": version, "installer_type": "nopkg"})
	}
	request := plugin.ReconcileRequest[api.Config]{
		Config: connection, Prepared: true,
		Identity: plugin.Identity{Resource: plugin.ResourceReference{Kind: "MacSoftware", Name: "Example"}},
		Metadata: json.RawMessage(`{"pkginfo":{"name":"Native","installer_type":"nopkg","version":"2"},"retention":{"keep":1}}`),
	}
	targets := map[string]json.RawMessage{
		"stemma/v1alpha1/MacSoftware/Example": json.RawMessage(`{"pkginfo":{"name":"Native"}}`),
		"stemma/v1alpha1/MacSoftware/alias":   json.RawMessage(`{"pkginfo":{"name":" Native "}}`),
	}
	for _, metadata := range []string{
		`{"pkginfo":{"requires":[{"resource":{"kind":"MacSoftware","name":"alias"},"version":"1"}]}}`,
		`{"pkginfo":{"requires":[{"resource":{"kind":"MacSoftware","name":"unknown"},"version":"1"}]}}`,
		`{"pkginfo":{"requires":[{"resource":{"kind":"MacSoftware","name":"Example"},"version":"1"}]}}`,
		`{"pkginfo":{"update_for":["Native--1"]}}`,
		`{"pkginfo":{"requires":[{"resource":{"kind":"MacSoftware","name":"Example"},"version":"{{ facts.version }}"}]}}`,
		`{"pkginfo":{"requires":"{{ env.PENDING }}"}}`,
	} {
		request.Pins = []plugin.RetentionPin{{Metadata: json.RawMessage(metadata), Targets: targets}}
		for _, method := range []string{"plan", "apply"} {
			request.Method = method
			response, err := new(Destination).Handle(t.Context(), request)
			if err != nil || len(response.Removed) > 0 {
				t.Fatalf("%s %s: removed %v, %v", method, metadata, response.Removed, err)
			}
		}
	}
	if fixture.globalScans() != 0 || fixture.version("1") == nil {
		t.Fatal("scanned the repository or deleted a pending dependency")
	}
	request.Pins = []plugin.RetentionPin{{Metadata: json.RawMessage(`{"pkginfo":{"requires":["Native","Other--1"]}}`), Targets: targets}}
	request.Method = "plan"
	response, err := new(Destination).Handle(t.Context(), request)
	if err != nil || !slices.Equal(response.Removed, []string{"1"}) {
		t.Fatalf("released pin: removed %v, %v", response.Removed, err)
	}
}

func TestRetentionPinAmongNewestCountsTowardKeep(t *testing.T) {
	fixture, connection := serveFixture(t)
	fixture.software = map[string]any{"id": json.Number("1"), "name": "Example"}
	for _, version := range []string{"1", "2", "3"} {
		fixture.setPackage(map[string]any{"version": version, "installer_type": "nopkg"})
	}
	fixture.packages[3]["requires"] = []any{map[string]any{"software_id": 1, "package_id": 2}}
	request := plugin.ReconcileRequest[api.Config]{
		Config: connection, Prepared: true,
		Identity: plugin.Identity{Resource: plugin.ResourceReference{Kind: "MacSoftware", Name: "Example"}},
		Metadata: json.RawMessage(`{"pkginfo":{"installer_type":"nopkg","version":"3"},"retention":{"keep":2}}`),
	}
	for _, method := range []string{"plan", "apply"} {
		request.Method = method
		response, err := new(Destination).Handle(t.Context(), request)
		if err != nil || !slices.Equal(response.Removed, []string{"1"}) {
			t.Fatalf("%s: removed %v, %v", method, response.Removed, err)
		}
	}
	if !slices.Equal(fixture.versions(), []string{"2", "3"}) {
		t.Fatalf("retained %v", fixture.versions())
	}
}

func TestExternalPinsAreScopedToRunAndConnection(t *testing.T) {
	prepare := func() (*apiFixture, api.Config) {
		t.Helper()
		fixture, cfg := serveFixture(t)
		fixture.software = map[string]any{"id": json.Number("1"), "name": "Editor"}
		for _, version := range []string{"1", "2"} {
			fixture.setPackage(map[string]any{"version": version, "installer_type": "nopkg"})
		}
		return fixture, cfg
	}
	pinned, first := prepare()
	free, second := prepare()
	pinned.otherPackages = []any{map[string]any{
		"software": map[string]int{"id": 2},
		"requires": []map[string]int{{"software_id": 1, "package_id": 1}},
	}}
	check := func(d *Destination, cfg api.Config, want ...string) {
		t.Helper()
		response, err := d.Handle(t.Context(), plugin.ReconcileRequest[api.Config]{
			Method: "plan", Prepared: true, Config: cfg,
			Identity: plugin.Identity{Resource: plugin.ResourceReference{Kind: "MacSoftware", Name: "Editor"}},
			Metadata: json.RawMessage(`{"pkginfo":{"installer_type":"nopkg","version":"2"},"retention":{"keep":1}}`),
		})
		if err != nil || !slices.Equal(response.Removed, want) {
			t.Fatalf("removed %v, want %v: %v", response.Removed, want, err)
		}
	}
	d := new(Destination)
	check(d, first)
	check(d, second, "1")
	pinned.mu.Lock()
	pinned.otherPackages = nil
	pinned.mu.Unlock()
	check(d, first)
	check(new(Destination), first, "1")
	if pinned.globalScans() != 2 || free.globalScans() != 1 {
		t.Fatalf("scans: %d, %d", pinned.globalScans(), free.globalScans())
	}
}

func TestVersionedResourceReferenceWithSeparatorInTitle(t *testing.T) {
	fixture, connection := serveFixture(t)
	fixture.software = map[string]any{"id": json.Number("1"), "name": "Editor--Beta"}
	for _, version := range []string{"1", "2"} {
		fixture.setPackage(map[string]any{"version": version, "installer_type": "nopkg"})
	}
	req := plugin.ReconcileRequest[api.Config]{
		Config: connection, Prepared: true,
		Identity: plugin.Identity{Resource: plugin.ResourceReference{Kind: "MacSoftware", Name: "editor"}},
		Metadata: json.RawMessage(`{"pkginfo":{"name":"Editor--Beta","installer_type":"nopkg","version":"2"},"retention":{"keep":1}}`),
	}
	targets := map[string]json.RawMessage{"stemma/v1alpha1/MacSoftware/editor": json.RawMessage(`{"pkginfo":{"name":"Editor--Beta"}}`)}
	req.Pins = []plugin.RetentionPin{{Metadata: json.RawMessage(`{"pkginfo":{"requires":[{"resource":{"kind":"MacSoftware","name":"editor"},"version":"1"}]}}`), Targets: targets}}
	for _, method := range []string{"plan", "apply"} {
		req.Method = method
		response, err := new(Destination).Handle(t.Context(), req)
		if err != nil || len(response.Removed) > 0 || fixture.version("1") == nil {
			t.Fatalf("%s removed %v: %v", method, response.Removed, err)
		}
	}
}
