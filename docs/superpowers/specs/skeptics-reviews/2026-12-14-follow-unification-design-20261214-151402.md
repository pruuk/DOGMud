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
- **Duration:** 8m 23s
- **Completed At:** `2026-12-14T22:14:02Z`
- **Summary:** 16 Findings (Actionable), 7 Concerns (Investigate), 0 Observations (Informational), 0 Dismissed

### Warnings
- truncated 1 Stage 4 title(s) exceeding 120 runes

## Unanswered Task Questions

- Zone change: what happens to follow, party and companion steps or catch-up when the leader crosses a zone boundary or a zone resets? No reviewer examined this directly.

## Triage Summary

| ID | Tier | Severity | Confidence | Basis | Title | Location |
| --- | --- | --- | --- | --- | --- | --- |
| A-001 | Finding | high | high | verified_source | Catch-up records have no end condition besides arrival or rejoin (logout, death, dismissal, charm expiry, reboot) | §1.2 last paragraph; §1.4 companion/charmed row; §1.5 'When it starts', 'Rejoin'; §1.8 |
| A-002 | Finding | high | high | verified_source | CmdFollowStep triggers the party line, so follow followers and shadowers would read "You follow the party leader." | §1.3 step 5 (posture/busy bullet) vs §1.3 step 7; Decisions rows 'Every player step carries CmdFollowStep' and '"You follow the party leader." prints from Go' |
| A-003 | Finding | high | high | verified_source | Followers-off check runs after catch-up starts and is absent from the teleport path, breaking owner ruling Q5 | §1.3 steps 2-3; §1.5 'When it starts'; §1.6; §2 companions row |
| A-004 | Finding | high | high | verified_source | Catch-up and rejoin extended to befriended mobs, letting a player pull any charmed world mob across zones | §1.5 opening and Rejoin bullet; Decisions row 'Befriended creatures count as companions for Followers off'; §2 companions row 'At on' |
| A-005 | Finding | high | high | verified_source | Instant companion carry deleted and guard-banned, yet recommended Q2 option A still needs it | §1.6 Companions bullet; §1.7 TransportCompanions and admin-teleport rows; §4 'New guard'; Question 2; §5 F2 |
| A-006 | Finding | medium | high | verified_source | Six of the module's seven listeners have no stated fate after modules/follow is deleted | §1.1; §1.3 opening; §1.4 stop table; §5 F1 |
| A-007 | Finding | medium | high | verified_source | Pack migration changes trigger and secret-exit handling while claiming 'packs move as before', and re-homes pack rules | §1.3 steps 6-7; §1.7 pack row; §3 item 9; §5 F4 |
| A-008 | Finding | medium | high | verified_source | §1.6 says teleports end follow 'as today', but today a mob mover's followers stay mapped | §1.6 first bullet; §1.4 follow row ('the leader teleports') |
| A-009 | Finding | medium | high | verified_source | Sensed-shadower memory is session-only while FollowersOff and shadow targets are saved; Q6 fails after relog or reboot | §2 'Sensed' paragraph; §1.8; Decisions row 'Sensed memory lives in actions/shadow.go, per target, for the session' |
| A-010 | Finding | medium | high | verified_source | No test plan for new behaviour: Followers table, catch-up timing, sensed memory, dedupe and bug repros | §4; §5 'hands-on test before merge'; §1.2 one-listing sentence; §1.5 Rejoin; §2 Sensed; Facts V6/V15/V26/V40 |
| A-011 | Finding | medium | medium | verified_source | Spec narrows the owner's 'track to leader for all following' to companions and walking only, without recording it | 'What started it'; §1.5 opening; §1.4 follow row; Decisions table; Question 2 recommendation |
| A-012 | Finding | medium | medium | verified_source | Shadow-follow logic split across three packages; the 'sensed while off loses you' rule has no assigned home | §1.1 rationale; §1.7 shadow row; §2 shadower row and 'Sensed' paragraph; §5 F3 |
| A-013 | Finding | low | medium | verified_source | Bonded companion has two owners of its path and two rejoin timers (FollowRejoinRounds vs RescueRounds) | §1.5 'Track' and 'The bonded companion' bullets; Question 4 |
| A-014 | Finding | low | medium | verified_source | Party members get no notice when join or promotion silently changes whether they walk under the leader's Followers… | §2 party row; §1.2 'read at step time'; V8 party events |
| A-015 | Finding | low | medium | verified_source | Fork and shadow guards weaken: name-only bans and an unpinned shadow site after the follow pass moves | §4 'New guard' paragraph; §4 shadow guard row (F3) |
| A-016 | Finding | low | medium | verified_source | Plan split: F1 includes Followers-off checks before the setting exists in F3; Q1/Q2 unresolved but baked into F1/F2 | §5 F1, F2, F3; §1.3 steps 1 and 3; §1.6; Questions 1-2 |
| A-017 | Concern | medium | medium | target_text_only | Party-before-shadow listing order gives a shadowing party member the menu break-off and Followers-off skip | §1.2 kind order and one-listing; §1.3 steps 3 and 5; Decisions row 'One listing per follower' |
| A-018 | Concern | medium | medium | target_text_only | Cross-mover double step: a follower linked to two movers in one chain may get two queued steps | §1.2 one-listing sentence; §1.4 'Following your own leader is harmless'; §1.3 step 7 |
| A-019 | Concern | medium | medium | target_text_only | Adjacency decides walk vs teleport, so arrest or script moves into an adjacent room pull party members along | §1.3 step 1; §1.6 teleport list |
| A-020 | Concern | medium | medium | target_text_only | Rejoin via mob `go <roomId>` may not relocate when an exit route exists (rooted, tired, secret door) | §1.5 Rejoin bullet; Decisions row 'Rejoin is the mob's own go <roomId>' |
| A-021 | Concern | medium | medium | target_text_only | Fate of companions left away under Followers off (or mid catch-up) across owner logout, login and reboot is unstated | §1.8 Persistence; §2 companions row; §1.5 |
| A-022 | Concern | medium | medium | target_text_only | 'Sensed' counts only a passing ShadowSenseRoll; other perception paths (spotted, search) are not recorded | §2 'Sensed' paragraph |
| A-023 | Concern | medium | medium | target_text_only | Rewritten transport and pack tests may drop HoldPosition, aggro-clear, light and budget assertions | §4 rows for companion_follow_test.go (F2) and pack_roaming_test.go (F4) |

## Findings (Actionable)

### A-001: Catch-up records have no end condition besides arrival or rejoin (logout, death, dismissal, charm expiry, reboot)
- **Severity:** `high` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `orphaned state / missing failure cases`
- **Location:** `§1.2 last paragraph; §1.4 companion/charmed row; §1.5 'When it starts', 'Rejoin'; §1.8`
- **Verification Hint:** Search §1.4, §1.5 and §1.8 for any end condition for a catch-up record other than arrival or rejoin.
- **Finding:** §1.2 adds an in-memory catch-up record for each away companion or charmed creature. §1.5 ends a record only when the companion arrives or the rejoin fires. §1.4 says the companion and charmed relationships end "never by the engine" but never ties that to the records. No rule covers owner logout or death, companion death or dismissal, charm expiry, or a reboot mid-track. No round listener is named to drive the 'one round after a step' check or the FollowRejoinRounds timeout. Rejoin can also rip a companion out of a fight, because mob go has no combat refusal (V37). The record is a stored second copy of the relationship, which contradicts §1.2's own claim that there is "no second copy ... to drift".
- **Evidence:** §1.2: "a catch-up record per companion or charmed creature that is away from its owner" alongside "There is no second copy of any of them to drift". §1.4: "dismissal, charm expiry, death; never by the engine". §1.8: "catch-up records are memory only". V37: mob go has no combat refusal.
- **Failure Scenario:** A befriended mob's charm expires mid-track, or the owner dismisses the companion, logs out or dies. The record lives on. FollowRejoinRounds later, `go <ownerRoomId>` relocates a now-hostile or unowned mob into the room with "X enters from nearby.", or sends it to a room the offline owner has left. Or a companion is fighting in the old room and the rejoin relocates it mid-fight.
- **Impact:** Reachable from F2 through ordinary logout, death and charm expiry: mobs end up in illegal states and players see wrong lines.
- **Recommendation:** Give the record no separate lifecycle. Before every advance and rejoin, re-read ownership from the same sources FollowersOf uses (Character.Companions and Charmed, the owner being online, the mob being alive) and drop the record, including any queued pathto, if it no longer holds. Postpone rejoin while the companion is in combat. Name the round listener and test each end condition.
- **Source Findings:** `F-005 (state-data-integrity), F-012 (ruleset-compliance), F-015 (architecture-anti-sprawl), F-022 (hostile-generalist), F-030 (test-integrity), F-039 (intent-requirements)`
- **Adjudication Rationale:** Every Stage 3 reviewer treated these six as one shared root cause. F-005's re-derive fix was preferred. F-022's combat case and F-015's unnamed listener are kept within this item.

### A-002: CmdFollowStep triggers the party line, so follow followers and shadowers would read "You follow the party leader."
- **Severity:** `high` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `internal contradiction / overloaded flag`
- **Location:** `§1.3 step 5 (posture/busy bullet) vs §1.3 step 7; Decisions rows 'Every player step carries CmdFollowStep' and '"You follow the party leader." prints from Go'`
- **Verification Hint:** Compare §1.3 step 5's party-line bullet with step 7's 'every player kind' sentence and V16.
- **Finding:** Step 5 moves "You follow the party leader." into Go and prints it whenever a step carries CmdFollowStep. Step 7 puts CmdFollowStep on every player kind. So a plain `follow` follower (from F1) and a hidden shadower (from F3) would also read the party line. Today the flag does only one thing: it skips the light notice (V16).
- **Evidence:** §1.3 step 5: "printed on `CmdFollowStep` only once Go's checks pass". §1.3 step 7: "Players: `user.CommandFlagged(exit, CmdFollowStep)`; every player kind skips the light notice". V16: "`CmdFollowStep` only skips the light notice".
- **Failure Scenario:** A player not in any party types `follow Kessa`. Kessa walks north. The engine queues north with CmdFollowStep, Go's checks pass, and the follower reads "You follow the party leader." From F3 on, a hidden shadower stepping after its quarry gets the same false party line.
- **Impact:** Wrong text on every non-party player step once F1 ships. In ordinary play this is reachable for the follow kind in F1 and the shadow kind in F3.
- **Recommendation:** Give the party line its own trigger. Either the engine prints it for kind party once the step lands, or the party step passes a party-only flag. CmdFollowStep should keep its single meaning (skip the light notice).
- **Source Findings:** `F-001 (architecture-anti-sprawl)`
- **Adjudication Rationale:** Six Stage 3 reviewers all supported this and none challenged it. The contradiction can be read directly from two adjacent steps of the spec.

### A-003: Followers-off check runs after catch-up starts and is absent from the teleport path, breaking owner ruling Q5
- **Severity:** `high` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `ruling contradiction / illegal state transition`
- **Location:** `§1.3 steps 2-3; §1.5 'When it starts'; §1.6; §2 companions row`
- **Verification Hint:** Read §1.3 steps 2 and 3 with §1.5 'When it starts', §1.6 and the §2 'While off' column.
- **Finding:** §1.3 step 2 starts a catch-up for away companions and charmed creatures before step 3 applies the Followers-off skip. §1.5 'When it starts' (the owner's move, and one round after a failed step) has no Followers check. §1.6's teleport branch never mentions the setting. Neither does companion arrival at login or summon. Owner Q5 says Followers off leaves companions where they are.
- **Evidence:** §1.3 step 2: "Companions and charmed creatures not in the old room start a catch-up (1.5)." Step 3: "if the mover is a player with Followers off, kinds party, follow, companion and charmed skip". §2 Q5: "Followers off leaves your companions where they are until you turn it back on."
- **Failure Scenario:** A player turns Followers off to leave a wolf guarding a room two rooms away, then walks. Step 2 creates a catch-up record and the wolf paths to the owner, or rejoins after FollowRejoinRounds. Or the player recalls, and under Q2 A the carry brings the wolf along. Either way Q5 is broken.
- **Impact:** Once F2 and F3 both ship, a binding owner ruling is broken on ordinary moves.
- **Recommendation:** Put a single Followers-off predicate inside the one function that starts or advances a catch-up and inside the teleport carry, so it can't be reordered away. State the behaviour at login and summon while the setting is off.
- **Source Findings:** `F-006 (state-data-integrity), F-010 (intent-requirements), F-020 (hostile-generalist)`
- **Adjudication Rationale:** Reviewers judged F-006 and F-010 identical, and F-020 the same root cause on the no-exit path. High severity is kept because Q5 is binding and the order is stated explicitly.

### A-004: Catch-up and rejoin extended to befriended mobs, letting a player pull any charmed world mob across zones
- **Severity:** `high` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `unruled behaviour / exploit`
- **Location:** `§1.5 opening and Rejoin bullet; Decisions row 'Befriended creatures count as companions for Followers off'; §2 companions row 'At on'`
- **Verification Hint:** Compare the §1.5 scope sentence with V17, V19 and V22, and with the Q4 quote.
- **Finding:** §1.5 applies catch-up and the relocating rejoin to "companions and charmed creatures". Befriended mobs are charmed but are not companions (V22). Today they move only from the old room through Go's charmed loop (V17). The owner's Q4 ruling quoted in §1.5 speaks only of "a companion". Moving befriended mobs world-wide is new behaviour, and the Decisions table doesn't record it; its only befriended row is about Followers off.
- **Evidence:** §1.5: "For companions and charmed creatures (owner Q4: 'a companion that can't walk after you...')". V17: the charmed loop moves mobs "in the old room". V19: the transport covers companions only. V22: befriend charms without making a companion. V36: `go <roomId>` relocates.
- **Failure Scenario:** A player befriends a local mob, then walks or recalls far away. After FollowRejoinRounds, the engine queues `go <ownerRoomId>` and the mob is relocated into the player's room, with no zone or NPCMayFollowThrough check. Under §2 'At on', turning Followers back on also starts this catch-up for every befriended mob that is away.
- **Impact:** From F2, players can move world NPCs out of place. How much harm this does to quest or zone NPCs depends on which targets befriend accepts, which is unverified.
- **Recommendation:** Limit catch-up and rejoin to KindCompanion. Befriended mobs keep today's rule: they step only from the old room and otherwise stay behind. Alternatively, put the question to the owner.
- **Source Findings:** `F-003 (hostile-generalist)`
- **Adjudication Rationale:** Four Stage 3 reviewers supported or extended this. The scope expansion is proven from the spec text. Only the severity of the quest-NPC harm rests on unshown befriend rules.

### A-005: Instant companion carry deleted and guard-banned, yet recommended Q2 option A still needs it
- **Severity:** `high` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `under-specified design / plan blocker`
- **Location:** `§1.6 Companions bullet; §1.7 TransportCompanions and admin-teleport rows; §4 'New guard'; Question 2; §5 F2`
- **Verification Hint:** Read §1.6, Question 2, the §1.7 table and the §4 guard list side by side.
- **Finding:** §1.7 deletes SetCompanionTransport and the MoveToRoom callback. §1.6 deletes admin teleport's charmed loop. The §4 fork guard bans `TransportCompanions` by name and bans any file outside internal/follow that loops over FindCharmed mobs and queues a command. Question 2's recommended option A, though, keeps companions arriving with the owner at once on recall, death, arrest, ferry boarding and admin teleport. The spec names no mechanism for that carry. It also doesn't say which companions it covers (only those in the old room, or swept and HoldPosition ones too), or whether Followers off applies.
- **Evidence:** §1.7: "`SetCompanionTransport` and the callback deleted". §4 guard fails when "`TransportCompanions`, `SetCompanionTransport`" return. Q2 A: "they come with you at once, as now, reading \"Your wolf rejoins you.\"". §1.6: "Question 2 decides".
- **Failure Scenario:** The owner picks A. The F2 author has two bad options. One is to rebuild the carry under a new name, which copies the deleted fork and defeats the guard's purpose. The other is to leave companions to catch up, which is option B by accident and leaves them on the ferry dock (V44). Either way, a swept or held companion may be wrongly pulled along or wrongly left behind.
- **Impact:** F2 cannot be planned from the spec. There is a real risk of a hidden second transport fork, which is the drift the unification is meant to remove.
- **Recommendation:** Make Q2 a blocker for F2. Under A, name one carry branch inside the engine's no-exit handling. Say which companions it covers, that it respects HoldPosition and the boss sweep, and that Followers off applies. Exempt that one site in the guard.
- **Source Findings:** `F-002 (architecture-anti-sprawl), F-009 (hostile-generalist)`
- **Adjudication Rationale:** F-002 and F-009 have one root cause; every Stage 3 reviewer flagged them as shared. The Followers-off part of the gap is merged with the ordering finding.

### A-006: Six of the module's seven listeners have no stated fate after modules/follow is deleted
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `under-specified contract`
- **Location:** `§1.1; §1.3 opening; §1.4 stop table; §5 F1`
- **Verification Hint:** Compare V2's listener list against §1.3, §1.4 and the §1.7 mapping table.
- **Finding:** V2 lists seven listeners: RoomChange, PlayerDespawn, MobDeath, PlayerDeath, MobIdle (first), PartyUpdated and NewRound. The spec accounts only for RoomChange (§1.3) and PartyUpdated (onPartyChange deleted, §1.4). The §1.4 stop rules still depend on death, despawn and expiry handling. MobIdle's cancel keeps following mobs from wandering. Who registers these listeners once the package is no longer a module is also unstated.
- **Evidence:** V2: "seven listeners: RoomChange, PlayerDespawn, MobDeath, PlayerDeath, MobIdle (first), PartyUpdated, NewRound". §1.3: "One RoomChange listener, `follow.OnRoomChange`". §1.4 follow: "expiry; either side dies or leaves the game".
- **Failure Scenario:** The F1 plan registers only OnRoomChange. A followed player logs out and the edge stays in the map, a typed follow period never expires, and a following mob wanders off on its idle tick between leader moves. Module tests that call handlers directly still pass.
- **Impact:** F1 cannot be planned without guessing. The §1.4 stop rules for every follow edge depend on it.
- **Recommendation:** List each V2 listener with its fate (kept in internal/follow and registered from hooks.RegisterListeners, or deleted). Add a test per stop path that goes through registration.
- **Source Findings:** `F-004 (ruleset-compliance)`
- **Adjudication Rationale:** A Stage 3 challenge noted that §1.2 moves the maps and §4 moves the module tests, so the handling would most likely move too. Severity lowered from high to medium; the omission itself is confirmed.

### A-007: Pack migration changes trigger and secret-exit handling while claiming 'packs move as before', and re-homes pack rules
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `silent behaviour change / duplicated logic`
- **Location:** `§1.3 steps 6-7; §1.7 pack row; §3 item 9; §5 F4`
- **Verification Hint:** Compare V34 with §1.3 steps 6-7, the §1.7 pack row and §5 F4.
- **Finding:** V34 says pack followers move only on the alpha's wander and learn secret exits. §1.7 steps packmates on every RoomChange of the alpha (hunt, flee, chase). §1.3 step 6 makes a packmate leave the pack when NPCMayFollowThrough refuses. Step 7 keeps MovePackFollowers' cost check and wander budget but deletes the function, so mobs-package pack rules get copied into internal/follow. §3 item 9 and F4 say nothing visible changes.
- **Evidence:** V34: "Pack followers move at the alpha's wander ... with a cost check and secret-exit learning". §1.3 step 6: "a packmate leaves the pack". §1.7: "stepped on the alpha's RoomChange; `mobs.MovePackFollowers` deleted". F4: "nothing new; NPC groups move as before".
- **Failure Scenario:** A pack alpha flees or hunts through an exit and the whole pack now chases it. An alpha that wanders through a secret exit loses its packmates for good. If the copied budget check is dropped, packs roam past MaxWander 0.
- **Impact:** Player-visible changes to pack behaviour and combat balance in F4, with no ruling behind them and a PR mislabelled as having no visible change.
- **Recommendation:** Keep the pack step tied to the alpha's wander, keep secret-exit learning, and keep the eligibility/budget predicate in mobs for the engine to call. Delete only the movement loop. Otherwise list the changes in §3 and ask the owner.
- **Source Findings:** `F-016 (architecture-anti-sprawl), F-021 (hostile-generalist)`
- **Adjudication Rationale:** Stage 3 support across charters, and these two were linked as one pack-migration root cause. Both are proven from the spec text against V34.

### A-008: §1.6 says teleports end follow 'as today', but today a mob mover's followers stay mapped
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `internal contradiction / silent behaviour change`
- **Location:** `§1.6 first bullet; §1.4 follow row ('the leader teleports')`
- **Verification Hint:** Read V3 alongside §1.6's first bullet.
- **Finding:** V3 says that on a teleport, `follow lose` is queued only for a player mover, and a mob mover's followers are left mapped. §1.6 applies 'follow ends' to every mover and labels it unchanged. It also sends the `follow lose` answer to the mover, which a mob cannot read.
- **Evidence:** V3: "no exit (a teleport) queues `follow lose` on a player mover; a mob mover's followers are left mapped". §1.6: "`follow` ends, as today (V3)".
- **Failure Scenario:** A player follows an escort mob that a script relocates. Read one way, the follow now ends, which is a new behaviour labelled as unchanged. Read the other way, it stays mapped. The plan author has to pick one.
- **Impact:** Players following mobs see different behaviour depending on which reading the plan takes. How often this happens is unknown.
- **Recommendation:** State explicitly what happens to a mob mover's followers on a teleport, say who receives which line, and record it in Decisions and §3 if it changes.
- **Source Findings:** `F-013 (ruleset-compliance), F-037 (hostile-generalist)`
- **Adjudication Rationale:** Duplicates; the contradiction between the spec's own fact table and its claim is proven. Medium was the majority calibration.

### A-009: Sensed-shadower memory is session-only while FollowersOff and shadow targets are saved; Q6 fails after relog or reboot
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `persistence / ruling contradiction`
- **Location:** `§2 'Sensed' paragraph; §1.8; Decisions row 'Sensed memory lives in actions/shadow.go, per target, for the session'`
- **Verification Hint:** Compare the §2 'Sensed' paragraph with the FollowersOff persistence line and §1.8.
- **Finding:** §2 keeps the sensed set in memory and clears it when the target leaves the game. FollowersOff is saved, and §1.8 says a shadow's target is in saved misc data. After a relog or reboot, a shadower the target already sensed counts as unsensed. Its restored shadow carries on, and if the shadow ends it can start a new one, even though Followers is still off. Q6 says a sensed shadower "can't start shadowing you again".
- **Evidence:** §2: "for the session (memory, cleared when the target leaves the game)". §2: "FollowersOff bool (yaml:\"followers_off,omitempty\")". §1.8: "a shadow's target is in saved misc data".
- **Failure Scenario:** Kessa senses Bram, turns Followers off, and Bram's shadow ends. Kessa relogs. FollowersOff is still true, but ShadowSensedBy now returns false. Bram runs `shadow Kessa` and succeeds.
- **Impact:** Q6 fails without any sign to the player on any relog or reboot.
- **Recommendation:** Use the Decisions table's own fallback: save the ids of sensed player shadowers on the target (mob ids can stay memory only). Or state the exception and get the owner to accept it.
- **Source Findings:** `F-011 (intent-requirements), F-014 (state-data-integrity), F-027 (ruleset-compliance)`
- **Adjudication Rationale:** Every Stage 3 reviewer flagged these three as one persistence asymmetry. A plain relog is enough to trigger it, not only a reboot.

### A-010: No test plan for new behaviour: Followers table, catch-up timing, sensed memory, dedupe and bug repros
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `missing verification strategy`
- **Location:** `§4; §5 'hands-on test before merge'; §1.2 one-listing sentence; §1.5 Rejoin; §2 Sensed; Facts V6/V15/V26/V40`
- **Verification Hint:** Compare the §2 Followers table rows and §1.5 against the §4 test table.
- **Finding:** §4 lists only existing tests that move or get rewritten, plus a name-based guard. No test is named for: the five-row Followers table (at off, while off, at on); catch-up and rejoin timing; ShadowSensedBy; the companion/charmed one-listing (every companion is also charmed, V20); fleeing-leader party steps; line order. The bug fixes rest on 'derived' facts (V6, V15, V26, V40) with no failing-on-master repro required. Sense rolls and round-count timing need deterministic hooks, and none are named. For F1 to F3 the only proof named is a hands-on test before merge.
- **Evidence:** §4: "These change with the plan that changes the behaviour they pin." Facts preamble: "'Derived' marks a conclusion from reading code order, not from a test or a run." V20: every player companion is charmed. Only `TestFollowLight_APartyWalkingTogetherKeepsTheFollow` is named for one-listing.
- **Failure Scenario:** In F3, Followers off ends follows but party steps are never skipped, and no test exists to catch it. In F2, KindCharmed is built without excluding companions, so a wolf gets north queued twice and overshoots, while the rewritten transport tests still pass. A rejoin off-by-one that resets on re-aim ships because nobody drives the rounds.
- **Impact:** Binding rulings Q1, Q5 and Q6 could ship broken with every suite green.
- **Recommendation:** Add a test matrix to §4. Name at least one test for each §2 row and each §1.4 stop path, plus an exactly-one-queued-step test for a summoned companion. Require repro tests that fail on master for bugs 1 and 2 and drive the queued command to completion. Inject or force the sense roll, and drive rounds through NewRound so the test asserts no rejoin at N-1 and a rejoin at N.
- **Source Findings:** `F-007 (test-integrity), F-008 (test-integrity), F-031 (test-integrity), F-032 (test-integrity)`
- **Adjudication Rationale:** Stage 3 challenges argued that F-007's double step is forbidden by the spec's own definitions (so it is a test gap, not a design defect) and that F-008 is overrated, since tests are normally written in the plan PRs. Merged and calibrated to medium.

### A-011: Spec narrows the owner's 'track to leader for all following' to companions and walking only, without recording it
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `requirement scope`
- **Location:** `'What started it'; §1.5 opening; §1.4 follow row; Decisions table; Question 2 recommendation`
- **Verification Hint:** Compare the verbatim request in 'What started it' with §1.5, the Decisions table and the Q2 recommendation.
- **Finding:** The owner asked to 'use the same code for all following, basically track to leader if possible when you fall behind instead of teleporting'. §1.5 gives catch-up only to companions and charmed creatures. A party member or `follow` follower who is refused a step is left behind for good. Q2's recommendation also reads the ruling as covering walking only. Neither narrowing is entered in the Decisions table.
- **Evidence:** Owner: "use the same code for all following, basically track to leader if possible when you fall behind instead of teleporting like conmpanions do now". §1.5: "For companions and charmed creatures". Q2: "The ruling was about companions appearing beside you as you walk".
- **Failure Scenario:** A party member is fighting when the leader walks on. Their queued step is refused, no catch-up exists for them, and they never rejoin the walk on their own. The owner approves Q2 A without seeing that it keeps the teleporting they asked to remove.
- **Impact:** An owner request may be only partly met, with no record of the choice.
- **Recommendation:** Add Decisions rows stating that player followers get no catch-up, and that Q2 A is an exception to the owner's quote, with reasons. Quote the owner in Q2.
- **Source Findings:** `F-024 (intent-requirements), F-044 (intent-requirements)`
- **Adjudication Rationale:** A Stage 3 reviewer linked the two narrowings. Both are verified from the text. This is a documentation and decision gap rather than a runtime defect.

### A-012: Shadow-follow logic split across three packages; the 'sensed while off loses you' rule has no assigned home
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `scattered responsibility`
- **Location:** `§1.1 rationale; §1.7 shadow row; §2 shadower row and 'Sensed' paragraph; §5 F3`
- **Verification Hint:** Compare the §1.7 shadow row with §2's 'one sensed during the shadow' clause and §1.1's rationale.
- **Finding:** After F3, the shadow step is in internal/follow, the arrival and sense pass stays in hooks, and the sensed memory plus the start refusal are in actions. §2's rule that a shadower sensed during the shadow loses you at that moment has to go into the hooks arrival pass, but neither §1.7 nor F3 assigns it there. §1.1 rejects actions as the engine's home because it would hold state, then §2 adds session state with despawn cleanup to actions.
- **Evidence:** §1.7: "the arrival pass (V28) stays in `hooks`". §2: "one sensed during the shadow loses you at that moment". §1.1: "It cannot live in `actions`: it holds state and listeners".
- **Failure Scenario:** The F3 implementer updates the engine and actions.Shadow but not the hooks arrival pass. A shadower sensed while Followers is off keeps shadowing, which breaks Q6.
- **Impact:** A Q6 path that is reachable in F3 has no owner, and shadow behaviour can drift across packages.
- **Recommendation:** Move the arrival pass into internal/follow with the step, or state in F3 that the arrival pass calls ShadowSensedBy and EndShadow when Followers is off, and pin both sites in the guard.
- **Source Findings:** `F-017 (architecture-anti-sprawl)`
- **Adjudication Rationale:** Supported in Stage 3 and not challenged. The unassigned rule is visible in the spec text.

### A-013: Bonded companion has two owners of its path and two rejoin timers (FollowRejoinRounds vs RescueRounds)
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `conflicting state owners`
- **Location:** `§1.5 'Track' and 'The bonded companion' bullets; Question 4`
- **Verification Hint:** Read the §1.5 'The bonded companion' bullet against the 'Track' bullet and V25.
- **Finding:** §1.5 keeps holdFollow as the hold during a module errand, re-aims the catch-up on each owner move, and has headBack's last resort call the engine's rejoin. The spec doesn't say whether the hold stops a catch-up record from being created or only from stepping. So a re-aim could overwrite the errand path, and both the engine's FollowRejoinRounds and the module's RescueRounds (90) can fire on the same mob.
- **Evidence:** §1.5: "Each owner move during a catch-up re-aims it"; "`holdFollow` stays as the hold ... for the catch-up"; "`headBack`'s last resort calls the engine's rejoin". V25: RescueRounds default 90.
- **Failure Scenario:** With the module on, the owner walks during a headBack errand. The engine replaces the errand path, or rejoins after 15 rounds while headBack also rescues at 90, which relocates the mob twice.
- **Impact:** Limited to servers that enable the bonded module, which is off by default (V25).
- **Recommendation:** State that HoldPosition and holdFollow block creating a catch-up record, and that RescueRounds governs bonded companions (or retire RescueRounds).
- **Source Findings:** `F-028 (state-data-integrity), F-042 (ruleset-compliance)`
- **Adjudication Rationale:** Same bonded-module overlap, so merged. Severity is low because the module ships off.

### A-014: Party members get no notice when join or promotion silently changes whether they walk under the leader's Followers…
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `player-visible gap`
- **Location:** `§2 party row; §1.2 'read at step time'; V8 party events`
- **Verification Hint:** Look in §2's party row for any mention of join or promotion.
- **Finding:** Party walking is decided by the current leader's saved FollowersOff at step time. Members are told only when the leader toggles the setting. A promotion to a leader with a different setting, or joining a party whose leader has Followers off, changes walking with no line.
- **Evidence:** §2 party lines exist only in the 'At off' and 'At on' columns. V8 lists joined and promotion events. Step 3 skips party when the mover has Followers off.
- **Failure Scenario:** Leader A with Followers off promotes B, who has it on. Members who were told 'You stay put' start walking with no line. The reverse makes walking look broken.
- **Impact:** Reachable once F3 ships. Party walking looks broken and nothing explains why.
- **Recommendation:** Send the existing on/off line on join and on promotion when the effective state differs. Show the leader's setting in `party` output.
- **Source Findings:** `F-038 (hostile-generalist), F-043 (state-data-integrity)`
- **Adjudication Rationale:** Stage 3 flagged a shared root: notice is tied to the toggle event, not to a change in the effective state.

### A-015: Fork and shadow guards weaken: name-only bans and an unpinned shadow site after the follow pass moves
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `guard weakening`
- **Location:** `§4 'New guard' paragraph; §4 shadow guard row (F3)`
- **Verification Hint:** Compare §4's guard description with V31.
- **Finding:** The new fork guard matches only deleted names and one FindCharmed loop pattern. A renamed RemoveMob/AddMob transport or a new party loop in Go would pass it. §4 says the shadow guard's site and reader list 'move to the engine' but not how the 'one ShadowTargetOf( and one .Command(' pin survives in a package that issues commands for every kind.
- **Evidence:** §4: the guard fails when "a deleted fork comes back ... or when a file outside `internal/follow` loops over `FindCharmed` mobs". V31: one ShadowTargetOf( and one .Command( pinned.
- **Failure Scenario:** The F3 guard is retargeted with its command count removed, and a second shadow step path that calls BreakOffMenuToFollow (revealing the shadower) later goes unnoticed. Or a future `moveCompanionsWithOwner` brings back teleporting companions while the guard stays green.
- **Impact:** Only future code is affected and no shipped behaviour regresses, so the severity is low.
- **Recommendation:** Pin one ShadowTargetOf( reader in the FollowersOf builder, and one CmdFollowStep / mob exit-step caller in internal/follow. Add a behaviour test showing a shadower with a menu open steps silently. Settle the allowed carry sites once Q2 and the party-line fix are decided.
- **Source Findings:** `F-033 (test-integrity), F-035 (test-integrity)`
- **Adjudication Rationale:** Several reviewers challenged F-035's severity as future-code only. Merged with F-033's guard-pin gap at low.

### A-016: Plan split: F1 includes Followers-off checks before the setting exists in F3; Q1/Q2 unresolved but baked into F1/F2
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `plan split`
- **Location:** `§5 F1, F2, F3; §1.3 steps 1 and 3; §1.6; Questions 1-2`
- **Verification Hint:** Compare §5 with §1.3 steps 1 and 3, §1.6 and the Questions section.
- **Finding:** F1 ships 'the step rule', which includes step 3 (Followers off), and the §1.4 follow stop row lists Followers off, but the setting only arrives in F3. Step 1 and F1's player-visible summary assume Q1 answer A. §1.6 leaves F2's teleport behaviour to Q2. F3 bundles the shadow-kind migration with the setting the deck plans wait on.
- **Evidence:** F1: "the step rule and stop rules for kinds follow and party ... (plus flee, by Question 1)". §1.3 step 1: "walk and flee alike ... see Question 1". §1.6: "Question 2 decides". Status: "Nothing here is approved yet."
- **Failure Scenario:** F1 is written against Q1 answer A and the owner picks B, so party needs an exception nobody designed. Or F1 lands a partial FollowersOff field with no UI.
- **Impact:** Rework and scope creep across PRs. Process risk, not a runtime defect.
- **Recommendation:** Get Q1 and Q2 ruled before planning F1 and F2. State that F1 and F2 contain no Followers-off code, and list every FollowersOff check point in F3 behind one predicate. Consider splitting the setting from the shadow-kind migration.
- **Source Findings:** `F-036 (architecture-anti-sprawl), F-040 (intent-requirements), F-041 (ruleset-compliance)`
- **Adjudication Rationale:** All three concern open questions and Followers-off scope leaking across the plan boundaries, so merged.

## Concerns (Investigate)

### A-017: Party-before-shadow listing order gives a shadowing party member the menu break-off and Followers-off skip
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `internal contradiction`
- **Location:** `§1.2 kind order and one-listing; §1.3 steps 3 and 5; Decisions row 'One listing per follower'`
- **Verification Hint:** Read §1.2's kind order against §1.3 steps 3 and 5 and the Decisions row 'One listing per follower'.
- **Finding:** Under the one-listing order, a party member who is also shadowing the leader is listed as KindParty. So BreakOffMenuToFollow runs, which the spec withholds from shadowers so they are not revealed. Under Followers off the member is skipped, although Q6 says an unsensed shadower carries on. The Decisions row claims the order only changes which line a double follower reads.
- **Evidence:** §1.3 step 5: break-off "for kinds party and follow. Not for a shadower: its three lines would name a hidden shadower". Step 3: "an unsensed one steps".
- **Failure Scenario:** A hidden party member shadowing the leader has a menu open when the leader walks. The break-off lines name the member to the room.
- **Impact:** Hidden status leaks, and Q6 is broken in an F3 case (frequency unknown).
- **Recommendation:** When a follower matches KindShadow and another kind, apply the shadow rules, or say that starting a shadow removes the character from the party walk. Add a test for this overlap.
- **Source Findings:** `S3-001 (hostile-generalist)`
- **Adjudication Rationale:** A Stage 3 new finding that was not peer-challenged, so it defaults to Tier 2.

### A-018: Cross-mover double step: a follower linked to two movers in one chain may get two queued steps
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `cross-component interaction`
- **Location:** `§1.2 one-listing sentence; §1.4 'Following your own leader is harmless'; §1.3 step 7`
- **Verification Hint:** For the author: write a test where L leads a party, P follows member X, L walks once, and assert P's room after the queues drain.
- **Finding:** FollowersOf removes duplicates only within one mover's list, and steps are queued commands. A party member P who also follows member X can be queued once by L's RoomChange and again by X's RoomChange before P's first step runs. Today movingWithParty skips this case, and the spec deletes it.
- **Evidence:** §1.2: "A party member who also typed `follow <leader>` steps once... This replaces `movingWithParty`". V6 cites Command queuing. V10 shows following a non-leader party mate.
- **Failure Scenario:** L walks north. Both X and P are queued north. X steps first, its RoomChange finds P still in the old room and queues a second north, and P ends up two rooms ahead of the party.
- **Impact:** Party members get split off. Depends on queue drain order, which is not shown (derived).
- **Recommendation:** Add a per-follower pending-step marker for the move chain, cleared when the step runs, and test it by draining the queues.
- **Source Findings:** `F-018 (hostile-generalist)`
- **Adjudication Rationale:** Supported and extended in Stage 3. The failure depends on queue ordering that the spec does not show, so it stays Tier 2.

### A-019: Adjacency decides walk vs teleport, so arrest or script moves into an adjacent room pull party members along
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `fragile assumption`
- **Location:** `§1.3 step 1; §1.6 teleport list`
- **Verification Hint:** For the author: grep MoveToRoom callers (arrest, scripts, traps) and check whether any destination is joined to its source by an exit.
- **Finding:** Step 1 treats any move between rooms joined by an exit as a walk. Arrest, script or trap moves made with MoveToRoom into an adjacent room would then step party members (new; today the party loop is Go-only), and companions and charmed creatures would walk in after the leader. A Stage 3 challenge noted that the follow kind already behaves this way (V3) and companions are already carried (V18), so the real regression is mainly the party kind.
- **Evidence:** §1.3 step 1: "No exit means a teleport... Every move with an exit counts". The Decisions alternative: "Pass the typed exit through the RoomChange".
- **Failure Scenario:** A leader is arrested into a cell next to the guardhouse, and party members queue the exit and walk into the cell.
- **Impact:** Players are pulled into rooms they did not choose. How often depends on content adjacency (frequency unknown). This mechanism would also be needed to implement Q1 answer B.
- **Recommendation:** Carry the move cause or exit on the RoomChange event (the spec's own alternative) and treat every other MoveToRoom as a teleport.
- **Source Findings:** `F-019 (hostile-generalist)`
- **Adjudication Rationale:** Reachability depends on unshown content adjacency. Stage 3 narrowed the scope to mainly the party kind.

### A-020: Rejoin via mob `go <roomId>` may not relocate when an exit route exists (rooted, tired, secret door)
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `under-specified failure case`
- **Location:** `§1.5 Rejoin bullet; Decisions row 'Rejoin is the mob's own go <roomId>'`
- **Verification Hint:** For the author: read mobcommands/go.go:70-121 to see what go <roomId> does when an exit route reaches the target room.
- **Finding:** V36 says mob `go <roomId>` relocates only when no exit reaches the room. §1.5 relies on it to relocate in every case, including the rooted, tired and shut-door cases the catch-up was started for. Where a route exists, go may walk it (possibly through unfound secret exits) or fail the same way.
- **Evidence:** V36: "A mob's `go <roomId>` to a room no exit reaches relocates it". §1.5: "queues the mob's own `go <ownerRoomId>` (V36), which relocates it".
- **Failure Scenario:** A rooted wolf is one room from its owner. After FollowRejoinRounds, go does not relocate it because an exit reaches the room, and the wolf never finds its owner, which breaks Q4.
- **Impact:** A companion can stay lost for good. Depends on go's path-exists branch, which is not shown.
- **Recommendation:** Call the relocation directly with the same two lines, whatever the room's adjacency.
- **Source Findings:** `F-023 (intent-requirements), F-026 (ruleset-compliance)`
- **Adjudication Rationale:** Reviewers agreed these are duplicates. The outcome depends on unshown go.go behaviour, so Tier 2.

### A-021: Fate of companions left away under Followers off (or mid catch-up) across owner logout, login and reboot is unstated
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `persistence round-trip`
- **Location:** `§1.8 Persistence; §2 companions row; §1.5`
- **Verification Hint:** For the author: check the companion spawn and despawn path in the login and logout flow, then state the result in §1.8.
- **Finding:** FollowersOff and Companions are saved, and catch-up records are memory only. The spec doesn't say whether an away companion stays in the world while its owner is offline, or respawns beside the owner at login, which would silently break 'stay where they are' while the setting is still off.
- **Evidence:** §1.8: "companions are saved (V23) ... catch-up records are memory only". §2 while off: "they stay where they are".
- **Failure Scenario:** The owner leaves the wolf two rooms away with Followers off and logs out. Either the wolf is left as an orphaned charmed mob, or it respawns beside the owner, which contradicts the saved setting.
- **Impact:** Player-visible behaviour the rulings never covered, left to the plan to decide. Depends on unshown spawn and despawn code.
- **Recommendation:** Add one rule to §1.8 (for example: away companions despawn with the owner and spawn with them at login whatever the setting), or ask the owner.
- **Source Findings:** `F-029 (state-data-integrity)`
- **Adjudication Rationale:** The outcome depends on unshown login and logout code, so Tier 2.

### A-022: 'Sensed' counts only a passing ShadowSenseRoll; other perception paths (spotted, search) are not recorded
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `silent decision`
- **Location:** `§2 'Sensed' paragraph`
- **Verification Hint:** For the author: grep the hidden-detection paths (search, see-hidden, the spotted branch in RoomChange_ShadowFollow.go) and decide which should record sensed.
- **Finding:** §2 reads the owner's 'Sensed = perceived' as only the ShadowSenseRoll result. Other ways a target perceives a hidden shadower, such as the arrival pass's 'You've been spotted' branch or search, do not feed ShadowSensedBy. The spec makes this choice without asking.
- **Evidence:** §2: "'Sensed' (owner Q6: 'Sensed = perceived'). ShadowSenseRoll already returns whether the target sensed the shadower".
- **Failure Scenario:** A shadower is spotted and its shadow ends. It hides again and starts a new shadow while the target has Followers off, because nothing recorded it as sensed.
- **Impact:** A shadower the target clearly perceived can shadow them again despite Q6. Other detection paths are not shown.
- **Recommendation:** List which detection paths count as perceived, feed them all into one sensed store, or ask the owner.
- **Source Findings:** `F-025 (intent-requirements)`
- **Adjudication Rationale:** No challenge was raised. Whether other perception paths exist is unverified.

### A-023: Rewritten transport and pack tests may drop HoldPosition, aggro-clear, light and budget assertions
- **Severity:** `medium` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `weakened assertions on rewrite`
- **Location:** `§4 rows for companion_follow_test.go (F2) and pack_roaming_test.go (F4)`
- **Verification Hint:** For the author: grep -n 'HoldPosition\|aggro\|Wander' in internal/hooks/companion_follow_test.go and internal/mobs/pack_roaming_test.go and map each hit to a planned engine test.
- **Finding:** The ten TestTransportCompanions_* tests and the companion-light test 'become engine walk and catch-up tests', and the five TestMovePackFollowers_* tests are deleted in F4. The spec does not map the assertions they carry today (HoldPosition skip, aggro clear, the companion's own light, cost check, MaxWander 0) to new tests.
- **Evidence:** §4: "TestTransportCompanions_* (ten) ... become engine walk and catch-up tests". §1.3 step 5 keeps HoldPosition and clearAggroIfTargetAbsent. Step 7 keeps the cost check and wander budget.
- **Failure Scenario:** The engine forgets HoldPosition and a held bonded companion walks off while its owner sneaks. The rewritten tests only check arrival, so they pass.
- **Impact:** Behaviour the spec says it keeps can regress unseen. The contents of today's tests are not shown.
- **Recommendation:** For each deleted or rewritten test, list the assertion it carries and the new test that keeps it.
- **Source Findings:** `F-034 (test-integrity)`
- **Adjudication Rationale:** Relies on unshown test contents. Kept separate from the verified pack-migration finding.

## Observations (Informational)

_None._

## Coverage & Blind-Spot Audit

**Overall Assessment:** The review covered the task's asks thoroughly: contradictions with the rulings (Q4, Q5, Q6), internal contradictions (the CmdFollowStep line, V3 vs §1.6, pack 'as before'), missing failure cases (logout, death, reboot, combat on rejoin), silent decisions (befriended scope, sensed definition, mob teleports), plan-split problems and under-specification. The main blockers before plans can be written are: the Q2 carry being deleted while still needed; the Followers-off gate order; the missing catch-up lifecycle; and the unstated fate of six listeners.

### Charter Coverage

| Charter | Status | Notes |
| --- | --- | --- |
| intent-requirements | covered | Found the ruling narrowing (F-024/F-044), the ordering conflict with Q5, the Q6 reboot gap, the rejoin mechanism issue and the plan-split dependency on Q1 and Q2. |
| ruleset-compliance | covered | Found the unaccounted listeners, the V3 mislabel, Q1 being baked in, the bonded timer overlap and the sensed persistence gap. |
| architecture-anti-sprawl | covered | Found the overloaded CmdFollowStep flag, the guard banning the needed carry, pack rule duplication, the shadow logic split and catch-up state lifecycle. |
| hostile-generalist | covered | Found the befriended relocation exploit, the cross-mover double step, adjacency-as-walk, pack behaviour drift, teleport Followers-off gaps and leadership notices. S3-001 was added in Stage 3. |
| test-integrity | covered | Found the missing new-behaviour test matrix, derived bug baselines, nondeterministic timing, guard weakening and assertion loss on rewrite. |
| state-data-integrity | covered | Found orphaned catch-up records, the Followers-off ordering, sensed versus saved asymmetry, bonded path ownership, logout persistence of away companions and leadership-derived state. |

### Blind Spots

- No reviewer had workspace access. Claims about go.go's path-exists branch, MoveToRoom callers' adjacency, befriend's target rules and companion spawn at login stay unverified.
- Zone-change behaviour for the follow and party kinds (cross-zone exits, zone resets) was barely examined beyond F-039's passing mention.
- Sleep and posture rules (step 5) were accepted as stated. No reviewer probed whether waking a sleeping companion or charmed mob differs from waking a player.

### Recommended Follow-ups

- Get owner rulings on Q1 and Q2 before writing the F1 and F2 plans.
- Rewrite §1.3 so a single Followers-off predicate gates the step, catch-up start and teleport carry.
- Add a catch-up lifecycle rule that re-derives ownership before each advance or rejoin, and add a §4 test matrix covering every §2 row and every §1.4 stop path.
- For the author: read mobcommands/go.go to confirm the rejoin relocation behaviour when an exit route exists.

## Dismissed Candidates

_None._
