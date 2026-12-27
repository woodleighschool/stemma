package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/woodleighschool/stemma/internal/diskimage"
	"github.com/woodleighschool/stemma/internal/lock"
	"github.com/woodleighschool/stemma/internal/munki"
	"github.com/woodleighschool/stemma/internal/testutil/testarchive"
	"github.com/woodleighschool/stemma/internal/testutil/testevidence"
	"github.com/woodleighschool/stemma/internal/testutil/testproject"
	"github.com/woodleighschool/stemma/internal/woodstar/api"
	"github.com/woodleighschool/stemma/plugin"
	"howett.net/plist"
)

const policyProject = `apiVersion: stemma/v1alpha1
kind: Project
metadata:
  name: policies
spec:
  imports:
    - '*.software.yaml'
  destinations:
    first:
      operation: munki
      config:
        path: first
    second:
      operation: munki
      config:
        path: second
---
apiVersion: stemma/v1alpha1
kind: MacSoftware
metadata:
  name: policy
spec:
  destinations:
    first:
      pkginfo:
        installer_type: nopkg
        version: '1'
        description: original
        installcheck_script: |
          #!/bin/sh
          exit 1
    second:
      pkginfo:
        installer_type: nopkg
        version: '1'
        installcheck_script: |
          #!/bin/sh
          exit 1
`

func TestPublicationInvokesRequestedMethod(t *testing.T) {
	for _, method := range []string{"plan", "apply"} {
		t.Run(method, func(t *testing.T) {
			filename := filepath.Join(t.TempDir(), "stemma.yaml")
			testproject.Write(t, filename, policyProject)
			var calls []string
			change := plugin.FieldChange{Field: "description", Before: json.RawMessage(`"original"`), After: json.RawMessage(`"edited"`)}
			handler := func(_ context.Context, request plugin.ReconcileRequest[json.RawMessage]) (plugin.ReconcileResponse, error) {
				if request.Prepared {
					calls = append(calls, request.Method+"/"+request.Identity.Destination)
				}
				return plugin.ReconcileResponse{Metadata: request.Metadata, Fields: []plugin.FieldChange{change}, Origins: map[string]string{"description": "explicit"}}, nil
			}
			report, err := Run(t.Context(), Options{ConfigPath: filename, CacheDir: t.TempDir(), Method: method, Handlers: map[string]reconcileHandler{"munki": handler}})
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(calls, []string{method + "/first", method + "/second"}) {
				t.Fatalf("publication calls: %v", calls)
			}
			for _, publication := range report.Resources[0].Publications {
				if len(publication.Metadata) == 0 || publication.Deferred != "" || !reflect.DeepEqual(publication.Fields, []plugin.FieldChange{change}) || publication.Origins["description"] != "explicit" || publication.Status != StatusChanged {
					t.Fatalf("publication report: %+v", publication)
				}
			}
		})
	}
}

func TestInterruptedPublicationRetainsCompletedDestinations(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "stemma.yaml")
	testproject.Write(t, filename, policyProject)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var streamed []ResourceReport
	report, err := Run(ctx, Options{
		ConfigPath: filename, CacheDir: t.TempDir(), Method: "apply",
		Handlers: map[string]reconcileHandler{"munki": func(_ context.Context, request plugin.ReconcileRequest[json.RawMessage]) (plugin.ReconcileResponse, error) {
			if request.Method != "apply" {
				return plugin.ReconcileResponse{}, nil
			}
			if request.Identity.Destination == "second" {
				cancel()
				return plugin.ReconcileResponse{}, ctx.Err()
			}
			return plugin.ReconcileResponse{Version: "2", Previous: "1"}, nil
		}},
		ResourceDone: func(resource ResourceReport) error {
			streamed = append(streamed, resource)
			return nil
		},
	})
	if !errors.Is(err, context.Canceled) || len(report.Resources) != 1 || len(streamed) != 1 {
		t.Fatalf("interrupted report=%+v streamed=%+v error=%v", report, streamed, err)
	}
	resource := report.Resources[0]
	if resource.Status != StatusFailed || resource.Error == "" || report.Summary.Failed != 1 {
		t.Fatalf("unfinished resource reported success: %+v", report)
	}
	if publication := resource.Publications[0]; publication.Destination != "first" || publication.Status != StatusChanged || publication.Version != "2" {
		t.Fatalf("completed publication lost: %+v", resource)
	}
}

func TestSourceFreePublicationAndIndependentFailures(t *testing.T) {
	root := t.TempDir()
	filename := filepath.Join(root, "stemma.yaml")
	testproject.Write(t, filename, policyProject)
	options := Options{ConfigPath: filename, CacheDir: t.TempDir(), Method: "apply"}
	report, err := Run(t.Context(), options)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Resources) != 1 || len(report.Resources[0].Artifacts) != 0 || len(report.Resources[0].Publications) != 2 {
		t.Fatalf("incomplete sourcefree result: %+v", report)
	}
	options.Method = "plan"
	if _, err := Run(t.Context(), options); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, ".stemma", "state")); !os.IsNotExist(err) {
		t.Fatal("publication kept local destination state")
	}
	testproject.Write(t, filename, strings.Replace(policyProject, "description: original", "description: edited", 1))
	options.Method = "apply"
	if _, err = Run(t.Context(), options); err != nil {
		t.Fatal(err)
	}
	applied := []string{}
	options.Handlers = map[string]reconcileHandler{"munki": func(_ context.Context, request plugin.ReconcileRequest[json.RawMessage]) (plugin.ReconcileResponse, error) {
		if request.Method == "apply" && request.Identity.Destination == "first" {
			return plugin.ReconcileResponse{}, errors.New("unavailable")
		}
		if request.Method == "apply" {
			applied = append(applied, request.Identity.Destination)
			return plugin.ReconcileResponse{Version: "1"}, nil
		}
		return plugin.ReconcileResponse{}, nil
	}}
	var completed []ResourceReport
	options.ResourceDone = func(result ResourceReport) error {
		if len(result.Publications) != 2 || len(applied) != 1 {
			t.Fatalf("resource completed before independent destinations: %+v", result)
		}
		completed = append(completed, result)
		return nil
	}
	var logs bytes.Buffer
	ctx := plugin.WithLogger(t.Context(), slog.New(slog.NewJSONHandler(&logs, nil)))
	report, err = Run(ctx, options)
	if err == nil || len(applied) != 1 || applied[0] != "second" || report.Resources[0].Publications[1].Status != StatusChanged {
		t.Fatalf("independent destination was blocked: %+v %v", report, err)
	}
	if !reflect.DeepEqual(completed, report.Resources) {
		t.Fatalf("streamed results differ from final report: %+v", completed)
	}
	failed := false
	for line := range bytes.SplitSeq(bytes.TrimSpace(logs.Bytes()), []byte{'\n'}) {
		var record struct {
			Message     string `json:"msg"`
			Destination string `json:"destination"`
			Error       string `json:"error"`
		}
		if err := json.Unmarshal(line, &record); err != nil {
			t.Fatal(err)
		}
		if record.Destination == "first" {
			failed = failed || record.Error != ""
			if record.Message == "Destination planned" || record.Message == "Destination applied" {
				t.Fatalf("failed destination logged success: %s", line)
			}
		}
	}
	if !failed {
		t.Fatal("failed destination was not logged")
	}
}

func TestPartialFailureReportsCompletedChangesWithoutSuccess(t *testing.T) {
	root := t.TempDir()
	filename := filepath.Join(root, "stemma.yaml")
	testproject.Write(t, filename, policyProject)
	failure := errors.New("upload failed")
	options := Options{ConfigPath: filename, CacheDir: t.TempDir(), Method: "apply", Handlers: map[string]reconcileHandler{"munki": func(_ context.Context, request plugin.ReconcileRequest[json.RawMessage]) (plugin.ReconcileResponse, error) {
		if request.Method == "apply" {
			return plugin.ReconcileResponse{Fields: []plugin.FieldChange{{Field: "description", After: json.RawMessage(`"edited"`)}}}, failure
		}
		return plugin.ReconcileResponse{}, nil
	}}}
	report, err := Run(t.Context(), options)
	if !errors.Is(err, failure) {
		t.Fatal(err)
	}
	for _, publication := range report.Resources[0].Publications {
		if len(publication.Fields) != 1 || publication.Error == "" || publication.Status != StatusFailed {
			t.Fatalf("failed apply lost its completed changes or reported success: %+v", publication)
		}
	}
}

func TestNativeValidationBeforeAcquisition(t *testing.T) {
	root := t.TempDir()
	filename := filepath.Join(root, "stemma.yaml")
	manifest := strings.Replace(policyProject, "  destinations:\n    first:\n      pkginfo:", "  source:\n    path: missing.pkg\n  destinations:\n    first:\n      pkginfo:", 1)
	manifest = strings.Replace(manifest, "description: original", "unattended_install: invalid", 1)
	testproject.Write(t, filename, manifest)
	_, err := Run(t.Context(), Options{ConfigPath: filename, CacheDir: t.TempDir(), Method: "apply"})
	if err == nil || !strings.Contains(err.Error(), "unattended_install") {
		t.Fatalf("invalid native field reached acquisition: %v", err)
	}
}

// TestOpenReleasesAPartialSessionOnFailure covers a project whose lock
// cannot be read while its plugins load: opening fails before any operation
// runs and releases what it had acquired instead of panicking.
func TestOpenReleasesAPartialSessionOnFailure(t *testing.T) {
	root := t.TempDir()
	filename := filepath.Join(root, "stemma.yaml")
	manifest := strings.Replace(policyProject, "  imports:\n", "  plugins:\n    missing:\n      path: plugins/missing\n  imports:\n", 1)
	testproject.Write(t, filename, manifest)
	if err := errors.Join(os.Mkdir(lock.Path(root), 0o755), os.WriteFile(filepath.Join(lock.Path(root), "plugins.yaml"), []byte("version: [\n"), 0o644)); err != nil {
		t.Fatal(err)
	}
	_, err := Run(t.Context(), Options{ConfigPath: filename, CacheDir: t.TempDir(), Method: "apply"})
	if err == nil || !strings.Contains(err.Error(), "lock") {
		t.Fatalf("unreadable lock: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".stemma", "project.lock")); err != nil {
		t.Fatalf("project lock was not created: %v", err)
	}
	if unlock, err := lock.Lock(t.Context(), root); err != nil {
		t.Fatalf("project lock still held after the failed open: %v", err)
	} else {
		_ = unlock()
	}
}

func TestOpenEvidencePreservesNativeTypes(t *testing.T) {
	effective, _, err := resolveMetadata(plugin.ResourceResult{}, map[string]any{"count": "{{ evidence.vendor.count }}", "enabled": "{{ evidence.vendor.enabled }}"}, plugin.Facts{}, map[string]json.RawMessage{"vendor": json.RawMessage(`{"count":4,"enabled":false}`)})
	if err != nil || effective["count"] != float64(4) || effective["enabled"] != false {
		t.Fatalf("evidence handoff: %+v %v", effective, err)
	}
	nested, _, err := resolveMetadata(plugin.ResourceResult{}, map[string]any{"minimum": "{{ evidence.homebrew.cask.macos }}"}, plugin.Facts{}, map[string]json.RawMessage{"homebrew": json.RawMessage(`{"cask":{"macos":"27"}}`)})
	if err != nil || nested["minimum"] != "27" {
		t.Fatalf("nested evidence path: %+v %v", nested, err)
	}
	if _, _, err := resolveMetadata(plugin.ResourceResult{}, map[string]any{"value": "{{ evidence.missing.value }}"}, plugin.Facts{}, nil); err == nil {
		t.Fatal("missing evidence accepted")
	}
}

func TestSourceFreeCannotSilentlySkipVerification(t *testing.T) {
	root := t.TempDir()
	filename := filepath.Join(root, "stemma.yaml")
	manifest := strings.Replace(policyProject, "spec:\n  destinations:\n    first:\n      pkginfo:", "spec:\n  signatures:\n    - subject: {path: .}\n      signer: apple:developer-id:SMLKBTR495\n  destinations:\n    first:\n      pkginfo:", 1)
	testproject.Write(t, filename, manifest)
	if _, err := Run(t.Context(), Options{ConfigPath: filename, CacheDir: t.TempDir(), Method: "apply"}); err == nil || !strings.Contains(err.Error(), "require a source") {
		t.Fatalf("sourcefree verification was skipped: %v", err)
	}
}

func TestResourceWorkStaysInItsResourceTree(t *testing.T) {
	installer, err := os.ReadFile("../apple/testdata/fixture.pkg")
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(installer) }))
	defer server.Close()
	filename := filepath.Join(t.TempDir(), "stemma.yaml")
	testproject.Write(t, filename, fmt.Sprintf(`apiVersion: stemma/v1alpha1
kind: Project
metadata: {name: scopes}
spec:
  imports: ['*.software.yaml']
  destinations:
    repo: {operation: munki, config: {path: repo}}
---
apiVersion: stemma/v1alpha1
kind: MacSoftware
metadata: {name: app}
spec:
  source: {url: %s/app.pkg}
  destinations:
    repo: {pkginfo: {catalogs: [testing]}}
`, server.URL))
	cache := t.TempDir()
	for _, method := range []string{"update", "prepare", "plan", "apply"} {
		var logs bytes.Buffer
		ctx := plugin.WithLogger(t.Context(), slog.New(slog.NewJSONHandler(&logs, nil)))
		if _, err := Run(ctx, Options{ConfigPath: filename, CacheDir: cache, Method: method}); err != nil {
			t.Fatal(err)
		}
		// Terminal progress groups stages by resource; a project stage open
		// around resource work would show one operation in two trees.
		var project []string
		acquired := false
		for line := range bytes.SplitSeq(bytes.TrimSpace(logs.Bytes()), []byte{'\n'}) {
			var record struct {
				Message  string `json:"msg"`
				Resource string `json:"resource"`
				Start    bool   `json:"stage"`
				End      bool   `json:"stage_result"`
			}
			if err := json.Unmarshal(line, &record); err != nil {
				t.Fatal(err)
			}
			if bytes.Count(line, []byte(`"resource":`)) > 1 {
				t.Fatalf("%s repeated the resource scope: %s", method, line)
			}
			switch {
			case record.Resource == "" && record.Start:
				project = append(project, record.Message)
			case record.Resource == "" && record.End:
				project = slices.DeleteFunc(project, func(message string) bool { return message == record.Message })
			case record.Start && len(project) > 0:
				t.Fatalf("%s started %s inside project stages %v", method, record.Message, project)
			}
			acquired = acquired || record.Start && record.Message == "Acquiring input" && record.Resource == "MacSoftware/app"
		}
		if !acquired {
			t.Fatalf("%s did not acquire within the resource tree: %s", method, logs.String())
		}
	}
}

func TestSerialPreparationFinishesEachResourceBeforeAcquiringTheNext(t *testing.T) {
	for _, cancelDuringValidation := range []bool{false, true} {
		t.Run(fmt.Sprintf("cancel=%t", cancelDuringValidation), func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			var mu sync.Mutex
			var events []string
			record := func(event string) {
				mu.Lock()
				defer mu.Unlock()
				events = append(events, event)
			}
			// Distinct packages, since preparation fetches content it does not hold.
			packages := map[string][]byte{"/a.pkg": testPackage(t, "com.example.a"), "/b.pkg": testPackage(t, "com.example.b")}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				record("acquire " + r.URL.Path)
				_, _ = w.Write(packages[r.URL.Path])
			}))
			defer server.Close()
			root := t.TempDir()
			manifest := `apiVersion: stemma/v1alpha1
kind: Project
metadata: {name: sequential}
spec:
  imports: ['*.software.yaml']
  destinations:
    repo: {operation: munki, config: {path: repo}}
`
			for _, name := range []string{"a", "b"} {
				manifest += fmt.Sprintf(`---
apiVersion: stemma/v1alpha1
kind: MacSoftware
metadata: {name: %s}
spec:
  source: {url: %s/%s.pkg}
  destinations:
    repo: {pkginfo: {catalogs: [testing]}}
`, name, server.URL, name)
			}
			filename := filepath.Join(root, "stemma.yaml")
			testproject.Write(t, filename, manifest)
			// Update locks the inputs into another cache, so preparation acquires them.
			if _, err := Run(t.Context(), Options{ConfigPath: filename, CacheDir: t.TempDir(), Method: "update"}); err != nil {
				t.Fatal(err)
			}
			locked, err := testproject.ReadLock(root)
			if err != nil {
				t.Fatal(err)
			}
			mu.Lock()
			events = nil
			mu.Unlock()
			var logs bytes.Buffer
			ctx = plugin.WithLogger(ctx, slog.New(slog.NewJSONHandler(&logs, nil)))
			report, err := Run(ctx, Options{
				ConfigPath: filename, CacheDir: t.TempDir(), Method: "prepare", Jobs: 1,
				Handlers: map[string]reconcileHandler{"munki": func(_ context.Context, request plugin.ReconcileRequest[json.RawMessage]) (plugin.ReconcileResponse, error) {
					if request.Prepared {
						record("validate " + request.Identity.Resource.Name)
						if cancelDuringValidation {
							cancel()
							return plugin.ReconcileResponse{}, ctx.Err()
						}
					}
					return plugin.ReconcileResponse{}, nil
				}},
				ResourceDone: func(result ResourceReport) error { record("done " + result.Name); return nil },
			})
			mu.Lock()
			defer mu.Unlock()
			if cancelDuringValidation {
				if !errors.Is(err, context.Canceled) || len(report.Resources) != 0 || report.Summary.NotReached != 2 || report.LockChanged != nil {
					t.Fatalf("cancellation did not stop the run: %+v %v", report, err)
				}
				if got := strings.Join(events, ", "); got != "acquire /a.pkg, validate a" {
					t.Fatalf("work continued after cancellation: %s", got)
				}
				if strings.Contains(logs.String(), "Preparation failed") || strings.Contains(logs.String(), "Destination failed") {
					t.Fatalf("cancellation logged ordinary failures: %s", logs.String())
				}
				if after, err := testproject.ReadLock(root); err != nil || !bytes.Equal(after, locked) {
					t.Fatalf("cancelled run changed the lock: %v", err)
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}
				if got := strings.Join(events, ", "); got != "acquire /a.pkg, validate a, done a, acquire /b.pkg, validate b, done b" {
					t.Fatalf("resource work was split into passes: %s", got)
				}
			}
		})
	}
}

func TestApplyKeepsCrossedPublicationDependenciesIndependent(t *testing.T) {
	parts := strings.Split(policyProject, "\n---\n")
	manifest := parts[0]
	for _, name := range []string{"a", "b"} {
		resource := strings.Replace(parts[1], "name: policy", "name: "+name, 1)
		if name == "a" {
			resource = strings.Replace(resource, "description: original", "requires: [{resource: {kind: MacSoftware, name: b}}]", 1)
		}
		if name == "b" {
			at := strings.Index(resource, "    second:")
			resource = resource[:at] + strings.Replace(resource[at:], "pkginfo:", "pkginfo:\n        requires: [{resource: {kind: MacSoftware, name: a}}]", 1)
		}
		manifest += "\n---\n" + resource
	}
	filename := filepath.Join(t.TempDir(), "stemma.yaml")
	testproject.Write(t, filename, manifest)
	applied := map[string][]string{}
	report, err := Run(t.Context(), Options{
		ConfigPath: filename, CacheDir: t.TempDir(), Method: "apply", Jobs: 2,
		Handlers: map[string]reconcileHandler{"munki": func(_ context.Context, request plugin.ReconcileRequest[json.RawMessage]) (plugin.ReconcileResponse, error) {
			if request.Method == "apply" {
				dest := request.Identity.Destination
				applied[dest] = append(applied[dest], request.Identity.Resource.Name)
			}
			return plugin.ReconcileResponse{}, nil
		}},
	})
	if err != nil || len(report.Resources) != 2 {
		t.Fatalf("crossed destinations blocked execution: %+v %v", report, err)
	}
	if !slices.Equal(applied["first"], []string{"b", "a"}) || !slices.Equal(applied["second"], []string{"a", "b"}) {
		t.Fatalf("publication order by destination: %v", applied)
	}
}

func TestPublicationBlockStaysWithItsDestination(t *testing.T) {
	parts := strings.Split(policyProject, "\n---\n")
	manifest := parts[0]
	for _, name := range []string{"hub", "editor", "tools"} {
		resource := strings.Replace(parts[1], "name: policy", "name: "+name, 1)
		if name != "hub" {
			resource = strings.Replace(resource, "description: original", "requires: [{resource: {kind: MacSoftware, name: hub}}]", 1)
		}
		manifest += "\n---\n" + resource
	}
	filename := filepath.Join(t.TempDir(), "stemma.yaml")
	testproject.Write(t, filename, manifest)
	for _, method := range []string{"plan", "apply"} {
		t.Run(method, func(t *testing.T) {
			handler := func(_ context.Context, req plugin.ReconcileRequest[json.RawMessage]) (plugin.ReconcileResponse, error) {
				if req.Method != method {
					return plugin.ReconcileResponse{}, nil
				}
				name := req.Identity.Resource.Name
				if req.Identity.Destination == "first" {
					if name != "hub" {
						t.Fatalf("called blocked publication %s", name)
					}
					return plugin.ReconcileResponse{}, errors.New("hub unavailable")
				}
				if name == "tools" {
					return plugin.ReconcileResponse{}, errors.New("tools unavailable")
				}
				return plugin.ReconcileResponse{Version: "1"}, nil
			}
			report, err := Run(t.Context(), Options{ConfigPath: filename, CacheDir: t.TempDir(), Method: method, Handlers: map[string]reconcileHandler{"munki": handler}})
			if err == nil || report.Summary.Failed != 2 || report.Summary.Blocked != 1 || strings.Contains(err.Error(), "/editor") {
				t.Fatalf("wrong failure attribution: %+v, %v", report, err)
			}
			for _, item := range report.Resources {
				if item.Name == "hub" {
					continue
				}
				first, second := item.Publications[0], item.Publications[1]
				if first.Status != StatusBlocked || !slices.Equal(first.BlockedBy, []string{"stemma/v1alpha1/MacSoftware/hub"}) {
					t.Fatalf("missing publication dependency: %+v", item)
				}
				if item.Name == "editor" && (item.Status != StatusBlocked || second.Status != StatusChanged) ||
					item.Name == "tools" && (item.Status != StatusFailed || second.Status != StatusFailed) {
					t.Fatalf("lost independent outcome: %+v", item)
				}
			}
		})
	}
}

func TestApplyOrdersRequiredResourcesAndLeavesOthersToDestinations(t *testing.T) {
	parts := strings.Split(policyProject, "\n---\n")
	manifest := parts[0]
	for _, name := range []string{"agent", "suite"} {
		resource := strings.Replace(parts[1], "name: policy", "name: "+name, 1)
		if name == "agent" {
			resource = strings.ReplaceAll(resource, "pkginfo:", "pkginfo:\n        requires: [{resource: {kind: MacSoftware, name: suite}}, GarageBand]")
		}
		manifest += "\n---\n" + resource
	}
	filename := filepath.Join(t.TempDir(), "stemma.yaml")
	testproject.Write(t, filename, manifest)
	applied := map[string][]string{}
	report, err := Run(t.Context(), Options{
		ConfigPath: filename, CacheDir: t.TempDir(), Method: "apply",
		Handlers: map[string]reconcileHandler{"munki": func(_ context.Context, request plugin.ReconcileRequest[json.RawMessage]) (plugin.ReconcileResponse, error) {
			if request.Method == "apply" {
				dest := request.Identity.Destination
				applied[dest] = append(applied[dest], request.Identity.Resource.Name)
			}
			return plugin.ReconcileResponse{}, nil
		}},
	})
	if err != nil || len(report.Resources) != 2 {
		t.Fatalf("external reference blocked execution: %+v %v", report, err)
	}
	if !slices.Equal(applied["first"], []string{"suite", "agent"}) || !slices.Equal(applied["second"], []string{"suite", "agent"}) {
		t.Fatalf("publication order by destination: %v", applied)
	}
}

func TestApplyDoesNotSelectPublicationPeers(t *testing.T) {
	parts := strings.Split(policyProject, "\n---\n")
	consumer := strings.Replace(parts[1], "name: policy", "name: consumer", 1)
	consumer = strings.ReplaceAll(consumer, "pkginfo:", "pkginfo:\n        requires: [{resource: {kind: MacSoftware, name: peer}}]")
	peer := strings.Replace(parts[1], "name: policy", "name: peer", 1)
	peer = strings.ReplaceAll(peer, "pkginfo:", "pkginfo:\n        name: Native Peer")
	filename := filepath.Join(t.TempDir(), "stemma.yaml")
	testproject.Write(t, filename, parts[0]+"\n---\n"+consumer+"\n---\n"+peer)
	var applied []string
	report, err := Run(t.Context(), Options{ConfigPath: filename, CacheDir: t.TempDir(), Method: "apply", Resources: []string{"consumer"}, Handlers: map[string]reconcileHandler{"munki": func(_ context.Context, request plugin.ReconcileRequest[json.RawMessage]) (plugin.ReconcileResponse, error) {
		if request.Identity.Resource.Name != "consumer" {
			t.Fatalf("unselected peer invoked: %+v", request.Identity)
		}
		if request.Method == "apply" {
			var metadata struct {
				Pkginfo struct {
					Name string `json:"name"`
				} `json:"pkginfo"`
			}
			if err := json.Unmarshal(request.Peers["stemma/v1alpha1/MacSoftware/peer"], &metadata); err != nil || metadata.Pkginfo.Name != "Native Peer" {
				t.Fatalf("peer metadata lost: %+v, %v", metadata, err)
			}
			applied = append(applied, request.Identity.Destination)
		}
		return plugin.ReconcileResponse{}, nil
	}}})
	if err != nil || len(report.Resources) != 1 || !slices.Equal(applied, []string{"first", "second"}) {
		t.Fatalf("unexpected selected publications: %+v, %v, %v", report, applied, err)
	}
}

func TestApplyChecksEachResourcesReviewedInputsBeforeWriting(t *testing.T) {
	root := t.TempDir()
	filename := filepath.Join(root, "stemma.yaml")
	parts := strings.Split(policyProject, "\n---\n")
	manifest := parts[0]
	installer, err := os.ReadFile("../apple/testdata/fixture.pkg")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a", "b"} {
		if err := os.WriteFile(filepath.Join(root, name+".pkg"), installer, 0o644); err != nil {
			t.Fatal(err)
		}
		resource := strings.Replace(parts[1], "name: policy", "name: "+name, 1)
		resource = strings.Replace(resource, "spec:\n", "spec:\n  source: {path: "+name+".pkg}\n", 1)
		manifest += "\n---\n" + resource
	}
	testproject.Write(t, filename, manifest)
	options := Options{ConfigPath: filename, CacheDir: t.TempDir(), Method: "update"}
	if _, err := Run(t.Context(), options); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "b.pkg"), []byte("changed"), 0o644); err != nil {
		t.Fatal(err)
	}
	writes := 0
	options.Method = "apply"
	options.Handlers = map[string]reconcileHandler{"munki": func(_ context.Context, request plugin.ReconcileRequest[json.RawMessage]) (plugin.ReconcileResponse, error) {
		if request.Method == "apply" {
			if request.Identity.Resource.Name != "a" {
				t.Fatalf("published unreviewed input: %+v", request.Identity)
			}
			writes++
		}
		return plugin.ReconcileResponse{}, nil
	}}
	if report, err := Run(t.Context(), options); err == nil || !strings.Contains(err.Error(), "local input content changed") || writes != 2 || len(report.Resources) != 2 {
		t.Fatalf("apply did not isolate the stale resource: writes=%d report=%+v error=%v", writes, report, err)
	}
}

// TestReleaseArchiveApplicationPublishesADiskImage follows a GitHub release: one
// MacSoftware acquires the ZIP, verifies the bundle's signer and publishes a disk
// image that Munki installs without declared copy or detection fields.
func TestReleaseArchiveApplicationPublishesADiskImage(t *testing.T) {
	release := t.TempDir()
	if err := os.CopyFS(filepath.Join(release, "WoodSweep.app"), os.DirFS("../apple/testdata/SignedFixture.app")); err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(t.TempDir(), "WoodSweep-1.2.3.zip")
	testarchive.Zip(t, archive, release)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, archive) }))
	defer server.Close()
	root := t.TempDir()
	filename := filepath.Join(root, "stemma.yaml")
	testproject.Write(t, filename, fmt.Sprintf(`apiVersion: stemma/v1alpha1
kind: Project
metadata: {name: release}
spec:
  imports: ['*.software.yaml']
  destinations:
    repo: {operation: munki, config: {path: repo}}
---
apiVersion: stemma/v1alpha1
kind: MacSoftware
metadata: {name: woodsweep}
spec:
  source: {url: %s/WoodSweep-1.2.3.zip}
  signatures: [{subject: {path: WoodSweep.app}, signer: 'apple:developer-id:SMLKBTR495'}]
  destinations:
    repo: {pkginfo: {catalogs: [testing]}}
`, server.URL))
	options := Options{ConfigPath: filename, CacheDir: t.TempDir(), Method: "update"}
	if _, err := Run(t.Context(), options); err != nil {
		t.Fatal(err)
	}
	options.Method = "apply"
	report, err := Run(t.Context(), options)
	if err != nil {
		t.Fatal(err)
	}
	installer := report.Resources[0].Artifacts["installer"]
	if installer.Format != "dmg" || installer.Filename != "woodsweep-1.2.3.dmg" || testevidence.Signatures(installer.Evidence) == nil {
		t.Fatalf("installer = %+v", installer)
	}
	pkginfos, err := filepath.Glob(filepath.Join(root, "repo/pkgsinfo/*.plist"))
	if err != nil || len(pkginfos) != 1 {
		t.Fatalf("pkginfo files %v: %v", pkginfos, err)
	}
	data, err := os.ReadFile(pkginfos[0])
	if err != nil {
		t.Fatal(err)
	}
	var pkginfo struct {
		InstallerType string `plist:"installer_type"`
		Location      string `plist:"installer_item_location"`
		Version       string `plist:"version"`
		ItemsToCopy   []struct {
			SourceItem      string `plist:"source_item"`
			DestinationPath string `plist:"destination_path"`
		} `plist:"items_to_copy"`
		Installs []struct {
			Path     string `plist:"path"`
			BundleID string `plist:"CFBundleIdentifier"`
		} `plist:"installs"`
	}
	if _, err := plist.Unmarshal(data, &pkginfo); err != nil {
		t.Fatal(err)
	}
	if pkginfo.InstallerType != "copy_from_dmg" || pkginfo.Version != "1.2.3" || len(pkginfo.ItemsToCopy) != 1 || pkginfo.ItemsToCopy[0].SourceItem != "WoodSweep.app" || pkginfo.ItemsToCopy[0].DestinationPath != "/Applications" || len(pkginfo.Installs) != 1 || pkginfo.Installs[0].Path != "/Applications/WoodSweep.app" || pkginfo.Installs[0].BundleID != "au.edu.vic.woodleigh.stemma.fixture" {
		t.Fatalf("pkginfo = %+v", pkginfo)
	}
	published, err := diskimage.Open(t.Context(), filepath.Join(root, "repo/pkgs", filepath.FromSlash(pkginfo.Location)))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = published.Close() }()
	if info, err := fs.Stat(published, "WoodSweep.app"); err != nil || !info.IsDir() {
		t.Fatalf("published image lacks the application: %v", err)
	}
}

func TestUpdateReportsOnlySavedInputs(t *testing.T) {
	for _, partial := range []bool{false, true} {
		t.Run(fmt.Sprintf("partial=%t", partial), func(t *testing.T) {
			root := t.TempDir()
			filename := filepath.Join(root, "stemma.yaml")
			parts := strings.Split(policyProject, "\n---\n")
			manifest := parts[0]
			for _, name := range []string{"a", "b", "c"} {
				if err := os.WriteFile(filepath.Join(root, name+".pkg"), []byte("fixture "+name), 0o644); err != nil {
					t.Fatal(err)
				}
				resource := strings.Replace(parts[1], "name: policy", "name: "+name, 1)
				resource = strings.Replace(resource, "spec:\n", "spec:\n  source: {path: "+name+".pkg}\n", 1)
				manifest += "\n---\n" + resource
			}
			testproject.Write(t, filename, manifest)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			options := Options{ConfigPath: filename, CacheDir: t.TempDir(), Method: "update"}
			var streamed []ResourceReport
			options.ResourceDone = func(item ResourceReport) error {
				streamed = append(streamed, item)
				if item.Status == StatusChanged {
					data, err := os.ReadFile(filepath.Join(root, "stemma.lock", "MacSoftware", item.Name+".yaml"))
					if err != nil || !bytes.Contains(data, []byte(item.Inputs[0].After.Content.SHA256)) {
						t.Fatalf("success preceded persistence: %s, %v", data, err)
					}
					// Whichever transfer finishes first, it must be the only
					// durable result when the writer fails or cancels the run.
					for _, name := range []string{"a", "b", "c"} {
						if name == item.Name {
							continue
						}
						path := filepath.Join(root, "stemma.lock", "MacSoftware", name+".yaml")
						if _, err := os.Stat(path); !os.IsNotExist(err) {
							t.Fatalf("saved %s before reporting %s: %v", name, item.Name, err)
						}
						if partial {
							if err := os.Mkdir(path, 0o755); err != nil {
								t.Fatal(err)
							}
						}
					}
				}
				if !partial {
					cancel()
				}
				return nil
			}
			report, err := Run(ctx, options)
			if partial {
				if err == nil || report.Summary.Changed != 1 || report.Summary.Failed != 1 || report.Summary.NotReached != 1 || len(streamed) != 2 || streamed[1].Status != StatusFailed || len(streamed[1].Inputs) != 0 {
					t.Fatalf("partial save: %+v, %v", report, err)
				}
			} else {
				if !errors.Is(err, context.Canceled) || report.Summary.Changed != 1 || report.Summary.NotReached != 2 || len(streamed) != 1 {
					t.Fatalf("cancel after save: %+v, %v", report, err)
				}
				if locked, err := lock.Load(root); err != nil || len(locked.Inputs) != 1 {
					t.Fatalf("saved inputs lost: %+v, %v", locked, err)
				}
			}
		})
	}
}

func TestPublicationReportsWithholdSecretsBeforeStreaming(t *testing.T) {
	const current, previous = "new-credential", "old-credential"
	t.Setenv("STEMMA_TEST_DESCRIPTION", current)
	filename := filepath.Join(t.TempDir(), "stemma.yaml")
	project := strings.Replace(policyProject, "description: original", "description: '{{ env.STEMMA_TEST_DESCRIPTION }}'", 1)
	testproject.Write(t, filename, project)
	for _, method := range []string{"prepare", "plan", "apply"} {
		t.Run(method, func(t *testing.T) {
			var received bool
			handler := func(_ context.Context, req plugin.ReconcileRequest[json.RawMessage]) (plugin.ReconcileResponse, error) {
				if req.Identity.Destination == "first" && req.Prepared {
					received = bytes.Contains(req.Metadata, []byte(current))
				}
				response := plugin.ReconcileResponse{Metadata: req.Metadata}
				if req.Method == "validate" {
					return response, nil
				}
				response.Fields = []plugin.FieldChange{
					{Field: "pkginfo.installcheck_script", Before: json.RawMessage(`"echo old-credential"`), After: json.RawMessage(`"exit 1"`)},
					{Field: "detection", Before: json.RawMessage(`[{"type":"script","script":"echo old-credential"}]`)},
					{Field: "pkginfo.installer_environment", Before: json.RawMessage(`{"TOKEN":"old-credential"}`), After: json.RawMessage(`{}`)},
				}
				if req.Identity.Destination == "first" {
					response.Version, response.Previous = current, previous
					response.Uploads = []plugin.Upload{{Name: "installer", Filename: current, Reason: previous}}
					response.Removed = []string{previous}
					response.Repairs = []string{current}
					response.Origins = map[string]string{"pkginfo.description": current}
					response.Fields = append(response.Fields, plugin.FieldChange{Field: "pkginfo.description", Before: json.RawMessage(`"old-credential"`), After: json.RawMessage(`"new-credential"`)})
				}
				return response, nil
			}
			check := func(value any) {
				t.Helper()
				data, err := json.Marshal(value)
				if err != nil {
					t.Fatal(err)
				}
				for _, private := range []string{current, previous, "#!/bin/sh", "exit 1"} {
					if bytes.Contains(data, []byte(private)) {
						t.Fatalf("%T contains a private value", value)
					}
				}
				if method != "prepare" && !bytes.Contains(data, []byte("pkginfo.description")) {
					t.Fatal("lost name of changed field")
				}
			}
			var streamed int
			report, err := Run(t.Context(), Options{
				ConfigPath: filename, CacheDir: t.TempDir(), Method: method,
				Handlers:     map[string]reconcileHandler{"munki": handler},
				ResourceDone: func(resource ResourceReport) error { streamed++; check(resource); return nil },
			})
			if err != nil {
				t.Fatal(err)
			}
			if received != (method != "prepare") || streamed != 1 {
				t.Fatalf("received secret = %v, streamed = %d", received, streamed)
			}
			check(report)
		})
	}
}

func TestPrivateDestinationFailureDoesNotEchoMetadata(t *testing.T) {
	const secret = "private-in-a-plugin-error"
	t.Setenv("STEMMA_TEST_DESCRIPTION", secret)
	filename := filepath.Join(t.TempDir(), "stemma.yaml")
	testproject.Write(t, filename, strings.Replace(policyProject, "description: original", "description: '{{ env.STEMMA_TEST_DESCRIPTION }}'", 1))
	for _, failure := range []string{"validate", "plan", "apply"} {
		t.Run(failure, func(t *testing.T) {
			var logs bytes.Buffer
			ctx := plugin.WithLogger(t.Context(), slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
			handler := func(ctx context.Context, req plugin.ReconcileRequest[json.RawMessage]) (plugin.ReconcileResponse, error) {
				if req.Identity.Destination == "first" && req.Method == failure {
					plugin.Logger(ctx).InfoContext(ctx, "Looking up label", "detail", secret)
					if failure == "plan" {
						return plugin.ReconcileResponse{}, fmt.Errorf("label %s: %w", secret, api.StatusError{Method: http.MethodGet, Path: "/labels/" + secret, Status: http.StatusForbidden})
					}
					return plugin.ReconcileResponse{}, fmt.Errorf("unknown label %q", secret)
				}
				return plugin.ReconcileResponse{Metadata: req.Metadata}, nil
			}
			method := failure
			if failure == "validate" {
				method = "plan"
			}
			report, err := Run(ctx, Options{ConfigPath: filename, CacheDir: t.TempDir(), Method: method, Handlers: map[string]reconcileHandler{"munki": handler}})
			if err == nil {
				t.Fatal("private failure succeeded")
			}
			data, marshalErr := json.Marshal(report)
			if marshalErr != nil {
				t.Fatal(marshalErr)
			}
			if strings.Contains(logs.String()+err.Error()+string(data), secret) {
				t.Fatal("environment value escaped through a destination diagnostic")
			}
			if failure == "plan" && (!strings.Contains(err.Error(), "HTTP 403") || !bytes.Contains(data, []byte("HTTP 403"))) {
				t.Errorf("missing safe status in error or report: %v", err)
			}
			if !strings.Contains(err.Error(), "first") || !strings.Contains(err.Error(), "withheld") {
				t.Errorf("missing failure context: %v", err)
			}
		})
	}
}

func TestRetentionSeesSelectedDeclarationsBeforeDependentsRun(t *testing.T) {
	t.Setenv("STEMMA_TEST_NOTE", "value-only-for-consumer")
	parts := strings.Split(policyProject, "\n---\n")
	resource := func(name string) string {
		return "\n---\n" + strings.Replace(parts[1], "name: policy", "name: "+name, 1)
	}
	base := strings.Replace(resource("base"), "pkginfo:", "retention: {keep: 1}\n      pkginfo:", 1)
	consumer := strings.Replace(resource("consumer"), "description: original", "description: '{{ env.STEMMA_TEST_NOTE }}'\n        requires: [{resource: {kind: MacSoftware, name: base}, version: '0.9'}]", 1)
	filename := filepath.Join(t.TempDir(), "stemma.yaml")
	testproject.Write(t, filename, parts[0]+base+consumer+resource("other"))
	var checked bool
	_, err := Run(t.Context(), Options{ConfigPath: filename, CacheDir: t.TempDir(), Method: "apply", Resources: []string{"base", "consumer"},
		Handlers: map[string]reconcileHandler{"munki": func(_ context.Context, request plugin.ReconcileRequest[json.RawMessage]) (plugin.ReconcileResponse, error) {
			if request.Method == "apply" && request.Identity.Resource.Name == "base" {
				if request.Identity.Destination == "first" {
					checked = true
					payload, _ := json.Marshal(request.Pins)
					data := string(payload)
					if len(request.Peers) != 0 || len(request.Pins) != 1 || !strings.Contains(data, `"version":"0.9"`) || strings.Contains(data, "description") || strings.Contains(data, "value-only-for-consumer") {
						t.Errorf("unexpected retention declarations: %s", data)
					}
				} else if len(request.Peers) != 0 || len(request.Pins) != 0 {
					t.Errorf("other connection: unexpected dependencies %v, %v", request.Peers, request.Pins)
				}
			}
			return plugin.ReconcileResponse{}, nil
		}}})
	if err != nil || !checked {
		t.Fatalf("retention reached=%v, %v", checked, err)
	}
}

// With one worker the consumer is guaranteed to release its old pin first.
// Planning still sees that pin remotely. An apply must not prune more merely
// because it observed a write earlier in its own run.
func TestRetentionDefersPinsReleasedByAnotherPublication(t *testing.T) {
	parts := strings.Split(policyProject, "\n---\n")
	resource := func(name string) string {
		return "\n---\n" + strings.Replace(parts[1], "name: policy", "name: "+name, 1)
	}
	consumer := strings.Replace(resource("a-consumer"), "pkginfo:", "pkginfo:\n        requires: []", 1)
	base := strings.Replace(resource("z-base"), "pkginfo:", "retention: {keep: 1}\n      pkginfo:\n        requires: [{resource: {kind: MacSoftware, name: a-consumer}}]", 1)
	filename := filepath.Join(t.TempDir(), "stemma.yaml")
	testproject.Write(t, filename, parts[0]+consumer+base)
	var released, checked bool
	_, err := Run(t.Context(), Options{
		ConfigPath: filename, CacheDir: t.TempDir(), Method: "apply", Jobs: 1,
		Handlers: map[string]reconcileHandler{"munki": func(_ context.Context, request plugin.ReconcileRequest[json.RawMessage]) (plugin.ReconcileResponse, error) {
			if request.Method == "apply" && request.Identity.Destination == "first" {
				if request.Identity.Resource.Name == "a-consumer" {
					released = true
					return plugin.ReconcileResponse{Fields: []plugin.FieldChange{
						{Field: "pkginfo.requires", Before: json.RawMessage(`["z-base--0.8"]`), After: json.RawMessage(`[]`)},
						{Field: "pkginfo.installcheck_script", Before: json.RawMessage(`"private historical script"`)},
					}}, nil
				}
				checked = true
				forward := string(request.Peers["stemma/v1alpha1/MacSoftware/a-consumer"])
				if !strings.Contains(forward, `"requires":[]`) || strings.Contains(forward, "z-base--0.8") {
					t.Errorf("forward metadata: %s", forward)
				}
				payload, _ := json.Marshal(request.Pins)
				data := string(payload)
				if !released || !strings.Contains(data, "z-base--0.8") || strings.Contains(data, "script") {
					t.Errorf("need the previous pin and no script, released=%v metadata=%s", released, data)
				}
			}
			return plugin.ReconcileResponse{}, nil
		}},
	})
	if err != nil || !checked {
		t.Fatalf("retention reached=%v, %v", checked, err)
	}
}

func TestRetentionResolvesPinsThroughAnUnselectedNativeAlias(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "stemma.yaml")
	parts := strings.Split(policyProject, "\n---\n")
	item := func(name, metadata string) string {
		data := strings.Replace(parts[1], "name: policy", "name: "+name, 1)
		return "\n---\n" + strings.Replace(data, "description: original", metadata, 1)
	}
	base := strings.Replace(item("base", "name: Native"), "pkginfo:", "retention: {keep: 1}\n      pkginfo:", 1)
	cache := t.TempDir()
	run := func(method string, want int, names ...string) {
		t.Helper()
		report, err := Run(t.Context(), Options{ConfigPath: filename, CacheDir: cache, Method: method, Resources: names, Jobs: 1})
		if err != nil || report.Summary.Removed != want {
			t.Fatalf("%s %v: removed %d, want %d: %v", method, names, report.Summary.Removed, want, err)
		}
	}
	testproject.Write(t, filename, parts[0]+base)
	run("apply", 0, "base")
	base = strings.Replace(base, "version: '1'", "version: '2'", 1)
	alias := item("alias", "name: Native")
	consumer := item("consumer", "requires: [{resource: {kind: MacSoftware, name: alias}, version: '1'}]")
	testproject.Write(t, filename, parts[0]+base+alias+consumer)
	run("plan", 0, "base", "consumer")
	run("apply", 0, "base", "consumer")
	testproject.Write(t, filename, parts[0]+base+alias+item("consumer", "requires: []"))
	run("apply", 0, "consumer")
	run("plan", 1, "base")
	run("apply", 1, "base")
	run("apply", 0, "base")
}

func TestRetentionProtectsDependenciesAcrossRepositoryAliases(t *testing.T) {
	for _, path := range []string{"first", "./first"} {
		t.Run(path, func(t *testing.T) {
			root := t.TempDir()
			filename := filepath.Join(root, "stemma.yaml")
			header := strings.Replace(strings.Split(policyProject, "\n---\n")[0], "path: second", "path: "+path, 1)
			software := func(name, destination, version, links string) string {
				return fmt.Sprintf(`
---
apiVersion: stemma/v1alpha1
kind: MacSoftware
metadata: {name: %s}
spec:
  destinations:
    %s:
      retention: {keep: 1}
      pkginfo:
        installer_type: nopkg
        version: '%s'
        requires: %s
        installcheck_script: 'exit 1'
`, name, destination, version, links)
			}
			options := Options{ConfigPath: filename, CacheDir: t.TempDir(), Jobs: 1}
			run := func(method string) {
				t.Helper()
				options.Method = method
				report, err := Run(t.Context(), options)
				if err != nil || report.Summary.Removed != 0 {
					t.Fatalf("%s removed %d: %v", method, report.Summary.Removed, err)
				}
			}
			testproject.Write(t, filename, header+software("editor", "first", "1", "[]"))
			run("apply")
			testproject.Write(t, filename, header+software("editor", "first", "2", "[]")+software("viewer", "second", "1", "[editor--1]"))
			run("plan")
			run("apply")
			run("apply")
		})
	}
}

func TestWoodstarPinsFollowTheServerAndTheReferringAlias(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "stemma.yaml")
	testproject.Write(t, filename, `apiVersion: stemma/v1alpha1
kind: Project
metadata: {name: aliases}
spec:
  imports: ['*.software.yaml']
  destinations:
    one:
      operation: woodstar
      config: {url: 'https://example.invalid', api_key: first}
    two:
      operation: woodstar
      config: {url: 'https://EXAMPLE.invalid:443/', api_key: second}
    unrelated:
      operation: woodstar
      config: {url: 'https://other.invalid', api_key: third}
---
apiVersion: stemma/v1alpha1
kind: MacSoftware
metadata: {name: editor}
spec:
  destinations:
    one:
      retention: {keep: 1}
      pkginfo: {name: Editor--Beta, installer_type: nopkg, version: '2'}
---
apiVersion: stemma/v1alpha1
kind: MacSoftware
metadata: {name: alias}
spec:
  destinations:
    one:
      pkginfo: {name: Editor, installer_type: nopkg, version: '1'}
    two:
      pkginfo: {name: Editor--Beta, installer_type: nopkg, version: '1'}
---
apiVersion: stemma/v1alpha1
kind: MacSoftware
metadata: {name: viewer}
spec:
  destinations:
    one:
      pkginfo:
        installer_type: nopkg
        version: '1'
        requires: [{resource: {kind: MacSoftware, name: alias}, version: '3'}]
    two:
      pkginfo:
        installer_type: nopkg
        version: '1'
        requires: [{resource: {kind: MacSoftware, name: alias}, version: '1'}]
    unrelated:
      pkginfo: {installer_type: nopkg, version: '1', requires: [unrelated--1]}
`)
	var checked bool
	_, err := Run(t.Context(), Options{ConfigPath: filename, CacheDir: t.TempDir(), Method: "plan", Resources: []string{"editor", "viewer"}, Jobs: 1,
		Handlers: map[string]reconcileHandler{"woodstar": func(_ context.Context, req plugin.ReconcileRequest[json.RawMessage]) (plugin.ReconcileResponse, error) {
			if req.Method == "plan" && req.Identity.Resource.Name == "editor" {
				checked = true
				names, known := munki.PendingReferences(req.Pins)
				if !known || len(names) != 2 || !names["Editor--3"] || !names["Editor--Beta--1"] {
					t.Errorf("alias-specific pins: %v, resolved %v", names, known)
				}
			}
			return plugin.ReconcileResponse{}, nil
		}},
	})
	if err != nil || !checked {
		t.Fatalf("editor plan reached=%v: %v", checked, err)
	}
}
