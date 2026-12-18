package usercommands

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/contest"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/follow"
	"github.com/GoMudEngine/GoMud/internal/gamelock"
	"github.com/GoMudEngine/GoMud/internal/rooms"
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
	require.NotContains(t, told[1], "Bobrick", "the setting names no hidden shadower")
	requireNoShadowLine(t, told[1])

	told = walk(t, alice, "north")
	require.Equal(t, 2, bob.Character.RoomId, "still stepped after the quarry")
	require.NotContains(t, told[2], shakenOffText)
	requireNoShadowLine(t, told[1])
}

// requireNoShadowLine: what the quarry read holds no line of the shadow's own.
// It never asks for the shadower's name: after an arrival, entry detection may
// rightly name a shadower the quarry spots.
func requireNoShadowLine(t *testing.T, quarryRead string) {
	t.Helper()
	for _, line := range []string{sensedShadowText, shakenOffText, goAfterLine} {
		require.NotContains(t, quarryRead, line, "the quarry is told nothing of an unsensed shadower")
	}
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
		told := setFollowers(t, 1, word)
		require.NotContains(t, told[1], "Bobrick", "followers %s: the setting names no hidden shadower", word)
		requireNoShadowLine(t, told[1])
		requireGoesAfterSilently(t, bob, "followers "+word+" after the walk")
	}
}

// Off is a standing setting: with Followers off before the quarry walks, a
// held, unsensed shadower still gets its record and goes after the quarry.
func TestFollowersOff_AShadowerHeldWhileTheyAreOffStillGoesAfterItsQuarry(t *testing.T) {
	alice, bob := shadowerScene(t)
	forceShadowSense(t, false)
	shadowAlice(t, bob)
	setFollowers(t, 1, "off")
	bob.SetTempData(`questSequenceLock`, lockMsg)
	told := walk(t, alice, "north")
	require.Equal(t, 1, bob.Character.RoomId, "fixture: held back")
	requireNoShadowLine(t, told[1])
	requireGoesAfterSilently(t, bob, "followers off before the walk")
}

// requireGoesAfterSilently: Bobrick, held next door to Aliceia, has a catch-up
// record and, once free, goes after her with no line to either of them.
func requireGoesAfterSilently(t *testing.T, bob *users.UserRecord, when string) {
	t.Helper()
	require.True(t, follow.HasCatchUpForTest(bobWho), "%s: the record is kept", when)
	bob.SetTempData(`questSequenceLock`, "")
	newRound(t)
	told := pump(t)
	require.Equal(t, 2, bob.Character.RoomId, when)
	require.NotContains(t, told[2], goAfterLine, "a shadower's catch-up is silent")
	requireNoShadowLine(t, told[1])
}

// Too tired to step: nothing is said while waiting, and rest lets them go.
func TestFollowEngine_ATiredShadowerGoesAfterItsQuarryOnceRested(t *testing.T) {
	alice, bob := shadowerScene(t)
	forceShadowSense(t, false)
	shadowAlice(t, bob)
	// Condition 87's Validate rebuilt the pools from the test config's zero
	// knobs, leaving a maximum too small to ever pay for the steep step.
	bob.Character.StaminaMax.Value = 100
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

// Owner answer 2: one sensing blocks the catch-up on that quarry for good,
// even in a fresh shadow it has not sensed.
func TestFollowEngine_AShadowerOnceSensedGetsNoCatchUpInAFreshShadow(t *testing.T) {
	alice, bob := shadowerScene(t)
	forceShadowSense(t, true)
	require.Contains(t, shadowAlice(t, bob)[1], sensedShadowText, "fixture: sensed once")
	_, err := TryCommand("shadow", "stop", bob.UserId, events.CmdTyped)
	require.NoError(t, err)
	pump(t)
	require.False(t, shadowing(bob), "fixture: the sensed shadow is over")

	forceShadowSense(t, false)
	told := shadowAlice(t, bob)
	require.Contains(t, told[2], beginShadowText)
	require.NotContains(t, told[1], sensedShadowText, "fixture: the fresh shadow is unsensed")
	require.True(t, shadowing(bob), "the fresh shadow started")

	bob.SetTempData(`questSequenceLock`, lockMsg)
	walk(t, alice, "north")
	require.Equal(t, 1, bob.Character.RoomId, "fixture: held back")
	require.False(t, follow.HasCatchUpForTest(bobWho), "sensed once, no catch-up ever")
	require.True(t, shadowing(bob), "the shadow itself is kept")

	require.Contains(t, setFollowers(t, 1, "off")[2], shakenOffText)
	require.False(t, shadowing(bob), "the record still shakes them off")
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
