# Quest actions done early, plan 1: engine, save, loader, quest 28

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A quest action done before its step opens is remembered on the
character and counts the moment its step opens, for triggers that opt in with
`counts_early: true`; quest 28 (Waking to Gaius) opts in first, which unsticks
Malia's effigy fight.

**Architecture:** One engine file, `internal/questengine/early.go`, holds every
piece of the behaviour: remembering in `fire` when a trigger's conditions
fail, forgetting in `fire` once its grant lands, and a flat loop at the
outermost step start that fires remembered triggers. A new
`internal/questengine/stepstart.go` is the single step-start entry point
(explore, held, early). The memory is a saved `Character.QuestEarly []string`
of step tokens. The loader refuses `counts_early` wherever a replay could be
wrong.

**Tech Stack:** Go, testify, YAML quest content.

**Status:** approved by the owner 2026-12-09.

**Spec:** `docs/superpowers/specs/2026-12-09-quest-early-actions-design.md`
(approved by the owner 2026-12-09: "spec lgtm ... approved to write plan 1").

**Build where:** after PR #1019 merges (it edits `held.go` and the step-start
block). Branch `feat/quest-early-actions-1` from `origin/master`, worktree
`C:\Users\Calabe Davis\workspace\worktrees\DOGMud-early1`, its Go build cache
as usual. Name the worktree in the handoff when created; remove it after the
merge.

---

## Facts verified against source

Read on 2026-12-09 from PR #1019's head `b7ad86386` (master `4dc8c1002` plus
#1019), the base this plan builds on.

| Fact | Where |
|---|---|
| `evaluate` pushes depth, field-matches and fires each trigger, then on `quest_granted` runs `exploreAtStepStart` and `heldAtStepStart` | `internal/questengine/engine.go:173-192` |
| `fire(eventType, t, details, player, ctx, guard, onFire)` returns at once when `triggerOpen` fails; marks visited; runs `onFire`, then `executeActions`, then chains each granted token into `evaluate("quest_granted", ...)` | `engine.go:198-262` |
| `heldAtStepStart` fires with the synthetic event name `"held"` and says its line through `onFire` with `ctx.Narrate(narration.Variants{Actor: textutil.Pool(line)})` | `internal/questengine/held.go:56-73` |
| `exploreAtStepStart(d, player, ctx, guard) NotifyResult` | `internal/questengine/explore.go:104` |
| `RegisterQuest` builds `indexedTrigger{def, questId, trigId}` and fills `triggerIndex`, `exploreByArea`, `exploreByQuest`, `heldByQuest`; `NewEngine` makes those maps; nothing else builds them | `engine.go:31-79` |
| `triggerOpen` runs `EvalConditions` and the branch side gate (`GrantOnPath`) | `engine.go`, `func (e *Engine) triggerOpen` |
| `WouldFire` (dry run) calls `triggerOpen`, never `fire`, so a dry run cannot remember | `internal/questengine/dryrun.go:18` |
| `EvalGuard{maxDepth, currentDepth, exceeded, visited, granted, trace}`; `PushDepth` fails once `currentDepth > maxDepth` | `internal/questengine/guards.go:4-28` |
| `PlayerState` is `HasQuest, HasItem, GetRoomId, GetQuestFlag, GetGold, HasOwnMasterwork`; optional interfaces `ItemCarrier`, `ItemWearer` follow the "type-assert, fall back" pattern | `internal/questengine/conditions.go:7`, `held.go:16-36` |
| `GameBridge{user, roomId, resumed}`; `HasQuest` delegates to `Character.HasQuest` | `internal/questengine/bridge.go:31-82` |
| `QueueNpcSay` speaks only through a mob found in the bridge's room, and each mob's commands run in order (`Mob.Command` schedules from `lastCommandTurn`), so a burst's lines play in step order | `bridge.go:585-603`, `internal/mobs/mobs.go:964-995` |
| `TriggerDef` fields end `ExploredLine`, `HeldLine`, `Conditions`, `Actions`, each with `yaml` and `json` tags | `internal/quests/triggers.go:16-41` |
| `Conditions` has `Has, Missing, InRoom, HasItem, MissingItems, MissingItem, HasFlag, MissingFlag, HasGold, HasMasterwork` | `internal/quests/triggers.go`, `type Conditions` |
| `ActionDef` has `Grant, ConsumeItem, GiveItem, GiveGold, ChargeGold, NpcSay, SendText (actor), RoomText (observer), SpawnMob, SpawnItem, TeachSpell, TrainSkill, TrainStat, LearnRecipe, ApplyStatusCondition, Teleport, GiveMutation, SetFlag, Sequence, BumpRep, DeclareBounty, Discover` | `internal/quests/triggers.go`, `type ActionDef` |
| `Quest.Validate` checks triggers, then steps (`seen`), flags, then `validateBranches` and `prepareBranches`, then grant tokens, room text, narration, same-command chains | `internal/quests/quests.go:217-376` |
| `QuestStep.Branch` names the step's side; `Quest.Step(id)` and `stepIndex(id)` find a step | `quests.go:85-95`, `internal/quests/branches.go:181-198` |
| Event constants `EventLookAt = "look_at"`, `EventSearchAt = "search_at"` | `internal/quests/triggers.go:103-104` |
| Loader test fixtures: `validQuest(a ActionDef) *Quest` (quest 9001) | `internal/quests/narration_test.go:40` |
| The quest editor overlays its controls on the loaded trigger and "a field missing here survives a save untouched"; the server saves through `quests.SaveQuest(Quest)` from JSON, so a field survives only if `TriggerDef` carries it with a `json` tag | `_datafiles/html/public/static/js/quests.js:519-521`, `internal/quests/save.go:33`, `modules/gmcp/gmcp.Quest.go:54` |
| `Character.QuestStepCounts` is saved as `queststepcounts,omitempty`; `ShelvedQuests` as `shelvedquests,omitempty` | `internal/characters/character.go:325-326` |
| `GiveQuestToken` resumes a shelved quest on `start`, else moves forward only and calls `clearQuestStepCounts` | `internal/characters/quests.go:146-176` |
| `clearQuestStepCounts(questId)` drops keys with the `<questId>-` prefix and nils an emptied map | `characters/quests.go:217-229` |
| `ClearQuestToken` deletes progress, counts and the shelf entry | `characters/quests.go:231-257` |
| `ShelveQuest` moves the step to the shelf and keeps flags and counts | `characters/quests.go:259-277` |
| `RenameQuestSteps` renames progress and shelf through `renameQuestSteps`, which follows rename chains inline | `characters/quests.go:416-441` |
| `DropRetiredQuests` clears retired quests through `ClearQuestToken` | `characters/quests.go:472-489` |
| `Character.HasQuest(token)`: false with no progress for the quest; true on the current step or one passed on the player's path | `characters/quests.go:62-85` |
| Every shipped quest has an `end` step; every one but quest 2 starts at `start` | scan of `_datafiles/world/dogmud/quests/*.yaml`, 2026-12-09 |
| Test mocks: `fullMockPlayer` (exact-token `quests` map), `newFullMockActionContext` (grants set the token), `mockActionContext.sentTexts` (actor lines in order) and `.npcSays` | `internal/questengine/engine_test.go:11-66`, `actions_test.go:24-94` |
| Real quest 28 test helpers: `loadQuest28(t)`, `orderedPlayer` (HasQuest by step order), `orderedCtx`, `newQuest28Walk(t, savedStep, roomId)` | `internal/questengine/quest28_teaching_steps_test.go:35-114` |
| Quest 28 Proving events in tests: `EventDetails{RoomId: 6262, Command: "consider", MobId: 9614, TargetKind: "mob"}`, likewise `attack`; `trip` is `EventDetails{RoomId: 6262, Command: "trip"}` | `quest28_teaching_steps_test.go:458-461` |
| Spine smoke helpers (`package main`, gated by `DOGMUD_BOOT_SMOKE`): `newSpineWalk`, `offer`, `lessonsTo`, `succeeded`, `issued`, `walkTo`, `step`, `npc`, `spineDewey` | `coulee_spine_smoke_test.go:28-440`, `boot_smoke_test.go:37` |
| The ring refuses `flee` until `28-tripped`; the smoke probe is `behaviortree.TryRoomBehavior(6262, EventContext{EventType: "room_command", ..., Command: "flee"})`, true meaning refused | `coulee_spine_smoke_test.go:478-575` |
| Quest 28's step-granting action triggers and their lines (re-read on master after #1015 merged, `c2b5df5f7`: 3n moved the room-noun lesson from `guide` to `hands`, and only these two lines moved) | `28-waking_to_gaius.yaml`: hint `:213`, look dewey `:236`, look_at hands `:257`, look `:283`, status `:365`, skills `:392`, spells `:406`, cast glow `:423`, inventory `:465`, help `:478`, say `:513`, warcry `:561`, conditions `:575`, cooldowns `:590`, consider `:603`, attack `:625`, cast spike `:645`, trip `:667`, flee `:699` |
| Their actions are only `grant`, `npc_say` and (look_at hands) `actor`; their conditions only `has` and `missing` | scan of quest 28 on master, 2026-12-09 |
| The bare look's line and the `looked` hint both say "Type look hands": that is the lesson players are taught | `28-waking_to_gaius.yaml:44-45`, `:295` |
| A look_at is raised before the look's `command_issued`, and a handled look_at skips it | comments at `28-waking_to_gaius.yaml:279-282`, `:301-303`; proven by `TestQuest28Early_LookHandsBeforeTheBareLook` (Task 5) |
| Quest 28's comment above `:236` says a player who types `look hands` before a bare look "is taught look first ... then looks at their hands again" | `28-waking_to_gaius.yaml:226-235` |

## Corrections to the spec found while planning

1. **Depth tests.** The spec says a limit of 2 leaves tokens remembered. With
   the flat loop it does not: at limit 2 the loop still runs at level 2 and
   every remembered grant lands; only the nested step starts (level 3) are
   skipped. The limit that leaves tokens remembered is 1. Task 3 tests limit 3
   (the burst lands, nothing exceeded), and limit 1 (nothing fires, the
   tokens stay). The spec's text is corrected in the same commit as this
   plan.
2. **Resume test.** A remembered step can only be open at a resumed step if
   its step opened without the early pass running (the depth case). The
   bridge test therefore asserts what a player can reach: the memory is kept
   across a shelve and a resume, and counts at the next step start after the
   resume. The spec's line is corrected likewise.
3. **Line order is tested at the engine, not in the smoke test.** The spec
   asks the worst-case smoke test to assert Dewey's lines in step order. The
   smoke walk cannot read Dewey's queued lines (they are mob input events
   with a ready turn). Their order is asserted on the real quest 28 YAML in
   Task 5 (`TestQuest28Early_EveryProvingLessonDoneEarly`), and `Mob.Command`
   keeps one mob's commands in order (`mobs.go:964-995`, unchanged here). The
   worst-case smoke test asserts the step and the flee.
4. **Two opted-in triggers may not grant one step** (skeptics plan review
   A-006, A-013). Memory is keyed by step, so a replay fires the first
   opted-in trigger for it in file order, which may not be the one the player
   did: its line would be wrong, and its `has` may differ. Quest 28's
   `look dewey` and `look hands` both grant `28-examined`. The loader now
   refuses two `counts_early` triggers that grant one step, and quest 28 opts
   in `look hands` only, the one Dewey and the hint teach. Plan 2 picks one per step (for example `kick` or
   `trip` for `32-special`). If the owner wants both alternatives to count
   early, the memory would need to record which action happened; that is a
   later design. The spec is corrected likewise.
5. **Forgetting.** The spec says `forgetEarly` is the only place the engine
   forgets. The plan also forgets, in the early loop, a remembered step the
   player already holds, which covers a step reached by another route. And
   `forgetEarly` forgets every step a firing trigger grants, opted in or not,
   so a step reached through a trigger that does not count early (or no
   longer does) is forgotten too. The spec is corrected likewise.

## Decisions taken without asking

| Decision | Why | If wrong |
|---|---|---|
| The flat loop drains a queue of quests, not only the quest whose step opened | A remembered step's grant can open another quest's step inside the loop (a `quest_granted` trigger), and that quest's nested step start skips its early pass; without the queue its memory would wait for its next step start | Run the loop for one quest only; the cross-quest test in Task 3 goes |
| The outermost `atStepStart`, not `earlyAtStepStart`, owns the "running" mark | A held or explore grant at the outer step start opens a nested step start; if that one could run its own loop, the burst would nest a level deeper (skeptics plan review A-005) | None expected |
| `counts_early` requires the quest to have an `end` step | The memory is cleared at `end` and not remembered after it; a quest without one would keep stale tokens (A-019) | None expected: every shipped quest has `end` |
| A burst plays Dewey's lines at their normal pace | Owner ruling 3 (the step's own line plays); the step counts at once and the flee works at once | Give quest 28 `early_line`s, or trim the replayed lines: an owner decision after the hands-on test |
| A refused `EvalGuard.PushDepth` takes no level (found while building Task 3, commit `e2e10f9d2`) | It raised the depth before checking, and both callers (`evaluate`, `CheckExplore`) return without `PopDepth` on a refusal, so one refusal left the guard a level deep for the rest of the chain and every later sibling that fit was refused too. The plan's same-chain forget test could not pass without the fix | After a chain hits the depth limit (10), siblings that fit now run where they were silently cut off. Revert the guard if that is unwanted, and the same-chain tests go back to one evaluation per command |
| `rememberEarly` runs only when `fire`'s event is the trigger's own event | `fire` is also called with the synthetic events `held`, `early` and `explore`; a failed replay must not re-remember | None expected; it is a guard |
| A token is forgotten when the player holds it after the trigger's actions run | That is "the grant landed", read the same way every condition reads it | Forget on `grantedTokens` from `executeActions` instead |
| "The player holds the quest" is "holds its first step and not `end`" | Every shipped quest ends at `end`; quest 2's first step is not `start`, so the first step is read from the quest | None expected |
| `hint` opts in with the rest of quest 28 | It is a lesson trigger; it can never be early (it needs only `28-start`), so it changes nothing | Leave it out |
| The quest editor gets no control for the two fields | Its save keeps every field it has no control for (`questmerge.js`); a checkbox kind is new builder work | Add a `bool` kind and two controls in a later builder slice |
| `RenameQuestSteps` renames remembered tokens too, through one rename helper shared with progress and the shelf | A saved token for a renamed step would otherwise never match its trigger again; one helper keeps the chain-following in one place | None expected |
| Quest 28 opts in `look hands` (`:257`), not `look dewey` (`:236`) | One trigger per step (correction 4). Since #1015 the bare look's line and the hint say "Type look hands", and "hands" is the highlighted word a player may tap first; its actor line ("You turn your hands over...") reads fine late | Opt in `look dewey` instead |

---

## File structure

| File | Change | Responsibility |
|---|---|---|
| `internal/quests/triggers.go` | modify | `CountsEarly`, `EarlyLine` fields on `TriggerDef` |
| `internal/quests/early.go` | create | `validateEarly`: the loader rules for the two fields |
| `internal/quests/quests.go` | modify | call `validateEarly` after the branches are prepared |
| `internal/quests/early_test.go` | create | a test for each refusal, the allowed case, and a JSON round trip |
| `internal/characters/quest_early.go` | create | `RememberEarly`, `RemembersEarly`, `ForgetEarly`, `clearQuestEarly`, `renameQuestEarly` |
| `internal/characters/character.go` | modify | `QuestEarly []string` save field |
| `internal/characters/quests.go` | modify | clear at `end` and in `ClearQuestToken`; rename helper shared by `RenameQuestSteps` |
| `internal/characters/quest_early_test.go` | create | memory, clearing, shelve, rename, YAML round trip |
| `internal/questengine/early.go` | create | `EarlyRecorder`, `earlyPass`, `rememberEarly`, `forgetEarly`, `queueEarly`, `drainEarly`, `fireOneEarly`, `earlyToken` |
| `internal/questengine/stepstart.go` | create | `atStepStart`: explore, held, early |
| `internal/questengine/guards.go` | modify | `early earlyPass` field on `EvalGuard` |
| `internal/questengine/engine.go` | modify | `earlyByQuest` index, `earlyToken` on `indexedTrigger`, `fire` calls, `evaluate` calls `atStepStart` |
| `internal/questengine/bridge.go` | modify | `GameBridge` implements `EarlyRecorder` |
| `internal/questengine/early_test.go` | create | engine unit tests on a small quest |
| `internal/questengine/early_quest28_test.go` | create | the real quest 28 burst: order of Dewey's lines |
| `internal/questengine/early_bridge_test.go` | create | the real character through the bridge |
| `_datafiles/world/dogmud/quests/28-waking_to_gaius.yaml` | modify | `counts_early: true` on 17 triggers, a header comment, one comment line |
| `coulee_early_actions_smoke_test.go` | create | gated spine smoke tests for quest 28 |
| `internal/quests/context.md`, `internal/questengine/context.md`, `internal/characters/context.md` | modify | how to build with it |
| `.claude/skills/dogmud-authoring-quests/SKILL.md`, `.agents/skills/dogmud-authoring-quests/SKILL.md` | modify | the authoring rule |
| `docs/README.md` | modify | index the new test files and this plan |

---

### Task 1: The two YAML fields and the loader rules

**Files:**
- Modify: `internal/quests/triggers.go` (the `TriggerDef` struct, after `HeldLine`)
- Create: `internal/quests/early.go`
- Modify: `internal/quests/quests.go` (in `Validate`, after the grant-token loop that follows `r.prepareBranches()`)
- Test: `internal/quests/early_test.go`

- [ ] **Step 1: Write the failing tests**

Create `internal/quests/early_test.go`:

```go
package quests

import (
	"encoding/json"
	"strings"
	"testing"
)

// earlyQuest is quest 900: start, spike, tripped, end. Its one trigger is a
// trip that counts early; mut changes it for a case.
func earlyQuest(mut func(t *TriggerDef)) *Quest {
	t := TriggerDef{
		Event: "command", Command: "trip", CountsEarly: true,
		Conditions: Conditions{Has: []string{"900-spike"}, Missing: []string{"900-tripped"}},
		Actions:    []ActionDef{{Grant: "900-tripped"}, {SendText: "Down it goes."}},
	}
	if mut != nil {
		mut(&t)
	}
	return &Quest{
		QuestId: 900, Name: "Early",
		Steps:    []QuestStep{{Id: "start"}, {Id: "spike"}, {Id: "tripped"}, {Id: "end"}},
		Triggers: []TriggerDef{t},
	}
}

func TestValidateEarly_AllowedShapes(t *testing.T) {
	for _, tc := range []struct {
		name string
		mut  func(t *TriggerDef)
	}{
		{"command with actor", nil},
		{"command_issued", func(t *TriggerDef) { t.Event = "command_issued" }},
		{"look_at", func(t *TriggerDef) { t.Event, t.Command, t.Room, t.Noun = EventLookAt, "", 5, "guide" }},
		{"search_at", func(t *TriggerDef) { t.Event, t.Command, t.Room, t.Noun = EventSearchAt, "", 5, "stone" }},
		{"mob_death", func(t *TriggerDef) { t.Event, t.Command, t.Mob = "mob_death", "", 9110 }},
		{"npc_say and early_line", func(t *TriggerDef) {
			t.EarlyLine = "You already took it down."
			t.Actions = append(t.Actions, ActionDef{NpcSay: &NpcSayDef{Mob: 9491, Lines: []SayLineDef{{Text: "Good."}}}})
		}},
	} {
		if err := earlyQuest(tc.mut).Validate(); err != nil {
			t.Errorf("%s refused: %v", tc.name, err)
		}
	}
}

func TestValidateEarly_Refusals(t *testing.T) {
	for _, tc := range []struct {
		name string
		mut  func(t *TriggerDef)
		want string
	}{
		{"early_line alone", func(t *TriggerDef) { t.CountsEarly, t.EarlyLine = false, "x" },
			"early_line needs counts_early"},
		{"room_enter", func(t *TriggerDef) { t.Event, t.Command, t.Room = "room_enter", "", 5 },
			"counts_early on a room_enter trigger"},
		{"topic_heard", func(t *TriggerDef) { t.Event, t.Command, t.Mob, t.Topic = "topic_heard", "", 9491, "asked_28" },
			"counts_early on a topic_heard trigger"},
		{"count", func(t *TriggerDef) { t.Count = 2 },
			"counts_early with count"},
		{"in_room", func(t *TriggerDef) { t.Conditions.InRoom = 5 },
			"counts_early allows only has and missing"},
		{"has_flag", func(t *TriggerDef) { t.Conditions.HasFlag = map[string]string{"900-x": "y"} },
			"counts_early allows only has and missing"},
		{"has_item", func(t *TriggerDef) { t.Conditions.HasItem = 7 },
			"counts_early allows only has and missing"},
		{"has on another quest", func(t *TriggerDef) { t.Conditions.Has = []string{"31-end", "900-spike"} },
			`has "31-end" is not a step of quest 900`},
		{"no grant", func(t *TriggerDef) { t.Actions = []ActionDef{{SendText: "x"}} },
			"grants no step"},
		{"two grants", func(t *TriggerDef) { t.Actions = append(t.Actions, ActionDef{Grant: "900-end"}) },
			"must grant exactly one step"},
		{"another quest's grant", func(t *TriggerDef) { t.Actions = []ActionDef{{Grant: "31-start"}} },
			`grant "31-start" is not a step of quest 900`},
		{"observer", func(t *TriggerDef) { t.Actions = append(t.Actions, ActionDef{RoomText: "{actor} trips it."}) },
			"does more than grant, actor and npc_say"},
		{"give_item", func(t *TriggerDef) { t.Actions = append(t.Actions, ActionDef{GiveItem: 7}) },
			"does more than grant, actor and npc_say"},
		{"set_flag", func(t *TriggerDef) {
			t.Actions = append(t.Actions, ActionDef{SetFlag: &QuestFlagAction{Key: "x", Value: "y"}})
		}, "does more than grant, actor and npc_say"},
	} {
		err := earlyQuest(tc.mut).Validate()
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: got %v, want %q", tc.name, err, tc.want)
		}
	}
}

// A remembered action must never choose a branch for the player.
func TestValidateEarly_RefusesABranchedStep(t *testing.T) {
	q := &Quest{
		QuestId: 901, Name: "Fork",
		Steps: []QuestStep{{Id: "start"}, {Id: "left", Branch: "left"}, {Id: "right", Branch: "right"}, {Id: "end"}},
		Flags: []QuestFlagDef{{Key: "side", Values: []string{"left", "right"}}},
		Triggers: []TriggerDef{{
			Event: "command", Command: "go", CountsEarly: true,
			Conditions: Conditions{Has: []string{"901-start"}, Missing: []string{"901-left"}},
			Actions:    []ActionDef{{Grant: "901-left"}},
		}},
	}
	err := q.Validate()
	if err == nil || !strings.Contains(err.Error(), `step "left" is on branch "left"`) {
		t.Fatalf("got %v, want the branched step refused", err)
	}
	q.Triggers[0].CountsEarly = false
	if err := q.Validate(); err != nil {
		t.Fatalf("control: the same quest without counts_early is valid: %v", err)
	}
}

// Memory is keyed by step, so two opted-in triggers for one step would
// replay whichever comes first in the file, not the one the player did.
func TestValidateEarly_OneOptedInTriggerPerStep(t *testing.T) {
	q := earlyQuest(nil)
	kick := q.Triggers[0]
	kick.Command = "kick"
	q.Triggers = append(q.Triggers, kick)
	err := q.Validate()
	if err == nil || !strings.Contains(err.Error(), `triggers 0 and 1 both count early for step "900-tripped"`) {
		t.Fatalf("got %v, want two opted-in triggers for one step refused", err)
	}
	q.Triggers[1].CountsEarly = false
	if err := q.Validate(); err != nil {
		t.Fatalf("control: one opted-in alternative is fine: %v", err)
	}
}

// The memory is cleared at end and not remembered after it.
func TestValidateEarly_NeedsAnEndStep(t *testing.T) {
	q := earlyQuest(nil)
	q.Steps = q.Steps[:3]
	err := q.Validate()
	if err == nil || !strings.Contains(err.Error(), "counts_early needs the quest to have an end step") {
		t.Fatalf("got %v, want a quest without end refused", err)
	}
}

// The quest editor saves through JSON (quests.SaveQuest); the fields must
// survive it.
func TestEarlyFields_SurviveJSON(t *testing.T) {
	in := TriggerDef{Event: "command", CountsEarly: true, EarlyLine: "Already done."}
	b, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"counts_early":true`) || !strings.Contains(string(b), `"early_line":"Already done."`) {
		t.Fatalf("json is %s", b)
	}
	var out TriggerDef
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	if !out.CountsEarly || out.EarlyLine != "Already done." {
		t.Fatalf("round trip lost the fields: %+v", out)
	}
}
```

`NpcSayDef{Mob, Lines []SayLineDef}` is `internal/quests/triggers.go:218`.

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/quests/ -run "TestValidateEarly|TestEarlyFields" -count=1`
Expected: build failure, `unknown field CountsEarly in struct literal`.

- [ ] **Step 3: Add the fields**

In `internal/quests/triggers.go`, after the `HeldLine` field of `TriggerDef`:

```go
	CountsEarly  bool        `yaml:"counts_early,omitempty" json:"counts_early,omitempty"`   // remembered when its action comes before its step, fired when the step opens (spec 2026-12-09)
	EarlyLine    string      `yaml:"early_line,omitempty" json:"early_line,omitempty"`       // counts_early: said when a remembered action counts
```

Run `gofmt -l internal/quests` afterwards; align with the block if gofmt asks.

- [ ] **Step 4: Write the loader rules**

Create `internal/quests/early.go`:

```go
package quests

import (
	"fmt"
	"reflect"
)

// earlyEvents are the events whose triggers may count early: an action the
// player takes. A room entry, a gate, a talk, a gain or a grant is not
// remembered (spec 2026-12-09, "Decisions taken without asking").
var earlyEvents = map[string]bool{
	"command": true, "command_issued": true, EventLookAt: true, EventSearchAt: true, "mob_death": true,
}

// validateEarly checks counts_early and early_line. A trigger that counts
// early is remembered when its action happens before its step and fires when
// the step opens, so everything it reads or does must still be right at that
// later moment, in the room where the step opened. It runs after
// prepareBranches: it reads the granted step's branch.
func (r *Quest) validateEarly(t TriggerDef) error {
	if t.EarlyLine != "" && !t.CountsEarly {
		return fmt.Errorf("early_line needs counts_early (it is said when an action done early counts)")
	}
	if !t.CountsEarly {
		return nil
	}
	if !earlyEvents[t.Event] {
		return fmt.Errorf("counts_early on a %s trigger: only command, command_issued, look_at, search_at and mob_death can count early", t.Event)
	}
	if t.Count != 0 {
		return fmt.Errorf("counts_early with count: one remembered action cannot stand for a tally")
	}
	rest := t.Conditions
	rest.Has, rest.Missing = nil, nil
	if !reflect.ValueOf(rest).IsZero() {
		return fmt.Errorf("counts_early allows only has and missing conditions: any other is judged when the step opens, not when the action happened")
	}
	for _, tok := range t.Conditions.Has {
		if id, step := TokenToParts(tok); id != r.QuestId || r.stepIndex(step) < 0 {
			return fmt.Errorf("counts_early: has %q is not a step of quest %d; only the trigger's own quest's step starts retry it", tok, r.QuestId)
		}
	}
	grant := ""
	for i, a := range t.Actions {
		if a.Grant != "" {
			if grant != "" {
				return fmt.Errorf("counts_early: the trigger grants %q and %q; it must grant exactly one step", grant, a.Grant)
			}
			grant = a.Grant
		}
		a.Grant, a.SendText, a.NpcSay = "", "", nil
		if !reflect.ValueOf(a).IsZero() {
			return fmt.Errorf("counts_early: action %d does more than grant, actor and npc_say; a remembered trigger fires when its step opens, in that moment's room", i)
		}
	}
	if grant == "" {
		return fmt.Errorf("counts_early: the trigger grants no step")
	}
	id, step := TokenToParts(grant)
	if id != r.QuestId || r.stepIndex(step) < 0 {
		return fmt.Errorf("counts_early: grant %q is not a step of quest %d", grant, r.QuestId)
	}
	if s, _ := r.Step(step); s.Branch != "" {
		return fmt.Errorf("counts_early: step %q is on branch %q; a remembered action must never choose a branch", step, s.Branch)
	}
	if r.stepIndex("end") < 0 {
		return fmt.Errorf("counts_early needs the quest to have an end step (the memory is cleared there)")
	}
	return nil
}

// validateEarlyQuest runs validateEarly on every trigger, then refuses two
// counts_early triggers that grant one step: the memory is keyed by step, so
// a replay would fire whichever comes first in the file, not the action the
// player did.
func (r *Quest) validateEarlyQuest() error {
	byStep := map[string]int{}
	for i, t := range r.Triggers {
		if err := r.validateEarly(t); err != nil {
			return fmt.Errorf("quest %d (%s): trigger %d: %w", r.QuestId, r.Name, i, err)
		}
		if !t.CountsEarly {
			continue
		}
		for _, a := range t.Actions {
			if a.Grant == "" {
				continue
			}
			if j, ok := byStep[a.Grant]; ok {
				return fmt.Errorf("quest %d (%s): triggers %d and %d both count early for step %q; opt in one of them", r.QuestId, r.Name, j, i, a.Grant)
			}
			byStep[a.Grant] = i
		}
	}
	return nil
}
```

`reflect.Value.IsZero` treats nil slices and nil maps as zero and covers any
condition or action field added later, so a new field is refused until
someone decides it replays safely.

- [ ] **Step 5: Call it from Validate**

In `internal/quests/quests.go`, `Validate`, directly after the loop headed
`// Validate grant tokens reference valid steps (only for this quest's own tokens)`
and before `// Room text must name who acted`:

```go
	// Actions done early; see early.go.
	if err := r.validateEarlyQuest(); err != nil {
		return err
	}
```

- [ ] **Step 6: Run the tests**

Run: `go test ./internal/quests/ -count=1`
Expected: PASS, the whole package (the shipped-quest tests load every quest
file, and none uses the fields yet).

- [ ] **Step 7: Commit**

```bash
git add internal/quests/triggers.go internal/quests/early.go internal/quests/quests.go internal/quests/early_test.go
git commit -F - <<'EOF'
feat(quests): counts_early and early_line, with the loader rules

A trigger that counts early is remembered when its action comes before its
step and fires when the step opens. The loader refuses it wherever that
replay could be wrong: another event kind, a count, a condition other than
has and missing (or a has on another quest), an action other than grant,
actor and npc_say, a grant that is not exactly one step of its own quest,
a branched step, a quest with no end step, or a second opted-in trigger
for the same step.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 2: The saved memory on the character

**Files:**
- Modify: `internal/characters/character.go` (after the `QuestStepCounts` field)
- Create: `internal/characters/quest_early.go`
- Modify: `internal/characters/quests.go` (`GiveQuestToken`, `ClearQuestToken`, `RenameQuestSteps`, `renameQuestSteps`)
- Test: `internal/characters/quest_early_test.go`

- [ ] **Step 0: Pin the rename behaviour before the refactor**

Step 5 moves `renameQuestSteps`' chain-following into a shared helper. Pin
what it does now, first. Create `internal/characters/rename_chains_test.go`:

```go
package characters

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// renameQuestSteps follows rename chains and ignores a rename that changes
// the quest. Pinned before the helper was shared with QuestEarly.
func TestRenameQuestSteps_Chains(t *testing.T) {
	renames := map[string]string{
		"28-a": "28-b", "28-b": "28-c", // two hops
		"28-x": "28-y", "28-y": "28-x", // a cycle
		"31-old": "32-new", // into another quest
		"33-p": "34-q", "34-q": "33-r", // out and back
	}
	progress := map[int]string{28: "a", 31: "old", 33: "p"}
	renameQuestSteps(progress, renames)
	require.Equal(t, map[int]string{28: "c", 31: "old", 33: "r"}, progress)

	cyc := map[int]string{28: "x"}
	renameQuestSteps(cyc, renames)
	require.Contains(t, []string{"x", "y"}, cyc[28], "a cycle stops after len(renames) hops")
}
```

Run: `go test ./internal/characters/ -run TestRenameQuestSteps_Chains -count=1 -v`
on the unchanged code. It must PASS. If an expectation is wrong, correct the
expectation to what the old code does (this test records behaviour, it does
not judge it), then note the change in the task report. After Step 5 it
must still pass unchanged.

- [ ] **Step 1: Write the failing tests**

Create `internal/characters/quest_early_test.go`:

```go
package characters

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/quests"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v2"
)

func seedEarlyQuests(t *testing.T) {
	t.Helper()
	t.Cleanup(quests.SeedQuestsForTest(
		&quests.Quest{QuestId: 28, Name: "Waking",
			Steps: []quests.QuestStep{{Id: "start"}, {Id: "cast_spike"}, {Id: "tripped"}, {Id: "end"}}},
		&quests.Quest{QuestId: 280, Name: "Other",
			Steps: []quests.QuestStep{{Id: "start"}, {Id: "tripped"}, {Id: "end"}}},
	))
}

func TestQuestEarly_RememberedOnceAndForgotten(t *testing.T) {
	c := &Character{}
	require.False(t, c.RemembersEarly("28-tripped"))
	c.RememberEarly("28-tripped")
	c.RememberEarly("28-tripped")
	require.Equal(t, []string{"28-tripped"}, c.QuestEarly, "the same action twice is held once")
	require.True(t, c.RemembersEarly("28-tripped"))
	c.ForgetEarly("28-tripped")
	require.False(t, c.RemembersEarly("28-tripped"))
	require.Nil(t, c.QuestEarly, "an emptied list is dropped")
}

func TestQuestEarly_ClearedWithItsQuestOnly(t *testing.T) {
	seedEarlyQuests(t)
	c := &Character{QuestProgress: map[int]string{28: "start", 280: "start"}}
	c.RememberEarly("28-tripped")
	c.RememberEarly("280-tripped")

	c.ClearQuestToken("28-start")
	require.Equal(t, []string{"280-tripped"}, c.QuestEarly, "ClearQuestToken drops only its quest's tokens; 280 is not 28")

	require.True(t, c.GiveQuestToken("280-tripped"))
	require.Equal(t, []string{"280-tripped"}, c.QuestEarly, "a step short of end keeps the memory")
	require.True(t, c.GiveQuestToken("280-end"))
	require.Nil(t, c.QuestEarly, "reaching end drops the quest's tokens")
}

func TestQuestEarly_KeptOnTheShelf(t *testing.T) {
	seedEarlyQuests(t)
	c := &Character{QuestProgress: map[int]string{28: "cast_spike"}}
	c.RememberEarly("28-tripped")
	require.True(t, c.ShelveQuest(28))
	require.True(t, c.RemembersEarly("28-tripped"), "a shelve keeps the memory, as it keeps counts")
	require.True(t, c.GiveQuestToken("28-start"), "the accept resumes the quest")
	require.True(t, c.RemembersEarly("28-tripped"), "and the resume keeps it")
}

func TestQuestEarly_FollowsAStepRename(t *testing.T) {
	c := &Character{QuestEarly: []string{"28-trip", "28-said", "31-old"}}
	c.RenameQuestSteps(map[string]string{"28-trip": "28-tripped", "31-old": "32-new"})
	require.Equal(t, []string{"28-tripped", "28-said", "31-old"}, c.QuestEarly,
		"a rename moves the token; a rename into another quest is ignored, as for progress")

	c = &Character{QuestEarly: []string{"28-a", "28-c", "28-b"}}
	c.RenameQuestSteps(map[string]string{"28-a": "28-b", "28-b": "28-c"})
	require.Equal(t, []string{"28-c"}, c.QuestEarly, "tokens renamed to one step leave it once")
}

func TestQuestEarly_SurvivesYAMLRoundTrip(t *testing.T) {
	c := &Character{Name: "Malia"}
	c.RememberEarly("28-tripped")
	out, err := yaml.Marshal(c)
	require.NoError(t, err)
	require.Contains(t, string(out), "questearly:")
	var back Character
	require.NoError(t, yaml.Unmarshal(out, &back))
	require.True(t, back.RemembersEarly("28-tripped"))

	out, err = yaml.Marshal(&Character{Name: "Malia"})
	require.NoError(t, err)
	require.NotContains(t, string(out), "questearly")
}
```

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/characters/ -run TestQuestEarly -count=1`
Expected: build failure, `c.RemembersEarly undefined`.

- [ ] **Step 3: Add the field**

In `internal/characters/character.go`, after the `QuestStepCounts` line:

```go
	QuestEarly              []string                       `yaml:"questearly,omitempty"`          // step tokens of actions done before their step, fired when it opens (counts_early, spec 2026-12-09)
```

- [ ] **Step 4: Write the memory**

Create `internal/characters/quest_early.go`:

```go
package characters

import (
	"slices"
	"strconv"
	"strings"
)

// QuestEarly holds the step tokens of actions a player did before their step
// opened, for triggers that count early (questengine/early.go). The quest
// engine remembers and forgets through these methods; the quest paths below
// clear a quest's tokens when its run ends.

// RememberEarly records token, once.
func (c *Character) RememberEarly(token string) {
	if !slices.Contains(c.QuestEarly, token) {
		c.QuestEarly = append(c.QuestEarly, token)
	}
}

// RemembersEarly reports whether token is remembered.
func (c *Character) RemembersEarly(token string) bool {
	return slices.Contains(c.QuestEarly, token)
}

// ForgetEarly drops token.
func (c *Character) ForgetEarly(token string) {
	c.QuestEarly = slices.DeleteFunc(c.QuestEarly, func(t string) bool { return t == token })
	if len(c.QuestEarly) == 0 {
		c.QuestEarly = nil
	}
}

// clearQuestEarly drops every token of questId: the run they belong to is
// over (end reached, or the quest removed). A shelve keeps them.
func (c *Character) clearQuestEarly(questId int) {
	prefix := strconv.Itoa(questId) + "-"
	c.QuestEarly = slices.DeleteFunc(c.QuestEarly, func(t string) bool { return strings.HasPrefix(t, prefix) })
	if len(c.QuestEarly) == 0 {
		c.QuestEarly = nil
	}
}

// renameQuestEarly moves remembered tokens through the step-id manifest's
// renames, as RenameQuestSteps moves progress and the shelf. Two old tokens
// renamed to one new token leave it once.
func (c *Character) renameQuestEarly(renames map[string]string) {
	if len(renames) == 0 || len(c.QuestEarly) == 0 {
		return
	}
	seen := map[string]bool{}
	renamed := c.QuestEarly[:0]
	for _, tok := range c.QuestEarly {
		n := renamedToken(tok, renames)
		if !seen[n] {
			seen[n] = true
			renamed = append(renamed, n)
		}
	}
	c.QuestEarly = renamed
}
```

- [ ] **Step 5: One rename helper, and the clearing calls**

In `internal/characters/quests.go`, replace `renameQuestSteps` with a version
that calls a shared helper, and add the helper below it:

```go
func renameQuestSteps(progress map[int]string, renames map[string]string) {
	if len(renames) == 0 || len(progress) == 0 {
		return
	}
	for qid, step := range progress {
		_, nstep := quests.TokenToParts(renamedToken(quests.PartsToToken(qid, step), renames))
		progress[qid] = nstep
	}
}

// renamedToken follows tok through the step-id manifest's renames, chains
// included. A rename that changes the quest id is ignored: a step cannot move
// between quests, so tok comes back unchanged.
func renamedToken(tok string, renames map[string]string) string {
	qid, _ := quests.TokenToParts(tok)
	n := tok
	for hops := 0; hops < len(renames); hops++ {
		next, ok := renames[n]
		if !ok {
			break
		}
		n = next
	}
	if nid, _ := quests.TokenToParts(n); nid != qid {
		return tok
	}
	return n
}
```

This keeps the old behaviour exactly: before, a cross-quest rename left
`progress[qid]` unchanged, and now `renamedToken` returns the old token, whose
step is the old step.

In `RenameQuestSteps`, add after the two existing lines:

```go
	c.renameQuestEarly(renames)
```

In `GiveQuestToken`, inside `if quests.IsTokenAfterOnPath(...) {`, after
`c.clearQuestStepCounts(questId)`:

```go
		if newStep == `end` {
			c.clearQuestEarly(questId)
		}
```

In `ClearQuestToken`, after `c.clearQuestStepCounts(questId)`:

```go
	c.clearQuestEarly(questId)
```

- [ ] **Step 6: Run the package**

Run: `go test ./internal/characters/ -count=1`
Expected: PASS, including the existing rename tests
(`grep -rn "RenameQuestSteps" internal/characters/*_test.go` lists them).

- [ ] **Step 7: Commit**

```bash
git add internal/characters/character.go internal/characters/quest_early.go internal/characters/quests.go internal/characters/quest_early_test.go internal/characters/rename_chains_test.go
git commit -F - <<'EOF'
feat(characters): QuestEarly, the saved memory of actions done early

Remembered step tokens survive logout. Reaching end or removing the quest
clears its tokens; a shelve keeps them, as it keeps counts. A step rename
moves them, through one rename helper now shared with progress and the
shelf.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 3: The engine helper, behind one step-start entry point

**Files:**
- Create: `internal/questengine/early.go`
- Create: `internal/questengine/stepstart.go`
- Modify: `internal/questengine/guards.go` (`EvalGuard` struct)
- Modify: `internal/questengine/engine.go` (`indexedTrigger`, `Engine`, `NewEngine`, `RegisterQuest`, `evaluate`, `fire`)
- Modify: `internal/questengine/bridge.go`
- Test: `internal/questengine/early_test.go`

- [ ] **Step 1: Write the failing tests**

Create `internal/questengine/early_test.go`:

```go
package questengine

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// earlyMemo is a mock EarlyRecorder.
type earlyMemo struct{ tokens []string }

func (m *earlyMemo) RememberEarly(tok string) {
	if !slices.Contains(m.tokens, tok) {
		m.tokens = append(m.tokens, tok)
	}
}
func (m *earlyMemo) RemembersEarly(tok string) bool { return slices.Contains(m.tokens, tok) }
func (m *earlyMemo) ForgetEarly(tok string) {
	m.tokens = slices.DeleteFunc(m.tokens, func(s string) bool { return s == tok })
}

// earlyPlayer is the full mock player with a memory.
type earlyPlayer struct {
	*fullMockPlayer
	*earlyMemo
}

// newEarlyPlayer holds quest 700 at start.
func newEarlyPlayer() *earlyPlayer {
	p := &earlyPlayer{fullMockPlayer: newFullMockPlayer(100), earlyMemo: &earlyMemo{}}
	p.quests["700-start"] = true
	return p
}

// earlyQuest700: spike opens trip; trip opens flee; flee opens finish. Trip
// and flee count early; spike does not. mut changes the quest for a case.
func earlyQuest700(mut func(q *QuestDef)) *QuestDef {
	q := &QuestDef{
		QuestId: 700, Name: "Proving",
		Steps: []QuestStep{{Id: "start"}, {Id: "spike"}, {Id: "tripped"}, {Id: "fled"}, {Id: "end"}},
		Triggers: []TriggerDef{
			{Event: "command", Command: "spike",
				Conditions: Conditions{Has: []string{"700-start"}, Missing: []string{"700-spike"}},
				Actions:    []ActionDef{{Grant: "700-spike"}, {SendText: "Spike lands."}}},
			{Event: "command", Command: "trip", CountsEarly: true,
				Conditions: Conditions{Has: []string{"700-spike"}, Missing: []string{"700-tripped"}},
				Actions:    []ActionDef{{Grant: "700-tripped"}, {SendText: "Down it goes."}}},
			{Event: "command", Command: "flee", CountsEarly: true,
				Conditions: Conditions{Has: []string{"700-tripped"}, Missing: []string{"700-fled"}},
				Actions:    []ActionDef{{Grant: "700-fled"}, {SendText: "You break away."}}},
			{Event: "command", Command: "finish",
				Conditions: Conditions{Has: []string{"700-fled"}, Missing: []string{"700-end"}},
				Actions:    []ActionDef{{Grant: "700-end"}}},
		},
	}
	if mut != nil {
		mut(q)
	}
	return q
}

func earlyEngine(q *QuestDef) *Engine {
	e := NewEngine()
	e.RegisterQuest(q)
	return e
}

func doCommand(e *Engine, p PlayerState, ctx ActionContext, cmd string) {
	e.Notify("command", EventDetails{UserId: 1, Command: cmd, TargetKind: "none"}, p, ctx)
}

// Malia's case: the trip done while the spike was asked for counts the moment
// the trip step opens, and its own line plays after the spike's.
func TestEarly_RememberedThenFiredWhenTheStepOpens(t *testing.T) {
	e := earlyEngine(earlyQuest700(nil))
	p := newEarlyPlayer()
	ctx := newFullMockActionContext(1, p.fullMockPlayer)

	doCommand(e, p, ctx, "trip")
	require.False(t, p.HasQuest("700-tripped"), "the trip does not count yet")
	require.Equal(t, []string{"700-tripped"}, p.tokens, "it is remembered")

	doCommand(e, p, ctx, "spike")
	assert.True(t, p.HasQuest("700-tripped"), "it counts when its step opens")
	assert.Empty(t, p.tokens, "and is forgotten once it counted")
	assert.Equal(t, []string{"Spike lands.", "Down it goes."}, ctx.sentTexts)
}

// A burst: every remembered step fires in step order.
func TestEarly_ABurstFiresInStepOrder(t *testing.T) {
	e := earlyEngine(earlyQuest700(nil))
	p := newEarlyPlayer()
	ctx := newFullMockActionContext(1, p.fullMockPlayer)

	doCommand(e, p, ctx, "flee")
	doCommand(e, p, ctx, "trip")
	require.ElementsMatch(t, []string{"700-fled", "700-tripped"}, p.tokens)

	doCommand(e, p, ctx, "spike")
	assert.True(t, p.HasQuest("700-fled"))
	assert.Empty(t, p.tokens)
	assert.Equal(t, []string{"Spike lands.", "Down it goes.", "You break away."}, ctx.sentTexts)
}

func TestEarly_NotRemembered(t *testing.T) {
	t.Run("not opted in", func(t *testing.T) {
		e := earlyEngine(earlyQuest700(func(q *QuestDef) { q.Triggers[1].CountsEarly = false }))
		p := newEarlyPlayer()
		ctx := newFullMockActionContext(1, p.fullMockPlayer)
		doCommand(e, p, ctx, "trip")
		doCommand(e, p, ctx, "spike")
		assert.Empty(t, p.tokens)
		assert.False(t, p.HasQuest("700-tripped"), "an ordinary trigger still waits for its step")
	})
	t.Run("quest not held", func(t *testing.T) {
		e := earlyEngine(earlyQuest700(nil))
		p := newEarlyPlayer()
		delete(p.quests, "700-start")
		doCommand(e, p, newFullMockActionContext(1, p.fullMockPlayer), "trip")
		assert.Empty(t, p.tokens)
	})
	t.Run("quest finished", func(t *testing.T) {
		e := earlyEngine(earlyQuest700(nil))
		p := newEarlyPlayer()
		p.quests["700-end"] = true
		doCommand(e, p, newFullMockActionContext(1, p.fullMockPlayer), "trip")
		assert.Empty(t, p.tokens)
	})
	t.Run("token already held", func(t *testing.T) {
		e := earlyEngine(earlyQuest700(func(q *QuestDef) { q.Triggers[1].Conditions.Missing = nil }))
		p := newEarlyPlayer()
		p.quests["700-tripped"] = true
		doCommand(e, p, newFullMockActionContext(1, p.fullMockPlayer), "trip")
		assert.Empty(t, p.tokens)
	})
	t.Run("a missing condition blocks it", func(t *testing.T) {
		e := earlyEngine(earlyQuest700(func(q *QuestDef) {
			q.Triggers[1].Conditions.Missing = []string{"700-tripped", "700-fled"}
		}))
		p := newEarlyPlayer()
		p.quests["700-fled"] = true
		doCommand(e, p, newFullMockActionContext(1, p.fullMockPlayer), "trip")
		assert.Empty(t, p.tokens)
	})
	t.Run("a state without a memory", func(t *testing.T) {
		e := earlyEngine(earlyQuest700(nil))
		p := newFullMockPlayer(100)
		p.quests["700-start"] = true
		ctx := newFullMockActionContext(1, p)
		doCommand(e, p, ctx, "trip")
		doCommand(e, p, ctx, "spike")
		assert.False(t, p.HasQuest("700-tripped"), "nothing to remember with, nothing fires")
	})
}

// sameChain runs commands one after another under one guard, as one event's
// chain: no fresh evaluation between them.
func sameChain(e *Engine, p PlayerState, ctx ActionContext, guard *EvalGuard, cmds ...string) {
	for _, c := range cmds {
		e.evaluate("command", EventDetails{UserId: 1, Command: c, TargetKind: "none"}, p, ctx, guard)
	}
}

// A remembered trigger that fires normally later in the same chain is
// forgotten by fire itself: with the step start cut off by the depth limit,
// no early loop runs to sweep it.
func TestEarly_ForgottenWhenItFiresNormallyInTheSameChain(t *testing.T) {
	e := earlyEngine(earlyQuest700(nil))
	p := newEarlyPlayer()
	ctx := newFullMockActionContext(1, p.fullMockPlayer)
	doCommand(e, p, ctx, "trip")
	require.Equal(t, []string{"700-tripped"}, p.tokens)

	guard := NewEvalGuard(1)
	sameChain(e, p, ctx, guard, "spike", "trip")
	require.True(t, guard.DepthExceeded(), "premise: no step start ran")
	assert.True(t, p.HasQuest("700-tripped"))
	assert.Empty(t, p.tokens, "fire forgot it")
}

// A step reached through a trigger that does not count early is forgotten
// too: forgetting goes by the steps a firing trigger grants.
func TestEarly_ForgottenWhenAnotherTriggerGrantsTheStep(t *testing.T) {
	e := earlyEngine(earlyQuest700(func(q *QuestDef) {
		q.Triggers = append(q.Triggers, TriggerDef{Event: "command", Command: "kick",
			Conditions: Conditions{Has: []string{"700-spike"}, Missing: []string{"700-tripped"}},
			Actions:    []ActionDef{{Grant: "700-tripped"}}})
	}))
	p := newEarlyPlayer()
	ctx := newFullMockActionContext(1, p.fullMockPlayer)
	doCommand(e, p, ctx, "trip")

	guard := NewEvalGuard(1)
	sameChain(e, p, ctx, guard, "spike", "kick")
	assert.True(t, p.HasQuest("700-tripped"), "the kick granted the step")
	assert.Empty(t, p.tokens, "and the remembered trip is forgotten with it")
}

// early_line is said before the trigger's own actions.
func TestEarly_EarlyLineIsSaid(t *testing.T) {
	e := earlyEngine(earlyQuest700(func(q *QuestDef) { q.Triggers[1].EarlyLine = "You already tripped it." }))
	p := newEarlyPlayer()
	ctx := newFullMockActionContext(1, p.fullMockPlayer)
	doCommand(e, p, ctx, "trip")
	doCommand(e, p, ctx, "spike")
	assert.Equal(t, []string{"Spike lands.", "You already tripped it.", "Down it goes."}, ctx.sentTexts)
}

// The burst is flat: every remembered step fires one level below the step
// start that runs the loop. A nested burst of two would need 4 levels
// (spike, its step start, trip's, flee's); the flat one needs 3.
func TestEarly_ABurstStaysOneLevelDeep(t *testing.T) {
	e := earlyEngine(earlyQuest700(nil))
	p := newEarlyPlayer()
	ctx := newFullMockActionContext(1, p.fullMockPlayer)
	doCommand(e, p, ctx, "flee")
	doCommand(e, p, ctx, "trip")

	guard := NewEvalGuard(3)
	e.evaluate("command", EventDetails{UserId: 1, Command: "spike", TargetKind: "none"}, p, ctx, guard)
	assert.True(t, p.HasQuest("700-fled"))
	assert.False(t, guard.DepthExceeded(), "the burst fits in 3 levels")
}

// When the depth limit stops the step start, nothing fires and nothing is
// lost: the memory stays, and a later normal fire forgets it.
func TestEarly_ADepthStopKeepsTheMemory(t *testing.T) {
	e := earlyEngine(earlyQuest700(nil))
	p := newEarlyPlayer()
	ctx := newFullMockActionContext(1, p.fullMockPlayer)
	doCommand(e, p, ctx, "trip")

	guard := NewEvalGuard(1)
	e.evaluate("command", EventDetails{UserId: 1, Command: "spike", TargetKind: "none"}, p, ctx, guard)
	require.True(t, p.HasQuest("700-spike"))
	require.True(t, guard.DepthExceeded(), "premise: the step start was cut off")
	assert.False(t, p.HasQuest("700-tripped"))
	assert.Equal(t, []string{"700-tripped"}, p.tokens, "the memory stays")

	doCommand(e, p, ctx, "trip")
	assert.True(t, p.HasQuest("700-tripped"), "the trip now fires normally")
	assert.Empty(t, p.tokens, "and its normal fire forgets the memory")
}

// A held item at the outer step start opens a step before the burst. That
// nested step start must only queue, not run a loop of its own a level
// deeper: the burst still fits in 3 levels.
func TestEarly_AHeldGrantAtTheOuterStepStartDoesNotDeepenTheBurst(t *testing.T) {
	q := &QuestDef{
		QuestId: 703, Name: "Pack",
		Steps: []QuestStep{{Id: "start"}, {Id: "spike"}, {Id: "got"}, {Id: "tripped"}, {Id: "fled"}, {Id: "end"}},
		Triggers: []TriggerDef{
			{Event: "command", Command: "spike",
				Conditions: Conditions{Has: []string{"703-start"}, Missing: []string{"703-spike"}},
				Actions:    []ActionDef{{Grant: "703-spike"}}},
			{Event: "item_gain", Item: 55,
				Conditions: Conditions{Has: []string{"703-spike"}, Missing: []string{"703-got"}},
				Actions:    []ActionDef{{Grant: "703-got"}}},
			{Event: "command", Command: "trip", CountsEarly: true,
				Conditions: Conditions{Has: []string{"703-got"}, Missing: []string{"703-tripped"}},
				Actions:    []ActionDef{{Grant: "703-tripped"}}},
			{Event: "command", Command: "flee", CountsEarly: true,
				Conditions: Conditions{Has: []string{"703-tripped"}, Missing: []string{"703-fled"}},
				Actions:    []ActionDef{{Grant: "703-fled"}}},
		},
	}
	e := earlyEngine(q)
	p := &earlyPlayer{fullMockPlayer: newFullMockPlayer(100), earlyMemo: &earlyMemo{}}
	p.quests["703-start"] = true
	p.items[55] = true
	ctx := newFullMockActionContext(1, p.fullMockPlayer)
	doCommand(e, p, ctx, "flee")
	doCommand(e, p, ctx, "trip")

	guard := NewEvalGuard(3)
	sameChain(e, p, ctx, guard, "spike")
	assert.True(t, p.HasQuest("703-fled"))
	assert.False(t, guard.DepthExceeded(), "the burst ran at the outer step start, not under the held grant")
}

// Each step a burst opens still gets its own step-start checks: here the
// step after the trip is an item the player already holds.
func TestEarly_ABurstStillRunsHeldAtEachStep(t *testing.T) {
	e := earlyEngine(earlyQuest700(func(q *QuestDef) {
		q.Triggers[2] = TriggerDef{Event: "item_gain", Item: 55,
			Conditions: Conditions{Has: []string{"700-tripped"}, Missing: []string{"700-fled"}},
			Actions:    []ActionDef{{Grant: "700-fled"}}}
	}))
	p := newEarlyPlayer()
	p.items[55] = true
	ctx := newFullMockActionContext(1, p.fullMockPlayer)
	doCommand(e, p, ctx, "trip")
	doCommand(e, p, ctx, "spike")
	assert.True(t, p.HasQuest("700-fled"), "the held item counted at the step the burst opened")
}

// A step another quest opens inside a burst still gets its early pass.
func TestEarly_AnotherQuestOpenedInsideABurst(t *testing.T) {
	e := earlyEngine(earlyQuest700(nil))
	e.RegisterQuest(&QuestDef{
		QuestId: 701, Name: "Echo",
		Steps: []QuestStep{{Id: "start"}, {Id: "heard"}, {Id: "end"}},
		Triggers: []TriggerDef{
			{Event: "quest_granted", QuestToken: "700-tripped",
				Conditions: Conditions{Has: []string{"701-start"}, Missing: []string{"701-heard"}},
				Actions:    []ActionDef{{Grant: "701-heard"}}},
			{Event: "command", Command: "listen", CountsEarly: true,
				Conditions: Conditions{Has: []string{"701-heard"}, Missing: []string{"701-end"}},
				Actions:    []ActionDef{{Grant: "701-end"}}},
		},
	})
	p := newEarlyPlayer()
	p.quests["701-start"] = true
	ctx := newFullMockActionContext(1, p.fullMockPlayer)
	doCommand(e, p, ctx, "listen")
	doCommand(e, p, ctx, "trip")
	require.ElementsMatch(t, []string{"701-end", "700-tripped"}, p.tokens)

	doCommand(e, p, ctx, "spike")
	assert.True(t, p.HasQuest("700-tripped"))
	assert.True(t, p.HasQuest("701-heard"), "premise: the burst's grant opened 701's step")
	assert.True(t, p.HasQuest("701-end"), "701's remembered listen fired")
	assert.Empty(t, p.tokens)
}
```

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/questengine/ -run TestEarly_ -count=1`
Expected: the tests compile (`CountsEarly` exists since Task 1, and
`evaluate`, `NewEvalGuard` and `DepthExceeded` already exist) and FAIL at
"it is remembered", because nothing reads the field yet. A compile error
instead means a name in the test is wrong: stop and read it.

- [ ] **Step 3: The guard's early pass state**

In `internal/questengine/guards.go`, add a field to `EvalGuard` after `trace`:

```go
	early        earlyPass       // the step-start loop for actions done early; see early.go
```

`NewEvalGuard` needs no change: the zero `earlyPass` is idle.

- [ ] **Step 4: Write early.go**

Create `internal/questengine/early.go`:

```go
package questengine

import (
	"slices"

	"github.com/GoMudEngine/GoMud/internal/narration"
	"github.com/GoMudEngine/GoMud/internal/quests"
	"github.com/GoMudEngine/GoMud/internal/textutil"
)

// Actions done early (spec docs/superpowers/specs/2026-12-09-quest-early-
// actions-design.md). A trigger with counts_early is remembered when its
// action happens before its step opens, and fires the moment the step
// opens. Everything about it lives in this file: fire calls rememberEarly
// when the trigger's conditions fail and forgetEarly once its grant has
// landed, and atStepStart (stepstart.go) calls queueEarly at every step
// start and drainEarly at the outermost one.

// EarlyRecorder is implemented by player states that can remember a step
// token across events (GameBridge, on the saved character). A state without
// it remembers nothing, and nothing fires early.
type EarlyRecorder interface {
	RememberEarly(token string)
	RemembersEarly(token string) bool
	ForgetEarly(token string)
}

// earlyPass is one evaluation's early loop. running is set by the outermost
// step start (atStepStart) for as long as it runs, so every step start
// nested inside it, whether a held, explore or remembered grant opened it,
// only queues its quest; queue holds the quests whose steps opened and still
// need a pass.
type earlyPass struct {
	running bool
	queue   []int
}

// begin marks the outermost step start and reports whether this is it.
func (p *earlyPass) begin() bool {
	if p.running {
		return false
	}
	p.running = true
	return true
}

// end clears the mark the outermost step start set.
func (p *earlyPass) end(outer bool) {
	if outer {
		p.running = false
	}
}

// rememberEarly records t's step when the player did t's action before its
// step opened: t counts early, the player holds the quest, does not hold the
// step, and no missing condition blocks it. fire calls it, and only for the
// trigger's own event (not a held, explore or early replay).
func (e *Engine) rememberEarly(t *indexedTrigger, player PlayerState) {
	if t.earlyToken == "" {
		return
	}
	rec, ok := player.(EarlyRecorder)
	if !ok {
		return
	}
	q := e.quests[t.questId]
	if q == nil || len(q.Steps) == 0 {
		return
	}
	if !player.HasQuest(quests.PartsToToken(t.questId, q.Steps[0].Id)) ||
		player.HasQuest(quests.PartsToToken(t.questId, "end")) {
		return
	}
	if player.HasQuest(t.earlyToken) || !EvalConditions(Conditions{Missing: t.def.Conditions.Missing}, player) {
		return
	}
	rec.RememberEarly(t.earlyToken)
}

// forgetEarly drops every remembered step t's grants have now given the
// player, however t fired and whether or not t counts early: a step reached
// by another trigger is done too.
func forgetEarly(t *indexedTrigger, player PlayerState) {
	rec, ok := player.(EarlyRecorder)
	if !ok {
		return
	}
	for _, a := range t.def.Actions {
		if a.Grant != "" && rec.RemembersEarly(a.Grant) && player.HasQuest(a.Grant) {
			rec.ForgetEarly(a.Grant)
		}
	}
}

// queueEarly notes that the quest whose step just opened needs an early
// pass. atStepStart calls it at every step start.
func (e *Engine) queueEarly(d EventDetails, guard *EvalGuard) {
	questId, _ := quests.TokenToParts(d.QuestToken)
	if len(e.earlyByQuest[questId]) == 0 || slices.Contains(guard.early.queue, questId) {
		return
	}
	guard.early.queue = append(guard.early.queue, questId)
}

// drainEarly fires the remembered triggers of every queued quest. Only the
// outermost step start of an evaluation calls it; a step start nested
// inside (opened by a held, explore or remembered grant) has only queued its
// quest, so every remembered step fires one level below the outermost step
// start however many there are, and a depth limit cannot strand the rest of
// a burst (spec, "No nesting, so depth stays flat").
func (e *Engine) drainEarly(d EventDetails, player PlayerState, ctx ActionContext, guard *EvalGuard) NotifyResult {
	rec, ok := player.(EarlyRecorder)
	if !ok {
		guard.early.queue = nil
		return NotifyResult{}
	}
	result := NotifyResult{}
	for len(guard.early.queue) > 0 {
		qid := guard.early.queue[0]
		guard.early.queue = guard.early.queue[1:]
		for e.fireOneEarly(qid, d, rec, player, ctx, guard, &result) {
		}
	}
	return result
}

// fireOneEarly fires the first remembered trigger of questId, in file order,
// that can fire now, and reports whether one fired. A remembered step the
// player already holds is forgotten on the way.
func (e *Engine) fireOneEarly(questId int, d EventDetails, rec EarlyRecorder, player PlayerState, ctx ActionContext, guard *EvalGuard, result *NotifyResult) bool {
	for _, t := range e.earlyByQuest[questId] {
		if !rec.RemembersEarly(t.earlyToken) {
			continue
		}
		if player.HasQuest(t.earlyToken) {
			rec.ForgetEarly(t.earlyToken)
			continue
		}
		if !e.triggerOpen(t, player) {
			continue
		}
		r := e.fire("early", t, d, player, ctx, guard, func() {
			if t.def.EarlyLine != "" {
				ctx.Narrate(narration.Variants{Actor: textutil.Pool(t.def.EarlyLine)})
			}
		})
		result.merge(r)
		if r.Handled {
			return true
		}
	}
	return false
}

// earlyToken is the step a counts_early trigger grants: its one grant (the
// loader refuses any other shape), or "" for a trigger that does not count
// early.
func earlyToken(t *TriggerDef) string {
	if !t.CountsEarly {
		return ""
	}
	for _, a := range t.Actions {
		if a.Grant != "" {
			return a.Grant
		}
	}
	return ""
}
```

The loop ends: each pass either fires a trigger, which `fire` marks visited
for this evaluation (`guard.MarkVisited` returns false for a second fire,
and `fire` then returns with `Handled` false), or fires none and stops.

Remove the now-unused `slices` import only if `go vet` says so: `queueEarly`
still uses `slices.Contains`.

- [ ] **Step 5: Write stepstart.go**

Create `internal/questengine/stepstart.go`:

```go
package questengine

// atStepStart runs every check a step start makes, in order: the explore
// steps already explored (explore.go), the items already held or worn
// (held.go), and the actions already done (early.go). evaluate calls it on
// every quest_granted; it is the one place a step start is handled.
//
// The outermost step start of an evaluation owns the early loop: every step
// start nested inside it only queues its quest, and the outermost drains
// the queue last, once its own explore and held checks are done.
func (e *Engine) atStepStart(d EventDetails, player PlayerState, ctx ActionContext, guard *EvalGuard) NotifyResult {
	outer := guard.early.begin()
	defer guard.early.end(outer)

	result := e.exploreAtStepStart(d, player, ctx, guard)
	result.merge(e.heldAtStepStart(d, player, ctx, guard))
	e.queueEarly(d, guard)
	if outer {
		result.merge(e.drainEarly(d, player, ctx, guard))
	}
	return result
}
```

- [ ] **Step 6: Wire the engine**

In `internal/questengine/engine.go`:

1. In `indexedTrigger`, after `countKey string`:

```go
	// earlyToken is the step a counts_early trigger grants (early.go); empty
	// for any other trigger.
	earlyToken string
```

2. In `Engine`, after `heldByQuest`:

```go
	// counts_early triggers by quest id, in file order, read as a step
	// starts (drainEarly). They are in triggerIndex too, where the
	// action itself still matches them.
	earlyByQuest map[int][]*indexedTrigger
```

3. In `NewEngine`, add `earlyByQuest: make(map[int][]*indexedTrigger),`.

4. In `RegisterQuest`, after the `heldByQuest` block:

```go
		if it.earlyToken = earlyToken(t); it.earlyToken != "" {
			e.earlyByQuest[q.QuestId] = append(e.earlyByQuest[q.QuestId], it)
		}
```

5. In `evaluate`, replace

```go
	if eventType == "quest_granted" && details.QuestToken != "" {
		result.merge(e.exploreAtStepStart(details, player, ctx, guard))
		result.merge(e.heldAtStepStart(details, player, ctx, guard))
	}
```

with

```go
	if eventType == "quest_granted" && details.QuestToken != "" {
		result.merge(e.atStepStart(details, player, ctx, guard))
	}
```

and update `evaluate`'s doc comment: "a quest_granted event is also a step
start (atStepStart, stepstart.go)".

6. In `fire`, replace

```go
	if !e.triggerOpen(t, player) {
		return result
	}
```

with

```go
	if !e.triggerOpen(t, player) {
		// An action done before its step may count when the step opens
		// (early.go). Only the trigger's own event is an action.
		if eventType == t.def.Event {
			e.rememberEarly(t, player)
		}
		return result
	}
```

and directly after `grantedTokens := e.executeActions(t, ctx, guard, details.UserId)`:

```go
	forgetEarly(t, player)
```

Update `fire`'s doc comment to name the two calls.

- [ ] **Step 7: The bridge remembers on the character**

In `internal/questengine/bridge.go`, after `WearsItem`:

```go
// RememberEarly, RemembersEarly and ForgetEarly keep the steps of actions
// done early on the character, so they survive logout (early.go).
func (b *GameBridge) RememberEarly(token string) { b.user.Character.RememberEarly(token) }

func (b *GameBridge) RemembersEarly(token string) bool {
	return b.user.Character.RemembersEarly(token)
}

func (b *GameBridge) ForgetEarly(token string) { b.user.Character.ForgetEarly(token) }

var _ EarlyRecorder = (*GameBridge)(nil)
```

- [ ] **Step 8: Run the engine tests**

Run: `go test ./internal/questengine/ -run TestEarly_ -count=1 -v`
Expected: every `TestEarly_` PASS.

Then the whole package: `go test ./internal/questengine/ -count=1`
Expected: PASS. Every existing mock player lacks `EarlyRecorder`, so no
existing test changes behaviour. If one fails, read it before changing
anything: it is either a real interaction to report or a mock that now
satisfies the interface by accident.

- [ ] **Step 9: Prove the tests can fail**

Make each change below on its own, run
`go test ./internal/questengine/ -run TestEarly_ -count=1`, confirm the named
test FAILS, and undo the exact line before the next. Record each failure in
the task report. A mutation no test catches is a gap: add the test, do not
skip the row.

| Mutation | Must fail |
|---|---|
| Delete the `e.rememberEarly(t, player)` call in `fire` | `TestEarly_RememberedThenFiredWhenTheStepOpens` |
| Delete the `forgetEarly(t, player)` call in `fire` | `TestEarly_ForgottenWhenItFiresNormallyInTheSameChain` |
| In `forgetEarly`, forget only when `t.earlyToken == a.Grant` | `TestEarly_ForgottenWhenAnotherTriggerGrantsTheStep` |
| In `rememberEarly`, drop the first-step (quest held) check | `TestEarly_NotRemembered/quest_not_held` |
| In `rememberEarly`, drop the `end` check | `TestEarly_NotRemembered/quest_finished` |
| In `rememberEarly`, drop `player.HasQuest(t.earlyToken)` | `TestEarly_NotRemembered/token_already_held` |
| In `rememberEarly`, drop the `Missing` check | `TestEarly_NotRemembered/a_missing_condition_blocks_it` |
| In `atStepStart`, call `drainEarly` when `outer` is false too | `TestEarly_ABurstStaysOneLevelDeep` |
| In `atStepStart`, set the mark in `drainEarly` instead of at entry (`begin` after `heldAtStepStart`) | `TestEarly_AHeldGrantAtTheOuterStepStartDoesNotDeepenTheBurst` |
| In `fire`, remember on every event, not only `t.def.Event` | none expected; this one is a guard against replays re-remembering. Note the result |

- [ ] **Step 10: Commit**

```bash
git add internal/questengine/early.go internal/questengine/stepstart.go internal/questengine/guards.go internal/questengine/engine.go internal/questengine/bridge.go internal/questengine/early_test.go
git commit -F - <<'EOF'
feat(questengine): actions done early count when their step opens

One file, early.go: fire remembers a counts_early trigger whose conditions
fail and forgets it once its grant lands, and a flat loop at the outermost
step start fires the remembered steps one level deep, so a burst cannot
run into the depth limit. stepstart.go is the one step-start entry point:
explore, held, early. The bridge keeps the memory on the character.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 4: Through the real character

**Files:**
- Test: `internal/questengine/early_bridge_test.go`

- [ ] **Step 1: Write the tests**

Create `internal/questengine/early_bridge_test.go`:

```go
package questengine_test

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/questengine"
	"github.com/GoMudEngine/GoMud/internal/quests"
	"github.com/stretchr/testify/require"
)

func bridgeEarlyQuest() *questengine.QuestDef {
	return &questengine.QuestDef{
		QuestId: 702, Name: "Ring",
		Steps: []questengine.QuestStep{{Id: "start"}, {Id: "spike"}, {Id: "tripped"}, {Id: "fled"}, {Id: "end"}},
		Triggers: []questengine.TriggerDef{
			{Event: "command", Command: "accept",
				Actions: []questengine.ActionDef{{Grant: "702-start"}}},
			{Event: "command", Command: "spike",
				Conditions: questengine.Conditions{Has: []string{"702-start"}, Missing: []string{"702-spike"}},
				Actions:    []questengine.ActionDef{{Grant: "702-spike"}}},
			{Event: "command", Command: "trip", CountsEarly: true,
				Conditions: questengine.Conditions{Has: []string{"702-spike"}, Missing: []string{"702-tripped"}},
				Actions:    []questengine.ActionDef{{Grant: "702-tripped"}}},
			{Event: "command", Command: "flee", CountsEarly: true,
				Conditions: questengine.Conditions{Has: []string{"702-tripped"}, Missing: []string{"702-fled"}},
				Actions:    []questengine.ActionDef{{Grant: "702-fled"}}},
		},
	}
}

func seedBridgeEarly(t *testing.T) *questengine.Engine {
	t.Helper()
	mudlog.SetupLogger(nil, "", "", false)
	t.Cleanup(quests.SeedQuestsForTest(&quests.Quest{QuestId: 702, Name: "Ring",
		Steps: []quests.QuestStep{{Id: "start"}, {Id: "spike"}, {Id: "tripped"}, {Id: "fled"}, {Id: "end"}}}))
	e := questengine.NewEngine()
	e.RegisterQuest(bridgeEarlyQuest())
	return e
}

func command(e *questengine.Engine, b *questengine.GameBridge, cmd string) {
	e.Notify("command", questengine.EventDetails{UserId: 1, Command: cmd, TargetKind: "none"}, b, b)
}

func TestEarly_ThroughTheBridgeTheCharacterRemembers(t *testing.T) {
	e := seedBridgeEarly(t)
	u := newBridgeUser(1)
	u.Character.QuestProgress = map[int]string{702: "start"}
	b := questengine.NewGameBridge(u, 1)

	command(e, b, "trip")
	require.Equal(t, []string{"702-tripped"}, u.Character.QuestEarly, "saved on the character")
	command(e, b, "spike")
	require.Equal(t, "tripped", u.Character.QuestProgress[702])
	require.Nil(t, u.Character.QuestEarly)
}

// The memory is kept across a shelve and a resume, and counts at the next
// step start after the resume.
func TestEarly_ThroughTheBridgeKeptAcrossAShelve(t *testing.T) {
	e := seedBridgeEarly(t)
	u := newBridgeUser(1)
	u.Character.QuestProgress = map[int]string{702: "spike"}
	b := questengine.NewGameBridge(u, 1)

	command(e, b, "flee")
	require.Equal(t, []string{"702-fled"}, u.Character.QuestEarly)
	require.True(t, u.Character.ShelveQuest(702))
	command(e, b, "accept")
	require.Equal(t, "spike", u.Character.QuestProgress[702], "premise: the accept resumed the quest where it was")
	require.Equal(t, []string{"702-fled"}, u.Character.QuestEarly, "the resume kept the memory")

	command(e, b, "trip")
	require.Equal(t, "fled", u.Character.QuestProgress[702], "the remembered flee counted when its step opened")
}
```

`newBridgeUser` is in `bridge_test.go` of the same `questengine_test`
package. Each test seeds user id 1 through `NewTestUser` only (no
`SeedUsersForTest`), as `TestHeld_AWieldedItemAdvancesAnEquipStepThroughTheBridge`
does; the grant banner is queued as an event and never read.

- [ ] **Step 2: Run them**

Run: `go test ./internal/questengine/ -run TestEarly_ThroughTheBridge -count=1 -v`
Expected: PASS.

- [ ] **Step 3: Commit**

```bash
git add internal/questengine/early_bridge_test.go
git commit -F - <<'EOF'
test(questengine): actions done early through the real character

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 5: Quest 28 opts in

**Files:**
- Modify: `_datafiles/world/dogmud/quests/28-waking_to_gaius.yaml`
- Test: `internal/questengine/early_quest28_test.go`

- [ ] **Step 1: Write the failing test on the real YAML**

Create `internal/questengine/early_quest28_test.go`:

```go
package questengine

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// earlyOrdered is quest 28's ordered player with a memory.
type earlyOrdered struct {
	*orderedPlayer
	*earlyMemo
}

func newQuest28EarlyWalk(t *testing.T, savedStep string, roomId int) (*Engine, *earlyOrdered, *orderedCtx) {
	t.Helper()
	e, p, ctx := newQuest28Walk(t, savedStep, roomId)
	return e, &earlyOrdered{orderedPlayer: p, earlyMemo: &earlyMemo{}}, ctx
}

// lastSay is the last line Dewey will say, of every npc_say queued.
func lastSay(ctx *orderedCtx) string {
	if len(ctx.npcSays) == 0 {
		return ""
	}
	lines := ctx.npcSays[len(ctx.npcSays)-1].Lines
	return lines[len(lines)-1].Text
}

// Malia's case on the shipped quest: the trip done during the attack lesson
// waits through the attack (its step is not open yet), counts when the spike
// lands, and Dewey's last line asks for the flee.
func TestQuest28Early_TheTripDoneDuringTheAttackLesson(t *testing.T) {
	e, p, ctx := newQuest28EarlyWalk(t, "considered", 6262)
	notify := func(d EventDetails) { d.UserId, d.RoomId = 1, 6262; e.Notify("command", d, p, ctx) }

	notify(EventDetails{Command: "trip"})
	require.Equal(t, "considered", p.step())
	require.Equal(t, []string{"28-tripped"}, p.tokens)

	notify(EventDetails{Command: "attack", MobId: 9614, TargetKind: "mob"})
	require.Equal(t, "attacked", p.step(), "the attack counts; the trip's step is not open yet")
	require.Equal(t, []string{"28-tripped"}, p.tokens, "so the trip stays remembered")

	notify(EventDetails{Command: "cast", Noun: "conviction-spike"})
	require.Equal(t, "tripped", p.step())
	require.Empty(t, p.tokens)
	require.Contains(t, lastSay(ctx), "Type flee")
}

// Every Proving lesson done before its step: they count in step order, in one
// burst, and the last thing Dewey says asks for the flee.
func TestQuest28Early_EveryProvingLessonDoneEarly(t *testing.T) {
	e, p, ctx := newQuest28EarlyWalk(t, "proving_prompt", 6262)
	in := func(event string, d EventDetails) { d.UserId, d.RoomId = 1, 6262; e.Notify(event, d, p, ctx) }

	// Last lesson first, so each is early until the warcry.
	in("command", EventDetails{Command: "trip"})
	in("command", EventDetails{Command: "cast", Noun: "conviction-spike"})
	in("command", EventDetails{Command: "attack", MobId: 9614, TargetKind: "mob"})
	in("command", EventDetails{Command: "consider", MobId: 9614, TargetKind: "mob"})
	in("command_issued", EventDetails{Command: "cooldowns"})
	in("command_issued", EventDetails{Command: "conditions"})
	require.Equal(t, "proving_prompt", p.step(), "nothing counts before the warcry")
	require.Len(t, p.tokens, 6)

	in("command", EventDetails{Command: "warcry"})
	require.Equal(t, "tripped", p.step())
	require.Empty(t, p.tokens)

	// Each lesson's npc_say, warcry to trip, in step order; the last line of
	// each names the next lesson. The YAML's folded double-quoted lines read
	// as single spaces, so "Type\n    cast spike." is "Type cast spike.".
	require.Len(t, ctx.npcSays, 7, "one npc_say per lesson, warcry to trip")
	for i, want := range []string{"conditions to see yours", "what is resting", "Type consider effigy",
		"Type attack effigy", "Type cast spike", "Type trip", "Type flee"} {
		lines := ctx.npcSays[i].Lines
		last := lines[len(lines)-1].Text
		require.True(t, strings.Contains(last, want), "say %d ends %q, want it to name %q", i, last, want)
	}
	require.Contains(t, lastSay(ctx), "Type flee")
}

// A non-fight lesson: say before the speaking room counts on arrival there.
func TestQuest28Early_SayBeforeTheSpeakingRoom(t *testing.T) {
	e, p, ctx := newQuest28EarlyWalk(t, "helped", 6260)
	e.Notify("command", EventDetails{UserId: 1, RoomId: 6260, Command: "say"}, p, ctx)
	require.Equal(t, "helped", p.step())
	require.Equal(t, []string{"28-said"}, p.tokens)

	p.roomId = 6261
	e.Notify("room_enter", EventDetails{UserId: 1, RoomId: 6261}, p, ctx)
	require.Equal(t, "said", p.step(), "the say counted as the speaking lesson opened")
}

// look hands typed (or the highlighted word tapped) before a bare look: the
// look_at comes first, is not open yet and is remembered, the look itself
// then counts the look lesson, and the hands lesson counts with it. One look,
// two lessons, in the same event order the game raises them.
func TestQuest28Early_LookHandsBeforeTheBareLook(t *testing.T) {
	e, p, ctx := newQuest28EarlyWalk(t, "hinted", 6258)
	lookHands := EventDetails{UserId: 1, RoomId: 6258, Noun: "hands", RoomNoun: "hands"}
	require.False(t, e.Notify("look_at", lookHands, p, ctx).Handled, "not open yet, so the look goes on")
	require.Equal(t, []string{"28-examined"}, p.tokens)

	e.Notify("command_issued", EventDetails{UserId: 1, RoomId: 6258, Command: "look", Noun: "hands", RoomNoun: "hands"}, p, ctx)
	require.Equal(t, "examined", p.step(), "the look lesson and the hands lesson both counted")
	require.Empty(t, p.tokens)
	require.Contains(t, lastSay(ctx), "Type look stone", "Dewey's last line is the live lesson")
}

// The flee, the talk lesson and look dewey never count early: look hands is
// the one opted-in trigger for 28-examined.
func TestQuest28Early_WhatDoesNotOptIn(t *testing.T) {
	q := loadQuest28(t)
	opted := 0
	for _, tr := range q.Triggers {
		if tr.Command == "flee" || tr.Event == "topic_heard" || tr.Event == "item_gain" ||
			tr.Event == "room_enter" || (tr.Command == "look" && tr.Mob == 9491) {
			require.False(t, tr.CountsEarly, "%s %s%s must not count early", tr.Event, tr.Command, tr.Noun)
		}
		if tr.CountsEarly {
			opted++
		}
	}
	require.Equal(t, 17, opted, "the 17 action lessons of Task 5 Step 3")
}
```

The seven substrings are read from the last line of each lesson's `npc_say`
in the YAML (`:561` to `:697`, master `4dc8c1002`): warcry "Type conditions
to see yours", conditions "what is resting", cooldowns "Type consider
effigy", consider "Type attack effigy", attack "Type cast spike", spike
"Type trip", trip "Type flee".

- [ ] **Step 2: Run it to see it fail**

Run: `go test ./internal/questengine/ -run TestQuest28Early -count=1`
Expected: FAIL at `it is remembered` / `p.tokens` (quest 28 does not opt in yet).

- [ ] **Step 3: Opt quest 28 in**

In `_datafiles/world/dogmud/quests/28-waking_to_gaius.yaml`, add the line
`    counts_early: true` directly above the `    conditions:` line of each of
these 17 triggers (the line numbers are the `- event:` lines on master):

hint `:213`, look hands `:257`, look `:283`, status `:365`, skills `:392`,
spells `:406`, cast glow `:423`, inventory `:465`, help `:478`, say `:513`,
warcry `:561`, conditions `:575`, cooldowns `:590`, consider `:603`, attack
`:625`, cast spike `:645`, trip `:667`.

Not: the room entries, `look dewey` `:236` (the loader allows one opted-in
trigger per step, and `look hands` is it; correction 4), the `item_gain`
token step `:452`, the `topic_heard` asked step `:530`, the flee `:699`, the
`look_at stone` triggers `:309` and `:325` (they grant nothing).

Above the `triggers:` line (`:172`), add:

```yaml
# Every lesson that is an action counts early (counts_early, owner
# 2026-12-09): one done before its lesson is remembered and counts the moment
# the lesson opens, so a player who trips the effigy during the spike lesson
# is not made to trip again. Each lesson's own line names the next lesson, so
# a burst ends on the live one. The flee, the talk and the room entries do
# not count early.
```

The comment above `:236` ends: "One action per step (#375 phase 7): a
player who types look hands before a bare look is taught look first by the
bare-look trigger below (both of these need 28-looked, so neither fires
yet), then looks at their hands again." With `look hands` counting early that
is no longer true. Replace that sentence, from "One action per step" to the
end of the comment (read the comment first and keep everything before it,
re-wrapping the "(O19)." line), with:

```yaml
  # A player who types look hands before a bare look counts both lessons in
  # that one look: the hands look_at is not open yet, so it is remembered
  # (counts_early) and the look goes on; the bare-look trigger below then
  # opens 28-looked, and the hands lesson counts at once. Only the hands
  # trigger counts early for 28-examined (one per step).
```

- [ ] **Step 4: Run the quest 28 tests and the boot checks**

Run: `go test ./internal/questengine/ -count=1`
Expected: PASS, including every existing `TestQuest28_` test (their players
have no memory).

Run: `go test ./internal/quests/ ./internal/questloop/ ./internal/guards/ -count=1`
Expected: PASS: the loader accepts the 17 triggers, and the loop rules and
guards still hold.

- [ ] **Step 5: Commit**

```bash
git add _datafiles/world/dogmud/quests/28-waking_to_gaius.yaml internal/questengine/early_quest28_test.go
git commit -F - <<'EOF'
feat(quests): Waking to Gaius counts lessons done early

Every lesson that is an action counts early, so a trip done during the
spike lesson counts when the spike lands. The flee, the talk and the room
entries do not. Dewey's lines play in step order and end on the live
lesson.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 6: The gated spine smoke tests

**Files:**
- Create: `coulee_early_actions_smoke_test.go` (repository root, `package main`)

- [ ] **Step 1: Write the tests**

```go
package main

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/behaviortree"
	"github.com/GoMudEngine/GoMud/internal/questengine"
)

// Actions done early (spec 2026-12-09), through the game's own doors: the
// quest door, the bridge, the saved character and the ring's room tree.

// ringFlee asks The Proving's room tree about a flee; true means refused.
// The same probe as TestSmoke_FleeInTheRingWaitsForTheLesson.
func ringFlee(w *spineWalk) bool {
	w.npc(spineDewey)
	w.npc(9614)
	return behaviortree.TryRoomBehavior(6262, behaviortree.EventContext{
		EventType: "room_command", UserId: w.user.UserId, RoomId: 6262, Command: "flee",
	})
}

// Malia's case: a trip done while Dewey asks for the attack (two lessons
// early) waits through the attack, counts the moment the spike lands, and
// the ring then lets the flee through.
func TestSmoke_Quest28TripDoneDuringTheAttackLesson(t *testing.T) {
	w := newSpineWalk(t)
	w.npc(spineDewey)
	w.offer(spineDewey, "waking_offer", "28-start")
	w.lessonsTo("considered")

	w.succeeded("trip")
	w.step(28, "considered", "a trip before the attack")
	if !w.user.Character.RemembersEarly("28-tripped") {
		t.Fatalf("the early trip is not remembered: %v", w.user.Character.QuestEarly)
	}
	if !ringFlee(w) {
		t.Fatal("premise: the ring lets a flee through before the trip counts")
	}

	w.npc(9614)
	w.typed("attack", "effigy")
	w.step(28, "attacked", "the attack, with the trip remembered")
	if !w.user.Character.RemembersEarly("28-tripped") {
		t.Fatal("the trip was dropped before its step opened")
	}

	w.succeeded("cast", questengine.Target{Noun: "conviction-spike"})
	w.step(28, "tripped", "the spike, with the trip done early")
	if w.user.Character.RemembersEarly("28-tripped") {
		t.Fatal("the trip is still remembered after it counted")
	}
	if ringFlee(w) {
		t.Fatal("the ring refused the flee after the early trip counted")
	}
}

// The worst case: every Proving lesson after the consider done early, in
// reverse, then the consider. One step start counts the attack, the spike
// and the trip, and the flee goes through.
func TestSmoke_Quest28EveryProvingLessonDoneEarly(t *testing.T) {
	w := newSpineWalk(t)
	w.npc(spineDewey)
	w.offer(spineDewey, "waking_offer", "28-start")
	w.lessonsTo("asked")

	w.succeeded("warcry")
	w.issued("conditions", "")
	w.issued("cooldowns", "")
	w.step(28, "asked", "three Proving lessons before the ring")

	w.walkTo(6262)
	w.step(28, "checked_cooldowns", "walking into The Proving")
	if !ringFlee(w) {
		t.Fatal("premise: the ring lets a flee through before the lessons")
	}

	w.succeeded("trip")
	w.succeeded("cast", questengine.Target{Noun: "conviction-spike"})
	w.npc(9614)
	w.typed("attack", "effigy")
	w.step(28, "checked_cooldowns", "the trip, spike and attack done early")
	if got := len(w.user.Character.QuestEarly); got != 3 {
		t.Fatalf("remembered %v, want the attack, the spike and the trip", w.user.Character.QuestEarly)
	}

	w.npc(9614)
	w.typed("consider", "effigy")
	w.step(28, "tripped", "the consider, with the rest done early")
	if len(w.user.Character.QuestEarly) != 0 {
		t.Fatalf("remembered after counting: %v", w.user.Character.QuestEarly)
	}
	if ringFlee(w) {
		t.Fatal("the ring refused the flee after the burst")
	}
}

// A say before the speaking room counts as the player walks in.
// look hands typed before the bare look, through the real look command: one
// look counts the look lesson and the hands lesson.
func TestSmoke_Quest28LookHandsBeforeTheBareLook(t *testing.T) {
	w := newSpineWalk(t)
	w.npc(spineDewey)
	w.offer(spineDewey, "waking_offer", "28-start")
	w.lessonsTo("hinted")

	w.typed("look", "hands")
	w.step(28, "examined", "look hands before a bare look")
	if len(w.user.Character.QuestEarly) != 0 {
		t.Fatalf("remembered after counting: %v", w.user.Character.QuestEarly)
	}
}

func TestSmoke_Quest28SayBeforeTheSpeakingRoom(t *testing.T) {
	w := newSpineWalk(t)
	w.npc(spineDewey)
	w.offer(spineDewey, "waking_offer", "28-start")
	w.lessonsTo("helped")

	w.succeeded("say")
	w.step(28, "helped", "a say before the speaking room")
	w.walkTo(6261)
	w.step(28, "said", "walking into the speaking room")
}
```

- [ ] **Step 2: Run them, gated**

Run (Git Bash): `DOGMUD_BOOT_SMOKE=1 go test . -run "TestSmoke_Quest28(TripDoneDuring|EveryProvingLesson|LookHandsBefore|SayBefore)" -count=1 -v`
Expected: PASS.

The attack starts a real fight with the effigy. If the fight's own rounds
change the step under the test (the effigy is a practice target and should
not), stop and report: do not loosen a `step` assertion.

- [ ] **Step 3: Prove each can fail**

Each change on its own; undo the exact line before the next; record each
failure in the task report.

| Change | Must fail, and where |
|---|---|
| Remove `counts_early: true` from the trip trigger (`:667`) | the first test, at "not remembered" |
| Remove `counts_early` from the cast spike trigger (`:645`) | the second test, at the count of 3 |
| Remove `counts_early` from the attack trigger (`:625`) | the second test, at the count of 3 |
| Remove `counts_early: true` from the look hands trigger (`:257`) | the third test, at "examined" |
| Remove `counts_early: true` from the say trigger (`:513`) | the fourth test |

The flee probe is shown both ways inside the tests themselves: refused at
the premise, let through after the trip counts.

- [ ] **Step 4: Run the whole gated smoke suite**

Run: `DOGMUD_BOOT_SMOKE=1 go test . -run TestSmoke -count=1`
Expected: PASS. A real character now remembers, so a smoke test that did a
quest 28 lesson out of order on purpose would now see it count. None is
known (the walks run the lessons in order), but if one fails, stop and
report it: it is a premise change for the owner, not a test to loosen.

- [ ] **Step 5: Commit**

```bash
git add coulee_early_actions_smoke_test.go
git commit -F - <<'EOF'
test(smoke): quest 28 lessons done early, through the game's doors

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 7: How to build with it: context.md files and the authoring skill

**Files:**
- Modify: `internal/quests/context.md` (new section after "### Quest Branches (`branches.go`, #958)")
- Modify: `internal/questengine/context.md` (Files list; new section after "### Areas, counts and explore"; `## Evaluation flow`; `## EvalGuard`; `## GameBridge`; `## Gotchas`)
- Modify: `internal/characters/context.md` (new section after "### The quest shelf")
- Modify: `.claude/skills/dogmud-authoring-quests/SKILL.md` and `.agents/skills/dogmud-authoring-quests/SKILL.md` (new section after "### An item the player already holds")
- Modify: `docs/README.md`

The owner asked (2026-12-09) that these files say how to build quests with
this in future. Each section below is the text to add; adjust only line
references to what the code holds after Tasks 1 to 6.

- [ ] **Step 1: `internal/quests/context.md`**

```markdown
### Actions done early (`early.go`, spec 2026-12-09)

`counts_early: true` on a trigger means: an action done before its step is
remembered (on the character, `Character.QuestEarly`) and counts the moment
the step opens. `early_line: <text>` is said when it counts that way, before
the trigger's own actions. The engine side is `questengine/early.go`.

`validateEarly` refuses `counts_early` unless:

- the event is `command`, `command_issued`, `look_at`, `search_at` or
  `mob_death` (an action the player takes);
- the trigger grants exactly one step, of its own quest, and that step has no
  `branch` (a remembered action never chooses a side);
- it has no `count`;
- its conditions are only `has` and `missing`, and every `has` names a step
  of its own quest (other conditions would be judged when the step opens, not
  when the action happened);
- its actions are only `grant`, `actor` and `npc_say` (they run when the step
  opens, in the room where it opened);
- the quest has an `end` step (the memory is cleared there).

`validateEarlyQuest` also refuses two `counts_early` triggers that grant one
step: the memory records the step, not which action happened, so a replay
would play the first trigger's lines even if the player did the other.
Opt in one of them. It refuses `early_line` without `counts_early`.

**Only while the quest is held.** An action counts early only after the
quest is taken and before it ends. One done before the player takes the
quest, or while it is set aside, is not remembered. So a line that promises
"it will count" fits only a step the player reaches while holding the quest
(quest 33's "does not count yet" kills need `33-start`).

**When to opt in.** A step whose action can sensibly happen before it is
asked for: a kill in a kill chain, a lesson command. **When not.** A step that
means "after the one before" (a clue found only once the story points at it,
a hand-in, a step whose line would lie if it came first). Owner ruling
2026-12-09: quests 35, 38, 42, 45, 50, 51, 55, 59, 99, 100 and the story
chains (14, 19, 20, 60, 63, 65, 67 to 77) stay as they are.

**Writing the lines.** When a remembered step fires, the player reads its
`early_line` (if any) and then its own `actor` and `npc_say` lines, at the
moment the step opens. An `npc_say` is spoken only if that NPC is in the
room where the step opens. Give the trigger an `early_line` when its own line
would read wrong late ("You took down the scout" is fine; "Now go and find
the scout" is not). Several remembered steps fire in step order, so the last
line read should name what is live now. The lines keep their `delay`s, so
a long burst of `npc_say` lines takes as long to play as the lessons would.
```

- [ ] **Step 2: `internal/questengine/context.md`**

In the Files list, after the `held.go` entry:

```markdown
- **early.go**: `EarlyRecorder`, `earlyPass`, `rememberEarly`,
  `forgetEarly`, `queueEarly`, `drainEarly`, `fireOneEarly`, `earlyToken`:
  actions done early (`counts_early`, spec 2026-12-09). Everything about the
  feature is here.
- **stepstart.go**: `atStepStart`, the one step-start entry point: explore,
  then held, then early, on every `quest_granted`.
```

New section after "### Areas, counts and explore (#375 phase 3b slice 4)":

```markdown
### Actions done early (`early.go`, spec 2026-12-09)

A `counts_early` trigger (loader rules in `quests/early.go`) is remembered
when its action comes before its step, and fires when the step opens.

- **Remember.** `fire` calls `rememberEarly` when `triggerOpen` fails, and
  only for the trigger's own event (never for the synthetic `held`,
  `explore` or `early` replays). It records the trigger's step token when the
  player holds the quest (its first step, not `end`), does not hold the step,
  and no `missing` condition blocks it.
- **Forget.** `fire` calls `forgetEarly` after the actions run: every
  remembered step the trigger's grants have now given the player is dropped,
  whether or not that trigger counts early. `fireOneEarly` also drops a
  remembered step the player already holds. A token is never forgotten
  before its step is held.
- **Fire.** `drainEarly`, from the outermost `atStepStart`, fires the queued
  quests' remembered triggers in file order through `fire` (event
  `"early"`), saying `early_line` through `onFire`, until none can fire.
- **Flat, not nested.** `EvalGuard.early` (`earlyPass`) is marked by the
  outermost `atStepStart` on entry; every step start nested inside it
  (opened by a held, explore or remembered grant) runs its own explore and
  held checks and only queues its quest for the early pass. The outermost
  drains the queue last. So every remembered step fires one level below the
  outermost step start, however many there are; grants made by the steps a
  burst opens nest as usual below that. Tests:
  `TestEarly_ABurstStaysOneLevelDeep`,
  `TestEarly_AHeldGrantAtTheOuterStepStartDoesNotDeepenTheBurst`,
  `TestEarly_ADepthStopKeepsTheMemory`.
- **State.** `EarlyRecorder` (`RememberEarly`, `RemembersEarly`,
  `ForgetEarly`) is optional on the player state; `GameBridge` implements it
  on the character (`Character.QuestEarly`). A state without it, such as the
  walkthrough's `walkPlayer` and every test mock but `earlyMemo`, remembers
  nothing, so the walkthrough's skip probes are unchanged.
```

In `## Evaluation flow`, where the `quest_granted` step start is described,
name `atStepStart` as the call and list its three parts. In `## EvalGuard`,
add the `early` field. In `## GameBridge`, add the three `EarlyRecorder`
methods. In `## Gotchas`, add:

```markdown
- A new step-start check goes in `atStepStart` (`stepstart.go`), never
  straight into `evaluate`, and before `queueEarly`. A check that can grant
  must tolerate running nested inside the outermost step start, where the
  early pass only queues.
```

- [ ] **Step 3: `internal/characters/context.md`**

After "### The quest shelf (`quests.go`, #375 phase 5)":

```markdown
### Actions done early (`quest_early.go`, spec 2026-12-09)

`Character.QuestEarly []string` (`questearly` in the save, omitted when
empty) holds the step tokens of actions done before their step opened, for
triggers with `counts_early` (`questengine/early.go`). `RememberEarly` (once
per token), `RemembersEarly`, `ForgetEarly`. A quest's tokens go when its run
ends: `GiveQuestToken` reaching `end` and `ClearQuestToken` call
`clearQuestEarly`. A shelve keeps them, as it keeps counts. `RenameQuestSteps`
moves them through the step-id manifest with the same `renamedToken` helper
progress and the shelf use.
```

- [ ] **Step 4: The authoring skill, both copies**

In `.claude/skills/dogmud-authoring-quests/SKILL.md`, after the section
"### An item the player already holds", add:

```markdown
## Actions done early: `counts_early`

A step whose action a player may well do before it is asked for (a kill in a
kill chain, a lesson command) gets `counts_early: true`. The action is then
remembered on the character, across logout, and counts the moment its step
opens, instead of being thrown away. Malia skipped ahead in the effigy fight,
could not read the prompt in the flood of fight text, and was stuck until
quest 28 opted in (owner, 2026-12-09).

- Opt in only where order is not the point. A step that means "after the one
  before" (a clue the story has not pointed at yet, a hand-in) stays as is.
  The owner's list of quests that stay is in `internal/quests/context.md`.
- It counts only while the player holds the quest. An action done before
  taking the quest, or while it is set aside, is not remembered.
- The loader refuses it on anything but a command, typed command, look,
  search or kill; on a count; on any condition but `has` and `missing` (and
  `has` only on the trigger's own quest); on any action but `grant`, `actor`
  and `npc_say`; on a branched step; on a quest with no `end` step; and on a
  second opted-in trigger for the same step (opt in one: `kick` or `trip`,
  not both).
- The trigger's own lines play when the step opens, in the room where it
  opens. If they would read wrong then, write an `early_line`, said first:
  "You already took down a scout. Next is the squatter, in the Cracked
  Cistern. Type attack squatter there." An `npc_say` speaks only if the NPC
  is in that room.
- Several remembered steps fire together in step order, so make each step's
  line name the next one; the last line read is then the live one.
- A "that does not count yet" line on an opted-in step, for an action the
  player does while holding the quest, is now false: it will count. Reword
  it to say it will count when its step comes.
```

Make the identical edit in `.agents/skills/dogmud-authoring-quests/SKILL.md`
(the two copies differ elsewhere; insert after the same heading in each).

- [ ] **Step 5: `docs/README.md`**

Add rows, beside the neighbouring rows of the same kind:

- `internal/questengine/early_test.go`: engine tests for actions done early:
  remembered and fired, a burst in step order, the cases not remembered,
  forgotten by fire in the same chain and when another trigger grants the
  step, `early_line`, the flat burst at depth 3 (also with a held grant at
  the outer step start), a depth stop keeping the memory, held and another
  quest inside a burst.
- `internal/characters/rename_chains_test.go`: pins `renameQuestSteps`'
  chain-following (two hops, a cycle, a cross-quest rename) before it was
  shared with `QuestEarly`.
- `internal/questengine/early_bridge_test.go`: actions done early through
  the real character: saved on it, kept across a shelve and a resume.
- `internal/questengine/early_quest28_test.go`: quest 28 content test: the
  trip done during the attack lesson, every Proving lesson done early
  (Dewey's lines in step order, ending on the flee), a say before the
  speaking room, `look hands` before the bare look, and the flee, talk and
  `look dewey` triggers not opted in.
- `coulee_early_actions_smoke_test.go`: gated spine smoke for quest 28's
  actions done early through the game's doors.
- `docs/superpowers/plans/2026-12-09-quest-early-actions-plan-1.md`: this
  plan.

Match the table and link style of the rows around each insertion; read the
row before writing yours.

- [ ] **Step 6: Check the docs name only real symbols**

Run: `python tools/context_md_audit.py`
Expected: no phantom symbol in `internal/quests`, `internal/questengine` or
`internal/characters`.

- [ ] **Step 7: Commit**

```bash
git add internal/quests/context.md internal/questengine/context.md internal/characters/context.md .claude/skills/dogmud-authoring-quests/SKILL.md .agents/skills/dogmud-authoring-quests/SKILL.md docs/README.md
git commit -F - <<'EOF'
docs: how to build quests with counts_early

The loader rules and when to opt in (quests), the engine's remember,
forget and flat loop (questengine), the saved memory (characters), and the
authoring rule in both copies of the quest skill.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 8: Verify, review, ship

- [ ] **Step 1: The pre-push gate**

Follow the `dogmud-shipping` skill's gate order. At least:
`go build ./...`, `go vet ./internal/quests/ ./internal/questengine/ ./internal/characters/`,
`go test ./internal/quests/ ./internal/questengine/ ./internal/characters/ ./internal/questloop/ ./internal/guards/ -count=1`,
and the gated smoke suite from Task 6 Step 4. The full `go test ./...` has
known pre-existing failures in a fresh worktree (#1018); compare any failure
against master before calling it new.

- [ ] **Step 2: Boot check**

Boot the server from the worktree on a private port (the `dogmud-shipping`
skill's detached-worktree boot check) and confirm quest 28 loads with no
loader refusal in the log. Kill it by PID.

- [ ] **Step 3: Code review**

Run skeptics in CAR mode on the branch diff, verify each finding against the
source, and log the run in
`C:\Users\Calabe Davis\workspace_gemini\skeptics_council\docs\field-feedback.md`.

- [ ] **Step 4: Open the PR**

`gh pr create --repo pruuk/DOGMud`. The body names the spec and this plan,
lists the test evidence, and carries the hands-on punchlist below. No
closing keyword for any issue that plan 2 also serves.

- [ ] **Step 5: Hands-on test before merge (player-visible)**

The owner or Malia, on a test server, with a new character made through
`new`, ordinary player steps only:

1. Take Dewey's quest. In the first room, type `say hello` before anything
   else. Walk through the lessons as Dewey asks. In the room where Dewey asks
   you to speak, the say lesson should count as you walk in, with Dewey's
   next line.
2. In The Proving, follow Dewey to the consider. While Dewey asks for the
   attack, type `trip`. Nothing should count yet. Then `attack effigy`, then
   `cast spike`. Dewey's spike lines play, then his trip lines, ending with
   "Type flee". Type `flee` straight away, before his lines finish: the ring
   lets you go.
3. Pass if `flee` works the moment the spike lands. Then note, for the
   owner's call, how long Dewey's lines take to finish and whether any of
   them reach you after you left the ring. His lines keep their normal
   pauses, so a burst can take tens of seconds.

Merge after the test passes (Claude merges its own green PR), then remove the
worktree and its build cache.
```

