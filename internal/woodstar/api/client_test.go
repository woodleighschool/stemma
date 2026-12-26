package api

import (
	"encoding/json"
	"encoding/pem"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
)

func TestAPICreateDoesNotRetry(t *testing.T) {
	var attempts atomic.Int32
	remote, _ := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts.Add(1)
		w.Header().Set("Retry-After", "0")
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	if err := remote.request(t.Context(), http.MethodPost, "/api/munki/software", map[string]any{"name": "Example"}, nil); err == nil || attempts.Load() != 1 {
		t.Fatalf("non-idempotent create attempts=%d err=%v", attempts.Load(), err)
	}
}

func TestAPIResponsePreservesLargeIDs(t *testing.T) {
	remote, _ := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"id":9007199254740993}`)
	}))
	var result map[string]any
	if err := remote.request(t.Context(), http.MethodGet, "/api/munki/software/9007199254740993", nil, &result); err != nil {
		t.Fatal(err)
	}
	if id, _ := result["id"].(json.Number); id.String() != "9007199254740993" {
		t.Fatalf("ID lost precision: %v", result)
	}
}

// testClient connects to a TLS server for handler and returns the server's origin.
func testClient(t *testing.T, handler http.Handler) (*Client, string) {
	t.Helper()
	server := httptest.NewTLSServer(handler)
	t.Cleanup(server.Close)
	caPath := filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(caPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}), 0o600); err != nil {
		t.Fatal(err)
	}
	// httptest TLS servers share a certificate, including after Go caches roots.
	t.Setenv("SSL_CERT_FILE", caPath)
	t.Setenv("SSL_CERT_DIR", t.TempDir())
	remote := New(Config{URL: server.URL, APIKey: "synthetic-key"})
	t.Cleanup(func() { _ = remote.Close() })
	return remote, server.URL
}

func TestObserveReadsPastSoftwareDetailLimit(t *testing.T) {
	for _, total := range []int{1, 1001} {
		t.Run(strconv.Itoa(total), func(t *testing.T) {
			items := make([]any, total)
			for i := range items {
				items[i] = map[string]any{"id": i + 1, "software": map[string]int{"id": 1}, "version": strconv.Itoa(i + 1)}
			}
			var extra atomic.Int32
			remote, _ := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/api/munki/software":
					_, _ = io.WriteString(w, `{"items":[{"id":1,"name":"Policy"}],"count":1}`)
				case "/api/munki/software/1":
					_ = json.NewEncoder(w).Encode(map[string]any{"id": 1, "name": "Policy", "packages": items[:min(total, 1000)]})
				case "/api/munki/packages":
					extra.Add(1)
					params := r.URL.Query()
					page, _ := strconv.Atoi(params.Get("page"))
					size, _ := strconv.Atoi(params.Get("per_page"))
					if params.Get("software_id") != "1" || page < 1 || size < 1 || (page-1)*size >= total {
						http.Error(w, "unexpected scope", http.StatusBadRequest)
						return
					}
					_ = json.NewEncoder(w).Encode(map[string]any{"items": items[(page-1)*size : min(page*size, total)], "count": total})
				default:
					http.NotFound(w, r)
				}
			}))
			got, err := remote.Observe(t.Context(), "Policy", strconv.Itoa(total))
			if err != nil || got.Package == nil || got.Package.ID != int64(total) || len(got.Software.Packages) != total || (total == 1 && extra.Load() != 0) {
				t.Fatalf("package=%v extra reads=%d: %v", got.Package, extra.Load(), err)
			}
		})
	}
}

func TestFindSoftwareRejectsIncompleteDiscovery(t *testing.T) {
	for _, body := range []string{`{}`, `{"items":[],"count":1}`, `{"items":[{"name":"Other"}],"count":0}`} {
		remote, _ := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, body) }))
		if _, err := remote.FindSoftware(t.Context(), "Missing"); err == nil {
			t.Errorf("accepted %s as evidence that software is missing", body)
		}
	}
}
