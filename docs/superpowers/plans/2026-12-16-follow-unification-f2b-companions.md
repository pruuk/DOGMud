# Follow unification F2b: companions walk, track and rejoin; the transport goes

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A companion walks in after its owner through the same exit with ordinary leave and arrive lines; one left behind walks a route back, and if it has not arrived after `FollowRejoinRounds` (8 rounds, 32 seconds) it finds its owner with a line. A move that is not a walk (recall, respawn, arrest, a quest move, boarding) still brings every companion at once. The companion transport inside `rooms.MoveToRoom` is deleted.

**Architecture:** The engine's kind gate gains `KindCompanion`, so the one step function walks companions. A new file, `internal/follow/track.go`, holds the companions' catch-up: one start function, a round sweep (end conditions, rejoin, re-route), and the rejoin. `OnRoomChange` gains the one carry branch for a player's move with no exit. `rooms.SetCompanionTransport`, its callback and `hooks.TransportCompanions` go; the bonded module's last resort calls the engine's rejoin.

**Tech Stack:** Go, the GoMud event queue, testify.

**Spec:** `docs/superpowers/specs/2026-12-14-follow-unification-design.md` (1.2 "Other state"; 1.3 steps 1, 2, 3, 6, 8, 9; 1.5; 1.6; 1.7 rows 3 and 5; 1.9; 3 items 1, 2, 6; 4.1 rows for the transport tests; 4.2 F2; 4.3; 5 "F2"). F2 is split in three (owner, 2026-12-15): F2a merged as PR #1056; this is F2b; F2c makes the Hull Sweeper's sweep a catch-up start and deletes `followOnFoot`.

**Worktree:** `C:\Users\Calabe Davis\workspace\worktrees\DOGMud-follow-f2b`, branch `feature/follow-f2b`, from `origin/master` at Task 1. Remove it once the PR merges.

---

## Facts verified against source (2026-12-16, master `2c53dfcd4`)

| # | Fact | Source |
|---|---|---|
| S1 | The engine steps `steppedKinds = {follow, party, charmed}`; `OnRoomChange` returns at once for any cause but walk and flee, and for a walk or flee with no exit | `follow/step.go:14, 31-42` |
| S2 | `stepFollower`'s mob branch: the charmed fight rule (`staysToFight`, kind charmed only), then `NPCMayFollowThrough` (always passes for a mob charmed to the player leader), then `dispatchStep`, which records the pending step and queues `mob.Command(exit)` | `follow/step.go:87-101, 109-131`; `actions/follow_secret.go:91-101` |
| S3 | On a flee, `fleeFollowers` steps every companion of the fleer standing in the old room, as kind companion, ignoring the hold and the fight; until now the transport had carried the unheld ones first | `follow/kinds.go:60-77`; `follow/step.go:49-51` |
| S4 | A step that does not land goes to `keepCatchUp`, which makes a one-room record only for kinds follow and party (players) and charmed (mobs); kind companion gets nothing | `follow/catchup.go:16-28, 48-53`; `follow/step.go:136-152` |
| S5 | `onNewRound` runs `expireFollows`, `clearStalePending`, `sweepCatchUps`; MobDeath and PlayerDespawn drop the pending step and catch-up records | `follow/listeners.go:24-62` |
| S6 | Every player move ends in `rooms.moveToRoom`, which queues the RoomChange (with its cause) and then calls the transport synchronously when the room changed; wired at `main.go:303` | `rooms/roommanager.go:29-38, 403-415, 541-556` |
| S7 | `TransportCompanions`, per live companion not already in the new room and not held (`companionai.HoldPosition`): `actions.InterruptWorkOnMove`; old-room snapshot; `RemoveMob`; "`<mob>` follows `<owner>`." to the old room by the snapshot, both names identity-tagged, owner excluded; `AddMob`; "Your `<name>` rejoins you." to the owner (`items.NameWithoutArticle`); `actions.ClearAggroIfTargetAbsent` | `hooks/companion_follow.go:38-118` |
| S8 | `RejoinBondedCompanions` (installed as `companionai.Rejoin`) calls `TransportCompanions(user, 0, room)`; the bonded module calls it after `RescueRounds` | `hooks/companion_bonded.go:135-146`; `hooks/hooks.go:22`; `modules/aicompanion/travel.go:309` |
| S9 | `holdFollow` holds only the bonded companion the module drives (`c.instanceId == mobInstanceId`), while its owner sneaks or for `followOnFoot`, which queues `companion-follow` as a side effect. The module is off and never enabled in DOGMud | `modules/aicompanion/autonomy.go:606-640`; memory `project-ai-companion-module-stays-off` |
| S10 | `actions.RelocateMobTo(mob, to)` moves with no interrupt, no line and both aggro clears, returning the old room and its snapshot. Mob `go <roomId>`'s relocation sends "`<mob>` runs off suddenly." (`ExitRoomMessageWrapper`, audio "You hear hurried footsteps receding.") and "`<mob>` enters from nearby." (`EnterRoomMessageWrapper`, audio "You hear footsteps approaching."), neither when the mob was sneaking before the move | `actions/relocate_mob_to.go`; `mobcommands/go.go:39-41, 92-137` |
| S11 | A mob's walk (`actions.RelocateMob`) interrupts work and ends foes' aggro on it, but not its own aggro on a foe left behind | `actions/relocate_mob.go:111-118` |
| S12 | `mobs.PathtoCommand(true, id)` is a found-only `pathto`; a failed found-only search is cached for 10 rounds; `advanceMobPath` in `IdleMobs` walks a charmed mob's path, skips a mob in a fight or being swung at, and re-paths a mob that was moved off its path to the same waypoints | `mobs/pathto.go:16`; `mobcommands/pathto.go:18-120`; `hooks/NewRound_IdleMobs.go:84-111, 169-216` |
| S13 | `mobs.PathQueue` has `Clear`, `Len`, `Current`, `Waypoints`, `SetPath` | `mobs/mobs_path.go:19-74` |
| S14 | Cause-other player moves (all through `rooms.MoveToRoom`): behaviour-tree room move, ferry boarding, login placement, quest reward room, respawn, fold-recall, quest engine move, admin build and teleport (and its party carry), character change, start, instance close, arrest (`justice.aMoveFn`), the login spawn | grep `rooms.MoveToRoom(` without tests; `rooms/instances.go:213`; `justice/arrest.go:83`; `world.go:344` |
| S15 | Balance knob idiom: a `ConfigInt` field in `configs/config.balance.go`, its default repaired in a `validate*` function, the shipped value under `Balance:` in `_datafiles/config.yaml`; `ProneAutoStandRounds: 5` sits at `config.yaml:794`; the companion knobs are at `config.balance.go:964-968`, validated in `config.balance.mobs.go:219` | as named |
| S16 | `Character.IsDead()` and `IsAlive()` exist | `characters/character.go:988, 996` |
| S17 | Tests that call or name the transport: `hooks/companion_follow_test.go` (`TestTransportCompanions_*`, `TestCompanionFollow_DepartureIsJudgedByTheCompanionsOwnLight`, `transportEngineScene` with F2a's two real-transport tests, `TestTransportCompanions_HoldKeepsOnlyTheHeldCompanion`), `hooks/mob_move_interrupts_craft_test.go:214`, `hooks/charm_expiry_test.go:187-202` (comment and message); the guard's `charmedLoopAllowed` entry for `TransportCompanions` | grep |
| S18 | Docs and comments naming the transport: `actions/context.md:467, 568`; `companionai/context.md:85, 90`; `follow/context.md:89`; `hooks/context.md:1391, 1406, 1409`; `modules/aicompanion/context.md:576`; comments in `hooks/NewRound_MobRoundTick.go:490`, `ferry/factor.go:327`, `characters/engagement_storage.go:69`, `hooks/idle_targeted_mob.go:29`, `targeting/score.go:9`, `companionai/companionai.go:152-163`, `modules/aicompanion/travel.go:20, 277-279` | grep |
| S19 | `hooks` imports `usercommands` and `mobcommands`, so a hooks test can run player and mob commands and call `IdleMobs`; `usercommands` tests cannot import `hooks`. `follow` imports `actions`, `mobs`, `users`, `util`; `actions` imports `configs`, `messaging`, `companionai` | `go list` |
| S20 | Companions a DOGMud player can get: the charm and tame spells, `summon-steppe-spirit` (quest 12), the conjure and raise spells, the homunculus and the manifester's companions; all are companions (in `Companions` and charmed) | `hooks/charm_spell.go:107-120`; `hooks/companion_summon.go:106`; `_datafiles/world/dogmud/spells/`; `dialogue/ironwind_steppe/241.yaml:305-309` |
| S21 | Tests build a route over seeded rooms with `mapper.GetMapper(roomId, true)` | `mobcommands/pathto_route_test.go:41-47` |
| S22 | `hooks.RegisterListeners` registers the engine (`follow.RegisterListeners`) before `IdleMobs`, so on each NewRound the engine's sweep runs before `advanceMobPath` | `hooks/hooks.go:53, 83` |
| S23 | `mob.Command` queues an `events.Input`; a relocation does not cancel it, so a step queued before a carry would run from the new room | `mobs/mobs.go:964-995` |
| S24 | `moveToRoom` queues the RoomChange whether or not the room changed; only the transport call checks `fromRoomId != newRoom.RoomId` | `rooms/roommanager.go:542-555` |
| S25 | Instance close moves each player out with `MoveToRoom`, then deregisters the instance and drops its rooms from memory (`TryEphemeralCleanup`) in the same call; `RelocateMobTo` still lands a mob whose old room no longer loads | `rooms/instances.go:197-231`; `rooms/ephemeral.go:203-250`; `actions/relocate_mob_to.go` |
| S26 | `OnRoomChange` deletes the mover's pending step as its first act, before the cause check; the walk and flee branches feed one `stepFollower` loop | `follow/step.go:24-66` |
| S27 | `TestFollowFork_OneDispatchFunction` fails on any `Command`/`CommandFlagged` call in `internal/follow` outside `dispatchStep` | `guards/follow_fork_guard_test.go:74-120` |

## Decisions taken without asking

| Decision | Why | If wrong |
|---|---|---|
| The companion catch-up lives in its own file and map (`internal/follow/track.go`, `tracks map[Who]track`), separate from the one-room `catchUps` | The two have different triggers, end rules and outcomes (spec 1.5 against 1.5a); one map would need a kind switch in every function | One map with a kind field |
| A record holds the owner and its start round only; "is a route queued" is read from the mob's own path (`Path.Len() > 0` or `Path.Current() != nil`) each round | The path is the truth: a schedule or a refused search clears it (S12), and a stored flag would drift | Store the flag and keep it in step |
| `HoldPosition` is asked once per companion per owner move, in `OnRoomChange` (walk: the step filter, then the catch-up start reuses the same answer; carry), never on a flee and never in the round sweep; the sweep's end check for spec 1.5's "HoldPosition holds it" asks the bonded exemption instead | `holdFollow` has a side effect (it queues `companion-follow`, S9) and holds only the bonded companion its module drives (`c.instanceId == mobInstanceId`), which never has a record (the exemption at the start), so the two answers agree for every companion that can hold a record. F2c deletes the side effect; the end check can ask `HoldPosition` then | Ask `HoldPosition` every round |
| The carry runs when the owner's RoomChange is processed, not inside `MoveToRoom` | The transport was synchronous (S6); the engine is a listener. Every S14 caller was read: none reads a companion's room after its `MoveToRoom` returns. Instance close drops its rooms right after (S25), and the carry still lands those companions because `RelocateMobTo` places a mob whose old room no longer loads; the old room's line is lost with the room | Keep a synchronous hook in `rooms` |
| The carry and the rejoin skip a companion with a pending step; when that step lands away from its owner, or is refused, it gets a catch-up record | A queued step survives a relocation (S23) and would walk the companion away from where the carry put it; the pending window is one event pass (V62), so the companion catches up by its record instead | Cancel queued mob inputs, a new mechanism |
| The carry ends foes' aggro on the companion (inside `RelocateMobTo`) as well as its own; its "follows" line is sent before the move, from a snapshot taken then, as the sweep's is | One set of side effects for every no-walk move (spec 1.5, F2a); sending first keeps today's order ahead of any retarget notice the clear sends | Send after, and accept the new order |
| A move whose RoomChange has the same from and to room carries nothing | The transport ran only when the room changed (S24) | |
| A flee with no exit starts catch-ups for the companions it could not step; only a walk with no exit carries | Spec 1.6: "The 1.6 carry branch never runs for a flee" | |
| A companion whose engine step lands ends its own aggro on a foe left behind (`ClearAggroIfTargetAbsent`), asked in the engine on that companion's RoomChange | The transport did this (S7) and a mob's walk does not (S11); changing every mob's walk would be a game-wide rule | Put it in `RelocateMob` for every mob, after asking |
| A companion whose step lands in a room its owner has already left (the owner walked on while its step was pending) starts a catch-up at once | Spec 1.2 keeps a pending follower one room behind; without this it would wait there until its owner's next walk | Wait for the owner's next move |
| A tracking companion the engine steps with its owner has its route cleared at dispatch and keeps its record; landing beside the owner ends the record, a refusal re-aims the route | Otherwise `advanceMobPath` would re-path it back to the owner's old room after the step (S12) | End the record at dispatch |
| Mob `go <roomId>`'s two lines move into `actions.RunOffTo(mob, to) bool` (sneak captured before the move, `RelocateMobTo`, both lines), called by `go <roomId>` and the rejoin; the owner's line "Your `<name>` finds its way back to you." lives in the engine | One copy of the run-off lines (global unify rule); F2a kept each caller's lines because each caller's lines differed, and these two callers' lines are the same | A second copy in the engine |
| The carry's two lines move verbatim from `hooks` into the engine's carry function, their only caller once the transport is gone | Spec 1.6: "prints today's ... lines" | |
| The carry and the rejoin call `actions.InterruptWorkOnMove` before moving | The transport did (S7); F2a left the interrupt to callers because the sweep must not interrupt (#528) | |
| `RejoinBondedCompanions` calls a new `follow.RejoinCompanions(userId) bool`: every live companion of the owner not with them and not held is rejoined now, with the rejoin lines | Spec 1.5: the module's last resort calls the engine's rejoin; held ones were skipped by the transport it replaces | Rejoin only the bonded companion |
| `FollowRejoinRounds` repairs any value `<= 0` to 8 | 0 would rejoin at once, which no ruling asks for | A -1 sentinel with 0 meaning "at once" |
| Between this plan and F2c a swept companion starts back only at its owner's next walk (a record starts) or other move (a carry), not at the sweep | F2c makes the sweep a catch-up start (spec answer 13); today it also waits for the owner's next move (V24) | Ship the sweep start here |

## File structure

- Create `internal/follow/track.go` (+ tests in `internal/hooks/companion_follow_test.go`, which can run commands and `IdleMobs`, S19).
- Modify `internal/follow/step.go`, `kinds.go`, `catchup.go`, `listeners.go`, `who.go` (test seams), `context.md`.
- Modify `internal/actions/relocate_mob_to.go` (+ test): `RunOffTo`. Modify `internal/mobcommands/go.go`.
- Modify `internal/configs/config.balance.go`, `config.balance.mobs.go` (+ test); `_datafiles/config.yaml`.
- Modify `internal/rooms/roommanager.go`; `main.go`; `internal/hooks/companion_follow.go`, `companion_bonded.go`; delete the transport.
- Modify tests: `internal/hooks/companion_follow_test.go`, `mob_move_interrupts_craft_test.go`, `charm_expiry_test.go`; `internal/usercommands/follow_engine_test.go`; `internal/guards/follow_fork_guard_test.go`.
- Docs: `docs/PATCH_NOTES.md`; the context files and comments of S18.

Every subagent: edit files with the Edit and Write tools only, never `sed -i`, shell redirection or Python into a repo file; `git add` named paths only; never stash; never `--no-verify`.

---

### Task 1: The knob and `actions.RunOffTo`

**Files:** `internal/configs/config.balance.go`, `config.balance.mobs.go`, a test beside `config.balance.companions_test.go`; `_datafiles/config.yaml`; `internal/actions/relocate_mob_to.go` (+ `_test.go`); `internal/mobcommands/go.go`.

- [ ] **Step 0: Create the worktree**

```bash
cd "C:/Users/Calabe Davis/workspace/DOGMud" && git fetch -q origin && git worktree add -b feature/follow-f2b "C:/Users/Calabe Davis/workspace/worktrees/DOGMud-follow-f2b" origin/master
```

- [ ] **Step 1: Failing tests.**
  - `TestFollowRejoinRounds_ShipsAtEight` (in the configs test file the companion knobs use): the shipped `config.yaml` names `FollowRejoinRounds: 8`, read as text the way `config_fumble_outpays_win_test.go:11-30` (`shippedConfigSource`) reads it; and a Balance with the field at 0 or -3 validates to 8.
  - `TestRunOffTo_*` in `internal/actions/relocate_mob_to_test.go`, on the scene the file already builds: a mob relocated by `RunOffTo` lands, the old room reads "runs off suddenly." and the new room "enters from nearby."; a sneaking mob moves with neither line; a nil or same room returns false and moves nothing.
- [ ] **Step 2: Run them to see them fail** (`go test ./internal/configs/ ./internal/actions/ -run 'FollowRejoin|RunOffTo' -count=1`).
- [ ] **Step 3: The knob.** In `config.balance.go`, after `CompanionReserveTotalCap`:

```go
	FollowRejoinRounds ConfigInt `yaml:"FollowRejoinRounds"` // Rounds a companion left behind walks toward its owner before it finds them (owner, answer 4: 30 seconds; default 8)
```

In `config.balance.mobs.go`, beside the companion repairs: `if b.FollowRejoinRounds <= 0 { b.FollowRejoinRounds = 8 }`. In `_datafiles/config.yaml`, after `ProneAutoStandRounds: 5`:

```yaml
  # FollowRejoinRounds: a companion left behind walks a route to its owner;
  # if it has not arrived this many rounds after it began, it finds them
  # (owner, 2026-12-14: "30 seconds"; 8 rounds of 4 seconds, rounded up).
  FollowRejoinRounds: 8
```

- [ ] **Step 4: `RunOffTo`.** Move the line sends of mob `go`'s relocation branch (`mobcommands/go.go:103-134`) into `relocate_mob_to.go`:

```go
// RunOffTo relocates mob into to with mob go <roomId>'s lines: "X runs off
// suddenly." to the room left (judged by its snapshot, #456) and "X enters
// from nearby." to the room reached, neither for a mob that was sneaking
// before the move (ruling D1). It interrupts no work; a caller that must,
// calls InterruptWorkOnMove first. False, and nothing moves, as for
// RelocateMobTo.
func RunOffTo(mob *mobs.Mob, to *rooms.Room) bool {
	if mob == nil {
		return false
	}
	sneaking := MobIsSneaking(mob)
	from, departSnap, ok := RelocateMobTo(mob, to)
	if !ok || sneaking {
		return ok
	}
	c := configs.GetTextFormatsConfig()
	if from != nil {
		from.SendTextVisualWithAudioToSnapshot(departSnap, messaging.CategoryRoomExit,
			fmt.Sprintf(string(c.ExitRoomMessageWrapper),
				fmt.Sprintf(`<ansi fg="mobname">%s</ansi> runs off suddenly.`, mob.Character.Name)),
			`You hear hurried footsteps receding.`)
	}
	to.SendTextVisualWithAudio(messaging.CategoryRoomEntry,
		fmt.Sprintf(string(c.EnterRoomMessageWrapper),
			fmt.Sprintf(`<ansi fg="mobname">%s</ansi> enters from nearby.`, mob.Character.Name)),
		`You hear footsteps approaching.`)
	return true
}
```

Mob `go`'s branch keeps its nil and same-room checks, then `if actions.RunOffTo(mob, destRoom) { moved = true }; return true, nil`. Delete `sendMovementMessage` only if nothing else calls it (`grep -n sendMovementMessage internal/mobcommands/*.go`).

- [ ] **Step 5: Run** `go build ./... && go test ./internal/configs/ ./internal/actions/ ./internal/mobcommands/ ./internal/guards/ -count=1`. `TestMobGo_ForcedMove_LinesAndAggro` (F2a) must pass unchanged. If the narration guard keys a moved line by file, move its key to `actions/relocate_mob_to.go` with the same verdict.
- [ ] **Step 6: Commit** `refactor(actions): RunOffTo holds mob go <roomId>'s lines; FollowRejoinRounds knob`.

---

### Task 2: The companions' catch-up: track and rejoin

**Files:** create `internal/follow/track.go`; modify `listeners.go`, `who.go`; tests in `internal/hooks/companion_follow_test.go`.

Nothing starts a record yet except the test seam; Task 3 wires the starts.

- [ ] **Step 1: The scene.** In `companion_follow_test.go`, add `companionTrackScene(t)`: three lit rooms in a line, 1 -east- 2 -east- 3 (and west back), one zone, `mapper.GetMapper(1, true)` built after seeding (S21); the Owner (user 1) and the Wolf (instance 200, its companion: in `Companions`, charmed to it) in room 1; `follow.ResetForTest`, `events.SwapListenersForTest`, `follow.RegisterListeners()`. Add `pumpCompanions(t)`, which runs queued RoomChange events through the listeners and queued inputs through `usercommands.TryCommand` or `mobcommands.TryCommand` until nothing is left (copy `pump` from `usercommands/follow_engine_test.go:78-124`; hooks tests cannot import that file), and `companionRound(t)`, which advances the round counter, runs `IdleMobs` and the `NewRound` listeners, then pumps.
- [ ] **Step 2: Failing tests** (each starts a record with a new seam `follow.StartTrackForTest(owner, mob)` and drives rounds):
  - `TestCompanionTrack_WalksBackBeforeTheWait`: the Wolf in room 3, the Owner in room 1; the Wolf walks the route and is in room 1 before `FollowRejoinRounds` rounds, with no "runs off suddenly." line; the record is gone.
  - `TestCompanionTrack_RejoinsAtTheWait`: a Wolf the route cannot bring (rooted, or a room with no route back) is not moved at `FollowRejoinRounds - 1` rounds and is in the Owner's room at `FollowRejoinRounds`, with "runs off suddenly.", "enters from nearby." and the Owner's "Your Wolf finds its way back to you."
  - `TestCompanionTrack_WaitsOutAFight`: in a fight at the wait, no rejoin; the round after its fight ends, it rejoins.
  - `TestCompanionTrack_ARootedCompanionIsStillRejoined`.
  - `TestCompanionTrack_RejoinsAtTheWaitWhileTheOwnerMoves`: the Owner changes room every round and `StartTrackForTest` is called again each time, as the owner's walk will in Task 3 (which adds the same test driven by real walks); the rejoin still comes at `FollowRejoinRounds` after the start, and a test seam `follow.TrackStartForTest(w)` reads the same start round after each walk (spec 1.5: a re-aim never resets it).
  - `TestCompanionRejoin_StepsNobody`: a party member and a `follow` follower of the Wolf's Owner stand with the Wolf; the rejoin moves only the Wolf (its RoomChange is cause other).
  - `TestCompanionTrack_EndsWhen_*`, one per end condition (spec 1.5): the Owner is offline, `IsDead`, the Wolf is gone, it is no longer a companion (dismissed), the bonded module drives it, and it is with its Owner. Each test puts the Wolf in room 3 and the Owner in room 1, starts the record, asserts it survives one round, then flips its one condition and asserts the record is gone and the Wolf's path is clear after the next round. For the bonded case install `companionai.SetBondedCheck` and `SetDrivesCheck` after `StartTrackForTest`; for offline and gone, remove the user or mob from its registry without raising PlayerDespawn or MobDeath, so only the sweep can end it. Two more tests drive the PlayerDespawn and MobDeath listeners themselves.
  - `TestCompanionTrack_ReroutesWhenItsRouteIsCleared`: clear the Wolf's path while it is away; the next round queues a route again.
  - `TestCompanionTrack_NeverAsksTheHold`: a counting `companionai.SetHolder` sees zero calls across three rounds of a live record.
  - `TestRejoinCompanions_BringsEveryAwayCompanionNotHeld`: two companions away, one held by `companionai.SetHolder`; only the unheld one rejoins. A companion with a pending step (`follow.SetPendingForTest`) is skipped.
- [ ] **Step 3: Run them to see them fail.**
- [ ] **Step 4: Write `internal/follow/track.go`.**

```go
package follow

// tracks are the companions' catch-up records (spec 1.5): a companion away
// from its owner walks a route back and, if it has not arrived
// FollowRejoinRounds rounds after the record began, is rejoined. One per
// companion; memory only. A record never ends the companion link.
var tracks = map[Who]track{}

type track struct {
	owner Who
	round uint64 // the round the catch-up began; a re-aim never resets it
}

// startTrack is the one catch-up start (spec 1.5, 4.3): it makes the record
// if there is none, with now as its start round, and aims the route at the
// owner's room. A companion the bonded module drives gets no record
// (spec 1.5). The caller has asked HoldPosition where a hold applies.
func startTrack(owner Who, m *mobs.Mob, now uint64) { ... }

// endTrack drops w's record and clears any route it queued.
func endTrack(w Who) { ... }

// sweepTracks runs each NewRound, per record in this order (spec 1.5): the
// end conditions; the rejoin once FollowRejoinRounds have passed and the
// companion is not fighting; else, away with no route, queue it again.
func sweepTracks(now uint64) { ... }

// rejoinCompanion brings m to its owner with the rejoin lines.
func rejoinCompanion(owner *users.UserRecord, m *mobs.Mob) { ... }

// RejoinCompanions is the bonded module's last resort (companionai.Rejoin):
// every live companion of the owner not with them and not held rejoins now.
func RejoinCompanions(userId int) bool { ... }
```

  - `bondedDriven(m)`: `companionai.IsBondedCompanion(m.InstanceId) && companionai.DrivesBonded(m.MobId)`.
  - The route: `m.Path.Clear()`, then `m.Command(mobs.PathtoCommand(true, strconv.Itoa(ownerRoom)))`.
  - "Has a route": `m.Path.Len() > 0 || m.Path.Current() != nil`.
  - End conditions: the owner is offline (`users.GetByUserId` nil) or `IsDead()`; the mob is gone (`mobs.GetInstance` nil); `!isCompanionOf(owner, m)`; `bondedDriven(m)`; `m.Character.RoomId == owner room`.
  - `startTrack` keeps an existing record's start round (it only re-aims the route); it skips a companion with a pending step (spec 1.5: no route on top of a pending step).
  - `rejoinCompanion` skips a companion with a pending step (decisions table); otherwise `actions.InterruptWorkOnMove(&m.Character)`, then `actions.RunOffTo(m, ownerRoom)`; if it moved, `endTrack`, and the owner reads `fmt.Sprintf("Your %s finds its way back to you.", items.NameWithoutArticle(m.Character.Name))` (`messaging.CategorySystem`, as the transport's owner line).
  - Wire `sweepTracks(evt.RoundNumber)` into `onNewRound` after `sweepCatchUps`; `onMobDeath` calls `endTrack(w)`; `onPlayerDespawn` ends every record whose owner is the leaver. `ResetForTest` empties `tracks`. Add `StartTrackForTest(owner Who, m *mobs.Mob)`, `HasTrackForTest(w Who) bool` and `TrackStartForTest(w Who) uint64` to `who.go`.
  - The guard: `startTrack`'s route is a second command source in `internal/follow` (S27). `TestFollowFork_OneDispatchFunction` allows exactly `dispatchStep` and `startTrack`, and in `startTrack` only a call whose argument is a `mobs.PathtoCommand(...)` call; add a probe that a bare `m.Command(exitName)` in `startTrack` still fails. Update the guard's comment.
- [ ] **Step 5: Run** the new tests and `go test ./internal/follow/ ./internal/hooks/ ./internal/guards/ -count=1`. Prove each sweep end-condition test fails with its condition removed from `sweepTracks`, and the walking-owner test fails when `startTrack` resets the start round; revert.
- [ ] **Step 6: Commit** `feat(follow): the companions' catch-up, track then rejoin (FollowRejoinRounds)`.

---

### Task 3: Companions walk; the carry; the transport goes

**Files:** `internal/follow/step.go`, `kinds.go`, `catchup.go`, `track.go`; `internal/rooms/roommanager.go`; `main.go`; `internal/hooks/companion_follow.go`, `companion_bonded.go`; tests in `internal/hooks/companion_follow_test.go`, `mob_move_interrupts_craft_test.go`, `charm_expiry_test.go`, `internal/usercommands/follow_engine_test.go`.

- [ ] **Step 1: Failing tests** in `companion_follow_test.go` on `companionTrackScene` (the Owner walks by `usercommands.TryCommand("east", ...)` then pumps):
  - `TestCompanionWalk_WalksInAfterItsOwner`: the Wolf ends in room 2, one step queued and run; room 1 reads mob go's own leave line ("Wolf leaves towards the east exit.", `actions/relocate_mob.go:125`, `exit.DeparturePhrase`) and room 2 its arrival line (`relocate_mob.go:133-134`; assert the text the code builds, read it first); the Owner reads no "rejoins you".
  - `TestCompanionWalk_AFightingCompanionWalksAndDropsItsFoe`: engaged on a rat that stays in room 1, the Wolf walks and its aggro ends (spec 1.3 step 6; was `_MovesCompanionAndClearsAggro`).
  - `TestCompanionWalk_ASleepingCompanionWalks`.
  - `TestCompanionWalk_AHeldCompanionStaysWithNoRecord` and its sibling walks (was `_HoldKeepsOnlyTheHeldCompanion`); a counting holder sees exactly one call per companion for the walk.
  - `TestCompanionWalk_ADrivenBondedCompanionsRefusedStepGetsNoRecord` (spec 4.2 F2).
  - `TestCompanionWalk_RejoinsAtTheWaitWhileTheOwnerWalks`: Task 2's test driven by real walks.
  - `TestCompanionWalk_TheOwnerWalkingIntoItsTrackingCompanionEndsTheRecord`: the record is gone and the path clear after that walk, before any round.
  - `TestCompanionWalk_AFastSecondWalkStartsNoRecordWhileTheStepIsPending`: with the Wolf's first step pending, a second owner walk starts no record; the record starts when that step lands behind the Owner.
  - `TestCompanionCarry_AWalkThenATeleportBeforeTheStepRuns`: the Owner walks, then is moved by `rooms.MoveToRoom` before the Wolf's step runs; after pumping and rounds the Wolf ends with its Owner (decisions table: the carry skips it, its landed step starts a record).
  - `TestFollowEngine_AHeldCompanionFleesWithItsOwner` (F2a) must pass unchanged.
  - `TestCompanionWalk_ARefusedStepStartsACatchUp`: a Wolf too tired to pay the step (copy the stamina setup of a `ChargeMove` refusal test in `mobcommands`) is refused, and a record exists from that round with a route queued, the Owner standing still; it later walks or rejoins.
  - `TestCompanionWalk_AnAwayCompanionStartsACatchUp`: the Wolf in room 3 when the Owner walks 1 to 2: a record, not a carry; the Wolf is not moved by the walk itself.
  - `TestCompanionWalk_AStepThatLandsBehindItsOwnerStartsACatchUp` (the Owner walks on while the Wolf's step is pending; use `runQueuedOnce`-style ordering as in `follow_engine_test.go:325`).
  - `TestCompanionWalk_ATrackingCompanionSteppedWithItsOwnerKeepsItsRecord` (decisions table: route cleared at dispatch, record ended by landing beside its owner).
  - `TestCompanionWalk_AnUnheldFightingCompanionFleesOnce` (rewrite of F2a's `TestCompanionTransport_AnUnheldFightingCompanionFleesOnce`: now the engine's flee step moves it, exactly one room); `TestCompanionFlee_ACompanionElsewhereStartsACatchUp` (answer 10).
  - Carry, through `rooms.MoveToRoom` (cause other) then pumping: `TestCompanionCarry_ComesAtOnceWithTodaysLines` (old room "Wolf follows Owner.", Owner "Your Wolf rejoins you."; a companion in room 3 comes too), `_TheFollowLineComesBeforeARetargetNotice` (a player in the old room targets the Wolf, as F2a's sweep test does), `_ASameRoomMoveCarriesNothing` (was `_SameRoom`), `_AnOfflineOwnerCarriesNothing` (was `_NilOwner`), `_AHeldCompanionStays`, `_AlreadyThereMovesNothing`, `_AStaleCompanionEntryIsSkipped`, `_ACastSurvives`, `_AHarmfulFoldAtAFoeLeftBehindFizzles`, `_AHelpFoldAtTheOwnerStepsOn`, `_StopsACraft` (rewrite of `mob_move_interrupts_craft_test.go:200-215`), `_EndsAnyCatchUp`, `TestAdminTeleport_CarriesAMembersCompanionOnce` (rewritten off the transport). Answer 2 through real moves, not only `rooms.MoveToRoom`: a fold-recall (`hooks/spell_foldrecall.go:128`), an arrest (`justice` move) and a quest reward move (`Quest_HandleQuestUpdate.go:336`) each carry the Wolf with today's lines; read each site's test fixtures and reuse them. `TestCompanionCarry_AWalkWithNoExitCarries` and `TestCompanionFlee_AFleeWithNoExitStartsCatchUpsAndCarriesNothing` (spec 1.6). The two sight tests (`_FollowLineHidesNamesFromAWatcherInTheDim`, `TestCompanionFollow_DepartureIsJudgedByTheCompanionsOwnLight`) move onto the carry; a walk's leave line is mob go's, whose sight tests already exist (`mobcommands/go_departure_light_test.go`).
  - `TestCompanionMobOwned_AMobsWalkAndFleeMoveNoneOfItsCompanions` (spec 4.2 F2: a summoning mob's companions are charmed to user 0).
  - `TestRejoinBondedCompanions_UsesTheEngineRejoin`.
  - In `usercommands/follow_engine_test.go`, extend `TestFollowEngine_HandoffEachKindEndsOneRoomOn` with a companion (one leave line, one arrive line, all queues drained), and add `TestFollowEngine_AMobsGoToARoomNoExitReachesStepsNobody`: a mob with a `follow` follower (`follow.StartFollowForTest`) runs `go 3` from room 1 (no exit from 1 reaches 3); it lands in room 3, its follower stays in room 1.
- [ ] **Step 2: Run them to see them fail.**
- [ ] **Step 3: The engine.**
  - `steppedKinds` gains `KindCompanion`; update its comment ("F3 adds shadow, F4 npc-party").
  - `stepFollower` stays cause-agnostic (it also runs the flee, where a held companion flees, answer 11). A companion with a record has its route cleared before `dispatchStep` (decisions table).
  - `OnRoomChange`, in this order (S26):
    1. `s, had := pending[mover]` before the existing `delete(pending, mover)`.
    2. A player mover whose cause is neither walk nor flee: if `evt.FromRoomId != evt.ToRoomId`, `carryCompanions(mover, evt.ToRoomId)`; return. This goes before the existing early return, which stays for mob movers.
    3. A walk with no exit (`FollowExitTo` empty) by a player: the carry, then return. A flee with no exit: `startTrack` for each companion of the fleer not with them, then return (spec 1.6: no carry on a flee).
    4. Walk branch: drop from the stepped list each `KindCompanion` follower that `companionai.HoldPosition(mover.UserId, id)` holds, asking once per companion and keeping the answer for item 6 (no step, no record, spec 1.3 step 6). The flee branch asks no hold.
    5. The steps, as today.
    6. Walk and flee, for a player mover: each companion already in `evt.ToRoomId` gets `endTrack` (with its owner, spec 1.5); each in neither room, without a pending step, and not held (asked here, once: these companions were not in the old room, so item 4 never asked about them) gets `startTrack` (spec 1.5 "When it starts").
    7. A mob mover with `had && s.kind == KindCompanion` and cause walk or flee (its own step landed): `actions.ClearAggroIfTargetAbsent(m, toRoom)`; then `endTrack` if its owner is in `toRoom`, else `startTrack`. A cause-other RoomChange (a carry, a rejoin) never takes this branch.
  - `fleeFollowers`: its comment loses the transport sentence; every companion in the old room flees, held or not (unchanged code).
  - `keepCatchUp`: kind companion goes to `startTrack(s.leader, m, util.GetRoundCount())` (a step that did not land, spec 1.5).
  - `carryCompanions(owner Who, toRoomId int)` in `track.go`, the one carry function: for each live companion in the owner's `Companions` not in `toRoomId`, not held (asked once) and without a pending step (decisions table): `actions.InterruptWorkOnMove`; the transport's "follows" line (S7, text verbatim) sent first to the companion's current room from a snapshot taken now, as `PushCompanionsToRoom` does; `actions.RelocateMobTo(m, dest)`; when ok, the owner's "rejoins you" line; `endTrack`.
- [ ] **Step 4: Delete the transport.** `rooms.companionTransport`, `SetCompanionTransport` and their call in `moveToRoom`; `main.go:303`; `hooks.CompanionTransportCallback` and `TransportCompanions`. `RejoinBondedCompanions` returns `follow.RejoinCompanions(userId)`. Delete the `TestTransportCompanions_*` tests whose assertions Step 1 carries (spec 4.1 table, "What each rewritten test keeps"; read every body first and add any assertion the table missed); update `charm_expiry_test.go`'s comment and message to name the companion walk and the carry.
- [ ] **Step 5: Run** `go build ./... && go test ./internal/follow/ ./internal/hooks/ ./internal/usercommands/ ./internal/mobcommands/ ./internal/actions/ ./internal/rooms/ ./internal/guards/ ./modules/aicompanion/ -count=1`. Prove the walk test fails with `KindCompanion` out of `steppedKinds`, the carry test fails with the carry branch removed, and the refused-step test fails with `keepCatchUp`'s companion line removed; revert each.
- [ ] **Step 6: Commit** `feat(follow): companions walk with their owner; one carry; the transport is gone`.

---

### Task 4: Fork guard, docs, patch notes

- [ ] **Step 1: Guard** (`internal/guards/follow_fork_guard_test.go`):
  - `TestFollowFork_DeletedNamesStayDeleted` gains `TransportCompanions`, `CompanionTransportCallback`, `SetCompanionTransport`, `companionTransport`.
  - `charmedLoopAllowed` loses its `TransportCompanions` entry.
  - New `TestFollowFork_OneCarryAndOneCatchUpStart`: in `internal/follow`, `actions.RelocateMobTo` is called only from `carryCompanions` and `actions.RunOffTo` only from `rejoinCompanion`; `tracks[` is written only in `startTrack`. Same AST walk as `TestFollowFork_OneStepPath`, with a probe per pattern and a check that each named function still makes its call.
- [ ] **Step 2: Docs.** Update every line of S18 to name the engine (the walked step, `carryCompanions`, `RejoinCompanions`); `internal/follow/context.md` gains a "Companions" section (kind companion stepped, the hold, `track.go`, the carry, the rejoin, `FollowRejoinRounds`). Help needs no change (checked: `instances.template:49`, `charm.template:4`, `tame.template:4` and aicompanion's `companion-stay` stay true). `docs/PATCH_NOTES.md` gets a bullet: companions now walk in after you through the same exit; one left behind walks back to you or finds its way back after about half a minute; a recall still brings them at once.
- [ ] **Step 3: Run** `go test ./internal/guards/ -count=1` and `python tools/context_md_audit.py`.
- [ ] **Step 4: Commit** `docs(follow): guard, context and patch notes for companions on the engine`.

---

### Task 5: Gates, review, hands-on

- [ ] `gofmt -l internal/ modules/` empty; `go build ./...`; `go vet ./...`; `bash tools/lint.sh` 0 issues; `go test ./...`; the isolated boot check (Server Ready, no panic).
- [ ] Skeptics CAR on `origin/master..HEAD`, rules = this plan and the spec; verify each finding against source; fix; log the run in `field-feedback.md`.
- [ ] Push; PR with "Part of #779".
- [ ] Owner hands-on (a companion is reachable in DOGMud, S20): a hands-on server from a detached worktree, instance saves wiped, private ports, LAN IP looked up. Steps:
  1. Walk a few rooms with a companion: it walks in after you a moment later, with its own leave and arrive lines, and "rejoins you" no longer prints.
  2. Recall: it arrives with you at once, with "follows" and "rejoins you".
  3. Flee a fight: it flees with you through the same exit.
  4. If you can leave it behind (a fight it cannot win, a long run), it walks back to you or, within about half a minute, "finds its way back to you."
- [ ] Merge; comment on #779; remove the worktree; memory.

## Self-review

- Spec coverage for F2b: kind companion on walks (1.3 steps 3, 6, 8, 9; 3 item 1): Task 3. The transport and `SetCompanionTransport` deleted (1.7 row 3; 4.3): Tasks 3, 4. The carry branch for moves with no exit (1.6, answer 2): Task 3. Tracking and rejoin with `FollowRejoinRounds` (1.5, answer 4; 3 item 2): Tasks 1, 2. The catch-up start at the owner's walk and flee, at a step that did not land, and not for a held or module-driven companion (1.5 "When it starts"; answer 10): Tasks 2, 3. The record's NewRound order and end conditions (1.5): Task 2. The bonded module's last resort (1.5, 1.7 row 5): Tasks 2, 3. Mob-owned companions unchanged (1.7): Task 3. Fork guard rules (4.3: deleted names, one carry function, one catch-up start): Task 4. Left for F2c: the sweep as a catch-up start (answer 13), `followOnFoot` and `companion-follow` deleted. Left for F3: every `FollowersAreOff()` check.
- Spec 4.2 F2 tests here: the summoned-companion handoff; a bonded companion the module drives gets no record when its step is refused; a summoning mob's walk and flee move none of its companions; a rejoin steps nobody; catch-up starts at the owner's move and one round after a refused step with the owner standing still, not for a held one; arrival by walking before the wait with no run-off line; rejoin timing (none at the wait minus one, a rejoin at the wait, also with an owner who walks every round, none while fighting, a rooted companion rejoined); a sleeping companion walks; each end condition, each test able to fail; answer 2 carries on fold-recall, arrest and a quest move; answer 4 shipped value; answer 10 flee. Mob `go <roomId>` to a room no exit reaches steps nobody: Task 3's `TestFollowEngine_AMobsGoToARoomNoExitReachesStepsNobody`. In F2c: answer 13's sweep tests. Done in F2a: the hired alt handoff, a held companion flees, answer 5.
- Spec 4.1 rows for F2: the transport tests, `mob_move_interrupts_craft_test.go:214`, `charm_expiry_test.go:187-202`: Task 3. `TestHoldFollowHoldsOnlyTheBondedCompanion` (followOnFoot) is F2c's.
