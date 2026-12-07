package install

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func historyOf(f fx) []string { return snapshotsOf(f.o.StateDir) }

func TestTheLiveFilesAreKeptBeforeAnythingIsWritten(t *testing.T) {
	f := setup(t)
	Run(f.o, f.store) // creates the live files: nothing existed to keep
	if n := len(historyOf(f)); n != 0 {
		t.Fatalf("nothing existed before the first install: %d snapshots", n)
	}
	appendTo(t, ledger(f), "\nAN ENTRY THE AGENT WROTE\n")
	rows, err := Run(f.o, f.store)
	if err != nil {
		t.Fatal(err)
	}
	snaps := historyOf(f)
	if len(snaps) != 1 || statuses(rows)["live/history"] != "kept" {
		t.Fatalf("%v %v", snaps, statuses(rows))
	}
	dir := filepath.Join(f.o.StateDir, historyDir, snaps[0])
	for _, rel := range []string{filepath.Join("live", "FEEDBACK-LEDGER.md"), filepath.Join("persona", "PERSONA.md"), HubFile} {
		if _, err := os.Stat(filepath.Join(dir, rel)); err != nil {
			t.Errorf("%s must be in the copy: %v", rel, err)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "live", "FEEDBACK-LEDGER.md")); !strings.Contains(string(b), "AN ENTRY THE AGENT WROTE") {
		t.Fatal("the copy must hold what the operator's file held at that moment")
	}
	if fi, _ := os.Stat(dir); fi.Mode().Perm() != 0o700 {
		t.Errorf("the copy is private: %v", fi.Mode().Perm())
	}
}

func TestNoNewCopyWhenNothingChanged(t *testing.T) {
	f := setup(t)
	Run(f.o, f.store)
	Run(f.o, f.store) // takes the first copy
	for i := 0; i < 3; i++ {
		Run(f.o, f.store)
		Sync(withoutTheRepository(f.o), f.store)
	}
	if n := len(historyOf(f)); n != 1 {
		t.Fatalf("unchanged files must not pile up copies: %d", n)
	}
}

func TestAHandEditedHubIsKeptBeforeItIsReplaced(t *testing.T) {
	f := setup(t)
	Run(f.o, f.store)
	os.WriteFile(f.o.HubPath(), []byte("# my own hub, with a line of mine\n"), 0o644)
	Run(f.o, f.store) // regenerates the hub
	if strings.Contains(read(t, f.o.HubPath()), "my own hub") {
		t.Fatal("the hub is generated: it is replaced")
	}
	snaps := historyOf(f)
	if len(snaps) == 0 {
		t.Fatal("what the operator wrote into the hub must have been kept before it was replaced")
	}
	var found bool
	for _, s := range snaps {
		if b, _ := os.ReadFile(filepath.Join(f.o.StateDir, historyDir, s, HubFile)); strings.Contains(string(b), "my own hub") {
			found = true
		}
	}
	if !found {
		t.Fatal("no copy holds the hand-edited hub")
	}
}

func TestADryRunKeepsNothing(t *testing.T) {
	f := setup(t)
	Run(f.o, f.store)
	appendTo(t, ledger(f), "\nX\n")
	d := f.o
	d.DryRun = true
	Run(d, f.store)
	Sync(withoutTheRepository(d), f.store)
	Uninstall(d, f.store)
	if len(historyOf(f)) != 0 {
		t.Fatal("a dry run writes nothing, not even a copy")
	}
}

func TestSyncAndUninstallKeepToo(t *testing.T) {
	f := setup(t)
	Run(f.o, f.store)
	appendTo(t, ledger(f), "\nONE\n")
	Sync(withoutTheRepository(f.o), f.store)
	appendTo(t, ledger(f), "\nTWO\n")
	Uninstall(f.o, f.store)
	if n := len(historyOf(f)); n != 2 {
		t.Fatalf("sync and uninstall each keep what the operator had: %d", n)
	}
}

func TestAFailureToKeepStopsTheOperationBeforeItWritesAnything(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes through a read-only directory")
	}
	f := setup(t)
	Run(f.o, f.store)
	appendTo(t, ledger(f), "\nX\n")
	os.MkdirAll(filepath.Join(f.o.StateDir, historyDir), 0o700)
	os.Chmod(filepath.Join(f.o.StateDir, historyDir), 0o500) // cannot make a new copy
	defer os.Chmod(filepath.Join(f.o.StateDir, historyDir), 0o700)
	before := f.snapshot("claude-code", "codex", "opencode", "antigravity")
	_, err := Run(f.o, f.store)
	if err == nil || !strings.Contains(err.Error(), "nothing was changed") {
		t.Fatalf("a copy that cannot be made must stop the operation: %v", err)
	}
	if f.snapshot("claude-code", "codex", "opencode", "antigravity") != before {
		t.Fatal("nothing may be written when the safety copy could not be made")
	}
}

func TestOnlyTheNewestCopiesAreKept(t *testing.T) {
	f := setup(t)
	Run(f.o, f.store)
	for i := 0; i < keepSnapshots+8; i++ {
		appendTo(t, ledger(f), "\nline\n")
		if _, err := KeepLive(f.o); err != nil {
			t.Fatal(err)
		}
	}
	if n := len(historyOf(f)); n != keepSnapshots {
		t.Fatalf("%d copies kept, want %d", n, keepSnapshots)
	}
	last := historyOf(f)[keepSnapshots-1]
	if b, _ := os.ReadFile(filepath.Join(f.o.StateDir, historyDir, last, "live", "FEEDBACK-LEDGER.md")); string(b) != read(t, ledger(f)) {
		t.Fatal("the newest copy must be the current state: the oldest are the ones that go")
	}
}

func TestCopiesStayInOrderEvenIfTheClockStandsStill(t *testing.T) {
	f := setup(t)
	Run(f.o, f.store)
	for i := 0; i < 5; i++ {
		appendTo(t, ledger(f), "\nx\n")
		KeepLive(f.o)
	}
	snaps := historyOf(f)
	for i := 1; i < len(snaps); i++ {
		a, _ := time.Parse("20060102-150405.000000000", snaps[i-1])
		b, _ := time.Parse("20060102-150405.000000000", snaps[i])
		if !b.After(a) {
			t.Fatalf("%s then %s", snaps[i-1], snaps[i])
		}
	}
}

func TestACopyNeverFlowsBack(t *testing.T) {
	f := setup(t)
	Run(f.o, f.store)
	appendTo(t, ledger(f), "\nOLD\n")
	Run(f.o, f.store)
	os.WriteFile(ledger(f), []byte("newer work\n"), 0o644)
	Run(f.o, f.store)
	Sync(withoutTheRepository(f.o), f.store)
	if read(t, ledger(f)) != "newer work\n" {
		t.Fatal("no operation may put an older copy over newer work")
	}
}
