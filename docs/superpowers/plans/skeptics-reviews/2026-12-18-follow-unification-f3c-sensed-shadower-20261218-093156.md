# Skeptics' Council Review Report

## Run Metadata
- **Mode:** `car`
- **Target:** `C:\Users\Calabe Davis\workspace\DOGMud\docs\superpowers\plans\2026-12-18-follow-unification-f3c-sensed-shadower.md`
- **Provider:** `claude`
- **Charters:** intent-requirements, hostile-generalist, test-integrity
- **Rules:** `docs/superpowers/specs/2026-12-14-follow-unification-design.md`
- **Target Kind:** `spec`
- **Scope Tier:** `standard`
- **Panel Cap:** 6
- **Matched Signals:** specs, unmarshal
- **Duration:** 4m 21s
- **Completed At:** `2026-12-18T16:31:56Z`
- **Summary:** 3 Findings (Actionable), 1 Concerns (Investigate), 0 Observations (Informational), 0 Dismissed

### Warnings
- stopped staging surrounding repo files: reached max_staged_files cap (500) before repo/internal/behaviortree/sight_test.go
- target-cited path seeding hit cap (raw_limit=4096, matched_limit=200); some cited files were not prioritized
- staging caps dropped 1781 prioritized file(s) (touched_tests=1781): "internal/behaviortree/sight_test.go", "internal/behaviortree/state.go", "internal/behaviortree/structural.go", "internal/behaviortree/support_caster_archetype_test.go", "internal/behaviortree/tank_taunter_packmate_hurt_test.go" (+1776 more); narrow focus_paths or split the diff

## Panel Snapshot

- **intent-requirements** (`covered`): Reported the vacuous cooldown check (F-004) and the queued-condition window against spec section 2 (F-007), and challenged all the peer items it was given.
- **hostile-generalist** (`partial`): Covered event ordering (F-006) and test validity (F-003), and in Stage 3 added the re-shadow variant. No Stage 2 or 3 output records an explicit compile check of the plan's Go blocks or a per-task check of the expected pass and fail lists.
- **test-integrity** (`partial`): Found both unsensed-path gaps (F-001, F-002) and the vacuous cooldown check (F-005). It did not report on whether the fixtures make each test fail for the stated reason before implementation; see the room B lighting blind spot.

## Unanswered Task Questions

- Would the plan's Go code compile at each task boundary? No reviewer output records an explicit check, and nothing was built.
- Are each task's expected failing and passing tests right for the code at that point? No reviewer output walks the lists, and the atOff=false player case is in doubt because of the fixture's room light.

## Triage Summary

| ID | Tier | Severity | Confidence | Basis | Title | Location |
| --- | --- | --- | --- | --- | --- | --- |
| A-001 | Finding | medium | high | verified_source | No test proves an unsensed shadow survives the arrival check under Followers off | targets/01-2026-12-18-follow-unification-f3c-sensed-shadower.md:434-445, 590-612, 820-831 |
| A-002 | Finding | medium | high | verified_source | Unsensed start under Followers off is tested only by a line printed before the decision | targets/01-2026-12-18-follow-unification-f3c-sensed-shadower.md:474-485 and 690-708 |
| A-003 | Finding | low | high | verified_source | Cooldown assertion after `set followers off` is already satisfied by the opening shadow command | targets/01-2026-12-18-follow-unification-f3c-sensed-shadower.md:410-421 |
| A-004 | Concern | low | medium | target_text_only | `set followers off` can miss a sensed shadow whose condition 87 is still queued | targets/01-2026-12-18-follow-unification-f3c-sensed-shadower.md:638-648 and 697-707, with fact C17 at line 39 |

## Findings (Actionable)

### A-001: No test proves an unsensed shadow survives the arrival check under Followers off
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `missing-negative-case`
- **Location:** `targets/01-2026-12-18-follow-unification-f3c-sensed-shadower.md:434-445, 590-612, 820-831`
- **Verification Hint:** Compare plan lines 440 and 443-444 with 596-598. Mutation: in shadowArrival, replace actions.ShakeOffSensed(shadower, target) with EndShadow guarded only by target.GetCharacter().FollowersAreOff(), then run the Task 2 and Task 3 test commands.
- **Finding:** The plan changes shadowArrival to shake off sensed shadowers, but no planned test checks that an unsensed shadower still holds the shadow after arriving behind a quarry with Followers off. Every arrival test either forces the sense to succeed or checks only which room the shadower is in. An implementation that ends every shadow on arrival under off would pass the suite.
- **Evidence:** Line 440 asserts shadowing(bob) before the walk. Lines 443-444 discard the walk's output and assert only RoomId == 2. Lines 596-598 force Success: true in all four arrival cases. Lines 828-829 check only the room and the absence of goAfterLine. The existing TestFollowShadow_ArrivalHiddenRollsTheSense (repo/internal/hooks/follow_shadow_test.go:392-434) asserts survival but never sets FollowersOff.
- **Failure Scenario:** shadowArrival is written or refactored to call EndShadow whenever the quarry has Followers off, without ShadowSensedBy. Bobrick is stepped to room 2, his arrival ends the shadow, and he stays in room 2. The carries-on test and the catch-up test pass on the room check, and the arrival cases pass because they expect an end.
- **Impact:** The spec section 2 rule that a never-sensed shadower carries on unnoticed could break on the first step with no failing test. This is a regression gap: the plan's proposed shadowArrival code is correct, so no shipped behaviour is wrong.
- **Recommendation:** In TestFollowersOff_AnUnsensedShadowerCarriesOn, capture the walk result, then assert require.True(t, shadowing(bob)) and require.NotContains(t, told[2], shakenOffText). Add a sensed=false dimension to TestFollowShadow_ArrivalSensedUnderFollowersOffEndsTheShadow expecting shadowEnded == (off && sensed), which covers the mob shadower too.
- **Source Findings:** `F-001 (test-integrity)`
- **Adjudication Rationale:** All three Stage 3 reviewers supported this, and I confirmed it against the plan text and follow_shadow_test.go. It bears on the task's test for whether tests would catch a broken rule. Kept apart from F-002 because it covers a different decision point and needs its own assertion.

### A-002: Unsensed start under Followers off is tested only by a line printed before the decision
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `weak-assertion`
- **Location:** `targets/01-2026-12-18-follow-unification-f3c-sensed-shadower.md:474-485 and 690-708`
- **Verification Hint:** Read plan line 484 against repo/internal/actions/shadow.go:150-165. Mutation: drop the ShadowSensedBy check from the shadowPlayer branch only, then run go test ./internal/usercommands/ -run TestFollowersOff_ and go test ./internal/actions/ -run TestShadowSensed.
- **Finding:** TestFollowersOff_ARevealedButUnsensedShadowerIsNotRefused is the only test that starts an unsensed shadow under Followers off. It asserts only 'You begin shadowing', which shadowPlayer sends before the roll and before the new shake-off branch. It does prove the start is not refused, but not that the shadow holds.
- **Evidence:** Plan line 484 is require.Contains(t, shadowAlice(t, bob)[2], beginShadowText) and nothing follows it. repo/internal/actions/shadow.go:150-153 sends that line before the roll at line 165, and the plan's rewrite replaces only the code from detected := onward. The other starts under off (plan lines 449-457 and 513-537) force sensed=true.
- **Failure Scenario:** The shadowPlayer branch is written as if target.GetCharacter().FollowersAreOff(), dropping the sensed half. An unsensed Bobrick reads the begin line, then the shake-off line, and holds no shadow. This test still passes on the begin line, and the sensed-start tests pass because they expect an end.
- **Impact:** Anyone with Followers off could become impossible to shadow while the suite stays green. This is the revised roll-then-decide branch the task asks about. The proposed code is correct as written, so this is a regression gap, not a present bug.
- **Recommendation:** Capture the final shadowAlice result, keep the begin-line assertion, and add require.True(t, shadowing(bob)) and require.NotContains(t, told[2], shakenOffText).
- **Source Findings:** `F-002 (test-integrity)`
- **Adjudication Rationale:** All reviewers supported this, and I verified the message order in shadow.go. The added assertions work with the fixture, because shadowName applies the queued condition 87 before it returns (plan lines 390-393).

### A-003: Cooldown assertion after `set followers off` is already satisfied by the opening shadow command
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `vacuous-test-assertion`
- **Location:** `targets/01-2026-12-18-follow-unification-f3c-sensed-shadower.md:410-421`
- **Verification Hint:** Trace plan lines 387, 413, 417 and 421 against repo/internal/actions/shadow.go:84 and :251. For the mutation, replace EndShadow in ShakeOffSensed with DropShadow plus SendText; DropShadow alone would fail earlier, at line 419.
- **Finding:** In TestFollowersOff_ASensedShadowerIsShakenOffAndRefused, the require.Positive check on the shadow cooldown cannot fail. The shadow command that sets up the test starts the same cooldown, and nothing clears it or advances a round before the check.
- **Evidence:** shadowName deletes the cooldown only before typing the command (plan line 387). Shadow then calls TryCooldown on the Skullduggery shadow key (repo/internal/actions/shadow.go:81-85), the same key EndShadow uses (line 251). pump (repo/internal/usercommands/follow_engine_test.go:78-102) raises no NewRound. The sibling test clears the cooldown at plan line 495.
- **Failure Scenario:** ShakeOffSensed is changed to drop the shadow and send the line without starting a cooldown. This test still passes at line 421 on the leftover cooldown, although its comment says it covers 'with the cooldown'.
- **Impact:** Test quality only. TestFollowShadow_FollowersOffShakesOffEachSensedKind covers the cooldown properly, because its fixture sets the shadow directly and starts none.
- **Recommendation:** Add delete(bob.Character.Cooldowns, skills.Skullduggery.String("shadow")) just before told = setFollowers(t, 1, "off"), as the sibling test already does.
- **Source Findings:** `F-003 (hostile-generalist), F-004 (intent-requirements), F-005 (test-integrity)`
- **Adjudication Rationale:** Three reports of one defect, merged and counted once as every reviewer advised. F-004's suggested mutation is corrected here, since DropShadow alone removes the line that line 419 checks.

## Concerns (Investigate)

### A-004: `set followers off` can miss a sensed shadow whose condition 87 is still queued
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `event-ordering`
- **Location:** `targets/01-2026-12-18-follow-unification-f3c-sensed-shadower.md:638-648 and 697-707, with fact C17 at line 39`
- **Verification Hint:** Check how internal/events (not staged) orders events.Input against events.Condition. To reproduce: force the sense true, run TryCommand("shadow", "aliceia") without draining events.Condition, run setFollowers off, apply the drained condition, then assert shadowing(bob).
- **Finding:** ShakeOffSensed requires condition 87 to be held. With followers on, shadowPlayer stores the target, records the sense, and only queues the condition. If `set followers off` runs before that event is applied, the shake-off skips the shadower, and the condition then lands as a live sensed shadow under Followers off. A Stage 3 variant: if the shadower re-shadows while an earlier condition 87 is still held, the shake-off does fire, but the newly queued condition then lands with no target.
- **Evidence:** Plan line 643 returns false on !c.HasCondition(ShadowingConditionId). Plan line 705 queues the condition. ApplyConditions (repo/internal/hooks/Condition_ApplyConditions.go:76 and :127) checks only life epoch and liveness before adding it. Plan lines 390-393 apply the queued condition inside shadowName, so no planned command test can reach this window.
- **Failure Scenario:** Sly types `shadow kessa` with her followers on and is sensed. Kessa's `set followers off` is processed before the queued Condition event. ShakeOffSensedShadowers finds Sly in the record but sees no condition 87 and does nothing. The condition then applies, and Sly holds a sensed shadow under Followers off without reading the shake-off line.
- **Impact:** The rule is missed for a short window that corrects itself: the stepAfter call ends the shadow on Kessa's next walk by an exit, before Sly is stepped. The variant leaves an inert condition 87 that moves nobody. Whether the window can be reached depends on event queue ordering that is not staged; frequency unknown.
- **Recommendation:** Record the window as accepted in the decisions table, noting that the stepAfter call closes it. Keep the HasCondition clause. Without it, a stale target key left by an expired shadow would give a former shadower a false shake-off line and a cooldown.
- **Source Findings:** `F-006 (hostile-generalist), F-007 (intent-requirements)`
- **Adjudication Rationale:** Both findings describe one window, so they are merged. The code gap is real, but reachability rests on unstaged queue ordering, hence Tier 2. Their suggestion to match on the target key alone is rejected: repo/internal/follow/shadow.go:36-49 and follow_shadow_test.go:454-469 show that target keys outlive condition 87.

## Observations (Informational)

_None._

## Coverage & Blind-Spot Audit

**Overall Assessment:** The round-one defect looks fixed on reading. The revised shadowPlayer stores the target, rolls, decides, and queues condition 87 only for a shadow that holds, and shadowName applies the queued condition before it pumps. No finding shows the proposed behaviour to be wrong. What remains is two medium test gaps on the 'unsensed carries on' half of the rule, one vacuous cooldown assertion, and one narrow self-correcting event-ordering window. No code was compiled and no test was run in this review.

### Charter Coverage

| Charter | Status | Notes |
| --- | --- | --- |
| intent-requirements | covered | Reported the vacuous cooldown check (F-004) and the queued-condition window against spec section 2 (F-007), and challenged all the peer items it was given. |
| hostile-generalist | partial | Covered event ordering (F-006) and test validity (F-003), and in Stage 3 added the re-shadow variant. No Stage 2 or 3 output records an explicit compile check of the plan's Go blocks or a per-task check of the expected pass and fail lists. |
| test-integrity | partial | Found both unsensed-path gaps (F-001, F-002) and the vacuous cooldown check (F-005). It did not report on whether the fixtures make each test fail for the stated reason before implementation; see the room B lighting blind spot. |

### Blind Spots

- Staging stopped at the 500-file cap and dropped 1781 prioritized files. internal/events, internal/rooms and the usercommands shadow command source were not available, so queue ordering and room light could not be confirmed.
- TestFollowShadow_FollowersOffShakesOffEachSensedKind, player shadower with atOff=false, walks the quarry out of shadowRoomB, which the fixture seeds with no Lamp (repo/internal/hooks/follow_shadow_test.go:81). If that room reads dark, the existing lost-sight end also clears the shadow, starts the cooldown and queues no step, so the case could pass without the new code. It does not check the shake-off line. No reviewer raised this, and the room light is unconfirmed.
- The review was read-only: the plan's Go code was not compiled, and neither the expected failing nor the expected passing runs were executed.
- Stage 3 raised no new findings, and no Stage 2 or Stage 3 timeouts were reported.

### Recommended Follow-ups

- Give shadowRoomB a lamp in the FollowersOffShakesOffEachSensedKind test and assert the shake-off line for the player shadower, so the missed-at-off case cannot pass through the lost-sight path.
- Add the post-decision shadowing(bob) and no-shake-off-line assertions from F-001 and F-002 before starting Task 2.
- While implementing, run each task's Step 2 command and compare the failing tests by name with the plan's list before writing the production code.
- Check the ordering of Input and Condition events in internal/events, then record the queued-condition window in the decisions table.

## Dismissed Candidates

_None._
