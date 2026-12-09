package rooms

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
)

// File: noun_whole_phrase_test.go
//
// Touch slice 3n Task 4: the noun matcher tries the whole name first, a
// shared word resolves the same way every time, and one resolver answers
// "a room noun or a found hidden noun".

func TestFindNoun_TheWholePhraseWinsOverAWord(t *testing.T) {
	r := &Room{Nouns: map[string]string{"hearth": "a", "hearth marks": "b", "market cross": "c", "market stalls": "d", "the old well": "e", "the potter's wheel": "f", "wheel": "g"}}
	for typed, want := range map[string]string{
		"hearth marks":   "hearth marks",
		"hearth":         "hearth",
		"market stalls":  "market stalls",
		"market cross":   "market cross",
		"old well":       "the old well", // the key with its article, typed without
		"hearth-marks":   "hearth marks",
		"potter's wheel": "the potter's wheel", // an apostrophe takes the same path
		"potters wheel":  "the potter's wheel", // and may be left out (util.NounNameForm)
		"Hearth Marks":   "hearth marks",       // case ignored
	} {
		for range 30 { // past Go's map order
			if got, _ := r.FindNoun(typed); got != want {
				t.Fatalf("FindNoun(%q) = %q, want %q", typed, got, want)
			}
		}
	}
}

func TestFindNoun_ASharedWordResolvesTheSameEveryTime(t *testing.T) {
	r := &Room{Nouns: map[string]string{"market cross": "c", "market stalls": "d"}}
	first, _ := r.FindNoun("market")
	for range 50 {
		if got, _ := r.FindNoun("market"); got != first {
			t.Fatalf("FindNoun(market) = %q then %q", first, got)
		}
	}
	if first != "market cross" {
		t.Errorf("a shared word resolves to %q, want the key sorted first", first)
	}
	// A word that is one key's last word goes to that key first, whatever
	// the sort says: "oak" to "old oak", not "oak bark" (room 4171; BAR
	// round 7: no other case fails without the last-word pass).
	r = &Room{Nouns: map[string]string{"old oak": "a", "oak bark": "b"}}
	for range 30 {
		if got, _ := r.FindNoun("oak"); got != "old oak" {
			t.Fatalf("FindNoun(oak) = %q, want old oak", got)
		}
	}
}

func TestFindLookNoun_AFoundHiddenNounNamedInFullBeatsAWord(t *testing.T) {
	r := &Room{
		RoomId:      4161,
		Nouns:       map[string]string{"root tangle": "a"},
		HiddenNouns: map[string]HiddenNoun{"root-gap": {Description: "b"}, "root-cache": {Description: "c"}},
	}
	seer := &characters.Character{}
	seer.AddDiscovery(r.RoomId, "root-gap")
	for range 30 {
		if key, _, hidden := r.FindLookNoun(seer, "root-gap"); key != "root-gap" || !hidden {
			t.Fatalf("FindLookNoun(root-gap) = %q hidden=%v", key, hidden)
		}
	}
	if key, _, _ := r.FindLookNoun(&characters.Character{}, "root-gap"); key != "root tangle" {
		t.Errorf("before it is found, %q", key)
	}
	if key, _, _ := r.FindLookNoun(nil, "root-gap"); key != "root tangle" {
		t.Errorf("a nil char has found nothing, got %q", key)
	}
	// The fuzzy hidden match runs over the found keys only: the unfound
	// "root-cache" never takes a prefix the found "root-gap" answers.
	r.Nouns = nil
	if key, _, _ := r.FindLookNoun(seer, "root"); key != "root-gap" {
		t.Errorf("an unfound key shadowed a found one: %q", key)
	}
}

func TestHiddenNounKnownTo(t *testing.T) {
	r := &Room{RoomId: 7, HiddenNouns: map[string]HiddenNoun{"cache": {}}}
	seer := &characters.Character{}
	if r.HiddenNounKnownTo(seer, "cache") || r.HiddenNounKnownTo(nil, "cache") {
		t.Fatal("known before it is found")
	}
	seer.AddDiscovery(7, "cache")
	seer.AddDiscovery(7, "gone")
	if !r.HiddenNounKnownTo(seer, "cache") || r.HiddenNounKnownTo(seer, "gone") {
		t.Fatal("a found key, or a found key the room no longer has")
	}
}

func TestNamedExactly_TheOneFullNameComparison(t *testing.T) {
	for _, c := range []struct {
		name, typed string
		want        bool
	}{
		{"Neva the barmaid", "neva the barmaid", true},
		{"Neva the barmaid", "neva", false},
		{"Warden-Prime", "warden prime", true},
		{"The Threshold-Keeper", "threshold keeper", true},
		{"Healer's Root", "healers root", true},  // owner 2026-12-08: with or
		{"Healer's Root", "healer's root", true}, // without the apostrophe
		{"Training Dummy", "training dummy#2", true},
		{"Training Dummy", "2.training dummy", true},
		{"Training Dummy", "dummy", false},
		{"", "", false},
	} {
		if got := NamedExactly(c.name, c.typed); got != c.want {
			t.Errorf("NamedExactly(%q, %q) = %v", c.name, c.typed, got)
		}
	}
}

func TestNounNamedInFull_OnlyAWholeName(t *testing.T) {
	r := &Room{Nouns: map[string]string{"the stone": "a", "the welcome stone": "b", "Elgar's grave": "c", "graves": "d"}}
	for typed, want := range map[string]string{
		"stone":         "the stone",
		"the stones":    "the stone",
		"welcome stone": "the welcome stone",
		"welcome":       "",
		"elgar's grave": "Elgar's grave", // a capitalised key, typed lower case
		"elgars grave":  "Elgar's grave", // apostrophe left out
		"graves":        "graves",
		"grave":         "", // a word of "Elgar's grave": not "graves" by spelling
	} {
		key, _, _, ok := r.NounNamedInFull(nil, typed)
		if key != want || ok != (want != "") {
			t.Errorf("NounNamedInFull(%q) = %q, %v; want %q", typed, key, ok, want)
		}
	}
	// FindNoun still reaches Elgar's grave by its word, as quest 20 expects.
	for range 30 {
		if got, _ := r.FindNoun("grave"); got != "Elgar's grave" {
			t.Fatalf("FindNoun(grave) = %q", got)
		}
	}
}

func TestFindNoun_AnExactHyphenKeyStillWins(t *testing.T) {
	// A regression pin, green before this task (Step 1a): the phrase is
	// tried as typed before it is hyphen-folded, and the new namedInFull
	// step must keep that (noun_hyphen_test.go's
	// TestFindNoun_ExactHyphenKeyWinsOverSpaceKey covers the old path).
	r := &Room{Nouns: map[string]string{"bench-vise": "a", "bench vise": "b"}}
	for range 30 {
		if got, _ := r.FindNoun("bench-vise"); got != "bench-vise" {
			t.Fatalf("FindNoun(bench-vise) = %q", got)
		}
	}
}
