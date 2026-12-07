package doctor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/juanvs23/Keel-core/internal/backup"
)

const manifestJSON = `{"id":"demo","name":"Demo","description":"d","kind":"skill","harnesses":["codex"],"sources":["docs/a.md"]}`

func tree(t *testing.T, withSource bool) (root, components string) {
	t.Helper()
	root = t.TempDir()
	components = filepath.Join(root, "components")
	for _, d := range []string{components, filepath.Join(root, "docs")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	os.WriteFile(filepath.Join(components, "demo.json"), []byte(manifestJSON), 0o644)
	if withSource {
		os.WriteFile(filepath.Join(root, "docs", "a.md"), []byte("x"), 0o644)
	}
	return
}

func TestAHealthyTreeHasNoFindings(t *testing.T) {
	root, comps := tree(t, true)
	rep, err := Run(root, comps)
	if err != nil || !rep.Healthy() || len(rep.Findings) != 0 || rep.Checked != 1 {
		t.Fatalf("got %+v, %v", rep, err)
	}
}

func TestAMissingSourceBlocksAndSaysWhere(t *testing.T) {
	root, comps := tree(t, false)
	rep, _ := Run(root, comps)
	if rep.Healthy() || len(rep.Findings) != 1 {
		t.Fatalf("got %+v", rep)
	}
	f := rep.Findings[0]
	if f.Check != "source-exists" || f.Component != "demo" || !strings.Contains(f.Message, "docs/a.md") || f.Remedy.Kind != "manual" {
		t.Fatalf("got %+v", f)
	}
}

func TestADirectoryIsNotASource(t *testing.T) {
	root, comps := tree(t, false)
	os.MkdirAll(filepath.Join(root, "docs", "a.md"), 0o755)
	if rep, _ := Run(root, comps); rep.Healthy() {
		t.Fatal("a directory must not satisfy a file source")
	}
}

func TestAnInvalidManifestIsAFinding(t *testing.T) {
	root, comps := tree(t, true)
	os.WriteFile(filepath.Join(comps, "bad.json"), []byte(`{`), 0o644)
	rep, _ := Run(root, comps)
	if rep.Healthy() || len(rep.Findings) != 1 || rep.Findings[0].Check != "manifest-valid" {
		t.Fatalf("got %+v", rep)
	}
}

func TestAMissingComponentsDirectoryBlocks(t *testing.T) {
	rep, _ := Run(t.TempDir(), filepath.Join(t.TempDir(), "nope"))
	if rep.Healthy() || len(rep.Findings) != 1 || rep.Findings[0].Check != "components-dir" {
		t.Fatalf("got %+v", rep)
	}
}

// The repository's own manifests must not lie: every source they name exists.
func TestTheRepositoryManifestsResolve(t *testing.T) {
	root := filepath.Join("..", "..")
	rep, err := Run(root, filepath.Join(root, "components"))
	if err != nil || !rep.Healthy() || rep.Checked == 0 {
		t.Fatalf("got %+v, %v", rep, err)
	}
}

func TestBackupsOfAMissingStoreAreNotAFinding(t *testing.T) {
	if f := Backups(t.TempDir()); len(f) != 0 {
		t.Fatalf("got %+v", f)
	}
}

func TestBackupsReportsIncompleteAndTamperedAsWarnings(t *testing.T) {
	state := t.TempDir()
	file := filepath.Join(t.TempDir(), "a.md")
	os.WriteFile(file, []byte("x"), 0o600)
	snap, err := backup.Open(state).Take("t", file)
	if err != nil {
		t.Fatal(err)
	}
	if f := Backups(state); len(f) != 0 {
		t.Fatalf("a good backup is not a finding: %+v", f)
	}
	os.Mkdir(filepath.Join(state, "backups", "20990101-000000-beef"), 0o700)
	os.WriteFile(filepath.Join(state, "backups", snap.ID, snap.Entries[0].Blob), []byte("evil"), 0o600)
	got := map[string]Severity{}
	for _, f := range Backups(state) {
		got[f.Check] = f.Severity
	}
	if got["backup-usable"] != Warning || got["backup-verified"] != Warning || len(got) != 2 {
		t.Fatalf("got %+v", got)
	}
	if !(Report{Findings: Backups(state)}).Healthy() {
		t.Fatal("backup findings are warnings and must not make the report unhealthy")
	}
}

func TestBackupsChangesNothing(t *testing.T) {
	state := t.TempDir()
	Backups(state)
	if ents, _ := os.ReadDir(state); len(ents) != 0 {
		t.Fatal("doctor must not create the store")
	}
}
