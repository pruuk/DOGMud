# Skeptics' Council Review Report

## Run Metadata
- **Mode:** `car`
- **Target:** `C:\Users\Calabe Davis\workspace\DOGMud\docs\superpowers\plans\2026-12-18-follow-unification-f3c-sensed-shadower.md`
- **Provider:** `claude`
- **Charters:** ruleset-compliance, intent-requirements, architecture-anti-sprawl, hostile-generalist, test-integrity
- **Rules:** `docs/superpowers/specs/2026-12-14-follow-unification-design.md`
- **Target Kind:** `spec`
- **Scope Tier:** `standard`
- **Panel Cap:** 6
- **Matched Signals:** requirements, specs, unmarshal
- **Duration:** 8m 23s
- **Completed At:** `2026-12-18T16:25:28Z`
- **Summary:** 10 Findings (Actionable), 2 Concerns (Investigate), 1 Observations (Informational), 0 Dismissed

### Warnings
- stopped staging surrounding repo files: reached max_staged_files cap (500) before repo/internal/behaviortree/targeting_adapters_test.go
- target-cited path seeding hit cap (raw_limit=4096, matched_limit=200); some cited files were not prioritized
- staging caps dropped 1644 prioritized file(s) (touched_tests=1644): "internal/behaviortree/targeting_adapters_test.go", "internal/behaviortree/test_export.go", "internal/behaviortree/test_helpers_test.go", "internal/behaviortree/topics.go", "internal/behaviortree/topics_test.go" (+1639 more); narrow focus_paths or split the diff

## Panel Snapshot

- **ruleset-compliance** (`covered`): Compared the plan with spec sections 1.5a, 2, 4.2 and 5. It raised the merge gate, the 1.5a conflict and the missing acceptance tests, all upheld.
- **intent-requirements** (`covered`): Traced the section 2 shadower rows and the F3 test list to plan tasks. It independently found the opening-roll defect and the fixture defect.
- **architecture-anti-sprawl** (`covered`): Reviewed task separation and the repeated Followers-off exemption. It added a Stage 3 finding on switching quarry while a shadow is live.
- **hostile-generalist** (`partial`): Covered event ordering, the test fixture and in-flight steps well. Whether the plan's code compiles was not checked, because several packages it uses are not staged and no build was run.
- **test-integrity** (`covered`): Checked which planned tests would pass with the code removed or altered. It found the gaps for mob shadowers, a second quarry and the Succeeded result.

## Unanswered Task Questions

- Are facts C1 to C16 all correct? No reviewer reported a fact-by-fact check; the adjudicator's reading found no contradiction, but C12's claim that mob instance ids are never reused was not confirmed.
- Would any code in the plan fail to compile? No reviewer examined this, and the unstaged packages prevent a firm answer.
- Could Followers off wrongly hold a companion under the planned changes? No reviewer stated a conclusion; the staged stepAfter and keepCatchUp code still exempts companions before the gate.

## Triage Summary

| ID | Tier | Severity | Confidence | Basis | Title | Location |
| --- | --- | --- | --- | --- | --- | --- |
| A-001 | Finding | high | high | verified_source | New usercommands tests never apply condition 87, so most cannot pass as written | targets/01-2026-12-18-follow-unification-f3c-sensed-shadower.md:365-389, 393-520, 556 and 720-721; repo/internal/usercommands/follow_engine_test.go:44-45 and 78-102 |
| A-002 | Finding | high | high | verified_source | Opening-roll shake-off never fires on a fresh shadow: condition 87 is only queued when it is checked | targets/01-2026-12-18-follow-unification-f3c-sensed-shadower.md:576-586 and 628-640; repo/internal/actions/shadow.go:145-165 |
| A-003 | Finding | medium | high | verified_source | Merge step makes the spec's required hands-on test opt-in | targets/01-2026-12-18-follow-unification-f3c-sensed-shadower.md:15, 64 and 847; docs/superpowers/specs/2026-12-14-follow-unification-design.md:914-915 |
| A-004 | Finding | medium | high | verified_source | Shadow catch-up tests cover only part of the spec's required matrix and no mob shadower | targets/01-2026-12-18-follow-unification-f3c-sensed-shadower.md:470-520, 732 and 750-755; docs/superpowers/specs/2026-12-14-follow-unification-design.md:803-809 |
| A-005 | Finding | medium | high | verified_source | No planned test reaches the sensed-mob loop in ShakeOffSensedShadowers | targets/01-2026-12-18-follow-unification-f3c-sensed-shadower.md:600-609, with tests at 393-454 and 528-550 |
| A-006 | Finding | low | high | verified_source | Answer 8 test proves only a yaml round trip, not that a sensed shadower is refused after relog | targets/01-2026-12-18-follow-unification-f3c-sensed-shadower.md:160-174; docs/superpowers/specs/2026-12-14-follow-unification-design.md:859-860 |
| A-007 | Finding | low | high | verified_source | No test asserts Succeeded=false for a shaken-off start, or the mob start path | targets/01-2026-12-18-follow-unification-f3c-sensed-shadower.md:46, 432-440 and 636-638 |
| A-008 | Finding | low | high | verified_source | Task 2 commits a catch-up test that fails until Task 3 and its checkpoint does not show it | targets/01-2026-12-18-follow-unification-f3c-sensed-shadower.md:472-489, 556 and 720-725 |
| A-009 | Finding | low | high | verified_source | No test protects the quarry-identity check in ShakeOffSensed | targets/01-2026-12-18-follow-unification-f3c-sensed-shadower.md:576-586 and 595-598 |
| A-010 | Finding | low | high | verified_source | Plan keeps unsensed shadow catch-ups at off against spec 1.5a without recording the conflict | targets/01-2026-12-18-follow-unification-f3c-sensed-shadower.md:759-762, 791-803 and 833; docs/superpowers/specs/2026-12-14-follow-unification-design.md:442-444 and 656 |
| A-011 | Concern | low | medium | target_text_only | Starting a second shadow while one is live can leave condition 87 with no quarry | targets/01-2026-12-18-follow-unification-f3c-sensed-shadower.md:576-586 and 628-640; repo/internal/actions/shadow.go:57-94 and 145-148 |
| A-012 | Concern | low | medium | target_text_only | A step already dispatched still lands after the sensed shadower is shaken off | targets/01-2026-12-18-follow-unification-f3c-sensed-shadower.md:590-611 and 652-656; repo/internal/follow/step.go:201-213 |
| A-013 | Observation | low | high | verified_source | The Followers-off exemption for shadowers is written inline in four places | targets/01-2026-12-18-follow-unification-f3c-sensed-shadower.md:760, 773 and 799; repo/internal/follow/step.go:106 |

## Findings (Actionable)

### A-001: New usercommands tests never apply condition 87, so most cannot pass as written
- **Severity:** `high` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `broken-test-plan`
- **Location:** `targets/01-2026-12-18-follow-unification-f3c-sensed-shadower.md:365-389, 393-520, 556 and 720-721; repo/internal/usercommands/follow_engine_test.go:44-45 and 78-102`
- **Verification Hint:** Read pump and followEngineScene at repo/internal/usercommands/follow_engine_test.go:30-102, then trace repo/internal/follow/shadow.go:31-48 with a target set and no condition 87.
- **Finding:** The planned shadowerScene starts shadows with the real `shadow` command, which queues condition 87. followEngineScene registers only the follow listeners, and pump never drains events.Condition. Bobrick therefore has a target but no live shadow, and the `shadowing` helper hides this because it checks only the target.
- **Evidence:** follow_engine_test.go:83 drains RoomChange, CombatStateChanged and ConditionsTriggered, and line 89 drains Input. follow/listeners.go:10-18 registers no events.Condition listener. follow/shadow.go:31-34 needs condition 87 for kind shadow, and lines 39-48 clear a target whose condition is absent when its quarry walks out.
- **Failure Scenario:** In AnUnsensedShadowerCarriesOn, Aliceia walks north, clearStaleShadows clears Bobrick's target, and he stays in room 1, so the assertion for room 2 fails. ASensedShadowerGetsNoCatchUp fails its last assertion for the same reason. Plan line 556 lists both as already passing. The shake-off at off and the positive catch-up test also fail with correct production code.
- **Impact:** The red and green checkpoints in Tasks 2 and 3 are wrong and the feature has no working command-level proof. An implementer could weaken the condition-87 liveness checks in production to get the tests green.
- **Recommendation:** Have the fixture drain and apply only the events.Condition entries that were actually queued, in production order, before any walk. Do not assert condition 87 inside shadowAlice, because that helper is also used for a refused start and for the opening-roll end. Live assertions should require both the target and the condition; ended assertions should require that both are gone. Correct the expected pass and fail lists.
- **Source Findings:** `F-001 (hostile-generalist), F-003 (intent-requirements)`
- **Adjudication Rationale:** The two findings are duplicates and I confirmed them in the fixture and listener source. The original advice to require HasCondition(87) inside shadowAlice was corrected, because Stage 3 showed it would break the refusal and opening-roll tests.

### A-002: Opening-roll shake-off never fires on a fresh shadow: condition 87 is only queued when it is checked
- **Severity:** `high` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `event-ordering`
- **Location:** `targets/01-2026-12-18-follow-unification-f3c-sensed-shadower.md:576-586 and 628-640; repo/internal/actions/shadow.go:145-165`
- **Verification Hint:** Compare repo/internal/actions/actor.go:45-46 and repo/internal/actions/shadow.go:145-165 with plan lines 581 and 636. A direct actions.Shadow call with a forced sense and Followers off will return Succeeded=true.
- **Finding:** The planned shadowPlayer calls ShakeOffSensed right after the sense roll. ShakeOffSensed requires HasCondition(87), but the same call has only queued that condition through Actor.AddCondition. On a fresh shadow the check is therefore false, the shadow is not ended, and Succeeded stays true.
- **Evidence:** Plan line 581 returns false when `!c.HasCondition(ShadowingConditionId)`. shadow.go:148 calls `actor.AddCondition(ShadowingConditionId, "skill")` before the roll at line 165. actor.go:45 documents AddCondition as going via the event queue, actor_user.go:66-67 and actor_mob.go:72-73 forward to the User and Mob methods, and characters/context.md:1931-1933 lists those methods as events.Condition producers applied later by hooks.ApplyConditions. The plan's facts table (C1-C16) never mentions the queueing.
- **Failure Scenario:** Kessa has Followers off and has never sensed Sly. Sly types `shadow kessa` and Kessa wins the opening roll. She is recorded as having sensed him, but ShakeOffSensed returns false. The queued condition then lands, and Sly holds a live shadow on a quarry with Followers off who has sensed him. It lasts until her next walk, a later arrival check or her next `set followers off`.
- **Impact:** Breaks the spec section 2 rule that a shadower sensed during the shadow loses you at that moment, and the plan's own decision at line 46. It affects every fresh opening roll that is sensed under Followers off, for player and mob shadowers. A mob's try_shadow also reports Success. Frequency unknown.
- **Recommendation:** In shadowPlayer, run the sense roll and the Followers-off decision before queueing condition 87. On a shake-off, send the start and shake-off lines, clear both target keys and any condition 87 already held from an earlier shadow, keep the cooldown, and return without queueing. Do not simply drop the HasCondition test, because the queued condition would then land with no target. Add the queueing to the facts table.
- **Source Findings:** `F-002 (hostile-generalist), F-004 (intent-requirements)`
- **Adjudication Rationale:** Both findings describe one defect. I confirmed the order of operations in shadow.go and the documented queueing. All four Stage 3 reviewers agreed. The challenge to F-004 is accepted: the check can fire when an earlier condition 87 is still held, so the claim is limited to fresh shadows. The recommendation adds the clean-up step that Stage 3 asked for.

### A-003: Merge step makes the spec's required hands-on test opt-in
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `process-gate`
- **Location:** `targets/01-2026-12-18-follow-unification-f3c-sensed-shadower.md:15, 64 and 847; docs/superpowers/specs/2026-12-14-follow-unification-design.md:914-915`
- **Verification Hint:** Compare target line 847 with docs/superpowers/specs/2026-12-14-follow-unification-design.md lines 914-915.
- **Finding:** The spec requires a hands-on test by the owner or Malia before each F1 to F3 plan merges. The plan asks for a waiver in question 3, but Task 4 step 4 merges on green unless the owner asks for a test, so no answer counts as a waiver.
- **Evidence:** Spec lines 914-915: 'F1 to F3 change what a player sees, so each gets the owner's or Malia's hands-on test before merge.' Plan line 847: 'Merge on green, unless the owner asks for a hands-on test.'
- **Failure Scenario:** A worker reaches Task 4 with question 3 unanswered. CI goes green and the PR merges, so new player-facing lines and the silent catch-up ship with no human test and no recorded waiver.
- **Impact:** A documented pre-merge gate is reversed for a player-visible change. The headless tests offered in its place are themselves broken as written.
- **Recommendation:** Change step 4 to merge only after question 3 is answered, and require the hands-on test unless the owner explicitly waives it.
- **Source Findings:** `F-007 (ruleset-compliance)`
- **Adjudication Rationale:** The text conflict is exact and three Stage 3 reviewers supported it. The plan raises the waiver openly, so this is a wrong default and not a hidden omission. Medium is the ceiling.

### A-004: Shadow catch-up tests cover only part of the spec's required matrix and no mob shadower
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `missing-acceptance-test`
- **Location:** `targets/01-2026-12-18-follow-unification-f3c-sensed-shadower.md:470-520, 732 and 750-755; docs/superpowers/specs/2026-12-14-follow-unification-design.md:803-809`
- **Verification Hint:** Compare spec lines 803-809 with plan lines 470-520 and 732, and with repo/internal/follow/catchup_test.go:21-34 and 101-179.
- **Finding:** The spec says an unsensed shadower gets the same one-room catch-up tests as follow and party. The plan's only positive engine test is a quest lock released by the round sweep, for a player. It has no shadow case for a leader who moves on, an exit-side refusal, an exhausted follower or a mob shadower, and it does not say which cases do not apply.
- **Evidence:** Spec lines 803-809 list the cases and end with 'an unsensed shadower in F3 get the same tests'. Plan line 750 states the rule as 'shadow (player or mob)', but plan line 732 adds KindShadow only to the loop that uses bobW, a player (catchup_test.go:22-34). The plan's usercommands tests use only Bobrick.
- **Failure Scenario:** An implementer writes the KindShadow branch as `return w.UserId > 0 && !sensedBy(s.leader, w)`, matching the neighbouring player-only case. A rooted mob shadower then never gets a record or goes after its quarry, and every planned test still passes.
- **Impact:** A stated F3 acceptance criterion is missing from the plan that says it finishes F3. The planned code looks correct, so this is a regression-detection gap and not a shown runtime fault.
- **Recommendation:** Add a small set of shadow-specific cases: leader moves on, exit refusal, exhaustion, and a rooted mob shadower both sensed and unsensed. Follow the charmed-helper tests in catchup_test.go. Do not add shadow to the existing follow/party loops, since they require the 'You go after' line and a link that survives lost sight. List the inapplicable cases with reasons.
- **Source Findings:** `F-006 (intent-requirements), F-008 (ruleset-compliance), F-012 (test-integrity)`
- **Adjudication Rationale:** The three findings report one omission from the same spec sentence. Stage 3 objections to the proposed fix are accepted: step.go:153-156 ends a shadow on lost sight, and existing loops assert the go-after line. The recommendation was changed to match; the coverage gap itself stands.

### A-005: No planned test reaches the sensed-mob loop in ShakeOffSensedShadowers
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `missing-variant-coverage`
- **Location:** `targets/01-2026-12-18-follow-unification-f3c-sensed-shadower.md:600-609, with tests at 393-454 and 528-550`
- **Verification Hint:** Trace plan lines 528-550 through repo/internal/follow/shadow.go:70-92 and repo/internal/follow/step.go:95-107; no path runs plan lines 600-609 with an entry for the quarry.
- **Finding:** The shake-off at `set followers off` and on the quarry's walk is tested only with a player shadower. The one mob case under Followers off is the arrival test, where the shadower is the mover and shadowArrival calls ShakeOffSensed directly, bypassing the loop over sensedMobs.
- **Evidence:** Every test at plan lines 393-520 uses Bobrick, a player. The hooks test at 528-550 sends the shadower's own arrival event, so the new stepAfter call asks followersOff of the shadower, not the quarry. Spec line 854 asks for one test per cell of the section 2 table, and the sensed-shadower row at line 655 is not limited to players.
- **Failure Scenario:** The sensedMobs loop is omitted or its user-id check is inverted. A mob Kessa has sensed keeps its live shadow after `set followers off` and is stepped after her on each walk, because stepAfter exempts KindShadow from the off gate. The planned suite stays green.
- **Impact:** The mob half of the at-off and walk-time shake-off would ship unproven. The loop as planned looks correct, so this is a coverage gap.
- **Recommendation:** Use the shadowKinds fixture in hooks/follow_shadow_test.go, which applies condition 87 directly. Force a sense, set FollowersOff, then call follow.FollowersSet for the quarry and, separately, send a quarry walk event. Assert that the shadow ended, a cooldown runs and no step is queued.
- **Source Findings:** `F-005 (hostile-generalist), F-011 (test-integrity)`
- **Adjudication Rationale:** The two findings are duplicates and all Stage 3 reviewers confirmed the trace. The mob half of F-015 is the same gap and is covered here, while F-015 itself is recorded with the answer 8 test.

### A-006: Answer 8 test proves only a yaml round trip, not that a sensed shadower is refused after relog
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `partial-acceptance-test`
- **Location:** `targets/01-2026-12-18-follow-unification-f3c-sensed-shadower.md:160-174; docs/superpowers/specs/2026-12-14-follow-unification-design.md:859-860`
- **Verification Hint:** Search plan lines 160-174 for FollowersOff or a Shadow call after the yaml round trip; neither is there.
- **Finding:** The spec requires a test that a sensed player shadower is still refused after both characters log out and back in. The plan marshals only the quarry's MiscData map and asserts ShadowSensedBy. It never turns Followers off or calls Shadow after the reload.
- **Evidence:** Plan lines 167-173 marshal q.Character.MiscData, reload it into the same user and check ShadowSensedBy with the same shadower object. Spec lines 859-860 ask for the refusal after both characters log back in.
- **Failure Scenario:** A later change resets or filters MiscData when a character loads. The map-only test still passes, while a returning sensed shadower can shadow the quarry again with Followers off.
- **Impact:** The owner's 'saved' ruling is proven only at map level. MiscData is a saved field (character.go:335), so this is a test gap and not a present defect.
- **Recommendation:** Round-trip the quarry's whole Character, turn Followers off, and assert that Shadow returns the refusal. At minimum, add the Followers-off refusal after the existing round trip.
- **Source Findings:** `F-015 (ruleset-compliance), F-018 (intent-requirements)`
- **Adjudication Rationale:** F-018 duplicates the first half of F-015. The mob half of F-015 is the same gap as F-005 and F-011 and is handled in that entry. Low severity was agreed in Stage 3.

### A-007: No test asserts Succeeded=false for a shaken-off start, or the mob start path
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `unasserted-stated-behaviour`
- **Location:** `targets/01-2026-12-18-follow-unification-f3c-sensed-shadower.md:46, 432-440 and 636-638`
- **Verification Hint:** Search the plan's test code for `Succeeded`; no assertion uses it. Compare repo/internal/behaviortree/actions_skullduggery.go:106.
- **Finding:** The plan decides that a shadow sensed at its start under Followers off reports Succeeded=false so a mob's try_shadow fails. No planned test checks that result or starts a shadow as a mob against a player with Followers off.
- **Evidence:** The player command reads only result.OnCooldown (skill.skullduggery.shadow.go:85-89). The consumer of Succeeded is actTryShadow (behaviortree/actions_skullduggery.go:106). The planned opening-roll test asserts only text and the cleared target.
- **Failure Scenario:** The result assignment at plan line 637 is omitted once the ordering defect is fixed. A mob whose shadow ended at once gets Success from try_shadow and its tree proceeds as if it were shadowing. The player-level test still passes.
- **Impact:** Limited to mob behaviour-tree flow against a player with Followers off. Frequency unknown.
- **Recommendation:** Add an internal/actions test that calls Shadow with a mob actor, a Followers-off player and a forced sense. Assert Succeeded is false, Detected is true and no condition 87 event is left queued, then assert that a second call is refused. Write it first, since it also reproduces the opening-roll defect.
- **Source Findings:** `F-016 (test-integrity)`
- **Adjudication Rationale:** The gap is confirmed. Two Stage 3 reviewers noted that this test is also the cheapest reproduction of the opening-roll defect, which the recommendation now reflects. Severity stays low because the defect itself is counted separately.

### A-008: Task 2 commits a catch-up test that fails until Task 3 and its checkpoint does not show it
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `milestone-separation`
- **Location:** `targets/01-2026-12-18-follow-unification-f3c-sensed-shadower.md:472-489, 556 and 720-725`
- **Verification Hint:** Match the -run pattern at plan line 720 against the test names at lines 472 and 504, and read repo/internal/follow/catchup.go:18-29.
- **Finding:** Task 2 adds two tests that need Task 3. Step 6 names only one as an expected failure, because its -run filter does not match the other.
- **Evidence:** The filter `TestFollowersOff_|TestShadow` at line 720 does not match TestFollowEngine_AnUnsensedShadowerGoesAfterItsQuarry. That test cannot pass until mayCatchUp admits KindShadow; catchup.go:22-28 returns false for it today. Step 2 does say that both catch-up failures go green in Task 3.
- **Failure Scenario:** A worker finishes Task 2, runs the whole usercommands package and sees a failure Step 6 does not mention. They debug correct code or start Task 3 early. A later bisect that lands on this commit finds a red package.
- **Impact:** Build process only. The state after Task 3 is meant to be green and no shipped behaviour changes.
- **Recommendation:** Move the three catch-up tests into Task 3 step 1, so Task 2 can end with the whole usercommands package green.
- **Source Findings:** `F-013 (architecture-anti-sprawl)`
- **Adjudication Rationale:** Confirmed by reading the filter and mayCatchUp, and supported by three Stage 3 reviewers. Low severity is right because step 2 gives partial warning.

### A-009: No test protects the quarry-identity check in ShakeOffSensed
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `missing-negative-case`
- **Location:** `targets/01-2026-12-18-follow-unification-f3c-sensed-shadower.md:576-586 and 595-598`
- **Verification Hint:** Check plan lines 393-550 for any test with a second quarry; there is none. Then remove the clause at line 581 and run the planned suites.
- **Finding:** The sensed list is permanent, so a once-sensed player who now shadows someone else is an ordinary input to ShakeOffSensed. No planned test has such a shadower, so the check that the live shadow is on this quarry can be removed without a failure.
- **Evidence:** Plan line 581 holds the check `userId != quarry.GetUserId()`. Plan lines 595-598 walk every saved id with no filter on its current target. In every planned shake-off test the shadower's target is the quarry who has Followers off.
- **Failure Scenario:** The identity clause is weakened to `userId == 0`. Kessa sensed Sly last week and Sly now shadows Bob. Kessa turns Followers off, or walks while it is off, and Sly's shadow on Bob ends with a cooldown. No planned test fails.
- **Impact:** A regression would let one player end shadows on unrelated quarries. The planned code has the check, so only its test is missing.
- **Recommendation:** Add one case: Aliceia senses Bobrick, Bobrick then shadows Cadwyn, and Aliceia turns Followers off and walks. Assert that Bobrick still shadows Cadwyn with no shake-off line and no new cooldown.
- **Source Findings:** `F-010 (test-integrity)`
- **Adjudication Rationale:** Verified against the plan text and supported in Stage 3. I lowered it from medium to low because the planned code is correct and no spec line names this case.

### A-010: Plan keeps unsensed shadow catch-ups at off against spec 1.5a without recording the conflict
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `spec-conflict`
- **Location:** `targets/01-2026-12-18-follow-unification-f3c-sensed-shadower.md:759-762, 791-803 and 833; docs/superpowers/specs/2026-12-14-follow-unification-design.md:442-444 and 656`
- **Verification Hint:** Compare rules lines 442-444 and 656 with target lines 761, 793 and 833.
- **Finding:** Spec 1.5a drops catch-up records when the leader turns Followers off and lists the sensed shadower as a separate cause. The plan exempts unsensed shadowers and its new comments cite 1.5a as the authority. Section 2 supports the plan's behaviour, so the spec conflicts with itself and the plan chooses a side without telling the owner.
- **Evidence:** Spec lines 442-444: dropped when 'the leader turns Followers off (paused followers do not catch up), or the shadower is sensed'. Spec line 656 says an unsensed shadower 'carries on, unnoticed'. Plan lines 761 and 793 cite 1.5a for the exemption, and plan line 833 amends only spec 1.3 step 4.
- **Failure Scenario:** A later F4 author checks the code against 1.5a, treats the KindShadow exemption as a bug, and restores the unconditional drop. An unsensed shadower held back when the quarry turns Followers off then silently loses its catch-up, against section 2.
- **Impact:** There is no runtime fault if section 2 is the intended rule. The governing spec would contradict the code and the code comments would cite text that says the opposite.
- **Recommendation:** In Task 4 step 2, amend the 1.5a 'Dropped' text to except an unsensed shadower's record, and add a row to the decisions table naming the conflict. Keep the code as planned.
- **Source Findings:** `F-009 (ruleset-compliance)`
- **Adjudication Rationale:** The conflict is exact and three Stage 3 reviewers supported it. I lowered it from medium to low because all sides agree the behaviour should stay and only the documents need a change.

## Concerns (Investigate)

### A-011: Starting a second shadow while one is live can leave condition 87 with no quarry
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `event-ordering`
- **Location:** `targets/01-2026-12-18-follow-unification-f3c-sensed-shadower.md:576-586 and 628-640; repo/internal/actions/shadow.go:57-94 and 145-148`
- **Verification Hint:** Trace repo/internal/actions/shadow.go:145-148 against plan lines 581-584 with condition 87 already held. Then check the unstaged internal/users UserRecord.AddCondition, hooks ApplyConditions and the shipped condition 87 duration.
- **Finding:** This is the opposite branch of the opening-roll defect. If the shadower already holds condition 87, ShakeOffSensed passes its check and ends the shadow. The condition 87 queued earlier in the same call is then applied with no target. It can happen when switching to a new quarry or when shadowing the same quarry again.
- **Evidence:** shadow.go:57-94 gates on hidden, combat, target and cooldown only, so an actor who is already shadowing is not refused. Lines 146-148 set the new target and queue the condition before the roll. Plan line 581 tests any held condition 87, whichever shadow applied it, and EndShadow does not touch queued events.
- **Failure Scenario:** Sly is shadowing Bob and his shadow cooldown has lapsed. He types `shadow kessa`; Kessa has Followers off and wins the opening roll. He reads that his shadow ended, then the queued condition lands. He holds Shadowing with no quarry until it expires, and `shadow stop` says he is not shadowing anyone.
- **Impact:** A misleading condition and stray lines for the shadower. No one is followed, because the target is cleared. It depends on condition 87 outlasting the 5-round cooldown in shipped data; frequency unknown.
- **Recommendation:** Fix it with the opening-roll defect: decide before queueing, and on a shake-off clear any shadow already held and return. Add a test that starts a second shadow with condition 87 held, applies the queued events, and asserts that both the target and the condition are gone.
- **Source Findings:** `S3-001 (architecture-anti-sprawl), S3-002 (test-integrity)`
- **Adjudication Rationale:** The two items are one mechanism with two triggers. The staged code supports it, and several Stage 3 challenges to F-002 describe it independently. The final landing and the shipped duration of condition 87 are in unstaged files, so it stays in Tier 2.

### A-012: A step already dispatched still lands after the sensed shadower is shaken off
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `race-window`
- **Location:** `targets/01-2026-12-18-follow-unification-f3c-sensed-shadower.md:590-611 and 652-656; repo/internal/follow/step.go:201-213`
- **Verification Hint:** Build the in-flight state used at repo/internal/usercommands/follow_setting_test.go:208-228 with a sensed shadower who is free to walk, then check their room after the queue drains.
- **Finding:** The shake-off ends the shadow but does not cancel a step the engine has already queued for that shadower. They can read that they lost the quarry and then still walk into the quarry's new room, with no arrival check.
- **Evidence:** dispatchStep stores the pending step and queues the exit command. The planned FollowersSet calls only ShakeOffSensedShadowers and the catch-up drop, and neither touches pending or queued input. shadowArrival returns early once the shadow is not live (follow/shadow.go:79-82).
- **Failure Scenario:** Kessa walks north and a sensed shadower's step is queued or waiting on an exit message. She types `set followers off` before it runs. The shadower reads the shake-off line and then walks north into her room.
- **Impact:** At most one extra room in a narrow timing window; frequency unknown. Nothing in the gate cancels an in-flight step for party or follow followers either, so this would match how they behave.
- **Recommendation:** State in the decisions table that a step already in flight still lands, as it does for other follower kinds. That is simpler than cancelling queued input.
- **Source Findings:** `F-017 (hostile-generalist)`
- **Adjudication Rationale:** The code path is consistent with the claim, but whether a player's toggle can run before the queued step depends on input scheduling that is not staged. No Stage 3 reviewer examined it, so it belongs in Tier 2 at low severity.

## Observations (Informational)

### A-013: The Followers-off exemption for shadowers is written inline in four places
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `duplicated-policy`
- **Location:** `targets/01-2026-12-18-follow-unification-f3c-sensed-shadower.md:760, 773 and 799; repo/internal/follow/step.go:106`
- **Verification Hint:** Compare repo/internal/follow/step.go:106 with plan lines 760, 773 and 799, then read repo/internal/guards/follow_fork_guard_test.go:777-798.
- **Finding:** stepAfter, keepCatchUp, tryCatchUp and dropHeldCatchUps would each state for themselves that Followers off does not hold kind shadow. The guard checks only that followersOff is called, not which kinds are exempt.
- **Evidence:** step.go:106 tests `f.Kind != KindCompanion && f.Kind != KindShadow`, and the three planned sites each test KindShadow. followersConsumerFaults (follow_fork_guard_test.go:788-796) faults only a missing function or a missing followersOff call.
- **Impact:** A future ruling that changes the exempt kinds would need edits in several places. All four conditions agree today, and the plan adds a behaviour test for the tryCatchUp site.
- **Recommendation:** Optionally add one small predicate beside followersOff that says which kinds are held, and use it at these sites while keeping the followersOff calls the guard looks for.
- **Source Findings:** `F-014 (architecture-anti-sprawl)`
- **Adjudication Rationale:** The duplication is real but the conditions are consistent. Stage 3 was split: one reviewer supported a helper, and another noted that the catch-up sites handle companions separately and that the spec leaves leaks to behaviour tests. It is an optional tidy-up with no present failure path.

## Coverage & Blind-Spot Audit

**Overall Assessment:** The plan is not ready to build as written. Its main design holds up against the staged source, but two high-severity errors share one cause: it treats Actor.AddCondition as immediate when it is queued. That stops the opening-roll shake-off from working on a fresh shadow, and it means most of the new usercommands tests never have a live shadow. The other items are missing acceptance tests, an opt-in merge gate and a spec conflict that needs recording. While adjudicating, I checked facts C1 to C16 against the staged files and found none contradicted. C12's claim that mob instance ids are never reused was not confirmed, and the cooldown rounding in C16 is supported only by a test comment. No build or test was run.

### Charter Coverage

| Charter | Status | Notes |
| --- | --- | --- |
| ruleset-compliance | covered | Compared the plan with spec sections 1.5a, 2, 4.2 and 5. It raised the merge gate, the 1.5a conflict and the missing acceptance tests, all upheld. |
| intent-requirements | covered | Traced the section 2 shadower rows and the F3 test list to plan tasks. It independently found the opening-roll defect and the fixture defect. |
| architecture-anti-sprawl | covered | Reviewed task separation and the repeated Followers-off exemption. It added a Stage 3 finding on switching quarry while a shadow is live. |
| hostile-generalist | partial | Covered event ordering, the test fixture and in-flight steps well. Whether the plan's code compiles was not checked, because several packages it uses are not staged and no build was run. |
| test-integrity | covered | Checked which planned tests would pass with the code removed or altered. It found the gaps for mob shadowers, a second quarry and the Succeeded result. |

### Blind Spots

- The workspace was truncated at 500 files. internal/users, internal/mobs and the hooks source for ApplyConditions are not staged, so the queueing is confirmed from interface comments and context files, not from those method bodies.
- The shipped spec for condition 87 is not staged, so whether it outlasts the 5-round shadow cooldown in live data is unconfirmed.
- No Go build or test run was possible, so compile errors and the predicted pass and fail lists were judged by reading only.
- The proposed #1063 change from ClearShadow to DropShadow in EndShadow was not examined by any reviewer, including its effect on hook tests outside the parts read here.

### Recommended Follow-ups

- Fix the opening-roll ordering in the plan first, starting with a failing internal/actions test that calls Shadow directly with a forced sense and Followers off.
- Change the usercommands fixture to apply queued events.Condition entries, then work out the expected pass and fail lists again.
- Get explicit owner answers to the plan's three questions before building, and record any hands-on test waiver.
- Read UserRecord.AddCondition, Mob.AddCondition, ApplyConditions and the condition 87 data file in the full repository to settle the second-shadow concern.
- Run go vet on the plan's code and test files in the worktree before the Task 1 commit.

## Dismissed Candidates

_None._
