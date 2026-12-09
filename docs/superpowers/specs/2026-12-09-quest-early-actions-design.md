# Quest actions done early count when their step opens: design

Status: approved by the owner 2026-12-09 ("spec lgtm"). Plan 1:
`docs/superpowers/plans/2026-12-09-quest-early-actions-plan-1.md`.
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
| After its actions, `fire` chains each granted token into a nested `evaluate("quest_granted", ...)` on the same guard | `engine.go:248-257` |
| `PushDepth` counts nested evaluations and fails once the count passes the limit; `evaluate` then returns an empty result | `internal/questengine/guards.go:21`, `engine.go:174-176` |
| `GiveQuestToken` moves progress only forward (`IsTokenAfterOnPath`), so a quest never steps back | `internal/characters/quests.go:166` |
| A `start` grant on a shelved quest resumes it, and the grant still chains `quest_granted`, so the resumed quest gets a step start; the resumed chain gives no items (owner ruling 2) | `internal/questengine/bridge.go:201-203`, `:291`, `:314` |
| Only quest 11 has branched steps | `grep branch:` over `quests/` on master |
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
- `early_line: <text>`: said when a remembered action counts, instead of the
  trigger's `actor` lines (its `npc_say` and grant still run). Without it, the
  trigger's own actions (its actor line) are all the player reads.

The loader (`quests.Quest.Validate`, beside the `held_line` check) refuses
`counts_early` unless every one of these is true:

- the event is `command`, `command_issued`, `look_at`, `search_at` or
  `mob_death`;
- the trigger grants exactly one token, a step of its own quest;
- it has no `count`;
- its conditions use only `has` and `missing`, and every `has` names a step of
  its own quest. A room, item, flag or gold condition would be judged at the
  wrong moment, when the step opens rather than when the action happened. A
  `has` on another quest would never be retried, because only the trigger's
  own quest's step starts look at it;
- its actions are only `grant`, `actor` and `npc_say`. A remembered trigger
  fires at the step start, with that moment's room and event details, so an
  action that reads the original event (an item, a mob, a target) would run
  in the wrong context. These three kinds are all the opted-in triggers carry
  (scan of quests 28, 31 to 61 and 98 on master);
- the step it grants is not a branched step (`quests.Paths`, #958). A
  remembered action must never choose a branch for the player. Only quest 11
  branches today, and it does not opt in;
- the quest has an `end` step, where the memory is cleared (added while
  planning; every shipped quest has one).

It refuses `early_line` without `counts_early`, and two `counts_early`
triggers that grant one step (below).

**Two triggers that grant one step.** A step can have alternatives. Quest 28
grants `28-examined` for `look dewey` or `look hands` (`look guide` before
#1015 moved the lesson). Quest 32 grants
`32-special` for `kick` or `trip`. Quests 36, 39 and 41 have one forage
trigger per room. Memory is keyed by the step, not by which action happened,
so a replay could only fire the first opted-in trigger for the step in file
order, with its lines and its conditions, whichever one the player did.
(Corrected while planning, skeptics plan review A-006.) The loader therefore
refuses two `counts_early` triggers that grant one step: opt in one of them.
Quest 28 opts in `look hands`, the lesson Dewey and the hint teach, not
`look dewey`; Plan 2 picks one per step
(for example `kick` or `trip` for `32-special`).

**Only while the quest is held.** An action is remembered only when the
player holds the quest (its progress exists and is not `end`). One done
before the quest is taken, or while it is set aside, is not remembered.
Quest 33's "does not count yet" kills already need `33-start`, so the
quest is held there.

### Engine: one file

All the logic lives in `internal/questengine/early.go`:

- `rememberEarly(t, player)`: called from `fire` and nowhere else, on the
  branch where `triggerOpen` fails. It remembers the trigger's grant token
  when four things hold:
  - the trigger has `counts_early`;
  - the player holds the quest (its progress exists and is not `end`);
  - the player does not already hold the grant token;
  - no `missing` condition already blocks it.

  The same token is remembered once, however often the action repeats.
- `forgetEarly(t, player)`: called from `fire` on its success path, after
  the actions ran. Every remembered step the trigger's grants have now
  given the player is dropped, whether or not that trigger counts early, so
  a step reached another way is forgotten too. The early loop also drops a
  remembered step the player already holds. (Corrected while planning: this
  spec first called `forgetEarly` the only place.) A token is never
  forgotten before its step is held.
- `drainEarly(details, player, ctx, guard)`: a flat loop, run only at the
  outermost step start of a chain. The outermost `atStepStart` marks itself
  on entry, so every step start nested inside it, whether a held, explore or
  remembered grant opened it, only queues its quest (`queueEarly`). It repeatedly finds the first opted-in
  trigger of the quest whose token is remembered and that can fire now, and
  fires it through `fire`, until none can. `onFire` says the `early_line`
  when there is one, and the trigger's `actor` lines are then left out. A token that still cannot fire stays remembered and is
  tried again at the quest's next step start.
- `earlyLine(t)`: the line, or none.

**No nesting, so depth stays flat.** `fire` chains every grant into a nested
`evaluate("quest_granted")`, and when `PushDepth` fails that nested step start
silently does nothing (`engine.go:248-257`, `guards.go:21`). If remembered
steps fired from inside each nested step start, a burst would use one level a
step, and a depth failure partway through would strand the rest: the token
would still be remembered, but no later step start of that quest would come.
So the guard carries a mark (`earlyPass`). The outermost `atStepStart` sets
it on entry, and every nested step start only queues its quest for the early
pass, though it still runs explore and held. The outermost drains the queue
last, picking up each newly opened step on its next pass. (Corrected while
planning: the mark first sat in the early pass itself, so a held or explore
grant at the outer step start could open a second loop a level deeper.) Every remembered step then fires at the same depth, one
level below the outer step start, however many there are.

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

Every nested `evaluate` is one level, and `PushDepth` fails once the count
passes the limit (`internal/questengine/guards.go:21`). The shipped limit and
the Go default are both 10 (`_datafiles/config.yaml:1809`,
`config.balance.misc.go:145`).

With the flat loop, quest 28's worst case uses 3 levels however many lessons
were done early:

- the room entry (level 1);
- the Proving prompt's step start, where the loop runs (level 2);
- each remembered lesson's own step start, which skips the early pass
  (level 3).

A nested design would have needed 9 levels. A test runs a burst at a limit of
3 and asserts it lands with no depth exceeded. A second test runs at a limit
of 1, where the step start itself is cut off, and asserts the tokens stay
remembered. (Corrected while planning: at a limit of 2 the loop still runs
and every grant lands; only the nested step starts are skipped.)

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
- **A look read twice (owner ruling 2026-12-09).** `look hands` typed before
  the bare `look` lesson prints the hands text, and the bare look then counts
  the remembered hands lesson in that same command, whose actor line is that
  same paragraph. The owner's ruling, quoted: "3 is fine", choosing: "When a
  remembered look-type action counts within the same command the player
  typed it in, the engine leaves out that lesson's description line, since
  they just read it. Dewey's lines still play, and a later command still
  plays the line as today. One rule in the engine helper plus a test, and it
  covers every future quest the same way."

## Plan 1: engine, save, loader, quest 28

1. `quests`: add `counts_early` and `early_line`, the loader rules, and a
   loader test for each refusal. That covers the event kind, the grant, a
   count, other conditions, `has` on another quest, other actions, a branched
   step, and `early_line` without `counts_early`.
2. `characters`: add `QuestEarly`, the three methods, and the clearing in
   `ClearQuestToken` and at `end`. Tests:
   - a save and reload round trip;
   - `ClearQuestToken` drops only that quest's tokens;
   - reaching `end` drops them;
   - `ShelveQuest` keeps them;
   - the same token remembered twice is held once.
3. `questengine`:
   - `early.go`, `stepstart.go`, `EarlyRecorder`, the `EvalGuard.early` field (`earlyPass`)
     and `GameBridge`. Add `var _ EarlyRecorder = (*GameBridge)(nil)`.
   - Unit tests:
     - remembered, then fired when the step opens;
     - not opted in, so not remembered;
     - quest not held, so not remembered; quest at `end`, so not remembered;
     - token already held, so not remembered;
     - `missing` blocks it;
     - forgotten once fired, including when it fires normally later in the
       same chain;
     - a state without `EarlyRecorder` remembers nothing;
     - a step reached by a trigger that does not count early is forgotten;
     - the depth tests from "Chain depth".
   - Bridge tests through the real character:
     - a remembered step fires;
     - a shelved and resumed quest keeps its remembered step, which counts
       at the next step start after the resume. (Corrected while planning:
       a remembered step cannot already be open at the resumed step unless
       the depth limit cut its step start off.)
4. Quest 28: `counts_early: true` on every lesson trigger that grants a step,
   except `flee`, `topic_heard asked_28`, the `item_gain` token step (held
   items already cover that) and `look dewey` (one per step).
5. The gated spine smoke tests:
   - Malia's case: the trip done during the attack lesson counts when the trip
     step opens.
   - The worst case: every Proving lesson done early. Assert `28-tripped`
     and that the flee goes through. (Corrected while planning: the lines'
     step order is asserted on the real quest 28 file in the engine test,
     because the smoke walk cannot read Dewey's queued lines.)
   - One non-fight lesson done early: `say` before the speaking room, counted
     there.

   Each test must be shown to fail without the change.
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
- As built (plan 2): 49 and 98 stay out, and 53, 56 and 61 opt in only
  their later steps (the loader refuses a first-step opt-in). The plan's
  "Considered and left out" table gives each reason; the one list of
  opt-ins is `TestEarlyShipped_WhoOptsIn`.
- Every opted-in trigger is listed in the plan with its file and line, and
  the reason ordering is not the point there.
- One walked test per kill chain, the kill done before the quest-giver's
  step.
- An adversarial playtest pass, per the content gate.
- Hands-on test after merge, plans 1 and 2 together (owner, 2026-12-09).

## Decisions taken without asking

| Decision | Why | If wrong |
|---|---|---|
| Field names `counts_early` and `early_line` | They follow `held_line` and `explored_line`, and read plainly in YAML | Rename before Plan 1 merges. It is a rename in one struct and the loader |
| `topic_heard` cannot opt in | No quest the owner opted in needs it, and a topic's menu already says when it is available | Allow it in the loader. The engine needs no change |
| `count` triggers cannot opt in | One remembered action cannot stand for a tally | A count trigger would need a remembered tally, which is a new design |
| Only `has` and `missing` conditions may opt in | Other conditions would be checked when the step opens, not when the action happened | Remember the condition result at action time instead. That adds more state |
| A shelve keeps remembered tokens | It matches counts, and a resumed quest picks up where it left off | Clear them in `ShelveQuest` |
| Remembered triggers fire in file order | It is deterministic and matches the quest's step order | Order by step order instead. Same result for a straight quest |
| A flat loop at the outer step start, with an `EvalGuard.early` field (`earlyPass`) on the guard | Nesting strands remembered steps when the depth limit trips (skeptics A-001, checked against `engine.go:248-257`) | Nest and raise `QuestChainDepthLimit`. Fragile, and fails silently |
| Loader limits a `counts_early` trigger's actions to `grant`, `actor` and `npc_say` | A replay runs with the step start's room and event, not the action's. Those three are all the candidates use | Allow more kinds once a quest needs one, each checked for replay context |
| Memory is keyed by step, and only one trigger per step may opt in | A replay fires one trigger's lines; with two opted in it could play the wrong one (corrected while planning) | Store which trigger matched as well. That is position-fragile across quest edits |
| Quest 28 gets no `early_line` | Each lesson line names the next lesson, so the last line printed is the live one | Add lines in Plan 1's content task |
| `atStepStart` gathers explore, held and early | It is the owner's one-helper ruling applied to all step-start checks, not just the new one | Keep three separate calls. Nothing else changes |
| Quest 28's `look`, `say` and the other non-fight lessons opt in too (`hint` does not: it needs only `28-start`, so it can never come early, and the loader refuses `counts_early` on such a trigger) | The owner opted in quests "where ordering isn't the point", and quest 28 is one | Opt in only the Proving lessons |
| `early_line` replaces the actor lines (corrected in plan 2; plan 1 said it before them, against ruling 3) | Ruling 3: the step's own line plays unless the writer gives an "already done" line | Say both, which is one condition in `fireOneEarly` |
| For the look ruling, "the same command" is the same game turn (`util.GetTurnCount()`), recorded unsaved on the character when a token is remembered | Both quest events of one typed look (`look_at`, then `command_issued`) are raised synchronously inside one `TryCommand`, so they share a turn; an action remembered in an earlier command is at least one turn older | Two commands queued into one turn would also skip the line, which is harmless: the player read it moments ago |
