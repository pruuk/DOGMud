# Quest actions done early, plan 2: the other quests opt in

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Status:** draft, awaiting the owner's approval. Reviewed once by skeptics (CAR, 2026-12-09). The findings taken are folded in; the ones pushed back are listed at the end.

**Goal:** Twelve Pothole Coulee quests remember an action done before its step and count it when the step opens, as quest 28 does since plan 1 (#1028).

**Architecture:** Content on top of plan 1's engine, plus two code changes. (1) Ruling 3 says an `early_line` is said *instead of* the step's own line; plan 1 built it as said *before* it (`early.go:150-157`, pinned by `early_test.go:221`). No shipped quest uses `early_line` yet, so no player has seen that. Task 1 corrects it. (2) A questloop rule refuses an opted-in trigger that waits on a step a behaviour tree grants, since a tree grant runs no step start. Tasks 4 to 7 opt in 21 triggers, reword four lines, and test each quest against its shipped YAML.

**Tech stack:** Go (`internal/questengine`, `internal/questloop`), quest YAML, the playtest harness.

**Spec:** `docs/superpowers/specs/2026-12-09-quest-early-actions-design.md`, section "Plan 2". Plan 1: `docs/superpowers/plans/2026-12-09-quest-early-actions-plan-1.md`.

---

## Facts verified against source

Read from master at `2d6a0dcfc` (#1028 merged) on 2026-12-09.

| Fact | Where |
|---|---|
| `fireOneEarly` says `early_line` through `onFire`, then `fire` runs every action, `actor` lines included; the actor line is skipped only by `lookedThisTurn` | `internal/questengine/early.go:150-157` |
| `TestEarly_EarlyLineIsSaid` pins the plan 1 order `{"Spike lands.", "You already tripped it.", "Down it goes."}` ("Down it goes." is the trip trigger's own actor line) | `internal/questengine/early_test.go:214-222` |
| `executeActions` skips the `actor` text of the trigger named by `guard.skipActorOf` and keeps the rest of the action | `internal/questengine/engine.go:512-517` |
| `sayActor` narrates `textutil.Pool(line)` | `internal/questengine/stepstart.go:5`, `:10-12` |
| Docs that say `early_line` comes before the trigger's own lines | `internal/quests/context.md:299`, `:343-345`; both `dogmud-authoring-quests/SKILL.md` copies; `internal/questengine/context.md:280`, `:289`; the spec's YAML section |
| Ruling 3 (spec, "Owner rulings"): "The step's own line plays, unless the quest writer gives the trigger an 'already done' line" | spec |
| Spec Plan 2 acceptance still says "Hands-on test before merge" | spec `:316` |
| Loader rules: events `command`, `command_issued`, `look_at`, `search_at`, `mob_death`; one own-quest grant; `has`/`missing` only; actions `grant`, `actor`, `npc_say`; no `count`; no branched step; an `end` step; one opted-in trigger per step; a `has` naming only the first step (or none) is refused | `internal/quests/early.go` (`validateEarly`) |
| A plain equip trigger is counted at its step start when the item is on the body | `internal/quests/triggers.go:71` (`PlainEquip`); `internal/questengine/held.go:39-59` |
| `search` asks `WouldFire`; a closed step says "You find nothing of interest." | `internal/usercommands/skill.search.go:112-114` |
| A behaviour tree's `grant_quest` gives the token itself and queues `QuestUpdate{PreGranted: true}`; `HandleQuestUpdate` notifies `quest_granted` only when its own `GiveQuestToken` was fresh, so a tree grant runs no step start | `internal/behaviortree/actions_quest.go` (`actGrantQuest`); `internal/hooks/Quest_HandleQuestUpdate.go:110-114`, `:145-157` |
| An item questtoken goes through `QuestUpdate` without `PreGranted`, so it runs a step start | `internal/hooks/ItemOwnership_CheckItemQuests.go:30-33` |
| questloop indexes every grant, tree and item grants included (`World.External`; `ExternalGrant{Where, Token, MobId, ItemId}`, `ItemId` 0 for a tree); `Validate` runs each rule per quest; boot refuses any finding | `internal/questloop/ways.go:27-45`; `grants.go:37-77`; `questloop.go:62-81`; `main_quests.go:82-105` |
| A rule and its test: `ruleTalkOnQuest(q, g)`, `Finding{Rule, QuestId, Where, Msg}`, `triggerWheres(q)`, tested on `goodWorld()` (quest 53) | `internal/questloop/rule_talk.go`; `rule_talk_test.go`; `grants.go:79-99`; `questloop_test.go:15` |
| The shipped-quest walk: `repoFile`, `loadQuest28`, `orderedPlayer` (step order, hard-coded `"28"`), `orderedCtx.GrantQuest`, `newQuest28Walk` | `internal/questengine/quest28_teaching_steps_test.go:25-111` |
| `earlyOrdered`, `newQuest28EarlyWalk`, `lastSay`; quest 28's opt-in count pinned at 16 | `internal/questengine/early_quest28_test.go:11-30`, `:149` |
| The mock records each narrated actor line in `sentTexts` | `internal/questengine/actions_test.go:68-72` |
| Field names: `TriggerDef.{Event, Room, Mob, Item, Command, Noun, CountsEarly, EarlyLine, Conditions.Has, Actions}`, `ActionDef.{Grant, SendText}`; `EventDetails.{RoomId, MobId, Command, QuestToken, TargetKind, Topic}`; questengine aliases `QuestDef`, `TriggerDef`, `ActionDef` to `quests` | `internal/quests/triggers.go:17-41`, `:152-153`, `:172-178`; `internal/questengine/types.go:11-16`, `:40-50` |
| Playtest goals carry `ephemeral: profile, start_room, overlays.set_quest_tokens` | `internal/playtestprofiles/types.go:65-85` |
| Pre-push SOP step 3: a dated, player-facing `docs/PATCH_NOTES.md` entry | `AGENTS.md:100` |
| No shipped quest besides 28 has `counts_early` or `early_line` | `grep -rn counts_early _datafiles` |

The quest triggers this plan reads (line = the trigger's `- event:` line; filters and grants read with `grep`):

| Quest | Trigger | Line | `has` | Grants | Opening events of the step before |
|---|---|---|---|---|---|
| 31 | `command list` room 5207 | `31-find_your_footing.yaml:81` | `31-school` | `31-list` | `room_enter 5213` (:65) |
| 31 | `command equip` item 20008 | `:112` | `31-shop` | `31-equip` | |
| 32 | `command equip` item 10043 | `32-first_blood.yaml:148` | `32-met` | `32-wield` | `topic_heard` mob 9108 `drill_arrive` (:135); `quest_granted` in room 5227 (:123) |
| 32 | `command consider` (no mob filter) | `:162` | `32-wield` | `32-sized_up` | |
| 32 | `mob_death 9109` | `:172` | `32-sized_up` | `32-strike` | |
| 32 | `command kick` (no mob filter) | `:185` | `32-strike` | `32-special` | |
| 32 | `command trip` | `:196` | `32-strike` | `32-special` | |
| 32 | `command combatverbosity` | `:209` | `32-special` | `32-verbosity` | |
| 33 | `mob_death 9110` too soon | `33-hold_the_wash.yaml:100` | `33-start`, missing `33-met` | nothing | |
| 33 | `mob_death 9110` | `:113` | `33-met` | `33-scout` | `topic_heard` mob 9112 `wash_arrive` (:85) |
| 33 | `mob_death 9111` too soon | `:128` | `33-start`, missing `33-scout` | nothing | |
| 33 | `mob_death 9111` | `:139` | `33-scout` | `33-squatter` | |
| 36 | `mob_death 9118` | `36-pick_the_vein.yaml:113` | `36-met` | `36-scavenger` | `topic_heard` mob 9117 `vein_arrive` (:100) |
| 36 | `mob_death 9119` | `:125` | `36-scavenger` | `36-lurker` | |
| 36 | `command forage` room 5250 | `:139` | `36-lurker` | `36-ore` | |
| 36 | `command forage` room 5252 | `:153` | `36-lurker` | `36-ore` | |
| 39 | `mob_death 9130` | `39-wade_the_marsh.yaml:117` | `39-met` | `39-leech` | `topic_heard` mob 9129 `marsh_arrive` (:104) |
| 39 | `command throw` target mob | `:131` | `39-leech` | `39-throw` | |
| 39 | `command forage` room 5270 | `:148` | `39-throw` | `39-forage` | |
| 39 | `command forage` room 5273 | `:160` | `39-throw` | `39-forage` | |
| 41 | `command track` room 5284 | `41-first_sign.yaml:115` | `41-met` | `41-track` | `topic_heard` mob 9136 `sign_arrive` (:102); `quest_granted` in room 5283 (:89) |
| 41 | `command forage` room 5284 | `:129` | `41-track` | `41-forage` | |
| 41 | `command forage` room 5285 | `:141` | `41-track` | `41-forage` | |
| 44 | `command cast` room 5305 mob 9146 | `44-first_casting.yaml:109` | `44-met` | `44-cast` | `topic_heard` mob 9144 `cast_lesson` (:99); `quest_granted` in room 5303 (:89) |
| 47 | `command help` | `47-first_words.yaml:99` | `47-met` | `47-help` | `topic_heard` mob 9153 `words_lesson` (:88); `quest_granted` in room 5324 (:78) |
| 48 | `command taunt` room 5335 mob 9158 | `48-the_standing_stones.yaml:88` | `48-met` | `48-taunt` | `topic_heard` mob 9157 `stones_meet` (:77) |
| 49 | `command search` room 5343 | `49-the_old_shrine.yaml:103` | `49-met` | | |
| 53 | `mob_death 9110` | `53-cull_the_wash.yaml:61` | `53-start` only | `53-firstkill` | |
| 53 | `mob_death 9111` | `:73` | `53-firstkill` | `53-culled` | |
| 56 | `mob_death 9139` | `56-running_game.yaml:62` | `56-start` only | `56-hunt` | |
| 56 | `command forage` room 5284 | `:73` | `56-hunt` | `56-foraged` | |
| 61 | `mob_death 9173` | `61-hedgerow_toll.yaml:67` | `61-start` only | `61-bandit` | |
| 61 | `mob_death 9178` | `:81` | `61-bandit` | `61-reach` | |
| 61 | `mob_death 9178` too soon | `:94` | `61-start`, missing `61-bandit` | nothing | |
| 98 | `command equip` item 20097 | `98-first_light.yaml:125` | `98-lantern` | | |
| 98 | `command hood` item 20097 room 5256 | `:150` | `98-drift` | | |

## What opts in, and why ordering is not the point there

Ruling 1: opt in "the kill chains and the ones where ordering isn't the point". Each trigger below names a task, not a story beat that must follow the last one. After Task 1 the early line is said instead of the trigger's actor line. "Own line" means the actor line reads right late, so there is no early line.

A line that ends at a hand-in says "Tell <NPC>: type talk <npc>" with no travel, because the burst often plays while the player stands in front of that NPC (their arrive topic opened the step).

| Quest, trigger | Why order is not the point | Line the player reads when it counts early |
|---|---|---|
| 31 `list` :81 | Looking over Onna's wares before the school changes nothing | "You already looked over Onna's wares. Next, buy a cotton shirt at Coulee Provisions: type buy cotton shirt." |
| 32 `consider` :162 | Sizing up the dummy before the cudgel is in hand is the same lesson | Own line |
| 32 `mob_death 9109` :172 | The dummy fight before the consider still teaches the fight (Malia's pattern) | "You already beat the training dummy. When a new one stands up in the yard, type kick dummy." |
| 32 `kick` :185 | A kick in the dummy fight is the special move | "Your kick in the fight counts as the special move. Now choose how much combat detail you see: type set combatverbosity and a level: full, medium or light." |
| 32 `combatverbosity` :209 | A setting, chosen whenever | Own line |
| 33 `mob_death 9110` :113 | The way to Garve runs through the scout's room (the quest's own comment, :97) | "You already took down a scout, and Garve counts it. Next is the squatter, in the Cracked Cistern just east of Squatter's Hollow. In the cistern, type attack squatter." |
| 33 `mob_death 9111` :139 | Kill chain | "You already took down the squatter too, and Garve counts it. Tell Garve: type talk garve." |
| 36 `mob_death 9118` :113 | Kill chain | "You already put down a scree scavenger, and Ovell counts it. Next is the talus lurker. In the Ore Pocket, type attack lurker." |
| 36 `mob_death 9119` :125 | Kill chain | "You already put down a talus lurker too. Now work the vein: in the Ore Pocket or on the Scree Field, type forage." |
| 36 `forage` room 5250 :139 | Working the vein before the slope is clear is still working it | "Your forage on the Scree Field counts. Tell Ovell: type talk ovell." |
| 39 `mob_death 9130` :117 | Kill step | "You already put down a marsh leech. Now the firebomb: with a creature in the room, type throw firebomb." |
| 39 `throw` :131 | The throw teaches the throw, whenever it lands. The line names no item: a flashbang or toxic flask throw counts too (code review A-006) | "Your throw counts. A thrown firebomb, a cast spell and a special move share one cooldown. Next, on the Sunken Path or at the Black Pool, type forage." |
| 39 `forage` room 5270 :148 | Foraging the marsh is the same lesson at any point | "Your forage on the Sunken Path counts. Tell Falv: type talk falv." |
| 41 `track` :115 | Reading the hare's trail before Tarn's talk is the same lesson | "Your tracking on the Open Steppe counts. Next, on the Open Steppe, type forage." |
| 41 `forage` room 5284 :129 | Same | "Your forage on the Open Steppe counts too. Tell Scout Tarn: type talk tarn." |
| 44 `cast` :109 | Casting at the mote before Grieve's talk is the same lesson | "Your spell at the practice mote counts. Tell Grieve: type talk grieve." |
| 47 `help` :99 | "help works anywhere" is the lesson itself | "You already found the in-game help, your long-term reference. Tell Elder Wenna: type talk wenna." |
| 48 `taunt` :88 | Facing Garrow down before Hale asks is still facing him down | "You already put your hard word on Garrow on the green. Tell Hale: type talk hale." |
| 53 `mob_death 9111` :73 | Kill chain (repeatable) | "You already took down a squatter, and Garve counts it. Go back to Garve in Squatter's Hollow and type talk garve for your pay." |
| 56 `forage` :73 | Foraging before the pronghorn falls is the same run | "Your forage on the Open Steppe counts too. Go back to Delk and type talk delk." |
| 61 `mob_death 9178` :81 | Kill chain | "You already put the Reach-Touched down, and Pemberton counts it. Carry the word back to her at the Lake & Ladle: type talk pemberton." |

That is 21 triggers in 12 quests. 53, 56 and 61 keep travel wording because their burst opens on a kill in the field.

**Reworded** (spec, "What the player sees": a kill that comes too soon promises it will count):

| Trigger | New actor line | Why it is true in every order |
|---|---|---|
| 33 too-soon scout :100 | "Garve will count that scout once he gives you the job. Find him first: Squatter's Hollow is south of the Lower Wash. Type talk garve there." | It fires only while `33-met` is missing |
| 33 too-soon squatter :128 | "Garve will count that squatter when his job reaches it." | It names no blocker, so it holds whether the job or the scout is missing. (Owner, 2026-12-09, approved dropping "Type hint to see what comes next": a bare `hint` answers for the followed quest) |
| 61 too-soon Reach-Touched :94 | "The Reach-Touched shudders, goes still, and is just a body on the stones. Pemberton will count it once the hedgerow bandit in the reeds at the Mire Cutoff is down too." | It fires only while `61-bandit` is missing |
| 61 hedgerow bandit :67 (cannot opt in) | "The hedgerow bandit folds into the ditch he ambushed from and does not get up. One of the road's two is done. If the Reach-Touched in the Empty Reach to the north still stands, it is next." | The pointer is conditional, so it holds when the Reach-Touched is already dead and counted by the next line (owner approved, 2026-12-09) |

**Considered and left out:**

| Trigger | Why not |
|---|---|
| 31 `equip` :112, 32 `equip` :148, 98 `equip` :125 | These are plain equips, and the held check already counts a worn item at the step start (#986) |
| 32 `trip` :196 | One opted-in trigger per step. `kick` opts in, since it is the one Vorn's hint teaches |
| 36 `forage` 5252 :153, 39 `forage` 5273 :160, 41 `forage` 5285 :141 | One per step. The room named in the step's `destination` opts in |
| 49 `search` :103 | A search while the step is closed already says "You find nothing of interest." (`skill.search.go:112`), so a disc found later would contradict it |
| 53 scout :61, 56 pronghorn :62, 61 hedgerow bandit :67 | Their `has` names only the first step, so they are open whenever the quest is held. The loader refuses them |
| 98 `hood` :150 | The drift step opens on entering the drift with the lantern worn. Only a hood inside the drift could come early, and "The dark closes in" would read wrong on re-entry |

---

## Task 1: `early_line` is said instead of the step's actor line (ruling 3)

**Files:**
- Modify: `internal/questengine/early.go:150-152`
- Modify: `internal/questengine/early_test.go:214-222` (the plan 1 test that pins the old order)
- Modify docs: every `early_line` mention that says it comes before the trigger's lines. Find them with `grep -n early_line internal/quests/context.md internal/questengine/context.md .claude/skills/dogmud-authoring-quests/SKILL.md .agents/skills/dogmud-authoring-quests/SKILL.md docs/superpowers/specs/2026-12-09-quest-early-actions-design.md`. On master the hits include `quests/context.md:299` and `:343-345`.

- [ ] **Step 1: Change the pinned test to ruling 3**

In `early_test.go`, replace the test at :214-222 with:

```go
// early_line is said instead of the trigger's own actor line (ruling 3);
// the trigger's grant still lands.
func TestEarly_EarlyLineIsSaidInsteadOfTheActorLine(t *testing.T) {
	e := earlyEngine(earlyQuest700(func(q *QuestDef) { q.Triggers[1].EarlyLine = "You already tripped it." }))
	p := newEarlyPlayer()
	ctx := newFullMockActionContext(1, p.fullMockPlayer)
	doCommand(e, p, ctx, "trip")
	doCommand(e, p, ctx, "spike")
	assert.Equal(t, []string{"Spike lands.", "You already tripped it."}, ctx.sentTexts)
	assert.True(t, p.HasQuest("700-tripped"))
}
```

- [ ] **Step 2: Run it and see it fail**

Run: `go test ./internal/questengine/ -run TestEarly_EarlyLineIsSaidInsteadOfTheActorLine -count=1`
Expected: FAIL, because `sentTexts` ends with "Down it goes.".

- [ ] **Step 3: Leave the actor line out when an early line is given**

In `fireOneEarly` (`early.go:150-152`), replace

```go
		if lookedThisTurn(t, rec) {
			guard.skipActorOf = t.trigId
		}
```

with

```go
		// The actor line is left out when the player just read it (a look in
		// its own turn) and when the writer gave an early_line to say in its
		// place (ruling 3).
		if lookedThisTurn(t, rec) || t.def.EarlyLine != "" {
			guard.skipActorOf = t.trigId
		}
```

- [ ] **Step 4: Run the package**

Run: `go test ./internal/questengine/ -count=1`
Expected: PASS. If another test pins an early line followed by its actor line, it pins the old order. Change it the same way and name it in the commit.

- [ ] **Step 5: Docs and spec**

At every hit of the Files grep, say that an `early_line` is said instead of the trigger's `actor` lines, that its `npc_say` and grant still run, and that without an `early_line` the `actor` lines play (except for a look counted in its own turn). In the spec, also:
- add a decision row: "`early_line` replaces the actor lines (corrected in plan 2; plan 1 said it before them, against ruling 3). If wrong: say both, which is one condition in `fireOneEarly`";
- change Plan 2's acceptance line `:316` to "Hands-on test after merge, plans 1 and 2 together (owner, 2026-12-09)".

- [ ] **Step 6: Commit**

```bash
git add internal/questengine/early.go internal/questengine/early_test.go internal/quests/context.md internal/questengine/context.md .claude/skills/dogmud-authoring-quests/SKILL.md .agents/skills/dogmud-authoring-quests/SKILL.md docs/superpowers/specs/2026-12-09-quest-early-actions-design.md
git commit -m "fix(quests): an early_line is said instead of the step's actor line"
```

## Task 2: questloop rule `early-after-tree`

**Files:**
- Create: `internal/questloop/rule_early.go`
- Create: `internal/questloop/rule_early_test.go`
- Modify: `internal/questloop/questloop.go:71-77` (call the rule)
- Modify: `internal/questloop/context.md` (the file table and the rule table, beside `talk-on-quest`)

- [ ] **Step 1: Write the failing tests**

Create `internal/questloop/rule_early_test.go`:

```go
package questloop

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/quests"
	"github.com/stretchr/testify/require"
)

// earlyWorld is goodWorld (quest 53) plus an opted-in squatter kill that
// waits on 53-firstkill, and the given external grant.
func earlyWorld(x ExternalGrant) World {
	w := goodWorld()
	q := w.Quests[0]
	q.Triggers = append(q.Triggers, quests.TriggerDef{
		Event: "mob_death", Mob: 9111, CountsEarly: true,
		Conditions: quests.Conditions{Has: []string{"53-firstkill"}},
		Actions:    []quests.ActionDef{{Grant: "53-end"}},
	})
	w.External = append(w.External, x)
	return w
}

func earlyFindings(fs []Finding) []Finding {
	var out []Finding
	for _, f := range fs {
		if f.Rule == "early-after-tree" {
			out = append(out, f)
		}
	}
	return out
}

// A tree's grant runs no step start, so a remembered kill waiting on the
// step it grants would never count. One finding, keyed by the trigger.
func TestEarlyAfterTree_ATreeGrantedStep(t *testing.T) {
	got := earlyFindings(Validate(earlyWorld(ExternalGrant{
		Where: "mob 9112 tree grant_quest 53-firstkill", Token: "53-firstkill", MobId: 9112})))
	require.Len(t, got, 1, "%v", got)
	require.Contains(t, got[0].Where, "mob_death mob=9111")
	require.Contains(t, got[0].Msg, "mob 9112 tree grant_quest 53-firstkill")
}

// An item questtoken runs a step start (QuestUpdate without PreGranted), so
// it is not a finding.
func TestEarlyAfterTree_AnItemGrantIsFine(t *testing.T) {
	require.Empty(t, earlyFindings(Validate(earlyWorld(ExternalGrant{
		Where: "item 40035 questtoken", Token: "53-firstkill", ItemId: 40035}))))
}
```

Read `goodWorld()` (`questloop_test.go:15`) first. If `w.Quests[0]` is not quest 53, or its triggers use another type, adapt the setup and keep the assertions.

- [ ] **Step 2: Run them and see the first fail**

Run: `go test ./internal/questloop/ -run TestEarlyAfterTree -count=1`
Expected: `ATreeGrantedStep` FAILS (no finding) and `AnItemGrantIsFine` PASSES.

- [ ] **Step 3: Write the rule**

Create `internal/questloop/rule_early.go`:

```go
package questloop

import (
	"fmt"

	"github.com/GoMudEngine/GoMud/internal/quests"
)

// ruleEarlyAfterTree: a counts_early trigger's remembered action counts at
// a step start of its quest. A behaviour tree's grant_quest sets its token
// itself and marks the event PreGranted, so no quest_granted and no step
// start follow it (HandleQuestUpdate). An opted-in trigger whose has names
// a step a tree gives would remember an action that never counts. An item
// questtoken does run a step start and is fine.
func ruleEarlyAfterTree(q *quests.Quest, g grants) []Finding {
	var out []Finding
	wheres := triggerWheres(q)
	for i := range q.Triggers {
		t := &q.Triggers[i]
		if !t.CountsEarly {
			continue
		}
		for _, h := range t.Conditions.Has {
			for _, w := range g[h] {
				if w.external == nil || w.external.ItemId != 0 {
					continue
				}
				out = append(out, Finding{Rule: "early-after-tree", QuestId: q.QuestId, Where: wheres[i],
					Msg: fmt.Sprintf("counts_early waits on %s, which %s gives with no step start; the remembered action would never count", h, w.where)})
			}
		}
	}
	return out
}
```

In `Validate` (`questloop.go`), add `out = append(out, ruleEarlyAfterTree(q, g)...)` after `ruleTalkOnQuest`.

- [ ] **Step 4: Run questloop and the shipped world**

Run: `go test ./internal/questloop/ ./internal/questworld/ -count=1`
Expected: PASS. No shipped opt-in waits on `28-fled`, `30-rite` or `30-woken`.

- [ ] **Step 5: Document the rule** in `internal/questloop/context.md`:
- a row in the file table: `rule_early.go`, `ruleEarlyAfterTree`;
- a row in the rule table: `early-after-tree`, what it refuses and why, with the trigger as Where.

- [ ] **Step 6: Commit**

```bash
git add internal/questloop/rule_early.go internal/questloop/rule_early_test.go internal/questloop/questloop.go internal/questloop/context.md
git commit -m "feat(questloop): refuse counts_early waiting on a step a behaviour tree grants"
```

## Task 3: one shipped-quest walk, the opt-in list, the line check

**Files:**
- Modify: `internal/questengine/quest28_teaching_steps_test.go:25-111`
- Modify: `internal/questengine/early_quest28_test.go:11-21`, `:149`
- Create: `internal/questengine/early_shipped_test.go`

- [ ] **Step 1: Generalize the walk, behaviour unchanged**

In `quest28_teaching_steps_test.go`:
- Split `repoFile` into `repoPath(t, rel...) string` (the `runtime.Caller` root plus `rel`) and `repoFile`, which reads `repoPath(t, rel...)`.
- Add `loadShippedQuest(t, file string) QuestDef`, which reads `_datafiles/world/dogmud/quests/<file>` as `loadQuest28` does. `loadQuest28` calls it.
- Give `orderedPlayer` a `questId int`. `index` compares `parts[0]` with `strconv.Itoa(p.questId)`. `HasQuest` and `orderedCtx.GrantQuest` build the current token from `p.questId`, not `"28-"`.
- Add `newShippedWalk(t, file, savedStep string, roomId int) (*Engine, *orderedPlayer, *orderedCtx)`. It is the body of `newQuest28Walk` with the file as an argument and `questId: q.QuestId`. `newQuest28Walk` calls it.
- Set `questId: 28` in every other `&orderedPlayer{` literal (`grep -n "&orderedPlayer{" internal/questengine/*_test.go`).

In `early_quest28_test.go`, add `newShippedEarlyWalk(t, file, savedStep string, roomId int) (*Engine, *earlyOrdered, *orderedCtx)` and make `newQuest28EarlyWalk` call it.

Run: `go test ./internal/questengine/ -count=1`. Expected: PASS, with no test changed in behaviour.

- [ ] **Step 2: The list and the line check**

Create `internal/questengine/early_shipped_test.go`:

```go
package questengine

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/textutil"
	"github.com/stretchr/testify/require"
	yaml "gopkg.in/yaml.v3"
)

// shippedQuests reads every quest file.
func shippedQuests(t *testing.T) []QuestDef {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(repoPath(t, "_datafiles", "world", "dogmud", "quests"), "*.yaml"))
	require.NoError(t, err)
	require.NotEmpty(t, files)
	var out []QuestDef
	for _, f := range files {
		b, err := os.ReadFile(f)
		require.NoError(t, err)
		var q QuestDef
		require.NoError(t, yaml.Unmarshal(b, &q), f)
		out = append(out, q)
	}
	return out
}

// TestEarlyShipped_WhoOptsIn is the one list of every counts_early trigger
// in the world, as "quest event what", ending "line" when it has an
// early_line. Adding or dropping an opt-in, or its early line, changes this
// list (plan 2; the docs point here).
func TestEarlyShipped_WhoOptsIn(t *testing.T) {
	var got []string
	for _, q := range shippedQuests(t) {
		for _, tr := range q.Triggers {
			if !tr.CountsEarly {
				continue
			}
			what := tr.Command
			if tr.Event == "mob_death" {
				what = strconv.Itoa(tr.Mob)
			}
			if tr.Noun != "" {
				what += " " + tr.Noun
			}
			entry := fmt.Sprintf("%d %s %s", q.QuestId, tr.Event, what)
			if tr.EarlyLine != "" {
				entry += " line"
			}
			got = append(got, entry)
		}
	}
	sort.Strings(got)
	want := []string{ /* Step 3 fills this */ }
	sort.Strings(want)
	require.Equal(t, want, got)
}

// optedGranting is q's counts_early trigger that grants tok.
func optedGranting(t *testing.T, q QuestDef, tok string) TriggerDef {
	t.Helper()
	for _, tr := range q.Triggers {
		if !tr.CountsEarly {
			continue
		}
		for _, a := range tr.Actions {
			if a.Grant == tok {
				return tr
			}
		}
	}
	t.Fatalf("quest %d: no counts_early trigger grants %s", q.QuestId, tok)
	return TriggerDef{}
}

// requireCountedEarly checks what the player read for each step that just
// counted early: its early_line said and its own actor lines left out, or,
// with no early_line, its actor lines said. Lines are compared after
// textutil.Pool, the way sayActor narrates them.
func requireCountedEarly(t *testing.T, q QuestDef, ctx *orderedCtx, tokens ...string) {
	t.Helper()
	for _, tok := range tokens {
		tr := optedGranting(t, q, tok)
		var actor []string
		for _, a := range tr.Actions {
			if a.SendText != "" {
				actor = append(actor, textutil.Pool(a.SendText)...)
			}
		}
		if tr.EarlyLine == "" {
			for _, s := range actor {
				require.Contains(t, ctx.sentTexts, s, "%s: its own line", tok)
			}
			continue
		}
		for _, s := range textutil.Pool(tr.EarlyLine) {
			require.Contains(t, ctx.sentTexts, s, "%s: its early line", tok)
		}
		for _, s := range actor {
			require.NotContains(t, ctx.sentTexts, s, "%s: the early line replaces this", tok)
		}
	}
}

// lastSent is the last actor line the player read.
func lastSent(ctx *orderedCtx) string {
	if len(ctx.sentTexts) == 0 {
		return ""
	}
	return ctx.sentTexts[len(ctx.sentTexts)-1]
}
```

`executeActions` narrates an action's `actor` text by its own path. Read it, and if it does not split the text the way `textutil.Pool` does, build `actor` the way it does.

- [ ] **Step 3: Pin today's list and drop the old count**

Run: `go test ./internal/questengine/ -run TestEarlyShipped_WhoOptsIn -count=1 -v`. Expected: FAIL, listing quest 28's sixteen entries.

Fill `want` with them exactly. In `early_quest28_test.go:149`, delete the `require.Equal(t, 16, opted, ...)` line and any variable only it used. Leave a comment pointing at `TestEarlyShipped_WhoOptsIn`. Run again: PASS.

- [ ] **Step 4: Commit**

```bash
git add internal/questengine/quest28_teaching_steps_test.go internal/questengine/early_quest28_test.go internal/questengine/early_shipped_test.go
git commit -m "test(questengine): one shipped-quest walk; one list of who counts early"
```

## Task 4: quests 31 and 32 (the first lessons)

**Files:**
- Modify: `_datafiles/world/dogmud/quests/31-find_your_footing.yaml` (:81)
- Modify: `_datafiles/world/dogmud/quests/32-first_blood.yaml` (:162, :172, :185, :209)
- Modify: `internal/questengine/early_shipped_test.go`

- [ ] **Step 1: Write the failing tests**

Append to `early_shipped_test.go`:

```go
// Quest 31: Onna's list looked over before the school counts on reaching it.
func TestEarlyShipped_31ListBeforeTheSchool(t *testing.T) {
	const file = "31-find_your_footing.yaml"
	e, p, ctx := newShippedEarlyWalk(t, file, "start", 5207)
	e.Notify("command", EventDetails{UserId: 1, RoomId: 5207, Command: "list"}, p, ctx)
	require.Equal(t, "start", p.step())
	require.Equal(t, []string{"31-list"}, p.tokens)

	e.Notify("room_enter", EventDetails{UserId: 1, RoomId: 5213}, p, ctx)
	require.Equal(t, "list", p.step())
	require.Empty(t, p.tokens)
	requireCountedEarly(t, loadShippedQuest(t, file), ctx, "31-list")
	require.Contains(t, lastSent(ctx), "type buy cotton shirt")
}

// Quest 32, Malia's pattern in the Drill Yard: the dummy fought, kicked and
// the detail set before the consider. The consider counts them all, in
// step order.
func TestEarlyShipped_32TheFightBeforeTheConsider(t *testing.T) {
	const file = "32-first_blood.yaml"
	e, p, ctx := newShippedEarlyWalk(t, file, "wield", 5227)
	in := func(event string, d EventDetails) { d.UserId, d.RoomId = 1, 5227; e.Notify(event, d, p, ctx) }

	in("command", EventDetails{Command: "kick", MobId: 9109, TargetKind: "mob"})
	in("mob_death", EventDetails{MobId: 9109})
	in("command", EventDetails{Command: "combatverbosity"})
	require.Equal(t, "wield", p.step())
	require.ElementsMatch(t, []string{"32-strike", "32-special", "32-verbosity"}, p.tokens)

	in("command", EventDetails{Command: "consider", MobId: 9109, TargetKind: "mob"})
	require.Equal(t, "verbosity", p.step())
	require.Empty(t, p.tokens)
	requireCountedEarly(t, loadShippedQuest(t, file), ctx, "32-strike", "32-special", "32-verbosity")
	require.Contains(t, lastSent(ctx), "type talk vorn")
}
```

Add five entries to `want`: `31 command list line`, `32 command consider`, `32 mob_death 9109 line`, `32 command kick line` and `32 command combatverbosity`.

Run: `go test ./internal/questengine/ -run "TestEarlyShipped_3[12]|WhoOptsIn" -count=1`. Expected: FAIL.

- [ ] **Step 2: Opt the triggers in**

Above each trigger's `conditions:` line, at that key's indentation, add:

```yaml
    counts_early: true
    early_line: >-
      <the line from "What opts in", exactly>
```

Add `early_line` only where the table gives one. Above each opted trigger's `- event:` line, add one comment: `# Counts early (plan 2): <the table's reason>.`

- [ ] **Step 3: Run**

Run: `go test ./internal/questengine/ ./internal/quests/ ./internal/questloop/ ./internal/questworld/ -count=1`. Expected: PASS.

- [ ] **Step 4: Commit**

```bash
git add _datafiles/world/dogmud/quests/31-find_your_footing.yaml _datafiles/world/dogmud/quests/32-first_blood.yaml internal/questengine/early_shipped_test.go
git commit -m "feat(quests): quests 31 and 32 count lessons done early"
```

## Task 5: lesson quests 39, 41, 44, 47, 48, 56

**Files:**
- Modify (under `_datafiles/world/dogmud/quests/`):
  - `39-wade_the_marsh.yaml` (:117, :131, :148)
  - `41-first_sign.yaml` (:115, :129)
  - `44-first_casting.yaml` (:109)
  - `47-first_words.yaml` (:99)
  - `48-the_standing_stones.yaml` (:88)
  - `56-running_game.yaml` (:73)
- Modify: `internal/questengine/early_shipped_test.go`

- [ ] **Step 1: Write the failing tests**

Write one test per row, in the shape of Task 4's:
1. `newShippedEarlyWalk(t, file, savedStep, room)`.
2. Send the early events.
3. Assert the step has not moved and `p.tokens` holds exactly the remembered tokens.
4. Send the opening event.
5. Assert the step after, an empty `p.tokens`, `requireCountedEarly` for every remembered token in step order, and a `lastSent` that contains the given text.

| Test | File, saved step, room | Early events (in order), remembered tokens | Opening event | Step after | `lastSent` contains |
|---|---|---|---|---|---|
| `39TheMarshBeforeFalv` | 39, `start`, 5270 | `mob_death` mob 9130; `command throw` mob 9130 `TargetKind: "mob"`; `command forage` room 5270. Tokens `39-leech`, `39-throw`, `39-forage` | `topic_heard` mob 9129 topic `marsh_arrive` | `forage` | "type talk falv" |
| `41TrackAndForageBeforeTarn` | 41, `start`, 5284 | `command track` room 5284; `command forage` room 5284. Tokens `41-track`, `41-forage` | `topic_heard` mob 9136 topic `sign_arrive` | `forage` | "type talk tarn" |
| `41TheGrantInTarnsRoomCounts` | 41, `start`, 5283 | `command track` room 5284. Token `41-track` | `quest_granted` room 5283 token `41-start` | `track` | "type forage" |
| `44CastBeforeGrieve` | 44, `start`, 5305 | `command cast` room 5305 mob 9146. Token `44-cast` | `topic_heard` mob 9144 topic `cast_lesson` | `cast` | "type talk grieve" |
| `47HelpBeforeWenna` | 47, `start`, 5324 | `command help`. Token `47-help` | `topic_heard` mob 9153 topic `words_lesson` | `help` | "type talk wenna" |
| `48TauntBeforeHale` | 48, `start`, 5335 | `command taunt` room 5335 mob 9158. Token `48-taunt` | `topic_heard` mob 9157 topic `stones_meet` | `taunt` | "type talk hale" |
| `56ForageBeforeThePronghorn` | 56, `start`, 5284 | `command forage` room 5284. Token `56-foraged` | `mob_death` mob 9139 | `foraged` | "type talk delk" |

Notes on `41TheGrantInTarnsRoomCounts`:
- It covers the second door to `41-met`, the `quest_granted` trigger with `in_room: 5283` (:89), where the early pass runs inside another step start.
- `in_room` reads `GetRoomId`, so the walk's room is 5283. The track's own `RoomId` is 5284.
- In the game the track cannot come before the quest is held. The test only needs the token remembered when the grant arrives.
- 44 and 47 have the same second door (:89 in room 5303, :78 in room 5324). One test of it is enough.

Add nine entries to `want`, each ending ` line`. Run: FAIL.

- [ ] **Step 2: Opt the triggers in** as in Task 4 Step 2, with the lines from "What opts in": 39 :117, :131, :148; 41 :115, :129; 44 :109; 47 :99; 48 :88; 56 :73.

- [ ] **Step 3: Run** as in Task 4 Step 3. Expected: PASS.

- [ ] **Step 4: Commit**

```bash
git add _datafiles/world/dogmud/quests/39-wade_the_marsh.yaml _datafiles/world/dogmud/quests/41-first_sign.yaml _datafiles/world/dogmud/quests/44-first_casting.yaml _datafiles/world/dogmud/quests/47-first_words.yaml _datafiles/world/dogmud/quests/48-the_standing_stones.yaml _datafiles/world/dogmud/quests/56-running_game.yaml internal/questengine/early_shipped_test.go
git commit -m "feat(quests): the coulee's lesson quests count actions done early"
```

## Task 6: kill chains 33 and 36

**Files:**
- Modify: `33-hold_the_wash.yaml` (:100, :113, :128, :139), `36-pick_the_vein.yaml` (:113, :125, :139)
- Modify: `internal/questengine/early_shipped_test.go`

- [ ] **Step 1: Write the failing tests**

```go
// Quest 33: the scout and the squatter both killed before Garve gives the
// job. Each kill says it will count, and both count when he gives it.
func TestEarlyShipped_33BothKillsBeforeGarve(t *testing.T) {
	const file = "33-hold_the_wash.yaml"
	e, p, ctx := newShippedEarlyWalk(t, file, "start", 5232)
	kill := func(mob int) { e.Notify("mob_death", EventDetails{UserId: 1, RoomId: 5232, MobId: mob}, p, ctx) }

	kill(9110)
	require.Equal(t, "Garve will count that scout once he gives you the job. Find him first: Squatter's Hollow is south of the Lower Wash. Type talk garve there.", lastSent(ctx))
	kill(9111)
	require.Equal(t, "Garve will count that squatter when his job reaches it. Type hint to see what comes next.", lastSent(ctx))
	require.Equal(t, "start", p.step())
	require.ElementsMatch(t, []string{"33-scout", "33-squatter"}, p.tokens)

	e.Notify("topic_heard", EventDetails{UserId: 1, RoomId: 5234, MobId: 9112, Topic: "wash_arrive"}, p, ctx)
	require.Equal(t, "squatter", p.step())
	require.Empty(t, p.tokens)
	requireCountedEarly(t, loadShippedQuest(t, file), ctx, "33-scout", "33-squatter")
	require.Contains(t, lastSent(ctx), "type talk garve")
}

// Quest 33: after the job, the squatter comes first; it counts when the
// scout falls.
func TestEarlyShipped_33SquatterBeforeTheScout(t *testing.T) {
	const file = "33-hold_the_wash.yaml"
	e, p, ctx := newShippedEarlyWalk(t, file, "met", 5235)
	e.Notify("mob_death", EventDetails{UserId: 1, RoomId: 5235, MobId: 9111}, p, ctx)
	require.Equal(t, "Garve will count that squatter when his job reaches it. Type hint to see what comes next.", lastSent(ctx))
	require.Equal(t, "met", p.step())
	require.Equal(t, []string{"33-squatter"}, p.tokens)

	e.Notify("mob_death", EventDetails{UserId: 1, RoomId: 5232, MobId: 9110}, p, ctx)
	require.Equal(t, "squatter", p.step())
	requireCountedEarly(t, loadShippedQuest(t, file), ctx, "33-squatter")
	require.Contains(t, lastSent(ctx), "type talk garve")
}

// Quest 36: the lurker before the scavenger, both before Ovell, and the vein
// worked too. All count when Ovell gives the job.
func TestEarlyShipped_36TheSlopeClearedBeforeOvell(t *testing.T) {
	const file = "36-pick_the_vein.yaml"
	e, p, ctx := newShippedEarlyWalk(t, file, "start", 5250)
	e.Notify("mob_death", EventDetails{UserId: 1, RoomId: 5250, MobId: 9119}, p, ctx)
	e.Notify("mob_death", EventDetails{UserId: 1, RoomId: 5249, MobId: 9118}, p, ctx)
	e.Notify("command", EventDetails{UserId: 1, RoomId: 5250, Command: "forage"}, p, ctx)
	require.Equal(t, "start", p.step())
	require.ElementsMatch(t, []string{"36-scavenger", "36-lurker", "36-ore"}, p.tokens)

	e.Notify("topic_heard", EventDetails{UserId: 1, RoomId: 5251, MobId: 9117, Topic: "vein_arrive"}, p, ctx)
	require.Equal(t, "ore", p.step())
	require.Empty(t, p.tokens)
	requireCountedEarly(t, loadShippedQuest(t, file), ctx, "36-scavenger", "36-lurker", "36-ore")
	require.Contains(t, lastSent(ctx), "type talk ovell")
}
```

The reworded lines are folded YAML (`>-`). If `lastSent` holds them with different spacing, compare through `textutil.Pool` as `requireCountedEarly` does. Add five entries to `want`. Run: FAIL.

- [ ] **Step 2: Opt in and reword**

- 33 :113 and :139, and 36 :113, :125 and :139: add `counts_early` and the table's `early_line`.
- 33 :100 and :128: use the reworded actor lines from the table. Rewrite the comments above them (:97-99, :127) to say the kill is remembered and counts when its step opens.

- [ ] **Step 3: Run** as in Task 4 Step 3. Expected: PASS.

- [ ] **Step 4: Commit**

```bash
git add _datafiles/world/dogmud/quests/33-hold_the_wash.yaml _datafiles/world/dogmud/quests/36-pick_the_vein.yaml internal/questengine/early_shipped_test.go
git commit -m "feat(quests): Hold the Wash and Pick the Vein count kills done early"
```

## Task 7: kill chains 53 and 61

**Files:**
- Modify: `53-cull_the_wash.yaml` (:73), `61-hedgerow_toll.yaml` (:67, :81, :94)
- Modify: `internal/questengine/early_shipped_test.go`

- [ ] **Step 1: Write the failing tests**

| Test | File, saved step, room | Early event, remembered token | Then | Step after | `lastSent` contains |
|---|---|---|---|---|---|
| `53SquatterBeforeTheScout` | 53, `start`, 5235 | `mob_death` mob 9111, `53-culled` | `mob_death` mob 9110 | `culled` | "for your pay" |
| `61ReachTouchedBeforeTheBandit` | 61, `start`, 5378 | `mob_death` mob 9178, `61-reach`. Assert `lastSent` is exactly the reworded :94 line | `mob_death` mob 9173 | `reach` | "type talk pemberton" |

Both tests call `requireCountedEarly` for the remembered token. The 61 test also asserts that the bandit's reworded line comes right before the early line in `sentTexts`. (As built, the 33 two-kill test also pins the whole burst in order: the opener's line, then each early line. A "no line contains 'wants the Reach-Touched'" check was dropped: that phrase is only in a hint, which is never narrated, so it could not fail; code review A-003.)

Add two entries to `want`. Run: FAIL.

- [ ] **Step 2: Opt in and reword**

- 53 :73 and 61 :81: add `counts_early` and the table's `early_line`. Above 53 :73, add a comment saying the scout (:61) cannot opt in, because its `has` names only the first step.
- 61 :67 and :94: use the reworded actor lines. Update the comment at :80 to say an earlier kill is remembered and counts once the bandit is down.

- [ ] **Step 3: Run** as in Task 4 Step 3. Expected: PASS.

- [ ] **Step 4: Commit**

```bash
git add _datafiles/world/dogmud/quests/53-cull_the_wash.yaml _datafiles/world/dogmud/quests/61-hedgerow_toll.yaml internal/questengine/early_shipped_test.go
git commit -m "feat(quests): Cull the Wash and Hedgerow Toll count kills done early"
```

## Task 8: how to build with it (docs, patch notes)

**Files:**
- Modify: `internal/quests/context.md` ("Actions done early")
- Modify: both `dogmud-authoring-quests/SKILL.md` copies
- Modify: `internal/questengine/context.md` (the test list: `early_shipped_test.go`)
- Modify: `docs/README.md` (rows for `early_shipped_test.go`, `rule_early.go` and this plan)
- Modify: `docs/PATCH_NOTES.md`

- [ ] **Step 1: Write the rules once, with a pointer to the list.** In `quests/context.md` and both SKILL copies, write the rules for choosing, not the list:
  - A plain equip needs no opt-in, because the held check covers it.
  - A search step cannot opt in, because `search` already said it found nothing.
  - A kill whose `has` names only the first step is refused.
  - One trigger per step: the one the hint teaches, or the one in the step's `destination` room.
  - A hand-in early line says "Tell <NPC>: type talk <npc>".
  - A too-soon line promises the action counts, and names no blocker it cannot be sure of.
  - A step a behaviour tree grants cannot be waited on (`early-after-tree`).

  End with: "Who opts in today: `TestEarlyShipped_WhoOptsIn` (`internal/questengine/early_shipped_test.go`), the one list." Name only symbols that exist (`grep` each). No dashes.
- [ ] **Step 2: Patch notes.** Add a dated entry to `docs/PATCH_NOTES.md`, player-facing and with no numbers: in the coulee's training and job quests, a kill or a lesson done before you were asked now counts when you are asked, and the game tells you so.
- [ ] **Step 3: Run** `python tools/context_md_audit.py` and fix what it reports for `quests`, `questengine` and `questloop`.
- [ ] **Step 4: Commit** the files listed.

## Task 9: gate, playtest, review, PR, hands-on test

- [ ] **Step 1: Local gate** (`dogmud-shipping`).
  - `gofmt -l internal/ modules/` prints nothing.
  - `go build ./...`
  - `bash tools/lint.sh` reports 0 issues.
  - `go test ./... -count=1`
  - `DOGMUD_BOOT_SMOKE=1 go test . -run TestSmoke -count=1`
  - The boot check in an isolated worktree under `C:\Users\Calabe Davis\workspace\worktrees\`.
  - `Logging.LogToFile: false` is unchanged.

  Regenerate the builder fixtures only if `TestBuilderFixtures_MatchTheShippedQuests` fails. It covers quests 11, 28, 69 and 76.

- [ ] **Step 2: Adversarial playtest** (content gate, `dogmud-playtesting`). Write `tools/playtest/goals/2026-12-09-early-actions.yaml` with:
  - `ephemeral.profile: early` (grep its `questprogress` first: it must hold none of 33, 41 or 61);
  - `start_room: 5234`;
  - `overlays.set_quest_tokens: ["33-start", "41-start", "61-start"]`;
  - a budget of 60 minutes.

  Each goal has a `verify` that quotes every line read:
  1. Quest 33. Before talking to Garve, go north to the Lower Wash and kill a bandit scout, then east to the Cracked Cistern and kill the squatter. Each line must promise the kill will count, and must not tell you to hunt anything you already killed. Then `talk garve` and take the arrive topic. Both kills must count (`quest`), and the last line must send you to Garve.
  2. Quest 41. Before talking to Scout Tarn on the Steppe Edge, go to the Open Steppe and `track`, then `forage`. Then `talk tarn`. Both must count, and the last line must ask you to talk to Tarn.
  3. Quest 61. Kill the Reach-Touched in the Empty Reach before the hedgerow bandit at the Mire Cutoff. Its line must say Pemberton will count it. Kill the bandit. No line may send you after the Reach-Touched again, and the last line must send you to Pemberton.
  4. Try to break it. After handing in 33, kill a scout again and run `quest`: nothing new is remembered or counted for the finished quest.

  Run `/playtest local --checkout <worktree> bug-finder 2026-12-09-early-actions.yaml`. File what it finds as GitHub issues (`--repo pruuk/DOGMud`), or fix it here if it is this plan's bug. The other quests' lines are checked by Task 5's tests and the owner's hands-on test.

- [ ] **Step 3: Review.** Run skeptics CAR on the worktree and verify each finding against source. Log the run in `C:\Users\Calabe Davis\workspace_gemini\skeptics_council\docs\field-feedback.md`.

- [ ] **Step 4: PR and merge.**
  1. Push, then `gh pr create --repo pruuk/DOGMud --base master`. The body carries the opt-in table and the reworded lines, with "Part of" wording only.
  2. `gh pr checks <n> --repo pruuk/DOGMud --watch`.
  3. Confirm with `gh run list --repo pruuk/DOGMud` that every expected workflow ran, and read the lint step's log.
  4. `gh pr merge <n> --repo pruuk/DOGMud --merge --delete-branch`.
  5. Remove the worktree and its target dir.

- [ ] **Step 5: Hands-on test of plans 1 and 2 together** (owner, 2026-12-09: "let's just test manually after plan 2"). Use a new character made through `new`, and ordinary player steps only:
  1. Quest 28 (plan 1, PR #1028): `say hello` in the first room; `look hands` before `look`; in The Proving, `trip` during the attack lesson, then attack and spike, then `flee` at once.
  2. Quest 32: in the Drill Yard, after wielding the cudgel, `attack dummy` and `kick dummy` before `consider dummy`. When you consider, the fight and the kick count, and the last line sends you to Vorn.
  3. Quest 33: kill the scout in the Lower Wash before talking to Garve. The line says Garve will count it. Talk to Garve, and it counts.
  4. Note how long Dewey's lines take in step 1 (their pace is the owner's call, from plan 1).

---

## Decisions taken without asking

| Decision | Why | If wrong |
|---|---|---|
| `early_line` replaces the step's actor line (Task 1), correcting plan 1 and its pinned test | Ruling 3: the step's line plays "unless" there is an already-done line. Plan 1 said both, and no quest uses `early_line` yet | Say both: drop the one condition in `fireOneEarly` |
| The tree check is a questloop rule, refused at boot, in CI and in the editor, and not a test | questloop already indexes tree and item grants (`World.External`). A second scan would be a parallel index | Drop the rule. A future opt-in on a tree-granted step would then remember an action that never counts |
| The quest list is the spec's, minus 49 and 98, and 53, 56 and 61 opt in only their later steps | 49: a closed search already said it found nothing. 98: nothing can usefully come early. The loader refuses first-step kills | Opt 49 in after changing `search` to stay quiet for a remembered step, which is an engine change |
| One trigger per step: `kick` for 32's special move, and the `destination` room for each two-room forage | The loader allows one opted-in trigger per step | A trip, or a forage in the other room, is not remembered, and the player does it again when asked |
| The early lines and the four reworded lines (my wording) | Each says the action counts and names the live step. Hand-in lines name no place | Reword in review. Each is one YAML key |
| In a burst, a middle line still names its next step ("Next is the squatter...") and the next line says that step is done too ("You already took down the squatter too") | The same line must serve a player who did only that one action early, and the engine does not know what follows. Read in order it is a ticked list, and the last line is the live step | Drop next-step directions from early lines whose next step also opts in. A player who did only that action would then rely on `hint` |
| "One walked test per kill chain" is an engine test on the shipped YAML (Tasks 6 and 7), plus a playtest of 33, 41 and 61 (Task 9) | The spine smoke harness walks quest 28 only | Add gated smoke walks per chain. That needs new spine helpers for the wash and the talus |
| `TestEarlyShipped_WhoOptsIn` is the one list. Plan 1's count of 16 goes, and the docs give rules and point at the list | One list cannot drift from another | Keep the count beside it |
| Hands-on test after merge, plans 1 and 2 together, with spec `:316` amended to say so | Owner, 2026-12-09 ("let's just test manually after plan 2"; option 1: merge plan 1 when green) | Hold plan 2's PR until the test |
| The playtest seat ran on the `admin` profile with a granted lantern, and reached 61 by `teleport 5395` and `mob spawn 9178`, in place of Task 9's `early` profile walk | The seat had 60 minutes for three quests; the Reach-Touched is a hidden ambusher far from 33 and 41. The engine tests walk 61's lines on the shipped YAML | A player-only problem on 61's early path (finding the ambusher) is untested by a seat. The owner's hands-on test can add 61 |

## Owner rulings during the build (2026-12-09)

The playtest showed a quest giver's burst ending on stale orders: the quest lines printed first, then the NPC's speech and bracket hint, which still named the first step. The owner chose option A, "A and the 2 fixes are fine":

- **Quest lines follow the NPC's reply and hint.** `topic_heard` is raised from `conversation.after`, which every landed topic runs after its NPC lines, in place of `applyWithHandover`. This changes the order on every talk step in the game. Pinned by `TestPlayQuestLinesFollowTheReplyAndHint` (`internal/conversation/topic_heard_test.go`).
- The 33 too-soon squatter line drops "Type hint to see what comes next."
- The 61 bandit line gets back a conditional pointer to the Reach-Touched.

The order test needed `events.DrainQueuedMessageEventsForTest` to return messages in delivery order. It walked the heap's backing array, which is not sorted; it now sorts by the heap's own `Less`.

## Review findings pushed back (skeptics CAR, 2026-12-09)

| Finding | Why it was not taken |
|---|---|
| A-013: plan 1 pins 17 opt-ins and plan 2 says 16 | Master pins 16 (`early_quest28_test.go:149`). The 17 is text in plan 1's draft. Task 3 removes the count anyway |
| A-013: test a player who holds 41 and 56 and forages once in room 5284 | Each quest remembers its own token (`41-forage`, `56-foraged`) and counts it at its own step start. Plan 1's per-token memory already covers two quests' tokens side by side |
| A-012 extension: JS `GiveQuest`, mob `givequest`, conversation `grantsQuest` | These go through `QuestUpdate` without `PreGranted`, so they run a step start, as an item questtoken does. `grep -rn "PreGranted: *true"` outside tests finds two sites: the tree action (`actions_quest.go:49`) and the quest engine's own end step (`bridge.go:249`), which runs its step start inside the engine |
