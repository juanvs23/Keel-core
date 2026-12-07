package install

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/juanvs23/Keel-core/internal/backup"
)

// The record is what the installer added, so uninstall removes only that and
// never an entry the operator wrote. It is the file installer/install.sh keeps
// (<state>/installed, one "<harness> kit <id>" line each), with the same harness
// names, so each installer can remove what the other added.
const recordFile = "installed"

// recordName is the harness name used in the record.
func recordName(id string) string {
	if id == "claude-code" {
		return "claude"
	}
	return id
}

func recordLine(harnessID, blockID string) string {
	return recordName(harnessID) + " kit " + blockID
}

func readRecord(stateDir string) (map[string]bool, error) {
	b, err := os.ReadFile(filepath.Join(stateDir, recordFile))
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]bool{}, nil
	}
	if err != nil {
		return nil, err
	}
	set := map[string]bool{}
	for _, l := range strings.Split(string(b), "\n") {
		if l != "" {
			set[l] = true
		}
	}
	return set, nil
}

// changeRecord adds and removes lines, keeping the order and every line it does
// not own (the shell installer records skills and MCP servers in the same file).
func changeRecord(stateDir string, add, remove []string) error {
	if len(add) == 0 && len(remove) == 0 {
		return nil
	}
	path := filepath.Join(stateDir, recordFile)
	b, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	drop := map[string]bool{}
	for _, r := range remove {
		drop[r] = true
	}
	have := map[string]bool{}
	var keep []string
	for _, l := range strings.Split(string(b), "\n") {
		if l == "" || drop[l] || have[l] {
			continue
		}
		have[l] = true
		keep = append(keep, l)
	}
	for _, a := range add {
		if !have[a] {
			have[a] = true
			keep = append(keep, a)
		}
	}
	text := ""
	if len(keep) > 0 {
		text = strings.Join(keep, "\n") + "\n"
	}
	if err := os.MkdirAll(stateDir, 0o755); err != nil {
		return err
	}
	return backup.WriteFileAtomic(path, []byte(text), 0o644)
}
