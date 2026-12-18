package actions

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/contest"
	"github.com/GoMudEngine/GoMud/internal/events"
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

// The record holds everyone the quarry has sensed, and one `set followers off`
// ends every one of their shadows.
func TestShadowSensed_EveryShadowerIsRecordedAndShakenOff(t *testing.T) {
	q := sensedQuarry(t)
	const rookId = 7002
	slyUser := users.NewTestUser(sensedSlyId, "sly", "Sly", 0)
	rook := users.NewTestUser(rookId, "rook", "Rook", 0)
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{sensedQuarryId: q, sensedSlyId: slyUser, rookId: rook}))
	m := liveShadowMob(t)
	quarry := NewUserActor(q)
	shadowers := []Actor{NewUserActor(slyUser), NewUserActor(rook), NewMobActor(m)}

	forceSense(t, true)
	for _, s := range shadowers {
		s.GetCharacter().SetMiscData(shadowTargetUserKey, sensedQuarryId)
		require.NoError(t, s.GetCharacter().AddCondition(ShadowingConditionId, false))
		require.True(t, ShadowSenseRoll(s, quarry, newStealTestRoom()))
	}
	for _, s := range shadowers {
		require.True(t, ShadowSensedBy(quarry, s), "%s is recorded", s.GetName())
	}
	require.Equal(t, []int{sensedSlyId, rookId}, characters.MiscInts(q.Character.GetMiscData(shadowSensedUsersKey)))

	q.Character.FollowersOff = true
	ShakeOffSensedShadowers(q)
	for _, s := range shadowers {
		uid, _ := ShadowTargetOf(s.GetCharacter())
		require.Zero(t, uid, "%s lost the quarry", s.GetName())
		require.False(t, s.GetCharacter().HasCondition(ShadowingConditionId), "%s's shadow ended", s.GetName())
	}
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

	// Both are back in the game: a new shadower object, still refused.
	q.Character.FollowersOff = true
	got := Shadow(newShadowPlayerActor(100, 3, true), ShadowOptions{TargetUserId: sensedQuarryId})
	require.Equal(t, "sensed, followers off", got.Reason)
}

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
