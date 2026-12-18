# Skeptics' Council Review Report

## Run Metadata
- **Mode:** `car`
- **Target:** `C:\Users\Calabe Davis\workspace\DOGMud\docs\superpowers\plans\2026-12-18-follow-unification-f4-npc-parties-and-packs.md`
- **Provider:** `claude`
- **Charters:** ruleset-compliance, intent-requirements, architecture-anti-sprawl, hostile-generalist, test-integrity
- **Rules:** `docs/superpowers/specs/2026-12-14-follow-unification-design.md`
- **Target Kind:** `spec`
- **Scope Tier:** `standard`
- **Panel Cap:** 6
- **Matched Signals:** secret, specs, telemetry
- **Duration:** 7m 00s
- **Completed At:** `2026-12-18T17:50:21Z`
- **Summary:** 7 Findings (Actionable), 1 Concerns (Investigate), 1 Observations (Informational), 0 Dismissed

### Warnings
- stopped staging surrounding repo files: reached max_staged_files cap (500) before repo/internal/behaviortree/structural.go
- target-cited path seeding hit cap (raw_limit=4096, matched_limit=200); some cited files were not prioritized
- staging caps dropped 1489 prioritized file(s) (touched_tests=1489): "internal/behaviortree/structural.go", "internal/behaviortree/support_caster_archetype_test.go", "internal/behaviortree/tank_taunter_packmate_hurt_test.go", "internal/behaviortree/targeting_adapters_test.go", "internal/behaviortree/test_export.go" (+1484 more); narrow focus_paths or split the diff

## Panel Snapshot

- **ruleset-compliance** (`covered`): Checked the plan against spec 1.2, 1.3 and 3.13. Found the missed sender, the stale route, the step 8 drift and the missing arrive-line assertion.
- **intent-requirements** (`partial`): Covered the sender inventory, the open owner question and the handoff criterion. Did not report a fact-by-fact check of all 16 facts or a full list of behaviour lost by the two deletions.
- **architecture-anti-sprawl** (`covered`): Covered the single-builder claim, step and route ownership, spec drift, the option B undo list and the StepPack check order.
- **hostile-generalist** (`partial`): Covered the bare-exit sender and the step and route interaction. Reported no compile or signature check of the plan's code blocks.
- **test-integrity** (`partial`): Covered surviving mutants, the missing route test and the witness step. Did not report fail-before and pass-after for each planned test, and no test could be run.

## Unanswered Task Questions

- Does every code block in the plan compile as written against current signatures and imports? No reviewer reported a check and nothing was compiled.
- Does each planned test fail before its change and pass after it? Only some cases were traced by hand and none was run.
- Does deleting RelocateMob's pull and MovePackFollowers lose any behaviour the plan does not name? No reviewer gave a full before-and-after comparison.
- Are all 16 facts correct? Fact 14 is wrong. The world-data facts (9, 11, 15 and the exit count in 13) could not be checked from the staged files.
- Do tests in unstaged packages read a mob's bare exit text? In the staged files, a pattern search found only the forager test missing from Step 4.

## Triage Summary

| ID | Tier | Severity | Confidence | Basis | Title | Location |
| --- | --- | --- | --- | --- | --- | --- |
| A-001 | Finding | medium | high | verified_source | Task 1 misses the forager roam, which still sends a mob a bare exit name | Plan fact 14, Decisions row 1, File structure, Task 1 Steps 3-4; repo/internal/behaviortree/actions_forager.go:609; repo/internal/behaviortree/forager_territory_secret_test.go:40 |
| A-002 | Finding | medium | medium | verified_source | An NPC party member stepped with its leader keeps a stale leader route and can walk back | Plan Task 2 Step 3, Task 3 Steps 1 and 3 (RouteToLeader); repo/internal/follow/step.go:192-197; repo/internal/hooks/NewRound_IdleMobs.go:203-217 |
| A-003 | Finding | low | high | verified_source | The owner's pack-fight question has no gate, and the option B undo list is incomplete | Plan 'Question for the owner' item 1 (line 55); Decisions row 3; Task 4 Step 5; Task 5 Step 1 |
| A-004 | Finding | low | high | verified_source | GoCommand is called the one builder, but three sites keep hand-built go strings and fact 14 misnames one | Plan Decisions row 1, fact 14, Task 1 Step 3; repo/internal/behaviortree/actions_combat.go:113, actions_mob.go:368, actions_scout.go:218 |
| A-005 | Finding | low | high | verified_source | Both F4 handoff tests omit the arrive line that the spec requires | Plan Task 2 Step 1 (TestFollowEngine_AnNPCPartyWalksOneRoomOn) and Task 4 Step 1 (TestFollowEngine_APackWandersOneRoomOn) |
| A-006 | Finding | low | high | verified_source | StepPack's kind check and pending check have no test that fails when they are removed | Plan Task 4 Step 1 (pack_test.go and TestFollowEngine_APackWandersOneRoomOn) and Step 5 |
| A-007 | Finding | low | high | verified_source | Task 5 leaves spec 1.3 step 8 telling readers to send mobs the bare exit | Plan Task 5 Step 1; docs/superpowers/specs/2026-12-14-follow-unification-design.md:364-368 |
| A-008 | Concern | low | medium | target_text_only | The witness fright step is changed to go <exit> with no test or guard named for it | Plan Task 1 Steps 3-5; repo/internal/seeders/witness_response.go:99-102 |
| A-009 | Observation | low | high | verified_source | StepPack runs the break-off checks before the fight rule, so a tired fighter loses its pack link | Plan Task 4 Step 3 (StepPack, PackmateMayStep), Decisions row 3, TestStepPack_AFightingPackmateStays |

## Findings (Actionable)

### A-001: Task 1 misses the forager roam, which still sends a mob a bare exit name
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `incomplete-fix`
- **Location:** `Plan fact 14, Decisions row 1, File structure, Task 1 Steps 3-4; repo/internal/behaviortree/actions_forager.go:609; repo/internal/behaviortree/forager_territory_secret_test.go:40`
- **Verification Hint:** Read repo/internal/behaviortree/actions_forager.go:589-610 and forager_territory_secret_test.go:38-42; grep `\.Command\([a-zA-Z]` in non-test files under repo/internal.
- **Finding:** Fact 14's list of bare-exit senders is incomplete. npcWanderTerritoryNeighbor queues a bare exit key, so the decision 'Every mob step is sent as go <exit>' is false after Task 1. The test that pins the bare text is also missing from Step 4, so Step 5 stays green and hides the missed site.
- **Evidence:** actions_forager.go:600-609 appends exit keys from room.PermanentExitsKnownTo to `candidates` and runs `mob.Command(candidates[util.Rand(len(candidates))])`. forager_territory_secret_test.go:40 fails unless `got[0]` is `north`. Neither file is named in the plan. mobcommands.go:169 looks up mobCommands[cmd] before it tries Go at line 191.
- **Failure Scenario:** A forager's territory includes a room reached by an exit named like a mob command, such as `portal`. The roam picks it and queues the bare word. TryCommand runs the mob's own `portal` command and the forager does not move. This is the fact 13 bug, left open after the commit that claims to fix it.
- **Impact:** The plan's stated invariant is broken at one live production site. The player-visible effect is latent: the plan counts one clashing room exit in the world (468 to 5215), and no reviewer showed that it lies in a forager's territory.
- **Recommendation:** Add actions_forager.go:609 to Task 1 Step 3 as `mob.Command(mobs.GoCommand(candidates[util.Rand(len(candidates))]))`. Add forager_territory_secret_test.go:40 to Step 4, expecting `go north`. Correct fact 14 and the file table.
- **Source Findings:** `F-001 (hostile-generalist), F-002 (intent-requirements), F-003 (ruleset-compliance), F-013 (intent-requirements)`
- **Adjudication Rationale:** Confirmed by reading both files and by a grep of every staged non-test Command call; this is the only missed bare-exit sender in the staged code. All challengers agreed the four items are one defect. Severity is held at medium because no shipped trigger was shown. F-003's point about hand-built `go ` sites is covered by the F-009 item.

### A-002: An NPC party member stepped with its leader keeps a stale leader route and can walk back
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `state-coupling`
- **Location:** `Plan Task 2 Step 3, Task 3 Steps 1 and 3 (RouteToLeader); repo/internal/follow/step.go:192-197; repo/internal/hooks/NewRound_IdleMobs.go:203-217`
- **Verification Hint:** Compare repo/internal/follow/step.go:192-198 with repo/internal/hooks/NewRound_IdleMobs.go:195-218. Then seed a party member with a Path, walk its leader out of the shared room, pump, and call advanceMobPath.
- **Finding:** The plan gives NPC party members both an engine step and an engine route (RouteToLeader), but guards only one order: no route on top of a pending step. In the other order, stepFollower clears a route only when the mob has a `tracks` record, and RouteToLeader keeps none. A member stepped during a leader-route keeps that route, and the path walker re-paths it to the old target. No planned test covers this.
- **Evidence:** step.go:192-197 clears Path only under `tracks[f.Who]`, with the comment 'or the path walker would turn it back toward the owner's old room'. advanceMobPath (lines 203-217) re-queues the old waypoints, or `pathto home`, when Current()'s room is not the mob's room, and returns true, so MobIdle does not fire. Plan Task 2 changes only stepFollower's doc comment. No Task 2 or 3 test sets a Path on a party member.
- **Failure Scenario:** A caravan guard left behind by a fight is walking `pathto found R`. The caravan doubles back, and the leader enters and leaves the guard's room. The engine steps the guard along with its route intact. On the next idle pass the walker sees a room mismatch and re-paths the guard to R, away from the leader. party_follow_leader does not poll again until that route ends.
- **Impact:** A straggler that has just rejoined its leader can walk away again and lag further behind. This is reachable in the shipped caravan; frequency unknown. The deleted pull had the same weakness, so it is a carried-over defect and not a new regression. No data is lost.
- **Recommendation:** In stepFollower, clear a KindNPCParty member's Path only when the route is a leader route. Do not clear for the whole kind, because that would erase patrol, schedule and help-call routes. m.Path.FoundOnly() separates leader routes from the plain `pathto` help and flee routes; add a patrol exclusion, or record route ownership for an exact test. Add two tests that run advanceMobPath after the step: a leader route is dropped, and a patrol or help route is kept.
- **Source Findings:** `F-005 (architecture-anti-sprawl), F-006 (hostile-generalist), F-007 (ruleset-compliance), F-008 (test-integrity)`
- **Adjudication Rationale:** The code path is confirmed in staged source, and all reviewers agreed the four items share one cause. The challenges to the unconditional clear in F-006, F-007 and F-008 are upheld: actions_party.go:263-272 leaves patrol movement to the patrol layer, and lines 208 and 341 give party members other routes. F-005's PatrolId test is also incomplete, because NewRound_IdleMobs.go:131-138 reads active_patrol_id first.

### A-003: The owner's pack-fight question has no gate, and the option B undo list is incomplete
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `plan-consistency`
- **Location:** `Plan 'Question for the owner' item 1 (line 55); Decisions row 3; Task 4 Step 5; Task 5 Step 1`
- **Verification Hint:** Compare plan line 55 with lines 46, 652, 667 and 675-676, and with spec lines 351 and 745-747.
- **Finding:** The plan asks the owner to choose A or B, but no step waits for the answer. It says B removes `KindPack` from `staysToFight` and one test, while other steps also commit A to the spec, the patch notes and a mutation proof. Spec 1.3 step 6 already states rule A, so B needs an amendment there too.
- **Evidence:** Plan line 55 lists two edits for B. Line 46 (decision), line 652 (mutation proof), line 667 (spec 3.13 exception) and lines 675-676 (patch note) also depend on A. Spec line 351: 'NPC party members and packmates in a fight stay (V32).' Spec line 746: 'Packs move as before'.
- **Failure Scenario:** The owner answers B. The implementer makes the two listed edits and then runs Task 5 as written. The release carries a patch note and a spec line saying fighting pack animals stay, while the code lets them walk off.
- **Impact:** Players would read a false note and the spec would contradict the code, only if B is chosen. If no answer is sought, a player-visible change ships without the ruling the plan asked for. Spec 1.3 step 6 supports A as the default.
- **Recommendation:** Record the owner's answer before Task 4 starts. Extend the option B list with spec 1.3 step 6, the 3.13 sentence, the third patch note, the Decisions row, the Task 4 Step 5 proof and the context doc text.
- **Source Findings:** `F-010 (architecture-anti-sprawl), F-012 (intent-requirements)`
- **Adjudication Rationale:** All the cited lines were confirmed in the plan and spec. The two items are one defect; F-012 adds the missing gate, and the challenges add spec 1.3 step 6.

### A-004: GoCommand is called the one builder, but three sites keep hand-built go strings and fact 14 misnames one
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `duplication`
- **Location:** `Plan Decisions row 1, fact 14, Task 1 Step 3; repo/internal/behaviortree/actions_combat.go:113, actions_mob.go:368, actions_scout.go:218`
- **Verification Hint:** Grep `Command\("go ` in repo/internal/behaviortree and read actions_mob.go:295-370.
- **Finding:** Decisions row 1 says GoCommand is used at all the sites that already wrote `go %s`. Task 1 leaves out actFlee, actMove and actMoveTowardTracked, which still build the string by hand. Fact 14 also credits line 323 to actMove, but that line is in actGoToCallerRoom.
- **Evidence:** A grep shows `mob.Command("go " + dir)` at actions_combat.go:113 and actions_scout.go:218, and `mob.Command("go " + direction)` at actions_mob.go:368. actGoToCallerRoom spans actions_mob.go:295-325, and actMove starts at line 355.
- **Failure Scenario:** A maintainer later changes how GoCommand writes a step, trusting the plan and context doc that call it the one builder. These three sites keep the old text and diverge without any test failing.
- **Impact:** No player-visible effect today, because all three already send the verb. The cost is future drift and an inaccurate statement in the plan and docs.
- **Recommendation:** Add the three sites to Task 1 Step 3 and the file table, and name actGoToCallerRoom in fact 14. Otherwise, narrow the decision to the sites actually converted.
- **Source Findings:** `F-009 (architecture-anti-sprawl)`
- **Adjudication Rationale:** All three sites and the wrong function name were confirmed in source, and every challenger supported the finding. Kept apart from the forager item because these sites have no behavioural defect.

### A-005: Both F4 handoff tests omit the arrive line that the spec requires
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `spec-test-requirement`
- **Location:** `Plan Task 2 Step 1 (TestFollowEngine_AnNPCPartyWalksOneRoomOn) and Task 4 Step 1 (TestFollowEngine_APackWandersOneRoomOn)`
- **Verification Hint:** Compare rules lines 222-224 with plan lines 186-205 and 493-510; the pattern to copy is at repo/internal/usercommands/follow_engine_test.go:1067-1088.
- **Finding:** Spec 1.2 requires each plan's handoff test to show one leave line and one arrive line for every kind it adds. The NPC party and pack tests count only the leave line, and no player stands in room 2 to read an arrival.
- **Evidence:** Spec lines 223-224: 'with one leave and one arrive line'. The planned tests count `Marta</ansi> leaves` and `Grey Wolf</ansi> leaves` in told[1] only. followEngineScene puts all three players in room 1 (follow_engine_test.go:58-60).
- **Failure Scenario:** A later change drops or doubles the arrive line for NPC party members or packmates. Both F4 handoff tests still pass, because neither observes room 2.
- **Impact:** A written acceptance criterion is unmet for both new kinds. This is a coverage gap; no runtime defect was shown.
- **Recommendation:** Move Bobrick (user 2) to room 2 before each walk, and assert one `Marta</ansi> enters` and one `Grey Wolf</ansi> enters` in told[2]. In the pack test, repeat the move inside the loop, since each pass rebuilds the scene.
- **Source Findings:** `F-014 (intent-requirements), F-016 (ruleset-compliance)`
- **Adjudication Rationale:** The requirement, the missing assertion and the scene layout were confirmed in source. Merged as duplicates. Bobrick is the right watcher because told[1] supplies the leave line and user 3 is the fighter's opponent.

### A-006: StepPack's kind check and pending check have no test that fails when they are removed
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `surviving-mutant`
- **Location:** `Plan Task 4 Step 1 (pack_test.go and TestFollowEngine_APackWandersOneRoomOn) and Step 5`
- **Verification Hint:** Trace the alsoParty case through pump in repo/internal/usercommands/follow_engine_test.go:78-102 with the `f.Kind != KindPack` line removed from the plan's pack.go.
- **Finding:** Task 4 states that a follower is listed once and has one pending step, but no planned test fails if StepPack loses either guard. Step 5 accepts the surviving kind-check mutant with a PR note and guesses that the pending check covers it. It does not, because the mate has no pending step when StepPack runs.
- **Evidence:** pump (follow_engine_test.go:81-92) drains RoomChange events and then runs all queued inputs. Without the kind check, the alsoParty mate's go runs beside the alpha's, so it still ends one room on with one leave line. The secret-exit test resets `pending = map[Who]step{}` between its StepPack calls, so the busy guard is never exercised.
- **Failure Scenario:** An implementer omits the kind check. A mate that also follows by party is stepped from wander, put through the pack budget and cost test, and counted in telemetry, contrary to the plan's decision. Or the pending check is omitted, and a second wander queues two steps. The planned suite passes in both cases.
- **Impact:** The code as planned is correct, so nothing is broken today. Two stated rules would be unprotected against later edits, with wrong telemetry or double steps as the result.
- **Recommendation:** Add two cases to pack_test.go. First, put 502 in a party led by 501 with MaxWander 0, and assert that StepPack sends it nothing, does not count it and leaves PackAlphaId at 501. Second, seed `pending` for 502 and assert that nothing is queued. Make Step 5 require both mutations to fail a test.
- **Source Findings:** `F-004 (test-integrity)`
- **Adjudication Rationale:** The trace holds and every reviewer supported it. Lowered from medium because the planned code is correct and the plan discloses the possible survivor. The MaxWander 0 case from the test-integrity challenge is adopted, since the PackAlphaId assertion proves nothing with MaxWander -1.

### A-007: Task 5 leaves spec 1.3 step 8 telling readers to send mobs the bare exit
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `spec-drift`
- **Location:** `Plan Task 5 Step 1; docs/superpowers/specs/2026-12-14-follow-unification-design.md:364-368`
- **Verification Hint:** Read docs/superpowers/specs/2026-12-14-follow-unification-design.md:364-368 beside plan lines 623 and 660-668.
- **Finding:** Task 1 replaces `mob.Command(exit)` with `go <exit>`, and Task 4 makes pack steps count WanderCount. Task 5 amends only spec 3.13, so step 8 keeps the form fact 13 calls a bug and still says only a `follow` mob counts as wandering.
- **Evidence:** Spec lines 366-367: 'Mobs: `mob.Command(exit)`; a `follow` mob follower still counts `WanderCount++` (V4).' The only spec edit in Task 5 is the 3.13 bullet at plan line 667.
- **Failure Scenario:** A later change is checked against spec 1.3 step 8. Someone treats the `go ` prefix as a deviation and restores the bare exit, or copies the old form into a new sender.
- **Impact:** Documentation only, with no runtime effect at ship. Task 1's portal test would catch the regression in dispatchStep, but not at other senders.
- **Recommendation:** Add one dated amendment to spec 1.3 step 8 in Task 5: mobs are sent `go <exit>` through mobs.GoCommand, with the fact 13 reason, and a pack step also counts WanderCount.
- **Source Findings:** `F-011 (architecture-anti-sprawl), F-015 (ruleset-compliance)`
- **Adjudication Rationale:** Confirmed in the spec and plan text. These are exact duplicates; F-015's WanderCount addition is kept.

## Concerns (Investigate)

### A-008: The witness fright step is changed to go <exit> with no test or guard named for it
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `unverified-fix-site`
- **Location:** `Plan Task 1 Steps 3-5; repo/internal/seeders/witness_response.go:99-102`
- **Verification Hint:** In the full repo, run `rg "alarmReaction|DrainQueuedInputsForTest" internal/seeders -g "*_test.go"`.
- **Finding:** Task 1 converts witness_response.go:100, but the plan lists no seeders test for the new text and adds no guard against a bare exit name being sent again. Whether an existing seeders test reads this step is unverified, because no seeders test files are staged.
- **Evidence:** witness_response.go:99-102 ranges over room.Exits and runs `m.Command(exitName)`. Step 4's test list covers only internal/follow, internal/usercommands and internal/hooks. Step 1's new test drives dispatchStep. The staged workspace is truncated at 500 files.
- **Failure Scenario:** The seeders edit is missed or later reverted. A noncombatant witness in Thornwall room 468 picks the `portal` exit and runs the mob `portal` command instead of fleeing, and none of the plan's listed tests fails.
- **Impact:** One of the senders Task 1 sets out to fix could stay broken unnoticed. Shipped reach is narrow, because the plan counts one clashing exit in the world.
- **Recommendation:** Add a seeders test with a single `portal` exit that calls alarmReaction and expects the emote and then `go portal`. A source guard on exit variables passed to mob.Command would also have caught the forager site, but must allow callers that pass whole commands.
- **Source Findings:** `F-017 (test-integrity)`
- **Adjudication Rationale:** The edit site and the plan's test list were confirmed, but the claim that no test covers it is an absence claim over a truncated workspace, so it belongs in Tier 2.

## Observations (Informational)

### A-009: StepPack runs the break-off checks before the fight rule, so a tired fighter loses its pack link
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `rule-ordering`
- **Location:** `Plan Task 4 Step 3 (StepPack, PackmateMayStep), Decisions row 3, TestStepPack_AFightingPackmateStays`
- **Verification Hint:** Read plan lines 46, 559-570 and 597-617 beside repo/internal/mobs/pack_roaming.go:81-104.
- **Finding:** PackmateMayStep clears PackAlphaId before stepFollower applies staysToFight. A fighting packmate that is tired, over budget or at MaxWander 0 therefore leaves the pack. Decisions row 3 states both rules without saying which wins.
- **Evidence:** Plan lines 604-607 call PackmateMayStep before stepFollower, and lines 563-567 zero PackAlphaId on refusal. The fighting test uses a nil canStep and MaxWander -1, so it never meets the overlap. pack_roaming.go:97-102 clears the link anyway once the alpha is in another room.
- **Impact:** Negligible in play. The fighter stays in its room either way, and the next TickPackRoaming pass clears the link once the alpha has left. MovePackFollowers already breaks off tired followers today.
- **Recommendation:** State in Decisions row 3 that the break-off checks win over the fight rule. If the opposite is wanted, skip a fighting packmate before calling PackmateMayStep.
- **Source Findings:** `S3-001 (architecture-anti-sprawl)`
- **Adjudication Rationale:** The ordering is real and was confirmed in the plan text. Placed in Tier 3 because TickPackRoaming removes the same link once the alpha has left, so no lasting harm follows. It had no peer challenge.

## Coverage & Blind-Spot Audit

**Overall Assessment:** The plan's direction matches the spec, and no critical or high defect was found. Two medium items should be fixed before implementation: Task 1 misses the forager's bare exit step, and an NPC party member stepped during a leader route keeps that stale route. The rest are low-severity gaps in tests, docs and plan consistency. All 18 candidates were upheld at some tier after merging. No code was compiled and no test was run, so the task's compile and fail-before/pass-after questions remain open.

### Charter Coverage

| Charter | Status | Notes |
| --- | --- | --- |
| ruleset-compliance | covered | Checked the plan against spec 1.2, 1.3 and 3.13. Found the missed sender, the stale route, the step 8 drift and the missing arrive-line assertion. |
| intent-requirements | partial | Covered the sender inventory, the open owner question and the handoff criterion. Did not report a fact-by-fact check of all 16 facts or a full list of behaviour lost by the two deletions. |
| architecture-anti-sprawl | covered | Covered the single-builder claim, step and route ownership, spec drift, the option B undo list and the StepPack check order. |
| hostile-generalist | partial | Covered the bare-exit sender and the step and route interaction. Reported no compile or signature check of the plan's code blocks. |
| test-integrity | partial | Covered surviving mutants, the missing route test and the witness step. Did not report fail-before and pass-after for each planned test, and no test could be run. |

### Blind Spots

- The workspace was read-only, so no compile, vet, lint, test or mutation run was possible.
- Staging stopped at 500 files and dropped 1489 prioritized files, including seeders tests and later behaviortree files. Callers and tests in unstaged packages could not be checked.
- World data was not staged. The single clashing exit, the caravan stops, the five caravan trees, the path lengths and forager territories rest on the plan's word.
- No reviewer reported checking line order or RoomChange timing between the old synchronous pull and the engine's later step.

### Recommended Follow-ups

- In the full repo, sweep every mob.Command call that passes an exit variable, not only the staged packages, before finalising fact 14.
- Check whether any forager territory includes a room reached by an exit whose name is a mob command, to settle the missed sender's shipped impact.
- Choose an ownership test for leader routes that spares patrol, schedule, help and flee routes, and write both regression cases before Task 3.
- Get the owner's answer on pack animals in a fight before Task 4 starts.
- During implementation, run each new test before and after its change and record both results, since this review could not.

## Dismissed Candidates

_None._
