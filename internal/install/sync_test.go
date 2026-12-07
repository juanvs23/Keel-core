package install

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/juanvs23/Keel-core/internal/harness"
)

// withPi adds a second harness that holds a copy.
func withPi(t *testing.T, f *fx) string {
	t.Helper()
	pi := filepath.Join(f.o.Home, ".pi", "agent", "AGENTS.md")
	f.o.Harnesses = append(f.o.Harnesses, harness.Info{ID: "pi", Rules: pi, Strategy: "block"})
	return pi
}

// withoutTheRepository is what an installed system has: no clone to read.
func withoutTheRepository(o Options) Options {
	o.Root, o.Components = "", nil
	return o
}

func ledger(f fx) string { return filepath.Join(f.o.LiveDir, "live", "FEEDBACK-LEDGER.md") }

func appendTo(t *testing.T, p, text string) {
	t.Helper()
	b, _ := os.ReadFile(p)
	os.WriteFile(p, append(b, []byte(text)...), 0o644)
}

func TestSyncBringsALaterLedgerLineToTheHarnessesThatHoldACopy(t *testing.T) {
	f := setup(t)
	pi := withPi(t, &f)
	if _, err := Run(f.o, f.store); err != nil {
		t.Fatal(err)
	}
	appendTo(t, ledger(f), "\nLEDGER_LINE_WRITTEN_LATER\n")
	if strings.Contains(read(t, f.file("codex")), "LEDGER_LINE_WRITTEN_LATER") {
		t.Fatal("the copy is stale until it is refreshed: that is the point")
	}
	others := f.snapshot("claude-code", "opencode", "antigravity")

	rows, err := Sync(withoutTheRepository(f.o), f.store)
	if err != nil {
		t.Fatal(err)
	}
	s := statuses(rows)
	if s["codex/keel-core"] != "updated" || s["pi/keel-core"] != "updated" {
		t.Fatalf("both copies are refreshed: %v", s)
	}
	for _, id := range []string{"claude-code", "opencode", "antigravity"} {
		if s[id+"/keel-core"] != "live" {
			t.Errorf("%s reads the live files itself: %v", id, s)
		}
	}
	for _, p := range []string{f.file("codex"), pi} {
		if !strings.Contains(read(t, p), "LEDGER_LINE_WRITTEN_LATER") {
			t.Errorf("%s did not get the line", p)
		}
	}
	if f.snapshot("claude-code", "opencode", "antigravity") != others {
		t.Fatal("sync must not touch a harness that reads the live files")
	}
	rows, _ = Sync(withoutTheRepository(f.o), f.store)
	if statuses(rows)["codex/keel-core"] != "present" {
		t.Fatalf("a second sync changes nothing: %v", statuses(rows))
	}
}

func TestACopyMadeBySyncIsCurrentForInstallAndTheOtherWayRound(t *testing.T) {
	f := setup(t)
	Run(f.o, f.store)
	appendTo(t, ledger(f), "\nNEW LINE\n")
	Sync(withoutTheRepository(f.o), f.store)
	rows, err := Run(f.o, f.store)
	if err != nil {
		t.Fatal(err)
	}
	if statuses(rows)["codex/keel-core"] != "present" {
		t.Fatalf("install must see what sync wrote as current, or the two build the copy differently: %v", statuses(rows))
	}
	appendTo(t, ledger(f), "\nANOTHER\n")
	Run(f.o, f.store) // install refreshes it too
	rows, _ = Sync(withoutTheRepository(f.o), f.store)
	if statuses(rows)["codex/keel-core"] != "present" {
		t.Fatalf("sync must see what install wrote as current: %v", statuses(rows))
	}
}

func TestSyncKeepsWhatTheOperatorWroteAroundTheBlock(t *testing.T) {
	f := setup(t)
	os.WriteFile(f.file("codex"), []byte("codex mine\n"), 0o600)
	Run(f.o, f.store)
	appendTo(t, ledger(f), "\nX\n")
	Sync(withoutTheRepository(f.o), f.store)
	if got := read(t, f.file("codex")); !strings.HasPrefix(got, "codex mine\n") {
		t.Fatalf("the operator's text must stay first:\n%s", got)
	}
}

func TestSyncAddsNoConnection(t *testing.T) {
	f := setup(t)
	pi := withPi(t, &f)
	Run(f.o, f.store)
	os.Remove(pi) // pi holds no copy now
	rows, err := Sync(withoutTheRepository(f.o), f.store)
	if err != nil {
		t.Fatal(err)
	}
	if statuses(rows)["pi/keel-core"] != "skipped" {
		t.Fatalf("%v", statuses(rows))
	}
	if _, err := os.Stat(pi); err == nil {
		t.Fatal("sync must not connect a harness: keel install does")
	}
}

func TestSyncNeedsAnInstalledHubAndItsLiveFiles(t *testing.T) {
	f := setup(t)
	if _, err := Sync(withoutTheRepository(f.o), f.store); err == nil || !strings.Contains(err.Error(), "keel install") {
		t.Fatalf("with no hub: %v", err)
	}
	Run(f.o, f.store)
	os.Remove(ledger(f))
	if _, err := Sync(withoutTheRepository(f.o), f.store); err == nil || !strings.Contains(err.Error(), "FEEDBACK-LEDGER.md") {
		t.Fatalf("a live file the hub connects is gone: %v", err)
	}
}

func TestSyncDryRunChangesNothing(t *testing.T) {
	f := setup(t)
	Run(f.o, f.store)
	appendTo(t, ledger(f), "\nLATER\n")
	before := read(t, f.file("codex"))
	o := withoutTheRepository(f.o)
	o.DryRun = true
	rows, err := Sync(o, f.store)
	if err != nil {
		t.Fatal(err)
	}
	if statuses(rows)["codex/keel-core"] != "would-update" || read(t, f.file("codex")) != before {
		t.Fatalf("%v", statuses(rows))
	}
	snaps, _ := f.store.List()
	if len(snaps) != 1 {
		t.Fatalf("a dry run takes no backup: %d snapshots (the install's only)", len(snaps))
	}
}

func TestSyncFailureUndoesEveryCopy(t *testing.T) {
	f := setup(t)
	pi := withPi(t, &f)
	Run(f.o, f.store)
	appendTo(t, ledger(f), "\nLATER\n")
	codexBefore := read(t, f.file("codex"))
	// pi comes after codex in the list and fails: its begin marker lost its end.
	broken := strings.Replace(read(t, pi), "<!-- governance-kit:keel-core:end -->", "", 1)
	os.WriteFile(pi, []byte(broken), 0o600)
	rows, err := Sync(withoutTheRepository(f.o), f.store)
	if err == nil {
		t.Fatal("want a failure")
	}
	if read(t, f.file("codex")) != codexBefore {
		t.Fatal("a copy refreshed before the failure must be undone")
	}
	if read(t, pi) != broken {
		t.Fatal("the damaged file must be as it was")
	}
	for _, r := range rows {
		if r.Status == "updated" {
			t.Fatalf("nothing was updated, the report must not say so: %+v", rows)
		}
	}
}

func TestAWriteThatFailsAfterAnotherSucceededUndoesBothAndTheReportSaysSo(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes through a read-only directory")
	}
	f := setup(t)
	pi := withPi(t, &f)
	Run(f.o, f.store)
	appendTo(t, ledger(f), "\nLATER\n")
	codexBefore, piBefore := read(t, f.file("codex")), read(t, pi)
	os.Chmod(filepath.Dir(pi), 0o555) // pi can be read and inspected, not written
	defer os.Chmod(filepath.Dir(pi), 0o755)
	rows, err := Sync(withoutTheRepository(f.o), f.store)
	if err == nil || !strings.Contains(err.Error(), "undone") {
		t.Fatalf("want a failure that was undone: %v", err)
	}
	if read(t, f.file("codex")) != codexBefore || read(t, pi) != piBefore {
		t.Fatal("codex was written before pi failed, and must be back as it was")
	}
	for _, r := range rows {
		if r.Status == "updated" {
			t.Fatalf("the report says updated about a copy that was undone: %+v", rows)
		}
	}
}

func TestASyncIsOneBackupOperationThatRestoreUndoes(t *testing.T) {
	f := setup(t)
	pi := withPi(t, &f)
	Run(f.o, f.store)
	before := read(t, f.file("codex")) + read(t, pi)
	appendTo(t, ledger(f), "\nMORE\n")
	if _, err := Sync(withoutTheRepository(f.o), f.store); err != nil {
		t.Fatal(err)
	}
	snap, _ := f.store.Latest()
	if snap.Reason != "sync" || len(snap.Entries) != 2 {
		t.Fatalf("one operation covering both copies: %q, %d entries", snap.Reason, len(snap.Entries))
	}
	if _, err := f.store.Restore(snap.ID); err != nil {
		t.Fatal(err)
	}
	if read(t, f.file("codex"))+read(t, pi) != before {
		t.Fatal("restore must bring the previous copies back")
	}
}

func TestSyncRefusesAProtectedFile(t *testing.T) {
	f := setup(t)
	Run(f.o, f.store)
	f.o.Harnesses[1].Rules = f.o.Harnesses[1].NeverTouch
	if _, err := Sync(withoutTheRepository(f.o), f.store); err == nil || !strings.Contains(err.Error(), "protected") {
		t.Fatalf("%v", err)
	}
}

func TestAHubWithoutComplementsIsItsOwnCopy(t *testing.T) {
	f := setup(t)
	f.o.Components = f.o.Components[2:] // the core only
	Run(f.o, f.store)
	rows, err := Sync(withoutTheRepository(f.o), f.store)
	if err != nil || statuses(rows)["codex/keel-core"] != "present" {
		t.Fatalf("%v %v", statuses(rows), err)
	}
}
