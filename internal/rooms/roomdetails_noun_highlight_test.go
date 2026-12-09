package rooms

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/colorpatterns"
	"github.com/GoMudEngine/GoMud/internal/mutators"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/GoMudEngine/ansitags"
)

// tagInsideTag matches an ansi open tag whose attributes hold another '<',
// which is what noun highlighting wrote when it ran over the minimap.
var tagInsideTag = regexp.MustCompile(`<ansi [^>]*<`)

func nounHighlightRoom(t *testing.T) (*Room, *users.UserRecord) {
	t.Helper()
	t.Cleanup(seedRegistry())
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{
		7492: users.NewTestUser(7492, "nouner", "Nouner", 97492),
	}))
	r := roomManager.rooms[1]
	r.Description = "A dark room opens onto a cave."
	r.Nouns = map[string]string{"water": "Cold water.", "cave": "A cave.", "room": "A room."}
	return r, users.GetByUserId(7492)
}

func mapTile(slug string, symbol string) string {
	return `<ansi fg="map-room"><ansi fg="map-` + slug + `" bg="mapbg-` + slug + `">` + symbol + `</ansi></ansi>`
}

// #455: noun highlighting ran over each description line after the
// minimap had been appended to it, so a noun missing from the description
// ("water") matched inside a map tag: fg="map-deep-water" became
// fg="map-deep-<ansi fg="noun">water</ansi>" and the tag printed as text.
func TestGetDetails_NounHighlightSkipsTheMinimap(t *testing.T) {
	r, viewer := nounHighlightRoom(t)
	row := mapTile("deep-water", "~") + mapTile("cave", "C") + mapTile("deep-water", "~")
	tinymap := []string{row, row, row}

	desc := GetDetails(r, viewer, tinymap).Description
	if m := tagInsideTag.FindString(desc); m != "" {
		t.Fatalf("a tag is written inside another tag's attribute (%q) in %q", m, desc)
	}
	if strings.Count(desc, `fg="map-deep-water"`) != 6 || strings.Count(desc, `fg="map-cave"`) != 3 {
		t.Errorf("the minimap tags were rewritten: %q", desc)
	}
	for _, noun := range []string{"room", "cave"} {
		if !strings.Contains(desc, `<ansi fg="noun">`+noun+`</ansi>`) {
			t.Errorf("noun %q is not highlighted in the description: %q", noun, desc)
		}
	}
}

// nounModifierRoom puts room 1 of seedRegistry under one description
// modifier coloured by a seeded pattern.
func nounModifierRoom(t *testing.T, mod *mutators.TextModifier) (*Room, *users.UserRecord) {
	t.Helper()
	r, viewer := nounHighlightRoom(t)
	seedNounModifier(t, mod)
	return r, viewer
}

// seedNounModifier puts the test zone under one description modifier, with
// the seeded pattern test-flame for it to colour with.
func seedNounModifier(t *testing.T, mod *mutators.TextModifier) {
	t.Helper()
	t.Cleanup(colorpatterns.SeedPatternsForTest(map[string][]int{"test-flame": {196, 202, 208}}))
	t.Cleanup(mutators.SeedSpecsForTest(mutators.MutatorSpec{
		MutatorId:           "test-noun-modifier",
		DescriptionModifier: mod,
	}))
	GetZoneConfig("TestZone").Mutators.Add("test-noun-modifier")
}

// descriptionUnderColouredModifier is r's description as viewer sees it
// with text appended by a modifier coloured test-flame.
func descriptionUnderColouredModifier(t *testing.T, r *Room, viewer *users.UserRecord, text string) string {
	t.Helper()
	seedNounModifier(t, &mutators.TextModifier{
		Behavior:     mutators.TextAppend,
		Text:         text,
		ColorPattern: "test-flame",
	})
	return GetDetails(r, viewer).Description
}

// A recolour-only modifier (the default world's wildfire: replace with no
// text) coloured the description before nouns were highlighted, so the
// pattern's per-rune tags hid every noun from the highlighter.
func TestGetDetails_NounsHighlightUnderARecolourModifier(t *testing.T) {
	for _, tinymap := range [][]string{nil, {"~~~", "~~~"}} {
		r, viewer := nounModifierRoom(t, &mutators.TextModifier{
			Behavior:     mutators.TextReplace,
			ColorPattern: "test-flame",
		})
		var desc string
		if tinymap == nil {
			desc = GetDetails(r, viewer).Description
		} else {
			desc = GetDetails(r, viewer, tinymap).Description
		}
		for _, noun := range []string{"room", "cave"} {
			if !strings.Contains(desc, `<ansi fg="noun">`+noun+`</ansi>`) {
				t.Errorf("minimap=%v: noun %q is not highlighted under the recolour: %q", tinymap != nil, noun, desc)
			}
		}
		if m := tagInsideTag.FindString(desc); m != "" {
			t.Errorf("minimap=%v: a tag is written inside another tag (%q): %q", tinymap != nil, m, desc)
		}
	}
}

// A noun inside a coloured modifier's own text is highlighted like one in
// the description.
func TestGetDetails_NounsHighlightInsideAColouredModifier(t *testing.T) {
	r, viewer := nounHighlightRoom(t)
	desc := descriptionUnderColouredModifier(t, r, viewer, "Smoke rolls over the water.")
	if !strings.Contains(desc, `<ansi fg="noun">water</ansi>`) {
		t.Errorf("the noun in the coloured modifier is not highlighted: %q", desc)
	}
}

// Every line of a lit description holds whole noun tags: a noun the wrap
// splits is closed at the line's end and reopened on the next (3n).
func assertBalancedNounTags(t *testing.T, desc string) {
	t.Helper()
	for line := range strings.SplitSeq(desc, "\n") {
		if !nounTagsClosed(line) {
			t.Errorf("unbalanced noun tag on line %q", line)
		}
		if tagInsideTag.MatchString(line) {
			t.Errorf("tag inside a tag on line %q", line)
		}
	}
}

// nounTagsClosed reports whether every noun open on line has its own close:
// the next tag after it is </ansi>, since a noun span holds no "<". A stray
// authored close elsewhere on the line does not count.
func nounTagsClosed(line string) bool {
	for rest := line; ; {
		_, after, found := strings.Cut(rest, `<ansi fg="noun">`)
		if !found {
			return true
		}
		if !strings.HasPrefix(after[strings.IndexByte(after+"<", '<'):], `</ansi>`) {
			return false
		}
		rest = after
	}
}

func TestNounTagsClosed_CountsOnlyTheNounsOwnClose(t *testing.T) {
	for line, want := range map[string]bool{
		`a <ansi fg="noun">well</ansi> here`:                         true,
		`a <ansi fg="noun">well here`:                                false,
		`<ansi fg="noun">well <ansi fg="itemname">bucket</ansi>`:     false,
		`stray</ansi> and a <ansi fg="noun">well`:                    false,
		`<ansi fg="noun">a</ansi> <ansi fg="noun">b</ansi>`:          true,
		`<ansi fg="noun">a</ansi> <ansi fg="noun">b`:                 false,
		`<ansi fg="itemname"><ansi fg="noun">page</ansi></ansi> has`: true,
	} {
		if got := nounTagsClosed(line); got != want {
			t.Errorf("nounTagsClosed(%q) = %v, want %v", line, got, want)
		}
	}
}

// splitFiller is the "x " pairs that put "the market" at the end of a line
// of width w and push " cross" onto the next: 2k+10 <= w < 2k+16.
func splitFiller(w int) string { return strings.Repeat("x ", (w-12)/2) }

// assertNounSplit requires "market" lit at the end of one line and "cross"
// lit at the start of the next: the wrap really split the noun.
func assertNounSplit(t *testing.T, desc string) {
	t.Helper()
	lines := strings.Split(desc, "\n")
	for i := 0; i+1 < len(lines); i++ {
		if strings.Contains(lines[i], `<ansi fg="noun">market</ansi>`) && strings.Contains(lines[i+1], `<ansi fg="noun">cross</ansi>`) {
			return
		}
	}
	t.Fatalf("the noun was not split across two lit lines: %q", desc)
}

// besideMapWidth is the width the description wraps at beside the minimap:
// GetDetails takes the viewer's width less the 7 columns it reserves for the
// map and one column of padding (roomdetails.go, the minimap-beside branch).
// The reserve does not depend on the map rows passed, so none are taken.
func besideMapWidth(viewer *users.UserRecord) int {
	return viewer.WrapWidth() - 7 - 1
}

// narrowViewer makes viewer narrow enough (minimapAboveWidth) for the
// minimap to go above the description.
func narrowViewer(t *testing.T, viewer *users.UserRecord) {
	t.Helper()
	viewer.LineWidth = minimapAboveWidth - 2
	if viewer.WrapWidth() > minimapAboveWidth {
		t.Fatalf("viewer still wraps at %d, over %d", viewer.WrapWidth(), minimapAboveWidth)
	}
}

func TestGetDetails_ANounAcrossTheWrapIsLitOnBothLines(t *testing.T) {
	r, viewer := nounHighlightRoom(t)
	r.Description = splitFiller(viewer.WrapWidth()) + "the market cross stands here."
	r.Nouns = map[string]string{"the market cross": "A cross."}
	desc := GetDetails(r, viewer).Description
	assertNounSplit(t, desc)
	if strings.Contains(desc, `<ansi fg="noun"></ansi>`) {
		t.Errorf("an empty noun tag: %q", desc)
	}
	if strings.Contains(desc, `<ansi fg="noun">the`) {
		t.Errorf("the article is lit: %q", desc)
	}
	assertBalancedNounTags(t, desc)
	for line := range strings.SplitSeq(desc, "\n") {
		if util.VisibleWidth(line) > viewer.WrapWidth() {
			t.Errorf("line over the wrap width: %q", line)
		}
	}
}

// visibleLines is desc's lines with every tag stripped (the game's own
// stripper, ansitags.StripTags).
func visibleLines(lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = ansitags.Parse(l, ansitags.StripTags)
	}
	return out
}

// A lit noun with a contraction straight after it ("lake's", room 4113)
// wraps as one word, as it does unlit: util.SplitString keeps \w+'\w+
// together only when no tag sits inside it, so "lake</ansi>'s" broke into
// "lake'" and "s" at a fold (Task 2 review). The span lit is still the noun.
func TestGetDetails_AContractionAfterANounWrapsAsOneWord(t *testing.T) {
	cases := []struct {
		name, noun, head, tail, lit string
	}{
		{"straight 's", "lake", "the lake'", "s eastern retaining wall.", `<ansi fg="noun">lake</ansi>'s`},
		{"curly ’s", "lake", "the lake’", "s eastern retaining wall.", `<ansi fg="noun">lake</ansi>’s`},
		{"'ll", "lake", "the lake'", "ll freeze by winter.", `<ansi fg="noun">lake</ansi>'ll`},
		{"plural possessive", "stalls", "the stalls", "' awnings flap.", `<ansi fg="noun">stalls</ansi>'`},
		// Task 10b: SplitString glues a word to the run of spaces and
		// punctuation after it ("saplings (", room 4160; "marsh-water (",
		// 4177) only when no tag sits between, so the noun's close moved the
		// fold. A word holding an apostrophe ("lake's") is glued to the run
		// before it instead and keeps no run after it, lit or not.
		{"a paren after the noun", "saplings", "the saplings", " (oak and birch both).", `<ansi fg="noun">saplings</ansi> (oak`},
		{"a paren after a contraction", "lake", "the lake's", " (east) wall.", `<ansi fg="noun">lake</ansi>'s`},
		{"a spaced dash after the noun", "well", "the well", " - dry now.", `<ansi fg="noun">well</ansi> - dry`},
		{"a spaced dash at the fold", "well", "the well - ", "dry now.", `<ansi fg="noun">well</ansi> -`},
		// Task 10c: SplitString trims a line at a fold, never a paragraph's
		// last line, so a run that ends the text keeps its space lit too.
		{"a spaced dash ends the text", "well", "the old stone well - ", "", `<ansi fg="noun">well</ansi> - `},
	}
	for _, c := range cases {
		for _, w := range []int{33, 34, 49, 50} {
			// The head ends exactly at the fold: "x " pairs fill the rest.
			gap := w - util.VisibleWidth(c.head)
			if gap%2 != 0 {
				continue
			}
			r, viewer := nounHighlightRoom(t)
			viewer.LineWidth = w
			r.Nouns = map[string]string{c.noun: "x"}
			r.Description = strings.Repeat("x ", gap/2) + c.head + c.tail
			got := strings.Split(GetDetails(r, viewer).Description, "\n")
			want := util.SplitString(r.Description, w)
			if !slices.Equal(visibleLines(got), visibleLines(want)) {
				t.Errorf("%s at %d: the lit text wraps differently\n got %q\nwant %q", c.name, w, got, want)
			}
			if joined := strings.Join(got, "\n"); !strings.Contains(joined, c.lit) {
				t.Errorf("%s at %d: want %s in %q", c.name, w, c.lit, joined)
			}
			for _, l := range got {
				if !nounTagsClosed(l) {
					t.Errorf("%s at %d: unbalanced noun tag on %q", c.name, w, l)
				}
			}
		}
	}
}

func TestGetDetails_KeysWithArticlesAndHyphensAreLit(t *testing.T) {
	r, viewer := nounHighlightRoom(t)
	r.Description = "Stalls ring the square, and a low well-trough catches water."
	r.Nouns = map[string]string{"the stalls": "x", "the well trough": "y"}
	desc := GetDetails(r, viewer).Description
	for _, want := range []string{`<ansi fg="noun">Stalls</ansi>`, `<ansi fg="noun">well-trough</ansi>`} {
		if !strings.Contains(desc, want) {
			t.Errorf("missing %s in %q", want, desc)
		}
	}
}

func TestGetDetails_ANounAcrossTheWrapBesideAndAboveTheMinimap(t *testing.T) {
	r, viewer := nounHighlightRoom(t)
	r.Nouns = map[string]string{"the market cross": "A cross."}
	row := mapTile("deep-water", "~") + mapTile("cave", "C") + mapTile("deep-water", "~")
	r.Description = splitFiller(besideMapWidth(viewer)) + "the market cross stands here."
	desc := GetDetails(r, viewer, []string{row, row, row}).Description
	assertNounSplit(t, desc)
	assertBalancedNounTags(t, desc)
	// The minimap above the text: a viewer at or under minimapAboveWidth.
	narrowViewer(t, viewer)
	r.Description = splitFiller(viewer.WrapWidth()) + "the market cross stands here."
	desc = GetDetails(r, viewer, []string{row, row, row}).Description
	assertNounSplit(t, desc)
	assertBalancedNounTags(t, desc)
}

func TestGetDetails_ANounAcrossTheWrapInAColouredModifierStaysWhole(t *testing.T) {
	r, viewer := nounHighlightRoom(t)
	r.Nouns = map[string]string{"the market cross": "A cross."}
	desc := descriptionUnderColouredModifier(t, r, viewer, splitFiller(viewer.WrapWidth())+"the market cross.")
	assertNounSplit(t, desc)
	assertBalancedNounTags(t, desc)
}
