# Follow unification F3a: shadowing on the follow engine; lost sight ends a player's shadow

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Shadowing moves onto the follow engine. The engine steps a hidden shadower after its quarry with the one step function every other kind uses, and the arrival check (spotted, or the sense roll) runs from the engine's own RoomChange listener. `hooks/RoomChange_ShadowFollow.go` is deleted. A player shadower who cannot see the quarry leave loses the shadow, reads "You lose sight of your quarry. Your shadow ends." and gets the shadow cooldown (answers 3, 9 and 12). A mob shadower is not sight-gated.

**Architecture:** A new `internal/follow/shadow.go` holds the shadow helpers: the one `actions.ShadowTargetOf` read (`shadowTarget`), `shadowsLive` (moved from `kinds.go`), the stale-shadow clear, the lost-sight end, the quiet drop at a refused secret exit, and the arrival check. The kind-shadow branches that choose between them stay in `stepFollower`, the one step function; the two lines go in `follow.go` with every other follow line. `steppedKinds` gains `KindShadow`. `stepFollower` stays the one step function; for kind shadow it calls the `shadow.go` helpers in place of the lost line, the menu break-off and the kept link. `OnRoomChange` becomes `stepAfter(evt)` (today's body) and then `shadowArrival(evt)`, so the arrival check runs on every move as the hook's did.

**Tech Stack:** Go, the GoMud event queue, testify.

**Spec:** `docs/superpowers/specs/2026-12-14-follow-unification-design.md`: 1.1 (RoomChange row), 1.3 steps 1, 5, 6, 7 and 8, 1.4 (shadow row), 1.6 ("Shadowers stay"; the flee paragraph), 1.7 (shadow row), 3 item 4, 4.1 rows for `TestOneShadowFollowSite`, `TestShadowTargetReadersArePinned` and the eight shadow tests, 4.2 F3 ("Answer 3", "Answer 12", "Handoff", the menu case), 5 "F3". Plan F3 is split in three (owner, 2026-12-16, "Three plans"): F3a (this: shadowing on the engine, answer 3), F3b (the Followers setting for party, `follow`, companions and charmed helpers), F3c (the sensed record; Followers off shakes off a sensed shadower; and the one-room catch-up for a shadower its quarry has not sensed, spec 1.5a, with its silent step and its drop when sensed, since "unsensed" needs the sensed record; and the forced sense-roll test seam, spec 4.2 F3). Nothing of F3b or F3c is here: no `FollowersOff`, no `FollowersAreOff`, no sensed record, no `set followers`, no shadower catch-up (`mayCatchUp` keeps no shadow case; its comment "F3 adds unsensed shadowers" becomes "F3c adds ...").

**Worktree:** `C:\Users\Calabe Davis\workspace\worktrees\DOGMud-follow-f3a`, branch `feature/follow-f3a`, from `origin/master` at Task 1. Remove it once the PR merges.

**Owner hands-on test:** an open question for the owner (see "Hands-on test" at the end). Shadowing needs Skullduggery rank 3 (`usercommands/skill.skullduggery.shadow.go:27-33`); a new character has none, and the only +3 item found so far sits in Thornwall's "The Stash" (room 509, behind a lock), whose route for a new character is unproven.

---

## Facts verified against source (2026-12-16, master `371775627`)

| # | Fact | Source |
|---|---|---|
| S1 | The shadow hook runs two passes on every RoomChange. Follow pass: when `actions.FollowExitTo` finds an exit (any cause: walk, flee, or a move that happens to have an exit), every player and mob in the old room whose shadow names the mover is handled: stale (target set, condition 87 gone) is `ClearShadow`ed and stays; not hidden stays (shadow kept); a mob that `NPCMayFollowThrough` refuses is `DropShadow`ed quietly; a player learns a secret exit; then `Command(exitName)`, no flags, no sight check, no menu break-off. Arrival pass: the mover's own live shadow on a quarry now in its room: not hidden is `EndShadow(shadower, shadowSpottedLine)`, hidden rolls `ShadowSenseRoll` | `hooks/RoomChange_ShadowFollow.go:45-200` |
| S2 | `shadowSpottedLine = "You've been spotted. Your shadow ends."` is unexported in `hooks` | `hooks/RoomChange_ShadowFollow.go:20` |
| S3 | Registration: `hooks.go:50` registers `RoomChangeShadowFollow`; `follow.RegisterListeners()` is called at `:53`, so the engine's RoomChange listener already sits in the next slot | `hooks/hooks.go:50-53` |
| S4 | `kindOf` lists a hidden live shadower first as `KindShadow` (`shadowsLive`, `kinds.go:117-122`); `LeaderOf` reads `ShadowTargetOf` a second time (`:163`). `steppedKinds` omits shadow (`step.go:15`), so today the engine lists a shadower and steps it no other way | `follow/kinds.go:80-122, 157-165`; `follow/step.go:15` |
| S5 | `OnRoomChange` returns early on a player's non-walk move (after `carryCompanions`), on any non-walk move, when the mover is gone, and when no exit is found; only cause walk lists `FollowersOf`; cause flee lists `fleeFollowers` (companions of a player mover only) | `follow/step.go:22-121` |
| S6 | `stepFollower`, player branch: `DepartureSight == SightNone` sends `sendLostLine` and returns; else `BreakOffMenuToFollow`, `LearnSecretExitFollowing`, `dispatchStep`. Mob branch: `staysToFight` (kind charmed only), `NPCMayFollowThrough` refusal returns (link kept), `WanderCount++` for kind follow, `Path.Clear()` when tracking, `dispatchStep` | `follow/step.go:126-163` |
| S7 | `dispatchStep` records `pending[f.Who]` and sends a player `CommandFlagged(exit, CmdFollowStep)` (`CmdPartyStep` added for kind party); a mob `Command(exit)` | `follow/step.go:171-188` |
| S8 | `CmdFollowStep` changes two things in a player's command: Go calls `follow.StepRefused` when the step does not move, and the light notice is skipped | `usercommands/go.go:93-100`; `usercommands/usercommands.go:354` |
| S9 | A step refused or never run goes to `keepCatchUp`; `mayCatchUp` is true only for kinds follow, party (players) and charmed (mobs), so a shadower gets no catch-up record | `follow/catchup.go:18-67`; `follow/step.go:193-210` |
| S10 | `actions.EndShadow(actor, reason)`: `ClearShadow`, the cooldown (`Balance.ShadowCooldown` rounds), then the reason line to a player. `DropShadow(c)`: clears target and discards condition 87, no line, no cooldown. `ClearShadow(c)`: target and condition, no line, no cooldown | `actions/shadow.go:218-257` |
| S11 | Shadow guard: `TestOneShadowFollowSite` pins `internal/hooks/RoomChange_ShadowFollow.go` as the one file that reads `ShadowTargetOf(` and queues `.Command(` (one of each); `shadowTargetReaders` lists the hook and `internal/follow/kinds.go`; `TestDeletedShadowForksStayDeleted` has a name pattern with probes. `shadowGuardWalk` scans comment-free production code under `internal/` and `modules/` | `guards/shadow_follow_guard_test.go:17, 117-199` |
| S12 | The contest guard's `legacyLiteralFiles` lists `internal/hooks/RoomChange_ShadowFollow.go` | `combat/contest_site_guard_test.go:371` |
| S13 | Shadow tests in `internal/hooks`: `RoomChange_ShadowFollow_test.go` (`newShadowScene` fixture, `TestRoomChangeShadowFollow_FollowPass` (8 cases x 2 movers x 2 shadowers), `_ArrivalSpottedEndsTheShadow`, `_ArrivalReadsHiddenLiveNotEventUnseen`, `_ArrivalHiddenRollsTheSense` (200 arrivals), `_ArrivalNeedsTheQuarryAndALiveShadow`, `TestRoomChangeShadowFollowIsRegistered`); `RoomChange_ShadowFollow_secret_test.go` (`_SecretExit`, `_TakesTheQuarrysExit`); `follow_engine_shadow_test.go` (`TestFollowEngine_InterimShadowIsSteppedOnce`, which calls both the engine and the hook). The scene's five rooms set no light; its events set no `Cause` | `hooks/RoomChange_ShadowFollow_test.go:57-427`; `hooks/RoomChange_ShadowFollow_secret_test.go`; `hooks/follow_engine_shadow_test.go` |
| S14 | A pitch-dark test room: seed biome "default" with `SkyLight: rooms.SkyLightPtr(0.0)` and set `room.SkyLight, room.Lamp = rooms.SkyLightPtr(0), rooms.LampPtr(0)`; a lit one: `Lamp: rooms.LampPtr(60)` | `follow/follow_sight_test.go:54-67`; `hooks/companion_follow_test.go:485-488` |
| S15 | A menu is opened in a test with `u.OpenMenu(menu.Menu{Entries: []menu.Entry{{Id: "a", Label: "A"}}}, menu.Session{})` and read with `u.HasOpenMenu()` | `actions/menu_follow_test.go:57-64, 85` |
| S16 | Text that names the hook: comments `actions/shadow.go:53, 179`, `usercommands/skill.skullduggery.shadow.go:19`, `hooks/MobIdle_HandleIdleMobs.go:372`; docs `internal/actions/context.md:488, 2006, 2614`, `internal/hooks/context.md:2287-2313`, `internal/usercommands/context.md:898`, `docs/README.md:357, 712`. `internal/hooks/context.md:2765` and `docs/PATCH_NOTES.md:8265` are history and stay | grep `RoomChangeShadowFollow\|RoomChange_ShadowFollow` |
| S17 | Help: "Tail a target between rooms while remaining hidden. You automatically follow when they move." | `_datafiles/world/dogmud/templates/help/shadow.template:3-4` |
| S18 | `Who.User()` and `Who.Mob()` return nil for a zero id | `follow/who.go:18-31` |
| S19 | `follow.ResetForTest()` returns the cleanup that resets the package's maps | `follow/who.go:176` |
| S20 | `follow.go` keeps every follow line ("the narration guard keys them by follow/follow.go"); the messaging guard has no entry for either shadow line (they are passed as `reason`, not a format literal at a send) | `follow/follow.go:20-21`; grep `spotted\|lose sight` in `internal/guards` |
| S21 | `ShadowSenseRoll` reads the arrival room's light (`combat.SightRoom(room)`, the shadower's sight ramp), so lighting the arrival rooms would move the 200-arrival sense test's odds; the departure sight is judged in the old room | `actions/shadow.go:186-191`; `follow/step.go:131` |
| S22 | `FollowersOf` walks players then mobs of a room (`kinds.go:39-56`), the scan `clearStaleShadows` needs too | `follow/kinds.go:34-58` |

**What a player sees change (all ruled in the spec):**
- A player shadower who cannot see the quarry leave loses the shadow, with the line and the cooldown (answers 3, 9, 12). Today it follows.
- A shadower stays when the quarry flees or is moved without walking, even into a room next door (spec 1.3 step 1, 1.6: "shadowers stay ... every link is kept"). Today the hook stepped it on any move that had an exit.
- A player shadower's step skips the light notice, as every player kind's step does (spec 1.3 step 8).

---

## Decisions taken without asking

| Decision | Why | If wrong |
|---|---|---|
| The shadow tests stay in `internal/hooks`, renamed to `follow_shadow_test.go` and `follow_shadow_secret_test.go`, driving `follow.OnRoomChange` | A rename keeps their history and the fixture as it is, beside the other engine tests that live in `hooks` (companion, interim); the fixture uses only seeding helpers, so `internal/follow` could host it, at the cost of a package move. `go test ./internal/follow/` alone does not run them; every task here runs both packages | Move them to `internal/follow` |
| The unsensed shadower's one-room catch-up (spec 1.5a) and the forced sense seam (4.2) go to F3c | Both turn on "sensed", which the F3c record defines; a catch-up now would have to be undone or patched for the sensed drop | Build the catch-up here with every shadower unsensed |
| `OnRoomChange` is split into `stepAfter(evt)` (today's body) then `shadowArrival(evt)` | The arrival check must run on every move (spec 1.7, V28), and today's body returns early on most of them; the hook ran its follow pass before its arrival pass | A deferred call, or a second listener |
| The stale-shadow clear runs when a walk or flee found an exit; a cause-other move with an exit (an arrest into the next cell) no longer clears one | A stale shadow moves nothing and the arrival check ignores it; the next walk out of that room clears it | Run it on every move with an exit, which needs the exit lookup before the non-walk return |
| The shadow-only branches are helpers in `shadow.go` called from `stepFollower` | Spec 1.7 puts the step and the checks in one file, and 1.3 keeps one step function (answer 5 "use the same code") | Inline them in `step.go` |
| `ShadowSpottedLine` (moved from `hooks`) and `ShadowLostSightLine` (new) are exported constants in `follow.go`, beside `PartyLostLine` | Tests check the exact words; `follow.go` holds every follow line (S20) | Unexported, tests copy the text |
| The registration test is replaced by the guard: the deleted-names pattern gains `RoomChangeShadowFollow` | `TestFollowFork_HooksRegistersTheEngine` already pins the engine's registration | Keep a hooks.go text test |

---

## File structure

- Create `internal/follow/shadow.go`: `shadowTarget`, `shadowsLive` (moved), `clearStaleShadows`, `loseShadowToSight`, `dropShadowAtExit`, `shadowArrival`, `actorIn`.
- Modify `internal/follow/follow.go` (`ShadowSpottedLine`, `ShadowLostSightLine`), `internal/follow/kinds.go` (remove `shadowsLive`; new `occupants`; `LeaderOf` reads through `shadowTarget`), `internal/follow/step.go` (`steppedKinds`, `OnRoomChange` split, `stepFollower` branches, stale clear), `internal/follow/catchup.go` (comment only).
- Delete `internal/hooks/RoomChange_ShadowFollow.go`; modify `internal/hooks/hooks.go`.
- Rename tests: `internal/hooks/RoomChange_ShadowFollow_test.go` to `internal/hooks/follow_shadow_test.go`, `internal/hooks/RoomChange_ShadowFollow_secret_test.go` to `internal/hooks/follow_shadow_secret_test.go`; rewrite `internal/hooks/follow_engine_shadow_test.go`.
- Guards: `internal/guards/shadow_follow_guard_test.go`, `internal/combat/contest_site_guard_test.go`.
- Docs (Task 4).

---

## Task 1: The engine steps shadowers and runs the arrival check; the hook goes

**Files:** Create `internal/follow/shadow.go`. Modify `internal/follow/kinds.go`, `internal/follow/step.go`, `internal/hooks/hooks.go`. Delete `internal/hooks/RoomChange_ShadowFollow.go`. `git mv` the two hook test files (names above) and edit them; rewrite `internal/hooks/follow_engine_shadow_test.go`.

- [ ] **Step 0: The two lines, so the ported tests compile before the behaviour exists**

In `internal/follow/follow.go`, beside `PartyLostLine`, add:

```go
// ShadowSpottedLine is what a shadower reads when it arrives in its quarry's
// room no longer hidden.
const ShadowSpottedLine = "You've been spotted. Your shadow ends."

// ShadowLostSightLine is what a player shadower reads when it cannot see its
// quarry leave (answer 3; the words approved with answer 9).
const ShadowLostSightLine = "You lose sight of your quarry. Your shadow ends."
```

- [ ] **Step 1: Port the tests to the engine (they must fail first)**

`git mv internal/hooks/RoomChange_ShadowFollow_test.go internal/hooks/follow_shadow_test.go` and `git mv internal/hooks/RoomChange_ShadowFollow_secret_test.go internal/hooks/follow_shadow_secret_test.go`. Then, in `follow_shadow_test.go`:

1. Add the `internal/follow` import. `newShadowScene`: add `t.Cleanup(follow.ResetForTest())` first, and give `shadowRoomA` only `Lamp: rooms.LampPtr(60)` (S14), so a player shadower sees its quarry go. Leave the other four rooms as they are: the sense roll reads the arrival room's light (S21), and the 200-arrival test's odds must not move.
2. Add beside `moveEvent`:

```go
// walkEvent is moveEvent with cause walk: the engine steps followers after a
// walk only (spec 1.3 step 1).
func walkEvent(k shadowKind, quarry bool, from, to int) events.RoomChange {
	evt := moveEvent(k, quarry, from, to)
	evt.Cause = events.CauseWalk
	return evt
}
```

3. Rename every `TestRoomChangeShadowFollow_X` to `TestFollowShadow_X` (both files). In `_FollowPass` call `follow.OnRoomChange(walkEvent(mover, true, shadowRoomA, tc.toRoomId))`. In the four arrival tests, run each case twice, with `moveEvent(...)` (cause other) and with `walkEvent(...)` (cause walk, the shadower's own step landing), through `follow.OnRoomChange`: the arrival check runs on every move. Wrap each test body in `for _, walk := range []bool{false, true}` with the subtest name carrying `walk=%v`, and pick the event by `walk`. In both secret tests call `follow.OnRoomChange(walkEvent(...))`. Replace `shadowSpottedLine` with `follow.ShadowSpottedLine`.
4. Delete `TestRoomChangeShadowFollowIsRegistered` (the guard covers it, decisions table) and the now unused `os` import.

Rewrite `internal/hooks/follow_engine_shadow_test.go`'s test as the handoff test (spec 4.2 "Handoff"):

```go
// Spec 4.2 F3 "Handoff": a hidden shadower that is also a party member is
// stepped exactly once, by the engine alone, as kind shadow; a revealed one is
// stepped once as a party member (spec 1.1). One subtest per case: a party is
// global state.
func TestFollowShadow_AShadowingPartyMemberIsSteppedOnceByTheEngine(t *testing.T) {
	for _, hidden := range []bool{true, false} {
		t.Run(fmt.Sprintf("hidden=%v", hidden), func(t *testing.T) {
			s := newShadowScene(t)
			roomA := rooms.LoadRoom(shadowRoomA)
			s.place(shadowPlayer, true, roomA)
			s.place(shadowPlayer, false, roomA)
			p := parties.New(shadowQuarryUser)
			require.True(t, p.InvitePlayer(shadowSlyUser))
			require.True(t, p.AcceptInvite(shadowSlyUser))
			t.Cleanup(p.Disband)
			s.shadowTarget(s.sly(shadowPlayer), shadowPlayer, false, true, hidden)

			follow.OnRoomChange(walkEvent(shadowPlayer, true, shadowRoomA, shadowRoomB))

			require.Equal(t, []string{"north"}, s.queued(shadowPlayer), "hidden=%v: one step, from the engine", hidden)
		})
	}
}
```

(`newShadowScene` now resets the follow package, so the old `t.Cleanup(follow.ResetForTest())` line goes; drop the unused `events` import if the compiler says so.)

- [ ] **Step 2: Run them and see them fail**

Run: `go test ./internal/hooks/ -run 'TestFollowShadow_' -count=1`
Expected: FAIL, compiled (Step 0 declared the lines). `_FollowPass` queues nothing for the follow cases (the engine does not step kind shadow, and the hook is no longer called); the arrival tests fail (the engine runs no arrival check); the handoff test's hidden case gets no step. Read the failure lines and confirm those are the reasons; a compile error is not a red step.

- [ ] **Step 3: Create `internal/follow/shadow.go`**

```go
package follow

// shadow.go: the helpers for kind shadow on the engine (spec 1.7). The one
// ShadowTargetOf read in the engine, the stale clear, the lost-sight end
// (answer 3), the quiet drop at a refused secret exit, and the arrival check
// (spotted or the sense roll). stepFollower, the one step function, chooses
// among them for a shadower; the lines live in follow.go. Shadow state itself
// stays in internal/actions (V31); this file only calls it. It queues no
// command: a shadower's step goes through dispatchStep.

import (
	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// shadowTarget is c's quarry and whether the shadow is live (condition 87
// held). The engine's one ShadowTargetOf read (the shadow guard pins it).
func shadowTarget(c *characters.Character) (quarry Who, live bool) {
	if c == nil {
		return Who{}, false
	}
	uid, mid := actions.ShadowTargetOf(c)
	return Who{UserId: uid, MobInstanceId: mid}, c.HasCondition(actions.ShadowingConditionId)
}

// shadowsLive: c holds a live shadow on leader and is hidden, which lists c as
// kind shadow. A revealed shadower falls through to its other kinds (spec 1.1).
func shadowsLive(c *characters.Character, leader Who) bool {
	q, live := shadowTarget(c)
	return live && q != (Who{}) && q == leader && c.IsHidden()
}

// clearStaleShadows clears every shadow in room that names mover but whose
// condition is gone (actions.ClearShadow: no line, no cooldown), as the hook
// did when its quarry left by an exit.
func clearStaleShadows(mover Who, room *rooms.Room) {
	for _, w := range occupants(room) {
		if w == mover {
			continue
		}
		c := w.Character()
		if q, live := shadowTarget(c); q == mover && !live {
			actions.ClearShadow(c)
		}
	}
}

// loseShadowToSight ends a player shadower's shadow when it cannot see its
// quarry leave (answer 3): the cooldown (answer 12), then ShadowLostSightLine.
// The quarry reads nothing.
func loseShadowToSight(u *users.UserRecord, room *rooms.Room) {
	actions.EndShadow(actions.NewUserActorInRoom(u, room), ShadowLostSightLine)
}

// dropShadowAtExit ends a mob shadower's shadow at a secret exit it may not
// take: quietly, no line and no cooldown, so nothing hints at the exit (#781).
func dropShadowAtExit(c *characters.Character) {
	actions.DropShadow(c)
}

// shadowArrival is the arrival check on every move (V28): when the mover holds
// a live shadow on a quarry now in the room it entered, a mover no longer
// hidden is spotted (EndShadow, ShadowSpottedLine and the cooldown); a hidden
// one makes the quarry roll the sense (actions.ShadowSenseRoll). IsHidden is
// read live: entry detection has run by the time a RoomChange is dispatched,
// and evt.Unseen was stamped before it.
func shadowArrival(evt events.RoomChange) {
	dest := rooms.LoadRoom(evt.ToRoomId)
	if dest == nil {
		return
	}
	shadower := actorIn(Who{UserId: evt.UserId, MobInstanceId: evt.MobInstanceId}, dest)
	if shadower == nil {
		return
	}
	q, live := shadowTarget(shadower.GetCharacter())
	if !live {
		return
	}
	target := actorIn(q, dest)
	if target == nil || target.GetCharacter().RoomId != evt.ToRoomId {
		return
	}
	if !shadower.GetCharacter().IsHidden() {
		actions.EndShadow(shadower, ShadowSpottedLine)
		return
	}
	actions.ShadowSenseRoll(shadower, target, dest)
}

// actorIn is w as an actions.Actor in room, or nil.
func actorIn(w Who, room *rooms.Room) actions.Actor {
	if u := w.User(); u != nil {
		return actions.NewUserActorInRoom(u, room)
	}
	if m := w.Mob(); m != nil {
		return actions.NewMobActorInRoom(m, room)
	}
	return nil
}
```

Check before trusting it: `actions.Actor`, `NewUserActorInRoom`, `NewMobActorInRoom`, `GetCharacter` and `RoomId` on a mob's `Character` exist as the hook used them (`RoomChange_ShadowFollow.go:144-178`).

- [ ] **Step 4: `kinds.go`**

Delete `shadowsLive` (`kinds.go:114-122`, now in `shadow.go`). Extract the room scan `FollowersOf` does (S22) into one helper both it and `clearStaleShadows` use, and rewrite `FollowersOf`'s two loops as one loop over it:

```go
// occupants is everyone in room, players then mobs (nil for no room).
func occupants(room *rooms.Room) []Who {
	if room == nil {
		return nil
	}
	var out []Who
	for _, uid := range room.GetPlayers(rooms.FindAll) {
		out = append(out, Who{UserId: uid})
	}
	for _, mid := range room.GetMobs(rooms.FindAll) {
		out = append(out, Who{MobInstanceId: mid})
	}
	return out
}
```

`FollowersOf` keeps its order (players, then mobs) and its result. In `LeaderOf` replace the `actions.ShadowTargetOf` line (`:163-165`) with:

```go
	if q, _ := shadowTarget(c); q != (Who{}) && shadowsLive(c, q) {
		return q, KindShadow, true
	}
```

Remove the `actions` and `characters` imports if nothing else in the file uses them (the compiler says).

- [ ] **Step 5: `step.go`**

1. `steppedKinds` (`:13-15`): add `KindShadow: true`; comment: "F4 adds npc-party."
2. Split `OnRoomChange`:

```go
// OnRoomChange is the engine's RoomChange listener: the step rule (spec 1.3),
// then the mover's own shadow check on arrival, on every move (spec 1.7, V28).
func OnRoomChange(e events.Event) events.ListenerReturn {
	evt, ok := e.(events.RoomChange)
	if !ok {
		return events.Continue
	}
	stepAfter(evt)
	shadowArrival(evt)
	return events.Continue
}
```

Today's body becomes `func stepAfter(evt events.RoomChange)` with its doc comment (the current `OnRoomChange` comment), its `return events.Continue` lines turned into bare `return`, and the type assertion gone.
3. In `stepAfter`, right after the `if exitName == `` { ... }` block (an exit was found, cause walk or flee), add:

```go
	// A stale shadow on the mover (condition gone) is cleared when its quarry
	// leaves by an exit, as the shadow hook did (decisions table).
	clearStaleShadows(mover, fromRoom)
```

4. `stepFollower`, player branch, replace the sight block and the break-off line with:

```go
		if fromRoom.DepartureSight(u.Character, leaderChar) == messaging.SightNone {
			if f.Kind == KindShadow {
				loseShadowToSight(u, fromRoom) // answer 3: a shadow ends on lost sight
				return
			}
			sendLostLine(u, f.Kind, leaderChar, leader.MobInstanceId > 0)
			return
		}
		// Never for a shadower: the break-off lines would name a hidden
		// shadower to its quarry and the room (spec 1.3 step 6).
		if f.Kind != KindShadow {
			actions.BreakOffMenuToFollow(u, leaderChar, leader.UserId, fromRoom)
		}
```

5. Mob branch, the `NPCMayFollowThrough` refusal:

```go
		if !actions.NPCMayFollowThrough(&m.Character, fromRoom, exitName, leader.UserId) {
			if f.Kind == KindShadow {
				dropShadowAtExit(&m.Character) // a shadow drops quietly (spec 1.3 step 7)
			}
			return // stays; any other link is kept (spec 1.3 step 7)
		}
```

6. Update the `stepFollower` doc comment's kind list to include a shadower.
7. `catchup.go:16-17`, `mayCatchUp`'s comment: "F3 adds unsensed shadowers" becomes "F3c adds unsensed shadowers"; no code change.

- [ ] **Step 6: Delete the hook**

`git rm internal/hooks/RoomChange_ShadowFollow.go`. In `internal/hooks/hooks.go` delete line 50 (`events.RegisterListener(events.RoomChange{}, RoomChangeShadowFollow)`) and change the comment above `follow.RegisterListeners()` to: `// The follow engine (internal/follow): RoomChange (steps, and the shadow arrival check, in the slot the shadow hook held), PlayerDespawn, MobDeath, MobIdle (first) and NewRound.`

- [ ] **Step 7: Build and run**

Run: `go build ./... && go test ./internal/hooks/ -run 'TestFollowShadow_|TestFollowEngine_' -count=1 && go test ./internal/follow/ -count=1`
Expected: PASS. If a player-shadower follow case fails on sight, the scene's rooms are not lit (S14).

- [ ] **Step 8: Mutation proofs (each a temporary Edit, run, revert by Edit)**

| Remove | Run | Must fail |
|---|---|---|
| `KindShadow: true` in `steppedKinds` | `-run TestFollowShadow_FollowPass` | the follow cases queue nothing |
| the `shadowArrival(evt)` call | `-run TestFollowShadow_Arrival` | spotted, Unseen and sense tests |
| wrap the call as `if evt.Cause != events.CauseWalk { shadowArrival(evt) }` | `-run TestFollowShadow_Arrival` | the `walk=true` subtests |
| the `clearStaleShadows` call | `-run TestFollowShadow_FollowPass` | "stale ... is cleared" |
| the `dropShadowAtExit` call | `-run TestFollowShadow_SecretExit` | "the shadow ended" |

- [ ] **Step 9: Commit**

```bash
git add internal/follow/follow.go internal/follow/catchup.go internal/follow/shadow.go internal/follow/kinds.go internal/follow/step.go internal/hooks/hooks.go internal/hooks/RoomChange_ShadowFollow.go internal/hooks/RoomChange_ShadowFollow_test.go internal/hooks/RoomChange_ShadowFollow_secret_test.go internal/hooks/follow_shadow_test.go internal/hooks/follow_shadow_secret_test.go internal/hooks/follow_engine_shadow_test.go
git commit  # message: refactor(follow): the engine steps shadowers and checks their arrival; the shadow hook goes
```

(The guards fail until Task 3; run only the packages above in this task.)

---

## Task 2: Lost sight, the menu, and moves that are not walks

**Files:** Modify `internal/hooks/follow_shadow_test.go`.

- [ ] **Step 1: Write the tests**

Add a dark-room helper beside `newShadowScene`, from `follow/follow_sight_test.go:54-67`:

```go
// darkenShadowRoomA makes shadowRoomA pitch dark, so a player there cannot see
// anyone leave (S14).
func darkenShadowRoomA(t *testing.T) {
	t.Helper()
	t.Cleanup(rooms.SeedBiomesForTest(map[string]*rooms.BiomeInfo{
		"default": {BiomeId: "default", Name: "Default", Symbol: ".", MovementCost: 1.0, SkyLight: rooms.SkyLightPtr(0.0)},
	}))
	a := rooms.LoadRoom(shadowRoomA)
	a.Biome = "default"
	a.SkyLight, a.Lamp = rooms.SkyLightPtr(0), rooms.LampPtr(0)
	require.Equal(t, 0, a.LightLevel(), "fixture: room A is pitch dark")
}
```

Check `rooms.SeedBiomesForTest`'s exact signature against `follow_sight_test.go:58` before use.

```go
// Answer 3 and answer 12: a player shadower who cannot see its quarry leave
// loses the shadow, with the line and the cooldown; the quarry reads nothing.
func TestFollowShadow_APlayerShadowerThatCannotSeeTheQuarryGoLosesTheShadow(t *testing.T) {
	for _, quarry := range shadowKinds {
		t.Run(string(quarry)+" quarry", func(t *testing.T) {
			s := newShadowScene(t)
			darkenShadowRoomA(t)
			s.place(quarry, true, s.roomB)
			s.place(shadowPlayer, false, rooms.LoadRoom(shadowRoomA))
			c := s.sly(shadowPlayer)
			s.shadowTarget(c, quarry, false, true, true)
			events.DrainQueuedMessagesForTest(shadowSlyUser)
			events.DrainQueuedMessagesForTest(shadowQuarryUser)

			follow.OnRoomChange(walkEvent(quarry, true, shadowRoomA, shadowRoomB))

			require.Empty(t, s.queued(shadowPlayer), "no step")
			require.True(t, shadowEnded(c), "the shadow ended")
			require.Positive(t, shadowCooldown(c), "answer 12: the cooldown")
			lost := 0
			for _, msg := range events.DrainQueuedMessagesForTest(shadowSlyUser) {
				if strings.Contains(msg, follow.ShadowLostSightLine) {
					lost++
				}
			}
			require.Equal(t, 1, lost, "the line once")
			require.Empty(t, events.DrainQueuedMessagesForTest(shadowQuarryUser), "the quarry reads nothing")
		})
	}
}

// Answer 3 is about a player shadower; a mob shadower is not sight-gated, as
// mob followers are not (spec decisions table).
func TestFollowShadow_AMobShadowerInTheDarkStillSteps(t *testing.T) {
	s := newShadowScene(t)
	darkenShadowRoomA(t)
	s.place(shadowPlayer, true, s.roomB)
	s.place(shadowMob, false, rooms.LoadRoom(shadowRoomA))
	c := s.sly(shadowMob)
	s.shadowTarget(c, shadowPlayer, false, true, true)

	follow.OnRoomChange(walkEvent(shadowPlayer, true, shadowRoomA, shadowRoomB))

	require.Equal(t, []string{"north"}, s.queued(shadowMob))
	require.False(t, shadowEnded(c))
}

// Spec 4.2 F3: a party member shadowing the leader with a menu open steps with
// no break-off; the menu stays open (spec 1.3 step 6).
func TestFollowShadow_AShadowingPartyMemberWithAMenuOpenIsNotBrokenOff(t *testing.T) {
	s := newShadowScene(t)
	roomA := rooms.LoadRoom(shadowRoomA)
	s.place(shadowPlayer, true, s.roomB)
	s.place(shadowPlayer, false, roomA)
	p := parties.New(shadowQuarryUser)
	require.True(t, p.InvitePlayer(shadowSlyUser))
	require.True(t, p.AcceptInvite(shadowSlyUser))
	t.Cleanup(p.Disband)
	s.shadowTarget(s.sly(shadowPlayer), shadowPlayer, false, true, true)
	_, ok := s.slyUser.OpenMenu(menu.Menu{Entries: []menu.Entry{{Id: "a", Label: "A"}}}, menu.Session{})
	require.True(t, ok, "fixture: a menu is open")

	follow.OnRoomChange(walkEvent(shadowPlayer, true, shadowRoomA, shadowRoomB))

	require.Equal(t, []string{"north"}, s.queued(shadowPlayer))
	require.True(t, s.slyUser.HasOpenMenu(), "no break-off for a shadower")
}

// Spec 1.3 step 1 and 1.6: a shadower steps after a walk only. A flee or a
// move that is not a walk leaves it where it is, shadow kept, no cooldown.
func TestFollowShadow_AFleeOrAMoveThatIsNotAWalkStepsNoShadower(t *testing.T) {
	for _, cause := range []events.MoveCause{events.CauseFlee, events.CauseOther} {
		for _, mover := range shadowKinds {
			for _, shadower := range shadowKinds {
				t.Run(fmt.Sprintf("cause %v, %s mover, %s shadower", cause, mover, shadower), func(t *testing.T) {
					s := newShadowScene(t)
					s.place(mover, true, s.roomB)
					s.place(shadower, false, rooms.LoadRoom(shadowRoomA))
					c := s.sly(shadower)
					s.shadowTarget(c, mover, false, true, true)
					evt := moveEvent(mover, true, shadowRoomA, shadowRoomB)
					evt.Cause = cause

					follow.OnRoomChange(evt)

					require.Empty(t, s.queued(shadower), "no step")
					require.False(t, shadowEnded(c), "the shadow is kept")
					require.Zero(t, shadowCooldown(c))
				})
			}
		}
	}
}

// Decisions table: a stale shadow on the mover (condition gone) is cleared
// when a walk or a flee leaves by an exit, and kept by a move that is not a
// walk. A player mover, so the flee reaches the exit lookup.
func TestFollowShadow_AStaleShadowIsClearedByAWalkOrAFleeOnly(t *testing.T) {
	for _, tc := range []struct {
		cause   events.MoveCause
		cleared bool
	}{{events.CauseWalk, true}, {events.CauseFlee, true}, {events.CauseOther, false}} {
		for _, shadower := range shadowKinds {
			t.Run(fmt.Sprintf("cause %v, %s shadower", tc.cause, shadower), func(t *testing.T) {
				s := newShadowScene(t)
				s.place(shadowPlayer, true, s.roomB)
				s.place(shadower, false, rooms.LoadRoom(shadowRoomA))
				c := s.sly(shadower)
				s.shadowTarget(c, shadowPlayer, false, false, true) // stale: no condition 87
				evt := moveEvent(shadowPlayer, true, shadowRoomA, shadowRoomB)
				evt.Cause = tc.cause

				follow.OnRoomChange(evt)

				userId, _ := actions.ShadowTargetOf(c)
				require.Equal(t, tc.cleared, userId == 0, "cleared")
				require.Empty(t, s.queued(shadower), "a stale shadower never steps")
			})
		}
	}
}
```

Check the cause type's name (`events.MoveCause` or whatever `events.CauseWalk` is declared as) in `internal/events` before writing the loop, and the `menu` import path from `actions/menu_follow_test.go`.

- [ ] **Step 2: Run**

Run: `go test ./internal/hooks/ -run 'TestFollowShadow_' -count=1`
Expected: PASS (Task 1 built the behaviour; these pin it).

- [ ] **Step 3: Mutation proofs (temporary Edit, run, revert by Edit)**

| Remove | Must fail |
|---|---|
| the `if f.Kind == KindShadow { loseShadowToSight ...; return }` block (a shadower then reads the lost line and keeps the shadow) | `_APlayerShadowerThatCannotSeeTheQuarryGoLosesTheShadow` |
| the `if f.Kind != KindShadow` guard around `BreakOffMenuToFollow` | `_AShadowingPartyMemberWithAMenuOpenIsNotBrokenOff` |
| make `stepAfter` list `FollowersOf` for cause flee too (temporarily) | `_AFleeOrAMoveThatIsNotAWalkStepsNoShadower` |
| change `loseShadowToSight` to `actions.DropShadow(u.Character)` | the cooldown assertion |
| move the `clearStaleShadows` call inside the cause-walk branch | `_AStaleShadowIsClearedByAWalkOrAFleeOnly`, the flee case |

- [ ] **Step 4: Commit**

```bash
git add internal/hooks/follow_shadow_test.go
git commit  # message: test(follow): a player shadower loses the shadow on lost sight; no break-off; walks only
```

---

## Task 3: Guards

**Files:** Modify `internal/guards/shadow_follow_guard_test.go`, `internal/combat/contest_site_guard_test.go`.

- [ ] **Step 1: `TestOneShadowFollowSite`**

The site becomes `internal/follow/shadow.go`: exactly one `ShadowTargetOf(` and no `.Command(` (spec 4.1: it "issues no command of its own"). Any other production file that reads a shadow target and queues a command still fails. Rewrite the body:

```go
func TestOneShadowFollowSite(t *testing.T) {
	const site = "internal/follow/shadow.go"
	target := regexp.MustCompile(`ShadowTargetOf\(`)
	command := regexp.MustCompile(`\.Command(Flagged)?\(`) // a player step is CommandFlagged (step.go:178)
	seen := false
	shadowGuardWalk(t, func(rel, code string) {
		if rel == site {
			seen = true
			if n := len(target.FindAllString(code, -1)); n != 1 {
				t.Errorf("%s calls ShadowTargetOf %d times, want 1 (shadowTarget)", site, n)
			}
			if command.MatchString(code) {
				t.Errorf("%s queues a command; a shadower's step goes through dispatchStep", site)
			}
			return
		}
		if target.MatchString(code) && command.MatchString(code) {
			t.Errorf("%s reads a shadow target and queues a command; shadow following lives in the follow engine", rel)
		}
	})
	if !seen {
		t.Fatalf("%s is gone: the engine's shadow file must exist", site)
	}
	if !target.MatchString("actions.ShadowTargetOf(c)") || !command.MatchString("m.Command(exitName)") || !command.MatchString("u.CommandFlagged(exitName, flags)") {
		t.Fatal("probe: the patterns cannot match")
	}
}
```

Update the test's comment and the file comment at `:17` to name the engine.

- [ ] **Step 2: `shadowTargetReaders`**

Remove the `internal/hooks/RoomChange_ShadowFollow.go` and `internal/follow/kinds.go` entries; add `"internal/follow/shadow.go": "the engine's one shadow read (kind shadow, the stale clear, the arrival check)"`. Update the error text that names the hook.

- [ ] **Step 3: `TestDeletedShadowForksStayDeleted`**

Add `|\bRoomChangeShadowFollow\b|\bshadowFollowPass\b|\bshadowArrivalPass\b` to the pattern and `"RoomChangeShadowFollow)", "shadowFollowPass(evt)", "shadowArrivalPass(evt)"` to the probes; the message names plan F3a for these three.

- [ ] **Step 4: Contest guard**

In `legacyLiteralFiles` (`contest_site_guard_test.go:371`) replace `"internal/hooks/RoomChange_ShadowFollow.go"` with `"internal/follow/shadow.go"`.

- [ ] **Step 5: Run and prove**

Run: `go test ./internal/guards/ ./internal/combat/ -count=1`
Expected: PASS. Proofs (temporary Edit, revert by Edit): a second `actions.ShadowTargetOf(` call in `shadow.go` fails `TestOneShadowFollowSite`; a `ShadowTargetOf(` read added to `kinds.go` fails `TestShadowTargetReadersArePinned`; a function named `RoomChangeShadowFollow` added to any hooks file fails `TestDeletedShadowForksStayDeleted`.

- [ ] **Step 6: Commit**

```bash
git add internal/guards/shadow_follow_guard_test.go internal/combat/contest_site_guard_test.go
git commit  # message: test(guards): the shadow follow site is the engine's shadow.go
```

---

## Task 4: Docs, gates, review, PR

- [ ] **Step 1: Comments and docs (S16, S17)**

- `actions/shadow.go:53` and `:179`: the follow engine (`internal/follow/shadow.go`) moves the shadower and checks its arrival.
- `usercommands/skill.skullduggery.shadow.go:17-21`: the same, plus "A player shadower who cannot see the target leave loses the shadow."
- `hooks/MobIdle_HandleIdleMobs.go:372`: "the follow engine (`internal/follow`) is the authority on where it goes while a shadow is live".
- `internal/follow/context.md`: a Shadow section (the file, kind shadow stepped by `stepFollower`, the lost-sight end, the quiet drop, the stale clear, the arrival check, walks only); `steppedKinds` text; `kinds.go` bullet no longer says shadow is not stepped.
- `internal/hooks/context.md:2287-2313`: replace the `RoomChange_ShadowFollow.go` section with a pointer to `internal/follow/shadow.go` and the renamed test files.
- `internal/actions/context.md:488, 2006, 2614` and `internal/usercommands/context.md:898`: name the engine.
- `docs/README.md`: row 357 to the renamed `follow_shadow_secret_test.go`; add a row for `follow_shadow_test.go`; row 712 (shadow guard) names `internal/follow/shadow.go`; add a row for this plan and the new `internal/follow/shadow.go`.
- Help `_datafiles/world/dogmud/templates/help/shadow.template`, lines 3-4, within 80 columns:

```
Tail a target between rooms while remaining hidden. You
follow when they walk out through an exit. If you can't
see them go, you lose them and your shadow ends.
```

- `docs/PATCH_NOTES.md`, under a 2026-12-16 follow entry (create it if absent), player-facing, no numbers, no dashes:
  - "Shadowing now works like following. If you can't see the one you are shadowing leave, you lose them and your shadow ends."
  - "A shadow follows only when your quarry walks out through an exit. If they flee or are moved some other way, you stay where you are."

- [ ] **Step 2: Gates**

`gofmt -l internal/ modules/` (empty), `go build ./...`, `go vet ./...`, `bash tools/lint.sh` (0 issues), `go test ./... -count=1` (no failures), the boot check on private ports (exit 124, 0 panics, 1 Server Ready; `dogmud-shipping`).

- [ ] **Step 3: Commit, CAR, PR**

Commit the docs (`docs(follow): shadow on the engine`). Skeptics CAR on `origin/master..HEAD` with this plan and the spec as rules; verify each finding against source; fix; log the run in field-feedback. PR "feat(follow): F3a, shadowing on the follow engine" with "Part of #779". Merge on green only after the owner's hands-on answer below is settled.

---

## Hands-on test

Open question for the owner at plan review: shadowing needs Skullduggery rank 3 (base skill plus item bonuses, `characters/skills.go:192-206`). A new character starts at 0. The Resin-laced Bracers (item 20063, +3 Skullduggery) spawn in Thornwall's "The Stash" (room 509, behind a lock), and I have not proved a new character can reach it. Choices: headless only (as F2b and F2c), or I prove a route first and then write player-only steps.
