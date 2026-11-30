package buttons

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// labelLines is how many lines a deck label may take (guard 7: two lines,
// then an ellipsis, the full text in aria).
const labelLines = 2

// labelEllipsis ends a label cut short.
const labelEllipsis = `…`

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
// and one other character treats it as ordinary text. Lines are wrapped by
// messaging.WrapAnsi, the server's one wrapper, and measured by
// util.VisibleWidth. cellChars 0 (not reported) returns the label as it is,
// and the client ellipsizes (P18's fallback).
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
	lines := labelWrap(name, cellChars)
	if tail != `` && len(lines) == 1 {
		return lines[0] + "\n" + tail[1:]
	}
	if len(lines) <= labelLines && util.VisibleWidth(lines[len(lines)-1]+tail) <= cellChars {
		lines[len(lines)-1] += tail
		return strings.Join(lines, "\n")
	}
	room := cellChars - util.VisibleWidth(tail) - 1 // one cell for the ellipsis
	last := []rune(lines[labelLines-1])
	if len(last) > room {
		last = last[:room]
	}
	return lines[0] + "\n" + strings.TrimRight(string(last), ` -`) + labelEllipsis + tail
}

// labelWrap is text's lines at cellChars, wrapped by messaging.WrapAnsi once
// labelHyphenate has split each word longer than a line; it may return more
// than two lines.
func labelWrap(text string, cellChars int) []string {
	return strings.Split(messaging.WrapAnsi(labelHyphenate(text, cellChars), cellChars), "\n")
}

// labelHyphenate splits each word of text longer than cellChars into pieces
// that end in a hyphen, as the approved mockup draws "Inter-" "act", and
// joins the words with single spaces. It breaks no line: WrapAnsi never
// splits a word longer than the line (F59), and this is the one job it adds.
func labelHyphenate(text string, cellChars int) string {
	words := []string{}
	for w := range strings.FieldsSeq(text) {
		for cellChars > 1 && util.VisibleWidth(w) > cellChars {
			r := []rune(w)
			words = append(words, string(r[:cellChars-1])+`-`)
			w = string(r[cellChars-1:])
		}
		words = append(words, w)
	}
	return strings.Join(words, ` `)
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
