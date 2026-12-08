package rooms

import (
	"io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/fileloader"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// shippedRoomsDir is the dogmud world's room folder, from this package.
const shippedRoomsDir = `../../_datafiles/world/dogmud/rooms`

// shippedRoomPattern is boot's room file pattern (save_and_load.go's
// LoadAllFlatFiles call; Task 6 exports it as one constant).
const shippedRoomPattern = `[0-9]*.yaml`

// anyAnsiTag is an open or close colour tag.
var anyAnsiTag = regexp.MustCompile(`</?ansi[^>]*>`)

// litInsideAuthoredTagSkips are the shipped rooms whose lit description
// wraps differently from the unlit one because a noun is lit inside an
// authored fg="itemname" tag at a fold: util.SplitString then meets two
// tags together and leaves a space at a line's edge (4140 "marker: ",
// 4160 " (oak", 4177 " (peaty-brown"). Task 11 removes those authored tags
// and this list with them. Each entry must still light a noun inside an
// authored tag (nounLitInsideAuthoredTag), so the list cannot hide another
// kind of break.
var litInsideAuthoredTagSkips = map[int]bool{4140: true, 4160: true, 4177: true}

// nounLitInsideAuthoredTag reports whether lit, a room text lit by
// HighlightText, opens a noun tag while an authored colour tag (any tag but
// a noun's own) is still open: the check behind each
// litInsideAuthoredTagSkips entry. Task 11 removes the hand colour tags a
// noun can sit inside (fg="itemname" and the plain colours), and this goes
// with them.
func nounLitInsideAuthoredTag(lit string) bool {
	var open []bool // per open tag: is it a noun tag
	for _, tag := range anyAnsiTag.FindAllString(lit, -1) {
		if strings.HasPrefix(tag, `</`) {
			if len(open) > 0 {
				open = open[:len(open)-1]
			}
			continue
		}
		isNoun := tag == nounTagOpen
		if isNoun && slices.Contains(open, false) {
			return true
		}
		open = append(open, isNoun)
	}
	return false
}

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
	skipped := []int{}
	for _, id := range ids {
		r := loaded[id]
		if litInsideAuthoredTagSkips[id] {
			if !nounLitInsideAuthoredTag(r.HighlightText(r.Description)) {
				t.Errorf("room %d is skipped but lights no noun inside an authored tag: drop it from litInsideAuthoredTagSkips", id)
			}
			skipped = append(skipped, id)
			continue
		}
		// 45 is the width the review found room 6284 breaking at.
		for _, w := range []int{30, 34, 42, 45, 50, 64, 72, 80} {
			got := visibleLines(wrapDescriptionParts([]descriptionPart{{text: r.Description}}, w, r))
			want := visibleLines(util.SplitString(r.Description, w))
			if !slices.Equal(got, want) {
				for i := range max(len(got), len(want)) {
					var g, x string
					if i < len(got) {
						g = got[i]
					}
					if i < len(want) {
						x = want[i]
					}
					if g != x {
						t.Errorf("room %d at width %d, line %d:\n lit   %q\n unlit %q", id, w, i, g, x)
						break
					}
				}
			}
		}
	}
	t.Logf("%d rooms checked at 8 widths; %d skipped for a noun lit inside an authored colour tag (Task 11 removes those tags): %v",
		len(ids)-len(skipped), len(skipped), skipped)
}
