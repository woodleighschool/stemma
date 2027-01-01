package engine

import (
	"bytes"
	"context"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/woodleighschool/stemma/internal/config"
	"github.com/woodleighschool/stemma/internal/testutil/testproject"
	"github.com/woodleighschool/stemma/plugin"
)

// environmentProject reads env values in each place a command can use them:
// a build input, destination metadata, destination connection settings and
// reconcile's source control.
const environmentProject = `apiVersion: stemma/v1alpha1
kind: Project
metadata: {name: environment}
spec:
  imports: ['*.software.yaml']
  destinations:
    repo: {operation: munki, config: {path: "{{ env.STEMMA_TEST_REPO }}"}}
  reconcile:
    source_control:
      type: github
      config: {private_key: "{{ env.STEMMA_TEST_KEY }}"}
---
apiVersion: stemma/v1alpha1
kind: BuildMacPkg
metadata: {name: vendor}
spec:
  inputs:
    vendor: {path: "{{ env.STEMMA_TEST_VENDOR }}"}
  package:
    identifier: org.example.vendor
    version: "1.0"
  payload:
    /Applications/Vendor.app: {$input: vendor}
---
apiVersion: stemma/v1alpha1
kind: MacSoftware
metadata: {name: vendor}
spec:
  source:
    resource: {kind: BuildMacPkg, name: vendor}
  destinations:
    repo:
      pkginfo:
        description: "{{ env.STEMMA_TEST_DESCRIPTION }}"
`

var environmentValues = map[string]string{
	"STEMMA_TEST_REPO":        "repo",
	"STEMMA_TEST_KEY":         "fixture-key",
	"STEMMA_TEST_VENDOR":      "Vendor.app",
	"STEMMA_TEST_DESCRIPTION": "Fixture vendor",
}

func environmentFixture(t *testing.T) Options {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(filepath.Join(root, "Vendor.app"), os.DirFS("../apple/testdata/Fixture.app")); err != nil {
		t.Fatal(err)
	}
	filename := filepath.Join(root, "stemma.yaml")
	testproject.Write(t, filename, environmentProject)
	return Options{ConfigPath: filename, CacheDir: t.TempDir()}
}

// setEnvironment sets every fixture value except the missing ones.
func setEnvironment(t *testing.T, missing ...string) {
	t.Helper()
	for name, value := range environmentValues {
		t.Setenv(name, value)
		if slices.Contains(missing, name) {
			if err := os.Unsetenv(name); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestValidateReadsNoEnvironment(t *testing.T) {
	opts := environmentFixture(t)
	setEnvironment(t, slices.Collect(maps.Keys(environmentValues))...)
	if err := ValidateProject(t.Context(), opts); err != nil {
		t.Fatalf("validation needed environment values: %v", err)
	}
}

func TestCommandsReadEnvironmentValuesWhereTheyUseThem(t *testing.T) {
	opts := environmentFixture(t)
	opts.Resources = []string{"MacSoftware/vendor"}
	run := func(method string, missing ...string) error {
		t.Helper()
		setEnvironment(t, missing...)
		opts.Method = method
		_, err := Run(t.Context(), opts)
		return err
	}
	if err := run("update", "STEMMA_TEST_VENDOR"); err == nil || !strings.Contains(err.Error(), "required reference is missing") {
		t.Fatalf("acquisition without its input value: %v", err)
	}
	// Acquisition and preparation read neither publication metadata nor
	// connection settings, and only reconcile reads source control.
	if err := run("update", "STEMMA_TEST_DESCRIPTION", "STEMMA_TEST_REPO", "STEMMA_TEST_KEY"); err != nil {
		t.Fatalf("acquisition read publication values: %v", err)
	}
	if err := run("prepare", "STEMMA_TEST_DESCRIPTION", "STEMMA_TEST_REPO", "STEMMA_TEST_KEY"); err != nil {
		t.Fatalf("preparation read publication values: %v", err)
	}
	for _, missing := range []string{"STEMMA_TEST_DESCRIPTION", "STEMMA_TEST_REPO"} {
		if err := run("plan", missing); err == nil || !strings.Contains(err.Error(), missing) {
			t.Fatalf("publication without %s: %v", missing, err)
		}
	}
	if err := run("plan", "STEMMA_TEST_KEY"); err != nil {
		t.Fatalf("publication with every value it uses: %v", err)
	}
}

// The plugin's kind passes settings through discovery that only its package
// uses, as an enrolment secret is.
func TestStepsReadOnlyTheValuesTheyUse(t *testing.T) {
	root := t.TempDir()
	binary := filepath.Join(root, "local-plugin", "plugin")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	writeEchoPlugin(t, binary)
	var downloads atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/secret.txt" && r.Method == http.MethodGet {
			downloads.Add(1)
		}
		_, _ = w.Write([]byte("vendor " + r.URL.Path))
	}))
	defer server.Close()
	filename := filepath.Join(root, "stemma.yaml")
	testproject.Write(t, filename, `apiVersion: stemma/v1alpha1
kind: Project
metadata: {name: values}
spec:
  imports: ['*.software.yaml']
  plugins:
    provider: {path: local-plugin}
---
apiVersion: example.test/v1
kind: ExternalInstaller
metadata: {name: secret}
spec:
  source: {url: "{{ env.STEMMA_TEST_SOURCE }}"}
  evidence:
    enrolment: {secret: "{{ env.STEMMA_TEST_SECRET }}"}
---
apiVersion: example.test/v1
kind: ExternalInstaller
metadata: {name: independent}
spec:
  source: {url: "`+server.URL+`/independent.txt"}
`)
	opts := Options{ConfigPath: filename, CacheDir: t.TempDir()}
	run := func(method string) (map[string]ResourceReport, error) {
		t.Helper()
		opts.Method = method
		report, err := Run(t.Context(), opts)
		resources := map[string]ResourceReport{}
		for _, resource := range report.Resources {
			resources[resource.Name] = resource
		}
		return resources, err
	}
	// A missing value fails the resource that uses it and no other.
	onlySecretFails := func(method, variable string) {
		t.Helper()
		resources, err := run(method)
		if err == nil || !strings.Contains(err.Error(), variable) || !resources["secret"].Status.unsuccessful() {
			t.Fatalf("%s without %s: %v", method, variable, err)
		}
		if independent, reported := resources["independent"]; !reported || independent.Status.unsuccessful() {
			t.Fatalf("%s without %s failed an independent resource: %+v", method, variable, independent)
		}
	}
	for _, name := range []string{"STEMMA_TEST_SOURCE", "STEMMA_TEST_SECRET"} {
		t.Setenv(name, "")
		if err := os.Unsetenv(name); err != nil {
			t.Fatal(err)
		}
	}
	onlySecretFails("update", "STEMMA_TEST_SOURCE")
	if _, err := run("icon"); err != nil {
		t.Fatalf("resources with no icon to create read values: %v", err)
	}
	t.Setenv("STEMMA_TEST_SOURCE", server.URL+"/secret.txt")
	if _, err := run("update"); err != nil {
		t.Fatalf("update read a preparation value: %v", err)
	}
	opts.Resources, opts.Input.Name = []string{"ExternalInstaller/secret"}, "vendor"
	if _, err := run("inspect"); err != nil {
		t.Fatalf("reading an input read a preparation value: %v", err)
	}
	opts.Resources, opts.Input.Name = nil, ""

	warm := opts.CacheDir
	opts.CacheDir = t.TempDir()
	downloads.Store(0)
	onlySecretFails("prepare", "STEMMA_TEST_SECRET")
	if downloads.Load() != 0 {
		t.Fatal("downloaded an input for a resource that could not be prepared")
	}
	opts.CacheDir = warm

	reviewed, err := testproject.ReadLock(root)
	if err != nil {
		t.Fatal(err)
	}
	// A value that looks like an expression is data.
	for _, secret := range []string{"first", "{{ env.STEMMA_TEST_SOURCE }}"} {
		t.Setenv("STEMMA_TEST_SECRET", secret)
		if _, err := run("update"); err != nil {
			t.Fatal(err)
		}
		if current, err := testproject.ReadLock(root); err != nil || !bytes.Equal(current, reviewed) {
			t.Fatalf("a preparation value changed the lock: %v", err)
		}
		resources, err := run("prepare")
		if err != nil {
			t.Fatal(err)
		}
		if evidence := string(resources["secret"].Artifacts["installer"].Evidence["enrolment"]); reused(resources["secret"]) || evidence != `{"secret":"`+secret+`"}` {
			t.Fatalf("prepared with %s: reused=%t evidence=%s", secret, reused(resources["secret"]), evidence)
		}
		if again, err := run("prepare"); err != nil || !reused(again["secret"]) {
			t.Fatalf("an unchanged value missed the cache: %v", err)
		}
	}
}

func TestKindsNameOnlyTheVariablesTheirDeclarationsDo(t *testing.T) {
	declaration := map[string]any{
		"url":          "{{ env.STEMMA_TEST_SETTING }}",
		"destinations": map[string]any{"repo": map[string]any{"description": "{{ env.STEMMA_TEST_PUBLISHED }}"}},
	}
	setting, published, other := "{{ env.STEMMA_TEST_SETTING }}", "{{ env.STEMMA_TEST_PUBLISHED }}", "{{ env.STEMMA_TEST_OTHER }}"
	input := func(url string) plugin.ResourceResult {
		return plugin.ResourceResult{Inputs: map[string]plugin.Input{"vendor": {Resolver: "http", Config: map[string]any{"url": url}}}}
	}
	settings := func(value string) plugin.ResourceResult {
		return plugin.ResourceResult{Config: schemaJSON(map[string]string{"value": value})}
	}
	publication := func(value string) plugin.ResourceResult {
		return plugin.ResourceResult{Destinations: map[string]map[string]any{"repo": {"description": value}}}
	}
	for name, test := range map[string]struct {
		result plugin.ResourceResult
		valid  bool
	}{
		"input reads a setting":            {input(setting), true},
		"input reads a published value":    {input(published), false},
		"settings read another variable":   {settings(other), false},
		"destination reads a setting":      {publication(setting), true},
		"destination reads its own value":  {publication(published), true},
		"destination reads another's name": {publication(other), false},
	} {
		if err := checkVariables(declaration, test.result); (err == nil) != test.valid {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestResolvedPreparationMeetsTheKindsSchema(t *testing.T) {
	type settings struct {
		Edition string `json:"edition" jsonschema:"enum=standard,enum=education"`
	}
	ops := &operations{registry: plugin.New("fixture", "1"), identity: map[string]string{}}
	kind := plugin.ResourceKind{APIVersion: "fixture/v1", Kind: "Fixture"}
	operation := plugin.Operation{Name: "fixture", Kind: "resource", Resource: &kind, SideEffects: "workspace", Methods: []string{"discover", "run"}}
	if err := plugin.Register(ops.registry, operation, func(_ context.Context, request plugin.ResourceRequest[settings]) (plugin.ResourceResult, error) {
		return plugin.ResourceResult{Config: schemaJSON(request.Config)}, nil
	}); err != nil {
		t.Fatal(err)
	}
	resource := config.Resource{APIVersion: kind.APIVersion, Kind: kind.Kind, Metadata: config.Metadata{Name: "vendor"}, Spec: map[string]any{"edition": "{{ env.STEMMA_TEST_EDITION }}"}}
	plan, err := discoverKind(t.Context(), ops, resourceKinds(ops), "vendor", resource, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("STEMMA_TEST_EDITION", "education")
	if resolved, err := ops.evaluatePreparation(plan); err != nil || string(resolved.Config) != `{"edition":"education"}` {
		t.Fatalf("resolved %s: %v", resolved.Config, err)
	}
	t.Setenv("STEMMA_TEST_EDITION", "unknown")
	if _, err := ops.evaluatePreparation(plan); err == nil || !strings.Contains(err.Error(), "edition") {
		t.Fatalf("accepted a value outside the schema: %v", err)
	}
}

func TestLockedValidationChecksOnlyReachableInputsWithoutReadingValues(t *testing.T) {
	opts := environmentFixture(t)
	filename := filepath.Join(filepath.Dir(opts.ConfigPath), "resources.software.yaml")
	_, resources, _ := strings.Cut(environmentProject, "\n---\n")
	// Only a producer reached through an unprofiled consumer needs a lock.
	resources = strings.Replace(resources, "kind: BuildMacPkg", "kind: BuildMacPkg\nprofiles: [build]", 1)
	if err := os.WriteFile(filename, []byte(resources), 0o600); err != nil {
		t.Fatal(err)
	}
	setEnvironment(t, slices.Collect(maps.Keys(environmentValues))...)
	opts.CheckLock = true
	if err := ValidateProject(t.Context(), opts); err == nil || !strings.Contains(err.Error(), "lock: missing") {
		t.Fatalf("accepted a missing producer lock: %v", err)
	}
	setEnvironment(t)
	opts.Method = "update"
	if _, err := Run(t.Context(), opts); err != nil {
		t.Fatal(err)
	}
	setEnvironment(t, slices.Collect(maps.Keys(environmentValues))...)
	if err := os.RemoveAll(filepath.Join(filepath.Dir(filename), "Vendor.app")); err != nil {
		t.Fatal(err)
	}
	if err := ValidateProject(t.Context(), opts); err != nil {
		t.Fatalf("read runtime input: %v", err)
	}
	producer, _, _ := strings.Cut(resources, "\n---\n")
	if err := os.WriteFile(filename, []byte(producer), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ValidateProject(t.Context(), opts); err != nil {
		t.Fatalf("rejected retained lock: %v", err)
	}
	if err := os.WriteFile(filename, []byte(strings.Replace(producer, "name: vendor", "name: other", 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ValidateProject(t.Context(), opts); err == nil || !strings.Contains(err.Error(), "vendor") {
		t.Fatalf("accepted orphan lock: %v", err)
	}
}
