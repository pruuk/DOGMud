# Follow unification F2a: charmed helpers on the party step

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Helpers charmed to a player that are not companions (a hired alt; a befriended creature) walk with their player by the party step, stay when fighting, go after the player one room once they can, and never follow a flee or a teleport. Companions keep today's movement, now with their flee step on the engine.

**Architecture:** The engine's kind gate gains `KindCharmed`; the one step function steps it as a mob, with one kind rule (a fighting helper stays). The one-room catch-up widens to charmed helpers, asking a new silent mob predicate. On a flee the engine steps the owner's companions still in the old room (the ones the transport did not carry: held ones). The three charmed loops (Go, flee, admin teleport) go. Groundwork for F2b: mob `go <roomId>`'s relocation becomes `actions.RelocateMobTo`, used by it and by the Hull Sweeper's sweep, and `clearAggroIfTargetAbsent` moves into `actions`.

**Tech Stack:** Go, the GoMud event queue, testify.

**Spec:** `docs/superpowers/specs/2026-12-14-follow-unification-design.md` (answer 5; 1.2, 1.3 steps 1, 6, 7, 8; 1.5 "Charmed helpers"; 1.5a; 1.6; 4.2 F2; 4.3). F2 is split in three (owner, 2026-12-15, "Three plans (Recommended)"): F2a this plan; F2b companions walk, flee by the engine alone, track and rejoin, the transport deleted; F2c the Hull Sweeper's catch-up start and the bonded module's cleanup. This plan's PR amends spec section 5 to say so.

**Worktree:** `C:\Users\Calabe Davis\workspace\worktrees\DOGMud-follow-f2a`, branch `feature/follow-f2a`, from `origin/master` at Task 1. Remove it once the PR merges.

---

## Facts verified against source (2026-12-15, master `0a5af3fc4`)

| # | Fact | Source |
|---|---|---|
| R1 | Go's charmed loop: after the move, every mob in the old room charmed to the walker learns the exit (`LearnSecretExitFollowing`) and gets `mob.Command(rest)`; it runs whether or not the walker sneaks | `usercommands/go.go:455-473` |
| R2 | The flee's charmed loop: after `MoveToRoomBy(..., CauseFlee)`, every mob in the old room charmed to the fleer gets `mob.Command(out.ExitName)` | `hooks/NewRound_DoCombat_helpers.go:1041-1047` |
| R3 | Admin teleport of a party leader moves each member in the old room with `MoveToRoom`, then moves every mob in the old room charmed to that member with `RemoveMob`/`AddMob` | `usercommands/admin.teleport.go:124-158` |
| R4 | `rooms.MoveToRoom` calls the companion transport synchronously after queuing the RoomChange; `TransportCompanions` moves every live companion (any room) that `companionai.HoldPosition` does not hold, so when the engine's RoomChange listener runs, only held companions (and non-companion helpers) are still in the old room | `rooms/roommanager.go:528-540`; `hooks/companion_follow.go:46-119`; spec V18, V19, V26 |
| R5 | A hired alt is charmed (`Charm(user.UserId, -1, ...)`) and tracked (`TrackCharmed`) but never added to `Companions`, so `kindOf` lists it `KindCharmed`; `befriend` is issued by nothing shipped | `usercommands/character.go:458-459`; spec V22; `follow/kinds.go:78-85` |
| R6 | The engine steps `steppedKinds = {KindFollow, KindParty}`; `stepFollower` steps a mob after `actions.NPCMayFollowThrough(..., leader.UserId)`, which lets a mob charmed to that player through a secret exit and teaches it | `follow/step.go:14, 65-90`; `actions/follow_secret.go:91-101` |
| R7 | Mob `go` has no combat refusal; it refuses silently on the `NoMovement` flag (first), a locked exit (with an emote), a locked far side and `ChargeMove`; a move attempt that did not move calls `follow.StepRefused` | `mobcommands/go.go:53-80, 140-175` |
| R8 | Mob `go <roomId>` with no exit to that room relocates: `RemoveMob`, `actions.ClearRoomAggroOnDeparture`, `AddMob`, then "X runs off suddenly." / "X enters from nearby." unless sneaking; it does not call `clearAggroIfTargetAbsent`. `InterruptWorkOnMove` already ran for the attempt | `mobcommands/go.go:74-77, 84-138` |
| R9 | `PushCompanionsToRoom` moves each companion with `RemoveMob`/`AddMob`, its own lines ("X is swept out of the room!", owner "Your X is swept away!"), then `clearAggroIfTargetAbsent`; it does not interrupt work (#528) and does not call `ClearRoomAggroOnDeparture` | `hooks/companion_follow.go:150-225` |
| R10 | `clearAggroIfTargetAbsent` lives in `hooks/companion_follow.go:124`, called at `:117` (transport) and `:223` (sweep); it uses `targeting.Release`; `actions` already imports `targeting` and `targeting` imports no `actions` | `go list` |
| R11 | `Room.AddMob` sets the mob's `RoomId` and `Zone` and raises its RoomChange (cause other) | `rooms/rooms.go:1433-1467` |
| R12 | The catch-up is players only: `mayCatchUp` needs `w.UserId > 0`, `canWalk` and `tryCatchUp` read `w.User()`; `onConditionsTriggered` already passes a mob's `MobInstanceId`; mobs raise no `CombatStateChanged` | `follow/catchup.go:16-70`; `follow/listeners.go:66-82`; spec 1.5a |
| R13 | `actions.PlayerMoveBlock` and the `MoveBlock` values live in `actions/move_block.go`; `actions.QuoteMove(actor, dest)` prices a step without paying | `actions/move_block.go:14-60`; `actions/move.go:67-98` |
| R14 | Tests that pin the loops: `TestFollowEngine_HandoffEachKindEndsOneRoomOn` asserts "one step, from Go's loop" and that the engine queues none; `TestGo_FollowersLearnTheSecretExitTheLeaderTakes` asserts a charmed mob learns the exit through Go | `usercommands/follow_engine_test.go:470-497`; `usercommands/go_secret_exit_test.go:201-232` |
| R15 | Thirteen non-test files call both `RemoveMob` and `AddMob` (the spec's V70 said fourteen): `behaviortree/actions_forager.go`, `caravan/regroup.go`, `caravan/reset.go`, `ferry/factor.go`, `hooks/PlayerSpawn_HandleJoin.go`, `hooks/chrysifier_homunculus.go`, `hooks/companion_follow.go`, `hooks/manifester_companions.go`, `hooks/spell_foldrecall.go`, `mobcommands/go.go`, `usercommands/admin.teleport.go`, `usercommands/character.go`, `modules/aicompanion/commands.go` | grep `.RemoveMob(` then `.AddMob(` |
| R16 | The fork guard today: deleted names, only the engine sends follow-step flags, one dispatch function, the engine never places a mob, causes named only at their sites, mover refusals in one predicate, hooks registers the engine | `guards/follow_fork_guard_test.go:20-204` |

## Decisions taken without asking

| Decision | Why | If wrong |
|---|---|---|
| The companion flee step ships here, not in F2b: on a flee the engine steps every companion of the fleer still in the old room, through the flee exit, even in a fight, held ones too | Deleting the flee's charmed loop without it would stop held companions fleeing with their owner, which answer 11 and today's flee (V59) both keep; the transport still carries the unheld ones until F2b, so nothing is stepped twice | Keep the flee loop for companions until F2b |
| `RelocateMobTo` moves the mob and clears both aggros; it returns the old room and its snapshot, and each caller sends its own lines | Spec 1.5 has it take the lines, but each caller's lines differ in category, wrapper, sound and who is excluded, and the narration guard keys each line by its file and function; keeping the sends where they are changes no line | Lines passed in a struct |
| `RelocateMobTo` does not interrupt work | Spec 1.5 says it does, but the sweep must not interrupt work (#528, `hooks/companion_follow.go:180-186`), and mob `go <roomId>` already interrupts on the attempt (R8); F2b's carry and rejoin call the interrupt themselves if they need it | Interrupt inside, and break #528 |
| Mob `go <roomId>` gains the second aggro clear (its own aggro on a foe left behind ends) and the sweep gains the first (foes in the old room stop targeting the swept companion) | Spec 1.5: one set of side effects for every no-walk move; both are what a player would expect | Keep each caller's one clear |
| A new silent `actions.MobMoveBlock(mob, dest)` (no-move condition, then a quoted price when dest is known), beside `PlayerMoveBlock`; mob `go` asks it for its no-move check; the price stays with `ChargeMove` | The catch-up needs a silent "can this helper walk", and mob `go`'s own rule is the source; fighting is not in it because a mob `go` must let a fighting companion walk (V37) | Fold fighting in and give mob `go` a flag |
| A charmed helper in a fight is not dispatched and gets a catch-up record at once; a rooted or tired one is dispatched and mob `go` refuses it, as a player's step is refused by Go | The fight rule is the kind's own (answer 5) and mob `go` has no combat refusal; every other refusal stays mob `go`'s | Pre-check every mob refusal in the engine |
| A charmed helper's catch-up has no line of its own: it walks with mob `go`'s leave and arrive lines | Spec 1.5a: "a charmed helper walks with a mob's leave and arrive lines"; a mob has no reader for "You go after X." | A line to the owner |
| With the bonded module on, a held bonded companion no longer gets the extra step Go's charmed loop gave it (V26); the module's own `companion-follow` still walks it | Spec 1.3 step 6: a held companion gets no step on a walk; the loop's step was the double step V26 describes | Keep a companion step on walks until F2c |
| The fork guard's charmed-loop rule flags, outside `internal/follow`, a `range` over `FindCharmed` mobs or a `Companions` slice whose body calls `RelocateMobTo`, both `RemoveMob` and `AddMob`, or `Command`/`CommandFlagged` with a non-literal first argument (an exit held in a variable); each remaining file is on a named allow-list with its reason | A literal command (`attack`, `emote`) is not a step; spec 4.3 asks for the allow-list | Flag every command in such a loop |

## File structure

- Create `internal/actions/relocate_mob_to.go` (+ `_test.go`): `RelocateMobTo`, `ClearAggroIfTargetAbsent`.
- Modify `internal/actions/move_block.go` (+ test): `MobMoveBlock`.
- Modify `internal/mobcommands/go.go`; `internal/hooks/companion_follow.go`.
- Modify `internal/follow/step.go`, `catchup.go`, `follow.go` (only if a line moves), `context.md`.
- Modify `internal/usercommands/go.go`, `admin.teleport.go`; `internal/hooks/NewRound_DoCombat_helpers.go`.
- Tests: `internal/follow/catchup_test.go`, `step_test.go`; `internal/usercommands/follow_engine_test.go`, `go_secret_exit_test.go`; new engine tests listed in Tasks 3 and 4.
- Modify `internal/guards/follow_fork_guard_test.go`; `docs/PATCH_NOTES.md`; `internal/actions/context.md`, `internal/hooks/context.md`, `internal/mobcommands/context.md` (if it names the relocation), `internal/usercommands/context.md`.

Every subagent: edit files with the Edit and Write tools only, never `sed -i`, shell redirection or Python into a repo file; `git add` named paths only; never stash; never `--no-verify`.

---

### Task 1: `actions.RelocateMobTo` and the aggro helper move into `actions`

**Files:** create `internal/actions/relocate_mob_to.go`, `internal/actions/relocate_mob_to_test.go`; modify `internal/mobcommands/go.go:84-138`, `internal/hooks/companion_follow.go:117-150, 186-223`.

- [ ] **Step 0: Create the worktree**

```bash
cd "C:/Users/Calabe Davis/workspace/DOGMud" && git fetch -q origin && git worktree add -b feature/follow-f2a "C:/Users/Calabe Davis/workspace/worktrees/DOGMud-follow-f2a" origin/master
```

- [ ] **Step 1: Write the failing tests** in `internal/actions/relocate_mob_to_test.go`, using the scene the neighbouring `relocate_mob*_test.go` files build (read one and copy its setup):
  - `TestRelocateMobTo_MovesTheMobWithNoWalk`: a mob in room 1 relocated to room 3 (no exit from 1 to 3) is in room 3, room 1 no longer lists it, and the queued RoomChange has `Cause == events.CauseOther`.
  - `TestRelocateMobTo_FoesLeftBehindStopTargetingIt`: a mob in room 1 targeting the relocated mob no longer does (copy the aggro setup of the `ClearRoomAggroOnDeparture` test).
  - `TestRelocateMobTo_ItStopsTargetingAFoeLeftBehind`: the relocated mob was engaged on a mob that stays in room 1; after the move it is released (copy `_MovesCompanionAndClearsAggro`'s setup from `hooks/companion_follow_test.go`).
  - `TestRelocateMobTo_SameRoomOrMissingRoomMovesNothing`: returns `ok == false`, nothing changes.
  - `TestRelocateMobTo_DoesNotInterruptWork`: a crafting mob keeps its craft (copy the craft setup of `hooks/mob_move_interrupts_craft_test.go`).
  - `TestClearAggroIfTargetAbsent_*`: move the existing cases of the hooks helper, if any (`grep -n clearAggroIfTargetAbsent internal/hooks/*_test.go`); otherwise one present-target and one absent-target case.

- [ ] **Step 2: Run them to see them fail** (`go test ./internal/actions/ -run 'TestRelocateMobTo|TestClearAggroIfTargetAbsent' -count=1`: undefined).

- [ ] **Step 3: Write `internal/actions/relocate_mob_to.go`.** Move `clearAggroIfTargetAbsent` here verbatim (body from `hooks/companion_follow.go:121-149`), exported:

```go
package actions

// RelocateMobTo moves mob into to without walking (spec 1.5: the one way a
// mob moves with no exit). The RoomChange it raises is cause other, so it
// steps no follower. Foes in the old room stop targeting it, and it stops
// targeting a foe it left behind. It interrupts no work (#528) and sends no
// line: each caller sends its own, judging the departure by the returned
// snapshot of the old room. ok is false, and nothing moves, when to is nil or
// is the mob's own room.
func RelocateMobTo(mob *mobs.Mob, to *rooms.Room) (from *rooms.Room, departSnap rooms.VisualSnapshot, ok bool) {
	if mob == nil || to == nil || mob.Character.RoomId == to.RoomId {
		return nil, departSnap, false
	}
	from = rooms.LoadRoom(mob.Character.RoomId)
	if from != nil {
		departSnap = from.VisualSnapshot()
		from.RemoveMob(mob.InstanceId)
		ClearRoomAggroOnDeparture(from, mob.InstanceId)
	}
	to.AddMob(mob.InstanceId)
	ClearAggroIfTargetAbsent(mob, to)
	return from, departSnap, true
}

// ClearAggroIfTargetAbsent ends a mob's aggro when its current target is not
// in destRoom. Moved from hooks (spec 1.3 step 6) so the engine can reach it.
func ClearAggroIfTargetAbsent(mob *mobs.Mob, destRoom *rooms.Room) { /* body moved verbatim */ }
```

Check the snapshot type name (`grep -n "func (r \*Room) VisualSnapshot" internal/rooms/*.go`) and use it. A nil `from` (a mob whose room failed to load) still lands in `to`, as both callers did.

- [ ] **Step 4: Callers.**
  - `mobcommands/go.go`: in the no-exit branch, after the `forceRoomId == room.RoomId` and nil-room checks, replace `departSnap := room.VisualSnapshot()`, `RemoveMob`, `ClearRoomAggroOnDeparture`, `AddMob` with `_, departSnap, _ := actions.RelocateMobTo(mob, destRoom)` (keep `sneaking` captured before it); `moved = true`; both lines unchanged.
  - `hooks/companion_follow.go`: `PushCompanionsToRoom` calls `actions.RelocateMobTo(mob, destRoom)` (load `destRoom` before the move; on nil keep today's `mudlog.Error` and `continue`), sends its departure line with the returned room and snapshot exactly as now (`curRoom` becomes the returned `from`, skipped when nil), drops its own `RoomId` assignment (`AddMob` sets it, R11) and its `clearAggroIfTargetAbsent` call (inside now). `TransportCompanions` calls `actions.ClearAggroIfTargetAbsent`. Delete the hooks copy.

- [ ] **Step 5: Run** `go build ./... && go test ./internal/actions/ ./internal/hooks/ ./internal/mobcommands/ ./internal/behaviortree/ -count=1`. Expected: PASS; `TestPushCompanionsToRoom_*` and the sweep tests in `behaviortree/actions_mob_sweep_test.go` pass unchanged. A test that asserted a foe in the swept-from room still targets the companion, or that a relocated `go <roomId>` mob keeps aggro on a foe left behind, changes on purpose (decisions table): update it and name it in the commit; any other failure stops the task.

- [ ] **Step 6: Commit** `refactor(actions): RelocateMobTo, one no-walk mob move for go <roomId> and the sweep`.

---

### Task 2: `actions.MobMoveBlock`

**Files:** `internal/actions/move_block.go`, `internal/actions/move_block_test.go`, `internal/mobcommands/go.go:78-81`.

- [ ] **Step 1: Failing test** `TestMobMoveBlock` (table, a mob in a lit room with an exit to a cliff room, as `TestPlayerMoveBlock` builds its destination): nothing wrong is `MoveFree`; a `NoMovement` condition is `MoveBlockedNoMovement` (copy the condition setup `TestPlayerMoveBlock` uses); stamina 0 with a destination is `MoveBlockedExhausted`, with `dest == nil` is `MoveFree`; rooted and exhausted is `MoveBlockedNoMovement`; a mob in a fight with nothing else wrong is `MoveFree` (fighting is not a mob refusal, V37). Plus "the quote agrees with the charge", stepping stamina 0..5 as the player test does, with `NewMobActorInRoom`.

- [ ] **Step 2: Run it to see it fail.**

- [ ] **Step 3: Add to `move_block.go`:**

```go
// MobMoveBlock is mob go's own test of whether mob could take a step into
// dest, asked silently (the follow engine's catch-up, spec 1.5a). Fighting is
// not a refusal for a mob (V37): a companion walks out of a fight. dest may be
// nil (no exit found): the price is then not quoted.
func MobMoveBlock(mob *mobs.Mob, dest *rooms.Room) MoveBlock {
	switch {
	case mob.Character.HasConditionFlag(conditions.NoMovement):
		return MoveBlockedNoMovement
	case dest != nil && !QuoteMove(NewMobActorInRoom(mob, rooms.LoadRoom(mob.Character.RoomId)), dest).OK():
		return MoveBlockedExhausted
	}
	return MoveFree
}
```

Check `NewMobActorInRoom`'s signature (`grep -n "func NewMobActorInRoom" internal/actions/*.go`) and whether `QuoteMove` needs the room at all; use `NewMobActor(mob)` if not.

- [ ] **Step 4:** In `mobcommands/go.go`, the no-move check becomes `if actions.MobMoveBlock(mob, nil) == actions.MoveBlockedNoMovement { return true, nil }` (same meaning: with no destination only the condition is asked).

- [ ] **Step 5: Run** `go test ./internal/actions/ ./internal/mobcommands/ ./internal/usercommands/ -count=1`; PASS. **Commit** `feat(actions): MobMoveBlock, mob go's silent can-walk test`.

---

### Task 3: Charmed helpers on the party step, with the one-room catch-up

**Files:** `internal/follow/step.go`, `internal/follow/catchup.go`, `internal/follow/catchup_test.go`, `internal/follow/step_test.go`, `internal/usercommands/follow_engine_test.go`, `internal/usercommands/go.go:455-473`, `internal/usercommands/go_secret_exit_test.go`.

- [ ] **Step 1: Failing engine tests**, appended to `internal/usercommands/follow_engine_test.go` with its helpers (`followEngineScene`, `pump`, `walk`, `fight`, `fightOver`, `newRound`). Add a helper:

```go
// hireHelper charms mob 100 to u without making it a companion, as a hired
// alt is (`character` hire, R5), and stands it in u's room.
func hireHelper(t *testing.T, u *users.UserRecord) *mobs.Mob {
	t.Helper()
	m := mobs.GetInstance(100)
	require.NotNil(t, m)
	if r := rooms.LoadRoom(m.Character.RoomId); r != nil && m.Character.RoomId != u.Character.RoomId {
		r.RemoveMob(100)
	}
	m.Character.Charmed = characters.NewCharm(u.UserId, -1, "")
	u.Character.TrackCharmed(100, true)
	rooms.LoadRoom(u.Character.RoomId).AddMob(100)
	return m
}
```

Tests (write each body in full, asserting positions with `require.Equal` and lines with `require.Contains` on what the old and new rooms' players were told, as the file's other tests do):

  - `TestFollowEngine_AHiredHelperWalksOneRoomOn`: Aliceia hires a helper and walks north; after `pump`, the helper is in room 2, stepped by the engine alone (rewrite of `TestFollowEngine_HandoffEachKindEndsOneRoomOn`'s charmed part: drain the RoomChange through the listeners before any input runs and assert exactly one queued input for mob 100, then that Go queued none of its own; Bobrick, watching in room 2 per `moveOnlookersTo2`'s pattern, reads exactly one arrive line for it). Update the existing handoff test's comments and assertions to match: the charmed mob gets one step, from the engine.
  - `TestFollowEngine_AFightingHelperStaysThenGoesAfterItsPlayer`: the helper is fighting (`fight` works on a character: give the mob a `CombatPhase` engagement the way `fight` does for a user, reading `touch_interact_test.go`'s helper) when Aliceia walks north; after `pump` it is in room 1. End its fight (the `fightOver` pattern on the mob's character; mobs raise no `CombatStateChanged`, so call `newRound`); after `pump` it is in room 2. Assert Aliceia reads no "You go after" line (that line is a player follower's).
  - `TestFollowEngine_ARootedHelperIsRefusedThenGoesAfter`: give the helper the `NoMovement` condition as `ARootedMobFollowerStaysAndKeepsTheLink` does; walk north; it stays in room 1; clear the condition and queue `events.ConditionsTriggered{MobInstanceId: 100}`; `pump` without a NewRound; it is in room 2.
  - `TestFollowEngine_AHelperDoesNotFollowAFlee`: Aliceia fights and flees north (`rooms.MoveToRoomBy(1, 2, events.CauseFlee)` plus the RoomChange through `pump`, as `AFleeStartsNoCatchUp` does); the helper stays in room 1, and after `fightOver` on Aliceia and `newRound` + `pump` it is still in room 1 (no catch-up from a flee).
  - `TestFollowEngine_AHelperDoesNotFollowATeleport`: `rooms.MoveToRoom(1, 3)`; `pump`; the helper is in room 1.
  - `TestFollowEngine_AHelperLearnsTheSecretExitItFollowsThrough`: room 1's north exit is secret and known to Aliceia only (`secretExit` helper of `go_secret_exit_test.go`); the helper ends in room 2 and knows the exit (spec 4.1: `TestFollowSecret_ACompanionLearnsAndAStrangerStops` gains the kind; assert `follow.LeaderOf` reports `KindCharmed` for it here too).

  In `go_secret_exit_test.go`, `TestGo_FollowersLearnTheSecretExitTheLeaderTakes` keeps its assertion that the charmed mob learns the exit: after `runRoomChanges()`, run the mob's queued input (`events.DrainQueuedInputsForTest(100)` then `mobcommands.TryCommand`-style execution as the engine tests' `pump` does; if `pump` is reachable from this file, use it) before asserting; fix its comment ("the companion's is still Go's until F2").

- [ ] **Step 2: Failing unit tests** in `internal/follow/catchup_test.go`: `keepCatchUp` now keeps a record for a charmed mob of a player leader who cannot walk (rooted), none for one who can, none for a charmed mob of a mob leader, none for kind companion; `tryCatchUp` steps a charmed mob that can walk (one queued input for it, no line sent to anyone), keeps the record of one still fighting, and drops it when the mob left `fromRoom`. Update the existing case that asserted "no record for kind charmed".

- [ ] **Step 3: Run them to see them fail.**

- [ ] **Step 4: Engine changes.**

`step.go`:

```go
// steppedKinds are the kinds the engine moves on a walk (spec 1.2). F2b adds
// companion, F3 shadow, F4 npc-party.
var steppedKinds = map[Kind]bool{KindFollow: true, KindParty: true, KindCharmed: true}
```

In `stepFollower`'s mob branch, before `NPCMayFollowThrough`:

```go
		// Answer 5: a charmed helper is stepped as a party member is, and a
		// fighting party member stays. Mob go has no combat refusal (V37), so
		// the rule is asked here; it waits for the one-room catch-up (1.5a).
		if f.Kind == KindCharmed && m.Character.IsInCombat() {
			keepCatchUp(f.Who, s)
			return
		}
```

`catchup.go`:

```go
// mayCatchUp: followers of a player leader, of kinds follow and party (players)
// and charmed (a helper, answer 5); F3 adds unsensed shadowers.
func mayCatchUp(w Who, s step) bool {
	if s.leader.UserId == 0 {
		return false
	}
	switch s.kind {
	case KindFollow, KindParty:
		return w.UserId > 0
	case KindCharmed:
		return w.MobInstanceId > 0
	}
	return false
}

// canWalk is the mover's own refusal test, asked silently: Go's for a player;
// for a charmed helper, mob go's plus the kind's fight rule (answer 5).
func canWalk(w Who, s step) bool {
	dest := rooms.LoadRoom(s.toRoom)
	if u := w.User(); u != nil {
		return actions.PlayerMoveBlock(u, dest) == actions.MoveFree
	}
	if m := w.Mob(); m != nil {
		return !m.Character.IsInCombat() && actions.MobMoveBlock(m, dest) == actions.MoveFree
	}
	return false
}
```

`tryCatchUp`: read the follower's character through `w.Character()` (not `w.User()`) for the room check; accept `KindCharmed` in the link check beside follow and party; send `sendGoAfterLine` only when `w.User() != nil`. Everything else is unchanged.

- [ ] **Step 5: Delete Go's charmed loop** (`usercommands/go.go:455-473`, the whole `for` over `rooms.FindCharmed`). If `originRoomId` or an import goes unused, remove it.

- [ ] **Step 6: Run** `go test ./internal/follow/ ./internal/usercommands/ ./internal/hooks/ ./internal/guards/ ./internal/mobcommands/ -count=1`. Expected: PASS. Prove two can fail, reverting each exact line after: (a) remove `KindCharmed` from `steppedKinds`: `AHiredHelperWalksOneRoomOn` fails; (b) remove the fight rule in `stepFollower`: `AFightingHelperStaysThenGoesAfterItsPlayer` fails. Record both in the commit message.

- [ ] **Step 7: Commit** `feat(follow): charmed helpers walk on the party step, with the one-room catch-up`.

---

### Task 4: Companions flee by the engine; the flee and admin teleport loops go

**Files:** `internal/follow/step.go`, `internal/hooks/NewRound_DoCombat_helpers.go:1041-1047`, `internal/usercommands/admin.teleport.go:150-157`, tests in `internal/usercommands/follow_engine_test.go` (and a hooks flee test file if the flee is easier to drive there: `grep -ln "CauseFlee\|fleeSucceeded\|func.*[Ff]lee" internal/hooks/*_test.go`).

- [ ] **Step 1: Failing tests** (spec 4.2 F2, answers 10 and 11):
  - `TestFollowEngine_AHeldCompanionFleesWithItsOwner`: a companion of Aliceia (in `Companions` and charmed: copy how `hooks/companion_follow_test.go` builds one) held by `companionai.HoldPosition` (install a holder with `companionai.SetHolder` that holds mob 100, restoring it in `t.Cleanup`) stands in room 1 and is fighting; Aliceia flees north (`rooms.MoveToRoomBy(1, 2, events.CauseFlee)`; `pump`): the companion is in room 2.
  - `TestFollowEngine_AFleeStepsNoHelperNoMemberNoFollower`: a party member, a `follow` follower and a hired helper in room 1; Aliceia flees north: all three stay (F1 covers the first two; this pins the helper with them).
  - `TestFollowEngine_AWalkStepsNoHeldCompanion`: the held companion of the first test, not fighting; Aliceia walks north: it stays in room 1 (Go's charmed loop no longer steps it, decisions table).
  - Admin teleport: `TestAdminTeleport_CarriesMembersButNotTheirHelpers` in `internal/usercommands` (read the existing admin teleport tests, `grep -ln "admin.teleport\|func Teleport\|teleport " internal/usercommands/*_test.go`, and copy a party-teleport setup): a member's hired helper stays in the old room; the member arrives.

- [ ] **Step 2: Run them to see them fail.**

- [ ] **Step 3: The flee step.** In `OnRoomChange`, replace `if evt.Cause != events.CauseWalk { return events.Continue }` with a cause switch: `CauseWalk` steps `steppedKinds` as now; `CauseFlee` steps, through the same `stepFollower` and `dispatchStep`, every mob in the old room for which `isCompanionOf(mover, m)` holds (1.6: the predicate, not the listed kind), as `Follower{Who: w, Kind: KindCompanion}`, with the step built from the flee's `FollowExitTo` exit exactly as a walk's; anything else returns. A companion is never held back by `HoldPosition` on a flee (1.3 step 6) and steps even in a fight (the fight rule is `KindCharmed`'s only). Skip any with a pending step, as a walk does. Write it as one small helper `fleeFollowers(mover, fromRoom) []Follower` beside `FollowersOf`, so the loop over followers stays one loop:

```go
	var followers []Follower
	switch evt.Cause {
	case events.CauseWalk:
		for _, f := range FollowersOf(mover, fromRoom) {
			if steppedKinds[f.Kind] {
				followers = append(followers, f)
			}
		}
	case events.CauseFlee:
		followers = fleeFollowers(mover, fromRoom) // spec 1.6, answers 10 and 11
	default:
		return events.Continue
	}
```

(Move the `fromRoom`, `moverChar` and exit lookups above the switch.) A flee step that does not land starts no record: `mayCatchUp` already refuses kind companion (F2b gives companions their own catch-up).

- [ ] **Step 4: Delete the flee's charmed loop** (`NewRound_DoCombat_helpers.go:1041-1047`) and admin teleport's (`admin.teleport.go:150-157`); drop imports that go unused.

- [ ] **Step 5: Run** `go test ./internal/follow/ ./internal/usercommands/ ./internal/hooks/ ./internal/guards/ -count=1`. Expected: PASS. A hooks flee test that asserted a non-companion charmed mob fled with the player changes on purpose (answer 5); name it in the commit. Prove `AHeldCompanionFleesWithItsOwner` can fail by returning early on `CauseFlee`; revert that exact line.

- [ ] **Step 6: Commit** `feat(follow): companions flee by the engine; the flee and teleport charmed loops go`.

---

### Task 5: Fork guard, docs, patch notes

**Files:** `internal/guards/follow_fork_guard_test.go`, `internal/follow/context.md`, `internal/actions/context.md`, `internal/hooks/context.md`, `internal/usercommands/context.md`, `internal/mobcommands/context.md`, `docs/PATCH_NOTES.md`.

- [ ] **Step 1: Guard `TestFollowFork_NoCharmedOrCompanionLoopMovesAFollower`.** Parse every non-test `.go` file under `internal/` and `modules/` outside `internal/follow` (the guard's existing `filepath.Glob` + `parser.ParseFile` walk). For each `*ast.RangeStmt` whose range expression's source text contains `FindCharmed` or ends in `.Companions`, flag its body when it calls `RelocateMobTo`, calls both `RemoveMob` and `AddMob`, or calls `Command`/`CommandFlagged` whose first argument is not a `*ast.BasicLit` and not a `fmt.Sprintf` call (a variable exit). Run it once, read every hit, and put each on `charmedLoopAllowed` with its reason, for example `"internal/hooks/companion_follow.go|TransportCompanions": "the walk transport; deleted in F2b"`, `"...|PushCompanionsToRoom": "the Hull Sweeper's sweep, not following; F2c starts its catch-up"`, summon and login placement with their own reasons. An allow-list entry that no longer matches anything fails the test (so F2b must remove the transport's). Probes: a source string with a `range room.GetMobs(rooms.FindCharmed)` loop calling `mob.Command(exitName)` is flagged; one calling `mob.Command("emote waves")` is not. Prove it fails by re-adding Go's charmed loop on a scratch copy; revert.
- [ ] **Step 2: Guard `TestFollowFork_OneStepPath`:** in `internal/follow`, `dispatchStep(` is called only from `stepFollower` and `tryCatchUp` (spec 4.3: kinds party and charmed share one step function). Probe and prove-fail as above.
- [ ] **Step 3: Extend `TestFollowFork_CausesAreNamedOnlyAtTheirSites`:** `RelocateMobTo`'s body names no cause and calls no `AddMobBy`.
- [ ] **Step 4: Context.** `internal/follow/context.md`: kind charmed stepped (fight rule), the charmed catch-up, the flee step for companions; `internal/actions/context.md`: `RelocateMobTo`, `ClearAggroIfTargetAbsent`, `MobMoveBlock`; `internal/hooks/context.md`: the helper moved, the flee loop gone; `internal/usercommands/context.md`: Go's charmed loop and admin teleport's loop gone; `internal/mobcommands/context.md` if it describes the relocation. Verify every symbol by grep.
- [ ] **Step 5: Patch notes** (no numbers, no dashes):

```
- A hired helper now walks with you the way a party member does. If it is
  fighting when you leave, it stays to finish the fight and then comes after
  you, as long as you stopped in the next room. It no longer follows you when
  you flee or are carried somewhere.
```

- [ ] **Step 6: Run** `go test ./internal/guards/ -count=1`, then commit `docs(follow): guard, context and notes for charmed helpers`.

---

### Task 6: Gates, review, hands-on

- [ ] **Step 1:** `gofmt -l internal/ modules/` prints nothing; `go build ./...`; `go vet ./...`; `bash tools/lint.sh` reports `0 issues`; `go test ./... -count=1` passes.
- [ ] **Step 2:** Boot check in a detached worktree (`dogmud-shipping`): `Server Ready` once, no panic.
- [ ] **Step 3:** Skeptics CAR on `origin/master..HEAD`, rules = this plan and the spec; verify each finding against source; log the run in `field-feedback.md`.
- [ ] **Step 4:** Push; PR with `--repo pruuk/DOGMud`, "Part of #779".
- [ ] **Step 5: Owner hands-on test** (local test server on private ports, instance saves wiped, characters made with `new`), ordinary player steps:
  1. Hire an alt (`character`, hire). Walk a few rooms: the alt walks in after you each time.
  2. Start a fight with a creature; let the alt join; flee one room. The alt stays and fights. Walk back, then walk out again while the alt still fights: it stays. When its fight ends it comes after you (within a few seconds).
  3. Recall or die: the alt stays where it was.
  4. With a companion (summoned or bonded), walk and flee as usual: it comes with you as before.
- [ ] **Step 6:** Merge on green after the owner's pass; comment on #779; remove the worktree.

---

## Self-review

- Spec coverage for F2a: kind charmed on the party step function (answer 5; 1.3 step 6 fight rule; 1.5 "Charmed helpers"; 1.5a charmed catch-up, triggered by `ConditionsTriggered` and the round sweep since mobs raise no `CombatStateChanged`): Task 3. No flee, no teleport, no carry for helpers (1.6): Tasks 3, 4. The companion flee step on the one step function (answers 10, 11; 1.6): Task 4. Go's, flee's and admin teleport's charmed loops deleted (1.7): Tasks 3, 4. `RelocateMobTo` and `ClearAggroIfTargetAbsent` in `actions` (1.5): Task 1. Fork guard rules for loops, one step path and `RelocateMobTo` (4.3): Task 5. Left for F2b: kind companion on walks, the transport and `SetCompanionTransport` deleted, the carry branch, tracking and rejoin with `FollowRejoinRounds`, the bonded module's last resort. Left for F2c: the sweep as a catch-up start, `followOnFoot` deleted.
- Spec 4.2 F2 tests here: the hired-alt handoff, a held companion flees, a helper steps from the same room, stays when fighting, gets the one-room catch-up and is not carried. The summoned-companion handoff is F2b's.
- Guesses the implementer checks in place: the snapshot type (Task 1 Step 3), `NewMobActorInRoom`'s signature (Task 2 Step 3), how a mob is put in a fight in tests (Task 3 Step 1), the admin teleport test fixture (Task 4 Step 1).
