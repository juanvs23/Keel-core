package backup

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func newStore(t *testing.T) (Store, string) {
	t.Helper()
	root := t.TempDir()
	s := Open(filepath.Join(root, "state"))
	n := 0
	s.Now = func() time.Time { n++; return time.Date(2026, 12, 7, 10, 0, n, 0, time.UTC) }
	work := filepath.Join(root, "work")
	if err := os.MkdirAll(work, 0o755); err != nil {
		t.Fatal(err)
	}
	return s, work
}

func write(t *testing.T, p, body string, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(p, []byte(body), mode); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestTakeRestoreRoundTrip(t *testing.T) {
	s, w := newStore(t)
	a, b := filepath.Join(w, "a.md"), filepath.Join(w, "b.md")
	write(t, a, "A0", 0o640)
	write(t, b, "B0", 0o600)
	snap, err := s.Take("test", a, b)
	if err != nil {
		t.Fatal(err)
	}
	write(t, a, "A1", 0o600)
	os.Remove(b)
	res, err := s.Restore(snap.ID)
	if err != nil {
		t.Fatal(err)
	}
	if read(t, a) != "A0" || read(t, b) != "B0" {
		t.Fatalf("contents not restored: %q %q", read(t, a), read(t, b))
	}
	if runtime.GOOS != "windows" {
		if info, _ := os.Stat(a); info.Mode().Perm() != 0o640 {
			t.Fatalf("mode not restored: %v", info.Mode().Perm())
		}
	}
	if res.Before == "" {
		t.Fatal("restore must snapshot the current state first")
	}
}

func TestRestoreRemovesWhatTheOperationCreated(t *testing.T) {
	s, w := newStore(t)
	p := filepath.Join(w, "new.md")
	snap, err := s.Take("test", p)
	if err != nil {
		t.Fatal(err)
	}
	write(t, p, "created", 0o600)
	if _, err := s.Restore(snap.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a file that did not exist must be removed, got %v", err)
	}
}

func TestRestoreCanBeUndone(t *testing.T) {
	s, w := newStore(t)
	p := filepath.Join(w, "a.md")
	write(t, p, "old", 0o600)
	snap, _ := s.Take("test", p)
	write(t, p, "new", 0o600)
	res, err := s.Restore(snap.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Restore(res.Before); err != nil {
		t.Fatal(err)
	}
	if read(t, p) != "new" {
		t.Fatalf("undoing a restore must bring back the state before it, got %q", read(t, p))
	}
}

func TestTamperedBlobIsRefusedAndNothingChanges(t *testing.T) {
	s, w := newStore(t)
	a, b := filepath.Join(w, "a.md"), filepath.Join(w, "b.md")
	write(t, a, "A0", 0o600)
	write(t, b, "B0", 0o600)
	snap, _ := s.Take("test", a, b)
	write(t, a, "A1", 0o600)
	write(t, b, "B1", 0o600)
	// Tamper with the second blob: the whole restore must be refused up front.
	write(t, filepath.Join(s.Dir, snap.ID, snap.Entries[1].Blob), "evil", 0o600)
	if _, err := s.Restore(snap.ID); err == nil || !strings.Contains(err.Error(), "hash") {
		t.Fatalf("want a hash error, got %v", err)
	}
	if read(t, a) != "A1" || read(t, b) != "B1" {
		t.Fatal("a refused restore must leave every file as it was")
	}
	if snaps, _ := s.List(); len(snaps) != 1 {
		t.Fatalf("a refused restore must not create a snapshot, have %d", len(snaps))
	}
}

func TestMissingBlobIsRefused(t *testing.T) {
	s, w := newStore(t)
	p := filepath.Join(w, "a.md")
	write(t, p, "A0", 0o600)
	snap, _ := s.Take("test", p)
	os.Remove(filepath.Join(s.Dir, snap.ID, snap.Entries[0].Blob))
	if err := s.Verify(snap.ID); err == nil {
		t.Fatal("a missing saved copy must fail verification")
	}
}

func TestIncompleteSnapshotIsAProblemNotABackup(t *testing.T) {
	s, w := newStore(t)
	p := filepath.Join(w, "a.md")
	write(t, p, "A0", 0o600)
	good, _ := s.Take("test", p)
	if err := os.Mkdir(filepath.Join(s.Dir, "29990101-000000-dead"), 0o700); err != nil {
		t.Fatal(err)
	}
	snaps, bad := s.List()
	if len(snaps) != 1 || snaps[0].ID != good.ID {
		t.Fatalf("only the complete snapshot is usable: %+v", snaps)
	}
	if len(bad) != 1 {
		t.Fatalf("the interrupted directory must be reported, got %d", len(bad))
	}
	latest, err := s.Latest()
	if err != nil || latest.ID != good.ID {
		t.Fatalf("latest must skip the incomplete one: %v %v", latest.ID, err)
	}
}

func TestListIsNewestFirstAndLatestAgrees(t *testing.T) {
	s, w := newStore(t)
	p := filepath.Join(w, "a.md")
	write(t, p, "x", 0o600)
	first, _ := s.Take("one", p)
	second, _ := s.Take("two", p)
	snaps, _ := s.List()
	if len(snaps) != 2 || snaps[0].ID != second.ID || snaps[1].ID != first.ID {
		t.Fatalf("order wrong: %+v", snaps)
	}
	if l, _ := s.Latest(); l.ID != second.ID {
		t.Fatal("latest must be the newest")
	}
}

func TestLatestWithNoBackupsIsAnError(t *testing.T) {
	s, _ := newStore(t)
	if _, err := s.Latest(); err == nil {
		t.Fatal("no backups must be an error, not an empty success")
	}
}

func TestGetRejectsPathTraversal(t *testing.T) {
	s, w := newStore(t)
	p := filepath.Join(w, "a.md")
	write(t, p, "x", 0o600)
	snap, _ := s.Take("t", p)
	// A valid snapshot that sits outside the store, reachable only through "..".
	outside := filepath.Join(filepath.Dir(s.Dir), "outside")
	if err := os.Mkdir(outside, 0o700); err != nil {
		t.Fatal(err)
	}
	raw := read(t, filepath.Join(s.Dir, snap.ID, snapshotFile))
	raw = strings.Replace(raw, snap.ID, "outside", 1)
	write(t, filepath.Join(outside, snapshotFile), raw, 0o600)
	for _, id := range []string{"", "..", "../outside", "a/b", "/etc"} {
		if _, err := s.Get(id); err == nil {
			t.Errorf("id %q must be refused", id)
		}
	}
}

func TestTakeRefusesRelativePathsAndDirectories(t *testing.T) {
	s, w := newStore(t)
	if _, err := s.Take("t", "relative.md"); err == nil {
		t.Error("relative path must be refused")
	}
	if _, err := s.Take("t", w); err == nil {
		t.Error("a directory must be refused")
	}
}

func TestSymlinkIsFollowedAndKept(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on Windows")
	}
	s, w := newStore(t)
	real, link := filepath.Join(w, "real.md"), filepath.Join(w, "link.md")
	write(t, real, "R0", 0o600)
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	snap, err := s.Take("t", link, real) // both name one file
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Entries) != 1 {
		t.Fatalf("one real file is one entry, got %d", len(snap.Entries))
	}
	write(t, real, "R1", 0o600)
	if _, err := s.Restore(snap.ID); err != nil {
		t.Fatal(err)
	}
	if fi, _ := os.Lstat(link); fi.Mode()&os.ModeSymlink == 0 {
		t.Fatal("the link must survive a restore")
	}
	if read(t, real) != "R0" {
		t.Fatal("the real file must be restored")
	}
}

func TestPreviewChangesNothingAndNamesActions(t *testing.T) {
	s, w := newStore(t)
	a, b, c := filepath.Join(w, "a"), filepath.Join(w, "b"), filepath.Join(w, "c")
	write(t, a, "A", 0o600)
	write(t, b, "B", 0o600)
	snap, _ := s.Take("t", a, b, c)
	write(t, a, "A2", 0o600) // changed -> restore
	write(t, c, "C", 0o600)  // created -> remove; b untouched -> unchanged
	res, err := s.Preview(snap.ID)
	if err != nil {
		t.Fatal(err)
	}
	ops := map[string]string{}
	for _, x := range res.Actions {
		ops[filepath.Base(x.Path)] = x.Op
	}
	if ops["a"] != "restore" || ops["b"] != "unchanged" || ops["c"] != "remove" {
		t.Fatalf("ops: %v", ops)
	}
	if read(t, a) != "A2" || read(t, c) != "C" {
		t.Fatal("preview must not touch files")
	}
}

func TestApplyUndoesAFailedOperation(t *testing.T) {
	s, w := newStore(t)
	a, b := filepath.Join(w, "a"), filepath.Join(w, "b")
	write(t, a, "A0", 0o600)
	boom := errors.New("step 2 failed")
	err := s.Apply("install", []string{a, b}, func() error {
		write(t, a, "A1", 0o600)
		write(t, b, "B1", 0o600)
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("the original failure must survive: %v", err)
	}
	if read(t, a) != "A0" {
		t.Fatal("a must be back")
	}
	if _, e := os.Stat(b); !errors.Is(e, os.ErrNotExist) {
		t.Fatal("b was created by the failed run and must be removed")
	}
}

func TestApplyKeepsTheSnapshotOnSuccess(t *testing.T) {
	s, w := newStore(t)
	a := filepath.Join(w, "a")
	write(t, a, "A0", 0o600)
	if err := s.Apply("install", []string{a}, func() error { write(t, a, "A1", 0o600); return nil }); err != nil {
		t.Fatal(err)
	}
	if read(t, a) != "A1" {
		t.Fatal("success must keep the change")
	}
	if snaps, _ := s.List(); len(snaps) != 1 {
		t.Fatal("the snapshot must be kept so the change can be undone later")
	}
}

func TestWriteFileAtomicLeavesNoTempFile(t *testing.T) {
	_, w := newStore(t)
	p := filepath.Join(w, "f")
	write(t, p, "old", 0o600)
	if err := WriteFileAtomic(p, []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	ents, _ := os.ReadDir(w)
	if len(ents) != 1 || read(t, p) != "new" {
		t.Fatalf("want only f with new content, have %d entries", len(ents))
	}
}

func TestDefaultStateDirHonoursEnvironment(t *testing.T) {
	t.Setenv("KEEL_STATE_DIR", "/x/y")
	if d, _ := DefaultStateDir(); d != "/x/y" {
		t.Fatalf("got %q", d)
	}
	t.Setenv("KEEL_STATE_DIR", "")
	t.Setenv("XDG_STATE_HOME", "/xdg")
	if runtime.GOOS != "windows" {
		if d, _ := DefaultStateDir(); d != filepath.Join("/xdg", "keel-core") {
			t.Fatalf("got %q", d)
		}
	}
}

func TestSnapshotsTakenAtTheSameInstantStayInOrder(t *testing.T) {
	root := t.TempDir()
	s := Open(filepath.Join(root, "state"))
	s.Now = func() time.Time { return time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC) } // a clock that does not move
	p := filepath.Join(root, "a.md")
	write(t, p, "x", 0o600)
	var ids []string
	for i := 0; i < 30; i++ {
		snap, err := s.Take("t", p)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, snap.ID)
		if l, err := s.Latest(); err != nil || l.ID != snap.ID {
			t.Fatalf("take %d: latest is %s, the newest is %s", i, l.ID, snap.ID)
		}
	}
	snaps, _ := s.List()
	for i, sn := range snaps { // newest first
		if sn.ID != ids[len(ids)-1-i] {
			t.Fatalf("list position %d is %s, want %s", i, sn.ID, ids[len(ids)-1-i])
		}
	}
}

func TestWriteFileNewNeverReplacesWhatIsThere(t *testing.T) {
	_, w := newStore(t)
	p := filepath.Join(w, "live.md")
	if err := WriteFileNew(p, []byte("first"), 0o600); err != nil {
		t.Fatal(err)
	}
	if read(t, p) != "first" {
		t.Fatal("not written")
	}
	err := WriteFileNew(p, []byte("second"), 0o600)
	if !errors.Is(err, fs.ErrExist) || read(t, p) != "first" {
		t.Fatalf("an existing file must be kept and reported: %v %q", err, read(t, p))
	}
	ents, _ := os.ReadDir(w)
	if len(ents) != 1 {
		t.Fatalf("no temporary file may be left: %d entries", len(ents))
	}
	if runtime.GOOS != "windows" {
		if fi, _ := os.Stat(p); fi.Mode().Perm() != 0o600 {
			t.Fatalf("mode %v", fi.Mode().Perm())
		}
	}
	// A path that is a link to a file is also "there".
	if runtime.GOOS != "windows" {
		l := filepath.Join(w, "link.md")
		os.Symlink(p, l)
		if err := WriteFileNew(l, []byte("third"), 0o600); !errors.Is(err, fs.ErrExist) || read(t, p) != "first" {
			t.Fatalf("a link to a file is something: %v", err)
		}
	}
}
