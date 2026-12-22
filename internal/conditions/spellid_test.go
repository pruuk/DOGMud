package conditions

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v2"
)

func seedSpellIdTestSpec(t *testing.T, id int, flags ...Flag) {
	t.Helper()
	restore := SeedConditionsForTest(map[int]*ConditionSpec{
		id: {
			ConditionId:   id,
			Name:          "Test SpellId Effect",
			TriggerCount:  5,
			RoundInterval: 1,
			Flags:         flags,
		},
	})
	t.Cleanup(restore)
}

func TestCondition_SpellIdYAMLRoundTripAndNoRenewExcluded(t *testing.T) {
	orig := Condition{
		ConditionId:  9101,
		Source:       "spell",
		SpellId:      "conviction_ward",
		NoRenew:      true,
		TriggersLeft: 4,
	}
	raw, err := yaml.Marshal(orig)
	require.NoError(t, err)
	require.Contains(t, string(raw), "spellid: conviction_ward")
	require.NotContains(t, string(raw), "norenew")

	var loaded Condition
	require.NoError(t, yaml.Unmarshal(raw, &loaded))
	require.Equal(t, "conviction_ward", loaded.SpellId)
	require.False(t, loaded.NoRenew, "NoRenew is runtime-only and must not persist across YAML")

	// CAR A-006: an already-expired record loaded from YAML gets NoRenew=true
	// so it never emits a stale ConditionsEnded on the first post-login turn.
	expiredRaw, err := yaml.Marshal(Condition{
		ConditionId:  9101,
		Source:       "spell",
		SpellId:      "conviction_ward",
		TriggersLeft: 0,
	})
	require.NoError(t, err)
	var loadedExpired Condition
	require.NoError(t, yaml.Unmarshal(expiredRaw, &loadedExpired))
	require.True(t, loadedExpired.Expired())
	require.True(t, loadedExpired.NoRenew)
}

func TestConditions_StampSetsAndClearsSpellIdAndResetsNoRenew(t *testing.T) {
	const condId = 9102
	seedSpellIdTestSpec(t, condId)

	bs := New()
	require.True(t, bs.AddCondition(condId, false))
	bs.Stamp(condId, "spell", "conviction_ward", state.ActorRef{UserId: 7})
	require.Equal(t, "conviction_ward", bs.List[0].SpellId)
	require.False(t, bs.List[0].NoRenew)

	// Non-spell re-application clears SpellId (potion re-applying a spell's condition).
	bs.List[0].NoRenew = true
	bs.Stamp(condId, "potion", "", state.ActorRef{})
	require.Empty(t, bs.List[0].SpellId)
	require.False(t, bs.List[0].NoRenew)
}

func TestConditions_RemoveConditionSetsNoRenew_DispelLeavesFalse(t *testing.T) {
	const condId = 9103
	seedSpellIdTestSpec(t, condId, Poison)

	// Safe-by-default RemoveCondition sets NoRenew = true.
	bs := New()
	require.True(t, bs.AddCondition(condId, false))
	require.True(t, bs.RemoveCondition(condId))
	require.True(t, bs.List[0].Expired())
	require.True(t, bs.List[0].NoRenew)

	// ExpireConditionsWithFlag sets NoRenew = true.
	bs2 := New()
	require.True(t, bs2.AddCondition(condId, false))
	require.True(t, bs2.ExpireConditionsWithFlag(Poison))
	require.True(t, bs2.List[0].Expired())
	require.True(t, bs2.List[0].NoRenew)

	// Explicit DispelCondition expires the record with NoRenew = false.
	bs3 := New()
	require.True(t, bs3.AddCondition(condId, false))
	require.True(t, bs3.DispelCondition(condId))
	require.True(t, bs3.List[0].Expired())
	require.False(t, bs3.List[0].NoRenew)
}

func TestConditions_SameTurnRemoveThenReapplyResetsNoRenew(t *testing.T) {
	const condId = 9104
	seedSpellIdTestSpec(t, condId)

	// AddCondition revival
	bs := New()
	require.True(t, bs.AddCondition(condId, false))
	require.True(t, bs.RemoveCondition(condId))
	require.True(t, bs.List[0].NoRenew)
	require.True(t, bs.AddCondition(condId, false))
	require.False(t, bs.List[0].Expired())
	require.False(t, bs.List[0].NoRenew)

	// AddConditionScaled revival
	require.True(t, bs.RemoveCondition(condId))
	require.True(t, bs.List[0].NoRenew)
	require.True(t, bs.AddConditionScaled(condId, 1.5))
	require.False(t, bs.List[0].Expired())
	require.False(t, bs.List[0].NoRenew)

	// RefreshCondition revival
	require.True(t, bs.RemoveCondition(condId))
	require.True(t, bs.List[0].NoRenew)
	require.True(t, bs.RefreshCondition(condId))
	require.False(t, bs.List[0].Expired())
	require.False(t, bs.List[0].NoRenew)
}
