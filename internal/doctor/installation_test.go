package doctor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/juanvs23/Keel-core/internal/backup"
	"github.com/juanvs23/Keel-core/internal/harness"
	"github.com/juanvs23/Keel-core/internal/install"
	"github.com/juanvs23/Keel-core/internal/manifest"
)

func installed(t *testing.T) (install.Options, backup.Store) {
	t.Helper()
	tmp := t.TempDir()
	root := filepath.Join(tmp, "repo")
	for f, body := range map[string]string{"CORE_RULES.md": "# Core\n", "persona/T.md": "# P\n", "live/L.md": "# L\n"} {
		os.MkdirAll(filepath.Dir(filepath.Join(root, f)), 0o755)
		os.WriteFile(filepath.Join(root, f), []byte(body), 0o644)
	}
	home := filepath.Join(tmp, "home")
	for _, d := range []string{".claude", ".codex", ".config/opencode"} {
		os.MkdirAll(filepath.Join(home, d), 0o755)
	}
	mk := func(id, kind, src string) manifest.Component {
		return manifest.Component{ID: id, Kind: kind, Sources: []string{src}, Harnesses: manifest.Harnesses}
	}
	oc := filepath.Join(home, ".config/opencode")
	o := install.Options{
		Root: root, Home: home, StateDir: filepath.Join(tmp, "state"), LiveDir: filepath.Join(home, ".config", "keel-core"),
		Components: []manifest.Component{mk("core-rules", "core", "CORE_RULES.md"), mk("companion-voice", "persona", "persona/T.md"), mk("feedback-ledger", "ledger", "live/L.md")},
		Harnesses: []harness.Info{
			{ID: "claude-code", Rules: filepath.Join(home, ".claude", "CLAUDE.md"), Strategy: "import"},
			{ID: "codex", Rules: filepath.Join(home, ".codex", "AGENTS.md"), Strategy: "block"},
			{ID: "opencode", Rules: filepath.Join(oc, "AGENTS.md"), Config: filepath.Join(oc, "opencode.json"), Strategy: "json"},
		},
	}
	store := backup.Open(o.StateDir)
	if _, err := install.Run(o, store); err != nil {
		t.Fatal(err)
	}
	return o, store
}

func checks(t *testing.T, o install.Options) map[string]Severity {
	t.Helper()
	f, err := Installation(o)
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]Severity{}
	for _, x := range f {
		m[x.Check] = x.Severity
		if x.Remedy.Kind == "" || x.Remedy.Text == "" {
			t.Errorf("every finding carries a typed remedy: %+v", x)
		}
	}
	return m
}

// byHarness keys a finding by its check and the harness it names, so two
// harnesses with the same problem are not taken for one.
func byHarness(t *testing.T, o install.Options) map[string]bool {
	t.Helper()
	f, err := Installation(o)
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]bool{}
	for _, x := range f {
		m[x.Check+"@"+x.Component] = true
	}
	return m
}

func TestAFreshInstallHasNoFindings(t *testing.T) {
	o, _ := installed(t)
	if m := checks(t, o); len(m) != 0 {
		t.Fatalf("%v", m)
	}
}

func TestNothingToDiagnoseWithoutARecord(t *testing.T) {
	o, _ := installed(t)
	os.Remove(filepath.Join(o.StateDir, "installed"))
	os.Remove(o.Harnesses[0].Rules)
	os.WriteFile(o.HubPath(), []byte("x"), 0o644) // would be hub-stale with a record
	if m := checks(t, o); len(m) != 0 {
		t.Fatalf("a machine the installer never connected is not diagnosed: %v", m)
	}
}

func TestAMissingOrStaleHub(t *testing.T) {
	o, _ := installed(t)
	os.WriteFile(o.HubPath(), []byte("edited by hand"), 0o644)
	if m := checks(t, o); m["hub-stale"] != Warning || len(m) != 1 {
		t.Fatalf("%v", m)
	}
	os.Remove(o.HubPath())
	if m := checks(t, o); m["hub-missing"] != Blocking {
		t.Fatalf("every harness points at the hub: %v", m)
	}
}

func TestALiveFileThatIsGone(t *testing.T) {
	o, _ := installed(t)
	os.Remove(filepath.Join(o.LiveDir, "persona", "PERSONA.md"))
	if m := checks(t, o); m["live-missing"] != Warning {
		t.Fatalf("%v", m)
	}
}

func TestAConnectionThatIsGoneOrStalePerHarness(t *testing.T) {
	o, _ := installed(t)
	codex := o.Harnesses[1].Rules
	b, _ := os.ReadFile(codex)
	os.WriteFile(codex, []byte(strings.Replace(string(b), "# Core", "# Core, old", 1)), 0o600)
	if m := byHarness(t, o); !m["entry-stale@codex"] || len(m) != 1 {
		t.Fatalf("%v", m)
	}
	os.WriteFile(codex, nil, 0o600)
	if m := byHarness(t, o); !m["entry-missing@codex"] || m["entry-missing@claude-code"] {
		t.Fatalf("a copy that is gone, in codex only: %v", m)
	}
	os.WriteFile(o.Harnesses[0].Rules, []byte("mine\n"), 0o600)
	if m := byHarness(t, o); !m["entry-missing@claude-code"] {
		t.Fatalf("an import that is gone: %v", m)
	}
	os.WriteFile(o.Harnesses[2].Config, []byte(`{"instructions":["mine.md"]}`), 0o600)
	if m := byHarness(t, o); !m["entry-missing@opencode"] {
		t.Fatalf("an instructions entry that is gone: %v", m)
	}
}

func TestOpenCodeWithTheHubButWithoutAComplementIsStale(t *testing.T) {
	o, _ := installed(t)
	cfg := o.Harnesses[2].Config
	os.WriteFile(cfg, []byte(`{"instructions":["~/.config/keel-core/keel-core.md"]}`), 0o600)
	if m := byHarness(t, o); !m["entry-stale@opencode"] || m["entry-missing@opencode"] {
		t.Fatalf("OpenCode follows no includes, so a missing complement entry means it does not get the persona: %v", m)
	}
}

func TestTheEarlierModelIsReportedEvenWithoutARecord(t *testing.T) {
	o, _ := installed(t)
	os.Remove(filepath.Join(o.StateDir, "installed")) // a machine only the earlier model touched
	claude, codex := o.Harnesses[0].Rules, o.Harnesses[1].Rules
	os.WriteFile(claude, []byte("@~/.local/state/keel-core/copies/persona-pointer.md\n@/x/state/copies/core-rules.md\n"), 0o600)
	os.WriteFile(codex, []byte("<!-- governance-kit:keel-persona-copy:begin -->\nx\n<!-- governance-kit:keel-persona-copy:end -->\n"), 0o600)
	m := byHarness(t, o)
	if !m["old-entry@claude-code"] || !m["old-entry@codex"] {
		t.Fatalf("%v", m)
	}
	f, _ := Installation(o)
	for _, x := range f {
		if x.Check == "old-entry" && x.Remedy.Kind != "manual" {
			t.Errorf("the installer never removes the earlier entries itself: %+v", x)
		}
	}
}

func TestDuplicateAndLegacyEntries(t *testing.T) {
	o, _ := installed(t)
	claude := o.Harnesses[0].Rules
	b, _ := os.ReadFile(claude)
	direct := "@" + filepath.Join(o.Root, "CORE_RULES.md") + "\n@/x/development-rules.md\n"
	os.WriteFile(claude, append(b, []byte(direct)...), 0o600)
	m := checks(t, o)
	if m["duplicate-entry"] != Warning || m["legacy-rules"] != Warning {
		t.Fatalf("%v", m)
	}
}

func TestALegacyBlockIsFoundToo(t *testing.T) {
	o, _ := installed(t)
	codex := o.Harnesses[1].Rules
	b, _ := os.ReadFile(codex)
	os.WriteFile(codex, append(b, []byte("\n<!-- governance-kit:development-rules:begin -->\nR\n<!-- governance-kit:development-rules:end -->\n")...), 0o600)
	if m := checks(t, o); m["legacy-rules"] != Warning {
		t.Fatalf("%v", m)
	}
}

func TestADamagedHarnessFileIsAnError(t *testing.T) {
	o, _ := installed(t)
	os.WriteFile(o.Harnesses[1].Rules, []byte("<!-- governance-kit:keel-core:begin -->\nx\n"), 0o600)
	if _, err := Installation(o); err == nil {
		t.Fatal("a begin with no end must be reported, not skipped")
	}
}

func TestInstallationChangesNothing(t *testing.T) {
	o, _ := installed(t)
	os.WriteFile(o.HubPath(), []byte("x"), 0o644)
	snap := func() string {
		var s string
		filepath.Walk(filepath.Dir(o.StateDir), func(p string, i os.FileInfo, _ error) error {
			if !i.IsDir() && !strings.Contains(p, "backups") {
				b, _ := os.ReadFile(p)
				s += p + string(b)
			}
			return nil
		})
		return s
	}
	before := snap()
	Installation(o)
	if snap() != before {
		t.Fatal("doctor wrote something")
	}
}
