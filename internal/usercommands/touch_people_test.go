package usercommands

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/follow"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/combatphase"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// peopleScene is the fixture room (the player, Bobrick, the Skeleton) with
// no party, no follow and the switches as a new character has them.
func peopleScene(t *testing.T) (*users.UserRecord, *rooms.Room) {
	t.Helper()
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	clean := func() {
		for _, id := range []int{1, 2, 3} {
			if p := parties.Get(id); p != nil {
				p.Disband()
			}
		}
		user.Character.SetSetting("autoattack", "")
		user.Character.FollowersOff = false
	}
	clean()
	t.Cleanup(clean)
	t.Cleanup(follow.ResetForTest())
	return user, room
}

// partyOf seats member in a party leader leads.
func partyOf(t *testing.T, leader, member int) *parties.Party {
	t.Helper()
	p := parties.New(leader)
	require.NotNil(t, p)
	require.True(t, p.InvitePlayer(member))
	require.True(t, p.AcceptInvite(member))
	return p
}

// peopleItem is the Party or People button keyed key, zero when neither
// offers it.
func peopleItem(t *testing.T, ctx *buttons.Context, key string) buttons.Item {
	t.Helper()
	for _, group := range []string{buttons.GroupParty, buttons.GroupPeople} {
		for _, it := range moreLevel(t, ctx, group) {
			if it.Key == key {
				return it
			}
		}
	}
	return buttons.Item{}
}

// peopleLines is the lines of the list path opens in group.
func peopleLines(t *testing.T, ctx *buttons.Context, group, path string) []string {
	t.Helper()
	out := []string{}
	for _, it := range moreLevel(t, ctx, group, path) {
		out = append(out, it.Line)
	}
	return out
}

func TestPeople_AloneInvitedMemberLeader(t *testing.T) {
	user, room := peopleScene(t)
	keys := func() []string { return moreKeys(t, user, room, buttons.GroupParty) }
	people := []string{"follow", "online", "followers off"}
	require.Equal(t, people, moreKeys(t, user, room, buttons.GroupPeople))
	require.Equal(t, []string{"invite"}, keys(), "no party")

	addPlayer(t, room) // someone an invited player could wrongly be offered
	p := parties.New(2)
	require.True(t, p.InvitePlayer(user.UserId))
	p.AddGold(7)
	require.Equal(t, []string{"accept:@2", "decline:@2"}, keys(), "invited: not yet a member")

	require.True(t, p.AcceptInvite(user.UserId))
	require.Equal(t, []string{"party", "leave:@2", "auto off", "gold split:@2"}, keys(), "a member may not invite, and may split the gold")

	p.Disband()
	partyOf(t, user.UserId, 2)
	require.Equal(t, []string{"party", "invite", "leave:@1", "auto off", "kick", "promote", "loot", "disband:@1"}, keys(), "the leader invites Cordelia")
	require.Equal(t, people, moreKeys(t, user, room, buttons.GroupPeople), "People never changes with the party")
	for _, it := range moreLevel(t, interactCtx(user, room), buttons.GroupParty) {
		require.NotEmpty(t, it.Aria, it.Key)
	}
}

// Each button sends its own line; a swap of two would pass every other test.
func TestPeople_EachButtonSendsItsLine(t *testing.T) {
	user, room := peopleScene(t)
	line := func(key string) string { return peopleItem(t, interactCtx(user, room), key).Line }
	require.Equal(t, "online", line("online"))
	p := parties.New(2)
	require.True(t, p.InvitePlayer(user.UserId))
	require.Equal(t, "party accept", line("accept:@2"))
	require.Equal(t, "party decline", line("decline:@2"))
	require.True(t, p.AcceptInvite(user.UserId))
	require.Equal(t, "party", line("party"))
	require.Equal(t, "party leave", line("leave:@2"))
}

// An old Accept never answers a newer invitation, in the same state or
// after the state changed.
func TestPeople_AcceptAnswersItsOwnInvitation(t *testing.T) {
	user, room := peopleScene(t)
	p := parties.New(2)
	require.True(t, p.InvitePlayer(user.UserId))
	old := peopleItem(t, interactCtx(user, room), "accept:@2")
	require.True(t, old.Holds(interactCtx(user, room)))
	p.Disband()
	require.True(t, parties.New(3).InvitePlayer(user.UserId))
	require.False(t, old.Holds(interactCtx(user, room)), "Cordelia's invitation is another one")
	require.Empty(t, peopleItem(t, interactCtx(user, room), "accept:@2").Key, "and another button")
}

// An old Leave never leaves a party joined since.
func TestPeople_LeaveLeavesItsOwnParty(t *testing.T) {
	user, room := peopleScene(t)
	addPlayer(t, room)
	p := partyOf(t, 2, user.UserId)
	old := peopleItem(t, interactCtx(user, room), "leave:@2")
	require.True(t, old.Holds(interactCtx(user, room)))
	p.Disband()
	partyOf(t, 3, user.UserId)
	require.False(t, old.Holds(interactCtx(user, room)), "Cordelia's party is another one")
	require.Empty(t, peopleItem(t, interactCtx(user, room), "leave:@2").Key, "and another button")
}

// Party's and People's own spoken words say the shortened switches whole.
func TestPeople_TheGroupSpeaksWholeWords(t *testing.T) {
	user, room := peopleScene(t)
	partyOf(t, user.UserId, 2)
	said := map[string]string{}
	for _, it := range moreLevel(t, interactCtx(user, room)) {
		said[it.Key] = it.Aria
	}
	require.Equal(t, "Party: party list, leave party, auto-assist on, kick, promote, loot: anyone, disband", said[buttons.GroupParty])
	require.Equal(t, "People: follow, who's online, followers on", said[buttons.GroupPeople])
}

// Every label is whole on the narrowest phone, the switch's state included.
func TestPeople_LabelsFitAPhone(t *testing.T) {
	for _, acts := range [][]personAct{partyListAct, autoAssistActs, unfollowAct, onlineAct, followersAct} {
		for _, a := range acts {
			require.NotContains(t, buttons.ShortLabel(a.label, buttons.NarrowestCellChars), buttons.LabelEllipsis, a.label)
		}
	}
}

func TestPeople_InviteListsWhoCanJoin(t *testing.T) {
	user, room := peopleScene(t)
	addPlayer(t, room)
	require.Equal(t, []string{"party invite @2", "party invite @3"}, peopleLines(t, interactCtx(user, room), buttons.GroupParty, "invite"), "players only")
	other := parties.New(3)
	t.Cleanup(func() { other.Disband() })
	require.Equal(t, []string{"party invite @2"}, peopleLines(t, interactCtx(user, room), buttons.GroupParty, "invite"), "Cordelia has a party")

	_, err := Party("invite @2", user, room, 0)
	require.NoError(t, err)
	require.True(t, parties.Get(2).Invited(2), "the button's line invites Bobrick")
	require.Empty(t, peopleItem(t, interactCtx(user, room), "invite").Key, "nobody left to invite")

	setLamp(t, user, room, 30, messaging.SightShapes)
	parties.Get(2).Disband()
	require.Empty(t, peopleItem(t, interactCtx(user, room), "invite").Key, "a shape does not say who is a player")
}

func TestPeople_FollowListsEveryoneSeen(t *testing.T) {
	user, room := peopleScene(t)
	require.Equal(t, []string{"follow #100", "follow @2"}, peopleLines(t, interactCtx(user, room), buttons.GroupPeople, "follow"))
	require.Empty(t, peopleItem(t, interactCtx(user, room), "unfollow").Key)

	_, err := Follow("@2", user, room, 0)
	require.NoError(t, err)
	un := peopleItem(t, interactCtx(user, room), "unfollow")
	require.Equal(t, "follow stop", un.Line)
	_, err = Follow("stop", user, room, 0)
	require.NoError(t, err)
	require.False(t, un.Holds(interactCtx(user, room)), "nobody followed now: the old press is refused")

	setLamp(t, user, room, 30, messaging.SightShapes)
	// Consider's order, so a figure has one number on every list.
	var consider []string
	for _, c := range interactScanOf(interactCtx(user, room)).candidatesOf(ruleConsider) {
		consider = append(consider, "follow "+c.ref)
	}
	require.Len(t, consider, 2, "premise: both are figures")
	require.Equal(t, consider, peopleLines(t, interactCtx(user, room), buttons.GroupPeople, "follow"))
	for _, it := range moreLevel(t, interactCtx(user, room), buttons.GroupPeople, "follow") {
		require.True(t, strings.HasPrefix(it.Label, "Figure"), it.Label)
	}

	setLamp(t, user, room, 0, messaging.SightNone)
	require.Empty(t, peopleItem(t, interactCtx(user, room), "follow").Key, "pitch dark: nobody to pick")
}

func TestPeople_SwitchesShowTheirState(t *testing.T) {
	user, room := peopleScene(t)
	partyOf(t, user.UserId, 2)
	for _, sw := range []struct{ on, off, lineOff, lineOn string }{
		{"auto off", "auto on", "party autoattack off", "party autoattack on"},
		{"followers off", "followers on", "set followers off", "set followers on"},
	} {
		run := func(line string) {
			verb, rest, _ := strings.Cut(line, " ")
			_, err := userCommands[verb].Func(rest, user, room, 0)
			require.NoError(t, err)
		}
		was := peopleItem(t, interactCtx(user, room), sw.on)
		require.Equal(t, sw.lineOff, was.Line)
		require.True(t, strings.HasSuffix(was.Label, ": on"))
		run(was.Line)
		require.False(t, was.Holds(interactCtx(user, room)), "a late tap never flips it back")
		now := peopleItem(t, interactCtx(user, room), sw.off)
		require.Equal(t, sw.lineOn, now.Line)
		require.True(t, strings.HasSuffix(now.Label, ": off"))
		run(now.Line)
		require.Equal(t, sw.lineOff, peopleItem(t, interactCtx(user, room), sw.on).Line)
	}
}

// helped is the member Assist would help now, nil when it is not offered.
func helped(user *users.UserRecord, room *rooms.Room) *users.UserRecord {
	m, _ := assistNow(interactCtx(user, room))
	return m
}

func TestPeople_AssistJoinsAFightHere(t *testing.T) {
	user, room := peopleScene(t)
	bob := users.GetByUserId(2)
	p := partyOf(t, 2, user.UserId)
	require.Empty(t, peopleItem(t, interactCtx(user, room), "assist:@2").Key, "Bobrick is not fighting")
	engageMob(t, bob, 100)
	it := peopleItem(t, interactCtx(user, room), "assist:@2")
	require.Equal(t, "assist", it.Line)
	require.Equal(t, "Assist Bobrick", it.Aria)
	require.Same(t, bob, assistDefault(p, user), "what the typed command picks")
	setLamp(t, user, room, 30, messaging.SightShapes)
	require.Equal(t, "Assist your party", peopleItem(t, interactCtx(user, room), "assist:@2").Aria, "a shape is not named")
	p.Disband()
	require.False(t, it.Holds(interactCtx(user, room)), "no party: refused")

	p = parties.New(2)
	require.True(t, p.InvitePlayer(user.UserId))
	require.Nil(t, helped(user, room), "an invitation is not membership")
}

// Assist hides whenever the typed assist would refuse, or would change
// nothing, and an old press never joins another member's fight.
func TestPeople_AssistHidesWhenItWouldNotHelp(t *testing.T) {
	scene := func(t *testing.T) (*users.UserRecord, *rooms.Room, *users.UserRecord) {
		user, room := peopleScene(t)
		bob := users.GetByUserId(2)
		partyOf(t, user.UserId, 2)
		engageMob(t, bob, 100)
		require.Same(t, bob, helped(user, room), "premise: offered")
		return user, room, bob
	}
	t.Run("too dark to aim", func(t *testing.T) {
		user, room, _ := scene(t)
		setLamp(t, user, room, 0, messaging.SightNone)
		require.Nil(t, helped(user, room))
	})
	t.Run("the foe is hidden", func(t *testing.T) {
		user, room, _ := scene(t)
		concealChar(t, &mobOf("#100").Character)
		require.Nil(t, helped(user, room))
	})
	t.Run("the foe has left", func(t *testing.T) {
		user, room, _ := scene(t)
		room.RemoveMob(100)
		t.Cleanup(func() { room.AddMob(100) })
		require.Nil(t, helped(user, room))
	})
	t.Run("the player is on that foe, then on another", func(t *testing.T) {
		user, room, bob := scene(t)
		addSkeleton(t, room, 101)
		fight(t, user)
		require.Nil(t, helped(user, room))
		engageMob(t, bob, 101)
		require.Same(t, bob, helped(user, room))
	})
	t.Run("the member is in another room", func(t *testing.T) {
		user, room, bob := scene(t)
		was := bob.Character.RoomId
		t.Cleanup(func() { bob.Character.RoomId = was })
		bob.Character.RoomId = was + 1
		require.Nil(t, helped(user, room))
	})
	t.Run("another member's fight", func(t *testing.T) {
		user, room, bob := scene(t)
		addPlayer(t, room)
		p := parties.Get(user.UserId)
		require.True(t, p.InvitePlayer(3))
		require.True(t, p.AcceptInvite(3))
		old := peopleItem(t, interactCtx(user, room), "assist:@2")
		engageMob(t, users.GetByUserId(3), 100)
		bob.Character.CombatPhase = combatphase.NewMachine()
		require.Equal(t, 3, helped(user, room).UserId, "premise: Cordelia now")
		require.False(t, old.Holds(interactCtx(user, room)))
	})
	t.Run("the member's next fight", func(t *testing.T) {
		user, room, bob := scene(t)
		addSkeleton(t, room, 101)
		old := peopleItem(t, interactCtx(user, room), "assist:@2")
		engageMob(t, bob, 101)
		require.Same(t, bob, helped(user, room), "premise: still offered")
		require.False(t, old.Holds(interactCtx(user, room)), "the tap was for the first foe")
	})
	t.Run("a creature attack turns down", func(t *testing.T) {
		user, room, bob := scene(t)
		mobOf("#100").PlayerAttackImmune = true
		t.Cleanup(func() { mobOf("#100").PlayerAttackImmune = false })
		require.Nil(t, helped(user, room))
		setLamp(t, user, room, 30, messaging.SightShapes)
		require.Same(t, bob, helped(user, room), "a shape: hiding it would tell what it is")
	})
	t.Run("a player foe", func(t *testing.T) {
		user, room, bob := scene(t)
		addPlayer(t, room)
		m := combatphase.NewMachine()
		require.NoError(t, m.TransitionToEngaging(combatphase.EngagingData{Target: state.ActorRef{UserId: 3}}, state.TransitionReason{}))
		m.OnRoundTick()
		bob.Character.CombatPhase = m
		pvpSetTo(t, configs.PVPEnabled)
		require.Same(t, bob, helped(user, room), "allowed")
		pvpSetTo(t, configs.PVPDisabled)
		require.Nil(t, helped(user, room), "PvP off")
		pvpSetTo(t, configs.PVPEnabled)
		p := parties.Get(user.UserId)
		require.True(t, p.InvitePlayer(3))
		require.True(t, p.AcceptInvite(3))
		require.Nil(t, helped(user, room), "in the party")
	})
}

// Follow lists everyone who can be seen, also someone who takes no followers.
func TestPeople_FollowListsSomeoneWithFollowersOff(t *testing.T) {
	user, room := peopleScene(t)
	bob := users.GetByUserId(2)
	bob.Character.FollowersOff = true
	t.Cleanup(func() { bob.Character.FollowersOff = false })
	require.Contains(t, peopleLines(t, interactCtx(user, room), buttons.GroupPeople, "follow"), "follow @2")
}

func TestPeople_InAFightFollowIsGone(t *testing.T) {
	user, room := peopleScene(t)
	partyOf(t, user.UserId, 2)
	fight(t, user)
	ctx := &buttons.Context{User: user, Room: room, State: buttons.StateCombat, Deck: uprightDeck}
	keys := func(group string) []string {
		out := []string{}
		for _, it := range moreLevel(t, ctx, group) {
			out = append(out, it.Key)
		}
		return out
	}
	require.Equal(t, []string{"online", "followers off"}, keys(buttons.GroupPeople))
	require.Equal(t, []string{"party", "auto off"}, keys(buttons.GroupParty), "leaving and the leader's tools wait for the fight to end")
}
