# Skeptics' Council Review Report

## Run Metadata
- **Mode:** `car`
- **Target:** `C:\Users\Calabe Davis\workspace\DOGMud\docs\superpowers\plans\2026-12-16-follow-unification-f3a-shadow.md`
- **Provider:** `claude`
- **Charters:** ruleset-compliance, intent-requirements, architecture-anti-sprawl, hostile-generalist, test-integrity
- **Rules:** `docs/superpowers/specs/2026-12-14-follow-unification-design.md`
- **Target Kind:** `spec`
- **Scope Tier:** `standard`
- **Panel Cap:** 6
- **Matched Signals:** help text, secret, specs
- **Duration:** 7m 59s
- **Completed At:** `2026-12-16T19:14:07Z`
- **Summary:** 5 Findings (Actionable), 2 Concerns (Investigate), 3 Observations (Informational), 1 Dismissed

### Warnings
- stopped staging surrounding repo files: reached max_staged_files cap (500) before repo/_datafiles/world/dogmud/templates/help/psychic-anchor.template
- target-cited path seeding hit cap (raw_limit=4096, matched_limit=200); some cited files were not prioritized

## Triage Summary

| ID | Tier | Severity | Confidence | Basis | Title | Location |
| --- | --- | --- | --- | --- | --- | --- |
| A-001 | Finding | medium | high | verified_source | Spec 1.5a unsensed-shadower catch-up is assigned to no F3 sub-plan; S9 presents its absence as the end state | targets/01-2026-12-16-follow-unification-f3a-shadow.md:11 (scope) and :31 (S9); repo/internal/follow/catchup.go:16-29 |
| A-002 | Finding | low | high | verified_source | TestOneShadowFollowSite regex `\.Command\(` cannot match CommandFlagged, the engine's player-step call | targets/01-2026-12-16-follow-unification-f3a-shadow.md Task 3 Step 1 (lines 514-540); repo/internal/follow/step.go:178 |
| A-003 | Finding | low | high | verified_source | Recorded decision that a flee clears stale shadows (and a cause-other move does not) is never tested | targets/01-2026-12-16-follow-unification-f3a-shadow.md:56, :95, :291-297, :455-477 |
| A-004 | Finding | low | high | verified_source | Task 1 red step cannot compile: tests use follow.ShadowSpottedLine before Step 3 declares it | targets/01-2026-12-16-follow-unification-f3a-shadow.md:95 (Step 1.3), :131 (Step 2 expectation), :154 (Step 3 const) |
| A-005 | Finding | low | high | verified_source | Arrival tests run only on cause-other moves; arrival check after a walk step is never tested | targets/01-2026-12-16-follow-unification-f3a-shadow.md:95 (arrival tests use moveEvent), :285, :344 (mutation row) |
| A-006 | Concern | low | medium | target_text_only | New player-facing shadow lines placed in shadow.go, breaking follow.go's 'every follow line lives here' invariant | repo/internal/follow/follow.go:20-21; targets/01-2026-12-16-follow-unification-f3a-shadow.md:58, :65, :152-158 |
| A-007 | Concern | low | medium | target_text_only | Ported sense test stays statistical against spec 4.2's forced-seam rule, under newly lit rooms | targets/01-2026-12-16-follow-unification-f3a-shadow.md:82, :95; repo/internal/hooks/RoomChange_ShadowFollow_test.go:336-380 |
| A-008 | Observation | low | medium | verified_source | Shadow engine tests stay in internal/hooks after the hook's production code is deleted | targets/01-2026-12-16-follow-unification-f3a-shadow.md:54, :80-97 |
| A-009 | Observation | low | medium | verified_source | shadow.go header overclaims 'every shadow-specific piece' while the KindShadow branches live in stepFollower | targets/01-2026-12-16-follow-unification-f3a-shadow.md:7, :57, :202-213, :299-326 |
| A-010 | Observation | low | low | verified_source | clearStaleShadows duplicates FollowersOf's occupant scan; LeaderOf reads ShadowTargetOf twice | targets/01-2026-12-16-follow-unification-f3a-shadow.md:180-200, :264; repo/internal/follow/kinds.go:34-58 |

## Findings (Actionable)

### A-001: Spec 1.5a unsensed-shadower catch-up is assigned to no F3 sub-plan; S9 presents its absence as the end state
- **Severity:** `medium` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `spec-scope-gap`
- **Location:** `targets/01-2026-12-16-follow-unification-f3a-shadow.md:11 (scope) and :31 (S9); repo/internal/follow/catchup.go:16-29`
- **Verification Hint:** Read repo/internal/follow/catchup.go:16-29 and rules spec 1.5a lines 411-442 and 803. In the target, 'catch-up' appears only in S9 (line 31).
- **Finding:** Spec 1.5a says an unsensed shadower gets the one-room catch-up in F3, and that the catch-up step is silent. Spec 4.2 also requires tests for it. The plan splits F3 into F3a, F3b and F3c, but its scope line gives F3b only the Followers setting and F3c only the sensed record plus Followers off. S9 states as fact that a shadower gets no catch-up record. No plan owns the requirement or the tests. This is not a regression against the hook, which never caught shadowers up either. It is a spec requirement that falls through the split.
- **Evidence:** catchup.go:16-17: 'F3 adds unsensed shadowers.' mayCatchUp (catchup.go:22-28) has no KindShadow case. Plan S9 line 31 states the absence as fact. Spec 1.5a (rules ~411-442) covers the shadower catch-up and silent step and assigns 'shadow in F3'. Spec 4.2 (~803) says 'an unsensed shadower in F3 get the same tests'.
- **Failure Scenario:** F3a, F3b and F3c ship with their stated scopes. A player shadower whose step is refused (for example because it is exhausted or fighting) is never brought along one room later, which goes against owner ruling 1.5a. The 4.2 tests are never written, and the stale comment at catchup.go:17 stays.
- **Impact:** An owner-ruled requirement and its acceptance tests are lost. This is not a regression in shipped behaviour compared with the hook.
- **Recommendation:** Defer the catch-up explicitly to F3c, which owns the sensed record, in the scope line and the decisions table. Name the silent step and the drop-when-sensed rule. Do not add KindShadow to mayCatchUp inside F3a: tryCatchUp sends 'You go after X.' to every player, and sensed state does not exist yet.
- **Source Findings:** `F-002 (intent-requirements), F-005 (hostile-generalist), F-006 (ruleset-compliance)`
- **Adjudication Rationale:** I merged three reports of the same ownership gap. Several challengers showed F-005's claim that 'the hook would have queued both exits' is wrong, because the hook only scans fromRoom occupants (RoomChange_ShadowFollow.go:91-107). So the impact is the dropped requirement, not a regression. Several challengers also rejected F-005's quick fix inside F3a, and I agree.

### A-002: TestOneShadowFollowSite regex `\.Command\(` cannot match CommandFlagged, the engine's player-step call
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `guard pattern gap`
- **Location:** `targets/01-2026-12-16-follow-unification-f3a-shadow.md Task 3 Step 1 (lines 514-540); repo/internal/follow/step.go:178`
- **Verification Hint:** Target lines 514-540 and repo/internal/follow/step.go:178.
- **Finding:** The rewritten guard flags a shadow site only when it matches `\.Command\(`. Player steps are queued with `u.CommandFlagged(...)`, which that pattern cannot match. Inside package follow, a reader would call the unexported `shadowTarget(` rather than `ShadowTargetOf(`, so it slips past the target regex as well. A forked shadow step that queues a player command therefore passes the guard, even though the guard's own message says steps must go through dispatchStep.
- **Evidence:** Plan guard: command := regexp.MustCompile(`\.Command\(`). step.go:178 calls `u.CommandFlagged(exitName, flags)`. Plan line 162 defines `shadowTarget`, which wraps ShadowTargetOf.
- **Failure Scenario:** A later edit adds `u.CommandFlagged(exit, events.CmdFollowStep)` to shadow.go or to a new follow file. TestOneShadowFollowSite still passes, and a second follow site appears.
- **Impact:** The guard is weaker than its message says. This affects future code only.
- **Recommendation:** Use `\.Command(Flagged)?\(` and add a probe string `u.CommandFlagged(exitName, flags)`. Optionally also pin the callers of `shadowTarget(` inside package follow.
- **Source Findings:** `F-010 (test-integrity), F-014 (hostile-generalist)`
- **Adjudication Rationale:** Two reviewers reported the same regex gap and all challengers agreed. I treat it as a real guard defect with future-only impact.

### A-003: Recorded decision that a flee clears stale shadows (and a cause-other move does not) is never tested
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `decision unverified by tests`
- **Location:** `targets/01-2026-12-16-follow-unification-f3a-shadow.md:56, :95, :291-297, :455-477`
- **Verification Hint:** Target lines 56, 95, 291-297 and 464.
- **Finding:** Decisions row 3 says clearStaleShadows runs when a walk or a flee finds an exit, and does not run on a cause-other move. The only stale-shadow coverage is FollowPass driven by walkEvent. The flee/other test seeds only live shadows, and Step 8 only deletes the call. So an implementation that clears stale shadows only on walks, or that clears them on every move, passes every test.
- **Evidence:** The decision row (line 56) and the flee/other test, which calls shadowTarget(..., live=true). FollowPass uses walkEvent only (line 95).
- **Failure Scenario:** clearStaleShadows ends up inside the CauseWalk branch. A flee leaves the stale target set, which contradicts the decision, and every test and mutation still passes.
- **Impact:** The visible effect is small: the stale target is cleared on the next walk. But a recorded decision has no test behind it.
- **Recommendation:** Add stale (live=false) cases to the flee/other test: a flee must clear the target, and a cause-other move must keep it.
- **Source Findings:** `F-011 (test-integrity)`
- **Adjudication Rationale:** The architecture reviewer's support challenge confirmed it, and no reviewer disputed it.

### A-004: Task 1 red step cannot compile: tests use follow.ShadowSpottedLine before Step 3 declares it
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `plan correctness / TDD red phase`
- **Location:** `targets/01-2026-12-16-follow-unification-f3a-shadow.md:95 (Step 1.3), :131 (Step 2 expectation), :154 (Step 3 const)`
- **Verification Hint:** Grep 'ShadowSpottedLine' in the target: lines 95, 131 and 154. Grep repo/internal/follow: no match.
- **Finding:** Task 1 Step 1 changes the ported tests to use `follow.ShadowSpottedLine`, and Step 1 also never adds the internal/follow import to the test file. The constant is only declared in Step 3's shadow.go. Step 2 nonetheless claims 'The build succeeds' and lists specific behavioural failures it expects to see. In practice the hooks test package fails to compile at Step 2, so none of the listed red reasons is ever observed.
- **Evidence:** Plan line 95: 'Replace `shadowSpottedLine` with `follow.ShadowSpottedLine`.' Line 131: 'The build succeeds: the hook file still exists until Step 3.' Line 154 is the first declaration: `const ShadowSpottedLine = ...`. Today the only definition is the unexported const in repo/internal/hooks/RoomChange_ShadowFollow.go:20.
- **Failure Scenario:** The implementer runs `go test ./internal/hooks/ -run 'TestFollowShadow_'` at Step 2 and gets 'undefined: follow.ShadowSpottedLine'. They count that as the expected FAIL and move on. Nothing checks that the ported assertions (FollowPass queues nothing, arrival tests fail, the handoff hidden case gets no step) can actually fail for the stated reasons.
- **Impact:** This affects the plan's process only. The fail-first proof is replaced by a compile error. Shipped behaviour is unaffected.
- **Recommendation:** Either declare the two line constants in internal/follow before Step 2, or keep the hook's `shadowSpottedLine` in the tests until Step 3. Also tell Step 1 to add the internal/follow import.
- **Source Findings:** `F-001 (hostile-generalist), F-003 (test-integrity), F-008 (intent-requirements), F-009 (ruleset-compliance)`
- **Adjudication Rationale:** Four reviewers reported the same defect and all Stage 3 challenges agreed it is real. I confirmed it from the plan's line order. I set severity to low because it is a process-only defect, as several challengers argued.

### A-005: Arrival tests run only on cause-other moves; arrival check after a walk step is never tested
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `test coverage gap`
- **Location:** `targets/01-2026-12-16-follow-unification-f3a-shadow.md:95 (arrival tests use moveEvent), :285, :344 (mutation row)`
- **Verification Hint:** Target lines 95, 285 and 344. repo/internal/hooks/RoomChange_ShadowFollow_test.go:179-192 (moveEvent sets no Cause).
- **Finding:** All four ported arrival tests use moveEvent, which has no Cause. In real play, a shadower's arrival comes from its own engine-queued walk step. The plan calls shadowArrival unconditionally after stepAfter, so the shipped design is correct. But no test covers the walk path, and no Step 8 mutation moves the call behind a walk check.
- **Evidence:** Plan line 95: 'In the four arrival tests call `follow.OnRoomChange(moveEvent(...))` as now (cause other...)'. Line 285: `shadowArrival(evt)` after stepAfter. The Step 8 row at line 344 only deletes the call.
- **Failure Scenario:** A later refactor moves shadowArrival into the non-walk path. Every arrival test stays green, while in play a hidden shadower arriving by walk gets no sense roll.
- **Impact:** Only future code is at risk. As written, the plan runs the check on every move.
- **Recommendation:** Add a walkEvent case to the spotted, Unseen and sense arrival tests, and a Step 8 mutation that gates shadowArrival on non-walk moves.
- **Source Findings:** `F-007 (test-integrity)`
- **Adjudication Rationale:** The test-integrity reviewer's extend challenge correctly reclassified this as future-code impact, because line 285 is unconditional. The coverage gap itself is verified, so I lowered severity to low.

## Concerns (Investigate)

### A-006: New player-facing shadow lines placed in shadow.go, breaking follow.go's 'every follow line lives here' invariant
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `cross-cutting invariant`
- **Location:** `repo/internal/follow/follow.go:20-21; targets/01-2026-12-16-follow-unification-f3a-shadow.md:58, :65, :152-158`
- **Verification Hint:** In the full repo, run `grep -rn "follow/follow.go" internal/guards`, and compare with follow.go:20-21.
- **Finding:** follow.go says every follow line lives in that file because the narration guard looks lines up by follow/follow.go. The plan instead declares ShadowSpottedLine and ShadowLostSightLine in shadow.go and does not update the narration guard.
- **Evidence:** follow.go:20-21: 'Every follow line lives in this file: the narration guard keys them by follow/follow.go.' follow/context.md:32 says the same. The narration guard itself is not staged.
- **Failure Scenario:** If the guard keys on file paths, the new lines either turn the Task 4 gate red or skip the narration checks that every other follow line gets. Either way the stated invariant becomes false.
- **Impact:** Which of the two outcomes happens can't be checked here because staging was truncated. The comment invariant is broken either way.
- **Recommendation:** Declare both constants in follow.go next to PartyLostLine. shadow.go is in the same package and can still reference them.
- **Source Findings:** `F-013 (hostile-generalist)`
- **Adjudication Rationale:** The broken invariant is confirmed in the source. The guard's runtime effect is unverified because the guard file was not staged, so this stays Tier 2.

### A-007: Ported sense test stays statistical against spec 4.2's forced-seam rule, under newly lit rooms
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `test-rule compliance`
- **Location:** `targets/01-2026-12-16-follow-unification-f3a-shadow.md:82, :95; repo/internal/hooks/RoomChange_ShadowFollow_test.go:336-380`
- **Verification Hint:** Rules lines 848-849; target lines 82 and 95; check whether actions.ShadowSenseRoll reads room light in the full repo.
- **Finding:** TestFollowShadow_ArrivalHiddenRollsTheSense is ported unchanged. It still relies on 200 real rolls producing both outcomes, while spec 4.2 F3 says the sense roll must be forced through a test seam. The plan also adds Lamp 60 to all five rooms and does not re-prove that the test still produces both outcomes. The plan does not say whether the seam rule belongs to F3a or to F3c.
- **Evidence:** Rules lines 848-849: 'The sense roll is forced through a test seam, never left to chance'. Plan line 82 adds Lamp 60 to every room. The existing test fails if sensed==0 or sensed==arrivals.
- **Failure Scenario:** The brighter rooms move the sense chance toward the contest floor or ceiling. The test then flakes, or passes without meaning anything.
- **Impact:** Test reliability only. Frequency unknown; whether light affects ShadowSenseRoll was not verified (internal/actions/shadow.go is not staged).
- **Recommendation:** Either add a forced-outcome seam for ShadowSenseRoll, or say explicitly that the seam belongs to F3c and keep the arrival-test rooms unlit.
- **Source Findings:** `F-015 (intent-requirements), F-016 (ruleset-compliance)`
- **Adjudication Rationale:** I merged two reports. Whether the spec rule applies to F3a and whether the light change matters both depend on unverified scope and on code that was not staged, so this is Tier 2.

## Observations (Informational)

### A-008: Shadow engine tests stay in internal/hooks after the hook's production code is deleted
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `test locality`
- **Location:** `targets/01-2026-12-16-follow-unification-f3a-shadow.md:54, :80-97`
- **Verification Hint:** Compare the imports in repo/internal/hooks/RoomChange_ShadowFollow_test.go:3-20 with repo/internal/follow/step_test.go.
- **Finding:** The plan keeps the engine's shadow tests in internal/hooks because internal/follow supposedly has nothing like newShadowScene. That fixture, though, uses only seeding helpers that follow's own tests already call. Running `go test ./internal/follow/` alone would therefore miss shadow regressions.
- **Evidence:** newShadowScene (RoomChange_ShadowFollow_test.go:57-114) uses SeedRoomsForTest, NewTestUser and SeedMobsForTest, which follow's step_test.go and follow_sight_test.go already use.
- **Failure Scenario:** Future work in F3c runs only the follow package's tests and misses shadow regressions. Step 7 of this plan runs both packages, so nothing is lost now.
- **Impact:** A maintenance concern only. Shipped coverage is intact.
- **Recommendation:** Move the shadow tests and the fixture into internal/follow, or correct the stated reason for keeping them in hooks.
- **Source Findings:** `F-004 (architecture-anti-sprawl)`
- **Adjudication Rationale:** Verified, but the plan's Step 7 keeps the coverage, so there is no concrete failure today. Tier 3.

### A-009: shadow.go header overclaims 'every shadow-specific piece' while the KindShadow branches live in stepFollower
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `documentation accuracy`
- **Location:** `targets/01-2026-12-16-follow-unification-f3a-shadow.md:7, :57, :202-213, :299-326`
- **Verification Hint:** Target lines 7, 57 and 202-213.
- **Finding:** The KindShadow branching stays in step.go, and two shadow.go helpers each just wrap a single actions call. The header comment is inaccurate. Reviewers disputed whether the wrappers should be removed: the plan's line 57 deliberately keeps the helpers in shadow.go.
- **Evidence:** Plan line 7 makes the header claim. The wrappers are at 205-213. The branches are at 302-314 and 320-325.
- **Impact:** A small risk of misleading future editors.
- **Recommendation:** Correct the header comment. Do not merge the shadow decisions into a single shadow-step function, because that risks creating a second follow site.
- **Source Findings:** `F-012 (architecture-anti-sprawl)`
- **Adjudication Rationale:** Challengers showed that the structural recommendation conflicts with the decision the plan records. Only the header inaccuracy remains, which is cosmetic.

### A-010: clearStaleShadows duplicates FollowersOf's occupant scan; LeaderOf reads ShadowTargetOf twice
- **Severity:** `low` | **Confidence:** `low` | **Evidence Basis:** `verified_source` | **Category:** `duplicated logic`
- **Location:** `targets/01-2026-12-16-follow-unification-f3a-shadow.md:180-200, :264; repo/internal/follow/kinds.go:34-58`
- **Verification Hint:** Compare target lines 184-199 and 264 with repo/internal/follow/kinds.go:39-56.
- **Finding:** clearStaleShadows repeats the players-then-mobs occupant enumeration that FollowersOf already does. LeaderOf calls shadowTarget and then shadowsLive, which calls shadowTarget again.
- **Evidence:** Plan lines 184-194 and line 264. shadowsLive is at line 173.
- **Impact:** A theoretical risk that the two scans drift apart, plus some redundant work.
- **Recommendation:** Optionally share an occupants helper, and in LeaderOf use `q, live := shadowTarget(c)`.
- **Source Findings:** `F-018 (architecture-anti-sprawl)`
- **Adjudication Rationale:** Supported in Stage 3. It has no concrete failure path.

## Coverage & Blind-Spot Audit

**Overall Assessment:** The plan is largely sound. Confirmed defects: the Task 1 red step cannot compile, the unsensed-shadower catch-up required by spec 1.5a has no owning plan, the guard regex is weak, and two tests are missing (the arrival check after a walk, and the stale-shadow clear on a flee). Claims that F3a causes a rapid-movement regression were refuted against the hook source.

### Charter Coverage

| Charter | Status | Notes |
| --- | --- | --- |
| ruleset-compliance | covered | Covered the spec 1.5a catch-up gap (F-006), the sense-seam rule (F-016) and the plan-correctness issue (F-009). Stage 3 merges were sound. |
| intent-requirements | covered | Covered requirement ownership (F-002), the forced-seam acceptance rule (F-015) and the red-step validity issue (F-008). Correctly challenged F-005 and F-017's regression claims. |
| architecture-anti-sprawl | covered | Covered test locality (F-004), the shadow.go structure (F-012) and duplicated scans (F-018). |
| hostile-generalist | partial | Covered the compile-order defect, the catch-up gap, the guard regex and the narration-line invariant. The narration guard could not be checked because of staging truncation. |
| test-integrity | covered | Covered the red phase, arrival-path coverage, the guard regex and the untested stale-clear decision. |

### Blind Spots

- Workspace staging was truncated at 500 files; the narration guard in internal/guards and internal/actions/shadow.go (ShadowSenseRoll and its use of light) were not staged.
- target-cited path seeding hit its cap, so some cited files were not prioritised.

### Recommended Follow-ups

- Check how the narration guard looks lines up (by follow/follow.go path) before placing the shadow line constants.
- Confirm whether actions.ShadowSenseRoll depends on room light, which decides whether Lamp 60 affects the statistical sense test.
- Get an owner ruling on whether F3c owns the unsensed-shadower catch-up and the forced sense seam.

## Dismissed Candidates

| Source Finding IDs | Reason |
| --- | --- |
| F-017 (test-integrity) | The hook built its follower list only from fromRoom occupants (RoomChange_ShadowFollow.go:91-107). A shadower whose first step is still pending is not in the second walk's fromRoom, so the hook would not have stepped it either. The engine's pending skip at step.go:101-103 is therefore not a behaviour change. The real gap, the missing catch-up, is covered by the merged F-002/F-005/F-006 finding. |
