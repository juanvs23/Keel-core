// Package backup keeps a snapshot of the files an operation is about to change,
// and puts them back. One snapshot is one operation: restore --list, latest and
// <id> all speak of the same unit. The store holds regular files only.
package backup

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"time"
)

const snapshotFile = "snapshot.json"

// Entry is one file of a snapshot. A file that did not exist is recorded as such,
// so restoring removes what the operation created.
type Entry struct {
	Path    string `json:"path"`
	Existed bool   `json:"existed"`
	Mode    uint32 `json:"mode,omitempty"`
	SHA256  string `json:"sha256,omitempty"`
	Blob    string `json:"blob,omitempty"`
}

// Snapshot is one operation's backup, in the order its files were given.
type Snapshot struct {
	ID      string  `json:"id"`
	Created string  `json:"created"`
	Reason  string  `json:"reason"`
	Entries []Entry `json:"entries"`
}

// Problem is a snapshot directory that cannot be used, and why.
type Problem struct {
	ID  string
	Err error
}

// Action says what restoring does to one file: restore, remove or unchanged.
type Action struct {
	Path string `json:"path"`
	Op   string `json:"op"`
}

// Result is what a restore did. Before is the snapshot it took of the current
// state first, so a restore can itself be undone.
type Result struct {
	ID      string   `json:"id"`
	Before  string   `json:"before,omitempty"`
	Actions []Action `json:"actions"`
}

// Store is a directory of snapshots.
type Store struct {
	Dir string
	Now func() time.Time
}

// Open returns the store under a state directory.
func Open(stateDir string) Store {
	return Store{Dir: filepath.Join(stateDir, "backups"), Now: time.Now}
}

// DefaultStateDir is where Keel-core keeps its state: KEEL_STATE_DIR, else
// %LOCALAPPDATA%\keel-core on Windows, else $XDG_STATE_HOME or ~/.local/state.
func DefaultStateDir() (string, error) {
	if d := os.Getenv("KEEL_STATE_DIR"); d != "" {
		return d, nil
	}
	if runtime.GOOS == "windows" {
		if d := os.Getenv("LOCALAPPDATA"); d != "" {
			return filepath.Join(d, "keel-core"), nil
		}
	}
	if d := os.Getenv("XDG_STATE_HOME"); d != "" {
		return filepath.Join(d, "keel-core"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "state", "keel-core"), nil
}

func sum(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// Take snapshots the given files before they change. A path that is a symlink is
// followed, so the real file is saved and a restore keeps the link. Directories
// and other non-regular files are refused.
func (s Store) Take(reason string, paths ...string) (Snapshot, error) {
	type item struct {
		path string
		e    Entry
		data []byte
	}
	var items []item
	seen := map[string]bool{}
	for _, p := range paths {
		if !filepath.IsAbs(p) {
			return Snapshot{}, fmt.Errorf("backup path %q must be absolute", p)
		}
		real := p
		if r, err := filepath.EvalSymlinks(p); err == nil {
			real = r
		}
		if seen[real] {
			continue
		}
		seen[real] = true
		it := item{path: real, e: Entry{Path: real}}
		info, err := os.Stat(real)
		switch {
		case errors.Is(err, fs.ErrNotExist):
		case err != nil:
			return Snapshot{}, err
		case !info.Mode().IsRegular():
			return Snapshot{}, fmt.Errorf("%s is not a regular file; the backup holds files only", real)
		default:
			data, err := os.ReadFile(real)
			if err != nil {
				return Snapshot{}, err
			}
			it.data = data
			it.e.Existed, it.e.Mode, it.e.SHA256 = true, uint32(info.Mode().Perm()), sum(data)
		}
		items = append(items, it)
	}

	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return Snapshot{}, err
	}
	// The id sorts by time, so "latest" is the newest. Two snapshots at the same
	// instant, or a clock that went back, must still sort in the order taken: the
	// time is moved past the newest id already there.
	const stamp = "20060102-150405.000000000"
	at := s.Now().UTC()
	if names, err := os.ReadDir(s.Dir); err == nil {
		for _, e := range names {
			if len(e.Name()) >= len(stamp) {
				if t, err := time.Parse(stamp, e.Name()[:len(stamp)]); err == nil && !at.After(t) {
					at = t.Add(time.Nanosecond)
				}
			}
		}
	}
	var id, dir string
	for try := 0; ; try++ {
		var r [2]byte
		if _, err := rand.Read(r[:]); err != nil {
			return Snapshot{}, err
		}
		id = at.Format(stamp) + "-" + hex.EncodeToString(r[:])
		dir = filepath.Join(s.Dir, id)
		err := os.Mkdir(dir, 0o700)
		if err == nil {
			break
		}
		if !errors.Is(err, fs.ErrExist) || try > 20 {
			return Snapshot{}, err
		}
	}
	snap := Snapshot{ID: id, Created: s.Now().UTC().Format(time.RFC3339), Reason: reason}
	for i, it := range items {
		if it.e.Existed {
			it.e.Blob = fmt.Sprintf("%03d.blob", i)
			if err := os.WriteFile(filepath.Join(dir, it.e.Blob), it.data, 0o600); err != nil {
				return Snapshot{}, err
			}
		}
		snap.Entries = append(snap.Entries, it.e)
	}
	// snapshot.json goes last: a directory without it is an interrupted backup,
	// reported as a problem and never taken for a complete one.
	data, _ := json.MarshalIndent(snap, "", "  ")
	if err := WriteFileAtomic(filepath.Join(dir, snapshotFile), append(data, '\n'), 0o600); err != nil {
		return Snapshot{}, err
	}
	return snap, nil
}

// Get reads one snapshot.
func (s Store) Get(id string) (Snapshot, error) {
	if id == "" || id != filepath.Base(id) {
		return Snapshot{}, fmt.Errorf("%q is not a backup id", id)
	}
	raw, err := os.ReadFile(filepath.Join(s.Dir, id, snapshotFile))
	if errors.Is(err, fs.ErrNotExist) {
		return Snapshot{}, fmt.Errorf("no backup %q (or it is incomplete)", id)
	}
	if err != nil {
		return Snapshot{}, err
	}
	var snap Snapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		return Snapshot{}, fmt.Errorf("backup %s: %w", id, err)
	}
	if snap.ID != id {
		return Snapshot{}, fmt.Errorf("backup %s names itself %q", id, snap.ID)
	}
	return snap, nil
}

// List returns the usable snapshots, newest first, and a problem for every
// directory that is not one.
func (s Store) List() ([]Snapshot, []Problem) {
	entries, err := os.ReadDir(s.Dir)
	if err != nil {
		return nil, nil
	}
	var snaps []Snapshot
	var bad []Problem
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		snap, err := s.Get(e.Name())
		if err != nil {
			bad = append(bad, Problem{ID: e.Name(), Err: err})
			continue
		}
		snaps = append(snaps, snap)
	}
	sort.Slice(snaps, func(i, j int) bool { return snaps[i].ID > snaps[j].ID })
	return snaps, bad
}

// Latest is the newest usable snapshot.
func (s Store) Latest() (Snapshot, error) {
	snaps, _ := s.List()
	if len(snaps) == 0 {
		return Snapshot{}, errors.New("there are no backups")
	}
	return snaps[0], nil
}

// Verify checks that every saved file is there and matches its recorded hash.
func (s Store) Verify(id string) error {
	snap, err := s.Get(id)
	if err != nil {
		return err
	}
	for _, e := range snap.Entries {
		if !e.Existed {
			continue
		}
		data, err := os.ReadFile(filepath.Join(s.Dir, id, e.Blob))
		if err != nil {
			return fmt.Errorf("backup %s: saved copy of %s is unreadable: %w", id, e.Path, err)
		}
		if sum(data) != e.SHA256 {
			return fmt.Errorf("backup %s: saved copy of %s does not match its recorded hash", id, e.Path)
		}
	}
	return nil
}

// Preview says what restoring would do, and changes nothing. A damaged backup is
// an error here, before anything is touched.
func (s Store) Preview(id string) (Result, error) {
	if err := s.Verify(id); err != nil {
		return Result{}, err
	}
	snap, _ := s.Get(id)
	res := Result{ID: id}
	for i := len(snap.Entries) - 1; i >= 0; i-- {
		e := snap.Entries[i]
		cur, err := os.ReadFile(e.Path)
		exists := err == nil
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return Result{}, err
		}
		op := "unchanged"
		switch {
		case e.Existed && (!exists || sum(cur) != e.SHA256):
			op = "restore"
		case !e.Existed && exists:
			op = "remove"
		}
		res.Actions = append(res.Actions, Action{Path: e.Path, Op: op})
	}
	return res, nil
}

// Restore puts a snapshot back, last file first. It checks the whole backup
// before touching anything and snapshots the current state first, so the
// restore can be undone. It is not atomic across files: if it fails midway, the
// result names the files done and Before names the snapshot to return to.
func (s Store) Restore(id string) (Result, error) {
	return s.restore(id, true)
}

func (s Store) restore(id string, keepBefore bool) (Result, error) {
	res, err := s.Preview(id)
	if err != nil {
		return Result{}, err
	}
	snap, _ := s.Get(id)
	if keepBefore {
		paths := make([]string, len(snap.Entries))
		for i, e := range snap.Entries {
			paths[i] = e.Path
		}
		before, err := s.Take("before restoring "+id, paths...)
		if err != nil {
			return Result{}, fmt.Errorf("could not back up the current state, nothing was changed: %w", err)
		}
		res.Before = before.ID
	}
	byPath := map[string]Entry{}
	for _, e := range snap.Entries {
		byPath[e.Path] = e
	}
	for _, a := range res.Actions {
		e := byPath[a.Path]
		switch a.Op {
		case "restore":
			data, err := os.ReadFile(filepath.Join(s.Dir, id, e.Blob))
			if err == nil {
				if err = os.MkdirAll(filepath.Dir(e.Path), 0o755); err == nil {
					err = WriteFileAtomic(e.Path, data, fs.FileMode(e.Mode))
				}
			}
			if err != nil {
				return res, fmt.Errorf("restoring %s: %w", e.Path, err)
			}
		case "remove":
			if err := os.Remove(e.Path); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return res, fmt.Errorf("removing %s: %w", e.Path, err)
			}
		}
	}
	return res, nil
}

// Apply snapshots the files, runs fn, and puts the files back if fn fails. This
// is how a failed install undoes the steps that did succeed. The snapshot is
// kept when fn succeeds, so the change can be undone later.
func (s Store) Apply(reason string, paths []string, fn func() error) error {
	snap, err := s.Take(reason, paths...)
	if err != nil {
		return fmt.Errorf("could not back up before changing anything: %w", err)
	}
	ferr := fn()
	if ferr == nil {
		return nil
	}
	if _, rerr := s.restore(snap.ID, false); rerr != nil {
		return fmt.Errorf("%w; undoing it also failed: %v (backup %s is kept)", ferr, rerr, snap.ID)
	}
	return fmt.Errorf("%w (undone from backup %s)", ferr, snap.ID)
}

// WriteFileAtomic writes next to the target and renames over it, so a reader
// sees the old file or the new one, never half of either.
func WriteFileAtomic(path string, data []byte, mode fs.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".keel-tmp-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	ok := false
	defer func() {
		if !ok {
			tmp.Close()
			os.Remove(name)
		}
	}()
	if _, err := bytes.NewReader(data).WriteTo(tmp); err != nil {
		return err
	}
	if err := tmp.Chmod(mode); err != nil && runtime.GOOS != "windows" {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(name, path); err != nil {
		return err
	}
	ok = true
	return nil
}

// WriteFileNew writes a file only if nothing is at the path, and says
// fs.ErrExist if something is. The check and the write are one step: the data is
// written next to the target and hard-linked into place, which fails if the path
// exists, so a file that appears between a look and the write is never replaced.
// A filesystem with no hard links falls back to a look and a rename, which has
// the window this function exists to close, and says so only by being slower to
// reason about: such filesystems are not where the installer is meant to run.
func WriteFileNew(path string, data []byte, mode fs.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".keel-new-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(mode); err != nil && runtime.GOOS != "windows" {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Link(name, path); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return fs.ErrExist
		}
		if _, serr := os.Lstat(path); serr == nil {
			return fs.ErrExist
		}
		return os.Rename(name, path)
	}
	return nil
}
