package codegraph

import (
	"archive/tar"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Linux and macOS use the layout of the official install.sh, so `codegraph
// upgrade` keeps working: ~/.codegraph/versions/v<version>, the "current" link,
// and a ~/.local/bin/codegraph link. The user's PATH is only checked, never edited.

func (in *Installer) posix() bool { return in.GOOS != "windows" }

// swapPosix moves stage into versions/ and points both links at it. Older
// versions stay on disk: a running server may still use them.
func (in *Installer) swapPosix(stage string) error {
	link := in.Launcher()
	if fi, err := os.Lstat(link); err == nil && fi.Mode()&os.ModeSymlink == 0 {
		return fmt.Errorf("codegraph: %s exists and is not a link; it was left alone and nothing was installed", link)
	}
	dest := filepath.Join(in.Root, "versions", "v"+Version)
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return fmt.Errorf("codegraph: %w", err)
	}
	if err := os.MkdirAll(in.LinkDir, 0o755); err != nil {
		return fmt.Errorf("codegraph: %w", err)
	}
	aside := dest + ".old-" + in.token()
	replaced := in.mv(dest, aside) == nil
	if err := in.mv(stage, dest); err != nil {
		if replaced {
			_ = in.mv(aside, dest)
		}
		return fmt.Errorf("codegraph: activate: %w", err)
	}
	if replaced {
		os.RemoveAll(aside)
	}
	if err := in.relink(dest, in.Current()); err != nil {
		return err
	}
	return in.relink(filepath.Join(dest, "bin", "codegraph"), link)
}

// relink replaces the symlink at name atomically.
func (in *Installer) relink(target, name string) error {
	tmp := name + ".new-" + in.token()
	if err := os.Symlink(target, tmp); err != nil {
		return fmt.Errorf("codegraph: activate: %w", err)
	}
	if err := in.mv(tmp, name); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("codegraph: activate: %w", err)
	}
	return nil
}

func (in *Installer) linkDirOnPath() bool {
	for _, e := range filepath.SplitList(os.Getenv("PATH")) {
		if e != "" && filepath.Clean(e) == filepath.Clean(in.LinkDir) {
			return true
		}
	}
	return false
}

// extractTarGz is extractZip for the Linux and macOS bundles: same name checks,
// only regular files and directories, same total size cap.
func extractTarGz(r io.Reader, dst string) error {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return fmt.Errorf("codegraph: bad archive: %w", err)
	}
	defer gz.Close()
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	names := newEntryNames(dst)
	var total int64
	for tr := tar.NewReader(gz); ; {
		h, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("codegraph: bad archive: %w", err)
		}
		if h.Typeflag != tar.TypeReg && h.Typeflag != tar.TypeDir {
			return fmt.Errorf("codegraph: link or special file in archive refused: %q", h.Name)
		}
		target, err := names.target(h.Name)
		if err != nil {
			return err
		}
		if target == "" {
			continue
		}
		if h.Typeflag == tar.TypeDir {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if total += h.Size; total > maxUnpacked {
			return errors.New("codegraph: archive unpacks to too much data")
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		mode := os.FileMode(0o644)
		if h.FileInfo().Mode()&0o111 != 0 {
			mode = 0o755
		}
		if err := writeFile(tr, h.Size, target, mode); err != nil {
			return fmt.Errorf("codegraph: %q: %w", h.Name, err)
		}
	}
}

func isTarGz(name string) bool { return strings.HasSuffix(name, ".tar.gz") }
