# Skeptics' Council Review Report

## Run Metadata
- **Mode:** `car`
- **Target:** `C:\Users\Calabe Davis\workspace\DOGMud\docs\superpowers\plans\2026-12-16-follow-unification-f3b-followers-setting.md`
- **Provider:** `claude`
- **Charters:** ruleset-compliance, intent-requirements, architecture-anti-sprawl, hostile-generalist, test-integrity
- **Rules:** `docs/superpowers/specs/2026-12-14-follow-unification-design.md`
- **Target Kind:** `spec`
- **Scope Tier:** `standard`
- **Panel Cap:** 6
- **Matched Signals:** layout, migration, policy, specs
- **Duration:** 10m 41s
- **Completed At:** `2026-12-16T21:36:12Z`
- **Summary:** 9 Findings (Actionable), 3 Concerns (Investigate), 3 Observations (Informational), 0 Dismissed

### Warnings
- stopped staging surrounding repo files: reached max_staged_files cap (500) before repo/_datafiles/world/dogmud/templates/help/conviction-surge.template
- target-cited path seeding hit cap (raw_limit=4096, matched_limit=200); some cited files were not prioritized

## Unanswered Task Questions

- Were all facts-table rows B1-B36 checked mechanically? Only B9, B19, B25 and B34 were reported on.
- Does the plan correctly implement the answer 11 flee exemption while Followers is off? No reviewer examined it.
- Does the plan's 1.5a one-room catch-up drop at off match the spec beyond the DropsAOneRoomCatchUp test? Not explicitly verified.

## Triage Summary

| ID | Tier | Severity | Confidence | Basis | Title | Location |
| --- | --- | --- | --- | --- | --- | --- |
| A-001 | Finding | high | high | verified_source | Followers off does not stop a stale queued catch-up route; gated startTrack disables the only recovery | targets/01-2026-12-16-follow-unification-f3b-followers-setting.md:450-463 (test), :547 (startTrack gate), :236-238 (FollowersSet at off); repo/internal/follow/track.go:50-81, 187-214 |
| A-002 | Finding | medium | high | verified_source | Dedup test is vacuous: party join before `follow` means no follow link is ever created | targets/01-2026-12-16-follow-unification-f3b-followers-setting.md:405-411 and Task 2 Step 6 (:558) |
| A-003 | Finding | medium | high | verified_source | V67 party-line tests miss on→off and no-change cells at promote, leader leave and kick | targets/01-2026-12-16-follow-unification-f3b-followers-setting.md:693-750 (Task 4 Step 2) |
| A-004 | Finding | medium | medium | verified_source | keepCatchUp off-gate has no behavioural test; guard checks only that a followersOff call is present | targets/01-2026-12-16-follow-unification-f3b-followers-setting.md:552-554, :558, :811 |
| A-005 | Finding | low | high | verified_source | FollowersSet sends notices to other players on CategorySystem, against rule N1 | targets/01-2026-12-16-follow-unification-f3b-followers-setting.md:261-269, :291 |
| A-006 | Finding | low | high | verified_source | Test sketches do not compile: StartTrackForTest takes a Who; stripAnsiForTest does not exist | targets/01-2026-12-16-follow-unification-f3b-followers-setting.md:453, :151, :155, :528 |
| A-007 | Finding | low | medium | verified_source | Facts table citation drift: B9, B19 and B25 cite wrong lines | targets/01-2026-12-16-follow-unification-f3b-followers-setting.md:31 (B9), :41 (B19), :47 (B25) |
| A-008 | Finding | low | medium | verified_source | No test that an existing mob `follow` follower stays put while Followers is off | targets/01-2026-12-16-follow-unification-f3b-followers-setting.md:376-434, :590-604 |
| A-009 | Finding | low | medium | verified_source | Gate guard does not pin followersOff→FollowersAreOff or the FollowUser/FollowMob refusals required by spec 4.3 | targets/01-2026-12-16-follow-unification-f3b-followers-setting.md:811-813 |
| A-010 | Concern | medium | medium | verified_source | A promotion to an off leader leaves the old leader with no line, unlike a joiner | targets/01-2026-12-16-follow-unification-f3b-followers-setting.md:75, :663-670 |
| A-011 | Concern | low | medium | verified_source | Five hand-placed PartyWalkChanged call sites have no guard; heir-selection rules already differ | targets/01-2026-12-16-follow-unification-f3b-followers-setting.md:756-761, Task 5 |
| A-012 | Concern | low | low | target_text_only | Possible test-order leak: FollowersOff set on fixture users 1 and 2 without cleanup | targets/01-2026-12-16-follow-unification-f3b-followers-setting.md Task 1 Step 1 and Tasks 2-4; repo/internal/usercommands/follow_engine_test.go:42,55 |
| A-013 | Observation | low | medium | verified_source | hasLiveCompanion repeats the live-companion loop already copied three times in track.go | targets/01-2026-12-16-follow-unification-f3b-followers-setting.md:279-288; repo/internal/follow/track.go:227-231, 266-270, 324-327 |
| A-014 | Observation | low | medium | verified_source | The sweepTracks and tryCatchUp off checks are defence in depth and should be labelled as such | targets/01-2026-12-16-follow-unification-f3b-followers-setting.md:546-554, :558, :811 |
| A-015 | Observation | low | medium | verified_source | PartyWalkChanged mixes join and leader-change events through a 0 sentinel | targets/01-2026-12-16-follow-unification-f3b-followers-setting.md:647-671, :757 |

## Findings (Actionable)

### A-001: Followers off does not stop a stale queued catch-up route; gated startTrack disables the only recovery
- **Severity:** `high` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `incomplete gate / spec-compliance`
- **Location:** `targets/01-2026-12-16-follow-unification-f3b-followers-setting.md:450-463 (test), :547 (startTrack gate), :236-238 (FollowersSet at off); repo/internal/follow/track.go:50-81, 187-214`
- **Verification Hint:** Read repo/internal/follow/track.go:50-81 and :187-214, and repo/internal/hooks/companion_follow_test.go:1789-1826. Then run TestFollowersOff_CompanionsStayAndTheirCatchUpEnds with only the Task 2 gates in place.
- **Finding:** FollowersSet ends records with endTracksOf, which clears m.Path only. A pathto that startTrack queued (or an exit advanceMobPath queued) is still in the mob's input queue and runs after the off, setting a fresh route that the path walker follows with no record. The engine's only recovery for such stale routes is companionWalkedOff → startTrack, whose m.Path.Clear() runs after the guard. The plan puts followersOff(owner) in startTrack's first-line return, so the recovery neither clears nor re-aims. Spec 1.3 step 4 lists the catch-up's 'advance' as a consumer, and the plan gates no advance step. Two more things matter for the fix. (1) companionWalkedOff fires only after a step has landed, and it returns early when the step lands in the owner's room. So clearing the path there, or in a gated startTrack, still lets one stale step happen. A companion one room away still arrives beside its owner. (2) The plan's own TestFollowersOff_CompanionsStayAndTheirCatchUpEnds calls StartTrackForTest without pumping, so it exercises exactly this case, and requireWolfOnlyIn(t, wolf, 3) would fail against the planned gates.
- **Evidence:** track.go:67-68 `m.Path.Clear(); m.Command(mobs.PathtoCommand(...))`. track.go:73-81 endTrack only clears m.Path. track.go:190-193: companionWalkedOff 'covers the queued inputs nothing can cancel: a route search startTrack queued, or an exit advanceMobPath queued'. track.go:210 returns early if the companion landed in the owner's room. Target :547 gates startTrack on its first line, before :67. Target :453 calls StartTrackForTest without a pump before ownerSetsFollowers. Reviewers cite staged hooks/companion_follow_test.go:1789-1826, which shows a stale pathto setting a route after the record ended and a queued exit walking the Wolf.
- **Failure Scenario:** The owner walks while Followers is on, and a companion two rooms away gets a queued pathto. In the same tick the owner types `set followers off`. endTracksOf clears the path, then the queued pathto sets a new route and advanceMobPath walks the companion back to the owner, against section 2 'any catch-up stops'. The plan's TestFollowersOff_CompanionsStayAndTheirCatchUpEnds fails, or an implementer adds a pump before the off to make it pass and hides the leak.
- **Impact:** Reachable in play inside a timing window (frequency unknown): a companion arrives beside an owner who has turned Followers off. The planned red/green cycle also breaks for a reason the plan never mentions.
- **Recommendation:** Stop the stale route before its first step. Have the pathto handler or advanceMobPath refuse to set or advance a route for a charmed companion whose owner has followersOff (or which has no record). Alternatively, drop the queued pathto at off if a seam exists. Add that function to the Task 5 gate list as the spec's 'advance' consumer. Keep the planned test unpumped, and add a case where an exit is already queued and one where the companion is one room from the owner.
- **Source Findings:** `F-001 (hostile-generalist), F-009 (intent-requirements), F-011 (ruleset-compliance), F-012 (test-integrity)`
- **Adjudication Rationale:** Four reviewers found the same root cause and every Stage 3 charter supported it. I confirmed track.go:50-81 and :187-214 and target :453/:547 directly. The staged hooks test proves the stale-route behaviour, so the evidence basis is raised to verified_source. The test-integrity point that a post-landing clear still allows one step is adopted in the recommendation.

### A-002: Dedup test is vacuous: party join before `follow` means no follow link is ever created
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `vacuous test / false mutation proof`
- **Location:** `targets/01-2026-12-16-follow-unification-f3b-followers-setting.md:405-411 and Task 2 Step 6 (:558)`
- **Verification Hint:** repo/internal/follow/follow.go:26-35 and :306-327. Target :405-411. Delete the told check and run the test; it still passes.
- **Finding:** TestFollowersOff_AFollowerInTheLeadersPartyReadsOneLine calls joinParty(t,1,2) and then startFollowing(t, bob, "aliceia"). alreadyFollows returns true for a party member following the party leader, so FollowUser replies "You're already following" and never calls startFollow. Bob is never in getFollowers(alice), so the count==1 assertion holds whether or not the told dedup exists. The Step 6 mutation proof 'remove the told check' cannot fail.
- **Evidence:** follow.go:26-35 alreadyFollows: `p.IsLeader(target.UserId) && !p.IsLeader(source.UserId)` returns true. follow.go:319 sends "You're already following" before startFollow. Target :406-410 joins the party first. Reviewers cite follow_engine_test.go:263-269, which works around this with StartFollowForTest.
- **Failure Scenario:** An implementer drops `told[w.UserId]`. A real follower-and-member (someone who followed and then joined) reads both lines, and this test still passes.
- **Impact:** The 'one reader, one line' decision has no working test and the mutation proof records a false pass. Shipped code is correct only if the sketch is copied faithfully (target :263 contains the dedup).
- **Recommendation:** Create the follow link with follow.StartFollowForTest(follow.Who{UserId: 1}, follow.Who{UserId: 2}) after joinParty, or follow before joining. Assert the precondition, that Bob is a KindFollow follower of Alice, before setting off.
- **Source Findings:** `F-002 (test-integrity), F-003 (intent-requirements), F-005 (ruleset-compliance)`
- **Adjudication Rationale:** I verified alreadyFollows and the test body directly. Severity is medium, not F-002's high, following the Stage 3 challenges: the sketch implements the dedup, so this is a test gap rather than a shipped bug.

### A-003: V67 party-line tests miss on→off and no-change cells at promote, leader leave and kick
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `spec test coverage`
- **Location:** `targets/01-2026-12-16-follow-unification-f3b-followers-setting.md:693-750 (Task 4 Step 2)`
- **Verification Hint:** Grep 'FollowersOffPartyLine' in the target. Compare :693-750 with docs/superpowers/specs/2026-12-14-follow-unification-design.md:857-860.
- **Finding:** Spec 4.2 F3 asks for one test per V67 site, each with the leader's setting on and off, plus a no-line case. The plan tests leader `party leave` and self-kick only with an off old leader. Promote is tested only for off→on and off→off. No leader-change test asserts FollowersOffPartyLine: only the join test does. So an on→off leader change, where members newly stay put, is never checked.
- **Evidence:** Grep of the target: FollowersOffPartyLine is asserted only at :381 and :699 (join), and FollowersOnPartyLine at :715, :733 and :741. Spec rules/01-...design.md:857-860 says 'one test per site of V67, each with the leader's setting on and off and no line when walking does not change'.
- **Failure Scenario:** PartyWalkChanged sends partyLine(!newOff), hardcodes the on line, or the promote site passes the old and new leader ids in the wrong order. Every planned test passes, and members whose new leader has Followers off are never told they will stay put.
- **Impact:** Reachable via `party promote` or a leader leaving to an off heir: members silently stop walking with no line.
- **Recommendation:** Write one table-driven test over site (promote, leader leave, self-kick, kick, logout) × old setting × new setting. It asserts the off line, the on line, or no line for members other than the two leaders.
- **Source Findings:** `F-004 (intent-requirements), F-006 (ruleset-compliance), F-007 (test-integrity)`
- **Adjudication Rationale:** Three reviewers reported the same gap and Stage 3 merged them. I confirmed by grep that the off line is asserted only in the join and set tests.

### A-004: keepCatchUp off-gate has no behavioural test; guard checks only that a followersOff call is present
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `untested failure mode`
- **Location:** `targets/01-2026-12-16-follow-unification-f3b-followers-setting.md:552-554, :558, :811`
- **Verification Hint:** After implementation, delete the keepCatchUp followersOff gate and run `go test ./internal/usercommands/ ./internal/hooks/ -run TestFollowersO`.
- **Finding:** No planned test dispatches a step, sets off, and then has the step refused. That is the one reachable path into keepCatchUp after off. Deleting the keepCatchUp gate, or gating on the follower's Who instead of the leader's, passes every planned test. The Task 5 AST guard checks only that a followersOff(...) call exists, not what it is called on.
- **Evidence:** The mutation list at :558 names no test for the keepCatchUp or tryCatchUp gate. The plan's decision row says a step already dispatched when off is set still lands. Reviewers cite step.go:217-233 (StepRefused → keepCatchUp) and catchup.go:57-67.
- **Failure Scenario:** Bob's step is pending when Alice sets off. The step is refused (stamina), and keepCatchUp writes a record because its gate is missing or asks about the wrong Who. On the next sweep, tryCatchUp walks Bob after Alice, and no test fails.
- **Impact:** A reachable but narrow timing window. The paused-follower invariant can regress silently.
- **Recommendation:** Add one behaviour test: a pending step is dispatched, off is set, the step is refused, stamina is restored, and Bob stays with HasCatchUpForTest false. Test behaviour rather than extending the AST check to arguments.
- **Source Findings:** `F-013 (test-integrity)`
- **Adjudication Rationale:** The architecture reviewer extended this: keepCatchUp is reachable and worth testing, while tryCatchUp is mostly defensive. The narrowed recommendation is upheld.

### A-005: FollowersSet sends notices to other players on CategorySystem, against rule N1
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `messaging rule`
- **Location:** `targets/01-2026-12-16-follow-unification-f3b-followers-setting.md:261-269, :291`
- **Verification Hint:** Target :267 and :291. repo/internal/guards/system_recipient_guard_test.go:13-20, :134-142. repo/internal/follow/follow.go:334-338.
- **Finding:** The FollowersSet sketch loops over the leader's followers and sends each one a line with f.SendText(messaging.CategorySystem, ...). Step 5 also tells the implementer to copy the category of 'You start following', which is the acting player's CategorySystem line. Rule N1 says CategorySystem from a command goes only to the acting player. The existing follow lines to other players use CategoryEmote. The N1 guard roots internal/follow only at FollowUser, so it will not catch this.
- **Evidence:** Target :267 `f.SendText(messaging.CategorySystem, ...)`. Target :291 says to use the category of the existing 'You start following' line. Reviewers cite system_recipient_guard_test.go:13-20 (the rule) and :140 (FollowUser is the only root), and follow.go:338, which uses CategoryEmote toward the followed player.
- **Failure Scenario:** Followers receive 'X has turned followers off...' as a system confirmation of a command they never typed. Clients route it as a confirmation, and the guard stays green.
- **Impact:** Wrong category on a player-visible line; the text itself is unaffected.
- **Recommendation:** Send the follower lines on CategoryEmote, matching follow.go:338, or CategoryGroup. Fix the :291 instruction, and optionally add FollowersSet as a root in TestSystemReachesOnlyTheActingPlayer.
- **Source Findings:** `F-024 (ruleset-compliance)`
- **Adjudication Rationale:** I verified target :267/:291 directly. Three Stage 3 charters supported the finding without dissent.

### A-006: Test sketches do not compile: StartTrackForTest takes a Who; stripAnsiForTest does not exist
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `code sketch does not compile`
- **Location:** `targets/01-2026-12-16-follow-unification-f3b-followers-setting.md:453, :151, :155, :528`
- **Verification Hint:** grep -n 'func StartTrackForTest' repo/internal/follow/who.go, then target line 453.
- **Finding:** `follow.StartTrackForTest(owner.UserId, wolf)` passes an int, but the seam is `func StartTrackForTest(owner Who, m *mobs.Mob)`. The set-screen sketch calls `stripAnsiForTest`, which does not exist. set_blank_lines_test.go uses setScreenEscRE and renderedSetLines. The plan hedges on the second at :159, but states the first as a checked fact at :528.
- **Evidence:** repo/internal/follow/who.go:193 `func StartTrackForTest(owner Who, m *mobs.Mob)`. Target :453 `follow.StartTrackForTest(owner.UserId, wolf)`. Target :151/:155 use stripAnsiForTest.
- **Failure Scenario:** The implementer pastes the Task 2 Step 2 sketch, and the internal/hooks test package fails to build. The 'see it fail' step then fails on a compile error rather than on the missing behaviour.
- **Impact:** Development friction only; the compiler catches it.
- **Recommendation:** Use follow.StartTrackForTest(follow.Who{UserId: owner.UserId}, wolf), and setScreenEscRE.ReplaceAllString or renderedSetLines for the set screen.
- **Source Findings:** `F-014 (hostile-generalist), F-016 (intent-requirements), F-018 (ruleset-compliance), F-019 (test-integrity)`
- **Adjudication Rationale:** I verified who.go:193 and target :453 directly. Four duplicate reports are merged.

### A-007: Facts table citation drift: B9, B19 and B25 cite wrong lines
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `facts-table accuracy`
- **Location:** `targets/01-2026-12-16-follow-unification-f3b-followers-setting.md:31 (B9), :41 (B19), :47 (B25)`
- **Verification Hint:** Read repo/internal/usercommands/set_blank_lines_test.go:69,117, repo/internal/follow/track.go:216-250 and repo/internal/follow/follow.go:322-330.
- **Finding:** B9 cites set_blank_lines_test.go:69 for the 'ScreenReader: OFF' pin, but :69 is the function header and the pin is at :117, an unordered Contains check. B19 cites trackAwayCompanions as track.go:222-252; the function ends at :248. B25 cites startFollow at follow.go:325; that line is the `if followCommandTarget.UserId > 0` line and startFollow is at :327.
- **Evidence:** Reviewers cite set_blank_lines_test.go:117, track.go:222-248 (with :250 starting carryCompanions's comment) and follow.go:325/:327. The task asks for a mechanical check of B1-B36.
- **Failure Scenario:** An implementer looks at :69 for the pinned row list, or inserts the Task 3 refusal by line number inside the player-target if block.
- **Impact:** Citation accuracy only; the facts themselves hold.
- **Recommendation:** Correct B9 to :117 (and note that the check is unordered), B19 to :222-248, and B25 to the block at :325 with startFollow at :327.
- **Source Findings:** `F-015 (intent-requirements), F-017 (ruleset-compliance)`
- **Adjudication Rationale:** Two reviewers independently agree on B25, and Stage 3 merged the reports. The line ranges are consistent with the staged track.go I read. This directly answers the task's facts-table check.

### A-008: No test that an existing mob `follow` follower stays put while Followers is off
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `requirements coverage`
- **Location:** `targets/01-2026-12-16-follow-unification-f3b-followers-setting.md:376-434, :590-604`
- **Verification Hint:** Target :376-434. Spec line 651. repo/internal/usercommands/follow_engine_test.go:443-475.
- **Finding:** Section 2's first row covers `follow` followers that are players and mobs. The plan's while-off tests use a player follower, a party member and a charmed helper. No test covers a mob that follows with KindFollow, although spec 4.2 asks for one test per cell.
- **Evidence:** Spec :651 and :848, as cited by the reviewer. The target's tests at :376-434 use Cad, Bob and hireHelper, which is a charmed helper.
- **Failure Scenario:** A later change narrows the walk gate to player followers (for example f.Who.UserId > 0). Mob followers keep walking after an off leader, and no test fails.
- **Impact:** A coverage gap; today's single walk-branch gate covers mob followers.
- **Recommendation:** Add a test: mob 100 runs `follow aliceia`, Alice sets off and walks north, and the mob stays with its KindFollow link kept.
- **Source Findings:** `F-023 (intent-requirements)`
- **Adjudication Rationale:** No reviewer challenged it, and the test list in the target confirms there is no mob KindFollow case.

### A-009: Gate guard does not pin followersOff→FollowersAreOff or the FollowUser/FollowMob refusals required by spec 4.3
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `guard soundness`
- **Location:** `targets/01-2026-12-16-follow-unification-f3b-followers-setting.md:811-813`
- **Verification Hint:** Compare target :811-813 with docs/superpowers/specs/2026-12-14-follow-unification-design.md:301-309 and :895-899.
- **Finding:** The Task 5 AST guard checks only that each listed consumer calls the package-local followersOff(...). Nothing checks that followersOff itself calls FollowersAreOff(), which is the spec 4.3 wording. The follow refusals in FollowUser and FollowMob, which spec 1.3 step 4 lists as consumers, are not pinned.
- **Evidence:** Spec rules/...design.md:895-898 says '...fails to call `FollowersAreOff()`', and :301-305 lists 'the `follow` refusal'. The plan's guard list at :811 names startTrack, carryCompanions, RejoinCompanions, keepCatchUp, tryCatchUp, stepAfter and sweepTracks.
- **Failure Scenario:** A refactor makes followersOff return false, or drops the FollowUser refusal. The guard stays green, and only the behaviour tests stand in the way.
- **Impact:** The guard is weaker than the spec requires. There is no player impact while the behaviour tests hold.
- **Recommendation:** Make the guard require a FollowersAreOff call in followersOff's body, and add FollowUser and FollowMob to the list of functions that must call followersOff.
- **Source Findings:** `F-025 (ruleset-compliance)`
- **Adjudication Rationale:** Supported in Stage 3 and not challenged. It is a direct comparison of the plan text with the spec.

## Concerns (Investigate)

### A-010: A promotion to an off leader leaves the old leader with no line, unlike a joiner
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `unruled behaviour`
- **Location:** `targets/01-2026-12-16-follow-unification-f3b-followers-setting.md:75, :663-670`
- **Verification Hint:** Target :647-671 and the decision row at :75. repo/internal/usercommands/party.go:641-673.
- **Finding:** PartyWalkChanged skips uid == oldLeaderId. When an on leader promotes an off member, the old leader becomes a member who will now stay put but reads nothing, while a joiner in the same position reads the off line. The spec does not rule on this case.
- **Evidence:** Plan :664 `if uid == p.LeaderUserId || uid == oldLeaderId { continue }`. The join path at :652-658 sends FollowersOffPartyLine to the joiner. The reviewer cites party.go:641-673, where the old leader stays in UserIds.
- **Failure Scenario:** Ann (on) promotes Bea (off). Other members read the off line and Ann reads nothing. Bea walks away and Ann is left behind with no warning.
- **Impact:** Reachable via `party promote`. It is player-visible, but whether it is wrong depends on an owner ruling.
- **Recommendation:** Send the off line to the old leader too when the new leader is off, or put this case to the spec owner as a plan-review question.
- **Source Findings:** `F-010 (intent-requirements)`
- **Adjudication Rationale:** The code path is verified, but whether this is a defect depends on an unruled design choice, which the task asked reviewers to surface. It goes in Tier 2.

### A-011: Five hand-placed PartyWalkChanged call sites have no guard; heir-selection rules already differ
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `drift-prone coupling`
- **Location:** `targets/01-2026-12-16-follow-unification-f3b-followers-setting.md:756-761, Task 5`
- **Verification Hint:** Grep `LeaderUserId =|\.Leave\(|AcceptInvite\(` in repo/internal/usercommands/party.go, repo/internal/parties/parties.go and repo/internal/hooks/PlayerDespawn_HandleLeave.go.
- **Finding:** Party-line reactions depend on five call sites placed by hand: accept, leader leave, kick, promote and HandleLeave. No guard ties them to the leader-change and join operations. party.go and parties.go also choose the heir differently (first online member versus first other id).
- **Evidence:** Reviewer cites party.go:512-529 against parties.go:274-278, and `LeaderUserId =` at party.go:512, 526, 660 and parties.go:118, 276. Task 5 does not mention PartyWalkChanged.
- **Failure Scenario:** A future leader-change path, such as an admin promote, sets LeaderUserId without calling PartyWalkChanged. Members get no line, and no test or guard fails.
- **Impact:** Future code only; today's five sites cover the current paths.
- **Recommendation:** Add a guard: any production function containing AcceptInvite(, a party .Leave( or `LeaderUserId =` must call the party-walk reaction, with an allow-list for parties.go internals and a probe that proves the guard can fail.
- **Source Findings:** `F-008 (architecture-anti-sprawl)`
- **Adjudication Rationale:** The risk is credible, but the impact is on future code paths only, so it is Tier 2.

### A-012: Possible test-order leak: FollowersOff set on fixture users 1 and 2 without cleanup
- **Severity:** `low` | **Confidence:** `low` | **Evidence Basis:** `target_text_only` | **Category:** `test isolation`
- **Location:** `targets/01-2026-12-16-follow-unification-f3b-followers-setting.md Task 1 Step 1 and Tasks 2-4; repo/internal/usercommands/follow_engine_test.go:42,55`
- **Verification Hint:** grep -rn 'func seedAllRegistries' internal/usercommands (not staged).
- **Finding:** The new tests set FollowersOff on users 1 and 2, directly or through the command, and never reset it. Whether seedAllRegistries rebuilds those users for each scene is unverified.
- **Evidence:** follow_engine_test.go:42 `t.Cleanup(seedAllRegistries())` and :55 users.GetByUserId(1), as cited by the reviewers. The body of seedAllRegistries is not staged (the workspace is truncated).
- **Failure Scenario:** Alice keeps Followers off into a later follow-engine test where she leads, and that test fails only in a particular order.
- **Impact:** Possible order-dependent CI flakiness; no production impact.
- **Recommendation:** Reset FollowersOff in followEngineScene, or register t.Cleanup in setFollowers.
- **Source Findings:** `F-026 (hostile-generalist)`
- **Adjudication Rationale:** The intent-requirements reviewer pointed out that the cleanup-returning seed suggests per-test restore, but this could not be confirmed in the truncated workspace. It stays as a low-confidence concern.

## Observations (Informational)

### A-013: hasLiveCompanion repeats the live-companion loop already copied three times in track.go
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `duplicated logic`
- **Location:** `targets/01-2026-12-16-follow-unification-f3b-followers-setting.md:279-288; repo/internal/follow/track.go:227-231, 266-270, 324-327`
- **Verification Hint:** Grep `range u.Character.Companions` in repo/internal/follow/track.go.
- **Finding:** The plan's hasLiveCompanion repeats the GetInstance + isCompanionOf loop already found in trackAwayCompanions, carryCompanions and RejoinCompanions.
- **Evidence:** Reviewer-verified loop shapes in track.go, matching plan lines 280-287.
- **Impact:** Possible future drift if the definition of a live companion changes.
- **Recommendation:** Add one liveCompanionsOf(owner) helper in track.go and use it in all four places, or at least put hasLiveCompanion beside the loops it copies.
- **Source Findings:** `F-020 (architecture-anti-sprawl)`
- **Adjudication Rationale:** The duplication is confirmed, but there is no current failure path, so it is Tier 3.

### A-014: The sweepTracks and tryCatchUp off checks are defence in depth and should be labelled as such
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `maintainability`
- **Location:** `targets/01-2026-12-16-follow-unification-f3b-followers-setting.md:546-554, :558, :811`
- **Verification Hint:** repo/internal/follow/track.go:50-69 and :117-141. Target :558.
- **Finding:** With startTrack and keepCatchUp gated, and endTracksOf and dropCatchUpsLedBy running at off, the sweepTracks case and the tryCatchUp check cannot fire through the command path. Stage 3 noted that they do matter for direct writes to the field or a loaded setting, and that the spec names 'advance' as a consumer. They should stay, with a comment saying why.
- **Evidence:** track.go:62-64 is the only write to tracks, and track.go:117-141 is sweepTracks. Plan :558 has to pair the sweepTracks mutation with removing endTracksOf.
- **Impact:** Clarity only. Deleting the checks would weaken the defences against direct writes.
- **Recommendation:** Keep the checks, but comment them as defence in depth for paths that do not go through FollowersSet, and list them separately from the primary consumers in the guard.
- **Source Findings:** `F-021 (architecture-anti-sprawl)`
- **Adjudication Rationale:** The 'can never fire' claim holds for the command path. The deletion recommendation is rejected on the Stage 3 challenges (spec 1.3 'advance', direct field writes), so the item is downgraded to an observation.

### A-015: PartyWalkChanged mixes join and leader-change events through a 0 sentinel
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `API shape`
- **Location:** `targets/01-2026-12-16-follow-unification-f3b-followers-setting.md:647-671, :757`
- **Verification Hint:** Target lines 647-671 and 757.
- **Finding:** PartyWalkChanged(p, oldLeaderId, joinedUserId) ignores oldLeaderId on the join path, and leader-change sites pass 0. Swapping the two ints compiles without complaint.
- **Evidence:** Plan body `if joinedUserId > 0 { ... return }`. The accept site passes currentParty.LeaderUserId, which is never read.
- **Impact:** Ergonomics, and some risk at future call sites.
- **Recommendation:** Split it into PartyJoined(p, uid) and PartyLeaderChanged(p, oldLeaderId), sharing partyLine.
- **Source Findings:** `F-022 (architecture-anti-sprawl)`
- **Adjudication Rationale:** All current callers are correct; this is an ergonomic simplification, so it is Tier 3.

## Coverage & Blind-Spot Audit

**Overall Assessment:** The review is strong on test validity, the party-line matrix, the gate design and sketch compilation. The most serious defect is that Followers off does not stop a stale queued catch-up route, and the gated startTrack removes the only recovery. Staged source and the plan's own test confirm it. The facts table was only spot-checked: three citation drifts were found, and no reviewer reported going through B1-B36 row by row. The workspace is truncated at 500 files, so pathto/advanceMobPath internals and seedAllRegistries were not visible.

### Charter Coverage

| Charter | Status | Notes |
| --- | --- | --- |
| ruleset-compliance | covered | Covered the spec 1.3 advance consumer (F-011), N1 messaging category (F-024), guard soundness against spec 4.3 (F-025), the 4.2 test matrix (F-006) and facts-table drift (F-017). |
| intent-requirements | covered | Covered section 2 rows (F-009, F-023), the V67 party-line semantics and an unruled promote case (F-004, F-010), and sketch compilation (F-016). It did not explicitly confirm the answer 11 flee exemption or the 1.5a drop beyond the plan's own test. |
| architecture-anti-sprawl | covered | Covered hand-placed call sites (F-008), duplicated loops (F-020), defensive gates (F-021) and API shape (F-022). |
| hostile-generalist | covered | Found the stale-route leak with staged test evidence (F-001), the compile error (F-014) and the test-isolation risk (F-026). |
| test-integrity | covered | Covered the vacuous dedup test (F-002), the missing on→off cells (F-007), the untested keepCatchUp gate (F-013), the test/implementation mismatch (F-012) and the sketch signatures (F-019). |

### Blind Spots

- The workspace is truncated at the 500-file cap; the pathto handler, advanceMobPath and seedAllRegistries are not staged.
- Facts table rows B1-B36 were not reported as checked row by row; only B9, B19, B25 and B34 were examined.
- Cited path seeding hit its cap (matched_limit=200), so some files cited by the target may be missing.

### Recommended Follow-ups

- Decide on and implement a gate that stops a stale queued route before its first step (in the pathto handler or advanceMobPath), and keep the planned companion test unpumped.
- Do a row-by-row mechanical check of facts B1-B36 against source.
- Confirm whether seedAllRegistries rebuilds users 1 and 2 for each test.
- Ask the spec owner whether the old leader at an on→off promotion should read the off line.

## Dismissed Candidates

_None._
