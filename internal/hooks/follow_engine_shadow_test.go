package hooks

import (
	"fmt"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/follow"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/stretchr/testify/require"
)

// Until F3 the shadow hook steps hidden shadowers, so the engine leaves out a
// party member whose live shadow names the leader while hidden; a revealed
// one walks with the party (spec 1.1). One subtest per case: a party is
// global state, and the second case must not meet the first one's.
func TestFollowEngine_InterimShadowIsSteppedOnce(t *testing.T) {
	for _, hidden := range []bool{true, false} {
		t.Run(fmt.Sprintf("hidden=%v", hidden), func(t *testing.T) {
			s := newShadowScene(t)
			t.Cleanup(follow.ResetForTest())
			roomA := rooms.LoadRoom(shadowRoomA)
			s.place(shadowPlayer, true, roomA)
			s.place(shadowPlayer, false, roomA)
			p := parties.New(shadowQuarryUser)
			require.True(t, p.InvitePlayer(shadowSlyUser))
			require.True(t, p.AcceptInvite(shadowSlyUser))
			t.Cleanup(p.Disband)
			s.shadowTarget(s.sly(shadowPlayer), shadowPlayer, false, true, hidden)
			evt := moveEvent(shadowPlayer, true, shadowRoomA, shadowRoomB)
			evt.Cause = events.CauseWalk

			follow.OnRoomChange(evt)
			RoomChangeShadowFollow(evt)
			require.Len(t, s.queued(shadowPlayer), 1, "hidden=%v: one step in all, from one mover", hidden)
		})
	}
}
