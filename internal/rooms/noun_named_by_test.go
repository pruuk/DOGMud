package rooms

import "testing"

// TestNounNamedBy pins the room-noun resolution quest triggers use (#375
// batch 4 re-verify N1): every name the room accepts for a noun (its key, a
// data alias, a word of a multi-word name, a singular/plural spelling)
// resolves to the noun's key, and a phrase with a word that is no name of
// that noun (a sentence that only mentions it) resolves to nothing.
func TestNounNamedBy(t *testing.T) {
	r := &Room{
		Nouns: map[string]string{
			"floorboard":     "a proud plank",
			"board":          ":floorboard",
			"floor board":    ":floorboard",
			"old guild mark": "a faded mark",
			"stock ledger":   "a bound account book",

			"the potter's wheel": "a kick wheel",
		},
	}
	tests := []struct {
		typed string
		want  string
	}{
		{"floorboard", "floorboard"},
		{"board", "floorboard"},
		{"floor board", "floorboard"},
		{"floorboards", "floorboard"},
		{"boards", "floorboard"},
		{"Floor Board", "floorboard"},
		{"guild mark", "old guild mark"},
		{"mark", "old guild mark"},
		{"old guild mark", "old guild mark"},
		{"ledger", "stock ledger"},
		// Words compare in NameForm (owner 2026-12-08, 3n): a leading
		// article optional, an apostrophe optional; "the" alone, or "the"
		// after a word, is no name of anything.
		{"the board", "floorboard"},
		{"potters wheel", "the potter's wheel"},
		{"potter's wheel", "the potter's wheel"},
		{"the", ""},
		{"wheel the", ""},
		// A sentence that mentions a noun names nothing.
		{"i found the board", ""},
		{"loose board", ""},
		{"gibberish", ""},
		{"", ""},
	}
	for _, tt := range tests {
		if got := r.NounNamedBy(tt.typed); got != tt.want {
			t.Errorf("NounNamedBy(%q) = %q, want %q", tt.typed, got, tt.want)
		}
	}

	if got := (&Room{}).NounNamedBy("board"); got != "" {
		t.Errorf("room without nouns: NounNamedBy(board) = %q, want empty", got)
	}
}

// TestShortensName pins the 3n label rule (Task 10d, owner 2026-12-08: a
// label says what the noun is called): a phrase is one name's words in
// order with words left out, keeping the head noun (the name's last word),
// any word in a singular or plural spelling, compared in NameForm.
func TestShortensName(t *testing.T) {
	tests := []struct {
		phrase string
		names  []string
		want   bool
	}{
		{"well", []string{"old well"}, true},
		{"old well", []string{"old well"}, true},
		{"wells", []string{"old well"}, true},
		{"Old Well", []string{"old well"}, true},
		{"the well", []string{"old well"}, true},
		{"cross", []string{"the market cross"}, true},
		{"market cross", []string{"the market cross"}, true},
		{"root-gap", []string{"root-gap"}, true},
		{"root gap", []string{"root-gap"}, true},
		{"gap", []string{"root-gap"}, true},
		{"channels", []string{"channels"}, true},
		{"potters wheel", []string{"the potter's wheel"}, true},
		{"pail", []string{"old well", "pail"}, true},
		{"letters", []string{"the correspondence", "letters"}, true},
		{"old", []string{"old well"}, false},
		{"market", []string{"the market cross"}, false},
		{"root", []string{"root-gap"}, false},
		{"well old", []string{"old well"}, false},
		{"well well", []string{"old well"}, false},
		{"in well", []string{"old well"}, false},
		{"at the well", []string{"old well"}, false},
		{"the", []string{"the market cross"}, false},
		{"", []string{"old well"}, false},
		{"well", nil, false},
		// Each name is judged alone: words of a key and of an alias do not mix.
		{"old pail", []string{"old well", "pail"}, false},
	}
	for _, tt := range tests {
		if got := ShortensName(tt.phrase, tt.names...); got != tt.want {
			t.Errorf("ShortensName(%q, %q) = %v, want %v", tt.phrase, tt.names, got, tt.want)
		}
	}
}
