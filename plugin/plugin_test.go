package plugin_test

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/woodleighschool/stemma/internal/testutil/testproject"
	"github.com/woodleighschool/stemma/plugin"
)

func TestExecutableProtocol(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "echo")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	command := exec.CommandContext(t.Context(), "go", "build", "-o", binary, "./testdata/echo")
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("build fixture: %v\n%s", err, output)
	}
	t.Run("only declared credentials reach plugins", func(t *testing.T) {
		t.Setenv("STEMMA_TEST_UNRELATED_CREDENTIAL", "fixture")
		if _, err := plugin.Describe(t.Context(), binary); err != nil {
			t.Fatal(err)
		}
		config := raw(t, map[string]string{"token": "declared"})
		response, err := plugin.Run(t.Context(), binary, reconcileRequest(t, plugin.ReconcileRequest[json.RawMessage]{Method: "plan", Config: config}))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(response.Output, config) {
			t.Fatal("explicit plugin configuration was lost")
		}
	})
	t.Run("HTTPS trust follows the runner environment", func(t *testing.T) {
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		}))
		t.Cleanup(server.Close)
		caPath := filepath.Join(t.TempDir(), "ca.pem")
		if err := os.WriteFile(caPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}), 0o600); err != nil {
			t.Fatal(err)
		}
		emptyPath := filepath.Join(t.TempDir(), "empty.pem")
		if err := os.WriteFile(emptyPath, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		t.Setenv("SSL_CERT_DIR", t.TempDir())
		request := reconcileRequest(t, plugin.ReconcileRequest[json.RawMessage]{Method: "plan", Config: raw(t, map[string]string{"wait_url": server.URL})})
		for _, test := range []struct {
			name, file string
			trusted    bool
		}{
			{"untrusted", emptyPath, false},
			{"trusted", caPath, true},
			{"removed", emptyPath, false},
		} {
			t.Run(test.name, func(t *testing.T) {
				t.Setenv("SSL_CERT_FILE", test.file)
				_, err := plugin.Run(t.Context(), binary, request)
				if test.trusted && err != nil {
					t.Fatal(err)
				}
				if !test.trusted && (err == nil || !strings.Contains(err.Error(), "certificate signed by unknown authority")) {
					t.Fatalf("untrusted HTTPS error = %v", err)
				}
			})
		}
	})
	t.Run("logs stream before completion and obey the caller level", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()
		release := make(chan struct{})
		server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			select {
			case <-release:
			case <-r.Context().Done():
			}
		}))
		defer server.Close()
		logs := &notifyingWriter{seen: make(chan struct{})}
		ctx = plugin.WithLogger(ctx, slog.New(slog.NewTextHandler(logs, nil)).With("resource", "fixture"))
		result := make(chan error, 1)
		go func() {
			_, err := plugin.Run(ctx, binary, reconcileRequest(t, plugin.ReconcileRequest[json.RawMessage]{Method: "plan", Config: raw(t, map[string]string{"wait_url": server.URL})}))
			result <- err
		}()
		select {
		case <-logs.seen:
		case <-ctx.Done():
			close(release)
			t.Fatal("plugin did not stream its stage while running")
		}
		close(release)
		if err := <-result; err != nil {
			t.Fatal(err)
		}
		if text := logs.String(); strings.Contains(text, "Fixture request") || !strings.Contains(text, "resource=fixture") {
			t.Fatalf("plugin lost caller scope or log filtering: %s", text)
		}
		// Forwarded records keep the integer and duration types JSON erases.
		if text := logs.String(); !strings.Contains(text, "current=3145728 ") || !strings.Contains(text, "total=7340032 ") || !regexp.MustCompile(`elapsed=[0-9.]+[µm]?s `).MatchString(text) {
			t.Fatalf("plugin measurements lost their types: %s", text)
		}
		var debug bytes.Buffer
		debugCtx := plugin.WithLogger(t.Context(), slog.New(slog.NewTextHandler(&debug, &slog.HandlerOptions{Level: slog.LevelDebug})))
		if _, err := plugin.Run(debugCtx, binary, reconcileRequest(t, plugin.ReconcileRequest[json.RawMessage]{Method: "plan"})); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(debug.String(), "Fixture request") {
			t.Fatal("debug level did not reach the plugin")
		}
	})
	t.Run("one executable exposes resource and destination contracts", func(t *testing.T) {
		description, err := plugin.Describe(t.Context(), binary)
		if err != nil {
			t.Fatal(err)
		}
		descriptor := description.Descriptor
		if descriptor.Name != "echo" || len(descriptor.Operations) != 3 || descriptor.Operations[0].Name != "echo.build" || descriptor.Operations[2].Name != "echo.reconcile" || len(description.Unavailable) != 0 {
			t.Fatalf("descriptor = %+v", description)
		}
		if want := map[string]int{"resolve": plugin.ResolveInterface, "resource": plugin.ResourceInterface, "reconcile": plugin.ReconcileInterface}; !maps.Equal(descriptor.Interfaces, want) {
			t.Fatalf("interfaces = %v, want %v", descriptor.Interfaces, want)
		}
		facts := plugin.Facts{Version: plugin.FactsVersion, Subjects: []plugin.Subject{
			{ID: "package", Kind: "package", Package: &plugin.PackageFacts{Identifier: "org.example.package", Version: "4.2", HasPayload: true}},
			{ID: "app", Parent: "package", Kind: "application", Path: "Example.app", InstalledPath: "/Applications/Example.app", App: &plugin.AppFacts{BundleID: "org.example.app", Version: "4.1", Build: "402"}},
		}}
		request := plugin.ResourceRequest[json.RawMessage]{Identity: plugin.ResourceReference{APIVersion: "example.test/v1", Kind: "ExternalInstaller", Name: "fixture"}, Workspace: t.TempDir(), Inputs: map[string]plugin.Artifact{"vendor": {Filename: "Example.pkg", Format: "pkg", Facts: facts}}}
		response, err := plugin.Run(t.Context(), binary, plugin.Request{Operation: "echo.build", Method: "run", Input: raw(t, request)})
		if err != nil {
			t.Fatal(err)
		}
		var output plugin.ResourceResult
		if err := json.Unmarshal(response.Output, &output); err != nil {
			t.Fatal(err)
		}
		subjects := output.Artifacts["installer"].Facts.Subjects
		if output.Artifacts["installer"].Facts.Version != plugin.FactsVersion || len(subjects) != 2 || subjects[0].Package.Version != "4.2" || subjects[1].Parent != "package" || subjects[1].App.Version != "4.1" || subjects[1].App.Build != "402" {
			t.Fatalf("artifact facts lost: %+v", output)
		}
		if _, err := plugin.Run(t.Context(), binary, plugin.Request{Operation: "echo.build", Method: "apply", Input: raw(t, request)}); err == nil {
			t.Fatal("resource accepted undeclared apply method")
		}
	})
	t.Run("plan preserves opaque fields", func(t *testing.T) {
		for _, fields := range []string{"", `null`, `{}`, `{"description":null,"enabled":false,"groups":[],"options":{}}`} {
			request := plugin.ReconcileRequest[json.RawMessage]{Method: "plan", Config: json.RawMessage(`{}`), Metadata: json.RawMessage(fields)}
			response, err := plugin.Run(t.Context(), binary, reconcileRequest(t, request))
			if err != nil {
				t.Fatal(err)
			}
			result := reconcileResponse(t, response)
			if len(result.Fields) != 2 || string(result.Fields[0].After) != `{}` || string(result.Fields[1].After) != fields {
				t.Fatalf("presence changed for %q: %+v", fields, result)
			}
		}
	})
	t.Run("apply retains its changes through a partial failure", func(t *testing.T) {
		for _, fail := range []bool{false, true} {
			request := plugin.ReconcileRequest[json.RawMessage]{Method: "apply", Config: raw(t, map[string]bool{"fail": fail})}
			response, err := plugin.Run(t.Context(), binary, reconcileRequest(t, request))
			result := reconcileResponse(t, response)
			if (err != nil) != fail || len(result.Fields) != 1 || result.Fields[0].Field != "applied" {
				t.Fatalf("fail=%v: response=%+v error=%v", fail, result, err)
			}
			if fail && (response.Error != "later upload failed" || !strings.Contains(err.Error(), response.Error)) {
				t.Fatalf("handler error lost: response=%+v error=%v", response, err)
			}
		}
	})
	t.Run("configuration obeys its declared schema", func(t *testing.T) {
		request := plugin.ReconcileRequest[json.RawMessage]{Method: "plan", Config: json.RawMessage(`{"fail":"yes"}`)}
		if _, err := plugin.Run(t.Context(), binary, reconcileRequest(t, request)); err == nil || !strings.Contains(err.Error(), "config") {
			t.Fatalf("invalid configuration error = %v", err)
		}
	})
	t.Run("cancellation stops an active executable", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()
		server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			cancel()
			<-r.Context().Done()
		}))
		defer server.Close()
		request := plugin.ReconcileRequest[json.RawMessage]{Method: "apply", Config: raw(t, map[string]string{"wait_url": server.URL})}
		if _, err := plugin.Run(ctx, binary, reconcileRequest(t, request)); !errors.Is(err, context.Canceled) {
			t.Fatalf("cancellation error = %v", err)
		}
	})
	t.Run("cancellation retains a fully written response", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()
		server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			cancel()
			<-r.Context().Done()
		}))
		defer server.Close()
		testproject.Echo(t, map[string]string{"response": `{"output":{"fields":[{"field":"installer","after":"b"}]}}`, "wait_url": server.URL})
		response, err := plugin.Run(ctx, binary, plugin.Request{Method: "describe"})
		if !errors.Is(err, context.Canceled) || string(response.Output) != `{"fields":[{"field":"installer","after":"b"}]}` {
			t.Fatalf("cancellation lost buffered response: response=%+v err=%v", response, err)
		}
	})
	t.Run("request bound", func(t *testing.T) {
		fields := json.RawMessage(`{"padding":"` + strings.Repeat("x", 2<<20) + `"}`)
		request := plugin.ReconcileRequest[json.RawMessage]{Method: "plan", Metadata: fields}
		if _, err := plugin.Run(t.Context(), binary, reconcileRequest(t, request)); err != nil {
			t.Fatalf("bounded message rejected: %v", err)
		}
		request.Config = fields
		if _, err := plugin.Run(t.Context(), binary, reconcileRequest(t, request)); err == nil || !strings.Contains(err.Error(), "size limit") {
			t.Fatalf("oversized request error = %v", err)
		}
	})
	t.Run("reject malformed responses", func(t *testing.T) {
		for _, response := range []string{
			`{"output":{}}{}`, `null`, `[]`, `{"output":{}`, `{"error":7}`, `{"log":{"time":"2026-01-01T00:00:00Z","msg":"note"},"output":{}}`,
		} {
			testproject.Echo(t, map[string]string{"response": response})
			if _, err := plugin.Run(t.Context(), binary, plugin.Request{Method: "describe"}); err == nil {
				t.Errorf("accepted response %s", response)
			}
		}
	})
	t.Run("process errors retain partial output without diagnostics", func(t *testing.T) {
		testproject.Echo(t, map[string]string{"response": `{"output":{"fields":[{"field":"installer","after":"b"}]}}`, "fail": "1"})
		response, err := plugin.Run(t.Context(), binary, plugin.Request{Method: "describe"})
		if err == nil || len(reconcileResponse(t, response).Fields) != 1 || strings.Contains(err.Error(), "credential") {
			t.Fatalf("partial output=%s error=%v", response.Output, err)
		}
	})
	t.Run("an exit without a response names no diagnostics", func(t *testing.T) {
		testproject.Echo(t, map[string]string{"silent": "1"})
		_, err := plugin.Describe(t.Context(), binary)
		if err == nil || !strings.Contains(err.Error(), "exited without a response") || strings.Contains(err.Error(), "credential") {
			t.Fatalf("silent exit error = %v", err)
		}
	})
	t.Run("inherited output descriptors", func(t *testing.T) {
		const output = `{"fields":[{"field":"installer","after":"b"}]}`
		const response = `{"output":` + output + `}`
		for _, test := range []struct {
			name, stream, response, output, wantErr string
			fail, cancel                            bool
		}{
			{name: "stdout", stream: "stdout", response: response, output: output},
			{name: "stderr", stream: "stderr", response: response, output: output},
			{name: "missing response", stream: "stdout", response: `{"log":{"time":"2026-01-01T00:00:00Z","msg":"note"}}`, wantErr: "exited without a response"},
			{name: "malformed response", stream: "stdout", response: `{"output":`, wantErr: "plugin response:"},
			{name: "trailing message", stream: "stdout", response: response + "\n{}", output: output, wantErr: "message received after final response"},
			{name: "handler error", stream: "stdout", response: `{"output":` + output + `,"error":"later upload failed"}`, output: output, wantErr: "plugin: later upload failed"},
			{name: "process error", stream: "stdout", response: response, output: output, fail: true, wantErr: "exit status 1"},
			{name: "cancellation", stream: "stdout", response: response, cancel: true},
		} {
			t.Run(test.name, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
				defer cancel()
				started := make(chan struct{})
				release := make(chan struct{})
				server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
					close(started)
					if test.cancel {
						cancel()
					}
					select {
					case <-release:
					case <-r.Context().Done():
					}
				}))
				defer server.Close()
				defer close(release)
				settings := map[string]string{"inherit": test.stream, "hold_url": server.URL, "response": test.response}
				if test.fail {
					settings["fail"] = "1"
				}
				testproject.Echo(t, settings)
				got, err := plugin.Run(ctx, binary, plugin.Request{Method: "describe"})
				if test.cancel {
					if !errors.Is(err, context.Canceled) {
						t.Fatalf("cancellation error = %v", err)
					}
					return
				}
				select {
				case <-started:
				case <-ctx.Done():
					t.Fatal("descendant did not hold its inherited descriptor")
				}
				if test.wantErr == "" && err != nil || test.wantErr != "" && (err == nil || !strings.Contains(err.Error(), test.wantErr)) {
					t.Fatalf("error = %v, want %q", err, test.wantErr)
				}
				if string(got.Output) != test.output {
					t.Fatalf("output = %s, want %s", got.Output, test.output)
				}
			})
		}
	})
	t.Run("operations of another interface version are unavailable, not fatal", func(t *testing.T) {
		// A plugin built against another SDK: fields this SDK does not know,
		// a newer reconcile interface, an unknown kind, and a resolver this SDK can use.
		resolver := echoResolver("other.download")
		testproject.Echo(t, map[string]string{"response": string(raw(t, map[string]any{
			"handshake": "future",
			"output": map[string]any{
				"name": "other", "version": "2.0.0", "revision": "0123abcd", "channel": "beta",
				"interfaces": map[string]int{"resolve": plugin.ResolveInterface, "reconcile": plugin.ReconcileInterface + 1, "notify": 1},
				"operations": []any{
					resolver,
					map[string]any{"name": "other.publish", "kind": "reconcile", "methods": []string{"validate", "plan", "apply"}, "novel": map[string]bool{"required": true}},
					map[string]any{"name": "other.notify", "kind": "notify"},
				},
			},
		}))})
		description, err := plugin.Describe(t.Context(), binary)
		if err != nil {
			t.Fatal(err)
		}
		if description.Name != "other" || description.Version != "2.0.0" || description.Revision != "0123abcd" || len(description.Operations) != 1 || description.Operations[0].Name != "other.download" {
			t.Fatalf("usable operations = %+v", description)
		}
		if len(description.Unavailable) != 2 || description.Unavailable[0].Name != "other.publish" || !strings.Contains(description.Unavailable[0].Reason, fmt.Sprintf("reconcile interface %d; this Stemma uses %d", plugin.ReconcileInterface+1, plugin.ReconcileInterface)) || description.Unavailable[1].Name != "other.notify" {
			t.Fatalf("unavailable operations = %+v", description.Unavailable)
		}
	})
	t.Run("legacy acquisition and resource contracts are unavailable", func(t *testing.T) {
		testproject.Echo(t, map[string]string{"response": string(raw(t, map[string]any{"output": map[string]any{
			"name": "legacy", "version": "1.0.0", "interfaces": map[string]int{"resolve": 1, "resource": 1},
			"operations": []any{echoResolver("legacy.download"), map[string]any{"name": "legacy.build", "kind": "resource", "resource": map[string]string{"apiVersion": "example.test/v1", "kind": "LegacyBuild"}}},
		}}))})
		description, err := plugin.Describe(t.Context(), binary)
		if err != nil {
			t.Fatal(err)
		}
		if len(description.Operations) != 0 || len(description.Unavailable) != 2 {
			t.Fatalf("legacy operations = %+v", description)
		}
		for _, operation := range description.Unavailable {
			version := plugin.ResourceInterface
			if operation.Kind == "resolve" {
				version = plugin.ResolveInterface
			}
			if !strings.Contains(operation.Reason, fmt.Sprintf("interface 1; this Stemma uses %d", version)) {
				t.Fatalf("unclear incompatibility: %s", operation.Reason)
			}
		}
	})

	t.Run("unavailable operations still require valid identities", func(t *testing.T) {
		for _, operation := range []any{
			nil,
			map[string]any{"name": "", "kind": "reconcile"},
			map[string]any{"name": "other.publish", "kind": ""},
			map[string]any{"name": "other publish", "kind": "reconcile"},
			map[string]any{"name": "other.build", "kind": "resource"},
			map[string]any{"name": "other.build", "kind": "resource", "resource": map[string]string{"apiVersion": "example.test/v1"}},
		} {
			testproject.Echo(t, map[string]string{"response": string(raw(t, map[string]any{"output": map[string]any{
				"name": "other", "version": "2.0.0",
				"interfaces": map[string]int{"reconcile": plugin.ReconcileInterface + 1, "resource": plugin.ResourceInterface + 1},
				"operations": []any{operation},
			}}))})
			if _, err := plugin.Describe(t.Context(), binary); err == nil {
				t.Errorf("accepted operation identity %v", operation)
			}
		}
	})
}

type notifyingWriter struct {
	bytes.Buffer

	seen chan struct{}
	once sync.Once
}

func (w *notifyingWriter) Write(data []byte) (int, error) {
	n, err := w.Buffer.Write(data)
	if bytes.Contains(data, []byte("Waiting for fixture")) {
		w.once.Do(func() { close(w.seen) })
	}
	return n, err
}

func TestRegistryContracts(t *testing.T) {
	registry := plugin.New("fixture", "1")
	operation := echoOperation("fixture.echo")
	called := 0
	handler := func(_ context.Context, request plugin.Request) (plugin.Response, error) {
		called++
		if request.Method == "validate" {
			return plugin.Response{}, nil
		}
		return plugin.Response{Output: request.Input}, nil
	}
	if err := registry.Register(operation, handler); err != nil {
		t.Fatal(err)
	}
	if err := registry.Register(operation, handler); err == nil {
		t.Fatal("duplicate operation replaced original handler")
	}
	lookedUp, ok := registry.Lookup(operation.Name)
	if !ok || lookedUp.Name != operation.Name {
		t.Fatal("registered operation not found")
	}
	lookedUp.Methods[0] = "modified"
	lookedUp.InputSchema[0] = '!'
	if got, ok := registry.Lookup(operation.Name); !ok || got.Methods[0] == "modified" || !json.Valid(got.InputSchema) {
		t.Fatal("lookup exposed the registry's mutable contract")
	}
	if err := registry.Register(echoOperation("fixture.other"), handler); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"fixture.echo", "fixture.other"} {
		var out bytes.Buffer
		request := plugin.Request{Operation: name, Method: "run", Input: json.RawMessage(`{"value":7}`)}
		if err := plugin.Serve(t.Context(), bytes.NewReader(raw(t, request)), &out, registry); err != nil {
			t.Fatal(err)
		}
		var response plugin.Response
		if err := json.Unmarshal(out.Bytes(), &response); err != nil || response.Error != "" || string(response.Output) != `{"value":7}` {
			t.Fatalf("response=%s error=%v", out.Bytes(), err)
		}
	}
	if called != 2 {
		t.Fatalf("handler calls = %d", called)
	}
	for _, request := range []plugin.Request{
		{Operation: "missing", Method: "run", Input: json.RawMessage(`{"value":7}`)},
		{Operation: operation.Name, Method: "apply", Input: json.RawMessage(`{"value":7}`)},
		{Operation: operation.Name, Method: "run", Input: json.RawMessage(`{"value":"7"}`)},
		{Operation: operation.Name, Method: "run", Input: json.RawMessage(`{"value":7,"extra":true}`)},
	} {
		if _, err := registry.Handle(t.Context(), request); err == nil {
			t.Errorf("accepted invalid request %+v", request)
		}
	}
	if called != 2 {
		t.Fatalf("invalid request reached handler; calls = %d", called)
	}
	if _, err := registry.Handle(t.Context(), plugin.Request{Operation: operation.Name, Method: "validate", Input: json.RawMessage(`{"value":7}`)}); err != nil {
		t.Fatalf("validation required operation output: %v", err)
	}
	operation.Platforms = []string{"other/processor"}
	operation.Name = "fixture.unavailable"
	if err := registry.Register(operation, handler); err != nil {
		t.Fatal(err)
	}
	if _, err := registry.Handle(t.Context(), plugin.Request{Operation: operation.Name, Method: "run", Input: json.RawMessage(`{"value":7}`)}); err == nil || !strings.Contains(err.Error(), "runner") {
		t.Fatalf("unsupported runner error = %v", err)
	}
}

func TestRegistryChecksOutputAndPreservesPartialErrors(t *testing.T) {
	for _, fail := range []bool{false, true} {
		registry := plugin.New("fixture", "1")
		if err := registry.Register(echoOperation("fixture.echo"), func(context.Context, plugin.Request) (plugin.Response, error) {
			response := plugin.Response{Output: json.RawMessage(`{"object":{"id":7}}`)}
			if fail {
				return response, errors.New("later write failed")
			}
			return response, nil
		}); err != nil {
			t.Fatal(err)
		}
		response, err := registry.Handle(t.Context(), plugin.Request{Operation: "fixture.echo", Method: "run", Input: json.RawMessage(`{"value":7}`)})
		if err == nil {
			t.Fatal("accepted output missing a required contract field")
		}
		if string(response.Output) != `{"object":{"id":7}}` {
			t.Fatalf("partial failure output lost: %+v", response)
		}
		if !fail && !strings.Contains(err.Error(), "output") {
			t.Fatalf("output contract error = %v", err)
		}
	}
}

func TestRegistryConfigSchema(t *testing.T) {
	registry := plugin.New("fixture", "1")
	operation := echoOperation("fixture.echo")
	operation.ConfigSchema = json.RawMessage(`{"type":"object","properties":{"enabled":{"type":"boolean"}},"additionalProperties":false}`)
	operation.InputSchema = json.RawMessage(`true`)
	operation.OutputSchema = json.RawMessage(`true`)
	called := false
	if err := registry.Register(operation, func(_ context.Context, request plugin.Request) (plugin.Response, error) {
		called = true
		return plugin.Response{Output: request.Input}, nil
	}); err != nil {
		t.Fatal(err)
	}
	for _, config := range []string{`{}`, `{"enabled":false}`} {
		request := plugin.Request{Operation: operation.Name, Method: "run", Input: raw(t, struct {
			Config json.RawMessage `json:"config,omitempty"`
		}{json.RawMessage(config)})}
		response, err := registry.Handle(t.Context(), request)
		if err != nil || string(response.Output) != string(request.Input) {
			t.Fatalf("config %q changed: output=%s err=%v", config, response.Output, err)
		}
	}
	called = false
	for _, input := range []string{`{"config":null}`, `{"config":{"enabled":"false"}}`, `{"config":{"unknown":true}}`, `{"config":[]}`, `"not an object"`, `null`} {
		if _, err := registry.Handle(t.Context(), plugin.Request{Operation: operation.Name, Method: "run", Input: json.RawMessage(input)}); err == nil {
			t.Errorf("accepted invalid configuration input %s", input)
		}
	}
	if called {
		t.Fatal("invalid configuration reached the handler")
	}
}

func TestRejectMalformedDescriptors(t *testing.T) {
	for _, mutate := range []func(*plugin.Operation){
		func(op *plugin.Operation) { op.Name = "" },
		func(op *plugin.Operation) { op.Kind = "" },
		func(op *plugin.Operation) { op.Kind = "inspect" },
		func(op *plugin.Operation) { op.Resolver = &plugin.ResolverKind{Version: "1"} },
		func(op *plugin.Operation) { op.SideEffects = "unknown" },
		func(op *plugin.Operation) { op.Methods = nil },
		func(op *plugin.Operation) { op.Methods = []string{"describe"} },
		func(op *plugin.Operation) { op.Methods = []string{"run", "run"} },
		func(op *plugin.Operation) { op.Platforms = []string{"darwin"} },
		func(op *plugin.Operation) { op.InputSchema = json.RawMessage(`{"type":"nonsense"}`) },
		func(op *plugin.Operation) { op.ConfigSchema = json.RawMessage(`{"type":"nonsense"}`) },
		func(op *plugin.Operation) { op.OutputSchema = nil },
	} {
		operation := echoOperation("fixture.echo")
		mutate(&operation)
		if err := plugin.ValidateOperation(operation); err == nil {
			t.Errorf("accepted operation %+v", operation)
		}
	}
	op := echoOperation("fixture.echo")
	interfaces := map[string]int{"reconcile": plugin.ReconcileInterface}
	if err := plugin.ValidateDescriptor(plugin.Descriptor{Name: "fixture", Version: "1", Interfaces: interfaces, Operations: []plugin.Operation{op}}); err != nil {
		t.Fatal(err)
	}
	if err := plugin.ValidateDescriptor(plugin.Descriptor{Name: "fixture", Version: "1", Interfaces: interfaces, Operations: []plugin.Operation{op, op}}); err == nil || !strings.Contains(err.Error(), "more than once") {
		t.Fatalf("duplicate operation names: %v", err)
	}
	if err := plugin.ValidateDescriptor(plugin.Descriptor{Name: "fixture", Version: "1", Operations: []plugin.Operation{op}}); err == nil || !strings.Contains(err.Error(), "interface version") {
		t.Fatalf("missing interface version: %v", err)
	}
	if err := plugin.ValidateDescriptor(plugin.Descriptor{Name: "fixture"}); err == nil {
		t.Fatal("descriptor accepted absent provider version")
	}
}

func TestSchemaValidation(t *testing.T) {
	schema := json.RawMessage(`{"$schema":"https://json-schema.org/draft/2020-12/schema","type":"object","properties":{"items":{"type":"array","items":{"$ref":"#/$defs/item"},"minItems":1,"uniqueItems":true}},"required":["items"],"additionalProperties":false,"$defs":{"item":{"type":"integer","minimum":1}}}`)
	if err := plugin.ValidateSchema(schema, json.RawMessage(`{"items":[1,2]}`)); err != nil {
		t.Fatal(err)
	}
	for _, data := range []string{`{"items":[0]}`, `{"items":[1,1]}`, `{"items":[]}`, `{"items":["1"]}`, `{}`, `{"items":[1],"extra":true}`, `null`} {
		if err := plugin.ValidateSchema(schema, json.RawMessage(data)); err == nil {
			t.Errorf("accepted %s", data)
		}
	}
	for _, reference := range []string{"https://example.invalid/schema.json", "file:///etc/passwd", "./local.json"} {
		schema := raw(t, map[string]string{"$ref": reference})
		if err := plugin.ValidateSchema(schema, json.RawMessage(`{}`)); err == nil || !strings.Contains(err.Error(), "external schema resources") {
			t.Errorf("external reference %q error = %v", reference, err)
		}
	}
}

func TestServeAnswersMalformedRequestsWithAnError(t *testing.T) {
	for _, input := range []string{
		`{"method":"describe"}{"method":"describe"}`, `{"method":"describe"`, `{}`, `{"method":"observe"}`,
		`{"method":7}`, `null`, `[]`, `{"method":"run","operation":"fixture.echo"}`, `{"method":"run","input":{}}`,
	} {
		t.Run(input, func(t *testing.T) {
			registry := plugin.New("fixture", "1")
			var out bytes.Buffer
			err := plugin.Serve(t.Context(), strings.NewReader(input), &out, registry)
			var response plugin.Response
			if err == nil || json.Unmarshal(out.Bytes(), &response) != nil || response.Error == "" || len(response.Output) != 0 {
				t.Fatalf("error=%v response=%s", err, out.Bytes())
			}
		})
	}
}

func TestServeAnswersDescribeWhateverTheRequestCarries(t *testing.T) {
	registry := plugin.New("fixture", "1")
	if err := registry.Register(echoOperation("fixture.echo"), func(context.Context, plugin.Request) (plugin.Response, error) {
		return plugin.Response{}, nil
	}); err != nil {
		t.Fatal(err)
	}
	for _, input := range []string{
		`{"method":"describe"}`,
		`{"protocol":8,"method":"describe","operation":"fixture.echo","input":{},"deadline":"soon"}`,
		`{"method":"describe","operation":{"name":"fixture.echo"},"input":[],"log_level":{"level":"debug"}}`,
	} {
		var out bytes.Buffer
		if err := plugin.Serve(t.Context(), strings.NewReader(input), &out, registry); err != nil {
			t.Fatal(err)
		}
		var response struct {
			Output plugin.Descriptor `json:"output"`
		}
		if err := json.Unmarshal(out.Bytes(), &response); err != nil || response.Output.Name != "fixture" || response.Output.Interfaces["reconcile"] != plugin.ReconcileInterface {
			t.Fatalf("%s: describe answered %s (%v)", input, out.Bytes(), err)
		}
	}
}

func TestRunRejectsUnsupportedMethodBeforeStartingExecutable(t *testing.T) {
	for _, method := range []string{"", "observe", "execute"} {
		_, err := plugin.Run(t.Context(), filepath.Join(t.TempDir(), "missing-plugin"), plugin.Request{Method: method})
		if err == nil || !strings.Contains(err.Error(), "method") || !strings.Contains(err.Error(), "unsupported") {
			t.Fatalf("method %q: %v", method, err)
		}
	}
}

func TestServeBounds(t *testing.T) {
	var out bytes.Buffer
	called := false
	registry := plugin.New("fixture", "1")
	operation := echoOperation("fixture.echo")
	operation.OutputSchema = json.RawMessage(`true`)
	if err := registry.Register(operation, func(context.Context, plugin.Request) (plugin.Response, error) {
		called = true
		return plugin.Response{Output: json.RawMessage(`"` + strings.Repeat("x", 4<<20) + `"`)}, errors.New("partial error")
	}); err != nil {
		t.Fatal(err)
	}
	input := `{"operation":"fixture.echo","method":"run","input":{"padding":"` + strings.Repeat("x", 4<<20) + `"}}`
	if err := plugin.Serve(t.Context(), strings.NewReader(input), &out, registry); err == nil || !strings.Contains(err.Error(), "size limit") || called || !strings.Contains(out.String(), "size limit") {
		t.Fatalf("oversized request: error=%v handler called=%v response=%.200s", err, called, out.String())
	}
	out.Reset()
	input = `{"operation":"fixture.echo","method":"run","input":{"value":7}}`
	if err := plugin.Serve(t.Context(), strings.NewReader(input), &out, registry); err == nil || !strings.Contains(err.Error(), "size limit") || !called || out.Len() != 0 {
		t.Fatalf("oversized response: error=%v handler called=%v output size=%d", err, called, out.Len())
	}
}

func TestOversizedDiagnosticPreservesResponse(t *testing.T) {
	registry := plugin.New("fixture", "1")
	if err := registry.Register(echoOperation("fixture.echo"), func(ctx context.Context, request plugin.Request) (plugin.Response, error) {
		plugin.Logger(ctx).InfoContext(ctx, strings.Repeat("x", 4<<20))
		return plugin.Response{Output: request.Input}, nil
	}); err != nil {
		t.Fatal(err)
	}
	input := raw(t, plugin.Request{Operation: "fixture.echo", Method: "run", Input: json.RawMessage(`{"value":7}`)})
	var out bytes.Buffer
	if err := plugin.Serve(t.Context(), bytes.NewReader(input), &out, registry); err != nil {
		t.Fatal(err)
	}
	var response plugin.Response
	if err := json.Unmarshal(out.Bytes(), &response); err != nil || string(response.Output) != `{"value":7}` {
		t.Fatalf("diagnostic lost final result: response=%+v error=%v", response, err)
	}
}

func TestRegistryCancellation(t *testing.T) {
	registry := plugin.New("fixture", "1")
	ctx, cancel := context.WithCancel(t.Context())
	if err := registry.Register(echoOperation("fixture.echo"), func(ctx context.Context, _ plugin.Request) (plugin.Response, error) {
		cancel()
		return plugin.Response{Output: json.RawMessage(`{"object":{"id":7}}`)}, ctx.Err()
	}); err != nil {
		t.Fatal(err)
	}
	response, err := registry.Handle(ctx, plugin.Request{Operation: "fixture.echo", Method: "run", Input: json.RawMessage(`{"value":7}`)})
	if !errors.Is(err, context.Canceled) || len(response.Output) == 0 {
		t.Fatalf("cancellation lost error or partial output: response=%+v err=%v", response, err)
	}
}

func TestAppVersionKey(t *testing.T) {
	for _, test := range []struct{ name, short, build, want string }{
		{"short", "2.3.4", "2349", "CFBundleShortVersionString"},
		{"short with build suffix", "7.1.5 (84650)", "7.1.5.84650", "CFBundleShortVersionString"},
		{"missing short", "", "2349", "CFBundleVersion"},
		{"nonnumeric short", "banana", "2349", "CFBundleVersion"},
		{"without build", "banana", "", "CFBundleShortVersionString"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := (plugin.AppFacts{Version: test.short, Build: test.build}).VersionKey(); got != test.want {
				t.Fatalf("VersionKey() = %q, want %q", got, test.want)
			}
		})
	}
}

func echoOperation(name string) plugin.Operation {
	schema := json.RawMessage(`{"type":"object","properties":{"value":{"type":"integer"}},"required":["value"],"additionalProperties":false}`)
	return plugin.Operation{Name: name, Kind: "reconcile", InputSchema: schema, OutputSchema: schema, SideEffects: "none", Methods: []string{"validate", "run"}}
}

func echoResolver(name string) plugin.Operation {
	return plugin.Operation{Name: name, Kind: "resolve", Resolver: &plugin.ResolverKind{Version: "1"}, InputSchema: json.RawMessage(`true`), OutputSchema: json.RawMessage(`true`), SideEffects: "workspace", Methods: []string{"validate", "discover", "run"}}
}

func reconcileRequest(t *testing.T, request plugin.ReconcileRequest[json.RawMessage]) plugin.Request {
	t.Helper()
	return plugin.Request{Operation: "echo.reconcile", Method: request.Method, Input: raw(t, request)}
}

func reconcileResponse(t *testing.T, response plugin.Response) plugin.ReconcileResponse {
	t.Helper()
	var result plugin.ReconcileResponse
	if err := json.Unmarshal(response.Output, &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func raw(t *testing.T, value any) json.RawMessage {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// Destinations record the digest in the objects they publish, so it must not
// change for an identity.
func TestIdentityDigestIsStable(t *testing.T) {
	identity := plugin.Identity{Project: "catalog", Resource: plugin.ResourceReference{Kind: "MacSoftware", Name: "firefox"}, Destination: "jamf"}
	if got, want := identity.Digest(), "5168eb4696e1eb85cd086ef1f1d8412367f432432c699fb8babf61e98cf2538e"; got != want {
		t.Fatalf("digest = %s, want %s", got, want)
	}
}

func TestReconcileResponseChanged(t *testing.T) {
	for name, test := range map[string]struct {
		response plugin.ReconcileResponse
		want     bool
	}{
		"validate":                {plugin.ReconcileResponse{Metadata: json.RawMessage(`{}`)}, false},
		"same version":            {plugin.ReconcileResponse{Version: "1.0", Previous: "1.0"}, false},
		"no version reported":     {plugin.ReconcileResponse{Previous: "1.0"}, false},
		"new software":            {plugin.ReconcileResponse{Version: "1.0"}, true},
		"new version":             {plugin.ReconcileResponse{Version: "1.1", Previous: "1.0"}, true},
		"bytes replaced in place": {plugin.ReconcileResponse{Version: "1.0", Previous: "1.0", Uploads: []plugin.Upload{{Name: plugin.UploadInstaller, Filename: "app.pkg", After: "b"}}}, true},
		"field":                   {plugin.ReconcileResponse{Fields: []plugin.FieldChange{{Field: "description", After: json.RawMessage(`"x"`)}}}, true},
		"retention":               {plugin.ReconcileResponse{Version: "1.0", Previous: "1.0", Removed: []string{"0.9"}}, true},
	} {
		if got := test.response.Changed(); got != test.want {
			t.Errorf("%s: Changed() = %v, want %v", name, got, test.want)
		}
	}
}
