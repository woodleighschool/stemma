package engine

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/woodleighschool/stemma/internal/cas"
	"github.com/woodleighschool/stemma/internal/icon"
	"github.com/woodleighschool/stemma/internal/lock"
	"github.com/woodleighschool/stemma/internal/pkgbuild"
	"github.com/woodleighschool/stemma/internal/testutil/testarchive"
	"github.com/woodleighschool/stemma/internal/testutil/testdiskimage"
	"github.com/woodleighschool/stemma/internal/testutil/testproject"
	"github.com/woodleighschool/stemma/plugin"
)

const iconProject = `apiVersion: stemma/v1alpha1
kind: Project
metadata:
  name: icons
spec:
  imports:
    - '*.software.yaml'
  destinations:
    repository:
      operation: munki
      config:
        path: repository
    graph:
      operation: intune
      config:
        token: test-token
---
apiVersion: stemma/v1alpha1
kind: MacSoftware
metadata:
  name: example
spec:
  icon: example
  source: {path: Example.app}
  destinations:
    repository:
      pkginfo: {catalogs: [testing]}
---
apiVersion: stemma/v1alpha1
kind: MacSoftware
metadata:
  name: fixture
spec:
  icon: fixture
  source: {url: %s/fixture.pkg}
  application: {path: Payload/SignedFixture.app}
  destinations:
    repository:
      pkginfo: {catalogs: [testing]}
---
apiVersion: stemma/v1alpha1
kind: WindowsSoftware
metadata:
  name: setup
spec:
  icon: setup
  source: {path: icon.msi}
  destinations:
    graph: {type: win32}
---
apiVersion: stemma/v1alpha1
kind: MacSoftware
metadata:
  name: branding
spec:
  icon: shared-artwork
  destinations:
    repository:
      pkginfo:
        installer_type: nopkg
        version: '1'
        installcheck_script: |
          #!/bin/sh
          exit 1
---
apiVersion: stemma/v1alpha1
kind: MacSoftware
metadata:
  name: plain
spec:
  destinations:
    repository:
      pkginfo:
        installer_type: nopkg
        version: '1'
        installcheck_script: |
          #!/bin/sh
          exit 1
`

func iconPNG(t *testing.T, edge int, shade uint8) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, edge, edge))
	img.SetRGBA(0, 0, color.RGBA{R: shade, A: 255})
	var data bytes.Buffer
	if err := png.Encode(&data, img); err != nil {
		t.Fatal(err)
	}
	return data.Bytes()
}

func TestUnchangedIconReusesCachedObject(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "icons"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "icons", "example.png"), iconPNG(t, 128, 10), 0600); err != nil {
		t.Fatal(err)
	}
	store, err := cas.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	first, err := iconInput(t.Context(), store, root, "example")
	if err != nil {
		t.Fatal(err)
	}
	path, _ := store.Path(first.Payload)
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	second, err := iconInput(t.Context(), store, root, "example")
	if err != nil || second.Payload != first.Payload {
		t.Fatalf("icon identity changed: %+v %v", second, err)
	}
	after, err := os.Stat(path)
	if err != nil || !os.SameFile(before, after) {
		t.Fatalf("unchanged icon rewrote its cached object: %v", err)
	}
}

// icnsWith wraps one PNG as the 128-pixel entry of an ICNS file.
func icnsWith(artwork []byte) []byte {
	var icns bytes.Buffer
	icns.WriteString("icns")
	_ = binary.Write(&icns, binary.BigEndian, uint32(16+len(artwork)))
	icns.WriteString("ic07")
	_ = binary.Write(&icns, binary.BigEndian, uint32(8+len(artwork)))
	icns.Write(artwork)
	return icns.Bytes()
}

// iconFixtures writes a Mac bundle whose ICNS wraps artwork and copies the MSI
// fixture that registers a product icon, returning both expected artworks.
func iconFixtures(t *testing.T, root string) (bundle, setup []byte) {
	t.Helper()
	bundle = iconPNG(t, 128, 33)
	for name, data := range map[string][]byte{
		"Example.app/Contents/Info.plist":             []byte(`<?xml version="1.0"?><plist version="1.0"><dict><key>CFBundleIdentifier</key><string>org.example.app</string><key>CFBundleName</key><string>Example</string><key>CFBundleShortVersionString</key><string>1.2</string><key>CFBundleVersion</key><string>123</string><key>CFBundleExecutable</key><string>example</string><key>CFBundleIconFile</key><string>AppIcon</string></dict></plist>`),
		"Example.app/Contents/MacOS/example":          []byte("#!/bin/sh\nexit 0\n"),
		"Example.app/Contents/Resources/AppIcon.icns": icnsWith(bundle),
	} {
		target := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chmod(filepath.Join(root, "Example.app/Contents/MacOS/example"), 0o755); err != nil {
		t.Fatal(err)
	}
	msi, err := os.ReadFile("../msi/testdata/icon.msi")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "icon.msi"), msi, 0o644); err != nil {
		t.Fatal(err)
	}
	ico, err := os.ReadFile("../msi/testdata/icon.ico")
	if err != nil {
		t.Fatal(err)
	}
	// The fixture ICO holds one PNG frame after its 22-byte directory.
	return bundle, ico[22:]
}

func TestIconsAreCreatedOnceAndPublishedAsExactBytes(t *testing.T) {
	server := httptest.NewServer(http.FileServer(http.Dir("../apple/testdata")))
	t.Cleanup(server.Close)
	root := t.TempDir()
	filename := filepath.Join(root, "stemma.yaml")
	testproject.Write(t, filename, fmt.Sprintf(iconProject, server.URL))
	bundleArtwork, setupArtwork := iconFixtures(t, root)
	published := map[string]plugin.Artifact{}
	applies := 0
	record := func(_ context.Context, request plugin.ReconcileRequest[json.RawMessage]) (plugin.ReconcileResponse, error) {
		if request.Method == "apply" {
			applies++
			asset := request.Inputs["icon"]
			if asset.SHA256 != "" {
				body, err := os.ReadFile(asset.Path)
				if err != nil {
					return plugin.ReconcileResponse{}, err
				}
				sum := sha256.Sum256(body)
				if hex.EncodeToString(sum[:]) != asset.SHA256 {
					t.Errorf("leased icon differs from its advertised digest for %s", request.Identity.Resource.Name)
				}
			}
			published[request.Identity.Resource.Name] = asset
		}
		return plugin.ReconcileResponse{}, nil
	}
	options := Options{ConfigPath: filename, CacheDir: t.TempDir(), Icons: IconOptions{Presentation: icon.Raw}, Handlers: map[string]reconcileHandler{"munki": record, "intune": record}}
	statuses := func(method string) map[string]string {
		t.Helper()
		options.Method = method
		report, err := Run(t.Context(), options)
		if err != nil {
			t.Fatalf("%s: %v", method, err)
		}
		result := map[string]string{}
		for _, resource := range report.Resources {
			result[resource.Name] = string(resource.Status)
			if resource.Reason != "" {
				result[resource.Name] = resource.Reason
			}
			if resource.Status == StatusUnchanged && len(resource.Artifacts) != 0 {
				t.Fatalf("%s: prepared %s although its asset exists", method, resource.Name)
			}
		}
		return result
	}
	assetIs := func(name string, want []byte) {
		t.Helper()
		got, err := icon.Read(root, name)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("icons/%s.png holds %d bytes, want %d: %v", name, len(got), len(want), err)
		}
	}

	// A new declaration is locked and extracts before its asset exists; the raw
	// presentation writes Mac and Windows artwork alike.
	statuses("update")
	want := map[string]string{"example": "changed", "setup": "changed", "fixture": "no artwork", "branding": "no installer output", "plain": "no icon declared"}
	if got := statuses("icon"); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("first run: %v", got)
	}
	assetIs("example", bundleArtwork)
	assetIs("setup", setupArtwork)
	if got := statuses("icon"); got["example"] != "unchanged" || got["setup"] != "unchanged" {
		t.Fatalf("existing artwork changed: %v", got)
	}
	custom := iconPNG(t, 512, 200)
	if err := icon.Write(root, "example", custom); err != nil {
		t.Fatal(err)
	}
	if got := statuses("icon"); got["example"] != "unchanged" {
		t.Fatalf("hand-made artwork changed: %v", got)
	}
	assetIs("example", custom)
	options.Icons.Force = true
	if got := statuses("icon"); got["example"] != "changed" || got["setup"] != "changed" {
		t.Fatalf("forced run: %v", got)
	}
	assetIs("example", bundleArtwork)
	if _, err := os.Stat(lock.Path(root)); err != nil {
		t.Fatal(err)
	}

	// Publication needs every declared asset, and hand-made artwork is as valid as extracted.
	if err := icon.Write(root, "fixture", custom); err != nil {
		t.Fatal(err)
	}
	options.Method = "apply"
	if _, err := Run(t.Context(), options); err == nil || !strings.Contains(err.Error(), "icons/shared-artwork.png") || !strings.Contains(err.Error(), "stemma icon") || applies != 0 {
		t.Fatalf("missing asset did not stop publication: applies=%d error=%v", applies, err)
	}
	if err := ValidateProject(t.Context(), options); err == nil || !strings.Contains(err.Error(), "icons/shared-artwork.png") {
		t.Fatalf("validation accepted a missing asset: %v", err)
	}
	if err := icon.Write(root, "shared-artwork", custom); err != nil {
		t.Fatal(err)
	}
	// A checkout can change during a long run. Publish only the bytes that
	// passed preflight, even if the declared file is replaced.
	options.Started = func(Selection) {
		if err := icon.Write(root, "shared-artwork", bundleArtwork); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Run(t.Context(), options); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string][]byte{"example": bundleArtwork, "setup": setupArtwork, "fixture": custom, "branding": custom} {
		digest := sha256.Sum256(want)
		artifact := published[name]
		if artifact.SHA256 != hex.EncodeToString(digest[:]) || artifact.Format != "png" || artifact.Size != int64(len(want)) {
			t.Fatalf("%s published %+v", name, artifact)
		}
	}
	if artifact, declared := published["plain"]; !declared || artifact.Path != "" {
		t.Fatalf("undeclared icon reached the destination: %+v", artifact)
	}
}

func TestIconInputUsesLockedArtworkWithoutBuilding(t *testing.T) {
	root := t.TempDir()
	fixture := t.TempDir()
	want, _ := iconFixtures(t, fixture)
	testarchive.Zip(t, filepath.Join(root, "vendor.zip"), fixture)
	project := `apiVersion: stemma/v1alpha1
kind: Project
metadata: {name: icons}
spec:
  imports: ['*.software.yaml']
  destinations:
    repository: {operation: munki, config: {path: repository}}
---
apiVersion: stemma/v1alpha1
kind: BuildMacPkg
metadata: {name: wrapper}
spec:
  inputs:
    vendor: {path: vendor.zip}
  package:
    identifier: org.example.wrapper
    version: "{{ inputs.vendor.facts['missing.app'].app.version }}"
  scripts:
    postinstall: '#!/bin/sh'
---
apiVersion: stemma/v1alpha1
kind: MacSoftware
metadata: {name: product}
spec:
  icon: branding
  source: {resource: {kind: BuildMacPkg, name: wrapper}}
  destinations:
    repository: {pkginfo: {catalogs: [testing]}}
`
	path := filepath.Join(root, "stemma.yaml")
	testproject.Write(t, path, project)
	opts := Options{ConfigPath: path, CacheDir: t.TempDir(), Method: "update", Resources: []string{"MacSoftware/product"}}
	if _, err := Run(t.Context(), opts); err != nil {
		t.Fatal(err)
	}
	lock, err := testproject.ReadLock(root)
	if err != nil {
		t.Fatal(err)
	}
	opts.Method = "icon"
	opts.Input = InputSelection{Name: "vendor", Path: "Example.app"}
	opts.Icons = IconOptions{Presentation: icon.Raw}
	report, err := Run(t.Context(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Resources) != 1 || report.Resources[0].Status != StatusChanged || report.Resources[0].Icon != "icons/branding.png" || len(report.Resources[0].Artifacts) != 0 {
		t.Fatalf("icon run: %+v", report.Resources)
	}
	got, err := icon.Read(root, "branding")
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("input artwork differs: %v", err)
	}
	after, err := testproject.ReadLock(root)
	if err != nil || !bytes.Equal(lock, after) {
		t.Fatalf("icon changed source lock: %v", err)
	}
	opts.Icons.Force = true
	opts.Input.Path = "Missing.app"
	if _, err := Run(t.Context(), opts); err == nil || !strings.Contains(err.Error(), `icon path "Missing.app"`) {
		t.Fatalf("missing icon path: %v", err)
	}
	opts.Input.Path = "../outside"
	if _, err := Run(t.Context(), opts); err == nil {
		t.Fatal("escaping selection accepted")
	}
	opts.Input.Path = "icon.msi"
	report, err = Run(t.Context(), opts)
	if err != nil || report.Resources[0].Status != StatusChanged {
		t.Fatalf("MSI input icon: %+v, %v", report.Resources, err)
	}
	opts.Input.Name = "unknown"
	if _, err := Run(t.Context(), opts); err == nil {
		t.Fatal("unknown input accepted")
	}
}

func TestIconInputRequiresUnambiguousArtwork(t *testing.T) {
	root := t.TempDir()
	iconFixtures(t, root)
	if err := os.CopyFS(filepath.Join(root, "Other.app"), os.DirFS(filepath.Join(root, "Example.app"))); err != nil {
		t.Fatal(err)
	}
	input := plugin.Artifact{Path: root, Filename: "vendor", Tree: true}
	if _, err := inputIconSubject(t.Context(), input, "", t.TempDir(), icon.Raw); err == nil || !strings.Contains(err.Error(), "multiple applications") {
		t.Fatalf("ambiguous artwork: %v", err)
	}
	subject, err := inputIconSubject(t.Context(), input, "Example.app/Contents/Resources/AppIcon.icns", t.TempDir(), icon.Raw)
	if err != nil || icon.Validate(subject.Artwork) != nil {
		t.Fatalf("explicit native artwork: %v", err)
	}
}

func TestIconArchiveRequiresAnArtworkSelection(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "artwork.png"), iconPNG(t, 128, 42), 0o644); err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(t.TempDir(), "vendor.zip")
	testarchive.Zip(t, archive, root)
	_, err := inputIconSubject(t.Context(), plugin.Artifact{Path: archive, Filename: "vendor.zip"}, "", t.TempDir(), icon.Raw)
	if err == nil || !strings.Contains(err.Error(), "--path") {
		t.Fatalf("archive selection: %v", err)
	}
}

func TestIconInputPackageWithoutApplication(t *testing.T) {
	root := t.TempDir()
	filename := filepath.Join(root, "script.pkg")
	scripts := t.TempDir()
	if err := os.Mkdir(filepath.Join(scripts, "Scripts"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(scripts, "Scripts", "postinstall"), []byte("#!/bin/sh\nexit 97\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := pkgbuild.Build(t.Context(), scripts, filename, pkgbuild.Options{Identifier: "org.example.script", Version: "1", Scripts: "Scripts"}); err != nil {
		t.Fatal(err)
	}
	testproject.Write(t, filepath.Join(root, "stemma.yaml"), `apiVersion: stemma/v1alpha1
kind: Project
metadata: {name: icons}
spec:
  imports: ['*.software.yaml']
  destinations:
    repo: {operation: munki, config: {path: repo}}
---
apiVersion: stemma/v1alpha1
kind: MacSoftware
metadata: {name: script}
spec:
  icon: script
  source: {path: script.pkg}
  destinations:
    repo: {pkginfo: {catalogs: [testing]}}
`)
	opts := Options{ConfigPath: filepath.Join(root, "stemma.yaml"), CacheDir: t.TempDir(), Method: "update", Resources: []string{"MacSoftware/script"}, Icons: IconOptions{Presentation: icon.Raw}}
	if _, err := Run(t.Context(), opts); err != nil {
		t.Fatal(err)
	}
	opts.Method = "icon"
	direct, err := Run(t.Context(), opts)
	if err != nil {
		t.Fatal(err)
	}
	opts.Input = InputSelection{Name: "source"}
	selected, err := Run(t.Context(), opts)
	if err != nil || selected.Resources[0].Reason != direct.Resources[0].Reason || !strings.HasPrefix(direct.Resources[0].Reason, "no application selected") {
		t.Fatalf("default=%+v input=%+v error=%v", direct, selected, err)
	}
}

// TestIconPathSelectsAnApplicationInThePreparedInstaller covers a vendor
// package holding several applications with none selected for detection.
func TestIconPathSelectsAnApplicationInThePreparedInstaller(t *testing.T) {
	root, fixture := t.TempDir(), t.TempDir()
	iconFixtures(t, fixture)
	if err := os.Remove(filepath.Join(fixture, "icon.msi")); err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(filepath.Join(fixture, "Other.app"), os.DirFS(filepath.Join(fixture, "Example.app"))); err != nil {
		t.Fatal(err)
	}
	want := iconPNG(t, 128, 77)
	if err := os.WriteFile(filepath.Join(fixture, "Other.app/Contents/Resources/AppIcon.icns"), icnsWith(want), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := pkgbuild.Build(t.Context(), fixture, filepath.Join(root, "vendor.pkg"), pkgbuild.Options{Identifier: "org.example.vendor", Version: "1", InstallLocation: "/Applications", Payload: ".", Compression: pkgbuild.Gzip}); err != nil {
		t.Fatal(err)
	}
	testproject.Write(t, filepath.Join(root, "stemma.yaml"), `apiVersion: stemma/v1alpha1
kind: Project
metadata: {name: icons}
spec:
  imports: ['*.software.yaml']
---
apiVersion: stemma/v1alpha1
kind: MacSoftware
metadata: {name: suite}
spec:
  icon: suite
  source: {path: vendor.pkg}
---
apiVersion: stemma/v1alpha1
kind: MacSoftware
metadata: {name: other}
spec:
  icon: other
  source: {path: vendor.pkg}
`)
	opts := Options{ConfigPath: filepath.Join(root, "stemma.yaml"), CacheDir: t.TempDir(), Method: "update", Resources: []string{"MacSoftware/suite"}, Icons: IconOptions{Presentation: icon.Raw}}
	if _, err := Run(t.Context(), opts); err != nil {
		t.Fatal(err)
	}
	opts.Method = "icon"
	report, err := Run(t.Context(), opts)
	if err != nil || !strings.HasPrefix(report.Resources[0].Reason, "no application selected; name one with --path") || !strings.Contains(report.Resources[0].Reason, "Payload/Other.app") {
		t.Fatalf("unselected: %+v, %v", report.Resources, err)
	}
	opts.Input.Path = "Payload/Missing.app"
	if _, err := Run(t.Context(), opts); err == nil || !strings.Contains(err.Error(), "Payload/Other.app") {
		t.Fatalf("missing application: %v", err)
	}
	opts.Input.Path = "Payload/Other.app"
	report, err = Run(t.Context(), opts)
	if err != nil || report.Resources[0].Status != StatusChanged {
		t.Fatalf("selected application: %+v, %v", report.Resources, err)
	}
	if got, err := icon.Read(root, "suite"); err != nil || !bytes.Equal(got, want) {
		t.Fatalf("selected artwork differs: %v", err)
	}
	opts.Resources = nil
	if _, err := Run(t.Context(), opts); err == nil || !strings.Contains(err.Error(), "path requires one resource selector") {
		t.Fatalf("a path across resources: %v", err)
	}
}

func TestIconFromLocalSourceNeedsNoLockOrCache(t *testing.T) {
	root, fixture := t.TempDir(), t.TempDir()
	filename := filepath.Join(root, "stemma.yaml")
	testproject.Write(t, filename, fmt.Sprintf(iconProject, "http://vendor.invalid"))
	bundleArtwork, _ := iconFixtures(t, fixture)
	artwork := iconPNG(t, 128, 77)
	artworkFile := filepath.Join(fixture, "artwork.icns")
	if err := os.WriteFile(artworkFile, icnsWith(artwork), 0o644); err != nil {
		t.Fatal(err)
	}
	cache := filepath.Join(t.TempDir(), "cache")
	var done []ResourceReport
	// The resource has no source and nothing was ever locked for it.
	options := Options{ConfigPath: filename, CacheDir: cache, Method: "icon", Resources: []string{"MacSoftware/branding"}, Icons: IconOptions{Presentation: icon.Raw, From: filepath.Join(fixture, "Example.app")}, ResourceDone: func(resource ResourceReport) error {
		done = append(done, resource)
		return nil
	}}
	outcome := func(want Status, asset []byte) {
		t.Helper()
		report, err := Run(t.Context(), options)
		if err != nil || len(report.Resources) != 1 || report.Resources[0].Status != want {
			t.Fatalf("icon from %s: %+v, %v", options.Icons.From, report.Resources, err)
		}
		got, err := icon.Read(root, "shared-artwork")
		if err != nil || !bytes.Equal(got, asset) {
			t.Fatalf("icons/shared-artwork.png holds %d bytes, want %d: %v", len(got), len(asset), err)
		}
	}
	outcome(StatusChanged, bundleArtwork)
	if len(done) != 1 || done[0].Icon != "icons/shared-artwork.png" {
		t.Fatalf("completed resources: %+v", done)
	}
	options.Icons.From = artworkFile
	outcome(StatusUnchanged, bundleArtwork)
	options.Icons.Force = true
	outcome(StatusChanged, artwork)
	for _, path := range []string{cache, lock.Path(root)} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("local icon touched %s: %v", path, err)
		}
	}

	for want, change := range map[string]func(*Options){
		"must declare an icon":      func(o *Options) { o.Resources = []string{"MacSoftware/plain"} },
		"one resource selector":     func(o *Options) { o.Resources = nil },
		"different artwork sources": func(o *Options) { o.Input.Name = "source" },
	} {
		rejected := options
		change(&rejected)
		if _, err := Run(t.Context(), rejected); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("want %q: %v", want, err)
		}
	}
}

func TestIconFromSelectsAnApplicationInsideAContainer(t *testing.T) {
	root, fixture := t.TempDir(), t.TempDir()
	filename := filepath.Join(root, "stemma.yaml")
	testproject.Write(t, filename, fmt.Sprintf(iconProject, "http://vendor.invalid"))
	iconFixtures(t, fixture)
	if err := os.Remove(filepath.Join(fixture, "icon.msi")); err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(filepath.Join(fixture, "Other.app"), os.DirFS(filepath.Join(fixture, "Example.app"))); err != nil {
		t.Fatal(err)
	}
	want := iconPNG(t, 128, 77)
	if err := os.WriteFile(filepath.Join(fixture, "Other.app/Contents/Resources/AppIcon.icns"), icnsWith(want), 0o644); err != nil {
		t.Fatal(err)
	}
	image := filepath.Join(t.TempDir(), "vendor.dmg")
	testdiskimage.Write(t, image, fixture)
	pkg := filepath.Join(t.TempDir(), "vendor.pkg")
	if err := pkgbuild.Build(t.Context(), fixture, pkg, pkgbuild.Options{Identifier: "org.example.vendor", Version: "1", InstallLocation: "/Applications", Payload: ".", Compression: pkgbuild.Gzip}); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct{ name, source, path string }{
		{"folder", fixture, "Other.app"},
		{"disk image", image, "Other.app"},
		{"package", pkg, "Payload/Other.app"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := os.RemoveAll(filepath.Join(root, icon.Directory)); err != nil {
				t.Fatal(err)
			}
			options := Options{ConfigPath: filename, Method: "icon", Resources: []string{"MacSoftware/branding"}, Icons: IconOptions{Presentation: icon.Raw, From: test.source}}
			if _, err := Run(t.Context(), options); err == nil || !strings.Contains(err.Error(), "multiple applications") || !strings.Contains(err.Error(), test.path) {
				t.Fatalf("ambiguous source: %v", err)
			}
			options.Input.Path = strings.Replace(test.path, "Other", "Missing", 1)
			if _, err := Run(t.Context(), options); err == nil || !strings.Contains(err.Error(), "Missing.app") {
				t.Fatalf("missing application: %v", err)
			}
			options.Input.Path = test.path
			report, err := Run(t.Context(), options)
			if err != nil || report.Resources[0].Status != StatusChanged {
				t.Fatalf("selected application: %+v, %v", report.Resources, err)
			}
			if got, err := icon.Read(root, "shared-artwork"); err != nil || !bytes.Equal(got, want) {
				t.Fatalf("selected artwork differs: %v", err)
			}
		})
	}
}
