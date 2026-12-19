# Touch 3b-2a: More > Character and the bounty screens (implementation plan)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** More gains Character, first in the menu: Status, Skills, Cooldowns, Mutations, Kill stats, Bounties and Leaderboard, one tap each. `bounty list` and `bounty show` read in plain words and fit a phone.

**Architecture:** Character is one more group in `moreTop` (`touch_more.go`), built from the same `personAct` rows as People, in a new file `touch_character.go`. Each button sends a typed command that exists today. The bounty screens move to a new file, `bounty_screen.go`, laid out with `messaging.PackUnits` as the other Go-built screens are. Staff read ids and rounds in `bounty list --all` and in their own `bounty show`. One line in the leaderboards module fixes its first count.

**Tech Stack:** Go, testify. No client change.

Issue: #779 (touch arc). Spec: `docs/superpowers/specs/2026-12-09-touch-3b-more-items-design.md` section 3. Before it: plan 3b-1c-3 (PR #1081). After it: 3b-2b (item groundwork) and 3b-2c (Items). Drawing: `docs/roadmaps/touch-arc-mocks/s21-character.html`. Status: approved by the owner 2026-12-19. Built on `feature/touch-character`.

## Owner rulings behind this plan

| Date | Ruling |
|---|---|
| 2026-12-19 | 3b-2 becomes three plans, each its own PR: "three way split is ok" |
| 2026-12-19 | The bounty screens, shown as the block below: "1A" (redraw both in this plan) |
| 2026-12-19 | Achievements: "Why not just leave this command off? Do we have a command to show the leaderboard? That would work better anyways" |
| 2026-12-19 | After the hands-on, a bounty on a player while player fighting is off ends "Only bounty hunters can collect this one.": "A is fine for the choice". The code blocks below are from before this change |
| 2026-12-18 (#1044) | A menu holding one action rolls up. Character always holds at least six, so it never does |

## Facts verified against source (master `561ed9dd3`, 2026-12-19)

| # | Fact | Where |
|---|---|---|
| F1 | The layout already has Character: the key, its place (first) and the rule that a sleeper keeps it | `internal/buttons/layout.go` `GroupCharacter`, `moreGroupShown` |
| F2 | `status`, `skills`, `cooldowns`, `mutations`, `killstats` and `bounty` are allowed downed and in a fight | `internal/usercommands/usercommands.go` |
| F3 | `leaderboard` is registered by its module at boot: allowed downed, never in a fight. With the module off there is no such command, and in a test binary plugins never load | `modules/leaderboards/leaderboards.go`, `internal/plugins/plugins.go` `AddUserCommand` |
| F4 | More hides a button in a fight when the registry refuses its command there | `internal/usercommands/touch_more.go` `entryItem`, `fightAllows` |
| F5 | `bounty` alone prints its usage, so the button sends `bounty list` | `internal/usercommands/admin.bounty.go` `Bounty` |
| F6 | `bounty list` is a table about 100 columns wide; it prints `faction:thornwall_guards`. `bounty show` prints round numbers. Players and staff share both | `admin.bounty.go` `bountyAdminList`, `bountyAdminShow` |
| F7 | `bounty list --all` works for a player today, though only the staff usage names it | `admin.bounty.go` |
| F8 | A player who is offline shows as `player:930` | `admin.bounty.go` `bountyTargetLabel` |
| F9 | The account name is the login name. It starts equal to the character name | `internal/inputhandlers` sign-up text, read on a live server |
| F10 | The justice system stores the faction's id in its reasons: "Crimes against bandits", "Murder (faction bandits)" | `internal/justice/bounty.go` `MaybeDeclareBounty` |
| F11 | The three standing contracts' reasons name the target in full: "the Chrysalis Phantom", "the bandit Soren", "the goblin shaman of the Ironwind Steppe". Only the last says where | `_datafiles/world/dogmud/bounties.standing.yaml` |
| F12 | A faction's name may open with "The" ("The Warren"); `items.NameWithoutArticle` drops it | `_datafiles/world/dogmud/factions/`, `internal/items/article.go` |
| F13 | At six letters a line, "Achievements" is cut; all seven labels here are whole | measured with `buttons.ShortLabel` |
| F14 | The leaderboard has a two-line phone form already. Admins are never listed | `tables/generic`, rendered at 80, 42 and 30; `leaderboards.go` `Update` |
| F15 | The leaderboard counts on the first round after a start, then every 15 minutes. With no saved boards the first count runs before the board size is read, so it makes boards with room for nobody, and they stay empty for 15 minutes. Seen on a fresh local server | `leaderboards.go` `newRoundHandler`, `Update`, `RefreshConfig` |
| F16 | Any command but `sit` and `rest` wakes a sleeper, so a tap on a Character button does too, as typing does | `internal/usercommands/usercommands.go` `keepsSleep` |

**Dry run.** Every code block below was applied to the worktree on 2026-12-19. The whole test suite passed (150 packages), lint found 0 issues, and twenty-two deliberate breaks each failed a test. On a phone-sized page, upright and sideways, every button ran its screen, and both bounty screens read right against four real bounties. A skeptics review of this plan found fifteen points; the plan holds the fixes for the ones that were right (its report is in `skeptics-reviews/`). Not yet run: the isolated boot check, the skeptics review of the finished work and the hands-on.

## What the player sees

**More** opens with Character, then Companions, Recover, Party, People, Stealth, Hint, Help.

| Button | Shown | Sends |
|---|---|---|
| Status, Skills, Cooldowns, Mutations, Kill stats | always, in a fight too; asleep, a tap wakes you first, as typing does | `status`, `skills`, `cooldowns`, `mutations`, `killstats` |
| Bounties | always | `bounty list` |
| Leaderboard | always except in a fight, as typed | `leaderboard` |

`bounty list`, at every width:

```
Open bounties: 4

#42 Wrenna (player)
    339 gold and 6 reputation
    from the Road Bandits
    For a limited time

#14 Chrysalis Phantom
    150 gold and 3 reputation
    from the Thornwall Guards
    Standing contract

Type bounty show 42 to read more.
```

A filter takes mob or player, a faction, or both: `bounty list mob thornwall guards`.

`bounty show 42` and `bounty show 38`:

```
#42 Wrenna (player)
    339 gold and 6 reputation
    from the Road Bandits
    For a limited time
    Reason: Crimes against the Road Bandits
    Only bounty hunters can collect this one.

#38 Goblin Shaman
    65 gold and 1 reputation
    from the Thornwall Guards
    Standing contract: the goblin shaman of the Ironwind Steppe
    Kill the target to collect.
```

## Decisions taken without asking

| Decision | Why | If it is wrong |
|---|---|---|
| Staff keep the old table as `bounty list --all`, and their own `bounty show`. `bounty list` alone gives staff the players' list | They need ids and rounds to withdraw or declare | Give staff the old table always |
| A player who types `--all` gets the ordinary list. Today it shows them claimed and expired rows too | No player text mentions it, and that table is the one with ids | Give players a list of old bounties in words |
| `bounty list thornwall guards` works, as well as `thornwall_guards` | The screen now shows the name, so the name has to work | Id only |
| An offline player is named by character, never by account | The account name is what they log in with | Nothing better is known |
| A player or creature that no longer exists reads "Someone long gone" or "An unknown creature" | Today it is an id | Other words |
| "For a limited time" says no length | Player text avoids round counts, and the length is thousands of rounds | Say it in game days |
| With a filter that finds nothing: "No bounties match that. Try mob, player, or a faction's full name." | "There are no open bounties" would be untrue | One line for both |
| Equal rewards sort by number | Their order could change from one look to the next | Any fixed order |
| `bounty show #42` works as well as `bounty show 42` | The screens write the number with its # | Bare number only |
| The leaderboard's own screen is unchanged | It already fits a phone (F14) | Redraw it in its own change |
| The leaderboard's empty first count is fixed here | This plan puts the board one tap away, and the fix is one line (F15) | Its own issue |
| Spec 6a's item sanity check is only `inventory`'s golden test here | This plan touches no item command and no panel. Plans 3b-2b and 3b-2c run it in full | Run the whole check here too |
| A faction that is a place reads "from the Watcher's Crossing" | One faction of 22, and it has posted no bounty so far | Change that faction's display name |

## Files

| File | Change |
|---|---|
| `internal/usercommands/touch_character.go` | New: the seven buttons |
| `internal/usercommands/touch_more.go` | Character goes first in `moreTop` |
| `internal/usercommands/bounty_screen.go` | New: the two screens and the names they use |
| `internal/usercommands/admin.bounty.go` | Players get the new screens; the filter takes names |
| `modules/leaderboards/leaderboards.go`, `leaderboards_test.go` | The first count reads its size first |
| `internal/buttons/coverage.yaml`, `layout.go` | Homes built; a comment |
| `internal/guards/touch_coverage_guard_test.go` | The three plan ids; 3b-1c-3 and 3b-2a built |
| Tests | `touch_character_test.go`, `bounty_screen_test.go` new; `touch_more_test.go`, `touch_companions_test.go`, `touch_rollup_test.go`, `touch_targets_guard_test.go`, the recorded deck |
| Docs | bounty help page, patch notes, `docs/README.md`, `internal/usercommands/context.md`, the spec, the drawing |

## Task 1: the Character menu

- [ ] **Step 1: write the failing test**, `internal/usercommands/touch_character_test.go`:

```go
package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// withLeaderboardCommand registers `leaderboard` as the leaderboards module
// does at boot (modules/leaderboards: allowed when downed, not in a fight);
// plugins never load in a test binary.
func withLeaderboardCommand(t *testing.T) {
	t.Helper()
	orig, had := userCommands[`leaderboard`]
	t.Cleanup(func() {
		if had {
			userCommands[`leaderboard`] = orig
			return
		}
		delete(userCommands, `leaderboard`)
	})
	userCommands[`leaderboard`] = CommandAccess{
		Func:              func(string, *users.UserRecord, *rooms.Room, events.EventFlag) (bool, error) { return true, nil },
		AllowedWhenDowned: true,
	}
}

// Plan 3b-2a: More > Character runs the player's own screens, one tap each,
// each label whole in the narrowest cell.
func TestCharacter_EachScreenIsOneTap(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	withLeaderboardCommand(t)
	user, room := getTestUserAndRoom(t)
	got := map[string]string{}
	labels := []string{}
	for _, it := range moreLevel(t, interactCtx(user, room), buttons.GroupCharacter) {
		require.False(t, it.Opens, it.Label)
		require.NotEmpty(t, it.Aria, it.Label)
		require.NotContains(t, buttons.ShortLabel(it.Label, buttons.NarrowestCellChars), buttons.LabelEllipsis, it.Label)
		got[it.Label] = it.Line
		labels = append(labels, it.Label)
	}
	require.Equal(t, []string{"Status", "Skills", "Cooldowns", "Mutations", "Kill stats", "Bounties", "Leaderboard"}, labels)
	require.Equal(t, map[string]string{
		"Status": "status", "Skills": "skills", "Cooldowns": "cooldowns", "Mutations": "mutations",
		"Kill stats": "killstats", "Bounties": "bounty list", "Leaderboard": "leaderboard",
	}, got)
}

// Leaderboard shows only where `leaderboard` would run: not in a fight, as
// typed, and not with its module off. A sleeper keeps every screen.
func TestCharacter_LeaderboardFollowsItsCommand(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	require.NotContains(t, moreKeys(t, user, room, buttons.GroupCharacter), "leaderboard", "the module is off")

	withLeaderboardCommand(t)
	in := func(state string) []string {
		out := []string{}
		ctx := &buttons.Context{User: user, Room: room, State: state, Deck: uprightDeck}
		for _, it := range moreLevel(t, ctx, buttons.GroupCharacter) {
			out = append(out, it.Key)
		}
		return out
	}
	require.Len(t, in(buttons.StateFree), 7)
	require.Equal(t, []string{"status", "skills", "cooldowns", "mutations", "killstats", "bounties"}, in(buttons.StateCombat))
	require.Len(t, in(buttons.StateAsleep), 7)
}
```

- [ ] **Step 2:** run `go test ./internal/usercommands -run TestCharacter_`. Expected: FAIL, the group's level is empty.

- [ ] **Step 3: create** `internal/usercommands/touch_character.go`:

```go
package usercommands

import (
	"github.com/GoMudEngine/GoMud/internal/users"
)

// More > Character (spec 3b section 3.1, plan 3b-2a): the player's own
// screens, each one tap. Every button reads the player alone, so a sleeper
// has them too (moreGroupShown). achievements stays typed: the leaderboard
// ranks it (owner 2026-12-19).

// characterScreen is the act of a button that runs one of the player's own
// screens, offered always.
func characterScreen(key, label, aria, line string) []personAct {
	return []personAct{{key, label, aria, line, func(*users.UserRecord) bool { return true }}}
}

// Character's buttons, in deck order.
var (
	statusAct      = characterScreen(`status`, `Status`, `Your status`, `status`)
	skillsAct      = characterScreen(`skills`, `Skills`, `Your skills`, `skills`)
	cooldownsAct   = characterScreen(`cooldowns`, `Cooldowns`, `Your cooldowns`, `cooldowns`)
	mutationsAct   = characterScreen(`mutations`, `Mutations`, `Your mutations`, `mutations`)
	killStatsAct   = characterScreen(`killstats`, `Kill stats`, `Your kill stats`, `killstats`)
	bountiesAct    = characterScreen(`bounties`, `Bounties`, `Open bounties`, `bounty list`)
	leaderboardAct = []personAct{{`leaderboard`, `Leaderboard`, `The leaderboards`, `leaderboard`, leaderboardRuns}}
)

// leaderboardRuns reports whether the leaderboards module is on: it
// registers the command at boot.
func leaderboardRuns(*users.UserRecord) bool {
	_, ok := userCommands[`leaderboard`]
	return ok
}
```

- [ ] **Step 4: put Character first** in `touch_more.go`:

```diff
+++ internal/usercommands/touch_more.go
@@ -15,7 +15,7 @@ import (
 // 2, plan 3b-1a amendment M2 and M3): a level of groups and two buttons of
 // its own, Hint and Help. A group shows only when it holds something. Plan
 // 3b-1a builds Stealth, Hint and Help; 3b-1b Recover and Companions;
-// 3b-1c-2 and 3b-1c-3 Party and People; 3b-2 Character. This provider builds every
+// 3b-1c-2 and 3b-1c-3 Party and People; 3b-2a Character. This provider builds every
 // item in every state; asleep, buttons filters the room groups out of the level after the build
 // (moreGroupShown).
 
@@ -57,6 +57,15 @@ type moreEntry struct {
 // moreTop is More's level in deck order (M2): the groups, then Hint and
 // Help (owner 2026-12-12: "just nest it directly under more for now").
 var moreTop = []moreEntry{
+	{key: buttons.GroupCharacter, label: `Character`, group: []moreEntry{
+		{key: `status`, verbs: []string{`status`}, item: personItem(statusAct)},
+		{key: `skills`, verbs: []string{`skills`}, item: personItem(skillsAct)},
+		{key: `cooldowns`, verbs: []string{`cooldowns`}, item: personItem(cooldownsAct)},
+		{key: `mutations`, verbs: []string{`mutations`}, item: personItem(mutationsAct)},
+		{key: `killstats`, verbs: []string{`killstats`}, item: personItem(killStatsAct)},
+		{key: `bounties`, verbs: []string{`bounty`}, item: personItem(bountiesAct)},
+		{key: `leaderboard`, verbs: []string{`leaderboard`}, item: personItem(leaderboardAct)},
+	}},
 	{key: buttons.GroupCompanions, verbs: []string{`companion`, `dismiss`}, item: companionsItem, level: companionsLevel},
 	{key: buttons.GroupRecover, label: `Recover`, group: []moreEntry{
 		{key: postureRest.key, verbs: []string{`rest`}, item: postureItem(postureRest)},
```

- [ ] **Step 5: update the tests that list More's buttons:**

```diff
+++ internal/usercommands/touch_companions_test.go
@@ -28,7 +28,7 @@ func TestCompanions_ListAllAndTheirActions(t *testing.T) {
 	require.NotContains(t, moreKeys(t, user, room), buttons.GroupCompanions, "no companion: no group")
 
 	withCompanions(t, user, characters.CompanionInfo{MobId: 9902, Name: "Gravelfist", SourceType: characters.CompanionConjured})
-	require.Equal(t, buttons.GroupCompanions, moreKeys(t, user, room)[0], "first on More's level")
+	require.Equal(t, buttons.GroupCompanions, moreKeys(t, user, room)[1], "right after Character")
 	list := moreLevel(t, interactCtx(user, room), buttons.GroupCompanions)
 	require.Len(t, list, 1)
 	require.Equal(t, "Gravelfist", list[0].Label)
+++ internal/usercommands/touch_more_test.go
@@ -44,24 +44,24 @@ func moreKeys(t *testing.T, user *users.UserRecord, room *rooms.Room, path ...st
 
 // Spec 3b section 2, plan 3b-1a M2: More's level is its groups with
 // something in them, then Hint and Help, always; with no skill and no
-// lantern, a standing player has Recover (Rest, Sleep), Party (Bobrick
+// lantern, a standing player has Character, Recover (Rest, Sleep), Party (Bobrick
 // can be invited), People, Hint and Help. Every item
 // speaks.
 func TestMore_HintAndHelpAlwaysStealthWhenItApplies(t *testing.T) {
 	t.Cleanup(seedAllRegistries())
 	user, room := getTestUserAndRoom(t)
 	user.Character.QuestProgress = map[int]string{44: "start"}
-	require.Equal(t, []string{buttons.GroupRecover, buttons.GroupParty, buttons.GroupPeople, buttons.GroupHint, buttons.GroupHelp}, moreKeys(t, user, room))
+	require.Equal(t, []string{buttons.GroupCharacter, buttons.GroupRecover, buttons.GroupParty, buttons.GroupPeople, buttons.GroupHint, buttons.GroupHelp}, moreKeys(t, user, room))
 	user.Character.QuestProgress = map[int]string{44: "end"}
-	require.Equal(t, []string{buttons.GroupRecover, buttons.GroupParty, buttons.GroupPeople, buttons.GroupHint, buttons.GroupHelp}, moreKeys(t, user, room), "Hint's fixed home stays with no quest")
+	require.Equal(t, []string{buttons.GroupCharacter, buttons.GroupRecover, buttons.GroupParty, buttons.GroupPeople, buttons.GroupHint, buttons.GroupHelp}, moreKeys(t, user, room), "Hint's fixed home stays with no quest")
 	top := moreLevel(t, interactCtx(user, room))
-	require.Equal(t, "hint", top[3].Line, "Hint runs hint")
-	require.False(t, top[3].Opens)
-	require.Equal(t, "help", top[4].Line, "a tap on Help runs help")
-	require.Equal(t, buttons.GroupHelp, top[4].LongSub, "a long press on Help opens its categories")
+	require.Equal(t, "hint", top[4].Line, "Hint runs hint")
+	require.False(t, top[4].Opens)
+	require.Equal(t, "help", top[5].Line, "a tap on Help runs help")
+	require.Equal(t, buttons.GroupHelp, top[5].LongSub, "a long press on Help opens its categories")
 
 	user.Character.SetSkill(string(skills.Skullduggery), 1)
-	require.Equal(t, []string{buttons.GroupRecover, buttons.GroupParty, buttons.GroupPeople, buttons.GroupStealth, buttons.GroupHint, buttons.GroupHelp}, moreKeys(t, user, room))
+	require.Equal(t, []string{buttons.GroupCharacter, buttons.GroupRecover, buttons.GroupParty, buttons.GroupPeople, buttons.GroupStealth, buttons.GroupHint, buttons.GroupHelp}, moreKeys(t, user, room))
 	require.Equal(t, []string{"sneak"}, moreKeys(t, user, room, buttons.GroupStealth), "rank 1: no Shadow")
 
 	user.Character.SetSkill(string(skills.Skullduggery), 3)
@@ -76,7 +76,7 @@ func TestMore_HintAndHelpAlwaysStealthWhenItApplies(t *testing.T) {
 	}
 }
 
-// In a fight, More offers what the registry allows there (H14): People, Hint and
+// In a fight, More offers what the registry allows there (H14): Character, People, Hint and
 // Help, Stealth without Sneak and Shadow, so with no lantern no Stealth at all,
 // and with a worn hooded lantern Stealth holds the hood face alone (hood is
 // allowed in a fight, not when downed, so the test tells the two flags apart).
@@ -91,18 +91,19 @@ func TestMore_AFightOffersWhatTheRegistryAllows(t *testing.T) {
 		}
 		return out
 	}
-	require.Equal(t, []string{buttons.GroupPeople, buttons.GroupHint, buttons.GroupHelp}, keys())
+	require.Equal(t, []string{buttons.GroupCharacter, buttons.GroupPeople, buttons.GroupHint, buttons.GroupHelp}, keys())
 	require.Nil(t, moreLevel(t, fight, buttons.GroupStealth, "shadow"), "Shadow's pick does not open in a fight")
 
 	_, worn, why := user.Character.Wear(items.New(hoodTestLanternItem))
 	require.True(t, worn, why)
-	require.Equal(t, []string{buttons.GroupPeople, buttons.GroupStealth, buttons.GroupHint, buttons.GroupHelp}, keys())
+	require.Equal(t, []string{buttons.GroupCharacter, buttons.GroupPeople, buttons.GroupStealth, buttons.GroupHint, buttons.GroupHelp}, keys())
 	require.Equal(t, []string{"hood"}, keys(buttons.GroupStealth), "Sneak and Shadow are not allowed in a fight; Hood is")
 }
 
 // Every verb More runs is a registered command, so fightAllows reads a real
 // flag, and every built item's line runs one of its entry's verbs.
 func TestMore_EveryVerbIsACommand(t *testing.T) {
+	withLeaderboardCommand(t)
 	// leaves is every entry that is not a group, at any depth.
 	var leaves []moreEntry
 	var collect func(entries []moreEntry)
@@ -138,7 +139,7 @@ func TestMore_EveryVerbIsACommand(t *testing.T) {
 		require.Contains(t, e.verbs, verb, "%s's line runs one of its verbs", e.key)
 		checked++
 	}
-	require.Equal(t, 8, checked, "premise: rest, sleep, online, followers, sneak, hood, hint and help each built a line")
+	require.Equal(t, 15, checked, "premise: Character's seven, rest, sleep, online, followers, sneak, hood, hint and help each built a line")
 }
 
 // helpTopicsFixture loads the shipped keywords.yaml and the dogmud help
+++ internal/usercommands/touch_rollup_test.go
@@ -227,14 +227,14 @@ func TestRollUp_MoreGroups(t *testing.T) {
 	t.Run("Stealth holding Sneak alone", func(t *testing.T) {
 		ctx := sceneCtx(t, sneakOnlyScene)
 		lv := openPathOn(t, ctx, buttons.RoleMore)
-		require.Equal(t, []string{"Recover", "Invite", "People", "Sneak", "Hint", "Help"}, levelLabels(lv), "Sneak in Stealth's place, Invite in Party's; Recover holds two")
+		require.Equal(t, []string{"Character", "Recover", "Invite", "People", "Sneak", "Hint", "Help"}, levelLabels(lv), "Sneak in Stealth's place, Invite in Party's; Recover holds two")
 		require.Equal(t, "sneak", buttons.Press(ctx.Fresh(), labelled(t, lv, "Sneak").Id, false).Line)
 		require.Equal(t, []string{"Rest", "Sleep"}, levelLabels(openPathOn(t, ctx, buttons.RoleMore, "Recover")))
 	})
 	t.Run("Recover holding Wake alone", func(t *testing.T) {
 		ctx := sceneCtx(t, touchScene{name: "a sleeper", setup: func(t *testing.T, u *users.UserRecord, _ *rooms.Room) { putAsleep(t, u) }})
 		lv := openPathOn(t, ctx, buttons.RoleMore)
-		require.Equal(t, []string{"Wake", "Hint", "Help"}, levelLabels(lv))
+		require.Equal(t, []string{"Character", "Wake", "Hint", "Help"}, levelLabels(lv))
 		require.Equal(t, "wake", buttons.Press(ctx.Fresh(), labelled(t, lv, "Wake").Id, false).Line)
 	})
 	t.Run("Stealth holding two", func(t *testing.T) {
@@ -305,6 +305,7 @@ func allOf(these ...string) func([]string) bool {
 var groupRules = func() []groupRule {
 	isLockAction := allOf(`unlock`, `picklock`, `lock`, `defuse`)
 	rules := []groupRule{
+		{root: buttons.RoleMore, key: buttons.GroupCharacter, why: `Character sorts the player's own screens`},
 		{root: buttons.RoleMore, key: buttons.GroupRecover, why: `Recover sorts the player's own actions`},
 		{root: buttons.RoleMore, key: buttons.GroupParty, why: `Party sorts what the player may do with the party`},
 		{root: buttons.RoleMore, key: buttons.GroupPeople, why: `People sorts following and who is online`},
+++ internal/usercommands/touch_targets_guard_test.go
@@ -113,6 +113,15 @@ var unboundItems = map[string]string{
 	`follow stop`:           `the player's own follow`,
 	`online`:                `everyone online`,
 	`set followers off`:     `the player's own switch`,
+	// Plan 3b-2a, More > Character: the player's own screens, offered always;
+	// the leaderboard only while its module runs.
+	`status`:      `the player's own screen`,
+	`skills`:      `the player's own screen`,
+	`cooldowns`:   `the player's own screen`,
+	`mutations`:   `the player's own screen`,
+	`killstats`:   `the player's own screen`,
+	`bounty list`: `every open bounty, in any room`,
+	`leaderboard`: `every player's ranks`,
 	// U16: Rally and Warcry check the move (rhetoricHolds), no object.
 	`rally`:  `a Rhetoric shout names no object: rhetoricHolds checks the move is still listed`,
 	`warcry`: `a Rhetoric shout names no object: rhetoricHolds checks the move is still listed`,
```

- [ ] **Step 6: coverage and its guard:**

```diff
+++ internal/buttons/coverage.yaml
@@ -12,8 +12,7 @@
 # A14 and A15 explain the choices the spec did not make.
 commands:
   - verb: achievements
-    home: "More > Character > Achievements"
-    plan: "3b-2"
+    typed: "the Leaderboard ranks achievements and the website lists them (owner 2026-12-19)"
   - verb: afk
     typed: "away status with an optional free-text message"
   - verb: alias
@@ -42,7 +41,6 @@ commands:
     typed: "a reference line about the biome; Look shows the room (owner 2026-11-28)"
   - verb: bounty
     home: "More > Character > Bounties"
-    plan: "3b-2"
   - verb: bug
     typed: "bug, report, suggest and petition take free text (spec 7.5)"
   - verb: buy
@@ -85,7 +83,6 @@ commands:
     home: "Interact > Consider"
   - verb: cooldowns
     home: "More > Character > Cooldowns"
-    plan: "3b-2"
   - verb: craft
     home: "Interact > Craft"
   - verb: default
@@ -156,11 +153,10 @@ commands:
     home: "Attack > special moves"
   - verb: killstats
     home: "More > Character > Kill stats"
-    plan: "3b-2"
   - verb: knee
     home: "Attack > special moves (Kick; owner 2026-12-09: \"knee and stomp are conditional kick actions ... We don't need separate buttons for those.\")"
   - verb: leaderboard
-    typed: "a reference table, rarely read"
+    home: "More > Character > Leaderboard"
   - verb: list
     home: "Interact > Shop > List"
   - verb: lock
@@ -187,7 +183,6 @@ commands:
     typed: "Mudlet only"
   - verb: mutations
     home: "More > Character > Mutations"
-    plan: "3b-2"
   - verb: newbie
     typed: "say and the channels (spec 7.5)"
   - verb: noop
@@ -306,7 +301,6 @@ commands:
     home: "More > Recover > Rest"
   - verb: skills
     home: "More > Character > Skills"
-    plan: "3b-2"
   - verb: sleep
     home: "More > Recover > Sleep (standing or sitting)"
   - verb: sneak
@@ -323,7 +317,6 @@ commands:
     panel: "4b"
   - verb: status
     home: "More > Character > Status"
-    plan: "3b-2"
   - verb: steal
     home: "Interact > Steal"
   - verb: stomp
+++ internal/buttons/layout.go
@@ -92,7 +92,7 @@ var Roles = []string{RoleTarget, RoleInteract, RoleAttack, RoleCast, RoleMore}
 // People, Stealth, Hint, Help. The groups open a level of their items; Hint is one
 // button that runs hint; Help opens help's topics by category (M3). Plan
 // 3b-1a builds Stealth, Hint and Help; 3b-1b Companions and Recover;
-// 3b-1c-2 and 3b-1c-3 Party and People; 3b-2 Character.
+// 3b-1c-2 and 3b-1c-3 Party and People; 3b-2a Character.
 const (
 	GroupCharacter  = `character`
 	GroupCompanions = `companions`
+++ internal/guards/touch_coverage_guard_test.go
@@ -33,7 +33,7 @@ type touchCoverageRow struct {
 }
 
 var (
-	touchPlans  = map[string]bool{`3a-2`: true, `3b-0a`: true, `3b-0b`: true, `3b-1a`: true, `3b-1b`: true, `3b-1c-2`: true, `3b-1c-3`: true, `3b-2`: true, `3b-3`: true, `3c`: true, `3d`: true, `3e`: true, `3f`: true, `3g`: true}
+	touchPlans  = map[string]bool{`3a-2`: true, `3b-0a`: true, `3b-0b`: true, `3b-1a`: true, `3b-1b`: true, `3b-1c-2`: true, `3b-1c-3`: true, `3b-2a`: true, `3b-2b`: true, `3b-2c`: true, `3b-3`: true, `3c`: true, `3d`: true, `3e`: true, `3f`: true, `3g`: true}
 	touchPanels = map[string]bool{`4a`: true, `4b`: true, `4c`: true, `4d`: true, `4e`: true}
 )
 
@@ -199,7 +199,7 @@ func TestTouchCoverage_CanFail(t *testing.T) {
 // day does after the merge; this list fails in the plan's own branch, so a
 // row left pending never reaches master. Each touch plan's guard task adds
 // its plan here (3c: plan 3c Task 10).
-var touchPlansBuilt = []string{`3a-2`, `3f`, `3c`, `3e`, `3b-0a`, `3b-0b`, `3b-1a`, `3b-1b`, `3b-1c-2`}
+var touchPlansBuilt = []string{`3a-2`, `3f`, `3c`, `3e`, `3b-0a`, `3b-0b`, `3b-1a`, `3b-1b`, `3b-1c-2`, `3b-1c-3`, `3b-2a`}
 
 // builtPlanRows names each row still waiting on a plan in built.
 func builtPlanRows(rows []touchCoverageRow, built []string) []string {
```

- [ ] **Step 7: record the deck again:** `UPDATE_TOUCH_GOLDEN=1 go test ./internal/usercommands/ -run TestTouchDeck_Golden`. Read the diff: only lines with `root="more"` may change.

- [ ] **Step 8:** `go test ./internal/usercommands ./internal/buttons ./internal/guards`. Expected: ok. Commit: `feat(touch): More > Character (#779)`.

## Task 2: the bounty screens

- [ ] **Step 1: write the failing tests**, `internal/usercommands/bounty_screen_test.go`:

```go
package usercommands

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/bounties"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/factions"
	"github.com/GoMudEngine/GoMud/internal/knowledge"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/stretchr/testify/require"
)

var anyTag = regexp.MustCompile(`</?ansi[^>]*>`)

// bountyRows is a creature's standing contract and a player's murder bounty.
func bountyRows(t *testing.T) []*bounties.Bounty {
	t.Helper()
	t.Cleanup(seedAllRegistries())
	useDogmudTemplates(t)
	t.Cleanup(func() { _ = factions.LoadAllDefinitions() }) // runs before the config is restored; the next test that needs factions loads its own
	require.NoError(t, factions.LoadAllDefinitions())
	user, _ := getTestUserAndRoom(t)
	return []*bounties.Bounty{
		{Id: 14, Issuer: bounties.FactionIssuer("thornwall_guards"), Target: knowledge.MobSubject(1), GoldReward: 1150, RepReward: 3,
			Status: bounties.StatusOpen, DeclaredReason: "Standing contract: the Chrysalis Phantom"},
		{Id: 42, Issuer: bounties.FactionIssuer("warren"), Target: knowledge.PlayerSubject(user.UserId), GoldReward: 339,
			ExpiryRound: 900, Status: bounties.StatusOpen, DeclaredReason: "Murder (faction warren)"},
	}
}

// Plan 3b-2a: the bounty screens fit every width and hold no id or round.
func TestBountyScreens_ReadInWordsAtEveryWidth(t *testing.T) {
	rows := bountyRows(t)
	gone := *rows[1]
	gone.Target = knowledge.PlayerSubject(987654)
	rows = append(rows, &gone)
	for _, width := range []int{26, 30, 42, 80} {
		for _, text := range []string{bountyListScreen(rows, width), bountyShowScreen(rows[0], width), bountyShowScreen(rows[1], width)} {
			for line := range strings.SplitSeq(text, "\n") {
				require.LessOrEqual(t, util.VisibleWidth(line), width, line)
			}
			for _, raw := range []string{"faction", "thornwall_guards", "round", "player:", "mob:"} {
				require.NotContains(t, anyTag.ReplaceAllString(text, ``), raw)
			}
		}
	}
	list := anyTag.ReplaceAllString(bountyListScreen(rows, 42), ``)
	require.Contains(t, list, "Open bounties: 3\n\n#14 ")
	require.Contains(t, list, "\n    1,150 gold and 3 reputation\n    from the Thornwall Guards\n    Standing contract\n")
	require.Contains(t, anyTag.ReplaceAllString(bountyShowScreen(rows[1], 42), ``), "\n    Reason: Murder\n    Kill the target to collect.")
	require.Contains(t, list, " (player)\n    339 gold\n    from the Warren\n    For a limited time\n")
}

// How a bounty ended takes the place of how to collect it.
func TestBountyShow_SaysHowItEnded(t *testing.T) {
	b := *bountyRows(t)[0]
	for status, end := range map[bounties.Status]string{
		bounties.StatusOpen:      "Kill the target to collect.",
		bounties.StatusClaimed:   "Someone has collected it.",
		bounties.StatusExpired:   "It has run out.",
		bounties.StatusWithdrawn: "It was taken down.",
	} {
		b.Status = status
		require.True(t, strings.HasSuffix(bountyShowScreen(&b, 42), "\n    "+end), status)
	}
}

// The justice system stores a faction's id in its reasons; a player reads
// its name.
func TestBountyReason_NamesTheFaction(t *testing.T) {
	rows := bountyRows(t)
	show := anyTag.ReplaceAllString(bountyShowScreen(rows[0], 80), ``)
	require.Contains(t, show, "\n    Standing contract: the Chrysalis Phantom\n    Kill the target to collect.")
	require.Equal(t, 1, strings.Count(show, "Standing contract"))
	require.Equal(t, "Murder", bountyReason(rows[1]))
	rows[1].DeclaredReason = "Crimes against warren"
	require.Equal(t, "Crimes against the Warren", bountyReason(rows[1]))
	rows[1].Issuer = bounties.FactionIssuer("long_gone")
	rows[1].DeclaredReason = "Crimes against long_gone"
	require.Equal(t, "Crimes", bountyReason(rows[1]), "a faction that is gone")
	rows[1].DeclaredReason = "He stole my pig"
	require.Equal(t, "He stole my pig", bountyReason(rows[1]))
}

// A target whose account or creature is gone still reads in words.
func TestBountyTargetName_NeverAnId(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	require.Equal(t, "Someone long gone", bountyTargetName(knowledge.PlayerSubject(987654)))
	require.Equal(t, "An unknown creature", bountyTargetName(knowledge.MobSubject(987654)))
}

// bountyWorld is an empty world folder of its own with the faction names
// loaded: bounties and accounts written there never touch the repository.
func bountyWorld(t *testing.T) {
	t.Helper()
	bountyRows(t)
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, `users`), 0o755))
	cfg := configs.GetConfig()
	cfg.FilePaths.DataFiles = configs.ConfigString(dir)
	configs.SetConfigForTest(t, cfg)
}

// The real command: a player reads words, with or without --all; staff read
// ids and rounds in `bounty list --all` and `bounty show`.
func TestBounty_PlayersReadWordsStaffReadIds(t *testing.T) {
	bountyWorld(t)
	user, room := getTestUserAndRoom(t)
	role := user.Role
	t.Cleanup(func() { user.Role = role })
	declare := func(target knowledge.Subject, gold int) int {
		id, err := bounties.Declare(bounties.FactionIssuer("thornwall_guards"), target, bounties.ConditionKill, 0,
			bounties.DeclareOpts{GoldOverride: gold, DeclaredReason: "Standing contract: the Skeleton that walks the old north road"})
		require.NoError(t, err)
		t.Cleanup(func() { bounties.Withdraw(id) })
		return id
	}
	id := declare(knowledge.MobSubject(1), 99000)
	same := declare(knowledge.MobSubject(1), 99000)
	most := declare(knowledge.PlayerSubject(987654), 99500)
	gone := declare(knowledge.MobSubject(1), 99900)
	bounties.Withdraw(gone)
	run := func(rest string) string {
		return anyTag.ReplaceAllString(runScreen(t, user, room, 42, Bounty, rest), ``)
	}
	show := fmt.Sprintf(`show %d`, id)

	user.Role = users.RoleUser
	for _, rest := range []string{`list`, `list --all`, show, fmt.Sprintf(`show #%d`, id)} {
		for line := range strings.SplitSeq(run(rest), "\n") {
			require.LessOrEqual(t, util.VisibleWidth(line), 42, rest)
		}
		require.Contains(t, run(rest), "from the Thornwall Guards", rest)
		require.NotContains(t, run(rest), "thornwall_guards", rest)
	}

	at := func(text string, n int) int { return strings.Index(text, fmt.Sprintf(`#%d `, n)) }
	list := run(`list --all`)
	require.Equal(t, -1, at(list, gone), "a withdrawn bounty is not open")
	require.Less(t, at(list, most), at(list, id), "the most gold first")
	require.Less(t, at(list, id), at(list, same), "then by number")
	require.Equal(t, -1, at(run(`list mob thornwall guards`), most), "creatures only")
	require.Equal(t, -1, at(run(`list player`), id), "players only")
	for _, filter := range []string{`thornwall_guards`, `Thornwall Guards`, `the thornwall guards`, `mob`, `mob thornwall_guards`} {
		require.Contains(t, run(`list `+filter), "from the Thornwall Guards", filter)
	}
	require.Contains(t, run(`list warren`), "No bounties match that.")

	user.Role = users.RoleAdmin
	require.Contains(t, run(`list`), "from the Thornwall Guards", "staff see the players' list too")
	require.Contains(t, run(`list --all`), "faction:thornwall_g")
	require.Contains(t, run(`list --all`), "withdrawn")
	require.Contains(t, run(show), "faction:thornwall_guards")
}

// A player who is not here is named by character, never by account: the
// account name is what they log in with.
func TestBountyTargetName_OfflinePlayerByCharacter(t *testing.T) {
	bountyWorld(t)
	away := users.NewUserRecord(7301, 0)
	away.Username = `secretlogin`
	away.Character.Name = `Wrenna`
	idx := users.NewUserIndex()
	require.NoError(t, idx.Create())
	require.NoError(t, idx.AddUser(7301, away.Username))
	require.NoError(t, users.SaveUser(away))
	require.Equal(t, "Wrenna", bountyTargetName(knowledge.PlayerSubject(7301)))
	require.Equal(t, "player:7301", bountyTargetLabel(knowledge.PlayerSubject(7301)), "staff declare and withdraw by id")
}
```

- [ ] **Step 2:** run `go test ./internal/usercommands -run Bounty`. Expected: the package does not build (`bountyListScreen` is undefined).

- [ ] **Step 3: create** `internal/usercommands/bounty_screen.go`:

```go
package usercommands

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/bounties"
	"github.com/GoMudEngine/GoMud/internal/factions"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/knowledge"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// The bounty screens a player reads (plan 3b-2a, owner 2026-12-19): one
// block per bounty in player words, the same at every width. Staff read ids
// and rounds in `bounty list --all` and their own `bounty show`.

// bountyIndent is the column a bounty's lines under its name start at.
const bountyIndent = 4

// standingContract is a bounty that never runs out, and how the reasons in
// bounties.standing.yaml open.
const standingContract = `Standing contract`

// bountyListScreen is `bounty list` for rows, wrapped at width.
func bountyListScreen(rows []*bounties.Bounty, width int) string {
	blocks := []string{fmt.Sprintf(`<ansi fg="yellow-bold">Open bounties</ansi>: %d`, len(rows))}
	for _, b := range rows {
		blocks = append(blocks, strings.Join(append(bountyBlock(b, width), bountyLine(bountyStands(b), width)...), "\n"))
	}
	blocks = append(blocks, strings.Join(messaging.PackUnits([]string{`Type`,
		fmt.Sprintf(`<ansi fg="command">bounty show %d</ansi>`, rows[0].Id), `to`, `read`, `more.`}, 0, 0, width), "\n"))
	return strings.Join(blocks, "\n\n")
}

// bountyShowScreen is `bounty show <id>` for b, wrapped at width: the list's
// block, why it was posted and how it ends. A standing contract's reason
// names its target in full, in place of the list's bare Standing contract.
func bountyShowScreen(b *bounties.Bounty, width int) string {
	lines := bountyBlock(b, width)
	why := bountyReason(b)
	if strings.HasPrefix(why, standingContract) {
		lines = append(lines, bountyLine(why, width)...)
	} else {
		lines = append(lines, bountyLine(bountyStands(b), width)...)
		if why != `` {
			lines = append(lines, bountyLine(`Reason: `+why, width)...)
		}
	}
	end := `Kill the target to collect.`
	switch b.Status {
	case bounties.StatusClaimed:
		end = `Someone has collected it.`
	case bounties.StatusExpired:
		end = `It has run out.`
	case bounties.StatusWithdrawn:
		end = `It was taken down.`
	}
	return strings.Join(append(lines, bountyLine(end, width)...), "\n")
}

// bountyBlock is b as the list shows it: its number and target, the reward
// and who pays.
func bountyBlock(b *bounties.Bounty, width int) []string {
	name := bountyTargetName(b.Target)
	tag := `mobname`
	units := []string{fmt.Sprintf(`<ansi fg="yellow">#%d</ansi>`, b.Id)}
	if b.Target.Type == knowledge.SubjectPlayer {
		tag = `username`
	}
	units = append(units, fmt.Sprintf(`<ansi fg="%s">%s</ansi>`, tag, name))
	if b.Target.Type == knowledge.SubjectPlayer {
		units = append(units, `(player)`)
	}
	lines := messaging.PackUnits(units, 0, bountyIndent, width)

	reward := fmt.Sprintf(`<ansi fg="gold">%s gold</ansi>`, util.FormatNumber(b.GoldReward))
	if b.RepReward > 0 {
		reward += fmt.Sprintf(` and %d reputation`, b.RepReward)
	}
	lines = append(lines, bountyLine(reward, width)...)
	if from := bountyIssuerLabel(b.Issuer); from != `` {
		lines = append(lines, bountyLine(`from `+from, width)...)
	}
	return lines
}

// bountyStands says whether b runs out or stands until collected.
func bountyStands(b *bounties.Bounty) string {
	if b.ExpiryRound > 0 {
		return `For a limited time`
	}
	return standingContract
}

// bountyTargetName is the target's name in words, also when the player is
// away or the account or creature is gone (bountyTargetLabel then gives
// staff its type and id).
func bountyTargetName(s knowledge.Subject) string {
	if name := bountyTargetLabel(s); name != fmt.Sprintf(`%s:%d`, s.Type, s.Id) {
		return name
	}
	if s.Type == knowledge.SubjectPlayer {
		if name := offlineCharacterName(s.Id); name != `` {
			return name
		}
		return `Someone long gone`
	}
	return `An unknown creature`
}

// bountyReason is why b was posted, in words: the justice system's reasons
// name a faction by its id (internal/justice/bounty.go), read here as its
// name.
func bountyReason(b *bounties.Bounty) string {
	why := b.DeclaredReason
	if b.Issuer.Type != bounties.IssuerFaction {
		return why
	}
	if why == `Crimes against `+b.Issuer.Id {
		if from := bountyIssuerLabel(b.Issuer); from != `` {
			return `Crimes against ` + from
		}
		return `Crimes`
	}
	return strings.TrimSuffix(why, ` (faction `+b.Issuer.Id+`)`)
}

// bountyLine is text wrapped under a bounty's name.
func bountyLine(text string, width int) []string {
	return messaging.PackUnits([]string{text}, bountyIndent, bountyIndent, width)
}

// bountyIssuerLabel names who pays, mid-sentence: "the Thornwall Guards".
// Empty when the faction or creature is gone.
func bountyIssuerLabel(i bounties.Issuer) string {
	switch i.Type {
	case bounties.IssuerFaction:
		if def := factions.GetDefinition(i.Id); def != nil && def.DisplayName != `` {
			return `the ` + items.NameWithoutArticle(def.DisplayName)
		}
	case bounties.IssuerNPC:
		id, _ := strconv.Atoi(i.Id)
		if spec := mobs.GetMobSpec(mobs.MobId(id)); spec != nil {
			return spec.Character.Name
		}
	case bounties.IssuerQuest:
		return `a quest`
	}
	return ``
}

// bountyFromFaction reports whether i is the faction filter names, by its id
// or by the name the screens show, with or without its article.
func bountyFromFaction(i bounties.Issuer, filter string) bool {
	if i.Type != bounties.IssuerFaction {
		return false
	}
	if i.Id == filter {
		return true
	}
	def := factions.GetDefinition(i.Id)
	return def != nil && strings.EqualFold(items.NameWithoutArticle(def.DisplayName), items.NameWithoutArticle(filter))
}

// offlineCharacterName is the character name of a player who is not here,
// read from their save; empty when there is none. Never the account name,
// which is what they log in with.
func offlineCharacterName(userId int) string {
	idx := users.NewUserIndex()
	if !idx.Exists() {
		return ``
	}
	account, ok := idx.FindByUserId(int64(userId))
	if !ok {
		return ``
	}
	u, err := users.LoadUser(account, true)
	if err != nil || u == nil || u.Character == nil {
		return ``
	}
	return u.Character.Name
}
```

- [ ] **Step 4: use them** in `admin.bounty.go`:

```diff
+++ internal/usercommands/admin.bounty.go
@@ -2,6 +2,7 @@ package usercommands
 
 import (
 	"fmt"
+	"slices"
 	"sort"
 	"strconv"
 	"strings"
@@ -89,49 +90,56 @@ func bountyUserUsage(user *users.UserRecord) {
 			"  bounty list [filter]\r\n"+
 			"  bounty show <id>\r\n"+
 			"\r\n"+
-			"Filter: mob, player, or a faction name (e.g. thornwall_guards)\r\n",
+			"Filter: mob, player, or a faction name (e.g. Thornwall Guards)\r\n",
 	)
 }
 
 func bountyAdminList(args []string, user *users.UserRecord) (bool, error) {
-	includeNonOpen := false
-	filterStr := ""
+	staffTable := false // --all: every row, with ids and rounds, for staff
+	var words []string
 	for _, a := range args {
 		if a == "--all" {
-			includeNonOpen = true
+			staffTable = user.HasRolePermission("bounty", true)
 			continue
 		}
-		if filterStr == "" && !strings.HasPrefix(a, "--") {
-			filterStr = strings.ToLower(a)
+		if !strings.HasPrefix(a, "--") {
+			words = append(words, a)
 		}
 	}
+	// mob or player first, then a faction, by id or name; either may stand
+	// alone.
+	kind := ``
+	if len(words) > 0 && (strings.EqualFold(words[0], `mob`) || strings.EqualFold(words[0], `player`)) {
+		kind, words = strings.ToLower(words[0]), words[1:]
+	}
+	faction := strings.ToLower(strings.Join(words, " "))
 	var rows []*bounties.Bounty
-	if includeNonOpen {
+	if staffTable {
 		rows = bounties.AllRows()
 	} else {
 		rows = bounties.AllOpen()
 	}
-	if filterStr != "" {
-		filtered := make([]*bounties.Bounty, 0, len(rows))
-		for _, r := range rows {
-			switch filterStr {
-			case "mob", "player":
-				if string(r.Target.Type) == filterStr {
-					filtered = append(filtered, r)
-				}
-			default:
-				if r.Issuer.Type == bounties.IssuerFaction && r.Issuer.Id == filterStr {
-					filtered = append(filtered, r)
-				}
-			}
+	rows = slices.DeleteFunc(slices.Clone(rows), func(r *bounties.Bounty) bool {
+		return (kind != `` && string(r.Target.Type) != kind) || (faction != `` && !bountyFromFaction(r.Issuer, faction))
+	})
+	if len(rows) == 0 {
+		none := `There are no open bounties.`
+		if kind != `` || faction != `` {
+			none = `No bounties match that. Try mob, player, or a faction's full name.`
 		}
-		rows = filtered
+		user.SendText(messaging.CategorySystem, none)
+		return true, nil
 	}
-	if len(rows) == 0 {
-		user.SendText(messaging.CategorySystem, "No bounties.\r\n")
+	sort.Slice(rows, func(i, j int) bool {
+		if rows[i].GoldReward != rows[j].GoldReward {
+			return rows[i].GoldReward > rows[j].GoldReward
+		}
+		return rows[i].Id < rows[j].Id
+	})
+	if !staffTable {
+		user.SendText(messaging.CategoryScreen, bountyListScreen(rows, min(user.WrapWidth(), users.MaxAutoWrapWidth)))
 		return true, nil
 	}
-	sort.Slice(rows, func(i, j int) bool { return rows[i].GoldReward > rows[j].GoldReward })
 
 	var b strings.Builder
 	fmt.Fprintf(&b, "bounty list (%d):\r\n\r\n", len(rows))
@@ -159,7 +167,7 @@ func bountyAdminShow(args []string, user *users.UserRecord) (bool, error) {
 		}
 		return true, nil
 	}
-	id, err := strconv.Atoi(args[0])
+	id, err := bountyId(args[0])
 	if err != nil {
 		user.SendText(messaging.CategoryRefusal, fmt.Sprintf("Bad bounty id %q\r\n", args[0]))
 		return true, nil
@@ -169,6 +177,10 @@ func bountyAdminShow(args []string, user *users.UserRecord) (bool, error) {
 		user.SendText(messaging.CategoryRefusal, fmt.Sprintf("No bounty with id %d\r\n", id))
 		return true, nil
 	}
+	if !user.HasRolePermission("bounty", true) {
+		user.SendText(messaging.CategoryScreen, bountyShowScreen(b, min(user.WrapWidth(), users.MaxAutoWrapWidth)))
+		return true, nil
+	}
 	var sb strings.Builder
 	fmt.Fprintf(&sb, "Bounty #%d (%s)\r\n", b.Id, b.Status)
 	fmt.Fprintf(&sb, "  Issuer:    %s:%s\r\n", b.Issuer.Type, b.Issuer.Id)
@@ -253,7 +265,7 @@ func bountyAdminWithdraw(args []string, user *users.UserRecord) (bool, error) {
 		bountyAdminUsage(user)
 		return true, nil
 	}
-	id, err := strconv.Atoi(args[0])
+	id, err := bountyId(args[0])
 	if err != nil {
 		user.SendText(messaging.CategoryAdmin, fmt.Sprintf("Bad bounty id %q\r\n", args[0]))
 		return true, nil
@@ -263,6 +275,9 @@ func bountyAdminWithdraw(args []string, user *users.UserRecord) (bool, error) {
 	return true, nil
 }
 
+// bountyId reads a bounty's number as the screens write it ("#42") or bare.
+func bountyId(s string) (int, error) { return strconv.Atoi(strings.TrimPrefix(s, `#`)) }
+
 func bountyAdminPrune(user *users.UserRecord) (bool, error) {
 	count := bounties.PruneExpired()
 	user.SendText(messaging.CategoryAdmin, fmt.Sprintf("Pruned %d expired bounty rows.\r\n", count))
```

- [ ] **Step 5: the help page:**

```diff
+++ _datafiles/world/dogmud/templates/help/bounty.template
@@ -8,12 +8,13 @@ reputation with the issuing faction.
 
   <ansi fg="command">bounty list</ansi> [<ansi fg="yellow">filter</ansi>]
 
-    List open bounties. Optional filter:
+    List open bounties. Optional filter (a faction can follow mob
+    or player):
 ::rows
       <ansi fg="yellow">mob</ansi>                 only bounties on creatures
       <ansi fg="yellow">player</ansi>              only bounties on players
-      <ansi fg="yellow"><faction-slug></ansi>       only bounties from that faction
-                           e.g. <ansi fg="command">bounty list thornwall_guards</ansi>
+      <ansi fg="yellow">a faction</ansi>           only bounties from that faction
+                          e.g. <ansi fg="command">bounty list thornwall guards</ansi>
 ::
 
   <ansi fg="command">bounty show</ansi> <ansi fg="yellow"><id></ansi>
@@ -25,7 +26,7 @@ reputation with the issuing faction.
 ::keep
   <ansi fg="command">bounty list</ansi>
   <ansi fg="command">bounty list mob</ansi>
-  <ansi fg="command">bounty list thornwall_guards</ansi>
+  <ansi fg="command">bounty list thornwall guards</ansi>
   <ansi fg="command">bounty show 3</ansi>
 ::
 
```

- [ ] **Step 6:** `go test ./internal/usercommands ./internal/guards`. Expected: ok. Commit: `feat(bounty): the bounty screens read in words and fit a phone (#779)`.

## Task 3: the leaderboard's first count

- [ ] **Step 1: write the failing test**, `modules/leaderboards/leaderboards_test.go`:

```go
package leaderboards

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/plugins"
	"github.com/stretchr/testify/require"
)

// The first round counts before anyone has opened a board: the boards must
// already have room, or they stay empty until the next count.
func TestFirstCount_HasRoomForNames(t *testing.T) {
	mudlog.SetupLogger(nil, "", "", false)
	l := &LeaderboardModule{plug: plugins.New(`leaderboards-test`, `1.0`)}
	l.newRoundHandler(events.NewRound{})
	require.NotEmpty(t, l.LB_Power.Top)
	require.NotEmpty(t, l.LB_Achievements.Top)
}
```

- [ ] **Step 2:** run `go test ./modules/leaderboards`. Expected: FAIL, the boards have no room.

- [ ] **Step 3: the fix:**

```diff
+++ modules/leaderboards/leaderboards.go
@@ -191,6 +191,7 @@ func (l *LeaderboardModule) RefreshConfig() {
 func (l *LeaderboardModule) Update() {
 	start := time.Now()
 
+	l.RefreshConfig() // the first count runs before any board was read: without it the boards hold nobody
 	l.Reset(l.LBSize)
 
 	userCount := 0
```

- [ ] **Step 4:** run it again. Expected: ok. Commit: `fix(leaderboards): the first count has room for names (#779)`.

## Task 4: prove the tests can fail

Make each change by an overlay, run the tests, and see one fail. Undo nothing in the tree.

- [ ] Leaderboard always offered; the Bounties button sends bare `bounty`; a label too long for its cell; Character under another key
- [ ] A player gets the staff `bounty show`; the list keeps the old table; `--all` opens the table to a player
- [ ] An offline player's account name shown; a faction's id left in a reason; a lost target's id shown; "the The Warren"
- [ ] Lines nine columns too wide; an expiring bounty called standing; the filter takes ids only; the filter ignores mob and player
- [ ] A bounty's ending never shown; `#42` refused; a lost faction's id shown; the order reversed; the leaderboard's fix removed

## Task 5: docs

- [ ] Patch notes, `docs/README.md`, `internal/usercommands/context.md` and the spec (the split, Leaderboard for Achievements, quest gear option A for 3b-2c, two rows in 6a):

```diff
+++ docs/PATCH_NOTES.md
@@ -1,5 +1,16 @@
 # DOGMud Patch Notes
 
+## 2026-12-19 (touch and bounties)
+
+- On the touch controls, More now has Character: your status, skills,
+  cooldowns, mutations and kill stats, the open bounties and the leaderboard.
+- bounty list and bounty show read in plain words and fit a phone. They say
+  who pays, what you earn, and whether the bounty stands or will run out.
+- You can list one faction's bounties by its name: bounty list thornwall
+  guards. Put mob or player first to narrow it further.
+- bounty show takes the number with or without its #.
+- The leaderboard is no longer empty for the first minutes of a new server.
+
 ## 2026-12-19 (party)
 
 - On the touch controls, More now has Party, and the party buttons moved
+++ docs/README.md
@@ -549,6 +549,8 @@ than reading an old result:
 | [`roadmaps/touch-arc-mocks/s21-people.html`](roadmaps/touch-arc-mocks/s21-people.html) | The People menu's drawing on the S21, upright and sideways (owner approved 2026-12-18) |
 | [`superpowers/plans/2026-12-18-touch-command-bar-3b1c3-party.md`](superpowers/plans/2026-12-18-touch-command-bar-3b1c3-party.md) | Touch arc plan 3b-1c-3 (#779), More > Party: every party button, the leader's Kick, Promote, Loot and Disband, Split gold, `party disband` asking first, and the party commands that wait for a fight to end. Approved 2026-12-18 and 2026-12-19 |
 | [`roadmaps/touch-arc-mocks/s21-party.html`](roadmaps/touch-arc-mocks/s21-party.html) | The Party menu's drawing on the S21, upright and sideways (owner approved 2026-12-18) |
+| [`superpowers/plans/2026-12-19-touch-command-bar-3b2a-character.md`](superpowers/plans/2026-12-19-touch-command-bar-3b2a-character.md) | Touch arc plan 3b-2a (#779), More > Character: one button per screen of your own, plus the leaderboard, and the bounty screens redrawn in words |
+| [`roadmaps/touch-arc-mocks/s21-character.html`](roadmaps/touch-arc-mocks/s21-character.html) | The Character menu's drawing on the S21, upright and sideways |
 | [`superpowers/plans/completed/2026-12-18-follow-unification-f3c-sensed-shadower.md`](superpowers/plans/completed/2026-12-18-follow-unification-f3c-sensed-shadower.md) | Follow unification plan F3c (finishes F3): the sensed-shadower record (saved for players, memory for mobs), Followers off shakes off a sensed shadower and refuses a new `shadow`, the unsensed shadower's one-room catch-up, the forced sense seam |
 | [`superpowers/plans/completed/2026-11-27-touch-command-bar-3a1-server.md`](superpowers/plans/completed/2026-11-27-touch-command-bar-3a1-server.md) | Touch arc plan 3a-1 (#779), the server groundwork for spec 3 in 16 tasks: corpse serials, `actions.VisibleHere`, the deck report in `Client.Display`, presses skip player aliases, `internal/buttons` for every id kind with providers, state and levels, the `Char.Buttons` watcher and the Open and Press handlers, the coverage table and guards 1, 2, 4, 5, 6 and 9; nothing a player sees |
 | [`superpowers/plans/completed/2026-11-28-touch-command-bar-3a2-interact-client.md`](superpowers/plans/completed/2026-11-28-touch-command-bar-3a2-interact-client.md) | Touch arc plan 3a-2 (#779, merged #975 2026-11-30), the first command bar slice a player sees, in 22 tasks: long-press items, the screen reader fold, press-time holds and labels fitted to the cell in `internal/buttons`; one perceived count for duplicate names; Sly Tam's cellar, Old Mabbot's shorter wander and the one-merchant-a-room guard (owner ruling R23); the Interact provider in `internal/usercommands` (look, talk, consider, search, get, loot, corpse, container, open, give, shop, bank, storage, craft, forage, steal, plant), hidden asleep (R22); guards 1, 4, 5, 6, 7 and 9 on the real provider; the web client's deck report, protocol state, server cells and paging, the 5x3 sideways column, long press; Malia's S21 check |
+++ docs/superpowers/specs/2026-12-09-touch-3b-more-items-design.md
@@ -17,8 +17,9 @@ Malia's device check (owner 2026-12-09: "One spec, multiple plans").
   who's online), Stealth (sneak, shadow, hood) and Help (hint, help, tutorial). Anyone
   with an active quest gets Hint as a shortcut. Holding Look offers Scout (was Look around, owner 2026-12-12): Scan and
   Track.
-- **Plan 3b-2:** More gains Character (status, skills, cooldowns, mutations, achievements,
-  kill stats, bounties). **Items** takes the empty Target cell on the deck itself:
+- **Plan 3b-2** (three plans since 2026-12-19: 3b-2a Character, 3b-2b item groundwork,
+  3b-2c Items)**:** More gains Character (status, skills, cooldowns, mutations, kill stats,
+  bounties, leaderboard). **Items** takes the empty Target cell on the deck itself:
   everything worn and carried, bandolier and component bag included, in one list, each
   with what can be done to it where it is.
 - **Plan 3b-3:** on a tablet, More's six groups come up to the top row in a fixed order;
@@ -281,8 +282,10 @@ differ):
 
 ### 3.1 The groups
 
-- **Character:** Status, Skills, Cooldowns, Mutations, Achievements, Kill stats, Bounties.
-  Each tap runs its screen.
+- **Character:** Status, Skills, Cooldowns, Mutations, Kill stats, Bounties, Leaderboard.
+  Each tap runs its screen. Achievements has no button (owner 2026-12-19: "Why not just
+  leave this command off? Do we have a command to show the leaderboard? That would work
+  better anyways"); `achievements` stays typed.
 - **Items has its own cell** (owner 2026-12-09, option A): the Target role's cell (F17a;
   upright row 1 column 5, sideways row 3 column 2) becomes Items, "given away without a
   layout change" as spec 3 planned. The role is renamed for what it holds; Items is not
@@ -366,6 +369,10 @@ command stages). Otherwise it is dim. This applies to Attack's Throw as built to
 today is "never dim for want of a target" (`touch_attack.go:330`). One helper says whether
 a throw can land; Attack's Throw and Items' Throw both call it.
 
+**Quest gear in Items** (owner 2026-12-19, option A): Drop, Stash and Salvage are left off
+a quest-given item's actions on the deck, since it fades when it leaves you. The typed
+commands are unchanged. Asking Yes or No first instead stays possible later.
+
 ### 3.3 Coverage
 
 O24's rows move from `panel: "4b"` to Items: drop, equip, remove, use, read, stash,
@@ -450,6 +457,8 @@ do our due diligence."
 | party disband asks first | It acted at once | It asks Yes or No; No or Enter keeps the party; typed and on the buttons alike (owner 2026-12-18) | 3b-1c-3 |
 | party kick, promote, loot (a change) and disband while anyone in the party fights | Allowed | Refused, typed or tapped (owner 2026-12-19: "while anyone is fighting") | 3b-1c-3 |
 | party leave during your own fight | Allowed | Refused, typed or tapped (owner 2026-12-19) | 3b-1c-3 |
+| `bounty list` and `bounty show` | A table about 100 columns wide, with ids and round numbers | A block per bounty in words, at every width (owner 2026-12-19, "1A"). Staff keep the table as `bounty list --all` and their own `bounty show` | 3b-2a |
+| `bounty list <faction>` | The faction's id only | Its id or its name | 3b-2a |
 
 Everything else in this spec adds buttons that send the typed commands as they are; no
 other command's own behaviour changes.
+++ internal/usercommands/context.md
@@ -1725,13 +1725,16 @@ in front of it: it rolls once and can spring the trap, where Pick lock opens
 its own mini-game first. `groupRules` in `touch_rollup_test.go` names every
 menu that may be marked, with its reason; a new mark goes there first.
 
-### More and Hint (`touch_more.go`, `touch_hint.go`, plan 3b-1a; `touch_recover.go`, `touch_companions.go`, plan 3b-1b; `touch_people.go`, `touch_party.go`, plans 3b-1c-2 and 3b-1c-3)
+### More and Hint (`touch_more.go`, `touch_hint.go`, plan 3b-1a; `touch_recover.go`, `touch_companions.go`, plan 3b-1b; `touch_people.go`, `touch_party.go`, plans 3b-1c-2 and 3b-1c-3; `touch_character.go`, plan 3b-2a)
 
 `moreProvider` fills the `buttons.RoleMore` role; its face always opens
 More's level and reads nothing. `moreTop` is More's level in deck order
 (plan 3b-1a amendment M2): `moreEntry` rows with their `verbs`, button and
 level, where an entry with `group` set is a group (its `label`, opening a
 level of its own entries, shown while one of them is). Built here:
+Character (`touch_character.go`: one `personAct` per screen of the player's
+own, always shown; `leaderboard` only while its module registered the
+command, `leaderboardRuns`, and never in a fight, as typed),
 Companions (`touch_companions.go`: `companionsItem` while the player has a
 companion; `companionsLevel` lists one button per companion in list order,
 twins numbered " #N", each line naming it by `companionRef` (the name or
```

- [ ] Commit: `docs(touch): Character and the bounty screens (#779)`.

## Task 6: checks and shipping

- [ ] `gofmt -l internal/ modules/` prints nothing; `go build ./...`; `go vet ./...`; `bash tools/lint.sh` says 0 issues; `go test ./...` exits 0
- [ ] The isolated boot check reaches `Server Ready` with no panic
- [ ] Skeptics review of the finished work, its findings checked against source, the run logged in its field-feedback file
- [ ] The phone page upright and sideways: every Character button, awake, in a fight, and asleep (sleep again before each tap, as a tap wakes you)
- [ ] Sanity check from spec 6a: this plan touches no item command, so `inventory`'s golden test alone
- [ ] The owner's hands-on, below, before the merge
- [ ] PR to `pruuk/DOGMud` ("Part of #779"), green checks, merge, comment on #779

## Hands-on steps (phone, ordinary play)

1. Tap More, then Character. Tap each button. Each shows its screen, and nothing runs off the side.
2. Tap Bounties. Read who pays and how much. Type `bounty show 14`.
3. Type `bounty list thornwall guards`. Only their bounties are listed.
4. Start a fight and open Character. Leaderboard is gone; the rest still work.
5. Sleep, then open More. Character is there with all seven. Tap Status: you wake, then see it.
6. Turn the phone sideways and open Character again.
