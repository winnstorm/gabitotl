// Package binarchive extracts one executable from a release archive (zip or
// tar.gz) without letting anything else of the archive reach the disk.
package binarchive

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"strings"
)

// MaxBinary caps the unpacked executable.
const MaxBinary = 300 << 20

// Extract writes the single executable named want from the archive to
// dst (0755). Every entry name is validated first, so an archive with an
// absolute path, a drive letter, ".." or a symlink is refused as a whole; only
// the entry whose cleaned name is exactly want is read, so nothing else can
// land on disk.
func Extract(f *os.File, size int64, isZip bool, want, dst string) error {
	var err error
	if isZip {
		err = fromZip(f, size, want, dst)
	} else {
		if _, err = f.Seek(0, io.SeekStart); err == nil {
			err = fromTarGz(f, want, dst)
		}
	}
	if err != nil {
		os.Remove(dst)
	}
	return err
}

func checkName(name string) error {
	n := strings.ReplaceAll(name, "\\", "/")
	if strings.HasPrefix(n, "/") || strings.Contains(n, ":") {
		return fmt.Errorf("archive: unsafe path in archive: %q", name)
	}
	for _, p := range strings.Split(path.Clean(n), "/") {
		if p == ".." || badSegment(p) {
			return fmt.Errorf("archive: unsafe path in archive: %q", name)
		}
	}
	return nil
}

// badSegment refuses names Windows treats specially: reserved device names
// (with any extension) and trailing dots or spaces.
func badSegment(seg string) bool {
	if seg != strings.TrimRight(seg, ". ") && seg != "." {
		return true
	}
	base := strings.ToLower(seg)
	if i := strings.IndexByte(base, '.'); i >= 0 {
		base = base[:i]
	}
	switch strings.TrimRight(base, " ") {
	case "con", "prn", "aux", "nul", "conin$", "conout$":
		return true
	}
	return len(base) == 4 && (strings.HasPrefix(base, "com") || strings.HasPrefix(base, "lpt")) && base[3] >= '1' && base[3] <= '9'
}

func cleanName(name string) string { return path.Clean(strings.ReplaceAll(name, "\\", "/")) }

func fromZip(r io.ReaderAt, size int64, want, dst string) error {
	zr, err := zip.NewReader(r, size)
	if err != nil {
		return fmt.Errorf("archive: bad archive: %w", err)
	}
	var hit *zip.File
	for _, f := range zr.File {
		if err := checkName(f.Name); err != nil {
			return err
		}
		if f.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("archive: symlink in archive refused: %q", f.Name)
		}
		if cleanName(f.Name) == want && !f.FileInfo().IsDir() {
			if hit != nil {
				return fmt.Errorf("archive: duplicate %s in archive", want)
			}
			hit = f
		}
	}
	if hit == nil {
		return fmt.Errorf("archive: the archive has no %s; nothing was installed", want)
	}
	if hit.UncompressedSize64 > MaxBinary {
		return errors.New("archive: the executable is larger than expected")
	}
	rc, err := hit.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	return writeBinary(rc, int64(hit.UncompressedSize64), dst)
}

func fromTarGz(r io.Reader, want, dst string) error {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return fmt.Errorf("archive: bad archive: %w", err)
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	found := false
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("archive: bad archive: %w", err)
		}
		if err := checkName(h.Name); err != nil {
			return err
		}
		switch h.Typeflag {
		case tar.TypeSymlink, tar.TypeLink:
			return fmt.Errorf("archive: link in archive refused: %q", h.Name)
		case tar.TypeReg:
			if cleanName(h.Name) != want {
				continue
			}
			if found {
				return fmt.Errorf("archive: duplicate %s in archive", want)
			}
			if h.Size > MaxBinary {
				return errors.New("archive: the executable is larger than expected")
			}
			if err := writeBinary(tr, h.Size, dst); err != nil {
				return err
			}
			found = true
		}
	}
	if !found {
		return fmt.Errorf("archive: the archive has no %s; nothing was installed", want)
	}
	return nil
}

func writeBinary(src io.Reader, size int64, dst string) error {
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	n, err := io.Copy(out, io.LimitReader(src, size+1))
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err == nil && (n != size || n == 0) {
		err = errors.New("archive: the executable does not match its declared size")
	}
	return err
}
