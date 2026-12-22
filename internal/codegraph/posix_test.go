package codegraph

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func makeTar(t *testing.T, headers ...tar.Header) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, h := range headers {
		if h.Typeflag == 0 {
			h.Typeflag, h.Size = tar.TypeReg, 1
		}
		if err := tw.WriteHeader(&h); err != nil {
			t.Fatal(err)
		}
		if h.Typeflag == tar.TypeReg {
			if _, err := tw.Write([]byte("x")); err != nil {
				t.Fatal(err)
			}
		}
	}
	tw.Close()
	gz.Close()
	return buf.Bytes()
}

func posixRig(t *testing.T, body []byte) *Installer {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("symlinks")
	}
	old := Assets["linux/amd64"]
	sum := sha256.Sum256(body)
	Assets["linux/amd64"] = Asset{Name: old.Name, SHA256: hex.EncodeToString(sum[:])}
	t.Cleanup(func() { Assets["linux/amd64"] = old })
	home := t.TempDir()
	return &Installer{
		Ports: Ports{
			Download: &fakeDL{body: body},
			Look:     func(string) (string, error) { return "", os.ErrNotExist },
			Run:      func(context.Context, string, ...string) (string, error) { return Version, nil },
		},
		GOOS: "linux", GOARCH: "amd64", Root: filepath.Join(home, ".codegraph"), LinkDir: filepath.Join(home, ".local", "bin"),
	}
}

func goodTar(t *testing.T) []byte {
	return makeTar(t,
		tar.Header{Name: "codegraph-linux-x64/", Typeflag: tar.TypeDir, Mode: 0o755},
		tar.Header{Name: "codegraph-linux-x64/bin/codegraph", Mode: 0o755},
		tar.Header{Name: "codegraph-linux-x64/lib/a.js", Mode: 0o644})
}

func TestPosixInstall(t *testing.T) {
	in, ctx := posixRig(t, goodTar(t)), context.Background()
	if res, err := in.Install(ctx, nil); err != nil || res.Path != in.Launcher() {
		t.Fatalf("%+v %v", res, err)
	}
	real, err := filepath.EvalSymlinks(in.Launcher())
	if err != nil || !strings.HasSuffix(real, "/.codegraph/versions/v"+Version+"/bin/codegraph") {
		t.Fatalf("launcher -> %q %v", real, err)
	}
	if fi, _ := os.Stat(real); fi.Mode()&0o100 == 0 {
		t.Error("the launcher is not executable")
	}
	if fi, _ := os.Stat(filepath.Join(in.Current(), "lib", "a.js")); fi == nil || fi.Mode()&0o111 != 0 {
		t.Error("lib/a.js is missing or executable")
	}
	if pl := in.Plan(ctx); pl.Action != ActionSkip || len(pl.Steps) != 0 {
		t.Errorf("second run: %+v", pl)
	}
}

func TestPosixLeavesWhatIsNotOurs(t *testing.T) {
	in, ctx := posixRig(t, goodTar(t)), context.Background()
	in.Look = func(string) (string, error) { return "/usr/bin/codegraph", nil }
	in.Run = func(context.Context, string, ...string) (string, error) { return "0.1.0", nil }
	if pl := in.Plan(ctx); pl.Action != ActionSkip || len(pl.Steps) != 0 {
		t.Errorf("an own copy must be kept: %+v", pl)
	}
	in = posixRig(t, goodTar(t))
	in.Run = func(context.Context, string, ...string) (string, error) { return "", errors.New("broken") }
	os.MkdirAll(in.LinkDir, 0o755)
	os.WriteFile(in.Launcher(), []byte("mine"), 0o755)
	if _, err := in.Install(ctx, nil); err == nil {
		t.Error("a regular file must not be replaced")
	}
	if b, _ := os.ReadFile(in.Launcher()); string(b) != "mine" {
		t.Errorf("file changed: %q", b)
	}
}

func TestPosixRefusesBadArchives(t *testing.T) {
	bad := map[string][]byte{
		"escape":  makeTar(t, tar.Header{Name: "a/../../x"}),
		"rooted":  makeTar(t, tar.Header{Name: "/etc/x"}),
		"symlink": makeTar(t, tar.Header{Name: "a/bin/codegraph", Typeflag: tar.TypeSymlink, Linkname: "/bin/sh"}),
		"empty":   makeTar(t, tar.Header{Name: "a/readme"}),
		"garbage": []byte("nope"),
	}
	for name, body := range bad {
		in := posixRig(t, body)
		if _, err := in.Install(context.Background(), nil); err == nil {
			t.Errorf("%s: accepted", name)
		}
		if _, err := os.Lstat(in.Launcher()); err == nil {
			t.Errorf("%s: something was installed", name)
		}
	}
	in := posixRig(t, goodTar(t))
	Assets["linux/amd64"] = Asset{Name: "codegraph-linux-x64.tar.gz", SHA256: strings.Repeat("0", 64)}
	if _, err := in.Install(context.Background(), nil); !errors.Is(err, ErrChecksum) {
		t.Errorf("checksum: %v", err)
	}
}
