package menu

import (
	"strings"
	"testing"
)

// The dashes are built from code points so no literal dash character lives in
// this source file.
var (
	emDash = string(rune(0x2014))
	enDash = string(rune(0x2013))
)

func hasProblem(probs []string, sub string) bool {
	for _, p := range probs {
		if strings.Contains(p, sub) {
			return true
		}
	}
	return false
}

func TestLintLabels_AcceptsTheTalkMenu(t *testing.T) {
	if probs := LintLabels(talkMenu()); len(probs) != 0 {
		t.Fatalf("clean menu flagged: %v", probs)
	}
}

func TestLintLabels_FlagsEachRule(t *testing.T) {
	cases := []struct {
		name string
		e    Entry
		want string
	}{
		{"empty label", Entry{Id: "a", Label: ""}, "empty label"},
		{"label too long", Entry{Id: "a", Label: strings.Repeat("x", 51)}, "label over"},
		{"detail too long", Entry{Id: "a", Label: "ok", Detail: strings.Repeat("x", 71)}, "detail over"},
		{"em dash", Entry{Id: "a", Label: "Wait " + emDash + " what?"}, "em or en dash"},
		{"en dash", Entry{Id: "a", Label: "One " + enDash + " two"}, "em or en dash"},
		{"Ask prefix", Entry{Id: "a", Label: "Ask: Where is it?"}, "prefix"},
		{"Task prefix", Entry{Id: "a", Label: "task: The Feud"}, "prefix"},
	}
	for _, c := range cases {
		probs := LintLabels(Menu{Entries: []Entry{c.e}})
		if !hasProblem(probs, c.want) {
			t.Errorf("%s: want a problem containing %q, got %v", c.name, c.want, probs)
		}
	}

	dup := Menu{Entries: []Entry{{Id: "a", Label: "Where?"}, {Id: "b", Label: "where?"}}}
	if probs := LintLabels(dup); !hasProblem(probs, "duplicate label") {
		t.Errorf("duplicate labels: %v", probs)
	}
	dupID := Menu{Entries: []Entry{{Id: "a", Label: "One"}, {Id: "a", Label: "Two"}}}
	if probs := LintLabels(dupID); !hasProblem(probs, "duplicate id") {
		t.Errorf("duplicate ids: %v", probs)
	}
	badDefault := Menu{Entries: []Entry{{Id: "a", Label: "One"}}, Default: "zzz"}
	if probs := LintLabels(badDefault); !hasProblem(probs, "default") {
		t.Errorf("dangling default: %v", probs)
	}
}

func TestLintLabels_Boundaries(t *testing.T) {
	ok := Menu{Entries: []Entry{{Id: "a", Label: strings.Repeat("x", 50), Detail: strings.Repeat("y", 70)}}}
	if probs := LintLabels(ok); len(probs) != 0 {
		t.Errorf("50-char label and 70-char detail flagged: %v", probs)
	}
	if probs := LintLabels(Menu{Entries: []Entry{{Id: "a", Label: strings.Repeat("x", 51)}}}); !hasProblem(probs, "label over") {
		t.Errorf("51-char label not flagged: %v", probs)
	}
	if probs := LintLabels(Menu{Entries: []Entry{{Id: "a", Label: "ok", Detail: strings.Repeat("y", 71)}}}); !hasProblem(probs, "detail over") {
		t.Errorf("71-char detail not flagged: %v", probs)
	}
}

func TestLintLabels_LeaveAliasMustNotShadowAnEntry(t *testing.T) {
	ok := Menu{Entries: []Entry{{Id: "a", Label: "One"}}, Leave: "Done", LeaveAliases: []string{"0"}}
	if probs := LintLabels(ok); len(probs) != 0 {
		t.Errorf("clean leave alias flagged: %v", probs)
	}
	clash := Menu{Entries: []Entry{{Id: "x", Label: "One", Aliases: []string{"q"}}, {Id: "quit", Label: "Two"}}, Leave: "Done", LeaveAliases: []string{"Q", "quit"}}
	probs := LintLabels(clash)
	if !hasProblem(probs, `leave alias "Q"`) || !hasProblem(probs, `leave alias "quit"`) {
		t.Errorf("leave aliases shadowing an entry: %v", probs)
	}
}

func TestLintLabels_ChecksTheLeaveLabel(t *testing.T) {
	long := Menu{Entries: []Entry{{Id: "a", Label: "One"}}, Leave: strings.Repeat("x", 51)}
	if probs := LintLabels(long); !hasProblem(probs, "label over") {
		t.Errorf("long leave label: %v", probs)
	}
	dash := Menu{Entries: []Entry{{Id: "a", Label: "One"}}, Leave: "Go " + emDash + " now"}
	if probs := LintLabels(dash); !hasProblem(probs, "em or en dash") {
		t.Errorf("dash in leave label: %v", probs)
	}
	dup := Menu{Entries: []Entry{{Id: "a", Label: "Leave"}}, Leave: "leave"}
	if probs := LintLabels(dup); !hasProblem(probs, "duplicate label") {
		t.Errorf("entry duplicating the leave label: %v", probs)
	}
}

// Plan 3f: LintLabels with hidden entries. The Leave entry is still named
// "leave" when a hidden entry stands before it (it is the last numbered
// entry, no longer at index len(Entries)); a hidden entry's id is typed like
// any other, so it must not repeat one; and a Default must name an entry the
// text shows, since the footer names the default by its number. The card
// plan 3f builds is clean.
func TestLintLabels_HiddenEntries(t *testing.T) {
	if probs := LintLabels(deckCard()); len(probs) != 0 {
		t.Errorf("the deck's card flagged: %v", probs)
	}
	leave := Menu{Entries: []Entry{{Id: "a", Label: "One"}, {Id: "h", Hidden: true}}, Leave: strings.Repeat("x", 51)}
	if probs := LintLabels(leave); !hasProblem(probs, "entry 2 (leave): label over") {
		t.Errorf("the Leave entry after a hidden entry: %v", probs)
	}
	dupID := Menu{Entries: []Entry{{Id: "a", Label: "One"}, {Id: "a", Hidden: true}}}
	if probs := LintLabels(dupID); !hasProblem(probs, "hidden entry (a): duplicate id") {
		t.Errorf("a hidden id repeating a visible one: %v", probs)
	}
	hiddenDefault := Menu{Entries: []Entry{{Id: "a", Label: "One"}, {Id: "h", Hidden: true}}, Default: "h"}
	if probs := LintLabels(hiddenDefault); !hasProblem(probs, `default "h" names a hidden entry`) {
		t.Errorf("a default naming a hidden entry: %v", probs)
	}
	// Resolve reads an all-digit line as a number first, so a hidden entry
	// with such an id could never be typed (Entry.Hidden's doc forbids it).
	digits := Menu{Entries: []Entry{{Id: "a", Label: "One"}, {Id: "7", Hidden: true}}}
	if probs := LintLabels(digits); !hasProblem(probs, "hidden entry (7): id is all digits") {
		t.Errorf("a hidden entry with an all-digit id: %v", probs)
	}
}

// Resolve matches ids case-insensitively, so two hidden ids differing only
// in case are a duplicate: the second could never be chosen.
func TestLintLabels_HiddenIdsDuplicateIgnoringCase(t *testing.T) {
	m := Menu{Entries: []Entry{{Id: "a", Label: "One"}, {Id: "bye", Hidden: true}, {Id: "BYE", Hidden: true}}}
	if probs := LintLabels(m); !hasProblem(probs, "hidden entry (BYE): duplicate id") {
		t.Errorf("hidden ids bye and BYE: %v", probs)
	}
}

// Resolve matches a hidden entry's id in the same pass as the visible
// entries' labels, ids and aliases, and before the Leave label, so a hidden
// id that equals any of those words (in any case) would take over what that
// word types, or be taken over by it. Each is refused.
func TestLintLabels_HiddenIdMustNotTakeATypedWord(t *testing.T) {
	cases := []struct {
		name string
		m    Menu
		want string
	}{
		{"the Leave label", Menu{Entries: []Entry{{Id: "a", Label: "One"}, {Id: "LEAVE", Hidden: true}}, Leave: "Leave"},
			`hidden entry (LEAVE): id is the Leave label "Leave"`},
		{"a visible alias", Menu{Entries: []Entry{{Id: "h", Hidden: true}, {Id: "yes", Label: "Accept", Aliases: []string{"y", "H"}}}},
			`hidden entry (h): id is entry "yes"'s word "H"`},
		{"a visible label", Menu{Entries: []Entry{{Id: "accept", Hidden: true}, {Id: "yes", Label: "Accept"}}},
			`hidden entry (accept): id is entry "yes"'s word "Accept"`},
		{"a visible id in another case", Menu{Entries: []Entry{{Id: "yes", Label: "Accept"}, {Id: "Yes", Hidden: true}}},
			`hidden entry (Yes): id is entry "yes"'s word "yes"`},
	}
	for _, c := range cases {
		if probs := LintLabels(c.m); !hasProblem(probs, c.want) {
			t.Errorf("%s: want %q, got %v", c.name, c.want, probs)
		}
	}
	// An exact repeat of a visible id is reported once, as a duplicate.
	dup := LintLabels(Menu{Entries: []Entry{{Id: "a", Label: "One"}, {Id: "a", Hidden: true}}})
	if len(dup) != 1 || !hasProblem(dup, "hidden entry (a): duplicate id") {
		t.Errorf("an exact repeat: %v", dup)
	}
}
