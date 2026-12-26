package source

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/woodleighschool/stemma/plugin"
)

func TestAcquisitionIsTransientAndRecreatedForLockedFetch(t *testing.T) {
	body := "installer"
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(body)))
	secret := "first-secret"
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.URL.Query().Get("signature") != secret || r.Header.Get("Authorization") != "Bearer "+secret {
			t.Error("runtime credentials not supplied")
		}
		_, _ = io.WriteString(w, body)
	}))
	defer server.Close()
	m := manager(t)
	resolver := Resolver{
		Version: "1", Fingerprint: func(plugin.Input) (string, error) { return fingerprint("stable-declaration") },
		Discover: func(context.Context, plugin.Input) (Discovery, error) {
			return Discovery{Origin: json.RawMessage(`{"release":"1"}`), Content: &Content{SHA256: digest, Filename: "app.pkg", Mode: 0o644}}, nil
		},
		Acquire: func(context.Context, plugin.Input, Entry) (Acquisition, error) {
			return Acquisition{Download: &Download{URL: server.URL + "/app?signature=" + secret, Headers: map[string]string{"Authorization": "Bearer " + secret}, Filename: "app.pkg", SHA256: digest}}, nil
		},
	}
	if err := m.Register("vendor", resolver); err != nil {
		t.Fatal(err)
	}
	input := plugin.Input{Resolver: "vendor"}
	entry, err := m.Resolve(t.Context(), input)
	if err != nil || requests != 0 {
		t.Fatalf("discovery: %v requests=%d", err, requests)
	}
	encoded, _ := json.Marshal(entry)
	if strings.Contains(string(encoded), secret) || strings.Contains(string(encoded), "download") {
		t.Fatalf("transient acquisition persisted: %s", encoded)
	}
	secret = "rotated-secret"
	resolver.Discover = func(context.Context, plugin.Input) (Discovery, error) {
		t.Fatal("locked fetch rediscovered")
		return Discovery{}, nil
	}
	cold := New(m.Store, m.Root, false)
	if err := cold.Register("vendor", resolver); err != nil {
		t.Fatal(err)
	}
	if _, err := cold.FetchLocked(t.Context(), input, entry); err != nil || requests != 1 {
		t.Fatalf("cold replay: %v requests=%d", err, requests)
	}
}

func TestAcquisitionRejectsAmbiguousResults(t *testing.T) {
	for _, request := range []Acquisition{{}, {Download: &Download{URL: "https://example.test/app.pkg"}, Artifact: &plugin.Artifact{Path: "unexpected"}}} {
		m := manager(t)
		resolver := Resolver{Acquire: func(context.Context, plugin.Input, Entry) (Acquisition, error) {
			return request, nil
		}}
		if _, _, err := m.acquire(t.Context(), resolver, plugin.Input{}, Entry{}, nil); err == nil {
			t.Fatal("accepted ambiguous acquisition")
		}
	}
}

func TestInterruptedRedirectIdentifiesOnlyTheFailingHost(t *testing.T) {
	m := manager(t)
	m.Client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host == "cdn.example" {
			return nil, io.ErrUnexpectedEOF
		}
		location := "https://cdn.example/private-path?signature=secret"
		return &http.Response{StatusCode: http.StatusFound, Header: http.Header{"Location": {location}}, Body: http.NoBody, Request: r}, nil
	})
	_, _, err := m.download(t.Context(), Download{URL: "https://vendor.example/app.pkg"}, nil)
	if err == nil || err.Error() != "download cdn.example: unexpected EOF" {
		t.Errorf("redirect failure: %v", err)
	}
}

func TestDownloadRejectsHTTPSDowngrade(t *testing.T) {
	for _, intermediate := range []bool{false, true} {
		t.Run(fmt.Sprintf("intermediate=%t", intermediate), func(t *testing.T) {
			m := manager(t)
			requests := 0
			m.Client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
				requests++
				target := "http://person:password@mirror.example/app.pkg?token=private#secret"
				if intermediate && requests == 1 {
					target = "https://redirect.example/release?token=private"
				}
				return &http.Response{StatusCode: http.StatusFound, Header: http.Header{"Location": {target}}, Body: io.NopCloser(strings.NewReader("")), Request: r}, nil
			})
			_, _, err := m.download(t.Context(), Download{URL: "https://vendor.example/app.pkg?token=private"}, nil)
			from, wantRequests := "https://vendor.example/app.pkg", 1
			if intermediate {
				from, wantRequests = "https://redirect.example/release", 2
			}
			want := "download failed: HTTPS downgrade blocked: " + from + " → http://mirror.example/app.pkg"
			if err == nil || err.Error() != want || requests != wantRequests {
				t.Fatalf("error=%v, want %q; requests=%d, want %d", err, want, requests, wantRequests)
			}
		})
	}
}

func TestHomebrewReplayRejectsDifferentBottle(t *testing.T) {
	m := manager(t)
	digest := strings.Repeat("a", 64)
	data, _ := json.Marshal(homebrewOrigin{URL: "https://ghcr.io/v2/homebrew/core/other/blobs/sha256:" + digest, Bottle: true})
	if _, err := m.acquireHomebrew(t.Context(), homebrewConfig{Formula: "app"}, Entry{Origin: data, Content: Content{Filename: "app.tar.gz", SHA256: digest, Mode: 0o644}}); err == nil {
		t.Fatal("accepted another formula's bottle")
	}
}
