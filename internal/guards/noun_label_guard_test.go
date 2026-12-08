package guards

import (
	"cmp"
	"fmt"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
)

// Which zones are checked, the room files and the game data come from
// noun_zones_test.go (Task 9), shared with the world test: one pending list,
// one NOUN_GUARD_ZONE, one loader. The cell width is
// buttons.NarrowestCellChars and the fit check buttons.FitsAsWritten.

// A hand colour tag in room text is any <ansi ...> open tag
// (rooms.ColourTags, the finder's own reading of a tag). Only those whose fg
// rooms.KeptRoomTextTags names (mobname, a creature; command, a command to
// type) may stay, whatever other attributes they carry; every other colour
// gave way to the noun finder (owner 2026-12-07: "convert them", "Keep
// creature names").

func TestNounLabels_EveryNounFitsIsNamedAndIsTheOnlyHighlight(t *testing.T) {
	loadNounWorldData(t) // keywords: the exit check calls findExitByName; mob specs: SpawnedMobNames
	zones, checked := nounZonesToCheck(t)
	for _, z := range zones {
		problems, loaded, onDisk := zoneNounProblems(t, z)
		if loaded != onDisk {
			t.Errorf("%s: loaded %d rooms of %d room files on disk: a file was skipped", z, loaded, onDisk)
		}
		if !checked[z] {
			continue
		}
		for _, p := range problems {
			t.Errorf("%s: %s", z, p)
		}
	}
}

// zoneNounProblems is every 3n label rule the rooms of zone break, with how
// many rooms loaded and how many room files are on disk (nounRoomFiles).
func zoneNounProblems(t *testing.T, zone string) (problems []string, loaded, onDisk int) {
	t.Helper()
	rs, onDisk := nounRoomFiles(t, zone)
	for _, r := range rs {
		problems = append(problems, roomNounProblems(r)...)
	}
	return problems, len(rs), onDisk
}

// roomNounProblems is every 3n rule r breaks.
func roomNounProblems(r *rooms.Room) []string {
	var out []string
	placed := r.PlacedNouns()
	shown := map[string]string{}
	figures := r.SpawnedMobNames()
	seer := seerWhoFoundAll(r)
	check := func(key string, hidden bool) {
		// Placement first, for every noun a left-out one included (skeptics
		// A-006: spec section 3 makes no exception for it).
		if !hidden && !placed[key] {
			out = append(out, fmt.Sprintf("room %d: %q is not found in the room description or another noun's text (an idle line alone does not place a noun): name it there or rename it", r.RoomId, key))
		}
		// A written label that shows nothing or holds markup (Task 10b).
		// NounButtonText already falls back to the key for a blank one.
		label, written := r.NounLabels[key]
		if written {
			if strings.TrimSpace(label) == `` {
				out = append(out, fmt.Sprintf("room %d: %q has a blank label: write the button text or drop the noun_labels entry", r.RoomId, key))
				written = false
			} else if strings.Contains(label, `<`) {
				out = append(out, fmt.Sprintf("room %d: %q has a label holding markup (%q): a label is plain text", r.RoomId, key, label))
				return // its fit, clash and name would only measure the markup
			}
		}
		if r.NounLeftOffDeck(nil, key, figures) {
			return // no button shows it (Task 7, the same rule), so fit, clash and name do not apply; the review lists it (Task 12 list 6)
		}
		text := messaging.CapitalizeStart(r.NounButtonText(key))
		fits := buttons.FitsAsWritten(text, buttons.NarrowestCellChars)
		if !fits {
			out = append(out, fmt.Sprintf("room %d: %q shows %q, which does not fit two lines of %d on its own breaks: add or fix its noun_labels entry", r.RoomId, key, text, buttons.NarrowestCellChars))
		}
		if other, ok := shown[text]; ok {
			out = append(out, fmt.Sprintf("room %d: %q and %q both show %q", r.RoomId, other, key, text))
		}
		shown[text] = key
		// A label says what the noun is called (owner 2026-12-08, "Neither of
		// those are great outcomes. Add both please"): typing it, a written
		// syllable break joined (buttons.TypedLabel), reaches its own noun
		// through look's resolver, and every word of it is a word of one of
		// the noun's names (Task 10c: look's lenient fallbacks also reach a
		// fragment, "ell" or "w" for "old well"). Both halves compare in
		// lower case, so the verdict never depends on the label's case. A
		// plain word for the noun needs an alias entry (letters: ":the
		// correspondence"). A label that does not fit is fixed first: its
		// break form is not yet known.
		if written && fits {
			typed := strings.ToLower(buttons.TypedLabel(label, buttons.NarrowestCellChars))
			phrase := rooms.TrimLookFiller(typed)
			if got, _, gotHidden := r.FindLookNoun(seer, phrase); got != key || gotHidden != hidden {
				out = append(out, fmt.Sprintf("room %d: %q is labelled %q, but typing %q reaches %s: a label names its noun; for a plain word add an alias entry (%s: \":%s\")", r.RoomId, key, label, typed, lookReaches(got), typed, key))
			} else if named := (hidden && rooms.WordsOfNames(phrase, key)) || (!hidden && r.NounNamedBy(phrase) == key); !named {
				out = append(out, fmt.Sprintf("room %d: %q is labelled %q, but %q is not words of its name: a label is whole words of the noun's key or an alias; for a plain word add an alias entry (%s: \":%s\")", r.RoomId, key, label, typed, typed, key))
			} else if !rooms.ShortensName(typed, labelNames(r, key, hidden)...) {
				// Task 10d (owner 2026-12-08: a label says what the noun is
				// called): the label as typed, no look filler stripped, is the
				// key's or one alias key's words in order with words left out,
				// keeping the head noun. A hidden noun has no alias entry.
				out = append(out, fmt.Sprintf("room %d: %q is labelled %q, but %q is not its name shortened: a label is the key's (or an alias key's) words in order and keeps its last word, the head noun", r.RoomId, key, label, typed))
			}
		}
	}
	for key, v := range r.Nouns {
		if !strings.HasPrefix(v, ":") {
			check(key, false)
		}
	}
	for key := range r.HiddenNouns {
		check(key, true)
	}
	for key := range r.NounLabels {
		v, n := r.Nouns[key]
		_, h := r.HiddenNouns[key]
		switch {
		case !n && !h:
			out = append(out, fmt.Sprintf("room %d: noun_labels key %q is not a noun or hidden noun here", r.RoomId, key))
		case n && strings.HasPrefix(v, `:`):
			// An alias entry gets no button (lineKeys), so its label is never
			// shown (Task 10b).
			out = append(out, fmt.Sprintf("room %d: noun_labels key %q is an alias (%q), which has no button: label its target", r.RoomId, key, v))
		}
	}
	// Every room text a player reads: the description, idle lines, noun
	// text and hidden noun text (both a hidden noun's look text and its
	// found line; Task 10b). An alias's ":target" holds no tag.
	texts := append([]string{r.Description}, r.IdleMessages...)
	for _, v := range r.Nouns {
		texts = append(texts, v)
	}
	for _, h := range r.HiddenNouns {
		texts = append(texts, h.Description, h.HiddenDescription)
	}
	for _, s := range texts {
		for _, tag := range rooms.ColourTags(s) {
			if !rooms.IsKeptRoomTextTag(tag.Fg) {
				out = append(out, fmt.Sprintf("room %d: a hand colour tag %s in its text: remove it; the noun finder lights nouns, and a word worth lighting is made a noun", r.RoomId, s[tag.Start:tag.End]))
			}
		}
	}
	return out
}

// labelNames is the names a label of key is judged against: a hidden
// noun's key alone (a hidden noun has no alias entry), else the room noun's
// key and alias keys (Room.NounNames).
func labelNames(r *rooms.Room, key string, hidden bool) []string {
	if hidden {
		return []string{key}
	}
	return r.NounNames(key)
}

// TestNounLabels_EachRule pins each rule of roomNounProblems on a hand-built
// room: every room but the passing ones breaks exactly one rule, and the
// problem names it.
func TestNounLabels_EachRule(t *testing.T) {
	loadNounWorldData(t) // keywords for the exit check; a mob spec for the creature rule
	templates := mobs.AllMobTemplates()
	if len(templates) == 0 {
		t.Fatal("no mob specs loaded: the creature cases would test nothing")
	}
	mobId := int(templates[0].MobId) // renamed per spawn by SpawnInfo.Name

	type room struct {
		desc   string
		idle   []string
		nouns  map[string]string
		hidden []string
		labels map[string]string
		mob    string // a spawned creature's name
		// each hidden noun's Description (default "Hidden.") and
		// HiddenDescription
		hiddenDesc, hiddenFound string
	}
	build := func(c room) *rooms.Room {
		r := &rooms.Room{RoomId: 9100, Title: `Test`, Description: c.desc, IdleMessages: c.idle, Nouns: c.nouns, NounLabels: c.labels}
		if len(c.hidden) > 0 {
			r.HiddenNouns = map[string]rooms.HiddenNoun{}
			desc := cmp.Or(c.hiddenDesc, `Hidden.`)
			for _, h := range c.hidden {
				r.HiddenNouns[h] = rooms.HiddenNoun{Description: desc, HiddenDescription: c.hiddenFound}
			}
		}
		if c.mob != `` {
			r.SpawnInfo = []rooms.SpawnInfo{{MobId: mobId, Name: c.mob}}
		}
		return r
	}

	for _, tc := range []struct {
		name string
		room room
		want string // the one problem's text; "" for none
	}{
		{`a clean room`,
			room{desc: `The market cross stands by the gate.`, nouns: map[string]string{`the market cross`: `A cross.`, `the gate`: `A gate.`}}, ``},
		{`a label that does not fit`,
			room{desc: `A heap of correspondence.`, nouns: map[string]string{`correspondence`: `Letters.`}},
			`"correspondence" shows "Correspondence", which does not fit`},
		{`a hyphen the label did not write`,
			room{desc: `The banners hang.`, nouns: map[string]string{`the banners`: `Cloth.`}, labels: map[string]string{`the banners`: `ban-ners`}},
			`"the banners" shows "Ban-ners", which does not fit`},
		{`"Root-gap" fits as written`,
			room{desc: `Roots.`, nouns: map[string]string{`roots`: `Roots.`}, hidden: []string{`root-gap`}}, ``},
		{`written labels "ban- ners" and "farm- ers" fit`,
			room{desc: `The banners hang over the feuding farmers.`,
				nouns:  map[string]string{`the banners`: `Cloth.`, `the feuding farmers`: `Farmers.`},
				labels: map[string]string{`the banners`: `ban- ners`, `the feuding farmers`: `farm- ers`}}, ``},
		// Two written labels that clash also fail the label rule below (one
		// word reaches one noun), so the clash is pinned on two keys whose
		// text rule A gives alike.
		{`two nouns showing the same text`,
			room{desc: `A well and the well again.`,
				nouns: map[string]string{`the well`: `A well.`, `well`: `A well.`}},
			`both show "Well"`},
		{`a noun not named in its text`,
			room{desc: `A bare room.`, nouns: map[string]string{`anvil`: `An anvil.`}},
			`"anvil" is not found in the room description or another noun's text`},
		// Owner 2026-12-08 ("Neither of those are great outcomes. Add both
		// please"): an idle line alone does not place a noun; the room
		// description or another noun's text must name it.
		{`a noun named only in an idle line`,
			room{desc: `A bare room.`, idle: []string{`The anvil rings.`}, nouns: map[string]string{`anvil`: `An anvil.`}},
			`"anvil" is not found in the room description or another noun's text`},
		{`a noun named in the description`,
			room{desc: `The anvil rings.`, idle: []string{`The anvil rings.`}, nouns: map[string]string{`anvil`: `An anvil.`}}, ``},
		{`a noun named only in another noun's text`,
			room{desc: `A forge glows.`, nouns: map[string]string{`forge`: `The anvil sits by it.`, `anvil`: `An anvil.`}}, ``},
		{`a noun named only in a hidden noun's text`,
			room{desc: `A forge glows.`, nouns: map[string]string{`forge`: `A forge.`, `anvil`: `An anvil.`}, hidden: []string{`root-gap`}, hiddenDesc: `It runs under the anvil.`}, ``},
		{`a noun named only in its own text`,
			room{desc: `A forge glows.`, nouns: map[string]string{`forge`: `A forge.`, `anvil`: `An anvil.`}},
			`"anvil" is not found in the room description or another noun's text`},
		// Owner 2026-12-08, the same call: a label says what the noun is
		// called; typing the label reaches its own noun.
		{`a label naming another noun`,
			room{desc: `An old well beside a bucket.`,
				nouns:  map[string]string{`old well`: `A well.`, `bucket`: `A bucket.`, `pail`: `:bucket`},
				labels: map[string]string{`old well`: `bucket`, `bucket`: `pail`}},
			`"old well" is labelled "bucket", but typing "bucket" reaches the noun "bucket"`},
		{`a label word swapped for a plain word, no alias`,
			room{desc: `A heap of correspondence.`, nouns: map[string]string{`the correspondence`: `Letters.`},
				labels: map[string]string{`the correspondence`: `Let- ters`}},
			`"the correspondence" is labelled "Let- ters", but typing "letters" reaches nothing`},
		{`a label word swapped for a plain word, with its alias`,
			room{desc: `A heap of correspondence.`, nouns: map[string]string{`the correspondence`: `Letters.`, `letters`: `:the correspondence`},
				labels: map[string]string{`the correspondence`: `Let- ters`}}, ``},
		{`a label that is a word of the key`,
			room{desc: `The market cross stands.`, nouns: map[string]string{`the market cross`: `A cross.`},
				labels: map[string]string{`the market cross`: `Cross`}}, ``},
		{`a hidden noun's label reaches it`,
			room{desc: `Roots.`, nouns: map[string]string{`roots`: `Roots.`}, hidden: []string{`root-gap`},
				labels: map[string]string{`root-gap`: `gap`}}, ``},
		{`a hidden noun's label naming a visible noun`,
			room{desc: `Tree roots.`, nouns: map[string]string{`tree roots`: `Roots.`}, hidden: []string{`root-gap`},
				labels: map[string]string{`root-gap`: `roots`}},
			`"root-gap" is labelled "roots", but typing "roots" reaches the noun "tree roots"`},
		// Task 10c: the label's every word is a word of one of the noun's
		// names (spec section 3), so a fragment look's lenient fallbacks
		// reach (a substring, a prefix) fails, in any case; an article alone
		// names nothing.
		{`a substring label "ell"`,
			room{desc: `An old well.`, nouns: map[string]string{`old well`: `A well.`}, labels: map[string]string{`old well`: `ell`}},
			`"old well" is labelled "ell"`},
		{`a substring label "Ell"`,
			room{desc: `An old well.`, nouns: map[string]string{`old well`: `A well.`}, labels: map[string]string{`old well`: `Ell`}},
			`"old well" is labelled "Ell"`},
		{`a one-letter label "w"`,
			room{desc: `An old well.`, nouns: map[string]string{`old well`: `A well.`}, labels: map[string]string{`old well`: `w`}},
			`"old well" is labelled "w"`},
		{`a label of two fragments "Ol el"`,
			room{desc: `An old well.`, nouns: map[string]string{`old well`: `A well.`}, labels: map[string]string{`old well`: `Ol el`}},
			`"old well" is labelled "Ol el"`},
		{`a substring label "rket"`,
			room{desc: `The market cross.`, nouns: map[string]string{`the market cross`: `A cross.`}, labels: map[string]string{`the market cross`: `rket`}},
			`"the market cross" is labelled "rket"`},
		{`an article alone "The"`,
			room{desc: `The market cross.`, nouns: map[string]string{`the market cross`: `A cross.`}, labels: map[string]string{`the market cross`: `The`}},
			`"the market cross" is labelled "The"`},
		{`a hidden noun's prefix label "R"`,
			room{desc: `Roots.`, nouns: map[string]string{`roots`: `Roots.`}, hidden: []string{`root-gap`}, labels: map[string]string{`root-gap`: `R`}},
			`"root-gap" is labelled "R"`},
		{`a hidden noun's prefix label "Roo"`,
			room{desc: `Tree.`, nouns: map[string]string{`tree`: `A tree.`}, hidden: []string{`root-gap`}, labels: map[string]string{`root-gap`: `Roo`}},
			`"root-gap" is labelled "Roo"`},
		{`a syllable break "Chann- els"`,
			room{desc: `The channels run.`, nouns: map[string]string{`channels`: `Water.`}, labels: map[string]string{`channels`: `Chann- els`}}, ``},
		{`a hyphenated label "Root-gap" on a visible noun`,
			room{desc: `A root-gap opens.`, nouns: map[string]string{`root-gap`: `A gap.`}, labels: map[string]string{`root-gap`: `Root-gap`}}, ``},
		{`a hyphenated label "Root-gap" on a hidden noun`,
			room{desc: `Roots.`, nouns: map[string]string{`roots`: `Roots.`}, hidden: []string{`root-gap`}, labels: map[string]string{`root-gap`: `Root-gap`}}, ``},
		{`a capitalised label "WELL"`,
			room{desc: `An old well.`, nouns: map[string]string{`old well`: `A well.`}, labels: map[string]string{`old well`: `WELL`}}, ``},
		{`a label "Well"`,
			room{desc: `An old well.`, nouns: map[string]string{`old well`: `A well.`}, labels: map[string]string{`old well`: `Well`}}, ``},
		{`a label "Cross"`,
			room{desc: `The market cross.`, nouns: map[string]string{`the market cross`: `A cross.`}, labels: map[string]string{`the market cross`: `Cross`}}, ``},
		{`a label "Pail" through its alias`,
			room{desc: `A bucket.`, nouns: map[string]string{`bucket`: `A bucket.`, `pail`: `:bucket`}, labels: map[string]string{`bucket`: `Pail`}}, ``},
		// Task 10d: "Potter's" alone is a modifier without the head noun.
		{`a possessive syllable break "Pot- ter's" without the head noun`,
			room{desc: `The potter's wheel.`, nouns: map[string]string{`the potter's wheel`: `A wheel.`}, labels: map[string]string{`the potter's wheel`: `Pot- ter's`}},
			`"the potter's wheel" is labelled "Pot- ter's", but "potter's" is not its name shortened`},
		{`a possessive syllable break "Pot- ter's" through its alias`,
			room{desc: `The potter's wheel.`, nouns: map[string]string{`the potter's wheel`: `A wheel.`, `potter's`: `:the potter's wheel`}, labels: map[string]string{`the potter's wheel`: `Pot- ter's`}}, ``},
		// Task 10d (owner 2026-12-08: a label says what the noun is called):
		// the typed label, no filler stripped, is one name's words in order
		// with words left out, and keeps the head noun (the name's last word).
		{`an adjective alone "Old"`,
			room{desc: `An old well.`, nouns: map[string]string{`old well`: `A well.`}, labels: map[string]string{`old well`: `Old`}},
			`"old well" is labelled "Old", but "old" is not its name shortened`},
		{`an adjective alone "Market"`,
			room{desc: `The market cross.`, nouns: map[string]string{`the market cross`: `A cross.`}, labels: map[string]string{`the market cross`: `Market`}},
			`"the market cross" is labelled "Market", but "market" is not its name shortened`},
		{`words out of order "Well old"`,
			room{desc: `An old well.`, nouns: map[string]string{`old well`: `A well.`}, labels: map[string]string{`old well`: `Well old`}},
			`"old well" is labelled "Well old", but "well old" is not its name shortened`},
		{`a word repeated "Well well"`,
			room{desc: `An old well.`, nouns: map[string]string{`old well`: `A well.`}, labels: map[string]string{`old well`: `Well well`}},
			`"old well" is labelled "Well well", but "well well" is not its name shortened`},
		{`filler look strips "In well"`,
			room{desc: `An old well.`, nouns: map[string]string{`old well`: `A well.`}, labels: map[string]string{`old well`: `In well`}},
			`"old well" is labelled "In well", but "in well" is not its name shortened`},
		{`filler look strips "At the well"`,
			room{desc: `An old well.`, nouns: map[string]string{`old well`: `A well.`}, labels: map[string]string{`old well`: `At the well`}},
			`"old well" is labelled "At the well", but "at the well" is not its name shortened`},
		{`the whole name "Old well"`,
			room{desc: `An old well.`, nouns: map[string]string{`old well`: `A well.`}, labels: map[string]string{`old well`: `Old well`}}, ``},
		{`the name less its article "Market cross"`,
			room{desc: `The market cross.`, nouns: map[string]string{`the market cross`: `A cross.`}, labels: map[string]string{`the market cross`: `Market cross`}}, ``},
		{`the head noun's plural "Wells"`,
			room{desc: `An old well.`, nouns: map[string]string{`old well`: `A well.`}, labels: map[string]string{`old well`: `Wells`}}, ``},
		{`"Pail" through an alias of a two-word key`,
			room{desc: `An old well.`, nouns: map[string]string{`old well`: `A well.`, `pail`: `:old well`}, labels: map[string]string{`old well`: `Pail`}}, ``},
		{`a stray noun_labels key`,
			room{desc: `The anvil.`, nouns: map[string]string{`anvil`: `An anvil.`}, labels: map[string]string{`forge`: `forge`}},
			`noun_labels key "forge" is not a noun or hidden noun here`},
		{`a cyan tag in an idle line`,
			room{desc: `The anvil.`, idle: []string{`A <ansi fg="cyan">spark</ansi> flies.`}, nouns: map[string]string{`anvil`: `An anvil.`}},
			`a hand colour tag <ansi fg="cyan"> in its text`},
		{`a mobname tag stays`,
			room{desc: `The anvil.`, idle: []string{`The <ansi fg="mobname">smith</ansi> hums.`}, nouns: map[string]string{`anvil`: `An anvil.`}}, ``},
		// Task 10b: a tag is any <ansi ...> open tag, kept by its fg value
		// whatever other attributes it carries.
		{`a bg-only tag`,
			room{desc: `The anvil.`, idle: []string{`A <ansi bg="red">spark</ansi> flies.`}, nouns: map[string]string{`anvil`: `An anvil.`}},
			`a hand colour tag <ansi bg="red"> in its text`},
		{`a bg tag before a plain fg`,
			room{desc: `The anvil.`, idle: []string{`A <ansi bg="red" fg="cyan">spark</ansi> flies.`}, nouns: map[string]string{`anvil`: `An anvil.`}},
			`a hand colour tag <ansi bg="red" fg="cyan"> in its text`},
		{`a mobname tag with a bg stays`,
			room{desc: `The anvil.`, idle: []string{`The <ansi bg="black" fg="mobname">smith</ansi> hums.`}, nouns: map[string]string{`anvil`: `An anvil.`}}, ``},
		{`a tag in a hidden noun's text`,
			room{desc: `The anvil.`, nouns: map[string]string{`anvil`: `An anvil.`}, hidden: []string{`root-gap`}, hiddenDesc: `A <ansi fg="yellow">gap</ansi>.`},
			`a hand colour tag <ansi fg="yellow"> in its text`},
		{`a tag in a hidden noun's found line`,
			room{desc: `The anvil.`, nouns: map[string]string{`anvil`: `An anvil.`}, hidden: []string{`root-gap`}, hiddenFound: `You find a <ansi fg="yellow">gap</ansi>.`},
			`a hand colour tag <ansi fg="yellow"> in its text`},
		{`a command tag in a hidden noun's found line stays`,
			room{desc: `The anvil.`, nouns: map[string]string{`anvil`: `An anvil.`}, hidden: []string{`root-gap`}, hiddenFound: `Try <ansi fg="command">look gap</ansi>.`}, ``},
		{`a blank label`,
			room{desc: `An old well.`, nouns: map[string]string{`old well`: `A well.`}, labels: map[string]string{`old well`: `   `}},
			`"old well" has a blank label`},
		{`a label holding markup`,
			room{desc: `An old well.`, nouns: map[string]string{`old well`: `A well.`}, labels: map[string]string{`old well`: `<ansi fg="red">well</ansi>`}},
			`"old well" has a label holding markup`},
		{`a label on an alias entry`,
			room{desc: `The cloth hangs.`, nouns: map[string]string{`cloth`: `Cloth.`, `rag`: `:cloth`}, labels: map[string]string{`rag`: `rag`}},
			`noun_labels key "rag" is an alias`},
		{`a text holding only the plural`,
			room{desc: `Stones lie about.`, nouns: map[string]string{`stone`: `A stone.`}},
			`"stone" is not found in the room description`},
		{`a text holding one word of the name`,
			room{desc: `A cross stands here.`, nouns: map[string]string{`market cross`: `A cross.`}},
			`"market cross" is not found in the room description`},
		{`a noun named like a spawned creature is left off: no fit or clash check`,
			room{desc: `A heron stalks the shallows.`, nouns: map[string]string{`heron`: `A heron.`},
				labels: map[string]string{`heron`: `great- grey- heron`}, mob: `Heron`}, ``},
		{`a left-off noun is still checked for placement`,
			room{desc: `Reeds stir in the shallows.`, nouns: map[string]string{`heron`: `A heron.`},
				labels: map[string]string{`heron`: `great- grey- heron`}, mob: `Heron`},
			`"heron" is not found in the room description`},
	} {
		got := roomNounProblems(build(tc.room))
		switch {
		case tc.want == `` && len(got) > 0:
			t.Errorf("%s: want no problem, got %q", tc.name, got)
		case tc.want != `` && (len(got) != 1 || !strings.Contains(got[0], tc.want)):
			t.Errorf("%s: want one problem holding %q, got %q", tc.name, tc.want, got)
		}
	}
}
