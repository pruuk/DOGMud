package users

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/stretchr/testify/require"
)

func TestUserRecord_HasTouchDeck(t *testing.T) {
	var nilUser *UserRecord
	require.False(t, nilUser.HasTouchDeck())

	noConn := &UserRecord{UserId: 99101}
	require.False(t, noConn.HasTouchDeck())

	cd := connections.Add(nil, nil)
	t.Cleanup(func() { connections.Remove(cd.ConnectionId()) })
	connections.OverwriteClientSettings(cd.ConnectionId(), connections.ClientSettings{
		Deck: connections.DeckReport{Reported: true, Touch: false, Rows: 2, Cols: 6},
	})
	u := &UserRecord{UserId: 99101, connectionId: cd.ConnectionId()}
	require.False(t, u.HasTouchDeck(), "touch off is not an active touch deck")

	connections.OverwriteClientSettings(cd.ConnectionId(), connections.ClientSettings{
		Deck: connections.DeckReport{Reported: true, Touch: true, Rows: 2, Cols: 6},
	})
	require.True(t, u.HasTouchDeck(), "upright phone deck is active")
}
