package follow

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/contest"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

func TestListeners_LeavingTheGameEndsBothSidesLinks(t *testing.T) {
	t.Cleanup(ResetForTest())
	t.Cleanup(events.SwapListenersForTest())
	RegisterListeners()
	startFollow(Who{UserId: 1}, Who{UserId: 2}, 0)
	startFollow(Who{UserId: 2}, Who{UserId: 3}, 0)
	pending[Who{UserId: 2}] = step{round: 1}
	events.DoListeners(events.PlayerDespawn{UserId: 2})
	require.False(t, HasPendingStepForTest(Who{UserId: 2}), "the leaver's pending step clears")
	require.False(t, isFollowing(Who{UserId: 2}), "the leaver's own follow ends")
	require.False(t, isFollowing(Who{UserId: 3}), "the leaver's followers' links end")
}

// P6: keyed by InstanceId. On master the listener read MobId.
func TestListeners_AMobsDeathEndsItsLinks(t *testing.T) {
	t.Cleanup(ResetForTest())
	t.Cleanup(events.SwapListenersForTest())
	RegisterListeners()
	startFollow(Who{MobInstanceId: 501}, Who{UserId: 2}, 0)
	startFollow(Who{UserId: 1}, Who{MobInstanceId: 501}, 0)
	pending[Who{MobInstanceId: 501}] = step{round: 1}
	events.DoListeners(events.MobDeath{MobId: 7, InstanceId: 501})
	require.False(t, isFollowing(Who{UserId: 2}), "the dead mob's follower's link ends")
	require.False(t, isFollowing(Who{MobInstanceId: 501}), "the dead mob's own follow ends")
	require.False(t, HasPendingStepForTest(Who{MobInstanceId: 501}), "the dead mob's pending step clears")
}

// Spec 1.1, MobDeath: a dead mob is forgotten as a sensed shadower.
func TestListeners_AMobsDeathForgetsItAsASensedShadower(t *testing.T) {
	mudlog.SetupLogger(nil, "", "", false) // the sense roll's skill award logs
	t.Cleanup(ResetForTest())
	t.Cleanup(events.SwapListenersForTest())
	RegisterListeners()
	t.Cleanup(actions.SetShadowSenseContestForTest(func(float64, []contest.Entry) contest.Result {
		return contest.Result{Success: true}
	}))
	m := &mobs.Mob{InstanceId: 9791, Character: *characters.New()}
	mobs.SetInstanceForTest(9791, m)
	t.Cleanup(func() { mobs.SetInstanceForTest(9791, nil) })
	quarry := actions.NewUserActor(users.NewTestUser(9792, "kessa", "Kessa", 0))
	sly := actions.NewMobActor(m)
	actions.ShadowSenseRoll(sly, quarry, &rooms.Room{RoomId: 9793, Lamp: rooms.LampPtr(60)})
	require.True(t, actions.ShadowSensedBy(quarry, sly), "fixture: sensed")

	events.DoListeners(events.MobDeath{InstanceId: 9791})

	require.False(t, actions.ShadowSensedBy(quarry, sly), "the instance still exists here, so only the listener can have dropped it")
}

func TestListeners_AFollowingMobDoesNotIdle(t *testing.T) {
	t.Cleanup(ResetForTest())
	t.Cleanup(events.SwapListenersForTest())
	RegisterListeners()
	startFollow(Who{UserId: 1}, Who{MobInstanceId: 501}, 0)
	require.Equal(t, events.Cancel, events.DoListeners(events.MobIdle{MobInstanceId: 501}))
	require.Equal(t, events.Continue, events.DoListeners(events.MobIdle{MobInstanceId: 502}))
}
