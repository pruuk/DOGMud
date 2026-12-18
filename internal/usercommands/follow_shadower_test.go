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
