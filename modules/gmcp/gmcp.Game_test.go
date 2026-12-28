package gmcp

import (
	"encoding/json"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/web"
	"github.com/stretchr/testify/require"
)

// #1001: Game.Info includes the server's clientVersion hash so a suspended
// standalone/home-screen web client reloads itself after a deploy.
func TestGameInfo_IncludesClientVersion(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	drainFrames(viewer.UserId)
	g := &GMCPGameModule{}
	g.onJoinLeave(events.PlayerSpawn{UserId: viewer.UserId})
	frames := drainFrames(viewer.UserId)[`Game`]
	require.Len(t, frames, 1)
	raw, ok := frames[0].(string)
	require.True(t, ok, "Game payload is a JSON string")
	var parsed struct {
		Info struct {
			ClientVersion string `json:"clientVersion"`
		} `json:"Info"`
	}
	require.NoError(t, json.Unmarshal([]byte(raw), &parsed))
	require.Equal(t, web.ClientAssetVersion(), parsed.Info.ClientVersion)
	require.NotEmpty(t, parsed.Info.ClientVersion)
}
