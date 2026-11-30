package buttons

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/stretchr/testify/require"
)

// P18, B5: a label fits two lines of the client's cell; a word longer than a
// line takes a hyphen, as the approved mockup draws "Inter-" "act"; what
// still runs over ends in an ellipsis; 0 sends the label whole. A trailing
// " #N" (D19's ordinal, B12's twin shop row) always survives: the name before
// it is what gets shortened, so twins stay apart (review I1).
func TestShortLabel_FitsTwoLinesOfTheCell(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"Look", "Look"},
		{"Interact", "Inter-\nact"},
		{"Consider", "Consi-\nder"},
		{"Rusty Iron Sword", "Rusty\nIron…"},
		{"Gate Guard", "Gate\nGuard"},
		{"Gate Guard #2", "Gate\nGu… #2"},
		{"Rat #12", "Rat\n#12"},
		{"Ana #2", "Ana #2"},
		{"  Ana  ", "Ana"},
	} {
		require.Equal(t, c.want, ShortLabel(c.in, 6), c.in)
	}
	require.Equal(t, "Rusty Iron Sword", ShortLabel("Rusty Iron Sword", 0), "not reported: the client ellipsizes")
}

// Twins stay distinct after shortening at every cell wide enough to hold a
// two-digit ordinal and one more character (5 and up; the client reports 6
// at both sizes, B24): the ordinal is kept, the name is cut (review I1).
func TestShortLabel_TwinsStayDistinct(t *testing.T) {
	for cc := 5; cc <= 12; cc++ {
		for _, name := range []string{"Gate Guard", "Rusty Iron Sword", "Bloodstone Amulet of the Tidebound Warden", "Rat"} {
			seen := map[string]string{}
			for _, l := range []string{name, name + " #2", name + " #3", name + " #12"} {
				s := ShortLabel(l, cc)
				require.NotContains(t, seen, s, "%q and %q both shorten to %q at %d", seen[s], l, s, cc)
				seen[s] = l
			}
		}
	}
}

// Every line ShortLabel makes is at most cellChars wide and there are at
// most two, for any label and any cell from 2 to 12.
func TestShortLabel_NeverRunsOver(t *testing.T) {
	labels := []string{"Bloodstone Amulet of the Tidebound Warden", "x", "Aaaaaaaaaaaaaaaaaaaaaaaaaaa", "Give Rusty Sword to Ana", "Gate Guard #12", "Aaaaaaaaaaaaaa #3",
		// Wide characters take two columns each: cut by columns, not runes.
		"漢字漢字漢字漢字漢字漢字", "漢字 漢字漢字 漢字漢字漢字", "漢字漢字 #2"}
	for cc := 2; cc <= 12; cc++ {
		for _, l := range labels {
			lines := strings.Split(ShortLabel(l, cc), "\n")
			require.LessOrEqual(t, len(lines), 2, "%q at %d", l, cc)
			for _, line := range lines {
				require.LessOrEqual(t, util.VisibleWidth(line), cc, "%q at %d: %q", l, cc, line)
				require.NotEmpty(t, line)
			}
		}
	}
}

// Faces, items and Back carry the short label and the full text in aria.
func TestLabels_TheDeckSendsShortLabelsAndFullAria(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	deck := upright
	deck.CellChars = 6
	ctx := ctxFor(viewer, room, deck)
	t.Cleanup(RegisterForTest(FuncProvider{SlotName: RoleInteract,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: "Interact", Opens: true}, true },
		LevelFunc: func(*Context, Descriptor) (LevelFace, bool) {
			return LevelFace{Items: []Item{{Key: "s", Label: "Rusty Iron Sword", Line: "look"}}}, true
		}}))
	var face Button
	for _, b := range BuildTop(ctx).Top {
		if b.Label == "Inter-\nact" {
			face = b
		}
	}
	require.Equal(t, "Interact", face.Aria, "the face's aria keeps the full text")
	lv := Open(ctx, RoleId(viewer.UserId, RoleInteract), 1, false).Level
	require.Equal(t, "Rusty\nIron…", lv.Items[0].Label)
	require.Equal(t, "Rusty Iron Sword", lv.Items[0].Aria)
}

// B5 (blind review round 2): two items in one built level never show the
// same label. Two names that shorten alike, and two things of one name, are
// each numbered by their place among the clash in cell order; a label no
// other item shows is left alone; aria keeps the full text with the same
// number (an item's own aria too: "Coil of rope #1"), so a screen reader
// hears the two apart too.
func TestLevels_TwoItemsNeverShowTheSameLabel(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	deck := upright
	deck.CellChars = 6
	ctx := ctxFor(viewer, room, deck)
	t.Cleanup(RegisterForTest(FuncProvider{SlotName: RoleInteract,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: "Interact", Opens: true}, true },
		LevelFunc: func(*Context, Descriptor) (LevelFace, bool) {
			return LevelFace{Items: []Item{
				{Key: "a", Label: "Rusty Iron Sword", Line: "look a"},
				{Key: "b", Label: "Rusty Iron Shield", Line: "look b"},
				{Key: "c", Label: "Rope", Aria: "Coil of rope", Line: "look c"},
				{Key: "d", Label: "Rope", Line: "look d"},
				{Key: "e", Label: "Lamp", Line: "look e"},
			}}, true
		}}))
	lv := Open(ctx, RoleId(viewer.UserId, RoleInteract), 1, false).Level
	got := map[string]string{}
	for _, b := range lv.Items {
		require.NotContains(t, got, b.Label, "%q shown twice", b.Label)
		got[b.Label] = b.Aria
	}
	require.Equal(t, map[string]string{
		"Rusty\nIr… #1": "Rusty Iron Sword #1",
		"Rusty\nIr… #2": "Rusty Iron Shield #2",
		"Rope\n#1":      "Coil of rope #1", // its own aria, numbered too
		"Rope\n#2":      "Rope #2",
		"Lamp":          "Lamp",
	}, got)
}

// Guard 9's memo: a face label fitted for a slot is ShortLabel's answer
// whatever the slot fitted last, so a new label, a new cell width, a label
// fitted for another slot and a return to an earlier label each read fresh.
func TestShortFaceLabel_MatchesShortLabelAcrossChanges(t *testing.T) {
	t.Cleanup(func() {
		shortMemosMu.Lock()
		defer shortMemosMu.Unlock()
		delete(shortMemos, `memo-a`)
		delete(shortMemos, `memo-b`)
	})
	for _, c := range []struct {
		slot, label string
		cells       int
	}{
		{`memo-a`, `Interact`, 6},
		{`memo-a`, `Interact`, 6},
		{`memo-a`, `Interact`, 8},
		{`memo-a`, `Pick lock`, 8},
		{`memo-b`, `Containers`, 6},
		{`memo-a`, `Interact`, 6},
		{`memo-a`, `Interact`, 0},
	} {
		require.Equal(t, ShortLabel(c.label, c.cells), shortFaceLabel(c.slot, c.label, c.cells), "%+v", c)
	}
}
