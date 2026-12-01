// Package menu is DOGMud's one menu primitive: a numbered list of choices,
// how it looks, and how a typed line resolves against it. It holds no session
// state and does no I/O; internal/users (game menus) and internal/prompt
// (builder and player flows) supply the input sessions.
package menu

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/GoMudEngine/GoMud/internal/messaging"
)

// Markers carried in the 4-wide marker column. The symbol carries the
// meaning; colour only reinforces it (owner is green/blue colourblind).
const (
	MarkerQuest   = "[!]" // new quest
	MarkerHandIn  = "[?]" // quest ready to hand in
	MarkerInfo    = "[*]" // writer-flagged info not yet heard
	MarkerChecked = "[x]" // a builder toggle that is selected
)

const (
	numberColor  = "command"
	markerColor  = "yellow-bold"
	dimColor     = "8"
	labelColor   = "menu-label" // undimmed lines; brighter than the grey screen category
	columnWidth  = 39
	leftMargin   = "  "
	markerColumn = 4
)

// Entry is one numbered choice.
type Entry struct {
	Id      string   // returned on choice; also matched when typed exactly
	Marker  string   // "", or one of the Marker constants
	Label   string   // natural language, one line
	Detail  string   // optional second line, indented under the label
	Dim     bool     // rendered grey: heard info, small talk
	Aliases []string // extra exact words that pick this entry ("y", "n")

	// Hidden leaves the entry out of the text: it is not rendered, not
	// numbered, not counted by the footer, and it is matched only by its
	// exact Id (never its label, an alias or a prefix). Its Id must not be
	// all digits, which Resolve reads as a number first. The touch deck
	// shows it as a button, so a card can offer the deck's Leave while every
	// client reads the card's text unchanged (touch arc spec 3, D29). A
	// menu's Default must not name a hidden entry, since the footer names
	// the default by its number (LintLabels refuses it).
	Hidden bool
	// Back draws the entry in the touch deck's back slot (a card's
	// ‹Topics). The text is unchanged.
	Back bool
	// DeckLabel is the deck's word for the entry when it differs from Label
	// ("" uses Label). The text never shows it.
	DeckLabel string
}

// Menu is a heading, numbered entries, and an optional final Leave entry.
type Menu struct {
	Heading string
	// Body is optional paragraphs between the heading and the entries,
	// each wrapped to the width given to Render (an offer card's objective
	// and reward). The labels lint does not read it.
	Body       []string
	Entries    []Entry
	Leave      string // label of the final numbered leave entry; "" for none
	Default    string // Id chosen on Enter; "" for none
	Footer     string // overrides the computed footer
	Columns    int    // 2 lays name-only lists side by side (long admin lists); Detail is not shown in this mode
	Prefix     bool   // a unique label prefix resolves (builders only)
	AcceptText bool   // an unmatched line resolves as Text (free-text builders)

	// NoEnter makes Enter answer nothing: Resolve returns Empty for a blank
	// line before Default and Leave are read, and the computed footer is
	// "Type a number." (a Footer of the menu's own still wins). The talk
	// list and its cards set it, so a stray Enter after the last page never
	// ends a talk or declines an offer (owner ruling 2026-11-30). Prompt
	// menus leave it off: there Enter still picks Default or Leave.
	NoEnter bool

	// LeaveAliases are extra exact words that pick Leave, checked before
	// numbers so a builder's "0" can mean done. Ignored when Leave is "".
	LeaveAliases []string
}

// visible returns the entries the text shows, in order: every entry that
// is not Hidden. With no hidden entry it returns Entries itself, so such a
// menu renders and resolves exactly as before.
func (m Menu) visible() []Entry {
	hidden := 0
	for _, e := range m.Entries {
		if e.Hidden {
			hidden++
		}
	}
	if hidden == 0 {
		return m.Entries
	}
	out := make([]Entry, 0, len(m.Entries)-hidden)
	for _, e := range m.Entries {
		if !e.Hidden {
			out = append(out, e)
		}
	}
	return out
}

// all returns the entries as numbered: the visible ones, then Leave.
func (m Menu) all() []Entry {
	vis := m.visible()
	if m.Leave == "" {
		return vis
	}
	out := make([]Entry, 0, len(vis)+1)
	out = append(out, vis...)
	return append(out, Entry{Label: m.Leave})
}

// Numbered is the menu's entries as Render numbers them: entry i is number
// i+1, and when Leave is set the last is the Leave entry, with an empty Id
// and Leave as its label. Hidden entries are left out. The touch deck draws
// a menu's choices from it (plan 3f). The slice may be Entries itself, so
// the caller must not change it.
func (m Menu) Numbered() []Entry { return m.all() }

// HiddenEntries is the menu's Hidden entries in their order, nil when there
// are none.
func (m Menu) HiddenEntries() []Entry {
	var out []Entry
	for _, e := range m.Entries {
		if e.Hidden {
			out = append(out, e)
		}
	}
	return out
}

// Render draws the menu for a reader width columns wide (their
// UserRecord.WrapWidth). Callers send it on messaging.CategoryScreen (player
// menus) or CategoryAdmin (builders). It is RenderParts's text.
func Render(m Menu, width int) string {
	text, _ := RenderParts(m, width)
	return text
}

// RenderParts draws the menu as Render does and returns its keep-together
// units with it: the line counts, in order, of the stretches a pager must
// not split (touch arc plan 3f, option A; decision C46). The first unit is
// the heading, the body and the first entry, with every line between them;
// each further entry is a unit of its own (its label lines and its Detail
// lines); the last entry's unit also takes the blank line and the footer. A
// card (IsCard) has two units instead: its heading and body, then every
// entry with the blank line and the footer, so its choices (Accept and
// Leave) never split across pages (C98). A two-column menu, or one with no
// entries, is one unit, and so is a card with no heading or body. The units
// add up to the text's line count. users.OpenMenu sends the units with the
// text (events.Message.Units).
func RenderParts(m Menu, width int) (string, []int) {
	var b strings.Builder
	if m.Heading != "" {
		b.WriteString(strings.Join(wrapLines(m.Heading, width), "\n"))
		b.WriteString("\n\n")
	}
	if len(m.Body) > 0 {
		for _, para := range m.Body {
			for _, line := range wrapLines(para, width) {
				b.WriteString(line)
				b.WriteString("\n")
			}
		}
		b.WriteString("\n")
	}
	entries := m.all()
	before := strings.Count(b.String(), "\n") // the heading's and body's lines
	var ends []int                            // the line breaks written once each entry is drawn
	if len(entries) > 0 {
		if m.Columns == 2 {
			renderColumns(&b, entries)
		} else {
			numW := len(strconv.Itoa(len(entries)))
			for i, e := range entries {
				renderEntry(&b, i+1, numW, e, width)
				ends = append(ends, strings.Count(b.String(), "\n"))
			}
		}
		b.WriteString("\n")
	}
	b.WriteString(strings.Join(wrapLines(footer(m), width), "\n"))
	text := b.String()
	total := strings.Count(text, "\n") + 1
	if m.IsCard() && len(ends) > 0 {
		// A card's choices travel together (C98).
		if before == 0 {
			return text, []int{total}
		}
		return text, []int{before, total - before}
	}
	return text, menuUnits(ends, total)
}

// IsCard reports whether m is a card: it has an entry for the touch deck's
// back slot (an offer's or a sale's Accept and Leave,
// conversation.cardMenu). RenderParts keeps a card's choices on one page,
// and the pager's q skips to them (plan 3f C71, C98).
func (m Menu) IsCard() bool {
	return slices.ContainsFunc(m.Entries, func(e Entry) bool { return e.Back })
}

// menuUnits is RenderParts's units for a text of total lines, given the
// line breaks written once each entry was drawn (ends, empty for a
// two-column menu or one with no entries): entry 1's unit runs from the
// top, each further entry's from the entry before it, and the last takes
// the rest (the blank line and the footer).
func menuUnits(ends []int, total int) []int {
	if len(ends) == 0 {
		return []int{total}
	}
	units := make([]int, len(ends))
	prev := 0
	for i, end := range ends {
		units[i] = end - prev
		prev = end
	}
	units[len(units)-1] += total - prev
	return units
}

func numberText(n, numW int) string {
	return fmt.Sprintf(`<ansi fg="%s">%*d.</ansi>`, numberColor, numW, n)
}

func markerText(marker string) string {
	if marker == "" {
		return strings.Repeat(" ", markerColumn)
	}
	return fmt.Sprintf(`<ansi fg="%s">%s</ansi>`, markerColor, marker) +
		strings.Repeat(" ", max(0, markerColumn-utf8.RuneCountInString(marker)))
}

// lineColor is the colour of an entry's label and detail. Every line gets an
// explicit colour: menus ride grey categories (screen, admin), so a dimmed
// line is only dimmer when the others are coloured brighter.
func lineColor(e Entry) string {
	if e.Dim {
		return dimColor
	}
	return labelColor
}

func labelText(e Entry) string {
	return fmt.Sprintf(`<ansi fg="%s">%s</ansi>`, lineColor(e), e.Label)
}

// labelLines splits a label that does not fit in avail columns on word
// boundaries; a label that fits, or a reader too narrow for any label column,
// keeps it on one line.
func labelLines(label string, avail int) []string {
	if avail <= 0 || utf8.RuneCountInString(label) <= avail {
		return []string{label}
	}
	if lines := wrapLines(label, avail); len(lines) > 0 {
		return lines
	}
	return []string{label}
}

func renderEntry(b *strings.Builder, n, numW int, e Entry, width int) {
	b.WriteString(leftMargin)
	b.WriteString(numberText(n, numW))
	b.WriteString(" ")
	b.WriteString(markerText(e.Marker))
	// A label wider than the reader wraps, each further line indented under
	// the label's first character (#842: a phone client cut labels mid-word).
	labelStart := len(leftMargin) + numW + 2 + max(markerColumn, utf8.RuneCountInString(e.Marker))
	for i, line := range labelLines(e.Label, width-labelStart) {
		if i > 0 {
			b.WriteString("\n")
			b.WriteString(strings.Repeat(" ", labelStart))
		}
		b.WriteString(labelText(Entry{Label: line, Dim: e.Dim}))
	}
	b.WriteString("\n")
	if e.Detail == "" {
		return
	}
	indent := strings.Repeat(" ", len(leftMargin)+numW+2+markerColumn)
	for _, line := range wrapLines(e.Detail, width-len(indent)) {
		b.WriteString(indent)
		fmt.Fprintf(b, `<ansi fg="%s">%s</ansi>`, lineColor(e), line)
		b.WriteString("\n")
	}
}

func renderColumns(b *strings.Builder, entries []Entry) {
	numW := len(strconv.Itoa(len(entries)))
	// One column is reserved as a separator so a full-width label never
	// touches the next cell's number.
	labelW := columnWidth - numW - 2 - markerColumn - 1
	for i, e := range entries {
		if i%2 == 0 {
			b.WriteString(leftMargin)
		}
		label := e.Label
		if rs := []rune(label); len(rs) > labelW {
			label = string(rs[:labelW])
		}
		cell := numberText(i+1, numW) + " " + markerText(e.Marker) + labelText(Entry{Label: label, Dim: e.Dim})
		b.WriteString(cell)
		if i%2 == 0 && i+1 < len(entries) {
			b.WriteString(strings.Repeat(" ", columnWidth-(numW+2+markerColumn+utf8.RuneCountInString(label))))
		} else {
			b.WriteString("\n")
		}
	}
}

func footer(m Menu) string {
	if m.Footer != "" {
		return m.Footer
	}
	if m.NoEnter {
		// Enter answers nothing here (Resolve), so the footer names only the
		// number (owner ruling 2026-11-30).
		return "Type a number."
	}
	if m.Default != "" {
		// The default's number counts only the entries the text shows.
		for i, e := range m.visible() {
			if e.Id == m.Default {
				return fmt.Sprintf("Type a number, or press Enter for %d.", i+1)
			}
		}
	}
	if m.Leave != "" {
		return "Type a number, or press Enter to leave."
	}
	return "Type a number."
}

// wrapLines splits text into lines with the game's one word wrapper,
// messaging.WrapAnsi. Empty text gives no lines.
func wrapLines(text string, width int) []string {
	if text == "" {
		return nil
	}
	return strings.Split(messaging.WrapAnsi(text, width), "\n")
}
