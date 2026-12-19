package usercommands

import (
	"slices"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/combatphase"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/stretchr/testify/require"
)

// Kick and Promote list the other members, also one in another room or too
// dark to see, as party list names them; each line does what it says.
func TestParty_KickAndPromoteListTheOtherMembers(t *testing.T) {
	user, room := peopleScene(t)
	addPlayer(t, room)
	p := partyOf(t, user.UserId, 2)
	require.True(t, p.InvitePlayer(3))
	ctx := interactCtx(user, room)
	require.Equal(t, []string{"party kick Bobrick"}, peopleLines(t, ctx, buttons.GroupParty, "kick"), "Cordelia is only invited")
	require.True(t, p.AcceptInvite(3))
	require.Equal(t, []string{"party kick Bobrick", "party kick Cordelia"}, peopleLines(t, ctx, buttons.GroupParty, "kick"), "never yourself")
	require.Equal(t, []string{"party promote Bobrick", "party promote Cordelia"}, peopleLines(t, ctx, buttons.GroupParty, "promote"))

	room.RemovePlayer(3)
	setLamp(t, user, room, 0, messaging.SightNone)
	require.Len(t, peopleLines(t, interactCtx(user, room), buttons.GroupParty, "kick"), 2, "neither the room nor the dark decides")

	runLine(t, user, "party kick Cordelia")
	require.False(t, p.IsMember(3))
	runLine(t, user, "party promote Bobrick")
	require.True(t, p.IsLeader(2))
	require.Empty(t, peopleLines(t, interactCtx(user, room), buttons.GroupParty, "kick"), "no longer the leader")
}

// A leader alone has nobody to kick or promote.
func TestParty_ALeaderAlone(t *testing.T) {
	user, room := peopleScene(t)
	parties.New(user.UserId)
	require.Equal(t, []string{"party", "invite", "leave:@1", "auto off", "loot", "disband:@1"}, moreKeys(t, user, room, buttons.GroupParty))
}

// Every button of the leader's is refused once the party is another one, the
// player no longer leads it, or the member left.
func TestParty_AnOldPressIsRefused(t *testing.T) {
	first := func(ctx *buttons.Context, path ...string) buttons.Item {
		lv := moreLevel(t, ctx, append([]string{buttons.GroupParty}, path...)...)
		require.NotEmpty(t, lv)
		return lv[0]
	}
	for name, change := range map[string]func(p *parties.Party){
		"another party":  func(p *parties.Party) { p.Disband(); partyOf(t, 1, 2).AddGold(7) },
		"led by another": func(p *parties.Party) { p.LeaderUserId = 2 },
	} {
		t.Run(name, func(t *testing.T) {
			user, room := peopleScene(t)
			p := partyOf(t, user.UserId, 2)
			p.AddGold(7)
			ctx := interactCtx(user, room)
			old := []buttons.Item{first(ctx, "kick"), first(ctx, "promote"), first(ctx, "loot"), peopleItem(t, ctx, "disband:@1")}
			if name == "another party" {
				old = append(old, peopleItem(t, ctx, "gold split:@1"))
			}
			for _, it := range old {
				require.True(t, it.Holds(interactCtx(user, room)), it.Line)
			}
			change(p)
			for _, it := range old {
				require.False(t, it.Holds(interactCtx(user, room)), it.Line)
			}
		})
	}
	t.Run("the member left", func(t *testing.T) {
		user, room := peopleScene(t)
		addPlayer(t, room)
		users.GetByUserId(3).Character.Name = "Bobrickson"
		p := partyOf(t, user.UserId, 2)
		require.True(t, p.InvitePlayer(3))
		require.True(t, p.AcceptInvite(3))
		ctx := interactCtx(user, room)
		kick, promote := first(ctx, "kick"), first(ctx, "promote")
		require.Equal(t, "party kick Bobrick", kick.Line)
		require.True(t, kick.Holds(interactCtx(user, room)))
		p.Leave(2)
		found, _, ok := findPartyMemberByName(p, "Bobrick")
		require.True(t, ok, "premise: the old name now finds Bobrickson")
		require.Equal(t, 3, found)
		require.False(t, kick.Holds(interactCtx(user, room)))
		require.False(t, promote.Holds(interactCtx(user, room)))
	})
	t.Run("the gold was split", func(t *testing.T) {
		user, room := peopleScene(t)
		p := partyOf(t, user.UserId, 2)
		p.AddGold(7)
		split := peopleItem(t, interactCtx(user, room), "gold split:@1")
		require.Equal(t, "party gold split", split.Line)
		runLine(t, user, split.Line)
		require.Zero(t, p.GoldPool)
		require.False(t, split.Holds(interactCtx(user, room)))
	})
}

// Loot's button says the rule now; each choice sets its own.
func TestParty_LootSaysTheRuleAndSetsIt(t *testing.T) {
	user, room := peopleScene(t)
	p := partyOf(t, user.UserId, 2)
	label := func() string { return peopleItem(t, interactCtx(user, room), "loot").Label }
	require.Equal(t, "Loot: anyone", label(), "no rule set is anyone's")
	for i, want := range []struct{ mode, label string }{
		{"ffa", "Loot: anyone"}, {"roundrobin", "Loot: turns"}, {"leaderhold", "Loot: leader"},
	} {
		lines := peopleLines(t, interactCtx(user, room), buttons.GroupParty, "loot")
		require.Len(t, lines, 3)
		runLine(t, user, lines[i])
		require.Equal(t, want.mode, p.LootMode)
		require.Equal(t, want.label, label())
	}
}

// Every Party label is whole on the narrowest button, or broken by a hyphen,
// never cut with an ellipsis.
func TestParty_LabelsFit(t *testing.T) {
	labels := []string{kickVerb.label, promoteVerb.label, "Disband", "Split gold"}
	for _, r := range lootRules {
		labels = append(labels, r.label, "Loot: "+r.short)
	}
	for _, l := range labels {
		require.NotContains(t, buttons.ShortLabel(l, buttons.NarrowestCellChars), "…", l)
	}
}

// Owner 2026-12-18: disband asks first, typed or tapped, and does nothing
// until Yes.
func TestParty_DisbandAsksFirst(t *testing.T) {
	for _, typed := range []string{"party disband", "party stop"} {
		for line, gone := range map[string]bool{"1": true, "y": true, "2": false, "": false} {
			t.Run(typed+" "+line, func(t *testing.T) {
				user, _ := peopleScene(t)
				t.Cleanup(user.ClearPrompt)
				p := partyOf(t, user.UserId, 2)
				out := strings.Join(runLine(t, user, typed), "\n")
				require.Contains(t, out, "Disband the party? Everyone leaves it.")
				require.Same(t, p, parties.Get(user.UserId), "nothing before the answer")
				out = answerPrompt(t, user, line)
				require.Equal(t, gone, parties.Get(user.UserId) == nil)
				if !gone {
					require.Contains(t, out, "You keep the party together.")
				}
				require.Nil(t, user.GetPrompt())
			})
		}
	}
	t.Run("gold is split first, after Yes", func(t *testing.T) {
		user, _ := peopleScene(t)
		t.Cleanup(user.ClearPrompt)
		p := partyOf(t, user.UserId, 2)
		p.AddGold(8)
		was := user.Character.Gold
		t.Cleanup(func() { user.Character.Gold = was })
		runLine(t, user, "party disband")
		require.Equal(t, 8, p.GoldPool)
		answerPrompt(t, user, "1")
		require.Equal(t, was+4, user.Character.Gold)
	})
	t.Run("gold that comes in while it asks never loses the answer", func(t *testing.T) {
		user, _ := peopleScene(t)
		t.Cleanup(user.ClearPrompt)
		p := partyOf(t, user.UserId, 2)
		runLine(t, user, "party disband")
		p.AddGold(8)
		require.Contains(t, answerPrompt(t, user, "2"), "You keep the party together.")
		require.Same(t, p, parties.Get(user.UserId))
		require.Nil(t, user.GetPrompt())
	})
}

// The answer to an old question never disbands another party, and a leader
// who lost the lead is told so; neither leaves a question open.
func TestParty_AStaleDisbandAnswerIsRefused(t *testing.T) {
	user, _ := peopleScene(t)
	t.Cleanup(user.ClearPrompt)
	p := partyOf(t, user.UserId, 2)
	runLine(t, user, "party disband")
	p.Disband()
	next := partyOf(t, user.UserId, 2)
	require.Contains(t, answerPrompt(t, user, "1"), "Your party changed before you answered. Nothing was disbanded.")
	require.Same(t, next, parties.Get(user.UserId))
	require.Nil(t, user.GetPrompt())

	runLine(t, user, "party disband")
	next.LeaderUserId = 2
	require.Contains(t, answerPrompt(t, user, "1"), "leader")
	require.Same(t, next, parties.Get(user.UserId))
	require.Nil(t, user.GetPrompt())
}

// partyFighters are who may be fighting in a party led by the player, and
// what a refused leader's command then says.
var partyFighters = []struct {
	who, says string
	start     func(t *testing.T, user *users.UserRecord)
}{
	{"the leader", "while fighting", fight},
	{"the leader's creature", "while fighting", creatureFights},
	{"a member in another room", "while someone in the party is fighting", func(t *testing.T, _ *users.UserRecord) {
		bob := users.GetByUserId(2)
		was := bob.Character.RoomId
		bob.Character.RoomId = was + 1
		t.Cleanup(func() { bob.Character.RoomId = was })
		fight(t, bob)
	}},
	{"a member's creature", "while someone in the party is fighting", func(t *testing.T, _ *users.UserRecord) {
		creatureFights(t, users.GetByUserId(2))
	}},
}

// creatureFights charms the Skeleton to u and puts it in a fight.
func creatureFights(t *testing.T, u *users.UserRecord) {
	t.Helper()
	m := mobs.GetInstance(100)
	require.NotNil(t, m)
	was, machine := u.Character.CharmedMobs, m.Character.CombatPhase
	u.Character.CharmedMobs = []int{100}
	m.Character.CombatPhase = combatphase.NewMachine()
	require.NoError(t, m.Character.CombatPhase.TransitionToEngaging(
		combatphase.EngagingData{Target: state.ActorRef{MobInstanceId: 101}}, state.TransitionReason{}))
	t.Cleanup(func() { u.Character.CharmedMobs, m.Character.CombatPhase = was, machine })
}

// Owner 2026-12-18 and 2026-12-19: while anyone in the party fights, the
// leader cannot kick, promote, change the loot rule or disband, typed or
// tapped. The kill shares its loot by the party as it stands then.
func TestParty_TheLeaderWaitsForEveryFight(t *testing.T) {
	for _, f := range partyFighters {
		t.Run(f.who, func(t *testing.T) {
			user, room := peopleScene(t)
			p := partyOf(t, user.UserId, 2)
			p.AddGold(7)
			p.LootMode = "roundrobin"
			ctx := interactCtx(user, room)
			old := []buttons.Item{peopleItem(t, ctx, "disband:@1")}
			for _, menu := range []string{"kick", "promote", "loot"} {
				old = append(old, moreLevel(t, ctx, buttons.GroupParty, menu)...)
			}
			require.Len(t, old, 6, "premise: Disband, Kick and Promote for Bobrick, three loot rules")
			f.start(t, user)
			for _, it := range old {
				require.False(t, it.Holds(interactCtx(user, room)), "an old tap: "+it.Line)
				require.Contains(t, strings.Join(runLine(t, user, it.Line), "\n"), f.says, it.Line)
			}
			require.Nil(t, user.GetPrompt(), "nothing is asked")
			require.Same(t, p, parties.Get(user.UserId))
			require.Equal(t, []int{1, 2}, p.GetMembers())
			require.True(t, p.IsLeader(user.UserId))
			require.Equal(t, "roundrobin", p.LootMode)
			require.Equal(t, 7, p.GoldPool, "a refused command splits nothing")
			for _, k := range moreKeys(t, user, room, buttons.GroupParty) {
				require.NotContains(t, []string{"kick", "promote", "loot", "disband:@1"}, k)
			}
			require.Contains(t, strings.Join(runLine(t, user, "party loot"), "\n"), "The current loot mode is", "asking is fine")
		})
	}
}

// A member leaves unless they or their own creature fight; another member's
// fight never holds them in the party.
func TestParty_LeaveWaitsForYourOwnFight(t *testing.T) {
	for who, start := range map[string]func(t *testing.T, user *users.UserRecord){"yours": fight, "your creature's": creatureFights} {
		t.Run(who, func(t *testing.T) {
			user, room := peopleScene(t)
			p := partyOf(t, 2, user.UserId)
			p.AddGold(7)
			leave := peopleItem(t, interactCtx(user, room), "leave:@2")
			require.True(t, leave.Holds(interactCtx(user, room)))
			start(t, user)
			require.False(t, leave.Holds(interactCtx(user, room)))
			require.Empty(t, peopleItem(t, interactCtx(user, room), "leave:@2").Key)
			for _, line := range []string{"party leave", "party quit"} {
				require.Contains(t, strings.Join(runLine(t, user, line), "\n"), "You can't leave the party while fighting.")
				require.True(t, p.IsMember(user.UserId))
				require.Equal(t, 7, p.GoldPool)
			}
		})
	}
	t.Run("another member's", func(t *testing.T) {
		user, room := peopleScene(t)
		p := partyOf(t, 2, user.UserId)
		fight(t, users.GetByUserId(2))
		leave := peopleItem(t, interactCtx(user, room), "leave:@2")
		require.Equal(t, "party leave", leave.Line)
		runLine(t, user, leave.Line)
		require.False(t, p.IsMember(user.UserId))
	})
	// The leader too: the lead then passes on, as it does out of a fight.
	t.Run("another member's, and you lead", func(t *testing.T) {
		user, _ := peopleScene(t)
		p := partyOf(t, user.UserId, 2)
		fight(t, users.GetByUserId(2))
		runLine(t, user, "party leave")
		require.False(t, p.IsMember(user.UserId))
		require.True(t, p.IsLeader(2))
	})
}

// Owner 2026-12-19 ("A"): a shot that hurts a creature in the next room starts
// no fight, yet it earns a share of the kill, so the shooter counts as fighting
// until the creature dies or forgets it.
func TestParty_AShotIntoTheNextRoomIsAFight(t *testing.T) {
	pinContestFloorOff(t)
	// shoots has the player, who leads the party, hurt a creature next door.
	shoots := func(t *testing.T) (*users.UserRecord, *rooms.Room, *mobs.Mob) {
		user, room := peopleScene(t)
		isolateOpinions(t)
		partyOf(t, user.UserId, 2)
		user.Character.DistantFoes = nil
		was := user.Character.Stats.Perception.ValueAdj
		user.Character.Stats.Perception.ValueAdj = 300
		lamp := room.Lamp
		room.Lamp = rooms.LampPtr(90)
		foe := &mobs.Mob{MobId: 1, InstanceId: 400, HomeRoomId: 2, Character: characters.Character{
			Name: "Skeleton", RoomId: 2, Health: 100000, Conditions: conditions.New(), Cooldowns: map[string]int{}}}
		foe.Character.HealthMax.Value = 100000
		foe.Character.Stats.Dexterity.ValueAdj = 80
		mobs.SetInstanceForTest(400, foe)
		next := rooms.LoadRoom(2)
		require.NotNil(t, next)
		nextLamp := next.Lamp
		next.Lamp = rooms.LampPtr(90)
		next.AddMob(400)
		round := util.GetRoundCount()
		util.SetRoundCountForTest(5000)
		t.Cleanup(func() {
			util.SetRoundCountForTest(round)
			next.RemoveMob(400)
			next.Lamp, room.Lamp = nextLamp, lamp
			mobs.SetInstanceForTest(400, nil)
			user.Character.Stats.Perception.ValueAdj = was
			user.Character.DistantFoes = nil
		})
		require.False(t, fightsNow(user), "premise: nobody fights yet")
		shootUntilItLands(t, user, room, "skeleton north", func() int { return foe.Character.Health })
		require.False(t, user.Character.IsInCombat(), "premise: the shot starts no fight")
		return user, room, foe
	}
	waits := func(t *testing.T, user *users.UserRecord, room *rooms.Room, want bool) {
		t.Helper()
		keys := moreKeys(t, user, room, buttons.GroupParty)
		for _, k := range []string{"kick", "promote", "loot", "disband:@1", "leave:@1"} {
			require.Equal(t, !want, slices.Contains(keys, k), k)
		}
		out := strings.Join(runLine(t, user, "party loot leaderhold"), "\n")
		require.Equal(t, want, strings.Contains(out, "while fighting"), out)
		if want {
			require.Contains(t, strings.Join(runLine(t, user, "party leave"), "\n"), "You can't leave the party while fighting.")
		}
	}
	t.Run("until it forgets", func(t *testing.T) {
		user, room, _ := shoots(t)
		waits(t, user, room, true)
		util.SetRoundCountForTest(5030)
		waits(t, user, room, true)
		util.SetRoundCountForTest(5031)
		waits(t, user, room, false)
	})
	t.Run("until it dies", func(t *testing.T) {
		user, room, _ := shoots(t)
		waits(t, user, room, true)
		mobs.SetInstanceForTest(400, nil)
		waits(t, user, room, false)
	})
	t.Run("a shot at another creature keeps the first", func(t *testing.T) {
		user, room, _ := shoots(t)
		noteDistantFoe(user, 401)
		require.Equal(t, []int{400, 401}, user.Character.DistantFoes)
		waits(t, user, room, true)
		noteDistantFoe(user, 400)
		require.Equal(t, []int{400}, user.Character.DistantFoes, "the one that is gone is dropped")
	})
}

// A question opened before a fight does not disband during it, whoever of
// the party fights.
func TestParty_AFightEndsTheDisbandQuestion(t *testing.T) {
	for _, f := range partyFighters {
		t.Run(f.who, func(t *testing.T) {
			user, _ := peopleScene(t)
			t.Cleanup(user.ClearPrompt)
			p := partyOf(t, user.UserId, 2)
			runLine(t, user, "party disband")
			require.NotNil(t, user.GetPrompt(), "premise: it asks")
			f.start(t, user)
			require.Contains(t, answerPrompt(t, user, "1"), f.says)
			require.Same(t, p, parties.Get(user.UserId))
			require.Nil(t, user.GetPrompt())
		})
	}
}
