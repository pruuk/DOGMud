package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

func TestTouchCopy_HintAndHelpSwitchByTouchDeck(t *testing.T) {
	defer seedAllRegistries()()
	useDogmudTemplates(t)
	touchConn := connections.Add(nil, nil).ConnectionId()
	deskConn := connections.Add(nil, nil).ConnectionId()
	t.Cleanup(func() {
		connections.Remove(touchConn)
		connections.Remove(deskConn)
	})
	connections.OverwriteClientSettings(touchConn, connections.ClientSettings{
		Deck: connections.DeckReport{Reported: true, Touch: true, Rows: 2, Cols: 6},
	})
	connections.OverwriteClientSettings(deskConn, connections.ClientSettings{
		Display: connections.DisplaySettings{ScreenWidth: 80},
	})

	touchUser := users.NewTestUser(9510, "tcopy", "Tcopy", touchConn)
	deskUser := users.NewTestUser(9511, "dcopy", "Dcopy", deskConn)
	room := rooms.NewRoom("TestZone")
	room.RoomId = 99510
	room.IsBank = true
	room.IsStorage = true

	// 1. Hint with no quest.
	events.DrainQueuedMessagesForTest(touchUser.UserId)
	events.DrainQueuedMessagesForTest(deskUser.UserId)
	_, err := Hint("", touchUser, room, 0)
	require.NoError(t, err)
	_, err = Hint("", deskUser, room, 0)
	require.NoError(t, err)
	touchHint := events.DrainQueuedMessagesForTest(touchUser.UserId)
	deskHint := events.DrainQueuedMessagesForTest(deskUser.UserId)
	require.Len(t, touchHint, 1)
	require.Contains(t, touchHint[0], "Tap Interact > Talk")
	require.NotContains(t, touchHint[0], "<touch>")
	require.Len(t, deskHint, 1)
	require.Contains(t, deskHint[0], "talk")
	require.NotContains(t, deskHint[0], "Tap Interact > Talk")

	// 2. Help pages (GetHelpContentsFor + Help command).
	touchHelp, err := GetHelpContentsFor("healing-spells", 42, true)
	require.NoError(t, err)
	require.Contains(t, touchHelp, "Open the Conditions tab")
	require.NotContains(t, touchHelp, "Type conditions")
	deskHelp, err := GetHelpContentsFor("healing-spells", 80, false)
	require.NoError(t, err)
	require.Contains(t, deskHelp, "conditions")
	require.NotContains(t, deskHelp, "Open the Conditions tab")

	// 3. Bank and storage room alerts.
	touchDetails := rooms.GetDetails(room, touchUser)
	require.Contains(t, touchDetails.RoomAlerts, rooms.AlertBankTouch)
	require.Contains(t, touchDetails.RoomAlerts, rooms.AlertStorageTouch)
	deskDetails := rooms.GetDetails(room, deskUser)
	require.Contains(t, deskDetails.RoomAlerts, rooms.AlertBank)
	require.Contains(t, deskDetails.RoomAlerts, rooms.AlertStorage)
}
