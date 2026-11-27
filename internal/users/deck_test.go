package users

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/stretchr/testify/require"
)

func deckConn(t *testing.T) connections.ConnectionId {
	t.Helper()
	const id connections.ConnectionId = 97301
	connections.RegisterTestWebsocketConnection(id)
	t.Cleanup(func() { connections.UnregisterTestConnection(id) })
	return id
}

// Section 6: the deck is stored per connection, cleaned, and the store says
// whether it changed what was there (a rotation does; a resend does not).
func TestStoreReportedDeck_StoresCleanedAndReportsAChange(t *testing.T) {
	id := deckConn(t)
	report := connections.DeckReport{Rows: 2, Cols: 6, Reserved: []int{5, 99, -1, 5}, Touch: true, CellChars: 7}
	require.True(t, StoreReportedDeck(id, report))
	require.Equal(t, connections.DeckReport{Reported: true, Rows: 2, Cols: 6, Reserved: []int{5}, Touch: true, CellChars: 7},
		connections.GetClientSettings(id).Deck)
	require.False(t, StoreReportedDeck(id, report), "the same deck again changes nothing")
	require.True(t, StoreReportedDeck(id, connections.DeckReport{Rows: 5, Cols: 3, Reserved: []int{14}, Touch: true}), "a rotation is a change")
}

// Decision A5: rows, columns and characters per cell line are clamped.
func TestStoreReportedDeck_Clamps(t *testing.T) {
	id := deckConn(t)
	StoreReportedDeck(id, connections.DeckReport{Rows: 0, Cols: 500, CellChars: 900, Touch: true})
	got := connections.GetClientSettings(id).Deck
	require.Equal(t, 1, got.Rows)
	require.Equal(t, MaxDeckCols, got.Cols)
	require.Equal(t, MaxCellChars, got.CellChars)
	require.Equal(t, []int{}, got.Reserved)
	StoreReportedDeck(id, connections.DeckReport{Rows: 99, Cols: 3, CellChars: -4})
	got = connections.GetClientSettings(id).Deck
	require.Equal(t, MaxDeckRows, got.Rows)
	require.Equal(t, 0, got.CellChars)
	StoreReportedDeck(id, connections.DeckReport{Rows: 2, Cols: 0})
	require.Equal(t, 1, connections.GetClientSettings(id).Deck.Cols, "zero columns clamp up to 1")
}
