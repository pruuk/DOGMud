# Skeptics' Council Review Report

## Run Metadata
- **Mode:** `car`
- **Target:** `diff:origin/master..HEAD`
- **Provider:** `claude`
- **Charters:** ruleset-compliance, intent-requirements, architecture-anti-sprawl, hostile-generalist, test-integrity, product-ux-design
- **Rules:** `docs/superpowers/plans/2026-12-18-follow-unification-f3c-sensed-shadower.md`, `docs/superpowers/specs/2026-12-14-follow-unification-design.md`
- **Target Kind:** `code`
- **Scope Tier:** `large`
- **Panel Cap:** 6
- **Matched Signals:** docs/, help text, secret, specs, unmarshal
- **Duration:** 6m 40s
- **Completed At:** `2026-12-18T17:04:00Z`
- **Summary:** 10 Findings (Actionable), 1 Concerns (Investigate), 1 Observations (Informational), 0 Dismissed

### Warnings
- stopped staging surrounding repo files: reached max_staged_files cap (500) before repo/internal/characters/quest_early_test.go
- staging caps dropped 1592 prioritized file(s) (touched_tests=1592): "internal/characters/quest_early_test.go", "internal/characters/quest_shelf_test.go", "internal/characters/quest_step_counts_test.go", "internal/characters/questcooldown_test.go", "internal/characters/questflags_test.go" (+1587 more); narrow focus_paths or split the diff

## Panel Snapshot

- **ruleset-compliance** (`covered`): Checked the code and docs against the plan and spec. Raised F-010, F-011 and F-016, all upheld, and challenged 13 findings.
- **intent-requirements** (`covered`): Checked acceptance criteria and test evidence against the spec. Raised F-001 and F-009, both upheld after merging, and clarified what owner options A and B mean for F-005.
- **architecture-anti-sprawl** (`covered`): Raised F-006, kept as an optional observation, and F-013, kept as a concern because the mob despawn callers are not staged.
- **hostile-generalist** (`partial`): Raised F-007 and F-008, both upheld after merging. Looked for leaks to the quarry and found none in staged code, but the usercommands go.go wrapper around entry detection was not staged.
- **test-integrity** (`covered`): Raised F-002, F-003, F-004, F-005 and F-012, all upheld after merging. The mutation checks were reasoned from source and not run.
- **product-ux-design** (`covered`): Raised F-014 and F-015 on help and patch-note wording, both upheld. The line wrapping and rendering of the changed help were not checked in a client.

## Triage Summary

| ID | Tier | Severity | Confidence | Basis | Title | Location |
| --- | --- | --- | --- | --- | --- | --- |
| A-001 | Finding | low | high | verified_source | `help set` overstates what followers off protects against | repo/_datafiles/world/dogmud/templates/help/set.template:65-69 |
| A-002 | Finding | low | high | verified_source | Shadow help and patch note hide that being sensed once blocks the catch-up for good | repo/_datafiles/world/dogmud/templates/help/shadow.template:18-21; diff/changes.patch:46-47 (docs/PATCH_NOTES.md) |
| A-003 | Finding | low | high | verified_source | docs/README.md row for setting.go still describes the F3b off behaviour | repo/docs/README.md:361 |
| A-004 | Finding | low | high | verified_source | No test has a quarry who has sensed more than one shadower | repo/internal/actions/shadow_sensed_test.go:52-66; production at repo/internal/actions/shadow.go:232-236 and 296-310 |
| A-005 | Finding | low | high | verified_source | No test covers an unsensed shadower held while Followers is already off | repo/internal/follow/catchup.go:67; repo/internal/usercommands/follow_shadower_test.go:190-214 |
| A-006 | Finding | low | high | verified_source | The mob shadower's catch-up is tested only up to storing the record | repo/internal/follow/catchup_test.go:139-158; repo/internal/follow/catchup.go:77-124 |
| A-007 | Finding | low | high | verified_source | follow/context.md Rules omit the Followers-off shake-off as a way a shadow ends | repo/internal/follow/context.md:81-85 |
| A-008 | Finding | low | high | verified_source | Unsensed-shadower tests never check what the quarry reads | repo/internal/usercommands/follow_shadower_test.go:110-122 and 203-214 |
| A-009 | Finding | low | high | verified_source | The owner's permanent-memory ruling for the catch-up has no test that pins it | repo/internal/usercommands/follow_shadower_test.go:269-278 |
| A-010 | Finding | low | medium | verified_source | In `help set`, 'On: they walk with you again' can now mean the shadower | repo/_datafiles/world/dogmud/templates/help/set.template:68-69 |
| A-011 | Concern | low | medium | target_text_only | The read-time cleanup of sensed mobs cannot run through the follow engine | repo/internal/actions/shadow.go:239-255 and 291-311; repo/internal/follow/shadow.go:96-112 |
| A-012 | Observation | low | high | verified_source | The Followers-off kind exemption is written out at several sites | repo/internal/follow/step.go:112; repo/internal/follow/catchup.go:67, 99 and 159 |

## Findings (Actionable)

### A-001: `help set` overstates what followers off protects against
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `misleading-help`
- **Location:** `repo/_datafiles/world/dogmud/templates/help/set.template:65-69`
- **Verification Hint:** Read repo/_datafiles/world/dogmud/templates/help/set.template:65-69 beside repo/internal/follow/step.go:108-114 and repo/internal/actions/shadow.go:82-89.
- **Finding:** The help says that with followers off 'no one new can follow you' and that sensed shadowers lose you. It does not say that a shadower you have not sensed stays on your trail, or that one can start a new shadow.
- **Evidence:** The entry reads 'no one new can follow you ... Anyone you sensed shadowing you loses you.' In code, Shadow refuses a start only when sensedUnderFollowersOff is true (repo/internal/actions/shadow.go:84-89), and stepAfter still steps KindShadow under off (repo/internal/follow/step.go:112). The caveat 'Someone you never sensed stays on your trail' appears in the patch notes (diff/changes.patch:45) but not in this entry.
- **Failure Scenario:** A player who suspects a tail but has not read the sense line reads the help, types `set followers off` and takes 'no one new can follow you' to mean they are safe. A hidden, unsensed shadower keeps following them.
- **Impact:** Reachable in shipped play, as text only. The behaviour is as specified, and the general rule is already public in the patch notes, so stating it reveals nothing about any particular shadower.
- **Recommendation:** Make one edit together with the 'they' ambiguity reported separately, for example: 'Anyone you sensed shadowing you loses you; anyone you never sensed does not. On: your party and followers walk with you again.'
- **Source Findings:** `F-014 (product-ux-design)`
- **Adjudication Rationale:** The text and the code paths were both confirmed. The task asks whether help matches the code. The text follows the plan's wording, so the plan is the source of the omission. The original placement would worsen F-016, so the fix is a joint edit.

### A-002: Shadow help and patch note hide that being sensed once blocks the catch-up for good
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `help-text-accuracy`
- **Location:** `repo/_datafiles/world/dogmud/templates/help/shadow.template:18-21; diff/changes.patch:46-47 (docs/PATCH_NOTES.md)`
- **Verification Hint:** Compare repo/_datafiles/world/dogmud/templates/help/shadow.template:18-21 with repo/internal/follow/catchup.go:28-29 and repo/internal/actions/shadow.go:242-248.
- **Finding:** The shadow help uses 'ever sensed' for the shake-off and then 'have not sensed' for the catch-up, as if the two rules differed. Both read the same permanent record. The patch note has the same loose wording.
- **Evidence:** The help says 'Anyone who has ever sensed you can shake you off' and then 'If they have not sensed you and you could not move when they left, you go after them'. mayCatchUp (repo/internal/follow/catchup.go:28-29) calls sensedBy, which reads the saved shadow-sensed-users list (repo/internal/actions/shadow.go:246-247). rules/01 line 73 records the permanent rule the owner chose.
- **Failure Scenario:** A player sensed by Kessa weeks ago starts a fresh shadow, is not sensed this time, and is held when she walks next door. No catch-up happens. The help suggests it should have, and no line explains why.
- **Impact:** Reachable in shipped play: correct behaviour looks broken. Frequency unknown.
- **Recommendation:** In the help, write 'If someone has never sensed you and you could not move when they left, you go after them if they stop in the next room.' In the patch note, write 'someone who has never sensed you'. No code change is needed.
- **Source Findings:** `F-015 (product-ux-design)`
- **Adjudication Rationale:** Confirmed against the code and the owner's answer, and supported by every challenger who addressed it. The rewording includes the point that the current sentence's 'they' refers back to people who have sensed you.

### A-003: docs/README.md row for setting.go still describes the F3b off behaviour
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `documentation-drift`
- **Location:** `repo/docs/README.md:361`
- **Verification Hint:** Compare repo/docs/README.md:361 with repo/internal/follow/setting.go:37-40 and repo/internal/follow/catchup.go:151-163.
- **Finding:** The index row says that at off the one-room catch-ups the player leads end. F3c changed this: sensed shadowers are shaken off, and an unsensed shadower's record survives.
- **Evidence:** Line 361 reads '`FollowersSet` (the lines at off and on, and at off the one-room catch-ups the player leads end)'. repo/internal/follow/setting.go:37-40 calls ShakeOffSensedShadowers and then dropHeldCatchUps, which keeps records whose live kind is KindShadow (repo/internal/follow/catchup.go:159). The diff adds two rows in the same table and leaves this one unchanged.
- **Failure Scenario:** A maintainer relies on the index, sees a shadower's record survive off, treats it as a leak and removes the exemption that spec 1.5a requires.
- **Impact:** Documentation only, with no runtime effect.
- **Recommendation:** Edit the phrase to: 'at off the sensed shadowers are shaken off and the one-room catch-ups the player leads end, except an unsensed shadower's'.
- **Source Findings:** `F-007 (hostile-generalist), F-010 (ruleset-compliance)`
- **Adjudication Rationale:** Two reports of the same row, merged. Confirmed in source. The task asks whether docs match the code.

### A-004: No test has a quarry who has sensed more than one shadower
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `missing-multiplicity-case`
- **Location:** `repo/internal/actions/shadow_sensed_test.go:52-66; production at repo/internal/actions/shadow.go:232-236 and 296-310`
- **Verification Hint:** In repo/internal/actions/shadow.go:235 change `append(ids, shadower.GetUserId())` to `[]int{shadower.GetUserId()}` and run `go test ./internal/actions/ ./internal/follow/ ./internal/hooks/ ./internal/usercommands/ -count=1`.
- **Finding:** The sensed record is a set, but every staged assertion uses a single shadower. Code that kept only the latest id, or stopped after the first shake-off, would pass.
- **Evidence:** Line 65 is the only assertion on list contents and expects `[]int{sensedSlyId}`. Production appends at shadow.go:235 and loops at lines 296-310. In follow_shadower_test.go only Bobrick ever shadows.
- **Failure Scenario:** An edit makes rememberSensed overwrite the list. Kessa senses Sly, then Rook, and types `set followers off`. Only Rook is shaken off. Sly keeps shadowing and is not refused. The staged tests still pass.
- **Impact:** Regression protection only. The shipped code appends and loops correctly.
- **Recommendation:** Extend the existing record test with a second player shadower and one mob shadower. Assert that all are recorded and that one ShakeOffSensedShadowers call ends every one of their shadows.
- **Source Findings:** `F-002 (test-integrity)`
- **Adjudication Rationale:** Confirmed in source and supported by three challengers. Lowered from medium to low because the finding itself says the shipped code is correct.

### A-005: No test covers an unsensed shadower held while Followers is already off
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `untested-branch`
- **Location:** `repo/internal/follow/catchup.go:67; repo/internal/usercommands/follow_shadower_test.go:190-214`
- **Verification Hint:** Remove `s.kind != KindShadow && ` from internal/follow/catchup.go:67 and run `go test ./internal/follow/ ./internal/hooks/ ./internal/guards/ ./internal/usercommands/ -count=1`.
- **Finding:** keepCatchUp exempts a shadower from the Followers-off gate, but no staged test reaches that exemption with the setting off. Every held-shadower test creates the record with Followers on and switches it off afterwards. Off is a standing setting, so off first and then a walk is an ordinary order of events.
- **Evidence:** catchup.go:67 is `if s.kind != KindShadow && followersOff(s.leader)`. heldShadower walks Aliceia at line 196, and callers run setFollowers only later, at lines 206 and 285. TestKeepCatchUp_WhoGetsARecord and TestKeepCatchUp_AMobShadowerWhileUnsensed never set FollowersOff. TestFollowersOff_AnUnsensedShadowerCarriesOn walks under off, but its shadower is free to move and needs no record.
- **Failure Scenario:** An edit restores `if followersOff(s.leader) { return }`. A quarry with Followers already off walks while an unsensed shadower is held. No record is kept and the shadower never goes after them, contrary to spec 1.5a and section 2. The staged tests still pass.
- **Impact:** Regression protection only. The shipped code is correct, and the 'followers off' case in the existing test suggests coverage that is not there.
- **Recommendation:** Add an order variant to TestFollowEngine_AnUnsensedShadowerGoesAfterItsQuarry: set Followers off before the walk, hold the shadower, and assert that the record exists. Then release the hold and assert the room.
- **Source Findings:** `F-003 (test-integrity)`
- **Adjudication Rationale:** Confirmed by reading catchup.go and both test files, and supported by all five challengers. Lowered from medium to low because the shipped behaviour is correct and the harm needs a future edit.

### A-006: The mob shadower's catch-up is tested only up to storing the record
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `partial-path-coverage`
- **Location:** `repo/internal/follow/catchup_test.go:139-158; repo/internal/follow/catchup.go:77-124`
- **Verification Hint:** Grep `KindShadow` in repo/internal/follow/catchup_test.go (lines 34 and 146 only, both feeding keepCatchUp), then read tryCatchUp's kindOf call at repo/internal/follow/catchup.go:94-95.
- **Finding:** No test sends a mob of kind shadow through tryCatchUp, so nothing shows that a held mob shadower actually goes after its quarry. The one mob test uses a charmed mob with no live shadow and a hand-built step.
- **Evidence:** TestKeepCatchUp_AMobShadowerWhileUnsensed calls only keepCatchUp and inspects the catchUps map. helperScene asserts the mob is KindCharmed (lines 86-88). TestTryCatchUp_ACharmedHelper uses KindCharmed. All end-to-end shadower catch-up tests use the player Bobrick.
- **Failure Scenario:** An edit makes tryCatchUp drop KindShadow records for mobs. A rooted mob shadower keeps its record but never follows its quarry next door once free, and the existing mob test still passes.
- **Impact:** Regression protection only, for the documented rule that a mob shadower gets a catch-up too. The current code reads as correct for mobs.
- **Recommendation:** Extend the mob test: seed condition 87, set the shadow target, hide the mob, and assert that kindOf returns KindShadow so the test cannot pass as the charmed case. Move the player next door, clear the root and call tryCatchUp with Followers on and off. Assert one queued `north` and no line to the quarry. The step is only queued, so this is also a stable place to pin the secrecy rule.
- **Source Findings:** `F-009 (intent-requirements), F-012 (test-integrity)`
- **Adjudication Rationale:** Duplicates, merged. Confirmed in source. The fixture warning from the challengers is right, because tryCatchUp recomputes the kind with kindOf, and is included in the fix.

### A-007: follow/context.md Rules omit the Followers-off shake-off as a way a shadow ends
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `documentation-drift`
- **Location:** `repo/internal/follow/context.md:81-85`
- **Verification Hint:** Compare repo/internal/follow/context.md:81-85 with lines 198-203 of the same file and repo/internal/follow/step.go:32-35.
- **Finding:** The rule that only a choice ends a link lists two shadow exceptions. F3c adds a third, the Followers-off shake-off. The step.go comment was updated for it, but this rule was not.
- **Evidence:** Lines 84-85 read 'The exception is a shadow: lost sight ends a player's shadow, and a mob refused a secret exit drops it.' Lines 198-200 of the same file say a sensed shadower is shaken off. repo/internal/follow/step.go:32-35 lists all three cases.
- **Failure Scenario:** A maintainer working on F4 takes the Rules section as the full list, treats the ShakeOffSensedShadowers call in stepAfter as a rule violation, and removes it. Sensed shadowers who were offline at off are then stepped again.
- **Impact:** Documentation only. The stated rule disagrees with the code and with a later section of the same file.
- **Recommendation:** Extend the sentence at lines 84-85 with 'and Followers off shakes off one the quarry has sensed'.
- **Source Findings:** `F-011 (ruleset-compliance)`
- **Adjudication Rationale:** Confirmed by reading all three passages. Two challengers supported it and none disputed it.

### A-008: Unsensed-shadower tests never check what the quarry reads
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `missing-negative-assertion`
- **Location:** `repo/internal/usercommands/follow_shadower_test.go:110-122 and 203-214`
- **Verification Hint:** Grep `told\[1\]` in repo/internal/usercommands/follow_shadower_test.go (only lines 89 and 96 match), and read sneakerSpotted at repo/internal/actions/move.go:303-316 for the legitimate naming line.
- **Finding:** The two end-to-end tests for an unsensed shadower assert only on the shadower's output. The central rule, that nothing tells the quarry about a shadower it never sensed, has no assertion on the off switch or on the catch-up.
- **Evidence:** told[1], the quarry's output, is read only at lines 89 and 96, both in the sensed-shadower test. AnUnsensedShadowerCarriesOn checks told[2] for shakenOffText, and GoesAfterItsQuarry checks told[2] for goAfterLine. rules/02 line 657 says the quarry gets 'nothing' at off and the shadower 'carries on, unnoticed'.
- **Failure Scenario:** An edit to FollowersSet or tryCatchUp sends the quarry a line for an unsensed shadower. pump already collects it in told[1], but no assertion reads it, so both tests pass while the hidden shadower is exposed.
- **Impact:** Regression protection only. No such leak was found in the staged follow or shadow code. The gap matters because the task names this secrecy rule as a review concern.
- **Recommendation:** After `set followers off`, assert that told[1] contains neither Bobrick's name nor sensedShadowText. After the walk and the catch-up, assert only that the sense, shake-off and go-after lines are absent. Do not assert on Bobrick's name or IsHidden after an arrival unless the entry-detection contest is pinned, because a quarry who spots him is correctly told his name.
- **Source Findings:** `F-001 (intent-requirements), F-004 (test-integrity), F-008 (hostile-generalist)`
- **Adjudication Rationale:** Three reports of one defect, merged. All five challengers showed that the original fix would be flaky, and move.go:313-316 confirms it: arrival runs a live combat.RunContest that forceShadowSense does not control. The recommendation is narrowed to match. Low, since no leak ships.

### A-009: The owner's permanent-memory ruling for the catch-up has no test that pins it
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `requirement-not-pinned`
- **Location:** `repo/internal/usercommands/follow_shadower_test.go:269-278`
- **Verification Hint:** Compare docs/superpowers/plans/2026-12-18-follow-unification-f3c-sensed-shadower.md:63-75 with TestFollowEngine_ASensedShadowerGetsNoCatchUp at repo/internal/usercommands/follow_shadower_test.go:270.
- **Finding:** The owner chose option A: once sensed, a shadower never gets the catch-up on that person again, even in a new shadow. The only no-catch-up test uses a single shadow that was itself sensed, so it cannot tell option A from the rejected per-shadow option B.
- **Evidence:** rules/01 lines 63 and 73 record answer A: 'you never get the catch-up on Kessa again, even in a new shadow with followers on'. TestFollowEngine_ASensedShadowerGetsNoCatchUp forces the sense to true, starts one shadow, holds Bobrick and walks. The only test that later forces false (lines 169-184) shadows Cadwyn, a different quarry.
- **Failure Scenario:** An edit makes the catch-up look only at the current shadow. A shadower sensed last week starts a fresh, unsensed shadow with Followers on, is held when the quarry walks, and then gets a silent catch-up the owner ruled out. The staged tests still pass.
- **Impact:** Regression protection only. The shipped record is permanent and follows the ruling.
- **Recommendation:** Extend the existing test before its hold and walk: after the sensed shadow, run `shadow stop`, force the sense to false and shadow Aliceia again while both are in room 1. Assert that the new shadow started, then hold, walk, and assert no record. Also assert that `set followers off` still shakes Bobrick off, which catches a cleared record.
- **Source Findings:** `F-005 (test-integrity)`
- **Adjudication Rationale:** Confirmed in source. The fix includes the challengers' corrections: the restart must come before the lock and the walk, and option B did not clear the saved record. Lowered to low because the shipped behaviour matches the ruling.

### A-010: In `help set`, 'On: they walk with you again' can now mean the shadower
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `help-text-accuracy`
- **Location:** `repo/_datafiles/world/dogmud/templates/help/set.template:68-69`
- **Verification Hint:** Compare repo/_datafiles/world/dogmud/templates/help/set.template:68-69 with docs/superpowers/specs/2026-12-14-follow-unification-design.md:656.
- **Finding:** The new sentence about sensed shadowers sits directly before 'On: they walk with you again', which makes the shadower the nearest subject for 'they'. A shaken-off shadow does not come back when followers are turned on.
- **Evidence:** Lines 68-69 read 'Anyone you sensed shadowing you loses you. On: they walk with you again.' diff/changes.patch:9-11 shows the sentence inserted there. rules/02 line 656 says 'nothing comes back' at on for a sensed shadower.
- **Failure Scenario:** A player who shook off a shadower reads the entry, takes 'they' to mean the shadower, and leaves followers off longer than needed, so their party stays behind when they walk.
- **Impact:** Ambiguous shipped help text with no mechanical effect.
- **Recommendation:** Name the subject: 'On: your party and followers walk with you again.' Make this in the same edit as the unsensed-shadower caveat.
- **Source Findings:** `F-016 (ruleset-compliance)`
- **Adjudication Rationale:** Text and spec row confirmed. Kept separate from F-014 because it is a different fault, though one edit should fix both. Medium confidence, because how a player reads the pronoun is a judgement.

## Concerns (Investigate)

### A-011: The read-time cleanup of sensed mobs cannot run through the follow engine
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `resource-lifecycle`
- **Location:** `repo/internal/actions/shadow.go:239-255 and 291-311; repo/internal/follow/shadow.go:96-112`
- **Verification Hint:** Read repo/internal/follow/shadow.go:98-111 beside repo/internal/actions/shadow.go:249-253. In the full repo, list callers of the mob instance removal function that queue no events.MobDeath, starting with mobcommands/despawn.go, which is outside the staged 500 files.
- **Finding:** ShadowSensedBy promises that a mob that no longer exists is dropped when read, but the engine's sensedBy wrapper returns before calling it for such a mob. The other lazy cleanup, in ShakeOffSensedShadowers, runs only while the quarry has Followers off. A mob removed without a MobDeath can therefore leave its entry behind.
- **Evidence:** sensedBy is `return q != nil && s != nil && actions.ShadowSensedBy(q, s)`, and actorIn returns nil for a mob that does not resolve. ShakeOffSensedShadowers returns at line 292 unless FollowersAreOff(). rules/02 line 1032 says presence and `despawn` destroy a mob with no event and relies on entries being dropped when read. The dies=false test calls ShadowSensedBy directly with a retained actor, which the engine wrapper does not do.
- **Failure Scenario:** A mob shadows a player with Followers on and is sensed. The mob is then despawned without a MobDeath. No engine read reaches the prune for that id, and if none of the players who sensed it runs the shake-off, the entry stays until restart.
- **Impact:** A few integers of memory per such mob, frequency unknown. No gameplay result is wrong, because rules/02 line 1039 says mob ids are never reused.
- **Recommendation:** Add a prune of vanished ids where rememberSensed inserts a mob, and leave the read-time prune in place. Removing the read-time prune would break TestShadowSensed_AMobShadowerIsForgottenWhenItIsGone. Correcting the comment and accepting the small leftover is also reasonable.
- **Source Findings:** `F-013 (architecture-anti-sprawl)`
- **Adjudication Rationale:** The bypassed prune is confirmed in staged source. The leak depends on despawn paths that the spec describes but that were not staged, so this is Tier 2 with medium confidence. The recommendation is changed because the original one breaks an existing test.

## Observations (Informational)

### A-012: The Followers-off kind exemption is written out at several sites
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `duplicated-policy`
- **Location:** `repo/internal/follow/step.go:112; repo/internal/follow/catchup.go:67, 99 and 159`
- **Verification Hint:** Run `grep -n KindShadow internal/follow/step.go internal/follow/catchup.go` and compare the conditions with followersGateConsumers at internal/guards/follow_fork_guard_test.go:706.
- **Finding:** Which kinds Followers off does not hold is spelled out at step.go:112 and catchup.go:67 and 99, with a related check at catchup.go:159. The guard test checks only that the listed functions ask the gate, not that they exempt the same kinds.
- **Evidence:** step.go:112 is `off && f.Kind != KindCompanion && f.Kind != KindShadow`. catchup.go:67 and 99 exempt only KindShadow, because companions never reach or never pass those checks. catchup.go:159 is `!ok || k != KindShadow`. followersGateConsumers (repo/internal/guards/follow_fork_guard_test.go:706) does not include dropHeldCatchUps.
- **Impact:** Maintainability only. The sites agree with the spec and with each other today.
- **Recommendation:** Optional. If the exempt kinds change again, put one small predicate beside followersOff in setting.go and use it at step.go:112 and catchup.go:67 and 99. Leave catchup.go:159 as it is: it asks whether the live link is still a shadow, and the shared predicate would keep a record that is dropped today.
- **Source Findings:** `F-006 (architecture-anti-sprawl)`
- **Adjudication Rationale:** The repetition is real, but the sites do not all ask the same question, so the original claim that one predicate fits all four without a behaviour change is not exact. With no current fault, this is an optional simplification.

## Coverage & Blind-Spot Audit

**Overall Assessment:** No shipped gameplay defect was found in the F3c build. The staged code follows the plan and the owner's answers on the saved record, the shake-off at off, at arrival and at the next walk, the refusal, and the silent catch-up. EndShadow now discards the condition so that only the reason line prints. The upheld items are test gaps, three help or patch-note wording faults, two stale documentation passages, one small memory-cleanup concern and one optional simplification, all low severity. No line to the quarry about an unsensed shadower was found in the staged follow and shadow code, apart from the existing entry-detection line when a quarry spots an arrival. All conclusions come from reading source; no tests were run.

### Charter Coverage

| Charter | Status | Notes |
| --- | --- | --- |
| ruleset-compliance | covered | Checked the code and docs against the plan and spec. Raised F-010, F-011 and F-016, all upheld, and challenged 13 findings. |
| intent-requirements | covered | Checked acceptance criteria and test evidence against the spec. Raised F-001 and F-009, both upheld after merging, and clarified what owner options A and B mean for F-005. |
| architecture-anti-sprawl | covered | Raised F-006, kept as an optional observation, and F-013, kept as a concern because the mob despawn callers are not staged. |
| hostile-generalist | partial | Raised F-007 and F-008, both upheld after merging. Looked for leaks to the quarry and found none in staged code, but the usercommands go.go wrapper around entry detection was not staged. |
| test-integrity | covered | Raised F-002, F-003, F-004, F-005 and F-012, all upheld after merging. The mutation checks were reasoned from source and not run. |
| product-ux-design | covered | Raised F-014 and F-015 on help and patch-note wording, both upheld. The line wrapping and rendering of the changed help were not checked in a client. |

### Blind Spots

- Staging stopped at 500 files and dropped 1592 prioritized files, so claims about missing tests or callers hold only for the staged files.
- repo/internal/usercommands/go.go and the mob go and despawn commands were not staged, so refusal lines on a held step and mob removal without MobDeath were not traced end to end.
- No reviewer ran the test suite or the suggested mutations.
- The chance that entry detection names the shadower in the existing test fixtures was not measured: frequency unknown.

### Recommended Follow-ups

- Fix the two `help set` wording faults in one edit, and correct the shadow help and patch note to say 'never sensed'.
- Add the Followers-off-first catch-up case and the fresh-shadow-after-sensed case, then the two-shadower, quarry-output and mob dispatch cases.
- Update docs/README.md:361 and the Rules section at internal/follow/context.md:81-85.
- In the full repo, run the follow, actions, hooks, guards and usercommands tests, and trace which mob removal paths queue no MobDeath.

## Dismissed Candidates

_None._
