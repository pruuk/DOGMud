package usercommands

import (
	"os"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// elevenNouns is the busiest room the cost is measured in (spec N2).
var elevenNouns = []string{"the stalls", "the market cross", "the well trough", "the banners", "the dais", "the carvings", "the hearth", "the sacks", "the vines", "the slope", "the tracks"}

// costDescription names each of elevenNouns once.
const costDescription = "Stalls ring the old market cross beside the well trough. Banners hang over the dais, " +
	"whose carvings face the hearth. Sacks lean on the vines up the slope, and tracks lead away."

// costIdleLine is a 120-character idle line naming five of elevenNouns.
const costIdleLine = "A gull lands on the market cross, eyes the sacks by the well trough, then flaps away over the banners towards the slope."

// costRoom gives room costDescription and, when withNouns, elevenNouns and
// one hidden noun the user has found; without, no nouns at all. Restored
// when t ends.
func costRoom(t *testing.T, user *users.UserRecord, room *rooms.Room, withNouns bool) {
	t.Helper()
	desc, nouns, hidden, labels := room.Description, room.Nouns, room.HiddenNouns, room.NounLabels
	t.Cleanup(func() { room.Description, room.Nouns, room.HiddenNouns, room.NounLabels = desc, nouns, hidden, labels })
	room.Description = costDescription
	room.Nouns, room.HiddenNouns, room.NounLabels = nil, nil, nil
	if !withNouns {
		return
	}
	room.Nouns = map[string]string{}
	for _, n := range elevenNouns {
		room.Nouns[n] = "Plain to see."
	}
	room.HiddenNouns = map[string]rooms.HiddenNoun{"loose stone": {Description: "A stone.", HiddenDescription: "You find a loose stone."}}
	user.Character.AddDiscovery(room.RoomId, "loose stone")
}

// costOf is f's allocations per call (testing.AllocsPerRun) and bytes per
// call (testing.Benchmark).
func costOf(f func()) (allocs float64, bytes int64) {
	allocs = testing.AllocsPerRun(100, f)
	res := testing.Benchmark(func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			f()
		}
	})
	return allocs, res.AllocedBytesPerOp()
}

// TestNounCost_Measured logs what the noun finder costs on each of its
// callers in the eleven-noun room against the same room with no nouns
// (spec N2, plan Task 8). It measures; it never fails on a number. The
// per-round bound is the round-build cost guards' in modules/gmcp. It takes
// about 12 s, so it runs only when asked:
//
//	DOGMUD_MEASURE_NOUN_COST=1 go test ./internal/usercommands/ -run TestNounCost_Measured -v -count=1
func TestNounCost_Measured(t *testing.T) {
	if os.Getenv(`DOGMUD_MEASURE_NOUN_COST`) == `` {
		t.Skip("set DOGMUD_MEASURE_NOUN_COST=1 to measure the noun finder's cost")
	}
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	keepDiscoveries(t, user.Character)
	if len(costIdleLine) != 120 {
		t.Fatalf("premise: the idle line is 120 characters, got %d", len(costIdleLine))
	}

	level := func(path []string) func() {
		return func() {
			if _, ok := (interactProvider{}).Level(interactCtx(user, room), buttons.Descriptor{Slot: buttons.RoleInteract, Path: path}); !ok {
				// Errorf, not Fatalf: testing.Benchmark runs f on its own goroutine.
				t.Errorf("the level at %v builds", path)
			}
		}
	}
	cases := []struct {
		name string
		f    func()
	}{
		{"GetDetails", func() { rooms.GetDetails(room, user) }},
		{"Interact level", level([]string{})},
		{"Look level", level([]string{"look"})},
		{"idle line HighlightText", func() { room.HighlightText(costIdleLine) }},
	}

	type cost struct {
		allocs float64
		bytes  int64
	}
	measure := func(withNouns bool) map[string]cost {
		out := map[string]cost{}
		t.Run(map[bool]string{true: "eleven nouns", false: "no nouns"}[withNouns], func(t *testing.T) {
			costRoom(t, user, room, withNouns)
			if withNouns {
				if !lookLists(t, user, room, "look loose stone") {
					t.Fatal("premise: the found hidden noun is on Look's list")
				}
				if got := len(room.TextNounSpans(costDescription)); got != len(elevenNouns) {
					t.Fatalf("premise: the description lights all %d nouns, got %d", len(elevenNouns), got)
				}
				if got := len(room.TextNounSpans(costIdleLine)); got != 5 {
					t.Fatalf("premise: the idle line lights five nouns, got %d", got)
				}
			}
			for _, c := range cases {
				a, b := costOf(c.f)
				out[c.name] = cost{a, b}
			}
		})
		return out
	}
	none, eleven := measure(false), measure(true)
	for _, c := range cases {
		n, e := none[c.name], eleven[c.name]
		t.Logf("%-24s no nouns %5.0f allocs %7d B | eleven nouns %5.0f allocs %7d B | difference %+5.0f allocs %+7d B",
			c.name, n.allocs, n.bytes, e.allocs, e.bytes, e.allocs-n.allocs, e.bytes-n.bytes)
	}
}
