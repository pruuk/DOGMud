package rooms

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

func TestRoomSendText_ResolvesTouchCopyPerRecipient(t *testing.T) {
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

	touchUser := users.NewTestUser(9410, "rtouch", "Rtouch", touchConn)
	deskUser := users.NewTestUser(9411, "rdesk", "Rdesk", deskConn)
	defer users.SeedUsersForTest(map[int]*users.UserRecord{9410: touchUser, 9411: deskUser})()

	r := NewRoom("TestZone")
	r.RoomId = 99410
	r.AddPlayer(9410)
	r.AddPlayer(9411)
	events.DrainQueuedMessagesForTest(9410)
	events.DrainQueuedMessagesForTest(9411)

	r.SendText(messaging.CategorySystem, `<touch>Tap Interact > Bank</touch><typed>Type bank</typed>.`)

	gotTouch := events.DrainQueuedMessagesForTest(9410)
	gotDesk := events.DrainQueuedMessagesForTest(9411)
	require.Len(t, gotTouch, 1)
	require.Contains(t, gotTouch[0], "Tap Interact > Bank")
	require.NotContains(t, gotTouch[0], "Type bank")
	require.Len(t, gotDesk, 1)
	require.Contains(t, gotDesk[0], "Type bank")
	require.NotContains(t, gotDesk[0], "Tap Interact > Bank")
}
