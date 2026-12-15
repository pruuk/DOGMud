package follow

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// A follower mob that despawned has no instance: getFollowers drops it and
// ends its link, as followLeader does for a vanished leader.
func TestGetFollowers_DropsAVanishedFollowerMob(t *testing.T) {
	t.Cleanup(ResetForTest())
	leader := Who{UserId: 1}
	gone := Who{MobInstanceId: 987654}
	kept := Who{UserId: 2}
	startFollow(leader, gone, 0)
	startFollow(leader, kept, 0)
	require.True(t, isFollowing(gone))

	got := getFollowers(leader)

	require.Equal(t, []Who{kept}, got)
	require.False(t, isFollowing(gone), "the vanished follower's link is dropped")
	require.True(t, isFollowing(kept))
}
