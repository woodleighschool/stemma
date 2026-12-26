package munkirepo_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/woodleighschool/stemma/internal/munkirepo"
	"github.com/woodleighschool/stemma/internal/testutil/testevidence"
	"github.com/woodleighschool/stemma/plugin"
)

func TestRetentionPreservesManifestPinsAndSharedInstallerReferences(t *testing.T) {
	root, request := repositoryRequest(t, "Editor.pkg", `{}`)
	paths := map[string]string{}
	publish := func(version string) {
		data := []byte("synthetic installer " + version)
		digest := sha256.Sum256(data)
		if err := os.WriteFile(request.Artifact.Path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		request.Artifact.Version, request.Artifact.SHA256, request.Artifact.Size = version, hex.EncodeToString(digest[:]), int64(len(data))
		paths[version] = apply(t, root, &request)
	}
	for _, version := range []string{"0.5", "1", "2", "3"} {
		publish(version)
	}
	pinned := readNative[map[string]any](t, paths["1"])
	writeNative(t, filepath.Join(root, "manifests", "client"), map[string]any{"optional_uninstalls": []string{"App--0.5"}, "conditional_items": []any{map[string]any{"condition": "true == true", "managed_installs": []string{"App-1"}}}})
	shared := readNative[map[string]any](t, paths["2"])
	writeNative(t, filepath.Join(root, "pkgsinfo", "foreign.plist"), map[string]any{"name": "Foreign", "version": "1", "installer_item_location": shared["installer_item_location"]})
	request.Metadata = json.RawMessage(`{"retention":{"keep":2},"pkginfo":{}}`)
	publish("4")
	for _, version := range []string{"0.5", "1"} {
		if _, err := os.Stat(paths[version]); err != nil {
			t.Fatalf("pinned publication %s was pruned", version)
		}
	}
	if _, err := os.Stat(paths["2"]); !os.IsNotExist(err) {
		t.Fatal("unreferenced old publication was retained")
	}
	for _, document := range []map[string]any{pinned, shared} {
		location := document["installer_item_location"].(string)
		if _, err := os.Stat(filepath.Join(root, "pkgs", filepath.FromSlash(location))); err != nil {
			t.Fatal("referenced installer bytes were pruned")
		}
	}
	for _, version := range []string{"3", "4"} {
		if _, err := os.Stat(paths[version]); err != nil {
			t.Fatal("recent publication was pruned")
		}
	}
	assertConverged(t, request)
}

func TestRetentionPlansWithoutWritingAndCoversTheWholeFamily(t *testing.T) {
	root, request := repositoryRequest(t, "App.pkg", `{}`)
	// The family is whatever the repository holds for the name, including
	// versions another tool imported, ordered as Munki orders versions.
	imported := map[string]string{}
	for _, version := range []string{"0.9", "0.10"} {
		imported[version] = filepath.Join(root, "pkgsinfo", "apps", "App-"+version+".plist")
		writeNative(t, imported[version], map[string]any{"name": "App", "version": version, "catalogs": []string{"testing"}, "installer_item_location": "apps/App-" + version + ".pkg"})
		if err := os.MkdirAll(filepath.Join(root, "pkgs", "apps"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "pkgs", "apps", "App-"+version+".pkg"), []byte(version), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeNative(t, filepath.Join(root, "manifests", "site_default"), map[string]any{"managed_installs": []string{"App"}})
	request.Metadata = json.RawMessage(`{"retention":{"keep":2},"pkginfo":{}}`)
	request.Method = "plan"
	response, err := munkirepo.Handle(t.Context(), request)
	if err != nil {
		t.Fatal(err)
	}
	if response.Previous != "0.10" || !slices.Equal(response.Removed, []string{"0.9"}) {
		t.Fatalf("planned publication replaces %q and removes %v", response.Previous, response.Removed)
	}
	if _, err := os.Stat(imported["0.9"]); err != nil {
		t.Fatal("plan deleted a publication")
	}
	apply(t, root, &request)
	if _, err := os.Stat(imported["0.9"]); !os.IsNotExist(err) {
		t.Fatal("the oldest version outlived retention")
	}
	if _, err := os.Stat(filepath.Join(root, "pkgs", "apps", "App-0.9.pkg")); !os.IsNotExist(err) {
		t.Fatal("the pruned version kept its unreferenced installer")
	}
	if _, err := os.Stat(imported["0.10"]); err != nil {
		t.Fatal("a manifest naming the item held no version, yet the newer version was pruned")
	}
	assertConverged(t, request)
}

func TestRetentionPreservesBareReferencesWithDifferentAvailability(t *testing.T) {
	for _, test := range []struct {
		field  string
		before any
		after  any
	}{
		{"catalogs", []string{"production"}, []string{"testing"}},
		{"supported_architectures", []string{"arm64"}, nil},
		{"minimum_os_version", "12.0", "13.0"},
		{"maximum_os_version", "14.0", "15.0"},
		{"minimum_munki_version", "6.0", "7.0"},
		{"installable_condition", "machine_type == 'laptop'", "machine_type == 'desktop'"},
	} {
		t.Run(test.field, func(t *testing.T) {
			root, request := repositoryRequest(t, "App.pkg", `{}`)
			request.Metadata, _ = json.Marshal(map[string]any{"pkginfo": map[string]any{test.field: test.before}})
			first := apply(t, root, &request)
			catalog := "testing"
			if test.field == "catalogs" {
				catalog = "production"
			}
			writeNative(t, filepath.Join(root, "manifests", "client"), map[string]any{"catalogs": []string{catalog}, "managed_installs": []string{"App"}})
			metadata := map[string]any{}
			if test.after != nil {
				metadata[test.field] = test.after
			}
			request.Metadata, _ = json.Marshal(map[string]any{"retention": map[string]int{"keep": 1}, "pkginfo": metadata})
			request.Artifact.Version = "2"
			for _, method := range []string{"plan", "apply"} {
				request.Method = method
				response, err := munkirepo.Handle(t.Context(), request)
				if err != nil {
					t.Fatal(err)
				}
				if len(response.Removed) != 0 {
					t.Fatalf("%s prunes a referenced publication with different %s", method, test.field)
				}
			}
			if _, err := os.Stat(first); err != nil {
				t.Fatalf("referenced publication removed: %v", err)
			}
		})
	}
}

func TestDisappearingDerivedMetadataIsCleared(t *testing.T) {
	root, request := repositoryRequest(t, "App.pkg", `{}`)
	app := plugin.Subject{ID: "Payload/App.app", Kind: "app", InstalledPath: "/Applications/App.app", App: &plugin.AppFacts{BundleID: "example.app", Version: "1", MinimumOS: "13.0"}}
	request.Artifact.Facts = plugin.Facts{Subjects: []plugin.Subject{app}}
	request.MinimumOS = &plugin.MinimumOS{Version: "13.0", Origin: "app.minimum_os"}
	selectApplication(&request, app)
	file := apply(t, root, &request)
	if readNative[map[string]any](t, file)["minimum_os_version"] != "13.0" {
		t.Fatal("application minimum OS was not derived")
	}
	app.App.MinimumOS = ""
	request.MinimumOS = nil
	selectApplication(&request, app)
	apply(t, root, &request)
	if value, exists := readNative[map[string]any](t, file)["minimum_os_version"]; exists {
		t.Fatalf("retained stale derived field: %#v", value)
	}
}

func TestInstallerFormatChangeClearsInapplicableDerivedFields(t *testing.T) {
	root, request := repositoryRequest(t, "App.pkg", `{}`)
	pkg := plugin.Facts{Subjects: []plugin.Subject{
		{Kind: "package", Package: &plugin.PackageFacts{Identifier: "example.app", Version: "1", HasPayload: true, InstalledSize: 20}},
		{Kind: "installer", Installer: &plugin.InstallerFacts{RestartAction: "RequireRestart"}},
	}}
	request.Artifact.Facts = pkg
	file := apply(t, root, &request)
	request.Artifact.Filename, request.Artifact.Format = "App.dmg", "dmg"
	app := plugin.Subject{ID: "App.app", Kind: "app", Path: "App.app", InstalledPath: "/Applications/App.app", App: &plugin.AppFacts{BundleID: "example.app", Version: "1"}}
	request.Artifact.Facts = plugin.Facts{Subjects: []plugin.Subject{app}}
	selectApplication(&request, app)
	apply(t, root, &request)
	document := readNative[map[string]any](t, file)
	for _, field := range []string{"receipts", "installed_size", "RestartAction"} {
		if _, exists := document[field]; exists {
			t.Fatalf("DMG retained PKG-derived %s", field)
		}
	}
	if document["items_to_copy"] == nil || document["uninstall_method"] != "remove_copied_items" {
		t.Fatalf("DMG copy and removal metadata: %#v", document)
	}
	request.Artifact.Filename, request.Artifact.Format, request.Artifact.Facts, request.Artifact.Evidence = "App.pkg", "pkg", pkg, nil
	apply(t, root, &request)
	document = readNative[map[string]any](t, file)
	for _, field := range []string{"items_to_copy", "items_to_remove", "installs"} {
		if _, exists := document[field]; exists {
			t.Fatalf("PKG retained DMG-derived %s", field)
		}
	}
	if document["receipts"] == nil || document["uninstall_method"] != "removepackages" {
		t.Fatalf("PKG receipt and removal metadata: %#v", document)
	}
	assertConverged(t, request)
}

// selectApplication records the application a MacSoftware preparation selected.
func selectApplication(request *plugin.ReconcileRequest[munkirepo.Config], app plugin.Subject) {
	data, _ := json.Marshal(app)
	request.Artifact.Evidence = map[string]json.RawMessage{"macos": testevidence.MacOS(data)}
}

func TestRetentionRejectsUnreadableReferenceDocuments(t *testing.T) {
	for _, kind := range []string{"symlink", "directory_symlink", "oversized"} {
		t.Run(kind, func(t *testing.T) {
			root, request := repositoryRequest(t, "App.pkg", `{}`)
			first := apply(t, root, &request)
			request.Artifact.Version = "2"
			apply(t, root, &request)
			filename := filepath.Join(root, "manifests", "client")
			if err := os.MkdirAll(filepath.Dir(filename), 0o700); err != nil {
				t.Fatal(err)
			}
			switch kind {
			case "directory_symlink":
				if err := os.Remove(filepath.Dir(filename)); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(t.TempDir(), filepath.Dir(filename)); err != nil {
					t.Fatal(err)
				}
			case "symlink":
				if err := os.Symlink(first, filename); err != nil {
					t.Fatal(err)
				}
			case "oversized":
				file, err := os.Create(filename)
				if err != nil {
					t.Fatal(err)
				}
				err = file.Truncate((32 << 20) + 1)
				closeErr := file.Close()
				if err != nil || closeErr != nil {
					t.Fatalf("create oversized document: %v, %v", err, closeErr)
				}
			}
			request.Metadata = json.RawMessage(`{"retention":{"keep":1},"pkginfo":{}}`)
			request.Method = "plan"
			_, err := munkirepo.Handle(t.Context(), request)
			want := "symlink"
			if kind == "oversized" {
				want = "read limit"
			}
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("unsafe reference document: %v", err)
			}
			if _, err := os.Stat(first); err != nil {
				t.Fatalf("old publication removed: %v", err)
			}
		})
	}
}

func TestRetentionKeepsPendingPeerDependencies(t *testing.T) {
	root, request := repositoryRequest(t, "App.pkg", `{"name":"Native"}`)
	path := apply(t, root, &request)
	request.Artifact.Version = "2"
	request.Metadata = json.RawMessage(`{"retention":{"keep":1},"pkginfo":{"name":"Native"}}`)
	targets := map[string]json.RawMessage{
		"stemma/v1alpha1/MacSoftware/App":   json.RawMessage(`{"pkginfo":{"name":"Native"}}`),
		"stemma/v1alpha1/MacSoftware/alias": json.RawMessage(`{"pkginfo":{"name":"Native"}}`),
	}
	for _, metadata := range []string{
		`{"pkginfo":{"requires":[{"resource":{"kind":"MacSoftware","name":"alias"},"version":"1"}]}}`,
		`{"pkginfo":{"requires":[{"resource":{"kind":"MacSoftware","name":"unknown"},"version":"1"}]}}`,
		`{"pkginfo":{"requires":[{"resource":{"kind":"MacSoftware","name":"App"},"version":"1"}]}}`,
		`{"pkginfo":{"update_for":["Native--1"]}}`,
		`{"pkginfo":{"requires":["Native-1"]}}`,
		`{"pkginfo":{"requires":["{{ facts.bundle.name }}"]}}`,
	} {
		request.Pins = []plugin.RetentionPin{{Metadata: json.RawMessage(metadata), Targets: targets}}
		for _, method := range []string{"plan", "apply"} {
			request.Method = method
			response, err := munkirepo.Handle(t.Context(), request)
			if err != nil || len(response.Removed) != 0 {
				t.Fatalf("%s pending %s: removed %v, %v", method, metadata, response.Removed, err)
			}
		}
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	request.Pins = nil
	request.Method = "plan"
	response, err := munkirepo.Handle(t.Context(), request)
	if err != nil || !slices.Equal(response.Removed, []string{"1"}) {
		t.Fatalf("released pin: %v, %v", response.Removed, err)
	}
}

func TestRetentionUsesOneViewOfReferences(t *testing.T) {
	for name, tc := range map[string]struct {
		current  string
		requires string
		want     []string
	}{
		"version retired this run still pins": {"3", `{}`, []string{"2"}},
		"current version releases pin":        {"2", `{"requires":[]}`, []string{"1"}},
		"current version keeps pin":           {"2", `{}`, nil},
	} {
		t.Run(name, func(t *testing.T) {
			root, request := repositoryRequest(t, "App.pkg", `{}`)
			first := apply(t, root, &request)
			request.Artifact.Version = "2"
			request.Metadata = nativeMetadata(`{"requires":["App--1"]}`)
			apply(t, root, &request)
			request.Artifact.Version = tc.current
			request.Metadata = json.RawMessage(`{"retention":{"keep":1},"pkginfo":` + tc.requires + `}`)
			for _, method := range []string{"plan", "apply"} {
				request.Method = method
				response, err := munkirepo.Handle(t.Context(), request)
				if err != nil || !slices.Equal(response.Removed, tc.want) {
					t.Errorf("%s: %v, want %v, %v", method, response.Removed, tc.want, err)
				}
				if method == "apply" && len(tc.want) > 0 && !slices.Contains(response.Repairs, "catalog all") {
					t.Error("missing catalog rebuild")
				}
			}
			if _, err := os.Stat(first); os.IsNotExist(err) != slices.Contains(tc.want, "1") {
				t.Fatalf("v1: %v", err)
			}
		})
	}
}

func TestRetentionReadsServedCatalogReferences(t *testing.T) {
	root, request := repositoryRequest(t, "App.pkg", `{}`)
	first := apply(t, root, &request)
	writeNative(t, filepath.Join(root, "catalogs", "external"), []map[string]any{{"name": "Consumer", "version": "3", "requires": []string{"App--1"}}})
	request.Artifact.Version = "2"
	request.Metadata = json.RawMessage(`{"retention":{"keep":1},"pkginfo":{}}`)
	for _, method := range []string{"plan", "apply"} {
		request.Method = method
		response, err := munkirepo.Handle(t.Context(), request)
		if err != nil || len(response.Removed) != 0 {
			t.Fatalf("%s: removed %v, %v", method, response.Removed, err)
		}
	}
	if _, err := os.Stat(first); err != nil {
		t.Fatal(err)
	}
}

func TestRetentionConfinesInstallerCleanup(t *testing.T) {
	for _, scenario := range []string{"shared spelling", "linked directory", "linked package root", "local directory alias"} {
		t.Run(scenario, func(t *testing.T) {
			root, request := repositoryRequest(t, "App.pkg", `{}`)
			request.Artifact.Version = "2"
			apply(t, root, &request)
			pkgs := filepath.Join(root, "pkgs")
			archive := filepath.Join(pkgs, "archive")
			if scenario == "linked package root" {
				old := filepath.Join(root, "outside")
				if err := os.Rename(pkgs, old); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(old, pkgs); err != nil {
					t.Fatal(err)
				}
				archive = filepath.Join(old, "archive")
			}
			if scenario == "linked directory" {
				archive = t.TempDir()
				if err := os.Symlink(archive, filepath.Join(pkgs, "archive")); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.MkdirAll(archive, 0700); err != nil {
				t.Fatal(err)
			}
			installer := filepath.Join(archive, "Old.pkg")
			if err := os.WriteFile(installer, []byte("shared"), 0600); err != nil {
				t.Fatal(err)
			}
			writeNative(t, filepath.Join(root, "pkgsinfo", "old.plist"), map[string]any{"name": "App", "version": "1", "installer_item_location": "archive/Old.pkg"})
			shared := scenario == "shared spelling" || scenario == "local directory alias"
			if shared {
				location := "archive/./Old.pkg"
				if scenario == "local directory alias" {
					if err := os.Symlink("archive", filepath.Join(pkgs, "alias")); err != nil {
						t.Fatal(err)
					}
					location = "alias/Old.pkg"
				}
				writeNative(t, filepath.Join(root, "pkgsinfo", "shared.plist"), map[string]any{"name": "Another", "version": "1", "installer_item_location": location})
			}
			request.Metadata = json.RawMessage(`{"retention":{"keep":1},"pkginfo":{}}`)
			if !shared {
				request.Method = "plan"
				if _, err := munkirepo.Handle(t.Context(), request); err == nil {
					t.Error("plan accepted unsafe directory")
				}
				request.Method = "apply"
			}
			response, err := munkirepo.Handle(t.Context(), request)
			if !shared && (len(response.Removed) != 0 || len(response.Repairs) != 0) {
				t.Errorf("changed repository before rejecting path: %+v", response)
			}
			if shared && (err != nil || !slices.Equal(response.Removed, []string{"1"})) {
				t.Errorf("prune: %v, %v", response.Removed, err)
			}
			if !shared && err == nil {
				t.Error("unsafe installer directory accepted")
			}
			if data, err := os.ReadFile(installer); err != nil || string(data) != "shared" {
				t.Fatalf("lost installer: %v", err)
			}
		})
	}
}

func TestRetentionReportsCatalogWritesIfRemovalFails(t *testing.T) {
	root, request := repositoryRequest(t, "App.pkg", `{}`)
	old := apply(t, root, &request)
	request.Artifact.Version = "2"
	apply(t, root, &request)
	readonly := filepath.Join(root, "pkgsinfo", "readonly")
	if err := os.Mkdir(readonly, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(old, filepath.Join(readonly, "old.plist")); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(readonly, 0500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(readonly, 0700) })
	if f, err := os.CreateTemp(readonly, "check"); err == nil {
		_ = f.Close()
		t.Skip("filesystem permits writes to read-only directories")
	}
	request.Metadata = json.RawMessage(`{"retention":{"keep":1},"pkginfo":{}}`)
	response, err := munkirepo.Handle(t.Context(), request)
	if err == nil || len(response.Removed) != 0 || !slices.Equal(response.Repairs, []string{"catalog all", "catalog testing"}) {
		t.Fatalf("partial result: repairs %v, removed %v, err %v", response.Repairs, response.Removed, err)
	}
	if err := os.Chmod(readonly, 0700); err != nil {
		t.Fatal(err)
	}
	response, err = munkirepo.Handle(t.Context(), request)
	if err != nil || !slices.Equal(response.Removed, []string{"1"}) || len(response.Repairs) > 0 {
		t.Fatalf("retry: repairs %v, removed %v, err %v", response.Repairs, response.Removed, err)
	}
	assertConverged(t, request)
}

func TestPublicationRejectsSharedOrRedirectedInstallerWrites(t *testing.T) {
	for _, scenario := range []string{"shared spelling", "linked directory"} {
		t.Run(scenario, func(t *testing.T) {
			root, request := repositoryRequest(t, "App.pkg", `{}`)
			current := apply(t, root, &request)
			item := readNative[map[string]any](t, current)
			archive := filepath.Join(root, "pkgs", "archive")
			if scenario == "linked directory" {
				archive = t.TempDir()
				if err := os.Symlink(archive, filepath.Join(root, "pkgs", "archive")); err != nil {
					t.Fatal(err)
				}
			} else {
				if err := os.Mkdir(archive, 0700); err != nil {
					t.Fatal(err)
				}
				writeNative(t, filepath.Join(root, "pkgsinfo", "other"), map[string]any{"name": "Another", "version": "1", "uninstaller_item_location": "archive/./App.pkg"})
			}
			path := filepath.Join(archive, "App.pkg")
			if err := os.WriteFile(path, []byte("other"), 0600); err != nil {
				t.Fatal(err)
			}
			item["installer_item_location"] = "archive/App.pkg"
			writeNative(t, current, item)
			for _, method := range []string{"plan", "apply"} {
				request.Method = method
				if _, err := munkirepo.Handle(t.Context(), request); err == nil {
					t.Errorf("%s accepted unsafe installer", method)
				}
			}
			if data, err := os.ReadFile(path); err != nil || string(data) != "other" {
				t.Fatalf("replaced installer: %v", err)
			}
		})
	}
}
