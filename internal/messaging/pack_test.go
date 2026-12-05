package messaging

import (
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var packTagRE = regexp.MustCompile(`</?ansi[^>]*>`)

// packPlain is lines without their colour tags.
func packPlain(lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = packTagRE.ReplaceAllString(l, "")
	}
	return out
}

// A unit pulled left as the last unit leaves no empty line after it.
func TestPackUnitsLeavesNoTrailingEmptyLine(t *testing.T) {
	got := PackUnits([]string{"[WOMG]", "Bartholomewsworthingtonianus"}, 2, 4, 30)
	assert.Equal(t, []string{"  [WOMG]", "  Bartholomewsworthingtonianus"}, got)
}

// A unit with no space that fits the line but not its indent is still pulled
// left to end at the edge in a Go screen (decision 1), a character name too.
func TestPackUnitsPullsLeftASpacelessUnitThatFitsTheLine(t *testing.T) {
	name := "Bartholomewsworthingtonianus"
	for _, names := range [][]string{nil, {name}} {
		got := PackUnits([]string{"led", "by", name}, 4, 4, 30, names...)
		assert.Equal(t, []string{"    led by", "  " + name}, got)
	}
}

// A unit with no space wider than the whole line (a 40-letter guild name, a
// long link in a macro) breaks at the right edge, keeping its colour on
// every piece, as wrapbreak breaks signs and runes. The first piece fills
// the line it starts on; the rest keep the continuation indent.
func TestPackUnitsBreaksASpacelessNonNameWiderThanTheLine(t *testing.T) {
	guild := "Wardens-of-the-Old-Thornwall-Market-Gate"
	got := PackUnits([]string{`<ansi fg="yellow-bold">` + guild + `</ansi>`}, 0, 2, 30)
	assert.Equal(t, []string{guild[:30], "  " + guild[30:]}, packPlain(got))
	for _, line := range got {
		assert.Equal(t, strings.Count(line, "<ansi"), strings.Count(line, "</ansi>"), "unbalanced: %q", line)
		assert.True(t, strings.HasPrefix(strings.TrimLeft(line, " "), `<ansi fg="yellow-bold">`), "lost its colour: %q", line)
	}

	link := "https://example.com/a/very/long/link/that/has/no/spaces/at/all"
	got = PackUnits([]string{"a:", "say", link, "ok"}, 1, 3, 30)
	assert.Equal(t, []string{" a: say", "   " + link[:27], "   " + link[27:54], "   " + link[54:] + " ok"}, got)
}

// A character name wider than the whole line (a legacy 32-letter name, the
// accepted exception of ruling 8) is never broken: it keeps its indent and
// runs past the edge on a line of its own.
func TestPackUnitsLetsALegacyNameOverrunAtItsIndent(t *testing.T) {
	name := "Wilhelmina_Ashgrove_Thornbramble"
	got := PackUnits([]string{"[WOMG]", name, "Leader"}, 2, 4, 30, name)
	assert.Equal(t, []string{"  [WOMG]", "    " + name, "    Leader"}, got)
}

// PackUnitsHyphenated breaks a word wider than the line as PackUnits does,
// but each piece but the last ends in a hyphen inside the width (the touch
// deck's "Inter-" "act", #779 P18); colour survives, a word that fits is
// never touched, and the following words still pack onto the last piece's
// line.
func TestPackUnitsHyphenatedEndsEachBreakInAHyphen(t *testing.T) {
	assert.Equal(t, []string{"Inter-", "act"}, PackUnitsHyphenated([]string{"Interact"}, 0, 0, 6))
	assert.Equal(t, []string{"Consi-", "der"}, PackUnitsHyphenated([]string{"Consider"}, 0, 0, 6))
	assert.Equal(t, []string{"Rusty", "Iron", "Sword"}, PackUnitsHyphenated([]string{"Rusty", "Iron", "Sword"}, 0, 0, 6))
	assert.Equal(t, []string{"Aaaaa-", "aaaaa-", "aaa ok"}, PackUnitsHyphenated([]string{"Aaaaaaaaaaaaa", "ok"}, 0, 0, 6))
	assert.Equal(t, []string{"Aaaaa-", "aaaaaa"}, PackUnitsHyphenated([]string{"Aaaaaaaaaaa"}, 0, 0, 6), "the last piece fills its line with no hyphen")

	got := PackUnitsHyphenated([]string{`<ansi fg="red">Interact</ansi>`}, 0, 0, 6)
	assert.Equal(t, []string{"Inter-", "act"}, packPlain(got))
	for _, line := range got {
		assert.Equal(t, strings.Count(line, "<ansi"), strings.Count(line, "</ansi>"), "unbalanced: %q", line)
	}
}

// A hyphenated break never runs past the width, wide characters included: a
// hyphen goes only where it fits, and a one-column line takes none.
func TestPackUnitsHyphenatedNeverRunsOver(t *testing.T) {
	for _, word := range []string{"漢字漢字漢字漢字", "Aaaaaaaaaaaaaaaaaaaaaa", "a漢b字c漢d字e"} {
		for width := 1; width <= 8; width++ {
			for _, line := range PackUnitsHyphenated([]string{word, "x"}, 0, 0, width) {
				w := 0
				for _, r := range line {
					w += runeColumns(r)
				}
				if strings.ContainsRune(line, '漢') || strings.ContainsRune(line, '字') {
					// A wide rune alone on a one-column line is the only
					// way past the edge, and no word breaker can avoid it.
					if width == 1 {
						continue
					}
				}
				require.LessOrEqual(t, w, width, "%q at %d: %q", word, width, line)
			}
		}
	}
	assert.Equal(t, []string{"漢字-", "漢字-", "漢字-", "漢字"}, PackUnitsHyphenated([]string{"漢字漢字漢字漢字"}, 0, 0, 5))
}

// PackUnitsKeepIndent never pulls a piece left of its indent, and never
// breaks a word: in the two-line table form column 0 starts the next item.
func TestPackUnitsKeepIndentNeverPullsLeft(t *testing.T) {
	name29 := "Bartholomewsworthingtonianusx"
	got := PackUnitsKeepIndent([]string{"Seller: " + name29, "Buyer: Halix"}, 2, 2, 30)
	assert.Equal(t, []string{"  Seller:", "  " + name29, "  Buyer: Halix"}, got)

	name32 := "Wilhelmina_Ashgrove_Thornbramble"
	got = PackUnitsKeepIndent([]string{"Seller: " + name32}, 2, 2, 30)
	assert.Equal(t, []string{"  Seller:", "  " + name32}, got)
	require.NotContains(t, got, "")
}

// TestBreakWordAfterHyphenAddsNoSecondHyphen: a break that falls right after
// a hyphen the word already has must not add another.
func TestBreakWordAfterHyphenAddsNoSecondHyphen(t *testing.T) {
	for _, line := range PackUnitsHyphenated([]string{"Scab-Hound"}, 0, 0, 6) {
		assert.NotContains(t, line, "--", "line %q", line)
	}
}
