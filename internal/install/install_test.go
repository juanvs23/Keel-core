package install

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/juanvs23/Keel-core/internal/backup"
	"github.com/juanvs23/Keel-core/internal/harness"
	"github.com/juanvs23/Keel-core/internal/manifest"
)

type fx struct {
	o     Options
	store backup.Store
	root  string
}

func comp(id, kind, src string) manifest.Component {
	return manifest.Component{ID: id, Kind: kind, Sources: []string{src}, Harnesses: manifest.Harnesses}
}

func setup(t *testing.T) fx {
	t.Helper()
	tmp := t.TempDir()
	root := filepath.Join(tmp, "repo")
	for f, body := range map[string]string{"CORE_RULES.md": "# Core\nrule one\n", "persona/T.md": "# Persona template\n", "live/L.md": "# Ledger template\n"} {
		p := filepath.Join(root, f)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(body), 0o644)
	}
	home := filepath.Join(tmp, "home")
	claude, codex := filepath.Join(home, ".claude"), filepath.Join(home, ".codex")
	os.MkdirAll(claude, 0o755)
	os.MkdirAll(codex, 0o755)
	os.WriteFile(filepath.Join(claude, "CLAUDE.md"), []byte("mine\n"), 0o600)
	state := filepath.Join(tmp, "state")
	return fx{
		root:  root,
		store: backup.Open(state),
		o: Options{
			Root: root, Home: home, StateDir: state, LiveDir: filepath.Join(home, ".config", "keel-core"),
			Components: []manifest.Component{comp("feedback-ledger", "ledger", "live/L.md"), comp("companion-voice", "persona", "persona/T.md"), comp("core-rules", "core", "CORE_RULES.md")},
			Harnesses: []harness.Info{
				{ID: "claude-code", Rules: filepath.Join(claude, "CLAUDE.md"), Strategy: "import"},
				{ID: "codex", Rules: filepath.Join(codex, "AGENTS.md"), Strategy: "block", NeverTouch: filepath.Join(codex, "AGENTS.override.md")},
			},
		},
	}
}

func read(t *testing.T, p string) string {
	t.Helper()
	b, _ := os.ReadFile(p)
	return string(b)
}

func statuses(rows []Row) map[string]string {
	m := map[string]string{}
	for _, r := range rows {
		m[r.Harness+"/"+r.Item] = r.Status
	}
	return m
}

func TestInstallDeliversInTheKitsOrderAndIsIdempotent(t *testing.T) {
	f := setup(t)
	rows, err := Run(f.o, f.store)
	if err != nil {
		t.Fatal(err)
	}
	if s := statuses(rows); s["claude-code/core"] != "added" || s["codex/ledger"] != "added" || s["live/persona"] != "added" {
		t.Fatalf("%v", s)
	}
	claude := read(t, f.o.Harnesses[0].Rules)
	core, pers, led := strings.Index(claude, "core-rules.md"), strings.Index(claude, "persona-pointer.md"), strings.Index(claude, "ledger-pointer.md")
	if !strings.HasPrefix(claude, "mine\n") || core < 0 || !(core < pers && pers < led) {
		t.Fatalf("order or operator text wrong:\n%s", claude)
	}
	codex := read(t, f.o.Harnesses[1].Rules)
	if strings.Index(codex, "keel-core-rules:begin") > strings.Index(codex, "keel-persona-copy:begin") {
		t.Fatalf("core must come first:\n%s", codex)
	}
	before := read(t, f.o.Harnesses[0].Rules) + codex
	rows, err = Run(f.o, f.store)
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range statuses(rows) {
		if v != "present" {
			t.Errorf("%s: %s on the second run", k, v)
		}
	}
	if read(t, f.o.Harnesses[0].Rules)+read(t, f.o.Harnesses[1].Rules) != before {
		t.Fatal("a second run changed files")
	}
}

func TestTheCoreComesFromACopyNotFromTheRepository(t *testing.T) {
	f := setup(t)
	Run(f.o, f.store)
	claude := read(t, f.o.Harnesses[0].Rules)
	if strings.Contains(claude, f.root) {
		t.Fatalf("a harness must never point at the repository:\n%s", claude)
	}
	os.WriteFile(filepath.Join(f.root, "CORE_RULES.md"), []byte("# Core\nEDITED\n"), 0o644)
	if strings.Contains(read(t, filepath.Join(f.o.StateDir, "copies", "core-rules.md")), "EDITED") {
		t.Fatal("editing the repository must change nothing until the next run")
	}
}

func TestAStaleBlockIsUpdated(t *testing.T) {
	f := setup(t)
	Run(f.o, f.store)
	os.WriteFile(filepath.Join(f.root, "CORE_RULES.md"), []byte("# Core\nrule two\n"), 0o644)
	rows, _ := Run(f.o, f.store)
	if s := statuses(rows); s["codex/core"] != "updated" || !strings.Contains(read(t, f.o.Harnesses[1].Rules), "rule two") {
		t.Fatalf("%v", s)
	}
}

func TestDryRunChangesNothingAndSaysWhat(t *testing.T) {
	f := setup(t)
	f.o.DryRun = true
	rows, err := Run(f.o, f.store)
	if err != nil {
		t.Fatal(err)
	}
	if s := statuses(rows); s["codex/core"] != "would-add" || s["live/persona"] != "would-add" {
		t.Fatalf("%v", s)
	}
	if read(t, f.o.Harnesses[0].Rules) != "mine\n" {
		t.Fatal("dry run touched a harness file")
	}
	for _, p := range []string{f.o.Harnesses[1].Rules, f.o.LiveDir, filepath.Join(f.o.StateDir, "copies"), filepath.Join(f.o.StateDir, "backups")} {
		if _, err := os.Stat(p); err == nil {
			t.Fatalf("dry run created %s", p)
		}
	}
}

func TestLiveFilesAreNeverOverwritten(t *testing.T) {
	f := setup(t)
	live := filepath.Join(f.o.LiveDir, "live", "FEEDBACK-LEDGER.md")
	os.MkdirAll(filepath.Dir(live), 0o755)
	os.WriteFile(live, []byte("operator data\n"), 0o644)
	rows, _ := Run(f.o, f.store)
	if read(t, live) != "operator data\n" || statuses(rows)["live/ledger"] != "present" {
		t.Fatal("the operator's live file must be kept")
	}
	if !strings.Contains(read(t, f.o.Harnesses[1].Rules), "operator data") {
		t.Fatal("the harness copy must carry the live content")
	}
}

func TestRestoreUndoesTheInstallButKeepsTheLiveFiles(t *testing.T) {
	f := setup(t)
	if _, err := Run(f.o, f.store); err != nil {
		t.Fatal(err)
	}
	live := filepath.Join(f.o.LiveDir, "live", "FEEDBACK-LEDGER.md")
	os.WriteFile(live, []byte("written after install\n"), 0o644)
	if _, err := f.store.Restore(mustLatest(t, f.store)); err != nil {
		t.Fatal(err)
	}
	if read(t, f.o.Harnesses[0].Rules) != "mine\n" {
		t.Fatal("restore must bring back the operator's file")
	}
	if _, err := os.Stat(f.o.Harnesses[1].Rules); err == nil {
		t.Fatal("a file the install created must be removed")
	}
	if read(t, live) != "written after install\n" {
		t.Fatal("restore must never touch what the operator wrote into a live file")
	}
}

func mustLatest(t *testing.T, s backup.Store) string {
	t.Helper()
	snap, err := s.Latest()
	if err != nil {
		t.Fatal(err)
	}
	return snap.ID
}

func TestAFailureHalfwayUndoesEveryHarness(t *testing.T) {
	f := setup(t)
	// Damage the second harness's file: a begin marker with no end.
	os.WriteFile(f.o.Harnesses[1].Rules, []byte("<!-- governance-kit:keel-core-rules:begin -->\nbroken\n"), 0o600)
	_, err := Run(f.o, f.store)
	if err == nil || !strings.Contains(err.Error(), "undone") {
		t.Fatalf("want a failure that says it was undone, got %v", err)
	}
	if read(t, f.o.Harnesses[0].Rules) != "mine\n" {
		t.Fatalf("the first harness was changed and not undone:\n%s", read(t, f.o.Harnesses[0].Rules))
	}
	if !strings.HasSuffix(read(t, f.o.Harnesses[1].Rules), "broken\n") {
		t.Fatal("the damaged file must be as it was")
	}
}

func TestAProtectedFileIsRefused(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip()
	}
	f := setup(t)
	f.o.Harnesses[1].Rules = f.o.Harnesses[1].NeverTouch
	if _, err := Run(f.o, f.store); err == nil || !strings.Contains(err.Error(), "protected") {
		t.Fatalf("got %v", err)
	}
	if _, err := os.Stat(f.o.Harnesses[1].NeverTouch); err == nil {
		t.Fatal("the protected file must not be created")
	}
}

func TestOnlyTheAlwaysOnKindsAreDelivered(t *testing.T) {
	if Delivers(manifest.Component{Kind: "skill", Sources: []string{"a"}}) || !Delivers(comp("x", "ledger", "a")) {
		t.Fatal("kinds")
	}
	f := setup(t)
	f.o.Components = append(f.o.Components, comp("a-skill", "skill", "CORE_RULES.md"))
	rows, err := Run(f.o, f.store)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if r.Item == "skill" {
			t.Fatal("a skill is not delivered by this package")
		}
	}
}
