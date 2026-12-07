package tui

import (
	"reflect"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/juanvs23/Keel-core/internal/manifest"
	"github.com/juanvs23/Keel-core/internal/plan"
)

func comps() []manifest.Component {
	return []manifest.Component{
		{ID: "a-skill", Name: "A skill"},
		{ID: "voice", Name: "Voice", Options: []manifest.Option{
			{Key: "name", Label: "Name", Type: "text", Default: ""},
			{Key: "humor", Label: "Humor", Type: "choice", Choices: []string{"nada", "ligero", "notable"}, Default: "ligero"},
		}},
		{ID: "zcore", Name: "Core", Required: true},
	}
}

func key(code rune, text string) tea.KeyPressMsg { return tea.KeyPressMsg{Code: code, Text: text} }

var (
	down  = key(tea.KeyDown, "")
	right = key(tea.KeyRight, "")
	left  = key(tea.KeyLeft, "")
	enter = key(tea.KeyEnter, "")
	space = key(tea.KeySpace, " ")
	esc   = key(tea.KeyEscape, "")
	back  = key(tea.KeyBackspace, "")
)

func press(m Model, keys ...tea.KeyPressMsg) Model {
	for _, k := range keys {
		next, _ := m.Update(k)
		m = next.(Model)
	}
	return m
}

func typed(s string) []tea.KeyPressMsg {
	var out []tea.KeyPressMsg
	for _, r := range s {
		out = append(out, key(r, string(r)))
	}
	return out
}

func TestARequiredComponentCannotBeToggledOff(t *testing.T) {
	m := press(New(comps()), down, down, space)
	if !m.selected["zcore"] {
		t.Fatal("required component was deselected")
	}
}

// The operator interface and the non-interactive one must give the same plan.
func TestTheTUIAndPlanBuildAgree(t *testing.T) {
	m := press(New(comps()), down, space, enter) // pick voice, continue
	m = press(m, typed("Jarvis")...)             // name
	m = press(m, down, right)                    // humor: ligero -> notable
	m = press(m, enter, enter)                   // confirm, write
	got, ok := m.Plan()
	if !ok {
		t.Fatal("no plan")
	}
	want, err := plan.Build(comps(), []string{"voice"}, map[string]string{"voice.name": "Jarvis", "voice.humor": "notable"})
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("tui %+v\nbuild %+v (%v)", got, want, err)
	}
}

func TestWithoutOptionsItGoesStraightToConfirm(t *testing.T) {
	m := press(New(comps()), enter)
	if m.step != stepConfirm {
		t.Fatalf("step %v", m.step)
	}
	p, ok := press(m, enter).Plan()
	if !ok || !reflect.DeepEqual(p.Components, []string{"zcore"}) {
		t.Fatalf("got %+v, %v", p, ok)
	}
}

func TestChoicesWrapAndTextEdits(t *testing.T) {
	m := press(New(comps()), down, space, enter)
	m = press(m, typed("ab")...)
	m = press(m, back)
	if m.values["voice.name"] != "a" {
		t.Fatalf("name %q", m.values["voice.name"])
	}
	m = press(m, down, right, right)
	if m.values["voice.humor"] != "nada" { // ligero -> notable -> nada
		t.Fatalf("humor %q", m.values["voice.humor"])
	}
	if m = press(m, left); m.values["voice.humor"] != "notable" {
		t.Fatalf("humor %q", m.values["voice.humor"])
	}
}

func TestTypingAQuitKeyInATextFieldDoesNotQuit(t *testing.T) {
	m := press(New(comps()), down, space, enter)
	m = press(m, typed("qj")...)
	if m.Cancelled() || m.values["voice.name"] != "qj" {
		t.Fatalf("cancelled=%v name=%q", m.Cancelled(), m.values["voice.name"])
	}
}

func TestLeavingWithoutConfirmingWritesNoPlan(t *testing.T) {
	for name, keys := range map[string][]tea.KeyPressMsg{
		"esc":    {esc},
		"ctrl+c": {tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}},
	} {
		t.Run(name, func(t *testing.T) {
			m := press(New(comps()), keys...)
			if _, ok := m.Plan(); ok || !m.Cancelled() {
				t.Fatal("must be cancelled with no plan")
			}
		})
	}
}

func TestGoingBackKeepsWhatWasTyped(t *testing.T) {
	m := press(New(comps()), down, space, enter)
	m = press(m, typed("Ana")...)
	m = press(m, esc, enter) // back to the list, forward again
	if m.step != stepOptions || m.values["voice.name"] != "Ana" {
		t.Fatalf("step %v name %q", m.step, m.values["voice.name"])
	}
}
