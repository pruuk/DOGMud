package inputhandlers

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/stretchr/testify/require"
)

func TestStoreAnsiScreenSize_QueuesScreenSizeChangedOnWidthUpdate(t *testing.T) {
	const connId connections.ConnectionId = 98850
	connections.RegisterTestConnection(connId)
	t.Cleanup(func() { connections.UnregisterTestConnection(connId) })
	events.DrainQueuedByTypeForTest(`ScreenSizeChanged`)
	t.Cleanup(func() { events.DrainQueuedByTypeForTest(`ScreenSizeChanged`) })

	storeAnsiScreenSize(connId, 42, 24)
	queued := events.DrainQueuedByTypeForTest(`ScreenSizeChanged`)
	require.Len(t, queued, 1)
	require.Equal(t, connId, queued[0].(events.ScreenSizeChanged).ConnectionId)

	// Same width again does not re-queue.
	storeAnsiScreenSize(connId, 42, 24)
	require.Empty(t, events.DrainQueuedByTypeForTest(`ScreenSizeChanged`))
}
