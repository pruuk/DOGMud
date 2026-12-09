package buttons

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/mattn/go-runewidth"
)

// labelLines is how many lines a deck label may take (guard 7: two lines,
// then an ellipsis, the full text in aria).
const labelLines = 2

// LabelEllipsis ends a label cut short (the 3n noun review report names a cut
// label by it).
const LabelEllipsis = `…`

// labelOrdinal matches a label's trailing " #N": D19's duplicate number
// ("Gate Guard #2") and B12's twin shop row ("Iron Sword #2").
var labelOrdinal = regexp.MustCompile(`^(.*\S) (#\d+)$`)

// ShortLabel fits label to a cell that holds cellChars characters a line
// (P18: the client's Client.Display deck report): at most two lines joined
// by "\n", each at most cellChars wide. A word longer than a line is split
// with a hyphen ("Inter-" "act", as the approved mockup draws it); text that
// still runs past the second line ends in an ellipsis. A trailing " #N" is
// kept whole at the end of the last line and the name before it is what is
// cut, so twins stay distinct (review I1); a cell too narrow for the ordinal
// and one other character treats it as ordinary text. Lines are laid out by
// messaging.PackUnitsHyphenated (the server's one wrapper and word breaker),
// measured by util.VisibleWidth and cut by display columns
// (runewidth.Truncate), so wide characters never run over. cellChars 0 (not
// reported) returns the label as it is, and the client ellipsizes (P18's
// fallback).
func ShortLabel(label string, cellChars int) string {
	if cellChars <= 0 {
		return label
	}
	label = strings.Join(strings.Fields(label), ` `)
	if util.VisibleWidth(label) <= cellChars {
		return label
	}
	name, tail := label, ``
	if m := labelOrdinal.FindStringSubmatch(label); m != nil && util.VisibleWidth(m[2])+2 <= cellChars {
		name, tail = m[1], ` `+m[2]
	}
	// Lines may run past two; the cut below takes the first two.
	lines := messaging.PackUnitsHyphenated(strings.Fields(name), 0, 0, cellChars)
	if tail != `` && len(lines) == 1 {
		return lines[0] + "\n" + tail[1:]
	}
	if len(lines) <= labelLines && util.VisibleWidth(lines[len(lines)-1]+tail) <= cellChars {
		lines[len(lines)-1] += tail
		return strings.Join(lines, "\n")
	}
	room := cellChars - util.VisibleWidth(tail) - 1 // one column for the ellipsis
	last := runewidth.Truncate(lines[labelLines-1], room, ``)
	return lines[0] + "\n" + strings.TrimRight(last, ` -`) + LabelEllipsis + tail
}

// NarrowestCellChars is the narrowest deck cell a label must fit, in
// characters a line: the narrowest shipped phone deck, the S21's 6. Each
// client reports its own width (connections.DeckReport.CellChars, stored by
// users.StoreReportedDeck and worked out by touchdeck.js cellCharsFor; 48px
// and 44px buttons at the 12px --deck-label both give six), so the server
// lays a live label out at the reported width; the label guards, the 3n
// noun review report and tests that mean "fits every shipped deck" measure
// at this one.
const NarrowestCellChars = 6

// FitsAsWritten reports whether text fits a cell of cellChars on its own
// breaks: ShortLabel cuts nothing, and its line break falls where the text
// has a space or straight after a hyphen the text writes ("Ban- ners",
// "Root-gap"), never inside a word ("ban-ners" gives "ban-n-" "ners"). The
// 3n noun label guard and the Task 12 label report call it.
func FitsAsWritten(text string, cellChars int) bool {
	text = strings.Join(strings.Fields(text), ` `)
	short := ShortLabel(text, cellChars)
	if short == text {
		return true
	}
	first, second, ok := strings.Cut(short, "\n")
	if !ok || strings.Contains(second, "\n") {
		return false
	}
	return first+` `+second == text || (strings.HasSuffix(first, `-`) && first+second == text)
}

// TypedLabel is text as a player types the word it shows, for a text that
// fits as written (FitsAsWritten): when ShortLabel breaks it at a syllable
// break the text writes, a hyphen then a space ("Ban- ners", spec 3n
// section 3: a line break is written as a space), the two halves join
// ("Banners"); every other hyphen, a hyphenated word's own ("Root-gap")
// among them, stays. The 3n noun label guard checks that typing it reaches
// the label's own noun (owner 2026-12-08, "Add both please").
func TypedLabel(text string, cellChars int) string {
	text = strings.Join(strings.Fields(text), ` `)
	first, second, ok := strings.Cut(ShortLabel(text, cellChars), "\n")
	if ok && strings.HasSuffix(first, `-`) && first+` `+second == text {
		return strings.TrimSuffix(first, `-`) + second
	}
	return text
}

// distinctLabels is each item's label as one built level sends it (short)
// and its full text (full: the aria when the item has none of its own; an item
// with its own aria gets the same " #N" tail appended by buildLevel). Two
// items in one level never show the same label (B5; guard 7 holds it): two
// names can shorten alike ("Rusty Iron Sword" and "Rusty Iron Shield" both
// read "Rusty"/"Iron…" at six) and two things can share a name, so each
// clashing item takes a trailing " #N", its place among the clash in cell
// order (cells stay put across rebuilds, A7), and ShortLabel keeps the
// number whole. If a numbered label meets another label, the clash is
// numbered again by each item's own cell, which no other item in the level
// has.
func distinctLabels(items []Item, cells []int, cellChars int) (short, full []string) {
	short = make([]string, len(items))
	full = make([]string, len(items))
	for i, it := range items {
		full[i] = it.Label
		short[i] = ShortLabel(it.Label, cellChars)
	}
	number := func(ordinal func(place, i int) int) bool {
		groups := map[string][]int{}
		for i, s := range short {
			groups[s] = append(groups[s], i)
		}
		clashed := false
		for _, group := range groups {
			if len(group) < 2 {
				continue
			}
			clashed = true
			slices.SortFunc(group, func(a, b int) int { return cells[a] - cells[b] })
			for place, i := range group {
				full[i] = fmt.Sprintf(`%s #%d`, items[i].Label, ordinal(place, i))
				short[i] = ShortLabel(full[i], cellChars)
			}
		}
		return clashed
	}
	if number(func(place, _ int) int { return place + 1 }) {
		number(func(_, i int) int { return cells[i] + 1 })
	}
	return short, full
}
