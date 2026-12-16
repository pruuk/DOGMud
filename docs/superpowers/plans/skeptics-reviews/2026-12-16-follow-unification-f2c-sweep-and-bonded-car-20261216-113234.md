# Skeptics' Council Review Report

> Restored from the review tool's output on 2026-12-16: the auto-saved copy in the worktree's
> `skeptics-reviews/` folder was deleted before it was moved here. Content as the tool returned it.

## Run Metadata
- **Mode:** `car`
- **Target:** `diff:origin/master..HEAD`
- **Provider:** `claude`
- **Charters:** ruleset-compliance, intent-requirements, architecture-anti-sprawl, hostile-generalist, test-integrity, security-abuse
- **Rules:** `docs/superpowers/plans/2026-12-16-follow-unification-f2c-sweep-and-bonded.md`, `docs/superpowers/specs/2026-12-14-follow-unification-design.md`
- **Target Kind:** `code`
- **Scope Tier:** `large`
- **Duration:** 3m 54s
- **Completed At:** `2026-12-16T18:32:34Z`
- **Summary:** 4 Findings (Actionable), 1 Concerns (Investigate), 0 Observations (Informational), 0 Dismissed

### Warnings
- stopped staging surrounding repo files: reached max_staged_files cap (500) before repo/internal/guards/system_subject_guard_test.go

## Triage Summary

| ID | Tier | Severity | Confidence | Basis | Title | Location |
| --- | --- | --- | --- | --- | --- | --- |
| A-001 | Finding | low | high | verified_source | aicompanion testing doc wrongly calls a fight sweep (and locked/secret-door walks) an engine carry | docs/aicompanion/testing-and-prompts.md:265-267 |
| A-002 | Finding | low | high | verified_source | HoldPosition contract still says it is asked once per owner move; now called every sweep and every round per record | internal/companionai/companionai.go:38-44; internal/companionai/context.md:90; internal/follow/context.md:101 |
| A-003 | Finding | low | high | verified_source | Deleted-names guard omits FollowOnFoot, FollowDelayMin/Max, followPending and followSince | internal/guards/follow_fork_guard_test.go:26-28 |
| A-004 | Finding | low | high | verified_source | Sweep-with-pending-step test never fires the stale exit, so 'record survives stale walk' is untested | internal/hooks/companion_follow_test.go:1072-1090 |
| A-005 | Concern | low | low | target_text_only | holdFollow no-command test relies on GetLastCommandTurn, which may not change in a unit test | modules/aicompanion/follow_test.go:65-71 |

## Findings (Actionable)

### A-001: aicompanion testing doc wrongly calls a fight sweep (and locked/secret-door walks) an engine carry
The rewritten "Following" section said a locked or secret door and "being pulled out of a fight" are handled by the engine's carry. After F2c a sweep goes through `follow.SweptAway` (a catch-up start, never `carryCompanions`), and for the module-driven bonded companion `startTrack` returns at `bondedDriven`, so the module brings her back. A walk through a locked or secret door is a walk. Recommendation: remove those two from the carry list; say the module brings a bonded companion back after a sweep.

### A-002: HoldPosition contract still says it is asked once per owner move
`companionai.go:42` and `companionai/context.md:90` say the hold is asked once per companion per owner move; F2c adds calls in `SweptAway` and every round in `sweepTracks`. Recommendation: list every call site and state the holder must have no side effects.

### A-003: Deleted-names guard omits the deleted settings and controller fields
`TestFollowFork_DeletedNamesStayDeleted` guards `followOnFoot`, `mobCompanionFollow` and `companion-follow`, not `FollowOnFoot`, `FollowDelayMin`, `FollowDelayMax`, `followPending`, `followSince`. Recommendation: extend the pattern with probes.

### A-004: Sweep-with-pending-step test never fires the stale exit
`TestCompanionSweep_APendingStepIsDroppedAndTheRecordSurvives` queued "east" and swept to room 3, which has no east exit, so the tolerated stale walk was never exercised, and no record assertion followed the pump. Recommendation: make the stale exit walk the companion, then assert the record survives and the Wolf ends with its Owner.

## Concerns (Investigate)

### A-005: holdFollow no-command test relies on GetLastCommandTurn
If `Mob.Command` stamped a counter that does not advance in a unit test, a reintroduced command could go unseen. Recommendation: show the Step 1 run failing on master, or assert on queued inputs.

## Coverage & Blind-Spot Audit

Overall: F2c looks sound at runtime; no reviewer found a sweep that leaves a companion with no record or a stale route. All upheld defects are low severity. Blind spots: staging truncated at 500 files (`internal/mobs/mobs.go`, help files and the remaining guards not visible); no reviewer mechanically checked that every test the plan names exists in the diff.

## Resolution (controller, 2026-12-16)

- A-001: fixed, `docs/aicompanion/testing-and-prompts.md` rewritten as recommended.
- A-002: fixed, the `HoldFunc` comment and `companionai/context.md` list every call site and require a pure handler (`follow/context.md` already did after Task 2).
- A-003: fixed, five names added to the pattern with probes.
- A-004: fixed, the test now has the Owner walk west from room 2 and the Wolf swept to room 3, whose west exit leads to room 2; the stale step walks it one room and the record survives. Proved able to fail by making `companionWalkedOff` end an existing record.
- A-005: no change. Task 1's run showed the test failing on master code ("a walking owner's companion is not held: the engine walks her in") before the deletion, so the probe can fail.
