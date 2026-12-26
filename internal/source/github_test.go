package source

import (
	"cmp"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/woodleighschool/stemma/internal/cas"
	"github.com/woodleighschool/stemma/plugin"
	"golang.org/x/oauth2"
)

// githubFixture is the release and asset a fake GitHub API reports.
type githubFixture struct {
	URL, Release, Filename, SHA256 string
	ReleaseID, AssetID             int64
}

func (f githubFixture) transport(t *testing.T) roundTripFunc {
	t.Helper()
	return func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "api.github.com" {
			t.Fatal("an invalid release reached artifact transfer")
		}
		asset := map[string]any{"id": f.AssetID, "name": f.Filename, "browser_download_url": f.URL, "digest": "sha256:" + f.SHA256}
		data, err := json.Marshal(map[string]any{"id": f.ReleaseID, "tag_name": f.Release, "assets": []any{asset}})
		if err != nil {
			t.Fatal(err)
		}
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(string(data)))}, nil
	}
}

func TestGitHubDiscoveryValidatesTheSelectedAsset(t *testing.T) {
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte("installer")))
	valid := githubFixture{URL: "https://github.com/example/app/releases/download/v1/App.pkg", Release: "v1", ReleaseID: 12, AssetID: 34, Filename: "App.pkg", SHA256: digest}
	input := plugin.Input{Resolver: "github", Config: map[string]any{"repository": "example/app", "release": "v1", "asset": "App.pkg", "sha256": digest, "token": "synthetic-token"}}
	for _, test := range []struct {
		name, failure string
		change        func(*githubFixture)
	}{
		{"repository", "configured repository", func(f *githubFixture) { f.URL = "https://github.com/other/app/releases/download/v1/App.pkg" }},
		{"insecure origin", "configured repository", func(f *githubFixture) { f.URL = "http://github.com/example/app/releases/download/v1/App.pkg" }},
		{"release selection", "configured GitHub release", func(f *githubFixture) {
			f.Release, f.URL = "v2", "https://github.com/example/app/releases/download/v2/App.pkg"
		}},
		{"URL selection", "selected release asset", func(f *githubFixture) { f.URL = "https://github.com/example/app/releases/download/v2/App.pkg" }},
		{"release identity", "release and asset IDs", func(f *githubFixture) { f.ReleaseID = 0 }},
		{"asset identity", "release and asset IDs", func(f *githubFixture) { f.AssetID = 0 }},
		{"digest conflict", "declared sha256 disagrees", func(f *githubFixture) { f.SHA256 = strings.Repeat("0", 64) }},
		{"invalid digest", "invalid sha256", func(f *githubFixture) { f.SHA256 = "invalid" }},
	} {
		t.Run(test.name, func(t *testing.T) {
			m := manager(t)
			selected := valid
			test.change(&selected)
			m.Client.Transport = selected.transport(t)
			if _, err := m.Resolve(t.Context(), input); err == nil || !strings.Contains(err.Error(), test.failure) {
				t.Fatalf("discovery: %v, want %q", err, test.failure)
			}
		})
	}
}

func TestGitHubReplayValidatesTheLockedOrigin(t *testing.T) {
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte("installer")))
	valid := githubFixture{URL: "https://github.com/example/app/releases/download/v1/App.pkg", Release: "v1", ReleaseID: 12, AssetID: 34, Filename: "App.pkg", SHA256: digest}
	input := plugin.Input{Resolver: "github", Config: map[string]any{"repository": "example/app", "release": "v1", "asset": "App.pkg", "token": "synthetic-token"}}
	m := manager(t)
	m.Client.Transport = valid.transport(t)
	entry, err := m.Resolve(t.Context(), input)
	if err != nil {
		t.Fatal(err)
	}
	if entry.Version != "v1" || entry.Content.SHA256 != digest || string(entry.Origin) != `{"asset_id":34,"release_id":12,"url":"https://github.com/example/app/releases/download/v1/App.pkg"}` {
		t.Fatalf("entry = %+v", entry)
	}
	for _, test := range []struct {
		name, failure string
		change        func(*githubOrigin)
	}{
		{"repository", "configured repository", func(o *githubOrigin) { o.URL = "https://github.com/other/app/releases/download/v1/App.pkg" }},
		{"insecure origin", "configured repository", func(o *githubOrigin) { o.URL = "http://github.com/example/app/releases/download/v1/App.pkg" }},
		{"release selection", "configured GitHub release", func(o *githubOrigin) { o.URL = "https://github.com/example/app/releases/download/v2/App.pkg" }},
		{"asset selection", "configured GitHub asset", func(o *githubOrigin) { o.URL = "https://github.com/example/app/releases/download/v1/Other.pkg" }},
		{"release identity", "release and asset IDs", func(o *githubOrigin) { o.ReleaseID = 0 }},
		{"asset identity", "release and asset IDs", func(o *githubOrigin) { o.AssetID = 0 }},
	} {
		t.Run(test.name, func(t *testing.T) {
			located := githubOrigin{URL: valid.URL, ReleaseID: valid.ReleaseID, AssetID: valid.AssetID}
			test.change(&located)
			tampered := entry
			tampered.Origin, _ = json.Marshal(located)
			replay := New(m.Store, m.Root, false)
			replay.Client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
				t.Fatalf("an invalid origin reached the network: %s", r.URL)
				return nil, nil
			})
			if _, err := replay.githubResolver().Acquire(t.Context(), input, tampered); err == nil || !strings.Contains(err.Error(), test.failure) {
				t.Fatalf("cold replay: %v, want %q", err, test.failure)
			}
		})
	}
}

func TestGitHubReplayRejectsReleasePathTraversal(t *testing.T) {
	m := manager(t)
	input := plugin.Input{Resolver: "github", Config: map[string]any{"repository": "example/app", "asset": "App.pkg", "token": "synthetic-token"}}
	data, err := json.Marshal(githubOrigin{URL: "https://github.com/example/app/releases/download/../../../../other/app/releases/download/v1/App.pkg", ReleaseID: 12, AssetID: 34})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.githubResolver().Acquire(t.Context(), input, Entry{Origin: data}); err == nil || !strings.Contains(err.Error(), "configured repository") {
		t.Fatalf("accepted a release path outside the configured repository: %v", err)
	}
}

func TestGitHubAssetSelection(t *testing.T) {
	for _, test := range []struct{ name, pattern, release, want, failure string }{
		{"exact", "SafeExamBrowser-3.7.1.dmg", "3.7.1", "SafeExamBrowser-3.7.1.dmg", ""},
		{"SEB glob", "SafeExamBrowser-*.dmg", "latest", "SafeExamBrowser-3.7.1.dmg", ""},
		{"docs glob", "Application-*-arm64.zip", "", "Application-1.2-arm64.zip", ""},
		{"no match", "Foo-*.dmg", "latest", "", `has no asset matching "Foo-*.dmg"`},
		{"ambiguous", "Application-*.zip", "latest", "", `has 2 assets matching "Application-*.zip"; expected exactly one`},
		{"malformed", "App-[.zip", "latest", "", "invalid GitHub asset pattern"},
	} {
		t.Run(test.name, func(t *testing.T) {
			store, err := cas.Open(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			m := New(store, t.TempDir(), false)
			discoveries, downloads := 0, 0
			m.Client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
				body := "installer"
				if r.URL.Host == "api.github.com" {
					discoveries++
					endpoint := "/repos/example/app/releases/latest"
					if test.release != "" && test.release != "latest" {
						endpoint = "/repos/example/app/releases/tags/" + test.release
					}
					if r.URL.Path != endpoint {
						t.Fatalf("lookup %s, want %s", r.URL.Path, endpoint)
					}
					body = `{"id":12,"tag_name":"3.7.1","assets":[{"id":34,"name":"SafeExamBrowser-3.7.1.dmg","browser_download_url":"https://github.com/example/app/releases/download/3.7.1/SafeExamBrowser-3.7.1.dmg"},{"id":35,"name":"Application-1.2-arm64.zip","browser_download_url":"https://github.com/example/app/releases/download/3.7.1/Application-1.2-arm64.zip"},{"id":36,"name":"Application-1.2-x64.zip","browser_download_url":"https://github.com/example/app/releases/download/3.7.1/Application-1.2-x64.zip"}]}`
				} else {
					downloads++
					if r.URL.String() != "https://github.com/example/app/releases/download/3.7.1/"+test.want {
						t.Fatalf("unexpected download %s", r.URL)
					}
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}, nil
			})
			input := plugin.Input{Resolver: "github", Config: map[string]any{"repository": "example/app", "asset": test.pattern}}
			if test.release != "" {
				input.Config["release"] = test.release
			}
			entry, err := m.Resolve(t.Context(), input)
			if test.failure != "" {
				if err == nil || !strings.Contains(err.Error(), test.failure) {
					t.Fatalf("got %v, want %s", err, test.failure)
				}
				if downloads != 0 {
					t.Fatal("downloaded without a unique selection")
				}
				if test.name == "malformed" && discoveries != 0 {
					t.Fatal("invalid pattern reached discovery")
				}
				if test.name == "no match" && !strings.Contains(err.Error(), "SafeExamBrowser-3.7.1.dmg") {
					t.Fatal("missing available names")
				}
				if test.name == "ambiguous" && !strings.Contains(err.Error(), "Application-1.2-x64.zip") {
					t.Fatal("missing matched names")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			observed := origin(t, entry)
			wantID := int64(34)
			if test.name == "docs glob" {
				wantID = 35
			}
			if entry.Content.Filename != test.want || entry.Version != "3.7.1" || observed.ReleaseID != 12 || observed.AssetID != wantID {
				t.Fatalf("lost selected identity: %+v %+v", entry.Content, observed)
			}
			cachedPath, err := store.Path(cas.Ref{SHA256: entry.Content.SHA256})
			if err != nil {
				t.Fatal(err)
			}
			// A later release must not be consulted, even after losing the cached bytes.
			if err := os.Remove(cachedPath); err != nil {
				t.Fatal(err)
			}
			if hit, err := m.FetchLocked(t.Context(), input, entry); err != nil || hit {
				t.Fatalf("cold replay: hit=%v err=%v", hit, err)
			}
			if discoveries != 1 || downloads != 2 {
				t.Fatalf("discovery=%d downloads=%d", discoveries, downloads)
			}
			for _, cold := range []bool{false, true} {
				t.Run(fmt.Sprintf("stale cold=%v", cold), func(t *testing.T) {
					if cold {
						if err := os.Remove(cachedPath); err != nil {
							t.Fatal(err)
						}
					}
					input.Config["asset"] = "*.dmg"
					if _, err := m.FetchLocked(t.Context(), input, entry); err == nil || !strings.Contains(err.Error(), "stale input lock") {
						t.Fatalf("changed pattern accepted: %v", err)
					}
				})
			}
		})
	}
}

func TestGitHubLookupReportsHTTPStatus(t *testing.T) {
	const secondary = "https://docs.github.com/rest/using-the-rest-api/rate-limits-for-the-rest-api#about-secondary-rate-limits"
	empty := http.Header{"X-Ratelimit-Remaining": {"0"}}
	for _, tc := range []struct {
		name, token, documentation string
		status                     int
		headers                    http.Header
		want                       string
	}{
		{name: "missing release", status: 404, want: "GitHub release lookup: HTTP 404 Not Found"},
		{name: "access denied", status: 403, want: "GitHub release lookup: HTTP 403 Forbidden"},
		{name: "anonymous quota", status: 403, headers: empty, want: "GitHub rate limit (HTTP 403), set GH_TOKEN or GITHUB_TOKEN"},
		{name: "anonymous quota as 429", status: 429, headers: empty, want: "GitHub rate limit (HTTP 429), set GH_TOKEN or GITHUB_TOKEN"},
		{name: "secondary quota", status: 403, documentation: secondary, headers: http.Header{"Retry-After": {"42"}}, want: "GitHub secondary rate limit (HTTP 403), retry in 42s"},
		{name: "authenticated quota", token: "synthetic-token", status: 403, headers: empty, want: "GitHub rate limit (HTTP 403)"},
		{name: "rejected token", token: "synthetic-token", status: 401, want: "GitHub release lookup: HTTP 401 Unauthorized"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := manager(t)
			m.GitHubToken = tc.token
			m.Client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
				body := `{"message":"private detail 203.0.113.9","documentation_url":"` + tc.documentation + `"}`
				return &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader(body)), Header: tc.headers, Request: r}, nil
			})
			_, err := m.Resolve(t.Context(), plugin.Input{Resolver: "github", Config: map[string]any{"repository": "example/app", "release": "v9", "asset": "App.pkg"}})
			if err == nil || err.Error() != tc.want {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
		})
	}
}

func TestGitHubQuotaStillAllowsAnotherAssetOfACachedRelease(t *testing.T) {
	m := manager(t)
	var requests int
	m.Client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		requests++
		var assets []map[string]any
		for i, name := range []string{"arm64.pkg", "x64.pkg"} {
			assets = append(assets, map[string]any{
				"id": i + 1, "name": name, "digest": "sha256:" + strings.Repeat("1", 64),
				"browser_download_url": "https://github.com/example/app/releases/download/v1/" + name,
			})
		}
		body, _ := json.Marshal(map[string]any{"id": 1, "tag_name": "v1", "assets": assets})
		headers := http.Header{}
		headers.Set("X-Ratelimit-Remaining", "0")
		headers.Set("X-Ratelimit-Reset", strconv.FormatInt(time.Now().Add(time.Hour).Unix(), 10))
		return &http.Response{StatusCode: http.StatusOK, Header: headers, Request: r, Body: io.NopCloser(strings.NewReader(string(body)))}, nil
	})
	resolve := func(repo, asset string) (Entry, error) {
		return m.Resolve(t.Context(), plugin.Input{Resolver: "github", Config: map[string]any{
			"repository": repo, "release": "v1", "asset": asset,
		}})
	}
	for _, name := range []string{"arm64.pkg", "x64.pkg"} {
		entry, err := resolve("example/app", name)
		if err != nil || entry.Content.Filename != name {
			t.Errorf("%s: got %q with error %v", name, entry.Content.Filename, err)
		}
	}
	if _, err := resolve("example/other", "arm64.pkg"); err == nil || !strings.Contains(err.Error(), "rate limit") {
		t.Errorf("uncached release: %v", err)
	}
	if requests != 1 {
		t.Errorf("made %d requests, want 1", requests)
	}
}

func TestGitHubQuotaStopsOnlyLookupsUsingThatCredential(t *testing.T) {
	m := manager(t)
	reset := time.Now().UTC().Add(time.Hour).Truncate(time.Second)
	var requests int
	m.Client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		requests++
		headers := http.Header{}
		status := http.StatusNotFound
		if r.Header.Get("Authorization") == "" {
			status = http.StatusForbidden
			headers.Set("X-Ratelimit-Remaining", "0")
			headers.Set("X-Ratelimit-Reset", strconv.FormatInt(reset.Unix(), 10))
		}
		return &http.Response{StatusCode: status, Header: headers, Request: r,
			Body: io.NopCloser(strings.NewReader(`{"message":"an untrusted response with private data"}`))}, nil
	})
	lookup := func(repo, token string) string {
		t.Helper()
		_, err := m.Resolve(t.Context(), plugin.Input{Resolver: "github", Config: map[string]any{
			"repository": repo, "release": "latest", "asset": "App.pkg", "token": token,
		}})
		if err == nil || strings.Contains(err.Error(), "private data") {
			t.Fatalf("unsafe lookup result: %v", err)
		}
		return err.Error()
	}
	for _, repo := range []string{"example/one", "example/two"} {
		if got := lookup(repo, ""); !strings.Contains(got, reset.Format("15:04:05 UTC")) || !strings.Contains(got, "GH_TOKEN") {
			t.Errorf("quota error: %s", got)
		}
	}
	if got := lookup("example/two", "other-credential"); !strings.Contains(got, "HTTP 404") || strings.Contains(got, "GH_TOKEN") {
		t.Errorf("unrelated credential: %s", got)
	}
	if requests != 2 {
		t.Fatalf("made %d requests, want 1 anonymous and 1 authenticated", requests)
	}
}

// TestGitHubRunTokenAuthenticatesLookupsOnly covers the token a run supplies
// for sources that declare none: it raises the API quota and stays off
// downloads, which a declared token still accompanies.
func TestGitHubRunTokenAuthenticatesLookupsOnly(t *testing.T) {
	for _, tc := range []struct {
		name, run, declared, lookup, download string
		app                                   bool
	}{
		{name: "anonymous"},
		{name: "app token", app: true, lookup: "Bearer app-token"},
		{name: "run token", run: "run-token", app: true, lookup: "Bearer run-token"},
		{name: "declared token", run: "run-token", app: true, declared: "declared-token", lookup: "Bearer declared-token", download: "Bearer declared-token"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := manager(t)
			m.GitHubToken = tc.run
			if tc.app {
				m.GitHubAppToken = githubTokenSourceFunc(func() (*oauth2.Token, error) {
					if tc.run != "" || tc.declared != "" {
						t.Error("requested App token despite an explicit credential")
					}
					return &oauth2.Token{AccessToken: "app-token"}, nil
				})
			}
			lookups, downloads := 0, 0
			m.Client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
				body, want := "installer", tc.download
				if r.URL.Host == "api.github.com" {
					lookups++
					body, want = `{"id":12,"tag_name":"v1.2.3","assets":[{"id":34,"name":"App.pkg","browser_download_url":"https://github.com/example/app/releases/download/v1.2.3/App.pkg"}]}`, tc.lookup
				} else {
					downloads++
				}
				if got := r.Header.Get("Authorization"); got != want {
					t.Errorf("%s carried Authorization %q, want %q", r.URL, got, want)
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}, Request: r}, nil
			})
			config := map[string]any{"repository": "example/app", "asset": "App.pkg"}
			if tc.declared != "" {
				config["token"] = tc.declared
			}
			if _, err := m.Resolve(t.Context(), plugin.Input{Resolver: "github", Config: config}); err != nil {
				t.Fatal(err)
			}
			if lookups != 1 || downloads != 1 {
				t.Fatalf("lookups=%d downloads=%d", lookups, downloads)
			}
		})
	}
}

type githubTokenSourceFunc func() (*oauth2.Token, error)

func (f githubTokenSourceFunc) Token() (*oauth2.Token, error) { return f() }

func TestGitHubAppAuthenticationFailureIsNotAnonymous(t *testing.T) {
	for _, tc := range []struct {
		name, token, failure string
		err                  error
		status, requests     int
	}{
		{name: "mint failure", err: errors.New("installation revoked"), failure: "installation revoked"},
		{name: "empty token", failure: "no access token"},
		{name: "rejected token", token: "revoked", status: http.StatusUnauthorized, requests: 1, failure: "HTTP 401"},
		{name: "forbidden", token: "restricted", status: http.StatusForbidden, requests: 1, failure: "HTTP 403"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := manager(t)
			m.GitHubAppToken = githubTokenSourceFunc(func() (*oauth2.Token, error) {
				return &oauth2.Token{AccessToken: tc.token}, tc.err
			})
			requests := 0
			m.Client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
				requests++
				if got := r.Header.Get("Authorization"); got != "Bearer "+tc.token {
					t.Errorf("Authorization = %q", got)
				}
				return &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader(`{"message":"Denied"}`)), Header: http.Header{}, Request: r}, nil
			})
			_, err := m.Resolve(t.Context(), plugin.Input{Resolver: "github", Config: map[string]any{"repository": "upstream/app", "asset": "App.pkg"}})
			if err == nil || !strings.Contains(err.Error(), tc.failure) || strings.Contains(err.Error(), "set GH_TOKEN") || requests != tc.requests {
				t.Fatalf("requests=%d, err=%v", requests, err)
			}
		})
	}
}

func TestGitHubDiscoveryKeepsTokenAtAPIOrigin(t *testing.T) {
	for _, target := range []string{"https://elsewhere.example/release", "http://api.github.com/release", "https://api.github.com/repositories/1/releases/latest"} {
		t.Run(target, func(t *testing.T) {
			m := manager(t)
			m.GitHubAppToken = oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "synthetic-token"})
			requests := 0
			m.Client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
				requests++
				if r.URL.Host != "api.github.com" || r.URL.Scheme != "https" {
					if r.Header.Get("Authorization") != "" {
						t.Fatal("GitHub API token crossed its origin")
					}
				} else if r.Header.Get("Authorization") != "Bearer synthetic-token" {
					t.Fatal("API request lost authentication")
				}
				if requests == 1 {
					return &http.Response{StatusCode: http.StatusFound, Header: http.Header{"Location": {target}}, Body: io.NopCloser(strings.NewReader("")), Request: r}, nil
				}
				return &http.Response{StatusCode: http.StatusNotFound, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(`{"message":"Not Found"}`)), Request: r}, nil
			})
			var selected githubAsset
			err := m.github(t.Context(), githubConfig{Repository: "example/app", Asset: "App.pkg"}, &selected)
			wantRequests, failure := 2, "HTTP 404"
			if strings.HasPrefix(target, "http:") {
				wantRequests, failure = 1, "HTTPS downgrade blocked"
			}
			if requests != wantRequests || err == nil || !strings.Contains(err.Error(), failure) {
				t.Fatalf("redirect: requests=%d, err=%v", requests, err)
			}
		})
	}
}

func TestGitHubLockedFetchVerification(t *testing.T) {
	for _, test := range []struct{ name, address, body, failure string }{
		{"origin", "https://github.com/other/app/releases/download/v1/App.pkg", "installer", "configured repository"},
		{"content", "https://github.com/example/app/releases/download/v1/App.pkg", "changed installer", "source integrity mismatch"},
	} {
		t.Run(test.name, func(t *testing.T) {
			store, err := cas.Open(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			m := New(store, t.TempDir(), false)
			m.Client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
				body := "installer"
				if r.URL.Host == "api.github.com" {
					body = `{"id":12,"tag_name":"v1","assets":[{"id":34,"name":"App.pkg","browser_download_url":"https://github.com/example/app/releases/download/v1/App.pkg"}]}`
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}, nil
			})
			input := plugin.Input{Resolver: "github", Config: map[string]any{"repository": "example/app", "asset": "App*.pkg", "filename": "renamed.pkg"}}
			entry, err := m.Resolve(t.Context(), input)
			if err != nil {
				t.Fatal(err)
			}
			if entry.Content.Filename != "renamed.pkg" {
				t.Fatal("lost filename override")
			}
			cachedPath, err := store.Path(cas.Ref{SHA256: entry.Content.SHA256})
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(cachedPath); err != nil {
				t.Fatal(err)
			}
			located := origin(t, entry)
			located.URL = test.address
			entry.Origin, err = json.Marshal(located)
			if err != nil {
				t.Fatal(err)
			}
			m.Client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
				if test.name == "origin" || r.URL.Host == "api.github.com" {
					t.Fatalf("unexpected request %s", r.URL)
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(test.body)), Header: http.Header{}}, nil
			})
			if _, err := m.FetchLocked(t.Context(), input, entry); err == nil || !strings.Contains(err.Error(), test.failure) {
				t.Fatalf("replay validation: %v", err)
			}
		})
	}
}

func TestGitHubReleaseDiscovery(t *testing.T) {
	stable := `{"id":12,"tag_name":"v1","published_at":"2026-01-02T00:00:00Z","prerelease":false,"assets":[{"id":34,"name":"App.pkg","browser_download_url":"https://github.com/example/app/releases/download/v1/App.pkg"}]}`
	preview := `{"id":13,"tag_name":"v2-beta","published_at":"2026-01-03T00:00:00Z","prerelease":true,"assets":[{"id":35,"name":"App.pkg","browser_download_url":"https://github.com/example/app/releases/download/v2-beta/App.pkg"}]}`
	draft := `{"id":14,"tag_name":"draft","draft":true,"published_at":null}`
	for _, test := range []struct {
		name, release, body, tag, failure string
		include, paginate                 bool
	}{
		{name: "default stable", body: stable, tag: "v1"},
		{name: "newer prerelease", include: true, body: "[" + stable + "," + draft + "," + preview + "]", tag: "v2-beta"},
		{name: "newer stable", include: true, release: "latest", body: "[" + strings.Replace(preview, "2026-01-03", "2026-01-01", 1) + "," + stable + "]", tag: "v1"},
		{name: "equal publication times", include: true, body: "[" + strings.Replace(preview, "2026-01-03", "2026-01-02", 1) + "," + stable + "]", tag: "v2-beta"},
		{name: "explicit tag", include: true, release: "v1", body: stable, tag: "v1"},
		{name: "pagination", include: true, paginate: true, body: "[" + preview + "]", tag: "v2-beta"},
		{name: "empty", include: true, body: "[]", failure: "no published GitHub releases"},
		{name: "drafts only", include: true, body: "[" + draft + "]", failure: "no published GitHub releases"},
		{name: "explicit draft", include: true, release: "draft", body: draft, failure: "draft releases are not supported"},
		{name: "no asset fallback", include: true, body: "[" + stable + "," + strings.Replace(preview, "App.pkg", "Other.pkg", 1) + "]", failure: "has no asset matching"},
		{name: "tag glob", release: "v1*", body: "[" + strings.Replace(preview, "true", "false", 1) + "," + stable + "]", tag: "v1"},
		{name: "tag glob skips prereleases", release: "v*", body: "[" + preview + "," + draft + "," + stable + "]", tag: "v1"},
		{name: "tag glob prereleases", include: true, release: "v*", body: "[" + stable + "," + preview + "]", tag: "v2-beta"},
		{name: "tag glob pagination", release: "v1*", paginate: true, body: "[" + preview + "]", tag: "v1"},
		{name: "tag glob no match", release: "v3*", body: "[" + stable + "," + preview + "]", failure: `no published GitHub release tag matches "v3*"`},
		{name: "tag glob no asset fallback", release: "v*", body: "[" + strings.Replace(strings.Replace(preview, "true", "false", 1), "App.pkg", "Other.pkg", 1) + "," + stable + "]", failure: "has no asset matching"},
		{name: "malformed tag glob", release: "v[", failure: "invalid GitHub release pattern"},
	} {
		t.Run(test.name, func(t *testing.T) {
			store, err := cas.Open(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			m := New(store, t.TempDir(), false)
			discoveries, downloads := 0, 0
			m.Client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
				body, header := "installer", http.Header{}
				if r.URL.Host == "api.github.com" {
					discoveries++
					endpoint := "/repos/example/app/releases/latest"
					latest := test.release == "" || test.release == "latest"
					listed := strings.ContainsAny(test.release, "*?[") || latest && test.include
					if listed {
						endpoint = "/repos/example/app/releases"
					} else if !latest {
						endpoint = "/repos/example/app/releases/tags/" + test.release
					}
					query := r.URL.Query()
					if r.URL.Path != endpoint || listed && (query.Get("per_page") != "100" || cmp.Or(query.Get("page"), "1") != strconv.Itoa(discoveries)) {
						t.Fatalf("request %s, want page %d of %s", r.URL, discoveries, endpoint)
					}
					body = test.body
					if test.paginate && discoveries == 1 {
						body = "[" + strings.Repeat(draft+",", 99) + stable + "]"
						header.Set("Link", `<https://api.github.com/repositories/1/releases?per_page=100&page=2>; rel="next", <https://api.github.com/repositories/1/releases?per_page=100&page=2>; rel="last"`)
					}
				} else {
					downloads++
					if r.URL.Path != "/example/app/releases/download/"+test.tag+"/App.pkg" {
						t.Fatalf("download %s", r.URL)
					}
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Header: header, Request: r}, nil
			})
			input := plugin.Input{Resolver: "github", Config: map[string]any{"repository": "example/app", "asset": "App.pkg", "release": test.release, "include_prereleases": test.include}}
			entry, err := m.Resolve(t.Context(), input)
			if test.failure != "" {
				if err == nil || !strings.Contains(err.Error(), test.failure) || downloads != 0 {
					t.Fatalf("err=%v downloads=%d", err, downloads)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			observed := origin(t, entry)
			wantRelease, wantAsset := int64(12), int64(34)
			if test.tag == "v2-beta" {
				wantRelease, wantAsset = 13, 35
			}
			if entry.Version != test.tag || observed.ReleaseID != wantRelease || observed.AssetID != wantAsset {
				t.Fatalf("lost release identity: %+v", observed)
			}
			cached, err := store.Path(cas.Ref{SHA256: entry.Content.SHA256})
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(cached); err != nil {
				t.Fatal(err)
			}
			before := discoveries
			if _, err := m.FetchLocked(t.Context(), input, entry); err != nil {
				t.Fatal(err)
			}
			if discoveries != before || downloads != 2 {
				t.Fatalf("locked replay rediscovered: discoveries=%d downloads=%d", discoveries, downloads)
			}
			input.Config["include_prereleases"] = !test.include
			if _, err := m.FetchLocked(t.Context(), input, entry); err == nil || !strings.Contains(err.Error(), "stale input lock") {
				t.Fatalf("changed discovery policy accepted: %v", err)
			}
		})
	}
}
