# Skeptics' Council Review Report

## Run Metadata
- **Mode:** `car`
- **Target:** `C:\Users\Calabe Davis\workspace\DOGMud\docs\superpowers\plans\2026-12-16-follow-unification-f2c-sweep-and-bonded.md`
- **Provider:** `claude`
- **Charters:** ruleset-compliance, intent-requirements, architecture-anti-sprawl, hostile-generalist, test-integrity
- **Rules:** `docs/superpowers/specs/2026-12-14-follow-unification-design.md`
- **Target Kind:** `spec`
- **Scope Tier:** `standard`
- **Panel Cap:** 6
- **Matched Signals:** bounded, specs
- **Duration:** 7m 17s
- **Completed At:** `2026-12-16T17:51:36Z`
- **Summary:** 7 Findings (Actionable), 2 Concerns (Investigate), 2 Observations (Informational), 0 Dismissed

### Warnings
- stopped staging surrounding repo files: reached max_staged_files cap (500) before repo/internal/behaviortree/validate_test.go
- target-cited path seeding hit cap (raw_limit=4096, matched_limit=200); some cited files were not prioritized

## Unanswered Task Questions

- Were facts rows S5, S9, S12, S13 and S14 checked against source on master?
- How does the sweep's synchronous startTrack interact with the queued RoomChange from RelocateMobTo: does the RoomChange handler end or alter the new record?
- Does the plan avoid all F3/F4 scope? No reviewer explicitly confirmed this.
- What does asking HoldPosition every round cost per record? Only side effects were examined.

## Triage Summary

| ID | Tier | Severity | Confidence | Basis | Title | Location |
| --- | --- | --- | --- | --- | --- | --- |
| A-001 | Finding | medium | high | verified_source | Plan wrongly says room 3 has no route back; rejoin and hold-end tests don't root the Wolf | targets/01-2026-12-16-follow-unification-f2c-sweep-and-bonded.md:69, :73, :77, :85 |
| A-002 | Finding | medium | high | verified_source | ResetsAnExistingRecordsStartRound setup is unspecified, so the test passes even when `fresh` is ignored | targets/01-2026-12-16-follow-unification-f2c-sweep-and-bonded.md:71, :85 |
| A-003 | Finding | medium | high | verified_source | Task 2's not-hidden holdFollow assertion cannot fail: the fixture leaves FollowOnFoot false | targets/01-2026-12-16-follow-unification-f2c-sweep-and-bonded.md:94; repo/modules/aicompanion/follow_test.go:29 |
| A-004 | Finding | low | high | verified_source | Comments and context.md still say HoldPosition has a side effect and is 'never asked in sweepTracks' | repo/internal/follow/track.go:174-175, :307-309; repo/internal/follow/context.md:101-103; plan :83, :105 |
| A-005 | Finding | low | medium | verified_source | Sweep drops the pending entry but the queued exit stays; 'moot' claim is wrong and the test cannot see it | targets/01-2026-12-16-follow-unification-f2c-sweep-and-bonded.md:42, :74, :81; repo/internal/follow/step.go:183-185 |
| A-006 | Finding | low | medium | verified_source | Task 1 asks a side-effecting HoldPosition every round before Task 2 makes holdFollow pure | targets/01-2026-12-16-follow-unification-f2c-sweep-and-bonded.md:45, :83, :112 |
| A-007 | Finding | low | medium | verified_source | Two 'gets no record' sweep tests pass on master; SweptAway's isCompanionOf gate gets no mutation proof | targets/01-2026-12-16-follow-unification-f2c-sweep-and-bonded.md:75-76, :79, :85 |
| A-008 | Concern | low | medium | verified_source | Plan replaces spec 1.5's errand hold and the sweep-start HoldPosition check with bondedDriven, without an owner ruling | targets/01-2026-12-16-follow-unification-f2c-sweep-and-bonded.md:47, :82; repo/internal/follow/track.go:49 |
| A-009 | Concern | low | medium | target_text_only | Sweep fixtures never reset follow state, so records from the new SweptAway can leak into later tests | targets/01-2026-12-16-follow-unification-f2c-sweep-and-bonded.md:78; repo/internal/hooks/companion_follow_test.go:373-404 |
| A-010 | Observation | low | high | verified_source | Facts row S6 omits three existing PushCompanionsToRoom tests | targets/01-2026-12-16-follow-unification-f2c-sweep-and-bonded.md:28 |
| A-011 | Observation | low | medium | verified_source | The `fresh` flag on startTrack can be replaced by delete(pending)+endTrack+startTrack in SweptAway | targets/01-2026-12-16-follow-unification-f2c-sweep-and-bonded.md:42, :81, :104 |

## Findings (Actionable)

### A-001: Plan wrongly says room 3 has no route back; rejoin and hold-end tests don't root the Wolf
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `test-specification`
- **Location:** `targets/01-2026-12-16-follow-unification-f2c-sweep-and-bonded.md:69, :73, :77, :85`
- **Verification Hint:** repo/internal/hooks/companion_follow_test.go:489-500, :600 (rootWolf), :663-664; plan line 69
- **Finding:** Plan line 69 says companionTrackScene's room 3 has "no route back unless a test gives one". The fixture actually builds a walkable route 3→2→1 and rebuilds the mapper. Two tests depend on the Wolf staying in room 3, and the plan tells neither one to root the Wolf or clear the exits. In TestCompanionSweep_RejoinsMidFightAtTheWait (the answer-13 test), an unrooted Wolf walks home before rejoinWait(). In TestCompanionTrack_EndsWhen_HoldPositionHoldsIt, the walk home ends the record through companionLanded or the with-owner case, so the Step 4 proof that the test 'fails without the new case' cannot fail.
- **Evidence:** companion_follow_test.go:492-493 seeds `2: {west:1, east:3}` and `3: {west:2}`, and :499 calls mapper.GetMapper(1, true). rootWolf is at :600. TestCompanionTrack_RejoinsAtTheWait gets 'no way back' only by clearing the exits at :663-664. The plan copies that test's wording as if it described the fixture itself.
- **Failure Scenario:** An implementer writes RejoinsMidFightAtTheWait as specified. startTrack queues pathto 1, IdleMobs walks the Wolf 3→2→1, and the record ends before rejoinWait(). The rejoin assertions then fail, or they get loosened until the walk satisfies them, and answer 13's mid-fight rejoin is never pinned. In EndsWhen_HoldPositionHoldsIt the walk ends the record, so the mutation proof passes without the new hold case.
- **Impact:** The one test spec 4.2 names for answer 13, and the hold end-condition test, are mis-specified, so they fail for the wrong reason or prove nothing. This affects the plan and its tests only; no shipped behaviour changes.
- **Recommendation:** Correct line 69 to say room 3 has a route back. Have RejoinsMidFightAtTheWait and EndsWhen_HoldPositionHoldsIt call rootWolf(t, wolf) before the sweep. In the rejoin test, also assert the Wolf is still in room 3 at rejoinWait()-1. Leave WalksBackWithoutAnOwnerMove on the default route.
- **Source Findings:** `F-001 (test-integrity), F-003 (hostile-generalist), F-005 (intent-requirements), F-007 (ruleset-compliance)`
- **Adjudication Rationale:** I verified the exits and the mapper build directly. All five Stage 3 charters agreed these four findings share one root cause. Four challenges lowered F-001 from high to medium because the defect is in the plan's test text and touches no runtime path. F-007's extension to the hold-end test checks out against the case order in track.go:107.

### A-002: ResetsAnExistingRecordsStartRound setup is unspecified, so the test passes even when `fresh` is ignored
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `non-discriminating-test`
- **Location:** `targets/01-2026-12-16-follow-unification-f2c-sweep-and-bonded.md:71, :85`
- **Verification Hint:** repo/internal/follow/track.go:62-64, :107-110; repo/internal/hooks/companion_follow.go:51-53
- **Finding:** The test only says to 'advance some rounds' and does not say where the Wolf stands. In most natural setups the old record is gone before the sweep: the Wolf is with its owner, walks home, rejoins at the wait, or is already in room 3 and skipped by the sweep. startTrack then writes round=now whether or not `fresh` works, so the Step 4 mutation proof does not fail when it should.
- **Evidence:** track.go:62-64 writes a record only when none exists. track.go:107 ends the record when the Wolf is with its owner. track.go:109 rejoins at tr.round+wait. companion_follow.go:51-53 skips a companion already in the destination.
- **Failure Scenario:** The implementer starts the record with the Wolf in room 1, or with an unrooted Wolf in room 2, or advances ≥ rejoinWait() rounds. The old record ends before the sweep, and the assertion 'start round == sweep round' passes even though `fresh` is ignored.
- **Impact:** Spec 1.2's rule that only a sweep resets the start round is never really tested.
- **Recommendation:** Place the Wolf in room 2, root it, start the track at R, and advance k rounds with 1 ≤ k < rejoinWait(). Assert that the record exists with start round R just before the sweep, then sweep to room 3 and assert the start round is R+k.
- **Source Findings:** `F-002 (test-integrity)`
- **Adjudication Rationale:** I verified the startTrack write-if-absent logic at track.go:62-64. Every Stage 3 charter that addressed this finding supported it, and none challenged it.

### A-003: Task 2's not-hidden holdFollow assertion cannot fail: the fixture leaves FollowOnFoot false
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `test-cannot-fail`
- **Location:** `targets/01-2026-12-16-follow-unification-f2c-sweep-and-bonded.md:94; repo/modules/aicompanion/follow_test.go:29`
- **Verification Hint:** repo/modules/aicompanion/follow_test.go:29; repo/modules/aicompanion/autonomy.go:692-720
- **Finding:** The new case added to TestHoldFollowHoldsOnlyTheBondedCompanion (owner not hidden → holdFollow returns false and queues no input) already passes on master. The fixture's Config leaves FollowOnFoot at false, so followOnFoot returns before it can queue anything. The test cannot detect whether followOnFoot was deleted, and it cannot back the purity premise that makes asking the hold every round safe.
- **Evidence:** follow_test.go:29 `cfg: Config{Enabled: true, HoldWhenSneaking: true}`. autonomy.go:692 `if !m.cfg.FollowOnFoot { return false }` returns before mob.Command. The plan's own fact S11 concedes the assertions hold without followOnFoot.
- **Failure Scenario:** holdFollow still calls followOnFoot after Task 2, or a later change brings back a queued side effect. The test still passes, and the per-round HoldPosition call in sweepTracks queues companion-follow inputs.
- **Impact:** No module-side test shows the deletion happened or that the hold is pure. Test strength only; no runtime effect while the module is off.
- **Recommendation:** Write the case before deleting followOnFoot, with FollowOnFoot: true and the bonded mob one exit away from its owner. Confirm it fails on master, then delete. Otherwise drop the claim that the test proves the deletion, and rely on the grep and the guard probes.
- **Source Findings:** `F-004 (hostile-generalist), F-006 (intent-requirements), F-008 (test-integrity)`
- **Adjudication Rationale:** I verified the Config literal and the early return by grep. Stage 3 agreed unanimously that these three findings are duplicates.

### A-004: Comments and context.md still say HoldPosition has a side effect and is 'never asked in sweepTracks'
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `documentation-drift`
- **Location:** `repo/internal/follow/track.go:174-175, :307-309; repo/internal/follow/context.md:101-103; plan :83, :105`
- **Verification Hint:** grep -n "side effect\|never in .sweepTracks\|HoldPosition is not asked" repo/internal/follow/track.go repo/internal/follow/context.md
- **Finding:** After F2c, several comments contradict the code: the side-effect rationale at track.go:307-309, the companionWalkedOff note at :174-175, context.md:101-103 ('never in sweepTracks'), and the test comment at companion_follow_test.go:949-951. The plan rewrites only the sweepTracks and startTrack comments and two context.md items.
- **Evidence:** track.go:95-96 says 'The sweep never asks HoldPosition', and the plan fixes that line. The other sites are not in the plan's edit list.
- **Failure Scenario:** A later F3/F4 author trusts the stale rule. They either remove the new per-round hold end check as an apparent violation, or keep ordering constraints that no longer have a reason.
- **Impact:** Maintenance only; no runtime effect.
- **Recommendation:** Add these sites to Task 3 Step 2: rewrite context.md:101-103 and the side-effect wording in track.go and the test comment.
- **Source Findings:** `F-011 (architecture-anti-sprawl), F-013 (intent-requirements), F-014 (ruleset-compliance)`
- **Adjudication Rationale:** Stage 3 merged these three duplicates. I verified the comment at track.go:95-96 directly. F-013's commit-ordering point is handled in the F-015 item.

### A-005: Sweep drops the pending entry but the queued exit stays; 'moot' claim is wrong and the test cannot see it
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `ordering-hazard`
- **Location:** `targets/01-2026-12-16-follow-unification-f2c-sweep-and-bonded.md:42, :74, :81; repo/internal/follow/step.go:183-185`
- **Verification Hint:** repo/internal/follow/step.go:169-188; repo/internal/follow/track.go:55-56, :67-68, :228-234
- **Finding:** The fresh start deletes pending[w], but dispatchStep has already queued m.Command(exitName) on the mob. startTrack queues pathto after that exit, so the stale exit can run from the airlock first. The plan calls the step 'moot'. The carry made the opposite choice for this exact hazard. The planned DropsAPendingStep test uses SetPendingForTest, which queues no command, so it never exercises the case. F-010 also claims the 'pending gone' assertion passes no matter what. That part is rejected: without the delete, startTrack returns early at track.go:55-56 and writes no record, so the test's record assertion still catches the mutation.
- **Evidence:** step.go:183-185 queues the exit. track.go:67-68 clears the path and then queues pathto behind any input already queued. track.go:228-234 is the carry's skip rationale. companion_follow_test.go:1632 is the carry's stale-step test.
- **Failure Scenario:** The owner walks into the boss room and the Wolf's 'east' step is queued. In the same tick the Hull Sweeper sweeps the Wolf to the airlock. If the airlock has an east exit, the Wolf walks it first. companionWalkedOff keeps the record, and pathto then re-aims from the wrong room.
- **Impact:** Reachable in play only in a narrow timing window (frequency unknown). The result is one stray step and extra lines; the record and rejoin timing are unaffected.
- **Recommendation:** Reword the decision: the pending entry is dropped and a queued exit may still run, which is tolerated because the record survives. Add a test built from a real owner walk followed by PushCompanionsToRoom before pumping, and assert that the record survives and the Wolf ends with its owner.
- **Source Findings:** `F-010 (test-integrity), F-016 (hostile-generalist), F-018 (intent-requirements)`
- **Adjudication Rationale:** Stage 3 merged these three findings. Two challenges lowered F-010 to low and refuted its 'passes no matter what' sub-claim via track.go:55-56, which I confirmed. The core claim about the stale queued exit is verified against the source.

### A-006: Task 1 asks a side-effecting HoldPosition every round before Task 2 makes holdFollow pure
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `commit-ordering`
- **Location:** `targets/01-2026-12-16-follow-unification-f2c-sweep-and-bonded.md:45, :83, :112`
- **Verification Hint:** repo/internal/follow/track.go:97-120; repo/modules/aicompanion/autonomy.go:614-638, :691-721
- **Finding:** The plan justifies the per-round hold call with 'Task 2 removes the side effect', yet Task 1 lands first. In the Task 1 commit, the call is safe only because the bondedDriven case comes earlier in the switch and the module is off.
- **Evidence:** track.go:106 has the bondedDriven case before the end cases. autonomy.go:626-630 returns followOnFoot, which queues a command and sets followPending.
- **Failure Scenario:** Someone bisects to Task 1 or reverts Task 2 alone, and either the case order or the DrivesBonded/ctrls agreement changes. A tracked companion then gets companion-follow inputs queued every round.
- **Impact:** Only between commits or on revert. Not reachable in the shipped DOGMud tree.
- **Recommendation:** Land Task 2 before the sweepTracks hold case, or move the hold case into Task 2's commit.
- **Source Findings:** `F-015 (architecture-anti-sprawl)`
- **Adjudication Rationale:** Stage 3 supported this finding and confirmed the case order. It is a concrete but low-impact ordering defect in the plan.

### A-007: Two 'gets no record' sweep tests pass on master; SweptAway's isCompanionOf gate gets no mutation proof
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `test-cannot-fail`
- **Location:** `targets/01-2026-12-16-follow-unification-f2c-sweep-and-bonded.md:75-76, :79, :85`
- **Verification Hint:** repo/internal/follow/track.go:50-61, :105
- **Finding:** AStaleCompanionEntryGetsNoRecord and ADrivenBondedCompanionGetsNoRecord already pass before the change, so Step 2's instruction to 'see them fail' cannot be met. startTrack has no isCompanionOf check, so SweptAway's own gate is the only thing stopping a stale entry from getting a record. Step 4 never proves that the gate is tested.
- **Evidence:** track.go:50-61 contains no isCompanionOf check, and track.go:51 already returns for bondedDriven. On master, PushCompanionsToRoom creates no record.
- **Failure Scenario:** SweptAway omits the isCompanionOf gate. If the stale-entry assertion runs after a NewRound, sweepTracks has already dropped the record (track.go:105), so the test passes while a stale mob gets a record and a queued route for one round.
- **Impact:** Weak test coverage; there is no player-facing bug.
- **Recommendation:** Note that these two tests guard regressions only. Add a Step 4 proof: remove the gate and confirm the stale-entry test fails when it asserts immediately after PushCompanionsToRoom.
- **Source Findings:** `F-023 (ruleset-compliance)`
- **Adjudication Rationale:** I verified startTrack's guards directly. Stage 3 supported this finding from three charters.

## Concerns (Investigate)

### A-008: Plan replaces spec 1.5's errand hold and the sweep-start HoldPosition check with bondedDriven, without an owner ruling
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `decision-past-ruling`
- **Location:** `targets/01-2026-12-16-follow-unification-f2c-sweep-and-bonded.md:47, :82; repo/internal/follow/track.go:49`
- **Verification Hint:** docs/superpowers/specs/2026-12-14-follow-unification-design.md:464-471, :527-536; repo/internal/follow/track.go:44-51
- **Finding:** Spec 1.5 says the module answers holdFollow while it drives an errand, and that a companion HoldPosition holds gets no record at any start, the boss sweep included. The plan keeps holdFollow as a sneaking-only hold, and SweptAway calls startTrack without asking HoldPosition, which also contradicts startTrack's own contract comment. The plan justifies this with an F2b equivalence finding rather than an owner ruling.
- **Evidence:** track.go:49: 'The caller has asked HoldPosition where a hold applies.' Spec rules file :464-471 and :529-530. The plan's SweptAway body checks only m != nil and isCompanionOf.
- **Failure Scenario:** A future holder holds a non-bonded companion, or DrivesBonded disagrees with an errand the module is running. A swept, held companion then gets a record and a queued pathto that may walk it a step before the next round's end check.
- **Impact:** Not reachable today: the module is off, and bondedDriven excludes the only companion that is held. This is a deviation from the spec's wording on a point the task asks about.
- **Recommendation:** Have SweptAway ask companionai.HoldPosition before startTrack, which is cheap once the hold is pure. Or record an owner ruling and amend spec 1.5.
- **Source Findings:** `F-019 (intent-requirements), F-021 (intent-requirements), F-022 (ruleset-compliance)`
- **Adjudication Rationale:** Stage 3 merged these three findings. The deviation itself is verified, but it is unreachable today and depends on future holders, so it stays a Tier 2 governance concern.

### A-009: Sweep fixtures never reset follow state, so records from the new SweptAway can leak into later tests
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `test-isolation`
- **Location:** `targets/01-2026-12-16-follow-unification-f2c-sweep-and-bonded.md:78; repo/internal/hooks/companion_follow_test.go:373-404`
- **Verification Hint:** grep -n ResetForTest repo/internal/hooks/*_test.go; companion_follow_test.go:373-404
- **Finding:** sweepFightScene charms the Wolf to the Owner and relies only on seedFollowRegistries, which does not reset the follow package. Once SweptAway starts records, the existing PushCompanionsToRoom tests will leave tracks[{200}] and queued pathto inputs behind. The plan only requires these tests to 'pass unchanged'.
- **Evidence:** In the hooks test file, grep finds follow.ResetForTest only at companion_follow_test.go:479 and :1463. tracks is package-global (track.go:22).
- **Failure Scenario:** A later hooks test that does not reset follow state walks or relocates mob 200 and inherits the record. startTrack keeps the stale start round, or sweepTracks acts on it, giving order-dependent results.
- **Impact:** Possible test flakiness (frequency unknown). No production impact. Whether any later test actually inherits a record is unverified because the workspace is truncated.
- **Recommendation:** Add t.Cleanup(follow.ResetForTest()) to seedFollowRegistries or sweepFightScene in Task 1.
- **Source Findings:** `F-017 (hostile-generalist), F-020 (intent-requirements)`
- **Adjudication Rationale:** The missing reset is verified. The harm depends on whether some later test inherits the record, which cannot be checked in the truncated workspace, so this stays at Tier 2.

## Observations (Informational)

### A-010: Facts row S6 omits three existing PushCompanionsToRoom tests
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `facts-accuracy`
- **Location:** `targets/01-2026-12-16-follow-unification-f2c-sweep-and-bonded.md:28`
- **Verification Hint:** grep '^func TestPushCompanionsToRoom_' repo/internal/hooks/companion_follow_test.go
- **Finding:** S6 does not list AHelpFoldAtTheOwnerLeftBehindFizzlesAtLanding, TheSweptLineComesBeforeTheRetargetNotice, or StaleCompanionEntry. The existing StaleCompanionEntry covers a missing mob, which is a different meaning of 'stale' from the planned AStaleCompanionEntryGetsNoRecord.
- **Evidence:** companion_follow_test.go:346, :409, :449 define tests that S6 does not list.
- **Impact:** Minor inaccuracy in the facts table; the plan still works.
- **Recommendation:** List all nine sweep tests and say how the new stale-entry test differs from the existing one.
- **Source Findings:** `F-012 (intent-requirements)`
- **Adjudication Rationale:** Stage 3 supported this as a minor inaccuracy with no concrete failure path, so it is informational.

### A-011: The `fresh` flag on startTrack can be replaced by delete(pending)+endTrack+startTrack in SweptAway
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `simplification`
- **Location:** `targets/01-2026-12-16-follow-unification-f2c-sweep-and-bonded.md:42, :81, :104`
- **Verification Hint:** repo/internal/follow/track.go:50-81; repo/internal/guards/follow_fork_guard_test.go:517-528
- **Finding:** Adding a boolean parameter to the guarded single writer means touching six callers and adding a fork-guard rule that matches the literal `true` as text. SweptAway can get the same result from existing primitives: delete(pending, w); endTrack(w); startTrack(owner, m, now). endTrack deletes the record and clears the path, and startTrack then writes round=now.
- **Evidence:** track.go:62-64 writes the record only when it is absent. track.go:73-81 is endTrack. The proposed guard rule (plan :104) would miss the flag passed through a variable.
- **Failure Scenario:** A future caller passes the flag through a variable. The text guard misses it, and the caller silently drops a pending step and resets the rejoin clock.
- **Impact:** Maintenance only; shipped behaviour is identical. One small difference noted in Stage 3: endTrack runs before startTrack's u==nil and bondedDriven early returns. That case cannot happen today.
- **Recommendation:** Drop the flag and the literal-true guard rule, and keep startTrack's signature unchanged.
- **Source Findings:** `F-009 (architecture-anti-sprawl)`
- **Adjudication Rationale:** Four charters supported this simplification and I verified the startTrack/endTrack semantics. It is classed as a design simplification with only a future-code failure path, so it goes in Tier 3.

## Coverage & Blind-Spot Audit

**Overall Assessment:** The plan's core design (sweep as a catch-up start, deleting followOnFoot, a HoldPosition end check) is sound, but its test specifications have verified gaps. The plan describes the fixture's route wrongly, which breaks the answer-13 rejoin test and the hold-end test. The round-reset test and the module purity test cannot fail as written. The stale queued exit is not handled. Documentation and commit-ordering issues are minor. No reviewer timed out.

### Charter Coverage

| Charter | Status | Notes |
| --- | --- | --- |
| ruleset-compliance | covered | Spec deviations (F-022), the fixture error (F-007), and tests that cannot fail (F-023) were raised, and the reviewer cross-challenged all major groups. |
| intent-requirements | covered | Covered the facts table (F-012, checking S1-S4, S6-S8, S10, S11), scope gaps, the pending-step ordering hazard, and the departure from the owner ruling (F-019, F-021). |
| architecture-anti-sprawl | covered | Raised the fresh-flag simplification (F-009), documentation drift (F-011), and commit ordering (F-015). |
| hostile-generalist | covered | Raised the fixture route error, the vacuous module test, the stale queued exit, and the test-isolation leak. |
| test-integrity | covered | Raised the non-discriminating round-reset test (F-002), the fixture mismatch, the SetPendingForTest stub hiding the ordering hazard, and the vacuous assertion. |

### Blind Spots

- Workspace staging was truncated at 500 files (stopped before behaviortree/validate_test.go), and target-cited path seeding hit its cap. Whether later hooks tests inherit leaked records was not verified.
- Facts rows S5, S9, S12, S13 and S14 were not explicitly checked against source by any reviewer.
- No reviewer traced the queued cause-other RoomChange from RelocateMobTo against the synchronous startTrack in SweptAway. It is unclear whether companionLanded or companionWalkedOff could end or alter the fresh record when the event is pumped.
- Airlock room 6442's exits are not staged, so whether a stale queued exit would actually walk the Wolf is unknown.

### Recommended Follow-ups

- Check facts rows S5, S9, S12, S13 and S14 against master.
- Trace PushCompanionsToRoom → RelocateMobTo RoomChange → OnRoomChange handling for a mob that SweptAway has just given a record.
- Explicitly confirm that the plan adds nothing from F3/F4 scope.
- Measure the cost of the per-round HoldPosition call per record in sweepTracks once holdFollow is pure.

## Dismissed Candidates

_None._
