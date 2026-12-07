package install

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/juanvs23/Keel-core/internal/backup"
	"github.com/juanvs23/Keel-core/internal/deliver"
)

// Sync refreshes the copies of the hub that a harness with no include syntax
// holds (Codex and Pi). Those copies carry the persona and the ledger written
// into them, so what the agent writes to the live files reaches those harnesses
// only when the copy is rebuilt; the others read the live files themselves.
//
// It works from the installed hub and the live files, never from the repository,
// so the installed system does not depend on the clone. It adds no connection: a
// harness that holds no copy is skipped and said so, and `keel install` is what
// connects it. Every copy changes inside one backup operation.
func Sync(o Options, store backup.Store) ([]Row, error) {
	raw, err := os.ReadFile(o.HubPath())
	if err != nil {
		return nil, fmt.Errorf("no hub at %s: run keel install first (%w)", o.HubPath(), err)
	}
	flat, err := flatten(o, string(raw))
	if err != nil {
		return nil, err
	}
	kept, err := keepBeforeWriting(o)
	if err != nil {
		return nil, err
	}

	rows := kept
	var todo []string
	for _, h := range o.Harnesses {
		row := Row{Harness: h.ID, Item: label, Detail: h.Rules}
		if h.Strategy != "block" {
			row.Status, row.Detail = "live", "reads the live files itself"
			rows = append(rows, row)
			continue
		}
		if err := deliver.CheckNotProtected(h.Rules, h.NeverTouch); err != nil {
			return settle(rows, "not-applied"), fmt.Errorf("%s: %w", h.ID, err)
		}
		st, err := deliver.InspectBlock(h.Rules, BlockID, flat)
		if err != nil {
			row.Status = "failed"
			return settle(append(rows, row), "not-applied"), fmt.Errorf("%s: %w", h.ID, err)
		}
		switch {
		case !st.Present:
			row.Status, row.Detail = "skipped", "holds no copy; keel install connects it"
		case st.MatchesContent:
			row.Status = "present"
		case o.DryRun:
			row.Status = "would-update"
		default:
			row.Status = planned // becomes "updated" only once it is written
			todo = append(todo, h.Rules)
		}
		rows = append(rows, row)
	}
	if len(todo) == 0 || o.DryRun {
		return rows, nil // a dry run has only "would-update" rows, never a planned one
	}
	fn := func() error {
		for _, h := range o.Harnesses {
			if h.Strategy != "block" || !contains(todo, h.Rules) {
				continue
			}
			if _, err := deliver.ApplyBlock(h.Rules, BlockID, flat); err != nil {
				return fmt.Errorf("%s: %w", h.ID, err)
			}
		}
		return nil
	}
	if err := store.Apply("sync", todo, fn); err != nil {
		return settle(rows, "not-applied"), err
	}
	return settle(rows, "updated"), nil
}

// planned marks a row whose copy is stale and will be written; it never reaches
// the report, which says "updated" once the write happened and "not-applied"
// when something failed first (the whole operation is undone together).
const planned = "planned"

func settle(rows []Row, to string) []Row {
	for i := range rows {
		if rows[i].Status == planned {
			rows[i].Status = to
		}
	}
	return rows
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// flatten rebuilds the copy a block holds from the installed hub: its core, and
// each complement it connects written in from the live file.
func flatten(o Options, hub string) (string, error) {
	core, rest, found := strings.Cut(hub, complementsHeading)
	if !found {
		return strings.TrimSpace(hub) + "\n", nil
	}
	flat := strings.TrimSpace(core)
	for _, line := range strings.Split(strings.TrimPrefix(rest, complementsIntro), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "@") || len(line) == 1 {
			continue
		}
		rel := line[1:]
		live := filepath.Join(o.LiveDir, filepath.FromSlash(rel))
		text, err := os.ReadFile(live)
		if err != nil {
			return "", fmt.Errorf("the hub connects %s but %s cannot be read: run keel install (%w)", rel, live, err)
		}
		flat += flatSection(complementLabel(rel), live, string(text))
	}
	return flat + "\n", nil
}

// complementLabel is the name a complement has in a copy: the one the installer
// gives its kind, or the file's own name for a kind this build does not know.
func complementLabel(rel string) string {
	for _, c := range complements {
		if c.rel == rel {
			return c.label
		}
	}
	base := path.Base(rel)
	return strings.TrimSuffix(base, path.Ext(base))
}
