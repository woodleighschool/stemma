package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/woodleighschool/stemma/internal/engine"
	"github.com/woodleighschool/stemma/internal/intunewin"
	"github.com/woodleighschool/stemma/internal/lock"
	"github.com/woodleighschool/stemma/internal/testutil/testevidence"
	"github.com/woodleighschool/stemma/internal/testutil/testproject"
	"github.com/woodleighschool/stemma/plugin"
)

func TestEnvironmentPrefersTheGitHubCLIToken(t *testing.T) {
	for _, tc := range []struct{ cli, workflow, want string }{
		{"", "", ""},
		{"", "workflow-token", "workflow-token"},
		{"cli-token", "workflow-token", "cli-token"},
	} {
		t.Setenv("GH_TOKEN", tc.cli)
		t.Setenv("GITHUB_TOKEN", tc.workflow)
		if got := githubToken(); got != tc.want {
			t.Errorf("selected %q, want %q", got, tc.want)
		}
	}
}

func TestCLIEnvironmentIsPrivateAndFlagsWin(t *testing.T) {
	const value = "secret-fixture-text"
	t.Setenv("STEMMA_JOBS", value)
	t.Setenv("STEMMA_CACHE_MAX_SIZE", value)
	t.Setenv("STEMMA_STATE_DIR", value)
	for _, tc := range []struct {
		args      []string
		wantError string
	}{
		{[]string{"reconcile", "--help"}, ""},
		{[]string{"version"}, "STEMMA_JOBS"},
		{[]string{"--jobs", "2", "version"}, "cache-max-size"},
		{[]string{"--jobs", "2", "--cache-max-size", "0", "version"}, ""},
	} {
		out, logs, err := cacheCLI(t, tc.args...)
		if (err == nil) != (tc.wantError == "") || err != nil && !strings.Contains(err.Error(), tc.wantError) || strings.Contains(out+logs+fmt.Sprint(err), value) {
			t.Errorf("args=%v: err=%v output=%q diagnostics=%q", tc.args, err, out, logs)
		}
	}
}

func TestPreparationJobs(t *testing.T) {
	for _, tc := range []struct {
		env  string
		args []string
		fail bool
	}{
		{"0", nil, true},
		{"2", []string{"--jobs", "-1"}, true},
		{"2", []string{"--jobs", "0"}, true},
		{"0", []string{"--jobs", "1"}, false},
		{"4", nil, false},
	} {
		t.Setenv("STEMMA_JOBS", tc.env)
		cmd, finish := command(&bytes.Buffer{}, &bytes.Buffer{}, nil)
		cmd.SetArgs(append(tc.args, "version"))
		err := cmd.ExecuteContext(t.Context())
		err = finish(err)
		if (err != nil) != tc.fail || err != nil && !strings.Contains(err.Error(), "jobs must be at least 1") {
			t.Fatalf("env %q, args %v: %v", tc.env, tc.args, err)
		}
	}
}

func TestReadPreservesBytesWithATerminalGuard(t *testing.T) {
	for _, content := range []string{"\xca\xfe\xba\xbe\x00\x00\x00\x02", "\x1b[2J"} {
		var redirected bytes.Buffer
		if _, err := (&cli{out: &redirected}).readOutput().Write([]byte(content)); err != nil || redirected.String() != content {
			t.Fatalf("redirected read wrote %q: %v", redirected.String(), err)
		}
		var terminal bytes.Buffer
		if _, err := (memberOutput{&terminal}).Write([]byte(content)); err == nil || terminal.Len() != 0 {
			t.Fatalf("terminal read wrote %q: %v", terminal.String(), err)
		}
	}
	const text = "#!/bin/sh\n\t# café\r\nLicence\fpage two\nLatin-1: caf\xe9\n"
	var out bytes.Buffer
	shown := memberOutput{&out}
	for i := range len(text) {
		if n, err := shown.Write([]byte(text[i : i+1])); err != nil || n != 1 {
			t.Fatalf("byte %d: wrote %d: %v", i, n, err)
		}
	}
	if out.String() != text {
		t.Fatalf("wrote %q, want %q", out.String(), text)
	}
}

func TestReportRetainsIndependentDestinationResults(t *testing.T) {
	report := engine.Report{Resources: []engine.ResourceReport{
		{Name: "missing", Status: engine.StatusFailed, Error: "source unavailable"},
		{
			Name: "Example", Status: engine.StatusFailed, Error: "one destination failed", Kind: "MacSoftware",
			Publications: []engine.Publication{
				{Destination: "unavailable", Status: engine.StatusFailed, Error: "remote unavailable"},
				{Destination: "local", Status: engine.StatusUnchanged, Version: "1", Previous: "1"},
			},
		},
	}}
	report.Summarize(2)
	got := render(t, "apply", engine.Selection{}, report, report.Resources)
	want := "✗ missing: failed\n  source unavailable\n" +
		"✗ MacSoftware/Example:\n  unavailable: failed\n    remote unavailable\n  local: 1 unchanged\n" +
		"\n2 resources: 2 failed.\n"
	if got != want {
		t.Fatalf("report:\n%q\nwant:\n%q", got, want)
	}
}

func TestIconReportNamesEachOutcome(t *testing.T) {
	report := engine.Report{Resources: []engine.ResourceReport{
		{Name: "word", Kind: "MacSoftware", Status: engine.StatusChanged, Icon: "icons/word.png"},
		{Name: "chrome", Kind: "WindowsSoftware", Status: engine.StatusChanged, Icon: "icons/chrome.png"},
		{Name: "teams", Kind: "MacSoftware", Status: engine.StatusUnchanged, Icon: "icons/teams.png"},
		{Name: "rosetta", Kind: "MacSoftware", Status: engine.StatusSkipped, Reason: "no artwork"},
		{Name: "zoom", Kind: "MacSoftware", Status: engine.StatusFailed, Error: "quick look icon rendering: timed out"},
	}}
	report.Summarize(5)
	selection := engine.Selection{}
	got := render(t, "icon", selection, report, report.Resources)
	want := "✓ MacSoftware/word: created icons/word.png\n" +
		"✓ WindowsSoftware/chrome: created icons/chrome.png\n" +
		"✓ MacSoftware/teams: icons/teams.png\n– MacSoftware/rosetta: skipped\n  no artwork\n✗ MacSoftware/zoom: failed\n  quick look icon rendering: timed out\n" +
		"\n5 resources: 2 created, 1 unchanged, 1 failed, 1 without artwork.\n"
	if got != want {
		t.Fatalf("report:\n%q\nwant:\n%q", got, want)
	}
}

func TestIconRunsListSkippedResources(t *testing.T) {
	var out bytes.Buffer
	output := newCommandOutput(&out, &out)
	for _, resource := range []engine.ResourceReport{
		{Name: "chrome", Kind: "WindowsSoftware", Status: engine.StatusSkipped, Reason: "no artwork"},
		{Name: "teams", Kind: "MacSoftware", Status: engine.StatusUnchanged, Icon: "icons/teams.png"},
	} {
		if err := output.resourceDone("icon", resource); err != nil {
			t.Fatal(err)
		}
	}
	if got := out.String(); got != "– WindowsSoftware/chrome: skipped\n  no artwork\n✓ MacSoftware/teams: icons/teams.png\n" {
		t.Fatalf("icon output: %q", got)
	}
}

func TestCompiledProjectLifecycle(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "stemma")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	build := exec.CommandContext(t.Context(), "go", "build", "-o", binary, ".")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, output)
	}
	installer, err := os.ReadFile("../../internal/apple/testdata/fixture.pkg")
	if err != nil {
		t.Fatal(err)
	}
	var downloads atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { downloads.Add(1); _, _ = w.Write(installer) }))
	defer server.Close()
	caPath := filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(caPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SSL_CERT_FILE", caPath)
	t.Setenv("SSL_CERT_DIR", t.TempDir())
	project := t.TempDir()
	cache := t.TempDir()
	manifest := fmt.Sprintf(`apiVersion: stemma/v1alpha1
kind: Project
metadata:
  name: test-apps
spec:
  destinations:
    first: {operation: munki, config: {path: first}}
    second: {operation: munki, config: {path: second}}
  imports: ['*.software.yaml']
---
apiVersion: stemma/v1alpha1
kind: MacSoftware
metadata:
  name: fixture
spec:
  source: {url: %s/fixture.pkg}
  signatures: [{signer: apple:developer-id:SMLKBTR495}]
  destinations:
    first: {pkginfo: {description: original, unattended_install: false, catalogs: [testing]}}
    second: {pkginfo: {catalogs: [testing]}}
`, server.URL)
	write := func(text string) {
		t.Helper()
		testproject.Write(t, filepath.Join(project, "stemma.yaml"), text)
	}
	write(manifest)
	invoke := func(success bool, args ...string) []byte {
		t.Helper()
		arguments := append([]string{"--root", project, "--cache-dir", cache, "--cache-max-size", "1B"}, args...)
		cmd := exec.CommandContext(t.Context(), binary, arguments...)
		cmd.Env = append(os.Environ(), "CI=true")
		var stderr strings.Builder
		cmd.Stderr = &stderr
		output, err := cmd.Output()
		if (err == nil) != success {
			t.Fatalf("%v: err=%v stderr=%s output=%s", args, err, stderr.String(), output)
		}
		return output
	}
	run := func(success bool, args ...string) engine.Report {
		t.Helper()
		output := invoke(success, append(args, "--json")...)
		var report engine.Report
		if len(output) > 0 {
			if err := json.Unmarshal(output, &report); err != nil {
				t.Fatalf("decode %s: %v", output, err)
			}
		}
		return report
	}
	invoke(false, "schema")
	invoke(false, "schema", "-o", "-")
	if _, err := os.Stat(filepath.Join(project, "stemma.schema.json")); !os.IsNotExist(err) {
		t.Fatal("schema without --output-file wrote an implicit catalog file")
	}
	stdoutSchema := invoke(true, "schema", "--offline", "--output-file", "-")
	if !json.Valid(stdoutSchema) {
		t.Fatal("stdout schema is not JSON")
	}
	filename := filepath.Join(t.TempDir(), "editor", "schema.json")
	for range 2 {
		if output := invoke(true, "schema", "--offline", "--output-file", filename); !strings.HasSuffix(string(output), "written\n") {
			t.Fatalf("file result: %s", output)
		}
		data, err := os.ReadFile(filename)
		if err != nil || !bytes.Equal(stdoutSchema, data) {
			t.Fatalf("file and stdout schemas differ: %v", err)
		}
	}
	invoke(true, "validate", "--offline")
	session := serveProject(t, binary, "--root", project, "--cache-dir", cache)
	var described struct {
		Kinds        []struct{ Kind string }
		Destinations []struct{ Name, Operation string }
	}
	callTool(t, session, "describe", map[string]any{}, &described)
	kinds := map[string]bool{}
	for _, kind := range described.Kinds {
		kinds[kind.Kind] = true
	}
	if !kinds["MacSoftware"] || !kinds["BuildMacPkg"] || len(described.Destinations) != 2 || described.Destinations[0].Operation != "munki" {
		t.Fatalf("describe: %+v", described)
	}
	if downloads.Load() != 0 {
		t.Fatal("validation or describing contracts acquired software input")
	}
	var inspected engine.Inspection
	fixture, err := filepath.Abs("../../internal/apple/testdata/fixture.pkg")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(invoke(true, "inspect", "--json", fixture), &inspected); err != nil {
		t.Fatal(err)
	}
	if inspected.Facts.Version != plugin.FactsVersion || len(inspected.Facts.Subjects) < 2 {
		t.Fatalf("inspection lost container/receipt facts: %+v", inspected.Facts)
	}
	if output := invoke(false, "artifact", "fixture"); len(output) != 0 || downloads.Load() != 0 {
		t.Fatalf("artifact without a lock printed %q or acquired input", output)
	}
	if output := invoke(false, "prepare"); len(output) != 0 || downloads.Load() != 0 {
		t.Fatalf("preparation without a lock printed %q or acquired input", output)
	}
	updated := run(true, "update")
	if updated.LockChanged == nil || !*updated.LockChanged {
		t.Fatal("update did not record inputs")
	}
	prepared := run(true, "prepare")
	if prepared.LockChanged != nil || len(prepared.Resources) != 1 {
		t.Fatalf("locked preparation reported a lock: %+v", prepared)
	}
	if output := string(invoke(true, "prepare", "--no-progress")); output != "✓ MacSoftware/fixture: 1.2.3\n  installer: fixture-1.2.3.pkg\n\n1 resource: 1 cached.\n" {
		t.Fatalf("cached preparation printed %q", output)
	}
	if downloads.Load() != 1 {
		t.Fatal("unexpected acquisition count")
	}
	// Validation reads no input content.
	if output := string(invoke(true, "validate", "--offline")); output != "✓ stemma.yaml: valid\n" || downloads.Load() != 1 {
		t.Fatalf("validation printed %q", output)
	}
	materialized, found := strings.CutSuffix(string(invoke(true, "artifact", "MacSoftware/fixture")), "\n")
	if !found || !strings.HasPrefix(materialized, filepath.Join(cache, "materialized")+string(filepath.Separator)) {
		t.Fatalf("artifact printed %q", materialized)
	}
	if err := json.Unmarshal(invoke(true, "inspect", "--json", materialized), &inspected); err != nil || len(inspected.Facts.Subjects) < 2 || downloads.Load() != 1 {
		t.Fatalf("inspecting the artifact: %+v %v", inspected.Facts, err)
	}
	derived := run(true, "signature")
	var signer []struct {
		Signer string `json:"signer"`
	}
	if len(derived.Resources) != 1 || json.Unmarshal(testevidence.Signatures(derived.Resources[0].Artifacts["installer"].Evidence), &signer) != nil || (len(signer) != 1 || signer[0].Signer != "apple:developer-id:SMLKBTR495") {
		t.Fatalf("signature derivation: %+v", derived.Resources)
	}
	plan := run(true, "plan")
	if len(plan.Resources) != 1 || len(plan.Resources[0].Publications) != 2 {
		t.Fatalf("incomplete plan: %#v", plan)
	}
	for _, name := range []string{"first", "second"} {
		if _, err := os.Stat(filepath.Join(project, name)); !os.IsNotExist(err) {
			t.Fatal("plan mutated destination")
		}
	}
	applied := run(true, "apply")
	for _, publication := range applied.Resources[0].Publications {
		if publication.Status != engine.StatusChanged {
			t.Fatal("destination not applied")
		}
	}
	warm := run(true, "apply", "--offline")
	if !warm.Resources[0].Artifacts["installer"].Cached || downloads.Load() != 1 {
		t.Fatal("warm run repeated preparation or acquisition")
	}
	for _, publication := range warm.Resources[0].Publications {
		if publication.Status != engine.StatusUnchanged {
			t.Fatalf("unchanged run made changes: %#v", publication)
		}
	}
	write(strings.Replace(manifest, "description: original", "description: edited", 1))
	metadata := run(true, "apply")
	if !metadata.Resources[0].Artifacts["installer"].Cached || downloads.Load() != 1 {
		t.Fatal("metadata change invalidated preparation")
	}
	for _, publication := range metadata.Resources[0].Publications {
		if len(publication.Uploads) != 0 {
			t.Fatal("metadata edit uploaded content")
		}
	}
	if err := os.RemoveAll(cache); err != nil {
		t.Fatal(err)
	}
	cold := run(true, "apply")
	for _, publication := range cold.Resources[0].Publications {
		if publication.Status != engine.StatusUnchanged {
			t.Fatalf("cold cache replayed publication: %#v", publication)
		}
	}
	if downloads.Load() != 2 {
		t.Fatal("cold cache did not reacquire once")
	}
	// A runner keeps nothing about a destination: the repository identifies its
	// own publications, so a fresh checkout converges without replaying them.
	if err := os.RemoveAll(filepath.Join(project, ".stemma")); err != nil {
		t.Fatal(err)
	}
	fresh := run(true, "apply")
	for _, publication := range fresh.Resources[0].Publications {
		if publication.Status != engine.StatusUnchanged {
			t.Fatalf("a runner without local state replayed publication: %+v", publication)
		}
	}
	materialized = strings.TrimSpace(string(invoke(true, "artifact", "--offline", "MacSoftware/fixture")))
	reviewed, err := testproject.ReadLock(project)
	if err != nil {
		t.Fatal(err)
	}
	// The source still serves the reviewed bytes, so both runs name one copy.
	if unlocked := strings.TrimSpace(string(invoke(true, "artifact", "--no-input-lock", "MacSoftware/fixture"))); unlocked != materialized {
		t.Fatalf("artifact --no-input-lock printed %s, want %s", unlocked, materialized)
	}
	if current, err := testproject.ReadLock(project); err != nil || !bytes.Equal(current, reviewed) {
		t.Fatalf("artifact --no-input-lock changed the lock: %v", err)
	}
	invoke(false, "artifact", "--offline", "--no-input-lock", "MacSoftware/fixture")
	// A read prints the file alone, from the artifact or from a local copy.
	receipt := string(invoke(true, "artifact", "--offline", "--read", "PackageInfo", "MacSoftware/fixture"))
	if !strings.HasPrefix(receipt, "<?xml") || receipt != string(invoke(true, "inspect", "--read", "PackageInfo", materialized)) {
		t.Fatalf("artifact --read printed %q", receipt)
	}
	invoke(false, "artifact", "--read", "PackageInfo", "--output-file", filepath.Join(t.TempDir(), "export.pkg"), "MacSoftware/fixture")
	exported := filepath.Join(t.TempDir(), "export.pkg")
	if got := strings.TrimSpace(string(invoke(true, "artifact", "--offline", "--output-file", exported, "MacSoftware/fixture"))); got != exported {
		t.Fatalf("export path=%s", got)
	}
	beforeExport, err := os.ReadFile(exported)
	if err != nil {
		t.Fatal(err)
	}
	invoke(true, "cache", "prune", "--all")
	if data, err := os.ReadFile(exported); err != nil || !bytes.Equal(data, beforeExport) {
		t.Fatalf("prune changed export: %v", err)
	}
	if current, err := testproject.ReadLock(project); err != nil || !bytes.Equal(current, reviewed) {
		t.Fatalf("prune changed lock: %v", err)
	}
	if _, err := os.Stat(materialized); !os.IsNotExist(err) {
		t.Fatalf("cache prune kept %s: %v", materialized, err)
	}
	// The source serves the reviewed bytes, so trying the document reports no
	// input change and the signer it already declares.
	var tried struct {
		Resources []struct {
			Inputs    []any
			Artifacts []struct{ Version, Signatures string }
		}
	}
	callTool(t, session, "prepare", map[string]any{"resources": []string{"MacSoftware/fixture"}}, &tried)
	if len(tried.Resources) != 1 || len(tried.Resources[0].Inputs) != 0 || len(tried.Resources[0].Artifacts) != 1 || !strings.Contains(tried.Resources[0].Artifacts[0].Signatures, "signer: apple:developer-id:SMLKBTR495") {
		t.Fatalf("prepare: %+v", tried)
	}
	if current, err := testproject.ReadLock(project); err != nil || !bytes.Equal(current, reviewed) {
		t.Fatalf("prepare changed the lock: %v", err)
	}
}

// serveProject starts stemma mcp and connects to it as a client.
func serveProject(t *testing.T, binary string, args ...string) *mcp.ClientSession {
	t.Helper()
	command := exec.CommandContext(t.Context(), binary, append(args, "mcp")...)
	command.Stderr = os.Stderr
	session, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(t.Context(), &mcp.CommandTransport{Command: command}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session
}

// callTool calls a tool that must succeed and decodes its structured result.
func callTool(t *testing.T, session *mcp.ClientSession, name string, arguments, result any) {
	t.Helper()
	response, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: arguments})
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(response.StructuredContent)
	if err != nil || response.IsError {
		t.Fatalf("%s: %v %s", name, err, data)
	}
	if err := json.Unmarshal(data, result); err != nil {
		t.Fatal(err)
	}
}

// TestInspectDescribesALocalArtifact covers a path outside any project: the
// text names what the artifact holds, and JSON is the inspection alone.
func TestInspectDescribesALocalArtifact(t *testing.T) {
	fixture, err := filepath.Abs("../../internal/apple/testdata/fixture.pkg")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	data, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatal(err)
	}
	inspect := func(args ...string) string {
		t.Helper()
		var out, stderr bytes.Buffer
		cmd, finish := command(&out, &stderr, nil)
		cmd.SetArgs(append([]string{"inspect"}, args...))
		err := cmd.ExecuteContext(t.Context())
		err = finish(err)
		if err != nil || stderr.Len() != 0 {
			t.Fatalf("inspect %v: %v; %s", args, err, stderr.String())
		}
		return out.String()
	}
	want := fmt.Sprintf(`fixture.pkg:
  Format: pkg
  Version: 1.2.3
  SHA-256: %x
  PackageInfo:
    Identifier: au.edu.vic.woodleigh.stemma.fixture
    Version: 1.2.3
    Install location: /Applications
    Installed size: 85 KiB
    Payload: yes
    Payload/SignedFixture.app:
      Installed path: /Applications/SignedFixture.app
      Bundle ID: au.edu.vic.woodleigh.stemma.fixture
      Name: Stemma Fixture
      Version: 1.2.3
      Build: 42
      Executable: fixture
      Architectures: arm64, x86_64
      Minimum OS: 13.0
`, sha256.Sum256(data))
	if got := inspect(fixture); got != want {
		t.Fatalf("inspect printed:\n%s\nwant:\n%s", got, want)
	}
	var document map[string]json.RawMessage
	if err := json.Unmarshal([]byte(inspect("--json", fixture)), &document); err != nil {
		t.Fatal(err)
	}
	if keys := slices.Sorted(maps.Keys(document)); !slices.Equal(keys, []string{"facts", "filename", "format", "version"}) {
		t.Fatalf("inspection fields: %v", keys)
	}
}

func TestEnvelopeDescribesItsPayload(t *testing.T) {
	got := renderEnvelope(textStyle{}, "chrome.intunewin", intunewin.Metadata{Name: "Chrome", SetupFile: "setup.exe", PayloadSHA256: "ab12", PlaintextSize: 3 << 20, EncryptedContentSize: 3<<20 + 48})
	want := `chrome.intunewin:
  Format: intunewin
  Name: Chrome
  Setup file: setup.exe
  Payload size: 3.0 MiB
  Payload SHA-256: ab12
  Encrypted size: 3.0 MiB
`
	if got != want {
		t.Fatalf("envelope printed:\n%s\nwant:\n%s", got, want)
	}
}

func TestBuiltinSchemaWithoutProject(t *testing.T) {
	t.Chdir(t.TempDir())
	var out, stderr bytes.Buffer
	cmd, finish := command(&out, &stderr, nil)
	cmd.SetArgs([]string{"schema", "--builtins", "--output-file", "-"})
	err := cmd.ExecuteContext(t.Context())
	err = finish(err)
	if err != nil {
		t.Fatalf("schema without a project: %v; %s", err, stderr.String())
	}
	if !json.Valid(out.Bytes()) {
		t.Fatalf("schema output is not JSON: %s", out.String())
	}
}

func TestUpdateWritesSuccessfulLocksAndReportsFailures(t *testing.T) {
	for _, asJSON := range []bool{false, true} {
		t.Run(fmt.Sprintf("json=%t", asJSON), func(t *testing.T) {
			var refresh atomic.Bool
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if refresh.Load() && r.URL.Path == "/broken.pkg" {
					http.NotFound(w, r)
					return
				}
				_, _ = fmt.Fprintf(w, "release refreshed=%t", refresh.Load())
			}))
			t.Cleanup(server.Close)
			project := t.TempDir()
			filename := filepath.Join(project, "stemma.yaml")
			testproject.Write(t, filename, fmt.Sprintf(`apiVersion: stemma/v1alpha1
kind: Project
metadata: {name: failures}
spec: {imports: ['*.software.yaml']}
---
apiVersion: stemma/v1alpha1
kind: MacSoftware
metadata: {name: broken}
spec:
  source: {url: %s/broken.pkg}
---
apiVersion: stemma/v1alpha1
kind: MacSoftware
metadata: {name: consumer}
spec:
  source: {resource: {kind: MacSoftware, name: broken}}
---
apiVersion: stemma/v1alpha1
kind: MacSoftware
metadata: {name: healthy}
spec:
  source: {url: %s/healthy.pkg}
`, server.URL, server.URL))
			cache := t.TempDir()
			if _, err := engine.Run(t.Context(), engine.Options{ConfigPath: filename, CacheDir: cache, Method: "update"}); err != nil {
				t.Fatal(err)
			}
			before, err := lock.Load(project)
			if err != nil {
				t.Fatal(err)
			}
			refresh.Store(true)
			var out, logs bytes.Buffer
			cmd, finish := command(&out, &logs, nil)
			args := []string{"update", "--root", project, "--cache-dir", cache}
			if asJSON {
				args = append(args, "--json")
			}
			cmd.SetArgs(args)
			err = cmd.ExecuteContext(t.Context())
			err = finish(err)
			if err == nil || !strings.Contains(err.Error(), "HTTP 404") {
				t.Fatalf("failed refresh silently reused its reviewed lock: %v", err)
			}
			after, err := lock.Load(project)
			if err != nil {
				t.Fatal(err)
			}
			const broken, healthy = "stemma/v1alpha1/MacSoftware/broken", "stemma/v1alpha1/MacSoftware/healthy"
			if !before.Inputs[broken]["source"].Equal(after.Inputs[broken]["source"]) || before.Inputs[healthy]["source"].Equal(after.Inputs[healthy]["source"]) {
				t.Fatalf("partial update wrote the wrong locks: %+v", after)
			}
			if asJSON {
				var report engine.Report
				if err := json.Unmarshal(out.Bytes(), &report); err != nil {
					t.Fatal(err)
				}
				if report.Error == "" || report.LockChanged == nil || !*report.LockChanged || len(report.Resources) != 3 || report.Resources[2].Error != "" || len(report.Resources[2].Inputs) != 1 || report.Summary.Changed != 1 || len(report.Resources[1].BlockedBy) != 1 || report.Resources[1].BlockedBy[0] != broken {
					t.Fatalf("incomplete JSON report: %+v", report)
				}
			} else {
				for _, want := range []string{"✗ MacSoftware/broken: failed\n", "  input source: download", "✗ MacSoftware/consumer: blocked\n  requires MacSoftware/broken\n", "✓ MacSoftware/healthy: healthy.pkg file changed\n", "3 resources: 1 updated, 1 failed, 1 blocked."} {
					if !strings.Contains(out.String(), want) {
						t.Fatalf("report missing %q: %s", want, out.String())
					}
				}
			}
			// Resource failures are already in the report; stderr holds notices.
			var notices string
			if !asJSON {
				notices = "! MacSoftware/healthy:\n  Source has no signature expectation\n  Run `stemma signature MacSoftware/healthy` to derive one.\n"
			}
			if logs.String() != notices {
				t.Fatalf("stderr repeated the report: %s", logs.String())
			}
		})
	}
}

func TestInspectInputFailureIsPrinted(t *testing.T) {
	root := t.TempDir()
	testproject.Write(t, filepath.Join(root, "stemma.yaml"), `apiVersion: stemma/v1alpha1
kind: Project
metadata: {name: inspection}
spec: {imports: ['*.software.yaml']}
---
apiVersion: stemma/v1alpha1
kind: BuildMacPkg
metadata: {name: example}
spec:
  inputs:
    vendor: {path: missing.zip}
  package: {identifier: org.example.wrapper, version: '1'}
  scripts: {postinstall: '#!/bin/sh'}
`)
	var out, logs bytes.Buffer
	cmd, finish := command(&out, &logs, nil)
	cmd.SetArgs([]string{"inspect", "BuildMacPkg/example", "--input", "vendor", "--path", "Missing.app", "--no-input-lock", "--root", root, "--cache-dir", t.TempDir()})
	err := cmd.ExecuteContext(t.Context())
	err = finish(err)
	if err == nil || out.Len() != 0 || !strings.Contains(logs.String(), "BuildMacPkg/example:") || !strings.Contains(logs.String(), "missing.zip") {
		t.Fatalf("error=%v stdout=%q stderr=%q", err, out.String(), logs.String())
	}
}

func TestIntunewinJSONIdentifiesTheGeneratedFile(t *testing.T) {
	source := t.TempDir()
	testproject.Write(t, filepath.Join(source, "setup.exe"), "synthetic input; never executed")
	output := filepath.Join(t.TempDir(), "output.intunewin")
	var stdout, stderr bytes.Buffer
	cmd, finish := command(&stdout, &stderr, nil)
	cmd.SetArgs([]string{"package", "intunewin", source, "setup.exe", output, "--json"})
	err := cmd.ExecuteContext(t.Context())
	err = finish(err)
	if err != nil {
		t.Fatal(err)
	}
	var result struct {
		Output    string `json:"output"`
		SetupFile string `json:"setupFile"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Output != output || result.SetupFile != "setup.exe" {
		t.Fatalf("output missing: %s", stdout.String())
	}
	if _, err := os.Stat(result.Output); err != nil {
		t.Fatal(err)
	}
	if stderr.Len() != 0 {
		t.Fatalf("machine activity: %s", stderr.String())
	}
}

func TestProfileFlagSelectsTheResourcesOfARun(t *testing.T) {
	project := t.TempDir()
	testproject.Write(t, filepath.Join(project, "stemma.yaml"), `apiVersion: stemma/v1alpha1
kind: Project
metadata: {name: profiles}
spec: {imports: ['*.software.yaml']}
---
apiVersion: stemma/v1alpha1
kind: MacSoftware
metadata: {name: plain}
spec:
  source: {path: plain.pkg}
---
apiVersion: stemma/v1alpha1
kind: MacSoftware
metadata: {name: captured}
profiles: [capture]
spec:
  source: {path: captured.pkg}
`)
	for _, name := range []string{"plain.pkg", "captured.pkg"} {
		if err := os.WriteFile(filepath.Join(project, name), []byte(name), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cache := t.TempDir()
	update := func(args ...string) ([]string, error) {
		t.Helper()
		var out, logs bytes.Buffer
		cmd, finish := command(&out, &logs, nil)
		cmd.SetArgs(append([]string{"update", "--json", "--root", project, "--cache-dir", cache}, args...))
		err := cmd.ExecuteContext(t.Context())
		err = finish(err)
		var report engine.Report
		if out.Len() > 0 {
			if err := json.Unmarshal(out.Bytes(), &report); err != nil {
				t.Fatal(err)
			}
		}
		var names []string
		for _, resource := range report.Resources {
			names = append(names, resource.Name)
		}
		return names, err
	}
	if names, err := update(); err != nil || !slices.Equal(names, []string{"plain"}) {
		t.Fatalf("update reported %v: %v", names, err)
	}
	if names, err := update("--profile", "capture"); err != nil || !slices.Equal(names, []string{"captured"}) {
		t.Fatalf("update --profile capture reported %v: %v", names, err)
	}
	if _, err := update("--profile", "capture", "MacSoftware/plain"); err == nil || !strings.Contains(err.Error(), "by profile or by name, not both") {
		t.Fatalf("a profile and a selector ran together: %v", err)
	}
	if _, err := update("--profile", "captures"); err == nil || !strings.Contains(err.Error(), `unknown profile "captures"; resources declare capture`) {
		t.Fatalf("an unknown profile selected a run: %v", err)
	}
}
