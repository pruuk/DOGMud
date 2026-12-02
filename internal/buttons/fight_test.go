package buttons

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/stretchr/testify/require"
)

// K19: the fight record lasts the fight. A build in the fight keeps it; the
// first build after the fight ends it (no event marks a fight's end for the
// deck, S12, and the deck builds every round); Forget drops it. FightOf
// hands out a copy, so a caller cannot change the record in place.
func TestFight_LastsTheFightAndNoLonger(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	uid := viewer.UserId
	_, ok := FightOf(uid)
	require.False(t, ok, "no fight, no record")

	startFight(t, viewer)
	want := Fight{Moves: []string{"bash", "trip", "kick", "grapple"}, Context: []string{"taunt", ""}}
	SetFight(uid, want)
	BuildTop(ctxFor(viewer, room, upright))
	got, ok := FightOf(uid)
	require.True(t, ok, "a build in the fight keeps the record")
	require.Equal(t, want, got)
	got.Moves[0] = "fire"
	again, _ := FightOf(uid)
	require.Equal(t, "bash", again.Moves[0], "FightOf hands out a copy")

	viewer.Character.CombatPhase.ForceIdle(state.TransitionReason{})
	require.False(t, viewer.Character.IsInCombat(), "premise: the fight is over")
	_, ok = FightOf(uid)
	require.True(t, ok, "premise: only a build ends the record")
	BuildTop(ctxFor(viewer, room, upright))
	_, ok = FightOf(uid)
	require.False(t, ok, "the first build out of the fight ends it")

	SetFight(uid, Fight{Moves: []string{"bash"}})
	BuildTop(ctxFor(viewer, nil, upright))
	_, ok = FightOf(uid)
	require.False(t, ok, "a build with no room still ends it")

	SetFight(uid, Fight{Moves: []string{"bash"}})
	Forget(uid)
	_, ok = FightOf(uid)
	require.False(t, ok, "Forget drops it")
}

// K19: EndFight on a player with no record does nothing and makes none.
func TestEndFight_WithNoRecordMakesNone(t *testing.T) {
	EndFight(984401)
	mu.Lock()
	_, made := heldBy[984401]
	mu.Unlock()
	require.False(t, made)
}
