# Quest actions done early count when their step opens: design

Status: draft for owner review, 2026-12-09.
Built as two plans (owner, 2026-12-09: "one spec, 2 plans"):
- Plan 1: the engine helper, the save field, the loader rules and quest 28.
- Plan 2: the other quests opt in.

## Why

Malia often does the Proving lessons out of order in Dewey's effigy fight. For
example, she trips the effigy while the quest is still asking for the attack.
Each lesson counts only while its own step is open, so that trip is thrown
away. When the quest later asks for the trip, she is in the fight with text
flooding past, cannot read the prompt in time, and the ring refuses `flee`
until the trip counts. She is stuck.

The owner asked that an action done before its step is remembered, and counts
the moment its step opens.

## Facts verified against source

Read from `origin/master` at `f28d0e859` on 2026-12-09.

| Fact | Where |
|---|---|
| `evaluate(eventType, details, player, ctx, guard)` matches triggers by field and fires each one | `internal/questengine/engine.go:173` |
| A step start runs `exploreAtStepStart` and `heldAtStepStart` when the event is `quest_granted` | `engine.go:186-187` |
| `fire(eventType, t, details, player, ctx, guard, onFire func())` is the one firing path. It checks `triggerOpen` first and returns early when that fails. `onFire` runs just before the actions | `engine.go:198`, `:202` |
| A trigger whose conditions failed is not marked visited, so a later detail in the same chain can still fire it | `engine.go`, comment in `fire` |
| `triggerOpen` runs `EvalConditions` and the branch side gate | `engine.go:412` |
| `exploreAtStepStart` | `internal/questengine/explore.go:104` |
| `heldAtStepStart` (PR #1019, not yet merged, extends it to plain equip triggers) | `internal/questengine/held.go:35` |
| `TriggerDef` already has two step-start lines: `ExploredLine` (`explored_line`) and `HeldLine` (`held_line`) | `internal/quests/triggers.go:36-37` |
| The loader refuses `explored_line` without `distinct`, and `held_line` without a plain item_gain | `internal/quests/quests.go:176`, `:179` |
| `Conditions` holds `has`, `missing`, `in_room`, `has_item`, `missing_items`, `missing_item`, `has_flag`, `missing_flag`, `has_gold`, `has_masterwork` | `internal/quests/triggers.go`, `type Conditions` |
| Save precedent: `QuestStepCounts map[string]int` (`queststepcounts,omitempty`) | `internal/characters/character.go:326` |
| `clearQuestStepCounts` runs when a quest's progress moves or is cleared. An abandon keeps the counts | `internal/characters/quests.go:222` |
| `GiveQuestToken` moves progress, and returns `ResumeShelvedQuest` for a `start` on a shelved quest | `characters/quests.go:149` |
| `ClearQuestToken` removes a quest (a repeatable reset, an explicit removal) | `characters/quests.go:234` |
| `ShelveQuest` (abandon) | `characters/quests.go:265` |
| `ResumeShelvedQuest` | `characters/quests.go:289` |
| `QuestProgress map[int]string` | `characters/character.go:322` |
| The chain limit ships at 10: `QuestChainDepthLimit: 10`, "max chained grant evaluations per event" | `_datafiles/config.yaml:1809`, `internal/configs/config.balance.go:675` |
| One-action rule: every step is granted by a trigger that requires the step before it | `internal/questloop/rule_oneaction.go:24` |
| Quest 28's Proving lessons are a straight chain: warcry `:561`, conditions `:575`, cooldowns `:590`, consider `:603`, attack `:625`, cast spike `:645`, trip `:667`, flee `:699` | `_datafiles/world/dogmud/quests/28-waking_to_gaius.yaml` |
| The ring refuses a flee before `28-tripped` while the quest is held | Quest 28 comment above `:699`; `behaviors/rooms/newcomer_antechamber/6262.yaml` |
| Quest 28's only non-`has`/`missing` conditions are on the `look_at stone` triggers, which grant nothing | `28-waking_to_gaius.yaml:315`, `:331` |
| Quest 33 answers an early kill with "does not count yet" triggers: scout `:100`, squatter `:128` | `quests/33-hold_the_wash.yaml` |
| Quest 61 has a third trigger on mob 9178 with `has: 61-start` that grants nothing | `quests/61-hedgerow_toll.yaml:95` |
| 83 quest files; 45 have two or more action triggers (command, command_issued, look_at, search_at, mob_death, topic_heard) | Scan of `quests/` on master, 2026-12-09 |

## Owner rulings (2026-12-09, from this session's questions)

1. **Scope: opt in, per trigger.** Opt in "the kill chains and the ones where
   ordering isn't the point". Quests where a later step means "after the
   earlier one" (35, 38, 42, 45, 50, 51, 55, 59, 99, 100) and the story clue
   chains (14, 19, 20, 60, 63, 65, 67 to 77) stay as they are.
2. **Saved.** A remembered action survives logout and restart.
3. **The line read.** The step's own line plays, unless the quest writer gives
   the trigger an "already done" line. Kill steps whose own line would be
   stale get one.
4. **One helper.** "Consolidate this into a helper that is used across all the
   quests rather than spreading the code all over the place."
5. **Split.** One spec, two plans.

## Design

### YAML

Two new optional trigger fields:

- `counts_early: true`: this trigger is remembered when its action happens
  before its step, and fires when the step opens.
- `early_line: <text>`: said when a remembered action counts. Without it, the
  trigger's own actions (its actor line) are all the player reads.

The loader (`quests.Quest.Validate`, beside the `held_line` check) refuses
`counts_early` unless every one of these is true:

- the event is `command`, `command_issued`, `look_at`, `search_at` or
  `mob_death`;
- the trigger grants exactly one token, a step of its own quest;
- it has no `count`;
- its conditions use only `has` and `missing`. A room, item, flag or gold
  condition would be judged at the wrong moment, when the step opens rather
  than when the action happened.

It refuses `early_line` without `counts_early`.

### Engine: one file

All the logic lives in `internal/questengine/early.go`:

- `rememberEarly(t, player)`: called from `fire` and nowhere else, on the
  branch where `triggerOpen` fails. It remembers the trigger's grant token
  when four things hold:
  - the trigger has `counts_early`;
  - the player holds the quest (its progress exists and is not `end`);
  - the player does not already hold the grant token;
  - no `missing` condition already blocks it.
- `earlyAtStepStart(details, player, ctx, guard)`: for the quest whose step
  just opened, it fires every opted-in trigger whose token is remembered, in
  file order, through `fire`. `onFire` says the `early_line` when there is
  one. A trigger that fires, or whose token the player now holds, is
  forgotten. One that still cannot fire stays remembered.
- `earlyLine(t)`: the line, or none.

A trigger joins the quest's early list when it is registered, in
`RegisterQuest` beside `heldByQuest` (`e.earlyByQuest`).

**One entry point for step-start checks.** `evaluate`'s step-start block
becomes a single call, `e.atStepStart(details, player, ctx, guard)`, in a new
`internal/questengine/stepstart.go`. It runs explore, then held, then early,
and merges the results. Explore and held move behind it unchanged.

**PlayerState.** An optional interface, following `ItemCarrier`:

```go
type EarlyRecorder interface {
    RememberEarly(token string)
    RemembersEarly(token string) bool
    ForgetEarly(token string)
}
```

`GameBridge` implements it on the character. A state without it remembers
nothing.

### Save

- New field `Character.QuestEarly []string`, `yaml:"questearly,omitempty"`.
  It holds grant tokens such as `28-tripped`. It records step names, never a
  trigger's position in the file, so editing a quest cannot point an old save
  at the wrong trigger.
- Character methods `RememberEarly`, `RemembersEarly` and `ForgetEarly`.
- The list is cleared in the characters package, in the paths that already
  own a quest's per-step state:
  - `ClearQuestToken` drops the quest's tokens;
  - `GiveQuestToken` reaching `end` drops them;
  - a shelve keeps them, as it keeps counts.
- No migration: the field is new and empty by default.

### Chain depth

Each remembered step fires inside the previous one's chain, and every nested
`evaluate` is one level (`EvalGuard.PushDepth` fails once the count passes
the limit, `internal/questengine/guards.go:21`). The worst case is quest 28
with every Proving lesson done before the Proving prompt:

- the room entry (level 1);
- the Proving prompt's step start (level 2);
- the seven lesson grants, warcried through tripped (levels 3 to 9).

That is 9 levels against the shipped limit of 10, one to spare. A test runs
the case and asserts `28-tripped`. The shipped value and the Go default are
both 10 (`config.balance.misc.go:145`), so the test needs no config. If a
future quest needs more, that is a config change, not a code change.

### What the player sees

- **Quest 28 (Plan 1):** no `early_line`. Each lesson's own actor line already
  names the next lesson, so a burst of remembered steps prints their lines in
  order and the last line names what is live now. Dewey whispers these lines
  in the Proving (owner ruling 2026-10-17), so they stand out in the fight.
- **Kill chains (Plan 2):** each kill step gets an `early_line`. For example,
  Garve: "You already took down a scout. Next is the squatter, in the Cracked
  Cistern. Type attack squatter there." The "does not count yet" triggers in
  33 (`:100`, `:128`) and the matching one in 61 (`:95`) are reworded to
  promise the kill will count, for example: "Garve will count that scout once
  he gives you the job. Squatter's Hollow is south of the Lower Wash. Type
  talk garve there."

## Plan 1: engine, save, loader, quest 28

1. `quests`: add `counts_early` and `early_line`, the loader rules, and
   loader tests for each refusal.
2. `characters`: add `QuestEarly`, the three methods and the clearing in
   `ClearQuestToken` and at `end`. Test a save and reload round trip.
3. `questengine`:
   - `early.go`, `stepstart.go`, `EarlyRecorder` and `GameBridge`.
   - Unit tests: remembered and fired; not opted in, so not remembered;
     `missing` blocks it; forgotten once fired; a state without
     `EarlyRecorder` remembers nothing; file order.
   - A bridge test through the real character.
4. Quest 28: `counts_early: true` on every lesson trigger that grants a step,
   except `flee`, `topic_heard asked_28` and the `item_gain` token step (held
   items already cover that).
5. The gated spine smoke test: Malia's case, the trip done during the attack
   lesson, counting when the trip step opens. Also the worst-case chain
   (every Proving lesson done early) at the shipped depth limit. Each test
   must be shown to fail without the change.
6. `context.md` for `questengine`, `quests` and `characters`.
7. Hands-on test by the owner or Malia before merge: player-visible.

Plan 1 starts after #1019 merges, because both edit `held.go` and the
step-start block.

## Plan 2: the other quests opt in

- Lesson quests: 31, 32, 39, 41, 44, 47, 48, 49, 56, 98. Opt in each action
  step where the step's own line still reads right at either moment. Add an
  `early_line` where it would not.
- Kill chains: 33, 36, 53, 61. Opt in each kill step with an `early_line`,
  and reword the early-kill triggers in 33 and 61.
- Every opted-in trigger is listed in the plan with its file and line, and
  the reason ordering is not the point there.
- One walked test per kill chain, the kill done before the quest-giver's
  step.
- An adversarial playtest pass, per the content gate.
- Hands-on test before merge.

## Decisions taken without asking

| Decision | Why | If wrong |
|---|---|---|
| Field names `counts_early` and `early_line` | They follow `held_line` and `explored_line`, and read plainly in YAML | Rename before Plan 1 merges. It is a rename in one struct and the loader |
| `topic_heard` cannot opt in | No quest the owner opted in needs it, and a topic's menu already says when it is available | Allow it in the loader. The engine needs no change |
| `count` triggers cannot opt in | One remembered action cannot stand for a tally | A count trigger would need a remembered tally, which is a new design |
| Only `has` and `missing` conditions may opt in | Other conditions would be checked when the step opens, not when the action happened | Remember the condition result at action time instead. That adds more state |
| A shelve keeps remembered tokens | It matches counts, and a resumed quest picks up where it left off | Clear them in `ShelveQuest` |
| Remembered triggers fire in file order | It is deterministic and matches the quest's step order | Order by step order instead. Same result for a straight quest |
| Quest 28 gets no `early_line` | Each lesson line names the next lesson, so the last line printed is the live one | Add lines in Plan 1's content task |
| `atStepStart` gathers explore, held and early | It is the owner's one-helper ruling applied to all step-start checks, not just the new one | Keep three separate calls. Nothing else changes |
| Quest 28's `look`, `hint`, `say` and the other non-fight lessons opt in too | The owner opted in quests "where ordering isn't the point", and quest 28 is one | Opt in only the Proving lessons |
