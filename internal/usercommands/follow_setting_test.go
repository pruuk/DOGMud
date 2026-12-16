package usercommands

import (
	"fmt"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/follow"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobcommands"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/parties"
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
	require.Equal(t, "Followers are already OFF.", strings.TrimSpace(setScreenEscRE.ReplaceAllString(told[1], ""))) // question 1, answer A

	told = setFollowers(t, 1, "")
	require.False(t, alice.Character.FollowersAreOff(), "bare toggles")
	require.Contains(t, told[1], "ON")

	told = setFollowers(t, 1, "on")
	require.False(t, alice.Character.FollowersAreOff())
	require.Equal(t, "Followers are already ON.", strings.TrimSpace(setScreenEscRE.ReplaceAllString(told[1], "")))

	told = setFollowers(t, 1, "maybe")
	require.False(t, alice.Character.FollowersAreOff(), "an unknown word changes nothing")
	require.Contains(t, told[1], "set followers on")
}

// Setting the state it already has changes nothing and says so to the
// player alone: a party member and a `follow` follower read nothing.
func TestFollowersSetting_ARepeatTellsNoOneElse(t *testing.T) {
	_, _, cad := followEngineScene(t)
	joinParty(t, 1, 2)
	startFollowing(t, cad, "aliceia")
	told := setFollowers(t, 1, "off")
	require.NotEmpty(t, told[2], "fixture: Bob read the off line")
	require.NotEmpty(t, told[3], "fixture: Cadwyn read the off line")
	told = setFollowers(t, 1, "off")
	require.Contains(t, told[1], "Followers are already")
	require.Empty(t, told[2], "the party member reads nothing")
	require.Empty(t, told[3], "the follower reads nothing")
}

// requireRides: uid has queued exactly one line reading want (tags stripped,
// wrapping undone), and it rides cat: the pipeline wraps a line in its
// category's colour tag (messaging.applyCategoryColor). Drains uid's lines.
func requireRides(t *testing.T, uid int, lines map[string]messaging.Category) {
	t.Helper()
	msgs := events.DrainQueuedMessageEventsForTest(uid)
	for want, cat := range lines {
		var hits []string
		for _, m := range msgs {
			if strings.Contains(strings.Join(strings.Fields(setScreenEscRE.ReplaceAllString(m.Text, "")), " "), want) {
				hits = append(hits, m.Text)
			}
		}
		require.Len(t, hits, 1, "player %d reads %q once: %q", uid, want, msgs)
		require.True(t, strings.HasPrefix(hits[0], `<ansi fg="`+cat.String()+`">`), "player %d: %q rides %s: %q", uid, want, cat, hits[0])
	}
}

// Every Followers line rides its category: party lines CategoryGroup, the
// line to a `follow` follower CategoryEmote, the follow refusal
// CategoryRefusal, and the player's own reply CategorySystem (set.go).
func TestFollowersOff_LinesRideTheirCategories(t *testing.T) {
	set := func(t *testing.T, uid int, word string) {
		t.Helper()
		_, err := TryCommand("set", "followers "+word, uid, events.CmdTyped)
		require.NoError(t, err)
	}
	party := func(t *testing.T, uid int, rest string) {
		t.Helper()
		_, err := TryCommand("party", rest, uid, events.CmdTyped)
		require.NoError(t, err)
	}

	// FollowersSet: the party line, the follow line and the player's reply.
	_, _, cad := followEngineScene(t)
	joinParty(t, 1, 2)
	startFollowing(t, cad, "aliceia")
	set(t, 1, "off")
	requireRides(t, 1, map[string]messaging.Category{"Followers toggled OFF.": messaging.CategorySystem})
	requireRides(t, 2, map[string]messaging.Category{follow.FollowersOffPartyLine: messaging.CategoryGroup})
	requireRides(t, 3, map[string]messaging.Category{"has turned followers off. You stay put when they leave.": messaging.CategoryEmote})
	set(t, 1, "off")
	requireRides(t, 1, map[string]messaging.Category{"Followers are already OFF.": messaging.CategorySystem})
	set(t, 1, "on")
	requireRides(t, 2, map[string]messaging.Category{follow.FollowersOnPartyLine: messaging.CategoryGroup})
	requireRides(t, 3, map[string]messaging.Category{"has turned followers on. You walk with them again.": messaging.CategoryEmote})

	// The refusal, PartyJoined and PartyLeaderChanged.
	followEngineScene(t)
	set(t, 1, "off")
	events.DrainAllQueuedEventsForTest()
	_, err := TryCommand("follow", "aliceia", 2, events.CmdTyped)
	require.NoError(t, err)
	requireRides(t, 2, map[string]messaging.Category{"isn't taking followers right now.": messaging.CategoryRefusal})
	party(t, 1, "invite cadwyn")
	events.DrainAllQueuedEventsForTest()
	party(t, 3, "accept")
	requireRides(t, 3, map[string]messaging.Category{follow.FollowersOffPartyLine: messaging.CategoryGroup})
	party(t, 1, "invite bobrick")
	party(t, 2, "accept")
	events.DrainAllQueuedEventsForTest()
	party(t, 1, "promote cadwyn") // Cadwyn is on, Alice off: Bob's walking changes
	require.Equal(t, 3, parties.Get(2).LeaderUserId, "fixture: Cadwyn leads")
	requireRides(t, 2, map[string]messaging.Category{follow.FollowersOnPartyLine: messaging.CategoryGroup})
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
	require.NotContains(t, told[1], "isn't taking followers", "a mob's refusal is silent")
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

// partyCmd has uid type `party <rest>` and runs the world until it settles.
func partyCmd(t *testing.T, uid int, rest string) map[int]string {
	t.Helper()
	_, err := TryCommand("party", rest, uid, events.CmdTyped)
	require.NoError(t, err)
	return pump(t)
}

// noFollowersLine: no player read either party line.
func noFollowersLine(t *testing.T, told map[int]string) {
	t.Helper()
	for id, s := range told {
		require.NotContains(t, s, follow.FollowersOffPartyLine, "player %d", id)
		require.NotContains(t, s, follow.FollowersOnPartyLine, "player %d", id)
	}
}

// Spec section 2, "Joins and new leaders": a joiner under a leader with
// Followers off now stays put, so they read the off line; the members
// already in the party walk as before and read nothing.
func TestFollowersOff_AJoinUnderAnOffLeaderReadsTheOffLine(t *testing.T) {
	followEngineScene(t)
	joinParty(t, 1, 2)
	setFollowers(t, 1, "off")
	partyCmd(t, 1, "invite cadwyn")
	told := partyCmd(t, 3, "accept")
	require.True(t, parties.Get(3).IsMember(3), "fixture: Cadwyn joined")
	require.Equal(t, 1, strings.Count(told[3], follow.FollowersOffPartyLine))
	require.NotContains(t, told[2], follow.FollowersOffPartyLine, "Bob's walking did not change")
	require.NotContains(t, told[1], follow.FollowersOffPartyLine, "the leader reads none")
}

// A joiner who already follows the leader by `follow` was held and told at
// off; joining changes nothing about their walking, so they read no line.
// Owner, 2026-12-16, F3b hands-on test: when a party forms under a leader
// with Followers off, "Ann should get the warning when they do the invite
// command, Bea should get when they accept", even a Bea who already follows.
func TestFollowersOff_BothAreWarnedAtInviteAndAccept(t *testing.T) {
	_, _, cad := followEngineScene(t)
	startFollowing(t, cad, "aliceia")
	told := setFollowers(t, 1, "off")
	require.Contains(t, told[3], "has turned followers off. You stay put when they leave.", "fixture: Cadwyn was told at off")
	told = partyCmd(t, 1, "invite cadwyn")
	require.Equal(t, 1, strings.Count(told[1], follow.FollowersOffNewLeaderLine), "the inviting leader is warned: %q", told[1])
	require.NotContains(t, told[3], follow.FollowersOffNewLeaderLine, "only the leader at the invite")
	require.NotContains(t, told[3], follow.FollowersOffPartyLine, "the invitee is warned at accept, not at the invite")
	told = partyCmd(t, 3, "accept")
	require.True(t, parties.Get(3).IsMember(3), "fixture: Cadwyn joined")
	require.Equal(t, 1, strings.Count(told[3], follow.FollowersOffPartyLine), "the joiner is warned at accept: %q", told[3])
	require.NotContains(t, told[1], follow.FollowersOffNewLeaderLine, "the leader was warned once, at the invite")
}

// An invite by a leader with Followers on warns no one.
func TestFollowersOff_AnInviteUnderAnOnLeaderWarnsNoOne(t *testing.T) {
	followEngineScene(t)
	told := partyCmd(t, 1, "invite cadwyn")
	require.Contains(t, told[3], "invited you to their party", "fixture: the invite went out")
	for id, s := range told {
		require.NotContains(t, s, follow.FollowersOffNewLeaderLine, "player %d", id)
	}
}

func TestFollowersOff_AJoinUnderAnOnLeaderReadsNoLine(t *testing.T) {
	followEngineScene(t)
	joinParty(t, 1, 2)
	partyCmd(t, 1, "invite cadwyn")
	told := partyCmd(t, 3, "accept")
	require.True(t, parties.Get(3).IsMember(3), "fixture: Cadwyn joined")
	noFollowersLine(t, told)
}

// Every leader-change site a command reaches (V67) x the old leader's
// setting x the new leader's setting (spec 4.2 F3: "each with the leader's
// setting on and off and no line when walking does not change"). Alice (1)
// leads Bob (2) and Cadwyn (3); Bob becomes leader at every site. Cadwyn is
// the member who reads the new leader's line; Alice, when she stays in the
// party (promote), is the old leader and is treated as a joiner. The logout
// site is TestFollowersOff_ALeaderLogoutSendsThePartyLine in internal/hooks.
func TestFollowersOff_PartyLinesAtALeaderChange(t *testing.T) {
	sites := []struct {
		name       string
		act        func(t *testing.T) map[int]string
		aliceStays bool
	}{
		{"promote", func(t *testing.T) map[int]string { return partyCmd(t, 1, "promote bobrick") }, true},
		{"leader leave", func(t *testing.T) map[int]string { return partyCmd(t, 1, "leave") }, false},
		{"self kick", func(t *testing.T) map[int]string { return partyCmd(t, 1, "kick aliceia") }, false},
	}
	for _, site := range sites {
		for _, aliceOff := range []bool{false, true} {
			for _, bobOff := range []bool{false, true} {
				name := fmt.Sprintf("%s alice off=%v bob off=%v", site.name, aliceOff, bobOff)
				followEngineScene(t)
				joinParty(t, 1, 2, 3)
				if aliceOff {
					setFollowers(t, 1, "off")
				}
				if bobOff {
					setFollowers(t, 2, "off")
				}
				told := site.act(t)
				require.Equal(t, 2, parties.Get(3).LeaderUserId, "fixture: %s: Bob leads", name)
				require.Equal(t, site.aliceStays, parties.Get(3).IsMember(1), "fixture: %s: Alice's membership", name)
				switch {
				case aliceOff == bobOff:
					require.NotContains(t, told[3], follow.FollowersOffPartyLine, name)
					require.NotContains(t, told[3], follow.FollowersOnPartyLine, name)
				case bobOff:
					require.Equal(t, 1, strings.Count(told[3], follow.FollowersOffPartyLine), name)
					require.NotContains(t, told[3], follow.FollowersOnPartyLine, name)
				default:
					require.Equal(t, 1, strings.Count(told[3], follow.FollowersOnPartyLine), name)
					require.NotContains(t, told[3], follow.FollowersOffPartyLine, name)
				}
				require.NotContains(t, told[2], follow.FollowersOffPartyLine, "%s: the new leader reads no member line", name)
				require.NotContains(t, told[2], follow.FollowersOnPartyLine, "%s: the new leader reads no member line", name)
				// Owner, 2026-12-16 ("B"): a new leader with Followers off is told,
				// whatever the old leader's setting.
				wantNewLeader := 0
				if bobOff {
					wantNewLeader = 1
				}
				require.Equal(t, wantNewLeader, strings.Count(told[2], follow.FollowersOffNewLeaderLine), "%s: the new leader's own line", name)
				for _, uid := range []int{1, 3} {
					require.NotContains(t, told[uid], follow.FollowersOffNewLeaderLine, "%s: only the new leader", name)
				}
				if site.aliceStays && bobOff {
					require.Equal(t, 1, strings.Count(told[1], follow.FollowersOffPartyLine), "%s: the old leader, now a member, stays put: one line", name)
					require.NotContains(t, told[1], follow.FollowersOnPartyLine, name)
				} else {
					require.NotContains(t, told[1], follow.FollowersOffPartyLine, name)
					require.NotContains(t, told[1], follow.FollowersOnPartyLine, name)
				}
			}
		}
	}
}

// Kicking a member changes no leader and no one's walking.
func TestFollowersOff_KickingAMemberReadsNoLine(t *testing.T) {
	followEngineScene(t)
	joinParty(t, 1, 2, 3)
	setFollowers(t, 1, "off")
	told := partyCmd(t, 1, "kick cadwyn")
	require.Nil(t, parties.Get(3), "fixture: Cadwyn was kicked")
	noFollowersLine(t, told)
}
