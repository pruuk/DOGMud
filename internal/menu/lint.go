package menu

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	maxLabel  = 50
	maxDetail = 70
)

// dashes holds the em and en dash. Built from code points so the source
// carries no literal dash character.
var dashes = string(rune(0x2013)) + string(rune(0x2014))

// LintLabels checks the menu language conventions a machine can check:
// length, no em or en dashes, no "Ask:" / "Task:" prefix, no duplicate
// labels or ids, and a Default that names a real entry the text shows (not
// a Hidden one). The Leave label is linted like any other; a Hidden entry
// has no label to lint, but its id must not repeat another's, nor equal
// (in any case) the Leave label or a visible entry's label, id or alias,
// since a typed word would then pick the wrong entry. Phase 1 wires
// it into the dialogue validator.
func LintLabels(m Menu) []string {
	var probs []string
	seen := map[string]bool{}
	seenID := map[string]bool{}
	numbered := m.all()
	for i, e := range numbered {
		id := e.Id
		if m.Leave != "" && i == len(numbered)-1 {
			id = "leave"
		}
		where := fmt.Sprintf("entry %d (%s)", i+1, id)
		label := strings.TrimSpace(e.Label)
		if label == "" {
			probs = append(probs, where+": empty label")
		}
		if utf8.RuneCountInString(e.Label) > maxLabel {
			probs = append(probs, fmt.Sprintf("%s: label over %d characters", where, maxLabel))
		}
		if utf8.RuneCountInString(e.Detail) > maxDetail {
			probs = append(probs, fmt.Sprintf("%s: detail over %d characters", where, maxDetail))
		}
		if strings.ContainsAny(e.Label+e.Detail, dashes) {
			probs = append(probs, where+": em or en dash")
		}
		low := strings.ToLower(label)
		if strings.HasPrefix(low, "ask:") || strings.HasPrefix(low, "task:") {
			probs = append(probs, where+`: "Ask:" or "Task:" prefix`)
		}
		if label != "" && seen[low] {
			probs = append(probs, where+": duplicate label")
		}
		seen[low] = true
		if e.Id != "" {
			if seenID[e.Id] {
				probs = append(probs, where+": duplicate id")
			}
			seenID[e.Id] = true
		}
	}
	// A hidden entry is never rendered, but its exact id is typed like any
	// other (Resolve), so it must not repeat an id (plan 3f, D29).
	seenHidden := map[string]bool{}
	for _, e := range m.HiddenEntries() {
		if e.Id == "" {
			continue
		}
		if allDigits(e.Id) {
			// Resolve reads an all-digit line as a number first, so this
			// entry could never be chosen (Entry.Hidden).
			probs = append(probs, fmt.Sprintf("hidden entry (%s): id is all digits, which Resolve reads as a number", e.Id))
		}
		// Resolve matches ids case-insensitively, so hidden ids differing
		// only in case collide: the later one could never be chosen. A
		// visible id differing only in case is reported as its word below.
		low := strings.ToLower(e.Id)
		if seenID[e.Id] || seenHidden[low] {
			probs = append(probs, fmt.Sprintf("hidden entry (%s): duplicate id", e.Id))
		}
		seenID[e.Id] = true
		seenHidden[low] = true
		// Resolve matches a hidden id in the same pass as the visible
		// entries' labels, ids and aliases, and before the Leave label, all
		// case-insensitively, so a hidden id equal to one of those words
		// would take over what that word types, or lose it to the word.
		if m.Leave != "" && strings.EqualFold(e.Id, m.Leave) {
			probs = append(probs, fmt.Sprintf("hidden entry (%s): id is the Leave label %q", e.Id, m.Leave))
		}
		for _, v := range m.visible() {
			words := append([]string{v.Label}, v.Aliases...)
			if v.Id != e.Id {
				// An exact repeat is the duplicate id reported above.
				words = append(words, v.Id)
			}
			for _, w := range words {
				if w != "" && strings.EqualFold(e.Id, w) {
					probs = append(probs, fmt.Sprintf("hidden entry (%s): id is entry %q's word %q", e.Id, v.Id, w))
				}
			}
		}
	}
	// A leave alias is checked first, so one that matches an entry's id or
	// alias would hide that entry.
	for _, a := range m.LeaveAliases {
		for _, e := range m.Entries {
			hit := strings.EqualFold(a, e.Id)
			for _, ea := range e.Aliases {
				hit = hit || strings.EqualFold(a, ea)
			}
			if hit {
				probs = append(probs, fmt.Sprintf("leave alias %q shadows entry %q", a, e.Id))
			}
		}
	}
	if m.Default != "" {
		found, hidden := false, false
		for _, e := range m.Entries {
			if e.Id == m.Default {
				found, hidden = true, e.Hidden
				break
			}
		}
		switch {
		case !found:
			probs = append(probs, fmt.Sprintf("default %q names no entry", m.Default))
		case hidden:
			// The footer names the default by its number, and a hidden entry
			// has none (plan 3f).
			probs = append(probs, fmt.Sprintf("default %q names a hidden entry", m.Default))
		}
	}
	return probs
}
