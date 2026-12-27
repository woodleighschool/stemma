package archive

import (
	"archive/tar"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/woodleighschool/stemma/internal/fileio"
	"github.com/woodleighschool/stemma/internal/treefs"
)

// SymlinkMode keeps copied links independent of the host filesystem and umask.
const SymlinkMode = 0o755

// Pack writes a canonical TAR tree, retaining bytes, file and directory modes,
// and confined symlink targets. Symlink permissions are normalized to 0755.
func Pack(ctx context.Context, root string, output io.Writer) error {
	return packDir(ctx, root, output, false)
}

// PackGitTree keeps only the executable bit Git tracks for regular files.
// Two checkouts with different umasks produce the same archive.
func PackGitTree(ctx context.Context, root string, output io.Writer) error {
	return packDir(ctx, root, output, true)
}

func packDir(ctx context.Context, root string, output io.Writer, gitModes bool) error {
	scoped, err := os.OpenRoot(root)
	if err != nil {
		return err
	}
	defer func() { _ = scoped.Close() }()
	return packSelected(ctx, scoped, nil, output, gitModes)
}

// PackSelected writes selected entries and their parent directories in canonical
// order. Nil names selects the whole scoped root; directory names alone do not
// select their contents. Symlink parents are rejected rather than dereferenced.
func PackSelected(ctx context.Context, root *os.Root, names []string, output io.Writer) error {
	return packSelected(ctx, root, names, output, false)
}

func packSelected(ctx context.Context, root *os.Root, names []string, output io.Writer, gitModes bool) error {
	var selected map[string]bool
	if names != nil {
		selected = map[string]bool{}
		for _, name := range names {
			if _, err := safeName(name); err != nil {
				return err
			}
			selected[name] = true
			for parent := filepath.ToSlash(filepath.Dir(name)); parent != "."; parent = filepath.ToSlash(filepath.Dir(parent)) {
				info, err := root.Lstat(parent)
				if err != nil {
					return err
				}
				if !info.IsDir() {
					return fmt.Errorf("selected path %s traverses a symlink or nondirectory parent", name)
				}
				selected[parent] = true
			}
			if len(selected) > maxEntries {
				return fmt.Errorf("tree exceeds %d entries", maxEntries)
			}
		}
	}
	w := tar.NewWriter(output)
	var total int64
	count := 0
	visited := map[string]bool{".": true}
	err := treefs.Walk(treefs.Local(root), func(name string, parent fs.ReadLinkFS, entry fs.DirEntry) error {
		if selected != nil && !selected[name] {
			if entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		visited[name] = true
		if err := ctx.Err(); err != nil {
			return err
		}
		count++
		if count > maxEntries {
			return fmt.Errorf("tree exceeds %d entries", maxEntries)
		}
		if _, err := safeName(name); err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		target := ""
		if info.Mode()&os.ModeSymlink != 0 {
			target, err = parent.ReadLink(entry.Name())
			if err == nil {
				err = checkLink(name, target)
			}
			if err != nil {
				return err
			}
		} else if !info.IsDir() && !info.Mode().IsRegular() {
			return fmt.Errorf("unsupported tree entry %s", name)
		}
		if err := CheckMode(info); err != nil {
			return fmt.Errorf("tree entry %s: %w", name, err)
		}
		h, err := tar.FileInfoHeader(info, target)
		if err != nil {
			return err
		}
		h.Name = name
		switch {
		case h.Typeflag == tar.TypeSymlink:
			h.Mode = SymlinkMode
		case gitModes && (info.IsDir() || h.Mode&0o100 != 0):
			h.Mode = 0o755
		case gitModes:
			h.Mode = 0o644
		}
		h.ModTime = time.Unix(0, 0)
		h.AccessTime = time.Time{}
		h.ChangeTime = time.Time{}
		h.Uid = 0
		h.Gid = 0
		h.Uname = ""
		h.Gname = ""
		h.Format = tar.FormatPAX
		if err := w.WriteHeader(h); err != nil {
			return err
		}
		if info.Mode().IsRegular() {
			if info.Size() > maxBytes-total {
				return fmt.Errorf("tree exceeds size limit")
			}
			total += info.Size()
			f, err := treefs.OpenFile(parent, entry.Name())
			if err != nil {
				return err
			}
			if err := CheckXattrs(ctx, f.File.(*os.File)); err != nil {
				_ = f.Close()
				return err
			}
			n, err := io.Copy(w, io.LimitReader(fileio.Reader{Context: ctx, Reader: f}, info.Size()+1))
			closeErr := f.Close()
			if err != nil {
				return err
			}
			if closeErr != nil {
				return closeErr
			}
			if n != info.Size() {
				return fmt.Errorf("tree changed during import: %s", name)
			}
		}
		return nil
	})
	closeErr := w.Close()
	if err != nil {
		return err
	}
	for name := range selected {
		if !visited[name] {
			return fmt.Errorf("selected input changed during import: %s", name)
		}
	}
	return errors.Join(closeErr, ctx.Err())
}
