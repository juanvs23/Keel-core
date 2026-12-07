// Package plan is the one thing the operator interface and the non-interactive
// interface both produce: which components, with which options.
package plan

import (
	"fmt"
	"slices"
	"strings"

	"github.com/juanvs23/Keel-core/internal/manifest"
)

// Plan lists the chosen components in manifest order and the option values of
// each component that has options.
type Plan struct {
	Components []string                     `json:"components"`
	Options    map[string]map[string]string `json:"options,omitempty"`
}

// Build validates a selection against the manifests. Required components are
// always included; options start at their defaults, and set ("component.key" to
// value) overrides them. It never guesses: an unknown name is an error.
func Build(comps []manifest.Component, selected []string, set map[string]string) (Plan, error) {
	byID := map[string]manifest.Component{}
	for _, c := range comps {
		byID[c.ID] = c
	}
	chosen := map[string]bool{}
	for _, id := range selected {
		if _, ok := byID[id]; !ok {
			return Plan{}, fmt.Errorf("unknown component %q", id)
		}
		chosen[id] = true
	}
	for _, c := range comps {
		if c.Required {
			chosen[c.ID] = true
		}
	}
	var p Plan
	for _, c := range comps {
		if !chosen[c.ID] {
			continue
		}
		p.Components = append(p.Components, c.ID)
		for _, o := range c.Options {
			if p.Options == nil {
				p.Options = map[string]map[string]string{}
			}
			if p.Options[c.ID] == nil {
				p.Options[c.ID] = map[string]string{}
			}
			p.Options[c.ID][o.Key] = o.Default
		}
	}
	keys := make([]string, 0, len(set))
	for k := range set {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		id, key, ok := strings.Cut(k, ".")
		if !ok {
			return Plan{}, fmt.Errorf("setting %q must be component.option", k)
		}
		c, known := byID[id]
		if !known {
			return Plan{}, fmt.Errorf("setting %q: unknown component %q", k, id)
		}
		if !chosen[id] {
			return Plan{}, fmt.Errorf("setting %q: component %q is not in the plan", k, id)
		}
		o, ok := c.Option(key)
		if !ok {
			return Plan{}, fmt.Errorf("setting %q: component %q has no option %q", k, id, key)
		}
		if o.Type == "choice" && !slices.Contains(o.Choices, set[k]) {
			return Plan{}, fmt.Errorf("setting %q: %q is not one of %v", k, set[k], o.Choices)
		}
		p.Options[id][key] = set[k]
	}
	return p, nil
}
