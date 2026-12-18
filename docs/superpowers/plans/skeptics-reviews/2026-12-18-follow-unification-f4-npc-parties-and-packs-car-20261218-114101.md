# Skeptics' Council Review Report

## Run Metadata
- **Mode:** `car`
- **Target:** `diff:origin/master..HEAD`
- **Provider:** `claude`
- **Charters:** ruleset-compliance, intent-requirements, architecture-anti-sprawl, hostile-generalist, test-integrity, security-abuse
- **Rules:** `docs/superpowers/plans/2026-12-18-follow-unification-f4-npc-parties-and-packs.md`, `docs/superpowers/specs/2026-12-14-follow-unification-design.md`
- **Target Kind:** `code`
- **Scope Tier:** `large`
- **Panel Cap:** 6
- **Matched Signals:** docs/, fallback, idempotent, navigation, secret, shared helpers, specs, telemetry, token
- **Duration:** 6m 28s
- **Completed At:** `2026-12-18T18:41:01Z`
- **Summary:** 1 Findings (Actionable), 2 Concerns (Investigate), 5 Observations (Informational), 0 Dismissed

### Warnings
- stopped staging surrounding repo files: reached max_staged_files cap (500) before repo/internal/behaviortree/portal_stake.go
- staging caps dropped 1469 prioritized file(s) (touched_tests=1469): "internal/behaviortree/portal_stake.go", "internal/behaviortree/portal_stake_test.go", "internal/behaviortree/pure_caster_archetype_integration_test.go", "internal/behaviortree/pure_caster_packmate_hurt_test.go", "internal/behaviortree/references.go" (+1464 more); narrow focus_paths or split the diff

## Panel Snapshot

- **ruleset-compliance** (`covered`): Compared code with the plan and spec. Raised the flee wording mismatch (F-004) and the route documentation error (F-005). Caravan trees were not staged, so F-004 rests partly on plan fact 9.
- **intent-requirements** (`partial`): Raised the patch-note mismatch (F-003) and the unnamed exit change (F-011). Reported nothing on the task's timing question.
- **architecture-anti-sprawl** (`covered`): Examined the split between the engine step and the polling action (F-002) and the exit lookup (F-009). Its suggestion to carry the exit on RoomChange was set aside because the spec already declined it.
- **hostile-generalist** (`partial`): Raised one behaviour regression (F-010). The lock outcome could not be settled because Room.ExitsTo is not staged. No event-ordering or timing result was reported.
- **test-integrity** (`covered`): Raised five test items (F-001, F-006, F-007, F-008, F-012). Absence claims are limited to staged tests, since 1469 prioritized files were dropped.
- **security-abuse** (`partial`): Produced no Stage 2 findings and gave no account of what it checked. It did take part in Stage 3, noting that forwarding a leader's secret exit would spread secret-exit knowledge to followers.

## Unanswered Task Questions

- Timing: what changes now that a member's step is queued from the RoomChange event rather than inside the leader's move? A staged test shows the deferral works in the simple case, but no reviewer reported on event ordering, commands already queued for the member, or a fight starting in between.

## Triage Summary

| ID | Tier | Severity | Confidence | Basis | Title | Location |
| --- | --- | --- | --- | --- | --- | --- |
| A-001 | Finding | low | high | verified_source | New comment and context docs misstate which routes a party step drops | repo/internal/follow/step.go:202-207; repo/internal/follow/context.md:86-88; repo/internal/mobcommands/context.md:271-272; repo/internal/mobcommands/pathto.go:85 |
| A-002 | Concern | low | medium | target_text_only | Patch note says guards stop following a fled leader, but the idle poll still sends them | diff/changes.patch:11-12 (docs/PATCH_NOTES.md); rules/02 lines 747-748 (spec 3.13); repo/internal/behaviortree/actions_party.go:271-293; repo/internal/follow/track.go:80-88 |
| A-003 | Concern | low | medium | target_text_only | NPC party members no longer take the leader's exact exit, and the plan does not say so | repo/internal/follow/step.go:76-79; repo/internal/actions/follow_secret.go:103-126; diff/changes.patch:118-154 (deleted pullMobPartyThrough) |
| A-004 | Observation | low | high | verified_source | Two leftover WanderCount assertions check a function that never writes that field | repo/internal/mobs/pack_roaming_test.go:386-387,439 |
| A-005 | Observation | low | medium | target_text_only | No staged test pins the plain pathto sent by the help and flee-home actions | repo/internal/behaviortree/actions_party_test.go:192-236,466-490; repo/internal/behaviortree/actions_party.go:384-391 |
| A-006 | Observation | low | medium | target_text_only | Pack check order is untested for a packmate that is fighting and also ineligible | repo/internal/follow/pack.go:29-32; repo/internal/follow/pack_test.go:58-68 |
| A-007 | Observation | low | medium | target_text_only | No staged test runs the wander pack trigger with PackRoamingEnabled off | repo/internal/mobcommands/wander.go:130; repo/internal/mobcommands/wander_telemetry_test.go:24; repo/internal/usercommands/follow_npc_groups_test.go:170 |
| A-008 | Observation | low | medium | target_text_only | No staged test asserts that an NPC party step leaves WanderCount alone | repo/internal/usercommands/follow_npc_groups_test.go:90-111,181-200; repo/internal/follow/step.go:193-195 |

## Findings (Actionable)

### A-001: New comment and context docs misstate which routes a party step drops
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `documentation-accuracy`
- **Location:** `repo/internal/follow/step.go:202-207; repo/internal/follow/context.md:86-88; repo/internal/mobcommands/context.md:271-272; repo/internal/mobcommands/pathto.go:85`
- **Verification Hint:** Compare repo/internal/follow/step.go:202-207 with repo/internal/behaviortree/actions_goal.go:140 and repo/internal/follow/track.go:71-74, then read repo/internal/mobcommands/context.md:271-272.
- **Finding:** The step.go comment and follow/context.md say a party member's found-only route is its way back to the leader and that all its other routes are kept. The code drops any found-only route, and goal-planner errands are found-only too. Several older descriptions still call `pathto found` only a planner's errand, though the follow engine now sends it for NPC party members.
- **Evidence:** step.go:203-204 says 'Its other routes are plain `pathto` and stay', then clears on `f.Kind == KindNPCParty && m.Path.FoundOnly()`. actions_goal.go:140 returns `mobs.PathtoCommand(true, ...)`, so planner errands satisfy that test. The plan's decision row says 'a planner's errand dropped with it is planned again', a caveat missing from the code and docs. mobcommands/context.md:271-272 names only `behaviortree.RunGoalPlanner` as the sender, while track.go:73 (aimRoute) sends the same command.
- **Failure Scenario:** A maintainer gives a party member a planner errand, relying on the comment that other routes stay. When the leader walks out of the shared room, stepFollower clears that errand, which the docs say does not happen.
- **Impact:** Documentation only. The runtime behaviour matches an approved plan decision, and the plan expects the errand to be planned again.
- **Recommendation:** Reword the comment and follow/context.md: any found-only route is dropped, including a planner's errand, which is planned again; plain `pathto` routes are kept. Name internal/follow as a sender of `pathto found` in mobcommands/context.md and the pathto.go comment.
- **Source Findings:** `F-005 (ruleset-compliance)`
- **Adjudication Rationale:** Upheld in Tier 1. All the contradicting lines are staged and were read directly, and every Stage 3 challenge on it supported or extended it. The extra stale comment in pathto.go was confirmed by search. Severity stays low because behaviour is as approved.

## Concerns (Investigate)

### A-002: Patch note says guards stop following a fled leader, but the idle poll still sends them
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `docs-vs-behaviour`
- **Location:** `diff/changes.patch:11-12 (docs/PATCH_NOTES.md); rules/02 lines 747-748 (spec 3.13); repo/internal/behaviortree/actions_party.go:271-293; repo/internal/follow/track.go:80-88`
- **Verification Hint:** Read repo/internal/behaviortree/actions_party.go:271-293 and repo/internal/follow/track.go:80-88. Then check the caravan trees under _datafiles/world/dogmud/behaviors/{thornwall_city,north_road}/ (not staged) for any condition that skips party_follow_leader after a flee.
- **Finding:** F4 removed only the immediate pull on a flee. party_follow_leader still routes an idle member to its leader's room without asking how the leader left. The patch note ('bandits or guards') and spec 3.13 therefore claim too much for the caravan parties that poll this action.
- **Evidence:** The patch note reads: 'When the leader of a group of bandits or guards flees, the rest no longer run after it.' actPartyFollowLeader checks PatrolId, the party, the leader's room and same-room, then calls follow.RouteToLeader. RouteToLeader checks only for nil and a pending step before queuing `pathto found <room>`. NewRound_IdleMobs.go:169-173 queues MobIdle for a mob with no path. Plan fact 9 says five caravan trees use the action under mob_idle and the bandit trees never do. TestFollowEngine_AnNPCPartyDoesNotFollowAFlee only pumps the queue and never runs the idle tree.
- **Failure Scenario:** A caravan leader flees from room A to room B. A guard in A that is not fighting, not targeted and not on patrol gets no engine step. On its next idle round its tree runs party_follow_leader, which queues `pathto found B`, and the guard walks after the leader.
- **Impact:** A player-facing note is wrong for caravan guards and correct for bandits. This is not a runtime regression: the poll predates F4 and the spec keeps it as the caravan's way to regroup. Frequency unknown.
- **Recommendation:** Narrow the patch note and spec 3.13, for example: members are no longer pulled along at once, and caravan guards walk back to their leader once idle. Do not add a flee check to RouteToLeader without an owner ruling, since it could leave guards separated.
- **Source Findings:** `F-002 (architecture-anti-sprawl), F-003 (intent-requirements), F-004 (ruleset-compliance)`
- **Adjudication Rationale:** Merged as one root cause. The code path and wording were verified, but whether guards reach the action ungated after a flee depends on unstaged behaviour trees, so it sits in Tier 2. Lowered to low because only wording is wrong. F-003's quoted owner ruling ('at once or later') is discounted: it belongs to spec 1.5a, which excludes NPC parties.

### A-003: NPC party members no longer take the leader's exact exit, and the plan does not say so
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `unnamed behaviour change`
- **Location:** `repo/internal/follow/step.go:76-79; repo/internal/actions/follow_secret.go:103-126; diff/changes.patch:118-154 (deleted pullMobPartyThrough)`
- **Verification Hint:** Compare diff/changes.patch:154 with repo/internal/follow/step.go:78. Read Room.ExitsTo in internal/rooms/known_exits.go (not staged) for lock handling, and scan the world room files for two exits sharing one roomid.
- **Finding:** The deleted pull re-sent the exit name the leader used. The engine now looks an exit up from the destination room. Where two exits of a room lead to the same place, a member can be sent through a different exit from its leader. The F4 plan's facts and decisions tables do not name this loss. Packs are unaffected, since StepPack receives the wander's own exit.
- **Evidence:** The old code ran `memberMob.Command(exitName)` with RelocateMob's argument. The new code runs `exitName = actions.FollowExitTo(fromRoom, moverChar, evt.ToRoomId)`, whose comment says 'The move does not name its exit' and ranks plain, then temporary, then secret exits, A to Z within each. FollowExitTo itself has no lock check, and mob Go refuses a locked exit (mobcommands/go.go:97-108). Spec line 1004 chooses FollowExitTo for party steps as 'One exit rule' but does not mention NPC parties losing the leader's exit.
- **Failure Scenario:** A room has a locked exit that sorts first and an open one, both plain and leading to the same room. The leader walks the open one. Unless Room.ExitsTo filters locks, FollowExitTo returns the locked exit, and each member tries it, prints the locked line and stays behind.
- **Impact:** Theoretical until a room with parallel exits is found on an NPC party route; frequency unknown. Caravan members could regroup by polling. Bandit parties, which do not use that action per plan fact 9, could stay split. With both exits unlocked, only the leave line differs.
- **Recommendation:** Add a row to the plan's decisions table saying NPC parties inherit the one exit rule, and check party routes for parallel exits. Add no code unless such a room exists. Carrying the exit on RoomChange is the alternative the spec already declined.
- **Source Findings:** `F-009 (architecture-anti-sprawl), F-010 (hostile-generalist), F-011 (intent-requirements)`
- **Adjudication Rationale:** Merged as one root cause. The substitution and the plan's silence were verified, and the task asks for exactly this kind of unnamed loss. The stranding outcome depends on unstaged Room.ExitsTo and world data, so it is Tier 2 and low. Stage 3 correctly showed that F-009's main fix reopens a recorded spec decision, so that fix is not adopted.

## Observations (Informational)

### A-004: Two leftover WanderCount assertions check a function that never writes that field
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `low-value assertion`
- **Location:** `repo/internal/mobs/pack_roaming_test.go:386-387,439`
- **Verification Hint:** Search WanderCount in repo/internal/mobs/pack_roaming.go and repo/internal/follow/step.go, then compare pack_roaming_test.go:386 and :439 with pack_test.go:52.
- **Finding:** Two assertions carried over from the MovePackFollowers tests read WanderCount after calling PackmateMayStep. The increment now lives in follow/step.go, so these lines say little and their messages claim more than they check.
- **Evidence:** Both fixtures start at WanderCount 0 and assert 0 after a refusal. The staged search finds the pack increment only at step.go:194; pack_roaming.go only reads the count, at line 270. pack_test.go:52 already asserts zero WanderCount for refused packmates after a real StepPack call.
- **Failure Scenario:** A future edit moves the increment ahead of the eligibility check in StepPack. These two assertions still pass despite messages such as 'a step never taken is not counted'; only pack_test.go:52 would catch it.
- **Impact:** No behaviour is at risk. A reader may be misled about where the rule is tested.
- **Recommendation:** Delete both assertions and rely on pack_test.go:52, or reword their messages to say only that the predicate has no side effect on the count.
- **Source Findings:** `F-007 (test-integrity)`
- **Adjudication Rationale:** Kept as an optional tidy-up. The Stage 3 challenge is right that 'can no longer fail' is too strong, since they would catch an increment added to PackmateMayStep itself. The narrower claim that they add little and are mislabelled holds.

### A-005: No staged test pins the plain pathto sent by the help and flee-home actions
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `test-gap`
- **Location:** `repo/internal/behaviortree/actions_party_test.go:192-236,466-490; repo/internal/behaviortree/actions_party.go:384-391`
- **Verification Hint:** Search `DrainQueuedInputsForTest|pathto` in repo/internal/behaviortree/actions_party_test.go; matches are only at lines 367-373. Staging stopped at 500 files, so search the full repo's tests too.
- **Finding:** The new route-dropping rule depends on party_respond_to_help and party_flee_to_room sending a plain `pathto`, but no staged test asserts the command either one queues.
- **Evidence:** In actions_party_test.go the only queue assertion is line 373 (`pathto found 57`), for party_follow_leader. The help and flee-to-room tests cover only failure cases. follow_npc_groups_test.go:121 sets foundOnly by hand, so it tests how the flag is used, not what the senders produce. Both actions share moveMobTowardRoom, whose command is at actions_party.go:389.
- **Failure Scenario:** A future edit switches moveMobTowardRoom to a found-only route. The staged tests still pass, but a member heading to a help call loses its route when its leader walks out of the same room.
- **Impact:** Regression protection only. The shipped command is correct and matches the plan's decision.
- **Recommendation:** Add one success-path test through either action asserting the queued command is exactly `pathto <room>`. One test covers the shared helper.
- **Source Findings:** `F-001 (test-integrity)`
- **Adjudication Rationale:** Upheld but lowered from medium. Four of the five reviewers who addressed it favoured low outright and the other rated it nearer low. Shipped behaviour is correct, so there is no present failure path. Confidence is capped because unstaged tests may cover it.

### A-006: Pack check order is untested for a packmate that is fighting and also ineligible
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `test-gap`
- **Location:** `repo/internal/follow/pack.go:29-32; repo/internal/follow/pack_test.go:58-68`
- **Verification Hint:** In repo/internal/follow/pack.go add a staysToFight check before line 29 and run `go test ./internal/follow/ -run StepPack`.
- **Finding:** The plan records that the budget, MaxWander 0 and stamina checks come before the fight check. No StepPack test combines a fight with an ineligible packmate, so swapping the order would not be noticed by the staged pack tests.
- **Evidence:** pack.go:29 calls PackmateMayStep before stepFollower reaches staysToFight at step.go:183. TestStepPack_AFightingPackmateStays uses only mob 502, which has MaxWander -1 and a nil canStep. The refusal cases use mobs 503 and 504, neither fighting.
- **Failure Scenario:** A future edit tests the fight first. A fighting packmate with MaxWander 0 then keeps its pack link, against the plan, and the staged pack tests still pass.
- **Impact:** Small. The packmate stays put either way and only its PackAlphaId differs. The shipped order is right.
- **Recommendation:** Extend the existing test: set m.MaxWander = 0, call StepPack again, and assert that nothing is queued for 502 and its PackAlphaId is 0.
- **Source Findings:** `F-006 (test-integrity)`
- **Adjudication Rationale:** Confirmed by reading pack.go and pack_test.go, with support from two reviewers. It protects against a future change only, so it is Tier 3. Confidence is capped because the absence claim is made over truncated staging.

### A-007: No staged test runs the wander pack trigger with PackRoamingEnabled off
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `test-gap`
- **Location:** `repo/internal/mobcommands/wander.go:130; repo/internal/mobcommands/wander_telemetry_test.go:24; repo/internal/usercommands/follow_npc_groups_test.go:170`
- **Verification Hint:** Search PackRoamingEnabled across all *_test.go in the full repo, then remove the check at repo/internal/mobcommands/wander.go:130 and run `go test ./internal/mobcommands/ ./internal/usercommands/`.
- **Finding:** The setting is checked only at the call in wander.go, and StepPack does not check it. Both staged tests that touch the setting turn it on, so removing the check would go unnoticed there.
- **Evidence:** wander.go:130 is `if mob.IsPackAlpha && mobs.PackRoamingEnabled()`. A search of staged Go tests finds PackRoamingEnabled only at wander_telemetry_test.go:24 and follow_npc_groups_test.go:170, both set to true. pack.go contains no configuration check.
- **Failure Scenario:** A future edit drops the setting from the condition. An operator turns pack roaming off while pack links are still in memory, and packmates still follow each wander.
- **Impact:** Regression protection only; the shipped check is present and correct.
- **Recommendation:** Add a disabled case to TestWanderTelemetry_PackFollowersCountWhenTheyMove, expecting one move and nothing queued for the follower.
- **Source Findings:** `F-012 (test-integrity)`
- **Adjudication Rationale:** The staged search confirms it and two reviewers supported it. It is grouped with the other test gaps in Tier 3 because the shipped code is correct and only a future edit could fail. Confidence is capped because unstaged tests may cover it.

### A-008: No staged test asserts that an NPC party step leaves WanderCount alone
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `test-gap`
- **Location:** `repo/internal/usercommands/follow_npc_groups_test.go:90-111,181-200; repo/internal/follow/step.go:193-195`
- **Verification Hint:** Add KindNPCParty to the condition at repo/internal/follow/step.go:193 and run `go test ./internal/usercommands/ ./internal/follow/`.
- **Finding:** The plan says a mob stepped by party does not spend pack wander budget. No staged test reads WanderCount after a party step.
- **Evidence:** step.go:193 increments only for KindFollow or KindPack. A search of staged Go files finds no WanderCount in follow_npc_groups_test.go. pack_test.go:73-87 describes the budget as untouched but checks only the queue and PackAlphaId, and never runs the party step.
- **Failure Scenario:** A future edit widens the condition to KindNPCParty. The staged F4 tests pass, but a member with a finite MaxWander goes over budget while walking with its leader, and MobIdle_HandleIdleMobs.go:314 treats it as due home.
- **Impact:** Regression protection only; the shipped condition is correct. How many party members have a finite MaxWander was not counted.
- **Recommendation:** Add a zero WanderCount assertion for guard in AnNPCPartyWalksOneRoomOn and for mate in the alsoParty=true case of APackWandersOneRoomOn.
- **Source Findings:** `F-008 (test-integrity)`
- **Adjudication Rationale:** Confirmed by search and by reading both tests, with support from three reviewers. There is no current defect, so it is Tier 3. Confidence is capped because staging is truncated.

## Coverage & Blind-Spot Audit

**Overall Assessment:** No finding shows a confirmed runtime defect in the F4 build. Twelve candidates reduce to eight items, all low severity: one verified documentation error, one patch note that is too broad for caravan guards, one behaviour change the plan does not name (the leader's exact exit), and five test or tidy-up notes. The move from the in-move pull to the RoomChange step is covered by a staged test, but no reviewer reported an analysis of what else can happen in that gap. Nothing was compiled or run.

### Charter Coverage

| Charter | Status | Notes |
| --- | --- | --- |
| ruleset-compliance | covered | Compared code with the plan and spec. Raised the flee wording mismatch (F-004) and the route documentation error (F-005). Caravan trees were not staged, so F-004 rests partly on plan fact 9. |
| intent-requirements | partial | Raised the patch-note mismatch (F-003) and the unnamed exit change (F-011). Reported nothing on the task's timing question. |
| architecture-anti-sprawl | covered | Examined the split between the engine step and the polling action (F-002) and the exit lookup (F-009). Its suggestion to carry the exit on RoomChange was set aside because the spec already declined it. |
| hostile-generalist | partial | Raised one behaviour regression (F-010). The lock outcome could not be settled because Room.ExitsTo is not staged. No event-ordering or timing result was reported. |
| test-integrity | covered | Raised five test items (F-001, F-006, F-007, F-008, F-012). Absence claims are limited to staged tests, since 1469 prioritized files were dropped. |
| security-abuse | partial | Produced no Stage 2 findings and gave no account of what it checked. It did take part in Stage 3, noting that forwarding a leader's secret exit would spread secret-exit knowledge to followers. |

### Blind Spots

- Staging stopped at 500 files and dropped 1469 prioritized files, so claims that no test covers something may be wrong for the full repo.
- The caravan and bandit behaviour trees and the world room files were not staged. The flee polling and parallel-exit items could not be confirmed in live data.
- internal/rooms/known_exits.go (Room.ExitsTo) was not staged, so whether locked exits are filtered or ranked is unknown.
- No tests, builds or mutations were run; every conclusion comes from reading source.
- No Stage 3 reviewer raised new findings, and no Stage 2 or Stage 3 timeouts were reported.

### Recommended Follow-ups

- Correct the patch note and spec 3.13 wording for caravan guards before release.
- Add a plan decision row for the exit lookup, and scan the room files for two exits sharing one destination on NPC party routes.
- Trace what can run between a leader's RelocateMob and the RoomChange handler, including a member's own queued commands and a fight starting in that gap.
- Correct the found-only route wording in step.go, follow/context.md, mobcommands/context.md and pathto.go.
- Run the suggested mutations for the test gaps against the full repository.

## Dismissed Candidates

_None._
