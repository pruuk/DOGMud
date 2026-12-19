package leaderboards

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/plugins"
	"github.com/stretchr/testify/require"
)

// The first round counts before anyone has opened a board: the boards must
// already have room, or they stay empty until the next count.
func TestFirstCount_HasRoomForNames(t *testing.T) {
	mudlog.SetupLogger(nil, "", "", false)
	l := &LeaderboardModule{plug: plugins.New(`leaderboards-test`, `1.0`)}
	l.newRoundHandler(events.NewRound{})
	require.NotEmpty(t, l.LB_Power.Top)
	require.NotEmpty(t, l.LB_Achievements.Top)
}
