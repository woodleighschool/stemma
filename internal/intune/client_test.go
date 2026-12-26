package intune

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/fake"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	abs "github.com/microsoft/kiota-abstractions-go"
	"github.com/microsoft/kiota-abstractions-go/authentication"
	graphauth "github.com/microsoftgraph/msgraph-sdk-go-core/authentication"
)

func sdkFixture(t *testing.T, handler http.HandlerFunc) (*client, string) {
	t.Helper()
	server := httptest.NewTLSServer(handler)
	t.Cleanup(server.Close)
	auth, err := authentication.NewApiKeyAuthenticationProvider("Bearer secret-token", "Authorization", authentication.HEADER_KEYLOCATION)
	if err != nil {
		t.Fatal(err)
	}
	c, err := newSDKClient(server.URL, auth, server.Client().Transport)
	if err != nil {
		t.Fatal(err)
	}
	c.appType = win32Type
	return c, server.URL
}

func TestSDKRetriesPreserveNativeBody(t *testing.T) {
	want := object{"isFeatured": false, "allowedArchitectures": nil, "assignments": []any{}, "installExperience": object{"futureField": "preserved"}}
	for _, method := range []abs.HttpMethod{abs.POST, abs.PATCH} {
		t.Run(method.String(), func(t *testing.T) {
			calls := 0
			c, _ := sdkFixture(t, func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.Header.Get("Authorization") != "Bearer secret-token" {
					t.Error("missing SDK authentication")
				}
				reader := io.Reader(r.Body)
				if r.Header.Get("Content-Encoding") == "gzip" {
					compressed, err := gzip.NewReader(reader)
					if err != nil {
						t.Error(err)
						return
					}
					defer func() { _ = compressed.Close() }()
					reader = compressed
				}
				var got object
				if err := json.NewDecoder(reader).Decode(&got); err != nil {
					t.Error(err)
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("body changed on attempt %d: %#v", calls, got)
				}
				w.Header().Set("Content-Type", "application/json")
				if calls == 1 {
					w.Header().Set("Retry-After", "0")
					w.WriteHeader(http.StatusTooManyRequests)
					_, _ = io.WriteString(w, `{"error":{"code":"TooManyRequests"}}`)
					return
				}
				w.WriteHeader(http.StatusNoContent)
			})
			if err := c.request(t.Context(), method, c.apps(), want, nil); err != nil {
				t.Fatal(err)
			}
			if calls != 2 {
				t.Fatalf("requests = %d", calls)
			}
		})
	}
}

func TestSDKDoesNotRetryAmbiguousCreation(t *testing.T) {
	calls := 0
	c, _ := sdkFixture(t, func(w http.ResponseWriter, _ *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Retry-After", "0")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = io.WriteString(w, `{"error":{"code":"Unavailable","message":"secret-token"}}`)
	})
	err := c.request(t.Context(), abs.POST, c.apps(), object{}, nil)
	if err == nil || strings.Contains(err.Error(), "secret-token") || calls != 1 {
		t.Fatalf("creation: calls=%d, error=%v", calls, err)
	}
}

func TestSDKTokenAcquisitionFailure(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("Graph received a request after token acquisition failed")
	}))
	t.Cleanup(server.Close)
	endpoint, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	credential := &fake.TokenCredential{}
	auth, err := graphauth.NewAzureIdentityAuthenticationProviderWithScopesAndValidHosts(credential, nil, []string{endpoint.Hostname()})
	if err != nil {
		t.Fatal(err)
	}
	c, err := newSDKClient(server.URL, auth, server.Client().Transport)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		status int
		body   string
		want   string
	}{
		{"expired secret", 401, `{"error":"invalid_client","error_codes":[7000222],"error_description":"sensitive details"}`, "intune client secret expired (Entra HTTP 401, AADSTS7000222)"},
		{"invalid secret", 400, `{"error_codes":[7000215]}`, "intune client secret is invalid (Entra HTTP 400, AADSTS7000215)"},
		{"other Entra code", 400, `{"error_codes":[700016]}`, "intune authentication failed (Entra HTTP 400, AADSTS700016)"},
		{"unstructured response", 503, "sensitive details", "intune authentication failed (Entra HTTP 503)"},
		{"no response", 0, "", "intune authentication failed to acquire an access token"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			authErr := &azidentity.AuthenticationFailedError{}
			if tc.status != 0 {
				authErr.RawResponse = &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader(tc.body))}
			}
			credential.SetError(authErr)
			if err := c.request(t.Context(), abs.POST, c.apps(), object{}, nil); err == nil || err.Error() != tc.want {
				t.Fatalf("request error = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestSDKGraphRequestFailure(t *testing.T) {
	for _, tc := range []struct {
		name   string
		method abs.HttpMethod
		status int
		want   string
	}{
		{"token rejected", abs.GET, 401, "intune access token rejected (HTTP 401)"},
		{"permission denied", abs.GET, 403, "intune permission denied (HTTP 403)"},
		{"read interrupted", abs.GET, 0, "intune read request failed"},
		{"write interrupted", abs.POST, 0, "intune request failed; remote outcome may be uncertain"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, _ := sdkFixture(t, func(w http.ResponseWriter, _ *http.Request) {
				if tc.status == 0 {
					panic(http.ErrAbortHandler)
				}
				http.Error(w, "sensitive details", tc.status)
			})
			if err := c.request(t.Context(), tc.method, c.apps(), nil, nil); err == nil || err.Error() != tc.want {
				t.Fatalf("request error = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestAppDiscoveryIdentifiesDeniedOperation(t *testing.T) {
	c, _ := sdkFixture(t, func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "sensitive details", http.StatusForbidden)
	})
	tenant := &tenantApps{client: c}
	_, err := c.observe(t.Context(), tenant, "", "example")
	if err == nil || err.Error() != "list apps: intune permission denied (HTTP 403)" {
		t.Fatalf("app discovery: %v", err)
	}
}

func TestSDKPagingAndResponseBound(t *testing.T) {
	for _, scenario := range []string{"pages", "escaped page", "large response"} {
		t.Run(scenario, func(t *testing.T) {
			c, _ := sdkFixture(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if scenario == "large response" {
					_, _ = io.WriteString(w, strings.Repeat(" ", 8<<20+1))
					return
				}
				if r.URL.Query().Get("$skiptoken") == "next" {
					_, _ = io.WriteString(w, `{"value":[{"id":"second","unknown":false}]}`)
					return
				}
				next := "https://" + r.Host + r.URL.Path + "?$skiptoken=next"
				if scenario == "escaped page" {
					next = "https://example.invalid/beta/apps"
				}
				_ = json.NewEncoder(w).Encode(object{"value": []object{{"id": "first"}}, "@odata.nextLink": next})
			})
			apps, err := c.list(t.Context(), c.apps())
			if scenario == "pages" {
				if err != nil || len(apps) != 2 || apps[1]["unknown"] != false {
					t.Fatalf("pages=%v, error=%v", apps, err)
				}
			} else if err == nil {
				t.Fatal("accepted invalid response")
			}
		})
	}
}

func TestSDKRetryWaitCancels(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	c, _ := sdkFixture(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "60")
		w.WriteHeader(http.StatusTooManyRequests)
		cancel()
	})
	if err := c.request(ctx, abs.GET, c.apps(), nil, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation: %v", err)
	}
}

func TestAzureSDKMultipartRetry(t *testing.T) {
	payload := bytes.Repeat([]byte{0x17, 0x58, 0x92}, 2<<20)
	path := filepath.Join(t.TempDir(), "encrypted")
	if err := os.WriteFile(path, payload, 0o600); err != nil {
		t.Fatal(err)
	}
	blocks := map[string][]byte{}
	retried := false
	var uploaded []byte
	c, base := sdkFixture(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("Graph credential sent to blob storage")
		}
		data, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
			return
		}
		if r.URL.Query().Get("comp") == "block" {
			id := r.URL.Query().Get("blockid")
			if prior, ok := blocks[id]; ok && !bytes.Equal(prior, data) {
				t.Error("retried block bytes changed")
			}
			blocks[id] = data
			if !retried {
				retried = true
				w.Header().Set("Retry-After", "0")
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
		} else {
			// Block ordering is validated by the complete SDK block list.
			var list struct {
				Latest []string `xml:"Latest"`
			}
			if err := xml.Unmarshal(data, &list); err != nil {
				t.Error(err)
				return
			}
			for _, id := range list.Latest {
				uploaded = append(uploaded, blocks[id]...)
			}
		}
		w.WriteHeader(http.StatusCreated)
	})
	if err := c.uploadBlob(t.Context(), base+"/blob?sig=secret", &preparedArtifact{path: path, raw: true}); err != nil {
		t.Fatal(err)
	}
	if !retried || len(blocks) != 2 || !bytes.Equal(uploaded, payload) {
		t.Fatal("multipart upload lost or reordered bytes")
	}
}

func TestOpaqueClientsPreserveWireJSON(t *testing.T) {
	body := []byte(`{"unknown":null,"enabled":false,"count":0,"assignments":[],"installExperience":{"futureField":"kept"}}`)
	c, _ := sdkFixture(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/beta/deviceAppManagement/mobileApps" {
			t.Errorf("request: %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("content type: %s", r.Header.Get("Content-Type"))
		}
		got, err := io.ReadAll(r.Body)
		if err != nil || !bytes.Equal(got, body) {
			t.Errorf("body changed: %s; %v", got, err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	})
	got, err := c.beta.MobileApps().Post(t.Context(), body, nil)
	if err != nil || !bytes.Equal(got, body) {
		t.Fatalf("response changed: %s; %v", got, err)
	}
}

func TestOpaqueClientKeepsStatusWithoutLeakingBody(t *testing.T) {
	c, _ := sdkFixture(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = io.WriteString(w, `{"error":{"code":"Unavailable","message":"secret-token"}}`)
	})
	_, err := c.beta.MobileApps().Post(t.Context(), []byte(`{}`), nil)
	if err == nil {
		t.Fatal("accepted failed request")
	}
	if got := graphError(t.Context(), abs.POST, err).Error(); got != "intune HTTP status 503" {
		t.Fatalf("error=%s", got)
	}
}
