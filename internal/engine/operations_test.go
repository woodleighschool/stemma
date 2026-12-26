package engine

import (
	"archive/tar"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/klauspost/compress/zstd"
	"github.com/opencontainers/go-digest"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"github.com/woodleighschool/stemma/internal/config"
	"github.com/woodleighschool/stemma/internal/macpkg"
	"github.com/woodleighschool/stemma/internal/plugins"
	"github.com/woodleighschool/stemma/internal/testutil/testproject"

	"github.com/woodleighschool/stemma/internal/cas"

	"github.com/woodleighschool/stemma/internal/lock"
	"github.com/woodleighschool/stemma/plugin"
)

func TestBuiltinPreparationUsesOperationVersion(t *testing.T) {
	store, err := cas.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	input, err := store.Import(t.Context(), strings.NewReader("managed settings\n"), "")
	if err != nil {
		t.Fatal(err)
	}
	spec := macpkg.Spec{
		Package: macpkg.Package{Identifier: "org.example.settings", Version: "1.0"},
		Payload: map[string]macpkg.Entry{"/Library/Example/settings.txt": {Input: "settings"}},
	}
	plan := resourcePlan{
		Resource:  config.Resource{APIVersion: "stemma/v1alpha1", Kind: "BuildMacPkg", Metadata: config.Metadata{Name: "settings"}},
		Operation: "build.mac.pkg",
		Config:    schemaJSON(spec),
	}
	inputs := map[string]Prepared{"settings": {Payload: input, Filename: "settings.txt", Mode: 0o644}}
	// Seed the cache with the resource owner's version, independently of the
	// executable and the other operations composed into it.
	previous := &operations{registry: plugin.New("stemma", "fixture"), identity: map[string]string{}}
	if err := registerKinds(previous); err != nil {
		t.Fatal(err)
	}
	first, err := prepareResource(t.Context(), store, previous, plan, inputs, t.TempDir(), "")
	if err != nil || first["installer"].Cached {
		t.Fatalf("initial preparation cached=%v: %v", first["installer"].Cached, err)
	}
	for _, test := range []struct {
		name, operation string
		input, config   bool
		cached          bool
	}{
		{name: "same operation version", cached: true},
		{name: "unrelated resource version", operation: "software.windows", cached: true},
		{name: "destination version", operation: "munki", cached: true},
		{name: "package implementation", operation: "build.mac.pkg"},
		{name: "input content", input: true},
		{name: "package config", config: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			ops, err := builtins(nil)
			if err != nil {
				t.Fatal(err)
			}
			if test.operation != "" {
				ops.identity[test.operation] += "/next"
			}
			plan, spec := plan, spec
			inputs := map[string]Prepared{"settings": inputs["settings"]}
			if test.input {
				ref, err := store.Import(t.Context(), strings.NewReader("updated managed settings\n"), "")
				if err != nil {
					t.Fatal(err)
				}
				input := inputs["settings"]
				input.Payload = ref
				inputs["settings"] = input
			}
			if test.config {
				spec.Package.Version = "2.0"
				plan.Config = schemaJSON(spec)
			}
			outputs, err := prepareResource(t.Context(), store, ops, plan, inputs, t.TempDir(), "")
			if err != nil || outputs["installer"].Cached != test.cached {
				t.Fatalf("preparation cached=%v, want %v: %v", outputs["installer"].Cached, test.cached, err)
			}
			installer := outputs["installer"]
			if installer.Version != spec.Package.Version {
				t.Fatalf("package version=%q, want %q", installer.Version, spec.Package.Version)
			}
			if test.cached && installer.Payload != first["installer"].Payload {
				t.Fatal("cached preparation changed package content")
			}
			if (test.input || test.config) && installer.Payload == first["installer"].Payload {
				t.Fatal("changed inputs or config reused old package content")
			}
		})
	}
}

func TestExternalResolverEvidenceFeedsNativeMetadata(t *testing.T) {
	root := t.TempDir()
	pluginDir := filepath.Join(root, "local-plugin")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(pluginDir, "plugin")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	writeEchoPlugin(t, binary)
	payload, err := os.ReadFile("../apple/testdata/fixture.pkg")
	if err != nil {
		t.Fatal(err)
	}
	var version, revision atomic.Value
	version.Store("1.2")
	revision.Store("first")
	var downloads atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			downloads.Add(1)
		}
		w.Header().Set("X-Fixture-Version", version.Load().(string))
		w.Header().Set("X-Fixture-Revision", revision.Load().(string))
		_, _ = w.Write(payload)
	}))
	t.Cleanup(server.Close)
	filename := filepath.Join(root, "stemma.yaml")
	testproject.Write(t, filename, fmt.Sprintf(`apiVersion: stemma/v1alpha1
kind: Project
metadata: {name: evidence}
spec:
  imports: ['*.software.yaml']
  plugins:
    provider: {path: local-plugin}
  destinations:
    repo: {operation: munki, config: {path: repo}}
---
apiVersion: stemma/v1alpha1
kind: MacSoftware
metadata: {name: fixture}
spec:
  source: {resolver: echo.download, url: %s/vendor.pkg}
  destinations:
    repo:
      pkginfo:
        version: "{{ evidence.vendor.version }}"
`, server.URL))
	wantVersion := "1.2"
	validated := false
	opts := Options{ConfigPath: filename, CacheDir: t.TempDir(), Method: "prepare", Handlers: map[string]reconcileHandler{
		"munki": func(_ context.Context, request plugin.ReconcileRequest[json.RawMessage]) (plugin.ReconcileResponse, error) {
			if request.Prepared {
				var metadata struct {
					Pkginfo struct {
						Version string `json:"version"`
					} `json:"pkginfo"`
				}
				if err := json.Unmarshal(request.Metadata, &metadata); err != nil {
					t.Fatal(err)
				}
				if metadata.Pkginfo.Version != wantVersion {
					t.Fatalf("destination version %q, want reviewed evidence %q", metadata.Pkginfo.Version, wantVersion)
				}
				validated = true
			}
			return plugin.ReconcileResponse{}, nil
		},
	}}
	run := func() ResourceReport {
		t.Helper()
		validated = false
		report, err := Run(t.Context(), opts)
		if err != nil {
			t.Fatal(err)
		}
		if len(report.Resources) != 1 || !validated {
			t.Fatalf("resolver evidence did not reach destination validation: %+v", report)
		}
		return report.Resources[0]
	}
	update := func() {
		t.Helper()
		if _, err := Run(t.Context(), Options{ConfigPath: filename, CacheDir: opts.CacheDir, Method: "update"}); err != nil {
			t.Fatal(err)
		}
	}
	update()
	locked, err := lock.Load(root)
	if err != nil || locked.Inputs["stemma/v1alpha1/MacSoftware/fixture"]["source"].Version != "1.2" {
		t.Fatalf("resolver version was not reviewed: %+v %v", locked, err)
	}
	first := run()
	installer := first.Artifacts["installer"]
	if got := string(installer.Evidence["vendor"]); got != `{"version":"1.2"}` {
		t.Fatalf("MacSoftware dropped resolver evidence: %s", got)
	}
	version.Store("2.0")
	opts.Lock = lock.Options{Offline: true}
	if warm := run(); !reused(warm) || downloads.Load() != 1 {
		t.Fatal("warm offline preparation did not reuse reviewed evidence")
	}
	if err := os.RemoveAll(opts.CacheDir); err != nil {
		t.Fatal(err)
	}
	opts.Lock.Offline = false
	if cold := run(); reused(cold) || downloads.Load() != 2 || cold.Artifacts["installer"].InputsHash != installer.InputsHash {
		t.Fatal("cold fetch changed reviewed preparation inputs")
	}
	wantVersion = "2.0"
	update()
	refreshed := run()
	updated := refreshed.Artifacts["installer"]
	if reused(refreshed) || updated.InputsHash == installer.InputsHash || updated.Payload != installer.Payload {
		t.Fatal("evidence refresh did not invalidate preparation while retaining byte identity")
	}
	revision.Store("second")
	update()
	if observed := run(); !reused(observed) || observed.Artifacts["installer"].InputsHash != updated.InputsHash {
		t.Fatal("private observation change invalidated preparation")
	}
}

func TestExternalResolverBuilderAndNativeDestination(t *testing.T) {
	for _, transport := range []string{"image", "path"} {
		t.Run(transport, func(t *testing.T) {
			root := t.TempDir()
			binary := filepath.Join(root, "echo")
			writeEchoPlugin(t, binary)
			payload, err := os.ReadFile("../apple/testdata/fixture.pkg")
			if err != nil {
				t.Fatal(err)
			}
			var served atomic.Value
			served.Store(payload)
			var downloads atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodGet {
					downloads.Add(1)
				}
				_, _ = w.Write(served.Load().([]byte))
			}))
			defer server.Close()
			manifest := fmt.Sprintf(`apiVersion: stemma/v1alpha1
kind: Project
metadata:
  name: operations
spec:
  plugins:
    provider:
      image: registry.example/plugins/echo:v1
  destinations:
    local:
      operation: munki
      config:
        path: repo
  imports:
    - '*.software.yaml'
---
apiVersion: example.test/v1
kind: ExternalInstaller
metadata:
  name: fixture-builder
spec:
  source:
    resolver: echo.download
    url: %s/vendor.pkg
---
apiVersion: stemma/v1alpha1
kind: MacSoftware
metadata:
  name: fixture
spec:
  source:
    resource:
      apiVersion: example.test/v1
      kind: ExternalInstaller
      name: fixture-builder
      output: installer
  destinations:
    local:
      pkginfo:
        description: original
`, server.URL)
			filename := filepath.Join(root, "stemma.yaml")
			write := func(text string) {
				t.Helper()
				testproject.Write(t, filename, text)
			}
			store, err := cas.Open(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			var index string
			install := func() {
				if transport == "image" {
					index = installFixturePlugin(t, store, binary, "original resource")
					return
				}
				directory := filepath.Join(root, "local-plugin")
				if err := os.MkdirAll(directory, 0o755); err != nil {
					t.Fatal(err)
				}
				data, err := os.ReadFile(binary)
				if err != nil {
					t.Fatal(err)
				}
				name := "plugin"
				if runtime.GOOS == "windows" {
					name += ".exe"
				}
				if err := os.WriteFile(filepath.Join(directory, name), data, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(directory, "resource.txt"), []byte("original resource"), 0o644); err != nil {
					t.Fatal(err)
				}
			}

			install()
			// An image names its digest; a local path is locked by updating plugins.
			manifest = strings.Replace(manifest, "image: registry.example/plugins/echo:v1", "image: registry.example/plugins/echo:v1@"+index, 1)
			if transport == "path" {
				manifest = strings.Replace(manifest, "image: registry.example/plugins/echo:v1@", "path: local-plugin", 1)
			}
			write(manifest)
			opts := Options{ConfigPath: filename, CacheDir: store.Dir, Method: "update"}
			if transport == "path" {
				if _, err := UpdatePlugins(t.Context(), opts, nil); err != nil {
					t.Fatal(err)
				}
			}
			if err := ValidateProject(t.Context(), opts); err != nil {
				t.Fatal(err)
			}
			contracts, err := ProjectContracts(t.Context(), opts)
			if err != nil || downloads.Load() != 0 || len(contracts.Unavailable) != 0 {
				t.Fatalf("describing contracts acquired inputs: %v %v", err, contracts.Unavailable)
			}
			found := false
			for _, operation := range contracts.Operations {
				if operation.Resource != nil && operation.Resource.Kind == "ExternalInstaller" {
					found = true
				}
			}
			if !found {
				t.Fatal("external kind registration missing")
			}
			testproject.Echo(t, map[string]string{"require_tool": "stemma-fixture-missing-helper-8ab22"})
			if _, err := Run(t.Context(), opts); err == nil || !strings.Contains(err.Error(), "install the fixture helper") {
				t.Fatalf("missing runner prerequisite: %v", err)
			}
			if downloads.Load() != 0 {
				t.Fatal("prerequisite failure acquired an input")
			}
			testproject.Echo(t, nil)
			for _, method := range []string{"update", "prepare"} {
				opts.Method = method
				if _, err := Run(t.Context(), opts); err != nil {
					t.Fatal(err)
				}
			}
			opts.Method = "apply"
			first, err := Run(t.Context(), opts)
			if err != nil {
				t.Fatal(err)
			}
			if len(first.Resources) != 2 || first.Resources[1].Publications[0].Status != StatusChanged {
				t.Fatalf("external artifact was not published by native consumer: %+v", first)
			}
			installer := first.Resources[0].Artifacts["installer"]
			if !bytes.Contains(installer.Evidence["vendor"], []byte(`"revision":7`)) {
				t.Fatal("external evidence was dropped")
			}
			write(strings.Replace(manifest, "description: original", "description: edited", 1))
			second, err := Run(t.Context(), opts)
			if err != nil {
				t.Fatal(err)
			}
			for _, item := range second.Resources {
				if !reused(item) {
					t.Fatalf("metadata invalidated %s", item.Kind)
				}
			}
			if downloads.Load() != 1 {
				t.Fatal("warm run reacquired locked input")
			}
			if err := os.RemoveAll(store.Dir); err != nil {
				t.Fatal(err)
			}
			store, err = cas.Open(store.Dir)
			if err != nil {
				t.Fatal(err)
			}
			install()
			third, err := Run(t.Context(), opts)
			if err != nil {
				t.Fatal(err)
			}
			if third.Resources[0].Artifacts["installer"].Payload != installer.Payload || third.Resources[1].Publications[0].Status != StatusUnchanged {
				t.Fatal("cache loss changed immutable output or replayed publication")
			}
			if downloads.Load() != 2 {
				t.Fatal("cold external resolver was not exercised")
			}
			// Locked consumption cannot accept changed bytes at the observation URL.
			served.Store([]byte("changed upstream content"))
			if err := os.RemoveAll(store.Dir); err != nil {
				t.Fatal(err)
			}
			store, err = cas.Open(store.Dir)
			if err != nil {
				t.Fatal(err)
			}
			install()
			if _, err := Run(t.Context(), opts); err == nil {
				t.Fatal("locked resolver silently substituted changed upstream bytes")
			}
		})
	}
}

// installFixturePlugin caches a platform index holding binary and returns its digest.
func installFixturePlugin(t *testing.T, store *cas.Store, binary, resource string) string {
	t.Helper()
	data, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	name := "plugin"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	var bundle bytes.Buffer
	compressed, err := zstd.NewWriter(&bundle, zstd.WithEncoderConcurrency(1))
	if err != nil {
		t.Fatal(err)
	}
	writer := tar.NewWriter(compressed)
	for _, file := range []struct {
		name string
		data []byte
	}{{name, data}, {"resource.txt", []byte(resource)}} {
		if err := writer.WriteHeader(&tar.Header{Name: file.name, Mode: 0o755, Size: int64(len(file.data))}); err != nil {
			t.Fatal(err)
		}
		if _, err := writer.Write(file.data); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := compressed.Close(); err != nil {
		t.Fatal(err)
	}
	put := func(media string, data []byte) ocispec.Descriptor {
		t.Helper()
		ref, err := store.Import(t.Context(), bytes.NewReader(data), "")
		if err != nil {
			t.Fatal(err)
		}
		return ocispec.Descriptor{MediaType: media, Digest: digest.Digest("sha256:" + ref.SHA256), Size: ref.Size}
	}
	config := put(ocispec.MediaTypeEmptyJSON, []byte("{}"))
	layer := put(plugins.BundleType, bundle.Bytes())
	data, err = json.Marshal(ocispec.Manifest{SchemaVersion: 2, MediaType: ocispec.MediaTypeImageManifest, ArtifactType: plugins.ArtifactType, Config: config, Layers: []ocispec.Descriptor{layer}})
	if err != nil {
		t.Fatal(err)
	}
	manifest := put(ocispec.MediaTypeImageManifest, data)
	manifest.Platform = &ocispec.Platform{OS: runtime.GOOS, Architecture: runtime.GOARCH}
	data, err = json.Marshal(ocispec.Index{SchemaVersion: 2, MediaType: ocispec.MediaTypeImageIndex, Manifests: []ocispec.Descriptor{manifest}})
	if err != nil {
		t.Fatal(err)
	}
	return put(ocispec.MediaTypeImageIndex, data).Digest.String()
}

// TestStaleInterfaceFailsOnlyWhereUsed loads a plugin whose reconcile
// interface is another version: its resolver stays usable, so runs that never
// reach a destination succeed, while every command that checks or publishes to
// its destination fails with the reason.
func TestStaleInterfaceFailsOnlyWhereUsed(t *testing.T) {
	root := t.TempDir()
	binary := filepath.Join(root, "local-plugin", "plugin")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	writeEchoPlugin(t, binary)
	payload, err := os.ReadFile("../apple/testdata/fixture.pkg")
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(payload)
	}))
	t.Cleanup(server.Close)
	filename := filepath.Join(root, "stemma.yaml")
	testproject.Write(t, filename, fmt.Sprintf(`apiVersion: stemma/v1alpha1
kind: Project
metadata: {name: stale}
spec:
  imports: ['*.software.yaml']
  plugins:
    provider: {path: local-plugin}
  destinations:
    remote: {operation: echo.reconcile}
---
apiVersion: stemma/v1alpha1
kind: MacSoftware
metadata: {name: fetched}
spec:
  source: {resolver: echo.download, url: %s/vendor.pkg}
  destinations:
    remote: {}
`, server.URL))
	testproject.Echo(t, map[string]string{"stale_kind": "reconcile"})
	reason := fmt.Sprintf("operation echo.reconcile is unavailable: plugin provider implements reconcile interface %d; this Stemma uses %d", plugin.ReconcileInterface+1, plugin.ReconcileInterface)
	opts := Options{ConfigPath: filename, CacheDir: t.TempDir(), Method: "update"}
	report, err := Run(t.Context(), opts)
	if err != nil || len(report.Resources) != 1 || len(report.Resources[0].Inputs) != 1 {
		t.Fatalf("update beside a stale destination: report=%+v err=%v", report, err)
	}
	opts.Method, opts.Resources = "artifact", []string{"MacSoftware/fetched"}
	if report, err := Run(t.Context(), opts); err != nil || report.Artifact == "" {
		t.Fatalf("artifact beside a stale destination: report=%+v err=%v", report, err)
	}
	opts.Method, opts.Resources = "prepare", nil
	if _, err := Run(t.Context(), opts); err == nil || !strings.Contains(err.Error(), reason) {
		t.Fatalf("preparation checked against the stale destination: %v", err)
	}
	if err := ValidateProject(t.Context(), opts); err == nil || !strings.Contains(err.Error(), reason) {
		t.Fatalf("validation of the stale destination: %v", err)
	}
	if _, err := Schema(t.Context(), opts); err == nil || !strings.Contains(err.Error(), reason) {
		t.Fatalf("schema without the stale destination: %v", err)
	}
}

// TestProjectContractsDescribeAroundDraftsAndPluginFailures reads contracts
// while a resource document is a broken draft and a plugin does not load.
func TestProjectContractsDescribeAroundDraftsAndPluginFailures(t *testing.T) {
	root := t.TempDir()
	filename := filepath.Join(root, "stemma.yaml")
	testproject.Write(t, filename, `apiVersion: stemma/v1alpha1
kind: Project
metadata: {name: contracts}
spec:
  imports: ['*.software.yaml']
  components:
    app: {destinations: {repo: {pkginfo: {catalogs: [testing]}}}}
  plugins:
    vendor: {path: plugins/vendor}
  destinations:
    repo: {operation: munki, config: {path: repo}}
---
apiVersion: stemma/v1alpha1
kind: MacSoftware
metadata: {name: draft
`)
	contracts, err := ProjectContracts(t.Context(), Options{ConfigPath: filename, CacheDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]bool{}
	for _, operation := range contracts.Operations {
		if operation.Resource != nil {
			kinds[operation.Resource.Kind] = true
		}
	}
	if !kinds["MacSoftware"] || contracts.Destinations["repo"] != "munki" || contracts.Components["app"] == nil {
		t.Fatalf("contracts = %+v", contracts)
	}
	if len(contracts.Unavailable) != 1 || !strings.Contains(contracts.Unavailable[0], "plugin vendor") {
		t.Fatalf("unavailable = %q", contracts.Unavailable)
	}
}
