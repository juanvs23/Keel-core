// Command keel is the Keel-core installer. This is the skeleton of P2.16: it
// diagnoses and builds plans; it does not apply them yet, and the command name
// is provisional.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/term"

	"github.com/juanvs23/Keel-core/internal/doctor"
	"github.com/juanvs23/Keel-core/internal/manifest"
	"github.com/juanvs23/Keel-core/internal/plan"
	"github.com/juanvs23/Keel-core/internal/tui"
)

// Exit codes, as proposed in docs/cli-contract.md.
const (
	exitOK       = 0
	exitFailed   = 1 // doctor found something that blocks
	exitUsage    = 2
	exitNotSaved = 3 // the operator left without confirming a plan
)

const usage = `keel: the Keel-core installer (skeleton, provisional name)

Usage:
  keel doctor [--root DIR] [--components DIR] [--json]
  keel plan   [--root DIR] [--components DIR] [--component ID]... [--set ID.OPTION=VALUE]... [--out FILE]
  keel tui    [--root DIR] [--components DIR] [--out FILE]

doctor reads and reports; it changes nothing.
plan builds a plan without asking anything. tui builds the same plan interactively.
Neither applies it: installing is not implemented yet.
`

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

type multi []string

func (m *multi) String() string     { return strings.Join(*m, ",") }
func (m *multi) Set(v string) error { *m = append(*m, v); return nil }

type common struct{ root, components string }

func (c *common) bind(fs *flag.FlagSet) {
	fs.StringVar(&c.root, "root", ".", "repository root; sources are checked under it")
	fs.StringVar(&c.components, "components", "", "directory of manifests (default ROOT/components)")
}

func (c *common) dir() string {
	if c.components != "" {
		return c.components
	}
	return filepath.Join(c.root, "components")
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return exitUsage
	}
	switch args[0] {
	case "doctor":
		return runDoctor(args[1:], stdout, stderr)
	case "plan":
		return runPlan(args[1:], stdout, stderr)
	case "tui":
		return runTUI(args[1:], stdout, stderr)
	case "-h", "--help", "help":
		fmt.Fprint(stdout, usage)
		return exitOK
	}
	fmt.Fprintf(stderr, "keel: unknown command %q\n\n%s", args[0], usage)
	return exitUsage
}

func newFlags(name string, stderr io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	return fs
}

func runDoctor(args []string, stdout, stderr io.Writer) int {
	var c common
	fs := newFlags("doctor", stderr)
	c.bind(fs)
	asJSON := fs.Bool("json", false, "print the report as JSON")
	if fs.Parse(args) != nil {
		return exitUsage
	}
	rep, err := doctor.Run(c.root, c.dir())
	if err != nil {
		fmt.Fprintf(stderr, "keel: %v\n", err)
		return exitUsage
	}
	if rep.Findings == nil {
		rep.Findings = []doctor.Finding{}
	}
	if *asJSON {
		writeJSON(stdout, rep)
	} else {
		fmt.Fprintf(stdout, "checked %d components\n", rep.Checked)
		for _, f := range rep.Findings {
			where := f.Check
			if f.Component != "" {
				where += " [" + f.Component + "]"
			}
			fmt.Fprintf(stdout, "%s: %s: %s\n  remedy (%s): %s\n", f.Severity, where, f.Message, f.Remedy.Kind, f.Remedy.Text)
		}
		if len(rep.Findings) == 0 {
			fmt.Fprintln(stdout, "no findings")
		}
	}
	if !rep.Healthy() {
		return exitFailed
	}
	return exitOK
}

func loadComponents(c common, stderr io.Writer) ([]manifest.Component, bool) {
	res, err := manifest.Load(c.dir())
	if err != nil {
		fmt.Fprintf(stderr, "keel: %v\n", err)
		return nil, false
	}
	for _, p := range res.Problems {
		fmt.Fprintf(stderr, "keel: ignored manifest %s: %v\n", filepath.Base(p.File), p.Err)
	}
	if len(res.Components) == 0 {
		fmt.Fprintln(stderr, "keel: no usable component manifests; run keel doctor")
		return nil, false
	}
	return res.Components, true
}

func runPlan(args []string, stdout, stderr io.Writer) int {
	var c common
	var ids, sets multi
	fs := newFlags("plan", stderr)
	c.bind(fs)
	fs.Var(&ids, "component", "component to include (repeatable); required ones are always included")
	fs.Var(&sets, "set", "option as ID.OPTION=VALUE (repeatable)")
	out := fs.String("out", "", "write the plan to this file instead of stdout")
	if fs.Parse(args) != nil {
		return exitUsage
	}
	comps, ok := loadComponents(c, stderr)
	if !ok {
		return exitUsage
	}
	set := map[string]string{}
	for _, s := range sets {
		k, v, found := strings.Cut(s, "=")
		if !found {
			fmt.Fprintf(stderr, "keel: --set %q must be ID.OPTION=VALUE\n", s)
			return exitUsage
		}
		set[k] = v
	}
	p, err := plan.Build(comps, ids, set)
	if err != nil {
		fmt.Fprintf(stderr, "keel: %v\n", err)
		return exitUsage
	}
	return emit(p, *out, stdout, stderr)
}

func runTUI(args []string, stdout, stderr io.Writer) int {
	var c common
	fs := newFlags("tui", stderr)
	c.bind(fs)
	out := fs.String("out", "", "write the plan to this file instead of stdout")
	if fs.Parse(args) != nil {
		return exitUsage
	}
	if !term.IsTerminal(os.Stdin.Fd()) {
		fmt.Fprintln(stderr, "keel: tui needs a terminal; use keel plan without one")
		return exitUsage
	}
	comps, ok := loadComponents(c, stderr)
	if !ok {
		return exitUsage
	}
	final, err := tea.NewProgram(tui.New(comps)).Run()
	if err != nil {
		fmt.Fprintf(stderr, "keel: %v\n", err)
		return exitFailed
	}
	p, done := final.(tui.Model).Plan()
	if !done {
		fmt.Fprintln(stderr, "keel: cancelled, no plan written")
		return exitNotSaved
	}
	return emit(p, *out, stdout, stderr)
}

func emit(p plan.Plan, out string, stdout, stderr io.Writer) int {
	if out == "" {
		writeJSON(stdout, p)
		return exitOK
	}
	data, _ := json.MarshalIndent(p, "", "  ")
	if err := os.WriteFile(out, append(data, '\n'), 0o644); err != nil {
		fmt.Fprintf(stderr, "keel: %v\n", err)
		return exitFailed
	}
	fmt.Fprintf(stderr, "keel: plan written to %s\n", out)
	return exitOK
}

func writeJSON(w io.Writer, v any) {
	data, _ := json.MarshalIndent(v, "", "  ")
	fmt.Fprintf(w, "%s\n", data)
}
