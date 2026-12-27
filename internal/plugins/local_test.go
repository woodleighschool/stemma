package plugins

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"github.com/oras-project/oras-go/v3"
	"github.com/oras-project/oras-go/v3/content/memory"
	"github.com/woodleighschool/stemma/internal/cas"
	"github.com/woodleighschool/stemma/internal/config"
	"github.com/woodleighschool/stemma/internal/fileio"
)

func TestLocalSnapshot(t *testing.T) {
	for _, tree := range []bool{false, true} {
		name := "file"
		if tree {
			name = "tree"
		}
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "run")
			if err := os.WriteFile(path, []byte("original executable"), 0o755); err != nil {
				t.Fatal(err)
			}
			declaration := config.Plugin{Path: "run"}
			if tree {
				declaration.Path = root
				declaration.Entrypoint = "run"
				path = filepath.Join(root, "helper.txt")
				if err := os.WriteFile(path, []byte("original helper"), 0o640); err != nil {
					t.Fatal(err)
				}
			}
			cache, err := cas.Open(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			store := New(cache, true)
			if _, _, err := store.Load(t.Context(), root, declaration, Entry{}, false); err == nil || !strings.Contains(err.Error(), "not locked") {
				t.Fatalf("unlocked local files loaded: %v", err)
			}
			bundle, entry, err := store.Load(t.Context(), root, declaration, Entry{}, true)
			if err != nil {
				t.Fatal(err)
			}
			if _, _, err := store.Load(t.Context(), root, declaration, entry, false); err != nil {
				t.Fatal(err)
			}
			if err := os.RemoveAll(cache.Dir); err != nil {
				t.Fatal(err)
			}
			cache, err = cas.Open(cache.Dir)
			if err != nil {
				t.Fatal(err)
			}
			store = New(cache, true)
			recovered, locked, err := store.Load(t.Context(), root, declaration, entry, false)
			if err != nil || recovered.Manifest != bundle.Manifest || recovered.Executable != bundle.Executable || locked != entry {
				t.Fatalf("cold recovery changed plugin: %+v %v", recovered, err)
			}
			store.Verify = true
			if _, _, err := store.Load(t.Context(), root, declaration, entry, false); err != nil {
				t.Fatalf("verification rejected an intact installation: %v", err)
			}
			// A complete installation is trusted as it is; only Verify reads it again.
			installed := filepath.Join(filepath.Dir(bundle.Executable), "added.txt")
			if err := os.WriteFile(installed, []byte("added"), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, _, err := store.Load(t.Context(), root, declaration, entry, false); err == nil || !strings.Contains(err.Error(), "differ") {
				t.Fatalf("verification accepted edited installed files: %v", err)
			}
			store.Verify = false
			if _, _, err := store.Load(t.Context(), root, declaration, entry, false); err != nil {
				t.Fatalf("load did not trust a complete installation: %v", err)
			}
			if _, err := os.Stat(installed); err != nil {
				t.Fatalf("load installed again: %v", err)
			}
			if err := os.WriteFile(path, []byte("changed"), 0o755); err != nil {
				t.Fatal(err)
			}
			if _, _, err := store.Load(t.Context(), root, declaration, entry, false); err == nil || !strings.Contains(err.Error(), "changed") {
				t.Fatalf("locked load accepted changed local code: %v", err)
			}
			original, err := os.ReadFile(bundle.Executable)
			if err != nil || string(original) != "original executable" {
				t.Fatalf("installation followed live code: %s %v", original, err)
			}
			if tree {
				helper, err := os.ReadFile(filepath.Join(filepath.Dir(bundle.Executable), "helper.txt"))
				if err != nil || string(helper) != "original helper" {
					t.Fatalf("lost helper snapshot: %s %v", helper, err)
				}
			}
			changed, updated, err := store.Load(t.Context(), root, declaration, entry, true)
			if err != nil || changed.Manifest == bundle.Manifest || updated.Digest == entry.Digest {
				t.Fatalf("local change kept old identity: %v", err)
			}
			if data, err := os.ReadFile(filepath.Join(filepath.Dir(changed.Executable), filepath.Base(path))); err != nil || string(data) != "changed" {
				t.Fatalf("update installed %q: %v", data, err)
			}
		})
	}
}

func TestLocalBundleTracksGitExecutableBits(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no POSIX executable bit")
	}
	root := t.TempDir()
	plugin := filepath.Join(root, "tool", "plugin")
	helper := filepath.Join(root, "tool", "data", "config")
	for path, mode := range map[string]os.FileMode{plugin: 0o755, helper: 0o644} {
		if err := fileio.Write(path, []byte("fixture"), mode); err != nil {
			t.Fatal(err)
		}
	}
	for _, dir := range []string{filepath.Dir(plugin), filepath.Dir(helper)} {
		if err := os.Chmod(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	cache, err := cas.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	store := New(cache, true)
	declaration := config.Plugin{Path: "tool"}
	first, lock, err := store.Load(t.Context(), root, declaration, Entry{}, true)
	if err != nil {
		t.Fatal(err)
	}
	for path, mode := range map[string]os.FileMode{
		filepath.Dir(plugin): 0o700, filepath.Dir(helper): 0o700, plugin: 0o700, helper: 0o600,
	} {
		if err := os.Chmod(path, mode); err != nil {
			t.Fatal(err)
		}
	}
	store.Verify = true
	second, _, err := store.Load(t.Context(), root, declaration, lock, false)
	if err != nil || second.Manifest != first.Manifest {
		t.Fatalf("restricted checkout changed plugin identity: %v, %v", second, err)
	}
	if err := os.Chmod(helper, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.Load(t.Context(), root, declaration, lock, false); err == nil || !strings.Contains(err.Error(), "changed") {
		t.Fatalf("newly executable helper accepted by existing lock: %v", err)
	}
}

func TestImageTagsLockTheirIndex(t *testing.T) {
	target := memory.New()
	first, _ := fixtureManifest(t, target, "linux", "amd64", fixtureArchive(t, "plugin", "first", false))
	firstIndex := fixtureIndex(t, target, first)
	second, _ := fixtureManifest(t, target, "linux", "amd64", fixtureArchive(t, "plugin", "second", false))
	secondIndex := fixtureIndex(t, target, second)
	const image = "registry.example/plugin:dev"
	if err := target.Tag(t.Context(), firstIndex, image); err != nil {
		t.Fatal(err)
	}
	cache, err := cas.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	s := New(cache, false)
	s.platform = ocispec.Platform{OS: "linux", Architecture: "amd64"}
	s.registry = func(string) (oras.ReadOnlyTarget, error) { return target, nil }
	declaration := config.Plugin{Image: image}
	if _, _, err := s.Load(t.Context(), "", declaration, Entry{}, false); err == nil || !strings.Contains(err.Error(), "not locked") {
		t.Fatalf("unlocked tag loaded: %v", err)
	}
	bundle, entry, err := s.Load(t.Context(), "", declaration, Entry{}, true)
	if err != nil || bundle.Manifest != first.Digest.String() || entry.Digest != firstIndex.Digest.String() {
		t.Fatalf("resolved %+v to %+v: %v", entry, bundle, err)
	}
	if err := target.Tag(t.Context(), secondIndex, image); err != nil {
		t.Fatal(err)
	}
	if locked, _, err := s.Load(t.Context(), "", declaration, entry, false); err != nil || locked.Manifest != first.Digest.String() {
		t.Fatalf("locked load followed the moved tag: %+v %v", locked, err)
	}
	if settled, kept, err := s.Load(t.Context(), "", declaration, entry, true); err != nil || kept != entry || settled.Manifest != first.Digest.String() {
		t.Fatalf("resolving a locked declaration moved it: %+v %v", kept, err)
	}
	if _, refreshed, err := s.Load(t.Context(), "", declaration, Entry{}, true); err != nil || refreshed.Digest != secondIndex.Digest.String() {
		t.Fatalf("refresh kept the old index: %+v %v", refreshed, err)
	}
	other := config.Plugin{Image: "registry.example/plugin:main"}
	if _, _, err := s.Load(t.Context(), "", other, entry, false); err == nil || !strings.Contains(err.Error(), "not locked") {
		t.Fatalf("another tag used the old entry: %v", err)
	}
	pinned := config.Plugin{Image: "registry.example/plugin:dev@" + firstIndex.Digest.String()}
	bundle, entry, err = s.Load(t.Context(), "", pinned, Entry{}, false)
	if err != nil || bundle.Manifest != first.Digest.String() || entry != (Entry{}) {
		t.Fatalf("declared digest needed a lock entry: %+v %+v %v", bundle, entry, err)
	}
}
