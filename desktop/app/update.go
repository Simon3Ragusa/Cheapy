package app

// Automatic update from the GitHub releases: the app checks whether there is a new version, downloads
// it, verifies its SHA-256 digest (SHA256SUMS file of the release), replaces itself and restarts.

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strconv"
	"strings"
	"time"

	"Cheapy/i18n"
)

// Version of the app: set by the release build (-ldflags "-X Cheapy/app.Version=1.2.3").
var Version = "dev"

// Mode: "window" (Wails) or "browser" (web server); set by main. It decides which file to download.
var Mode = "window"

// Repository of the releases.
const Repository = "Simon3Ragusa/Cheapy"

var (
	githubAPI      = "https://api.github.com"
	githubDownload = "https://github.com"
	httpClient     = &http.Client{Timeout: 10 * time.Minute}
)

type UpdateInfo struct {
	Current   string `json:"current"`
	Latest    string `json:"latest"`
	Available bool   `json:"available"`
	Notes     string `json:"notes"`
	Page      string `json:"page"`
	Supported bool   `json:"supported"` // false: update by hand (e.g. a development build)
}

// numbers: "v1.10.2" -> [1 10 2] (also "v1.10.2-rc.1"); nil if it is not a version.
func numbers(v string) []int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	if v == "" {
		return nil
	}
	var out []int
	for _, p := range strings.Split(v, ".") {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return nil
		}
		out = append(out, n)
	}
	return out
}

// preRelease: "1.3.0-rc.1" -> ["rc" "1"]; nil for a final version. The build part (+...) is ignored.
func preRelease(v string) []string {
	if i := strings.IndexByte(v, '+'); i >= 0 {
		v = v[:i]
	}
	i := strings.IndexByte(v, '-')
	if i < 0 || i == len(v)-1 {
		return nil
	}
	return strings.Split(v[i+1:], ".")
}

// compareIdentifiers: semantic versioning order of two pre-release parts (numbers before words).
func compareIdentifiers(x, y string) int {
	nx, ex := strconv.Atoi(x)
	ny, ey := strconv.Atoi(y)
	switch {
	case ex == nil && ey == nil:
		return nx - ny
	case ex == nil:
		return -1
	case ey == nil:
		return 1
	}
	return strings.Compare(x, y)
}

// compareVersions: <0 if a comes before b, 0 if equal, >0 after, as in semantic versioning: 1.3.0-rc.1 comes
// before 1.3.0-rc.2, which comes before 1.3.0. ok=false if one of the two is not a version.
func compareVersions(a, b string) (int, bool) {
	na, nb := numbers(a), numbers(b)
	if na == nil || nb == nil {
		return 0, false
	}
	for i := 0; i < max(len(na), len(nb)); i++ {
		x, y := 0, 0
		if i < len(na) {
			x = na[i]
		}
		if i < len(nb) {
			y = nb[i]
		}
		if x != y {
			return x - y, true
		}
	}
	pa, pb := preRelease(a), preRelease(b)
	switch {
	case pa == nil && pb == nil:
		return 0, true
	case pa == nil: // the final version comes after its pre-releases
		return 1, true
	case pb == nil:
		return -1, true
	}
	for i := 0; i < min(len(pa), len(pb)); i++ {
		if c := compareIdentifiers(pa[i], pb[i]); c != 0 {
			return c, true
		}
	}
	return len(pa) - len(pb), true
}

// newer: b is more recent than a.
func newer(a, b string) bool {
	c, ok := compareVersions(a, b)
	return ok && c < 0
}

// release: what the app reads of a GitHub release.
type release struct {
	Tag        string `json:"tag_name"`
	Note       string `json:"body"`
	URL        string `json:"html_url"`
	Draft      bool   `json:"draft"`
	PreRelease bool   `json:"prerelease"`
}

// pickRelease: the most recent release among those listed; the pre-releases only with the beta channel.
func pickRelease(rels []release, beta bool) (release, bool) {
	var best release
	found := false
	for _, r := range rels {
		if r.Draft || (r.PreRelease && !beta) || numbers(r.Tag) == nil {
			continue
		}
		if !found || newer(best.Tag, r.Tag) {
			best, found = r, true
		}
	}
	return best, found
}

// betaUpdates: the hidden "beta channel" option (Settings → General, 7 taps on the version).
func (a *App) betaUpdates() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.svc != nil && a.svc.Settings.BetaUpdates
}

// assetName: the release file for this computer and this mode.
func assetName() (string, error) {
	switch goruntime.GOOS + "/" + Mode {
	case "windows/window":
		return "Cheapy-windows.exe", nil
	case "windows/browser":
		return "Cheapy-server-windows.exe", nil
	case "darwin/window":
		return "Cheapy-mac.zip", nil
	case "darwin/browser":
		if goruntime.GOARCH == "arm64" {
			return "Cheapy-server-mac-arm64", nil
		}
		return "Cheapy-server-mac-intel", nil
	}
	return "", i18n.Err("upd.unsupported_os")
}

func get(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Cheapy/"+Version)
	r, err := httpClient.Do(req)
	if err != nil {
		return nil, i18n.Errorf("upd.offline", err)
	}
	if r.StatusCode != http.StatusOK {
		r.Body.Close()
		return nil, i18n.Errorf("upd.github_status", r.Status)
	}
	return r, nil
}

// CheckUpdate asks GitHub for the latest published version.
func (a *App) CheckUpdate() (*UpdateInfo, error) {
	info := &UpdateInfo{Current: Version, Page: githubDownload + "/" + Repository + "/releases/latest"}
	_, errAsset := assetName()
	info.Supported = errAsset == nil && numbers(Version) != nil
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	// without the beta channel only the final versions (the "latest" release never is a pre-release)
	url := githubAPI + "/repos/" + Repository + "/releases/latest"
	beta := a.betaUpdates()
	if beta {
		url = githubAPI + "/repos/" + Repository + "/releases?per_page=30"
	}
	r, err := get(ctx, url)
	if err != nil {
		return info, err
	}
	defer r.Body.Close()
	var rel release
	if beta {
		var rels []release
		if err := json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(&rels); err != nil {
			return info, err
		}
		var ok bool
		if rel, ok = pickRelease(rels, true); !ok {
			return info, nil
		}
	} else if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&rel); err != nil {
		return info, err
	}
	info.Latest, info.Notes = strings.TrimPrefix(rel.Tag, "v"), rel.Note
	if rel.URL != "" {
		info.Page = rel.URL
	}
	info.Available = newer(Version, rel.Tag)
	return info, nil
}

// download saves url to path and returns its SHA-256 digest.
func download(ctx context.Context, url, path string) (string, error) {
	r, err := get(ctx, url)
	if err != nil {
		return "", err
	}
	defer r.Body.Close()
	f, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	_, err = io.Copy(io.MultiWriter(f, h), io.LimitReader(r.Body, 500<<20))
	if e := f.Close(); err == nil {
		err = e
	}
	return hex.EncodeToString(h.Sum(nil)), err
}

// expectedDigest of the file name, from the SHA256SUMS of the release.
func expectedDigest(ctx context.Context, tag, name string) (string, error) {
	r, err := get(ctx, fmt.Sprintf("%s/%s/releases/download/%s/SHA256SUMS", githubDownload, Repository, tag))
	if err != nil {
		return "", err
	}
	defer r.Body.Close()
	sc := bufio.NewScanner(io.LimitReader(r.Body, 1<<20))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 2 && strings.TrimPrefix(f[1], "*") == name {
			return strings.ToLower(f[0]), nil
		}
	}
	return "", i18n.Errorf("upd.no_digest", name)
}

// executable: the real path of the running program.
func executable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(exe)
}

// macBundle: the Cheapy.app folder that contains the executable.
func macBundle(exe string) (string, error) {
	app := filepath.Dir(filepath.Dir(filepath.Dir(exe))) // X.app/Contents/MacOS/X
	if !strings.HasSuffix(app, ".app") {
		return "", i18n.Err("upd.not_installed")
	}
	return app, nil
}

// Update downloads the latest version, verifies it and replaces the installed one (then call Restart).
func (a *App) Update() (string, error) {
	info, err := a.CheckUpdate()
	if err != nil {
		return "", err
	}
	if !info.Supported {
		return "", i18n.Err("upd.manual")
	}
	if !info.Available {
		return "", i18n.Errorf("upd.latest", Version)
	}
	name, _ := assetName()
	exe, err := executable()
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	tag := "v" + info.Latest
	want, err := expectedDigest(ctx, tag, name)
	if err != nil {
		return "", err
	}

	// the new file goes into the same folder as the old one: so the swap is a simple rename
	dir := filepath.Dir(exe)
	if goruntime.GOOS == "darwin" && Mode == "window" {
		app, err := macBundle(exe)
		if err != nil {
			return "", err
		}
		dir = filepath.Dir(app)
	}
	tmp, err := os.MkdirTemp(dir, ".Cheapy-update-")
	if err != nil {
		return "", i18n.Errorf("upd.cannot_write", dir, err)
	}
	defer os.RemoveAll(tmp)
	downloaded := filepath.Join(tmp, name)
	digest, err := download(ctx, fmt.Sprintf("%s/%s/releases/download/%s/%s", githubDownload, Repository, tag, name), downloaded)
	if err != nil {
		return "", err
	}
	if digest != want {
		return "", i18n.Err("upd.bad_digest")
	}

	if goruntime.GOOS == "darwin" && Mode == "window" {
		app, _ := macBundle(exe)
		if out, err := exec.Command("ditto", "-x", "-k", downloaded, tmp).CombinedOutput(); err != nil {
			return "", i18n.Errorf("upd.unzip", strings.TrimSpace(string(out)))
		}
		fresh := filepath.Join(tmp, "Cheapy.app")
		if _, err := os.Stat(fresh); err != nil {
			return "", i18n.Err("upd.no_app")
		}
		return info.Latest, swap(app, fresh)
	}
	return info.Latest, swap(exe, downloaded)
}

// old: where the replaced version goes (deleted at the next start).
func old(path string) string {
	return filepath.Join(filepath.Dir(path), "."+filepath.Base(path)+".old")
}

// oldNames: the names used for the replaced version, also by the first (Italian) releases.
func oldNames(path string) []string {
	return []string{old(path), filepath.Join(filepath.Dir(path), "."+filepath.Base(path)+".vecchio")}
}

// swap puts updated in place of path; the version in use is only renamed (allowed even while it runs).
func swap(path, updated string) error {
	v := old(path)
	os.RemoveAll(v)
	if err := os.Rename(path, v); err != nil {
		return i18n.Errorf("upd.replace", path, err)
	}
	if err := os.Rename(updated, path); err != nil {
		os.Rename(v, path) // back as before
		return i18n.Errorf("upd.install", err)
	}
	return nil
}

// cleanOld deletes the version replaced by the last update (at start).
func cleanOld() {
	exe, err := executable()
	if err != nil {
		return
	}
	if goruntime.GOOS == "darwin" && Mode == "window" {
		if app, err := macBundle(exe); err == nil {
			for _, p := range oldNames(app) {
				os.RemoveAll(p)
			}
		}
		return
	}
	for _, p := range oldNames(exe) {
		os.Remove(p)
	}
}

// Restart closes this copy and opens the one just installed.
func (a *App) Restart() error {
	exe, err := executable()
	if err != nil {
		return err
	}
	var cmd *exec.Cmd
	switch {
	case goruntime.GOOS == "darwin" && Mode == "window":
		app, err := macBundle(exe)
		if err != nil {
			return err
		}
		cmd = exec.Command("open", "-n", app)
	case Mode == "browser":
		// same address; the page already open reloads by itself, without opening another one
		args := []string{}
		for _, x := range os.Args[1:] {
			if x != "-restart" && x != "-no-open" && x != "-riavvio" && x != "-non-aprire" {
				args = append(args, x)
			}
		}
		cmd = exec.Command(exe, append(args, "-restart")...)
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	default:
		cmd = exec.Command(exe)
	}
	// from here on no change to the data: the new copy opens them as soon as this one releases them
	a.mu.Lock()
	a.err = i18n.Err("upd.restarting")
	a.mu.Unlock()
	Close(a)
	go func() {
		time.Sleep(300 * time.Millisecond) // the answer to this call arrives before closing
		if err := restartHere(exe, cmd); err != nil {
			fmt.Fprintln(os.Stderr, "restart:", err)
		}
		a.ui.Quit()
	}()
	return nil
}
