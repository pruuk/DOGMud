# Skeptics' Council Review Report

## Run Metadata
- **Mode:** `car`
- **Target:** `diff:origin/master..HEAD`
- **Provider:** `claude`
- **Charters:** ruleset-compliance, intent-requirements, architecture-anti-sprawl, hostile-generalist, test-integrity, product-ux-design
- **Rules:** `docs/superpowers/plans/2026-12-16-follow-unification-f3a-shadow.md`, `docs/superpowers/specs/2026-12-14-follow-unification-design.md`
- **Target Kind:** `code`
- **Scope Tier:** `large`
- **Panel Cap:** 6
- **Matched Signals:** docs/, fallback, layout, secret, specs, usage
- **Duration:** 6m 20s
- **Completed At:** `2026-12-16T20:48:39Z`
- **Summary:** 4 Findings (Actionable), 2 Concerns (Investigate), 3 Observations (Informational), 1 Dismissed

### Warnings
- stopped staging surrounding repo files: reached max_staged_files cap (500) before repo/internal/actions/actions_test.go

## Triage Summary

| ID | Tier | Severity | Confidence | Basis | Title | Location |
| --- | --- | --- | --- | --- | --- | --- |
| A-001 | Finding | low | high | verified_source | follow/context.md and step.go comments contradict F3a's shadow-end, stale-clear and plan-split rules | repo/internal/follow/step.go:29-33, 89-91; repo/internal/follow/context.md:9-11, 76-79, 114-115 |
| A-002 | Finding | low | high | verified_source | Arrival-check tests never send a flee, so a flee-skipping gate on shadowArrival would pass | repo/internal/hooks/follow_shadow_test.go:293-298 (arrivalEvent) and the arrival tests; repo/internal/follow/step.go:24-25 |
| A-003 | Finding | low | high | verified_source | Lost-sight test counts the shadow-end line but allows extra contradictory lines | repo/internal/hooks/follow_shadow_test.go:463-490 |
| A-004 | Finding | low | high | verified_source | Shadow command doc comment says shadower follows any exit move; F3a steps shadowers on walks only | repo/internal/usercommands/skill.skullduggery.shadow.go:18-19 |
| A-005 | Concern | low | medium | target_text_only | Lost-sight end likely sends two end lines because EndShadow expires condition 87 via RemoveCondition | repo/internal/follow/shadow.go:54-56; repo/internal/actions/shadow.go:217-257 |
| A-006 | Concern | low | medium | target_text_only | TestOneShadowFollowSite no longer detects a shadow read plus Command inside internal/follow | repo/internal/guards/shadow_follow_guard_test.go:117-165 |
| A-007 | Observation | low | high | verified_source | Shadow help omits that losing sight of the quarry triggers the shadow cooldown | repo/_datafiles/world/dogmud/templates/help/shadow.template:3-5; repo/internal/actions/shadow.go:246-252 |
| A-008 | Observation | low | high | verified_source | Guard comment cites stale line step.go:178 for CommandFlagged (now step.go:200) | repo/internal/guards/shadow_follow_guard_test.go:125 |
| A-009 | Observation | low | medium | verified_source | LeaderOf reads shadowTarget twice and repeats the empty-quarry check | repo/internal/follow/kinds.go:154; repo/internal/follow/shadow.go:31-33 |

## Findings (Actionable)

### A-001: follow/context.md and step.go comments contradict F3a's shadow-end, stale-clear and plan-split rules
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `docs-accuracy`
- **Location:** `repo/internal/follow/step.go:29-33, 89-91; repo/internal/follow/context.md:9-11, 76-79, 114-115`
- **Verification Hint:** Read repo/internal/follow/step.go:29-55 and 89-91, and repo/internal/follow/context.md:9-11, 76-79 and 114-115. Compare them with rules/01 line 60 and rules/02 lines 600-601 and 985.
- **Finding:** The F3a docs update is incomplete, and the old text now contradicts the new rules. (1) The stepAfter docstring at step.go:32-33 says 'No move ends a link', but stepFollower ends a shadow on lost sight and drops it at a refused secret exit. The stepFollower docstring in the same file (step.go:134-136) already states that exception. (2) The comment at step.go:89-90 and context.md:114-115 say stale shadows are cleared when the quarry 'leaves by an exit, as the shadow hook did'. In the code, only a walk or a flee reaches clearStaleShadows: the early returns at step.go:43-55 stop every other cause first. Plan decision row 4 deliberately dropped the hook's clear on cause-other moves. (3) The Rules bullet at context.md:76-79 says a follower who cannot go 'keeps the link', which the file's own Shadow section (109-113) contradicts. (4) The Purpose paragraph at context.md:9-11 says NPC party and pack are moved in by 'F3 and F4', but spec 1.7 gives both to F4.
- **Evidence:** I read step.go: line 43 is `walked := evt.Cause == events.CauseWalk || evt.Cause == events.CauseFlee`, lines 44-55 return when !walked, and clearStaleShadows is at line 91 with the comment 'as the shadow hook did'. Lines 32-33 read 'No move ends a link'. Every Stage 3 reviewer confirmed the context.md text at lines 9-11, 76-79 and 114-115.
- **Failure Scenario:** A maintainer working on F3b or F3c trusts the 'No move ends a link' invariant or the context.md Rules bullet. They write catch-up code that assumes a shadow is still live after a lost-sight step, or they expect an arrest through an exit to clear a stale shadow, or they add NPC-party stepping in F3. Any of these breaks the plan's ruled behaviour.
- **Impact:** Documentation only, with no runtime defect. The task explicitly asks whether the docs are accurate, and the package's authoritative context doc and engine comments are wrong for the follow-on plans.
- **Recommendation:** Make one edit pass. Change 'No move ends a link' to add the shadow exception (lost sight, refused secret exit). Reword the stale-clear comment and the context bullet to 'when the quarry walks or flees out by an exit' and drop 'as the shadow hook did'. Add the shadow exception to the Rules bullet at context.md:76-79. Change 'F3 and F4 move them in' to 'F4 moves them in'.
- **Source Findings:** `F-003 (hostile-generalist), F-004 (intent-requirements), F-007 (ruleset-compliance)`
- **Adjudication Rationale:** All six Stage 3 reviewers identified these as one shared root cause, and all three were verified in source. They are merged into one documentation defect, kept at Tier 1 because the task asks for docs accuracy and the contradictions are proven in staged files, at low severity because nothing changes at runtime.

### A-002: Arrival-check tests never send a flee, so a flee-skipping gate on shadowArrival would pass
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `test-integrity`
- **Location:** `repo/internal/hooks/follow_shadow_test.go:293-298 (arrivalEvent) and the arrival tests; repo/internal/follow/step.go:24-25`
- **Verification Hint:** Apply the mutation at internal/follow/step.go:25 and run `go test ./internal/hooks/ -run TestFollowShadow_Arrival -count=1`.
- **Finding:** The task requires the arrival check to run on every move. The arrival tests pick between walkEvent (CauseWalk) and moveEvent (the zero-value cause, other) and never send CauseFlee. A mutation that skips shadowArrival on a flee would pass every TestFollowShadow_Arrival* test.
- **Evidence:** step.go:24-25 calls `stepAfter(evt); shadowArrival(evt)` with no cause filter, which I verified. arrivalEvent loops only over `walk` in {false, true}, and a Stage 3 test-integrity reviewer verified this.
- **Failure Scenario:** A refactor adds `if evt.Cause != events.CauseFlee { shadowArrival(evt) }`. A revealed shadower who flees into its quarry's room then keeps a live shadow with no spotted end or cooldown, and CI stays green.
- **Impact:** A gap in regression detection. The shipped code is correct today.
- **Recommendation:** In the arrival tests, iterate over the causes walk, flee and other instead of a bool.
- **Source Findings:** `F-008 (test-integrity)`
- **Adjudication Rationale:** Supported in Stage 3 and verified in source. The task explicitly asks whether the tests can fail, so this is a concrete defect in the tests.

### A-003: Lost-sight test counts the shadow-end line but allows extra contradictory lines
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `test-integrity`
- **Location:** `repo/internal/hooks/follow_shadow_test.go:463-490`
- **Verification Hint:** Insert sendLostLine before loseShadowToSight at internal/follow/step.go:144-147, then run `go test ./internal/hooks/ -run TestFollowShadow_APlayerShadowerThatCannotSeeTheQuarryGoLosesTheShadow`.
- **Finding:** TestFollowShadow_APlayerShadowerThatCannotSeeTheQuarryGoLosesTheShadow counts only the messages that contain ShadowLostSightLine. If an extra sendLostLine ('...so you stay here.') or a condition end line were also sent, the test would still pass.
- **Evidence:** Lines 481-485 count substring matches, then `require.Equal(t, 1, lost, ...)`. Other drained messages are ignored. Stage 3 confirmed this and extended it to the F-011 double-line question.
- **Failure Scenario:** A refactor calls sendLostLine before loseShadowToSight. The shadower then reads 'You can't see where Quarry went, so you stay here.' followed by 'Your shadow ends.', and the test still passes.
- **Impact:** The test cannot catch wrong or extra player-facing text on the new lost-sight path.
- **Recommendation:** Assert the exact list of drained shadower messages. Length 1, equal to ShadowLostSightLine, if that is the intended outcome.
- **Source Findings:** `F-009 (test-integrity)`
- **Adjudication Rationale:** Verified weak assertion with a concrete mutation that survives it. Supported and extended in Stage 3.

### A-004: Shadow command doc comment says shadower follows any exit move; F3a steps shadowers on walks only
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `docs-accuracy`
- **Location:** `repo/internal/usercommands/skill.skullduggery.shadow.go:18-19`
- **Verification Hint:** Compare repo/internal/usercommands/skill.skullduggery.shadow.go:18 with repo/internal/follow/step.go:93-110.
- **Finding:** The doc comment on the shadow command says the shadower moves whenever the target 'moves through an exit'. Under F3a, only a CauseWalk lists shadowers. A flee steps only fleeFollowers, which are companions. The help template and patch notes changed in the same diff correctly say 'walk out'.
- **Evidence:** I read step.go:93-110. `case events.CauseWalk` iterates FollowersOf, which includes KindShadow. `case events.CauseFlee` uses fleeFollowers. Three Stage 3 reviewers confirmed the comment text.
- **Failure Scenario:** A developer relies on the comment, expects a fleeing quarry to drag its shadower along, and either files a false regression or adds a flee path for shadowers, which contradicts spec 1.6.
- **Impact:** A code comment that disagrees with the shipped behaviour and with the help text. There is no runtime effect.
- **Recommendation:** Reword the comment to: 'When the target walks out through an exit, the shadower follows; a flee or any other move leaves it behind.'
- **Source Findings:** `F-005 (intent-requirements)`
- **Adjudication Rationale:** Verified and unchallenged. It is a separate file from the context.md cluster, so it stays a separate low-severity docs defect.

## Concerns (Investigate)

### A-005: Lost-sight end likely sends two end lines because EndShadow expires condition 87 via RemoveCondition
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `ux / redundant feedback`
- **Location:** `repo/internal/follow/shadow.go:54-56; repo/internal/actions/shadow.go:217-257`
- **Verification Hint:** Read actions/shadow.go:217-257 and check the condition 87 definition under _datafiles for its end text, or reproduce in game.
- **Finding:** loseShadowToSight calls actions.EndShadow, which calls ClearShadow, which calls c.RemoveCondition. DropShadow's own doc says RemoveCondition (an expiry) emits the condition's end line 'Your focus on the quarry breaks.' and that DiscardCondition skips it. On the new lost-sight path, the player probably reads the reason line and then the condition end line. The ClearShadow docstring ('no message') also contradicts DropShadow's doc.
- **Evidence:** actions/shadow.go:227 uses RemoveCondition, :240 uses DiscardCondition, and :230-233 documents the difference. Condition 87's end-message data is not staged.
- **Failure Scenario:** A shadower in a dark corridor loses sight of their quarry. They read 'You lose sight of your quarry. Your shadow ends.' and then 'Your focus on the quarry breaks.', which looks like two separate events.
- **Impact:** Cosmetic and reachable on the new path. Frequency unknown. The stop and spotted paths had the same pattern before this change.
- **Recommendation:** Narrowest fix: in loseShadowToSight, call DropShadow, then apply the cooldown and send the line. Changing EndShadow itself would also change the pre-existing stop and spotted paths, so that needs to be a deliberate, separately tested change. Also fix the ClearShadow docstring.
- **Source Findings:** `F-011 (product-ux-design)`
- **Adjudication Rationale:** The diagnosis is consistent with the staged docstrings, but whether the end line fires depends on condition data that is not staged. Stage 3 narrowed the fix to the new path.

### A-006: TestOneShadowFollowSite no longer detects a shadow read plus Command inside internal/follow
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `target_text_only` | **Category:** `guard weakening`
- **Location:** `repo/internal/guards/shadow_follow_guard_test.go:117-165`
- **Verification Hint:** Inspect internal/guards/follow_fork_guard_test.go (not staged). Add a shadowTarget+m.Command probe in catchup.go and run `go test ./internal/guards/`.
- **Finding:** The guard flags a file only when it contains both the literal `ShadowTargetOf(` and a `.Command(` call. Inside the engine, reads go through the unexported shadowTarget/shadowsLive (kinds.go already uses them), so a new file could pair a shadow read with m.Command without tripping this guard. The old exactly-one-command check was also removed.
- **Evidence:** The regex at :124 matches only `ShadowTargetOf\(`. kinds.go:85 and :154 call shadowsLive/shadowTarget. context.md:169-182 describes a follow_fork_guard_test.go that pins dispatchStep, but that file is not staged because staging is truncated.
- **Failure Scenario:** F3c adds `if q, live := shadowTarget(c); live { m.Command(exit) }` in catchup.go. That bypasses dispatchStep pending bookkeeping, and the shadow guards pass.
- **Impact:** Future-code risk only. It may already be covered by the unstaged follow fork guard.
- **Recommendation:** Also match `shadowTarget(`/`shadowsLive(` for files in internal/follow, or have the guard comment point to the fork guard that pins dispatchStep.
- **Source Findings:** `F-012 (test-integrity)`
- **Adjudication Rationale:** The weakening of the regex is verified, but the real impact depends on a guard in the truncated part of the workspace, so this belongs in Tier 2.

## Observations (Informational)

### A-007: Shadow help omits that losing sight of the quarry triggers the shadow cooldown
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `discoverability`
- **Location:** `repo/_datafiles/world/dogmud/templates/help/shadow.template:3-5; repo/internal/actions/shadow.go:246-252`
- **Verification Hint:** Read help/shadow.template and actions/shadow.go:246-257.
- **Finding:** The help now says losing sight ends the shadow but does not mention that this goes through EndShadow, which applies Balance.ShadowCooldown. A player who re-hides and shadows again may be refused unexpectedly.
- **Evidence:** The template has no mention of a cooldown. EndShadow calls TryCooldown. Stage 3 verified both.
- **Impact:** Minor friction. The cooldown refusal explains itself, and the Go default cooldown is 0.
- **Recommendation:** Add one help line: losing your quarry, being spotted, or `shadow stop` puts shadow on cooldown.
- **Source Findings:** `F-006 (product-ux-design)`
- **Adjudication Rationale:** Verified, but it is a help-text gap and the refusal message is self-explaining, so there is no real failure path. Informational.

### A-008: Guard comment cites stale line step.go:178 for CommandFlagged (now step.go:200)
- **Severity:** `low` | **Confidence:** `high` | **Evidence Basis:** `verified_source` | **Category:** `documentation-drift`
- **Location:** `repo/internal/guards/shadow_follow_guard_test.go:125`
- **Verification Hint:** Grep CommandFlagged in repo/internal/follow/step.go and compare with shadow_follow_guard_test.go:125 and :145.
- **Finding:** The comment in shadow_follow_guard_test.go:125 gives a hard-coded line number that has already drifted. The CommandFlagged dispatch is at step.go:200 in dispatchStep.
- **Evidence:** Stage 3 found the only CommandFlagged call at step.go:200. The probe at :145 asserts that the regex matches `u.CommandFlagged(exitName, flags)`.
- **Impact:** Misleading comment only. The self-probe would fail if anyone removed `(Flagged)?`, so the guard itself is not weakened.
- **Recommendation:** Name the symbol (dispatchStep in step.go) instead of a line number.
- **Source Findings:** `F-002 (architecture-anti-sprawl)`
- **Adjudication Rationale:** The drift is verified, but the test-integrity challenge showed the claimed failure path is blocked by the probe at :145, so this is informational.

### A-009: LeaderOf reads shadowTarget twice and repeats the empty-quarry check
- **Severity:** `low` | **Confidence:** `medium` | **Evidence Basis:** `verified_source` | **Category:** `simplification`
- **Location:** `repo/internal/follow/kinds.go:154; repo/internal/follow/shadow.go:31-33`
- **Verification Hint:** Read repo/internal/follow/kinds.go:154 and shadow.go:31-33.
- **Finding:** kinds.go:154 calls shadowTarget and checks `q != (Who{})`, then calls shadowsLive, which reads shadowTarget again and repeats both checks. That makes the q == leader comparison trivially true. The suggestion to inline dropShadowAtExit/loseShadowToSight is rejected: the wrappers keep the shadow-end policy and its rationale in shadow.go, by design.
- **Evidence:** kinds.go:154 `if q, _ := shadowTarget(c); q != (Who{}) && shadowsLive(c, q)`, and shadowsLive re-reads shadowTarget.
- **Impact:** Redundant read. No behavioural defect.
- **Recommendation:** Use `q, live := shadowTarget(c); if live && q != (Who{}) && c.IsHidden()` and keep the wrappers.
- **Source Findings:** `F-010 (architecture-anti-sprawl)`
- **Adjudication Rationale:** Three Stage 3 reviewers rejected removing the wrappers on cohesion grounds. Only the double-read nit survives, and it is informational.

## Coverage & Blind-Spot Audit

**Overall Assessment:** The F3a migration looks behaviourally sound. No runtime defect in parity, stale clear, secret-exit drop or the arrival check was upheld. The upheld defects are documentation drift (context.md and step.go comments, the shadow command comment) and two weak tests (flee is never covered by the arrival tests, and the lost-sight message assertion is count-based). Two Tier 2 concerns depend on unstaged data: condition 87's end line, and the follow fork guard.

### Charter Coverage

| Charter | Status | Notes |
| --- | --- | --- |
| ruleset-compliance | covered | Compared against plan decisions (rules/01 S1, S9, row 4) and spec 1.7 F4 ownership. This produced the merged context.md drift finding. The F-001 challenge was grounded in spec 1.2. |
| intent-requirements | covered | Named parity changes (walk-only stepping, lost-sight end with cooldown) were checked against step.go and the docs. Found context.md and command doc drift (F-004, F-005). |
| architecture-anti-sprawl | covered | Reviewed shadow.go wrappers, LeaderOf double read and guard comment drift. Wrapper inlining was rejected. The F-001 mechanism was refuted from the FollowersOf(fromRoom) listing. |
| hostile-generalist | covered | Found stepAfter docstring and stale-clear comment contradictions (F-003). Examined the pending backstop bounds. |
| test-integrity | covered | Found the arrival tests' missing flee cause (F-008), the count-based lost-sight assertion (F-009) and the guard regex weakening (F-012). Whether the fork guard pins dispatchStep could not be checked because that file is outside the staged files. |
| product-ux-design | partial | Help cooldown omission (F-006) verified. The double end-line UX (F-011) could not be confirmed because condition 87 data under _datafiles is not staged. |

### Blind Spots

- Workspace staging was truncated at 500 files (stopped before repo/internal/actions/actions_test.go). internal/guards/follow_fork_guard_test.go and the condition 87 data definition are not staged.
- The deleted hook internal/hooks/RoomChange_ShadowFollow.go is visible only through diff/changes.patch, so parity was checked against the patch text.
- No tests were executed. Mutation claims (F-008, F-009) rest on reading the code.

### Recommended Follow-ups

- Run the F-008 and F-009 mutations to confirm the tests survive them, then tighten the tests.
- Inspect follow_fork_guard_test.go to see whether dispatchStep is pinned, which would settle F-012.
- Check condition 87's end message and reproduce the lost-sight path to settle F-011.
- Do one doc edit pass over follow/context.md, the step.go comments and skill.skullduggery.shadow.go.

## Dismissed Candidates

| Source Finding IDs | Reason |
| --- | --- |
| F-001 (test-integrity) | The stranding mechanism is refuted. stepAfter lists candidates with FollowersOf(mover, fromRoom) (step.go:95), so a shadower whose first step has not landed is still in room A and is never considered on the quarry's B-to-C walk. The pending-busy gate (step.go:111-114) never applies to it. The deleted hook likewise only saw shadowers in the same room as the quarry, so this is parity, not a regression. A leftover pending entry is cleared by the follower's own RoomChange (step.go:37-38) or by clearStalePending after 2 rounds. The busy gate is the engine-wide spec 1.2 rule, and the plan explicitly defers the shadower catch-up to F3c (rules/01 S9 and row 58). |
