package usercommands

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/follow"
	"github.com/GoMudEngine/GoMud/internal/mobcommands"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/stretchr/testify/require"
)

func setFollowers(t *testing.T, uid int, word string) map[int]string {
	t.Helper()
	_, err := TryCommand("set", strings.TrimSpace("followers "+word), uid, events.CmdTyped)
	require.NoError(t, err)
	return pump(t)
}

func TestFollowersSetting_OffOnAndBare(t *testing.T) {
	alice, _, _ := followEngineScene(t)
	require.False(t, alice.Character.FollowersAreOff(), "the zero value is on")

	told := setFollowers(t, 1, "off")
	require.True(t, alice.Character.FollowersAreOff())
	require.Contains(t, told[1], "Followers toggled")
	require.Contains(t, told[1], "OFF")

	told = setFollowers(t, 1, "off")
	require.True(t, alice.Character.FollowersAreOff())
	require.Contains(t, told[1], "Followers are already") // question 1, answer A

	told = setFollowers(t, 1, "")
	require.False(t, alice.Character.FollowersAreOff(), "bare toggles")
	require.Contains(t, told[1], "ON")

	told = setFollowers(t, 1, "maybe")
	require.False(t, alice.Character.FollowersAreOff(), "an unknown word changes nothing")
	require.Contains(t, told[1], "set followers on")
}

func TestFollowersSetting_TheSetScreenShowsTheRow(t *testing.T) {
	alice, _, _ := followEngineScene(t)
	_, err := TryCommand("set", "", 1, events.CmdTyped)
	require.NoError(t, err)
	require.Contains(t, setScreenEscRE.ReplaceAllString(pump(t)[1], ""), "followers: ON")
	alice.Character.FollowersOff = true
	_, err = TryCommand("set", "", 1, events.CmdTyped)
	require.NoError(t, err)
	require.Contains(t, setScreenEscRE.ReplaceAllString(pump(t)[1], ""), "followers: OFF")
}

func TestFollowersOff_APartyMemberAndAFollowerStayAndKeepTheLink(t *testing.T) {
	alice, bob, cad := followEngineScene(t)
	joinParty(t, 1, 2)
	startFollowing(t, cad, "aliceia")
	told := setFollowers(t, 1, "off")
	require.Contains(t, told[2], follow.FollowersOffPartyLine)
	require.Contains(t, told[3], "has turned followers off. You stay put when they leave.")

	walk(t, alice, "north")
	require.Equal(t, 2, alice.Character.RoomId)
	require.Equal(t, 1, bob.Character.RoomId, "the party member stays")
	require.Equal(t, 1, cad.Character.RoomId, "the follower stays")
	_, k, ok := follow.LeaderOf(follow.Who{UserId: 2})
	require.True(t, ok)
	require.Equal(t, follow.KindParty, k, "membership never ended")
	_, k, ok = follow.LeaderOf(follow.Who{UserId: 3})
	require.True(t, ok)
	require.Equal(t, follow.KindFollow, k, "the follow never ended")

	walk(t, alice, "south") // back to room 1, where both wait
	told = setFollowers(t, 1, "on")
	require.Contains(t, told[2], follow.FollowersOnPartyLine)
	require.Contains(t, told[3], "has turned followers on. You walk with them again.")
	walk(t, alice, "north")
	require.Equal(t, 2, bob.Character.RoomId)
	require.Equal(t, 2, cad.Character.RoomId)
}

func TestFollowersOff_AFollowerInTheLeadersPartyReadsOneLine(t *testing.T) {
	followEngineScene(t)
	// Follow first, then join: `follow` refuses a party member who already
	// walks with the leader (alreadyFollows), so the follow link must exist
	// before the party does.
	follow.StartFollowForTest(follow.Who{UserId: 1}, follow.Who{UserId: 2})
	joinParty(t, 1, 2)
	_, k, ok := follow.LeaderOf(follow.Who{UserId: 2})
	require.True(t, ok)
	require.NotZero(t, k, "fixture: Bob is linked")
	told := setFollowers(t, 1, "off")
	require.Equal(t, 1, strings.Count(told[2], "You stay put when they leave."), "%q", told[2])
	require.Contains(t, told[2], follow.FollowersOffPartyLine, "the party line is the one he reads")
}

// Section 2 row 1 covers mob `follow` followers too.
func TestFollowersOff_AMobFollowerStaysAndKeepsTheLink(t *testing.T) {
	alice, _, _ := followEngineScene(t)
	m := mobs.GetInstance(100) // placed as TestFollowEngine_ARootedMobFollowerStaysAndKeepsTheLink does
	require.NotNil(t, m)
	m.Character.RoomId = 1
	rooms.LoadRoom(1).AddMob(100)
	mw := follow.Who{MobInstanceId: 100}
	follow.StartFollowForTest(follow.Who{UserId: 1}, mw)
	setFollowers(t, 1, "off")
	walk(t, alice, "north")
	require.Equal(t, 2, alice.Character.RoomId)
	require.Equal(t, 1, m.Character.RoomId, "the mob follower stays")
	leader, k, ok := follow.LeaderOf(mw)
	require.True(t, ok)
	require.Equal(t, follow.Who{UserId: 1}, leader)
	require.Equal(t, follow.KindFollow, k, "the follow never ended")
}

// A step dispatched while on and refused after off keeps no catch-up record
// (keepCatchUp is gated), so the follower does not go after the leader when
// the refusal lifts.
func TestFollowersOff_AStepRefusedAfterOffKeepsNoCatchUp(t *testing.T) {
	for _, viaParty := range []bool{false, true} {
		alice, bob, _ := followEngineScene(t)
		linkBob(t, bob, viaParty)
		fight(t, bob) // refused with "You can't move while fighting."
		_, err := TryCommand("north", "", alice.UserId, events.CmdTyped)
		require.NoError(t, err)
		for _, e := range events.DrainQueuedByTypeForTest(events.RoomChange{}.Type()) {
			events.DoListeners(e)
		}
		require.True(t, follow.HasPendingStepForTest(follow.Who{UserId: 2}), "fixture: party=%v: Bob's step is queued", viaParty)
		_, err = TryCommand("set", "followers off", alice.UserId, events.CmdTyped)
		require.NoError(t, err)
		told := pump(t) // Bob's queued step runs and is refused
		require.Contains(t, told[2], "You can't move while fighting.", "fixture: party=%v: the step was refused", viaParty)
		require.False(t, follow.HasCatchUpForTest(follow.Who{UserId: 2}), "party=%v", viaParty)
		fightOver(t, bob)
		pump(t)
		require.Equal(t, 1, bob.Character.RoomId, "party=%v: he stays", viaParty)
	}
}

func TestFollowersOff_ACharmedHelperStays(t *testing.T) {
	alice, _, _ := followEngineScene(t)
	helper := hireHelper(t, alice)
	setFollowers(t, 1, "off")
	walk(t, alice, "north")
	require.Equal(t, 2, alice.Character.RoomId)
	require.Equal(t, 1, helper.Character.RoomId)
	requireHelperStillFollows(t)
	setFollowers(t, 1, "on")
	walk(t, alice, "south")
	walk(t, alice, "north")
	require.Equal(t, 2, helper.Character.RoomId, "it walks again from the same room")
}

func TestFollowersOff_ANewFollowIsRefused(t *testing.T) {
	_, bob, _ := followEngineScene(t)
	setFollowers(t, 1, "off")
	_, err := TryCommand("follow", "aliceia", bob.UserId, events.CmdTyped)
	require.NoError(t, err)
	told := pump(t)
	require.Contains(t, told[2], "isn't taking followers right now.")
	require.NotContains(t, told[1], "is following you")
	_, _, ok := follow.LeaderOf(follow.Who{UserId: 2})
	require.False(t, ok, "no follow started")
}

func TestFollowersOff_AnExistingFollowerIsToldItIsAlreadyFollowing(t *testing.T) {
	_, bob, _ := followEngineScene(t)
	startFollowing(t, bob, "aliceia")
	setFollowers(t, 1, "off")
	_, err := TryCommand("follow", "aliceia", bob.UserId, events.CmdTyped)
	require.NoError(t, err)
	told := pump(t)
	require.Contains(t, told[2], "You're already following")
	require.NotContains(t, told[2], "isn't taking followers right now.")
}

func TestFollowersOff_AMobFollowIsRefusedSilently(t *testing.T) {
	followEngineScene(t)
	setFollowers(t, 1, "off")
	m := mobs.GetInstance(100) // placed as TestFollowEngine_ARootedMobFollowerStaysAndKeepsTheLink does
	require.NotNil(t, m)
	m.Character.RoomId = 1
	rooms.LoadRoom(1).AddMob(100)
	// A route of its own, which a refused follow must leave as it was.
	m.Path.SetPath([]mobs.PathRoom{offTestStep{exit: "north", room: 2}}, false)
	t.Cleanup(m.Path.Clear)
	_, err := mobcommands.TryCommand("follow", "aliceia", m.InstanceId)
	require.NoError(t, err)
	told := pump(t)
	_, _, ok := follow.LeaderOf(follow.Who{MobInstanceId: m.InstanceId})
	require.False(t, ok)
	require.NotContains(t, told[1], "is following you")
	require.Equal(t, 1, m.Path.Len(), "the refused mob keeps its route")
}

// offTestStep is one step of a mob route (mobs.PathRoom).
type offTestStep struct {
	exit string
	room int
}

func (s offTestStep) ExitName() string { return s.exit }
func (s offTestStep) RoomId() int      { return s.room }
func (s offTestStep) Waypoint() bool   { return false }

// A one-room catch-up record Alice leads (spec 1.5a) is dropped at off. The
// record is built through real play, as TestFollowEngine_CatchUpWhenTheFightEnds
// builds it: a fighting party member is refused and keeps it.
func TestFollowersOff_DropsAOneRoomCatchUpTheLeaderLeads(t *testing.T) {
	alice, bob, _ := followEngineScene(t)
	linkBob(t, bob, true)
	fight(t, bob)
	walk(t, alice, "north")
	require.True(t, follow.HasCatchUpForTest(follow.Who{UserId: 2}), "fixture: Bob keeps a catch-up record")
	setFollowers(t, 1, "off")
	require.False(t, follow.HasCatchUpForTest(follow.Who{UserId: 2}))
	requireBobStillFollows(t, true)
}
