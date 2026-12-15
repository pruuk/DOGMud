package follow

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/events"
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

func TestListeners_AFollowingMobDoesNotIdle(t *testing.T) {
	t.Cleanup(ResetForTest())
	t.Cleanup(events.SwapListenersForTest())
	RegisterListeners()
	startFollow(Who{UserId: 1}, Who{MobInstanceId: 501}, 0)
	require.Equal(t, events.Cancel, events.DoListeners(events.MobIdle{MobInstanceId: 501}))
	require.Equal(t, events.Continue, events.DoListeners(events.MobIdle{MobInstanceId: 502}))
}
