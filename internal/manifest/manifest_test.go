package manifest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const good = `{"id":"demo","name":"Demo","description":"d","kind":"skill","harnesses":["claude-code"],"sources":["a/b.md"]}`

func write(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func problemFor(t *testing.T, name, body string) string {
	t.Helper()
	dir := t.TempDir()
	write(t, dir, name, body)
	res, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Components) != 0 || len(res.Problems) != 1 {
		t.Fatalf("want one problem and no component, got %+v", res)
	}
	return res.Problems[0].Err.Error()
}

func TestAValidManifestLoads(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "demo.json", good)
	res, err := Load(dir)
	if err != nil || len(res.Problems) != 0 || len(res.Components) != 1 || res.Components[0].ID != "demo" {
		t.Fatalf("got %+v, %v", res, err)
	}
}

func TestABadManifestNeverHidesAGoodOne(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "demo.json", good)
	write(t, dir, "broken.json", `{not json`)
	res, _ := Load(dir)
	if len(res.Components) != 1 || len(res.Problems) != 1 {
		t.Fatalf("got %+v", res)
	}
}

func TestRejections(t *testing.T) {
	cases := map[string]struct{ file, body, want string }{
		"unknown field":      {"demo.json", strings.Replace(good, `"kind"`, `"extra":1,"kind"`, 1), "unknown field"},
		"id differs by file": {"other.json", good, "must match the file name"},
		"bad kind":           {"demo.json", strings.Replace(good, `"skill"`, `"toy"`, 1), "kind"},
		"bad harness":        {"demo.json", strings.Replace(good, `"claude-code"`, `"emacs"`, 1), "harness"},
		"no harness":         {"demo.json", strings.Replace(good, `["claude-code"]`, `[]`, 1), "harnesses is empty"},
		"source escapes":     {"demo.json", strings.Replace(good, `a/b.md`, `../x`, 1), "relative path"},
		"source absolute":    {"demo.json", strings.Replace(good, `a/b.md`, `/etc/passwd`, 1), "relative path"},
		"source backslash":   {"demo.json", strings.Replace(good, `a/b.md`, `a\\b.md`, 1), "relative path"},
		"two values":         {"demo.json", good + good, "more than one"},
		"choice default off": {"demo.json", strings.Replace(good, `"sources"`, `"options":[{"key":"k","label":"K","type":"choice","choices":["a"],"default":"z"}],"sources"`, 1), "default"},
		"text with choices":  {"demo.json", strings.Replace(good, `"sources"`, `"options":[{"key":"k","label":"K","type":"text","choices":["a"],"default":""}],"sources"`, 1), "cannot have choices"},
		"unknown option":     {"demo.json", strings.Replace(good, `"sources"`, `"options":[{"key":"k","label":"K","type":"slider","default":""}],"sources"`, 1), "type"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if got := problemFor(t, c.file, c.body); !strings.Contains(got, c.want) {
				t.Fatalf("error %q does not mention %q", got, c.want)
			}
		})
	}
}

func TestAnUnreadableDirectoryIsAnError(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("want an error")
	}
}
