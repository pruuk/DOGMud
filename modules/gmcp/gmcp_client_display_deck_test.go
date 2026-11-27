package gmcp

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/stretchr/testify/require"
)

// Section 6 and P18: Client.Display carries deck {rows, cols, reserved,
// touch, cellChars}; rows and cols must be whole numbers.
func TestReportedDeck(t *testing.T) {
	d, ok := reportedDeck([]byte(`{"cols":40,"deck":{"rows":2,"cols":6,"reserved":[11],"touch":true,"cellChars":6}}`))
	require.True(t, ok)
	require.Equal(t, connections.DeckReport{Rows: 2, Cols: 6, Reserved: []int{11}, Touch: true, CellChars: 6}, d)
	for _, bad := range []string{`{}`, `{"deck":null}`, `{"deck":{"rows":2}}`, `{"deck":{"cols":6}}`, `{"deck":{"rows":2.5,"cols":6}}`,
		`{"deck":{"rows":"2","cols":6}}`, `{"deck":{"rows":2,"cols":6,"reserved":[1.5]}}`, `not json`} {
		_, ok := reportedDeck([]byte(bad))
		require.False(t, ok, bad)
	}
}

func TestClientDisplay_StoresTheDeckOnAWebsocket(t *testing.T) {
	id := clientDisplayConn(t, 80)
	reportCols(id, `{"deck":{"rows":5,"cols":3,"reserved":[14],"touch":true,"cellChars":6}}`)
	got := connections.GetClientSettings(id).Deck
	require.Equal(t, connections.DeckReport{Reported: true, Rows: 5, Cols: 3, Reserved: []int{14}, Touch: true, CellChars: 6}, got)
	require.Equal(t, uint32(80), storedWidth(id), "a deck alone leaves the width")
}

func TestClientDisplay_IgnoresADeckFromANonWebsocket(t *testing.T) {
	const id uint64 = 97211 // registered, but a telnet connection
	connections.RegisterTestConnection(id)
	t.Cleanup(func() { connections.UnregisterTestConnection(id) })
	reportCols(id, `{"deck":{"rows":2,"cols":6,"touch":true}}`)
	require.False(t, connections.GetClientSettings(id).Deck.Reported)
}
