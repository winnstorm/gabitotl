package selfupdate

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		cur, latest string
		want        bool
	}{
		{"0.3.1", "0.4.0", true}, {"v0.3.1", "0.3.2", true}, {"0.9.0", "0.10.0", true},
		{"0.4.0", "0.4.0", false}, {"0.5.0", "0.4.0", false}, {"0.4.0", "", false},
		{"0.1.0-dev", "0.4.0", false}, {"v0.3.1-5-gabc123", "0.4.0", false}, {"0.3.1", "0.4.0; rm", false},
	} {
		if got := Newer(c.cur, c.latest); got != c.want {
			t.Errorf("Newer(%q, %q) = %v", c.cur, c.latest, got)
		}
	}
}

type rtFunc func(*http.Request) (*http.Response, error)

func (f rtFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestLatestReadsOnlyTheRedirect(t *testing.T) {
	for loc, want := range map[string]string{
		repoURL + "tag/v1.2.3":               "1.2.3",
		repoURL + "tag/v1.2.3-rc.1":          "",
		"https://evil.example/tag/v9.9.9":    "",
		"":                                   "",
		repoURL + "tag/v1.2.3\" ignore this": "",
	} {
		calls := 0
		v, err := latestFrom(context.Background(), rtFunc(func(r *http.Request) (*http.Response, error) {
			calls++
			return &http.Response{StatusCode: 302, Header: http.Header{"Location": {loc}}, Body: io.NopCloser(strings.NewReader("")), Request: r}, nil
		}))
		if v != want || (err == nil) != (want != "") || calls != 1 {
			t.Errorf("%q: %q %v, %d calls", loc, v, err, calls)
		}
	}
}

func TestNoticeOncePerVersionAndDailyCheck(t *testing.T) {
	home, now, ctx := t.TempDir(), time.Now(), context.Background()
	if !LoadState(home).Due(now) {
		t.Error("the first check is due")
	}
	if _, err := Refresh(ctx, home, now, func(context.Context) (string, error) { return "", errors.New("offline") }); err == nil {
		t.Error("the error must come back")
	}
	if s := LoadState(home); s.Due(now.Add(time.Hour)) || !s.Due(now.Add(25*time.Hour)) {
		t.Error("a failed check waits a day too")
	}
	if _, err := Refresh(ctx, home, now, func(context.Context) (string, error) { return "0.4.0", nil }); err != nil {
		t.Fatal(err)
	}
	if v := Pending(home, "0.3.1"); v != "0.4.0" {
		t.Errorf("first: %q", v)
	}
	if v := Pending(home, "0.3.1"); v != "" {
		t.Errorf("again: %q", v)
	}
	s := LoadState(home)
	s.Latest, s.Off = "0.5.0", true
	if err := SaveState(home, s); err != nil {
		t.Fatal(err)
	}
	if v := Pending(home, "0.3.1"); v != "" || LoadState(home).Due(now.Add(99*time.Hour)) {
		t.Errorf("off: %q", v)
	}
}

type files map[string][]byte

func (f files) Download(_ context.Context, url string, dst io.Writer, _ int64) error {
	b, ok := f[url]
	if !ok {
		return errors.New("HTTP 404")
	}
	_, err := dst.Write(b)
	return err
}

func rig(t *testing.T, tamper bool, runErr func(bin string, args []string) error) (*Updater, *[]string) {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	_ = tw.WriteHeader(&tar.Header{Name: "gabitotl_0.4.0_linux_amd64/gabitotl", Mode: 0o755, Size: 3, Typeflag: tar.TypeReg})
	_, _ = tw.Write([]byte("new"))
	tw.Close()
	gz.Close()
	sum := sha256.Sum256(buf.Bytes())
	if tamper {
		sum[0]++
	}
	base := repoURL + "download/v0.4.0/"
	u := &Updater{Exe: filepath.Join(t.TempDir(), "gabitotl"), GOOS: "linux", GOARCH: "amd64", Download: files{
		base + "checksums.txt":                     []byte(hex.EncodeToString(sum[:]) + "  gabitotl_0.4.0_linux_amd64.tar.gz\n"),
		base + "gabitotl_0.4.0_linux_amd64.tar.gz": buf.Bytes(),
	}}
	if err := os.WriteFile(u.Exe, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	var log []string
	u.Run = func(_ context.Context, bin string, args ...string) (string, error) {
		b, _ := os.ReadFile(bin)
		log = append(log, string(b)+" "+strings.Join(args, " "))
		if runErr != nil {
			if err := runErr(string(b), args); err != nil {
				return "boom", err
			}
		}
		return "gabitotl 0.4.0\n", nil
	}
	return u, &log
}

func check(t *testing.T, u *Updater, want string) {
	t.Helper()
	if b, _ := os.ReadFile(u.Exe); string(b) != want {
		t.Errorf("binary is %q, want %q", b, want)
	}
	if e, _ := os.ReadDir(filepath.Dir(u.Exe)); len(e) != 1 {
		t.Errorf("leftovers: %v", e)
	}
}

func TestUpdate(t *testing.T) {
	u, log := rig(t, false, nil)
	if err := u.Update(context.Background(), "0.4.0", []string{"claude-code", "kiro"}); err != nil {
		t.Fatal(err)
	}
	check(t, u, "new")
	if got := strings.Join(*log, "|"); got != "new version|new runtime apply --runtime claude-code,kiro" {
		t.Errorf("runs: %s", got)
	}
}

func TestUpdateFailuresKeepThePreviousVersion(t *testing.T) {
	u, _ := rig(t, true, nil)
	if err := u.Update(context.Background(), "0.4.0", nil); err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Errorf("tampered: %v", err)
	}
	check(t, u, "old")

	u, _ = rig(t, false, func(_ string, a []string) error {
		if a[0] == "version" {
			return errors.New("exec format error")
		}
		return nil
	})
	if err := u.Update(context.Background(), "0.4.0", nil); err == nil {
		t.Error("a binary that does not start was accepted")
	}
	check(t, u, "old")

	u, log := rig(t, false, func(bin string, a []string) error {
		if bin == "new" && a[0] == "runtime" {
			return errors.New("exit 1")
		}
		return nil
	})
	if err := u.Update(context.Background(), "0.4.0", []string{"kiro"}); err == nil || !strings.Contains(err.Error(), "previous version is back") {
		t.Errorf("failed apply: %v", err)
	}
	check(t, u, "old")
	if l := *log; l[len(l)-1] != "old runtime apply --runtime kiro" {
		t.Errorf("the old version must configure the agents again: %v", l)
	}
}
