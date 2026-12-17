# Follow unification F2c: the sweep starts a catch-up; the bonded module's follow-on-foot goes

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A companion the Hull Sweeper sweeps to the airlock starts walking back to its owner at once, and is rejoined after `FollowRejoinRounds` if it has not arrived, even mid boss fight (answer 13). The bonded companion module's own "walk in after the owner" (`followOnFoot` and the `companion-follow` mob command) is deleted, since the engine now walks every companion. With that side effect gone, `HoldPosition` is a pure question, so the round sweep asks it as the end condition spec 1.5 lists, and the sweep start asks it as every other start does.

**Architecture:** Task 1 deletes `followOnFoot` and its command, settings and state from `modules/aicompanion`, so `holdFollow` is the sneaking hold only and queues nothing. Task 2 adds `follow.SweptAway(ownerUserId, m)`, called by `hooks.PushCompanionsToRoom` after each move: a fresh catch-up from the sweep round, built from the existing primitives (drop the pending entry, `endTrack`, `startTrack`), so `startTrack` keeps its signature and stays the one writer of a record. `sweepTracks` gains the `HoldPosition` end check.

**Tech Stack:** Go, the GoMud event queue, testify.

**Spec:** `docs/superpowers/specs/2026-12-14-follow-unification-design.md` (1.2 "Other state", the start round "never reset by a re-aim, except by a sweep"; 1.5 "When it starts", "The record ends", "A swept companion tracks back at once", "The bonded companion"; 3 item 7; 4.1 row for `TestHoldFollowHoldsOnlyTheBondedCompanion`; 4.2 F2 "Answer 13"; 5 "F2"). F2 is split in three (owner, 2026-12-15): F2a #1056 and F2b #1059 merged; this is F2c, the last of F2. Then F3 (Followers off, shadow) and F4 (NPC parties); nothing of either is here.

**Worktree:** `C:\Users\Calabe Davis\workspace\worktrees\DOGMud-follow-f2c`, branch `feature/follow-f2c`, from `origin/master` at Task 1. Remove it once the PR merges.

**No owner hands-on:** the owner does not test companions in DOGMud (owner, 2026-12-16). Headless only.

---

## Facts verified against source (2026-12-16, master `374b0ffb4`)

| # | Fact | Source |
|---|---|---|
| S1 | `startTrack(owner, m, now)` makes a record only when there is none (keeps an existing start round), skips a bonded-driven companion and one with a pending step, then clears the path and queues `mobs.PathtoCommand(true, ownerRoom)`; its comment says "The caller has asked HoldPosition where a hold applies"; `endTrack` deletes the record and clears the path | `follow/track.go:44-81` |
| S2 | `sweepTracks` end conditions: owner offline, owner dead, mob gone, `!isCompanionOf`, `bondedDriven`, with its owner; then the rejoin at `FollowRejoinRounds` unless the companion is in combat; else re-route when it has no route. It never asks `HoldPosition` (comment at `:95-96`) | `follow/track.go:92-124` |
| S3 | Comments that say `HoldPosition` has a side effect or is never asked in the sweep: `track.go:95-96, 174-175, 307-309`; `follow/context.md:101-103`; the test comment beside `TestCompanionTrack_NeverAsksTheHold` (`hooks/companion_follow_test.go:900`, which pins zero calls across `rejoinWait()+1` rounds) | grep |
| S4 | `PushCompanionsToRoom(owner, destRoomId)`: per entry of `owner.Character.Companions` with a live mob not already in the destination: "X is swept out of the room!" to the old room from a snapshot taken before the move, `actions.RelocateMobTo` (its `ok` is unused today), then "Your X is swept away!" to the owner. It checks no charm, so a stale entry is moved too. It starts no record; a swept companion waits for its owner's next move (V24) | `hooks/companion_follow.go:26-93` |
| S5 | The sweep's one caller is the behaviour-tree action `sweep_companions` (`actSweepCompanions`, each player in the room), wired by `behaviortree.SetCompanionSweep(hooks.CompanionSweepCallback)`; the Hull Sweeper uses it with `dest_room: 6442` | `behaviortree/actions_mob.go:325-352`; `main.go:300-303`; `hooks/companion_follow.go:15-24`; `_datafiles/world/dogmud/behaviors/crash_site_interior/9587-hull_sweeper.yaml:27` |
| S6 | Sweep tests (nine): `TestCompanionSweep_DepartureIsJudgedByTheCompanionsOwnLight`, `TestPushCompanionsToRoom_` `NilOwner`, `MovesCompanionGearIntact`, `AlreadyInDest`, `ACastSurvivesTheSweep`, `AHarmfulFoldAtTheFoeFizzles`, `AHelpFoldAtTheOwnerLeftBehindFizzlesAtLanding`, `TheSweptLineComesBeforeTheRetargetNotice`, `LinesAndAggroAtTheCaller`, `StaleCompanionEntry` (a `Companions` entry whose mob is gone). Their fixtures (`seedFollowRegistries`, `sweepFightScene`) do not reset the `follow` package | `hooks/companion_follow_test.go:47-60, 174-470` |
| S7 | `companionTrackScene` seeds rooms 1, 2, 3 with exits 1-east-2-east-3 and west back and builds the mapper, so room 3 has a route back to 1; `rootWolf` roots the Wolf; `TestCompanionTrack_RejoinsAtTheWait` gets "no way back" only by clearing room 3's exits | `hooks/companion_follow_test.go:475-600, 663-664` |
| S8 | A sweep's RoomChange is cause other with a mob mover: `OnRoomChange` deletes its pending entry, drops catch-ups it leads, and returns; neither `companionLanded` nor `companionWalkedOff` runs (both need cause walk), so a record the sweep starts survives that event | `follow/step.go:24-60` |
| S9 | `holdFollow` (installed by `companionai.SetHolder`): false unless the module is on and the mob is the owner's driven bonded companion; when the owner is not hidden or `HoldWhenSneaking` is off it returns `followOnFoot(c, u)`; else it holds unless the companion is hidden too | `modules/aicompanion/autonomy.go:607-638`; `aicompanion.go:289` |
| S10 | `followOnFoot` returns false unless `cfg.FollowOnFoot`; otherwise, with an ordinary exit to the owner, it queues `companion-follow <from> <to>` 0.15 to 0.45 s later and sets `c.followPending`, `c.followSince`; `mobCompanionFollow` takes the step if the mob and owner are where they were | `autonomy.go:683-721`; `loot.go:38, 214-260`; `aicompanion.go:97-98, 630`; `autonomy.go:79` |
| S11 | Module config `FollowOnFoot` (default true), `FollowDelayMin` (0.15), `FollowDelayMax` (0.45), parsed and bounded in `config.go`, which reads each key it wants by name (`get(...)`); tested by `TestFollowDelayBounds`; documented in `docs/aicompanion/settings.md:267-269` and `testing-and-prompts.md:263-268`. No `config.yaml` names them | `modules/aicompanion/config.go:84-86, 240-257, 298-300, 419-427`; `aicompanion_test.go:1860-1885`; grep |
| S12 | `companion-follow` is listed among mob-only commands in `actions/divergences.go:234`; it is a mob command, not one of the module's player commands (`PlayerCommandNames`) | `actions/divergences.go:229-238`; `aicompanion.go:604-630` |
| S13 | `TestHoldFollowHoldsOnlyTheBondedCompanion` builds the module with `Config{Enabled: true, HoldWhenSneaking: true}` (so `FollowOnFoot` is false) and tests the sneaking hold only | `modules/aicompanion/follow_test.go:14-38` |
| S14 | The module is off and never enabled in DOGMud (owner 2026-12-15) | memory `project-ai-companion-module-stays-off` |
| S15 | Fork guard: `tracks[...]` is written only in `startTrack` and deleted only in `endTrack`; `TestFollowFork_DeletedNamesStayDeleted` probes a list of deleted patterns in `internal/`, `modules/` and `main.go` | `guards/follow_fork_guard_test.go:20-50` and `TestFollowFork_OneCarryAndOneCatchUpStart` |
| S16 | `dispatchStep` queues the follower's exit command when it records the pending step; dropping the pending entry does not cancel that input; a stale exit that walks a companion with a record leaves the record alone (`companionWalkedOff` acts only with no record), and `advanceMobPath` re-paths a mob moved off its route to the same waypoints | `follow/step.go:169-188`; `follow/track.go:176-197`; `hooks/NewRound_IdleMobs.go:195-217` |
| S17 | `mob.GetLastCommandTurn()` reads the turn of the mob's last queued command | `mobs/mobs.go:955` |

## Decisions taken without asking

| Decision | Why | If wrong |
|---|---|---|
| `follow.SweptAway(ownerUserId int, m *mobs.Mob)`, called by the sweep after a move that landed: unless the mob is no live companion of the owner or `HoldPosition` holds it, `delete(pending, w)`, `endTrack(w)`, then `startTrack(owner, m, now)`, which writes a record with the sweep round | Spec 1.2: only a sweep resets the start round. Built from the existing primitives, so `startTrack` keeps its one signature and stays the one writer (S15). It asks `HoldPosition` because spec 1.5 says a held companion gets no record at any start, and Task 1 makes the hold pure first | A `fresh` flag on `startTrack` |
| The sweep drops a pending step's entry; the exit command that step queued may still run from the airlock and walk the companion one room. That is tolerated: the record survives (`companionWalkedOff` leaves a companion with a record alone) and `advanceMobPath` re-paths it to its owner (S16). The carry skips a pending companion instead because the carry must not leave a companion away; the sweep is meant to | A queued input cannot be cancelled without a new mechanism | Cancel queued mob inputs |
| A swept stale `Companions` entry (S4) is still moved, as today, and gets no record | The sweep's own moves are unchanged; the record's first end check would drop it anyway | |
| `sweepTracks` asks `HoldPosition` once per record per round, after `bondedDriven`, and a hold ends the record | Spec 1.5 lists "HoldPosition holds it". F2b deferred it because `holdFollow` had a side effect; Task 1 removes it first, so the call is pure when Task 2 adds it. The holder is one map lookup and a few field reads (S9). Today only a driven bonded companion is ever held, and it never has a record, so a player sees no change | Keep the bonded exemption as the only hold check |
| The module's `FollowOnFoot`, `FollowDelayMin`, `FollowDelayMax` keys are deleted, not kept as ignored settings | Nothing reads them once `followOnFoot` goes (no dead config). A server config that still names them loads as before, since `config.go` reads only the keys it wants (S11) | Keep the keys, documented as unused |
| `holdFollow` keeps its sneaking hold unchanged; spec 1.5's "the module answers it while it drives an errand" is the engine's `bondedDriven` exemption (`companionai.DrivesBonded`) | F2b found the two equivalent: the module drives every bonded companion it bonds, and a driven bonded companion gets no record and is never re-aimed. Making `holdFollow` answer during errands would add a second path to the same answer | Make `holdFollow` answer true during an errand |

## File structure

- Task 1: `modules/aicompanion/autonomy.go`, `loot.go`, `aicompanion.go`, `config.go`, `context.md`, `aicompanion_test.go`, `follow_test.go`; `internal/actions/divergences.go`; `internal/companionai/context.md`; `docs/aicompanion/settings.md`, `testing-and-prompts.md`.
- Task 2: `internal/follow/track.go`, `context.md`; `internal/hooks/companion_follow.go`; `internal/hooks/companion_follow_test.go`.
- Task 3: `internal/guards/follow_fork_guard_test.go`; `docs/PATCH_NOTES.md`.

Every subagent: edit files with the Edit and Write tools only, never `sed -i`, shell redirection or Python into a repo file; `git add` named paths only; never stash; never `--no-verify`.

---

### Task 1: The bonded module's follow-on-foot goes

- [ ] **Step 0: Create the worktree**

```bash
cd "C:/Users/Calabe Davis/workspace/DOGMud" && git fetch -q origin && git worktree add -b feature/follow-f2c "C:/Users/Calabe Davis/workspace/worktrees/DOGMud-follow-f2c" origin/master
```

- [ ] **Step 1: A test that can fail.** In `follow_test.go` add `TestHoldFollowQueuesNothingWhenTheOwnerIsNotSneaking`: a module with `Enabled: true`, `HoldWhenSneaking: true` and, for now, `FollowOnFoot: true` plus the two delay keys at their defaults; the owner not hidden, one ordinary exit from the bonded companion's room to the owner's (read `harmWorld` and give the bonded mob a room one exit away; build rooms the way the module's other tests do). Assert `holdFollow` is false for the bonded companion and `her.GetLastCommandTurn()` is unchanged across the call (S17). Run it on master: it must FAIL (today `followOnFoot` returns true and queues `companion-follow`). Keep `TestHoldFollowHoldsOnlyTheBondedCompanion` (spec 4.1) unchanged.
- [ ] **Step 2: Delete.** `followOnFoot`; in `holdFollow` the not-sneaking branch returns false, and its doc comment says it holds the driven bonded companion while its owner sneaks and the engine walks it otherwise; `mobCompanionFollow`, `cmdCompanionFollow` and its `RegisterCommand`; `followPending`, `followSince` and the reset at `autonomy.go:79`; `FollowOnFoot`, `FollowDelayMin`, `FollowDelayMax` in `Config`, their defaults, parsing and bounds; `TestFollowDelayBounds` (keep any of its assertions not about the three keys); the `companion-follow` row in `divergences.go`; now-unused imports. Remove the three keys from the Step 1 test's `Config` literal.
- [ ] **Step 3: Docs.** `docs/aicompanion/settings.md:267-269` loses the three keys; `testing-and-prompts.md:263-268` says the engine walks the companion in after its owner (no delay setting). `modules/aicompanion/context.md` and `internal/companionai/context.md` lose `followOnFoot` and `companion-follow` and say the hold is the sneaking hold only, with no side effect.
- [ ] **Step 4: Run** `go build ./... && go test ./modules/aicompanion/ ./internal/actions/ ./internal/usercommands/ ./internal/guards/ -count=1` (Step 1's test now passes) and `grep -rn "followOnFoot\|companion-follow\|FollowDelay\|FollowOnFoot\|followPending" --include=*.go --include=*.md internal modules docs/aicompanion` (only historical records may remain).
- [ ] **Step 5: Commit** `refactor(aicompanion): the engine walks the bonded companion; followOnFoot and companion-follow go`.

---

### Task 2: The sweep starts a catch-up; the hold ends a record

- [ ] **Step 1: Test isolation.** `seedFollowRegistries` (`companion_follow_test.go:47`) gains `t.Cleanup(follow.ResetForTest())` (`ResetForTest` empties the engine's state and returns its restore, `follow/who.go:176`), so a record the sweep now starts never leaks into a later test (S6).
- [ ] **Step 2: Failing tests** in `companion_follow_test.go`, on `companionTrackScene` (room 3 HAS a route back to room 1, S7; a test that needs the Wolf to stay calls `rootWolf`), sweeping by `hooks.PushCompanionsToRoom(owner, 3)`:
  - `TestCompanionSweep_StartsACatchUpAtTheSweepRound`: right after the sweep (before any round), a record exists with `TrackStartForTest` equal to the sweep round and a `pathto` to room 1 is queued, with no Owner move.
  - `TestCompanionSweep_ResetsAnExistingRecordsStartRound`: the Wolf in room 2, rooted; `StartTrackForTest` at round R; advance k rounds with 1 <= k < `rejoinWait()`; assert the record still exists with start round R; sweep to room 3; the start round is now R+k.
  - `TestCompanionSweep_WalksBackWithoutAnOwnerMove`: not rooted; after the sweep the Wolf walks the route back to room 1 within `rejoinWait()` rounds, with no "runs off suddenly." and no Owner command; the record ends.
  - `TestCompanionSweep_RejoinsMidFightAtTheWait` (spec 4.2 answer 13): the Wolf rooted before the sweep; the Owner in a fight in room 1 (engage a rat there); at `rejoinWait()-1` rounds after the sweep the Wolf is still in room 3; at `rejoinWait()` it is in room 1 with the rejoin lines; the Owner's fight does not hold it.
  - `TestCompanionSweep_APendingStepIsDroppedAndTheRecordSurvives`: from a real walk: the Owner walks east with the Wolf beside it and, before pumping, the sweep moves the Wolf to room 3; assert right after the sweep that the Wolf's pending entry is gone and a record exists; then pump and run rounds; the Wolf ends with its Owner and the record ends.
  - `TestCompanionSweep_AStaleCompanionEntryIsMovedButGetsNoRecord`: a `Companions` entry whose live mob is no longer charmed to the Owner (unlike `TestPushCompanionsToRoom_StaleCompanionEntry`, whose mob is gone): asserted right after the sweep, before any round, the mob is in room 3 and has no record. Passes on master; it guards `SweptAway`'s companion check (Step 4 proof).
  - `TestCompanionSweep_AHeldCompanionGetsNoRecord`: a holder (`companionai.SetHolder`) holding the Wolf; it is moved, no record, no route. Passes on master; Step 4 proves it.
  - `TestCompanionSweep_ADrivenBondedCompanionGetsNoRecord` (`companionai.SetBondedCheck`, `SetDrivesCheck`); passes on master (startTrack's exemption); a regression guard.
  - Replace `TestCompanionTrack_NeverAsksTheHold` with `TestCompanionTrack_EndsWhen_HoldPositionHoldsIt`: the Wolf rooted in room 3 with a record and a counting holder answering false survives one round with exactly one call; then the holder answers true for the Wolf and the next round ends the record and clears its path.
  - The nine sweep tests of S6 must pass unchanged.
- [ ] **Step 3: Run them to see the new ones fail** (`go test ./internal/hooks/ -run 'CompanionSweep|EndsWhen_HoldPosition' -count=1`), except the three marked as passing on master.
- [ ] **Step 4: The engine.**
  - `SweptAway(ownerUserId int, m *mobs.Mob)` in `track.go` (decisions table): `owner := Who{UserId: ownerUserId}`; return unless `m != nil`, `isCompanionOf(owner, m)` and `!companionai.HoldPosition(ownerUserId, m.InstanceId)`; `w := Who{MobInstanceId: m.InstanceId}`; `delete(pending, w)`; `endTrack(w)`; `startTrack(owner, m, util.GetRoundCount())`. Doc comment cites spec 1.2, 1.5 and answer 13 and says why the pending step is dropped.
  - `sweepTracks`: after `case bondedDriven(m):` add `case companionai.HoldPosition(tr.owner.UserId, m.InstanceId):` (spec 1.5); its comment loses "never asks HoldPosition".
  - `hooks.PushCompanionsToRoom`: `if _, _, ok := actions.RelocateMobTo(mob, destRoom); ok { follow.SweptAway(owner.UserId, mob) }` before the owner's line (`RelocateMobTo` returns `from, departSnap, ok`, `actions/relocate_mob_to.go:24`). Its doc comment: a swept companion now tracks back at once (answer 13).
  - Fix the stale comments of S3: `track.go:174-175` and `307-309` (the hold has no side effect now; keep the order only if it still has a reason, else say why it stays) and `follow/context.md:101-103` (the hold is asked in the sweep too).
  - Proofs (each by a temporary Edit, then revert by Edit): `_StartsACatchUpAtTheSweepRound` fails without the `SweptAway` call; `_ResetsAnExistingRecordsStartRound` fails without the `endTrack(w)`; `_APendingStepIsDroppedAndTheRecordSurvives` fails without the `delete(pending, w)`; `_AStaleCompanionEntryIsMovedButGetsNoRecord` fails without the `isCompanionOf` check; `_AHeldCompanionGetsNoRecord` fails without the hold check; `_EndsWhen_HoldPositionHoldsIt` fails without the new sweep case.
- [ ] **Step 5: Run** `go build ./... && go test ./internal/follow/ ./internal/hooks/ ./internal/guards/ ./internal/usercommands/ ./modules/aicompanion/ -count=1`.
- [ ] **Step 6: Commit** `feat(follow): a swept companion tracks back at once; the hold ends a record`.

---

### Task 3: Guard, docs, gates, PR

- [ ] **Step 1: Guard.** `TestFollowFork_DeletedNamesStayDeleted` gains probes for `func (m *AICompanionModule) followOnFoot(`, `func mobCompanionFollow(` and the string `` `companion-follow` ``. `TestFollowFork_OneCarryAndOneCatchUpStart` keeps passing unchanged (`startTrack` is still the one writer, `endTrack` the one deleter).
- [ ] **Step 2: Docs.** `internal/follow/context.md` Companions section: the sweep start (`SweptAway`: fresh round, pending entry dropped, held or stale entries get none) and the hold end check. `docs/PATCH_NOTES.md` 2026-12-16 follow entry, one bullet: a companion swept out of a fight now starts walking back to you at once, and finds you within about half a minute even if you are still fighting.
- [ ] **Step 3: Gates.** `gofmt -l internal/ modules/ main.go` empty; `go build ./...`; `go vet ./...`; `bash tools/lint.sh` 0 issues; `go test ./... -count=1`; the isolated boot check (Server Ready, no panic).
- [ ] **Step 4: Review.** Skeptics CAR on `origin/master..HEAD`, rules = this plan and the spec; verify each finding against source; fix; log the run in `field-feedback.md`.
- [ ] **Step 5: Ship.** Push; PR "Part of #779"; merge on green; comment on #779; remove the worktree; memory.

## Self-review

- Spec coverage for F2c: the sweep as a catch-up start with the round reset (1.2, 1.5, answer 13, section 3 item 7): Task 2. `followOnFoot` and `companion-follow` deleted (1.5 "The bonded companion"; 5 "F2"): Task 1. "HoldPosition holds it" as an end condition and at every start (1.5): Task 2, after Task 1 makes the hold pure. `TestHoldFollowHoldsOnlyTheBondedCompanion` (4.1): kept unchanged, with a new test that fails on master and passes after the deletion. Guard (4.3): Task 3.
- Spec 4.2 answer 13 tests: a record at the sweep round, an existing one reset, walking back without an owner move, a rejoin mid fight at the wait: Task 2, each specified so it can fail.
- Order: Task 1 lands before any new `HoldPosition` call (review A-006).
- Not here: every `FollowersAreOff()` check and the shadow kind (F3); NPC parties (F4).
