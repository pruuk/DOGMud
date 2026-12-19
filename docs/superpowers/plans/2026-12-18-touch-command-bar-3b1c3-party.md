# Touch 3b-1c-3: More > Party, the leader's tools and Split gold (implementation plan)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** The party gets its own menu, More > Party. It holds the party buttons that are in People today, and adds Kick, Promote, Loot and Disband for the leader and Split gold for any member. `party disband` asks Yes or No first. While anyone in the party fights, Kick, Promote, Loot and Disband are refused, typed or tapped; you can't leave during your own fight.

**Architecture:** Party is one more group in `moreTop` (`touch_more.go`), built in a new file `touch_party.go`. The party code in `touch_people.go` moves there unchanged. Each button sends a typed command that exists today. Two things change in the commands: `party disband` (and its alias `party stop`) asks through the same prompt `dismiss` uses, and five party commands wait for a fight to end (`partyFights`, `fightsNow` in `party.go`). The buttons read the same two functions.

**Tech Stack:** Go, testify. No client change.

Issue: #779 (touch arc). Spec: `docs/superpowers/specs/2026-12-09-touch-3b-more-items-design.md` section 2, with its 2026-12-12 amendment. Before it: plan 3b-1c-2 (PR #1077). Drawing: `docs/roadmaps/touch-arc-mocks/s21-party.html`. Status: approved by the owner 2026-12-18; the wider fight rule approved 2026-12-19. Built on `feature/touch-party-leader`.

## Owner rulings behind this plan

| Date | Ruling |
|---|---|
| 2026-12-12 | The party commands: "All of them": Split gold when the pool holds gold; for the leader Kick and Promote (each lists the members), Loot rule (its three choices) and Disband |
| 2026-12-18 | Where they go: "B sounds good". Party gets its own button in More, beside People. This replaces the 2026-12-12 row that put the party in People |
| 2026-12-18 | Should Disband ask first, typed too: "yes, it should" |
| 2026-12-18 | Disband in a fight: "We should not allow it midfight, it could lead to abuse of the loot system. As usual, create parity for touchscreen and typed commands" |
| 2026-12-19 | Kick, Promote, Loot and Leave in a fight: "Can we close off this hole as well?" |
| 2026-12-19 | Asked whether Kick, Promote, Loot and Disband wait for anyone's fight or only the leader's: "while anyone is fighting" |
| 2026-12-19 | Asked whether the updated plan is approved, with Leave refused only in your own fight and a companion's fight counting as its owner's: "approved" |
| 2026-12-18 | The button that shows the loot rule now ("Loot: anyone / turns / leader"): "yes this is good" |
| 2026-12-18 (#1044) | A menu that asks who or what never rolls up; a group holding one action does |

## Facts verified against source (master `0a1f10e1e`, 2026-12-18)

| # | Fact | Where |
|---|---|---|
| F1 | `party kick`, `promote`, `loot` and `disband` refuse anyone but the leader. `party gold split` has no leader check | `internal/usercommands/party.go` `cmdPartyKick`, `cmdPartyPromote`, `cmdPartyLoot`, `cmdPartyDisband`, `cmdPartyGold` |
| F2 | Kick and Promote find a member by name among the members who are logged in (`findPartyMemberByName`). They read neither the room nor the light, and take no `@id` | `party.go` |
| F3 | `party list` already names every member to every member, wherever they are | `party.go` `cmdPartyList` |
| F4 | An empty `LootMode` means free for all; the command's own reader says so inline | `party.go` `cmdPartyLoot`, `parties.go` `LootMode` |
| F5 | `StartPrompt` opens nothing in a fight, says why and returns nil | `internal/users/userrecord.go` `StartPrompt` |
| F6 | `dismiss` asks with `AskConfirm(question, "Yes", "No")`, holds what it asked about with `Store` and `Recall`, and clears a finished prompt with a deferred `ClearFinishedPrompt` | `internal/usercommands/dismiss.go` |
| F7 | `party disband` acts at once today. Nothing in the game's content or code sends it; only players do | grep of `_datafiles`, `internal`, `modules` |
| F8 | A phone menu holds 11 buttons upright and 13 sideways. A leader's People would need 14 | `touchdeck.js` `levelFrame`, `pageSplit` |
| F9 | `MaxDepth` is 3: More, Party, Kick's list. A leader's menu inside People would put that list at 4 | `internal/buttons/provider.go` |
| F10 | Asleep, the layout hides every group it does not name, so Party is hidden with no change | `internal/buttons/layout.go` `moreGroupShown` |
| F11 | In a fight the registry allows `party` | `usercommands.go` |
| F12 | At six characters a line, "Yes, disband it" is cut to `Yes, / disba…`, and "Free-for-all" to `Free- / for-a…`. Measured with `buttons.ShortLabel` | `internal/buttons/label.go` |
| F13 | The prompt knows a question by its text, so a question whose words change between the asking and the answer loses the answer | `internal/prompt/prompt.go` `AskMenu`, `GetNextQuestion` |
| F14 | Logging out takes the player out of the party, so a member who is gone for good never holds back a share | `internal/hooks/PlayerDespawn_HandleLeave.go` |
| F15 | `lootItem` and `lootLevel` are already Interact's corpse loot | `touch_interact_floor.go` |
| F16 | The kill decides the loot from the party as it stands then: the rule and who each item is for (`corpseLootMode`, `assignCorpseLoot`), who may loot (`computeCorpseOwners`), and whether the gold goes to the party or to the player who did the most damage (`planAutoLootGold`) | `internal/hooks/corpse_ownership.go`, `Death_MobLoot.go` |
| F17 | A charmed creature's damage is recorded as its owner's | `internal/combat/combat.go` (`GetCharmedUserId`), `internal/hooks/spell_effects.go` |
| F18 | `quit` is refused in your own fight. It does not check your creature's, but you and the creature leave together, so it is no way round Leave | `internal/usercommands/quit.go` |
| F19 | The buttons are built again every round, so a fight that starts in another room changes the leader's buttons within a round; a tap before that is refused by its press check | `modules/gmcp/gmcp.Buttons.go` `buttonsWatchHandler` |

**Dry run.** Every code block below was applied to a worktree at `6fa92f404` on 2026-12-19. `go test` passed for `internal/usercommands`, `internal/buttons`, `internal/guards`, `internal/users`, `internal/refusal`, `modules/gmcp` and `modules/aicompanion`. Twenty-four deliberate breaks (Task 1 Step 8) each failed a test. The recorded buttons changed only in More's menus. Not yet run: the whole test suite, lint, the boot check, the real page.

## What the player sees

**More** is Character (later), Companions, Recover, **Party**, People, Stealth, Hint, Help. With no party and someone here to invite, Party holds Invite alone, so More shows Invite in its place. With nobody to invite, Party is not there.

| Party button | Shown | Sends |
|---|---|---|
| Party list, Invite, Accept, Decline, Auto: on / off | as today in People | as today |
| Leave party | you are a member, and neither you nor your companion is fighting | `party leave` |
| Kick (list) | you lead, with another member logged in, and nobody in the party is fighting | `party kick <name>` |
| Promote (list) | the same | `party promote <name>` |
| Loot: anyone / turns / leader (list) | you lead, and nobody in the party is fighting; the word is the rule now | `party loot ffa`, `roundrobin` or `leaderhold` |
| Disband | you lead, and nobody in the party is fighting | `party disband`, which asks Yes or No |
| Split gold | you are a member and the pool holds gold | `party gold split` |

A leader with everything has nine buttons: one page either way up. **People** keeps Follow, Unfollow, Assist, Who's online and Fol: on / off.

**The question**, typed or tapped: "Disband the party? Everyone leaves it. Any shared gold is split first." No, or Enter, answers "You keep the party together."

**In a fight** the typed commands say why: "You can't kick anyone while fighting." when it is your fight, "You can't kick anyone while someone in the party is fighting." when it is another member's. The same two lines serve promote, the loot rule, disband and leave. `party loot` with no rule still says which rule is set. Party list, Auto, Split gold, Invite and answering an invitation work as before.

## Decisions taken without asking

| Decision | Why | If it is wrong |
|---|---|---|
| The choices read Anyone, Take turns, Leader only | the command's own words do not fit (F12) | change `lootRules` |
| All three choices are listed, the one in force too | the owner's ruling says its three choices | leave the current one out |
| Kick and Promote act when the name is tapped | the list is already a second tap, and typing acts at once; told to the owner with the question | a Yes or No, as Disband has |
| Kick and Promote list members in other rooms and in the dark | F2 and F3 | list only who is seen |
| You are not in your own Kick and Promote lists | Leave party does it | drop the test |
| The question always mentions the gold | F13: gold can come in while it waits for an answer | fix the words at the first ask |
| A fight in any room counts | the owner said "anyone"; a kill in another room uses the same party (F16) | check the leader's room in `partyFights` |
| Joining in a fight stays allowed | not part of the ruling; told to the owner 2026-12-19 | the same check in `cmdPartyAccept` |
| `party stop` asks too | it is the same command | ask for `disband` only |
| Leave party does not ask, also when a leader alone disbands by leaving | not part of the ruling, and nobody else is affected | ask there as well |
| The answers are Yes and No | F12, and `dismiss` uses them | longer words |

## Files

- Create: `internal/usercommands/touch_party.go`, `internal/usercommands/touch_party_test.go`
- Modify: `internal/usercommands/{party,touch_more,touch_people}.go`, `internal/refusal/membership.go`, `internal/buttons/{coverage.yaml,layout.go}`
- Tests and guards: `internal/usercommands/{touch_people,touch_more,touch_rollup,touch_targets_guard,touch_interact_guard}_test.go`, `testdata/touch_deck_golden.txt`, `internal/buttons/more_test.go`, `internal/refusal/refusal_test.go`
- Docs: `internal/usercommands/context.md`, `internal/refusal/context.md`, `internal/buttons/context.md`, `docs/PATCH_NOTES.md`, `docs/README.md`, the 3b spec, `_datafiles/world/dogmud/templates/help/party.template`

Blocks marked `diff` are applied as they stand. Edit files with the Edit and Write tools.

---

### Task 1: The Party menu and Disband's question

- [ ] **Step 1: Write the new tests**, `internal/usercommands/touch_party_test.go`:

```go
package usercommands

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/combatphase"
	"github.com/GoMudEngine/GoMud/internal/users"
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
				require.Contains(t, strings.Join(runLine(t, user, line), "\n"), "You can't leave the party while")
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
```

- [ ] **Step 2: Run** `go test ./internal/usercommands -run TestParty_`. Expected: the build fails, `buttons.GroupParty` undefined.

- [ ] **Step 3: Disband asks, five commands wait for a fight to end, and one reader for the loot rule**, in `party.go`, with the new line in `internal/refusal`:

```diff
diff --git a/internal/refusal/membership.go b/internal/refusal/membership.go
index 9ddb70936..120441087 100644
--- a/internal/refusal/membership.go
+++ b/internal/refusal/membership.go
@@ -13,6 +13,14 @@ func NotPartyLeaderText(action string) string {
 	return `Only the party leader can ` + orDoThat(action) + `.`
 }
 
+// PartyFightingText answers a party command refused while anyone in the
+// party fights; doing names what the player tried ("kick anyone").
+func PartyFightingText(doing string) string {
+	return `You can't ` + doing + ` while someone in the party is fighting.`
+}
+
+func PartyFighting(to Recipient, doing string) { send(to, PartyFightingText(doing)) }
+
 func NotInGuild(to Recipient)                    { send(to, NotInGuildText()) }
 func NoCompanion(to Recipient)                   { send(to, NoCompanionLine) }
 func NotPartyLeader(to Recipient, action string) { send(to, NotPartyLeaderText(action)) }
diff --git a/internal/refusal/refusal_test.go b/internal/refusal/refusal_test.go
index 38ea39d22..53d3c0de2 100644
--- a/internal/refusal/refusal_test.go
+++ b/internal/refusal/refusal_test.go
@@ -123,6 +123,12 @@ func TestMembershipFamily(t *testing.T) {
 	NotPartyLeader(f, "set the loot mode")
 	assert.Equal(t, "Only the party leader can set the loot mode.", one(t, f, messaging.CategoryRefusal))
 	assert.Equal(t, "Only the party leader can do that.", NotPartyLeaderText(""))
+
+	f = &fakeRecipient{}
+	PartyFighting(f, "change the loot rule")
+	line = one(t, f, messaging.CategoryRefusal)
+	assert.Equal(t, "You can't change the loot rule while someone in the party is fighting.", line)
+	fits80(t, line)
 }
 
 func TestFailedTellsPlainlyOnError(t *testing.T) {
diff --git a/internal/usercommands/party.go b/internal/usercommands/party.go
index 414143784..a8999b134 100644
--- a/internal/usercommands/party.go
+++ b/internal/usercommands/party.go
@@ -10,6 +10,7 @@ import (
 	"github.com/GoMudEngine/GoMud/internal/actions"
 	"github.com/GoMudEngine/GoMud/internal/events"
 	"github.com/GoMudEngine/GoMud/internal/follow"
+	"github.com/GoMudEngine/GoMud/internal/menu"
 	"github.com/GoMudEngine/GoMud/internal/messaging"
 	"github.com/GoMudEngine/GoMud/internal/mobs"
 	"github.com/GoMudEngine/GoMud/internal/parties"
@@ -21,6 +22,8 @@ import (
 )
 
 func Party(rest string, user *users.UserRecord, room *rooms.Room, flags events.EventFlag) (bool, error) {
+	// A refusal on the run that answers disband's question leaves no prompt open.
+	defer user.ClearFinishedPrompt()
 
 	args := util.SplitButRespectQuotes(rest)
 
@@ -125,6 +128,48 @@ func dispatchPartyEvent(party *parties.Party, action string) {
 	})
 }
 
+// fightsNow reports whether u or a creature with u is in a fight. A charmed
+// creature's damage counts as its owner's when a kill's loot is shared out.
+func fightsNow(u *users.UserRecord) bool {
+	if u.Character.IsInCombat() {
+		return true
+	}
+	for _, id := range u.Character.GetCharmIds() {
+		if m := mobs.GetInstance(id); m != nil && m.Character.IsInCombat() {
+			return true
+		}
+	}
+	return false
+}
+
+// partyFights reports whether any member of p is fighting, in any room. The
+// kill decides who gets the loot and the gold from the party as it stands
+// then, so kick, promote, loot and disband wait until nobody is (owner
+// 2026-12-19). A member may not leave during their own fight alone: another
+// member's fight elsewhere never holds them in the party.
+func partyFights(p *parties.Party) bool {
+	for _, id := range p.UserIds {
+		if u := users.GetByUserId(id); u != nil && fightsNow(u) {
+			return true
+		}
+	}
+	return false
+}
+
+// refuseInFight says why doing must wait when fights is true, and reports
+// whether it did.
+func refuseInFight(user *users.UserRecord, fights bool, doing string) bool {
+	if !fights {
+		return false
+	}
+	if user.Character.IsInCombat() {
+		refusal.WhileFighting(user, doing)
+	} else {
+		refusal.PartyFighting(user, doing)
+	}
+	return true
+}
+
 func findPartyMemberByName(party *parties.Party, name string) (int, string, bool) {
 	allMembers := []string{}
 	memberIds := map[string]int{}
@@ -496,6 +541,10 @@ func cmdPartyAutoattack(user *users.UserRecord, currentParty *parties.Party, res
 }
 
 func cmdPartyLeave(user *users.UserRecord, currentParty *parties.Party) (bool, error) {
+	if refuseInFight(user, fightsNow(user), "leave the party") {
+		return true, nil
+	}
+
 	// Settle the shared gold pool BEFORE the departing member is removed, so
 	// they still receive their share.
 	settlePartyGold(currentParty)
@@ -574,11 +623,50 @@ func cmdPartyLeave(user *users.UserRecord, currentParty *parties.Party) (bool, e
 	return true, nil
 }
 
+// confirmPartyDisband asks before disband acts (owner 2026-12-18), for typing
+// and the deck alike, as dismiss does. It is true once the player
+// answered Yes about this same party; a party changed since the question
+// (the player disbanded by leaving and leads another) is not disbanded.
+func confirmPartyDisband(user *users.UserRecord, currentParty *parties.Party) bool {
+	p, _ := user.StartPrompt(`party`, `disband`)
+	if p == nil {
+		return false // refused (the player is dead or busy); StartPrompt said why
+	}
+	p.NonModal = true
+	id := strconv.Itoa(currentParty.PartyIdInternal())
+	if asked, ok := p.Recall(`party`); !ok {
+		p.Store(`party`, id)
+	} else if asked != id {
+		user.ClearPrompt()
+		user.SendText(messaging.CategoryRefusal, `Your party changed before you answered. Nothing was disbanded.`)
+		return false
+	}
+	// One wording, whatever the pool holds: the prompt knows a question by its
+	// text, so words that followed the gold could lose the answer.
+	q := p.AskConfirm(`Disband the party? Everyone leaves it. Any shared gold is split first.`, `Yes`, `No`)
+	if !q.Done {
+		user.SendText(messaging.CategoryScreen, menu.Render(*q.Menu, user.WrapWidth()))
+		return false
+	}
+	user.ClearPrompt()
+	if q.Response != `yes` {
+		user.SendText(messaging.CategorySystem, `You keep the party together.`)
+		return false
+	}
+	return true
+}
+
 func cmdPartyDisband(user *users.UserRecord, currentParty *parties.Party) (bool, error) {
 	if !currentParty.IsLeader(user.UserId) {
 		refusal.NotPartyLeader(user, "disband the party")
 		return true, nil
 	}
+	if refuseInFight(user, partyFights(currentParty), "disband the party") {
+		return true, nil
+	}
+	if !confirmPartyDisband(user, currentParty) {
+		return true, nil
+	}
 
 	// Settle the shared gold pool BEFORE disbanding, so every member gets
 	// their share.
@@ -612,6 +700,9 @@ func cmdPartyKick(user *users.UserRecord, currentParty *parties.Party, rest stri
 		refusal.NotPartyLeader(user, "remove members")
 		return
 	}
+	if refuseInFight(user, partyFights(currentParty), "kick anyone") {
+		return
+	}
 
 	if rest == `` {
 		refusal.Prompt(user, "kick", refusal.Whom, "party kick <name>")
@@ -653,6 +744,9 @@ func cmdPartyPromote(user *users.UserRecord, currentParty *parties.Party, rest s
 		refusal.NotPartyLeader(user, "promote a member")
 		return
 	}
+	if refuseInFight(user, partyFights(currentParty), "promote anyone") {
+		return
+	}
 
 	if rest == `` {
 		refusal.Prompt(user, "promote", refusal.Whom, "party promote <name>")
@@ -685,6 +779,14 @@ func cmdPartyPromote(user *users.UserRecord, currentParty *parties.Party, rest s
 	follow.PartyLeaderChanged(currentParty, user.UserId)
 }
 
+// lootModeOf is p's loot mode, ffa until one is set.
+func lootModeOf(p *parties.Party) string {
+	if p.LootMode == `` {
+		return `ffa`
+	}
+	return p.LootMode
+}
+
 // cmdPartyLoot sets the party's corpse-loot distribution mode. Leader-only.
 // Accepts several aliases for each of the three canonical modes and announces
 // the change to the whole party.
@@ -707,10 +809,7 @@ func cmdPartyLoot(user *users.UserRecord, currentParty *parties.Party, rest stri
 
 	if mode == `` {
 		// Unrecognized or empty: show usage + the current mode without changing.
-		current := currentParty.LootMode
-		if current == `` {
-			current = `ffa`
-		}
+		current := lootModeOf(currentParty)
 		user.SendText(messaging.CategoryUsage, `Usage: <ansi fg="command">party loot [ffa/roundrobin/leaderhold]</ansi>`)
 		user.SendText(messaging.CategoryUsage, `  <ansi fg="command">ffa</ansi>         - Free-for-all: anyone can loot corpses.`)
 		user.SendText(messaging.CategoryUsage, `  <ansi fg="command">roundrobin</ansi>  - Loot rights rotate through party members.`)
@@ -719,6 +818,11 @@ func cmdPartyLoot(user *users.UserRecord, currentParty *parties.Party, rest stri
 		return true, nil
 	}
 
+	// Asking for the rule (above) is fine in a fight; changing it is not.
+	if refuseInFight(user, partyFights(currentParty), "change the loot rule") {
+		return true, nil
+	}
+
 	currentParty.LootMode = mode
 
 	// Friendly label for the announcement.
```

- [ ] **Step 4: Name the group**, and put it in the asleep test's list:

```diff
diff --git a/internal/buttons/layout.go b/internal/buttons/layout.go
index c66362e9c..e8549c126 100644
--- a/internal/buttons/layout.go
+++ b/internal/buttons/layout.go
@@ -88,15 +88,16 @@ var Roles = []string{RoleTarget, RoleInteract, RoleAttack, RoleCast, RoleMore}
 
 // More's top-level items (spec 3 section 7.5, spec 3b section 2, plan 3b-1a
 // amendment M2), each the Key (and for one that opens, the Sub) of its item
-// on More's level, in deck order: Character, Companions, Recover, People,
-// Stealth, Hint, Help. The groups open a level of their items; Hint is one
+// on More's level, in deck order: Character, Companions, Recover, Party,
+// People, Stealth, Hint, Help. The groups open a level of their items; Hint is one
 // button that runs hint; Help opens help's topics by category (M3). Plan
 // 3b-1a builds Stealth, Hint and Help; 3b-1b Companions and Recover;
-// 3b-1c-2 People; 3b-2 Character.
+// 3b-1c-2 and 3b-1c-3 Party and People; 3b-2 Character.
 const (
 	GroupCharacter  = `character`
 	GroupCompanions = `companions`
 	GroupRecover    = `recover`
+	GroupParty      = `party`
 	GroupPeople     = `people`
 	GroupStealth    = `stealth`
 	GroupHint       = `hint`
diff --git a/internal/buttons/more_test.go b/internal/buttons/more_test.go
index 9edade7d4..e337b1c43 100644
--- a/internal/buttons/more_test.go
+++ b/internal/buttons/more_test.go
@@ -7,7 +7,7 @@ import (
 )
 
 // groupKeys are More's top-level items in deck order (plan 3b-1a M2).
-var groupKeys = []string{GroupCharacter, GroupCompanions, GroupRecover, GroupPeople, GroupStealth, GroupHint, GroupHelp}
+var groupKeys = []string{GroupCharacter, GroupCompanions, GroupRecover, GroupParty, GroupPeople, GroupStealth, GroupHint, GroupHelp}
 
 // groupProbe fills slot with one item per group key and, under each, one
 // item, so the asleep rule can be seen at both depths.
```

- [ ] **Step 5: Create `internal/usercommands/touch_party.go`.** `inParty`, `onePartyItem`, `autoAssists`, `canInvite`, `inviteItem`, `inviteLevel` and the two button tables move from `touch_people.go` unchanged; the rest is new.

```go
package usercommands

import (
	"fmt"
	"strconv"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// More > Party (owner 2026-12-18: a menu of its own beside People, plans
// 3b-1c-2 and 3b-1c-3): the player's own side, the shared gold, and the
// leader's tools. Its buttons follow People's rules (touch_people.go), and
// each acts on the one party it was shown for. Asleep the group is hidden
// (moreGroupShown).

// Party's buttons that name nobody.
var (
	partyListAct = []personAct{{`party`, `Party list`, `Who is in your party`, `party`, inParty}}
	// The short words fit a phone's button (guard 7); the aria says it whole.
	autoAssistActs = []personAct{
		{`auto on`, `Auto: off`, `Party auto-assist is off. Turn it on`, `party autoattack on`, func(u *users.UserRecord) bool { return inParty(u) && !autoAssists(u) }},
		{`auto off`, `Auto: on`, `Party auto-assist is on. Turn it off`, `party autoattack off`, func(u *users.UserRecord) bool { return inParty(u) && autoAssists(u) }},
	}
)

// inParty reports whether u belongs to a party. parties.Get also returns a
// party u is only invited to, which is not one.
func inParty(u *users.UserRecord) bool {
	p := parties.Get(u.UserId)
	return p != nil && p.IsMember(u.UserId)
}

// onePartyItem is Accept, Decline or Leave while shows holds for the player.
// It acts on that party only: its key names the party's leader and its press
// check holds the party, so a tap never acts on another one that came since.
func onePartyItem(word, label, aria string, shows func(p *parties.Party, id int) bool) func(*interactScan) (buttons.Item, bool) {
	return func(s *interactScan) (buttons.Item, bool) {
		p := parties.Get(s.user.UserId)
		if p == nil || !shows(p, s.user.UserId) {
			return buttons.Item{}, false
		}
		return buttons.Item{Key: word + `:@` + strconv.Itoa(p.LeaderUserId), Label: label, Aria: aria, Line: `party ` + word,
			Holds: stillOffers(func(ctx *buttons.Context) bool {
				id := ctx.User.UserId
				return parties.Get(id) == p && shows(p, id)
			})}, true
	}
}

// autoAssists reads the setting party autoattack writes: on unless "off".
func autoAssists(u *users.UserRecord) bool { return u.Character.GetSetting(`autoattack`) != `off` }

// canInvite is whom Invite lists: a player in no party and with no
// invitation waiting, as party invite requires.
func canInvite(_ *interactScan, c candidate) bool {
	id, player, ok := actions.FigureRef(c.ref)
	return ok && player && parties.Get(id) == nil
}

// inviteItem opens Invite for a party's leader, or a player in no party,
// while someone here can be invited.
func inviteItem(s *interactScan) (buttons.Item, bool) {
	p := parties.Get(s.user.UserId)
	if (p != nil && !p.IsLeader(s.user.UserId)) || len(s.selectFor(ruleInvite).list) == 0 {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: `Invite`, Aria: `Invite someone to your party`, Opens: true, Sub: `invite`}, true
}

// inviteLevel picks whom to invite.
func inviteLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	return s.selPickLevel(rest, s.selectFor(ruleInvite), ruleInvite.verb)
}

// mayLead reports whether id may kick, promote, set the loot rule or disband
// now: the leader, while nobody in the party fights, as the commands require.
func mayLead(p *parties.Party, id int) bool { return p.IsLeader(id) && !partyFights(p) }

// mayLeave reports whether id may leave p now: a member not in a fight.
func mayLeave(p *parties.Party, id int) bool {
	u := users.GetByUserId(id)
	return p.IsMember(id) && u != nil && !fightsNow(u)
}

// holdsGold reports whether id may split p's gold now: a member, while the
// pool holds some.
func holdsGold(p *parties.Party, id int) bool { return p.IsMember(id) && p.GoldPool > 0 }

// ledParty is the party the player may lead now (mayLead), nil for none.
func ledParty(u *users.UserRecord) *parties.Party {
	if p := parties.Get(u.UserId); p != nil && mayLead(p, u.UserId) {
		return p
	}
	return nil
}

// memberVerb is a leader's command on one member: Kick or Promote.
type memberVerb struct{ word, label, aria, each string }

var (
	kickVerb    = memberVerb{`kick`, `Kick`, `Remove someone from the party`, `Kick %s from the party`}
	promoteVerb = memberVerb{`promote`, `Promote`, `Make someone else the party leader`, `Make %s the party leader`}
)

// buttons is one button per other member of p the command can find, in the
// party's own order, wherever they are: party list names them all. Each is
// refused once the player may not lead p now or the name finds someone else.
func (v memberVerb) buttons(p *parties.Party) []buttons.Item {
	out := []buttons.Item{}
	for _, id := range p.GetMembers() {
		u := users.GetByUserId(id)
		if u == nil || p.IsLeader(id) {
			continue
		}
		name := u.Character.Name
		finds := func() bool {
			found, _, ok := findPartyMemberByName(p, name)
			return ok && found == id
		}
		if !finds() {
			continue
		}
		out = append(out, buttons.Item{Key: v.word + `:@` + strconv.Itoa(id), Label: name, Aria: fmt.Sprintf(v.each, name),
			Line:  `party ` + v.word + ` ` + name,
			Holds: stillOffers(func(ctx *buttons.Context) bool { return ledParty(ctx.User) == p && finds() })})
	}
	return out
}

// item opens the verb's list for a leader with another member to pick.
func (v memberVerb) item(s *interactScan) (buttons.Item, bool) {
	p := ledParty(s.user)
	if p == nil || len(v.buttons(p)) == 0 {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: v.label, Aria: v.aria, Opens: true, Sub: v.word}, true
}

// level is the verb's list.
func (v memberVerb) level(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	p := ledParty(s.user)
	if p == nil || len(rest) > 0 {
		return buttons.LevelFace{}, false
	}
	items := v.buttons(p)
	return buttons.LevelFace{Items: items}, len(items) > 0
}

// lootRules are party loot's three modes, with the words the buttons use.
var lootRules = []struct{ mode, label, short, aria string }{
	{`ffa`, `Anyone`, `anyone`, `Anyone may loot a corpse`},
	{`roundrobin`, `Take turns`, `turns`, `Members take turns to loot`},
	{`leaderhold`, `Leader only`, `leader`, `Only the leader may loot`},
}

// lootRuleItem opens Loot for the party's leader and says the rule now.
func lootRuleItem(s *interactScan) (buttons.Item, bool) {
	p := ledParty(s.user)
	if p == nil {
		return buttons.Item{}, false
	}
	for _, r := range lootRules {
		if r.mode == lootModeOf(p) {
			return buttons.Item{Label: `Loot: ` + r.short, Aria: `Party loot rule. ` + r.aria + `. Change it`, Opens: true, Sub: `loot`}, true
		}
	}
	return buttons.Item{}, false
}

// lootRuleLevel is Loot's three choices.
func lootRuleLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	p := ledParty(s.user)
	if p == nil || len(rest) > 0 {
		return buttons.LevelFace{}, false
	}
	lf := buttons.LevelFace{}
	for _, r := range lootRules {
		lf.Items = append(lf.Items, buttons.Item{Key: r.mode, Label: r.label, Aria: r.aria, Line: `party loot ` + r.mode,
			Holds: stillOffers(func(ctx *buttons.Context) bool { return ledParty(ctx.User) == p })})
	}
	return lf, true
}
```

- [ ] **Step 6: Take them out of `touch_people.go`, and add the group to `moreTop`**:

```diff
diff --git a/internal/usercommands/touch_people.go b/internal/usercommands/touch_people.go
index 5befb3e08..9fa4b9405 100644
--- a/internal/usercommands/touch_people.go
+++ b/internal/usercommands/touch_people.go
@@ -4,7 +4,6 @@ import (
 	"strconv"
 	"strings"
 
-	"github.com/GoMudEngine/GoMud/internal/actions"
 	"github.com/GoMudEngine/GoMud/internal/buttons"
 	"github.com/GoMudEngine/GoMud/internal/follow"
 	"github.com/GoMudEngine/GoMud/internal/messaging"
@@ -15,15 +14,14 @@ import (
 )
 
 // More > People (spec 3b section 2 and its 2026-12-12 amendment, plan
-// 3b-1c-2): the party, following, and who is online. Each button sends the
-// typed command and shows only while that command would do something for the
-// player, which a button that names nobody checks again at the press
-// (stillOffers). The people Invite and Follow list are bound by their ref and
-// sight, as Shadow's are, and the command checks the rest. Split gold and the
-// leader's tools are plan 3b-1c-3. Asleep the group is hidden
-// (moreGroupShown).
-
-// personAct is one People button that names nobody: a switch is two of
+// 3b-1c-2): following, helping in a fight, and who is online. The party has
+// its own menu (touch_party.go). Each button sends the typed command and
+// shows only while that command would do something for the player, which a
+// button that names nobody checks again at the press (stillOffers). The
+// people Follow lists are bound by their ref and sight, as Shadow's are, and
+// the command checks the rest. Asleep the group is hidden (moreGroupShown).
+
+// personAct is one People or Party button that names nobody: a switch is two of
 // them, keyed by what the press does, as Hood and Unhood are.
 type personAct struct {
 	key, label, aria, line string
@@ -32,12 +30,6 @@ type personAct struct {
 
 // People's buttons that name nobody, in deck order within their entry.
 var (
-	partyListAct = []personAct{{`party`, `Party list`, `Who is in your party`, `party`, inParty}}
-	// The short words fit a phone's button (guard 7); the aria says it whole.
-	autoAssistActs = []personAct{
-		{`auto on`, `Auto: off`, `Party auto-assist is off. Turn it on`, `party autoattack on`, func(u *users.UserRecord) bool { return inParty(u) && !autoAssists(u) }},
-		{`auto off`, `Auto: on`, `Party auto-assist is on. Turn it off`, `party autoattack off`, func(u *users.UserRecord) bool { return inParty(u) && autoAssists(u) }},
-	}
 	unfollowAct  = []personAct{{`unfollow`, `Unfollow`, `Stop following`, `follow stop`, followsSomeone}}
 	onlineAct    = []personAct{{`online`, `Who's online`, `Who's online`, `online`, func(*users.UserRecord) bool { return true }}}
 	followersAct = []personAct{
@@ -46,36 +38,9 @@ var (
 	}
 )
 
-// spokenSwitches says a shortened switch whole, for People's own aria.
+// spokenSwitches says a shortened switch whole, for its group's own aria.
 var spokenSwitches = strings.NewReplacer(`fol:`, `followers`, `auto:`, `auto-assist`)
 
-// inParty reports whether u belongs to a party. parties.Get also returns a
-// party u is only invited to, which is not one.
-func inParty(u *users.UserRecord) bool {
-	p := parties.Get(u.UserId)
-	return p != nil && p.IsMember(u.UserId)
-}
-
-// onePartyItem is Accept, Decline or Leave while shows holds for the player.
-// It acts on that party only: its key names the party's leader and its press
-// check holds the party, so a tap never acts on another one that came since.
-func onePartyItem(word, label, aria string, shows func(p *parties.Party, id int) bool) func(*interactScan) (buttons.Item, bool) {
-	return func(s *interactScan) (buttons.Item, bool) {
-		p := parties.Get(s.user.UserId)
-		if p == nil || !shows(p, s.user.UserId) {
-			return buttons.Item{}, false
-		}
-		return buttons.Item{Key: word + `:@` + strconv.Itoa(p.LeaderUserId), Label: label, Aria: aria, Line: `party ` + word,
-			Holds: stillOffers(func(ctx *buttons.Context) bool {
-				id := ctx.User.UserId
-				return parties.Get(id) == p && shows(p, id)
-			})}, true
-	}
-}
-
-// autoAssists reads the setting party autoattack writes: on unless "off".
-func autoAssists(u *users.UserRecord) bool { return u.Character.GetSetting(`autoattack`) != `off` }
-
 // followsSomeone reports whether `follow stop` would end a follow.
 func followsSomeone(u *users.UserRecord) bool {
 	_, ok := follow.Following(follow.Who{UserId: u.UserId})
@@ -95,33 +60,11 @@ func personItem(acts []personAct) func(*interactScan) (buttons.Item, bool) {
 	}
 }
 
-// stillOffers is a People button's press check (B31): what showed it holds.
+// stillOffers is a People or Party button's press check (B31): what showed it holds.
 func stillOffers(when func(*buttons.Context) bool) func(*buttons.Context) bool {
 	return func(ctx *buttons.Context) bool { return when(ctx) }
 }
 
-// canInvite is whom Invite lists: a player in no party and with no
-// invitation waiting, as party invite requires.
-func canInvite(_ *interactScan, c candidate) bool {
-	id, player, ok := actions.FigureRef(c.ref)
-	return ok && player && parties.Get(id) == nil
-}
-
-// inviteItem opens Invite for a party's leader, or a player in no party,
-// while someone here can be invited.
-func inviteItem(s *interactScan) (buttons.Item, bool) {
-	p := parties.Get(s.user.UserId)
-	if (p != nil && !p.IsLeader(s.user.UserId)) || len(s.selectFor(ruleInvite).list) == 0 {
-		return buttons.Item{}, false
-	}
-	return buttons.Item{Label: `Invite`, Aria: `Invite someone to your party`, Opens: true, Sub: `invite`}, true
-}
-
-// inviteLevel picks whom to invite.
-func inviteLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
-	return s.selPickLevel(rest, s.selectFor(ruleInvite), ruleInvite.verb)
-}
-
 // followItem opens Follow while someone here can be made out.
 func followItem(s *interactScan) (buttons.Item, bool) {
 	if s.countOf(ruleFollow.key()) == 0 {
diff --git a/internal/usercommands/touch_more.go b/internal/usercommands/touch_more.go
index 6403acce1..8f011580c 100644
--- a/internal/usercommands/touch_more.go
+++ b/internal/usercommands/touch_more.go
@@ -15,7 +15,7 @@ import (
 // 2, plan 3b-1a amendment M2 and M3): a level of groups and two buttons of
 // its own, Hint and Help. A group shows only when it holds something. Plan
 // 3b-1a builds Stealth, Hint and Help; 3b-1b Recover and Companions;
-// 3b-1c-2 and 3b-1c-3 People; 3b-2 Character. This provider builds every
+// 3b-1c-2 and 3b-1c-3 Party and People; 3b-2 Character. This provider builds every
 // item in every state; asleep, buttons filters the room groups out of the level after the build
 // (moreGroupShown).
 
@@ -66,13 +66,20 @@ var moreTop = []moreEntry{
 		{key: `eat`, verbs: []string{`eat`, `drink`}, item: eatItem, level: eatLevel},
 		{key: `quaff`, verbs: []string{`quaff`}, item: quaffItem, level: quaffLevel},
 	}},
-	{key: buttons.GroupPeople, label: `People`, group: []moreEntry{
+	{key: buttons.GroupParty, label: `Party`, group: []moreEntry{
 		{key: `party`, verbs: []string{`party`}, item: personItem(partyListAct)},
 		{key: `invite`, verbs: []string{`party`}, item: inviteItem, level: inviteLevel},
 		{key: `accept`, verbs: []string{`party`}, item: onePartyItem(`accept`, `Accept`, `Accept the party invitation`, (*parties.Party).Invited)},
 		{key: `decline`, verbs: []string{`party`}, item: onePartyItem(`decline`, `Decline`, `Decline the party invitation`, (*parties.Party).Invited)},
-		{key: `leave`, verbs: []string{`party`}, item: onePartyItem(`leave`, `Leave party`, `Leave your party`, (*parties.Party).IsMember)},
+		{key: `leave`, verbs: []string{`party`}, item: onePartyItem(`leave`, `Leave party`, `Leave your party`, mayLeave)},
 		{key: `auto`, verbs: []string{`party`}, item: personItem(autoAssistActs)},
+		{key: `kick`, verbs: []string{`party`}, item: kickVerb.item, level: kickVerb.level},
+		{key: `promote`, verbs: []string{`party`}, item: promoteVerb.item, level: promoteVerb.level},
+		{key: `loot`, verbs: []string{`party`}, item: lootRuleItem, level: lootRuleLevel},
+		{key: `disband`, verbs: []string{`party`}, item: onePartyItem(`disband`, `Disband`, `Disband the party`, mayLead)},
+		{key: `gold`, verbs: []string{`party`}, item: onePartyItem(`gold split`, `Split gold`, `Split the party's gold between the members`, holdsGold)},
+	}},
+	{key: buttons.GroupPeople, label: `People`, group: []moreEntry{
 		{key: `follow`, verbs: []string{`follow`}, item: followItem, level: followLevel},
 		{key: `unfollow`, verbs: []string{`follow`}, item: personItem(unfollowAct)},
 		{key: `assist`, verbs: []string{`assist`}, item: assistItem},
```

- [ ] **Step 7: Update the tests that name the old menu**:

```diff
diff --git a/internal/usercommands/touch_people_test.go b/internal/usercommands/touch_people_test.go
index a7cf0700e..5a3cc9e7d 100644
--- a/internal/usercommands/touch_people_test.go
+++ b/internal/usercommands/touch_people_test.go
@@ -48,22 +48,25 @@ func partyOf(t *testing.T, leader, member int) *parties.Party {
 	return p
 }
 
-// peopleItem is the People button keyed key, zero when it is not offered.
+// peopleItem is the Party or People button keyed key, zero when neither
+// offers it.
 func peopleItem(t *testing.T, ctx *buttons.Context, key string) buttons.Item {
 	t.Helper()
-	for _, it := range moreLevel(t, ctx, buttons.GroupPeople) {
-		if it.Key == key {
-			return it
+	for _, group := range []string{buttons.GroupParty, buttons.GroupPeople} {
+		for _, it := range moreLevel(t, ctx, group) {
+			if it.Key == key {
+				return it
+			}
 		}
 	}
 	return buttons.Item{}
 }
 
-// peopleLines is the lines of the People list path opens.
-func peopleLines(t *testing.T, ctx *buttons.Context, path string) []string {
+// peopleLines is the lines of the list path opens in group.
+func peopleLines(t *testing.T, ctx *buttons.Context, group, path string) []string {
 	t.Helper()
 	out := []string{}
-	for _, it := range moreLevel(t, ctx, buttons.GroupPeople, path) {
+	for _, it := range moreLevel(t, ctx, group, path) {
 		out = append(out, it.Line)
 	}
 	return out
@@ -71,21 +74,25 @@ func peopleLines(t *testing.T, ctx *buttons.Context, path string) []string {
 
 func TestPeople_AloneInvitedMemberLeader(t *testing.T) {
 	user, room := peopleScene(t)
-	keys := func() []string { return moreKeys(t, user, room, buttons.GroupPeople) }
-	require.Equal(t, []string{"invite", "follow", "online", "followers off"}, keys(), "no party")
+	keys := func() []string { return moreKeys(t, user, room, buttons.GroupParty) }
+	people := []string{"follow", "online", "followers off"}
+	require.Equal(t, people, moreKeys(t, user, room, buttons.GroupPeople))
+	require.Equal(t, []string{"invite"}, keys(), "no party")
 
 	addPlayer(t, room) // someone an invited player could wrongly be offered
 	p := parties.New(2)
 	require.True(t, p.InvitePlayer(user.UserId))
-	require.Equal(t, []string{"accept:@2", "decline:@2", "follow", "online", "followers off"}, keys(), "invited: not yet a member")
+	p.AddGold(7)
+	require.Equal(t, []string{"accept:@2", "decline:@2"}, keys(), "invited: not yet a member")
 
 	require.True(t, p.AcceptInvite(user.UserId))
-	require.Equal(t, []string{"party", "leave:@2", "auto off", "follow", "online", "followers off"}, keys(), "a member may not invite")
+	require.Equal(t, []string{"party", "leave:@2", "auto off", "gold split:@2"}, keys(), "a member may not invite, and may split the gold")
 
 	p.Disband()
 	partyOf(t, user.UserId, 2)
-	require.Equal(t, []string{"party", "invite", "leave:@1", "auto off", "follow", "online", "followers off"}, keys(), "the leader invites Cordelia")
-	for _, it := range moreLevel(t, interactCtx(user, room), buttons.GroupPeople) {
+	require.Equal(t, []string{"party", "invite", "leave:@1", "auto off", "kick", "promote", "loot", "disband:@1"}, keys(), "the leader invites Cordelia")
+	require.Equal(t, people, moreKeys(t, user, room, buttons.GroupPeople), "People never changes with the party")
+	for _, it := range moreLevel(t, interactCtx(user, room), buttons.GroupParty) {
 		require.NotEmpty(t, it.Aria, it.Key)
 	}
 }
@@ -131,17 +138,16 @@ func TestPeople_LeaveLeavesItsOwnParty(t *testing.T) {
 	require.Empty(t, peopleItem(t, interactCtx(user, room), "leave:@2").Key, "and another button")
 }
 
-// People's own spoken words say the shortened switches whole.
+// Party's and People's own spoken words say the shortened switches whole.
 func TestPeople_TheGroupSpeaksWholeWords(t *testing.T) {
 	user, room := peopleScene(t)
 	partyOf(t, user.UserId, 2)
+	said := map[string]string{}
 	for _, it := range moreLevel(t, interactCtx(user, room)) {
-		if it.Key == buttons.GroupPeople {
-			require.Equal(t, "People: party list, leave party, auto-assist on, follow, who's online, followers on", it.Aria)
-			return
-		}
+		said[it.Key] = it.Aria
 	}
-	t.Fatal("no People")
+	require.Equal(t, "Party: party list, leave party, auto-assist on, kick, promote, loot: anyone, disband", said[buttons.GroupParty])
+	require.Equal(t, "People: follow, who's online, followers on", said[buttons.GroupPeople])
 }
 
 // Every label is whole on the narrowest phone, the switch's state included.
@@ -156,10 +162,10 @@ func TestPeople_LabelsFitAPhone(t *testing.T) {
 func TestPeople_InviteListsWhoCanJoin(t *testing.T) {
 	user, room := peopleScene(t)
 	addPlayer(t, room)
-	require.Equal(t, []string{"party invite @2", "party invite @3"}, peopleLines(t, interactCtx(user, room), "invite"), "players only")
+	require.Equal(t, []string{"party invite @2", "party invite @3"}, peopleLines(t, interactCtx(user, room), buttons.GroupParty, "invite"), "players only")
 	other := parties.New(3)
 	t.Cleanup(func() { other.Disband() })
-	require.Equal(t, []string{"party invite @2"}, peopleLines(t, interactCtx(user, room), "invite"), "Cordelia has a party")
+	require.Equal(t, []string{"party invite @2"}, peopleLines(t, interactCtx(user, room), buttons.GroupParty, "invite"), "Cordelia has a party")
 
 	_, err := Party("invite @2", user, room, 0)
 	require.NoError(t, err)
@@ -173,7 +179,7 @@ func TestPeople_InviteListsWhoCanJoin(t *testing.T) {
 
 func TestPeople_FollowListsEveryoneSeen(t *testing.T) {
 	user, room := peopleScene(t)
-	require.Equal(t, []string{"follow #100", "follow @2"}, peopleLines(t, interactCtx(user, room), "follow"))
+	require.Equal(t, []string{"follow #100", "follow @2"}, peopleLines(t, interactCtx(user, room), buttons.GroupPeople, "follow"))
 	require.Empty(t, peopleItem(t, interactCtx(user, room), "unfollow").Key)
 
 	_, err := Follow("@2", user, room, 0)
@@ -191,7 +197,7 @@ func TestPeople_FollowListsEveryoneSeen(t *testing.T) {
 		consider = append(consider, "follow "+c.ref)
 	}
 	require.Len(t, consider, 2, "premise: both are figures")
-	require.Equal(t, consider, peopleLines(t, interactCtx(user, room), "follow"))
+	require.Equal(t, consider, peopleLines(t, interactCtx(user, room), buttons.GroupPeople, "follow"))
 	for _, it := range moreLevel(t, interactCtx(user, room), buttons.GroupPeople, "follow") {
 		require.True(t, strings.HasPrefix(it.Label, "Figure"), it.Label)
 	}
@@ -346,7 +352,7 @@ func TestPeople_FollowListsSomeoneWithFollowersOff(t *testing.T) {
 	bob := users.GetByUserId(2)
 	bob.Character.FollowersOff = true
 	t.Cleanup(func() { bob.Character.FollowersOff = false })
-	require.Contains(t, peopleLines(t, interactCtx(user, room), "follow"), "follow @2")
+	require.Contains(t, peopleLines(t, interactCtx(user, room), buttons.GroupPeople, "follow"), "follow @2")
 }
 
 func TestPeople_InAFightFollowIsGone(t *testing.T) {
@@ -354,9 +360,13 @@ func TestPeople_InAFightFollowIsGone(t *testing.T) {
 	partyOf(t, user.UserId, 2)
 	fight(t, user)
 	ctx := &buttons.Context{User: user, Room: room, State: buttons.StateCombat, Deck: uprightDeck}
-	keys := []string{}
-	for _, it := range moreLevel(t, ctx, buttons.GroupPeople) {
-		keys = append(keys, it.Key)
+	keys := func(group string) []string {
+		out := []string{}
+		for _, it := range moreLevel(t, ctx, group) {
+			out = append(out, it.Key)
+		}
+		return out
 	}
-	require.Equal(t, []string{"party", "leave:@1", "auto off", "online", "followers off"}, keys)
+	require.Equal(t, []string{"online", "followers off"}, keys(buttons.GroupPeople))
+	require.Equal(t, []string{"party", "auto off"}, keys(buttons.GroupParty), "leaving and the leader's tools wait for the fight to end")
 }
diff --git a/internal/usercommands/touch_more_test.go b/internal/usercommands/touch_more_test.go
index 35caa700b..d89f05f45 100644
--- a/internal/usercommands/touch_more_test.go
+++ b/internal/usercommands/touch_more_test.go
@@ -44,23 +44,24 @@ func moreKeys(t *testing.T, user *users.UserRecord, room *rooms.Room, path ...st
 
 // Spec 3b section 2, plan 3b-1a M2: More's level is its groups with
 // something in them, then Hint and Help, always; with no skill and no
-// lantern, a standing player has Recover (Rest, Sleep), People, Hint and Help. Every item
+// lantern, a standing player has Recover (Rest, Sleep), Party (Bobrick
+// can be invited), People, Hint and Help. Every item
 // speaks.
 func TestMore_HintAndHelpAlwaysStealthWhenItApplies(t *testing.T) {
 	t.Cleanup(seedAllRegistries())
 	user, room := getTestUserAndRoom(t)
 	user.Character.QuestProgress = map[int]string{44: "start"}
-	require.Equal(t, []string{buttons.GroupRecover, buttons.GroupPeople, buttons.GroupHint, buttons.GroupHelp}, moreKeys(t, user, room))
+	require.Equal(t, []string{buttons.GroupRecover, buttons.GroupParty, buttons.GroupPeople, buttons.GroupHint, buttons.GroupHelp}, moreKeys(t, user, room))
 	user.Character.QuestProgress = map[int]string{44: "end"}
-	require.Equal(t, []string{buttons.GroupRecover, buttons.GroupPeople, buttons.GroupHint, buttons.GroupHelp}, moreKeys(t, user, room), "Hint's fixed home stays with no quest")
+	require.Equal(t, []string{buttons.GroupRecover, buttons.GroupParty, buttons.GroupPeople, buttons.GroupHint, buttons.GroupHelp}, moreKeys(t, user, room), "Hint's fixed home stays with no quest")
 	top := moreLevel(t, interactCtx(user, room))
-	require.Equal(t, "hint", top[2].Line, "Hint runs hint")
-	require.False(t, top[2].Opens)
-	require.Equal(t, "help", top[3].Line, "a tap on Help runs help")
-	require.Equal(t, buttons.GroupHelp, top[3].LongSub, "a long press on Help opens its categories")
+	require.Equal(t, "hint", top[3].Line, "Hint runs hint")
+	require.False(t, top[3].Opens)
+	require.Equal(t, "help", top[4].Line, "a tap on Help runs help")
+	require.Equal(t, buttons.GroupHelp, top[4].LongSub, "a long press on Help opens its categories")
 
 	user.Character.SetSkill(string(skills.Skullduggery), 1)
-	require.Equal(t, []string{buttons.GroupRecover, buttons.GroupPeople, buttons.GroupStealth, buttons.GroupHint, buttons.GroupHelp}, moreKeys(t, user, room))
+	require.Equal(t, []string{buttons.GroupRecover, buttons.GroupParty, buttons.GroupPeople, buttons.GroupStealth, buttons.GroupHint, buttons.GroupHelp}, moreKeys(t, user, room))
 	require.Equal(t, []string{"sneak"}, moreKeys(t, user, room, buttons.GroupStealth), "rank 1: no Shadow")
 
 	user.Character.SetSkill(string(skills.Skullduggery), 3)
diff --git a/internal/usercommands/touch_rollup_test.go b/internal/usercommands/touch_rollup_test.go
index 6c8edfa89..f7933e2e6 100644
--- a/internal/usercommands/touch_rollup_test.go
+++ b/internal/usercommands/touch_rollup_test.go
@@ -227,7 +227,7 @@ func TestRollUp_MoreGroups(t *testing.T) {
 	t.Run("Stealth holding Sneak alone", func(t *testing.T) {
 		ctx := sceneCtx(t, sneakOnlyScene)
 		lv := openPathOn(t, ctx, buttons.RoleMore)
-		require.Equal(t, []string{"Recover", "People", "Sneak", "Hint", "Help"}, levelLabels(lv), "Sneak in Stealth's place; Recover holds two")
+		require.Equal(t, []string{"Recover", "Invite", "People", "Sneak", "Hint", "Help"}, levelLabels(lv), "Sneak in Stealth's place, Invite in Party's; Recover holds two")
 		require.Equal(t, "sneak", buttons.Press(ctx.Fresh(), labelled(t, lv, "Sneak").Id, false).Line)
 		require.Equal(t, []string{"Rest", "Sleep"}, levelLabels(openPathOn(t, ctx, buttons.RoleMore, "Recover")))
 	})
@@ -260,7 +260,7 @@ func TestRollUp_AMenuThatAsksWhichStays(t *testing.T) {
 		{thief, buttons.RoleInteract, []string{"Steal"}},
 		{thief, buttons.RoleInteract, []string{"Plant"}},
 		{thief, buttons.RoleMore, []string{"Stealth", "Shadow"}},
-		{sceneNamed(t, "an NPC room"), buttons.RoleMore, []string{"People", "Invite"}},
+		{sceneNamed(t, "an NPC room"), buttons.RoleMore, []string{"Invite"}},
 		{shop, buttons.RoleInteract, []string{"Give"}},
 		{shop, buttons.RoleInteract, []string{"Shop", "Sell"}},
 		{shop, buttons.RoleInteract, []string{"Shop", "Buy"}},
@@ -306,7 +306,8 @@ var groupRules = func() []groupRule {
 	isLockAction := allOf(`unlock`, `picklock`, `lock`, `defuse`)
 	rules := []groupRule{
 		{root: buttons.RoleMore, key: buttons.GroupRecover, why: `Recover sorts the player's own actions`},
-		{root: buttons.RoleMore, key: buttons.GroupPeople, why: `People sorts the party, following and who is online`},
+		{root: buttons.RoleMore, key: buttons.GroupParty, why: `Party sorts what the player may do with the party`},
+		{root: buttons.RoleMore, key: buttons.GroupPeople, why: `People sorts following and who is online`},
 		{root: buttons.RoleMore, key: buttons.GroupStealth, why: `Stealth sorts the player's own actions`},
 		{root: buttons.RoleMore, path: []string{buttons.GroupCompanions}, key: `companion:*`, why: `a companion's menu is what it can be told`,
 			only: func(keys []string) bool { return slices.Contains(keys, `look`) }},
```

Run `go test ./internal/usercommands -run 'TestParty_|TestPeople_|TestMore_|TestRollUp_'`. Expected: ok.

- [ ] **Step 8: Break it twenty-four ways**, one at a time, through `go test -overlay` or undoing each exact line after. Each must fail a `TestParty_` or `TestPeople_` test:
  1. to 5. Each of the five commands skips its fight check: kick, promote, loot, disband, leave.
  6. `partyFights` counts the leader's fight only.
  7. `fightsNow` ignores creatures.
  8. `party leave` waits for everyone's fight.
  9. The Leave button waits for everyone's fight.
  10. `mayLeave` ignores fights.
  11. `mayLead` ignores fights.
  12. `mayLead` sees the leader's fight only.
  13. The Disband button uses `IsLeader` in place of `mayLead`.
  14. The member button's press check drops `ledParty(ctx.User) == p`.
  15. The member button's press check drops `finds()`.
  16. Loot's press check is always true.
  17. `memberVerb.buttons` drops `p.IsLeader(id)`.
  18. `holdsGold` drops the pool test.
  19. `holdsGold` drops `IsMember`.
  20. `confirmPartyDisband` drops `asked != id`.
  21. `cmdPartyDisband` does not ask.
  22. `Party` drops the deferred `ClearFinishedPrompt`.
  23. `finds()` accepts any member the name finds, whatever the id.
  24. The question's words follow the pool.

Commit with Task 2: the guards fail until then.

### Task 2: Guards and the recorded buttons

- [ ] **Step 1: The guards and the coverage table**:

```diff
diff --git a/internal/usercommands/touch_targets_guard_test.go b/internal/usercommands/touch_targets_guard_test.go
index 8efa7f55f..35825af4f 100644
--- a/internal/usercommands/touch_targets_guard_test.go
+++ b/internal/usercommands/touch_targets_guard_test.go
@@ -93,16 +93,26 @@ var unboundItems = map[string]string{
 	`sleep`: `the player's own posture: holdsPosture checks the position still offers it`,
 	`stand`: `the player's own posture: holdsPosture checks the position still offers it`,
 	`wake`:  `the player's own posture: holdsPosture checks the position still offers it`,
-	// Plan 3b-1c-2, More > People: the player's own party, follow and
-	// switches (stillOffers checks each; TestPeople_* take each away).
-	`party`:                `the player's own party`,
-	`party accept`:         `the player's own invitation`,
-	`party decline`:        `the player's own invitation`,
-	`party leave`:          `the player's own party`,
-	`party autoattack off`: `the player's own switch`,
-	`follow stop`:          `the player's own follow`,
-	`online`:               `everyone online`,
-	`set followers off`:    `the player's own switch`,
+	// Plans 3b-1c-2 and 3b-1c-3, More > Party and People: the player's own
+	// party, follow and switches (stillOffers checks each; TestPeople_* and
+	// TestParty_* take each away).
+	`party`:                 `the player's own party`,
+	`party accept`:          `the player's own invitation`,
+	`party decline`:         `the player's own invitation`,
+	`party leave`:           `the player's own party`,
+	`party autoattack off`:  `the player's own switch`,
+	`party disband`:         `the player's own party`,
+	`party gold split`:      `the player's own party`,
+	`party loot ffa`:        `the player's own party`,
+	`party loot leaderhold`: `the player's own party`,
+	`party loot roundrobin`: `the player's own party`,
+	// A member may stand in any room, so no object here decides it:
+	// TestParty_AnOldPressIsRefused takes the member, the lead and the party.
+	`party kick Bobrick`:    `a member of the player's own party, wherever they are`,
+	`party promote Bobrick`: `a member of the player's own party, wherever they are`,
+	`follow stop`:           `the player's own follow`,
+	`online`:                `everyone online`,
+	`set followers off`:     `the player's own switch`,
 	// U16: Rally and Warcry check the move (rhetoricHolds), no object.
 	`rally`:  `a Rhetoric shout names no object: rhetoricHolds checks the move is still listed`,
 	`warcry`: `a Rhetoric shout names no object: rhetoricHolds checks the move is still listed`,
diff --git a/internal/usercommands/touch_interact_guard_test.go b/internal/usercommands/touch_interact_guard_test.go
index d09cb3941..0cc9270bd 100644
--- a/internal/usercommands/touch_interact_guard_test.go
+++ b/internal/usercommands/touch_interact_guard_test.go
@@ -312,11 +312,13 @@ var touchScenes = []touchScene{
 		u.Character.PotionItems = append(slices.Clone(wasB), items.New(testTonicId))
 		withCompanions(t, u, characters.CompanionInfo{MobId: 9902, Name: "Gravelfist", SourceType: characters.CompanionConjured})
 	}},
-	// Plan 3b-1c-2: More > People for a party's leader who follows someone,
+	// Plans 3b-1c-2 and 3b-1c-3: Party and People for a party's leader with
+	// gold in the pool who follows someone,
 	// and for a player with an invitation waiting.
 	{name: "a party leader who follows a creature", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
 		addPlayer(t, r)
 		p := partyOf(t, u.UserId, 2)
+		p.AddGold(7)
 		t.Cleanup(func() { p.Disband() })
 		t.Cleanup(follow.ResetForTest())
 		follow.StartFollowForTest(follow.Who{MobInstanceId: 100}, follow.Who{UserId: u.UserId})
diff --git a/internal/buttons/coverage.yaml b/internal/buttons/coverage.yaml
index 34b04f78f..be86ac0bc 100644
--- a/internal/buttons/coverage.yaml
+++ b/internal/buttons/coverage.yaml
@@ -197,34 +197,29 @@ commands:
   - verb: online
     home: "More > People > Who's online"
   - verb: party
-    home: "More > People"
+    home: "More > Party"
   - verb: party accept
-    home: "More > People > Accept"
+    home: "More > Party > Accept"
   - verb: party autoattack
-    home: "More > People > Auto-assist"
+    home: "More > Party > Auto-assist"
   - verb: party chat
     typed: "say and the channels (spec 7.5)"
   - verb: party decline
-    home: "More > People > Decline"
+    home: "More > Party > Decline"
   - verb: party disband
-    home: "More > People > Disband"
-    plan: "3b-1c-3"
+    home: "More > Party > Disband"
   - verb: party gold
-    home: "More > People > Split gold"
-    plan: "3b-1c-3"
+    home: "More > Party > Split gold"
   - verb: party invite
-    home: "More > People > Invite"
+    home: "More > Party > Invite"
   - verb: party kick
-    home: "More > People > Kick"
-    plan: "3b-1c-3"
+    home: "More > Party > Kick"
   - verb: party leave
-    home: "More > People > Leave party"
+    home: "More > Party > Leave party"
   - verb: party loot
-    home: "More > People > Loot rule"
-    plan: "3b-1c-3"
+    home: "More > Party > Loot"
   - verb: party promote
-    home: "More > People > Promote"
-    plan: "3b-1c-3"
+    home: "More > Party > Promote"
   - verb: party say
     typed: "say and the channels (spec 7.5)"
   - verb: password
```

- [ ] **Step 2: Record the buttons again**: `UPDATE_TOUCH_GOLDEN=1 go test ./internal/usercommands -run 'TestTouchDeck_Golden$'`

- [ ] **Step 3: Read the diff.** Every removed row must be under `root="more"`:

```bash
git diff -U0 internal/usercommands/testdata | grep '^-[^-]' | grep -vc 'root="more"'
```

Expected: `0`. Anything else is a fault: stop. Read the added rows too: each key beside the line it sends.

- [ ] **Step 4: Run** `go test ./internal/usercommands ./internal/buttons ./internal/guards ./internal/users ./internal/refusal ./modules/gmcp ./modules/aicompanion`. Expected: ok.

- [ ] **Step 5: Commit**

```bash
git add internal/refusal/membership.go internal/refusal/refusal_test.go internal/usercommands/touch_party.go internal/usercommands/touch_party_test.go internal/usercommands/party.go internal/usercommands/touch_more.go internal/usercommands/touch_people.go internal/buttons/layout.go internal/buttons/more_test.go internal/buttons/coverage.yaml internal/usercommands/touch_people_test.go internal/usercommands/touch_more_test.go internal/usercommands/touch_rollup_test.go internal/usercommands/touch_targets_guard_test.go internal/usercommands/touch_interact_guard_test.go internal/usercommands/testdata/touch_deck_golden.txt
git commit -F - <<'EOF'
feat(touch): More > Party with the leader's tools; party disband asks first (#779)

Kick, promote, the loot rule and disband wait until nobody in the party is
fighting, and leaving waits for your own fight to end, typed or tapped.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

### Task 3: Docs

- [ ] **Step 1: `internal/usercommands/context.md`.** In the More paragraph, give People and Party their own sentences. People (`touch_people.go`): `personAct`, `stillOffers`, `followLevel`, `assistItem`, `spokenSwitches`. Party (`touch_party.go`): `onePartyItem` is bound to its one party; `memberVerb` is Kick or Promote, listing the members the command finds in any room; `lootRules` are the three rules' words; `mayLead` and `mayLeave` hide the leader's tools and Leave during a fight. Name `confirmPartyDisband` beside `confirmDismiss`, `lootModeOf`, and `partyFights` and `fightsNow`, which the commands and the buttons share. In `internal/refusal/context.md`, add a row for `PartyFighting` / `PartyFightingText` after `NotPartyLeader`. In `internal/buttons/context.md`, add `GroupParty` between `GroupRecover` and `GroupPeople` in the list of More's keys.
- [ ] **Step 2: The 3b spec.** Under the 2026-12-12 amendment, after the 3b-1c split, add: "**Party has its own menu** (owner 2026-12-18, "B sounds good"): More's level is Character, Companions, Recover, Party, People, Stealth, Hint, Help. Party holds every party button; People keeps Follow, Unfollow, Assist, Who's online and Followers. **Disband asks first**, typed too (owner 2026-12-18, "yes, it should")." In section 4, the wide deck's order becomes "Character, Companions, Recover, Party, People, Stealth, Help". In section 6a, after the dismiss rows, add three: "party disband asks first | It acted at once | It asks Yes or No; No or Enter keeps the party; typed and on the buttons alike (owner 2026-12-18) | 3b-1c-3" and "party kick, promote, loot (a change) and disband while anyone in the party fights | Allowed | Refused, typed or tapped (owner 2026-12-19: "while anyone is fighting") | 3b-1c-3" and "party leave during your own fight | Allowed | Refused, typed or tapped (owner 2026-12-19) | 3b-1c-3".
- [ ] **Step 3: Help.** In `_datafiles/world/dogmud/templates/help/party.template` the disband row becomes `Destroys a party you lead; it asks you first`. Check the row's columns line up. After the table, add:

```
While anyone in the party is fighting, the leader can't kick, promote,
change the loot mode or disband. You can't leave during your own fight.
```
- [ ] **Step 4: `docs/PATCH_NOTES.md`**, under the day's touch heading:

```markdown
- More now has Party, and the party buttons moved there from People. Leaders
  can kick, promote, set the loot rule and disband. Any member can split the
  party's gold.
- party disband now asks you to confirm.
- While anyone in the party is fighting, the leader can't kick, promote, change
  the loot rule or disband. You can't leave the party during your own fight.
```

- [ ] **Step 5: `docs/README.md`**: the rows for this plan and its drawing are there already; take "not built yet" off the plan's row.
- [ ] **Step 6: Run** `python tools/context_md_audit.py` (no new phantom) and `go test ./internal/templates ./internal/usercommands -run Help`. Commit the named files as `docs(touch): the Party menu (#779)`.

### Task 4: Checks, the hands-on test and the merge

- [ ] **Step 1: Gates** (skill `dogmud-shipping`): `gofmt -l internal/ modules/`, `go build ./...`, `go vet ./...`, `bash tools/lint.sh`, `go test ./...`, the isolated boot check.
- [ ] **Step 2: Skeptics** in CAR mode on the branch; verify each finding against source; add the field-feedback entry.
- [ ] **Step 3: Dry-run the hands-on steps** in the real page at 360 x 800 with two new characters, and take screenshots of Party as a member, as the leader, and Disband's question.
- [ ] **Step 4: Hands-on** (owner and Malia, or one person with two devices). Two characters made with `new`, in the same room:
  1. On the phone: More shows Invite. Tap it, then the other player. They type `party accept`.
  2. More > Party: Party list, Leave party, Auto, Kick, Promote, Loot: anyone, Disband. More > People: Follow, Who's online, Fol.
  3. Loot: anyone > Take turns. Open Party again: it says Loot: turns.
  4. Disband > No: the party stays. Disband > Yes: it is gone, and both are told.
  5. Invite again and accept. Kick > the other player: they are told.
  6. Invite again and accept. Promote > the other player: your Kick, Promote, Loot and Disband go away.
  7. Turn the phone sideways and open Party.
  8. Invite again and accept. Both turn Auto off, so one fight stays one person's. The one who does not lead attacks a creature: on the leader's phone Kick, Promote, Loot and Disband go away within a round, and typing `party disband` says someone in the party is fighting. The one who fights has no Leave party; the other still has it. After the fight they all come back.
  9. Split gold shows only once the party has looted gold: kill a creature together and loot its gold, then tap it.
- [ ] **Step 5:** PR with `--repo pruuk/DOGMud`, body "Part of #779"; merge with `--merge` once CI is green and the hands-on is approved. Comment on #779: plan 3b-1c is complete; 3b-2 is next.

## Interim (P24)

Creating a party without inviting anyone (`party create`) stays typed; Invite makes the party. Party chat stays typed, as the coverage table says.

## Review record

**Skeptics, Plan CAR, 2026-12-18** (6 charters, 5m 41s): 5 findings, 1 concern, 2 observations. Each was checked against source.

| Item | Outcome |
|---|---|
| A-001 (medium): the question's words followed the gold pool, so gold coming in could lose the answer, and a second change could disband after a No | Right. One wording now (F13), with a test |
| A-002: no test made the member's id decide an old Kick | Right. The test now has Bobrick leave while Bobrickson stays |
| A-003: the fight refusal was not listed as a decision; the spec's sections 4 and 6a would be untrue | Right. A decision row, an owner question and both spec edits |
| A-004: `GroupParty` missing from the asleep test and `internal/buttons/context.md` | Right. Both added |
| A-005: the spoken-words test could pass without checking | Right. It now fails when a group is missing |
| A-006: a share held back for an absent member | Cannot happen by logging out (F14). No change |
| A-007, A-008: two weak tests | Both tightened |

**Skeptics, CAR on the branch, 2026-12-19** (4m 19s). Each was checked against source. The code blocks above predate these fixes; the branch is right where they differ.

| Item | Outcome |
|---|---|
| A-001: a comment edit broke the compile | Right. Fixed, and the whole suite run again |
| A-002: a shot into the next room hurts a creature and starts no fight, so the party could change before the kill | Right. Put to the owner, who chose to count the shooter as fighting (below) |
| A-003: the wrong reason when only your own creature fights | Right. `refuseInFight` now asks `fightsNow`, with tests |
| A-004: gofmt | Right. Fixed |
| A-005: an idle leader may leave in another member's fight, which passes the lead on | Follows the approved rule. Now has a test |
| A-006: `quit` while only your creature fights | Harmless (F18, reworded) |

`dismiss` words its question from where the companion stands, so it has the same small fault as A-001. It is in the game today and gets its own issue.

## The owner's answers (2026-12-18)

1. The Loot button shows the rule now: "yes this is good".
2. Disband in a fight: not allowed, typed or tapped. The button is left out of a fight, the typed command is refused, and a fight that starts while the question is open ends it (`TestParty_AFightEndsTheDisbandQuestion`).
3. The plan and the menu as drawn: "lgtm once the disband thing is sorted. I'd say just mark the plan approved".

## The owner's answers (2026-12-19)

1. Kick, Promote and Loot get the same block as Disband: "This is actually a great point. Can we close off this hole as well?"
2. Whose fight counts: "while anyone is fighting".
3. The updated plan, with the Leave rule and counting companions: "approved".

4. Should a shot into the next room count as fighting: "A", count the shooter as fighting. The shot that hurts a creature puts it in `Character.DistantFoes`; the shooter counts as fighting until it dies, or until 30 rounds (2 minutes) pass with no player hurting it, which is how long the game remembers the damage. A shooter who walks away from a wounded creature cannot leave the party for that long either; told to the owner with the question. Test: `TestParty_AShotIntoTheNextRoomIsAFight`.
5. The hands-on test: "smoke all passes". Asked about a member who fled and so no longer counts as fighting: "I think the decision for after fleeing is the right one", so fleeing ends your fight for this rule.
6. `party gold` paying out at once (#1080): "is intended, we just need to update the helpfile". Done here.

## Deploy notes

No config, data or save change. Deploys wait for the end of the touch arc.
