// Package tui is the interactive way to build a plan: pick components, set their
// options, confirm. It only produces a plan; applying it is not its job.
package tui

import (
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/juanvs23/Keel-core/internal/manifest"
	"github.com/juanvs23/Keel-core/internal/plan"
)

type step int

const (
	stepComponents step = iota
	stepOptions
	stepConfirm
	stepDone
)

type field struct {
	comp string
	opt  manifest.Option
}

func (f field) key() string { return f.comp + "." + f.opt.Key }

// Model is the Bubble Tea model. It is a value type: Update returns a new one.
type Model struct {
	comps     []manifest.Component
	step      step
	cursor    int
	selected  map[string]bool
	fields    []field
	values    map[string]string
	fcursor   int
	result    *plan.Plan
	err       error
	cancelled bool
}

// New starts on the component list with the required components already chosen.
func New(comps []manifest.Component) Model {
	sel := map[string]bool{}
	for _, c := range comps {
		if c.Required {
			sel[c.ID] = true
		}
	}
	return Model{comps: comps, selected: sel, values: map[string]string{}}
}

// Plan returns the finished plan, or false when the operator did not finish.
func (m Model) Plan() (plan.Plan, bool) {
	if m.result == nil {
		return plan.Plan{}, false
	}
	return *m.result, true
}

// Cancelled is true when the operator left without confirming.
func (m Model) Cancelled() bool { return m.cancelled }

func (m Model) Init() tea.Cmd { return nil }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	k, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return m, nil
	}
	if k.String() == "ctrl+c" {
		m.cancelled = true
		return m, tea.Quit
	}
	switch m.step {
	case stepComponents:
		return m.updateComponents(k)
	case stepOptions:
		return m.updateOptions(k)
	case stepConfirm:
		return m.updateConfirm(k)
	}
	return m, nil
}

func (m Model) updateComponents(k tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch k.String() {
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.comps)-1 {
			m.cursor++
		}
	case "space", " ":
		c := m.comps[m.cursor]
		if !c.Required {
			m.selected[c.ID] = !m.selected[c.ID]
		}
	case "enter":
		m.fields = m.fields[:0:0]
		for _, c := range m.comps {
			if !m.selected[c.ID] {
				continue
			}
			for _, o := range c.Options {
				f := field{comp: c.ID, opt: o}
				if _, set := m.values[f.key()]; !set {
					m.values[f.key()] = o.Default
				}
				m.fields = append(m.fields, f)
			}
		}
		m.fcursor = 0
		m.step = stepConfirm
		if len(m.fields) > 0 {
			m.step = stepOptions
		}
	case "esc", "q":
		m.cancelled = true
		return m, tea.Quit
	}
	return m, nil
}

func (m Model) updateOptions(k tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	f := m.fields[m.fcursor]
	switch k.String() {
	case "up", "shift+tab":
		if m.fcursor > 0 {
			m.fcursor--
		}
	case "down", "tab":
		if m.fcursor < len(m.fields)-1 {
			m.fcursor++
		}
	case "left", "right":
		if f.opt.Type == "choice" {
			i := slices.Index(f.opt.Choices, m.values[f.key()])
			n := len(f.opt.Choices)
			if k.String() == "left" {
				i = (i - 1 + n) % n
			} else {
				i = (i + 1) % n
			}
			m.values[f.key()] = f.opt.Choices[i]
		}
	case "backspace":
		if f.opt.Type == "text" {
			r := []rune(m.values[f.key()])
			if len(r) > 0 {
				m.values[f.key()] = string(r[:len(r)-1])
			}
		}
	case "enter":
		m.step = stepConfirm
	case "esc":
		m.step = stepComponents
	default:
		if t := k.Key().Text; t != "" && f.opt.Type == "text" {
			m.values[f.key()] += t
		}
	}
	return m, nil
}

func (m Model) updateConfirm(k tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch k.String() {
	case "enter":
		var ids []string
		for _, c := range m.comps {
			if m.selected[c.ID] {
				ids = append(ids, c.ID)
			}
		}
		set := map[string]string{}
		for _, f := range m.fields {
			set[f.key()] = m.values[f.key()]
		}
		p, err := plan.Build(m.comps, ids, set)
		if err != nil {
			m.err = err
			return m, nil
		}
		m.result, m.err, m.step = &p, nil, stepDone
		return m, tea.Quit
	case "esc":
		m.err = nil
		m.step = stepComponents
		if len(m.fields) > 0 {
			m.step = stepOptions
		}
	}
	return m, nil
}

func (m Model) View() tea.View {
	var b strings.Builder
	switch m.step {
	case stepComponents:
		b.WriteString("Keel-core: choose what to install\n\n")
		for i, c := range m.comps {
			cur, box := " ", "[ ]"
			if i == m.cursor {
				cur = ">"
			}
			if m.selected[c.ID] {
				box = "[x]"
			}
			tag := ""
			if c.Required {
				tag = " (required)"
			}
			fmt.Fprintf(&b, "%s %s %s%s\n    %s\n", cur, box, c.Name, tag, c.Description)
		}
		b.WriteString("\nup/down move, space toggles, enter continues, esc cancels\n")
	case stepOptions:
		b.WriteString("Options\n")
		last := ""
		for i, f := range m.fields {
			if f.comp != last {
				last = f.comp
				fmt.Fprintf(&b, "\n%s\n", f.comp)
			}
			cur := " "
			if i == m.fcursor {
				cur = ">"
			}
			val := m.values[f.key()]
			if f.opt.Type == "choice" {
				val = "< " + val + " >"
			} else if i == m.fcursor {
				val += "_"
			}
			fmt.Fprintf(&b, "%s %s: %s\n", cur, f.opt.Label, val)
			if i == m.fcursor && f.opt.Help != "" {
				fmt.Fprintf(&b, "    %s\n", f.opt.Help)
			}
		}
		b.WriteString("\nup/down move, left/right change a choice, type to edit text, enter continues, esc goes back\n")
	case stepConfirm:
		b.WriteString("This plan will be written. Nothing is installed.\n\n")
		for _, c := range m.comps {
			if !m.selected[c.ID] {
				continue
			}
			fmt.Fprintf(&b, "- %s\n", c.ID)
			for _, f := range m.fields {
				if f.comp == c.ID {
					fmt.Fprintf(&b, "    %s = %q\n", f.opt.Key, m.values[f.key()])
				}
			}
		}
		if m.err != nil {
			fmt.Fprintf(&b, "\nerror: %v\n", m.err)
		}
		b.WriteString("\nenter writes the plan, esc goes back, ctrl+c cancels\n")
	}
	return tea.NewView(b.String())
}
