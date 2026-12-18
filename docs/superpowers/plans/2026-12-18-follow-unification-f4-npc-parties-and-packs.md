# Follow unification F4: NPC parties and mob packs

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** NPC parties (the caravan, the road bandits) and mob packs move on the same follow code as everyone else. This is the last mover outside `internal/follow`.

**Architecture:** Kind npc-party joins the kinds the engine steps after a leader's walk, and `RelocateMob`'s own pull is deleted. Kind pack keeps its trigger in `wander`, which now calls one engine function, `follow.StepPack`; the test of who may step stays in `mobs`. `party_follow_leader` asks the engine for its route, which takes only secret exits the mob has found. Every step the engine gives a mob is sent as `go <exit>`.

**Tech Stack:** Go, the GoMud event queue, testify.

**Spec:** `docs/superpowers/specs/2026-12-14-follow-unification-design.md`: 1.2, 1.3 steps 6 to 8 and "Packs are the one kind not stepped from RoomChange", 1.7 (the NPC party and pack rows), 3.13, 4.1, 4.2 "F4", 4.3, 5 "F4". This finishes the follow unification engine.

**Worktree:** `C:\Users\Calabe Davis\workspace\worktrees\DOGMud-follow-f4`, branch `feature/follow-f4`, from `origin/master` at Task 1. Remove it once the PR merges.

**Owner hands-on test:** none proposed. A player sees little new (spec 5), and the changed cases (a bandit leader fleeing, a guard left at a secret exit) cannot be set up with ordinary player steps.

---

## Facts verified against source (2026-12-18, master `27390abd9`)

| # | Fact | Where |
|---|---|---|
| 1 | `steppedKinds` holds shadow, follow, party, companion, charmed. `kindOf`, `LeaderOf` and `FollowersOf` already list `KindNPCParty` and `KindPack`, after `KindFollow` | `internal/follow/step.go:15`, `kinds.go` |
| 2 | `pullMobPartyThrough` runs at the end of every `RelocateMob`, walk and flee alike, and queues the bare exit name on each NPC party member in the old room that is not in combat | `internal/actions/relocate_mob.go:146-190` |
| 3 | `RelocateMob` has two callers: mob `Go` (`CauseWalk`) and `handleMobFlee` (`CauseFlee`). `go <roomId>` to a room no exit reaches uses `RunOffTo`, cause other | `internal/mobcommands/go.go:80,140`; `internal/hooks/NewRound_DoCombat_helpers.go:1119` |
| 4 | `staysToFight` is true for `KindCharmed` only; `stepFollower` and `canWalk` ask it. Behind a mob leader `keepCatchUp` keeps no record (`mayCatchUp` needs a player leader) | `internal/follow/catchup.go:22,56` |
| 5 | `NPCMayFollowThrough` with `leaderUserId` 0 always passes and teaches the secret exit | `internal/actions/follow_secret.go:92` |
| 6 | `MovePackFollowers` breaks a packmate off (`PackAlphaId = 0`) at MaxWander 0, over budget, or when `canStep` refuses; else `WanderCount++` and `go <exit>`. It has no fight check, and mob `Go` has none either | `internal/mobs/pack_roaming.go:262-308`; `mobcommands/go.go` |
| 7 | `packFollowerStep` quotes the cost, learns a secret exit and counts the move for telemetry. `Wander` queues the alpha's `go` first, then moves the followers, so everyone is still in the room | `internal/mobcommands/wander.go:66-85,135-160` |
| 8 | `party_follow_leader`: success with a `PatrolId`; failure with no party, leader or leader room; success beside the leader; else `moveMobTowardRoom`, which sends `pathto <room>` (every exit). `party_respond_to_help` and `party_flee_to_room` use the same helper | `internal/behaviortree/actions_party.go:259-290,380-387` |
| 9 | Five caravan trees use `party_follow_leader`, each under `event: mob_idle`. The bandit trees (283 to 286) form a party but never use it | `_datafiles/world/dogmud/behaviors/{thornwall_city,north_road}/` |
| 10 | A mob with a route under way is not idle (`advanceMobPath` returns true), so `party_follow_leader` polls only when no route is left | `internal/hooks/NewRound_IdleMobs.go:169,195` |
| 11 | The caravan's stops are 465, 4038, 4109, 4038. The shortest path is the same length with and without secret exits (34 rooms and 20 rooms, each way). The world has five secret exits; none is needed here | breadth-first search over the room files |
| 12 | `internal/follow` does not import `behaviortree`, `ambient` or `mobcommands`, so `behaviortree` may import `follow`. `mobcommands` already does | `go list -deps` |
| 13 | **Bug.** A mob command with the name of an exit wins over the exit. One room exit clashes: `portal` in Thornwall (468 to 5215). A mob sent the bare word runs its own `portal` command and stays behind. Proven with a probe test: through an exit named `arch` a charmed mob ends beside its leader; through `portal` it errors with `room -1 not found` | `internal/mobcommands/mobcommands.go:66,169`; `portal.go:24`; room 468 |
| 14 | Bare exit names go to mobs from four sites besides the pull: `dispatchStep`, the path walker, the witness's fright step and the forager's roam. Seven sites already send `go <exit>` by hand: wander, the pack loop, the pursuit, `actGoToCallerRoom`, `actMove`, `actFlee`, `actMoveTowardTracked` (and two in the AI companion module, left alone: it stays off here) | `follow/step.go:222`; `NewRound_IdleMobs.go:224`; `seeders/witness_response.go:100`; `behaviortree/actions_forager.go:609`; every non-test `.Command(` call listed |
| 17 | A patrol, schedule, help-call or flee-home route is a plain `pathto`; only `pathto found` (the engine's route, a planner's errand) sets `Path.FoundOnly()` | `mobs/mobs_path.go:19,74`; every `pathto` sender listed |
| 15 | No player command is named like an exit in the world, so players are not affected by fact 13 | grep of `usercommands.go` against all 17 exit names |
| 16 | The fork guard allows commands in `internal/follow` from `dispatchStep` and `startTrack` only, the latter only as `mobs.PathtoCommand(...)`; it allows `dispatchStep` calls from `stepFollower` and `tryCatchUp` only | `internal/guards/follow_fork_guard_test.go:93-180,464-510` |

## Decisions taken without asking

| Decision | Why | If wrong |
|---|---|---|
| Every mob step is sent as `go <exit>`, built by one function, `mobs.GoCommand`, at every site in fact 14 outside the AI companion module | Fact 13: a companion cannot follow its owner through Thornwall's portal. One builder beside `mobs.PathtoCommand` | Without it packs would also gain the bug, since today they send `go` |
| `StepPack` lists packmates through `FollowersOf`, so a mob that also follows its alpha by party or by `follow` is stepped by that kind after the walk, not by the pack | Spec 1.2 "One listing": nobody is stepped twice | Such a mob does not spend pack wander budget |
| A packmate held by a fight stays in the pack. One over budget, too tired, or with MaxWander 0 leaves it, as today, fighting or not (those checks come first) | A fight is short. `TickPackRoaming` clears the link anyway once the alpha is in another room | One line |
| When an NPC party member is stepped with its leader, a found-only route it still holds is dropped; any other route is kept | Otherwise a guard walking back to its leader, met on the way and stepped along, turns round and walks to the leader's old room. The pull had this bug too. Found-only marks the engine's route (fact 17); a planner's errand dropped with it is planned again | The member lags again, as today |
| A packmate's secret exit is learned in `stepFollower` (`NPCMayFollowThrough`), not in `wander` | It already does that job for every NPC; same result (fact 5) | None |
| Telemetry counts the number `StepPack` returns, in `wander` | `ambient` stays out of `internal/follow`; a fighter that stayed is not counted | None |
| `party_flee_to_room` and `party_respond_to_help` keep the every-exit `pathto` | Neither follows a leader; the spec names only `party_follow_leader` | Two call sites |
| A member with a step pending gets no route on top of it | Spec 1.5, the companions' rule | The route would turn it around |
| An NPC party member's exit is looked up from the room its leader reached (`FollowExitTo`), as for every other kind; the pull resent the leader's own exit name (row added after the code review) | One exit rule. Of 1,307 rooms two have two exits to the same room (6428 and 6435, the Foldweave), none locked | Only the direction in the leave line differs |
| No catch-up record for NPC parties or packs | Spec 1.5a: player leaders only. The caravan polls for itself | None |

## Owner answers at plan review (2026-12-18)

1. "A is good": a pack animal in a fight stays and fights.
2. "plan is approved with no hands-on test".

## Question for the owner (answered above)

1. **Pack animals in a fight.** Say you are fighting one wolf of a pack and the pack's leader, which is not fighting, wanders off. Today the wolf you are fighting can walk off after it in the middle of your fight. The spec's step rule (1.3 step 6) says it stays and fights, as caravan guards and your own helpers do; the spec's list of changes (3.13) says packs move as before. **A (recommended):** it stays and fights. **B:** it walks off, as today. This plan is written for A, and the build does not start until the answer is recorded here. B removes `KindPack` from `staysToFight`, its test and mutation, the decision row on it, the third patch note and the spec 3.13 line in Task 5, and amends spec 1.3 step 6.

## File structure

| File | Change |
|---|---|
| `internal/mobs/go_command.go` (new) | `GoCommand(exitName)` |
| `internal/follow/pack.go` (new) | `StepPack` |
| `internal/follow/step.go`, `catchup.go`, `track.go` | npc-party stepped; the fight rule; `aimRoute` and `RouteToLeader`; `go <exit>` |
| `internal/actions/relocate_mob.go` | the pull deleted |
| `internal/behaviortree/actions_party.go` | `party_follow_leader` on the engine's route |
| `internal/mobs/pack_roaming.go` | `MovePackFollowers` becomes `PackmateMayStep` |
| `internal/mobcommands/wander.go` | calls `follow.StepPack`; `packFollowerStep` deleted |
| `internal/hooks/NewRound_IdleMobs.go`, `NewRound_DoCombat_unified.go`, `internal/behaviortree/actions_mob.go`, `actions_combat.go`, `actions_scout.go`, `actions_forager.go`, `internal/seeders/witness_response.go` | `mobs.GoCommand` |
| `internal/usercommands/follow_npc_groups_test.go` (new) | end-to-end tests |
| `internal/follow/pack_test.go` (new) | `StepPack` tests |
| `internal/guards/follow_fork_guard_test.go` | deleted names, the route's new home |

---

## Task 1: A mob's step is `go <exit>`

**Files:** Create `internal/mobs/go_command.go`, `internal/usercommands/follow_npc_groups_test.go`. Modify the ten sites below, `internal/seeders/witness_response_test.go` and the tests that read the queued text.

- [ ] **Step 1: Write the failing test** in `internal/usercommands/follow_npc_groups_test.go`:

```go
package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/stretchr/testify/require"
)

// An exit may share its name with a mob command: Thornwall's `portal`
// (468 to 5215). A mob sent the bare word ran its own `portal` command and
// stayed behind.
func TestFollowEngine_AMobFollowsThroughAnExitNamedLikeACommand(t *testing.T) {
	alice, _, _ := followEngineScene(t)
	r1 := rooms.LoadRoom(1)
	r1.Exits["portal"] = exit.RoomExit{RoomId: 3}
	m := mobs.GetInstance(100)
	m.Character.Charmed = characters.NewCharm(1, -1, "")
	m.Character.RoomId = 1
	r1.AddMob(100)
	events.DrainAllQueuedEventsForTest()

	_, err := TryCommand("go", "portal", alice.UserId, events.CmdTyped)
	require.NoError(t, err)
	pump(t)
	require.Equal(t, 3, alice.Character.RoomId, "fixture: the leader took the portal exit")
	require.Equal(t, 3, m.Character.RoomId, "the helper walked through it too")
}
```

And in `internal/seeders/witness_response_test.go` (imports `internal/events`, `internal/exit`, `internal/rooms`):

```go
// The fright step names its verb: a bare `portal` would run the witness's
// own portal command, not the exit.
func TestAlarmReaction_StepsWithTheGoVerb(t *testing.T) {
	t.Cleanup(rooms.SeedRoomsForTest(map[int]*rooms.Room{
		9901: {RoomId: 9901, Exits: map[string]exit.RoomExit{"portal": {RoomId: 9902}}},
	}, map[string]*rooms.ZoneConfig{}))
	m := &mobs.Mob{InstanceId: 99110}
	m.Character.RoomId = 9901
	events.DrainQueuedInputsForTest(99110)

	alarmReaction(m)
	got := events.DrainQueuedInputsForTest(99110)
	if len(got) != 2 || got[1] != "go portal" {
		t.Fatalf("queued %q, want the emote and then go portal", got)
	}
}
```

If the queue does not hand the two back in order, assert that `go portal` is among them.

- [ ] **Step 2: Run them.** `go test ./internal/usercommands/ ./internal/seeders/ -run 'ExitNamedLikeACommand|GoVerb' -count=1`. Expected: FAIL, `room -1 not found` and a bare `portal`.

- [ ] **Step 3: Implement.** `internal/mobs/go_command.go`:

```go
package mobs

// GoCommand is the command that walks a mob through exitName. The verb is
// needed: a mob command with the exit's name wins over the exit
// (mobcommands.TryCommand), and Thornwall has an exit named `portal`.
func GoCommand(exitName string) string {
	return `go ` + exitName
}
```

Then:
- `internal/follow/step.go`, `dispatchStep`: `m.Command(exitName)` becomes `m.Command(mobs.GoCommand(exitName))`; import `internal/mobs`.
- `internal/hooks/NewRound_IdleMobs.go:224`: `mob.Command(mobs.GoCommand(nextStep.ExitName()))`.
- `internal/seeders/witness_response.go:100`: `m.Command(mobs.GoCommand(exitName))`.
- `internal/behaviortree/actions_forager.go:609`: `mob.Command(mobs.GoCommand(candidates[util.Rand(len(candidates))]))`.
- Already built by hand, now the one builder: `internal/hooks/NewRound_DoCombat_unified.go:936`, `internal/behaviortree/actions_mob.go:323,368`, `actions_combat.go:113`, `actions_scout.go:218`, `internal/mobcommands/wander.go:149`. (`callforhelp.go` sends `go <roomId>`, not an exit: leave it.) Drop an `fmt` import only where the compiler says it is unused.

- [ ] **Step 4: Update the tests that read a mob's queued step.** Each expected text gains `go `: `internal/follow/catchup_test.go:206,235`; `internal/follow/step_test.go:229,266`; `internal/usercommands/follow_engine_test.go:534,536,1081`; `internal/hooks/companion_follow_test.go:1259,1403,1559,1818`; `internal/hooks/companion_followers_off_test.go:97`; `internal/behaviortree/forager_territory_secret_test.go:40`; `internal/hooks/mob_path_wait_test.go:57,66,76,113` (57 and 76 expect nothing queued, so they would pass unchanged and prove nothing). The player lines (`DrainQueuedUserInputsForTest`) do not change. If another test fails only on this text, change it the same way and list it in the commit message; any other failure is a defect.

- [ ] **Step 5: Run** `go test ./internal/mobs/ ./internal/follow/ ./internal/usercommands/ ./internal/hooks/ ./internal/seeders/ ./internal/behaviortree/ ./internal/mobcommands/ ./internal/guards/ -count=1`. Expected: ok.

- [ ] **Step 6: Commit** by name: `fix(follow): a mob walks through an exit named like a command`.

---

## Task 2: NPC parties on the engine

**Files:** Modify `internal/follow/step.go`, `internal/follow/catchup.go`, `internal/actions/relocate_mob.go`. Test: `internal/usercommands/follow_npc_groups_test.go`.

- [ ] **Step 1: Write the tests.** Append (and add the imports `strings`, `internal/actions`, `internal/conditions`, `internal/follow`, `internal/mobcommands`, `internal/parties`, `internal/users`):

```go
// groupMob seeds a rested mob in room 1 of followEngineScene.
func groupMob(t *testing.T, id int, name string) *mobs.Mob {
	t.Helper()
	m := &mobs.Mob{MobId: 1, InstanceId: id, HomeRoomId: 1, MaxWander: -1, Character: characters.Character{
		Name: name, RoomId: 1, Zone: "TestZone", Health: 50, Conditions: conditions.New(), Cooldowns: map[string]int{},
	}}
	m.Character.HealthMax.Value = 50
	m.Character.StaminaMax.Value = 50
	m.Character.Stamina = 50
	mobs.SetInstanceForTest(id, m)
	t.Cleanup(func() { mobs.SetInstanceForTest(id, nil) })
	rooms.LoadRoom(1).AddMob(id)
	return m
}

// npcParty forms an NPC party led by leader.
func npcParty(t *testing.T, leader *mobs.Mob, members ...*mobs.Mob) {
	t.Helper()
	p := parties.NewByActor(&actions.MobActor{Mob: leader})
	require.NotNil(t, p)
	t.Cleanup(func() { p.Dissolve("test") })
	for _, m := range members {
		require.True(t, p.AddActor(&actions.MobActor{Mob: m}))
	}
}

// watchNextDoor stands u in room 2, to read who arrives.
func watchNextDoor(u *users.UserRecord) {
	rooms.LoadRoom(1).RemovePlayer(u.UserId)
	u.Character.RoomId = 2
	rooms.LoadRoom(2).AddPlayer(u.UserId)
}

// groupPathStep is one path step, back south out of room 2.
type groupPathStep struct{}

func (groupPathStep) ExitName() string { return "south" }
func (groupPathStep) RoomId() int      { return 1 }
func (groupPathStep) Waypoint() bool   { return true }

func mobTypes(t *testing.T, m *mobs.Mob, cmd, rest string) {
	t.Helper()
	_, err := mobcommands.TryCommand(cmd, rest, m.InstanceId)
	require.NoError(t, err)
}

// Spec 4.2 F4: an NPC party leader's walk steps its idle members once, by
// the engine alone, and a member in a fight stays.
func TestFollowEngine_AnNPCPartyWalksOneRoomOn(t *testing.T) {
	_, bob, _ := followEngineScene(t)
	watchNextDoor(bob)
	leader, guard, fighter := groupMob(t, 110, "Ketil"), groupMob(t, 111, "Marta"), groupMob(t, 112, "Lars")
	npcParty(t, leader, guard, fighter)
	helperFights(t, fighter)
	events.DrainAllQueuedEventsForTest()

	mobTypes(t, leader, "north", "")
	require.Empty(t, queuedInputsFor(111), "nothing steps a member inside the leader's move")
	runRoomChanges()
	require.Equal(t, []string{"go north"}, queuedInputsFor(111), "one step, from the engine")
	require.Empty(t, queuedInputsFor(112), "a fighting member is not stepped")
	told := pump(t)
	require.Equal(t, 2, leader.Character.RoomId)
	require.Equal(t, 2, guard.Character.RoomId, "the member ends one room on")
	require.Equal(t, 1, fighter.Character.RoomId, "the fighting member stays")
	require.False(t, follow.HasPendingStepForTest(follow.Who{MobInstanceId: 111}))
	require.False(t, follow.HasCatchUpForTest(follow.Who{MobInstanceId: 112}), "no catch-up behind a mob leader")
	require.Equal(t, 1, strings.Count(told[1], `Marta</ansi> leaves`), "one leave line: %q", told[1])
	require.Equal(t, 1, strings.Count(told[2], `Marta</ansi> enters`), "one arrive line: %q", told[2])
}

// A member met on its way back to its leader drops that route when it is
// stepped along, or the path walker would turn it round. A route of its own
// (a patrol, a help call) is kept.
func TestFollowEngine_AStepDropsAPartyMembersRouteToItsLeader(t *testing.T) {
	for _, foundOnly := range []bool{true, false} {
		followEngineScene(t)
		leader, guard := groupMob(t, 110, "Ketil"), groupMob(t, 111, "Marta")
		npcParty(t, leader, guard)
		guard.Path.SetPath([]mobs.PathRoom{groupPathStep{}}, foundOnly)
		events.DrainAllQueuedEventsForTest()

		mobTypes(t, leader, "north", "")
		pump(t)
		require.Equal(t, 2, guard.Character.RoomId, "fixture: the member walked along")
		want := 1
		if foundOnly {
			want = 0
		}
		require.Equal(t, want, guard.Path.Len(), "foundOnly=%v", foundOnly)
		parties.GetByMobInstanceId(110).Dissolve("test") // the next pass forms its own
	}
}

// Owner answer 1: no one is pulled along by a flee.
func TestFollowEngine_AnNPCPartyDoesNotFollowAFlee(t *testing.T) {
	followEngineScene(t)
	leader, guard := groupMob(t, 110, "Soren"), groupMob(t, 111, "Bandit")
	npcParty(t, leader, guard)
	events.DrainAllQueuedEventsForTest()

	actions.RelocateMob(leader, rooms.LoadRoom(1), "north", rooms.LoadRoom(2), false, events.CauseFlee)
	pump(t)
	require.Equal(t, 2, leader.Character.RoomId, "fixture: the leader fled")
	require.Equal(t, 1, guard.Character.RoomId, "the member stays")
}

// Spec 4.2 F4: a mob leader's `go <roomId>` to a room no exit reaches moves
// neither its party member nor its `follow` follower.
func TestFollowEngine_AMobLeadersGoToAFarRoomStepsNoGroup(t *testing.T) {
	followEngineScene(t)
	leader, guard, pup := groupMob(t, 110, "Ketil"), groupMob(t, 111, "Marta"), groupMob(t, 112, "Pup")
	npcParty(t, leader, guard)
	follow.StartFollowForTest(follow.Who{MobInstanceId: 110}, follow.Who{MobInstanceId: 112})
	require.Empty(t, rooms.LoadRoom(1).FindExitTo(3), "fixture: no exit from room 1 reaches room 3")
	events.DrainAllQueuedEventsForTest()

	mobTypes(t, leader, "go", "3")
	pump(t)
	require.Equal(t, 3, leader.Character.RoomId, "the leader ran off to room 3")
	require.Equal(t, 1, guard.Character.RoomId)
	require.Equal(t, 1, pup.Character.RoomId)
}
```

- [ ] **Step 2: Run** `go test ./internal/usercommands/ -run 'NPCParty|FarRoom' -count=1`. Expected: the walk test fails at "nothing steps a member inside the leader's move", the flee test fails with the member in room 2, the far-room test passes (it pins today's result).

- [ ] **Step 3: Implement.**

`internal/follow/step.go`:

```go
// steppedKinds are the kinds the engine moves after a leader's walk (spec
// 1.2). KindPack is the one kind left out: packmates move only when their
// alpha wanders (StepPack), or a pack would chase its alpha through hunts and
// flights.
var steppedKinds = map[Kind]bool{KindShadow: true, KindFollow: true, KindParty: true, KindCompanion: true, KindCharmed: true, KindNPCParty: true}
```

The `stepFollower` doc comment's list of kinds gains "an NPC party member". After its `tracks` check:

```go
		// An NPC party member's route back to its leader (RouteToLeader,
		// found-only) goes the same way. Its other routes are plain `pathto`
		// and stay: a patrol, a help call, the flee home.
		if f.Kind == KindNPCParty && m.Path.FoundOnly() {
			m.Path.Clear()
		}
```

`internal/follow/catchup.go`:

```go
// staysToFight is the fight rule for mobs (spec 1.3 step 6): a fighting
// helper stays, as a fighting party member does (answer 5), and so does a
// fighting NPC party member. Mob go has no combat refusal (V37), so
// stepFollower and canWalk both ask it here. A companion steps out of a
// fight, and a mob's `follow` has no fight rule.
func staysToFight(k Kind, m *mobs.Mob) bool {
	switch k {
	case KindCharmed, KindNPCParty:
		return m.Character.IsInCombat()
	}
	return false
}
```

`internal/actions/relocate_mob.go`: delete `pullMobPartyThrough` and its call, and the `parties` import. In `RelocateMob`'s doc comment, "plays the movement sounds, and pulls an NPC party's idle members after their leader" becomes "and plays the movement sounds. Followers are stepped by internal/follow, from the RoomChange this move queues".

- [ ] **Step 4: Run** `go test ./internal/usercommands/ ./internal/follow/ ./internal/actions/ ./internal/hooks/ ./internal/guards/ -count=1`. Expected: ok.

- [ ] **Step 5: Prove the tests bite.** Remove `KindNPCParty` from `steppedKinds` (the walk test fails), then from `staysToFight` (the fighter moves), then drop the route clear and, separately, its `FoundOnly()` condition (each fails one case of the route test). Undo each exact line.

- [ ] **Step 6: Commit:** `feat(follow): NPC parties step on the engine, and not after a flee`.

---

## Task 3: The caravan's way back

**Files:** Modify `internal/follow/track.go`, `internal/behaviortree/actions_party.go`, `internal/guards/follow_fork_guard_test.go`. Test: `internal/behaviortree/actions_party_test.go`, `internal/follow/catchup_test.go`.

- [ ] **Step 1: Write the failing tests.** In `actions_party_test.go`, after the existing four (whose assertions stay as they are):

```go
// Spec 3.13: an NPC party member tracks its leader by the engine's route,
// which takes only the secret exits it has found.
func TestActPartyFollowLeader_RouteIsFoundOnly(t *testing.T) {
	fn := LookupAction("party_follow_leader")
	t.Cleanup(seedTestRoom(t, 57, "TestZone"))

	leader := &mobs.Mob{MobId: 2, InstanceId: 5101, HomeRoomId: 57}
	leader.Character.RoomId = 57
	leader.Character.Conditions = conditions.New()
	mobs.SetInstanceForTest(5101, leader)
	t.Cleanup(func() { mobs.SetInstanceForTest(5101, nil) })
	member := &mobs.Mob{MobId: 1, InstanceId: 5009, HomeRoomId: 58}
	member.Character.RoomId = 58
	member.Character.Conditions = conditions.New()
	mobs.SetInstanceForTest(5009, member)
	t.Cleanup(func() { mobs.SetInstanceForTest(5009, nil) })

	p := parties.NewByActor(&actions.MobActor{Mob: leader, Room: rooms.LoadRoom(57)})
	if p == nil {
		t.Fatal("NewByActor returned nil for the leader")
	}
	t.Cleanup(func() { p.Dissolve("test-cleanup") })
	p.AddActor(&actions.MobActor{Mob: member})
	events.DrainQueuedInputsForTest(5009)

	if result := fn(nil, &EvalContext{InstanceId: 5009, RoomId: 58}); result != Success {
		t.Fatalf("expected Success, got %v", result)
	}
	got := events.DrainQueuedInputsForTest(5009)
	if len(got) != 1 || got[0] != "pathto found 57" {
		t.Errorf("expected one found-only route to room 57, got %q", got)
	}
}
```

In `internal/follow/catchup_test.go`:

```go
// Spec 1.5: no route goes on top of a pending step.
func TestRouteToLeader_WaitsForAPendingStep(t *testing.T) {
	_, m, _, _ := helperScene(t)
	w := Who{MobInstanceId: m.InstanceId}
	pending[w] = step{round: 1}
	RouteToLeader(m, 2)
	require.Empty(t, events.DrainQueuedInputsForTest(m.InstanceId), "a step is pending")
	delete(pending, w)
	RouteToLeader(m, 2)
	require.Equal(t, []string{"pathto found 2"}, events.DrainQueuedInputsForTest(m.InstanceId))
}
```

- [ ] **Step 2: Run.** Expected: the first fails with `"pathto 57"`, the second does not compile.

- [ ] **Step 3: Implement.** `internal/follow/track.go`: the last two lines of `startTrack` and their comment become `aimRoute(m, u.Character.RoomId)`, and:

```go
// aimRoute is the one route the engine gives a mob: the hunters' own route
// finder, found-only as a planner's errand is (spec 1.5 "Track");
// advanceMobPath walks it.
func aimRoute(m *mobs.Mob, roomId int) {
	m.Path.Clear()
	m.Command(mobs.PathtoCommand(true, strconv.Itoa(roomId)))
}

// RouteToLeader sends an NPC party member that is away from its leader toward
// leaderRoomId (behaviortree's party_follow_leader, spec 1.7). It keeps no
// record: the tree polls again whenever the member is idle. A member with a
// step pending gets no route on top of it.
func RouteToLeader(m *mobs.Mob, leaderRoomId int) {
	if m == nil {
		return
	}
	if _, busy := pending[Who{MobInstanceId: m.InstanceId}]; busy {
		return
	}
	aimRoute(m, leaderRoomId)
}
```

`internal/behaviortree/actions_party.go`, the end of `actPartyFollowLeader` (import `internal/follow`):

```go
	if self == nil {
		return Failure
	}
	follow.RouteToLeader(self, leaderRoomId)
	return Success
}
```

It replaces the `moveMobTowardRoom` call. `moveMobTowardRoom` stays for its other two callers. The file header's "Movement:" paragraph gains: "party_follow_leader asks internal/follow for its route, which takes only the secret exits the mob found."

Guard, `TestFollowFork_OneDispatchFunction`: every `startTrack` in the comment, the `switch`, the messages, the four probes and the final list becomes `aimRoute`. `TestFollowFork_OneCarryAndOneCatchUpStart` still names `startTrack`, which still owns the `tracks` write.

- [ ] **Step 4: Run** `go test ./internal/behaviortree/ ./internal/follow/ ./internal/hooks/ ./internal/guards/ -count=1`. Expected: ok.

- [ ] **Step 5: Commit:** `feat(follow): an NPC party member tracks its leader on the engine's route`.

---

## Task 4: Packs on the engine

**Files:** Create `internal/follow/pack.go`, `internal/follow/pack_test.go`. Modify `internal/mobs/pack_roaming.go` and its test, `internal/mobcommands/wander.go`, `internal/follow/step.go`, `internal/follow/catchup.go`, the fork guard, `internal/mobcommands/wander_telemetry_test.go`. Delete `internal/mobcommands/wander_pack_secret_test.go` (its assertions move to `pack_test.go`).

- [ ] **Step 1: Write the tests.** `internal/follow/pack_test.go`:

```go
package follow

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/combatphase"
	"github.com/stretchr/testify/require"
)

// packScene: kindsScene with alpha 501 and packmates 502 (free to wander),
// 503 (MaxWander 0) and 504 (free) in room 1.
func packScene(t *testing.T) (alpha *mobs.Mob, square *rooms.Room) {
	t.Helper()
	_, square = kindsScene(t)
	for _, id := range []int{503, 504} {
		m := &mobs.Mob{InstanceId: id, Character: *characters.New()}
		m.Character.RoomId = 1
		mobs.SetInstanceForTest(id, m)
		t.Cleanup(func() { mobs.SetInstanceForTest(id, nil) })
		square.AddMob(id)
	}
	alpha = mobs.GetInstance(501)
	alpha.IsPackAlpha = true
	for _, id := range []int{502, 503, 504} {
		m := mobs.GetInstance(id)
		m.PackAlphaId, m.MaxWander = 501, -1
		events.DrainQueuedInputsForTest(id)
	}
	mobs.GetInstance(503).MaxWander = 0
	return alpha, square
}

// Spec 4.1: the wander trigger steps exactly the eligible packmates.
func TestStepPack_StepsExactlyTheEligibleOnes(t *testing.T) {
	alpha, square := packScene(t)
	n := StepPack(alpha, square, "north", 2, func(m *mobs.Mob) bool { return m.InstanceId != 504 })
	require.Equal(t, 1, n)
	require.Equal(t, []string{"go north"}, events.DrainQueuedInputsForTest(502))
	require.Equal(t, 1, mobs.GetInstance(502).WanderCount, "a pack step counts as wandering")
	require.Equal(t, 501, mobs.GetInstance(502).PackAlphaId)
	for _, id := range []int{503, 504} {
		require.Empty(t, events.DrainQueuedInputsForTest(id), "mob %d stays", id)
		require.Zero(t, mobs.GetInstance(id).PackAlphaId, "mob %d leaves the pack", id)
		require.Zero(t, mobs.GetInstance(id).WanderCount)
	}
	require.Zero(t, StepPack(nil, square, "north", 2, nil))
}

// Spec 1.3 step 6: a packmate in a fight stays, and stays in the pack.
func TestStepPack_AFightingPackmateStays(t *testing.T) {
	alpha, square := packScene(t)
	m := mobs.GetInstance(502)
	m.Character.CombatPhase = combatphase.NewMachine()
	require.NoError(t, m.Character.CombatPhase.TransitionToEngaging(
		combatphase.EngagingData{Target: state.ActorRef{UserId: 2}}, state.TransitionReason{}))
	require.Equal(t, 1, StepPack(alpha, square, "north", 2, nil), "504 alone goes")
	require.Empty(t, events.DrainQueuedInputsForTest(502))
	require.Equal(t, 501, m.PackAlphaId)
	require.Zero(t, m.WanderCount)
}

// One listing, one pending step (spec 1.2): a packmate that is also in its
// alpha's party is left to the party's step, budget untouched, and one with a
// step pending gets no second.
func TestStepPack_SkipsAPartyMemberAndAPendingStep(t *testing.T) {
	alpha, square := packScene(t)
	member := mobs.GetInstance(502)
	member.MaxWander = 0 // the pack's own check would break it off
	p := parties.NewByActor(&actions.MobActor{Mob: alpha})
	require.NotNil(t, p)
	t.Cleanup(func() { p.Dissolve("test") })
	require.True(t, p.AddActor(&actions.MobActor{Mob: member}))
	pending[Who{MobInstanceId: 504}] = step{round: 1}

	require.Zero(t, StepPack(alpha, square, "north", 2, nil))
	require.Empty(t, events.DrainQueuedInputsForTest(502))
	require.Equal(t, 501, member.PackAlphaId, "the pack's check was not asked")
	require.Empty(t, events.DrainQueuedInputsForTest(504))
}

// #781 D17: a packmate behind its alpha learns the alpha's secret exit; an
// open exit teaches nothing.
func TestStepPack_PackmateLearnsTheAlphasSecretExit(t *testing.T) {
	alpha, square := packScene(t)
	square.Exits = map[string]exit.RoomExit{"north": {RoomId: 2, Secret: true}, "south": {RoomId: 3}}
	require.Equal(t, 2, StepPack(alpha, square, "north", 2, nil))
	require.True(t, mobs.GetInstance(502).Character.KnowsSecretExit(1, "north"))
	pending = map[Who]step{}
	require.Equal(t, 2, StepPack(alpha, square, "south", 3, nil))
	require.False(t, mobs.GetInstance(502).Character.KnowsSecretExit(1, "south"))
}
```

Append to `follow_npc_groups_test.go` (add `internal/configs`):

```go
// wolfPack is an alpha and one packmate in room 1, pack roaming on.
func wolfPack(t *testing.T) (alpha, mate *mobs.Mob) {
	t.Helper()
	cfg := configs.GetConfig()
	cfg.Balance.PackRoamingEnabled = true
	configs.SetConfigForTest(t, cfg)
	alpha, mate = groupMob(t, 110, "Alpha Wolf"), groupMob(t, 111, "Grey Wolf")
	alpha.IsPackAlpha = true
	mate.PackAlphaId = 110
	events.DrainAllQueuedEventsForTest()
	return alpha, mate
}

// Handoff F4: an eligible packmate ends one room on after one wander. One
// that is also in its alpha's NPC party is listed once, so it steps once.
func TestFollowEngine_APackWandersOneRoomOn(t *testing.T) {
	for _, alsoParty := range []bool{false, true} {
		_, bob, _ := followEngineScene(t)
		watchNextDoor(bob)
		alpha, mate := wolfPack(t)
		if alsoParty {
			npcParty(t, alpha, mate)
		}
		mobTypes(t, alpha, "wander", "")
		told := pump(t)
		require.Equal(t, 2, alpha.Character.RoomId, "fixture: the alpha wandered north")
		require.Equal(t, 2, mate.Character.RoomId, "party=%v: the packmate ends one room on", alsoParty)
		require.Equal(t, 1, strings.Count(told[1], `Grey Wolf</ansi> leaves`), "party=%v: %q", alsoParty, told[1])
		require.Equal(t, 1, strings.Count(told[2], `Grey Wolf</ansi> enters`), "party=%v: %q", alsoParty, told[2])
		require.False(t, follow.HasPendingStepForTest(follow.Who{MobInstanceId: 111}))
		if p := parties.GetByMobInstanceId(110); p != nil {
			p.Dissolve("test") // the next pass forms its own
		}
	}
}

// Spec 4.2 F4: an alpha's walk outside wander, and its flee, leave the pack.
func TestFollowEngine_APackDoesNotChaseItsAlpha(t *testing.T) {
	followEngineScene(t)
	alpha, mate := wolfPack(t)
	mobTypes(t, alpha, "go", "north")
	pump(t)
	require.Equal(t, 2, alpha.Character.RoomId, "fixture: the alpha walked")
	require.Equal(t, 1, mate.Character.RoomId, "a walk outside wander steps no packmate")

	mate.Character.RoomId = 2
	rooms.LoadRoom(1).RemoveMob(111)
	rooms.LoadRoom(2).AddMob(111)
	events.DrainAllQueuedEventsForTest()
	actions.RelocateMob(alpha, rooms.LoadRoom(2), "north", rooms.LoadRoom(3), false, events.CauseFlee)
	pump(t)
	require.Equal(t, 3, alpha.Character.RoomId, "fixture: the alpha fled")
	require.Equal(t, 2, mate.Character.RoomId, "a flee steps no packmate")
}
```

- [ ] **Step 2: Rewrite the five `TestMovePackFollowers_*`** as `TestPackmateMayStep_*`, keeping each fixture and the MaxWander 0 comment (with the new function name; drop its last paragraph, about `Command`, which no longer applies). The call and assertions become:

| Test | Call | Asserts |
|---|---|---|
| `_NilPackmate` | `PackmateMayStep(nil, nil)` | false |
| `_MaxWanderBreaksOff` | `PackmateMayStep(follower, nil)` | false; `PackAlphaId` 0 |
| `_MaxWanderZeroNeverFollows` | same | false; `PackAlphaId` 0; `WanderCount` 0 |
| `_WithBudgetStillFollows` | same | true; `PackAlphaId` 200 |
| `_TiredFollowerStaysBehind` | `PackmateMayStep(follower, func(*Mob) bool { return false })` | false; `PackAlphaId` 0; `WanderCount` 0 |

- [ ] **Step 3: Implement.**

`internal/mobs/pack_roaming.go`, in place of `MovePackFollowers`:

```go
// PackmateMayStep reports whether a packmate may step after its wandering
// alpha (internal/follow's StepPack asks it). One that may not stays behind
// and leaves the pack.
//
// canStep reports whether it can pay for the step (movement parity 4b). It is
// a parameter because this package cannot import internal/actions, which
// prices steps. nil means it can.
//
// MaxWander 0 means "never wanders", as in mobcommands/wander.go. The budget
// check cannot express it: WanderCount > MaxWander is false at 0 > 0, so a
// mob authored to stay put was dragged out by its alpha, sent home by the
// idle handler, and dragged out again.
func PackmateMayStep(mob *Mob, canStep func(*Mob) bool) bool {
	if mob == nil {
		return false
	}
	if mob.MaxWander == 0 ||
		(mob.MaxWander > -1 && mob.WanderCount > mob.MaxWander) ||
		(canStep != nil && !canStep(mob)) {
		mob.PackAlphaId = 0
		return false
	}
	return true
}
```

`internal/follow/pack.go`:

```go
package follow

import (
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// StepPack steps alpha's packmates in room through exitName after it, and
// returns how many were sent. mobcommands.Wander calls it, the one trigger of
// kind pack (spec 1.3), right after it queues the alpha's own go: the alpha
// and its pack still stand in room. Which packmates may go is
// mobs.PackmateMayStep's answer; canStep is its price check. A mob that
// follows alpha by an earlier kind too is listed under that kind, and steps
// after the alpha's walk instead.
func StepPack(alpha *mobs.Mob, room *rooms.Room, exitName string, toRoomId int, canStep func(*mobs.Mob) bool) int {
	if alpha == nil || room == nil {
		return 0
	}
	leader := Who{MobInstanceId: alpha.InstanceId}
	sent := 0
	for _, f := range FollowersOf(leader, room) {
		if f.Kind != KindPack {
			continue
		}
		if _, busy := pending[f.Who]; busy {
			continue // one pending step per follower (spec 1.2)
		}
		if !mobs.PackmateMayStep(f.Who.Mob(), canStep) {
			continue
		}
		stepFollower(f, leader, &alpha.Character, room, step{
			round:    util.GetRoundCount(),
			leader:   leader,
			kind:     KindPack,
			exit:     exitName,
			fromRoom: room.RoomId,
			toRoom:   toRoomId,
		})
		if _, ok := pending[f.Who]; ok {
			sent++
		}
	}
	return sent
}
```

`internal/follow/step.go`, `stepFollower`: `if f.Kind == KindFollow {` becomes `if f.Kind == KindFollow || f.Kind == KindPack {`, its comment "a follow or a pack step counts as wandering, so the mob heads home in time (P4)". `catchup.go`, `staysToFight`: the case gains `KindPack`, the comment "a fighting NPC party member and a fighting packmate".

`internal/mobcommands/wander.go`: delete `packFollowerStep`; the trigger block becomes:

```go
				mob.WanderCount++
				ambient.CountMove(room.RoomId, ambient.MoveIdle)
				mob.Command(mobs.GoCommand(exitName))

				// Pack roaming: packmates go after their alpha through the
				// same exit. The alpha's own go is queued, not run, so they
				// all still stand here. Each pays its own step (movement
				// parity 4b), and telemetry counts each one sent.
				if mob.IsPackAlpha && mobs.PackRoamingEnabled() {
					sent := follow.StepPack(mob, room, exitName, roomId, func(f *mobs.Mob) bool {
						return actions.QuoteMobStep(f, exitName).OK()
					})
					for range sent {
						ambient.CountMove(room.RoomId, ambient.MoveIdle)
					}
				}
```

`wander_telemetry_test.go`: `wanderTelemetryFixture` gains `t.Cleanup(follow.ResetForTest())` after `seedAllRegistries`, since a step now leaves a pending record between cases. Its assertions do not change.

Guard, `TestFollowFork_DeletedNamesStayDeleted`: the pattern gains `|\bpullMobPartyThrough\b|\bMovePackFollowers\b|\bpackFollowerStep\b`; the probes gain `"pullMobPartyThrough(mob, from, exitName)"`, `"mobs.MovePackFollowers(mob, "` and `"func packFollowerStep("`; the messages' "(F1a, F2b, F2c)" becomes "(F1a, F2b, F2c, F4)".

- [ ] **Step 4: Run** `go build ./... && go test ./internal/mobs/ ./internal/follow/ ./internal/mobcommands/ ./internal/usercommands/ ./internal/hooks/ ./internal/guards/ -count=1`. Expected: ok.

- [ ] **Step 5: Prove the tests bite,** undoing each exact line: add `KindPack` to `steppedKinds` (`APackDoesNotChaseItsAlpha` fails); drop `KindPack` from `staysToFight` (the fighting test fails); drop the `f.Kind != KindPack` check in `StepPack`, then its pending check (each fails `SkipsAPartyMemberAndAPendingStep`).

- [ ] **Step 6: Commit:** `feat(follow): packs step on the engine, from wander as before`.

---

## Task 5: Docs, gates, review, PR

- [ ] **Step 1: Docs.**
  - `internal/follow/context.md`: Purpose (every kind is stepped; pack from `wander`), `pack.go` in the file list, `steppedKinds`, the fight rule, `RouteToLeader` and `aimRoute`, mob steps sent as `go <exit>`, the guard's command rule.
  - `internal/actions/context.md:403`: `RelocateMob` no longer pulls anyone.
  - `internal/mobs/context.md:350-362`: `PackmateMayStep` and `GoCommand`.
  - `internal/mobcommands/context.md:243-253`: the pack step and where the secret exit is learned.
  - `internal/behaviortree/context.md`, if it names the route, and `docs/schemas/behavior.md:215`: "takes only the secret exits the mob has found".
  - `docs/README.md`: rows for `follow_npc_groups_test.go` and `pack_test.go`; the `wander_pack_secret_test.go` row (line 373) goes.
  - Spec 3.13: "Packs move as before" gains "except that a packmate in a fight stays in it (1.3 step 6)". Spec 1.3 step 8, dated: mobs are sent `go <exit>` (`mobs.GoCommand`), since a mob command with the exit's name would win, and a pack step counts `WanderCount` too.
  - `docs/PATCH_NOTES.md`, a follow entry dated the build day:

```
- Companions and hired helpers now follow you through Thornwall's portal
  back to the Pothole Coulee.
- When the leader of a group of bandits or guards flees, the rest no longer
  run after it.
- A pack animal you are fighting no longer wanders off with its pack in
  the middle of the fight.
```

- [ ] **Step 2: Gates.** `gofmt -l internal/ modules/` (empty), `go build ./...`, `go vet ./...`, `bash tools/lint.sh` (0 issues), `go test ./... -count=1` (no failures), and the boot check on private ports per `dogmud-shipping`.

- [ ] **Step 3: Review and PR.** Commit the docs by name. Skeptics CAR on `origin/master..HEAD` with this plan and the spec; verify each finding against source; log the run in field-feedback. Open the PR with `--repo pruuk/DOGMud`, title "feat(follow): F4, NPC parties and mob packs on the engine", body "Part of #779." Merge on green, comment on #779, remove the worktree.
