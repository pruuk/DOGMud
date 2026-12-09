package rooms

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
)

// A hyphen matches a space in nouns, on both sides (#375): the room text
// shows a highlighted `nave-lamps` while the noun key is `nave lamps`.
func TestFindNoun_HyphenMatchesSpace(t *testing.T) {
	r := &Room{Nouns: map[string]string{
		"nave lamps":   "Lamps burn.",
		"lantern-hook": "A hook.",
		"bench-vise":   "A vise.",
		"floorboard":   "A plank.",
		"floor board":  ":floorboard",
	}}
	tests := []struct{ typed, want string }{
		{"nave-lamps", "nave lamps"},
		{"nave lamps", "nave lamps"},
		{"nave-lamp", "nave lamps"},
		{"nave lamp", "nave lamps"},
		{"lantern hook", "lantern-hook"},
		{"lantern-hook", "lantern-hook"},
		{"lantern-hooks", "lantern-hook"},
		{"bench-vise", "bench-vise"},
		{"bench vise", "bench-vise"},
		{"floor-board", "floorboard"},
	}
	for _, tt := range tests {
		got, desc := r.FindNoun(tt.typed)
		if got != tt.want || desc == "" {
			t.Errorf("FindNoun(%q) = %q (%q), want %q", tt.typed, got, desc, tt.want)
		}
	}
}

func TestFindNoun_ExactHyphenKeyWinsOverSpaceKey(t *testing.T) {
	r := &Room{Nouns: map[string]string{
		"bench-vise": "hyphen",
		"bench vise": "space",
	}}
	if k, _ := r.FindNoun("bench-vise"); k != "bench-vise" {
		t.Errorf("got %q want bench-vise", k)
	}
	if k, _ := r.FindNoun("bench vise"); k != "bench vise" {
		t.Errorf("got %q want bench vise", k)
	}
}

func TestNounNamedBy_HyphenMatchesSpace(t *testing.T) {
	r := &Room{Nouns: map[string]string{
		"nave lamps": "Lamps burn.",
		"bench-vise": "A vise.",
	}}
	tests := []struct{ typed, want string }{
		{"nave-lamps", "nave lamps"},
		{"nave-lamp", "nave lamps"},
		{"bench vise", "bench-vise"},
		{"bench-vise", "bench-vise"},
		{"found-the-lamps", ""},
	}
	for _, tt := range tests {
		if got := r.NounNamedBy(tt.typed); got != tt.want {
			t.Errorf("NounNamedBy(%q) = %q, want %q", tt.typed, got, tt.want)
		}
	}
}

// A found hidden noun is reached by look's resolver with a hyphen typed as a
// space and a space typed as a hyphen.
func TestFindLookNoun_HiddenHyphenMatchesSpace(t *testing.T) {
	r := &Room{RoomId: 1, HiddenNouns: map[string]HiddenNoun{"secret door": {}, "wall-crack": {}}}
	char := &characters.Character{}
	char.AddDiscovery(1, "secret door")
	char.AddDiscovery(1, "wall-crack")
	for typed, want := range map[string]string{"secret-door": "secret door", "wall crack": "wall-crack"} {
		if k, _, hidden := r.FindLookNoun(char, typed); !hidden || k != want {
			t.Errorf("FindLookNoun(%q) = %q,%v want %q", typed, k, hidden, want)
		}
	}
}
