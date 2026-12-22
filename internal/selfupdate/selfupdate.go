// Package selfupdate tells the person when a newer GabitoTL is published and
// replaces the running binary when they ask for it.
//
// The check only asks GitHub which release is the latest one; it sends nothing
// about the person or the project. The archive is verified against the
// checksums.txt of the same release: that catches a corrupt or mixed-up
// download, and trust in the release itself rests on GitHub over https.
package selfupdate

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/winnstorm/gabitotl/internal/binarchive"
	"github.com/winnstorm/gabitotl/internal/codegraph"
	"github.com/winnstorm/gabitotl/internal/procattr"
)

const (
	repoURL = "https://github.com/winnstorm/gabitotl/releases/"
	// LatestURL redirects to the page of the latest release.
	LatestURL = repoURL + "latest"

	checkEvery  = 24 * time.Hour
	maxDownload = 100 << 20
	maxSums     = 64 << 10
)

var releaseRe = regexp.MustCompile(`^\d+\.\d+\.\d+$`)

// Newer reports whether latest is a release newer than current. A development
// build (anything that is not a plain x.y.z) never asks to be replaced.
func Newer(current, latest string) bool {
	current = strings.TrimPrefix(current, "v")
	return releaseRe.MatchString(current) && releaseRe.MatchString(latest) && codegraph.Compare(latest, current) > 0
}

// Latest asks GitHub for the version of the latest release. It reads the
// redirect of the web page, which has no request quota, and follows nothing.
func Latest(ctx context.Context) (string, error) { return latestFrom(ctx, http.DefaultTransport) }

func latestFrom(ctx context.Context, rt http.RoundTripper) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, LatestURL, nil)
	if err != nil {
		return "", err
	}
	c := &http.Client{Transport: rt, Timeout: 15 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := c.Do(req)
	if err != nil {
		return "", err
	}
	resp.Body.Close()
	v, ok := strings.CutPrefix(resp.Header.Get("Location"), repoURL+"tag/v")
	if !ok || !releaseRe.MatchString(v) {
		return "", fmt.Errorf("unexpected answer from %s (HTTP %d)", LatestURL, resp.StatusCode)
	}
	return v, nil
}

// State is what is remembered between sessions, in ~/.gabitotl/update.json.
type State struct {
	Checked  time.Time `json:"checked"`            // last attempt, successful or not
	Latest   string    `json:"latest,omitempty"`   // newest release seen
	Notified string    `json:"notified,omitempty"` // version the person was already told about
	Off      bool      `json:"off,omitempty"`      // no checks and no notices
}

func statePath(home string) string { return filepath.Join(home, ".gabitotl", "update.json") }

// LoadState reads the state; a missing or broken file is an empty one.
func LoadState(home string) State {
	var s State
	if b, err := os.ReadFile(statePath(home)); err == nil {
		_ = json.Unmarshal(b, &s)
	}
	return s
}

// SaveState writes the state atomically.
func SaveState(home string, s State) error {
	p := statePath(home)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	tmp := p + "." + token()
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, p); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// Due reports whether it is time to ask GitHub again.
func (s State) Due(now time.Time) bool {
	return !s.Off && (now.Sub(s.Checked) >= checkEvery || s.Checked.After(now.Add(time.Hour)))
}

// Refresh asks for the latest release and remembers it. The attempt is recorded
// first, so an offline machine tries once a day and not at every session.
func Refresh(ctx context.Context, home string, now time.Time, latest func(context.Context) (string, error)) (State, error) {
	s := LoadState(home)
	s.Checked = now
	if err := SaveState(home, s); err != nil {
		return s, err
	}
	v, err := latest(ctx)
	if err != nil {
		return s, err
	}
	s = LoadState(home) // a notice may have been recorded meanwhile
	s.Latest = v
	return s, SaveState(home, s)
}

// Pending returns the version to announce now ("" for none) and records it as
// announced, so each version is mentioned once.
func Pending(home, current string) string {
	s := LoadState(home)
	if s.Off || s.Notified == s.Latest || !Newer(current, s.Latest) {
		return ""
	}
	s.Notified = s.Latest
	if SaveState(home, s) != nil {
		return "" // it would repeat at every session
	}
	return s.Latest
}

// Updater replaces an installed binary.
type Updater struct {
	Exe          string // the real path of the running binary
	GOOS, GOARCH string
	Download     codegraph.Downloader
	// Run starts a gabitotl binary and returns its combined output.
	Run func(ctx context.Context, bin string, args ...string) (string, error)
}

// New returns the updater of the running binary.
func New() (*Updater, error) {
	exe, err := os.Executable()
	if err == nil {
		exe, err = filepath.EvalSymlinks(exe)
	}
	if err != nil {
		return nil, err
	}
	return &Updater{Exe: exe, GOOS: runtime.GOOS, GOARCH: runtime.GOARCH, Download: codegraph.NewHTTPDownloader(), Run: run}, nil
}

func run(ctx context.Context, bin string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	cmd := procattr.NoWindow(exec.CommandContext(ctx, bin, args...))
	cmd.Dir = filepath.Dir(bin) // the agents are configured for the person, not for a project
	cmd.WaitDelay = 2 * time.Second
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func token() string {
	var r [6]byte
	_, _ = rand.Read(r[:])
	return hex.EncodeToString(r[:])
}

// archive names the release asset and the executable inside it.
func (u *Updater) archive(v string) (asset, inner string) {
	base := "gabitotl_" + v + "_" + u.GOOS + "_" + u.GOARCH
	if u.GOOS == "windows" {
		return base + ".zip", base + "/gabitotl.exe"
	}
	return base + ".tar.gz", base + "/gabitotl"
}

// Update installs version v over the current binary and then runs `runtime
// apply` with it for the given agents. If the new binary does not start or
// cannot configure them, the previous one comes back and configures them again.
func (u *Updater) Update(ctx context.Context, v string, runtimes []string) error {
	if !releaseRe.MatchString(v) {
		return fmt.Errorf("bad version %q", v)
	}
	dir := filepath.Dir(u.Exe)
	u.sweep(dir)
	tok := token()
	stage := filepath.Join(dir, ".gabitotl-new-"+tok)
	if u.GOOS == "windows" {
		stage += ".exe"
	}
	if err := u.fetch(ctx, v, stage); err != nil {
		return err
	}
	defer os.Remove(stage)
	if out, err := u.Run(ctx, stage, "version"); err != nil || strings.TrimSpace(out) != "gabitotl "+v {
		return fmt.Errorf("the downloaded binary does not run here as version %s; nothing was changed", v)
	}
	old := filepath.Join(dir, ".gabitotl-old-"+tok)
	if err := os.Rename(u.Exe, old); err != nil {
		return fmt.Errorf("cannot replace %s: %w", u.Exe, err)
	}
	if err := os.Rename(stage, u.Exe); err != nil {
		return errors.Join(fmt.Errorf("cannot replace %s: %w", u.Exe, err), os.Rename(old, u.Exe))
	}
	if len(runtimes) > 0 {
		apply := []string{"runtime", "apply", "--runtime", strings.Join(runtimes, ",")}
		if out, err := u.Run(ctx, u.Exe, apply...); err != nil {
			cause := fmt.Errorf("the new version could not configure your agents: %w\n%s", err, tail(out))
			bad := filepath.Join(dir, ".gabitotl-old-"+token())
			if err := errors.Join(os.Rename(u.Exe, bad), os.Rename(old, u.Exe)); err != nil {
				return errors.Join(cause, fmt.Errorf("the previous version could not be put back (it is %s): %w", old, err))
			}
			os.Remove(bad)
			if _, err := u.Run(ctx, u.Exe, apply...); err != nil {
				return errors.Join(cause, errors.New("the previous version is back, but run `gabitotl doctor`: the agents may need a repair"))
			}
			return errors.Join(cause, errors.New("the previous version is back"))
		}
	}
	os.Remove(old) // on Windows it is still running: the next update sweeps it
	return nil
}

func tail(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 600 {
		s = "..." + strings.ToValidUTF8(s[len(s)-600:], "")
	}
	return s
}

// sweep removes binaries an earlier update left behind.
func (u *Updater) sweep(dir string) {
	for _, pat := range []string{".gabitotl-old-*", ".gabitotl-new-*"} {
		m, _ := filepath.Glob(filepath.Join(dir, pat))
		for _, p := range m {
			os.Remove(p)
		}
	}
}

// fetch downloads the archive of v, verifies it and writes its executable to stage.
func (u *Updater) fetch(ctx context.Context, v, stage string) error {
	asset, inner := u.archive(v)
	base := repoURL + "download/v" + v + "/"
	var sums bytes.Buffer
	if err := u.Download.Download(ctx, base+"checksums.txt", &sums, maxSums); err != nil {
		return fmt.Errorf("download checksums: %w", err)
	}
	want := ""
	for _, l := range strings.Split(sums.String(), "\n") {
		if f := strings.Fields(l); len(f) == 2 && strings.TrimPrefix(f[1], "*") == asset {
			want = f[0]
		}
	}
	if want == "" {
		return fmt.Errorf("release %s has no %s", v, asset)
	}
	dl, err := os.CreateTemp("", "gabitotl-update-*")
	if err != nil {
		return err
	}
	defer os.Remove(dl.Name())
	defer dl.Close()
	h := sha256.New()
	if err := u.Download.Download(ctx, base+asset, io.MultiWriter(dl, h), maxDownload); err != nil {
		return fmt.Errorf("download %s: %w", asset, err)
	}
	if !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), want) {
		return errors.New("the download does not match its published checksum; nothing was changed")
	}
	size, err := dl.Seek(0, io.SeekEnd)
	if err != nil {
		return err
	}
	return binarchive.Extract(dl, size, u.GOOS == "windows", inner, stage)
}
