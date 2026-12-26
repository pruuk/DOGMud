package rooms

import (
	"maps"
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// A noun key's leading "the", "a", "an" or "some" is dropped with
// items.NameWithoutArticle, the game's one article stripper: the key "the
// stalls" is found as "Stalls" (3n; no stripper of its own).

// NameForm is s as two names are compared when a player names a thing in
// full: a leading "the", "a", "an" or "some" dropped
// (items.NameWithoutArticle), then util.NounNameForm (lower case,
// apostrophes dropped, a hyphen read as a space, one space between words).
// namedInFull, NamedExactly, the deck's figure check and the world test's
// creature rule all compare in it (3n).
func NameForm(s string) string {
	return util.NounNameForm(items.NameWithoutArticle(strings.TrimSpace(s)))
}

// NounWithThe is noun key as a line names it, the one "the" rule wherever a
// noun is named (owner 2026-12-08, "yes"): the key as written when it starts
// with its own article (the, a, an or some, items.NameWithoutArticle) or
// with a capital letter (a proper name), otherwise "the " + key. "the loose
// stone", "a cache", "Elgar's grave", "the jeweler's bench": a possessive
// common noun takes "the" like any other (owner 2026-12-08, "yes, drop that
// rule for the possessive"). Look's and search's lines and the deck's
// screen-reader text all name a noun through it; a container keeps its own
// wording.
func NounWithThe(key string) string {
	first, _ := utf8.DecodeRuneInString(key)
	if items.NameWithoutArticle(key) != key || unicode.IsUpper(first) {
		return key
	}
	return `the ` + key
}

// NounWithTheLit is NounWithThe(key) with the key's name in the noun tag and
// any article before it, untagged, as the finder never lights an article:
// `the <ansi fg="noun">loose stone</ansi>`, `<ansi fg="noun">Elgar's
// grave</ansi>`.
func NounWithTheLit(key string) string {
	phrase := NounWithThe(key)
	name := items.NameWithoutArticle(key)
	if !strings.HasSuffix(phrase, name) { // a lead NameWithoutArticle kept
		return nounTagOpen + phrase + nounTagClose
	}
	return phrase[:len(phrase)-len(name)] + nounTagOpen + name + nounTagClose
}

// NamedExactly reports whether typed names name in full: typed less a "#N"
// or "N." instance mark (util.GetMatchNumber), both sides in NameForm. The
// one comparison for "a creature, player or carried item named exactly"
// (ResolveLook, look's own-item and floor-item steps, the touch deck and the
// world test).
func NamedExactly(name, typed string) bool {
	bare, _ := util.GetMatchNumber(typed)
	n := NameForm(name)
	return n != `` && n == NameForm(bare)
}

// KeptRoomTextTags are the hand colour tags room text keeps (owner
// 2026-12-07, "Keep creature names"): mobname, a creature, and command, a
// command to type. The finder never lights inside one, the label guard fails
// any other in room text, and the Task 11 conversion removes every other: one
// list for all three.
var KeptRoomTextTags = []string{`command`, `mobname`}

// IsKeptRoomTextTag reports whether a room text tag fg=name stays.
func IsKeptRoomTextTag(name string) bool {
	return slices.Contains(KeptRoomTextTags, name)
}

// NounSpan is one noun found in a text: bytes [Start, End) of the text, and
// the noun key that found it.
type NounSpan struct {
	Start, End int
	Key        string
}

// nounForm is the one spelling the finder looks for under a map entry: the
// entry's key without its leading article, in util.NounFold (lower case,
// hyphen as space, one space between words). noun is the key it lights (the
// entry's own key, or an alias's target); written is the entry's key as
// written, for exactOnly.
type nounForm struct {
	form    string
	noun    string
	written string
}

// ColourTag is one <ansi ...> open tag in a text: bytes [Start, End) of the
// text, and its fg value ("" when it has none).
type ColourTag struct {
	Start, End int
	Fg         string
}

// ansiOpenTag is an <ansi ...> open tag with its attributes in any order
// (fg, bg, or both); ansiFgAttr is its fg attribute.
var (
	ansiOpenTag = regexp.MustCompile(`<ansi\s[^>]*>`)
	ansiFgAttr  = regexp.MustCompile(`\sfg="([^"]*)"`)
)

// ColourTags is each <ansi ...> open tag in text, in text order, with its fg
// value: one reading of a tag for the finder, which never lights inside a
// kept one, and the label guard, which fails any other (IsKeptRoomTextTag
// decides by the fg value alone, so `<ansi fg="command" bg="black">` is kept
// and `<ansi bg="red">` is not; Task 10b).
func ColourTags(text string) []ColourTag {
	var out []ColourTag
	for _, loc := range ansiOpenTag.FindAllStringIndex(text, -1) {
		fg := ``
		if m := ansiFgAttr.FindStringSubmatch(text[loc[0]:loc[1]]); m != nil {
			fg = m[1]
		}
		out = append(out, ColourTag{Start: loc[0], End: loc[1], Fg: fg})
	}
	return out
}

// foldForSearch is text lower-cased (ASCII only, so byte offsets hold) with
// each hyphen read as a space: util.NounFold's folding, byte for byte, except
// that a line break stays "\n". A form never holds "\n" (NounFold joins its
// words with single spaces), so no noun is lit across any line break in the
// text: a folded paragraph break or a literal (|) text's line end (owner
// 2026-12-08, "Pay it"). Apostrophes are kept (a dropped one would light
// "we'll" as "well"), so the finder is NounFold, not NounNameForm.
func foldForSearch(text string) string {
	b := []byte(text)
	for i, c := range b {
		switch {
		case c >= 'A' && c <= 'Z':
			b[i] = c + ('a' - 'A')
		case c == '-':
			b[i] = ' '
		}
	}
	return string(b)
}

// joinsWord reports whether r, the character beside a match, makes it part
// of a longer word: a word character by messaging.IsNameRune (any letter or
// digit, or an underscore), or a hyphen. Every other mark, curly quotes,
// typographic dashes, an ellipsis or a no-break space among them, is
// punctuation (skeptics A-009; Task 1 review: one word character test). A
// match must not touch a joining character on either side.
func joinsWord(r rune) bool {
	return messaging.IsNameRune(r) || r == '-'
}

// findNounSpans places each noun of nouns in text where the text spells its
// full name: the key without a leading "the"/"a"/"an"/"some", case ignored, a
// hyphen or space between words matching each other, never across a line
// break in the text (foldForSearch), whole words only, never inside tag markup ("<...>") or a kept command/mobname
// tag. One span per noun, at the first free occurrence; longer names claim
// first, so "deep water" is not split by "water". An alias entry
// (":target") is found by its own words but claims and carries its target,
// so a noun is lit once however many names it has (an alias whose target is
// missing is skipped). With exactOnly (item nouns: Character.FindItemNoun
// matches the typed word exactly, and the typed word has lost any leading
// "the"), a span counts only when its text is the entry's key as written,
// case ignored; a key with a leading article never passes that, since a span
// never holds the article. The spans come back in text order.
func findNounSpans(text string, nouns map[string]string, exactOnly bool) []NounSpan {
	if len(nouns) == 0 || text == `` {
		return nil
	}
	low := foldForSearch(text)
	blocked := make([]bool, len(text))
	inTag := false
	for i := 0; i < len(text); i++ {
		if text[i] == '<' {
			inTag = true
		}
		blocked[i] = inTag
		if text[i] == '>' {
			inTag = false
		}
	}
	// A kept tag (a command to type, a creature's name) blocks through its
	// close: neither is ever lit as a noun.
	for _, tag := range ColourTags(text) {
		if !IsKeptRoomTextTag(tag.Fg) {
			continue
		}
		c := strings.Index(text[tag.End:], nounTagClose)
		if c < 0 {
			continue
		}
		for j := tag.Start; j < tag.End+c+len(nounTagClose); j++ {
			blocked[j] = true
		}
	}
	forms := []nounForm{}
	for key, v := range nouns {
		noun := key
		if target, alias := strings.CutPrefix(v, `:`); alias {
			if tv, ok := nouns[target]; !ok || strings.HasPrefix(tv, `:`) {
				continue
			}
			noun = target
		}
		form := util.NounFold(items.NameWithoutArticle(strings.TrimSpace(key)))
		if form == `` {
			continue
		}
		forms = append(forms, nounForm{form: form, noun: noun, written: strings.TrimSpace(key)})
	}
	// Group the forms by the noun they light (a noun and its aliases); a
	// noun claims the earliest free occurrence of any of its forms, the
	// longer form at an equal start, so it is lit at its first mention
	// (BAR round 7: an alias found later must not beat the noun's own
	// earlier mention). Among the nouns, the longest claim found in the text
	// goes first (ties to the key sorted first), and the rest are placed
	// again around it, so "deep water" is placed before "water" can split
	// it. The length is that of the form the noun would claim, never of a
	// longer alias the text does not hold (Task 1 review: "floor" with the
	// alias "worn flagstones" must not claim before "stone floor").
	byNoun := map[string][]nounForm{}
	for _, f := range forms {
		byNoun[f.noun] = append(byNoun[f.noun], f)
	}
	nounOrder := slices.Sorted(maps.Keys(byNoun))
	// firstFree is the first free whole-word occurrence of f, or -1.
	firstFree := func(f nounForm) int {
		for from := 0; from+len(f.form) <= len(low); {
			idx := strings.Index(low[from:], f.form)
			if idx < 0 {
				return -1
			}
			start, end := from+idx, from+idx+len(f.form)
			// whole words: a hyphen in the text joins too, so "lake" is not
			// lit inside "lake-wind" (owner, after BAR round 7); a hyphen
			// inside the match ("well-trough") is the key's own. The rune on
			// each side is decoded, so a curly quote or dash reads as
			// punctuation (joinsWord).
			before, _ := utf8.DecodeLastRuneInString(text[:start])
			after, _ := utf8.DecodeRuneInString(text[end:])
			free := (start == 0 || !joinsWord(before)) && (end == len(text) || !joinsWord(after))
			for j := start; free && j < end; j++ {
				free = !blocked[j]
			}
			if free && exactOnly {
				free = strings.EqualFold(text[start:end], f.written)
			}
			if free {
				return start
			}
			from = start + 1
		}
		return -1
	}
	// claim is the noun's earliest free mention by any of its forms, the
	// longer form at an equal start; start -1 when the text holds none.
	claim := func(noun string) (start, length int) {
		start = -1
		for _, f := range byNoun[noun] {
			s := firstFree(f)
			if s >= 0 && (start < 0 || s < start || s == start && len(f.form) > length) {
				start, length = s, len(f.form)
			}
		}
		return start, length
	}
	spans := []NounSpan{}
	for len(nounOrder) > 0 {
		pick, pickStart, pickLen := -1, -1, 0
		for i, noun := range nounOrder {
			s, l := claim(noun)
			if s >= 0 && l > pickLen {
				pick, pickStart, pickLen = i, s, l
			}
		}
		if pick < 0 {
			break
		}
		for j := pickStart; j < pickStart+pickLen; j++ {
			blocked[j] = true
		}
		spans = append(spans, NounSpan{Start: pickStart, End: pickStart + pickLen, Key: nounOrder[pick]})
		nounOrder = slices.Delete(nounOrder, pick, pick+1)
	}
	sort.Slice(spans, func(a, b int) bool { return spans[a].Start < spans[b].Start })
	return spans
}

// FindNounSpans places each noun of nouns in text where the text spells its
// full name (findNounSpans). It is the one answer to "where is this noun
// lit": the highlighter, the deck's reading order, the label guard and the
// report tools all read it (a room through Room.TextNounSpans).
func FindNounSpans(text string, nouns map[string]string) []NounSpan {
	return findNounSpans(text, nouns, false)
}

// highlightNounSpans is text with each span wrapped in the noun colour, as
// the text spells it.
func highlightNounSpans(text string, spans []NounSpan) string {
	if len(spans) == 0 {
		return text
	}
	var b strings.Builder
	last := 0
	for _, s := range spans {
		b.WriteString(text[last:s.Start])
		b.WriteString(nounTagOpen)
		b.WriteString(text[s.Start:s.End])
		b.WriteString(nounTagClose)
		last = s.End
	}
	b.WriteString(text[last:])
	return b.String()
}

// HighlightNouns is text with each noun FindNounSpans places wrapped in the
// noun colour: each noun once, at its first mention. It is the game's one
// noun highlighter for room text (through Room.HighlightText).
func HighlightNouns(text string, nouns map[string]string) string {
	return highlightNounSpans(text, FindNounSpans(text, nouns))
}

// HighlightItemNouns is an item's text lit with its nouns, each only where
// the text is the key as written (findNounSpans' exactOnly).
func HighlightItemNouns(text string, nouns map[string]string) string {
	return highlightNounSpans(text, findNounSpans(text, nouns, true))
}

// The noun tag the highlighter writes.
const (
	nounTagOpen  = `<ansi fg="noun">`
	nounTagClose = `</ansi>`
)

// WrapLitText, BalanceNounTags, HoldNounContractions, and
// ReleaseNounContractions were retired in #1012 now that room descriptions and
// look text wrap directly through messaging.WrapAnsi.

// TextNounSpans are the spans HighlightText lights in room text (its
// description, a noun's text, an idle line).
func (r *Room) TextNounSpans(text string) []NounSpan {
	return FindNounSpans(text, r.Nouns)
}

// PlacedNouns is each noun key the finder places where a player reads it for
// good: the room description, or another noun's text (a room noun's text, or
// a hidden noun's look text; both are lit when looked at). An idle line alone
// does not place a noun (owner 2026-12-08, "Neither of those are great
// outcomes. Add both please"): it shows at random, and a lit idle word stays
// lit, but the noun must be named where a player can find it. A noun's own
// text does not place it: a player reaches that text only through the noun.
//
// It is a walk from what a player reads without a noun to look at (Task
// 10c, review M4): the description and each hidden noun's look text (a
// hidden noun is reached by search, not through text) place the nouns they
// name, and the text of a placed noun places the nouns it names, and so on.
// Two nouns that only name each other are placed by neither. The label
// guard and the Task 12 report both read it.
func (r *Room) PlacedNouns() map[string]bool {
	placed := map[string]bool{}
	var next []string
	place := func(text string) {
		for _, s := range r.TextNounSpans(text) {
			if !placed[s.Key] {
				placed[s.Key] = true
				next = append(next, s.Key)
			}
		}
	}
	place(r.Description)
	for _, key := range r.HiddenNounKeys() {
		place(r.HiddenNouns[key].Description)
	}
	for len(next) > 0 {
		key := next[0]
		next = next[1:]
		// A span's key is the noun the text names (an alias lit as its
		// target), so its text is never an alias's ":target".
		if v := r.Nouns[key]; !strings.HasPrefix(v, `:`) {
			place(v)
		}
	}
	return placed
}

// HighlightText is room text lit with the room's nouns.
func (r *Room) HighlightText(text string) string {
	return highlightNounSpans(text, r.TextNounSpans(text))
}
