package users

import (
	"slices"

	"github.com/GoMudEngine/GoMud/internal/connections"
)

// The touch deck's input limits (decision A5 of touch plan 3a-1). They
// bound what a client may claim, as MinWrapWidth does for columns; they tune
// nothing.
const (
	MaxDeckRows  = 8
	MaxDeckCols  = 24
	MaxCellChars = 40
)

// StoreReportedDeck stores a web client's deck report on its connection,
// cleaned (cleanDeck), and reports whether it changed what was stored: a
// rotation or a reconnect does, a resend of the same deck does not. The
// caller checks that the connection is a websocket.
func StoreReportedDeck(id connections.ConnectionId, d connections.DeckReport) bool {
	clean := cleanDeck(d)
	changed := false
	connections.UpdateClientSettings(id, func(cs *connections.ClientSettings) {
		if !cs.Deck.Equal(clean) {
			cs.Deck = clean
			changed = true
		}
	})
	return changed
}

// cleanDeck clamps rows to 1..MaxDeckRows, columns to 1..MaxDeckCols and
// characters per cell line to 0..MaxCellChars, keeps each reserved cell once
// when it lies on the grid, sorted, and marks the deck reported.
func cleanDeck(d connections.DeckReport) connections.DeckReport {
	out := connections.DeckReport{
		Reported:  true,
		Rows:      min(max(d.Rows, 1), MaxDeckRows),
		Cols:      min(max(d.Cols, 1), MaxDeckCols),
		Touch:     d.Touch,
		CellChars: min(max(d.CellChars, 0), MaxCellChars),
		Reserved:  []int{},
	}
	cells := out.Rows * out.Cols
	for _, c := range d.Reserved {
		if c >= 0 && c < cells && !slices.Contains(out.Reserved, c) {
			out.Reserved = append(out.Reserved, c)
		}
	}
	slices.Sort(out.Reserved)
	return out
}
