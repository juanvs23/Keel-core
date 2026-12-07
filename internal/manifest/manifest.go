// Package manifest loads component manifests: the data that says what Keel-core
// can install. Adding a component is adding a manifest, not changing code.
package manifest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var (
	Kinds      = []string{"core", "persona", "ledger", "skill", "mcp", "agent"}
	Harnesses  = []string{"claude-code", "codex", "opencode", "pi", "antigravity"}
	idPattern  = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
	keyPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_]*$`)
)

// Option is one setting the operator can choose for a component.
type Option struct {
	Key     string   `json:"key"`
	Label   string   `json:"label"`
	Type    string   `json:"type"` // "text" or "choice"
	Choices []string `json:"choices,omitempty"`
	Default string   `json:"default"`
	Help    string   `json:"help,omitempty"`
}

// Component is one installable piece.
type Component struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Kind        string   `json:"kind"`
	Required    bool     `json:"required,omitempty"`
	Harnesses   []string `json:"harnesses"`
	Sources     []string `json:"sources"`
	Options     []Option `json:"options,omitempty"`
}

// Problem is a manifest that could not be used, and why.
type Problem struct {
	File string
	Err  error
}

// Result is what a directory of manifests yields: the valid components, and a
// problem for every file that was not.
type Result struct {
	Components []Component
	Problems   []Problem
}

// Load reads every *.json file of dir, in name order. A bad manifest becomes a
// Problem and never hides the good ones; only an unreadable directory is an error.
func Load(dir string) (Result, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return Result{}, err
	}
	var res Result
	seen := map[string]string{}
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".json" {
			continue
		}
		file := filepath.Join(dir, e.Name())
		c, err := loadOne(file)
		if err == nil && seen[c.ID] != "" {
			err = fmt.Errorf("duplicate id %q, already used by %s", c.ID, seen[c.ID])
		}
		if err != nil {
			res.Problems = append(res.Problems, Problem{File: file, Err: err})
			continue
		}
		seen[c.ID] = e.Name()
		res.Components = append(res.Components, c)
	}
	return res, nil
}

func loadOne(file string) (Component, error) {
	raw, err := os.ReadFile(file)
	if err != nil {
		return Component{}, err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var c Component
	if err := dec.Decode(&c); err != nil {
		return Component{}, err
	}
	if dec.More() {
		return Component{}, fmt.Errorf("more than one JSON value")
	}
	if want := strings.TrimSuffix(filepath.Base(file), ".json"); c.ID != want {
		return Component{}, fmt.Errorf("id %q must match the file name %q", c.ID, want)
	}
	return c, c.Validate()
}

// Validate checks a component on its own.
func (c Component) Validate() error {
	if !idPattern.MatchString(c.ID) {
		return fmt.Errorf("id %q must be lowercase letters, digits and hyphens", c.ID)
	}
	if strings.TrimSpace(c.Name) == "" {
		return fmt.Errorf("name is empty")
	}
	if !slices.Contains(Kinds, c.Kind) {
		return fmt.Errorf("kind %q is not one of %v", c.Kind, Kinds)
	}
	if len(c.Harnesses) == 0 {
		return fmt.Errorf("harnesses is empty")
	}
	for _, h := range c.Harnesses {
		if !slices.Contains(Harnesses, h) {
			return fmt.Errorf("harness %q is not one of %v", h, Harnesses)
		}
	}
	for _, s := range c.Sources {
		if s == "" || path.IsAbs(s) || strings.Contains(s, `\`) || path.Clean(s) != s || strings.HasPrefix(s, "..") {
			return fmt.Errorf("source %q must be a clean relative path inside the repository, with forward slashes", s)
		}
	}
	keys := map[string]bool{}
	for _, o := range c.Options {
		if !keyPattern.MatchString(o.Key) {
			return fmt.Errorf("option key %q must be lowercase letters, digits and underscores", o.Key)
		}
		if keys[o.Key] {
			return fmt.Errorf("option %q is declared twice", o.Key)
		}
		keys[o.Key] = true
		switch o.Type {
		case "text":
			if len(o.Choices) != 0 {
				return fmt.Errorf("option %q is text and cannot have choices", o.Key)
			}
		case "choice":
			if len(o.Choices) == 0 || !slices.Contains(o.Choices, o.Default) {
				return fmt.Errorf("option %q needs choices that include its default %q", o.Key, o.Default)
			}
		default:
			return fmt.Errorf("option %q has type %q; use text or choice", o.Key, o.Type)
		}
	}
	return nil
}

// Option returns the option with the given key.
func (c Component) Option(key string) (Option, bool) {
	for _, o := range c.Options {
		if o.Key == key {
			return o, true
		}
	}
	return Option{}, false
}
