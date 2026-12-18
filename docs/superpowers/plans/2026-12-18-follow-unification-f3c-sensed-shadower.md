# Follow unification F3c: the sensed shadower

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** The game remembers who you have sensed shadowing you. With Followers off, a shadower you have sensed loses you and cannot start again; one you never sensed carries on unnoticed. An unsensed shadower who could not walk when you left goes after you, silently, if you stop in the next room.

**Architecture:** The record lives in `internal/actions/shadow.go`, the one home of shadow state: player shadowers as a saved list of user ids on the target, mob shadowers in memory. `ShadowSenseRoll` writes it. One function there, `ShakeOffSensed`, decides and ends a sensed shadow under Followers off; the start of a shadow, the arrival check, `set followers off` and the walk step all reach it. The follow engine's existing one-room catch-up admits kind shadow while unsensed.

**Tech Stack:** Go, the GoMud event queue, testify.

**Spec:** `docs/superpowers/specs/2026-12-14-follow-unification-design.md`: 1.3 step 4, 1.5a, 1.8, section 2 (the two shadower rows, "Sensed"), 4.2 F3 (the shadower cells, answer 8, the forced sense seam), 5 "F3". This finishes F3.

**Worktree:** `C:\Users\Calabe Davis\workspace\worktrees\DOGMud-follow-f3c`, branch `feature/follow-f3c`, from `origin/master` at Task 1. Remove it once the PR merges.

**Owner hands-on test:** none (owner, 2026-12-18: "headless is fine"). Shadowing needs Skullduggery rank 3 and a new character has none.

---

## Facts verified against source (2026-12-18, master `254a9d212`)

| # | Fact | Source |
|---|---|---|
| C1 | `ShadowSenseRoll(shadower, target Actor, room) bool` is the one sense contest, calls `combat.RunContest(...).Success`, and sends a player target `shadowSensedLine`. Callers: `shadowMob`, `shadowPlayer`, and `follow.shadowArrival`, which discards the result | `internal/actions/shadow.go`; `internal/follow/shadow.go` |
| C2 | `Shadow` gates in order: hidden, combat, target, cooldown (`TryCooldown`, which starts the cooldown), then `shadowMob` or `shadowPlayer` | `internal/actions/shadow.go` |
| C3 | `EndShadow(actor, reason)` is `ClearShadow`, the cooldown, then the reason line. `ClearShadow` uses `RemoveCondition`, so condition 87's end line also prints (#1063) | `internal/actions/shadow.go`; issue #1063 |
| C4 | `MiscData` is `map[string]any`, saved. A saved `[]int` comes back from yaml as `[]any`; `AmbientBandolierConditions` already decodes both shapes, inline, with `MiscRound` per element | `internal/characters/character.go:602-640`; `internal/characters/conditions.go:392-413` |
| C5 | The swappable contest precedent is a package var holding the runner (`considerContest`, `channelAttackContestRunner` with `SetChannelAttackContestRunnerForTest`). `contestSiteOwners` keys such a site `file:var name` and fails on a stale row | `internal/combat/contest_site_guard_test.go`; `internal/combat/defence_multiplier.go` |
| C6 | `mayCatchUp` admits kinds follow and party (players) and charmed (mobs), behind a player leader only. `keepCatchUp` returns early under `followersOff`. `tryCatchUp` re-asks `kindOf` but never the Followers gate, because `FollowersSet` drops every record at off | `internal/follow/catchup.go`, `setting.go` |
| C7 | `kindOf` lists a hidden live shadower as `KindShadow` first; once revealed it falls to its next kind (party, companion, charmed, follow) | `internal/follow/kinds.go` |
| C8 | The walk loop, under off, skips every kind but companion and shadow | `internal/follow/step.go`, `stepAfter` |
| C9 | `dropCatchUpsLedBy` has two callers: `dropCatchUps` (any move, leaving the game) and `FollowersSet` | `internal/follow/catchup.go`, `setting.go` |
| C10 | `followersGateConsumers` pins `keepCatchUp`, `stepAfter`, `FollowUser`, `FollowMob`, and its comment says why `tryCatchUp` is absent | `internal/guards/follow_fork_guard_test.go` |
| C11 | `TestShadowKeysLiveInActions` matches `shadow-target-(user\|mob)` only | `internal/guards/shadow_follow_guard_test.go` |
| C12 | `onMobDeath` is the engine's MobDeath listener. Mob instance ids are never reused in a run (spec V66) | `internal/follow/listeners.go` |
| C13 | `UserActor.SendText` and `MobActor.SendText` do not use the actor's room, so an actor with no room is safe for record checks and `EndShadow` | `internal/actions/actor_user.go`, `actor_mob.go` |
| C14 | `try_shadow` returns Success exactly when `ShadowResult.Succeeded` | `internal/behaviortree/actions_skullduggery.go`, `actTryShadow` |
| C15 | `TestKeepCatchUp_WhoGetsARecord` has a "kind shadow" case that expects no record; this plan changes it | `internal/follow/catchup_test.go` |
| C16 | `ShadowCooldown` ships 5; the Go default is 0, which `Cooldowns.Try` rounds to one round | `_datafiles/config.yaml:1027`; `internal/actions/shadow_state_test.go` |
| C17 | `Actor.AddCondition` only queues an `events.Condition`; `hooks.ApplyConditions` applies it later. So inside `Shadow` a fresh shadow is not live yet. Condition 87 lasts 25 rounds, longer than the 5-round cooldown, so a second `shadow` can start while the first is still held | `internal/users/userrecord.go:532`; `internal/mobs/mobs.go:911`; `internal/hooks/Condition_ApplyConditions.go:27`; `_datafiles/world/dogmud/conditions/87-shadowing.yaml` |
| C18 | `pump` in the usercommands tests never applies queued conditions, and that package cannot import `hooks` (`hooks` imports it) | `internal/usercommands/follow_engine_test.go:78-102` |

## Decisions taken without asking

| Decision | Why | If wrong |
|---|---|---|
| Only a player target's sense is recorded | Everything that reads the record (Followers off, the catch-up) needs a player leader | Record for mob targets too |
| The start refusal comes before the cooldown check | Like the hidden and combat refusals, it costs no cooldown, and right after a shake-off the player reads the real reason | Swap the two checks |
| A shadow sensed on its opening roll under off ends there: the start line, then the shake-off line, and `Succeeded` is false | "One sensed during the shadow loses you at that moment"; a mob's `try_shadow` should not count it a success | Return `Succeeded: true` |
| `shadowPlayer` rolls the sense before it queues condition 87, and a shaken-off start never queues it | The condition lands later (C17): queued first, it would land on a shadow that had already ended | none |
| A step already queued when the shake-off happens still lands | Every other follower kind does the same at off; queued input cannot be cancelled (plan F3b, B38) | Add an input-queue cancel |
| If `set followers off` runs between a sensed `shadow` and its queued condition landing, the shadow is missed at off and ends at the quarry's next walk | The walk step's shake-off closes it before any step. Dropping the liveness check instead would shake off people whose shadow expired long ago | Cancel the queued condition |
| An unsensed shadower's catch-up survives `set followers off`, though spec 1.5a lists off as a drop with no exception | Section 2 says an unsensed shadower "carries on, unnoticed". Task 4 amends 1.5a to match | Drop it at off |
| `stepAfter` also shakes off sensed shadowers before a walk under off | A shadower who was offline at `set followers off` keeps a saved shadow and would otherwise be stepped | Delete the one call |
| `tryCatchUp` now asks the Followers gate | Shadow records survive off, and a revealed shadower falls to party or `follow` (C7), which off holds. Without this, off would leak | none |
| At off, a record is kept only if its follower is still kind shadow after the shake-off | Same reason, judged by the live link and not by the stored kind | none |
| The two new lines live in `actions/shadow.go` | Their only senders are there, beside `shadowSensedLine`; `actions` cannot import `follow` | none |
| The saved list holds user ids, so it covers any character that user plays | Spec 1.8 says user id; alternate characters are not reachable in DOGMud | Key by character |
| The int-list decoding in `AmbientBandolierConditions` becomes `characters.MiscInts`, used by both | One decoder instead of a second copy | none |

## Owner answers at plan review (2026-12-18)

1. **#1063, two end lines:** "One line please. The reason line is fine." Answer A: Task 2 step 5 is in, and #1063 is closed after the merge.
2. **How long "sensed" blocks the catch-up:** "A": the permanent memory.
3. **Hands-on test:** "yes, headless is fine": waived for F3c, so the PR merges on green.

## Questions for the owner (answered above)

1. **#1063, two end lines.** Every shadow that ends with a reason prints two lines, for example "Your quarry shakes you off. Your shadow ends." and then "Your focus on the quarry breaks." F3c adds one more such ending.
   - A: fix it here, so only the reason prints. One line in `EndShadow`, and #1063 closes.
   - B: leave it for later.
   - Recommendation: A. Task 2 step 5 is written for A and is skipped under B.
2. **How long does "sensed" block the catch-up?** You said the one-room catch-up applies to a shadower "assuming the shadower hasn't been discovered by the shadowee". The saved memory from answer 8 is permanent.
   - A: the same permanent memory. Once Kessa has ever sensed you, you never get the catch-up on Kessa again, even in a new shadow with followers on.
   - B: only the current shadow counts. A fresh shadow starts undiscovered for the catch-up; Followers off still uses the permanent memory.
   - Recommendation: A, as the spec is written: one meaning of "sensed", one record. This plan is written for A.
3. **Hands-on test.** A new character cannot shadow, so I propose headless tests only, as you chose for F3a.

## File structure

| File | Change |
|---|---|
| `internal/characters/character.go`, `conditions.go` | `MiscInts`, and its first user |
| `internal/actions/shadow.go` | the record, the forced sense seam, the refusal, the shake-off |
| `internal/follow/shadow.go` | `sensedBy`; the arrival check shakes off |
| `internal/follow/catchup.go`, `setting.go`, `step.go`, `listeners.go` | catch-up for an unsensed shadower; off; the MobDeath cleanup |
| `internal/combat/contest_site_guard_test.go`, `internal/guards/*` | guard rows |
| `internal/actions/shadow_sensed_test.go`, `internal/usercommands/follow_shadower_test.go` (both new) | behaviour |
| help, context files, `docs/README.md`, `docs/PATCH_NOTES.md`, the spec | text |

---

## Task 1: The sensed record and the forced sense seam

**Files:** Modify `internal/characters/character.go`, `internal/characters/conditions.go`, `internal/actions/shadow.go`, `internal/combat/contest_site_guard_test.go`, `internal/guards/shadow_follow_guard_test.go`. Create `internal/actions/shadow_sensed_test.go`.

- [ ] **Step 1: Create the worktree**

```bash
git fetch origin
git worktree add -b feature/follow-f3c "C:/Users/Calabe Davis/workspace/worktrees/DOGMud-follow-f3c" origin/master
```

- [ ] **Step 2: Write the failing tests** in `internal/actions/shadow_sensed_test.go`

```go
package actions

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/contest"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

const (
	sensedQuarryId = 7341
	sensedSlyId    = 7001  // newShadowPlayerActor's user id
	sensedMobId    = 88341 // a live mob shadower
)

// forceSense fixes the outcome of every sense roll until the test ends.
func forceSense(t *testing.T, sensed bool) {
	t.Helper()
	t.Cleanup(SetShadowSenseContestForTest(func(float64, []contest.Entry) contest.Result {
		return contest.Result{Success: sensed}
	}))
}

// sensedQuarry is a loaded player for others to shadow.
func sensedQuarry(t *testing.T) *users.UserRecord {
	t.Helper()
	seedShadowingCondition(t)
	q := users.NewTestUser(sensedQuarryId, "kessa", "Kessa", 0)
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{sensedQuarryId: q}))
	return q
}

// liveShadowMob is a mob instance that exists, for the in-memory record.
func liveShadowMob(t *testing.T) *mobs.Mob {
	t.Helper()
	m := &mobs.Mob{InstanceId: sensedMobId, Character: *characters.New()}
	mobs.SetInstanceForTest(sensedMobId, m)
	t.Cleanup(func() {
		mobs.SetInstanceForTest(sensedMobId, nil)
		ForgetSensedShadower(sensedMobId)
	})
	return m
}

// The sense line is what makes a shadower sensed; a roll the quarry loses
// records nothing.
func TestShadowSensed_RecordedOnlyWhenTheQuarrySenses(t *testing.T) {
	q := sensedQuarry(t)
	sly := newShadowPlayerActor(100, 3, true)
	quarry := NewUserActorInRoom(q, sly.room)

	forceSense(t, false)
	require.False(t, ShadowSenseRoll(sly, quarry, sly.room))
	require.False(t, ShadowSensedBy(quarry, sly), "an unsensed shadower is not recorded")

	forceSense(t, true)
	require.True(t, ShadowSenseRoll(sly, quarry, sly.room))
	require.True(t, ShadowSenseRoll(sly, quarry, sly.room))
	require.True(t, ShadowSensedBy(quarry, sly))
	require.Equal(t, []int{sensedSlyId}, characters.MiscInts(q.Character.GetMiscData(shadowSensedUsersKey)), "each id once")
}

// Answer 8: the record is saved with the quarry. Task 2 adds the refusal after
// the reload.
func TestShadowSensed_APlayerShadowerSurvivesASave(t *testing.T) {
	q := sensedQuarry(t)
	sly := newShadowPlayerActor(100, 3, true)
	forceSense(t, true)
	ShadowSenseRoll(sly, NewUserActorInRoom(q, sly.room), sly.room)

	data, err := yaml.Marshal(q.Character.MiscData)
	require.NoError(t, err)
	loaded := map[string]any{}
	require.NoError(t, yaml.Unmarshal(data, &loaded))
	q.Character.MiscData = loaded

	require.True(t, ShadowSensedBy(NewUserActor(q), sly))
}

// A mob shadower is forgotten when it dies, and when it vanishes with no
// death.
func TestShadowSensed_AMobShadowerIsForgottenWhenItIsGone(t *testing.T) {
	for _, dies := range []bool{true, false} {
		q := sensedQuarry(t)
		m := liveShadowMob(t)
		sly, quarry := NewMobActor(m), NewUserActor(q)
		forceSense(t, true)
		ShadowSenseRoll(sly, quarry, newStealTestRoom())
		require.True(t, ShadowSensedBy(quarry, sly))
		require.Nil(t, q.Character.GetMiscData(shadowSensedUsersKey), "a mob is never saved")

		if dies {
			ForgetSensedShadower(sensedMobId)
		} else {
			mobs.SetInstanceForTest(sensedMobId, nil)
		}
		require.False(t, ShadowSensedBy(quarry, sly), "dies=%v", dies)
		require.NotContains(t, sensedMobs, sensedMobId, "dies=%v: the entry is gone", dies)
	}
}
```

- [ ] **Step 3: Run them and see them fail**

Run: `go test ./internal/actions/ -run TestShadowSensed -count=1`
Expected: build failure, `undefined: SetShadowSenseContestForTest` (and the other new names).

- [ ] **Step 4: Extract the int-list decoder.** In `internal/characters/character.go`, after `MiscRound`:

```go
// MiscInts reads a list of ints stored in MiscData. A saved []int comes back
// from yaml as []any, so both shapes are read; anything else is no list.
func MiscInts(v any) []int {
	switch s := v.(type) {
	case []int:
		return s
	case []any:
		out := make([]int, 0, len(s))
		for _, e := range s {
			if n, ok := MiscRound(e); ok {
				out = append(out, int(n))
			}
		}
		return out
	}
	return nil
}
```

In `internal/characters/conditions.go`, `AmbientBandolierConditions` keeps its belt check and replaces the whole `switch` and the final `return nil` with:

```go
	return MiscInts(c.GetMiscData(AmbientBandolierMiscKey))
```

- [ ] **Step 5: Add the record and the seam** to `internal/actions/shadow.go` (add `"slices"` to the imports)

```go
// shadowSensedUsersKey holds, on a player quarry, the user ids of the players
// it has sensed shadowing it, each once. Saved for good (owner, answer 8).
const shadowSensedUsersKey = "shadow-sensed-users"

// sensedMobs holds the mob shadowers players have sensed: mob instance id,
// then the user ids that sensed it. Memory only, since an instance id does
// not outlive a restart.
var sensedMobs = map[int]map[int]bool{}

// shadowSenseContest is the contest behind ShadowSenseRoll. Production never
// repoints it.
var shadowSenseContest = combat.RunContest

// SetShadowSenseContestForTest swaps the sense contest, so a test can force
// its outcome, and returns a restore func for t.Cleanup.
//
// FOR TEST USE ONLY.
func SetShadowSenseContestForTest(runner func(float64, []contest.Entry) contest.Result) (restore func()) {
	prev := shadowSenseContest
	shadowSenseContest = runner
	return func() { shadowSenseContest = prev }
}

// rememberSensed records that target sensed shadower. Only a player target's
// sense is kept: only a player has the Followers setting, and only a player's
// followers catch up.
func rememberSensed(target, shadower Actor) {
	if !target.IsPlayer() {
		return
	}
	if !shadower.IsPlayer() {
		id := shadower.GetMobInstanceId()
		if sensedMobs[id] == nil {
			sensedMobs[id] = map[int]bool{}
		}
		sensedMobs[id][target.GetUserId()] = true
		return
	}
	c := target.GetCharacter()
	ids := characters.MiscInts(c.GetMiscData(shadowSensedUsersKey))
	if !slices.Contains(ids, shadower.GetUserId()) {
		c.SetMiscData(shadowSensedUsersKey, append(ids, shadower.GetUserId()))
	}
}

// ShadowSensedBy reports whether target has ever sensed shadower following it
// (it read shadowSensedLine). Seeing a shadower revealed does not count
// (owner, answer 8). A mob that no longer exists is dropped when read.
func ShadowSensedBy(target, shadower Actor) bool {
	if !target.IsPlayer() {
		return false
	}
	if shadower.IsPlayer() {
		return slices.Contains(characters.MiscInts(target.GetCharacter().GetMiscData(shadowSensedUsersKey)), shadower.GetUserId())
	}
	id := shadower.GetMobInstanceId()
	if mobs.GetInstance(id) == nil {
		ForgetSensedShadower(id)
		return false
	}
	return sensedMobs[id][target.GetUserId()]
}

// ForgetSensedShadower drops a dead mob from the sensed record.
func ForgetSensedShadower(mobInstanceId int) {
	delete(sensedMobs, mobInstanceId)
}
```

In `ShadowSenseRoll`, replace `combat.RunContest(` with `shadowSenseContest(`, and call `rememberSensed(target, shadower)` as the first line inside `if detected {`. Extend its doc comment: "A player target that senses it is remembered as having done so (ShadowSensedBy)."

- [ ] **Step 6: Update the two guards.** In `internal/combat/contest_site_guard_test.go`, rename the key `"internal/actions/shadow.go:ShadowSenseRoll"` to `"internal/actions/shadow.go:var shadowSenseContest"` and append to its reason: "; follow plan F3c moved it behind this test seam". In `TestShadowKeysLiveInActions`, the pattern becomes `` `shadow-(target-(user|mob)|sensed-users)` ``.

- [ ] **Step 7: Run and commit**

Run: `go test ./internal/actions/ ./internal/characters/ ./internal/combat/ ./internal/guards/ -count=1`
Expected: ok for all four.

```bash
git add internal/characters/character.go internal/characters/conditions.go internal/actions/shadow.go internal/actions/shadow_sensed_test.go internal/combat/contest_site_guard_test.go internal/guards/shadow_follow_guard_test.go
git commit -m "feat(follow): remember who a player has sensed shadowing them"
```

## Task 2: Followers off and a sensed shadower

**Files:** Modify `internal/actions/shadow.go`, `internal/actions/shadow_state_test.go`, `internal/follow/shadow.go`, `internal/follow/setting.go`, `internal/follow/step.go`, `internal/follow/listeners.go`, `internal/follow/listeners_test.go`, `internal/hooks/follow_shadow_test.go`. Create `internal/usercommands/follow_shadower_test.go`.

- [ ] **Step 1: Write the failing tests** in `internal/usercommands/follow_shadower_test.go`. They type the real commands in `followEngineScene`: Aliceia (1) is the quarry, Bobrick (2) the shadower.

```go
package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/contest"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/awareness"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

const (
	shakenOffText    = "Your quarry shakes you off. Your shadow ends."
	cantGetCloseText = "You can't get close enough to shadow them."
	beginShadowText  = "You begin shadowing"
	sensedShadowText = "You sense someone following close behind you."
)

func forceShadowSense(t *testing.T, sensed bool) {
	t.Helper()
	t.Cleanup(actions.SetShadowSenseContestForTest(func(float64, []contest.Entry) contest.Result {
		return contest.Result{Success: sensed}
	}))
}

func hide(t *testing.T, u *users.UserRecord) {
	t.Helper()
	r := state.TransitionReason{Trigger: "test"}
	u.Character.Awareness.ForceVisible(r)
	require.NoError(t, u.Character.Awareness.TransitionToConcealing(awareness.ConcealingData{}, r))
	u.Character.Awareness.ResolveConcealment(true, r)
	require.True(t, u.Character.IsHidden(), "fixture: hidden")
}

// shadowerScene is followEngineScene with Bobrick hidden and able to shadow.
func shadowerScene(t *testing.T) (alice, bob *users.UserRecord) {
	t.Helper()
	alice, bob, _ = followEngineScene(t)
	t.Cleanup(conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		actions.ShadowingConditionId: {ConditionId: actions.ShadowingConditionId, Name: "Shadowing", TriggerRate: "1 round", RoundInterval: 1, TriggerCount: 25},
	}))
	bob.Character.Skills = map[string]int{string(skills.Skullduggery): 3}
	hide(t, bob)
	return alice, bob
}

// shadowName has Bobrick type `shadow <name>`, off cooldown, then applies the
// conditions that queued. pump applies none, and hooks.ApplyConditions is out
// of this package's reach (hooks imports usercommands).
func shadowName(t *testing.T, bob *users.UserRecord, name string) map[int]string {
	t.Helper()
	delete(bob.Character.Cooldowns, skills.Skullduggery.String("shadow"))
	_, err := TryCommand("shadow", name, bob.UserId, events.CmdTyped)
	require.NoError(t, err)
	for _, e := range events.DrainQueuedByTypeForTest(events.Condition{}.Type()) {
		evt := e.(events.Condition)
		require.NoError(t, users.GetByUserId(evt.UserId).Character.AddCondition(evt.ConditionId, false))
	}
	return pump(t)
}

func shadowAlice(t *testing.T, bob *users.UserRecord) map[int]string {
	t.Helper()
	return shadowName(t, bob, "aliceia")
}

// shadowing: u holds a live shadow on some player.
func shadowing(u *users.UserRecord) bool {
	uid, _ := actions.ShadowTargetOf(u.Character)
	return uid != 0 && u.Character.HasCondition(actions.ShadowingConditionId)
}

// Section 2: at off, a sensed shadower loses you, with the cooldown, and you
// read nothing about it; they cannot start again until followers are on.
func TestFollowersOff_ASensedShadowerIsShakenOffAndRefused(t *testing.T) {
	_, bob := shadowerScene(t)
	forceShadowSense(t, true)
	told := shadowAlice(t, bob)
	require.Contains(t, told[1], sensedShadowText)
	require.True(t, shadowing(bob), "followers on: a sensed shadow carries on")

	delete(bob.Character.Cooldowns, skills.Skullduggery.String("shadow")) // so the cooldown below is the shake-off's
	told = setFollowers(t, 1, "off")
	require.False(t, shadowing(bob))
	require.Contains(t, told[2], shakenOffText)
	require.NotContains(t, told[1], "shadow")
	require.Positive(t, bob.Character.GetCooldown(skills.Skullduggery.String("shadow")))

	told = shadowAlice(t, bob)
	require.False(t, shadowing(bob))
	require.Contains(t, told[2], cantGetCloseText)
	require.NotContains(t, told[2], beginShadowText)
	require.Zero(t, bob.Character.GetCooldown(skills.Skullduggery.String("shadow")), "the refusal costs no cooldown")

	setFollowers(t, 1, "on")
	require.Contains(t, shadowAlice(t, bob)[2], beginShadowText)
}

// Section 2: an unsensed shadower carries on, unnoticed.
func TestFollowersOff_AnUnsensedShadowerCarriesOn(t *testing.T) {
	alice, bob := shadowerScene(t)
	forceShadowSense(t, false)
	shadowAlice(t, bob)

	told := setFollowers(t, 1, "off")
	require.True(t, shadowing(bob))
	require.NotContains(t, told[2], shakenOffText)

	told = walk(t, alice, "north")
	require.Equal(t, 2, bob.Character.RoomId, "still stepped after the quarry")
	require.NotContains(t, told[2], shakenOffText)
}

// Section 2: one sensed while followers are off loses you at that moment, on
// the opening roll too.
func TestFollowersOff_AShadowSensedAtItsStartEndsThere(t *testing.T) {
	_, bob := shadowerScene(t)
	setFollowers(t, 1, "off")
	forceShadowSense(t, true)
	told := shadowAlice(t, bob)
	require.Contains(t, told[2], beginShadowText)
	require.Contains(t, told[2], shakenOffText)
	require.False(t, shadowing(bob))
}

// A sensed shadower who was out of the game at off still holds a saved
// shadow. The quarry's next walk ends it and does not step them.
func TestFollowersOff_AWalkShakesOffASensedShadowerMissedAtOff(t *testing.T) {
	alice, bob := shadowerScene(t)
	forceShadowSense(t, true)
	shadowAlice(t, bob)
	alice.Character.FollowersOff = true // set without the command, as if Bobrick was offline

	told := walk(t, alice, "north")
	require.Equal(t, 1, bob.Character.RoomId)
	require.Contains(t, told[2], shakenOffText)
	require.False(t, shadowing(bob))
}

// Answer 8: seeing a revealed shadower is not sensing one.
func TestFollowersOff_ARevealedButUnsensedShadowerIsNotRefused(t *testing.T) {
	_, bob := shadowerScene(t)
	forceShadowSense(t, false)
	shadowAlice(t, bob)
	bob.Character.Awareness.ForceVisible(state.TransitionReason{Trigger: "test"})
	_, err := TryCommand("shadow", "stop", bob.UserId, events.CmdTyped)
	require.NoError(t, err)
	pump(t)
	setFollowers(t, 1, "off")
	hide(t, bob)
	told := shadowAlice(t, bob)
	require.Contains(t, told[2], beginShadowText)
	require.NotContains(t, told[2], shakenOffText)
	require.True(t, shadowing(bob), "the shadow holds")
}

// The record is for good, so someone Aliceia once sensed may now be shadowing
// someone else. Her setting does not touch that shadow.
func TestFollowersOff_ASensedShadowerOfSomeoneElseIsLeftAlone(t *testing.T) {
	alice, bob := shadowerScene(t)
	forceShadowSense(t, true)
	shadowAlice(t, bob)
	forceShadowSense(t, false)
	shadowName(t, bob, "cadwyn")
	delete(bob.Character.Cooldowns, skills.Skullduggery.String("shadow"))

	told := setFollowers(t, 1, "off")
	told2 := walk(t, alice, "north")
	require.NotContains(t, told[2]+told2[2], shakenOffText)
	uid, _ := actions.ShadowTargetOf(bob.Character)
	require.Equal(t, 3, uid)
	require.True(t, shadowing(bob))
	require.Zero(t, bob.Character.GetCooldown(skills.Skullduggery.String("shadow")))
}
```

Add to `internal/actions/shadow_sensed_test.go` (import `internal/events`):

```go
// A mob shadower sensed on its opening roll under Followers off is shaken off
// at once: no success for its behaviour tree, no condition 87 left queued or
// held (an earlier shadow's included), and the next try is refused.
func TestShadowSensed_AStartUnderFollowersOffLeavesNothingBehind(t *testing.T) {
	q := sensedQuarry(t)
	q.Character.FollowersOff = true
	m := liveShadowMob(t)
	addHiddenCondition(&m.Character)
	// It already holds a shadow on someone else (C17).
	m.Character.SetMiscData(shadowTargetUserKey, 7342)
	require.NoError(t, m.Character.AddCondition(ShadowingConditionId, false))
	sly := NewMobActorInRoom(m, newStealTestRoom())
	forceSense(t, true)
	events.DrainQueuedByTypeForTest(events.Condition{}.Type())

	got := Shadow(sly, ShadowOptions{TargetUserId: sensedQuarryId})
	require.False(t, got.Succeeded)
	require.True(t, got.Detected)
	require.Empty(t, events.DrainQueuedByTypeForTest(events.Condition{}.Type()), "condition 87 would land on an ended shadow")
	uid, mid := ShadowTargetOf(&m.Character)
	require.Zero(t, uid)
	require.Zero(t, mid)
	require.True(t, shadowConditionEnded(&m.Character))

	got = Shadow(sly, ShadowOptions{TargetUserId: sensedQuarryId})
	require.Equal(t, "sensed, followers off", got.Reason)
	require.False(t, got.OnCooldown)
}
```

and, at the end of `TestShadowSensed_APlayerShadowerSurvivesASave`:

```go
	// Both are back in the game: a new shadower object, still refused.
	q.Character.FollowersOff = true
	got := Shadow(newShadowPlayerActor(100, 3, true), ShadowOptions{TargetUserId: sensedQuarryId})
	require.Equal(t, "sensed, followers off", got.Reason)
```

Add to `internal/hooks/follow_shadow_test.go` (import `internal/contest`). The scene applies condition 87 directly, so these cover both shadower kinds on every path the engine drives:

```go
// Section 2: a sensed shadower, player or mob, is shaken off at `set
// followers off`, and by the quarry's next walk if it was missed then. It is
// not stepped.
func TestFollowShadow_FollowersOffShakesOffEachSensedKind(t *testing.T) {
	for _, atOff := range []bool{true, false} {
		for _, shadower := range shadowKinds {
			t.Run(fmt.Sprintf("atOff=%v, %s shadower", atOff, shadower), func(t *testing.T) {
				s := newShadowScene(t)
				t.Cleanup(func() { actions.ForgetSensedShadower(shadowSlyMob) })
				t.Cleanup(actions.SetShadowSenseContestForTest(func(float64, []contest.Entry) contest.Result {
					return contest.Result{Success: true}
				}))
				s.roomB.Lamp = rooms.LampPtr(60) // lit, so lost sight cannot be what ends the shadow
				s.place(shadowPlayer, true, s.roomB)
				s.place(shadower, false, s.roomB)
				c := s.sly(shadower)
				s.shadowTarget(c, shadowPlayer, false, true, true)
				follow.OnRoomChange(arrivalEvent(events.CauseWalk, shadower)) // sensed, followers on
				require.False(t, shadowEnded(c), "fixture: followers on, the shadow carries on")

				s.quarryUser.Character.FollowersOff = true
				if atOff {
					follow.FollowersSet(s.quarryUser)
				} else {
					follow.OnRoomChange(walkEvent(shadowPlayer, true, shadowRoomB, shadowRoomA))
				}

				require.True(t, shadowEnded(c))
				require.Positive(t, shadowCooldown(c))
				require.Empty(t, s.queued(shadower), "not stepped after the quarry")
				if shadower == shadowPlayer {
					require.Contains(t, strings.Join(events.DrainQueuedMessagesForTest(shadowSlyUser), ""), "Your quarry shakes you off.")
				}
			})
		}
	}
}
```

```go
// Section 2: a shadower sensed on arrival while its quarry's followers are
// off is shaken off there and then. Followers on, or unsensed, it carries on.
func TestFollowShadow_ArrivalSensedUnderFollowersOffEndsTheShadow(t *testing.T) {
	for _, tc := range []struct{ off, sensed bool }{{true, true}, {true, false}, {false, true}} {
		for _, shadower := range shadowKinds {
			t.Run(fmt.Sprintf("off=%v, sensed=%v, %s shadower", tc.off, tc.sensed, shadower), func(t *testing.T) {
				s := newShadowScene(t)
				t.Cleanup(func() { actions.ForgetSensedShadower(shadowSlyMob) })
				t.Cleanup(actions.SetShadowSenseContestForTest(func(float64, []contest.Entry) contest.Result {
					return contest.Result{Success: tc.sensed}
				}))
				s.quarryUser.Character.FollowersOff = tc.off
				s.place(shadowPlayer, true, s.roomB)
				s.place(shadower, false, s.roomB)
				c := s.sly(shadower)
				s.shadowTarget(c, shadowPlayer, false, true, true)

				follow.OnRoomChange(arrivalEvent(events.CauseWalk, shadower))

				ends := tc.off && tc.sensed
				require.Equal(t, ends, shadowEnded(c))
				require.Equal(t, ends, shadowCooldown(c) > 0)
			})
		}
	}
}
```

- [ ] **Step 2: Run them and see them fail**

Run: `go test ./internal/actions/ -run TestShadowSensed -count=1`, `go test ./internal/usercommands/ -run TestFollowersOff_ -count=1` and `go test ./internal/hooks/ -run "TestFollowShadow_(ArrivalSensed|FollowersOff)" -count=1`
Expected: FAIL in `AStartUnderFollowersOffLeavesNothingBehind`, `APlayerShadowerSurvivesASave` (its refusal), `ASensedShadowerIsShakenOffAndRefused`, `AShadowSensedAtItsStartEndsThere`, `AWalkShakesOffASensedShadowerMissedAtOff`, the `off=true, sensed=true` arrival cases and all four `FollowersOffShakesOffEachSensedKind` cases. `AnUnsensedShadowerCarriesOn`, `ARevealedButUnsensedShadowerIsNotRefused` and `ASensedShadowerOfSomeoneElseIsLeftAlone` already pass: they pin what must not change.

- [ ] **Step 3: The refusal and the shake-off** in `internal/actions/shadow.go`

```go
// The Followers-off lines for a sensed shadower (spec section 2, answer 9).
const (
	shadowShakenOffLine = "Your quarry shakes you off. Your shadow ends."
	shadowRefusedLine   = "You can't get close enough to shadow them."
)

// sensedUnderFollowersOff: quarry has Followers off and has sensed shadower,
// so shadower may not shadow it (spec section 2).
func sensedUnderFollowersOff(quarry, shadower Actor) bool {
	return quarry.GetCharacter().FollowersAreOff() && ShadowSensedBy(quarry, shadower)
}

// ShakeOffSensed ends shadower's live shadow on quarry when quarry has
// Followers off and has sensed it: the cooldown and shadowShakenOffLine. The
// quarry reads nothing. Reports whether it did.
func ShakeOffSensed(shadower, quarry Actor) bool {
	if !sensedUnderFollowersOff(quarry, shadower) {
		return false
	}
	c := shadower.GetCharacter()
	if userId, _ := ShadowTargetOf(c); userId != quarry.GetUserId() || !c.HasCondition(ShadowingConditionId) {
		return false
	}
	EndShadow(shadower, shadowShakenOffLine)
	return true
}

// ShakeOffSensedShadowers is ShakeOffSensed for everyone quarry has sensed,
// wherever they are. It walks the record, never the world.
func ShakeOffSensedShadowers(quarry *users.UserRecord) {
	if quarry == nil || !quarry.Character.FollowersAreOff() {
		return
	}
	q := NewUserActor(quarry)
	for _, id := range characters.MiscInts(quarry.Character.GetMiscData(shadowSensedUsersKey)) {
		if u := users.GetByUserId(id); u != nil {
			ShakeOffSensed(NewUserActor(u), q)
		}
	}
	for id, by := range sensedMobs {
		if !by[quarry.UserId] {
			continue
		}
		if m := mobs.GetInstance(id); m != nil {
			ShakeOffSensed(NewMobActor(m), q)
		} else {
			ForgetSensedShadower(id)
		}
	}
}
```

In `Shadow`, between the target check and `cfg := configs.GetBalanceConfig()`:

```go
	// A quarry with Followers off that has sensed this actor refuses it. Asked
	// before the cooldown, so the refusal costs none.
	if opts.TargetMobInstanceId == 0 {
		if q := users.GetByUserId(opts.TargetUserId); q != nil && sensedUnderFollowersOff(NewUserActor(q), actor) {
			actor.SendText(messaging.CategoryRefusal, shadowRefusedLine)
			return ShadowResult{Reason: "sensed, followers off"}
		}
	}
```

In `shadowPlayer`, delete the `actor.AddCondition(ShadowingConditionId, "skill")` line, keep `room := actor.GetRoom()`, and replace everything from `detected :=` to the end of the function:

```go
	target := NewUserActorInRoom(targetUser, room)
	detected := ShadowSenseRoll(actor, target, room)
	result := ShadowResult{
		Detected:   detected,
		TargetName: targetUser.Character.Name,
	}
	// Decided before the Shadowing condition is queued: queued first, it would
	// land on a shadow that had already ended. EndShadow also drops the
	// condition an earlier shadow may still hold.
	if sensedUnderFollowersOff(target, actor) {
		EndShadow(actor, shadowShakenOffLine)
		result.Reason = "shaken off"
		return result
	}
	actor.AddCondition(ShadowingConditionId, "skill")
	result.Succeeded = true
	return result
}
```

- [ ] **Step 4: The engine's callers**

`internal/follow/shadow.go`, the end of `shadowArrival` (its comment gains "; one sensed under Followers off is shaken off"):

```go
	actions.ShadowSenseRoll(shadower, target, dest)
	actions.ShakeOffSensed(shadower, target)
```

`internal/follow/setting.go` (import `internal/actions`), in `FollowersSet`, before `dropCatchUpsLedBy(leader)`:

```go
		actions.ShakeOffSensedShadowers(u)
```

`internal/follow/step.go`, in `case events.CauseWalk:` after `off := followersOff(mover)`:

```go
		if off {
			// A sensed shadower that was out of the game at off still holds
			// its shadow. End it before listing, so it is listed by its next
			// kind, if any.
			actions.ShakeOffSensedShadowers(mover.User())
		}
```

In the loop below, the comment's last clause becomes "and not a hidden shadower: a sensed one was shaken off above, and an unsensed one carries on unnoticed".

`internal/follow/listeners.go` (import `internal/actions`), in `onMobDeath` after `endTrack(w)`:

```go
		actions.ForgetSensedShadower(evt.InstanceId)
```

Add to `internal/follow/listeners_test.go` (import `actions`, `characters`, `contest`, `mobs`, `rooms`, `users` where missing):

```go
// Spec 1.1, MobDeath: a dead mob is forgotten as a sensed shadower.
func TestListeners_AMobsDeathForgetsItAsASensedShadower(t *testing.T) {
	t.Cleanup(ResetForTest())
	t.Cleanup(events.SwapListenersForTest())
	RegisterListeners()
	t.Cleanup(actions.SetShadowSenseContestForTest(func(float64, []contest.Entry) contest.Result {
		return contest.Result{Success: true}
	}))
	m := &mobs.Mob{InstanceId: 9791, Character: *characters.New()}
	mobs.SetInstanceForTest(9791, m)
	t.Cleanup(func() { mobs.SetInstanceForTest(9791, nil) })
	quarry := actions.NewUserActor(users.NewTestUser(9792, "kessa", "Kessa", 0))
	sly := actions.NewMobActor(m)
	actions.ShadowSenseRoll(sly, quarry, &rooms.Room{RoomId: 9793, Lamp: rooms.LampPtr(60)})
	require.True(t, actions.ShadowSensedBy(quarry, sly), "fixture: sensed")

	events.DoListeners(events.MobDeath{InstanceId: 9791})

	require.False(t, actions.ShadowSensedBy(quarry, sly), "the instance still exists here, so only the listener can have dropped it")
}
```

- [ ] **Step 5 (question 1, answer A only): one end line.** In `EndShadow`, `ClearShadow(char)` becomes `DropShadow(char)`, and the doc comments of `EndShadow` and `DropShadow` say the Shadowing end line is not printed because the reason replaces it. Add to `internal/actions/shadow_state_test.go`:

```go
// #1063: a shadow that ends with a reason prints the reason alone.
// DiscardCondition removes condition 87 at once, so no prune narrates it.
func TestEndShadow_DiscardsTheConditionSoOnlyTheReasonPrints(t *testing.T) {
	seedShadowingCondition(t)
	u := users.NewTestUser(7323, "single", "Single", 0)
	u.Character = shadowingChar(t)
	EndShadow(NewUserActor(u), "You stop shadowing your target.")
	if u.Character.HasCondition(ShadowingConditionId) {
		t.Error("condition 87 is still held, so the prune will print its end line too")
	}
}
```

- [ ] **Step 6: Run and commit**

Run: `go test ./internal/actions/ ./internal/follow/ ./internal/hooks/ ./internal/guards/ ./internal/usercommands/ -count=1`
Expected: ok for all five.

```bash
git add internal/actions/shadow.go internal/actions/shadow_sensed_test.go internal/actions/shadow_state_test.go internal/follow/shadow.go internal/follow/setting.go internal/follow/step.go internal/follow/listeners.go internal/follow/listeners_test.go internal/hooks/follow_shadow_test.go internal/usercommands/follow_shadower_test.go
git commit -m "feat(follow): followers off shakes off a sensed shadower"
```

## Task 3: An unsensed shadower's one-room catch-up

**Files:** Modify `internal/follow/shadow.go`, `internal/follow/catchup.go`, `internal/follow/setting.go`, `internal/follow/catchup_test.go`, `internal/usercommands/follow_shadower_test.go`, `internal/guards/follow_fork_guard_test.go`.

- [ ] **Step 1: Write the failing tests.** Spec 4.2 asks for the party and `follow` catch-up tests for a shadower too. Two do not apply: "read no go-after line" replaces the line's own test, and lost sight ends a shadow (answer 3), so there is no link to keep. Add to `internal/usercommands/follow_shadower_test.go` (import `characters`, `follow`, `gamelock`, `rooms`, `strings`):

```go
var bobWho = follow.Who{UserId: 2}

// heldShadower: Bobrick shadows Aliceia, unsensed, and is held by the quest
// lock as she walks north.
func heldShadower(t *testing.T) (alice, bob *users.UserRecord) {
	t.Helper()
	alice, bob = shadowerScene(t)
	forceShadowSense(t, false)
	shadowAlice(t, bob)
	bob.SetTempData(`questSequenceLock`, lockMsg)
	walk(t, alice, "north")
	require.Equal(t, 1, bob.Character.RoomId, "fixture: held back")
	return alice, bob
}

// Spec 1.5a for shadow: an unsensed shadower who could not walk goes after
// the quarry next door, with no line of its own, with followers on or off.
func TestFollowEngine_AnUnsensedShadowerGoesAfterItsQuarry(t *testing.T) {
	for _, word := range []string{"on", "off"} {
		_, bob := heldShadower(t)
		setFollowers(t, 1, word)
		require.True(t, follow.HasCatchUpForTest(bobWho), "followers %s: the record is kept", word)
		bob.SetTempData(`questSequenceLock`, "")
		newRound(t)
		told := pump(t)
		require.Equal(t, 2, bob.Character.RoomId, "followers %s", word)
		require.NotContains(t, told[2], goAfterLine, "a shadower's catch-up is silent")
	}
}

// Too tired to step: nothing is said while waiting, and rest lets them go.
func TestFollowEngine_ATiredShadowerGoesAfterItsQuarryOnceRested(t *testing.T) {
	alice, bob := shadowerScene(t)
	forceShadowSense(t, false)
	shadowAlice(t, bob)
	const steep = "followtestscree" // as TestFollowEngine_CatchUpOnTheSweepAfterRest
	biomes := map[string]*rooms.BiomeInfo{steep: {BiomeId: steep, MovementCost: 2.5}}
	if city, ok := rooms.GetBiome("city"); ok {
		biomes["city"] = city
	}
	t.Cleanup(rooms.SeedBiomesForTest(biomes))
	rooms.LoadRoom(2).Biome = steep
	bob.Character.Stamina = 0
	walk(t, alice, "north")
	require.Equal(t, 1, bob.Character.RoomId)
	newRound(t)
	require.Empty(t, pump(t)[2], "silent while waiting")

	bob.Character.Stamina = bob.Character.EffectivePoolMax(characters.PoolStamina)
	newRound(t)
	pump(t)
	require.Equal(t, 2, bob.Character.RoomId)
}

// A quarry who walks on drops the record and keeps the shadow.
func TestFollowEngine_AQuarryWhoMovesOnDropsTheShadowersCatchUp(t *testing.T) {
	alice, bob := heldShadower(t)
	walk(t, alice, "north")
	require.False(t, follow.HasCatchUpForTest(bobWho))
	require.True(t, shadowing(bob))
}

// A locked door on the catch-up step prints once and drops the record.
func TestFollowEngine_AnExitRefusalOnAShadowersCatchUpPrintsOnce(t *testing.T) {
	const lockedLine = "That way is locked."
	_, bob := heldShadower(t)
	r1 := rooms.LoadRoom(1)
	locked := r1.Exits["north"]
	locked.Lock = gamelock.Lock{Difficulty: 10}
	r1.Exits["north"] = locked
	bob.SetTempData(`questSequenceLock`, "")
	newRound(t)
	told := pump(t)
	require.Equal(t, 1, strings.Count(told[2], lockedLine))
	newRound(t)
	require.NotContains(t, pump(t)[2], lockedLine)
	require.Equal(t, 1, bob.Character.RoomId)
	require.True(t, shadowing(bob))
}

// Spec 1.5a: a sensed shadower gets no catch-up.
func TestFollowEngine_ASensedShadowerGetsNoCatchUp(t *testing.T) {
	alice, bob := shadowerScene(t)
	forceShadowSense(t, true)
	shadowAlice(t, bob)
	bob.SetTempData(`questSequenceLock`, lockMsg)
	walk(t, alice, "north")
	require.False(t, follow.HasCatchUpForTest(bobWho))
	require.True(t, shadowing(bob), "the shadow itself is kept")
}

// A shadower who is also in the party and is revealed while waiting is a
// party member again, and followers off holds a party member.
func TestFollowersOff_HoldsAPartyMemberWhoseShadowWasRevealed(t *testing.T) {
	_, bob := heldShadower(t)
	joinParty(t, 1, 2)
	setFollowers(t, 1, "off")
	require.True(t, follow.HasCatchUpForTest(bobWho), "fixture: the shadow record outlives off")

	bob.Character.Awareness.ForceVisible(state.TransitionReason{Trigger: "test"})
	bob.SetTempData(`questSequenceLock`, "")
	newRound(t)
	pump(t)
	require.Equal(t, 1, bob.Character.RoomId)
	require.False(t, follow.HasCatchUpForTest(bobWho))
}
```

Add to `internal/follow/catchup_test.go` (import `actions`, `contest`):

```go
// A mob shadower that cannot walk keeps a record until its quarry senses it.
func TestKeepCatchUp_AMobShadowerWhileUnsensed(t *testing.T) {
	alice, m, _, _ := helperScene(t)
	t.Cleanup(func() { actions.ForgetSensedShadower(m.InstanceId) })
	require.NoError(t, m.Character.AddCondition(helperRootCondId, false))
	w := Who{MobInstanceId: m.InstanceId}
	s := step{round: 1, leader: Who{UserId: 1}, kind: KindShadow, exit: "north", fromRoom: 1, toRoom: 2}

	keepCatchUp(w, s)
	require.Contains(t, catchUps, w, "unsensed: a record")

	ResetForTest()
	t.Cleanup(actions.SetShadowSenseContestForTest(func(float64, []contest.Entry) contest.Result {
		return contest.Result{Success: true}
	}))
	actions.ShadowSenseRoll(actions.NewMobActor(m), actions.NewUserActor(alice), rooms.LoadRoom(1))
	keepCatchUp(w, s)
	require.Empty(t, catchUps, "sensed: no record")
}
```

Then change the pinned case. In `TestKeepCatchUp_WhoGetsARecord`, delete the `{"kind shadow", ...}` row and make the positive loop `[]Kind{KindFollow, KindParty, KindShadow}`, with the message "a held player follower of a player gets a record (a shadower while unsensed)". Add `"tryCatchUp"` to `followersGateConsumers` and replace the last sentence of its comment with: "tryCatchUp asks too: an unsensed shadower's record outlives off, and a revealed shadower may be a party member, whom off holds."

- [ ] **Step 2: Run and see them fail**

Run: `go test ./internal/follow/ -run TestKeepCatchUp -count=1`, `go test ./internal/guards/ -run TestFollowFork_FollowersOffHasOneGate -count=1`, then `go test ./internal/usercommands/ -run "Shadower|HoldsAPartyMember" -count=1`
Expected: FAIL: no record for kind shadow, player or mob; "tryCatchUp does not ask followersOff(...)"; and in usercommands the goes-after, rested, exit-refusal and party-member tests. `ASensedShadowerGetsNoCatchUp` and `AQuarryWhoMovesOnDropsTheShadowersCatchUp` already pass, since no shadower has a record yet.

- [ ] **Step 3: Implement.** In `internal/follow/shadow.go`:

```go
// sensedBy: quarry has sensed shadower (actions.ShadowSensedBy). The record
// check reads no room.
func sensedBy(quarry, shadower Who) bool {
	q, s := actorIn(quarry, nil), actorIn(shadower, nil)
	return q != nil && s != nil && actions.ShadowSensedBy(q, s)
}
```

In `internal/follow/catchup.go`, `mayCatchUp`'s comment ends "and shadow (player or mob) while its quarry has not sensed it", and its switch gains:

```go
	case KindShadow:
		return !sensedBy(s.leader, w)
```

In `keepCatchUp`:

```go
	if s.kind != KindShadow && followersOff(s.leader) {
		return // Followers off keeps no one-room record but an unsensed shadower's (spec 1.5a)
	}
```

In `tryCatchUp`, replace from `k, linked := kindOf(w, s.leader)` through `s.kind = k // the link as it stands now`:

```go
	k, linked := kindOf(w, s.leader)
	s.kind = k // the link as it stands now
	// Followers off holds every kind but an unsensed shadower, and a record
	// can change kind while it waits: a revealed shadower may be a party
	// member.
	if !linked || !mayCatchUp(w, s) || (k != KindShadow && followersOff(s.leader)) {
		delete(catchUps, w)
		return
	}
```

and the go-after line becomes:

```go
	// A shadower goes silently, as every shadow step does.
	if u := w.User(); u != nil && s.kind != KindShadow {
		sendGoAfterLine(u, leader.Character)
	}
```

After `dropCatchUpsLedBy`, whose comment drops "or Followers off":

```go
// dropHeldCatchUps removes the records Followers off holds: every one leader
// leads but a shadower's. Run after the sensed shadowers are shaken off, so
// any shadower left is unsensed (spec 1.5a "Dropped").
func dropHeldCatchUps(leader Who) {
	for w, s := range catchUps {
		if s.leader != leader {
			continue
		}
		if k, ok := kindOf(w, leader); !ok || k != KindShadow {
			delete(catchUps, w)
		}
	}
}
```

In `FollowersSet`, `dropCatchUpsLedBy(leader)` becomes `dropHeldCatchUps(leader)`.

- [ ] **Step 4: Run and commit**

Run: `go test ./internal/follow/ ./internal/hooks/ ./internal/guards/ ./internal/usercommands/ -count=1`
Expected: ok for all four.

Prove the gate test bites: with Edit, delete `|| (k != KindShadow && followersOff(s.leader))`, run `go test ./internal/usercommands/ -run HoldsAPartyMember -count=1`, see it FAIL with Bobrick in room 2, then put that exact text back with Edit.

```bash
git add internal/follow/shadow.go internal/follow/catchup.go internal/follow/setting.go internal/follow/catchup_test.go internal/usercommands/follow_shadower_test.go internal/guards/follow_fork_guard_test.go
git commit -m "feat(follow): an unsensed shadower goes after its quarry one room on"
```

## Task 4: Help, docs, gates, review, PR

- [ ] **Step 1: Help** (80 columns, no dashes). `shadow.template`, after "they are being followed.":

```
Anyone who has ever sensed you can shake you off by turning their
followers off, and you can't shadow them again until they turn
followers back on. If they have not sensed you and you could not move
when they left, you go after them if they stop in the next room.
```

Its "See also" row gains `<ansi fg="command">help set</ansi>`. `set.template`, the followers entry, after "with you.": "Anyone you sensed shadowing you loses you."

- [ ] **Step 2: Docs.** `internal/actions/context.md` (Shadow: the record, the seam, the refusal, the shake-off); `internal/follow/context.md` (Shadow, Followers and catch-up sections; remove "until F3c"); `internal/characters/context.md` (`MiscInts`); `docs/README.md` rows for the two new test files. Spec 1.3 step 4: "for a hidden shadower until F3c" becomes "for a hidden shadower, who is shaken off if sensed and carries on if not". Spec 1.5a "Dropped": "the leader turns Followers off (paused followers do not catch up)" gains "except an unsensed shadower's record, since they carry on (section 2)". `docs/PATCH_NOTES.md`, a follow entry dated the build day:

```
- If you have sensed someone shadowing you, set followers off now shakes
  them off, and they can't shadow you again until you set followers on.
  Someone you never sensed stays on your trail.
- If you are shadowing someone who has not sensed you and you could not
  move when they left, you now go after them if they stop in the next room.
```

Under answer A to question 1, add: "- When your shadow ends, you read one line saying why, not two."

- [ ] **Step 3: Gates.** `gofmt -l internal/ modules/` (empty), `go build ./...`, `go vet ./...`, `bash tools/lint.sh` (0 issues), `go test ./... -count=1` (no failures), and the boot check on private ports per `dogmud-shipping`.

- [ ] **Step 4: Review and PR.** Commit the docs by name. Skeptics CAR on `origin/master..HEAD` with this plan and the spec; verify each finding against source; log the run in field-feedback. Open the PR with `--repo pruuk/DOGMud`, title "feat(follow): F3c, the sensed shadower", body "Part of #779. Part of #1063." After the merge, close #1063 by hand with a line naming the PR, and comment on #779 (`dogmud-shipping`, "After every merge"). Merge on green: the owner waived the hands-on test (answer 3).
