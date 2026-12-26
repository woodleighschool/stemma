package changes

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/woodleighschool/stemma/internal/engine"
	"github.com/woodleighschool/stemma/internal/lock"
	"github.com/woodleighschool/stemma/internal/source"
	"github.com/woodleighschool/stemma/plugin"
)

// plain joins a row's semantic text for assertions.
func plain(rows []Row) string {
	var text strings.Builder
	for _, row := range rows {
		if row.Subject != "" {
			text.WriteString(row.Subject + ": ")
		}
		text.WriteString(row.Summary.String() + "\n")
		for _, detail := range row.Details {
			text.WriteString("  " + detail.String() + "\n")
		}
	}
	return text.String()
}

func entry(version, filename, digest, url string) *source.Entry {
	return &source.Entry{
		Version:         version,
		Content:         source.Content{Filename: filename, SHA256: strings.Repeat(digest, 64), Mode: 0o644},
		Origin:          json.RawMessage(`{"url":"` + url + `"}`),
		Resolver:        "homebrew",
		ResolverVersion: "3",
		Declaration:     strings.Repeat("d", 64),
	}
}

func TestInputRowsLeadWithTheChange(t *testing.T) {
	versioned := entry("3.22.6", "UnityHubSetup-3.22.6-arm64.dmg", "e", "https://cdn.test/3.22.6/UnityHubSetup-3.22.6-arm64.dmg")
	bumped := entry("4.0.0", "UnityHubSetup-4.0.0-arm64.dmg", "2", "https://cdn.test/4.0.0/UnityHubSetup-4.0.0-arm64.dmg")
	static := entry("", "FXMathManifest.pkg", "9", "https://vendor.test/FXMathManifest.pkg")
	rebuilt := entry("", "FXMathManifest.pkg", "5", "https://vendor.test/FXMathManifest.pkg")
	renamedBefore := entry("", "MicrosoftEdge-157.0.4341.46.pkg", "a", "https://vendor.test/edge")
	renamedAfter := entry("", "MicrosoftEdge-157.0.4341.60.pkg", "b", "https://vendor.test/edge")
	sameVersion := entry("1.0", "app.pkg", "c", "https://vendor.test/app.pkg")
	reissued := entry("1.0", "app.pkg", "f", "https://vendor.test/app.pkg")
	refreshed := *versioned
	refreshed.Evidence = map[string]json.RawMessage{"homebrew": json.RawMessage(`{"cask":{"macos":"13"}}`)}
	versioned.Evidence = map[string]json.RawMessage{"homebrew": json.RawMessage(`{"cask":{"macos":"12"}}`)}
	fullVersion := *versioned
	fullVersion.Version += ",12345"
	for name, test := range map[string]struct {
		change lock.InputChange
		want   string
	}{
		"version":            {lock.InputChange{Kind: lock.Updated, Before: versioned, After: bumped}, "3.22.6 → 4.0.0\n"},
		"no version":         {lock.InputChange{Kind: lock.Updated, Before: static, After: rebuilt}, "FXMathManifest.pkg file changed\n"},
		"renamed":            {lock.InputChange{Kind: lock.Updated, Before: renamedBefore, After: renamedAfter}, "MicrosoftEdge-157.0.4341.46.pkg → MicrosoftEdge-157.0.4341.60.pkg\n"},
		"same version":       {lock.InputChange{Kind: lock.Updated, Before: sameVersion, After: reissued}, "1.0 file changed\n"},
		"added":              {lock.InputChange{Kind: lock.Added, After: bumped}, "new 4.0.0\n"},
		"removed":            {lock.InputChange{Input: "orbit", Kind: lock.Removed, Before: versioned}, "orbit removed\n"},
		"refreshed evidence": {lock.InputChange{Kind: lock.Refreshed, Before: versioned, After: &refreshed}, "3.22.6\n  evidence.homebrew.cask.macos: 12 → 13\n"},
		"refreshed version":  {lock.InputChange{Kind: lock.Refreshed, Before: versioned, After: &fullVersion}, "3.22.6 → 3.22.6,12345\n"},
	} {
		got := plain(InputRows([]lock.InputChange{test.change}, false, true))
		if !strings.HasPrefix(got, test.want) {
			t.Errorf("%s: got %q want %q", name, got, test.want)
		}
		if strings.Contains(got, "\n  version:") {
			t.Errorf("%s repeated the version below its headline: %s", name, got)
		}
	}
	got := plain(InputRows([]lock.InputChange{{Input: "orbit", Kind: lock.Updated, Before: versioned, After: bumped}}, true, true))
	want := "orbit: 3.22.6 → 4.0.0\n" +
		"  content.filename: UnityHubSetup-3.22.6-arm64.dmg → UnityHubSetup-4.0.0-arm64.dmg\n" +
		"  content.sha256: eeeeeeeeeeee… → 222222222222…\n" +
		"  evidence (removed):\n" +
		"  origin.url: https://cdn.test/3.22.6/UnityHubSetup-3.22.6-arm64.dmg → https://cdn.test/4.0.0/UnityHubSetup-4.0.0-arm64.dmg\n"
	if !strings.HasPrefix(got, "orbit: 3.22.6 → 4.0.0\n  content.filename") || !strings.Contains(got, "origin.url: https://cdn.test/3.22.6") || strings.Contains(got, "version:") {
		t.Errorf("details:\n%s\nwant like:\n%s", got, want)
	}
}

func TestInputRowsShowTheReleaseWithoutHidingRevisionChanges(t *testing.T) {
	a := entry("1.2,"+strings.Repeat("a", 40), "App.dmg", "1", "https://example.org/app")
	b := entry("1.3,"+strings.Repeat("b", 40), "App.dmg", "2", "https://example.org/app")
	inputs := []lock.InputChange{{Kind: lock.Updated, Before: a, After: b}}
	headline := func(verbose bool) string { return InputRows(inputs, false, verbose)[0].Summary.String() }
	if got := headline(false); got != "1.2 → 1.3" {
		t.Errorf("release change: %s", got)
	}
	if got := headline(true); got != a.Version+" → "+b.Version {
		t.Errorf("verbose change lost a revision: %s", got)
	}
	b.Version = "1.2," + strings.Repeat("b", 40)
	if got := headline(false); got != a.Version+" → "+b.Version {
		t.Errorf("revision change looks like a no-op: %s", got)
	}
	a.Version, b.Version = "1.2,12345", "1.3,12346"
	if got := headline(false); got != "1.2,12345 → 1.3,12346" {
		t.Errorf("build numbers: %s", got)
	}
}

func TestInputRowsIdentifyChangedTrees(t *testing.T) {
	before := &source.Entry{Content: source.Content{Filename: "Scripts", Tree: true, SHA256: strings.Repeat("1", 64)}}
	after := *before
	after.Content.SHA256 = strings.Repeat("2", 64)
	change := lock.InputChange{Kind: lock.Updated, Input: "scripts", Before: before, After: &after}
	if got := plain(InputRows([]lock.InputChange{change}, true, false)); got != "scripts: Scripts directory changed\n" {
		t.Error(got)
	}
}

func TestInputRefreshSeparatesSourceMetadataFromAnUpgrade(t *testing.T) {
	old := entry("", "Client-6.3.dmg", "a", "https://vendor.test/Client-6.3.dmg")
	current := entry("6.3", old.Content.Filename, "a", "https://cdn.test/Client-6.3.dmg")
	change := []lock.InputChange{{Kind: lock.Refreshed, Before: old, After: current}}
	if got := plain(InputRows(change, false, false)); got != "6.3 (metadata only)\n  origin changed\n" {
		t.Errorf("refresh reads like a new download: %s", got)
	}
	if got := plain(InputRows(change, false, true)); !strings.Contains(got, "https://vendor.test/") || !strings.Contains(got, "https://cdn.test/") {
		t.Errorf("verbose output lost the source change: %s", got)
	}
	change[0].Before, change[0].After = current, old
	if got := plain(InputRows(change, false, false)); !strings.Contains(got, "version: 6.3 → (absent)") {
		t.Errorf("lost version was hidden: %s", got)
	}
}

func installer(before, after string) []plugin.Upload {
	return []plugin.Upload{{Name: plugin.UploadInstaller, Filename: "app.pkg", Before: before, After: after}}
}

func TestPublicationRowsStateTheVersionClientsGet(t *testing.T) {
	field := func(name, before, after string) plugin.FieldChange {
		change := plugin.FieldChange{Field: name}
		if before != "" {
			change.Before = json.RawMessage(before)
		}
		if after != "" {
			change.After = json.RawMessage(after)
		}
		return change
	}
	for name, test := range map[string]struct {
		publication engine.Publication
		want        string
	}{
		"version bump retiring the version it replaces": {
			engine.Publication{Destination: "woodstar", Version: "26.1111.21308", Previous: "26.1106.51428", Uploads: installer("a", "b"), Removed: []string{"26.1106.51428"}, Fields: []plugin.FieldChange{field("pkginfo.installed_size", "100", "120")}},
			"woodstar: 26.1106.51428 → 26.1111.21308\n  pkginfo.installed_size (KiB): 100 → 120\n  upload installer: app.pkg\n    digest: a → b\n  prune package 26.1106.51428\n",
		},
		"new bytes at the same version": {
			engine.Publication{Destination: "woodstar", Version: "25.10.26", Previous: "25.10.26", Uploads: installer("a", "b"), Fields: []plugin.FieldChange{field("pkginfo.installer_item_size", "1", "2")}},
			"woodstar: 25.10.26 (same version)\n  pkginfo.installer_item_size (KiB): 1 → 2\n  upload installer: app.pkg\n    digest: a → b\n",
		},
		"bytes the destination lost": {
			engine.Publication{Destination: "munki", Version: "1.0", Previous: "1.0", Uploads: installer("a", "a")},
			"munki: 1.0 (same version)\n  upload installer: app.pkg\n    digest: a\n",
		},
		"new software shows initial values": {
			engine.Publication{Destination: "woodstar", Version: "1.9.10", Uploads: installer("", "b"), Origins: map[string]string{"pkginfo.category": "explicit", "pkginfo.installed_size": "artifact.installed_size"}, Fields: []plugin.FieldChange{field("pkginfo.category", "", `"Productivity"`), field("pkginfo.installed_size", "", "120")}},
			"woodstar: new 1.9.10\n  pkginfo.category: Productivity\n  pkginfo.installed_size (KiB): 120\n  upload installer: app.pkg\n    digest: b\n",
		},
		"retention beyond the replaced version": {
			engine.Publication{Destination: "woodstar", Version: "7.43.2", Previous: "7.43.2", Removed: []string{"7.41.0", "7.42.0"}},
			"woodstar: 7.43.2\n  prune packages 7.41.0, 7.42.0\n",
		},
		"a field change beneath its headline": {
			engine.Publication{Destination: "intune", Version: "7.3", Previous: "7.3", Fields: []plugin.FieldChange{field("description", `"Old"`, `"New"`)}},
			"intune: 7.3\n  description: Old → New\n",
		},
		"content fields when nothing else explains the change": {
			engine.Publication{Destination: "woodstar", Version: "157.0", Previous: "157.0", Fields: []plugin.FieldChange{field("pkginfo.installs", `[{"path":"/Applications/App.app","CFBundleVersion":"1"}]`, `[{"path":"/Applications/App.app","CFBundleVersion":"2"}]`)}},
			"woodstar: 157.0\n  pkginfo.installs:\n    /Applications/App.app:\n      CFBundleVersion: 1 → 2\n",
		},
		"failure": {
			engine.Publication{Destination: "jamf", Error: "401 Unauthorized\nthe client secret was rejected"},
			"jamf: failed\n  401 Unauthorized\n  the client secret was rejected\n",
		},
		"version reached before a later failure": {
			engine.Publication{Destination: "woodstar", Status: engine.StatusFailed, Previous: "1.0", Version: "2.0", Error: "targets rejected"},
			"woodstar: failed\n  targets rejected\n  1.0 → 2.0\n",
		},
		"private publication failed after an upload": {
			engine.Publication{Destination: "woodstar", Status: engine.StatusFailed, Withheld: &engine.WithheldChanges{Uploads: 1}, Error: "targets rejected"},
			"woodstar: failed\n  targets rejected\n  updated (values withheld, 1 upload)\n",
		},
		"destination without versions": {
			engine.Publication{Destination: "custom", Fields: []plugin.FieldChange{field("config", `{}`, `{"a":1}`)}},
			"custom: updated\n  config.a: (absent) → 1\n",
		},
	} {
		if got := plain([]Row{PublicationRow(test.publication, true)}); got != test.want {
			t.Errorf("%s: got %q want %q", name, got, test.want)
		}
	}
	details := plain([]Row{PublicationRow(engine.Publication{Destination: "woodstar", Version: "2", Previous: "1", Uploads: installer(strings.Repeat("a", 64), strings.Repeat("b", 64)), Fields: []plugin.FieldChange{field("pkginfo.installed_size", "100", "120")}}, true)})
	if !strings.Contains(details, "pkginfo.installed_size (KiB): 100 → 120") || !strings.Contains(details, "digest: aaaaaaaaaaaa… → bbbbbbbbbbbb…") {
		t.Errorf("details hide content fields or digests:\n%s", details)
	}
}

func TestSummaryCountsResourcesInOneGrammar(t *testing.T) {
	for _, test := range []struct {
		method  string
		summary engine.Summary
		want    string
	}{
		{"update", engine.Summary{Resources: 103, Changed: 1, Unchanged: 102}, "103 resources: 1 updated, 102 unchanged."},
		{"apply", engine.Summary{Resources: 103, Changed: 8, Unchanged: 95, Removed: 7}, "103 resources: 8 published, 95 unchanged; 7 packages pruned."},
		{"plan", engine.Summary{Resources: 103, Changed: 4, Unchanged: 98, Failed: 1}, "103 resources: 4 to publish, 98 unchanged, 1 failed."},
		{"update", engine.Summary{Resources: 103, Changed: 7, Unchanged: 94, Failed: 1, Blocked: 1}, "103 resources: 7 updated, 94 unchanged, 1 failed, 1 blocked."},
		{"prepare", engine.Summary{Resources: 103, Changed: 4, Unchanged: 99}, "103 resources: 4 prepared, 99 cached."},
		{"apply", engine.Summary{Resources: 103, Changed: 3, Unchanged: 40, NotReached: 60}, "103 resources: 3 published, 40 unchanged, 60 not reached."},
	} {
		if got := Summary(test.method, test.summary).String(); got != test.want {
			t.Errorf("%s: got %q want %q", test.method, got, test.want)
		}
	}
}

func TestPublicationFoldsOnlyMatchingDerivedAppVersions(t *testing.T) {
	const name = "pkginfo.installs"
	field := plugin.FieldChange{Field: name,
		Before: json.RawMessage(`[{"path":"/App.app","CFBundleShortVersionString":"1","CFBundleVersion":"1"}]`),
		After:  json.RawMessage(`[{"path":"/App.app","CFBundleShortVersionString":"2","CFBundleVersion":"2"}]`),
	}
	p := engine.Publication{
		Destination: "woodstar", Previous: "1", Version: "2", Removed: []string{"1"},
		Origins: map[string]string{name: "app.installed_path"}, Fields: []plugin.FieldChange{field},
	}
	text := func(verbose bool) string { return plain([]Row{PublicationRow(p, verbose)}) }
	if got := text(false); got != "woodstar: 1 → 2\n  prune package 1\n" {
		t.Errorf("repeated the headline or lost the prune:\n%s", got)
	}
	if got := text(true); !strings.Contains(got, "CFBundleVersion: 1 → 2") {
		t.Errorf("verbose lost the detection change:\n%s", got)
	}
	p.Origins[name] = "explicit"
	if got := text(false); !strings.Contains(got, name) {
		t.Errorf("explicit detection hidden:\n%s", got)
	}
	p.Origins[name] = "app.installed_path"
	for _, after := range []string{
		`[{"path":"/App.app","CFBundleShortVersionString":"2","CFBundleVersion":"42"}]`,
		`[{"path":"/Moved.app","CFBundleShortVersionString":"2","CFBundleVersion":"2"}]`,
		`[{"path":"/App.app","CFBundleShortVersionString":"2"}]`,
	} {
		p.Fields[0].After = json.RawMessage(after)
		if got := text(false); !strings.Contains(got, name) {
			t.Errorf("independent detection change hidden for %s:\n%s", after, got)
		}
	}
}

func TestPublicationDetailsKeepDecisionsVisible(t *testing.T) {
	p := engine.Publication{
		Destination: "repo", Version: "2", Repairs: []string{"catalog testing"}, Removed: []string{"0.5"},
		Fields: []plugin.FieldChange{
			{Field: "pkginfo.name", After: json.RawMessage(`"Example"`)},
			{Field: "pkginfo.category", After: json.RawMessage(`"Utilities"`)},
			{Field: "pkginfo.display_name", After: json.RawMessage(`"Example App"`)},
			{Field: "scope", After: json.RawMessage(`"Staff"`)},
		},
		Origins: map[string]string{"pkginfo.name": "software.name", "pkginfo.category": "explicit", "pkginfo.display_name": "expression"},
	}
	text := func(verbose bool) string { return plain([]Row{PublicationRow(p, verbose)}) }
	short := text(false)
	if strings.Contains(short, "pkginfo.name") || strings.Contains(short, "rebuild") {
		t.Errorf("routine details: %s", short)
	}
	for _, want := range []string{"Utilities", "Example App", "Staff", "prune package 0.5"} {
		if !strings.Contains(short, want) {
			t.Errorf("missing %q: %s", want, short)
		}
	}
	if full := text(true); !strings.Contains(full, "pkginfo.name: Example") || !strings.Contains(full, "rebuild catalog testing") {
		t.Errorf("verbose: %s", full)
	}
	p.Previous = "2"
	if same := text(false); !strings.Contains(same, "pkginfo.name: Example") || !strings.Contains(same, "rebuild catalog testing") {
		t.Errorf("same version: %s", same)
	}
	p.Previous, p.Error = "", "write failed"
	if failed := text(false); !strings.Contains(failed, "pkginfo.name: Example") || !strings.Contains(failed, "rebuild catalog testing") {
		t.Errorf("partial: %s", failed)
	}
}
