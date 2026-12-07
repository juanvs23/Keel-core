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
	os.MkdirAll(filepath.Join(home, ".claude"), 0o755)
	os.MkdirAll(filepath.Join(home, ".codex"), 0o755)
	mk := func(id, kind, src string) manifest.Component {
		return manifest.Component{ID: id, Kind: kind, Sources: []string{src}, Harnesses: manifest.Harnesses}
	}
	o := install.Options{
		Root: root, Home: home, StateDir: filepath.Join(tmp, "state"), LiveDir: filepath.Join(home, ".config", "keel-core"),
		Components: []manifest.Component{mk("core-rules", "core", "CORE_RULES.md"), mk("companion-voice", "persona", "persona/T.md"), mk("feedback-ledger", "ledger", "live/L.md")},
		Harnesses: []harness.Info{
			{ID: "claude-code", Rules: filepath.Join(home, ".claude", "CLAUDE.md"), Strategy: "import"},
			{ID: "codex", Rules: filepath.Join(home, ".codex", "AGENTS.md"), Strategy: "block"},
		},
	}
	store := backup.Open(o.StateDir)
	if _, err := install.Run(o, store); err != nil {
		t.Fatal(err)
	}
	return o, store
}

func byHarness(t *testing.T, o install.Options) map[string]bool {
	t.Helper()
	f, err := Installation(o)
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]bool{}
	for _, x := range f {
		m[x.Check+"@"+strings.SplitN(x.Message, ":", 2)[0]] = true
	}
	return m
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
	os.WriteFile(filepath.Join(o.StateDir, "copies", "core-rules.md"), []byte("x"), 0o644) // would be copy-stale with a record
	if m := checks(t, o); len(m) != 0 {
		t.Fatalf("a machine the installer never touched is not diagnosed: %v", m)
	}
}

func TestAMissingOrStaleCopy(t *testing.T) {
	o, _ := installed(t)
	core := filepath.Join(o.StateDir, "copies", "core-rules.md")
	os.WriteFile(core, []byte("edited by hand"), 0o644)
	if m := checks(t, o); m["copy-stale"] != Warning || len(m) != 1 {
		t.Fatalf("%v", m)
	}
	os.Remove(core)
	if m := checks(t, o); m["copy-missing"] != Blocking || m["import-broken"] != Blocking {
		t.Fatalf("a missing copy breaks the import that points at it: %v", m)
	}
}

func TestAStaleOrMissingBlockAndImport(t *testing.T) {
	o, _ := installed(t)
	codex := o.Harnesses[1].Rules
	b, _ := os.ReadFile(codex)
	os.WriteFile(codex, []byte(strings.Replace(string(b), "# Core", "# Core, old", 1)), 0o600)
	if m := checks(t, o); m["entry-stale"] != Warning {
		t.Fatalf("%v", m)
	}
	os.WriteFile(codex, nil, 0o600)
	if m := byHarness(t, o); !m["entry-missing@codex"] || m["entry-missing@claude-code"] {
		t.Fatalf("a block that is gone, in codex only: %v", m)
	}
	os.WriteFile(o.Harnesses[0].Rules, []byte("mine\n"), 0o600)
	if m := byHarness(t, o); !m["entry-missing@claude-code"] {
		t.Fatalf("an import that is gone, in claude: %v", m)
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
	os.WriteFile(o.Harnesses[1].Rules, []byte("<!-- governance-kit:keel-core-rules:begin -->\nx\n"), 0o600)
	if _, err := Installation(o); err == nil {
		t.Fatal("a begin with no end must be reported, not skipped")
	}
}

func TestInstallationChangesNothing(t *testing.T) {
	o, _ := installed(t)
	os.WriteFile(filepath.Join(o.StateDir, "copies", "core-rules.md"), []byte("x"), 0o644)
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
