package follow

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// kindsScene: room 1, leader Aliceia (user 1), players Bobrick (2) and
// Cadwyn (3), mobs 501 and 502, all in room 1.
func kindsScene(t *testing.T) (leader *users.UserRecord, square *rooms.Room) {
	t.Helper()
	t.Cleanup(ResetForTest())
	square = &rooms.Room{RoomId: 1, Zone: "TestZone", Exits: map[string]exit.RoomExit{"north": {RoomId: 2}}}
	t.Cleanup(rooms.SeedRoomsForTest(map[int]*rooms.Room{1: square}, map[string]*rooms.ZoneConfig{
		"TestZone": {Name: "TestZone", RoomId: 1, RoomIds: map[int]struct{}{1: {}}},
	}))
	us := map[int]*users.UserRecord{}
	for id, name := range map[int]string{1: "Aliceia", 2: "Bobrick", 3: "Cadwyn"} {
		u := users.NewTestUser(id, name, name, uint64(1000+id))
		u.Character.RoomId = 1
		us[id] = u
		square.AddPlayer(id)
	}
	t.Cleanup(users.SeedUsersForTest(us))
	m1 := &mobs.Mob{InstanceId: 501, Character: *characters.New()}
	m2 := &mobs.Mob{InstanceId: 502, Character: *characters.New()}
	m1.Character.RoomId, m2.Character.RoomId = 1, 1
	t.Cleanup(mobs.SeedMobsForTest(map[int]*mobs.Mob{}, map[int]*mobs.Mob{501: m1, 502: m2}))
	square.AddMob(501)
	square.AddMob(502)
	t.Cleanup(func() {
		for _, id := range []int{1, 2, 3} {
			if p := parties.Get(id); p != nil {
				p.Disband()
			}
		}
	})
	return us[1], square
}

// listedKind finds w in list and returns its kind; it fails the test when w is
// listed twice.
func listedKind(t *testing.T, list []Follower, w Who) (Kind, bool) {
	t.Helper()
	n, k := 0, Kind(-1)
	for _, f := range list {
		if f.Who == w {
			n++
			k = f.Kind
		}
	}
	require.LessOrEqual(t, n, 1, "a follower is listed once (spec 1.2)")
	return k, n == 1
}

func TestFollowersOf_ListsEachKindOnceInSpecOrder(t *testing.T) {
	_, square := kindsScene(t)
	leader := Who{UserId: 1}
	p := parties.New(1)
	require.True(t, p.InvitePlayer(2))
	require.True(t, p.AcceptInvite(2))
	startFollow(leader, Who{UserId: 2}, 0) // a member who also typed follow
	startFollow(leader, Who{UserId: 3}, 0)
	mobs.GetInstance(501).Character.Charmed = characters.NewCharm(1, -1, "")
	startFollow(leader, Who{MobInstanceId: 501}, 0) // charmed wins over follow
	startFollow(leader, Who{MobInstanceId: 502}, 0)

	list := FollowersOf(leader, square)
	k, ok := listedKind(t, list, Who{UserId: 2})
	require.True(t, ok)
	require.Equal(t, KindParty, k)
	k, ok = listedKind(t, list, Who{UserId: 3})
	require.True(t, ok)
	require.Equal(t, KindFollow, k)
	k, ok = listedKind(t, list, Who{MobInstanceId: 501})
	require.True(t, ok)
	require.Equal(t, KindCharmed, k)
	k, ok = listedKind(t, list, Who{MobInstanceId: 502})
	require.True(t, ok)
	require.Equal(t, KindFollow, k)
	_, ok = listedKind(t, list, leader)
	require.False(t, ok, "the leader never follows themselves")
}

func TestFollowersOf_ACompanionNeedsAPlayerOwnerAndTheRecord(t *testing.T) {
	leader, square := kindsScene(t)
	m := mobs.GetInstance(501)
	m.Character.Charmed = characters.NewCharm(1, -1, "")
	leader.Character.Companions = []characters.CompanionInfo{{InstanceId: 501}}
	k, ok := listedKind(t, FollowersOf(Who{UserId: 1}, square), Who{MobInstanceId: 501})
	require.True(t, ok)
	require.Equal(t, KindCompanion, k)

	// A mob leader never has companions here (spec 1.2: isCompanionOf needs a
	// player owner).
	m.Character.Charmed = characters.NewCharm(0, -1, "")
	_, ok = listedKind(t, FollowersOf(Who{MobInstanceId: 502}, square), Who{MobInstanceId: 501})
	require.False(t, ok)
}

func TestFollowersOf_PackmatesFollowTheirAlpha(t *testing.T) {
	_, square := kindsScene(t)
	mobs.GetInstance(502).PackAlphaId = 501
	k, ok := listedKind(t, FollowersOf(Who{MobInstanceId: 501}, square), Who{MobInstanceId: 502})
	require.True(t, ok)
	require.Equal(t, KindPack, k)
}

func TestFollowLeader_DropsALinkToAVanishedMob(t *testing.T) {
	kindsScene(t)
	startFollow(Who{MobInstanceId: 999}, Who{UserId: 2}, 0)
	_, ok := followLeader(Who{UserId: 2})
	require.False(t, ok)
	require.False(t, isFollowing(Who{UserId: 2}), "the stale link is dropped on read")
}

func TestLeaderOf_PartyThenFollow(t *testing.T) {
	kindsScene(t)
	p := parties.New(1)
	require.True(t, p.InvitePlayer(2))
	require.True(t, p.AcceptInvite(2))
	startFollow(Who{UserId: 3}, Who{UserId: 2}, 0)
	l, k, ok := LeaderOf(Who{UserId: 2})
	require.True(t, ok)
	require.Equal(t, Who{UserId: 1}, l)
	require.Equal(t, KindParty, k)
	l, k, ok = LeaderOf(Who{UserId: 3})
	require.False(t, ok, "Cadwyn follows no one: %v %v", l, k)
}
