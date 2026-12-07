package install

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// theEarlierInstallReadAnotherLiveFile reproduces what the shell installer left:
// a pointer under copies/ whose first line names the live file it read.
func theEarlierInstallReadAnotherLiveFile(t *testing.T, f fx, pointer, content string) string {
	t.Helper()
	elsewhere := filepath.Join(t.TempDir(), "shared-agent-rules", "persona", "PERSONA.md")
	os.MkdirAll(filepath.Dir(elsewhere), 0o755)
	os.WriteFile(elsewhere, []byte(content), 0o644)
	copies := filepath.Join(f.o.StateDir, "copies")
	os.MkdirAll(copies, 0o755)
	os.WriteFile(filepath.Join(copies, pointer), []byte("> Live file: "+elsewhere+", loaded below. Write every change to it.\n\n@"+elsewhere+"\n"), 0o644)
	return elsewhere
}

func nothingWasWritten(t *testing.T, f fx) {
	t.Helper()
	for _, p := range []string{f.o.LiveDir, f.file("codex"), filepath.Join(f.o.StateDir, "installed"), filepath.Join(f.o.StateDir, "backups")} {
		if _, err := os.Stat(p); err == nil {
			t.Errorf("%s was created", p)
		}
	}
	if read(t, f.file("claude-code")) != "mine\n" {
		t.Error("a harness file changed")
	}
}

func TestInstallRefusesToReplaceTheOperatorsPersonaWithAnEmptyTemplate(t *testing.T) {
	f := setup(t)
	elsewhere := theEarlierInstallReadAnotherLiveFile(t, f, "persona-pointer.md", "my real persona, with entries\n")
	_, err := Run(f.o, f.store)
	if err == nil || !strings.Contains(err.Error(), elsewhere) || !strings.Contains(err.Error(), "--new-live") {
		t.Fatalf("the refusal must name the file with content and the way out: %v", err)
	}
	nothingWasWritten(t, f)
	if read(t, elsewhere) != "my real persona, with entries\n" {
		t.Fatal("the operator's file was touched")
	}
}

func TestADryRunRefusesToo(t *testing.T) {
	f := setup(t)
	theEarlierInstallReadAnotherLiveFile(t, f, "persona-pointer.md", "content\n")
	f.o.DryRun = true
	if _, err := Run(f.o, f.store); err == nil {
		t.Fatal("the dry run is where the operator must learn it, before the real run")
	}
	nothingWasWritten(t, f)
}

func TestTheLedgerIsProtectedToo(t *testing.T) {
	f := setup(t)
	theEarlierInstallReadAnotherLiveFile(t, f, "ledger-pointer.md", "my ledger\n")
	if _, err := Run(f.o, f.store); err == nil || !strings.Contains(err.Error(), "ledger") {
		t.Fatalf("%v", err)
	}
}

func TestPointingTheLiveDirAtTheFileAnswersTheRefusal(t *testing.T) {
	f := setup(t)
	elsewhere := theEarlierInstallReadAnotherLiveFile(t, f, "persona-pointer.md", "my real persona\n")
	// The live dir is where the earlier install read it: nothing to refuse.
	f.o.LiveDir = filepath.Dir(filepath.Dir(elsewhere))
	os.MkdirAll(filepath.Join(f.o.LiveDir, "live"), 0o755)
	os.WriteFile(filepath.Join(f.o.LiveDir, "live", "FEEDBACK-LEDGER.md"), []byte("ledger\n"), 0o644)
	if _, err := Run(f.o, f.store); err != nil {
		t.Fatalf("%v", err)
	}
	if read(t, elsewhere) != "my real persona\n" {
		t.Fatal("the file must be kept")
	}
	if !strings.Contains(read(t, f.file("codex")), "my real persona") {
		t.Fatal("the copy must carry the operator's persona")
	}
}

func TestALinkedLiveDirAnswersItToo(t *testing.T) {
	f := setup(t)
	elsewhere := theEarlierInstallReadAnotherLiveFile(t, f, "persona-pointer.md", "my real persona\n")
	// The hub's own live dir has persona/ linked to the real one: it exists, so it is not created.
	os.MkdirAll(f.o.LiveDir, 0o755)
	if err := os.Symlink(filepath.Dir(elsewhere), filepath.Join(f.o.LiveDir, "persona")); err != nil {
		t.Skip("links need privileges")
	}
	if _, err := Run(f.o, f.store); err != nil {
		t.Fatalf("%v", err)
	}
	if read(t, elsewhere) != "my real persona\n" {
		t.Fatal("the file behind the link must be kept")
	}
}

func TestNewLiveIsTheOperatorsExplicitWayOut(t *testing.T) {
	f := setup(t)
	elsewhere := theEarlierInstallReadAnotherLiveFile(t, f, "persona-pointer.md", "my real persona\n")
	f.o.NewLive = true
	if _, err := Run(f.o, f.store); err != nil {
		t.Fatalf("%v", err)
	}
	if read(t, elsewhere) != "my real persona\n" {
		t.Fatal("even then, the file elsewhere is never touched")
	}
	if !strings.Contains(read(t, filepath.Join(f.o.LiveDir, "persona", "PERSONA.md")), "Persona template") {
		t.Fatal("with --new-live the persona starts from the template")
	}
}

func TestNothingToRefuseWhenThePointedFileIsGoneOrEmptyOrTheSame(t *testing.T) {
	for name, content := range map[string]string{"empty": ""} {
		f := setup(t)
		theEarlierInstallReadAnotherLiveFile(t, f, "persona-pointer.md", content)
		if _, err := Run(f.o, f.store); err != nil {
			t.Errorf("%s: an empty file elsewhere is no reason to refuse: %v", name, err)
		}
	}
	f := setup(t)
	elsewhere := theEarlierInstallReadAnotherLiveFile(t, f, "persona-pointer.md", "x\n")
	os.Remove(elsewhere)
	if _, err := Run(f.o, f.store); err != nil {
		t.Errorf("a file that is gone is no reason to refuse: %v", err)
	}
	g := setup(t)
	copies := filepath.Join(g.o.StateDir, "copies")
	os.MkdirAll(copies, 0o755)
	same := filepath.Join(g.o.LiveDir, "persona", "PERSONA.md")
	os.MkdirAll(filepath.Dir(same), 0o755)
	os.WriteFile(same, []byte("mine\n"), 0o644)
	os.WriteFile(filepath.Join(copies, "persona-pointer.md"), []byte("> Live file: "+same+", loaded below. Write every change to it.\n"), 0o644)
	if _, err := Run(g.o, g.store); err != nil {
		t.Errorf("a pointer to the file this install uses is the same file: %v", err)
	}
	h := setup(t)
	os.MkdirAll(filepath.Join(h.o.StateDir, "copies"), 0o755)
	os.WriteFile(filepath.Join(h.o.StateDir, "copies", "persona-pointer.md"), []byte("not a pointer\n"), 0o644)
	if _, err := Run(h.o, h.store); err != nil {
		t.Errorf("a file that is not a pointer says nothing: %v", err)
	}
}
