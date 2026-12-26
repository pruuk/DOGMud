package hooks

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

func TestScreenSizeChangedNotice_SendsOnceOnSmallScreen(t *testing.T) {
	const connId uint64 = 98840
	connections.RegisterTestConnection(connId)
	t.Cleanup(func() { connections.UnregisterTestConnection(connId) })
	connections.UpdateClientSettings(connId, func(cs *connections.ClientSettings) {
		cs.Display.ScreenWidth = 40
		cs.NAWSReported = true
	})

	u := users.NewTestUser(98840, `nawsuser`, `Nawsuser`, connId)
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{98840: u}))
	events.DrainQueuedMessagesForTest(u.UserId)

	require.Equal(t, events.Continue, ScreenSizeChangedNotice(events.ScreenSizeChanged{ConnectionId: connId}))
	msgs := events.DrainQueuedMessagesForTest(u.UserId)
	require.NotEmpty(t, msgs, "first small-screen notice delivered on MainWorker")
	joined := strings.Join(msgs, "\n")
	require.Contains(t, joined, `brief room descriptions`)
	require.Contains(t, joined, `light combat text`)

	// Second event on same connection sends nothing.
	require.Equal(t, events.Continue, ScreenSizeChangedNotice(events.ScreenSizeChanged{ConnectionId: connId}))
	require.Empty(t, events.DrainQueuedMessagesForTest(u.UserId))
}
