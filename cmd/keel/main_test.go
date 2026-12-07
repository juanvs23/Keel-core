package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/juanvs23/Keel-core/internal/backup"
	"github.com/juanvs23/Keel-core/internal/doctor"
	"github.com/juanvs23/Keel-core/internal/harness"
)

var repo = filepath.Join("..", "..")

func exec(t *testing.T, args ...string) (code int, out, errOut string) {
	t.Helper()
	// An empty machine: no test through run() may read the real one.
	saved := systemEnv
	systemEnv = func() (harness.Env, error) {
		return harness.Env{Home: t.TempDir(), Getenv: func(string) string { return "" },
			LookPath: func(string) (string, error) { return "", os.ErrNotExist }, IsDir: func(string) bool { return false }}, nil
	}
	defer func() { systemEnv = saved }()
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

func installEnv(t *testing.T) (home, state string, sys func() (harness.Env, error)) {
	t.Helper()
	home, state = t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, ".claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	sys = func() (harness.Env, error) {
		return harness.Env{
			Home: home, Getenv: func(string) string { return "" },
			LookPath: func(string) (string, error) { return "", os.ErrNotExist },
			IsDir:    func(p string) bool { i, err := os.Stat(p); return err == nil && i.IsDir() },
		}, nil
	}
	return
}

func TestInstallEndToEndThenRestore(t *testing.T) {
	home, state, sys := installEnv(t)
	var o, e bytes.Buffer
	args := []string{"--root", repo, "--state-dir", state}
	if code := runInstall(args, &o, &e, sys); code != exitOK {
		t.Fatalf("exit %d: %s %s", code, o.String(), e.String())
	}
	claude := filepath.Join(home, ".claude", "CLAUDE.md")
	b, _ := os.ReadFile(claude)
	if !strings.Contains(string(b), "@~/.config/keel-core/keel-core.md") {
		t.Fatalf("no core import: %s", b)
	}
	if !strings.Contains(o.String(), "claude-code") || strings.Contains(o.String(), "codex ") {
		t.Fatalf("only the detected harness: %s", o.String())
	}
	if code, _, _ := exec(t, "restore", "latest", "--state-dir", state); code != exitOK {
		t.Fatalf("restore exit %d", code)
	}
	if _, err := os.Stat(claude); err == nil {
		t.Fatal("restore must remove the file the install created")
	}
}

func TestInstallDryRunAndFailures(t *testing.T) {
	home, state, sys := installEnv(t)
	var o, e bytes.Buffer
	if code := runInstall([]string{"--root", repo, "--state-dir", state, "--dry-run", "--json"}, &o, &e, sys); code != exitOK || !strings.Contains(o.String(), "would-add") {
		t.Fatalf("exit %d: %s %s", code, o.String(), e.String())
	}
	if _, err := os.Stat(filepath.Join(home, ".claude", "CLAUDE.md")); err == nil {
		t.Fatal("dry run wrote")
	}
	o.Reset()
	e.Reset()
	if code := runInstall([]string{"--root", repo, "--state-dir", state, "--only", "codex"}, &o, &e, sys); code != exitFailed || !strings.Contains(e.String(), "no supported harness") {
		t.Fatalf("a requested harness that is absent must fail: %d %s", code, e.String())
	}
	if code := runInstall([]string{"--root", repo, "--only", "nope"}, &o, &e, sys); code != exitUsage {
		t.Fatalf("unknown harness: %d", code)
	}
	if code := runInstall([]string{"--root", repo, "--component", "nope"}, &o, &e, sys); code != exitUsage {
		t.Fatalf("unknown component: %d", code)
	}
}

func TestUninstallEndToEnd(t *testing.T) {
	home, state, sys := installEnv(t)
	claude := filepath.Join(home, ".claude", "CLAUDE.md")
	if err := os.WriteFile(claude, []byte("mine\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var o, e bytes.Buffer
	args := []string{"--root", repo, "--state-dir", state}
	if runInstall(args, &o, &e, sys) != exitOK {
		t.Fatal(e.String())
	}
	o.Reset()
	if code := runUninstall(append(args, "--dry-run"), &o, &e, sys); code != exitOK || !strings.Contains(o.String(), "would-remove") {
		t.Fatalf("dry run: %d %s", code, o.String())
	}
	if b, _ := os.ReadFile(claude); string(b) == "mine\n" {
		t.Fatal("dry run removed something")
	}
	o.Reset()
	if code := runUninstall(args, &o, &e, sys); code != exitOK || !strings.Contains(o.String(), "removed") {
		t.Fatalf("%d %s %s", code, o.String(), e.String())
	}
	if b, _ := os.ReadFile(claude); string(b) != "mine\n" {
		t.Fatalf("the operator's file must be as it was: %q", b)
	}
	o.Reset()
	if runUninstall(args, &o, &e, sys) != exitOK || strings.Contains(o.String(), "removed") || !strings.Contains(o.String(), "kept") {
		t.Fatalf("a second uninstall has nothing recorded: %s", o.String())
	}
}

func TestDoctorDiagnosesAnInstallation(t *testing.T) {
	home, state, sys := installEnv(t)
	var o, e bytes.Buffer
	if runInstall([]string{"--root", repo, "--state-dir", state, "--live-dir", filepath.Join(home, "live")}, &o, &e, sys) != exitOK {
		t.Fatal(e.String())
	}
	doc := func() (int, string) {
		o.Reset()
		code := runDoctor([]string{"--root", repo, "--state-dir", state, "--live-dir", filepath.Join(home, "live")}, &o, &e, sys)
		return code, o.String()
	}
	if code, out := doc(); code != exitOK || !strings.Contains(out, "no findings") {
		t.Fatalf("a fresh install is healthy: %d %s", code, out)
	}
	if err := os.WriteFile(filepath.Join(home, "live", "keel-core.md"), []byte("hand edited"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, out := doc(); code != exitOK || !strings.Contains(out, "hub-stale") || !strings.Contains(out, "remedy (command): keel install") {
		t.Fatalf("%d %s", code, out)
	}
	os.Remove(filepath.Join(home, "live", "keel-core.md"))
	if code, out := doc(); code != exitFailed || !strings.Contains(out, "hub-missing") {
		t.Fatalf("a broken import blocks: %d %s", code, out)
	}
}

func TestDoctorFixRepairsWithABackupAndDoesNothingWhenHealthy(t *testing.T) {
	home, state, sys := installEnv(t)
	live := filepath.Join(home, "live")
	var o, e bytes.Buffer
	if runInstall([]string{"--root", repo, "--state-dir", state, "--live-dir", live}, &o, &e, sys) != exitOK {
		t.Fatal(e.String())
	}
	count := func() int { s, _ := backup.Open(state).List(); return len(s) }
	base := []string{"--root", repo, "--state-dir", state, "--live-dir", live, "--fix", "--yes"}

	n := count()
	o.Reset()
	if code := runDoctor(base, &o, &e, sys); code != exitOK || strings.Contains(o.String(), "ran:") || count() != n {
		t.Fatalf("a healthy installation must not be touched: %d %s (backups %d -> %d)", code, o.String(), n, count())
	}

	core := filepath.Join(home, "live", "keel-core.md")
	os.Remove(core) // a blocking finding: the import points at nothing
	o.Reset()
	if code := runDoctor(base, &o, &e, sys); code != exitOK || !strings.Contains(o.String(), "ran: keel install") || !strings.Contains(o.String(), "no findings") {
		t.Fatalf("%d %s %s", code, o.String(), e.String())
	}
	if _, err := os.Stat(core); err != nil {
		t.Fatalf("the copy must be back: %v", err)
	}
	if count() != n+1 {
		t.Fatalf("the repair must take one backup: %d -> %d", n, count())
	}
	// JSON says what was applied.
	os.WriteFile(core, []byte("hand edited"), 0o644)
	o.Reset()
	runDoctor(append(base, "--json"), &o, &e, sys)
	var rep struct {
		Applied  []string
		Findings []any
	}
	if json.Unmarshal(o.Bytes(), &rep) != nil || len(rep.Applied) != 1 || len(rep.Findings) != 0 {
		t.Fatalf("%s", o.String())
	}
}

func TestDoctorFixLeavesWhatItCannotRepair(t *testing.T) {
	home, state, sys := installEnv(t)
	live := filepath.Join(home, "live")
	var o, e bytes.Buffer
	runInstall([]string{"--root", repo, "--state-dir", state, "--live-dir", live}, &o, &e, sys)
	claude := filepath.Join(home, ".claude", "CLAUDE.md")
	b, _ := os.ReadFile(claude)
	// A direct import of the repository: the remedy is manual, so --fix must not touch it.
	absRepo, _ := filepath.Abs(repo)
	direct := append(b, []byte("@"+filepath.Join(absRepo, "CORE_RULES.md")+"\n")...)
	os.WriteFile(claude, direct, 0o600)
	o.Reset()
	code := runDoctor([]string{"--root", repo, "--state-dir", state, "--live-dir", live, "--fix", "--yes"}, &o, &e, sys)
	if code != exitOK || strings.Contains(o.String(), "ran:") || !strings.Contains(o.String(), "duplicate-entry") {
		t.Fatalf("%d %s", code, o.String())
	}
	if got, _ := os.ReadFile(claude); string(got) != string(direct) {
		t.Fatal("a finding with a manual remedy must not be changed")
	}
}

func TestOnlyKnownCommandsAreRepairable(t *testing.T) {
	mk := func(kind, text string) doctor.Finding {
		return doctor.Finding{Remedy: doctor.Remedy{Kind: kind, Text: text}}
	}
	for _, c := range []struct {
		kind, text string
		want       bool
	}{
		{"command", "keel install", true},
		{"command", "rm -rf ~", false}, // a remedy text never makes doctor run something it was not built to
		{"command", "keel uninstall", false},
		{"manual", "keel install", false},
	} {
		if got := repairable(mk(c.kind, c.text)); got != c.want {
			t.Errorf("%s %q: %v", c.kind, c.text, got)
		}
	}
}

func TestDoctorFixAsksFirstAndWithoutATerminalRefusesWithoutYes(t *testing.T) {
	home, state, sys := installEnv(t)
	live := filepath.Join(home, "live")
	var o, e bytes.Buffer
	runInstall([]string{"--root", repo, "--state-dir", state, "--live-dir", live}, &o, &e, sys)
	core := filepath.Join(home, "live", "keel-core.md")
	os.Remove(core)
	o.Reset()
	code := runDoctor([]string{"--root", repo, "--state-dir", state, "--live-dir", live, "--fix"}, &o, &e, sys)
	if code != exitNotSaved || !strings.Contains(e.String(), "repair plan: keel install") || !strings.Contains(e.String(), "--yes") {
		t.Fatalf("%d %s %s", code, o.String(), e.String())
	}
	if _, err := os.Stat(core); err == nil {
		t.Fatal("nothing may change without confirmation")
	}
}

func TestSyncRefreshesTheCopiesWithoutTheRepository(t *testing.T) {
	home, state, _ := installEnv(t)
	if err := os.MkdirAll(filepath.Join(home, ".codex"), 0o755); err != nil {
		t.Fatal(err)
	}
	sys := func() (harness.Env, error) {
		return harness.Env{Home: home, Getenv: func(string) string { return "" },
			LookPath: func(string) (string, error) { return "", os.ErrNotExist },
			IsDir:    func(p string) bool { i, err := os.Stat(p); return err == nil && i.IsDir() }}, nil
	}
	var o, e bytes.Buffer
	if runInstall([]string{"--root", repo, "--state-dir", state}, &o, &e, sys) != exitOK {
		t.Fatal(e.String())
	}
	ledger := filepath.Join(home, ".config", "keel-core", "live", "FEEDBACK-LEDGER.md")
	b, _ := os.ReadFile(ledger)
	os.WriteFile(ledger, append(b, []byte("\nWRITTEN_AFTER_THE_INSTALL\n")...), 0o644)
	codex := filepath.Join(home, ".codex", "AGENTS.md")
	if c, _ := os.ReadFile(codex); strings.Contains(string(c), "WRITTEN_AFTER_THE_INSTALL") {
		t.Fatal("the copy is stale before the sync")
	}
	// No --root: the installed system must not need the repository.
	o.Reset()
	if code := runSync([]string{"--state-dir", state, "--dry-run"}, &o, &e, sys); code != exitOK || !strings.Contains(o.String(), "would-update") {
		t.Fatalf("dry run: %d %s %s", code, o.String(), e.String())
	}
	if c, _ := os.ReadFile(codex); strings.Contains(string(c), "WRITTEN_AFTER_THE_INSTALL") {
		t.Fatal("a dry run wrote")
	}
	o.Reset()
	if code := runSync([]string{"--state-dir", state}, &o, &e, sys); code != exitOK || !strings.Contains(o.String(), "updated") {
		t.Fatalf("%d %s %s", code, o.String(), e.String())
	}
	if c, _ := os.ReadFile(codex); !strings.Contains(string(c), "WRITTEN_AFTER_THE_INSTALL") {
		t.Fatal("sync did not bring the line to Codex")
	}
	o.Reset()
	if code := runSync([]string{"--state-dir", state, "--only", "nope"}, &o, &e, sys); code != exitUsage {
		t.Fatalf("unknown harness: %d", code)
	}
	e.Reset()
	if code := runSync([]string{"--state-dir", state, "--live-dir", t.TempDir()}, &o, &e, sys); code != exitFailed || !strings.Contains(e.String(), "keel install") {
		t.Fatalf("with no hub, sync fails and says what to do: %d %s", code, e.String())
	}
}

func TestDoctorFindsADirectImportOfTheRepositoryWhateverTheRootIsWrittenAs(t *testing.T) {
	// The default root is "." and a relative path never equals the absolute one an
	// import line names; found on a real machine, where tests with absolute roots had passed.
	home, state, sys := installEnv(t)
	abs, err := filepath.Abs(repo)
	if err != nil {
		t.Fatal(err)
	}
	claude := filepath.Join(home, ".claude", "CLAUDE.md")
	if err := os.WriteFile(claude, []byte("@"+filepath.Join(abs, "CORE_RULES.md")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var o, e bytes.Buffer
	for _, root := range []string{repo, abs, repo + string(filepath.Separator)} {
		o.Reset()
		runDoctor([]string{"--root", root, "--state-dir", state}, &o, &e, sys)
		if !strings.Contains(o.String(), "duplicate-entry") {
			t.Errorf("--root %q: the direct import was not reported:\n%s", root, o.String())
		}
	}
}

func TestInstallRefusesAnEmptyTemplateOverTheOperatorsLiveFileUnlessTold(t *testing.T) {
	home, state, sys := installEnv(t)
	elsewhere := filepath.Join(t.TempDir(), "PERSONA.md")
	if err := os.WriteFile(elsewhere, []byte("my real persona\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(state, "copies"), 0o755); err != nil {
		t.Fatal(err)
	}
	pointer := "> Live file: " + elsewhere + ", loaded below. Write every change to it.\n"
	if err := os.WriteFile(filepath.Join(state, "copies", "persona-pointer.md"), []byte(pointer), 0o644); err != nil {
		t.Fatal(err)
	}
	var o, e bytes.Buffer
	args := []string{"--root", repo, "--state-dir", state}
	for _, extra := range [][]string{{"--dry-run"}, {}} {
		e.Reset()
		if code := runInstall(append(append([]string{}, args...), extra...), &o, &e, sys); code != exitFailed || !strings.Contains(e.String(), elsewhere) || !strings.Contains(e.String(), "--new-live") {
			t.Fatalf("%v: %d %s", extra, code, e.String())
		}
	}
	if _, err := os.Stat(filepath.Join(home, ".config", "keel-core")); err == nil {
		t.Fatal("a refused install must create nothing")
	}
	e.Reset()
	if code := runInstall(append(args, "--new-live"), &o, &e, sys); code != exitOK {
		t.Fatalf("--new-live is the explicit way out: %d %s", code, e.String())
	}
	if b, _ := os.ReadFile(elsewhere); string(b) != "my real persona\n" {
		t.Fatal("the operator's file must never be touched, not even then")
	}
}

// The promise: no command ever rewrites a live file that exists. Every command
// that writes anything is run, in the order an operator would, over a persona and
// a ledger with content and an old modification time, and neither the bytes nor
// the time may change: a rewrite with the same bytes would still be a rewrite.
func TestNoCommandEverRewritesAnExistingLiveFile(t *testing.T) {
	home, state, _ := installEnv(t)
	if err := os.MkdirAll(filepath.Join(home, ".codex"), 0o755); err != nil {
		t.Fatal(err)
	}
	sys := func() (harness.Env, error) {
		return harness.Env{Home: home, Getenv: func(string) string { return "" },
			LookPath: func(string) (string, error) { return "", os.ErrNotExist },
			IsDir:    func(p string) bool { i, err := os.Stat(p); return err == nil && i.IsDir() }}, nil
	}
	live := filepath.Join(home, ".config", "keel-core")
	files := map[string]string{
		filepath.Join(live, "persona", "PERSONA.md"):      "MY PERSONA\nwith evolution entries\n",
		filepath.Join(live, "live", "FEEDBACK-LEDGER.md"): "MY LEDGER\nwith twelve entries\n",
	}
	old := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	for p, body := range files {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, old, old); err != nil {
			t.Fatal(err)
		}
	}
	intact := func(after string) {
		t.Helper()
		for p, body := range files {
			b, err := os.ReadFile(p)
			fi, serr := os.Stat(p)
			if err != nil || serr != nil || string(b) != body || !fi.ModTime().Equal(old) {
				t.Fatalf("after %s: %s changed (bytes or time): %v %v", after, p, err, serr)
			}
		}
	}
	var o, e bytes.Buffer
	base := []string{"--root", repo, "--state-dir", state}
	step := func(name string, code int) {
		t.Helper()
		if code != exitOK {
			t.Fatalf("%s: exit %d: %s %s", name, code, o.String(), e.String())
		}
		intact(name)
		o.Reset()
		e.Reset()
	}
	step("install --dry-run", runInstall(append(append([]string{}, base...), "--dry-run"), &o, &e, sys))
	step("install", runInstall(base, &o, &e, sys))
	step("install again", runInstall(base, &o, &e, sys))
	step("install --new-live", runInstall(append(append([]string{}, base...), "--new-live"), &o, &e, sys))
	step("sync --dry-run", runSync([]string{"--state-dir", state, "--dry-run"}, &o, &e, sys))
	step("sync", runSync([]string{"--state-dir", state}, &o, &e, sys))
	os.Remove(filepath.Join(live, "keel-core.md")) // something for doctor --fix to repair
	step("doctor --fix --yes", runDoctor(append(append([]string{}, base...), "--fix", "--yes"), &o, &e, sys))
	step("uninstall --dry-run", runUninstall(append(append([]string{}, base...), "--dry-run"), &o, &e, sys))
	step("uninstall", runUninstall(base, &o, &e, sys))
	step("install after uninstall", runInstall(base, &o, &e, sys))
	for _, id := range []string{"latest"} {
		step("restore "+id, run([]string{"restore", id, "--state-dir", state}, &o, &e))
	}
}
