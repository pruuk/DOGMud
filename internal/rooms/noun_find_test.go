package rooms

import (
	"slices"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/util"
)

func TestHighlightNouns_FindsNounsAsTheMatcherDoes(t *testing.T) {
	tag := func(s string) string { return `<ansi fg="noun">` + s + `</ansi>` }
	cases := []struct {
		name  string
		text  string
		nouns map[string]string
		want  string
	}{
		{"article dropped, case ignored", "Stalls ring the space.", map[string]string{"the stalls": "x"}, tag("Stalls") + " ring the space."},
		// items.NameWithoutArticle is the one article stripper: "some" too.
		{"some is an article too", "a few barrels", map[string]string{"some barrels": "x"}, "a few " + tag("barrels")},
		{"the article is never lit", "Walk past the stalls.", map[string]string{"the stalls": "x"}, "Walk past the " + tag("stalls") + "."},
		{"hyphen matches space", "a low well-trough catches", map[string]string{"the well trough": "x"}, "a low " + tag("well-trough") + " catches"},
		{"space matches hyphen", "the nave lamps glow", map[string]string{"nave-lamps": "x"}, "the " + tag("nave lamps") + " glow"},
		// Owner 2026-12-07, "Full names only": a plural or singular spelling
		// and one word of a longer name are never lit.
		{"a plural is never lit", "two old barrels", map[string]string{"barrel": "x"}, "two old barrels"},
		{"a singular is never lit", "one barrel", map[string]string{"barrels": "x"}, "one barrel"},
		{"one word of a longer name is never lit", "two grizzled farmers argue", map[string]string{"the feuding farmers": "x"}, "two grizzled farmers argue"},
		{"the full name lit, a lone word not", "the old market cross and a cross", map[string]string{"the market cross": "x"}, "the old " + tag("market cross") + " and a cross"},
		{"whole words only", "you cannot afford it", map[string]string{"ford": "x"}, "you cannot afford it"},
		{"never inside a hyphenated compound", "the lake-wind blows", map[string]string{"lake": "x"}, "the lake-wind blows"},
		// Owner 2026-12-08, "Pay it": no noun spans any line break in the
		// text. A folded YAML paragraph break parses to one "\n"; a literal
		// (|) text keeps each line end as "\n". foldForSearch leaves "\n" as
		// it is and no form holds one (util.NounFold), so neither is crossed.
		{"never across a paragraph break", "the old\nwell stands", map[string]string{"old well": "x"}, "the old\nwell stands"},
		{"longest first", "Still deep water here, and water.", map[string]string{"water": "", "deep water": ""}, "Still " + tag("deep water") + " here, and " + tag("water") + "."},
		{"lit once per text", "a stone, a stone", map[string]string{"stone": "x"}, "a " + tag("stone") + ", a stone"},
		{"never inside markup", `<ansi fg="map-deep-water">~</ansi> water`, map[string]string{"water": "x"}, `<ansi fg="map-deep-water">~</ansi> ` + tag("water")},
		{"a key and a longer key ending in it", "a bench and a patient bench", map[string]string{"bench": "x", "patient bench": "y"}, "a " + tag("bench") + " and a " + tag("patient bench")},
		{"alias keys are found too", "a floor board creaks", map[string]string{"floorboard": "x", "floor board": ":floorboard"}, "a " + tag("floor board") + " creaks"},
		{"a noun and its alias lit once", "the flagstones and the floor", map[string]string{"floor": "x", "flagstones": ":floor"}, "the " + tag("flagstones") + " and the floor"},
		// BAR round 7: the longer alias, found later, must not beat the
		// noun's own earlier mention.
		{"lit at its first mention, by any of its names", "the floor, then flagstones", map[string]string{"floor": "x", "flagstones": ":floor"}, "the " + tag("floor") + ", then flagstones"},
		// Task 1 review: a short noun with a long alias must not claim before
		// a longer noun; the longest form found in the text claims first.
		{"a long alias does not lend its length to a short find", "the stone floor", map[string]string{"floor": "x", "worn flagstones": ":floor", "stone floor": "y"}, "the " + tag("stone floor")},
		{"a hyphenated key is lit whole only", "open to the south; a lean-to", map[string]string{"lean-to": "x"}, "open to the south; a " + tag("lean-to")},
		{"apostrophe key", "the potter's wheel turns", map[string]string{"the potter's wheel": "x"}, "the " + tag("potter's wheel") + " turns"},
		// The shipped case: 6411's literal "grate" text breaks "knotted / rope".
		{"never across a literal text's line end", "The knotted\nrope hangs.", map[string]string{"knotted rope": "x"}, "The knotted\nrope hangs."},
		{"never inside a kept command tag", `type <ansi fg="command">enter portal</ansi> by the portal`, map[string]string{"portal": "x"}, `type <ansi fg="command">enter portal</ansi> by the ` + tag("portal")},
		// Task 10b: a kept tag with other attributes, after or before its fg,
		// still blocks (every shipped kept tag is the plain form).
		{"never inside a kept tag with a bg after its fg", `type <ansi fg="command" bg="black">look anvil</ansi> by the anvil`, map[string]string{"anvil": "x"}, `type <ansi fg="command" bg="black">look anvil</ansi> by the ` + tag("anvil")},
		{"never inside a kept tag with a bg before its fg", `type <ansi bg="black" fg="command">look anvil</ansi> by the anvil`, map[string]string{"anvil": "x"}, `type <ansi bg="black" fg="command">look anvil</ansi> by the ` + tag("anvil")},
		{"never inside a creature name", `<ansi fg="mobname">the gate guard</ansi> at the gate`, map[string]string{"gate": "x"}, `<ansi fg="mobname">the gate guard</ansi> at the ` + tag("gate")},
		{"nothing to find", "plain text", map[string]string{"cave": "x"}, "plain text"},
		// Skeptics A-009: a typographic quote or dash beside a word is
		// punctuation, not a letter (no shipped room text holds one today).
		{"curly quotes around a noun", "a ‘well’ here", map[string]string{"well": "x"}, "a ‘" + tag("well") + "’ here"},
		{"an em or en dash beside a noun", "the gate—and the cairn–beyond", map[string]string{"gate": "x", "cairn": "y"}, "the " + tag("gate") + "—and the " + tag("cairn") + "–beyond"},
		// Task 1 review: word characters are messaging.IsNameRune's, so any
		// non-letter mark beside a noun is punctuation and any letter joins.
		{"curly double quotes around a noun", "a “well” here", map[string]string{"well": "x"}, "a “" + tag("well") + "” here"},
		{"an ellipsis after a noun", "the well… gone", map[string]string{"well": "x"}, "the " + tag("well") + "… gone"},
		{"a no-break space before a noun", "the well here", map[string]string{"well": "x"}, "the " + tag("well") + " here"},
		{"an ASCII letter before a noun joins it", "élgate", map[string]string{"gate": "x"}, "élgate"},
		{"a non-ASCII letter before a noun joins it", "a égate", map[string]string{"gate": "x"}, "a égate"},
	}
	for _, c := range cases {
		if got := HighlightNouns(c.text, c.nouns); got != c.want {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}

func TestHighlightItemNouns_LightsTheKeyAsWritten(t *testing.T) {
	// Character.FindItemNoun matches the typed word exactly, so only text
	// that is the key as written (case ignored) is lit.
	tag := func(s string) string { return `<ansi fg="noun">` + s + `</ansi>` }
	cases := []struct {
		text  string
		nouns map[string]string
		want  string
	}{
		{"Its Hood is up.", map[string]string{"hood": "x"}, "Its " + tag("Hood") + " is up."},
		{"Two hoods hang here.", map[string]string{"hood": "x"}, "Two hoods hang here."},
		{"Its hood is up.", map[string]string{"the hood": "x"}, "Its hood is up."},
		{"a chain-mail shirt", map[string]string{"chain-mail": "x"}, "a " + tag("chain-mail") + " shirt"},
		{"a chain mail shirt", map[string]string{"chain-mail": "x"}, "a chain mail shirt"},
	}
	for _, c := range cases {
		if got := HighlightItemNouns(c.text, c.nouns); got != c.want {
			t.Errorf("%q %v:\n got %q\nwant %q", c.text, c.nouns, got, c.want)
		}
	}
}

func TestRoomHighlightText_IsTheFinderOnTheRoomsNouns(t *testing.T) {
	r := &Room{Nouns: map[string]string{"the iron gate": "x"}}
	text := "The iron gate creaks beyond the gate."
	if got, want := r.HighlightText(text), HighlightNouns(text, r.Nouns); got != want {
		t.Fatalf("HighlightText = %q, want %q", got, want)
	}
}

func TestNounSpans_AreSortedAndKeyedByTheNoun(t *testing.T) {
	spans := FindNounSpans("Stalls ring the old market cross.", map[string]string{"the stalls": "", "the market cross": ""})
	if len(spans) != 2 || spans[0].Key != "the stalls" || spans[1].Key != "the market cross" || spans[0].Start != 0 {
		t.Fatalf("spans = %+v", spans)
	}
	// an alias's span carries the noun it names
	spans = FindNounSpans("a floor board creaks", map[string]string{"floorboard": "x", "floor board": ":floorboard"})
	if len(spans) != 1 || spans[0].Key != "floorboard" {
		t.Fatalf("alias spans = %+v", spans)
	}
}

func TestBalanceNounTags(t *testing.T) {
	const open, closeTag = `<ansi fg="noun">`, `</ansi>`
	cases := []struct {
		name  string
		lines []string
		want  []string
	}{
		{"a tag over three lines",
			[]string{"x " + open + "old", "market", "cross" + closeTag + " here"},
			[]string{"x " + open + "old" + closeTag, open + "market" + closeTag, open + "cross" + closeTag + " here"}},
		{"a bare open tag at a line's end moves down",
			[]string{"x the " + open, "market cross" + closeTag + " here"},
			[]string{"x the", open + "market cross" + closeTag + " here"}},
		{"whole tags and untagged lines are unchanged",
			[]string{"plain line", "a " + open + "well" + closeTag + " here", ""},
			[]string{"plain line", "a " + open + "well" + closeTag + " here", ""}},
	}
	for _, c := range cases {
		got := BalanceNounTags(append([]string{}, c.lines...))
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}

func TestHoldNounContractions_RoundTripsAndMovesOnlyHeldCloses(t *testing.T) {
	const open, closeTag = `<ansi fg="noun">`, `</ansi>`
	cases := []struct{ lit, held string }{
		{"the " + open + "lake" + closeTag + "'s wall", "the " + open + "lake's" + `</ansi held="2">` + " wall"},
		{open + "lake" + closeTag + "’s", open + "lake’s" + `</ansi held="4">`},
		{open + "lake" + closeTag + "'ll've go", open + "lake'll've" + `</ansi held="6">` + " go"},
		// a plural's bare apostrophe, a key ending in 's, an authored close
		{open + "stalls" + closeTag + "' awnings", open + "stalls" + closeTag + "' awnings"},
		{open + "candlemaker's" + closeTag + " shop", open + "candlemaker's" + closeTag + " shop"},
		{`<ansi fg="itemname">lake</ansi>'s`, `<ansi fg="itemname">lake</ansi>'s`},
		// Task 10b: a run SplitString glues to the word unlit but not across
		// a close (punctuation, not first) is held; one that starts with
		// punctuation, or follows a word holding an apostrophe, is not.
		{open + "saplings" + closeTag + " (oak", open + "saplings (" + `</ansi held="2">` + "oak"},
		// a run's trailing spaces are not counted in held (Task 10c)
		{open + "well" + closeTag + " - dry", open + "well - " + `</ansi held="2">` + "dry"},
		{open + "well" + closeTag + ", dry", open + "well" + closeTag + ", dry"},
		{open + "well" + closeTag + " dry", open + "well" + closeTag + " dry"},
		{open + "candlemaker's" + closeTag + " (shop", open + "candlemaker's" + closeTag + " (shop"},
		{open + "lake" + closeTag + "'s (east", open + "lake's" + `</ansi held="2">` + " (east"},
	}
	for _, c := range cases {
		held := HoldNounContractions(c.lit)
		if held != c.held {
			t.Errorf("Hold(%q) = %q, want %q", c.lit, held, c.held)
		}
		if got := ReleaseNounContractions([]string{held}); got[0] != c.lit {
			t.Errorf("Release(%q) = %q, want %q", held, got[0], c.lit)
		}
	}
	// Each line is released on its own: a noun split by the wrap.
	got := ReleaseNounContractions([]string{"x " + open + "market", `cross's</ansi held="2"> here`})
	if want := []string{"x " + open + "market", "cross" + closeTag + "'s here"}; !slices.Equal(got, want) {
		t.Errorf("split release = %q, want %q", got, want)
	}
	// A held close that ends its line no longer shields the run's trailing
	// space from the wrap's trim.
	got = ReleaseNounContractions([]string{"the " + open + "well - " + `</ansi held="2">`, "dry"})
	if want := []string{"the " + open + "well" + closeTag + " -", "dry"}; !slices.Equal(got, want) {
		t.Errorf("release at a line end = %q, want %q", got, want)
	}
	// Task 10c: a paragraph's last line keeps the space, as SplitString
	// does; a run whose space the wrap dropped (after a word wider than the
	// line) still puts the close straight after the noun.
	got = ReleaseNounContractions([]string{"x", "the " + open + "well - " + `</ansi held="2">`})
	if want := []string{"x", "the " + open + "well" + closeTag + " - "}; !slices.Equal(got, want) {
		t.Errorf("release at a paragraph end = %q, want %q", got, want)
	}
	got = ReleaseNounContractions([]string{open + "well -" + `</ansi held="2">`})
	if want := []string{open + "well" + closeTag + " -"}; !slices.Equal(got, want) {
		t.Errorf("release with the space dropped = %q, want %q", got, want)
	}
}

// WrapLitText trims a held run's trailing space only where util.SplitString
// trims, at a fold, never at a paragraph's end (Task 10c, review M1): the
// lit lines show what the unlit lines show.
func TestWrapLitText_KeepsAParagraphEndAsSplitStringDoes(t *testing.T) {
	r := &Room{Nouns: map[string]string{"well": "x"}}
	for _, c := range []struct {
		text  string
		width int
	}{
		{"the old stone well - ", 40},
		{"the old stone well - \nNext line here.", 40},
		{"the old stone well - dry now and for good.", 20},
		{"the old stone well - ", 10},
		// a word wider than the line ("well - " at 6): SplitString trims it,
		// last line or not
		{"the old stone well - ", 6},
		{"the old stone well - \nNext line here.", 6},
	} {
		lit := WrapLitText(r.HighlightText(c.text), c.width)
		want := util.SplitString(c.text, c.width)
		if got := visibleLines(lit); !slices.Equal(got, want) {
			t.Errorf("%q at %d: lit %q, unlit %q", c.text, c.width, got, want)
		}
		// The close goes back after the noun, not into it.
		if !slices.ContainsFunc(lit, func(l string) bool { return strings.Contains(l, `<ansi fg="noun">well</ansi>`) }) {
			t.Errorf("%q at %d: the noun is not lit whole: %q", c.text, c.width, lit)
		}
	}
}

func TestKeptRoomTextTags_AreTheFindersSkipList(t *testing.T) {
	for _, fg := range KeptRoomTextTags {
		text := `<ansi fg="` + fg + `">gate</ansi> by the gate`
		if got := HighlightNouns(text, map[string]string{"gate": "x"}); got != `<ansi fg="`+fg+`">gate</ansi> by the <ansi fg="noun">gate</ansi>` {
			t.Errorf("kept tag %q: %q", fg, got)
		}
	}
	if IsKeptRoomTextTag(`itemname`) || !IsKeptRoomTextTag(`mobname`) {
		t.Error("IsKeptRoomTextTag disagrees with KeptRoomTextTags")
	}
}

// One "the" rule wherever a noun is named (owner 2026-12-08, "yes"): "the "
// before a bare key, none before a key with its own article or a capital
// letter. A possessive common noun takes "the" like any other (owner
// 2026-12-08, "yes, drop that rule for the possessive"): "the jeweler's
// bench", while "Elgar's grave" keeps none by its capital.
func TestNounWithThe(t *testing.T) {
	for key, want := range map[string]string{
		"loose stone":       "the loose stone",
		"a cache":           "a cache",
		"the market cross":  "the market cross",
		"Elgar's grave":     "Elgar's grave",
		"Blooming":          "Blooming",
		"cooper's yard":     "the cooper's yard",
		"jeweler's bench":   "the jeweler's bench",
		"workers' cottages": "the workers' cottages",
		"some herbs":        "some herbs",
		"stalls' awnings":   "the stalls' awnings",
		"Elgar’s grave":     "Elgar’s grave",
	} {
		if got := NounWithThe(key); got != want {
			t.Errorf("NounWithThe(%q) = %q, want %q", key, got, want)
		}
	}
}

// The lit form keeps the article out of the noun tag, as the finder never
// lights an article.
func TestNounWithTheLit(t *testing.T) {
	for key, want := range map[string]string{
		"loose stone":      `the <ansi fg="noun">loose stone</ansi>`,
		"the market cross": `the <ansi fg="noun">market cross</ansi>`,
		"a cache":          `a <ansi fg="noun">cache</ansi>`,
		"Elgar's grave":    `<ansi fg="noun">Elgar's grave</ansi>`,
		"cooper's yard":    `the <ansi fg="noun">cooper's yard</ansi>`,
	} {
		if got := NounWithTheLit(key); got != want {
			t.Errorf("NounWithTheLit(%q) = %q, want %q", key, got, want)
		}
	}
}
