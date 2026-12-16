# Skeptics' Council Review Report

## Run Metadata
- **Mode:** `car`
- **Target:** `diff:origin/master..HEAD`
- **Provider:** `claude`
- **Charters:** ruleset-compliance, intent-requirements, architecture-anti-sprawl, hostile-generalist, test-integrity, security-abuse
- **Rules:** `docs/superpowers/plans/2026-12-16-follow-unification-f2b-companions.md`, `docs/superpowers/specs/2026-12-14-follow-unification-design.md`
- **Target Kind:** `code`
- **Scope Tier:** `large`
- **Panel Cap:** 6
- **Matched Signals:** channel, docs/, secret, specs, token
- **Duration:** 8m 54s
- **Completed At:** `2026-12-16T17:13:04Z`
- **Summary:** 4 Findings (Actionable), 2 Concerns (Investigate), 0 Observations (Informational), 0 Dismissed

### Warnings
- stopped staging surrounding repo files: reached max_staged_files cap (500) before repo/internal/characters/light.go

## Unanswered Task Questions

- Can a companion be stepped twice, or not at all, on a walk, flee or carry?
- Can a catch-up record never end or never rejoin (e.g. companion in combat indefinitely, owner offline paths)?
- Did any assertion from the deleted transport tests go missing when they were replaced?
- Can any guard test (follow_fork_guard_test.go, send_trio_only_guard_test.go) pass vacuously?
- Does any behaviour change compared with the deleted transport appear without a matching decisions-table entry?

## Triage Summary

| ID | Tier | Severity | Confidence | Basis | Title | Location |
| --- | --- | --- | --- | --- | --- | --- |
| A-001 | Finding | medium | medium | verified_source | Queued catch-up pathto survives carry/rejoin and walks companion away from owner with no record | repo/internal/follow/track.go:67-68 (startTrack), :73-81 (endTrack), :253-261 (carryCompanions), :136-139 (rejoinCompanion); repo/internal/mobcommands/pathto.go:81-128; repo/internal/hooks/NewRound_IdleMobs.go:212, 223-224 |
| A-002 | Finding | low | high | verified_source | Code asks HoldPosition on a flee, but the decisions table says 'never on a flee'; the plan contradicts itself | repo/internal/follow/track.go:166-197 (trackAwayCompanions, HoldPosition at :193); repo/internal/follow/step.go:72 and :113; docs/superpowers/plans/2026-12-16-follow-unification-f2b-companions.md:55 vs :258 |
| A-003 | Finding | low | high | verified_source | TestCompanionTrack_NeverAsksTheHold runs 3 rounds and never reaches the sweep's rejoin branch (default wait 8) | repo/internal/hooks/companion_follow_test.go:896-910; repo/internal/follow/track.go:98,109-111 |
| A-004 | Finding | low | medium | verified_source | RejoinCompanions asks HoldPosition before its pending check; companion filter order has drifted across three loops | repo/internal/follow/track.go:177-196, :216-227, :274-283, :126-130 |
| A-005 | Concern | low | medium | target_text_only | No staged test asks HoldPosition for a companion away from both rooms during a walk or flee | repo/internal/follow/track.go:183-195; repo/internal/hooks/companion_follow_test.go SetHolder tests |
| A-006 | Concern | low | medium | target_text_only | Planned carry-with-pending-step test is missing; the carry's pending[w] skip appears untested | repo/internal/follow/track.go:222-224; repo/internal/hooks/companion_follow_test.go:938; plan line 237 |

## Findings (Actionable)

### A-001: Queued catch-up pathto survives carry/rejoin and walks companion away from owner with no record
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `stale async command / state coupling`
- **Location:** `repo/internal/follow/track.go:67-68 (startTrack), :73-81 (endTrack), :253-261 (carryCompanions), :136-139 (rejoinCompanion); repo/internal/mobcommands/pathto.go:81-128; repo/internal/hooks/NewRound_IdleMobs.go:212, 223-224`
- **Verification Hint:** Read repo/internal/follow/track.go:50-81 and 207-263, and repo/internal/mobcommands/pathto.go:62-131. In repo/internal/hooks/companion_follow_test.go, copy TestCompanionCarry_EndsAnyCatchUp but leave out the pumpCompanions call after StartTrackForTest, and check that the Wolf's RoomId stays at the owner's room.
- **Finding:** startTrack clears m.Path and then queues `pathto found <ownerRoom>` as a deferred events.Input. The target room id is fixed when the command is queued. endTrack, which the carry and the rejoin both call, only deletes the record and clears m.Path, so it cannot cancel an Input that is already queued. Pathto returns early only when the target equals the mob's current room. Otherwise it builds a route from the mob's room at run time and calls SetPath, and it checks neither the track record nor the owner. If the queued pathto runs after a carry or rejoin has moved the companion to the owner's new room, it sets a route back to the room the owner left. advanceMobPath walks that route, and because the record is gone, sweepTracks never re-aims or rejoins the companion. One extension (from F-003 and the Stage 3 challenges): an exit command that advanceMobPath queued (Path.Next() followed by mob.Command(exit)) is a second stale Input of the same kind, and rejoinCompanion's pending check does not cover it. The test fixture startWolfTrack pumps the inputs right after StartTrackForTest, so no test ever opens this window.
- **Evidence:** track.go:67-68 `m.Path.Clear(); m.Command(mobs.PathtoCommand(true, strconv.Itoa(u.Character.RoomId)))`; track.go:73-81 endTrack does only `delete(tracks, w)` and `m.Path.Clear()`; pathto.go:81 returns early only when `toRoomIds[0] == mob.Character.RoomId`, and :128 calls `mob.Path.SetPath(newPath, foundOnly)`; mobs.go:964-993 Command queues an Input with a ReadyTurn. All six Stage 3 reviewers confirmed the mechanism in the staged source.
- **Failure Scenario:** The Owner walks from room 1 to room 2 while the Wolf is in room 3, so startTrack queues `pathto found 2`. Before the mob's input drains, the Owner is moved to room 9 by recall, a script or a trap. carryCompanions relocates the Wolf to room 9, prints 'Your Wolf rejoins you.' and calls endTrack. The queued pathto then runs from room 9, sets a route to room 2, and IdleMobs walks the Wolf away. With no record left, the Wolf stays apart until the owner's next walk.
- **Impact:** This is reachable in shipped code whenever a carry or rejoin lands between a route being queued and that route running. How often that happens is unknown, because it depends on input-queue timing that nobody measured. When it happens, the companion visibly leaves right after 'rejoins you'. This is exactly the hazard the task brief names.
- **Recommendation:** Add a check at the point where the route runs, scoped to the follow package's companions. Do not have startTrack compute the path in-process: the fork guard requires startTrack to call mobs.PathtoCommand, and an in-process copy would duplicate Pathto's refusal and secret-exit logic. One way: when a found-only pathto is about to run for a mob that is a non-bonded companion with no live track record, or that already stands in its owner's room, skip SetPath (mobcommands already imports follow). The check must not affect bonded companions, scripted routes or home routes. Add a regression test that calls StartTrackForTest without pumping, then rooms.MoveToRoom(owner, X), then pumps and runs several companionRounds, and asserts the Wolf stays with its owner and has no route. Cover the queued-exit variant as well.
- **Source Findings:** `F-002 (architecture-anti-sprawl), F-003 (intent-requirements), F-004 (ruleset-compliance), F-005 (test-integrity)`
- **Adjudication Rationale:** Four Stage 2 findings describe the same root cause and every Stage 3 challenger confirmed the mechanism in source, so they are merged. The code path is verified, so evidence_basis is verified_source, and target_text_only does not apply to F-003/F-004. Only the timing frequency is unverified, which keeps confidence at medium. The fixes recommended in F-002 (in-process SetPath, which conflicts with follow_fork_guard_test.go:86-147) and F-005 (a generic record check in advanceMobPath, which would break bonded, scripted and errand routes) were challenged convincingly, so the recommendation is narrowed.

### A-002: Code asks HoldPosition on a flee, but the decisions table says 'never on a flee'; the plan contradicts itself
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `spec/decision divergence`
- **Location:** `repo/internal/follow/track.go:166-197 (trackAwayCompanions, HoldPosition at :193); repo/internal/follow/step.go:72 and :113; docs/superpowers/plans/2026-12-16-follow-unification-f2b-companions.md:55 vs :258`
- **Verification Hint:** Grep 'never on a flee' in docs/superpowers/plans/2026-12-16-follow-unification-f2b-companions.md (line 55) and read line 258; read repo/internal/follow/track.go:172-197 and repo/internal/follow/step.go:72,113.
- **Finding:** trackAwayCompanions asks companionai.HoldPosition, and OnRoomChange calls it for every CauseFlee as well as for a flee with no exit (fromRoomId=0). In the no-exit case, companions still in the old room are asked too. Row 55 of the decisions table says HoldPosition is asked 'never on a flee', but plan Task 3 item 6 (rules line 258) says 'Walk and flee ... not held (asked here, once'. The code follows item 6, so the plan contradicts itself, and the table that records intended departures is not a reliable record. During the same flee, fleeFollowers steps companions in the old room with no hold check, so the hold rule changes depending on where the companion stands.
- **Evidence:** track.go:193 `if companionai.HoldPosition(owner.UserId, m.InstanceId) { continue }`; the comment at track.go:168-170 says a flee with no exit passes 0; rules line 55 contains 'never on a flee'; rules line 258 says 'Walk and flee ... not held (asked here, once'.
- **Failure Scenario:** With the aicompanion module enabled, a sneaking owner flees while the bonded companion is elsewhere. trackAwayCompanions asks HoldPosition, and holdFollow's side effect queues `companion-follow` during a flee, which the decisions table says cannot happen.
- **Impact:** Not reachable in DOGMud today: the module is off (plan S9), and the only holdable companion is bondedDriven, so startTrack skips it anyway. The real problem is that the plan, its decisions table and the code disagree.
- **Recommendation:** Correct decisions-table row 55 to say that the hold is asked once in trackAwayCompanions on a flee, for companions in neither room. That matches the code and Task 3 item 6, and it is the cheapest fix. Optionally, pin the count with a counting-holder test on a flee.
- **Source Findings:** `F-006 (hostile-generalist), F-010 (intent-requirements), F-011 (ruleset-compliance)`
- **Adjudication Rationale:** I verified directly that the code diverges from row 55 and that the plan is internally inconsistent, so the three duplicates are merged. Severity is kept low because the module is off in shipped DOGMud. The fix should be to the documents, not the code, per the Stage 3 consensus.

### A-003: TestCompanionTrack_NeverAsksTheHold runs 3 rounds and never reaches the sweep's rejoin branch (default wait 8)
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `weak test / vacuous coverage`
- **Location:** `repo/internal/hooks/companion_follow_test.go:896-910; repo/internal/follow/track.go:98,109-111`
- **Verification Hint:** Read repo/internal/hooks/companion_follow_test.go:896-910 and repo/internal/follow/track.go:97-120.
- **Finding:** The test installs a counting holder, runs companionRound three times and asserts zero HoldPosition calls. sweepTracks reaches rejoinCompanion only when `now >= tr.round+FollowRejoinRounds`, and FollowRejoinRounds defaults to 8. The rejoin branch therefore never runs while the counter is installed, so a HoldPosition check added on that branch would go unnoticed.
- **Evidence:** companion_follow_test.go:905 `for range 3 {`; track.go:109 `if now >= tr.round+wait && !m.Character.IsInCombat()`.
- **Failure Scenario:** A developer adds `if companionai.HoldPosition(...) { continue }` before rejoinCompanion in sweepTracks. The sweep now asks the hold every round after the wait, but the test still passes because it stops at round 3.
- **Impact:** The shipped code is correct. The decision that the sweep never asks the hold is not protected on its rejoin branch.
- **Recommendation:** Run rejoinWait()+1 rounds with the counter installed and assert calls==0 after the rejoin branch has run. First check that RunOffTo moves a rooted Wolf (rootWolf sets NoMovement) before asserting its RoomId.
- **Source Findings:** `F-008 (test-integrity)`
- **Adjudication Rationale:** The claim is about a specific existing test, and I verified that test (line 905). Three reviewers supported it. I added the architecture reviewer's caveat about rooted mobs to the recommendation.

### A-004: RejoinCompanions asks HoldPosition before its pending check; companion filter order has drifted across three loops
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `duplicated logic / drift`
- **Location:** `repo/internal/follow/track.go:177-196, :216-227, :274-283, :126-130`
- **Verification Hint:** Compare the filter order at repo/internal/follow/track.go:274-283 with :216-227 and :183-196.
- **Finding:** trackAwayCompanions, carryCompanions and RejoinCompanions each repeat the loop that walks the owner's Companions and filters them. carryCompanions and trackAwayCompanions check for a pending step before calling HoldPosition. RejoinCompanions calls HoldPosition first and leaves the pending check to rejoinCompanion. Because holdFollow has a side effect (it queues `companion-follow`), the rejoin path can fire that side effect for a companion it then skips.
- **Evidence:** track.go:279 calls HoldPosition and then :282 calls rejoinCompanion, whose pending check is at :128. By contrast, track.go:190/193 and :222/:225 check pending before HoldPosition.
- **Failure Scenario:** The bonded module calls companionai.Rejoin while the bonded companion has a pending engine step. HoldPosition fires holdFollow's `companion-follow` side effect, then rejoinCompanion returns false because of the pending step. The side effect runs for a rejoin that never happens.
- **Impact:** Only affects the bonded companion, and only when the module is enabled, so nothing in shipped DOGMud today. The maintenance risk is that later skip rules will diverge across the three loops.
- **Recommendation:** The minimal fix is to check pending before HoldPosition in RejoinCompanions. Keep the pending check in rejoinCompanion, because sweepTracks also calls it. If you consolidate, share only a pending-then-hold predicate. trackAwayCompanions needs its own toRoomId→endTrack branch, so it cannot simply reuse a skip-only filter.
- **Source Findings:** `F-009 (architecture-anti-sprawl)`
- **Adjudication Rationale:** I verified the order difference in the staged track.go, and all reviewers who commented supported it. The consolidation was narrowed per the architecture and test-integrity challenges: a shared helper that only skips would drop the toRoomId endTrack branch.

## Concerns (Investigate)

### A-005: No staged test asks HoldPosition for a companion away from both rooms during a walk or flee
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `missing negative case`
- **Location:** `repo/internal/follow/track.go:183-195; repo/internal/hooks/companion_follow_test.go SetHolder tests`
- **Verification Hint:** Grep SetHolder in repo/internal/hooks/companion_follow_test.go and repo/internal/usercommands/follow_engine_test.go, then compare with repo/internal/follow/track.go:183-195.
- **Finding:** Every hold-counting test keeps the companions in the from-room or goes through the sweep, carry or rejoin. In trackAwayCompanions, the `case fromRoomId: continue` skip at line 187 comes before the HoldPosition call at line 193, so no staged test reaches that call. Removing it, or calling it twice, would not fail any staged test.
- **Evidence:** track.go:187-188 skips the from-room before :193 HoldPosition. Reviewers report SetHolder uses at companion_follow_test.go lines 902, 929, 1116 and 1471, and none of them places the Wolf away from both rooms.
- **Failure Scenario:** The hold check in trackAwayCompanions is deleted. A held bonded companion in another room then gets a record and a route on the owner's walk, and every test still passes.
- **Impact:** The code is correct today. The rule that a held companion gets no record, and the rule that the hold is asked once, are not tested for away companions.
- **Recommendation:** Add a test with the Wolf in room 3 and a counting holder that returns true. Have the owner walk, and separately flee with no exit. Assert there is no track, no route, and exactly one call. The flee case also pins the rule reconciled for F-006.
- **Source Findings:** `F-012 (test-integrity)`
- **Adjudication Rationale:** The control flow is verified, but the claim that no test covers it is an absence claim over a truncated workspace, so it goes in Tier 2. Stage 3 supported it.

### A-006: Planned carry-with-pending-step test is missing; the carry's pending[w] skip appears untested
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `missing required test`
- **Location:** `repo/internal/follow/track.go:222-224; repo/internal/hooks/companion_follow_test.go:938; plan line 237`
- **Verification Hint:** grep -rn 'AWalkThenATeleport\|SetPendingForTest' repo/internal (only who.go:151-154, context.md:18 and companion_follow_test.go:938 match).
- **Finding:** Plan Task 3 Step 1 requires TestCompanionCarry_AWalkThenATeleportBeforeTheStepRuns, which covers the decided rule that the carry skips a companion with a pending step and the landed step starts a record. That test is not in the staged files. The only call to SetPendingForTest is in the RejoinCompanions test, so the `pending[w]` skip in carryCompanions is never exercised by any staged test.
- **Evidence:** Grepping 'AWalkThenATeleport' under repo/internal returns no match. SetPendingForTest is defined at who.go:154 and used only at companion_follow_test.go:938, inside TestRejoinCompanions.
- **Failure Scenario:** Someone deletes the pending guard in carryCompanions. The carry then moves a companion whose queued step later walks it one room away from its owner (S23), and every test still passes.
- **Impact:** The code skips pending companions correctly today. A guard named in the decisions table can regress without any test failing.
- **Recommendation:** Add the planned test. ownerTypes 'east' without pumping, then rooms.MoveToRoom(owner, X). Assert the carry skipped the Wolf, then pump, run rounds, and assert the Wolf ends up with its owner. Confirm the test fails when the guard is removed.
- **Source Findings:** `F-001 (intent-requirements), F-007 (ruleset-compliance)`
- **Adjudication Rationale:** These are duplicates, and every reviewer agreed they share a root cause. It is an absence claim made over a truncated workspace (the manifest cap reached 500 files), so it goes in Tier 2 as target_text_only. Severity is low because the shipped behaviour is correct.

## Observations (Informational)

_None._

## Coverage & Blind-Spot Audit

**Overall Assessment:** The review concentrated on the catch-up and track lifecycle and on HoldPosition rules, and it found one medium-severity defect: a queued pathto or exit command survives a carry or rejoin, which the task brief names directly. I verified that mechanism in the staged source. The remaining findings are low-severity contract drift and test gaps. Several task questions were not examined: double or missing steps, records that never end, lost assertions from deleted transport tests, and vacuous guard tests. The staged workspace was truncated at 500 files.

### Charter Coverage

| Charter | Status | Notes |
| --- | --- | --- |
| ruleset-compliance | covered | Raised F-004, F-007 and F-011, covering the decisions table against the code and the missing planned test. Its Stage 3 challenges verified the staged line numbers. |
| intent-requirements | covered | Raised F-001, F-003 and F-010, covering the queued pathto after a carry and the flee hold, plus the missing carry test. |
| architecture-anti-sprawl | covered | Raised F-002 and F-009. Its challenge correctly rejected in-process SetPath because it would fork Pathto and break follow_fork_guard. |
| hostile-generalist | partial | Raised F-006. It did not check whether a companion is stepped twice or not at all on a walk, flee or carry, or whether a record can fail to end. |
| test-integrity | partial | Raised F-005, F-008 and F-012. It did not check whether deleted transport tests lost assertions or whether guard tests (follow_fork_guard_test.go, send_trio_only_guard_test.go) can pass vacuously. |
| security-abuse | covered | Raised no Stage 2 findings. Its Stage 3 challenges verified the stale-pathto mechanism and flagged that Pathto has no owner context. Abuse surface such as player-triggered stranding was not examined separately. |

### Blind Spots

- Staging stopped at the 500-file cap before repo/internal/characters/light.go. Absence-of-test claims are therefore only target_text_only.
- Nobody measured how often a carry or rejoin lands between enqueue and drain, so the frequency of the stale-pathto defect is unknown.
- Nobody compared behaviour against the deleted synchronous MoveToRoom companion transport for unrecorded departures.
- Nobody examined the guard tests in repo/internal/guards for vacuous passes.

### Recommended Follow-ups

- Write the regression test for the stale queued pathto or exit (no pump between StartTrackForTest and MoveToRoom) before choosing a fix.
- Reconcile decisions-table row 55 with Task 3 item 6.
- Audit follow_fork_guard_test.go and send_trio_only_guard_test.go for patterns that can match nothing.
- Diff the deleted transport tests in diff/changes.patch against the new companion_follow_test.go to find dropped assertions.

## Dismissed Candidates

_None._
