# Follow unification F1b: the one-room catch-up

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A player who could not walk after their leader (fighting, tired, a quest lock, a no-move condition, dead) goes after them as soon as they can walk, if the leader is still in the room next door ("You go after X."), for party and `follow` alike.

**Architecture:** Go's mover-state refusals move into one silent predicate in `actions`, which Go calls to print its refusals and the engine calls to decide whether a follower can walk. A pending step becomes a record of where it was going. When a follower's step does not land and the follower cannot walk, the engine keeps a catch-up record; it tries the record on the follower's `CombatStateChanged` and `ConditionsTriggered` and sweeps all records on `NewRound`, dropping a record the moment the leader or the follower moves.

**Tech Stack:** Go, the GoMud event queue, testify.

**Spec:** `docs/superpowers/specs/2026-12-14-follow-unification-design.md` section 1.5a, as amended by this plan's PR for the owner's 2026-12-15 ruling: a catch-up starts only when the leader WALKS out; a flee never starts one (AskUserQuestion answer "Walks only, no flee catch-up (Recommended)"). Plan F1a (`completed` once archived; PR #1052) built the engine this extends.

**Worktree:** `C:\Users\Calabe Davis\workspace\worktrees\DOGMud-follow-f1b`, branch `feature/follow-f1b`, from `origin/master` at the start of Task 1. Remove it once the PR merges.

---

## Facts verified against source (2026-12-15, master `d1e688ee4`)

| # | Fact | Source |
|---|---|---|
| Q1 | Go's mover-state refusals, in order: in a fight (`refusal.WhileFighting(user, "move")`); a quest-sequence lock (`questSequenceLock` temp data, its own message); the crafting/salvaging interrupt (a side effect, not a refusal); the `conditions.NoMovement` flag ("You can't move right now."); then, only when an exit was found, dead (`IsDisabled`, "You can't do that while you're dead..."); later, after the lock and exit-message checks, exhaustion through `actions.ChargeMove` ("You're too exhausted to move!...") | `usercommands/go.go:116-147, 155-158, 270-283` |
| Q2 | `actions.QuoteMove(actor, dest)` prices a step without paying; `ChargeMove` pays; both refuse with `MoveRefuseExhausted` | `actions/move.go:67-98` |
| Q3 | `questSequenceLock` is written only by the quest engine and read only by Go | `questengine/bridge.go:657, 731`; `usercommands/go.go:131` |
| Q4 | `actions` already imports `users`, `conditions` and `refusal` | `go list -f '{{.Imports}}' ./internal/actions` |
| Q5 | `CombatStateChanged{UserId, InCombat}` is queued when a player's combat phase crosses Idle; mobs raise none | `characters/busy_observers.go:46-55`; `events/eventtypes.go:101-106` |
| Q6 | `ConditionsTriggered{UserId, MobInstanceId, ConditionIds}` is queued when conditions apply or are pruned | `events/eventtypes.go:66-72`; `hooks/Condition_ApplyConditions.go:205`; `hooks/Life_Cascades.go:125` |
| Q7 | `internal/follow`: `pending map[Who]uint64` (round queued); `dispatchStep(f, exitName)` sets it; `StepRefused(w)` and `clearStalePending(round)` delete it; `OnRoomChange` deletes the mover's record first | `follow/who.go`, `follow/step.go` |
| Q8 | Player Go calls `follow.StepRefused` from a deferred check when a `CmdFollowStep` step neither moved nor requeued; mob Go when a move attempt did not move | `usercommands/go.go:86-96`; `mobcommands/go.go` |
| Q9 | Tests that write `pending` directly: `follow/listeners_test.go:16, 30`, `follow/step_test.go:287-288` | grep `pending\[` |
| Q10 | The test pump `pump(t)` in `usercommands/follow_engine_test.go:69` runs RoomChange through the listeners and every queued Input; helpers `followEngineScene`, `walk`, `joinParty`, `startFollowing`, `runInput`, `lockMsg` | `usercommands/follow_engine_test.go` |
| Q11 | `readerSight(u)` and `sendLostLine` live in `follow/follow.go`; the narration guard keys lines by `follow/follow.go|...` | `follow/follow.go:44, 76`; `guards/messaging_surface_guard_test.go` |
| Q12 | `follow.RegisterListeners` registers RoomChange, PlayerDespawn, MobDeath, MobIdle (first), NewRound | `follow/listeners.go:10-16` |
| Q13 | `Character.Stamina int` is the stamina pool | `characters/character.go:120` |

## Decisions taken without asking

| Decision | Why | If wrong |
|---|---|---|
| Go asks the predicate once, where its fight check is today, so the dead and exhausted refusals now come before exit-side checks (a locked door, an exit message) | One predicate means one place; a dead or exhausted player at a locked door reads why they cannot move, and an exhausted player no longer reads an exit message and is then refused a second later | Split the predicate in two so Go asks the second half after the exit checks |
| A move refused for the mover's own state (fighting, a quest lock or NoMovement hold, dead, too tired) no longer interrupts crafting or salvaging (the interrupt moves after the predicate); an exit-side refusal (a locked door, a quest gate) still interrupts as before | A move that never happens should not cost the player their craft | Keep the interrupt before the predicate |
| Exhaustion in the predicate is a quote (`QuoteMove`); `ChargeMove` stays where it is and keeps its own refusal for the rare case stamina changed in between | The predicate must be silent and free | Charge in the predicate |
| A catch-up record is kept only when the follower cannot walk when its step ends; a step refused for an exit-side reason (a door) keeps none | Otherwise the try would fire at once and print the same refusal again; spec 1.5a says an exit-side refusal "prints once" | Keep a record for every refused step |
| "You go after X." is sent by the engine just before it queues the step, and a catch-up step carries no party flag, so a party member reads "You go after X." and not "You follow the party leader." as well | Spec 1.5a: "You go after X." before Go's own lines; one line per step | Send the party line too |
| The sweep runs on every `NewRound` over the records only | Spec 1.5a; the owner accepted queued records tried on events with the round as backstop | Sweep less often |

## File structure

- Create `internal/actions/move_block.go` (+ `_test.go`): `MoveBlock`, `PlayerMoveBlock(user, dest)`.
- Modify `internal/usercommands/go.go`: ask `PlayerMoveBlock`, print by reason.
- Modify `internal/follow/who.go`: `pending` holds a `step` record.
- Create `internal/follow/catchup.go`: catch-up records, `tryCatchUp`, `sweepCatchUps`, `dropCatchUps`.
- Modify `internal/follow/step.go`, `listeners.go`, `follow.go` (the "You go after X." line).
- Modify tests named in Q9 and Q10; create `internal/follow/catchup_test.go`; extend `internal/usercommands/follow_engine_test.go`.
- Modify `internal/guards/follow_fork_guard_test.go`, help `follow.template` and `party.template`, `internal/follow/context.md`, `internal/actions/context.md`, `docs/PATCH_NOTES.md`.

Every subagent: edit files with the Edit and Write tools only, never `sed -i`, shell redirection or Python into a repo file; `git add` named paths only; never stash; never `--no-verify`.

---

### Task 1: One silent "can this player move" predicate

**Files:**
- Create: `internal/actions/move_block.go`, `internal/actions/move_block_test.go`
- Modify: `internal/usercommands/go.go:116-158, 270-283`

- [ ] **Step 0: Create the worktree**

```bash
cd "C:/Users/Calabe Davis/workspace/DOGMud" && git fetch -q origin && git worktree add -b feature/follow-f1b "C:/Users/Calabe Davis/workspace/worktrees/DOGMud-follow-f1b" origin/master
```

- [ ] **Step 1: Write the failing test** `internal/actions/move_block_test.go`. Build the user the way neighbouring actions tests do (`grep -ln "NewTestUser" internal/actions/*_test.go | head -3` and copy one scene). Cases, each a fresh user standing in a lit room with an exit to a second room:
  - nothing wrong: `MoveFree`;
  - in a fight (`c.CombatPhase.TransitionToEngaging(combatphase.EngagingData{Target: state.ActorRef{MobInstanceId: 9}}, state.TransitionReason{})`): `MoveBlockedFighting`;
  - `SetTempData("questSequenceLock", "Hold.")`: `MoveBlockedQuestLock`, and `PlayerMoveBlockText` returns "Hold.";
  - a `NoMovement` condition (copy how `hooks/mob_move_interrupts_craft_test.go` gives one): `MoveBlockedNoMovement`;
  - dead (`IsDisabled`; copy how an existing test makes a character disabled: `grep -rn "IsDisabled()" internal --include=*_test.go | head`): `MoveBlockedDead`;
  - `Character.Stamina = 0` with a destination: `MoveBlockedExhausted`; with `dest == nil`: `MoveFree`;
  - fighting and exhausted together: `MoveBlockedFighting` (order is Go's).

- [ ] **Step 2: Run it to see it fail** (`go test ./internal/actions/ -run TestPlayerMoveBlock -count=1`: undefined).

- [ ] **Step 3: Write `internal/actions/move_block.go`:**

```go
package actions

import (
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// MoveBlock says why a player cannot move right now, for reasons that belong
// to the mover, not the exit. Go prints the refusal for it; the follow engine
// asks it silently before a catch-up step (follow unification spec 1.5a).
type MoveBlock int

const (
	MoveFree MoveBlock = iota
	MoveBlockedFighting
	MoveBlockedQuestLock
	MoveBlockedNoMovement
	MoveBlockedDead
	MoveBlockedExhausted
)

// PlayerMoveBlock is the one test of whether user could take a step into
// dest, in the order Go has always refused. dest may be nil (no exit found):
// the exhaustion quote needs a destination, so it is skipped.
func PlayerMoveBlock(user *users.UserRecord, dest *rooms.Room) MoveBlock {
	c := user.Character
	switch {
	case c.IsInCombat():
		return MoveBlockedFighting
	case PlayerMoveBlockText(user) != ``:
		return MoveBlockedQuestLock
	case c.HasConditionFlag(conditions.NoMovement):
		return MoveBlockedNoMovement
	case dest != nil && c.IsDisabled():
		return MoveBlockedDead
	case dest != nil && !QuoteMove(NewUserActor(user), dest).OK():
		return MoveBlockedExhausted
	}
	return MoveFree
}

// PlayerMoveBlockText is the quest-sequence lock's own message, or empty.
func PlayerMoveBlockText(user *users.UserRecord) string {
	if lockMsg, ok := user.GetTempData(`questSequenceLock`).(string); ok {
		return lockMsg
	}
	return ``
}
```

`NewUserActor` is a guess: use whatever `actions` constructor wraps a user without a room (`grep -n "^func NewUserActor" internal/actions/*.go`); Go uses `NewUserActorInRoom(user, room)`, and `QuoteMove` reads only the character, so either works. The dead check sits behind `dest != nil` because Go only refuses the dead when an exit was found (Q1).

- [ ] **Step 4: Have Go use it.** In `usercommands/go.go`, replace the fight check (with its long comment kept above the new switch), the quest-lock check and the `NoMovement` check with one block placed where the fight check is, after `destRoom` is known. To know `destRoom` that early, load it right after `exitResult` (`var destRoom *rooms.Room; if exitName != `` { destRoom = rooms.LoadRoom(goRoomId) }`) and keep the existing nil check where it is:

```go
	switch actions.PlayerMoveBlock(user, destRoom) {
	case actions.MoveBlockedFighting:
		refusal.WhileFighting(user, "move")
		return true, nil
	case actions.MoveBlockedQuestLock:
		user.SendText(messaging.CategoryRefusal, actions.PlayerMoveBlockText(user))
		return true, nil
	case actions.MoveBlockedNoMovement:
		user.SendText(messaging.CategoryRefusal, "You can't move right now.")
		return true, nil
	case actions.MoveBlockedDead:
		user.SendText(messaging.CategoryRefusal, "You can't do that while you're dead. Hold on; you'll be pulled back to safety.")
		return true, nil
	case actions.MoveBlockedExhausted:
		user.SendText(messaging.CategoryRefusal, "You're too exhausted to move! Rest and recover your stamina.")
		return true, nil
	}
```

Delete the old `IsDisabled` block. Move the crafting/salvaging interrupt to just after this switch. Keep `ChargeMove` and its own exhausted refusal where they are (decisions table). Every refusal text is unchanged.

- [ ] **Step 5: Run Go's tests and the guards**

Run: `go build ./... && go test ./internal/actions/ ./internal/usercommands/ ./internal/guards/ -count=1`
Expected: PASS. A test that pinned "an exhausted player reads the exit message first" or "a refused move interrupts crafting" changes on purpose (decisions table): update its assertion and name it in the commit message; any other failure stops the task.

- [ ] **Step 6: Commit** `refactor(go): one silent PlayerMoveBlock predicate for Go's mover refusals`.

---

### Task 2: A pending step remembers where it was going

**Files:**
- Modify: `internal/follow/who.go`, `internal/follow/step.go`
- Modify tests: `internal/follow/listeners_test.go`, `internal/follow/step_test.go` (Q9)

- [ ] **Step 1: Change the record.** In `who.go`:

```go
// step is one queued step (spec 1.2): the round it was queued, and where it
// was going, so a step that does not land can become a catch-up (1.5a).
type step struct {
	round    uint64
	leader   Who
	kind     Kind
	exit     string
	fromRoom int
	toRoom   int
}

var pending = map[Who]step{}
```

`ResetForTest` makes `map[Who]step{}`; `HasPendingStepForTest` is unchanged. Add, FOR TEST USE ONLY: `func SetPendingForTest(w Who, round uint64) { pending[w] = step{round: round} }`.

- [ ] **Step 2: Thread it through `step.go`.** `stepFollower` and `dispatchStep` take a `step` built in `OnRoomChange` (`step{round: util.GetRoundCount(), leader: mover, kind: f.Kind, exit: exitName, fromRoom: evt.FromRoomId, toRoom: evt.ToRoomId}`); `dispatchStep(f Follower, s step, catchUp bool)` stores `pending[f.Who] = s` and leaves `CmdPartyStep` off when `catchUp` (Task 3 is its only caller with true). `clearStalePending` reads `s.round`.

- [ ] **Step 3: Port the tests** in Q9 to `SetPendingForTest` (or `pending[w] = step{round: 1}` inside package `follow`).

- [ ] **Step 4: Run** `go test ./internal/follow/ ./internal/usercommands/ ./internal/hooks/ ./internal/guards/ -count=1`. Expected: PASS (no behaviour change).

- [ ] **Step 5: Commit** `refactor(follow): a pending step records its leader, exit and rooms`.

---

### Task 3: Catch-up records, the try and the sweep

**Files:**
- Create: `internal/follow/catchup.go`, `internal/follow/catchup_test.go`
- Modify: `internal/follow/step.go`, `internal/follow/listeners.go`, `internal/follow/follow.go`
- Test: `internal/usercommands/follow_engine_test.go`

- [ ] **Step 1: Write the failing engine tests**, appended to `internal/usercommands/follow_engine_test.go`. First extend `pump` so each pass also drains `events.CombatStateChanged{}` and `events.ConditionsTriggered{}` through `events.DoListeners` (before Inputs), and add:

```go
// fight puts u in a fight; endFight takes them out. Each raises
// CombatStateChanged through the busy observer (Q5).
func fight(u *users.UserRecord) {
	u.Character.CombatPhase.TransitionToEngaging(combatphase.EngagingData{Target: state.ActorRef{MobInstanceId: 9}}, state.TransitionReason{})
}
func endFight(u *users.UserRecord) {
	u.Character.CombatPhase.Inner().TransitionTo(combatphase.Idle, state.TransitionReason{})
}

// newRound runs one NewRound through the listeners.
func newRound(t *testing.T) {
	t.Helper()
	events.DoListeners(events.NewRound{RoundNumber: util.GetRoundCount() + 1})
}
```

If the scene's characters have no `CombatPhase` machine or no wired observer, set `CombatPhase = combatphase.NewMachine()` and call `WireBusyObservers()` in `followEngineScene` (Q5; read `characters/busy_observers.go`). Then, for `viaParty` in `{false, true}` (party member and `follow` follower alike):

```go
// Spec 1.5a: Bobrick is fighting when Aliceia walks north and stops. When the
// fight ends he goes after her at once, reading "You go after Aliceia.".
func TestFollowEngine_CatchUpWhenTheFightEnds(t *testing.T)
//   fight(bob); told := walk(t, alice, "north"); bob in room 1, told[2] has the fighting refusal.
//   endFight(bob); told = pump(t)
//   bob in room 2; told[2] contains "You go after"; does NOT contain "You follow the party leader."

// An exhausted follower steps on the first sweep after they can walk, and
// reads no refusal while waiting.
func TestFollowEngine_CatchUpOnTheSweepAfterRest(t *testing.T)
//   bob.Character.Stamina = 0; walk north: bob stays, reads the exhausted line once.
//   newRound; pump: bob still in room 1 and told[2] is EMPTY (no repeated refusal).
//   restore stamina to max; newRound; pump: bob in room 2, "You go after".

// A leader who moves on drops the record and keeps the link.
func TestFollowEngine_ALeaderWhoMovesOnDropsTheCatchUp(t *testing.T)
//   fight(bob); walk north; walk north again (alice in 3); endFight(bob); pump; newRound; pump:
//   bob in room 1. Then alice walks south twice (to room 1) and north: bob goes to room 2 (link kept).

// A follower who could not see the leader go gets no record.
func TestFollowEngine_NoCatchUpWithoutSight(t *testing.T)
//   dark rooms as LostSightKeepsTheLink does, fight(bob) too; walk north; endFight; light the rooms; newRound; pump:
//   bob in room 1.

// A follow stop or party leave while waiting drops the record.
func TestFollowEngine_EndingTheLinkDropsTheCatchUp(t *testing.T)
//   fight(bob); walk north; bob types "follow stop" (or "party leave"); endFight; pump; newRound; pump: bob in room 1.

// A flee never starts a catch-up (owner 2026-12-15).
func TestFollowEngine_AFleeStartsNoCatchUp(t *testing.T)
//   fight(bob); rooms.MoveToRoomBy(1, 2, events.CauseFlee); pump; endFight(bob); pump; newRound; pump: bob in room 1.

// The follower moving any other way drops the record.
func TestFollowEngine_AFollowerWhoMovesDropsTheCatchUp(t *testing.T)
//   fight(bob); walk north; endFight is NOT called; rooms.MoveToRoom(2, 3) (a teleport); then
//   endFight; newRound; pump: bob stays in room 3.

// An exit-side refusal on the catch-up step prints once and drops the record.
func TestFollowEngine_AnExitRefusalOnCatchUpPrintsOnce(t *testing.T)
//   fight(bob); walk north; then lock room 1's north exit the way existing lock tests do
//   (grep "Lock.SetLocked\|IsLocked" in usercommands tests); endFight; pump: bob in room 1,
//   one locked-door line; newRound; pump: no second locked-door line.
```

Write each body in full from these outlines, using the file's helpers (Q10), asserting positions with `require.Equal` and lines with `require.Contains`/`NotContains`. Mob followers get no catch-up: add `TestFollowEngine_AMobFollowerGetsNoCatchUp` (mob 100 following Aliceia, given NoMovement as `ARootedMobFollowerStaysAndKeepsTheLink` does; walk north; clear the condition; newRound; pump: mob 100 in room 1).

- [ ] **Step 2: Run them to see them fail.**

- [ ] **Step 3: Write `internal/follow/catchup.go`:**

```go
package follow

import (
	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/rooms"
)

// catchUps are the one-room catch-up records (spec 1.5a): a player who saw a
// player leader walk out, could not walk after them, and goes after them as
// soon as they can if the leader is still next door. One per follower; memory
// only. A dropped record never ends the link.
var catchUps = map[Who]step{}

// mayCatchUp: player followers of player leaders, kinds follow and party (F2
// adds charmed, F3 unsensed shadowers).
func mayCatchUp(w Who, s step) bool {
	return w.UserId > 0 && s.leader.UserId > 0 && (s.kind == KindFollow || s.kind == KindParty)
}

// canWalk is Go's own mover test, asked silently.
func canWalk(w Who, s step) bool {
	u := w.User()
	if u == nil {
		return false
	}
	return actions.PlayerMoveBlock(u, rooms.LoadRoom(s.toRoom)) == actions.MoveFree
}

// keepCatchUp turns a step that did not land into a catch-up record when the
// follower cannot walk now. A follower who can walk was refused by the exit
// (a door): no record, so that refusal prints once (decisions table).
func keepCatchUp(w Who, s step) {
	if mayCatchUp(w, s) && !canWalk(w, s) {
		catchUps[w] = s
	}
}

// tryCatchUp steps w after their leader if the record still holds and w can
// walk; otherwise it keeps or drops the record.
func tryCatchUp(w Who) {
	s, ok := catchUps[w]
	if !ok {
		return
	}
	u, leader := w.User(), s.leader.User()
	if u == nil || leader == nil || u.Character.RoomId != s.fromRoom || leader.Character.RoomId != s.toRoom {
		delete(catchUps, w)
		return
	}
	if l, k, linked := LeaderOf(w); !linked || l != s.leader || (k != KindFollow && k != KindParty) {
		delete(catchUps, w)
		return
	}
	if !canWalk(w, s) {
		return
	}
	delete(catchUps, w)
	sendGoAfterLine(u, leader.Character)
	dispatchStep(Follower{Who: w, Kind: s.kind}, s, true)
}

// sweepCatchUps is the round backstop for states that raise no event
// (standing, stamina, a quest lock lifting). It reads only the records.
func sweepCatchUps() {
	for w := range catchUps {
		tryCatchUp(w)
	}
}

// dropCatchUps removes the record of a mover who moved and every record whose
// leader moved (spec 1.5a "Dropped").
func dropCatchUps(mover Who) {
	delete(catchUps, mover)
	for w, s := range catchUps {
		if s.leader == mover {
			delete(catchUps, w)
		}
	}
}
```

Note `LeaderOf` returns the FIRST kind; a party member who also follows by `follow` reports party, which is still a stepped kind with the same leader, so the check holds. A party member whose `follow` link names someone else than the party leader: `LeaderOf` reports the party leader, which is what the record names for a party step.

- [ ] **Step 4: Wire it.**
  - `step.go` `OnRoomChange`: right after `delete(pending, mover)`, call `dropCatchUps(mover)` (every cause: a flee or teleport of either side drops it).
  - `step.go` `StepRefused(w)`: `if s, ok := pending[w]; ok { delete(pending, w); keepCatchUp(w, s) }`.
  - `step.go` `clearStalePending`: call `keepCatchUp(w, s)` for each record it clears.
  - `listeners.go`: register `events.CombatStateChanged{}` (try `Who{UserId: evt.UserId}` when `!evt.InCombat`) and `events.ConditionsTriggered{}` (try the event's `Who`); `onNewRound` calls `sweepCatchUps()` after `clearStalePending`; `onPlayerDespawn` and `onMobDeath` call `dropCatchUps(w)`; `ResetForTest` empties `catchUps`.
  - `follow.go`: add, beside `sendLostLine` so the narration guard key stays `follow/follow.go|...`:

```go
// sendGoAfterLine tells a follower they are catching up with a leader one
// room away (spec 1.5a). The leader's name is hidden at the follower's sight.
func sendGoAfterLine(u *users.UserRecord, leader *characters.Character) {
	u.SendText(messaging.CategoryRoomExit, messaging.HideNames(
		fmt.Sprintf(`You go after <ansi fg="username">%s</ansi>.`, leader.Name),
		[]string{leader.Name}, readerSight(u)))
}
```

If the narration guard asks for a registry row for it, add one beside the follow rows: `{verdictCorrect, true, false, false, "the follower alone learns they set off after a leader one room away; the leader and the room read the ordinary leave and arrive lines of the step. Read against source for this guard."}`.

- [ ] **Step 5: Unit tests** `internal/follow/catchup_test.go`: `keepCatchUp` keeps nothing for a mob follower, a mob leader, kind charmed, or a follower who can walk; `dropCatchUps` removes both the mover's record and records naming the mover as leader; `ResetForTest` empties the map.

- [ ] **Step 6: Run** `go test ./internal/follow/ ./internal/usercommands/ ./internal/hooks/ ./internal/guards/ -count=1`. Expected: PASS. Prove two can fail: (a) remove `dropCatchUps(mover)` from `OnRoomChange` and see `ALeaderWhoMovesOnDropsTheCatchUp` fail; (b) make `keepCatchUp` ignore `canWalk` and see `AnExitRefusalOnCatchUpPrintsOnce` fail. Revert each exact line; record both in the commit message.

- [ ] **Step 7: Commit** `feat(follow): the one-room catch-up for follow and party`.

---

### Task 4: Guards, help, docs

**Files:** `internal/guards/follow_fork_guard_test.go`, `_datafiles/world/dogmud/templates/help/follow.template`, `_datafiles/world/dogmud/templates/help/party.template`, `internal/templates/help_party_follow_test.go`, `internal/follow/context.md`, `internal/actions/context.md`, `internal/usercommands/context.md`, `docs/PATCH_NOTES.md`

- [ ] **Step 1: Fork guard.** Add `TestFollowFork_MoverRefusalsLiveInOnePredicate`: in comment-stripped non-test code (`shadowGuardWalk`), the literal `questSequenceLock` is read (`GetTempData(`) only in `internal/actions/move_block.go`, and `internal/usercommands/go.go` contains no `IsInCombat()` and no `conditions.NoMovement`; each pattern gets a probe string that matches. Prove it fails by adding `user.Character.IsInCombat()` to go.go, then revert that exact line.
- [ ] **Step 2: Help.** In `follow.template`'s "Left behind" section, after "You go with them again the next time they leave a room you are in.", add (wrapped at 72 visible columns as the file is): `If they stop in the next room, you go after them as soon as you can.` Add the same sentence to `party.template`'s left-behind paragraph. Add `"as soon as you can"` to `TestHelpFollow_CoversTheRulesAndWraps`'s wanted list. No numbers, no dashes.
- [ ] **Step 3: Context and notes.** `internal/follow/context.md`: the catch-up (records, triggers, drops, players only, walks only); `internal/actions/context.md`: `PlayerMoveBlock`, `MoveBlock`, `PlayerMoveBlockText`; `internal/usercommands/context.md`: Go asks `PlayerMoveBlock`. Verify every symbol by grep. `docs/PATCH_NOTES.md` under the 2026-12-15 follow entry:

```
- If you could not go with the leader, because you were fighting or too
  tired, and they stopped in the next room, you now go after them as soon
  as you can walk.
- Being too tired to move, or dead, now says so before any door or exit
  message. If you are fighting, held in place, dead or too tired to move,
  trying to move no longer interrupts your crafting.
```

- [ ] **Step 4: Run** `go test ./internal/guards/ ./internal/templates/ -count=1`, then commit `docs(follow): help, guard and notes for the catch-up`.

---

### Task 5: Gates, review, hands-on

- [ ] **Step 1:** `gofmt -l internal/ modules/` prints nothing; `go build ./...`; `go vet ./...`; `bash tools/lint.sh` reports `0 issues`; `go test ./... -count=1` passes.
- [ ] **Step 2:** Boot check in a detached worktree (`dogmud-shipping`): `Server Ready` once, no panic.
- [ ] **Step 3:** Skeptics CAR on `origin/master..HEAD` with this plan and the spec as rules; verify each finding against source; log the run in `field-feedback.md`.
- [ ] **Step 4:** Push; PR with `--repo pruuk/DOGMud`, "Part of #779".
- [ ] **Step 5: Owner hands-on test** (local test server on private ports, instance saves wiped, characters made with `new`), ordinary player steps:
  1. Ann leads a party with Bo. Bo attacks a creature. While Bo fights, Ann walks one room and waits. When Bo's fight ends, Bo reads "You go after Ann." and arrives.
  2. The same with Cy following Ann by `follow`.
  3. Bo fights; Ann walks two rooms. Bo's fight ends; Bo stays. Ann walks back into Bo's room and on: Bo goes with her.
  4. Ann flees a fight one room while Bo watches (not fighting): Bo stays.
- [ ] **Step 6:** Merge on green after the owner's pass; comment on #779; remove the worktree.

---

## Self-review

- Spec 1.5a coverage: who (players, follow and party; mobs, charmed and shadow excluded until F2, F3), the record (one per follower, replaces, memory only), the triggers (CombatStateChanged, ConditionsTriggered, NewRound sweep over records only), the try (leader still there, silent can-walk, "You go after X.", one dispatch function), an exit-side refusal printed once, the drops (leader moves, follower moves, link ends, leaving the game), never ending a link: Task 3. The silent predicate extracted from Go: Task 1. The owner's 2026-12-15 flee ruling: `OnRoomChange` creates no step for a flee, so no record (Task 3 test). Followers off is F3.
- Spec 4.2's catch-up tests: fight ends (CombatStateChanged try), exhausted on the sweep with no repeated refusal, leader moves on, no sight, exit-side refusal once; plus link-ended, flee, follower moved, mob follower.
- Guesses the implementer checks in place, each named: `NewUserActor` (Task 1 Step 3), the disabled-character fixture (Task 1 Step 1), the busy observer wiring in the engine scene (Task 3 Step 1), the door lock fixture (Task 3 Step 1).
