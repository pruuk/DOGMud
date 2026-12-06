package actions

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/stretchr/testify/require"
)

// newShoutRecordActor builds a bare character with the rhetoric and charisma
// the magnitude formula reads, mirroring newRhetoricActor's fixture shape.
func newShoutRecordActor(rhetoric int, charisma int) *characters.Character {
	char := characters.New()
	char.Skills[string(skills.Rhetoric)] = rhetoric
	char.Stats.Charisma.ValueAdj = charisma
	return char
}

// TestApplyWarcryEffectAppliesOneRecord pins that the warcry applier now
// writes exactly one record, holding the exact round count and a damage
// multiplier of 1 + bonus, rather than a state flag plus a separate record
// (the pre-unification shape, before slice 1 folded both into one condition).
func TestApplyWarcryEffectAppliesOneRecord(t *testing.T) {
	defer conditions.SeedConditionRecordsForTest()()

	char := newShoutRecordActor(30, 100)
	bonus, duration := ApplyWarcryEffect(char)

	require.GreaterOrEqual(t, bonus, 0.05)
	require.LessOrEqual(t, bonus, 0.20)
	require.Equal(t, 25, duration)
	require.Equal(t, 25, char.Conditions.TriggersLeft(conditions.ConditionIdWarcry))
	require.InDelta(t, 1.0+bonus, char.Conditions.Effect(conditions.EffectDamageMult), 1e-9)
	require.Len(t, char.Conditions.List, 1, "warcry must apply exactly one condition record")
}

// TestApplyRallyEffectAppliesOneRecord mirrors the warcry pin for rally's
// defense multiplier.
func TestApplyRallyEffectAppliesOneRecord(t *testing.T) {
	defer conditions.SeedConditionRecordsForTest()()

	char := newShoutRecordActor(30, 100)
	bonus, duration := ApplyRallyEffect(char)

	require.GreaterOrEqual(t, bonus, 0.05)
	require.LessOrEqual(t, bonus, 0.20)
	require.Equal(t, 25, duration)
	require.Equal(t, 25, char.Conditions.TriggersLeft(conditions.ConditionIdRally))
	require.InDelta(t, 1.0+bonus, char.Conditions.Effect(conditions.EffectDefenseMult), 1e-9)
	require.Len(t, char.Conditions.List, 1, "rally must apply exactly one condition record")
}

// The shouts' rounds come from the balance knobs, not a literal: a retuned
// RallyDurationRounds or WarcryDurationRounds is what the record holds.
func TestShoutDurationsReadTheBalanceKnobs(t *testing.T) {
	defer conditions.SeedConditionRecordsForTest()()
	cfg := configs.GetConfig()
	cfg.Balance.RallyDurationRounds, cfg.Balance.WarcryDurationRounds = 7, 11
	configs.SetConfigForTest(t, cfg)

	char := newShoutRecordActor(30, 100)
	_, rally := ApplyRallyEffect(char)
	_, warcry := ApplyWarcryEffect(char)
	require.Equal(t, 7, rally)
	require.Equal(t, 7, char.Conditions.TriggersLeft(conditions.ConditionIdRally))
	require.Equal(t, 11, warcry)
	require.Equal(t, 11, char.Conditions.TriggersLeft(conditions.ConditionIdWarcry))
}
