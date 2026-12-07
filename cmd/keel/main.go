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
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/term"

	"github.com/juanvs23/Keel-core/internal/backup"
	"github.com/juanvs23/Keel-core/internal/doctor"
	"github.com/juanvs23/Keel-core/internal/harness"
	"github.com/juanvs23/Keel-core/internal/install"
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
  keel doctor [--root DIR] [--components DIR] [--state-dir DIR] [--live-dir DIR] [--fix [--yes]] [--json]
  keel plan   [--root DIR] [--components DIR] [--component ID]... [--set ID.OPTION=VALUE]... [--out FILE]
  keel tui    [--root DIR] [--components DIR] [--out FILE]
  keel harnesses [--json]
  keel install [--root DIR] [--components DIR] [--component ID]... [--only HARNESS,...] [--dry-run] [--state-dir DIR] [--live-dir DIR] [--new-live] [--json]
  keel uninstall [same flags as install]
  keel sync [--only HARNESS,...] [--dry-run] [--state-dir DIR] [--live-dir DIR] [--new-live] [--json]
  keel restore (--list | latest | ID) [--state-dir DIR] [--dry-run] [--json]

doctor reads and reports; it changes nothing.
restore --list and --dry-run change nothing; restore latest or ID puts the files of a backup back
(after saving the current state, so the restore can itself be undone).
plan builds a plan without asking anything. tui builds the same plan interactively.
Neither applies it. install delivers the always-on set (core rules, persona, ledger) to the detected
harnesses, in one backup operation (keel restore latest undoes it); --dry-run changes nothing.
sync refreshes the copies Codex and Pi hold, from the installed hub and the live files (no --root: it
does not need the repository). uninstall removes only what install recorded; the live persona and ledger are never removed.
`

// systemEnv is the machine the commands look at; tests replace it so that none
// of them reads the real one.
var systemEnv = harness.System

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

type multi []string

func (m *multi) String() string     { return strings.Join(*m, ",") }
func (m *multi) Set(v string) error { *m = append(*m, v); return nil }

type common struct{ root, components string }

func (c *common) bind(fs *flag.FlagSet) {
	fs.StringVar(&c.root, "root", ".", "repository root; sources are checked under it")
	fs.StringVar(&c.components, "components", "", "directory of manifests (default ROOT/components)")
}

// absRoot is the repository root as an absolute path. The default is ".", and a
// relative root never equals the absolute path an import line names, so every
// comparison against a harness file needs the absolute one.
func (c *common) absRoot() string {
	if r, err := filepath.Abs(c.root); err == nil {
		return r
	}
	return c.root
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
		return runDoctor(args[1:], stdout, stderr, systemEnv)
	case "plan":
		return runPlan(args[1:], stdout, stderr)
	case "tui":
		return runTUI(args[1:], stdout, stderr)
	case "install":
		return runInstall(args[1:], stdout, stderr, systemEnv)
	case "uninstall":
		return runUninstall(args[1:], stdout, stderr, systemEnv)
	case "sync":
		return runSync(args[1:], stdout, stderr, systemEnv)
	case "harnesses":
		return runHarnesses(args[1:], stdout, stderr, systemEnv)
	case "restore":
		return runRestore(args[1:], stdout, stderr)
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

// diagnose is everything doctor checks, in one report.
func diagnose(c common, stateDir, liveDir string, system func() (harness.Env, error)) (doctor.Report, error) {
	rep, err := doctor.Run(c.root, c.dir())
	if err != nil {
		return rep, err
	}
	if stateDir != "" {
		rep.Findings = append(rep.Findings, doctor.Backups(stateDir)...)
		rep.Findings = append(rep.Findings, installationFindings(c, stateDir, liveDir, system)...)
	}
	if rep.Findings == nil {
		rep.Findings = []doctor.Finding{}
	}
	return rep, nil
}

// fixable is the list of repairs --fix may run: a command a finding names is
// run only when it is here, so a remedy text can never make doctor execute
// something it was not built to.
var fixable = map[string]bool{"keel install": true}

// repairable says whether --fix may run a finding's remedy: it must be a
// command, and one on the list.
func repairable(f doctor.Finding) bool { return f.Remedy.Kind == "command" && fixable[f.Remedy.Text] }

func runDoctor(args []string, stdout, stderr io.Writer, system func() (harness.Env, error)) int {
	var c common
	fs := newFlags("doctor", stderr)
	c.bind(fs)
	asJSON := fs.Bool("json", false, "print the report as JSON")
	fix := fs.Bool("fix", false, "run the repairs the findings name (today: keel install), with a backup, then check again; shows the plan and asks first")
	yes := fs.Bool("yes", false, "with --fix: do not ask; for a model or a script")
	stateDir := fs.String("state-dir", "", "state directory whose backups and record are checked (default as for restore)")
	liveDir := fs.String("live-dir", "", "where the live persona and ledger are (default KEEL_LIVE_DIR, else ~/.config/keel-core)")
	if fs.Parse(args) != nil {
		return exitUsage
	}
	dir := *stateDir
	if dir == "" {
		dir, _ = backup.DefaultStateDir()
	}
	rep, err := diagnose(c, dir, *liveDir, system)
	if err != nil {
		fmt.Fprintf(stderr, "keel: %v\n", err)
		return exitUsage
	}
	if *fix {
		// The plan comes first: what would run, and for which findings.
		var plan []string
		seen := map[string]bool{}
		for _, f := range rep.Findings {
			if repairable(f) && !seen[f.Remedy.Text] {
				seen[f.Remedy.Text] = true
				plan = append(plan, f.Remedy.Text)
			}
		}
		if len(plan) > 0 {
			fmt.Fprintf(stderr, "repair plan: %s (changes the harness files, with a backup; keel restore latest undoes it)\n", strings.Join(plan, ", "))
			if !*yes {
				if !term.IsTerminal(os.Stdin.Fd()) {
					fmt.Fprintln(stderr, "keel: not confirmed; run again with --yes to apply the plan without a terminal")
					return exitNotSaved
				}
				fmt.Fprint(stderr, "run it? [y/N] ")
				var answer string
				fmt.Fscanln(os.Stdin, &answer)
				if a := strings.ToLower(strings.TrimSpace(answer)); a != "y" && a != "yes" {
					fmt.Fprintln(stderr, "keel: not confirmed, nothing changed")
					return exitNotSaved
				}
			}
		}
		var applied []string
		done := map[string]bool{}
		for _, f := range rep.Findings {
			if f.Remedy.Kind != "command" || done[f.Remedy.Text] {
				continue
			}
			done[f.Remedy.Text] = true
			if !repairable(f) {
				fmt.Fprintf(stderr, "keel: not run, %q is not a repair doctor knows\n", f.Remedy.Text)
				continue
			}
			opts, ok := installOptions(c, dir, *liveDir, system)
			if !ok {
				fmt.Fprintln(stderr, "keel: cannot repair, no supported harness detected")
				continue
			}
			if _, err := install.Run(opts, backup.Open(dir)); err != nil {
				fmt.Fprintf(stderr, "keel: %s failed and was undone: %v\n", f.Remedy.Text, err)
				continue
			}
			applied = append(applied, f.Remedy.Text)
		}
		if rep, err = diagnose(c, dir, *liveDir, system); err != nil {
			fmt.Fprintf(stderr, "keel: %v\n", err)
			return exitUsage
		}
		rep.Applied = applied
	}
	if *asJSON {
		writeJSON(stdout, rep)
	} else {
		for _, a := range rep.Applied {
			fmt.Fprintf(stdout, "ran: %s (keel restore latest undoes it)\n", a)
		}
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

// installOptions is what install needs, from the manifests and the detected
// harnesses; false when there is no harness to deliver to.
func installOptions(c common, stateDir, liveDir string, system func() (harness.Env, error)) (install.Options, bool) {
	res, err := manifest.Load(c.dir())
	if err != nil {
		return install.Options{}, false
	}
	env, err := system()
	if err != nil {
		return install.Options{}, false
	}
	if liveDir == "" {
		liveDir = install.DefaultLiveDir(env)
	}
	var hs []harness.Info
	for _, h := range harness.Detect(env) {
		if h.Detected {
			hs = append(hs, h)
		}
	}
	return install.Options{Root: c.absRoot(), Components: res.Components, Harnesses: hs, LiveDir: liveDir, StateDir: stateDir, Home: env.Home}, len(hs) > 0
}

// installationFindings checks what the installer left in the detected
// harnesses. A harness file that cannot even be read for the check (a begin
// marker with no end, say) is itself a finding.
func installationFindings(c common, stateDir, liveDir string, system func() (harness.Env, error)) []doctor.Finding {
	opts, _ := installOptions(c, stateDir, liveDir, system)
	found, err := doctor.Installation(opts)
	if err != nil {
		found = append(found, doctor.Finding{Check: "installation-unreadable", Severity: doctor.Blocking,
			Message: err.Error(), Remedy: doctor.Remedy{Kind: "manual", Text: "Fix the file the message names, then run keel doctor again."}})
	}
	return found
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

// job is what install and uninstall resolve from their flags.
type job struct {
	opts  install.Options
	store backup.Store
	json  bool
}

func prepare(name string, args []string, stderr io.Writer, system func() (harness.Env, error)) (job, bool, int) {
	var c common
	var ids multi
	fs := newFlags(name, stderr)
	c.bind(fs)
	fs.Var(&ids, "component", "component to act on (repeatable); default: every component of the always-on set")
	only := fs.String("only", "", "comma-separated harnesses: claude-code,codex,opencode,pi,antigravity")
	dry := fs.Bool("dry-run", false, "say what would change and change nothing")
	stateDir := fs.String("state-dir", "", "state directory (default as for restore)")
	liveDir := fs.String("live-dir", "", "where the live persona and ledger are (default KEEL_LIVE_DIR, else ~/.config/keel-core)")
	newLive := fs.Bool("new-live", false, "create a live persona or ledger from its template even if the earlier install read one with content elsewhere")
	asJSON := fs.Bool("json", false, "print the result as JSON")
	if fs.Parse(args) != nil || fs.NArg() != 0 {
		return job{}, false, exitUsage
	}
	fail := func(code int, format string, a ...any) (job, bool, int) {
		fmt.Fprintf(stderr, "keel: "+format+"\n", a...)
		return job{}, false, code
	}
	comps, ok := loadComponents(c, stderr)
	if !ok {
		return job{}, false, exitUsage
	}
	if len(ids) == 0 {
		for _, comp := range comps {
			if install.Delivers(comp) {
				ids = append(ids, comp.ID)
			}
		}
	}
	p, err := plan.Build(comps, ids, nil)
	if err != nil {
		return fail(exitUsage, "%v", err)
	}
	var chosen []manifest.Component
	for _, comp := range comps {
		if slices.Contains(p.Components, comp.ID) {
			chosen = append(chosen, comp)
		}
	}
	env, err := system()
	if err != nil {
		return fail(exitFailed, "%v", err)
	}
	want := map[string]bool{}
	for _, h := range strings.Split(*only, ",") {
		if h = strings.TrimSpace(h); h != "" {
			if !slices.Contains(manifest.Harnesses, h) {
				return fail(exitUsage, "--only %q is not one of %v", h, manifest.Harnesses)
			}
			want[h] = true
		}
	}
	var hs []harness.Info
	for _, h := range harness.Detect(env) {
		if h.Detected && (len(want) == 0 || want[h.ID]) {
			hs = append(hs, h)
		}
	}
	if len(hs) == 0 {
		return fail(exitFailed, "no supported harness detected (see keel harnesses); nothing to do")
	}
	state := *stateDir
	if state == "" {
		if state, err = backup.DefaultStateDir(); err != nil {
			return fail(exitFailed, "%v", err)
		}
	}
	live := *liveDir
	if live == "" {
		live = install.DefaultLiveDir(env)
	}
	return job{
		opts: install.Options{
			Root: c.absRoot(), Components: chosen, Harnesses: hs, LiveDir: live, StateDir: state, Home: env.Home, DryRun: *dry, NewLive: *newLive,
		},
		store: backup.Open(state),
		json:  *asJSON,
	}, true, exitOK
}

func report(asJSON bool, rows []install.Row, err error, stdout, stderr io.Writer) int {
	if asJSON {
		if rows == nil {
			rows = []install.Row{}
		}
		writeJSON(stdout, rows)
	} else {
		for _, r := range rows {
			fmt.Fprintf(stdout, "  %-12s %-10s %-13s %s\n", r.Harness, r.Item, r.Status, r.Detail)
		}
	}
	if err != nil {
		fmt.Fprintf(stderr, "keel: %v\n", err)
		return exitFailed
	}
	return exitOK
}

func runInstall(args []string, stdout, stderr io.Writer, system func() (harness.Env, error)) int {
	j, ok, code := prepare("install", args, stderr, system)
	if !ok {
		return code
	}
	rows, err := install.Run(j.opts, j.store)
	return report(j.json, rows, err, stdout, stderr)
}

func runSync(args []string, stdout, stderr io.Writer, system func() (harness.Env, error)) int {
	fs := newFlags("sync", stderr)
	only := fs.String("only", "", "comma-separated harnesses: claude-code,codex,opencode,pi,antigravity")
	dry := fs.Bool("dry-run", false, "say what would change and change nothing")
	stateDir := fs.String("state-dir", "", "state directory (default as for restore)")
	liveDir := fs.String("live-dir", "", "where the hub and the live files are (default KEEL_LIVE_DIR, else ~/.config/keel-core)")
	asJSON := fs.Bool("json", false, "print the result as JSON")
	if fs.Parse(args) != nil || fs.NArg() != 0 {
		return exitUsage
	}
	env, err := system()
	if err != nil {
		fmt.Fprintf(stderr, "keel: %v\n", err)
		return exitFailed
	}
	want := map[string]bool{}
	for _, h := range strings.Split(*only, ",") {
		if h = strings.TrimSpace(h); h != "" {
			if !slices.Contains(manifest.Harnesses, h) {
				fmt.Fprintf(stderr, "keel: --only %q is not one of %v\n", h, manifest.Harnesses)
				return exitUsage
			}
			want[h] = true
		}
	}
	var hs []harness.Info
	for _, h := range harness.Detect(env) {
		if h.Detected && (len(want) == 0 || want[h.ID]) {
			hs = append(hs, h)
		}
	}
	if len(hs) == 0 {
		fmt.Fprintln(stderr, "keel: no supported harness detected (see keel harnesses); nothing to do")
		return exitFailed
	}
	state := *stateDir
	if state == "" {
		if state, err = backup.DefaultStateDir(); err != nil {
			fmt.Fprintf(stderr, "keel: %v\n", err)
			return exitFailed
		}
	}
	live := *liveDir
	if live == "" {
		live = install.DefaultLiveDir(env)
	}
	rows, err := install.Sync(install.Options{Harnesses: hs, LiveDir: live, StateDir: state, Home: env.Home, DryRun: *dry}, backup.Open(state))
	return report(*asJSON, rows, err, stdout, stderr)
}

func runUninstall(args []string, stdout, stderr io.Writer, system func() (harness.Env, error)) int {
	j, ok, code := prepare("uninstall", args, stderr, system)
	if !ok {
		return code
	}
	rows, err := install.Uninstall(j.opts, j.store)
	return report(j.json, rows, err, stdout, stderr)
}

func runHarnesses(args []string, stdout, stderr io.Writer, system func() (harness.Env, error)) int {
	fs := newFlags("harnesses", stderr)
	asJSON := fs.Bool("json", false, "print the result as JSON")
	if fs.Parse(args) != nil || fs.NArg() != 0 {
		return exitUsage
	}
	env, err := system()
	if err != nil {
		fmt.Fprintf(stderr, "keel: %v\n", err)
		return exitFailed
	}
	infos := harness.Detect(env)
	if *asJSON {
		writeJSON(stdout, infos)
		return exitOK
	}
	for _, i := range infos {
		state := "not found"
		if i.Detected {
			state = "detected (" + i.Why + ")"
		}
		fmt.Fprintf(stdout, "%-12s %s\n  rules: %s\n  mcp:   %s\n", i.ID, state, i.Rules, i.MCP)
	}
	return exitOK
}

func runRestore(args []string, stdout, stderr io.Writer) int {
	fs := newFlags("restore", stderr)
	stateDir := fs.String("state-dir", "", "state directory (default KEEL_STATE_DIR, else the platform default)")
	list := fs.Bool("list", false, "list the backups, newest first")
	dry := fs.Bool("dry-run", false, "say what would change and change nothing")
	asJSON := fs.Bool("json", false, "print the result as JSON")
	// flags may follow the target: keel restore latest --dry-run
	var target []string
	rest := args
	for {
		if err := fs.Parse(rest); err != nil {
			return exitUsage
		}
		if fs.NArg() == 0 {
			break
		}
		target = append(target, fs.Arg(0))
		rest = fs.Args()[1:]
	}
	if *list && len(target) > 0 || !*list && len(target) != 1 {
		fmt.Fprintln(stderr, "keel: restore takes --list, or exactly one of: latest, a backup ID")
		return exitUsage
	}
	dir := *stateDir
	if dir == "" {
		d, err := backup.DefaultStateDir()
		if err != nil {
			fmt.Fprintf(stderr, "keel: %v\n", err)
			return exitFailed
		}
		dir = d
	}
	store := backup.Open(dir)

	if *list {
		snaps, bad := store.List()
		for _, b := range bad {
			fmt.Fprintf(stderr, "keel: ignored incomplete or damaged backup %s: %v\n", b.ID, b.Err)
		}
		if *asJSON {
			if snaps == nil {
				snaps = []backup.Snapshot{}
			}
			writeJSON(stdout, snaps)
			return exitOK
		}
		if len(snaps) == 0 {
			fmt.Fprintln(stdout, "no backups")
		}
		for _, sn := range snaps {
			fmt.Fprintf(stdout, "%s  %d files  %s\n", sn.ID, len(sn.Entries), sn.Reason)
		}
		return exitOK
	}

	id := target[0]
	if id == "latest" {
		sn, err := store.Latest()
		if err != nil {
			fmt.Fprintf(stderr, "keel: %v\n", err)
			return exitFailed
		}
		id = sn.ID
	}
	var res backup.Result
	var err error
	if *dry {
		res, err = store.Preview(id)
	} else {
		res, err = store.Restore(id)
	}
	if err != nil {
		fmt.Fprintf(stderr, "keel: %v\n", err)
		if res.Before != "" {
			fmt.Fprintf(stderr, "keel: the state before this restore is in backup %s\n", res.Before)
		}
		return exitFailed
	}
	if *asJSON {
		writeJSON(stdout, res)
		return exitOK
	}
	verb := "restored"
	if *dry {
		verb = "would be"
	}
	fmt.Fprintf(stdout, "backup %s\n", res.ID)
	for _, a := range res.Actions {
		fmt.Fprintf(stdout, "  %s: %s\n", a.Path, a.Op)
	}
	if !*dry {
		fmt.Fprintf(stdout, "%s; the state before is in backup %s (keel restore %s undoes this)\n", verb, res.Before, res.Before)
	} else {
		fmt.Fprintf(stdout, "dry run: nothing %s changed\n", verb)
	}
	return exitOK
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
