package hooks

import (
	"fmt"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/follow"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/stretchr/testify/require"
)

// Spec 4.2 F3 "Handoff": a hidden shadower that is also a party member is
// stepped exactly once, by the engine alone, as kind shadow; a revealed one is
// stepped once as a party member (spec 1.1). One subtest per case: a party is
// global state.
func TestFollowShadow_AShadowingPartyMemberIsSteppedOnceByTheEngine(t *testing.T) {
	for _, hidden := range []bool{true, false} {
		t.Run(fmt.Sprintf("hidden=%v", hidden), func(t *testing.T) {
			s := newShadowScene(t)
			roomA := rooms.LoadRoom(shadowRoomA)
			s.place(shadowPlayer, true, roomA)
			s.place(shadowPlayer, false, roomA)
			p := parties.New(shadowQuarryUser)
			require.True(t, p.InvitePlayer(shadowSlyUser))
			require.True(t, p.AcceptInvite(shadowSlyUser))
			t.Cleanup(p.Disband)
			s.shadowTarget(s.sly(shadowPlayer), shadowPlayer, false, true, hidden)

			follow.OnRoomChange(walkEvent(shadowPlayer, true, shadowRoomA, shadowRoomB))

			require.Equal(t, []string{"north"}, s.queued(shadowPlayer), "hidden=%v: one step, from the engine", hidden)
		})
	}
}
