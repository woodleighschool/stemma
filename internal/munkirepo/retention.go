package munkirepo

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/woodleighschool/stemma/internal/munki"
	"github.com/woodleighschool/stemma/plugin"
)

// Decide once, before changing any catalog or pkginfo. An older package being
// retired can itself pin another version until the next reconciliation.
func retirements(root string, current item, items, candidates []item, request plugin.ReconcileRequest[Config]) ([]item, error) {
	if len(candidates) == 0 {
		return nil, nil
	}
	name, _ := current.document["name"].(string)
	pins, known := munki.PendingReferences(request.Pins)
	if !known {
		return nil, nil
	}
	var previous map[string]any
	collectPins(current.document, pins)
	for _, other := range items {
		if other.path == current.path {
			previous = other.document
			continue
		}
		collectPins(other.document, pins)
	}
	if err := walkDocuments(filepath.Join(root, "manifests"), func(_ string, value any) { collectPins(value, pins) }); err != nil {
		return nil, err
	}
	// Catalogs can contain served items with no corresponding pkginfo. In
	// catalogs we are updating, the desired item replaces its old references.
	updating := affectedCatalogs(previous, current.document)
	err := walkDocuments(filepath.Join(root, "catalogs"), func(filename string, value any) {
		entries, _ := value.([]any)
		for _, entry := range entries {
			doc, _ := entry.(map[string]any)
			if updating[filepath.Base(filename)] && (sameItem(doc, previous) || sameItem(doc, current.document)) {
				continue
			}
			collectPins(doc, pins)
		}
	})
	if err != nil {
		return nil, err
	}
	var retired []item
	for _, old := range candidates {
		version, _ := old.document["version"].(string)
		if pins[name+"-"+version] || pins[name+"--"+version] || pins[name] && !sameAvailability(old.document, current.document) {
			continue
		}
		if location, _ := old.document["installer_item_location"].(string); location != "" {
			if _, err := repositoryFile(root, "pkgs", location); err != nil {
				return nil, err
			}
		}
		retired = append(retired, old)
	}
	return retired, nil
}

func (i item) displayVersion() string {
	version, _ := i.document["version"].(string)
	return cmp.Or(version, i.path)
}

func collectPins(value any, pins map[string]bool) {
	switch value := value.(type) {
	case string:
		pins[value] = true
	case []any:
		for _, entry := range value {
			collectPins(entry, pins)
		}
	case []string:
		for _, entry := range value {
			pins[entry] = true
		}
	case map[string]any:
		for key, entry := range value {
			switch key {
			case "requires", "update_for", "managed_installs", "managed_uninstalls", "managed_updates", "optional_installs", "optional_uninstalls", "featured_items", "default_installs", "conditional_items":
				collectPins(entry, pins)
			}
		}
	}
}

// A bare name can only replace an older item when its catalogs and installation
// constraints still make it available to the same clients.
func sameAvailability(a, b map[string]any) bool {
	for _, key := range []string{"catalogs", "supported_architectures"} {
		if !slices.Equal(sortedStrings(a[key]), sortedStrings(b[key])) {
			return false
		}
	}
	for _, key := range []string{"minimum_os_version", "maximum_os_version", "minimum_munki_version", "installable_condition"} {
		if hashValue(a[key]) != hashValue(b[key]) {
			return false
		}
	}
	return true
}

// Catalogs have already been published. Remove pkginfo documents first, then
// check remaining references before unlinking any shared installer bytes.
func prune(ctx context.Context, root string, retired []item, response *plugin.ReconcileResponse) error {
	if len(retired) == 0 {
		return nil
	}
	info, err := os.OpenRoot(filepath.Join(root, "pkgsinfo"))
	if err != nil {
		return err
	}
	defer func() { _ = info.Close() }()
	var locations []string
	for _, old := range retired {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := info.Remove(filepath.FromSlash(strings.TrimPrefix(old.path, "pkgsinfo/"))); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		response.Removed = append(response.Removed, old.displayVersion())
		if location, _ := old.document["installer_item_location"].(string); location != "" {
			locations = append(locations, location)
		}
	}
	if len(locations) == 0 {
		return nil
	}
	return removeInstallers(ctx, root, locations)
}

func removeInstallers(ctx context.Context, root string, locations []string) error {
	packages, err := os.OpenRoot(filepath.Join(root, "pkgs"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer func() { _ = packages.Close() }()
	refs := installerRefs{names: map[string]bool{}}
	for _, directory := range []string{"pkgsinfo", "catalogs"} {
		if err := walkDocuments(filepath.Join(root, directory), func(_ string, value any) { refs.collect(value) }); err != nil {
			return err
		}
	}
	if err := refs.index(packages); err != nil {
		return err
	}
	for _, location := range locations {
		if err := ctx.Err(); err != nil {
			return err
		}
		name := filepath.FromSlash(location)
		file, err := packages.Lstat(name)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if !file.Mode().IsRegular() {
			return fmt.Errorf("refusing to remove non-file installer %q", location)
		}
		if !refs.contains(name, file) {
			if err := packages.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
		}
	}
	return nil
}

func walkDocuments(root string, visit func(string, any)) error {
	info, err := os.Lstat(root)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refusing to read symlink %s", root)
	}
	scoped, err := os.OpenRoot(root)
	if err != nil {
		return err
	}
	defer func() { _ = scoped.Close() }()
	return fs.WalkDir(scoped.FS(), ".", func(name string, entry fs.DirEntry, err error) error {
		filename := filepath.Join(root, filepath.FromSlash(name))
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		// Munki ignores dotfiles, which desktop tools scatter through a repository.
		if name != "." && strings.HasPrefix(entry.Name(), ".") {
			if entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if entry.IsDir() {
			return nil
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing to read symlink %s", filename)
		}
		file, err := scoped.Open(filepath.FromSlash(name))
		if err != nil {
			return err
		}
		data, readErr := io.ReadAll(io.LimitReader(file, (32<<20)+1))
		closeErr := file.Close()
		if err := errors.Join(readErr, closeErr); err != nil {
			return err
		}
		if len(data) > 32<<20 {
			return fmt.Errorf("%s exceeds the repository read limit", filename)
		}
		var value any
		if err := munki.Unmarshal(data, &value); err != nil {
			return fmt.Errorf("%s: %w", filename, err)
		}
		visit(filename, value)
		return nil
	})
}
