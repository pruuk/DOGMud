# Skeptics' Council Review Report

## Run Metadata
- **Mode:** `bar`
- **Target:** `C:\Users\Calabe Davis\workspace\DOGMud\docs\superpowers\specs\2026-12-09-quest-early-actions-design.md`
- **Provider:** `claude`
- **Charters:** intent-requirements, architecture-anti-sprawl, hostile-generalist, test-integrity
- **Target Kind:** `spec`
- **Scope Tier:** `small`
- **Panel Cap:** 6
- **Matched Signals:** migration, token, unit tests
- **Duration:** 7m 27s
- **Summary:** 5 Findings (Actionable), 3 Concerns (Investigate), 6 Observations (Informational), 1 Dismissed

## Triage Summary

| ID | Tier | Severity | Confidence | Basis | Title | Location |
| --- | --- | --- | --- | --- | --- | --- |
| A-001 | Finding | high | medium | target_text_only | Depth-limit failure mid-burst of remembered steps is undefined, with one level spare and only the happy path tested | Design > Chain depth; Engine > earlyAtStepStart; Engine > atStepStart; Plan 1 step 5 |
| A-002 | Finding | medium | high | verified_source | rememberEarly's holds-quest and not-already-held guards have no negative tests | Design > Engine: one file (rememberEarly); Plan 1 step 3 |
| A-003 | Finding | medium | high | verified_source | No planned test checks QuestEarly clearing (ClearQuestToken, end, shelve keeps) or resume | Plan 1 step 2; Design > Save |
| A-004 | Finding | medium | medium | target_text_only | rememberEarly ignores the branch side gate, so actions on branches not taken are saved and can choose a branch later | Design > Engine: one file (rememberEarly, earlyAtStepStart); Design > YAML loader rules; Decisions table (file order) |
| A-005 | Finding | low | medium | verified_source | Quest 28 non-fight lessons are opted in, but no test walks any of them | Decisions taken without asking (last row); Plan 1 steps 4-5 |
| A-006 | Concern | medium | medium | target_text_only | The holds-quest gate may contradict Plan 2's promise that a kill made before the quest-giver's step will count | Design > Engine (rememberEarly condition 2); What the player sees > Kill chains; Plan 2 |
| A-007 | Concern | medium | medium | target_text_only | Remembered tokens are retried only at their own quest's step start, so resume and cross-quest `has` can strand them | Engine > earlyAtStepStart; Design > Save (shelve keeps tokens); YAML loader rules |
| A-008 | Concern | medium | medium | target_text_only | Replayed triggers run their actions with the step-start event's details and room, not the original action's | Engine > earlyAtStepStart; Design > YAML loader rules |
| A-009 | Observation | low | medium | target_text_only | Burst actor-line order and final live-lesson line are not asserted | Design > What the player sees (Quest 28); Plan 1 step 5 |
| A-010 | Observation | low | medium | target_text_only | No test checks the remembered list is empty after a same-chain normal fire | Facts table (failed triggers not visited); earlyAtStepStart forgetting rule |
| A-011 | Observation | low | medium | verified_source | Plan 1's step-start refactor depends on unmerged PR #1019 | Facts verified against source (heldAtStepStart row); Plan 1 closing paragraph |
| A-012 | Observation | low | low | target_text_only | Remembered tokens survive backward progress resets | Design > Save clearing bullets |
| A-013 | Observation | low | low | target_text_only | No compile-time assertion that the bridge implements EarlyRecorder | Engine > PlayerState EarlyRecorder; Plan 1 step 3 |
| A-014 | Observation | low | low | target_text_only | Memory is keyed by grant token, so a different trigger granting the same token can fire | Save > QuestEarly; Engine > earlyAtStepStart |

## Findings (Actionable)

### A-001: Depth-limit failure mid-burst of remembered steps is undefined, with one level spare and only the happy path tested
- **Severity:** `high` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `chain-depth / undefined failure path`
- **Location:** `Design > Chain depth; Engine > earlyAtStepStart; Engine > atStepStart; Plan 1 step 5`
- **Finding:** Each remembered step fires nested inside the step start before it, so a burst of remembered steps uses one depth level per step. The spec gives quest 28 a 9-of-10 budget, but it counts only the room entry, the Proving prompt and the seven Proving lesson grants. It leaves out explore and held grants, which atStepStart runs at every nested step start, and callers that may already be one or more levels deep. It also never says what happens when PushDepth fails partway through a burst. Is the token kept, lost, or retried? Does a grant that lands after its nested step start was skipped ever get its follow-on fired? The only depth test is the success case at the Go default of 10. Stage 3 showed that the room-entry grant cannot be remembered, so non-fight lessons placed before the Proving prompt start their own burst and do not lengthen the Proving one. That narrows the miscount claim. The undefined failure path and the one-level margin still stand.
- **Evidence:** Chain depth: "the room entry (level 1); the Proving prompt's step start (level 2); the seven lesson grants, warcried through tripped (levels 3 to 9). That is 9 levels against the shipped limit of 10, one to spare." atStepStart "runs explore, then held, then early". earlyAtStepStart: "One that still cannot fire stays remembered." This is the only failure rule given, and it says nothing about depth. "The shipped value and the Go default are both 10 ... so the test needs no config."
- **Failure Scenario:** Malia does every Proving lesson early. While the burst runs, one extra level is used: an explore or held grant at a step start, or an entry path that is not top-level. The 28-tripped grant then hits PushDepth failure. If the token is forgotten before fire, or the grant lands but its nested step start is skipped, nothing fires 28-tripped again. The ring keeps refusing flee, and she is stuck exactly as before.
- **Impact:** This is reachable in Plan 1's quest 28 whenever extra depth is used. How often that happens is unknown. When it does, it brings back the stuck-in-the-ring bug the feature exists to fix, and nothing reports it.
- **Recommendation:** State the invariant in the spec: a remembered token is forgotten only after its grant has actually landed, and any token not fired stays remembered and is retried at the next step start. Add a test that lowers the limit (for example to 8) and asserts both points, and assert that the shipped config value is at least the worst-case depth. If the design moves to a flat loop instead, it has to name the re-entrancy guard that stops the nested quest_granted evaluate from running the early pass again, while still running explore and held for every step the loop opens.
- **Verification Hint:** Read Design > Chain depth and earlyAtStepStart's forget rule. Neither one mentions PushDepth failure. Plan 1 step 5 asserts only `28-tripped` at the shipped limit.
- **Source Findings:** `F-001 (intent-requirements), F-003 (architecture-anti-sprawl), F-004 (hostile-generalist), F-012 (test-integrity)`
- **Adjudication Rationale:** All four reviewers in Stage 3 agreed these share one root cause. Two challenges showed that the room-entry grant breaks the chain, which weakens F-001/F-003's miscount claim. Both challenges kept the undefined depth-failure gap, and F-004/F-012 show it directly from the spec's silence. The flat-loop recommendation was amended to name the re-entrancy guard Stage 3 found missing.

### A-002: rememberEarly's holds-quest and not-already-held guards have no negative tests
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `missing-negative-tests`
- **Location:** `Design > Engine: one file (rememberEarly); Plan 1 step 3`
- **Finding:** Two of rememberEarly's four guards have no planned tests: the player holds the quest (progress exists and is not `end`), and the player does not already hold the grant token. Dropping or inverting either guard would not fail any planned test. The holds-quest guard is also the rule that decides Plan 2's early-kill behaviour.
- **Evidence:** The step 3 tests are "not opted in, so not remembered; `missing` blocks it; forgotten once fired; a state without `EarlyRecorder` remembers nothing; file order". Neither the holds-quest guard nor the already-holds-token guard is listed.
- **Failure Scenario:** The holds-quest check is dropped. An action done before the quest is taken, or after it ends, is remembered, and the step is granted the moment the quest starts again. Or the already-held check is dropped, and repeating an action adds duplicate entries to the saved []string.
- **Impact:** Steps could be granted that the author never intended, and saved lists could grow with duplicates. Both paths run on ordinary events for any opted-in trigger.
- **Recommendation:** Add unit tests: quest not held, nothing remembered; quest at `end`, nothing remembered; token already held, nothing remembered; same action done twice, one entry.
- **Verification Hint:** Check each rememberEarly bullet against the unit-test list in Plan 1 step 3.
- **Source Findings:** `F-005 (test-integrity)`
- **Adjudication Rationale:** Stage 3 supported this and no one challenged it. The gap is plain from the spec's test list.

### A-003: No planned test checks QuestEarly clearing (ClearQuestToken, end, shelve keeps) or resume
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `missing-negative-tests`
- **Location:** `Plan 1 step 2; Design > Save`
- **Finding:** Design > Save sets three lifecycle rules for QuestEarly: ClearQuestToken drops the quest's tokens, reaching `end` drops them, and a shelve keeps them. Plan 1's only characters test is a save and reload round trip. A build that never clears the list, or that clears it on shelve, would pass every planned test.
- **Evidence:** Plan 1 step 2: "Test a save and reload round trip." Save: "`ClearQuestToken` drops the quest's tokens; `GiveQuestToken` reaching `end` drops them; a shelve keeps them".
- **Failure Scenario:** A regression leaves QuestEarly alone in ClearQuestToken. A repeatable quest is reset, and a token remembered in the previous run grants its step as soon as that step opens in the new run. Every planned test still passes.
- **Impact:** In Plan 1 this is a test gap only: quest 28 is not shown to be repeatable. It becomes a real risk once Plan 2 opts in repeatable or abandon-and-resume quests. Plan 1 owns the clearing code, so the tests belong in Plan 1.
- **Recommendation:** Add characters tests: ClearQuestToken removes only that quest's tokens, reaching `end` removes them, and ShelveQuest keeps them. Add one bridge test that shelves, resumes, and asserts what the remembered step does.
- **Verification Hint:** Compare Plan 1 step 2's test list with the three clearing bullets in Design > Save.
- **Source Findings:** `F-002 (test-integrity)`
- **Adjudication Rationale:** Stage 3 backed this up and also argued the Plan 1 impact is lower, so severity was lowered from high to medium. The gap is proven directly by the spec's own test list.

### A-004: rememberEarly ignores the branch side gate, so actions on branches not taken are saved and can choose a branch later
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `branching interaction / state lifecycle`
- **Location:** `Design > Engine: one file (rememberEarly, earlyAtStepStart); Design > YAML loader rules; Decisions table (file order)`
- **Finding:** triggerOpen checks both EvalConditions and the branch side gate, and rememberEarly runs whenever triggerOpen fails. None of rememberEarly's four checks, and none of the loader rules, excludes branch-gated triggers. This causes three problems. An action on a branch the player has ruled out is saved and never cleared. A remembered action can pick a branch for the player at a shared step start, with file order deciding the tie. And remembered branch entries stay in the save permanently, because they 'still cannot fire'.
- **Evidence:** Facts: "`triggerOpen` runs `EvalConditions` and the branch side gate". rememberEarly is called "on the branch where `triggerOpen` fails", and its four checks never mention the branch gate. earlyAtStepStart: "One that still cannot fire stays remembered." Decisions: "Same result for a straight quest".
- **Failure Scenario:** Branches A and B both start from step X, and both actions are opted in. The player tries B's action out of curiosity before X opens. When X opens, B fires straight away and locks in branch B before the player ever sees the choice. If the player then goes down A, a remembered B entry stays in QuestEarly until `end`.
- **Impact:** This can't happen in Plan 1, because quest 28 is a straight chain. Plan 1 does, however, fix the engine rule that Plan 2 inherits, and it becomes reachable as soon as Plan 2 opts in a branching quest. Which Plan 2 quests branch is unknown.
- **Recommendation:** Add one loader rule in Plan 1: refuse counts_early on a branch-gated trigger, or on one that shares its source step with another grant trigger. Add a two-branch loader test. This keeps rememberEarly's checks unchanged and avoids exposing triggerOpen's failure reason.
- **Verification Hint:** Compare the 'triggerOpen' row in the facts table with the four rememberEarly checks and the loader rules in Design > YAML.
- **Source Findings:** `F-006 (architecture-anti-sprawl), F-010 (hostile-generalist), F-013 (test-integrity), F-022 (intent-requirements)`
- **Adjudication Rationale:** All Stage 3 reviewers treated these as one root cause. The gap can be seen in the spec's own text. F-006's redundant 'missing' fix and F-022's abandon-then-restart scenario were challenged successfully, because a start on a shelved quest resumes it. The branch defect still stands. Severity is medium because it can't be reached in Plan 1.

### A-005: Quest 28 non-fight lessons are opted in, but no test walks any of them
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `coverage-gap`
- **Location:** `Decisions taken without asking (last row); Plan 1 steps 4-5`
- **Finding:** Plan 1 opts in quest 28's look, hint, say and other non-fight lessons. The smoke tests cover only the trip case and the Proving burst, so no test shows that a casual early non-fight action counts sensibly.
- **Evidence:** "Quest 28's `look`, `hint`, `say` and the other non-fight lessons opt in too." Step 5 tests "Malia's case" and "every Proving lesson done early".
- **Failure Scenario:** A new player types `look` or `say` before that lesson opens. When the lesson's step opens, it completes on its own, and the player sees a lesson line that no longer fits or skips a lesson they were meant to do. No test walks this path.
- **Impact:** Every new player goes through the tutorial quest, so this is reachable in Plan 1. The harm is confusing text, not a blocked quest.
- **Recommendation:** Use the fallback the spec already lists and opt in only the Proving lessons for Plan 1, or add one walked test of an early non-fight action.
- **Verification Hint:** Compare Plan 1 step 4's opt-in scope with the scenarios in step 5.
- **Source Findings:** `F-016 (test-integrity)`
- **Adjudication Rationale:** Stage 3 supported it. The mismatch between opt-in scope and test scope is visible in the spec.

## Concerns (Investigate)

### A-006: The holds-quest gate may contradict Plan 2's promise that a kill made before the quest-giver's step will count
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `requirement gap across plan split`
- **Location:** `Design > Engine (rememberEarly condition 2); What the player sees > Kill chains; Plan 2`
- **Finding:** rememberEarly remembers nothing unless the player already holds the quest. Plan 2 rewrites quest 33's early-kill lines to promise that the kill will count, and requires a walked test of 'the kill done before the quest-giver's step'. If quest 33's triggers at :100/:128 fire before the quest is held, the engine remembers nothing and the new line is false. Plan 1 fixes this rule before Plan 2 can check it.
- **Evidence:** "the player holds the quest (its progress exists and is not `end`)"; "Garve will count that scout once he gives you the job"; "One walked test per kill chain, the kill done before the quest-giver's step." The facts table checks quest 61's gating (`has: 61-start`) but not quest 33's.
- **Failure Scenario:** The player kills the scout before Garve offers quest 33 and is told it will count. QuestProgress has no entry for 33, so nothing is remembered. When the job step opens, the scout step is still open and the player has to kill it again.
- **Impact:** Players are misled by Plan 2 content, and the engine may need rework after Plan 1 merges. Whether this can happen depends on quest 33's trigger conditions, which the spec doesn't show.
- **Recommendation:** Before Plan 1 merges, read the conditions on quest 33 :100/:128. Then either reword the lines and the walked test so they apply only to kills made while the quest is held, or change the gate on purpose.
- **Verification Hint:** Open `_datafiles/world/dogmud/quests/33-hold_the_wash.yaml` at :100 and :128 and check whether the conditions require a `33-` token.
- **Source Findings:** `F-011 (intent-requirements), F-014 (architecture-anti-sprawl)`
- **Adjudication Rationale:** Stage 3 merged these as duplicates. Whether the problem is real depends on quest 33 conditions that the spec doesn't show, so it stays Tier 2.

### A-007: Remembered tokens are retried only at their own quest's step start, so resume and cross-quest `has` can strand them
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `lifecycle of remembered state`
- **Location:** `Engine > earlyAtStepStart; Design > Save (shelve keeps tokens); YAML loader rules`
- **Finding:** earlyAtStepStart runs only for 'the quest whose step just opened', and only on quest_granted. The spec doesn't say whether ResumeShelvedQuest raises a step start. The loader allows `has` on another quest's tokens, and a step start in that other quest never retries the remembered token.
- **Evidence:** "for the quest whose step just opened"; "a shelve keeps them"; the facts say `GiveQuestToken` "returns `ResumeShelvedQuest` for a `start` on a shelved quest". The loader allows any `has`.
- **Failure Scenario:** A player shelves a quest that has remembered tokens and resumes it later. If resume raises no step start, the kept tokens never fire. Or a trigger needs `has: 31-done`, and finishing quest 31 never retries it. In both cases the player has to redo an action they were told already counted.
- **Impact:** Remembered actions can be silently lost. This is reachable only if such triggers are opted in or the resume path skips step start; how often is unknown.
- **Recommendation:** Have the loader require that every `has` on a counts_early trigger names a token of the same quest, and state and test that resume runs atStepStart for the resumed step.
- **Verification Hint:** Check whether ResumeShelvedQuest's caller raises a quest_granted event, and grep candidate quests for cross-quest `has` on action triggers.
- **Source Findings:** `F-009 (hostile-generalist)`
- **Adjudication Rationale:** Stage 3 supported this, and Stage 3's challenge to F-022 pointed at the resume gap as the real lifecycle issue. It depends on resume behaviour the spec doesn't show, so it stays Tier 2.

### A-008: Replayed triggers run their actions with the step-start event's details and room, not the original action's
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `actions judged at the wrong moment`
- **Location:** `Engine > earlyAtStepStart; Design > YAML loader rules`
- **Finding:** Only the grant token is saved. When a remembered trigger is replayed through fire, it gets the quest_granted step-start details and the player's current room. Any action other than the grant and a plain actor line, such as room messages, item gives, or templates that read mob or target details, runs in the wrong context. The loader does not restrict actions.
- **Evidence:** earlyAtStepStart(details, player, ctx, guard) "fires every opted-in trigger whose token is remembered ... through `fire`". QuestEarly "holds grant tokens such as `28-tripped`". The loader limits only the event, the grant, count and conditions.
- **Failure Scenario:** A Plan 2 mob_death trigger also posts a corpse message or uses the killed mob's name. When it replays at Garve's step, the message goes to Garve's room, or the template comes out empty or wrong.
- **Impact:** Mostly a Plan 2 issue. Quest 28's lessons are said to carry only grants and actor lines. How many candidate triggers carry other actions is unknown.
- **Recommendation:** Add one loader rule: a counts_early trigger may carry only its grant and plain actor lines.
- **Verification Hint:** Check how fire in internal/questengine/engine.go passes details to actions, and list the actions on each Plan 2 candidate trigger.
- **Source Findings:** `F-008 (hostile-generalist), F-021 (intent-requirements)`
- **Adjudication Rationale:** Stage 3 merged these as one defect. Whether it causes harm depends on action types and templates that aren't shown, so it stays Tier 2.

## Observations (Informational)

### A-009: Burst actor-line order and final live-lesson line are not asserted
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `test-integrity`
- **Location:** `Design > What the player sees (Quest 28); Plan 1 step 5`
- **Finding:** The spec promises a burst prints lines in order with the last naming the live lesson, but the worst-case test only asserts `28-tripped` is held.
- **Evidence:** "a burst of remembered steps prints their lines in order and the last line names what is live now"; step 5 "asserts `28-tripped`".
- **Failure Scenario:** A refactor of the atStepStart result merge reorders or drops lines and the test still passes.
- **Impact:** Confusing text during the fight; tokens still land.
- **Recommendation:** Assert emitted line order and that the last line names the flee lesson in the worst-case smoke test.
- **Verification Hint:** Compare the Quest 28 player-visible section with Plan 1 step 5 assertions.
- **Source Findings:** `S3-001 (test-integrity)`
- **Adjudication Rationale:** New Stage 3 finding, consistent with the spec text; low because it confuses rather than blocks.

### A-010: No test checks the remembered list is empty after a same-chain normal fire
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `state-invariant-untested`
- **Location:** `Facts table (failed triggers not visited); earlyAtStepStart forgetting rule`
- **Finding:** A trigger can be remembered at one detail and then fire normally at a later detail in the same chain. The design forgets it at the nested step start, but no test asserts the list is empty afterwards.
- **Evidence:** "A trigger whose conditions failed is not marked visited, so a later detail in the same chain can still fire it." "A trigger that fires, or whose token the player now holds, is forgotten."
- **Failure Scenario:** If the nested step start is skipped, for example by depth exhaustion, a stale entry stays in QuestEarly.
- **Impact:** Stale saved state only when combined with the depth-failure gap in the first finding.
- **Recommendation:** Forget the token on fire's success path, or add a test asserting the list is empty after a same-chain fire.
- **Verification Hint:** Read the visited-marking logic in fire in engine.go and the forgetting rule in Design > Engine.
- **Source Findings:** `F-017 (test-integrity)`
- **Adjudication Rationale:** Stage 3 showed the design mostly closes this window, so it depends on the depth-failure gap and is kept as a low observation.

### A-011: Plan 1's step-start refactor depends on unmerged PR #1019
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `plan-sequencing`
- **Location:** `Facts verified against source (heldAtStepStart row); Plan 1 closing paragraph`
- **Finding:** Plan 1's atStepStart consolidation wraps heldAtStepStart, whose facts come from PR #1019, which is not merged. That couples Plan 1 to code that hasn't landed.
- **Evidence:** "`heldAtStepStart` (PR #1019, not yet merged, extends it to plain equip triggers)"; "Plan 1 starts after #1019 merges, because both edit `held.go` and the step-start block."
- **Failure Scenario:** #1019 changes held.go or the step-start block on merge, and the atStepStart design and line references in the spec no longer match.
- **Impact:** Sequencing risk, not a runtime defect.
- **Recommendation:** Re-check the step-start facts after #1019 merges, or keep the atStepStart consolidation out of Plan 1, which the decisions table already marks as optional.
- **Verification Hint:** After #1019 merges, run `git log -1 -- internal/questengine/held.go` and compare with the facts table.
- **Source Findings:** `F-015 (architecture-anti-sprawl)`
- **Adjudication Rationale:** Stage 3 supported it and noted the consolidation is optional per the decisions table. Low severity sequencing note.

### A-012: Remembered tokens survive backward progress resets
- **Severity:** `low` | **Confidence:** `low` | **Evidence Basis:** `target_text_only` | **Category:** `lifecycle of remembered state`
- **Location:** `Design > Save clearing bullets`
- **Finding:** Tokens are cleared only at `end` and by ClearQuestToken, not when progress moves backward. A quest that resets to an earlier step on failure could replay old-attempt actions.
- **Evidence:** "ClearQuestToken drops the quest's tokens; GiveQuestToken reaching end drops them". clearQuestStepCounts runs "when a quest's progress moves".
- **Failure Scenario:** A kill-chain quest sends the player back after a failure, and a remembered but unconsumed kill fires on the retry.
- **Impact:** Theoretical until a quest with backward grants opts in.
- **Recommendation:** Have the loader refuse counts_early on quests that grant an earlier step token, rather than teaching characters about step order. Never clear on forward moves.
- **Verification Hint:** Check whether any Plan 2 quest grants an earlier step token.
- **Source Findings:** `F-018 (hostile-generalist)`
- **Adjudication Rationale:** Stage 3 extended it with the loader-rule preference and the forward-move invariant. Theoretical, so low.

### A-013: No compile-time assertion that the bridge implements EarlyRecorder
- **Severity:** `low` | **Confidence:** `low` | **Evidence Basis:** `target_text_only` | **Category:** `silent failure`
- **Location:** `Engine > PlayerState EarlyRecorder; Plan 1 step 3`
- **Finding:** EarlyRecorder is an optional interface, and a state without it silently remembers nothing. A refactor that drops it from the bridge type would quietly disable the feature.
- **Evidence:** "A state without it remembers nothing." Plan 1 step 3 includes "A bridge test through the real character."
- **Failure Scenario:** The bridge wrapper type loses its EarlyRecorder method and remembering stops in production.
- **Impact:** Partly mitigated by the planned bridge and spine smoke tests.
- **Recommendation:** Add `var _ EarlyRecorder = ...` for the character bridge type.
- **Verification Hint:** Check Plan 1 step 3 for an interface assertion.
- **Source Findings:** `F-019 (hostile-generalist)`
- **Adjudication Rationale:** Stage 3 noted the bridge test already exists, lowering the risk. Kept as a cheap low observation.

### A-014: Memory is keyed by grant token, so a different trigger granting the same token can fire
- **Severity:** `low` | **Confidence:** `low` | **Evidence Basis:** `target_text_only` | **Category:** `unintended grant`
- **Location:** `Save > QuestEarly; Engine > earlyAtStepStart`
- **Finding:** QuestEarly stores grant tokens, not triggers, so any opted-in trigger granting the same token can fire from the memory, showing a line for an action the player never did.
- **Evidence:** "It records step names, never a trigger's position"; earlyAtStepStart fires "every opted-in trigger whose token is remembered".
- **Failure Scenario:** Two opted-in triggers grant the same step; the player matched only one, but the other fires first in file order with its own line.
- **Impact:** Misleading line; frequency unknown and probably low in quest 28.
- **Recommendation:** Have the loader require at most one counts_early trigger per quest grant a given token.
- **Verification Hint:** Grep quest 28 and Plan 2 candidates for multiple triggers sharing a grant token.
- **Source Findings:** `F-020 (hostile-generalist)`
- **Adjudication Rationale:** Unchallenged but unproven in shipped content; kept as low observation.

## Coverage & Blind-Spot Audit

**Overall Assessment:** The spec's core risk is the nested, depth-bounded burst of remembered steps with no defined failure behaviour, which can bring back the stuck-in-the-ring bug in quest 28. The other gaps are missing lifecycle and guard tests in Plan 1, plus engine rules fixed in Plan 1 (branch gate, holds-quest gate, replay context, retry scope) that Plan 2 content inherits.

### Charter Coverage

| Charter | Status | Notes |
| --- | --- | --- |
| intent-requirements | covered | Depth budget versus opt-in scope, the Plan 1/Plan 2 holds-quest contract, and replay context were reviewed and merged. |
| architecture-anti-sprawl | covered | Recursion versus flat loop, the clearing-owner proposal (dismissed), branch handling via loader rule, and #1019 sequencing were reviewed. |
| hostile-generalist | covered | Depth-failure path, branch selection, replay context, retry scope, backward resets and token-keyed ambiguity were reviewed. |
| test-integrity | covered | Missing clearing, guard, depth-failure, non-fight opt-in and line-order tests were identified. |

### Blind Spots

- Quest 33 trigger conditions at :100/:128 were not read, so the holds-quest contradiction is unconfirmed.
- Whether ResumeShelvedQuest raises a quest_granted step start was not verified in source.
- How PushDepth failure propagates through evaluate and fire was not verified in source.

### Recommended Follow-ups

- Read quest 33 conditions at :100 and :128 before Plan 1 fixes the holds-quest rule.
- Trace the PushDepth failure path in internal/questengine/engine.go and define the token-retention invariant.
- Confirm whether the resume path emits a step start for the resumed step.

## Dismissed Candidates

| Source Finding IDs | Reason |
| --- | --- |
| F-007 (architecture-anti-sprawl) | Two Stage 3 challenges showed the recommendation would break the feature: clearQuestStepCounts runs on every forward progress move, so clearing QuestEarly there would wipe remembered tokens before their steps open. The prefix-collision example is also wrong, since a separator-inclusive '28-' match cannot hit '280-'. The remaining backward-reset concern is kept under F-018. |
