package deliver

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
)

// A harness that reads a list of instruction files from a JSON config (OpenCode's
// "instructions") is connected by one entry in that list. The edit is the least
// that works: the key order and every other value are kept, only the whitespace
// is normalised to two spaces. A file that is not strict JSON (comments, trailing
// commas) is refused, never rewritten: its owner adds the entry by hand.

type member struct {
	key string
	raw json.RawMessage
}

// parseObject reads a JSON object keeping its key order.
func parseObject(data []byte) ([]member, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	if d, ok := tok.(json.Delim); !ok || d != '{' {
		return nil, errors.New("the top level is not an object")
	}
	var out []member
	for dec.More() {
		k, err := dec.Token()
		if err != nil {
			return nil, err
		}
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return nil, err
		}
		out = append(out, member{k.(string), raw})
	}
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("unexpected data after the object")
	}
	return out, nil
}

func renderObject(ms []member) []byte {
	var b bytes.Buffer
	b.WriteString("{\n")
	for i, m := range ms {
		k, _ := json.Marshal(m.key)
		var v bytes.Buffer
		json.Indent(&v, m.raw, "  ", "  ")
		fmt.Fprintf(&b, "  %s: %s", k, v.String())
		if i < len(ms)-1 {
			b.WriteString(",")
		}
		b.WriteString("\n")
	}
	b.WriteString("}\n")
	return b.Bytes()
}

func loadJSON(file string) (real string, ms []member, mode os.FileMode, exists bool, err error) {
	real, text, mode, exists, err := readTarget(file)
	if err != nil {
		return "", nil, 0, false, err
	}
	if !exists || len(bytes.TrimSpace([]byte(text))) == 0 {
		return real, nil, 0o644, exists, nil
	}
	ms, err = parseObject([]byte(text))
	if err != nil {
		return "", nil, 0, true, fmt.Errorf("%s is not strict JSON (%v); add the entry by hand", file, err)
	}
	return real, ms, mode, true, nil
}

func listOf(ms []member, key string) (list []string, at int, err error) {
	for i, m := range ms {
		if m.key == key {
			if err := json.Unmarshal(m.raw, &list); err != nil {
				return nil, i, fmt.Errorf("%q is not a list of strings", key)
			}
			return list, i, nil
		}
	}
	return nil, -1, nil
}

// HasInList says whether the JSON file's list under key holds value.
func HasInList(file, key, value string) (bool, error) {
	_, ms, _, _, err := loadJSON(file)
	if err != nil {
		return false, err
	}
	list, _, err := listOf(ms, key)
	return slices.Contains(list, value), err
}

// AddToList puts value in the list under key, creating the list and the file
// when they are missing. It reports whether the file was written.
func AddToList(file, key, value string) (bool, error) {
	real, ms, mode, _, err := loadJSON(file)
	if err != nil {
		return false, err
	}
	list, at, err := listOf(ms, key)
	if err != nil {
		return false, err
	}
	if slices.Contains(list, value) {
		return false, nil
	}
	raw, _ := json.Marshal(append(list, value))
	if at < 0 {
		ms = append(ms, member{key, raw})
	} else {
		ms[at].raw = raw
	}
	return true, write(real, mode, string(renderObject(ms)))
}

// RemoveFromList takes value out of the list under key; an emptied list is
// removed. It reports whether the file was written.
func RemoveFromList(file, key, value string) (bool, error) {
	real, ms, mode, exists, err := loadJSON(file)
	if err != nil || !exists {
		return false, err
	}
	list, at, err := listOf(ms, key)
	if err != nil || !slices.Contains(list, value) {
		return false, err
	}
	list = slices.DeleteFunc(list, func(s string) bool { return s == value })
	if len(list) == 0 {
		ms = slices.Delete(ms, at, at+1)
	} else {
		ms[at].raw, _ = json.Marshal(list)
	}
	return true, write(real, mode, string(renderObject(ms)))
}

// RemoveMatching takes every entry of the list under key for which drop is true;
// an emptied list is removed. It reports whether the file was written.
func RemoveMatching(file, key string, drop func(string) bool) (bool, error) {
	real, ms, mode, exists, err := loadJSON(file)
	if err != nil || !exists {
		return false, err
	}
	list, at, err := listOf(ms, key)
	if err != nil || at < 0 {
		return false, err
	}
	kept := slices.DeleteFunc(slices.Clone(list), drop)
	if len(kept) == len(list) {
		return false, nil
	}
	if len(kept) == 0 {
		ms = slices.Delete(ms, at, at+1)
	} else {
		ms[at].raw, _ = json.Marshal(kept)
	}
	return true, write(real, mode, string(renderObject(ms)))
}
