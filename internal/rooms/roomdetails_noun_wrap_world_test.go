package rooms

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"sort"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/fileloader"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// shippedRoomsDir is the dogmud world's room folder, from this package.
const shippedRoomsDir = `../../_datafiles/world/dogmud/rooms`

// shippedRoomPattern is boot's room file pattern (save_and_load.go's
// LoadAllFlatFiles call; Task 6 exports it as one constant).
const shippedRoomPattern = `[0-9]*.yaml`

// Lighting nouns never changes where a shipped room's description wraps:
// at every width a phone or a terminal uses, the visible text of
// wrapDescriptionParts' lines is util.SplitString's on the unlit text,
// line for line (Task 2 review: "lake's" broke into "lake'" and "s").
func TestShippedRooms_LitDescriptionsWrapAsUnlit(t *testing.T) {
	loaded, err := fileloader.LoadAllFlatFiles[int, *Room](shippedRoomsDir, shippedRoomPattern)
	if err != nil {
		t.Fatal(err)
	}
	onDisk := 0
	err = util.WalkDirTolerant(shippedRoomsDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ok, _ := filepath.Match(shippedRoomPattern, d.Name()); ok && !d.IsDir() {
			onDisk++
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded) != onDisk || onDisk < 1000 {
		t.Fatalf("loaded %d rooms, %d room files on disk", len(loaded), onDisk)
	}

	ids := make([]int, 0, len(loaded))
	for id := range loaded {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	for _, id := range ids {
		r := loaded[id]
		diffs := litWrapDiffs(r)
		if litBeforeParenSkips[id] {
			if len(diffs) == 0 {
				t.Errorf("room %d is skipped but its lit wrap now matches the unlit one: drop it from litBeforeParenSkips", id)
			}
			continue
		}
		for _, d := range diffs {
			t.Error(d)
		}
	}
	t.Logf("%d rooms checked at 8 widths; %d skipped (litBeforeParenSkips)", len(ids)-len(litBeforeParenSkips), len(litBeforeParenSkips))
}

// litBeforeParenSkips are the shipped rooms whose lit description wraps
// differently from the unlit one with the hand colour tags gone: a lit noun
// directly before a parenthesis ("saplings (oak and birch both)", 4160;
// "marsh-water (peaty-brown, ...)", 4177). util.SplitString keeps a word
// with the "(" after it on one line when no tag sits between, so unlit text
// breaks before "saplings" and lit text, with the noun's close tag between,
// breaks before "(oak". Task 11's tag conversion removed the authored tags
// this list was first written for (4140 is gone); these two stay, because the
// finder lights the noun there. Each entry must still differ, so the list
// cannot hide another kind of break. The fix belongs to #1012 (SplitString
// folded into messaging.WrapAnsi), not to this list.
var litBeforeParenSkips = map[int]bool{4160: true, 4177: true}

// litWrapDiffs is the first differing line of r's lit and unlit description
// wraps, at each width a phone or a terminal uses ("45 is the width the review
// found room 6284 breaking at").
func litWrapDiffs(r *Room) []string {
	var out []string
	for _, w := range []int{30, 34, 42, 45, 50, 64, 72, 80} {
		got := visibleLines(wrapDescriptionParts([]descriptionPart{{text: r.Description}}, w, r))
		want := visibleLines(util.SplitString(r.Description, w))
		if slices.Equal(got, want) {
			continue
		}
		for i := range max(len(got), len(want)) {
			var g, x string
			if i < len(got) {
				g = got[i]
			}
			if i < len(want) {
				x = want[i]
			}
			if g != x {
				out = append(out, fmt.Sprintf("room %d at width %d, line %d:\n lit   %q\n unlit %q", r.RoomId, w, i, g, x))
				break
			}
		}
	}
	return out
}
