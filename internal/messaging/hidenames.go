package messaging

import (
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/GoMudEngine/GoMud/internal/items"
)

// NoName marks a side of an Audience with nobody on it: a salvaged corpse, a
// thrown item landing in a crowd. It is the empty string, spelled out so the
// root Audience guard can tell a considered absence from a forgotten name, the
// same idea as NoLine.
const NoName = ""

// identityOpenTag matches exactly one opening tag of a player, mob or pet
// name. The same aliases Anonymize recognises.
var identityOpenTag = regexp.MustCompile(`^<ansi fg="(?:(?:username|mobname)(?:-[A-Za-z0-9_-]+)?|petname)">$`)

// identityCloseAfterName matches what may follow a name inside its identity
// tag: an optional duplicate index (" #2", see characters.FormattedName) and
// the closing tag.
var identityCloseAfterName = regexp.MustCompile(`^(?: #\d+)?</ansi>`)

// FigureWord is the one word every line shows a creature by to a reader who
// makes out shapes only ("Also here: a figure", "A figure says, ...", the
// corpse of a figure). It is also the word that player aims at it with
// (actions.AimBySight: `consider figure`, `ask 2.figure arena`), so what the
// room shows and what the player may type cannot drift apart.
const FigureWord = "figure"

// figureNoun is FigureWord with its article, as a sentence carries it.
const figureNoun = "a " + FigureWord

// UnseenNoun is what a reader at d calls a party it cannot make out: "a
// figure" at shapes, "something" otherwise. It is the one spelling HideNames
// and the room roster (rooms.GetDetails) share. Meaningless at SightFull,
// where the reader sees the name; callers only ask below it.
func UnseenNoun(d SightDecision) string {
	if d == SightShapes {
		return figureNoun
	}
	return "something"
}

// UnseenFigure is UnseenNoun in the combat-anon color HideNames uses, for a
// list entry that stands alone rather than inside a sentence.
func UnseenFigure(d SightDecision) string {
	return `<ansi fg="combat-anon">` + UnseenNoun(d) + `</ansi>`
}

// HideNames replaces each of names in text with what a reader who cannot make
// that party out perceives: "a figure" when they see shapes only, "something"
// when they see nothing. Clear sight returns text unchanged.
//
// A name matches as an EXACT substring, longest name first, only as a whole
// word ("Kesh" does not match inside "Keshara" or "Kesh_Two"), and never
// inside tag markup, so a name such as "green" cannot rewrite
// `<ansi fg="green">` and a later name cannot rewrite a replacement already
// made. When a match is the whole content of an identity tag, the tag goes with
// it, so the output never nests a combat-anon tag inside a name tag. The
// replacement is capitalized at the start of a sentence, looking through tags,
// so "⚡ SWEEP! Kesh dodges" reads "⚡ SWEEP! Something dodges".
func HideNames(text string, names []string, d SightDecision) string {
	if d == SightFull || text == "" {
		return text
	}
	word := UnseenNoun(d)
	for _, name := range longestFirst(names) {
		text = hideTaggedName(text, name, word)
		text = hideOneName(text, name, word)
	}
	return text
}

// NameHider is the shape HideNames and HideSpeakerNames share: rewrite text
// so a reader at d cannot tell who names are. The room senders that hide
// names on the audio channel take one, so a sound ("Something lets out a
// roar!") and a speaker ("Someone says, ...") share one delivery path.
type NameHider func(text string, names []string, d SightDecision) string

// SpeakerNoun is what a listener at d calls a speaker it cannot make out: "a
// figure" at shapes, "someone" otherwise. A voice belongs to a person, so the
// unseen word is "someone" where UnseenNoun says "something" (owner ruling 3,
// sight gates slice 5b).
func SpeakerNoun(d SightDecision) string {
	if d == SightShapes {
		return figureNoun
	}
	return "someone"
}

// StealthActor is what every reader calls a shooter firing from stealth. It is
// not a sight word: a sneaking shooter is hidden from everyone whatever their
// sight, so the name never enters the line (shoot, both twins). Engine
// vocabulary, kept in Go beside UnseenNoun and SpeakerNoun by decision (M6
// slice 2, ledger row 54).
const StealthActor = "Someone"

// HideSpeakerNames hides a speaker's name in a speech line from a listener at
// d: each of names, where it stands as a whole identity tag, becomes "a
// figure" or "someone", capitalised at a sentence start. Clear sight returns
// text unchanged.
//
// Only the tagged name goes, never a bare mention. Every speech line opens
// with the speaker's name as an identity tag (actions.FormatSayText and
// actions.Shout tag it), and the spoken words must arrive untouched (owner
// ruling 3): "I am Kesh" stays "I am Kesh". A player's words cannot forge an
// identity tag, because the wrappers escape them (util.EscapeAnsiTags).
func HideSpeakerNames(text string, names []string, d SightDecision) string {
	if d == SightFull || text == "" {
		return text
	}
	word := SpeakerNoun(d)
	for _, name := range longestFirst(names) {
		text = hideTaggedName(text, name, word)
	}
	return text
}

// longestFirst is names without NoName, longest first, so a longer name is
// hidden before a shorter one it contains. A name that opens with its own
// article is hidden in its mid-sentence spelling too ("A Culvert Slime" and
// "a Culvert Slime"): a corpse line names the dead one that way
// (rooms.Corpse.ObservedName, #572), and a hider that knew only the capital
// would leak the name to a reader who cannot see it.
func longestFirst(names []string) []string {
	ordered := make([]string, 0, len(names))
	for _, n := range names {
		if n != NoName {
			ordered = append(ordered, n)
			if mid := items.MidSentenceName(n); mid != n {
				ordered = append(ordered, mid)
			}
		}
	}
	sort.SliceStable(ordered, func(i, j int) bool { return len(ordered[i]) > len(ordered[j]) })
	return ordered
}

func hideOneName(text, name, word string) string {
	from := 0
	for from <= len(text) {
		idx := strings.Index(text[from:], name)
		if idx < 0 {
			return text
		}
		start := from + idx
		end := start + len(name)
		if insideTag(text, start) || !standsAsWord(text, start, end, name) {
			_, size := utf8.DecodeRuneInString(text[start:])
			from = start + size
			continue
		}
		cutStart, cutEnd := start, end
		if strings.HasSuffix(text[:start], `">`) {
			if open := strings.LastIndexByte(text[:start], '<'); open >= 0 && identityOpenTag.MatchString(text[open:start]) {
				if closing := identityCloseAfterName.FindStringIndex(text[end:]); closing != nil {
					cutStart, cutEnd = open, end+closing[1]
				}
			}
		}
		shown := word
		if atSentenceStart(text, cutStart) {
			shown = strings.ToUpper(word[:1]) + word[1:]
		}
		replacement := `<ansi fg="combat-anon">` + shown + `</ansi>`
		text = text[:cutStart] + replacement + text[cutEnd:]
		from = cutStart + len(replacement)
	}
	return text
}

// insideTag reports whether byte pos falls inside tag markup: the nearest '<'
// before it is later than the nearest '>'.
func insideTag(text string, pos int) bool {
	return strings.LastIndexByte(text[:pos], '<') > strings.LastIndexByte(text[:pos], '>')
}

// standsAsWord reports whether the match at [start, end) is a whole word: a
// name that begins or ends with a name character may not touch another one.
func standsAsWord(text string, start, end int, name string) bool {
	first, _ := utf8.DecodeRuneInString(name)
	if IsNameRune(first) && start > 0 {
		prev, _ := utf8.DecodeLastRuneInString(text[:start])
		if IsNameRune(prev) {
			return false
		}
	}
	last, _ := utf8.DecodeLastRuneInString(name)
	if IsNameRune(last) && end < len(text) {
		next, _ := utf8.DecodeRuneInString(text[end:])
		if IsNameRune(next) {
			return false
		}
	}
	return true
}

// IsNameRune reports whether r can be part of a character name. Underscore is a
// legal name character, so it joins words here too. It is the game's one word
// character test: the room noun finder (rooms.joinsWord) builds on it.
func IsNameRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' }

// atSentenceStart reports whether text placed at byte pos begins a sentence,
// scanning backwards through spaces and tags: the start of the text, the start
// of a line, or a sentence end followed by at least one space.
func atSentenceStart(text string, pos int) bool {
	sawSpace := false
	i := pos
	for i > 0 {
		c := text[i-1]
		switch {
		case c == ' ' || c == '\t':
			sawSpace = true
			i--
		case c == '\n' || c == '\r':
			return true
		case c == '>':
			open := strings.LastIndexByte(text[:i-1], '<')
			if open < 0 {
				return false
			}
			i = open
		default:
			// '*' joins the sentence terminators because combat banners open
			// with one: "*** Kesh lands a DEVASTATING SNAP on you! ***". A '!'
			// banner ("!!! ... !!!") already worked, since '!' ends a sentence
			// anyway, so the two read inconsistently in the same fight until
			// this was noticed in play on 2026-09-21.
			return sawSpace && (c == '.' || c == '!' || c == '?' || c == '*')
		}
	}
	return true
}
