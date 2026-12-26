package woodstar

import (
	"strings"
	"testing"

	"github.com/woodleighschool/stemma/internal/woodstar/api"
	"github.com/woodleighschool/stemma/plugin"
)

func TestValidationChecksDescriptorsWithoutContent(t *testing.T) {
	request := plugin.ReconcileRequest[api.Config]{
		Method: "validate", Config: api.Config{URL: "https://woodstar.test", APIKey: "synthetic-key"},
		Artifact: installerFixture(t, "Example.pkg", "synthetic installer bytes", "1.0"),
		Inputs:   map[string]plugin.Artifact{"icon": iconFixture(t, 10)},
	}
	setPkginfo(t, &request, `{"name":"Example","version":"1.0"}`)
	request.Artifact.Path = ""
	icon := request.Inputs["icon"]
	icon.Path = ""
	request.Inputs["icon"] = icon
	if _, err := new(Destination).Handle(t.Context(), request); err != nil {
		t.Fatal(err)
	}
	t.Run("installer digest", func(t *testing.T) {
		changed := request
		changed.Artifact.SHA256 = "invalid"
		if _, err := new(Destination).Handle(t.Context(), changed); err == nil || !strings.Contains(err.Error(), "SHA-256 digest") {
			t.Fatalf("installer verification error=%v", err)
		}
	})
	t.Run("icon digest", func(t *testing.T) {
		changed := request
		icon := request.Inputs["icon"]
		icon.SHA256 = "invalid"
		changed.Inputs = map[string]plugin.Artifact{"icon": icon}
		if _, err := new(Destination).Handle(t.Context(), changed); err == nil || !strings.Contains(err.Error(), "SHA-256 digest") {
			t.Fatalf("icon verification error=%v", err)
		}
	})
	t.Run("source hash consistency", func(t *testing.T) {
		changed := request
		setPkginfo(t, &changed, string(raw(map[string]any{"name": "Example", "version": "1.0", "installer_item_hash": strings.Repeat("0", 64)})))
		if _, err := new(Destination).Handle(t.Context(), changed); err == nil || !strings.Contains(err.Error(), "does not match") {
			t.Fatalf("source verification error=%v", err)
		}
	})
}

// Publication checks bytes at the upload boundary.
func TestApplyChecksTheContentItSends(t *testing.T) {
	for _, test := range []struct {
		name    string
		corrupt func(*plugin.ReconcileRequest[api.Config])
		uploads int
	}{
		{"installer", func(request *plugin.ReconcileRequest[api.Config]) { request.Artifact.SHA256 = strings.Repeat("0", 64) }, 0},
		// The installer is published before the icon is read.
		{"icon", func(request *plugin.ReconcileRequest[api.Config]) {
			icon := request.Inputs["icon"]
			icon.SHA256 = strings.Repeat("0", 64)
			request.Inputs = map[string]plugin.Artifact{"icon": icon}
		}, 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			fixture, connection := serveFixture(t)
			request := plugin.ReconcileRequest[api.Config]{
				Method: "apply", Prepared: true, Config: connection,
				Identity: plugin.Identity{Resource: plugin.ResourceReference{Kind: "MacSoftware", Name: "Example"}},
				Artifact: installerFixture(t, "Example.pkg", "synthetic installer bytes", "1.0"),
				Inputs:   map[string]plugin.Artifact{"icon": iconFixture(t, 10)},
			}
			test.corrupt(&request)
			if _, err := new(Destination).Handle(t.Context(), request); err == nil || !strings.Contains(err.Error(), "digest changed") || fixture.uploadCount() != test.uploads {
				t.Fatalf("uploads=%d error=%v", fixture.uploadCount(), err)
			}
		})
	}
}

func TestDeclaredHashIsComparedAfterPreparation(t *testing.T) {
	file := installerFixture(t, "Example.pkg", "package content", "1")
	request := plugin.ReconcileRequest[api.Config]{Method: "validate", Identity: plugin.Identity{Resource: plugin.ResourceReference{Kind: "MacSoftware", Name: "Example"}}}
	for _, digest := range []string{file.SHA256, strings.Repeat("0", 64), "invalid"} {
		setPkginfo(t, &request, string(raw(map[string]string{"installer_item_hash": digest})))
		request.Prepared, request.Artifact = false, plugin.Artifact{}
		if _, err := new(Destination).Handle(t.Context(), request); (err != nil) != (digest == "invalid") {
			t.Errorf("unprepared: %q %v", digest, err)
		}
		request.Prepared, request.Artifact = true, file
		if _, err := new(Destination).Handle(t.Context(), request); (err != nil) != (digest != file.SHA256) {
			t.Errorf("prepared: %q %v", digest, err)
		}
	}
}
