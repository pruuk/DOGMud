# Skeptics' Council Review Report

## Run Metadata
- **Mode:** `bar`
- **Target:** `C:\Users\Calabe Davis\workspace\worktrees\DOGMud-follow-spec\docs\superpowers\specs\2026-12-14-follow-unification-design.md`
- **Provider:** `claude`
- **Charters:** intent-requirements, ruleset-compliance, architecture-anti-sprawl, hostile-generalist, test-integrity, state-data-integrity
- **Target Kind:** `spec`
- **Scope Tier:** `standard`
- **Panel Cap:** 6
- **Matched Signals:** fallback, migration, persistence, secret, shared helpers
- **Duration:** 8m 37s
- **Completed At:** `2026-12-15T00:01:35Z`
- **Summary:** 15 Findings (Actionable), 7 Concerns (Investigate), 0 Observations (Informational), 0 Dismissed

### Warnings
- capped confidence from high to medium for target_text_only item(s): A-009, A-010, A-011

## Triage Summary

| ID | Tier | Severity | Confidence | Basis | Title | Location |
| --- | --- | --- | --- | --- | --- | --- |
| A-001 | Finding | high | high | verified_source | Followers party lines on join/promotion have no trigger after the PartyUpdated listener is deleted | 1.1 listener table (PartyUpdated row); section 2 paragraph after the table; 4.2 F3; section 5 F3 |
| A-002 | Finding | high | high | verified_source | Catch-up record cannot express a kept start round or a step still owed, so rejoin may never fire | 1.2 'Other state, in memory only'; 1.5 'When it starts', 'Track', 'Rejoin'; 4.2 F2 |
| A-003 | Finding | medium | high | verified_source | The single Followers-off predicate in internal/follow is unreachable from actions.Shadow, which sits below it | 1.1 'Why there'; 1.3 step 4; section 2 '"Sensed"' paragraph; 4.3 |
| A-004 | Finding | medium | high | verified_source | Step mark has no test proving it clears after a refused step | 1.2 'One step per leader move'; 4.2 F1 |
| A-005 | Finding | medium | high | verified_source | Followers off plus a flee silently leaves companions in the fight, contrary to answer 10's rationale | 1.3 step 4; 1.6 flee paragraph; section 2 companions row; Decisions table |
| A-006 | Finding | medium | high | verified_source | Charmed mob helpers on the party step function: sight gate and SightNone result unspecified | 1.3 step 5; 1.5 first bullet; 4.3 |
| A-007 | Finding | medium | high | verified_source | Flee ends a player leader's follow edges, but the stop table and Decisions table never record it | 1.6 'A flee' paragraph; 1.4 follow row; Decisions table; 4.2 F1 |
| A-008 | Finding | medium | high | verified_source | Fork guard's carry rule is scoped to internal/follow and misses RemoveMob/AddMob carries elsewhere | 4.3 fork guard bullets |
| A-009 | Finding | medium | medium | target_text_only | Companion arrival side effects (aggro clear, cast/fold rules) live in hooks, which internal/follow cannot import | 1.1 dependency list; 1.3 step 6; 1.5 'Rejoin'; 1.6 carry branch; 4.1 'What each rewritten test keeps' |
| A-010 | Finding | medium | medium | target_text_only | F1/F2 interim: old shadow hook runs beside the engine, unseen by step marks and shadow-first listing | 1.1 listener table RoomChange row; 1.2 'One listing'; 1.7 shadow row; section 5 F1/F3; 4.2 F3 |
| A-011 | Finding | medium | medium | target_text_only | RoomChange Cause has no stated zero value or guard on who sets walk/flee | 1.3 step 1; 4.2 F1; 4.3; section 5 F1 |
| A-012 | Finding | medium | medium | verified_source | Boss sweep is not 'as today': existing catch-up records re-path out of holding, and return timing changes | 1.5 'When it starts', end conditions, 'Track', 'Rejoin'; 1.6 carry; Decisions row on swept companions; section 3 |
| A-013 | Finding | low | high | verified_source | Unrecorded edits: shadow cooldown on lost sight, missing stop-table row, catch-up start on Followers on | 1.3 step 5; 1.4 shadow row; 1.5 'When it starts'; section 2 companions 'At on' |
| A-014 | Finding | low | high | verified_source | Assertion-preservation table covers only companion and pack tests despite 'no assertion is dropped' | 4.1 'What each rewritten test keeps' |
| A-015 | Finding | low | high | verified_source | F4 pack negative test uses a flee, which steps no pack anyway; a non-wander walk is untested | 4.2 F4; 1.3 pack paragraph |
| A-016 | Concern | high | medium | target_text_only | Step marks may strand followers on speedwalk (n;n) when the leader moves before the follower's RoomChange | 1.2 'One step per leader move'; 1.3 step 3 |
| A-017 | Concern | medium | medium | target_text_only | Sleep and posture rule for mob followers rests on a player-only code path | 1.3 step 6 first bullet |
| A-018 | Concern | medium | low | target_text_only | Companion holding a mob follow edge to its owner would be dropped by the companion-only flee filter | 1.2 'One listing'; 1.6 flee paragraph |
| A-019 | Concern | medium | low | target_text_only | Catch-up assumes IdleMobs advances pathto for charmed companions; no test asserts arrival by walking | 1.5 'Track'; 4.2 F2 |
| A-020 | Concern | low | medium | target_text_only | F2 'exactly one queued step' test counts queued steps, contrary to 4.2's own end-position rule | 4.2 intro vs 4.2 F2 first bullet |
| A-021 | Concern | low | low | target_text_only | Companion definition differs between FollowersOf and catch-up end conditions | 1.2 Kind comments; 1.5 end conditions |
| A-022 | Concern | low | low | target_text_only | Sensed-shadower records are never pruned; mob entries survive MobDeath | 1.8; section 2 'Sensed'; 1.1 MobDeath row |

## Findings (Actionable)

### A-001: Followers party lines on join/promotion have no trigger after the PartyUpdated listener is deleted
- **Severity:** `high` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `internal contradiction / under-specified trigger`
- **Location:** `1.1 listener table (PartyUpdated row); section 2 paragraph after the table; 4.2 F3; section 5 F3`
- **Verification Hint:** Compare the section 1.1 listener table's PartyUpdated row with the paragraph after the section 2 table, and with the 4.2 F3 bullet.
- **Finding:** Section 1.1 deletes the module's only PartyUpdated listener, which is the bug 1 source. Section 2 still requires the approved Followers lines (answer 9) to reach a member who joins a party, or whose party gets a new leader, when that changes whether they walk. The spec names no other trigger. The PartyUpdated payload (V8) has no event kind and no previous leader, so even a new listener could not tell when walking status changed without keeping a copy of party state, which the Decisions table rejects. The F3 tests ('one test per cell of the section 2 table') do not cover these lines, because they sit in a paragraph, not in a table cell.
- **Evidence:** 1.1: 'PartyUpdated | deleted (bug 1, 1.4)'. Section 2: 'The party lines also go to a member who joins a party, or whose party gets a new leader, when that changes whether they walk.' V8: PartyUpdated 'carries members and invitees' and is sent for eight kinds of change. 4.2 F3: 'One test per cell of the section 2 table.'
- **Failure Scenario:** After F3, a player joins a party whose leader has Followers off, or a member is promoted and the new leader's setting differs. Nothing runs, so the approved line never prints. The member is left behind with no explanation, and every planned F3 test still passes.
- **Impact:** An owner-approved behaviour (answer 9) is missing in shipped F3, and the plan writer has to invent a mechanism. If they invent a PartyUpdated listener, they risk bringing back bug 1.
- **Recommendation:** Record that the party.go join and promotion branches call one engine notification. Those branches know the old and new leader, so the notification can compare the two leaders' Followers predicate there. Do not reintroduce a PartyUpdated listener. Add F3 tests for a join and a promotion, each with Followers on and off, and assert that nothing is sent when walking status does not change.
- **Source Findings:** `F-002 (hostile-generalist), F-004 (ruleset-compliance), F-005 (test-integrity), F-012 (intent-requirements)`
- **Adjudication Rationale:** Four reviewers found the same contradiction, and the spec text proves it. All six Stage 3 charters challenged F-004's fix (a new PartyUpdated listener), and that challenge holds: V8 lacks the needed data, and the Decisions table forbids copying party state. The recommendation therefore takes F-002's fix: direct calls from party.go.

### A-002: Catch-up record cannot express a kept start round or a step still owed, so rejoin may never fire
- **Severity:** `high` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `under-specified state machine`
- **Location:** `1.2 'Other state, in memory only'; 1.5 'When it starts', 'Track', 'Rejoin'; 4.2 F2`
- **Verification Hint:** Read section 1.5 'When it starts' and 'Rejoin' against the fields listed in 1.2 'Other state, in memory only' and the 4.2 F2 rejoin-timing bullet.
- **Finding:** Section 1.5 starts a catch-up 'at the owner's move' for each companion away from the owner, and says each owner move 're-aims' it. It never says whether an existing record keeps the round it began. If the start round resets on each owner move, an owner who keeps walking means the 8-round rejoin never fires. Section 1.5 also starts a catch-up 'one round after a step' that did not land. The record holds only the start round and whether a route is queued (1.2), and the step mark clears 'at the next round', so nothing records that a step was owed. The only rejoin-timing test uses an owner who stands still.
- **Evidence:** 1.2: the record holds 'only the round the catch-up began and whether a route is queued'. 1.5: 'Each owner move during a catch-up re-aims it'; 'one round after a step, for a companion the step did not bring'. 4.2 F2: 'none at FollowRejoinRounds minus one, a rejoin at FollowRejoinRounds'.
- **Failure Scenario:** Case 1: the owner walks about once per round. Each move resets the record, so the companion chases forever and never rejoins, which breaks answer 4's 30 seconds. Case 2: a companion's step is refused because it is tired, and the owner then stands still. The mark clears and no record ever starts, so the companion is stranded next door indefinitely.
- **Impact:** F2 is meant to fix the left-behind companion, and in both cases that companion stays lost. The planned tests would pass either way.
- **Recommendation:** State three rules. First, the start round is set only when the record is created, and re-aiming never resets it. Second, the record carries a 'step owed since round N' field: set it when the step is dispatched, clear it when the companion arrives, and promote it to a catch-up at the next NewRound. Third, state the order of work inside the NewRound handler. Add tests for an owner who walks every round (the rejoin still fires at 8) and for a stationary owner after a refused step (a catch-up starts).
- **Source Findings:** `F-003 (hostile-generalist), F-007 (test-integrity), F-026 (state-data-integrity)`
- **Adjudication Rationale:** Stage 3 agreed that these three findings share one root cause, and the spec's own data model and start conditions prove the gap. One merged high finding.

### A-003: The single Followers-off predicate in internal/follow is unreachable from actions.Shadow, which sits below it
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `dependency direction / duplicated validation`
- **Location:** `1.1 'Why there'; 1.3 step 4; section 2 '"Sensed"' paragraph; 4.3`
- **Verification Hint:** Compare section 1.1 'Why there' with the section 2 '"Sensed"' paragraph and 1.3 step 4. For the author: after F3, run `go list -f '{{.Imports}}' ./internal/actions`.
- **Finding:** Section 1.3 step 4 and section 2 require every Followers-off check to go through one predicate, followersOff(leader), in internal/follow. Section 2 places the sensed-shadower start refusal in actions.Shadow. But internal/follow imports actions (1.1), so actions.Shadow cannot call the predicate without an import cycle. The F3 implementer must either read the field directly, which makes a second predicate that can drift, or move the check. The spec records neither choice, and the fork guard has no pattern that pins the predicate.
- **Evidence:** 1.1: 'actions is the shared-body package below it'. 1.3 step 4: 'One predicate, followersOff(leader), is asked by every consumer'. Section 2: 'The start check sits in actions.Shadow before the target is stored (V30)'; 'stored on the character as FollowersOff bool'.
- **Failure Scenario:** In F3, actions.Shadow reads Character.FollowersOff directly. Later the predicate gains a rule, such as a staff exemption, and only the engine's copy is updated. A sensed shadower is then refused or allowed inconsistently with the engine.
- **Impact:** The 'one predicate' invariant is broken by the spec's own layering in the first plan that adds the predicate.
- **Recommendation:** Put the predicate on the owner of the field, as a method on characters.Character, so both actions and internal/follow call it. Add a fork-guard pattern that forbids reading the raw field anywhere else. Record this in the Decisions table.
- **Source Findings:** `F-001 (architecture-anti-sprawl), F-013 (intent-requirements)`
- **Adjudication Rationale:** The contradiction is proven in the spec text. The hostile-generalist challenge to 'high' holds: the fix is obvious and needs no owner ruling. Rated medium.

### A-004: Step mark has no test proving it clears after a refused step
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `missing cleanup test`
- **Location:** `1.2 'One step per leader move'; 4.2 F1`
- **Verification Hint:** Compare the 1.2 clear rule with the 4.2 F1 bullets.
- **Finding:** Section 1.2 clears a mark on the follower's own RoomChange 'or at the next round'. A refused step never produces a RoomChange, so only the round clear frees the follower. No F1 test drives a refused step, then NewRound, then a later leader walk. An implementation that omits the round clear passes every planned test and leaves the member permanently unable to walk with the party.
- **Evidence:** 1.2: 'The mark clears when the follower's own RoomChange arrives, or at the next round.' F1 tests: 'a fighting party member reads only the refusal'. There is no follow-up move.
- **Failure Scenario:** A fighting member's step is refused, and the round clear is broken. The member never walks with the party again. The refusal test still passes.
- **Impact:** In F1, party members can silently and permanently stop following after any fight.
- **Recommendation:** Add an F1 test: refused step, then NewRound, then the leader walks, and assert the member ends one room on. Better still, clear the mark when the queued step is refused (see the speedwalk concern).
- **Source Findings:** `F-006 (test-integrity)`
- **Adjudication Rationale:** The test gap is proven in the spec text. Kept separate from F-008, whose speedwalk race depends on unverified ordering of the event and command queues.

### A-005: Followers off plus a flee silently leaves companions in the fight, contrary to answer 10's rationale
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `unrecorded decision`
- **Location:** `1.3 step 4; 1.6 flee paragraph; section 2 companions row; Decisions table`
- **Verification Hint:** Search 1.6, section 2 and the Decisions table for any sentence that combines flee with Followers off. There is none.
- **Finding:** The companion flee step is 'the step rule of 1.3 with the kinds filtered to companion only', and 1.3 step 4 applies followersOff to 'this step'. So with Followers off, a fleeing owner's companions stay in the fight, which is the outcome answer 10's rationale rejects. Brainstorm Q5 points the other way. Neither ruling settles the combination, and it is not in the Decisions table, the section 2 table or the tests. Brainstorm Q1 names kiting as a use case for Followers off, so the combination is likely.
- **Evidence:** 1.3 step 4: 'asked by every consumer: this step...'. 1.6: the flee 'runs the step rule of 1.3'. Answer 10's rationale: 'a wolf left fighting alone (A) is likely to die there'. Brainstorm Q5: 'Followers off leaves your companions where they are'.
- **Failure Scenario:** A player with Followers off is kiting and flees. Their wolf stays and dies, and no test or recorded ruling covers it.
- **Impact:** A player can lose a companion through a decision nobody recorded.
- **Recommendation:** Record which ruling wins, add a cell to the section 2 table and an F3 test. If it is unclear, ask the owner.
- **Source Findings:** `F-021 (intent-requirements)`
- **Adjudication Rationale:** Supported by four Stage 3 charters. It is a decision the spec leaves open, which the task asks reviewers to flag.

### A-006: Charmed mob helpers on the party step function: sight gate and SightNone result unspecified
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `under-specified decision`
- **Location:** `1.3 step 5; 1.5 first bullet; 4.3`
- **Verification Hint:** Read 1.3 step 5 together with the first bullet of 1.5.
- **Finding:** Section 1.3 step 5 exempts mob followers from the sight gate. Section 1.5 says party members and charmed helpers share one step function in which 'only the command differs'. The spec does not say whether a charmed mob helper is sight-gated, or what happens on SightNone, since PartyFollowLostLine is a player line. Either reading changes behaviour without recording it, and the fork guard's 'shared function' check can hide a branch on kind.
- **Evidence:** 1.3 step 5: 'Mob followers are not sight-gated'. 1.5: 'one function steps a party member and a charmed helper ... Only the command differs'.
- **Failure Scenario:** A planner gates hired alts on DepartureSight, so alts stay behind in dark rooms where today they walk (V17). The change is visible to players and nobody recorded it.
- **Impact:** A player-visible change in F2 that nobody ruled on.
- **Recommendation:** State that the shared function gates on player versus mob, not on kind, so charmed mob helpers are not sight-gated. Record this in the Decisions table.
- **Source Findings:** `F-018 (hostile-generalist)`
- **Adjudication Rationale:** Supported by several charters. The contradiction is in the spec text.

### A-007: Flee ends a player leader's follow edges, but the stop table and Decisions table never record it
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `unrecorded decision / internal inconsistency`
- **Location:** `1.6 'A flee' paragraph; 1.4 follow row; Decisions table; 4.2 F1`
- **Verification Hint:** Compare the 1.4 follow row with the 1.6 flee paragraph and V3.
- **Finding:** The 1.6 flee paragraph says a player leader's follow ends on a flee, reusing the teleport bullet, so the leader reads the follow-lose answer. The 1.4 follow stop row lists teleport but not flee, and V3 covers only moves with no exit. Answer 1 decides who steps, not whether the relationship ends. The task asks reviewers to flag exactly this kind of unrecorded decision. The F1 test 'a flee steps no one' passes whichever way it is implemented.
- **Evidence:** 1.6: 'a player leader's follow ends'. 1.4 follow row lists 'a player leader teleports' and not flee. The question 1 text: 'someone using follow also goes after a leader who flees'.
- **Failure Scenario:** Every mid-fight flee ends the follows of everyone following the leader, with lines the owner never ruled on. Or the plan keeps the edge and ends it later as 'left behind' with different lines. The tests pin neither.
- **Impact:** Follows are lost often in combat because of an unrecorded choice, and the plan and tests may disagree.
- **Recommendation:** Pick one: end the edge on a flee, or keep it until left behind. Add it to the 1.4 row and the Decisions table, and add an F1 assertion on the edge and its lines.
- **Source Findings:** `F-011 (hostile-generalist)`
- **Adjudication Rationale:** Several charters supported or extended this, and the inconsistency is in the spec text.

### A-008: Fork guard's carry rule is scoped to internal/follow and misses RemoveMob/AddMob carries elsewhere
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `weak guard pattern`
- **Location:** `4.3 fork guard bullets`
- **Verification Hint:** Section 4.3 bullets compared with V43 and 1.5 'Rejoin'.
- **Finding:** Section 4.3 counts carry functions only inside internal/follow, and catches charmed loops only when they 'queue a command'. The extracted relocation in actions, and any renamed RemoveMob/AddMob carry in hooks or admin teleport (V43 uses RemoveMob/AddMob), pass the guard. The guard therefore cannot enforce the single carry path that the spec requires.
- **Evidence:** 4.3: 'internal/follow has more than one ... carry function that calls RemoveMob and AddMob'; 'loops over FindCharmed mobs and queues a command'. V43: admin teleport moves charmed mobs 'with RemoveMob/AddMob'. 1.5: the relocation goes in actions.
- **Failure Scenario:** In F2, admin teleport's charmed loop survives under a new name, still using RemoveMob/AddMob. The guard passes, and helpers that are not companions keep being carried, contradicting answer 5.
- **Impact:** The forked behaviour the guard exists to prevent can come back through ordinary refactors.
- **Recommendation:** Make the guard repo-wide: no RemoveMob followed by AddMob on a mob taken from Companions or FindCharmed, except in the one named relocation function. Give the rule a probe.
- **Source Findings:** `F-031 (test-integrity)`
- **Adjudication Rationale:** The guard's scope is proven from the 4.3 text, and the architecture charter extended this point. Kept separate from the side-effect finding because it is a different defect: the guard, not the helper's location.

### A-009: Companion arrival side effects (aggro clear, cast/fold rules) live in hooks, which internal/follow cannot import
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `misplaced responsibility / duplicated logic`
- **Location:** `1.1 dependency list; 1.3 step 6; 1.5 'Rejoin'; 1.6 carry branch; 4.1 'What each rewritten test keeps'`
- **Verification Hint:** Section 1.1 'Why there' and the listener registration sentence; 1.3 step 6; V19; the 4.1 table rows for _ACastSurvivesTheMove.
- **Finding:** Section 1.3 step 6, 1.5 and 4.1 require the walked step, the flee step, the carry and the rejoin to apply clearAggroIfTargetAbsent and today's cast/fold rules. V19 places these in hooks/companion_follow.go. hooks registers the engine's listeners (1.1), so it imports internal/follow, and the engine cannot call back into hooks. The spec gives these helpers no new home. It also ends up with two no-walk relocation paths: a carry branch in internal/follow and an extracted relocation in actions, each with its own side effects. The 4.1 cast-rule rows also omit the 1.6 carry branch.
- **Evidence:** 1.3 step 6: 'the same helper, clearAggroIfTargetAbsent (V19)'. V19 cites hooks/companion_follow.go. 1.1: 'All are registered from hooks.RegisterListeners'; the dependency list omits hooks. 1.5: relocation 'extracted ... into one shared actions function'. 4.1: the cast tests are kept 'on a companion's walked step, and on the rejoin'.
- **Failure Scenario:** The F2 planner hits the cycle and copies the helper into internal/follow. A later fold-rule fix lands only in the actions relocation. A companion carried by recall then keeps a harmful fold aimed at a foe left behind, while a rejoined one fizzles it.
- **Impact:** F2 cannot be planned as written, and two side-effect paths drift apart.
- **Recommendation:** Move clearAggroIfTargetAbsent and the companion cast/fold arrival rules into the one shared actions relocation function. Have the carry branch, the rejoin and PushCompanionsToRoom all call it, and have the walked-step arrival call the same helper. Add the carry branch to the 4.1 cast-rule rows.
- **Source Findings:** `F-015 (architecture-anti-sprawl), F-019 (intent-requirements)`
- **Adjudication Rationale:** Stage 3 (state-data) noted that the cycle is proven by the spec's own registration sentence together with V19, which makes this verified_source. The two findings are merged.

### A-010: F1/F2 interim: old shadow hook runs beside the engine, unseen by step marks and shadow-first listing
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `plan-split ordering`
- **Location:** `1.1 listener table RoomChange row; 1.2 'One listing'; 1.7 shadow row; section 5 F1/F3; 4.2 F3`
- **Verification Hint:** Compare the section 1.1 RoomChange row, 1.7's '(F3)', and the section 5 F1 bullet, which contains no shadow work.
- **Finding:** Section 1.1 puts follow.OnRoomChange 'in the slot RoomChangeShadowFollow holds today', but hooks/RoomChange_ShadowFollow.go is deleted only in F3. The spec does not say where the shadow hook is registered in F1 and F2, or how the two listeners coexist. Shadow-first one-listing and step marks (1.2) cannot see steps the old hook issues. So during two shipped PRs, a hidden party member shadowing the leader is listed as KindParty, gets BreakOffMenuToFollow lines that name them, and is also stepped by the hook's own Command(exitName). Read literally, the slot sentence could also unregister shadow following entirely. The double step may already exist on master (derived), but the spec claims one-listing fixes it, and that holds only from F3.
- **Evidence:** 1.1: 'follow.OnRoomChange, in the slot RoomChangeShadowFollow holds today (hooks/hooks.go:49); from F3 it also runs the shadow arrival pass'. 1.7: 'hooks/RoomChange_ShadowFollow.go is deleted (F3)'. V27: the hook issues 'one Command(exitName)'. The only shadow+party test is in F3.
- **Failure Scenario:** After F1 merges, a hidden player shadows their own party leader with a menu open, and the leader walks. The engine breaks off the menu, naming the shadower to the room, and queues a party step. The shadow hook queues a second step, so the member ends two rooms on or reads a refusal.
- **Impact:** The spec's stated guarantees do not hold for two shipped PRs, and nothing pins the interim behaviour.
- **Recommendation:** State the F1/F2 interim: the shadow hook keeps its own registration, and F1's FollowersOf skips anyone whose ShadowTargetOf names the mover. Update the V31 reader allow-list in F1, not F3. Add an F1 test that such a member ends exactly one room on with no break-off lines.
- **Source Findings:** `F-014 (architecture-anti-sprawl), F-017 (hostile-generalist), F-020 (intent-requirements), F-022 (ruleset-compliance)`
- **Adjudication Rationale:** Four charters found the same gap. The missing interim is proven from the spec text. The Stage 3 point that the double step may predate this work lowers it from a regression to an unstated interim, so it is rated medium.

### A-011: RoomChange Cause has no stated zero value or guard on who sets walk/flee
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `zero-value semantics / sampled coverage`
- **Location:** `1.3 step 1; 4.2 F1; 4.3; section 5 F1`
- **Verification Hint:** Section 1.3 step 1, V52 and the 4.3 bullet list. For the author: after F1, grep for CauseWalk and CauseFlee across internal/.
- **Finding:** Followers step only on cause walk, and 'every other MoveToRoom or AddMob is other'. But the spec never says which value is Cause's zero value, never says how Cause reaches rooms.MoveToRoom (17 sites, V52), and has no fork-guard rule pinning which files may set walk or flee. If walk is the zero value, or a site is missed or copy-pasted, an untested carried move pulls followers. The tests sample only one walk per exit type, one flee and one arrest.
- **Evidence:** 1.3 step 1: 'every other MoveToRoom or AddMob is other. Followers step only on cause walk'. V52: '17 sites'. 4.3 lists no Cause pattern.
- **Failure Scenario:** Cause is declared walk, flee, other with iota, so walk is 0. A recall or quest move into an adjacent room then pulls party and follow followers through FollowExitTo, against answer 1. Only the arrest site is tested.
- **Impact:** Answer 1 ('walks only') can be quietly broken at any untested site.
- **Recommendation:** Make other the zero value. Add a fork-guard rule, with a probe, that allows CauseWalk and CauseFlee only in Go, the player flee, RelocateMob and RelocateMob's named callers. State how MoveToRoom receives the cause.
- **Source Findings:** `F-010 (test-integrity), F-024 (ruleset-compliance), F-027 (state-data-integrity)`
- **Adjudication Rationale:** The omission is proven from the spec text, and Stage 3 agreed the three findings are one gap. The test-integrity extension (allow RelocateMob callers) is folded into the recommendation.

### A-012: Boss sweep is not 'as today': existing catch-up records re-path out of holding, and return timing changes
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `illegal state transition / mislabelled behaviour change`
- **Location:** `1.5 'When it starts', end conditions, 'Track', 'Rejoin'; 1.6 carry; Decisions row on swept companions; section 3`
- **Verification Hint:** Compare the 1.5 end-condition list and 'Track' with V24 and the 1.6 carry bullet.
- **Finding:** Section 1.5 only stops a new record from starting for a swept companion. Being swept is not an end condition, 'Track' re-paths a companion that was moved, and the rejoin waits only while the companion fights. So a companion that already has a record walks out of the holding room, or is rejoined into the boss room. The spec also changes how a sweep is undone. Today the owner's next move brings the companion back at once (V24). After F2, a walk starts a catch-up, while a recall carries it back at once 'from any room'. The spec calls this 'as today', and section 3 does not mention it.
- **Evidence:** 1.5: 'A swept companion (V24) waits for the owner's next move, as today'; 're-paths if the companion is moved'. V24: 'the next owner move undoes it today'. 1.6: 'moves every live companion ... from any room'.
- **Failure Scenario:** A wolf left fighting one room back gets a record. The owner enters the boss room, and the sweep moves the wolf to holding. The record re-paths or, after 8 rounds, rejoins the wolf into the boss fight.
- **Impact:** F2 breaks the sweep's purpose, and players see a change the spec does not describe.
- **Recommendation:** Make being swept an end condition: drop the record and clear the path, through the same drop path as the other end conditions. State one rule for swept companions across walk, carry and existing records. Correct the 'as today' wording and add a line to section 3. Add a test for a swept companion that already has a record.
- **Source Findings:** `F-009 (state-data-integrity), F-034 (intent-requirements)`
- **Adjudication Rationale:** Stage 3 merged these and supported both. The gap is proven in the spec text. How the holding room is laid out is unverified, so confidence is medium.

### A-013: Unrecorded edits: shadow cooldown on lost sight, missing stop-table row, catch-up start on Followers on
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `unrecorded decision / inconsistency`
- **Location:** `1.3 step 5; 1.4 shadow row; 1.5 'When it starts'; section 2 companions 'At on'`
- **Verification Hint:** Compare answer 3 with 1.3 step 5, and the 1.4 shadow row and 1.5 'When it starts' with the section 2 companions row.
- **Finding:** Section 1.3 step 5 ends a blind shadow through EndShadow, cooldown included, while answer 3 only says 'Loses the shadow'. The cooldown is not in the Decisions table, and the 1.4 shadow stop row omits lost sight. Section 2 starts a catch-up when Followers is turned on, but the 1.5 start conditions do not list that.
- **Evidence:** 1.3 step 5: 'through EndShadow (the shadow cooldown...)'. 1.4 shadow row has no lost-sight entry. Section 2: 'each one not with you starts a catch-up (1.5)'.
- **Failure Scenario:** Stop-path tests built from 1.4 miss lost sight. A planner who follows 1.5 does not start a catch-up when Followers is turned on until the owner next moves.
- **Impact:** Small gaps between plans and tests, and one behaviour choice the owner never ruled on.
- **Recommendation:** Record the cooldown in the Decisions table, add lost sight to the 1.4 shadow row, and add 'Followers turned on' to the 1.5 start conditions.
- **Source Findings:** `F-035 (ruleset-compliance)`
- **Adjudication Rationale:** Proven from the spec text, with low impact.

### A-014: Assertion-preservation table covers only companion and pack tests despite 'no assertion is dropped'
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `assertion preservation gap`
- **Location:** `4.1 'What each rewritten test keeps'`
- **Verification Hint:** Compare the rows of the 4.1 'Test or guard' table with the rows of 'What each rewritten test keeps'.
- **Finding:** Section 4.1 says no assertion is dropped in a rewrite, but the 'What each rewritten test keeps' table maps only the TransportCompanions, CompanionFollow, HoldFollow and MovePackFollowers tests. The rewrites of TestPartyFollow_*, TestRoomChangeShadowFollow_* and the secret-exit tests, TestActPartyFollowLeader_* (whose meaning changes to found-only) and the moved module tests have no mapping.
- **Evidence:** 4.1: 'No assertion is dropped in a rewrite'. The following table lists only the companion and pack tests.
- **Failure Scenario:** In F3 a shadow test is moved and loses its 'unhidden shadower skipped, shadow not ended' assertion (V27). Nothing flags the loss.
- **Impact:** Today's pinned shadow, party and NPC-party behaviour can regress quietly.
- **Recommendation:** Extend the table to every rewritten test. Mark assertions that are meant to change, such as every-exit becoming found-only, together with the new expected value.
- **Source Findings:** `F-029 (test-integrity)`
- **Adjudication Rationale:** The mismatch between the two tables is proven from the spec, but the harm is indirect, so it is rated low.

### A-015: F4 pack negative test uses a flee, which steps no pack anyway; a non-wander walk is untested
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `weak negative test`
- **Location:** `4.2 F4; 1.3 pack paragraph`
- **Verification Hint:** Compare the 1.3 pack paragraph and the 1.6 flee filter with the 4.2 F4 bullet.
- **Finding:** A flee steps only companions in every case (1.6). So the F4 test 'a pack alpha's flee does not step its pack' cannot catch KindPack wrongly being stepped from RoomChange on a walk, for example the alpha's hunt or pathto step, which is the regression 1.3 names.
- **Evidence:** 1.3: 'stepping them on every alpha RoomChange would make a pack chase its alpha through hunts'. 4.2 F4: 'a pack alpha's flee does not step its pack'.
- **Failure Scenario:** FollowersOf lists KindPack, and a hunting alpha's pathto walk drags the pack along. Every F4 test passes.
- **Impact:** In F4 a pack could chase its alpha through hunts without any test failing.
- **Recommendation:** Add a test in which the alpha walks with cause walk outside wander and its packmates stay put. Keep the flee test as a secondary check.
- **Source Findings:** `F-030 (test-integrity)`
- **Adjudication Rationale:** The intent-requirements challenge correctly says 'cannot fail' overstates the problem, but the substance holds. Rated low.

## Concerns (Investigate)

### A-016: Step marks may strand followers on speedwalk (n;n) when the leader moves before the follower's RoomChange
- **Severity:** `high` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `ordering / left-behind regression`
- **Location:** `1.2 'One step per leader move'; 1.3 step 3`
- **Verification Hint:** For the author: trace the game loop's order between user command queues and the event queue, then write the 'n;n' party test.
- **Finding:** A mark blocks the follower until its own RoomChange or the next round. If the leader's second move is processed before the follower's first RoomChange, the follower is skipped and left one room behind. Party members get no catch-up (answer 6), and a follow edge then ends as left behind. Today Go's party loop steps members inside the leader's own Go call (V13).
- **Evidence:** 1.2 mark semantics; 1.3 step 3: 'minus marked followers'; V42: a RoomChange runs after the command returns; V13.
- **Failure Scenario:** The leader types 'n;n'. RoomChange2 runs while P is still marked, so P stays behind. A follow follower reads the bug-2 stop lines.
- **Impact:** Parties split and follows end spuriously on fast movement. Frequency unknown: it depends on how the queues interleave.
- **Recommendation:** Key the mark by the leader's move, for example a per-move sequence number, or clear it when the queued step runs or is refused. Add an F1 test for 'n;n'.
- **Source Findings:** `F-008 (hostile-generalist)`
- **Adjudication Rationale:** Supported and extended in Stage 3, but whether the failure is reachable depends on unverified queue ordering at runtime, so it stays Tier 2.

### A-017: Sleep and posture rule for mob followers rests on a player-only code path
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `missing failure case (sleep)`
- **Location:** `1.3 step 6 first bullet`
- **Verification Hint:** For the author: check whether mobcommands' go or the mob command path wakes a sleeping mob.
- **Finding:** In step 6, 'Asleep: the step wakes them' cites V40, which is the player command path. Mob followers are stepped by mob.Command, and the spec does not show whether a sleeping mob is woken.
- **Evidence:** V40 cites usercommands/usercommands.go:55-67; step 8: mobs use `mob.Command(exit)`.
- **Failure Scenario:** A sleeping companion fails its step and the pathto, and is relocated after 8 rounds. To the player this reads as the teleport the owner asked to stop.
- **Impact:** Companion behaviour after sleep is unknown in F2.
- **Recommendation:** State the mob rule: either dispatch wakes the mob first, or the mob stays and a catch-up starts. Add an F2 test.
- **Source Findings:** `F-025 (ruleset-compliance)`
- **Adjudication Rationale:** The failure depends on unshown mob command code.

### A-018: Companion holding a mob follow edge to its owner would be dropped by the companion-only flee filter
- **Severity:** `medium` | **Confidence:** `low` | **Evidence Basis:** `target_text_only` | **Category:** `fragile coupling`
- **Location:** `1.2 'One listing'; 1.6 flee paragraph`
- **Verification Hint:** For the author: check whether any aicompanion or script path issues mob `follow` from a companion.
- **Finding:** FollowersOf lists each follower under its first matching kind, and KindFollow comes before KindCompanion. The flee runs 'with kinds filtered to companion only'. A companion that has a mob follow edge to its owner would be neither stepped nor carried on a flee.
- **Evidence:** 1.2: 'under the first kind it matches in the order above'; 1.6: 'kinds filtered to companion only'.
- **Failure Scenario:** A scripted companion follows its owner. The owner flees, and the wolf stays in the fight, which is option A of answer 10, the one the owner rejected.
- **Impact:** Answer 10 fails for such companions. Unknown whether any companion can hold a follow edge.
- **Recommendation:** Filter the flee by membership in Character.Companions rather than by the deduplicated kind, or refuse a follow edge from a companion to its owner. Add a test.
- **Source Findings:** `F-023 (ruleset-compliance), F-032 (architecture-anti-sprawl)`
- **Adjudication Rationale:** Duplicates merged. Reachability is unproven.

### A-019: Catch-up assumes IdleMobs advances pathto for charmed companions; no test asserts arrival by walking
- **Severity:** `medium` | **Confidence:** `low` | **Evidence Basis:** `target_text_only` | **Category:** `fragile assumption`
- **Location:** `1.5 'Track'; 4.2 F2`
- **Verification Hint:** For the author: grep internal/hooks/NewRound_IdleMobs.go for charm or companion skips before advanceMobPath.
- **Finding:** Tracking relies on advanceMobPath walking a queued pathto for companions. V35 verifies this only for planners and hunters. If companion AI overwrites Path, or IdleMobs skips charmed mobs, every catch-up becomes an 8-round relocation, and all F2 tests still pass.
- **Evidence:** V35 covers hunters and planners; V25 shows companion AI issuing its own movement; no F2 test asserts arrival by walking.
- **Failure Scenario:** A wolf left one room back never walks, and after 32 seconds it 'finds its way back' every time.
- **Impact:** F2's headline behaviour may never happen. Frequency unknown.
- **Recommendation:** Verify how IdleMobs and companionai handle Path for companions. Add an F2 test in which a companion two rooms away arrives by walking before FollowRejoinRounds, with no 'runs off suddenly' line.
- **Source Findings:** `F-033 (hostile-generalist)`
- **Adjudication Rationale:** Test-integrity supported this. The assumption is about unshown code.

### A-020: F2 'exactly one queued step' test counts queued steps, contrary to 4.2's own end-position rule
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `test-integrity`
- **Location:** `4.2 intro vs 4.2 F2 first bullet`
- **Verification Hint:** Compare the section 4.2 opening paragraph with its F2 first bullet.
- **Finding:** Section 4.2 requires steps to be asserted by where the character ends up, yet the first F2 bullet asserts 'exactly one queued step'. A queued count cannot see a refused step or a second step queued later by another mover.
- **Evidence:** 4.2: 'a step is asserted by where the character ends up, not by what was queued.' F2: 'Exactly one queued step for a summoned companion'.
- **Failure Scenario:** A leftover charmed loop dispatches later than the count is taken. The companion ends two rooms on, and the test still passes.
- **Impact:** The double-step guard for summoned companions is weak.
- **Recommendation:** Drain the queues and assert the companion ends exactly one room on, with one leave line and one arrive line.
- **Source Findings:** `S3-001 (test-integrity)`
- **Adjudication Rationale:** S3 items were not challenged in Stage 3, so this defaults to Tier 2. The textual mismatch is clear, but the impact is small.

### A-021: Companion definition differs between FollowersOf and catch-up end conditions
- **Severity:** `low` | **Confidence:** `low` | **Evidence Basis:** `target_text_only` | **Category:** `inconsistent invariant`
- **Location:** `1.2 Kind comments; 1.5 end conditions`
- **Verification Hint:** For the author: check whether charm expiry handling removes the Character.Companions entry.
- **Finding:** KindCompanion is defined as membership in Companions, but the catch-up record also drops when the mob is no longer charmed to the owner. A companion whose charm has expired but which is still listed would be stepped yet never tracked.
- **Evidence:** 1.2: 'an entry in the leader's Character.Companions'; 1.5: 'no longer in ... Companions or no longer charmed'.
- **Failure Scenario:** A companion whose charm has expired walks when its owner walks, but has its catch-up dropped as soon as it falls behind.
- **Impact:** Inconsistent behaviour. Depends on whether charm expiry removes the Companions entry, which is unverified.
- **Recommendation:** Define a single isCompanionOf predicate (in Companions AND charmed to the owner) and use it everywhere.
- **Source Findings:** `F-037 (state-data-integrity)`
- **Adjudication Rationale:** Reachability depends on unshown charm-expiry code.

### A-022: Sensed-shadower records are never pruned; mob entries survive MobDeath
- **Severity:** `low` | **Confidence:** `low` | **Evidence Basis:** `target_text_only` | **Category:** `state leak`
- **Location:** `1.8; section 2 'Sensed'; 1.1 MobDeath row`
- **Verification Hint:** For the author: check whether mob instance ids are monotonic in internal/mobs.
- **Finding:** Mob shadowers are held in memory with no cleanup at MobDeath (the 1.1 row omits them), and player ids are saved for good with no deduplication or cap. If instance ids are reused, a new mob may be refused wrongly.
- **Evidence:** 1.8: 'a mob shadower is held in memory ... forgotten at restart'; the MobDeath row names only follow edges and catch-up records.
- **Failure Scenario:** Dead mob entries pile up until reboot. A reused instance id is refused without a sense roll.
- **Impact:** A minor leak and a possible wrong refusal. Whether instance ids are reused is unverified. Retention for players is binding (answer 8).
- **Recommendation:** Drop a mob's sensed entries in the existing MobDeath listener, and store player ids as a deduplicated set. Add an F3 test.
- **Source Findings:** `F-016 (architecture-anti-sprawl), F-028 (state-data-integrity), F-036 (hostile-generalist), F-038 (test-integrity)`
- **Adjudication Rationale:** Four duplicates merged. Stage 3 agreed the severity should be low.

## Observations (Informational)

_None._

## Coverage & Blind-Spot Audit

**Overall Assessment:** The review was thorough and the reviewers converged strongly. The spec has one high contradiction (the party join/promotion lines lose their trigger), one high state-machine gap (the catch-up record), and several medium plan-blocking gaps in layering, the F1/F2 interim, Cause defaults and unrecorded decisions. None needs the owner's rulings re-argued. Most fixes are short additions to the spec.

### Charter Coverage

| Charter | Status | Notes |
| --- | --- | --- |
| intent-requirements | covered | Checked the spec against owner answers 1-10. Flagged the unrecorded flee/Followers-off decision, the missing party-line trigger and the predicate layering. |
| ruleset-compliance | covered | Flagged unrecorded decisions (cooldown, listing order, Cause default) and plan-split gaps against the task's rule to flag only contradictions and unrecorded decisions. |
| architecture-anti-sprawl | covered | Covered the import cycles (predicate, hooks helpers), the duplicate relocation paths and the sensed-record lifecycle. |
| hostile-generalist | covered | Covered the catch-up clock, the speedwalk mark race, flee ending follows, charmed-helper sight and the shadow interim. |
| test-integrity | covered | Covered mark-clear tests, the rejoin clock, sampled Cause coverage, the assertion-preservation table, the weak pack test and fork-guard scope. |
| state-data-integrity | covered | Covered catch-up record state, the swept-companion transition, the Cause zero value, sensed-record growth and the companion predicate. |

### Blind Spots

- Logout or reboot during an active catch-up, or with marks pending, was not examined beyond the 1.5 end conditions.
- Zone-change and instanced-room behaviour (1.9) received no reviewer scrutiny.
- No reviewer verified source code; all queue-ordering, IdleMobs and charm-expiry claims are unverified.

### Recommended Follow-ups

- Trace the game loop's order between command and event processing to settle the speedwalk mark race.
- Verify IdleMobs/companionai handling of Path for charmed companions before F2 planning.
- Ask the owner which ruling wins for flee under Followers off (answer 10 vs brainstorm Q5).

## Dismissed Candidates

_None._
