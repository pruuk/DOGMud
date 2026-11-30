package gmcp

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/events"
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

// D30, B4: turning the screen reader on or off folds or unfolds every level,
// so the deck resets as for a new deck; the same report again changes
// nothing.
func TestClientDisplay_AScreenReaderChangeResetsTheDeck(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	report := func(on bool) {
		payload := []byte(`{"screenreader":false}`)
		if on {
			payload = []byte(`{"screenreader":true}`)
		}
		clientDisplayHandler(GMCPClientDisplay{ConnectionId: viewer.ConnectionId(), Payload: payload})
	}
	report(true)
	require.Equal(t, 1, runQueuedButtonUpdates(), "a change resets")
	report(true)
	require.Zero(t, runQueuedButtonUpdates(), "the same report again resets nothing")
}

// D30, B4 (review I6): the fold reads the connection's report OR the
// account's setting, so `set screenreader on|off` (which fires
// UserSettingChanged "screenreader", internal/usercommands/set.go:253 and
// internal/users/screenreader.go:60) resets the deck too; another setting
// does not.
func TestButtons_TheScreenReaderSettingResetsTheDeck(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	viewer.ScreenReader = true
	buttonsSettingChangedHandler(events.UserSettingChanged{UserId: viewer.UserId, Name: `screenreader`})
	require.Equal(t, 1, runQueuedButtonUpdates(), "the account setting changed: reset")
	buttonsSettingChangedHandler(events.UserSettingChanged{UserId: viewer.UserId, Name: `combatverbosity`})
	require.Zero(t, runQueuedButtonUpdates(), "another setting resets nothing")
}
