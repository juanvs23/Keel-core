package doctor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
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
