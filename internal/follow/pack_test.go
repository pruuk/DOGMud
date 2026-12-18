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

	// The pack's own check is asked before the fight: one that may never
	// wander leaves the pack, fighting or not.
	m.MaxWander = 0
	require.Zero(t, StepPack(alpha, square, "north", 2, nil))
	require.Empty(t, events.DrainQueuedInputsForTest(502))
	require.Zero(t, m.PackAlphaId)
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
