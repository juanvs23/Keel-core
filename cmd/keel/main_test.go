package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/juanvs23/Keel-core/internal/backup"
)

var repo = filepath.Join("..", "..")

func exec(t *testing.T, args ...string) (code int, out, errOut string) {
	t.Helper()
	var o, e bytes.Buffer
	code = run(args, &o, &e)
	return code, o.String(), e.String()
}

func TestNoCommandIsAUsageError(t *testing.T) {
	if code, _, _ := exec(t); code != exitUsage {
		t.Fatalf("exit %d", code)
	}
	if code, _, _ := exec(t, "frobnicate"); code != exitUsage {
		t.Fatalf("exit %d", code)
	}
}

func TestDoctorOnTheRepositoryIsHealthy(t *testing.T) {
	code, out, _ := exec(t, "doctor", "--root", repo, "--state-dir", t.TempDir())
	if code != exitOK || !strings.Contains(out, "no findings") {
		t.Fatalf("exit %d: %s", code, out)
	}
}

func TestDoctorFailsOnAMissingSourceAndSaysItAsJSON(t *testing.T) {
	root := t.TempDir()
	if err := os.CopyFS(filepath.Join(root, "components"), os.DirFS(filepath.Join(repo, "components"))); err != nil {
		t.Fatal(err)
	}
	code, out, _ := exec(t, "doctor", "--root", root, "--json", "--state-dir", t.TempDir())
	if code != exitFailed {
		t.Fatalf("exit %d", code)
	}
	var rep struct {
		Findings []struct{ Check string } `json:"findings"`
	}
	if err := json.Unmarshal([]byte(out), &rep); err != nil || len(rep.Findings) == 0 || rep.Findings[0].Check != "source-exists" {
		t.Fatalf("%v: %s", err, out)
	}
}

func TestPlanPrintsAValidPlanAndRejectsBadInput(t *testing.T) {
	code, out, _ := exec(t, "plan", "--root", repo, "--component", "companion-voice", "--set", "companion-voice.humor=notable")
	if code != exitOK || !strings.Contains(out, `"humor": "notable"`) || !strings.Contains(out, "core-rules") {
		t.Fatalf("exit %d: %s", code, out)
	}
	for _, bad := range [][]string{
		{"--component", "nope"},
		{"--set", "companion-voice.humor=notable"}, // not in the plan
		{"--component", "companion-voice", "--set", "companion-voice.humor=mucho"},
		{"--component", "companion-voice", "--set", "no-equals"},
	} {
		if code, _, _ := exec(t, append([]string{"plan", "--root", repo}, bad...)...); code != exitUsage {
			t.Fatalf("%v: exit %d", bad, code)
		}
	}
}

func TestTUIWithoutATerminalSaysSo(t *testing.T) {
	code, _, errOut := exec(t, "tui", "--root", repo)
	if code != exitUsage || !strings.Contains(errOut, "needs a terminal") {
		t.Fatalf("exit %d: %s", code, errOut)
	}
}

func restoreFixture(t *testing.T) (state, file string, id string) {
	t.Helper()
	state = t.TempDir()
	file = filepath.Join(t.TempDir(), "AGENTS.md")
	if err := os.WriteFile(file, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	snap, err := backup.Open(state).Take("test", file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	return state, file, snap.ID
}

func TestRestoreListAndLatestAndDryRun(t *testing.T) {
	state, file, id := restoreFixture(t)
	code, out, _ := exec(t, "restore", "--list", "--state-dir", state)
	if code != exitOK || !strings.Contains(out, id) {
		t.Fatalf("list: exit %d: %s", code, out)
	}
	code, out, _ = exec(t, "restore", "latest", "--dry-run", "--state-dir", state)
	if code != exitOK || !strings.Contains(out, ": restore") {
		t.Fatalf("dry run: exit %d: %s", code, out)
	}
	if b, _ := os.ReadFile(file); string(b) != "new" {
		t.Fatal("dry run must change nothing")
	}
	code, out, _ = exec(t, "restore", "latest", "--state-dir", state)
	if code != exitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	if b, _ := os.ReadFile(file); string(b) != "old" {
		t.Fatalf("not restored: %q", b)
	}
}

func TestRestoreByIDAndJSON(t *testing.T) {
	state, file, id := restoreFixture(t)
	code, out, _ := exec(t, "restore", id, "--json", "--state-dir", state)
	var res backup.Result
	if code != exitOK || json.Unmarshal([]byte(out), &res) != nil || res.ID != id || res.Before == "" {
		t.Fatalf("exit %d: %s", code, out)
	}
	if b, _ := os.ReadFile(file); string(b) != "old" {
		t.Fatal("not restored")
	}
}

func TestRestoreFailuresAndUsage(t *testing.T) {
	state, file, id := restoreFixture(t)
	if code, _, _ := exec(t, "restore", "latest", "--state-dir", t.TempDir()); code != exitFailed {
		t.Errorf("no backups must fail, got %d", code)
	}
	if code, _, _ := exec(t, "restore", "no-such-id", "--state-dir", state); code != exitFailed {
		t.Errorf("unknown id must fail, got %d", code)
	}
	for _, bad := range [][]string{{"restore"}, {"restore", "a", "b"}, {"restore", "--list", "latest"}} {
		if code, _, _ := exec(t, append(bad, "--state-dir", state)...); code != exitUsage {
			t.Errorf("%v: want usage, got %d", bad, code)
		}
	}
	// A tampered backup is refused and the file keeps its current content.
	blob := filepath.Join(state, "backups", id, "000.blob")
	if err := os.WriteFile(blob, []byte("evil"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, _, e := exec(t, "restore", id, "--state-dir", state); code != exitFailed || !strings.Contains(e, "hash") {
		t.Errorf("tampered backup: exit %d: %s", code, e)
	}
	if b, _ := os.ReadFile(file); string(b) != "new" {
		t.Fatal("a refused restore must not touch the file")
	}
}

func TestDoctorWarnsAboutADamagedBackupWithoutFailing(t *testing.T) {
	state, _, id := restoreFixture(t)
	if err := os.WriteFile(filepath.Join(state, "backups", id, "000.blob"), []byte("evil"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, _ := exec(t, "doctor", "--root", repo, "--state-dir", state)
	if code != exitOK || !strings.Contains(out, "backup-verified") {
		t.Fatalf("exit %d: %s", code, out)
	}
}

func TestHarnessesListsAllFiveAndNeverFails(t *testing.T) {
	code, out, _ := exec(t, "harnesses", "--json")
	var infos []struct {
		ID       string
		Detected bool
	}
	if code != exitOK || json.Unmarshal([]byte(out), &infos) != nil || len(infos) != 5 {
		t.Fatalf("exit %d: %s", code, out)
	}
	if code, _, _ := exec(t, "harnesses", "extra"); code != exitUsage {
		t.Fatalf("want usage, got %d", code)
	}
}
