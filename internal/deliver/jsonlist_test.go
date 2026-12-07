package deliver

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func jsonFile(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "opencode.json")
	if err := os.WriteFile(p, []byte(body), 0o640); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestAddKeepsKeyOrderAndEveryOtherValue(t *testing.T) {
	src := `{"$schema":"https://x/config.json","provider":{"b":1,"a":[1,2,{"z":null}]},"big":12345678901234567890,"instructions":["a.md"],"theme":"dark"}`
	p := jsonFile(t, src)
	changed, err := AddToList(p, "instructions", "~/k.md")
	if err != nil || !changed {
		t.Fatalf("%v %v", changed, err)
	}
	got, _ := os.ReadFile(p)
	s := string(got)
	order := []string{`"$schema"`, `"provider"`, `"big"`, `"instructions"`, `"theme"`}
	last := -1
	for _, k := range order {
		i := strings.Index(s, k)
		if i < last {
			t.Fatalf("key order changed at %s:\n%s", k, s)
		}
		last = i
	}
	for _, must := range []string{`12345678901234567890`, `"~/k.md"`, `"a.md"`, `null`} {
		if !strings.Contains(s, must) {
			t.Fatalf("lost %s:\n%s", must, s)
		}
	}
	if has, _ := HasInList(p, "instructions", "~/k.md"); !has {
		t.Fatal("not found after add")
	}
	if fi, _ := os.Stat(p); fi.Mode().Perm() != 0o640 {
		t.Fatalf("mode %v", fi.Mode().Perm())
	}
}

func TestAddCreatesTheFileAndTheList(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sub", "opencode.json")
	if c, err := AddToList(p, "instructions", "x"); !c || err != nil {
		t.Fatalf("%v %v", c, err)
	}
	if b, _ := os.ReadFile(p); !strings.Contains(string(b), `"instructions": [`) {
		t.Fatalf("%s", b)
	}
	p2 := jsonFile(t, `{"theme":"dark"}`)
	AddToList(p2, "instructions", "x")
	if b, _ := os.ReadFile(p2); !strings.Contains(string(b), `"theme": "dark"`) || !strings.Contains(string(b), `"x"`) {
		t.Fatalf("%s", b)
	}
	p3 := jsonFile(t, "")
	if c, err := AddToList(p3, "instructions", "x"); !c || err != nil {
		t.Fatalf("an empty file is a new config: %v %v", c, err)
	}
}

func TestAddTwiceChangesNothing(t *testing.T) {
	p := jsonFile(t, `{"instructions":["x"]}`)
	before, _ := os.ReadFile(p)
	if c, err := AddToList(p, "instructions", "x"); c || err != nil {
		t.Fatalf("%v %v", c, err)
	}
	if after, _ := os.ReadFile(p); string(after) != string(before) {
		t.Fatal("a no-op wrote the file")
	}
}

func TestANonStrictFileIsRefusedAndUntouched(t *testing.T) {
	for _, body := range []string{"{\n // a comment\n \"a\": 1\n}", `{"a":1,}`, `[1]`, `{"a":1} trailing`, `{"instructions":"x"}`} {
		p := jsonFile(t, body)
		if _, err := AddToList(p, "instructions", "k"); err == nil {
			t.Errorf("%q must be refused", body)
		}
		if got, _ := os.ReadFile(p); string(got) != body {
			t.Errorf("%q was written", body)
		}
	}
}

func TestRemoveDropsOnlyOurEntryAndAnEmptiedList(t *testing.T) {
	p := jsonFile(t, `{"a":1,"instructions":["x","mine"]}`)
	if c, _ := RemoveFromList(p, "instructions", "x"); !c {
		t.Fatal("not removed")
	}
	if b, _ := os.ReadFile(p); !strings.Contains(string(b), `"mine"`) || strings.Contains(string(b), `"x"`) {
		t.Fatalf("%s", b)
	}
	RemoveFromList(p, "instructions", "mine")
	if b, _ := os.ReadFile(p); strings.Contains(string(b), "instructions") || !strings.Contains(string(b), `"a": 1`) {
		t.Fatalf("an emptied list goes, the rest stays: %s", b)
	}
	if c, err := RemoveFromList(p, "instructions", "none"); c || err != nil {
		t.Fatal("nothing to remove must write nothing")
	}
	if c, err := RemoveFromList(filepath.Join(t.TempDir(), "none.json"), "instructions", "x"); c || err != nil {
		t.Fatal("a missing file is not an error")
	}
}

func TestRemoveLine(t *testing.T) {
	p := target(t, "mine\n\n@[keel-core](~/k.md)\n")
	if c, err := RemoveLine(p, "@[keel-core](~/k.md)"); !c || err != nil {
		t.Fatalf("%v %v", c, err)
	}
	if got, _ := os.ReadFile(p); string(got) != "mine\n" {
		t.Fatalf("%q", got)
	}
}
