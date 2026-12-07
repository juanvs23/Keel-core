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

// setup: one harness of each way of being connected, with the operator's own
// content in three of them.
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
	for _, d := range []string{".claude", ".codex", ".config/opencode", ".gemini/config"} {
		os.MkdirAll(filepath.Join(home, d), 0o755)
	}
	os.WriteFile(filepath.Join(home, ".claude", "CLAUDE.md"), []byte("mine\n"), 0o600)
	os.WriteFile(filepath.Join(home, ".config/opencode/opencode.json"), []byte(`{"theme":"dark","instructions":["mine.md"]}`), 0o600)
	os.WriteFile(filepath.Join(home, ".gemini/config/AGENTS.md"), []byte("agy mine\n"), 0o600)
	state := filepath.Join(tmp, "state")
	oc := filepath.Join(home, ".config/opencode")
	return fx{
		root:  root,
		store: backup.Open(state),
		o: Options{
			Root: root, Home: home, StateDir: state, LiveDir: filepath.Join(home, ".config", "keel-core"),
			Components: []manifest.Component{comp("feedback-ledger", "ledger", "live/L.md"), comp("companion-voice", "persona", "persona/T.md"), comp("core-rules", "core", "CORE_RULES.md")},
			Harnesses: []harness.Info{
				{ID: "claude-code", Rules: filepath.Join(home, ".claude", "CLAUDE.md"), Strategy: "import", SkillsDir: filepath.Join(home, ".claude", "skills")},
				{ID: "codex", Rules: filepath.Join(home, ".codex", "AGENTS.md"), Strategy: "block", NeverTouch: filepath.Join(home, ".codex", "AGENTS.override.md"), SkillsDir: filepath.Join(home, ".agents", "skills")},
				{ID: "opencode", Rules: filepath.Join(oc, "AGENTS.md"), Config: filepath.Join(oc, "opencode.json"), Strategy: "json", SkillsDir: filepath.Join(home, ".agents", "skills")},
				{ID: "antigravity", Rules: filepath.Join(home, ".gemini/config/AGENTS.md"), Strategy: "link", SkillsDir: filepath.Join(home, ".agents", "skills")},
			},
		},
	}
}

func read(t *testing.T, p string) string {
	t.Helper()
	b, _ := os.ReadFile(p)
	return string(b)
}

func (f fx) file(id string) string { // the file a harness's connection lives in
	for _, h := range f.o.Harnesses {
		if h.ID == id {
			return target(h)
		}
	}
	return ""
}

func statuses(rows []Row) map[string]string {
	m := map[string]string{}
	for _, r := range rows {
		m[r.Harness+"/"+r.Item] = r.Status
	}
	return m
}

func (f fx) snapshot(ids ...string) string {
	var s string
	for _, id := range ids {
		b, _ := os.ReadFile(f.file(id))
		s += id + "=" + string(b) + "\x00"
	}
	return s
}

func TestOneHubAndOneConnectionPerHarness(t *testing.T) {
	f := setup(t)
	rows, err := Run(f.o, f.store)
	if err != nil {
		t.Fatal(err)
	}
	s := statuses(rows)
	for _, id := range []string{"claude-code", "codex", "opencode", "antigravity"} {
		if s[id+"/keel-core"] != "added" {
			t.Errorf("%s: %v", id, s)
		}
	}
	want := "# Core\nrule one\n\n## Connected complements\nLive files written by the agent, read through this file by every harness.\n@persona/PERSONA.md\n@live/FEEDBACK-LEDGER.md\n"
	if hub := read(t, f.o.HubPath()); hub != want {
		t.Fatalf("hub:\n%q\nwant\n%q", hub, want)
	}
	// Each harness names the hub, and only the hub.
	if got := read(t, f.file("claude-code")); got != "mine\n\n@~/.config/keel-core/keel-core.md\n" && !strings.Contains(got, "@"+f.o.HubPath()) {
		t.Fatalf("claude:\n%s", got)
	}
	agy := read(t, f.file("antigravity"))
	for _, l := range []string{"@[keel-core](~/.config/keel-core/keel-core.md)", "@[persona](~/.config/keel-core/persona/PERSONA.md)", "@[ledger](~/.config/keel-core/live/FEEDBACK-LEDGER.md)"} {
		if !strings.Contains(agy, l) {
			t.Fatalf("Antigravity must link %s itself:\n%s", l, agy)
		}
	}
	if !strings.HasPrefix(agy, "agy mine\n") {
		t.Fatalf("the operator's text must stay first:\n%s", agy)
	}
	oc := read(t, f.file("opencode"))
	for _, e := range []string{"~/.config/keel-core/persona/PERSONA.md", "~/.config/keel-core/live/FEEDBACK-LEDGER.md"} {
		if !strings.Contains(oc, e) {
			t.Fatalf("OpenCode follows no includes, so it must list %s itself:\n%s", e, oc)
		}
	}
	if !strings.Contains(oc, `"mine.md"`) || !strings.Contains(oc, `"theme": "dark"`) || !strings.Contains(oc, "~/.config/keel-core/keel-core.md") {
		t.Fatalf("opencode:\n%s", oc)
	}
	codex := read(t, f.file("codex"))
	if !strings.Contains(codex, "governance-kit:keel-core:begin") || !strings.Contains(codex, "# Persona template") || !strings.Contains(codex, "# Ledger template") {
		t.Fatalf("codex must hold the hub with the complements inlined:\n%s", codex)
	}
	if strings.Contains(read(t, f.file("claude-code")), "Persona template") {
		t.Error("Claude Code must not carry a complement: it reads them through the hub")
	}
	for _, id := range []string{"antigravity", "opencode"} {
		if strings.Contains(read(t, f.file(id)), "Persona template") {
			t.Errorf("%s lists the files; it must not carry a copy", id)
		}
	}
}

func TestSecondRunChangesNothing(t *testing.T) {
	f := setup(t)
	Run(f.o, f.store)
	before := f.snapshot("claude-code", "codex", "opencode", "antigravity") + read(t, f.o.HubPath())
	rows, err := Run(f.o, f.store)
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range statuses(rows) {
		if v != "present" && k != "live/history" { // the history row says a copy of the live files was kept
			t.Errorf("%s: %s", k, v)
		}
	}
	if f.snapshot("claude-code", "codex", "opencode", "antigravity")+read(t, f.o.HubPath()) != before {
		t.Fatal("a second run changed files")
	}
}

func TestAddingAComplementChangesTheHubAndOnlyTheHarnessThatFollowsNestedIncludesStaysUntouched(t *testing.T) {
	f := setup(t)
	f.o.Components = []manifest.Component{comp("core-rules", "core", "CORE_RULES.md"), comp("feedback-ledger", "ledger", "live/L.md")}
	Run(f.o, f.store)
	importers := f.snapshot("claude-code")
	if strings.Contains(read(t, f.o.HubPath()), "PERSONA.md") {
		t.Fatal("no persona yet")
	}
	f.o.Components = append(f.o.Components, comp("companion-voice", "persona", "persona/T.md"))
	rows, err := Run(f.o, f.store)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(read(t, f.o.HubPath()), "@persona/PERSONA.md") {
		t.Fatal("the hub must connect the new complement")
	}
	if f.snapshot("claude-code") != importers {
		t.Fatal("a complement added later must not change the file of a harness that follows nested includes")
	}
	s := statuses(rows)
	if s["claude-code/keel-core"] != "present" {
		t.Fatalf("Claude Code follows nested includes and is untouched: %v", s)
	}
	for _, id := range []string{"codex", "opencode", "antigravity"} {
		if s[id+"/keel-core"] != "updated" {
			t.Fatalf("%s follows no nested include, so it is updated: %v", id, s)
		}
	}
	if !strings.Contains(read(t, f.file("antigravity")), "@[persona](") {
		t.Fatal("Antigravity must link the new complement itself")
	}
	if !strings.Contains(read(t, f.file("opencode")), "PERSONA.md") {
		t.Fatal("OpenCode follows no includes, so it must list the new complement itself")
	}
	if !strings.Contains(read(t, f.file("codex")), "# Persona template") {
		t.Fatal("the copy must carry the new complement")
	}
}

func TestTheHubIsGeneratedFromACopyNotFromTheRepositoryLive(t *testing.T) {
	f := setup(t)
	Run(f.o, f.store)
	os.WriteFile(filepath.Join(f.root, "CORE_RULES.md"), []byte("# Core\nEDITED\n"), 0o644)
	if strings.Contains(read(t, f.o.HubPath()), "EDITED") {
		t.Fatal("editing the repository must change nothing until the next run")
	}
	rows, _ := Run(f.o, f.store)
	if !strings.Contains(read(t, f.o.HubPath()), "EDITED") || statuses(rows)["hub/keel-core"] != "updated" {
		t.Fatalf("the next run regenerates the hub: %v", statuses(rows))
	}
}

func TestNoHarnessPointsAtTheRepository(t *testing.T) {
	f := setup(t)
	Run(f.o, f.store)
	for _, id := range []string{"claude-code", "codex", "opencode", "antigravity"} {
		if strings.Contains(read(t, f.file(id)), f.root) {
			t.Errorf("%s points at the repository", id)
		}
	}
}

func TestDryRunChangesNothingAndSaysWhat(t *testing.T) {
	f := setup(t)
	f.o.DryRun = true
	before := f.snapshot("claude-code", "opencode", "antigravity")
	rows, err := Run(f.o, f.store)
	if err != nil {
		t.Fatal(err)
	}
	s := statuses(rows)
	if s["codex/keel-core"] != "would-add" || s["hub/keel-core"] != "would-add" || s["live/persona"] != "would-add" {
		t.Fatalf("%v", s)
	}
	if f.snapshot("claude-code", "opencode", "antigravity") != before {
		t.Fatal("dry run touched a harness file")
	}
	for _, p := range []string{f.file("codex"), f.o.LiveDir, filepath.Join(f.o.StateDir, "backups"), filepath.Join(f.o.StateDir, "installed")} {
		if _, err := os.Stat(p); err == nil {
			t.Fatalf("dry run created %s", p)
		}
	}
}

func TestLiveFilesAreNeverOverwrittenAndReachTheCopy(t *testing.T) {
	f := setup(t)
	live := filepath.Join(f.o.LiveDir, "live", "FEEDBACK-LEDGER.md")
	os.MkdirAll(filepath.Dir(live), 0o755)
	os.WriteFile(live, []byte("operator data\n"), 0o644)
	rows, _ := Run(f.o, f.store)
	if read(t, live) != "operator data\n" || statuses(rows)["live/ledger"] != "present" {
		t.Fatal("the operator's live file must be kept")
	}
	if !strings.Contains(read(t, f.file("codex")), "operator data") {
		t.Fatal("the copy must carry the live content")
	}
}

func TestRestoreUndoesTheInstallButKeepsTheLiveFiles(t *testing.T) {
	f := setup(t)
	orig := f.snapshot("claude-code", "opencode", "antigravity")
	if _, err := Run(f.o, f.store); err != nil {
		t.Fatal(err)
	}
	live := filepath.Join(f.o.LiveDir, "live", "FEEDBACK-LEDGER.md")
	os.WriteFile(live, []byte("written after install\n"), 0o644)
	snap, _ := f.store.Latest()
	if _, err := f.store.Restore(snap.ID); err != nil {
		t.Fatal(err)
	}
	if f.snapshot("claude-code", "opencode", "antigravity") != orig {
		t.Fatal("restore must bring back the operator's files")
	}
	if _, err := os.Stat(f.file("codex")); err == nil {
		t.Fatal("a file the install created must be removed")
	}
	if read(t, live) != "written after install\n" {
		t.Fatal("restore must never touch a live file")
	}
}

func TestAFailureHalfwayUndoesEveryHarness(t *testing.T) {
	f := setup(t)
	orig := f.snapshot("claude-code", "opencode", "antigravity")
	// codex comes after claude in the list and fails: a begin marker with no end.
	os.WriteFile(f.file("codex"), []byte("<!-- governance-kit:keel-core:begin -->\nbroken\n"), 0o600)
	_, err := Run(f.o, f.store)
	if err == nil || !strings.Contains(err.Error(), "undone") {
		t.Fatalf("want a failure that says it was undone, got %v", err)
	}
	if f.snapshot("claude-code", "opencode", "antigravity") != orig {
		t.Fatal("a harness changed before the failure was not undone")
	}
	if rec, _ := readRecord(f.o.StateDir); len(rec) != 0 {
		t.Fatal("a failed run must not record anything")
	}
}

func TestOpenCodeConfigThatIsNotStrictJSONIsRefusedAndUntouched(t *testing.T) {
	f := setup(t)
	body := "{\n  // my comment\n  \"theme\": \"dark\"\n}\n"
	os.WriteFile(f.file("opencode"), []byte(body), 0o600)
	_, err := Run(f.o, f.store)
	if err == nil || !strings.Contains(err.Error(), "by hand") {
		t.Fatalf("got %v", err)
	}
	if read(t, f.file("opencode")) != body {
		t.Fatal("a config with comments must never be rewritten")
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

func TestNeedsACoreAndIgnoresOtherKinds(t *testing.T) {
	f := setup(t)
	f.o.Components = f.o.Components[:2] // no core
	if _, err := Run(f.o, f.store); err == nil || !strings.Contains(err.Error(), "no core") {
		t.Fatalf("got %v", err)
	}
	if Delivers(manifest.Component{Kind: "mcp", Sources: []string{"a"}}) || Delivers(manifest.Component{Kind: "skill"}) ||
		!Delivers(comp("x", "ledger", "a")) || !Delivers(comp("x", "core", "a")) || !Delivers(comp("x", "skill", "a")) {
		t.Fatal("kinds")
	}
}

func TestUninstallRemovesOnlyWhatWasAdded(t *testing.T) {
	f := setup(t)
	orig := f.snapshot("claude-code", "antigravity")
	os.WriteFile(f.file("codex"), []byte("codex mine\n"), 0o600)
	if _, err := Run(f.o, f.store); err != nil {
		t.Fatal(err)
	}
	rows, err := Uninstall(f.o, f.store)
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range statuses(rows) {
		if v != "removed" && k != "live/history" {
			t.Errorf("%s: %s", k, v)
		}
	}
	// The JSON config keeps its content and its key order; only its whitespace is normalised.
	if f.snapshot("claude-code", "antigravity") != orig {
		t.Fatal("the operator's rules files must be as they were")
	}
	if oc := read(t, f.file("opencode")); strings.Join(strings.Fields(oc), "") != `{"theme":"dark","instructions":["mine.md"]}` {
		t.Fatalf("the operator's config must keep its content: %s", oc)
	}
	if read(t, f.file("codex")) != "codex mine\n" {
		t.Fatalf("codex: %q", read(t, f.file("codex")))
	}
	if rec, _ := readRecord(f.o.StateDir); len(rec) != 0 {
		t.Fatalf("record: %v", rec)
	}
	for _, p := range []string{f.o.HubPath(), filepath.Join(f.o.LiveDir, "persona", "PERSONA.md")} {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("%s must stay: %v", p, err)
		}
	}
}

func TestUninstallKeepsWhatItDidNotAddAndDryRunAndUndo(t *testing.T) {
	f := setup(t)
	// A connection that was already there before the installer ran is never recorded.
	os.WriteFile(f.file("claude-code"), []byte("mine\n@"+f.o.HubPath()+"\n"), 0o600)
	Run(f.o, f.store)
	installedState := f.snapshot("codex", "opencode", "antigravity")
	dry := f.o
	dry.DryRun = true
	rows, _ := Uninstall(dry, f.store)
	if statuses(rows)["claude-code/keel-core"] != "kept" || statuses(rows)["codex/keel-core"] != "would-remove" || f.snapshot("codex", "opencode", "antigravity") != installedState {
		t.Fatalf("%v", statuses(rows))
	}
	rows, err := Uninstall(f.o, f.store)
	if err != nil {
		t.Fatal(err)
	}
	if statuses(rows)["claude-code/keel-core"] != "kept" || !strings.Contains(read(t, f.file("claude-code")), f.o.HubPath()) {
		t.Fatal("an entry the installer did not add must stay")
	}
	snap, _ := f.store.Latest()
	if _, err := f.store.Restore(snap.ID); err != nil {
		t.Fatal(err)
	}
	if f.snapshot("codex", "opencode", "antigravity") != installedState {
		t.Fatal("restore must bring the install back")
	}
}

func TestUninstallFailureUndoesEveryHarness(t *testing.T) {
	f := setup(t)
	Run(f.o, f.store)
	installed := f.snapshot("claude-code", "opencode", "antigravity")
	b := strings.Replace(read(t, f.file("codex")), "<!-- governance-kit:keel-core:end -->", "", 1)
	os.WriteFile(f.file("codex"), []byte(b), 0o600)
	if _, err := Uninstall(f.o, f.store); err == nil {
		t.Fatal("want a failure")
	}
	if f.snapshot("claude-code", "opencode", "antigravity") != installed {
		t.Fatal("the first harnesses were changed and not undone")
	}
	if rec, _ := readRecord(f.o.StateDir); len(rec) == 0 {
		t.Fatal("a failed uninstall must keep the record")
	}
}

func TestTheRecordKeepsLinesItDoesNotOwnAndUsesTheShellNames(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "installed"), []byte("skill /x/y\nclaude mcp context7\n"), 0o644)
	if err := changeRecord(dir, []string{recordLine("claude-code", BlockID)}, nil); err != nil {
		t.Fatal(err)
	}
	if got := read(t, filepath.Join(dir, "installed")); got != "skill /x/y\nclaude mcp context7\nclaude kit keel-core\n" {
		t.Fatalf("%q", got)
	}
	changeRecord(dir, nil, []string{"claude kit keel-core"})
	if read(t, filepath.Join(dir, "installed")) != "skill /x/y\nclaude mcp context7\n" {
		t.Fatal("only the removed line may go")
	}
}
