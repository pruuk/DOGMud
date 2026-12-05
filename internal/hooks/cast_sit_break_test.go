package hooks

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/spells"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/activity"
	"github.com/GoMudEngine/GoMud/internal/state/position"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Sitting disrupts a cast (plan 3e, owner ruling E9). Before the SitBroke
// flag, processFoldRound fell through to GrappleBroke for a sitter, so a
// seated caster read "You cannot hold the fold while grappled!".

// seatCaster sits c down and starts a cast of spellId, with a Willpower of 1
// so the position contest almost always breaks.
func seatCaster(c *characters.Character, spellId string) {
	c.Stats.Willpower.ValueAdj = 1
	if c.Position == nil {
		c.Position = position.NewMachine()
	}
	r := state.TransitionReason{Trigger: "test_setup"}
	c.Position.ForceStanding(r)
	_ = c.Position.TransitionToSitting(r)
	c.Activity = activity.NewMachine()
	_ = c.Activity.TransitionToCasting(
		activity.CastingData{SpellId: spellId},
		state.TransitionReason{Trigger: activity.TriggerCastBegin},
	)
}

func TestProcessFoldRound_SitterBreaksAsSitting(t *testing.T) {
	t.Cleanup(spells.SeedSpellsForTest(map[string]*spells.SpellData{
		"sparks": {SpellId: "sparks", BaseFolds: 4},
	}))

	broke := false
	for i := 0; i < 200 && !broke; i++ {
		ch := newCastingChar("sparks")
		ch.HealthMax.Value = 100
		seatCaster(ch, "sparks")
		require.True(t, ch.IsSitting())
		res := processFoldRound(ch)
		assert.False(t, res.GrappleBroke, "a sitter is never told it was grappled")
		assert.False(t, res.ProneBroke, "a sitter is not prone")
		assert.False(t, res.PositionBroke, "sitting is a named position")
		broke = res.SitBroke
	}
	assert.True(t, broke, "a Wil-1 caster folding while sitting should break within 200 rounds")
}

func TestHandlePlayerFoldCasting_SitterReadsTheSittingLine(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	u := users.GetByUserId(1)
	u.Character.Health = 100
	u.Character.HealthMax.Value = 100

	var own []string
	for range 200 {
		seatCaster(u.Character, "sparks")
		handlePlayerFoldCasting(u, 1)
		own = append(own, events.DrainQueuedMessagesForTest(1)...)
		if strings.Contains(strings.Join(own, "\n"), "shift where you sit") {
			break
		}
	}
	all := strings.Join(own, "\n")
	assert.Contains(t, all, "You lose your concentration as you shift where you sit!")
	assert.NotContains(t, all, "grappled", "a sitter's broken cast never claims a grapple")
}

func TestHandleMobFoldCasting_SitterBreaksConcentration(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	rooms.LoadRoom(1).Lamp = rooms.LampPtr(90)
	mob := mobs.GetInstance(100)

	var heard []string
	for range 200 {
		seatCaster(&mob.Character, "sparks")
		handleMobFoldCasting(mob, rooms.LoadRoom(1))
		heard = append(heard, events.DrainQueuedMessagesForTest(1)...)
		if strings.Contains(strings.Join(heard, "\n"), "concentration breaks") {
			break
		}
	}
	assert.Contains(t, strings.Join(heard, "\n"), "concentration breaks",
		"a sitting mob's broken cast reads to the room")
}
