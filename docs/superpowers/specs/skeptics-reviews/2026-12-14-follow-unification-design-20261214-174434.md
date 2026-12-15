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
- **Duration:** 6m 47s
- **Completed At:** `2026-12-15T00:44:34Z`
- **Summary:** 11 Findings (Actionable), 2 Concerns (Investigate), 1 Observations (Informational), 0 Dismissed

## Triage Summary

| ID | Tier | Severity | Confidence | Basis | Title | Location |
| --- | --- | --- | --- | --- | --- | --- |
| A-001 | Finding | high | high | verified_source | No per-plan kind gate, so F1's engine double-steps companions and NPC party members still moved by old paths | Section 1.1 RoomChange row; 1.2 Kind list; 1.3 step 1; section 5 F1/F2/F4 |
| A-002 | Finding | high | high | verified_source | The n;n promise contradicts the old-room-only step rule and the left-behind stop | Section 1.2 'One step per leader move' (n;n bullet); 1.3 step 3 'Who'; 1.4 follow row; 4.2 F1 'Marks' test |
| A-003 | Finding | high | medium | target_text_only | Shadow-first listing strands a revealed party member whose shadow still names the leader | Section 1.2 'One listing'; 1.1 interim skip; 4.2 F1 interim shadow test |
| A-004 | Finding | high | medium | target_text_only | Step marks and owed-step stamps expire at a round tick while a delayed step is still pending, causing double steps | Section 1.2 'One step per leader move' (third bullet); 1.5 'A step owed'; 4.2 F1 'Marks' tests and the 4.2 drain-everything harness |
| A-005 | Finding | medium | high | verified_source | PartyWalkChanged tested only for join and promote; logout and leave-promotion sites unpinned | Section 2 'Joins and new leaders'; V67; 4.2 F3 |
| A-006 | Finding | medium | high | verified_source | Fork-guard bullet is inverted: it fails when relocation goes through the required RelocateMobTo | Section 4.3 fork guard, fourth bullet |
| A-007 | Finding | medium | medium | target_text_only | Kind order lists a companion with a follow edge as KindFollow, contradicting 4.1 and companion rules | Section 1.2 kind order; 1.6 flee filter; 4.1 TestFollowSecret_ACompanionLearnsAndAStrangerStops row; section 2 follow row |
| A-008 | Finding | medium | medium | verified_source | Flee step vs HoldPosition: spec does not say whether a held companion flees | Section 1.3 step 6 (HoldPosition bullet); 1.6 'A flee'; 4.2 F2/F3 answer 10/11 tests |
| A-009 | Finding | medium | medium | target_text_only | Cause of RelocateMobTo and handling of a walk or flee with no exit are unspecified | Section 1.3 steps 1-2; 1.5 'Rejoin' (RelocateMobTo extraction); 4.3 CauseWalk bullet; 4.2 F4 tests |
| A-010 | Finding | medium | medium | target_text_only | Bonded companion gets the engine's 8-round rejoin despite spec saying RescueRounds alone governs it | Section 1.5 'The bonded companion' vs 'When it starts' and 'A step owed' |
| A-011 | Finding | medium | medium | verified_source | No behavioural tests for Followers off on flee catch-up and teleport carry; the guard cannot decide it | Section 1.6 'A flee with Followers off' and the carry bullet; 4.2 F3; 4.3 FollowersAreOff bullet |
| A-012 | Concern | medium | medium | target_text_only | isCompanionOf has no player-owner rule, so a summoning mob's companions may step, flee or be carried | Section 1.2 KindCompanion; 1.5 end conditions; 1.6 carry and flee filter; 1.7 'Mob-owned companions' row |
| A-013 | Concern | low | low | target_text_only | Mob presence despawn may leave follow edges and sensed-shadower entries orphaned | Section 1.1 MobDeath row; 1.4 follow row; section 2 mob shadower drop |
| A-014 | Observation | low | medium | target_text_only | Saved sensed-shadower set has no pruning of deleted characters' ids | Section 1.8; section 2 'Sensed' paragraph |

## Findings (Actionable)

### A-001: No per-plan kind gate, so F1's engine double-steps companions and NPC party members still moved by old paths
- **Severity:** `high` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `missing requirement / plan buildability`
- **Location:** `Section 1.1 RoomChange row; 1.2 Kind list; 1.3 step 1; section 5 F1/F2/F4`
- **Verification Hint:** Compare the interim rule in section 1.1's RoomChange row with the 1.2 Kind list and the deletions listed for each plan in section 5.
- **Finding:** Section 1.2 defines `FollowersOf` over all seven kinds. The only interim exclusion the spec states is for shadowers (1.1). The transport and Go's charmed loop keep running until F2, and `pullMobPartyThrough` until F4, yet F1 already gives `RelocateMob` a walk cause. The spec never says which kinds F1, F2 and F4 step.
- **Evidence:** 1.1: "Until F3 the hook keeps stepping shadowers, so F1's `FollowersOf` leaves out anyone whose `actions.ShadowTargetOf` names the mover". Section 5: F2 deletes "the `MoveToRoom` transport, Go's and flee's charmed loops"; F4 deletes "the pull and the pack movement loop". F1 adds `MoveToRoomBy` and `AddMobBy` at the cause sites.
- **Failure Scenario:** In F1 a player walks with a companion in the room. The engine steps the companion as KindCompanion, and the transport or Go's charmed loop also moves it, which doubles the lines or moves it twice. An NPC leader's walk under F1 is stepped both by the engine (KindNPCParty) and by pullMobPartyThrough.
- **Impact:** Players can hit this from the F1 merge until F2 or F4 lands. F1's own tests do not catch it, because no F1 test asserts that a companion or an NPC party member moves exactly once.
- **Recommendation:** State per plan which kinds the engine lists and steps: F1 covers follow and party; F2 adds companion and charmed; F3 adds shadow; F4 adds npc-party and pack. Widen the gate only in the PR that deletes the old mover. Add a test at each handoff that the kind ends exactly one room on.
- **Source Findings:** `F-002 (intent-requirements)`
- **Adjudication Rationale:** The evidence is entirely in the spec text, and every Stage 3 charter supported the finding with no challenge.

### A-002: The n;n promise contradicts the old-room-only step rule and the left-behind stop
- **Severity:** `high` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `internal contradiction / unbuildable state rule`
- **Location:** `Section 1.2 'One step per leader move' (n;n bullet); 1.3 step 3 'Who'; 1.4 follow row; 4.2 F1 'Marks' test`
- **Verification Hint:** Compare section 1.2's n;n bullet with 1.3 step 3 and the 1.4 follow row, then trace the F1 'Marks' test in 4.2.
- **Finding:** Section 1.2 promises that when a leader types `n;n` while a follower's first step is still held by an exit message, the follower's second step is queued behind its first. Section 1.3 step 3 only queues followers standing in the old room. The 1.4 follow row ends a follow when the follower is left behind. When the leader's second move runs from room B, the delayed follower is still in A. A `follow` follower is therefore ended as left behind, and a party member is never queued and ends up one room back. 1.2 also never says which mark a RoomChange uses up when a follower holds marks for two moves. The F1 test 'the member ends two rooms on' cannot pass as specified.
- **Evidence:** 1.2: "queues the follower's second step behind its first." 1.3 step 3: "`FollowersOf(mover)` standing in the old room, minus marked followers". 1.4 follow row: "left behind ... the follow ends". V62: "Go with an exit message re-runs itself one second later". 4.2 F1: "the member ends two rooms on."
- **Failure Scenario:** Leader L crosses an exit with an exit message from A to B, then the queued `n` runs from B about 50 ms later. Follower F's step is still waiting out its one-second re-run in A. Step 3 lists only followers in B, so F is not queued. A `follow` F reads the left-behind lines, its follow ends, and its deferred step then walks it into B alone. A party member stays one room behind.
- **Impact:** Players can hit this on any exit with an exit message when the leader chains moves (frequency unknown). Follow edges end when they should not, and party members are stranded. The plan writer gets two rules that cannot both hold.
- **Recommendation:** Choose one rule and state it. (a) A follower holding an unconsumed mark from the same chain counts as in the old room for queuing and is never treated as left behind. Its second step must be queued from its own arrival RoomChange, or re-check its room at dispatch, so that a refused first step does not send the second exit word from the wrong room. Also state which mark is used up (oldest first). (b) Drop the n;n promise and its F1 test, and say that a pending mark suppresses left-behind. Whichever you choose, specify it together with the mark-lifetime fix.
- **Source Findings:** `F-001 (architecture-anti-sprawl), F-003 (state-data-integrity)`
- **Adjudication Rationale:** Every premise is quoted from the spec. All six Stage 3 charters supported it or called it a shared root cause, and none challenged it. The hostile-generalist extension (a refused first step makes option (a) send the exit word from the wrong room) is folded into the recommendation.

### A-003: Shadow-first listing strands a revealed party member whose shadow still names the leader
- **Severity:** `high` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `behaviour regression / unhandled failure case`
- **Location:** `Section 1.2 'One listing'; 1.1 interim skip; 4.2 F1 interim shadow test`
- **Verification Hint:** Compare section 1.2 'One listing' with facts V27, V28 and V13, and the F1 interim shadow test in 4.2.
- **Finding:** Each follower is listed only once, under the first kind it matches, and shadow is listed first. V27 says an unhidden shadower is skipped without its shadow being ended, and per V28 only the arrival pass ends that shadow. A party member who is shadowing the leader but has been revealed is therefore listed as KindShadow, skipped, and never stepped as a party member. Today Go's party loop moves that member. F1's interim exclusion, which keys only on ShadowTargetOf, has the same gap, so the regression arrives with F1. The only F1 test uses a hidden shadower.
- **Evidence:** 1.2: "lists each follower once, under the first kind it matches ... Shadow comes first". V27: "a shadower not hidden is skipped (shadow not ended)". V13: party loop has no shadow test. 4.2 F1: "a hidden party member shadowing the leader".
- **Failure Scenario:** Party member P is shadowing leader L and is revealed in the room. L walks north. P is listed as a shadower and skipped as unhidden, and P is never stepped as a party member. P stays behind with no line and the shadow stays set.
- **Impact:** A party-walking regression that players can hit from F1 onward. Frequency is unknown.
- **Recommendation:** List a character as KindShadow only while its shadow is live and it is hidden. Otherwise let it fall through to later kinds, and apply the same condition to F1's interim exclusion. Add an F1 test for a revealed party-member shadower.
- **Source Findings:** `F-005 (ruleset-compliance)`
- **Adjudication Rationale:** Every premise is in the spec's facts table, and Stage 3 charters supported the finding and suggested upgrading it to verified_source. Confidence stays medium because how often a revealed shadower keeps a set shadow is unknown.

### A-004: Step marks and owed-step stamps expire at a round tick while a delayed step is still pending, causing double steps
- **Severity:** `high` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `state invariant bypass / ordering race`
- **Location:** `Section 1.2 'One step per leader move' (third bullet); 1.5 'A step owed'; 4.2 F1 'Marks' tests and the 4.2 drain-everything harness`
- **Verification Hint:** Spec 1.2 third bullet and 1.5 'A step owed' against V62 and V51. For the author: confirm in world.go and usercommands/go.go that NewRound can be processed between Go's deferring first pass and its one-second re-run.
- **Finding:** Section 1.2 drops step marks 'at the next round', whatever state their step is in. Per V62, a step through an exit with an exit message is deferred by one second, and rounds are 4 seconds (V51), so a round tick can fall inside that delay. Once the marks are dropped, the late follower's RoomChange carries no mark and starts a new chain. A co-follower whose mark was also dropped (P follows X) is then queued a second time and ends a room past the leader. The 1.5 owed-step stamp has the same lifetime: a companion step still inside its delay at NewRound is read as 'did not land', so a pathto route is queued on top of a step that is still pending. Two movement owners then act on one mob. The 4.2 harness drains all queues before asserting, so no test can place a round tick inside the delay.
- **Evidence:** 1.2: "marks are also dropped at the next round" and "One from a character holding no mark starts a chain with a new number." 1.5: "At the next NewRound, a stamp still set means the step did not land ... the route is queued." V62: exit-message Go "re-runs itself one second later". V51: a round is 4 seconds. 4.2: tests "drain the event and command queues".
- **Failure Scenario:** L walks north through an exit with an exit message. X and P are marked for move N, and P also follows X. NewRound fires during the one-second deferral and drops both marks. X lands with no mark and starts chain M. P, still in the old room and unmarked, is queued again. P's first step lands, then its duplicate `north` carries it one room past L. A companion in the same situation also gets a pathto route on top of its pending step.
- **Impact:** Once F1 and F2 ship, this breaks the one-step-per-move invariant that replaces movingWithParty: followers overshoot the leader and companions get spurious routes. Frequency is unknown, because the phase of the round tick relative to the deferral was not measured.
- **Recommendation:** Use one lifetime rule for both marks and stamps. Clear a mark or stamp at the step's final outcome: the follower's arrival RoomChange, or Go's final refusal. Never clear it on the first pass of Go, which only defers itself. Add a backstop of at least one full round after the mark was set, so that a step whose command never runs (logout, despawn) cannot leak. Add a test seam that runs NewRound between the leader's RoomChange and the follower's deferred re-run with a cross-follow (P follows X), and assert that P ends exactly one room on.
- **Source Findings:** `F-004 (hostile-generalist), F-006 (ruleset-compliance), F-007 (state-data-integrity), F-008 (test-integrity)`
- **Adjudication Rationale:** Four findings report the same root cause, and every Stage 3 charter supported it. The design flaw is visible in the spec's own facts, but the interleaving depends on derived runtime ordering (V62 is marked derived), so the basis is target_text_only with medium confidence, as the challengers asked. The 'quarter of walks' rates were not counted and are replaced by 'frequency unknown'. The recommendation incorporates the challenges that clearing on Go's first pass would be unsafe and that a backstop is needed.

### A-005: PartyWalkChanged tested only for join and promote; logout and leave-promotion sites unpinned
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `incomplete call-site coverage`
- **Location:** `Section 2 'Joins and new leaders'; V67; 4.2 F3`
- **Verification Hint:** Section 2 'Joins and new leaders': compare the site list with 'F3 tests a join and a promotion'.
- **Finding:** Section 2 lists the call sites of follow.PartyWalkChanged: cmdPartyAccept, cmdPartyLeave's own promotion, the callers of Party.Leave (party leave, kick, and logout in PlayerDespawn_HandleLeave), and cmdPartyPromote. F3 tests only a join and a promotion, and no guard pins the site list, so a missing call on a common path passes silently.
- **Evidence:** Section 2: "The sites are `cmdPartyAccept`, `cmdPartyLeave`'s own promotion, the callers of `Party.Leave` (`party leave`, kick, and logout in `PlayerDespawn_HandleLeave`), and `cmdPartyPromote` ... F3 tests a join and a promotion".
- **Failure Scenario:** A leader with Followers on logs out, and the promoted member has Followers off. PlayerDespawn never calls PartyWalkChanged, and the members silently stop walking with no line.
- **Impact:** After F3, party members get no notice of the change on common logout and leave paths.
- **Recommendation:** Add one test per leader-change path (leave-promotion, kick, logout through the registered PlayerDespawn listener), or a small guard that lists the functions that must call PartyWalkChanged, each with a probe.
- **Source Findings:** `F-020 (test-integrity)`
- **Adjudication Rationale:** Directly visible in the text, and supported unchallenged.

### A-006: Fork-guard bullet is inverted: it fails when relocation goes through the required RelocateMobTo
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `guard specification contradiction`
- **Location:** `Section 4.3 fork guard, fourth bullet`
- **Verification Hint:** Read the fourth bullet of section 4.3 against its 'fails when:' lead-in and the 1.5 'Rejoin' and 1.6 carry bullets.
- **Finding:** The fourth 'fails when' bullet of 4.3 fails the guard when a mob relocation in internal/follow does go through actions.RelocateMobTo, which is the path 1.5 and 1.6 require. Its 'and' also makes the one-dispatch and one-carry checks fire only together with that inverted clause.
- **Evidence:** 4.3 under "fails when:": "`internal/follow` has more than one step dispatch function, or more than one carry function, and any mob relocation in it goes through `actions.RelocateMobTo`;". 1.5 requires all no-walk mob moves to use RelocateMobTo.
- **Failure Scenario:** Built word for word, the guard fails F2's correct carry and rejoin and gets edited on the spot. Or, read with the 'and', it never catches a second dispatch function or a raw RemoveMob/AddMob relocation, and its probe proves only that the wrong pattern matches.
- **Impact:** The spec's main structural enforcement of one dispatch function, one carry and one set of relocation side effects (answers 5 and 10, V69) goes unenforced. The harm comes only through future code.
- **Recommendation:** Split the bullet into three separate fail conditions, each with its own probe: more than one step dispatch function; more than one carry function; any RemoveMob, AddMob or AddMobBy in internal/follow that is not inside actions.RelocateMobTo.
- **Source Findings:** `F-010 (architecture-anti-sprawl), F-011 (intent-requirements)`
- **Adjudication Rationale:** A duplicate pair, proven directly by the text and supported by every charter. Severity is medium because the impact comes through future changes, not shipped behaviour.

### A-007: Kind order lists a companion with a follow edge as KindFollow, contradicting 4.1 and companion rules
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `internal contradiction`
- **Location:** `Section 1.2 kind order; 1.6 flee filter; 4.1 TestFollowSecret_ACompanionLearnsAndAStrangerStops row; section 2 follow row`
- **Verification Hint:** Compare the 1.2 kind order and the 1.6 'not for the listed kind' sentence with the TestFollowSecret row in 4.1.
- **Finding:** Section 1.2 lists KindFollow before KindCompanion, and isCompanionOf overrides the listed kind only on a flee (1.6). A companion that also holds a follow edge on its owner therefore walks under follow rules: it is ended when left behind, gets no catch-up, and is ended at Followers off with a line the owner approved only for strangers. 4.1, however, says the companion in TestFollowSecret is 'now stepped as kind companion by isCompanionOf'. That test may also pass for the wrong reason, because both kinds learn the exit.
- **Evidence:** 1.6: "not for the listed kind, so a companion listed under an earlier kind still flees with its owner". 1.2 order: Shadow, Party, Follow, Companion. 4.1: "the companion now stepped as kind companion by `isCompanionOf`".
- **Failure Scenario:** A companion with a follow edge is fighting when its owner walks. It is listed as KindFollow, left behind, and its follow ends, and no catch-up starts. At Followers off it reads 'You are no longer following X.'
- **Impact:** A plan writer cannot satisfy both 1.2 and 4.1. How often companions carry follow edges is unknown.
- **Recommendation:** State that isCompanionOf overrides the listed kind for every rule (walk, catch-up, stop, Followers off), or move KindCompanion ahead of KindFollow. Have the rewritten test assert the kind.
- **Source Findings:** `F-016 (ruleset-compliance)`
- **Adjudication Rationale:** The spec itself (1.6) admits that a companion can be listed under an earlier kind, so the contradiction with 4.1 is in the text. Stage 3 supported and extended the finding with no challenge.

### A-008: Flee step vs HoldPosition: spec does not say whether a held companion flees
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `unhandled edge case`
- **Location:** `Section 1.3 step 6 (HoldPosition bullet); 1.6 'A flee'; 4.2 F2/F3 answer 10/11 tests`
- **Verification Hint:** Compare the HoldPosition bullet in 1.3 step 6 with the 'A flee' paragraphs in 1.6 and fact V59.
- **Finding:** Step 6 gives a companion held by HoldPosition no step. Section 1.6 steps 'each companion in the old room' on a flee and keeps today's flee, which steps every charmed mob, held ones included (V59). Answer 11 already makes the flee step an exception to Followers off, but whether it is also an exception to the hold is not stated, and no test covers it.
- **Evidence:** 1.3 step 6: "`companionai.HoldPosition` holds a bonded companion: no step and no catch-up record". 1.6: "Each companion in the old room is stepped by the one dispatch function". V59: today's flee steps every charmed mob. V25: module off by default.
- **Failure Scenario:** An owner sneaks, which holds the bonded companion, then fights and flees. One builder leaves the companion in the fight and another flees it, and no test settles which.
- **Impact:** Reachable only with the bonded module on, which is off by default.
- **Recommendation:** State in 1.6 whether the hold applies to the companion flee step, and add that case to F2's answer-10 test.
- **Source Findings:** `F-015 (intent-requirements)`
- **Adjudication Rationale:** Both conflicting rules are in the spec text, and the finding was supported unchallenged. Severity stays medium because the module is off by default.

### A-009: Cause of RelocateMobTo and handling of a walk or flee with no exit are unspecified
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `unhandled failure case / under-specified invariant`
- **Location:** `Section 1.3 steps 1-2; 1.5 'Rejoin' (RelocateMobTo extraction); 4.3 CauseWalk bullet; 4.2 F4 tests`
- **Verification Hint:** Spec 1.3 steps 1-2 against the 1.5 'Rejoin' bullet; the F4 list in 4.2 has no go <roomId> case.
- **Finding:** The CauseWalk/CauseFlee allow-list covers whole files, mobcommands/go.go and actions/relocate_mob.go, and these hold both walks and the go <roomId> relocation branch that is being extracted into actions.RelocateMobTo. The spec never says what cause RelocateMobTo sends. Step 2 says 'A walk always has one [exit]' but gives no rule for when FollowExitTo finds no exit for a walk or flee. No test drives a non-adjacent go <roomId>.
- **Evidence:** 1.3 step 1: the guard "allows `CauseWalk` and `CauseFlee` only in ... `actions/relocate_mob.go` and mob `go` (`mobcommands/go.go`)". 1.3 step 2: "A walk always has one; a move with any other cause goes to 1.6." 1.5: the relocation branch `mobcommands/go.go:82-121` is extracted into `actions.RelocateMobTo(mob, toRoom, lines)`, and no cause is stated. V36.
- **Failure Scenario:** The relocation branch, or RelocateMobTo reusing AddMobBy, passes CauseWalk. For an adjacent room, mob followers then follow a teleport, which answer 1 forbids. For a non-adjacent room, FollowExitTo returns nothing, and the step sends an empty exit or panics. The file-level guard passes in both cases.
- **Impact:** Possible once F1, F2 and F4 land, for scripted mobs and NPC party leaders that use go <roomId>. Frequency unknown.
- **Recommendation:** Add two sentences. RelocateMobTo takes no cause and always sends other (plain AddMob). A walk or flee where FollowExitTo returns no exit is handled as cause other (1.6). Add an F4 test in which a mob leader with an NPC-party member and a mob follow follower runs go to a non-adjacent room and to an adjacent room by relocation, and nobody moves.
- **Source Findings:** `F-012 (architecture-anti-sprawl), F-014 (hostile-generalist), F-019 (test-integrity)`
- **Adjudication Rationale:** Stage 3 identified all three as one root cause. Both omissions, the unstated cause and the missing no-exit rule, are provable from the spec text, so the merged item is verified_source. Speculation about where the plan places the file is not relied on.

### A-010: Bonded companion gets the engine's 8-round rejoin despite spec saying RescueRounds alone governs it
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `internal contradiction`
- **Location:** `Section 1.5 'The bonded companion' vs 'When it starts' and 'A step owed'`
- **Verification Hint:** Section 1.5: compare the 'The bonded companion' bullet with the 'When it starts' and 'A step owed' bullets.
- **Finding:** Section 1.5 says the module's headBack and RescueRounds govern the bonded companion's return and that FollowRejoinRounds does not apply. The only engine exemption, though, is HoldPosition. When the module is not holding the companion, the engine walks it, and a step that does not land creates a record through the owed-step stamp, which ends in the 8-round rejoin. Two route owners can then write mob.Path.
- **Evidence:** 1.5: "`FollowRejoinRounds` does not apply to it". 1.5: "When the engine sends a companion a step it stamps the record (making one if needed ...)"; the only exception is HoldPosition.
- **Failure Scenario:** With the module on, an unheld bonded companion's step is refused because it is tired. The engine queues pathto and rejoins at 8 rounds while the module's own route logic is also active.
- **Impact:** Reachable only with the bonded module on (off by default, V25). The plan writer cannot tell which owner is meant.
- **Recommendation:** Either say the engine's catch-up covers the bonded companion whenever it is unheld (and drop the 'does not apply' sentence), or exempt bonded companions from engine records entirely.
- **Source Findings:** `F-017 (ruleset-compliance)`
- **Adjudication Rationale:** Two sentences in the same section conflict. The finding was supported unchallenged. Severity is medium because the module is off by default.

### A-011: No behavioural tests for Followers off on flee catch-up and teleport carry; the guard cannot decide it
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `missing negative-path test / unverifiable guard`
- **Location:** `Section 1.6 'A flee with Followers off' and the carry bullet; 4.2 F3; 4.3 FollowersAreOff bullet`
- **Verification Hint:** Compare the two Followers-off rules in 1.6 with the F3 bullet list in 4.2 and the FollowersAreOff bullet in 4.3.
- **Finding:** Section 1.6 says that with Followers off, a flee starts no catch-up for an away companion and the teleport carry does nothing. The F3 tests check only in-room companions on a flee and on a walk. Neither case is a cell of the section 2 table. The 4.3 rule 'a step path other than the companion flee step skips FollowersAreOff()' depends on control flow and a grep cannot decide it, yet the flee branch is the one exempt path where a leak is most likely.
- **Evidence:** 1.6: "With Followers off, a companion that was not in the room you fled ... gets no catch-up". 1.6 carry: "(F3) does nothing while Followers is off". 4.2 F3 answer 11: "a flee still steps the companions in the room through the flee exit, and a walk does not."
- **Failure Scenario:** The exempt flee branch starts catch-ups for away companions, or the carry never checks the setting, so companions rejoin the owner despite Followers off. Every F3 test still passes.
- **Impact:** After F3, Followers off could fail to hold companions, contrary to brainstorm Q5 and answer 11, and nothing would catch it.
- **Recommendation:** Add two F3 tests. (1) With Followers off, an owner flees while a companion is in another room: no record exists and the companion has not moved after FollowRejoinRounds+1 rounds. (2) With Followers off, the owner recalls and the companions are not carried. Narrow the guard to something a grep can decide: one catch-up start function and one carry function, each calling the predicate.
- **Source Findings:** `F-009 (test-integrity)`
- **Adjudication Rationale:** The test gap is visible in the spec, and the charters supported it. One charter noted partial cover from 'one test per cell'. Both named paths still fall outside the table, so the finding is kept at medium.

## Concerns (Investigate)

### A-012: isCompanionOf has no player-owner rule, so a summoning mob's companions may step, flee or be carried
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `internal contradiction / unbounded new behaviour`
- **Location:** `Section 1.2 KindCompanion; 1.5 end conditions; 1.6 carry and flee filter; 1.7 'Mob-owned companions' row`
- **Verification Hint:** For the author: check behaviortree/actions_mob.go:122-134 for whether mob summons are charmed to the mob and listed in its Character.Companions.
- **Finding:** KindCompanion and isCompanionOf are defined as 'in Character.Companions AND charmed to the leader', with no rule that the leader is a player. 1.7 promises that mob-owned companions are unchanged (V21). If mob summons are charmed to the summoning mob, a mob's walk or flee through RelocateMob, or its relocation, would step them, start catch-ups, or carry them. The player-phrased end conditions such as 'owner is offline' would never end such a record.
- **Evidence:** 1.2: "isCompanionOf(leader, mob): in Character.Companions AND charmed to the leader". 1.7: "unchanged: they do not follow their mob today, and nothing here adds that". V21.
- **Failure Scenario:** A summoning mob flees with cause flee. Its summons pass isCompanionOf and flee with it, or catch-up records start that never end, so the summons join fights the encounter design did not plan for.
- **Impact:** Whether this can happen depends on how mob summons are charmed and recorded, which the spec does not show.
- **Recommendation:** Require a player owner (UserId != 0) inside isCompanionOf, and add a test that a summoning mob's walk and flee move none of its companions.
- **Source Findings:** `F-013 (hostile-generalist)`
- **Adjudication Rationale:** The gap in the definition is clear, but whether it is reachable depends on unshown summoning code, so it stays Tier 2.

### A-013: Mob presence despawn may leave follow edges and sensed-shadower entries orphaned
- **Severity:** `low` | **Confidence:** `low` | **Evidence Basis:** `target_text_only` | **Category:** `orphaned state`
- **Location:** `Section 1.1 MobDeath row; 1.4 follow row; section 2 mob shadower drop`
- **Verification Hint:** For the author: grep mobs/mobs.go around the presence-despawn veto (V54) to see whether despawn fires MobDeath or another hookable event.
- **Finding:** For mobs, the listener table cleans up only on MobDeath. The 1.4 follow row promises that a follow ends when either side 'leaves the game'. V54 implies that non-charmed mobs can be presence-despawned without dying, which would leave follow edges mapped and keep LeaderOf, read by the People deck, naming a vanished mob.
- **Evidence:** 1.4: "either side dies or leaves the game". 1.1 lists MobDeath only. V54: charmed mobs are vetoed from presence despawn.
- **Failure Scenario:** A player follows a non-charmed guard that is later presence-despawned. No MobDeath fires, the edge stays until `follow stop` or a reboot, and the People deck shows a stale leader.
- **Impact:** Probably pre-existing behaviour, and whether it can be reached is unverified. Stale state only, no crash.
- **Recommendation:** Hook the mob removal path, or have FollowersOf and LeaderOf drop edges whose mob instance no longer exists when they are read.
- **Source Findings:** `F-021 (state-data-integrity)`
- **Adjudication Rationale:** The charters agreed it is plausible but unverified and probably pre-existing, so it stays low severity in Tier 2.

## Observations (Informational)

### A-014: Saved sensed-shadower set has no pruning of deleted characters' ids
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `persisted state hygiene`
- **Location:** `Section 1.8; section 2 'Sensed' paragraph`
- **Verification Hint:** Read the section 2 'Sensed' paragraph and 1.8 for any path that removes a player entry.
- **Finding:** Under the binding answer 8, a sensed player shadower is saved on the target 'for good', and no entry is ever removed. The set holds distinct user ids, so its size is bounded by the number of characters. Pruning ids of deleted characters at load time would keep it tidy without touching the ruling.
- **Evidence:** Section 2: "The record is kept for good ... Player shadowers are kept as a set of user ids, each once."
- **Impact:** Save data grows slowly, frequency unknown. No functional failure under the ruling.
- **Recommendation:** Optionally prune ids of characters that no longer exist when the record is loaded. Do not limit recording to while Followers is off, because that breaks brainstorm Q6 and answer 8.
- **Source Findings:** `F-018 (state-data-integrity)`
- **Adjudication Rationale:** Every charter challenged the main recommendation because it conflicts with binding answer 8, and the growth is bounded. Only the pruning suggestion survives, as an informational note.

## Coverage & Blind-Spot Audit

**Overall Assessment:** The spec is detailed and mostly coherent, but there are two high-severity state-rule defects in the step-mark design: the n;n promise conflicts with the old-room filter, and marks and stamps expire at a round tick while a step is still pending. There are also two high-severity buildability and regression gaps: there is no per-plan kind gate, and the shadow-first listing strands a revealed party-member shadower. The remaining issues are medium internal contradictions and test or guard gaps. All of them can be fixed with short rule statements, none of which reopen owner rulings.

### Charter Coverage

| Charter | Status | Notes |
| --- | --- | --- |
| intent-requirements | covered | Raised the per-plan kind gap (F-002) and the HoldPosition flee ambiguity (F-015), and in Stage 3 cross-checked every finding against the owner answers. |
| ruleset-compliance | covered | Raised the shadow-first stranding (F-005), the mark-expiry double step (F-006), the kind-order contradiction (F-016) and the bonded rejoin contradiction (F-017). Challenged F-018 against binding answer 8. |
| architecture-anti-sprawl | covered | Raised the n;n contradiction (F-001), the inverted fork guard (F-010) and the RelocateMobTo cause gap (F-012). Refined the mark-clear timing in Stage 3. |
| hostile-generalist | covered | Raised the mark race (F-004), mob-owned companions (F-013) and a walk with no exit (F-014). Noted that F-001 option (a) has a wrong-room risk. |
| test-integrity | covered | Raised the timing-dependent marks test (F-008), the Followers-off flee and carry tests (F-009), the go <roomId> test gap (F-019) and the PartyWalkChanged site coverage (F-020). |
| state-data-integrity | covered | Raised the n;n state conflict (F-003), the mark expiry (F-007), the unbounded sensed set (F-018) and mob despawn orphans (F-021). Flagged the mark leak on despawn in Stage 3. |

### Blind Spots

- No reviewer verified source code. Every claim rests on the spec's own facts table, including derived facts such as V62's ordering of NewRound against the deferred Go re-run.
- Whether mob summons are charmed to their summoning mob (F-013) and whether non-charmed mobs are presence-despawned (F-021) are unverified.
- No review of the Followers-off party lines' interaction with admin teleport or of persistence of the FollowersOff field beyond the spec text.

### Recommended Follow-ups

- For the author: confirm in world.go and usercommands/go.go whether NewRound can run during Go's one-second exit-message deferral, then specify one lifetime rule for marks and owed-step stamps.
- Resolve the n;n rule together with the mark lifetime in a single revision of section 1.2.
- Add a per-plan kind gate sentence to section 5, and a test at each handoff that each kind moves exactly one room.
- For the author: check behaviortree/actions_mob.go:122-134 for how mob summons are charmed before finalising isCompanionOf.

## Dismissed Candidates

_None._
