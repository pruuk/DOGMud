# Skeptics' Council Review Report

## Run Metadata
- **Mode:** `car`
- **Target:** `C:\Users\Calabe Davis\workspace\DOGMud\docs\superpowers\plans\2026-12-16-follow-unification-f2b-companions.md`
- **Provider:** `claude`
- **Charters:** ruleset-compliance, intent-requirements, architecture-anti-sprawl, hostile-generalist, test-integrity
- **Rules:** `docs/superpowers/specs/2026-12-14-follow-unification-design.md`
- **Target Kind:** `spec`
- **Scope Tier:** `standard`
- **Panel Cap:** 6
- **Matched Signals:** specs
- **Duration:** 8m 14s
- **Completed At:** `2026-12-16T16:04:40Z`
- **Summary:** 11 Findings (Actionable), 3 Concerns (Investigate), 2 Observations (Informational), 0 Dismissed

### Warnings
- stopped staging surrounding repo files: reached max_staged_files cap (500) before repo/internal/configs/overrides_test.go
- target-cited path seeding hit cap (raw_limit=4096, matched_limit=200); some cited files were not prioritized

## Unanswered Task Questions

- Were all facts in the plan's facts table checked against source on master? No reviewer verified them systematically.
- Does the plan include anything belonging to F2c or F3? No reviewer explicitly confirmed it does not.
- Are any planned tests placed in a package that cannot run IdleMobs (e.g. internal/follow tests relying on advanceMobPath)? No reviewer examined this.
- Can advanceMobPath re-path a stepped companion back? This was only addressed indirectly via the unverified listener order in F-013/F-026.

## Triage Summary

| ID | Tier | Severity | Confidence | Basis | Title | Location |
| --- | --- | --- | --- | --- | --- | --- |
| A-001 | Finding | medium | high | verified_source | Carry drops transport's from!=to guard and the _SameRoom/_NilOwner test setups | repo/internal/rooms/roommanager.go:542-555; targets/01-2026-12-16-follow-unification-f2b-companions.md:222, :231, :237 |
| A-002 | Finding | medium | high | verified_source | Spec 4.2 F2 tests missing (walking-owner rejoin, rejoin steps nobody, bonded refused step, real carry paths) | targets/01-2026-12-16-follow-unification-f2b-companions.md:150-157, :212-225, :270 |
| A-003 | Finding | medium | high | verified_source | startTrack's pathto m.Command trips TestFollowFork_OneDispatchFunction; plan never amends that guard | targets/01-2026-12-16-follow-unification-f2b-companions.md:198, :238, :245-248; repo/internal/guards/follow_fork_guard_test.go:99-111 |
| A-004 | Finding | medium | high | verified_source | Hold gate in shared stepFollower stops held companions from fleeing, breaking answer 11 | targets/01-2026-12-16-follow-unification-f2b-companions.md:229 vs :234; repo/internal/follow/step.go:43-66 |
| A-005 | Finding | medium | high | verified_source | Carry placement 'after the cause and exit checks' is unreachable for cause-other moves | targets/01-2026-12-16-follow-unification-f2b-companions.md:231; repo/internal/follow/step.go:31-42 |
| A-006 | Finding | medium | high | verified_source | Catch-up start at owner walk ignores pending steps, stacking a route on a pending step | targets/01-2026-12-16-follow-unification-f2b-companions.md:232 vs :51 |
| A-007 | Finding | medium | high | verified_source | Landed-companion branch reads pending after step.go deletes it; needs capture-before-delete plus a walk/flee cause gate | targets/01-2026-12-16-follow-unification-f2b-companions.md:233; repo/internal/follow/step.go:24-33 |
| A-008 | Finding | medium | medium | verified_source | EndsWhen tests can pass without their sweep checks; Step 5 mutation proof can't fail for some | targets/01-2026-12-16-follow-unification-f2b-companions.md:149, :155, :177-179, :200, :202, :203 |
| A-009 | Finding | low | high | verified_source | Plan carries on a flee with no exit; spec says the carry never runs for a flee | targets/01-2026-12-16-follow-unification-f2b-companions.md:231; rules spec line 571 |
| A-010 | Finding | low | high | verified_source | Spec 1.5 'HoldPosition holds it' end condition replaced by bondedDriven without owner ruling | targets/01-2026-12-16-follow-unification-f2b-companions.md:49, :200 |
| A-011 | Finding | low | medium | verified_source | Carry's 'verbatim' lines now follow RelocateMobTo's aggro clear and retarget notices | targets/01-2026-12-16-follow-unification-f2b-companions.md:236; repo/internal/actions/relocate_mob_to.go:11-37; repo/internal/hooks/companion_follow.go:78-115 |
| A-012 | Concern | medium | medium | target_text_only | Owner walking into a tracking companion's room leaves its record and queued route in place | targets/01-2026-12-16-follow-unification-f2b-companions.md:198, :232-236 |
| A-013 | Concern | medium | medium | target_text_only | Carried companion with a pending walk step may run its stale exit command from the destination | targets/01-2026-12-16-follow-unification-f2b-companions.md:236; repo/internal/follow/step.go:26, :125-126 |
| A-014 | Concern | medium | low | target_text_only | Carry moved from synchronous MoveToRoom into queued listener; same-tick callers not audited | targets/01-2026-12-16-follow-unification-f2b-companions.md:231, :237, S14; repo/internal/rooms/roommanager.go:542-555 |
| A-015 | Observation | low | high | verified_source | Doc sweep S18 misses travel.go comments naming the deleted companion transport | repo/modules/aicompanion/travel.go:20, :277-279; targets/01-2026-12-16-follow-unification-f2b-companions.md:38, :249 |
| A-016 | Observation | low | medium | verified_source | 'HoldPosition asked once' decision has no call-counting test | targets/01-2026-12-16-follow-unification-f2b-companions.md:49, :157, :216 |

## Findings (Actionable)

### A-001: Carry drops transport's from!=to guard and the _SameRoom/_NilOwner test setups
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `behaviour change / dropped test contract`
- **Location:** `repo/internal/rooms/roommanager.go:542-555; targets/01-2026-12-16-follow-unification-f2b-companions.md:222, :231, :237`
- **Verification Hint:** repo/internal/rooms/roommanager.go:553; targets lines 222, 231, 237; rules lines 764-768.
- **Finding:** Today the transport runs only when `fromRoomId != newRoom.RoomId`, but the RoomChange is queued unconditionally. The planned carry branch has no from==to check, and Step 4 deletes TestTransportCompanions_SameRoom/_NilOwner without the replacements spec 4.1 requires. A cause-other move into the owner's current room would therefore pull in every away companion.
- **Evidence:** roommanager.go:542-548 calls AddToQueue(RoomChange) with no condition. Line 553 has `if companionTransport != nil && fromRoomId != newRoom.RoomId`. Plan :231 has no from/to check, and the :222 test list has no same-room case. Spec 4.1 (rules :764-768) requires the four setups to be kept.
- **Failure Scenario:** A respawn, script or admin move to the room the player already stands in raises a RoomChange with From == To. The carry yanks in every away companion, including tracking or fighting ones, with 'X follows Y.' / 'Your X rejoins you.' The transport never did this. Frequency unknown.
- **Impact:** An unruled behaviour change on a reachable path, and two spec-mandated assertions are dropped.
- **Recommendation:** Skip the carry when evt.FromRoomId == evt.ToRoomId. Port the tests as TestCompanionCarry_ASameRoomMoveCarriesNothing plus a nil/offline-owner case.
- **Source Findings:** `F-009 (ruleset-compliance), F-012 (hostile-generalist), F-017 (test-integrity)`
- **Adjudication Rationale:** The guard and the unconditional queue were verified in roommanager.go. Stage 3 agreed the three are one root cause.

### A-002: Spec 4.2 F2 tests missing (walking-owner rejoin, rejoin steps nobody, bonded refused step, real carry paths)
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `missing acceptance tests`
- **Location:** `targets/01-2026-12-16-follow-unification-f2b-companions.md:150-157, :212-225, :270`
- **Verification Hint:** Compare docs/superpowers/specs/2026-12-14-follow-unification-design.md:823-847 and :501-503 with targets lines 150-157, 212-225 and 270.
- **Finding:** The plan's test lists omit several tests that spec 4.2 F2 requires, yet the self-review at line 270 says they are covered. Missing: rejoin timing with an owner who walks every round (the guard that the start round is never reset); a rejoin steps nobody; a module-driven bonded companion gets no record when its step is refused; the answer-2 carry on recall, arrest and quest move, which the plan only tests through a generic rooms.MoveToRoom. Spec 4.1's 'no assertion is dropped' rule is also at risk.
- **Evidence:** Spec rules :823-847 list these tests. Plan Task 2's RejoinsAtTheWait uses a still owner. Plan :222's carry tests go only through rooms.MoveToRoom. The plan has no 'steps nobody' test and no bonded refused-step test. Plan :172/:176 say a re-aim never resets the round, but nothing pins it, and the :248 guard checks only where `tracks[` is written.
- **Failure Scenario:** startTrack writes `tracks[w] = track{owner, now}` without checking for an existing record. Every owner walk pushes the start round forward, so a companion left behind never rejoins an owner who keeps moving, and every planned test still passes.
- **Impact:** Players could hit this: a stranded companion never returns while its owner keeps walking, which breaks answer 4 and spec 1.5. The other gaps leave spec invariants without tests.
- **Recommendation:** Add TestCompanionTrack_RejoinsAtTheWaitWhileTheOwnerWalks (and assert the start round is unchanged after a walk), TestCompanionRejoin_StepsNobody, TestCompanionWalk_ADrivenBondedCompanionsRefusedStepGetsNoRecord, and at least one carry test through fold-recall or arrest. Correct the self-review.
- **Source Findings:** `F-005 (intent-requirements), F-007 (ruleset-compliance), F-010 (test-integrity), F-027 (test-integrity)`
- **Adjudication Rationale:** Stage 3 agreed these four are one coverage gap. The missing test for the never-reset start round has player-visible impact, so the merged item is medium.

### A-003: startTrack's pathto m.Command trips TestFollowFork_OneDispatchFunction; plan never amends that guard
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `plan gap / guard conflict`
- **Location:** `targets/01-2026-12-16-follow-unification-f2b-companions.md:198, :238, :245-248; repo/internal/guards/follow_fork_guard_test.go:99-111`
- **Verification Hint:** repo/internal/guards/follow_fork_guard_test.go:99-111; targets line 198 and lines 245-248.
- **Finding:** The route in startTrack (`m.Command(mobs.PathtoCommand(...))`) is a Command call inside internal/follow outside dispatchStep. The existing guard fails on any such call. Task 4 Step 1 lists three guard edits and leaves out OneDispatchFunction, so the Task 3 Step 5 run of ./internal/guards fails. The plan also gives no direction on how to allow this second command source safely.
- **Evidence:** follow_fork_guard_test.go:105-110: any Command/CommandFlagged call whose enclosing FuncDecl is not dispatchStep calls t.Errorf('... only dispatchStep may'). Plan :198 puts the route command in startTrack. Plan :245-248 do not mention OneDispatchFunction.
- **Failure Scenario:** Task 3 Step 5 fails with 'internal/follow startTrack issues a command; only dispatchStep may'. The implementer then loosens the guard ad hoc, or routes the pathto through dispatchStep, which stamps a pending step and breaks the pending semantics.
- **Impact:** The plan's own test gate breaks mid-plan, and an unreviewed guard weakening becomes likely.
- **Recommendation:** Add to Task 4 Step 1, or move into Task 2: OneDispatchFunction allows exactly {dispatchStep, startTrack}, with startTrack's call limited to the mobs.PathtoCommand form, plus a probe. Update the guard comment and follow/context.md.
- **Source Findings:** `F-004 (hostile-generalist)`
- **Adjudication Rationale:** Directly verified in the guard source and the plan text. All Stage 3 charters supported it.

### A-004: Hold gate in shared stepFollower stops held companions from fleeing, breaking answer 11
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `spec-violation / ordering`
- **Location:** `targets/01-2026-12-16-follow-unification-f2b-companions.md:229 vs :234; repo/internal/follow/step.go:43-66`
- **Verification Hint:** Read repo/internal/follow/step.go:43-66 and targets lines 229 and 234. Run go test ./internal/usercommands -run TestFollowEngine_AHeldCompanionFleesWithItsOwner after applying the plan literally.
- **Finding:** Plan Task 3 Step 3 puts `if f.Kind == KindCompanion && companionai.HoldPosition(...) { return }` at the start of stepFollower's mob branch. In step.go, CauseFlee followers built by fleeFollowers (as kind companion) go through the same stepFollower loop. So a held companion would stop fleeing with its owner. That contradicts the plan's own line 234 ('held or not, unchanged code'), spec 1.6 and answer 11. It also fires holdFollow's side effect on every flee.
- **Evidence:** step.go:44-58: a CauseWalk branch and a CauseFlee branch (`followers = fleeFollowers(mover, fromRoom)`) both feed one loop that calls stepFollower with kind f.Kind. Plan :229 adds a gate that checks only the kind. Plan :234 says every companion flees 'held or not'. follow_engine_test.go:1223-1238 (TestFollowEngine_AHeldCompanionFleesWithItsOwner) pins the flee.
- **Failure Scenario:** The aicompanion module is enabled and the owner is sneaking, so HoldPosition returns true for the bonded companion. The owner flees. stepFollower returns at the gate and the companion stays in the fight room. F2a's held-flee test fails at Step 5, or someone weakens the test to make it pass.
- **Impact:** Players would not see this today: the module is off in DOGMud (S9), and the Step 5 run of ./internal/usercommands catches it before shipping. Still, the plan instruction is wrong as written and contradicts itself, so it causes rework or invites someone to weaken the test.
- **Recommendation:** Leave stepFollower cause-agnostic. Filter held companions out in OnRoomChange's CauseWalk branch (step.go:45-50), asking HoldPosition once per companion, and do not ask again at the line-232 catch-up start. State that TestFollowEngine_AHeldCompanionFleesWithItsOwner must pass unchanged.
- **Source Findings:** `F-001 (hostile-generalist), F-002 (architecture-anti-sprawl), F-006 (intent-requirements), F-008 (ruleset-compliance)`
- **Adjudication Rationale:** All four describe the same verified defect: one stepFollower loop for both causes (step.go:54-65) and a gate at plan:229 that checks only the kind. Stage 3 agreed it is one issue and that high severity is too much, because the module is off and the Step 5 gate catches it, so it is merged at medium.

### A-005: Carry placement 'after the cause and exit checks' is unreachable for cause-other moves
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `spec contradiction / plan ambiguity`
- **Location:** `targets/01-2026-12-16-follow-unification-f2b-companions.md:231; repo/internal/follow/step.go:31-42`
- **Verification Hint:** repo/internal/follow/step.go:31-42 versus targets line 231.
- **Finding:** Plan line 231 puts the carry after the cause and exit checks and runs it for moves that are not walk or flee. step.go:31-33 returns early for every cause other than walk or flee, so a carry placed as written never runs for recall, arrest or teleport. The restructure the implementer is then forced into gets no guidance on the player-mover check, the from==to check, or ordering with dropCatchUps.
- **Evidence:** step.go:31 `if evt.Cause != events.CauseWalk && evt.Cause != events.CauseFlee { return events.Continue }` comes before LoadRoom and FollowExitTo. Plan :231: 'After the cause and exit checks, a player mover's move that is not a walk or a flee ... runs carryCompanions'.
- **Failure Scenario:** The carry goes after line 42 as written. With the transport deleted, cause-other moves carry nothing. The carry test catches this, and the ad-hoc fix then misses the player-mover or same-room checks.
- **Impact:** Mostly rework, since TestCompanionCarry_ComesAtOnceWithTodaysLines catches it. The forced restructure is where the same-room and mob-mover mistakes come in.
- **Recommendation:** Rewrite line 231: before the walk/flee return, if the mover is a player, the cause is not walk/flee and From != To, call carryCompanions and return. Only a walk with no exit (not a flee) carries after line 40.
- **Source Findings:** `S3-001 (hostile-generalist)`
- **Adjudication Rationale:** This Stage 3 item had no peer challenge, but it is independently conclusive: the early return at step.go:31-33 and the wording of plan:231 were both verified directly.

### A-006: Catch-up start at owner walk ignores pending steps, stacking a route on a pending step
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `spec deviation / double move`
- **Location:** `targets/01-2026-12-16-follow-unification-f2b-companions.md:232 vs :51`
- **Verification Hint:** targets line 232 and line 51; rules lines 472-476; repo/internal/follow/step.go:54-57.
- **Finding:** Plan line 232 starts a record for every companion in neither the old room nor the new one, with no exclusion for companions whose step is still pending. Spec 1.5 says the record is not started while the step is pending, and the plan's own decision (line 51) handles pending companions when their step lands.
- **Evidence:** Plan :232 has no pending exclusion. Spec rules :475-476 and decision row :1025 say nothing starts while a step is pending. step.go:55-57's pending skip applies only to stepping.
- **Failure Scenario:** The owner types n;n. The Wolf's first step is still pending in room A when the owner moves from B to C. startTrack clears the path and queues pathto C on top of the pending north step, so the Wolf takes both moves and the start round is stamped early.
- **Impact:** A double move on ordinary fast walking (frequency unknown), against an explicit spec rule.
- **Recommendation:** Skip companions with an entry in pending at the line-232 start. Add a test: owner n;n with the first step pending, and no record exists until that step lands.
- **Source Findings:** `F-014 (intent-requirements)`
- **Adjudication Rationale:** Verified from the plan text against the spec text and step.go. Stage 3 supported it and no reviewer challenged it.

### A-007: Landed-companion branch reads pending after step.go deletes it; needs capture-before-delete plus a walk/flee cause gate
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `ordering / implementation trap`
- **Location:** `targets/01-2026-12-16-follow-unification-f2b-companions.md:233; repo/internal/follow/step.go:24-33`
- **Verification Hint:** repo/internal/follow/step.go:24-33 against targets line 233.
- **Finding:** Plan line 233 recognises a landed companion step by 'a mob with a pending step of kind companion'. OnRoomChange runs `delete(pending, mover)` as its first action, before the cause check, so the branch as written can never fire. Running it 'regardless of cause' (F-024's suggestion) is also wrong: a carry or rejoin raises a cause-other RoomChange through RelocateMobTo, and a companion with a pending step would then be treated as having landed.
- **Evidence:** step.go:26 `delete(pending, mover)` runs before the line-31 cause gate. Plan :233 does not say to capture the entry first or to check the cause.
- **Failure Scenario:** An implementer puts the branch after the cause and exit checks. pending[mover] is gone, so a landed companion never drops its aggro on a foe left behind and never starts a catch-up. Or the implementer captures the entry before the delete without a cause gate, and a carry or rejoin then runs ClearAggroIfTargetAbsent and startTrack/endTrack on a cause-other move.
- **Impact:** The 'never fires' variant is caught by the planned tests (_AStepThatLandsBehindItsOwnerStartsACatchUp, _AFightingCompanionWalksAndDropsItsFoe), so it costs rework. The variant without a cause gate could ship, because no planned test combines a carry with a pending step.
- **Recommendation:** State in the plan: `s, had := pending[mover]` before step.go:26. Run the landed branch only when had && s.kind == KindCompanion && evt.Cause is walk or flee (optionally also evt.FromRoomId == s.fromRoom).
- **Source Findings:** `F-003 (architecture-anti-sprawl), F-019 (hostile-generalist), F-024 (intent-requirements)`
- **Adjudication Rationale:** Verified in source. Stage 3 agreed these three are duplicates, and challenged F-024's 'regardless of cause' recommendation as a regression. The merged recommendation adopts F-003's cause-gated fix.

### A-008: EndsWhen tests can pass without their sweep checks; Step 5 mutation proof can't fail for some
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `tautological test`
- **Location:** `targets/01-2026-12-16-follow-unification-f2b-companions.md:149, :155, :177-179, :200, :202, :203`
- **Verification Hint:** targets lines 149, 155, 177-179, 200, 202, 203.
- **Finding:** The scene puts the Wolf beside its owner in room 1, so the with-owner end condition ends any record whatever condition a test is about. startTrack refuses to start a record for a bonded-driven companion, and onMobDeath/onPlayerDespawn end records through listeners. So several EndsWhen tests pass with their sweepTracks condition removed, and the Step 5 mutation proof either cannot be met or proves nothing.
- **Evidence:** Plan :149 has the scene in room 1. Plan :200 makes 'RoomId == owner room' an end condition. Plan :202 has the listeners end records. Plan :203 requires each test to fail with its condition removed from sweepTracks.
- **Failure Scenario:** A sweepTracks that checks only the with-owner room passes every EndsWhen test, and a dismissed companion or a dead owner's companion keeps being re-routed or rejoined.
- **Impact:** End conditions go untested, which risks records that never end.
- **Recommendation:** Each EndsWhen test puts the Wolf in room 3 with a route, starts the record, asserts it survives one sweep, then flips the condition (installing the bonded checks after StartTrackForTest). For despawn and death, either target the listener in the mutation proof or remove the user or mob without firing the event.
- **Source Findings:** `F-018 (test-integrity)`
- **Adjudication Rationale:** Proven from the plan text alone, and Stage 3 (test-integrity) supported it. Confidence is medium because a careful implementer might already set up the scene away from the owner.

### A-009: Plan carries on a flee with no exit; spec says the carry never runs for a flee
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `spec deviation`
- **Location:** `targets/01-2026-12-16-follow-unification-f2b-companions.md:231; rules spec line 571`
- **Verification Hint:** targets line 231; rules lines 570-571; repo/internal/follow/step.go:39-42.
- **Finding:** Plan line 231 carries on 'a walk or flee with no exit'. Spec 1.6 states 'The 1.6 carry branch never runs for a flee'; a companion the flee could not step starts a catch-up instead.
- **Evidence:** Plan :231 wording. Spec :570-571. step.go:39-42 returns early on no exit today.
- **Failure Scenario:** A temporary exit expires between the flee and the event drain. FollowExitTo returns empty and every companion is carried at once, against answer 10.
- **Impact:** A rare path (frequency unknown), but it ships a behaviour the owner ruled out.
- **Recommendation:** Limit the no-exit carry to CauseWalk only. A flee with no exit starts catch-ups or does nothing.
- **Source Findings:** `F-023 (hostile-generalist)`
- **Adjudication Rationale:** A direct text conflict between plan and spec, supported by three Stage 3 charters.

### A-010: Spec 1.5 'HoldPosition holds it' end condition replaced by bondedDriven without owner ruling
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `decision beyond owner ruling`
- **Location:** `targets/01-2026-12-16-follow-unification-f2b-companions.md:49, :200`
- **Verification Hint:** rules lines 480-483; targets lines 49 and 200; repo/modules/aicompanion/autonomy.go:614-638.
- **Finding:** Spec 1.5 lists 'HoldPosition holds it' as an end condition and says each end condition has a test. The plan's decisions table replaces it with the bondedDriven exemption because holdFollow has a side effect. That narrows a spec rule with no owner ruling or spec amendment, and the task asks specifically about decisions that go past owner rulings.
- **Evidence:** Spec rules :480-483 lists HoldPosition. Plan :49 says the hold is never asked in the sweep. Plan :200 leaves it out of the end conditions. autonomy.go:614-638 shows holdFollow's dependence on sneaking and its side effect.
- **Failure Scenario:** With the module on, the owner starts sneaking while the bonded companion is tracking. HoldPosition holds it, but the record continues unless DrivesBonded is true, so the companion is rejoined beside a sneaking owner.
- **Impact:** No shipped impact while the module is off (S9). It is a documented departure from a spec rule.
- **Recommendation:** Record it as a spec amendment for the owner to confirm, or restore the HoldPosition end check once F2c removes followOnFoot's side effect, and name the plan that does it.
- **Source Findings:** `F-021 (ruleset-compliance), F-025 (intent-requirements)`
- **Adjudication Rationale:** Stage 3 agreed it is a duplicated, verified spec deviation. It is low severity because there is no reachable shipped impact, but it answers the task's question about owner rulings.

### A-011: Carry's 'verbatim' lines now follow RelocateMobTo's aggro clear and retarget notices
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `ordering / undocumented behaviour change`
- **Location:** `targets/01-2026-12-16-follow-unification-f2b-companions.md:236; repo/internal/actions/relocate_mob_to.go:11-37; repo/internal/hooks/companion_follow.go:78-115`
- **Verification Hint:** repo/internal/actions/relocate_mob_to.go:11-37; repo/internal/hooks/companion_follow.go:78-115; targets line 236.
- **Finding:** carryCompanions sends the transport's lines after RelocateMobTo returns. RelocateMobTo calls ClearRoomAggroOnDeparture, which can send retarget notices before the 'follows' line and ends foes' aggro on the companion. The transport sent its line before the move and never cleared foes' aggro. The plan calls the carry verbatim and records neither change.
- **Evidence:** relocate_mob_to.go:16-18 tells callers to snapshot before the call if the line must come before retarget notices. Line 32 calls ClearRoomAggroOnDeparture. companion_follow.go sends the line before AddMob.
- **Failure Scenario:** The owner recalls while a rat attacks the companion. Watchers see the retarget notice before 'Wolf follows Owner.', and the rat stops attacking, which the transport never caused.
- **Impact:** Message order changes on every carry of a companion under attack, plus a minor gameplay change.
- **Recommendation:** Send the 'follows' line from a snapshot taken before RelocateMobTo, as PushCompanionsToRoom does, and add a decisions-table row noting that the carry now clears foes' aggro.
- **Source Findings:** `F-022 (architecture-anti-sprawl)`
- **Adjudication Rationale:** Based on staged source the reviewer cited, and not challenged in Stage 3. Low severity because the impact is mostly cosmetic.

## Concerns (Investigate)

### A-012: Owner walking into a tracking companion's room leaves its record and queued route in place
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `stale route / ordering hazard`
- **Location:** `targets/01-2026-12-16-follow-unification-f2b-companions.md:198, :232-236`
- **Verification Hint:** targets lines 232-236; NewRound listener registration order in internal/hooks/hooks.go (not staged).
- **Finding:** Plan line 232 handles only companions in neither the old room nor the new one. A tracking companion already in the owner's new room keeps its record and its route, although spec 1.5 says the record ends when the companion is with its owner. endTrack's Path.Clear also cannot cancel a pathto that is already queued.
- **Evidence:** Plan :232 is limited to companions in neither room, and :233 to mob movers. Spec rules :482 says the record ends when the companion is with its owner. The NewRound listener order of IdleMobs against follow.onNewRound is not staged.
- **Failure Scenario:** The Wolf is tracking toward room 1 and passes through room 2 just as the owner walks into room 2. If advanceMobPath runs before the follow sweep, or the queued pathto runs after endTrack, the Wolf walks away from its owner.
- **Impact:** A cosmetic back-and-forth or a wrong route, depending on listener order, which is unverified.
- **Recommendation:** At the owner's walk or flee, call endTrack and clear the path for every companion already in evt.ToRoomId. Add TestCompanionWalk_OwnerWalksIntoItsTrackingCompanionEndsTheRecord.
- **Source Findings:** `F-013 (hostile-generalist), F-026 (ruleset-compliance)`
- **Adjudication Rationale:** The gap in the plan text is verified, but the harm depends on an unverified listener order, so this is Tier 2. Stage 3 merged the two items.

### A-013: Carried companion with a pending walk step may run its stale exit command from the destination
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `ordering hazard / double step`
- **Location:** `targets/01-2026-12-16-follow-unification-f2b-companions.md:236; repo/internal/follow/step.go:26, :125-126`
- **Verification Hint:** repo/internal/follow/step.go:26 and 125-126; repo/internal/actions/relocate_mob_to.go:21-36; the mob command queue in internal/mobs (not staged).
- **Finding:** carryCompanions (and the rejoin) move a companion whose exit command has already been queued by dispatchStep. The carried mob's RoomChange deletes its pending entry, but nothing cancels the queued command. If that command survives RelocateMobTo, it runs from the new room and walks the companion away.
- **Evidence:** step.go:126 queues m.Command(exitName). step.go:26 deletes pending on any RoomChange cause. Plan :236 never touches pending or the queued command. Whether mob command queues survive RelocateMobTo is in internal/mobs, which is not staged.
- **Failure Scenario:** The owner walks east and the Wolf's 'east' is queued. Before it runs, a room script or recall moves the owner (cause other). The carry moves the Wolf, then the stale 'east' runs from the destination and the Wolf walks off with no record.
- **Impact:** A companion stepped twice after walk-then-teleport, which is one of the ordering hazards the task names. Frequency unknown.
- **Recommendation:** In carryCompanions, drop the pending entry and neutralise the stale step, for example by having mob go check that the mob is still in the step's fromRoom. Add a test: walk, then MoveToRoom before pumping, and the Wolf ends with its owner.
- **Source Findings:** `F-015 (intent-requirements), F-016 (ruleset-compliance)`
- **Adjudication Rationale:** The mechanism in step.go is verified, but whether the queued command survives the relocation depends on unstaged internal/mobs, so this is Tier 2. Stage 3 merged the two items.

### A-014: Carry moved from synchronous MoveToRoom into queued listener; same-tick callers not audited
- **Severity:** `medium` | **Confidence:** `low` | **Evidence Basis:** `target_text_only` | **Category:** `lifecycle ordering`
- **Location:** `targets/01-2026-12-16-follow-unification-f2b-companions.md:231, :237, S14; repo/internal/rooms/roommanager.go:542-555`
- **Verification Hint:** rooms/instances.go around line 213 (not staged); repo/internal/rooms/roommanager.go:542-555.
- **Finding:** The transport ran inside moveToRoom, before it returned. The carry now runs when the queued RoomChange drains. Callers that act right after MoveToRoom (instance close, admin teleport, arrest) are not checked for code that assumes companions have already arrived, and the decisions table records no timing change.
- **Evidence:** roommanager.go:542-555 queues the RoomChange and then calls the transport synchronously. rooms/instances.go is not staged.
- **Failure Scenario:** An instance close moves players out and tears down the instance rooms in the same call, so companions are destroyed or stranded before the queued carry runs.
- **Impact:** Possible loss of companions on instance close. Unverified.
- **Recommendation:** Add a decisions-table row on the deferred carry and a step that audits each S14 caller (instances.go:213, admin teleport, arrest) for code that runs after MoveToRoom.
- **Source Findings:** `F-011 (architecture-anti-sprawl)`
- **Adjudication Rationale:** The hostile-generalist challenge is right that the harm rests on unstaged code, and existing queued handling already has the same exposure. Kept as a low-confidence concern.

## Observations (Informational)

### A-015: Doc sweep S18 misses travel.go comments naming the deleted companion transport
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `documentation`
- **Location:** `repo/modules/aicompanion/travel.go:20, :277-279; targets/01-2026-12-16-follow-unification-f2b-companions.md:38, :249`
- **Verification Hint:** Grep 'companion transport' in repo/modules/aicompanion.
- **Finding:** modules/aicompanion/travel.go still mentions 'the engine's companion transport' at lines 20 and 277-279, and S18/Task 4 Step 2 do not list either line. The last resort will route through follow.RejoinCompanions after F2b.
- **Evidence:** travel.go:277-279 'rejoins through the engine's companion transport'. The Stage 3 extension cites travel.go:20. Plan S18 lists only context.md:576.
- **Impact:** Stale comments that mislead readers of headBack. No runtime effect.
- **Recommendation:** Add both travel.go lines to S18 and Task 4 Step 2.
- **Source Findings:** `F-020 (ruleset-compliance)`
- **Adjudication Rationale:** A verified, documentation-only gap with no failure path.

### A-016: 'HoldPosition asked once' decision has no call-counting test
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `unpinned invariant`
- **Location:** `targets/01-2026-12-16-follow-unification-f2b-companions.md:49, :157, :216`
- **Verification Hint:** targets lines 49, 157, 216; repo/modules/aicompanion/autonomy.go:606-640.
- **Finding:** Decision line 49 says HoldPosition is asked once per companion per owner move and never in the sweep, because holdFollow queues companion-follow. The planned hold tests use a pure predicate and count no calls, so an extra HoldPosition call would pass every test.
- **Evidence:** The plan's hold tests assert only positions and whether a record exists. holdFollow's side effect is at autonomy.go:606-640.
- **Impact:** Theoretical while the module is off. Matters once it is enabled or before F2c removes the side effect.
- **Recommendation:** Use a counting holder in AHeldCompanionStaysWithNoRecord and in one sweep test: exactly one call per walk and zero per sweep.
- **Source Findings:** `F-028 (test-integrity)`
- **Adjudication Rationale:** A real test-hardening gap, but no reachable shipped failure, so Tier 3.

## Coverage & Blind-Spot Audit

**Overall Assessment:** The plan's core shape (companions as a stepped kind, one carry, track then rejoin) is sound, but Task 3 has several verified defects in the plan text. The hold gate stops held companions from fleeing. The landed-step branch reads pending after it is deleted. The carry placement is unreachable as written and drops the same-room guard. The catch-up start ignores pending steps. The fork guard conflicts with startTrack's pathto. Spec 4.2 test coverage is overstated, including the never-reset start round. The ordering hazards around queued mob commands and listener order are credible but depend on unstaged code.

### Charter Coverage

| Charter | Status | Notes |
| --- | --- | --- |
| ruleset-compliance | covered | Checked the plan against spec 1.3, 1.5, 1.6, 4.1 and 4.2. Found the hold/flee contradiction, the missing 4.2 tests, the lost same-room guard and the HoldPosition end-condition deviation. |
| intent-requirements | covered | Checked F2b scope against the spec. Found the pending-step catch-up start, the flee no-exit carry and the coverage gaps. Did not check that nothing of F2c or F3 leaks in. |
| architecture-anti-sprawl | covered | Placement of the hold rule, the deferred carry timing, the guard conflict for the second command source and the RelocateMobTo line ordering. |
| hostile-generalist | covered | Ordering hazards: flee regression, stale routes, same-room carry. Stage 3 added the unreachable carry placement (S3-001). |
| test-integrity | covered | Tautological EndsWhen tests, the missing walking-owner rejoin test, the dropped SameRoom test and the uncounted HoldPosition calls. |

### Blind Spots

- Workspace truncated at 500 files: internal/mobs (command queue survival across RelocateMobTo), rooms/instances.go and internal/hooks/hooks.go (NewRound listener order) are not staged, so F-011, F-013/F-026 and F-015/F-016 stay unverified.
- No reviewer systematically verified every S-fact in the plan's facts table against source.
- Target-cited path seeding hit its cap, so some cited files were not prioritized for staging.

### Recommended Follow-ups

- Verify the NewRound listener order of IdleMobs (advanceMobPath) against follow.onNewRound in internal/hooks/hooks.go.
- Check whether a mob's queued commands survive RelocateMobTo/RunOffTo in internal/mobs.
- Audit the S14 MoveToRoom callers (instances.go:213, admin teleport, justice arrest) for code after the move that assumes companions have arrived.
- Walk the plan's facts table (S1-S18) line by line against master.

## Dismissed Candidates

_None._
