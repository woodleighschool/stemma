package munkirepo

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Writers hold the repository lock. Reject redirects before planning a change,
// including uploads to a nested path inherited from an existing pkginfo.
func repositoryFile(root, directory, location string) (string, error) {
	if !filepath.IsLocal(location) || strings.ContainsAny(location, "\\:") || slices.Contains(strings.Split(location, "/"), "..") || filepath.Clean(location) == "." {
		return "", fmt.Errorf("unsafe repository location %q", location)
	}
	name := filepath.Join(directory, filepath.FromSlash(location))
	filename := filepath.Join(root, name)
	for part := range strings.SplitSeq(name, string(filepath.Separator)) {
		root = filepath.Join(root, part)
		fi, err := os.Lstat(root)
		if errors.Is(err, fs.ErrNotExist) {
			break
		}
		if err != nil {
			return "", err
		}
		if fi.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("refusing repository symlink %s", root)
		}
		if root == filename && !fi.Mode().IsRegular() {
			return "", fmt.Errorf("repository entry %s is not a file", root)
		}
	}
	return filename, nil
}

type installerRefs struct {
	names map[string]bool
	files []os.FileInfo
}

// Native documents may spell the same location differently, including via
// directory aliases and case-insensitive volumes.
func (refs *installerRefs) index(packages *os.Root) error {
	for name := range refs.names {
		info, err := packages.Stat(name)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		refs.files = append(refs.files, info)
	}
	return nil
}

func (refs *installerRefs) contains(location string, file os.FileInfo) bool {
	return refs.names[filepath.Clean(filepath.FromSlash(location))] || file != nil && slices.ContainsFunc(refs.files, func(shared os.FileInfo) bool { return os.SameFile(shared, file) })
}

func (refs *installerRefs) collect(value any) {
	switch value := value.(type) {
	case map[string]any:
		for _, key := range []string{"installer_item_location", "uninstaller_item_location"} {
			if name, _ := value[key].(string); name != "" {
				refs.names[filepath.Clean(filepath.FromSlash(name))] = true
			}
		}
	case []any:
		for _, child := range value {
			refs.collect(child)
		}
	}
}

func checkReplacement(root, location string, items []item, current item) error {
	refs := installerRefs{names: map[string]bool{}}
	for _, other := range items {
		if other.path != current.path {
			refs.collect(other.document)
		}
	}
	// New files need no identity comparison.
	packages, err := os.OpenRoot(filepath.Join(root, "pkgs"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer func() { _ = packages.Close() }()
	file, err := packages.Stat(filepath.FromSlash(location))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if file != nil {
		if err := walkDocuments(filepath.Join(root, "catalogs"), func(_ string, v any) {
			entries, _ := v.([]any)
			for _, entry := range entries {
				doc, _ := entry.(map[string]any)
				if !sameItem(doc, current.document) {
					refs.collect(doc)
				}
			}
		}); err != nil {
			return err
		}
		if err := refs.index(packages); err != nil {
			return err
		}
	}
	if refs.contains(location, file) {
		return fmt.Errorf("installer %s is shared with another item, so its bytes cannot be replaced", location)
	}
	return nil
}
