package core

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Daily backup: at every start, at most one a day, a zip of data/*.json and the statements in
// HOME/backup, keeping the last BackupsToKeep. The Telegram session never goes into the backups.

const BackupsToKeep = 14

func (a *Store) BackupDir() string { return filepath.Join(a.Home, "backup") }

// DailyBackup returns the path of the zip created ("" if today's is already there or there is nothing to save).
func (a *Store) DailyBackup(s Settings, today time.Time) (string, error) {
	dir := a.BackupDir()
	dest := filepath.Join(dir, "backup_"+today.Format("2006-01-02")+".zip")
	if _, err := os.Stat(dest); err == nil {
		return "", nil
	}
	type entry struct{ path, name string }
	var files []entry
	js, err := listDir(a.DataDir(), ".json")
	if err != nil {
		return "", err
	}
	for _, p := range js {
		if !strings.HasSuffix(p, ".gotd.json") { // Telegram session
			files = append(files, entry{p, "data/" + filepath.Base(p)})
		}
	}
	xl, err := listDir(a.Resolve(s.OutputDir), ".xlsx")
	if err != nil {
		return "", err
	}
	for _, p := range xl {
		n := filepath.Base(p)
		if !strings.HasPrefix(n, "~$") && !strings.HasSuffix(n, ".tmp.xlsx") {
			files = append(files, entry{p, "Estratti/" + n})
		}
	}
	if len(files) == 0 {
		return "", nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	tmp := strings.TrimSuffix(dest, ".zip") + ".tmp"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return "", err
	}
	// any unreadable file fails the whole backup (no today's zip published), so the next start retries
	z := zip.NewWriter(out)
	for _, v := range files {
		if err = addToZip(z, v.path, v.name); err != nil {
			break
		}
	}
	if err == nil {
		err = z.Close()
	}
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp, dest)
	}
	if err != nil {
		os.Remove(tmp)
		return "", err
	}
	old, _ := filepath.Glob(filepath.Join(dir, "backup_*.zip"))
	sort.Strings(old)
	for len(old) > BackupsToKeep {
		os.Remove(old[0])
		old = old[1:]
	}
	return dest, nil
}

// addToZip copies a file into the zip; data/settings.json goes in without the Telegram secrets,
// every other key (even unknown ones) kept as it is.
func addToZip(z *zip.Writer, path, name string) error {
	if name != "data/settings.json" {
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		w, err := z.Create(name)
		if err == nil {
			_, err = io.Copy(w, in) // streamed: statements can be large
		}
		return err
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		return errors.New("settings.json: invalid JSON") // no detail: the content may hold secrets
	}
	delete(m, "bot_token")
	delete(m, "api_hash")
	if b, err = json.MarshalIndent(m, "", "  "); err != nil {
		return err
	}
	w, err := z.Create(name)
	if err == nil {
		_, err = w.Write(b)
	}
	return err
}

// listDir: the paths in dir ending with ext, sorted by name like filepath.Glob(dir+"/*"+ext) but without
// treating [ ] in dir as a pattern. A missing dir is empty; any other read error is returned.
func listDir(dir, ext string) ([]string, error) {
	es, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		// On Windows ReadDir can report a regular file as missing.
		if _, statErr := os.Stat(dir); errors.Is(statErr, fs.ErrNotExist) {
			return nil, nil
		}
	}
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range es { // ReadDir is already sorted by name
		if strings.HasSuffix(e.Name(), ext) {
			out = append(out, filepath.Join(dir, e.Name()))
		}
	}
	return out, nil
}
