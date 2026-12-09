# Skeptics' Council Review Report

## Run Metadata
- **Mode:** `bar`
- **Target:** `C:\Users\Calabe Davis\workspace\DOGMud\docs\superpowers\plans\2026-12-09-quest-early-actions-plan-1.md, C:\Users\Calabe Davis\workspace\DOGMud\docs\superpowers\specs\2026-12-09-quest-early-actions-design.md`
- **Provider:** `claude`
- **Charters:** intent-requirements, ruleset-compliance, architecture-anti-sprawl, hostile-generalist, test-integrity, state-data-integrity
- **Target Kind:** `spec`
- **Scope Tier:** `standard`
- **Panel Cap:** 6
- **Matched Signals:** cache, migration, retry, specs, token, unit tests, unmarshal
- **Duration:** 11m 37s
- **Summary:** 10 Findings (Actionable), 8 Concerns (Investigate), 2 Observations (Informational), 0 Dismissed, 1 Flagged

### Warnings
- capped confidence from high to medium for target_text_only item(s): A-007

## Triage Summary

| ID | Tier | Severity | Confidence | Basis | Title | Location |
| --- | --- | --- | --- | --- | --- | --- |
| A-001 | Finding | medium | high | verified_source | Spec-required unit test 'forgotten once fired ... later in the same chain' is missing | Plan Task 3 Step 1 (internal/questengine/early_test.go) |
| A-002 | Finding | medium | high | verified_source | No test requires forgetEarly in fire; fireOneEarly's sweep hides it and contradicts the spec's 'only place' | Plan Task 3 Step 4 (fireOneEarly, forgetEarly), Step 6.6, Step 9 |
| A-003 | Finding | medium | high | verified_source | Authoring docs omit that early actions are remembered only while the quest is held; conflicts with Garve rewording | Plan Task 3 Step 4 rememberEarly; Task 7 Steps 1 and 4; Spec 'What the player sees' (Kill chains) |
| A-004 | Finding | medium | high | verified_source | Smoke flee-allowed assertion has no refused-before premise and is never shown able to fail | Plan Task 6 Step 1 first test; Task 6 Step 3 |
| A-005 | Finding | medium | medium | verified_source | Flat-loop 'outermost' flag lives in earlyAtStepStart, so held/explore grants nest a second loop; docs overstate 3 levels | Plan Task 3 Step 4 (earlyAtStepStart), Step 5 (stepstart.go), Task 7 Step 2 'Flat, not nested' bullet |
| A-006 | Finding | medium | medium | verified_source | Step-keyed memory lets replay fire a different alternative trigger with different prerequisites | Plan Task 3 Step 4 fireOneEarly; Task 1 Steps 4-5 (validateEarly called per trigger) |
| A-007 | Finding | medium | medium | target_text_only | Spec's gated smoke tests narrowed without a recorded correction (worst-case burst and Malia's two-ahead trip) | Plan Task 6 Step 1 (coulee_early_actions_smoke_test.go) vs Spec 'Plan 1: engine, save, loader, quest 28' item 5 |
| A-008 | Finding | low | high | verified_source | Plan cites Task 4 for the depth and cross-quest tests, which live in Task 3 | Plan 'Corrections to the spec' item 1; 'Decisions taken without asking' first row |
| A-009 | Finding | low | high | verified_source | TestEarly_NotRemembered subtests pass without the feature; guard mutations are never shown | Plan Task 3 Step 1 TestEarly_NotRemembered; Task 3 Step 9 |
| A-010 | Finding | low | medium | verified_source | Saved tokens are only forgotten via opted-in triggers; non-opted grants or a dropped counts_early leave them stale | Plan Task 3 Step 4 forgetEarly and fireOneEarly; Task 2 clearQuestEarly paths |
| A-011 | Concern | medium | medium | target_text_only | Has_flag and set_flag refusal cases may be rejected by Validate's earlier flag check before validateEarly | Plan Task 1 Step 1 TestValidateEarly_Refusals; Task 1 Step 5 call placement |
| A-012 | Concern | medium | medium | target_text_only | A burst queues several lessons' npc_say lines on Dewey, so the next live prompt lags behind stale ones | Plan Task 5 (no early_line); Task 8 Step 5 item 3; Facts row on QueueNpcSay/Mob.Command |
| A-013 | Concern | medium | medium | target_text_only | Quest 28's 28-examined alternatives both opt in; a guide look replays look dewey's lines by file order | Plan Task 5 Step 3 (opt-in list and replacement comment above :235) |
| A-014 | Concern | low | medium | target_text_only | renamedToken refactor claims identical behaviour with no multi-hop, cycle or dedupe tests | Plan Task 2 Step 5; TestQuestEarly_FollowsAStepRename |
| A-015 | Concern | low | low | target_text_only | Branched-step refusal test fixture may fail branch validation before validateEarly | Plan Task 1 Step 1 TestValidateEarly_RefusesABranchedStep |
| A-016 | Concern | low | low | target_text_only | Early drain loop termination depends on unshown fire visited/Handled semantics | Plan Task 3 Step 4 earlyAtStepStart/fireOneEarly and the termination note |
| A-017 | Concern | low | low | target_text_only | rememberEarly reads e.quests, which the plan never shows or adds | Plan Task 3 Step 4 rememberEarly |
| A-018 | Concern | low | low | target_text_only | Look-guide-counts-both-lessons comment depends on unverified event order and has no test | Plan Task 5 Step 3 comment replacement above :235 |
| A-019 | Observation | low | medium | verified_source | Memory lifecycle hard-codes the literal step 'end' without a loader rule | Plan Task 2 Step 5; Task 3 Step 4 rememberEarly; Task 1 Step 4 validateEarly |
| A-020 | Observation | low | medium | verified_source | rememberEarly hand-rolls missing-condition checks instead of reusing EvalConditions | Plan Task 3 Step 4 rememberEarly |

## Findings (Actionable)

### A-001: Spec-required unit test 'forgotten once fired ... later in the same chain' is missing
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `spec coverage`
- **Location:** `Plan Task 3 Step 1 (internal/questengine/early_test.go)`
- **Finding:** Spec Plan 1 item 3 lists a unit test for a remembered token being forgotten when its trigger fires normally later in the same chain. The plan has no such test. The only normal-fire forget test (TestEarly_ADepthStopKeepsTheMemory) fires trip in a separate, later Notify.
- **Evidence:** Spec: 'forgotten once fired, including when it fires normally later in the same chain'. Plan: `doCommand(e, p, ctx, "trip")` runs after the depth-limited evaluate, as a new event.
- **Failure Scenario:** Within one evaluation a counts_early trigger fails and is remembered, then fires normally through triggerIndex after an earlier trigger opened its step. If forgetEarly were ever moved off fire's shared success path, the token would stay saved and no test would catch it.
- **Impact:** A spec-listed acceptance test is absent, so the forget-on-success rule has no regression cover on the path the spec names.
- **Recommendation:** Add one test where a single event both opens the step and field-matches the remembered trigger. Assert the token is gone after that one Notify. Pair it with the F-013 mutation so it cannot pass through the fireOneEarly sweep alone.
- **Verification Hint:** Search the spec's Plan 1 item 3 for 'same chain' and check that no TestEarly_ function in Plan Task 3 Step 1 remembers and forgets within one Notify.
- **Source Findings:** `F-002 (ruleset-compliance), F-018 (intent-requirements)`
- **Adjudication Rationale:** These are duplicates, and every Stage 3 charter agreed. The gap is proven directly by the spec and plan text.

### A-002: No test requires forgetEarly in fire; fireOneEarly's sweep hides it and contradicts the spec's 'only place'
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `test integrity`
- **Location:** `Plan Task 3 Step 4 (fireOneEarly, forgetEarly), Step 6.6, Step 9`
- **Finding:** fireOneEarly forgets any remembered token the player already holds. Every test that asserts the memory is emptied passes through a step start that runs this sweep, so removing `forgetEarly(t, player)` from fire fails no test. Task 3 Step 9 does not try that mutation. The plan's sweep also contradicts the spec's statement that forgetEarly is 'the only place a token is forgotten by the engine'.
- **Evidence:** fireOneEarly: `if player.HasQuest(t.earlyToken) { rec.ForgetEarly(t.earlyToken); continue }`. Step 9 mutates only the rememberEarly call and the running check. Spec: 'This is the only place a token is forgotten by the engine'.
- **Failure Scenario:** An implementer leaves out forgetEarly after executeActions and every TestEarly_ test passes. When a grant's own step start is cut off by the depth limit, the token then stays in the saved character while its step is held, until a later step start or end.
- **Impact:** A spec-called-out behaviour has no regression protection, and the spec and plan disagree about where forgetting happens.
- **Recommendation:** Keep the sweep. Deleting it would strand tokens for steps granted by non-opted alternatives or other routes, and the loop's termination partly relies on it (see the Stage 3 challenges). Instead, fix the spec's 'only place' wording, add a Step 9 mutation that removes forgetEarly, and add a test where the grant's step start is depth-cut and the token is forgotten in that same event.
- **Verification Hint:** Comment out `forgetEarly(t, player)` in fire and run `go test ./internal/questengine/ -run TestEarly_ -count=1`. If all tests pass, the gap is confirmed.
- **Source Findings:** `F-013 (test-integrity)`
- **Adjudication Rationale:** The diagnosis was traced and confirmed by several charters. The finding's main recommendation (delete the sweep) was challenged well by test-integrity, state-data-integrity and architecture as causing a regression, so the recommendation is replaced here.

### A-003: Authoring docs omit that early actions are remembered only while the quest is held; conflicts with Garve rewording
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `documentation correctness`
- **Location:** `Plan Task 3 Step 4 rememberEarly; Task 7 Steps 1 and 4; Spec 'What the player sees' (Kill chains)`
- **Finding:** rememberEarly returns unless the player holds the quest's first step and not end. Actions done before accepting, or while the quest is shelved (no progress), are never remembered. The Task 7 skill text ('Do not write "that does not count yet" lines for an opted-in step: it will count') and quests/context.md never state this. The spec's Plan 2 Garve rewording ('Garve will count that scout once he gives you the job') promises the opposite.
- **Evidence:** rememberEarly: `if !player.HasQuest(quests.PartsToToken(t.questId, q.Steps[0].Id)) || player.HasQuest(..."end") { return }`. Facts: 'Character.HasQuest(token): false with no progress for the quest'. Skill bullet quoted above. Spec Garve example.
- **Failure Scenario:** A Plan 2 writer follows the skill, deletes quest 33's 'does not count yet' line, and writes the Garve promise. A player kills the scout before accepting, nothing is remembered, and they must kill it again, which contradicts the line.
- **Impact:** Plan 1 ships docs that teach a wrong rule. Player-visible false lines would arrive with Plan 2 content. Quest 28 is unaffected.
- **Recommendation:** Add one bullet to both SKILL.md copies and to quests/context.md: an action counts early only after the quest is accepted and before it ends, and never while it is shelved. Fix the spec's Garve example, or get an owner ruling. No new machinery.
- **Verification Hint:** Compare Plan Task 3 Step 4 rememberEarly guards with the Task 7 Step 4 last bullet and the spec's Garve reword.
- **Source Findings:** `F-006 (hostile-generalist), F-020 (intent-requirements)`
- **Adjudication Rationale:** Merged as the same root cause by every charter. The contradiction is visible within the plan and spec text. Frequency of pre-acceptance kills is unknown.

### A-004: Smoke flee-allowed assertion has no refused-before premise and is never shown able to fail
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `weak assertion`
- **Location:** `Plan Task 6 Step 1 first test; Task 6 Step 3`
- **Finding:** TestSmoke_Quest28TripDoneEarlyCountsWhenTheSpikeLands checks that TryRoomBehavior(flee) returns false after the spike, but never checks that it returned true (refused) beforehand. Task 6 Step 3's mutation fails earlier, at RemembersEarly, so the flee assertion is never shown to be able to fail.
- **Evidence:** The only TryRoomBehavior call comes after `w.succeeded("cast", ...)`. The facts row cites the existing refused-before probe pattern at the smoke helpers. Step 3 removes counts_early from trip, which fails at 'not remembered'.
- **Failure Scenario:** The room tree is not loaded or the user is not placed, so TryRoomBehavior returns false regardless of quest state. The test passes while Malia's actual symptom (ring refusing flee) could remain broken.
- **Impact:** The one end-to-end check of the motivating bug can pass vacuously.
- **Recommendation:** At step attacked, before the early trip, assert TryRoomBehavior(flee) returns true (refused). Then assert false after the spike.
- **Verification Hint:** Read Plan Task 6 Step 1: no TryRoomBehavior call precedes the cast.
- **Source Findings:** `F-014 (test-integrity)`
- **Adjudication Rationale:** Supported by ruleset-compliance and test-integrity. The missing premise is visible in the plan's test text.

### A-005: Flat-loop 'outermost' flag lives in earlyAtStepStart, so held/explore grants nest a second loop; docs overstate 3 levels
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `broken invariant / documentation accuracy`
- **Location:** `Plan Task 3 Step 4 (earlyAtStepStart), Step 5 (stepstart.go), Task 7 Step 2 'Flat, not nested' bullet`
- **Finding:** guard.early.running is set only inside earlyAtStepStart, but atStepStart runs explore and held first. A grant made by held or explore at the outer step start opens a nested step start that finds running=false and drains its own early loop one level deeper. The spec's 'run only at the outermost step start' is therefore not enforced. The Task 7 context.md sentence 'a burst of any length uses 3 levels from a room entry' is also false for the plan's own cross-quest test, which reaches a fourth level.
- **Evidence:** atStepStart: `result := e.exploreAtStepStart(...); result.merge(e.heldAtStepStart(...)); result.merge(e.earlyAtStepStart(...))`. earlyAtStepStart: `if guard.early.running { return NotifyResult{} }; guard.early.running = true`. Docs: 'a burst of any length uses 3 levels from a room entry'. TestEarly_AnotherQuestOpenedInsideABurst grants 701-heard from a quest_granted trigger inside the burst.
- **Failure Scenario:** The outer step start's held check grants step B. B's nested step start runs the early loop at level 3, and the remembered grants' step starts land at level 4 or deeper. Near QuestChainDepthLimit, nested step starts are skipped silently, which is the stranding the flat design was meant to prevent.
- **Impact:** Quest 28 at limit 10 is probably unaffected. The guarantee stated in the spec and context.md is wrong for mixed held/explore/early step starts, which Plan 2 content may hit.
- **Recommendation:** Set the flag on entry to the outermost atStepStart, let nested step starts only enqueue their quest, and drain the queue once at the end of the outermost atStepStart. Reword the docs: remembered steps fire one level below the outermost step start, and grants from their own step starts nest normally.
- **Verification Hint:** Add a variant of TestEarly_ABurstStaysOneLevelDeep where the outer step's held item grants an intermediate step before two remembered steps, run it at NewEvalGuard(3), and check DepthExceeded.
- **Source Findings:** `F-004 (architecture-anti-sprawl), F-024 (hostile-generalist), F-025 (ruleset-compliance)`
- **Adjudication Rationale:** All five challenging charters supported F-004 and merged F-024/F-025 as its documentation side. The code ordering is visible in the plan.

### A-006: Step-keyed memory lets replay fire a different alternative trigger with different prerequisites
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `illegal state transition`
- **Location:** `Plan Task 3 Step 4 fireOneEarly; Task 1 Steps 4-5 (validateEarly called per trigger)`
- **Finding:** Memory stores only the granted step token, and fireOneEarly fires the first opted-in trigger for that token that is open now. validateEarly checks each trigger alone, so opted-in alternatives granting the same step may have different has/missing conditions. A remembered action can then be credited through a trigger whose action and prerequisites the player never met.
- **Evidence:** fireOneEarly: `for _, t := range e.earlyByQuest[questId] { if !rec.RemembersEarly(t.earlyToken) { continue } ... if !e.triggerOpen(t, player) { continue } r := e.fire("early", t, ...)`. Validate loops `r.validateEarly(t)` with no rule across triggers.
- **Failure Scenario:** Trigger A (kick, has Q-x) and B (trip, has Q-y) both opt in and grant Q-s. Kick fails and Q-s is remembered. Later Q-y opens, B is open, and B fires: Q-s is granted and saved, and B's 'Down it goes.' plays, though the player never tripped and A's prerequisite may never open.
- **Impact:** Probably not reachable in Plan 1, since quest 28's two 28-examined alternatives appear to share has: 28-looked. It becomes reachable once Plan 2 opts in alternatives with differing conditions (frequency unknown).
- **Recommendation:** Simplest fix: allow at most one counts_early trigger per granted token. That fixes both progress correctness and the line attribution in the 28-examined concern. At minimum, refuse alternatives whose has/missing differ. Add a refusal test.
- **Verification Hint:** Plan Task 1 Step 5 Validate loop and Task 3 Step 4 fireOneEarly; check that no Task 1 refusal test covers two counts_early triggers granting one token.
- **Source Findings:** `F-012 (state-data-integrity)`
- **Adjudication Rationale:** Supported by state-data-integrity and architecture. Several charters noted the same-conditions rule fixes progress but not line attribution, so the stronger one-trigger-per-token rule is recommended. Severity reflects future-only reachability.

### A-007: Spec's gated smoke tests narrowed without a recorded correction (worst-case burst and Malia's two-ahead trip)
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `spec coverage`
- **Location:** `Plan Task 6 Step 1 (coulee_early_actions_smoke_test.go) vs Spec 'Plan 1: engine, save, loader, quest 28' item 5`
- **Finding:** Spec Plan 1 item 5 asks for three gated spine smoke tests. Task 6 does not match two of them. (1) The worst-case test (every Proving lesson done early; assert 28-tripped, Dewey's lines in step order, last line naming the flee) is replaced by a walk-in that does three lessons and asserts only the step. (2) Malia's case moves from 'trip during the attack lesson' (two steps ahead) to the spike lesson (one step ahead). The full burst and its line order are checked only against the orderedCtx mock. 'Corrections to the spec' lists only the depth and resume changes, so neither narrowing is recorded.
- **Evidence:** Spec item 5: 'Malia's case: the trip done during the attack lesson counts when the trip step opens' and 'The worst case: every Proving lesson done early. Assert 28-tripped, that the lesson lines print in step order, and that the last line names the flee.' Plan smoke 1 starts at `w.lessonsTo("attacked")`. Smoke 2 runs only warcry/conditions/cooldowns and asserts `checked_cooldowns`. The Corrections section has items 1 (Depth) and 2 (Resume) only.
- **Failure Scenario:** Malia trips while Dewey asks for the attack. The trip is remembered, fails triggerOpen at the attack step start, and must survive to fire at the spike step start. That retry path is never run through the bridge and the ring. Separately, real QueueNpcSay could drop Dewey's lines (he must be in the bridge's room) or reorder them in a seven-lesson burst, and both the mock test and the reduced smoke test would still pass.
- **Impact:** The case the player reported, and the line-order guarantee that justifies shipping quest 28 with no early_line, are not tested end to end. This is a test gap; no runtime defect has been shown.
- **Recommendation:** Start smoke test 1 at the attack lesson (trip, then attack, then spike). Add the worst-case smoke test through newSpineWalk, asserting 28-tripped, the flee probe, and the order of Dewey's queued lines. Or record both narrowings as a third correction, with the owner's agreement.
- **Verification Hint:** Compare Spec 'Plan 1' item 5 with the three test bodies in Plan Task 6 Step 1 and with the 'Corrections to the spec' list.
- **Source Findings:** `F-001 (intent-requirements), F-003 (ruleset-compliance), F-008 (hostile-generalist), F-015 (test-integrity)`
- **Adjudication Rationale:** Every charter that challenged these supported or merged them as one root cause. The test gap is proven directly by comparing the spec and plan text. F-008 also carried part of the same-chain forget-test gap, which is resolved in the forget-test finding.

### A-008: Plan cites Task 4 for the depth and cross-quest tests, which live in Task 3
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `internal consistency`
- **Location:** `Plan 'Corrections to the spec' item 1; 'Decisions taken without asking' first row`
- **Finding:** 'Corrections to the spec' item 1 ('Task 4 tests limit 3 ... and limit 1') and the first decisions row ('the cross-quest test in Task 4 goes') point to Task 4. Those tests are in Task 3's early_test.go; Task 4 contains only the bridge tests.
- **Evidence:** Task 4 Files: only internal/questengine/early_bridge_test.go. TestEarly_ABurstStaysOneLevelDeep, TestEarly_ADepthStopKeepsTheMemory and TestEarly_AnotherQuestOpenedInsideABurst are in Task 3 Step 1.
- **Failure Scenario:** A subagent executing Task 4 looks for the depth tests, duplicates them, or reports the plan incomplete. A reverted queue decision could leave the cross-quest test in place.
- **Impact:** Execution confusion only; no runtime effect.
- **Recommendation:** Change both references to Task 3.
- **Verification Hint:** Search the plan for 'Task 4' and compare with the Files lists of Tasks 3 and 4.
- **Source Findings:** `F-017 (intent-requirements), F-021 (ruleset-compliance)`
- **Adjudication Rationale:** Exact duplicates; every charter agreed.

### A-009: TestEarly_NotRemembered subtests pass without the feature; guard mutations are never shown
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `test validity`
- **Location:** `Plan Task 3 Step 1 TestEarly_NotRemembered; Task 3 Step 9`
- **Finding:** Every NotRemembered subtest asserts empty tokens or an unheld step, which the unchanged engine already produces. Step 9 removes only the whole rememberEarly call and the running check, so no individual guard in rememberEarly (holds-quest, end, token held, missing) is shown to be needed.
- **Evidence:** Assertions are `assert.Empty(t, p.tokens)` or `assert.False(t, p.HasQuest("700-tripped"))`. Step 9 lists two mutations only.
- **Failure Scenario:** A regression drops the missing-condition guard from rememberEarly. The matching subtest might still pass if the mock setup happens to block the path, and nothing proves it would fail.
- **Impact:** The guard tests give weaker evidence than they appear to, against the brief's fail-without-the-change bar.
- **Recommendation:** Extend Step 9: remove each rememberEarly guard in turn and confirm the matching subtest fails. TestEarly_RememberedThenFiredWhenTheStepOpens already serves as the positive control.
- **Verification Hint:** Read TestEarly_NotRemembered assertions against an engine without rememberEarly; read Task 3 Step 9's mutation list.
- **Source Findings:** `F-019 (intent-requirements)`
- **Adjudication Rationale:** Supported by four charters. Following ruleset-compliance's extension, the recommendation is mutations rather than duplicate positive tests.

### A-010: Saved tokens are only forgotten via opted-in triggers; non-opted grants or a dropped counts_early leave them stale
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `resource lifecycle`
- **Location:** `Plan Task 3 Step 4 forgetEarly and fireOneEarly; Task 2 clearQuestEarly paths`
- **Finding:** forgetEarly returns when t.earlyToken is empty, and the fireOneEarly sweep iterates only earlyByQuest. If a remembered step is granted by a trigger that does not opt in, or a trigger later loses counts_early, the saved token is never swept until end or ClearQuestToken. A quest shelved forever keeps it indefinitely, and re-adding counts_early later would replay a long-stale action.
- **Evidence:** forgetEarly: `if t.earlyToken == "" || !player.HasQuest(t.earlyToken) { return }`. fireOneEarly: `for _, t := range e.earlyByQuest[questId]`. clearQuestEarly runs only on `newStep == end` and in ClearQuestToken.
- **Failure Scenario:** A content edit drops counts_early from a trigger. Characters that remembered it carry a dead questearly entry. If the flag is re-added, the entry fires at the next step start long after the action.
- **Impact:** Save clutter and a latent stale replay. Theoretical today; no shipped trigger toggles.
- **Recommendation:** After executeActions in fire, drop any remembered token of t.questId that the player now holds, keyed on the token rather than the trigger's flag. Small change, no new layer.
- **Verification Hint:** Unit test: remember 700-tripped, re-register quest 700 with CountsEarly=false on trip, fire trip normally, and check whether p.tokens still holds 700-tripped.
- **Source Findings:** `F-022 (architecture-anti-sprawl)`
- **Adjudication Rationale:** Supported and extended by test-integrity and state-data-integrity. The extension (non-opted alternatives) widens the realistic path. Impact is calibrated as low.

## Concerns (Investigate)

### A-011: Has_flag and set_flag refusal cases may be rejected by Validate's earlier flag check before validateEarly
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `test correctness`
- **Location:** `Plan Task 1 Step 1 TestValidateEarly_Refusals; Task 1 Step 5 call placement`
- **Finding:** earlyQuest declares no Flags. The has_flag case (HasFlag 900-x) and set_flag case (Key x) may be refused by Validate's flag check, which runs before validateEarly, with a different message, so the strings.Contains assertion would fail.
- **Evidence:** Facts: 'Quest.Validate checks triggers, then steps (seen), flags, then validateBranches ...'. The branched test declares Flags; earlyQuest does not.
- **Failure Scenario:** Step 6 does not go green. The implementer loosens the assertion or moves validateEarly before prepareBranches, which breaks its branch read.
- **Impact:** Implementation friction and the risk of a weakening fix. Test-only.
- **Recommendation:** Declare matching flags in earlyQuest for these cases, so the only remaining fault is the counts_early rule.
- **Verification Hint:** Run `go test ./internal/quests/ -run TestValidateEarly_Refusals -count=1 -v` after Task 1, and read the flag block in Quest.Validate (`grep -n -i flag internal/quests/quests.go`).
- **Source Findings:** `F-005 (hostile-generalist), F-010 (ruleset-compliance)`
- **Adjudication Rationale:** Duplicates. They depend on unshown flag-validation behaviour, so they stay in Tier 2.

### A-012: A burst queues several lessons' npc_say lines on Dewey, so the next live prompt lags behind stale ones
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `cross-component UX`
- **Location:** `Plan Task 5 (no early_line); Task 8 Step 5 item 3; Facts row on QueueNpcSay/Mob.Command`
- **Finding:** Quest 28's lesson lines are Dewey's npc_say lines, not actor lines. A burst queues several lessons' lines on one mob, and they play with normal pauses. A player who flees at once hears stale prompts in the ring, and Dewey's next live prompt is scheduled behind them.
- **Evidence:** Facts: mob commands schedule from lastCommandTurn. Task 8: 'a burst can take tens of seconds'. Plan facts say quest 28's actions are only grant, npc_say and one actor, which contradicts the spec's 'each lesson's own actor line' rationale.
- **Failure Scenario:** Malia does six lessons early, warcries, and flees immediately. Dewey keeps saying 'Type consider effigy' and similar, and the post-flee prompt arrives tens of seconds late or in a room she has left.
- **Impact:** Reachable in Plan 1 for any quest 28 player who does two or more lessons early. The prompt is delayed or misleading; the player is not stuck.
- **Recommendation:** Make Task 8 Step 5 item 3 a pass/fail criterion with a stated bound, and record the stale-tail trade-off in the decisions table. Dropping npc_say from replay conflicts with owner ruling 3 and needs an owner decision.
- **Verification Hint:** Read Mob.Command and lastCommandTurn in internal/mobs/mobs.go. In the hands-on test, flee right after the burst and time Dewey's next prompt.
- **Source Findings:** `F-007 (hostile-generalist)`
- **Adjudication Rationale:** The mechanism is supported. Scheduling is unverified runtime behaviour. Per architecture's challenge, the engine-changing recommendations are downgraded to an owner decision.

### A-013: Quest 28's 28-examined alternatives both opt in; a guide look replays look dewey's lines by file order
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `content correctness`
- **Location:** `Plan Task 5 Step 3 (opt-in list and replacement comment above :235)`
- **Finding:** Both look dewey (:235) and look_at guide (:256) grant 28-examined and opt in. fireOneEarly fires the first remembered and open trigger in file order, so after a guide look the look dewey lines play and the guide's actor line never does. The new YAML comment says the guide lesson 'counts'. The spec defers alternative-line checks to Plan 2, but quest 28 ships in Plan 1.
- **Evidence:** fireOneEarly loops earlyByQuest in file order. Facts: '(look_at guide) actor'; the comment at :226-234 says both need 28-looked. Spec: 'Plan 2 checks that each alternative's line reads right'.
- **Failure Scenario:** A new player types look guide before a bare look. When 28-looked opens, look dewey's lines play instead of the guide's actor line.
- **Impact:** Wrong lesson text in the shipped tutorial quest. Progress is not blocked.
- **Recommendation:** Opt in only one 28-examined trigger in Plan 1 (this matches the one-per-token rule recommended for F-012), fix the comment, and add a look-guide-first quest 28 test.
- **Verification Hint:** Read 28-waking_to_gaius.yaml:226-283 and compare the grants, conditions and lines of both triggers.
- **Source Findings:** `F-009 (intent-requirements), F-011 (ruleset-compliance)`
- **Adjudication Rationale:** Duplicates, and the mechanism is confirmed from plan code. The exact lines and conditions depend on YAML not shown, so this stays in Tier 2.

### A-014: renamedToken refactor claims identical behaviour with no multi-hop, cycle or dedupe tests
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `regression coverage`
- **Location:** `Plan Task 2 Step 5; TestQuestEarly_FollowsAStepRename`
- **Finding:** Task 2 replaces renameQuestSteps' inline chain-following with renamedToken and claims 'keeps the old behaviour exactly'. New tests cover one hop and one cross-quest case only. Multi-hop chains, cycles, cross-and-back chains and renameQuestEarly's dedupe are untested.
- **Evidence:** 'This keeps the old behaviour exactly'. renameQuestEarly doc: 'Two old tokens renamed to one new token leave it once', and no test checks it.
- **Failure Scenario:** The old loop handled a cycle or two-hop chain differently, so saved progress migrates to a different step after the PR, and existing single-hop tests do not catch it.
- **Impact:** Possible silent change to save migration when the manifest has chains (frequency unknown).
- **Recommendation:** Add a renamedToken table test (one hop, two hops, cycle, cross-quest, cross-and-back) run against the old code first, plus a dedupe case.
- **Verification Hint:** Run `grep -rn "RenameQuestSteps\|renameQuestSteps" internal/characters/*_test.go` and check for chains of two or more hops.
- **Source Findings:** `F-027 (test-integrity)`
- **Adjudication Rationale:** Supported by architecture. The old implementation is not shown, so this stays in Tier 2.

### A-015: Branched-step refusal test fixture may fail branch validation before validateEarly
- **Severity:** `low` | **Confidence:** `low` | **Evidence Basis:** `target_text_only` | **Category:** `test integrity`
- **Location:** `Plan Task 1 Step 1 TestValidateEarly_RefusesABranchedStep`
- **Finding:** TestValidateEarly_RefusesABranchedStep declares a side flag and left/right branched steps, but nothing sets the flag and nothing grants right. If validateBranches requires these, both the refusal and the control assertion fail for unrelated reasons.
- **Evidence:** The fixture has one trigger granting 901-left and no set_flag. Facts: validateBranches and prepareBranches run before validateEarly.
- **Failure Scenario:** The control 'the same quest without counts_early is valid' fails. The implementer weakens the test or reorders validateEarly, which breaks the branch read.
- **Impact:** Test-only friction.
- **Recommendation:** Build the fixture from an existing valid branched-quest test fixture.
- **Verification Hint:** Run `go test ./internal/quests/ -run TestValidateEarly_RefusesABranchedStep -count=1 -v` and read validateBranches in internal/quests/branches.go.
- **Source Findings:** `S3-001 (test-integrity)`
- **Adjudication Rationale:** A Stage 3 new finding with no peer challenge, dependent on unshown validation code, so it defaults to Tier 2. It is distinct from the flag-fixture concern (different test).

### A-016: Early drain loop termination depends on unshown fire visited/Handled semantics
- **Severity:** `low` | **Confidence:** `low` | **Evidence Basis:** `target_text_only` | **Category:** `termination`
- **Location:** `Plan Task 3 Step 4 earlyAtStepStart/fireOneEarly and the termination note`
- **Finding:** `for e.fireOneEarly(...) {}` ends only if fire refuses a trigger already visited, or returns Handled=false when it does not fire. The facts table says fire 'marks visited' but not that it checks visited.
- **Evidence:** Note: 'each pass either fires a trigger, which fire marks visited ... so it cannot fire again'. `if r.Handled { return true }` inside the loop.
- **Failure Scenario:** A remembered grant is refused by GiveQuestToken (forward-only), the token stays unheld, triggerOpen stays true, and if fire lacks a visited check the loop spins and hangs that player's event.
- **Impact:** Theoretical server hang if fire's semantics differ. Low reachability in Plan 1.
- **Recommendation:** Confirm fire skips visited triggers. If it does not, add a guard.visited check, or a local fired set, in fireOneEarly. Keep the sweep, which also helps the loop end.
- **Verification Hint:** Read `func (e *Engine) fire` in internal/questengine/engine.go and confirm it returns early when the trigger is in guard.visited, and when Handled is set.
- **Source Findings:** `F-028 (hostile-generalist), F-029 (test-integrity)`
- **Adjudication Rationale:** Duplicates that rely on unshown engine code. All challenges agreed low severity is right.

### A-017: rememberEarly reads e.quests, which the plan never shows or adds
- **Severity:** `low` | **Confidence:** `low` | **Evidence Basis:** `target_text_only` | **Category:** `internal consistency`
- **Location:** `Plan Task 3 Step 4 rememberEarly`
- **Finding:** rememberEarly uses `e.quests[t.questId]` to find the first step. The facts row lists only the four trigger indexes, and no task adds a quest map.
- **Evidence:** `q := e.quests[t.questId]`. The facts row lists triggerIndex, exploreByArea, exploreByQuest and heldByQuest. Task 3 Step 6 adds only earlyByQuest.
- **Failure Scenario:** Step 8 fails to compile, and the implementer improvises a new per-quest map.
- **Impact:** Possible build break. Challenges note the branch gate (GrantOnPath) likely already needs quest definitions, so this is probably fine.
- **Recommendation:** Confirm the field exists. If it does not, store the first-step token on indexedTrigger at RegisterQuest time, next to earlyToken.
- **Verification Hint:** Run `grep -n "e.quests" internal/questengine/*.go` on the #1019 head.
- **Source Findings:** `F-016 (architecture-anti-sprawl)`
- **Adjudication Rationale:** Two challenges reasonably argued the facts row does not exclude an existing map. It stays a low concern rather than being dismissed because it is unverified either way.

### A-018: Look-guide-counts-both-lessons comment depends on unverified event order and has no test
- **Severity:** `low` | **Confidence:** `low` | **Evidence Basis:** `target_text_only` | **Category:** `unverified behavioural claim`
- **Location:** `Plan Task 5 Step 3 comment replacement above :235`
- **Finding:** The rewritten quest 28 comment claims one look guide before a bare look counts both lessons. This depends on whether the look_at event is evaluated before the bare-look grant, and no Task 5 or 6 test sends 'guide'.
- **Evidence:** New comment text quoted in Task 5 Step 3. No test body in Tasks 5 or 6 uses 'guide'.
- **Failure Scenario:** The look_at is evaluated after 28-looked's step start has already run, or the bare-look trigger does not match look guide. The comment then misleads future writers.
- **Impact:** Documentation may describe behaviour that never happens. Gameplay impact is small.
- **Recommendation:** Add one quest 28 test that sends the real event sequence for look guide before looked and asserts both steps are reached. Otherwise drop the claim.
- **Verification Hint:** Search Task 5 and Task 6 test bodies for 'guide'; read how the command layer dispatches look guide.
- **Source Findings:** `F-030 (test-integrity)`
- **Adjudication Rationale:** Related to the 28-examined concern but distinct (event ordering). It relies on unshown dispatch code.

## Observations (Informational)

### A-019: Memory lifecycle hard-codes the literal step 'end' without a loader rule
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `persistence invariant`
- **Location:** `Plan Task 2 Step 5; Task 3 Step 4 rememberEarly; Task 1 Step 4 validateEarly`
- **Finding:** rememberEarly refuses only when <id>-end is held, and GiveQuestToken clears tokens only when newStep == end. The 'every quest has end' basis is a content scan, not a loader rule.
- **Evidence:** `if newStep == \`end\``; `player.HasQuest(quests.PartsToToken(t.questId, "end"))`. Facts: 'Every shipped quest has an end step ... scan'.
- **Impact:** Not reachable with shipped quests. A future quest with a differently named final step would keep stale tokens and keep remembering after completion.
- **Recommendation:** Add one validateEarly refusal: counts_early requires the quest to have a step with Id end. Add a refusal test.
- **Verification Hint:** Plan Task 1 Step 4 validateEarly has no end-step check; see the decisions row on 'holds its first step and not end'.
- **Source Findings:** `F-026 (state-data-integrity)`
- **Adjudication Rationale:** Supported by ruleset-compliance and state-data-integrity. It is unreachable with current content, so it is an observation with a cheap hardening step.

### A-020: rememberEarly hand-rolls missing-condition checks instead of reusing EvalConditions
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `duplicated logic`
- **Location:** `Plan Task 3 Step 4 rememberEarly`
- **Finding:** rememberEarly checks `missing` with slices.ContainsFunc(..., player.HasQuest), separately from EvalConditions, which triggerOpen uses. This gives two code paths for what a condition means.
- **Evidence:** `slices.ContainsFunc(t.def.Conditions.Missing, player.HasQuest)`. Facts: triggerOpen runs EvalConditions.
- **Impact:** A future change to missing semantics in EvalConditions would not reach the remember path. Future-code risk only.
- **Recommendation:** Evaluate a Conditions value holding only Missing through EvalConditions.
- **Verification Hint:** Compare rememberEarly with the Missing handling in EvalConditions (internal/questengine/conditions.go).
- **Source Findings:** `F-023 (architecture-anti-sprawl)`
- **Adjudication Rationale:** Supported by architecture. There is no present failure path, so it is an observation.

## Coverage & Blind-Spot Audit

**Overall Assessment:** The plan broadly covers the spec. Its main weaknesses are: spec-required smoke and unit tests that were narrowed or dropped without being recorded; a flat-loop 'outermost' invariant that held/explore grants can bypass, with docs that overstate a fixed depth; authoring docs that omit the holds-quest rule; and step-keyed memory that lets alternative triggers replay the wrong lines or prerequisites. Several test-fixture and termination risks rest on engine and validation code that is not shown. No critical runtime defect was established for quest 28 in Plan 1.

### Charter Coverage

| Charter | Status | Notes |
| --- | --- | --- |
| intent-requirements | covered | Smoke-test narrowing, the missing same-chain forget test, the quest 28 alternatives' lines, guard tests that pass without the change, the doc gap on holds-quest, and wrong task references were all raised and adjudicated. |
| ruleset-compliance | covered | Spec-to-plan test coverage, flag-fixture ordering, alternatives, depth docs, and the end-step convention were reviewed, with full Stage 3 challenges. |
| architecture-anti-sprawl | covered | The flat-loop flag ownership, the e.quests dependency, stale-token lifecycle, and duplicated condition logic were reviewed. Recommendations kept simplification-first. |
| hostile-generalist | partial | Stage 2 findings (F-005..F-009, F-024, F-028) were produced and adjudicated, but this charter's Stage 3 challenge output failed semantic validation (self-reference on F-007), so its peer challenges were not counted. |
| test-integrity | covered | The unneeded forgetEarly, the vacuous flee probe, mock-only line order, rename regression coverage, and termination dependence were reviewed. S3-001 was added in Stage 3. |
| state-data-integrity | covered | Step-keyed memory replaying a different trigger, stale-token lifecycle, and the end-step hard-coding were reviewed and challenged. |

### Blind Spots

- The Stage 3 challenge output for hostile-generalist failed semantic validation and was excluded, so its peer review of findings is missing.
- No workspace verification was done: fire's visited/Handled semantics, Quest.Validate's flag and branch rules, the existence of Engine.quests, and quest 28 YAML lines and conditions are all unverified.
- The real QueueNpcSay/Mob.Command scheduling behaviour behind the burst-delay concern is unverified.
- No Stage 2 or Stage 3 timeouts were reported.

### Recommended Follow-ups

- Read `func (e *Engine) fire` in internal/questengine/engine.go to confirm the visited check and where Handled is set before relying on the drain-loop termination argument.
- Read the flag and branch checks in Quest.Validate and validateBranches to settle the fixture concerns before Task 1.
- Read 28-waking_to_gaius.yaml:226-283 to confirm both 28-examined triggers' conditions and lines, and decide on opting in one alternative only.
- Get an owner ruling on whether pre-acceptance actions should be remembered, and align the Garve example and the skill text.

## Flagged / Unrepairable Outputs

### stage3 — hostile-generalist
- **Error:** semantic validation failed (stage3): challenges[5] related_finding_ids must not self-reference target_finding_id "F-007"

```text
{"challenges":[{"target_finding_id":"F-013","stance":"challenge","argument":"The diagnosis holds: `fireOneEarly`'s sweep makes every \"memory emptied\" check pass without `forgetEarly`. The recommendation to delete the sweep would cause a regression, though. `forgetEarly(t, player)` returns at once when `t.earlyToken == \"\"`, so only an opted-in trigger can ever clear a token. Suppose the step is reached another way: a second trigger for the same step that is not opted in, a held or explore grant, or a token whose trigger later dropped `counts_early` (F-022). Then the sweep is the only thing that removes the saved token before `end` or `ClearQuestToken`. Deleting it turns a test-coverage gap into a guaranteed leak in the save file. The fix that breaks nothing is to keep the sweep and add the Step 9 mutation plus a test where the grant's own step start is cut by the depth limit. That test shows `fire`'s `forgetEarly` cleared the token in the same event.","evidence":"Plan Task 3 Step 4: `forgetEarly`: `if t.earlyToken == \"\" || !player.HasQuest(t.earlyToken) { return }`; `fireOneEarly`: `if player.HasQuest(t.earlyToken) { rec.ForgetEarly(t.earlyToken); continue }`. Task 2: `clearQuestEarly` runs only on `newStep == end` and in `ClearQuestToken`. The spec's 'Two triggers that grant one step' allows triggers for the same step where only some opt in.","related_finding_ids":["F-022"]},{"target_finding_id":"F-022","stance":"shared_root_cause","argument":"F-013 and F-022 come from the same design choice. Forgetting depends on trigger metadata (`earlyToken` set on an `indexedTrigger` in `earlyByQuest`), not on the fact the memory records: \"the player now holds this step.\" Because of that, three things go wrong together. A token can only be cleared by a trigger that is still opted in (F-022). The sweep quietly takes over the forgetting that `forgetEarly` is supposed to do, which hides missing tests (F-013). And reaching a step without an opted-in trigger leaves memory behind. One rule fixes all three: at each step star
```

## Dismissed Candidates

_None._
