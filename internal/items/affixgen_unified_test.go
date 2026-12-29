package items

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/statmods"
)

func TestCalcValueBudgetDelta_ContinuousNoCliff(t *testing.T) {
	const scalar = 7.0

	// Zero delta at baseVal == finalVal for a range of base values.
	for _, baseVal := range []int{0, 1, 50, 100, 500, 2000} {
		if got := CalcValueBudgetDelta(baseVal, baseVal, scalar); got != 0 {
			t.Errorf("CalcValueBudgetDelta(%d, %d, %.1f) = %d; want 0", baseVal, baseVal, scalar, got)
		}
	}

	// No cliff at delta=+1 when baseVal > 0 (old cliff jumped 0 -> 7 at delta=1).
	for _, baseVal := range []int{50, 100, 500} {
		got := CalcValueBudgetDelta(baseVal+1, baseVal, scalar)
		if got < 0 || got > 1 {
			t.Errorf("CalcValueBudgetDelta(%d, %d, %.1f) = %d; want 0 or 1 (no cliff)", baseVal+1, baseVal, scalar, got)
		}
	}

	// Monotonic smooth increase across a sweep above baseVal.
	const baseVal = 100
	prev := CalcValueBudgetDelta(baseVal, baseVal, scalar)
	for v := baseVal + 1; v <= baseVal+50; v++ {
		cur := CalcValueBudgetDelta(v, baseVal, scalar)
		if cur < prev {
			t.Fatalf("CalcValueBudgetDelta(%d, %d) = %d < prev %d (not monotonic)", v, baseVal, cur, prev)
		}
		if cur-prev > 1 {
			t.Fatalf("CalcValueBudgetDelta jump from %d to %d at v=%d (cliff detected)", prev, cur, v)
		}
		prev = cur
	}
	if prev <= 0 {
		t.Fatalf("expected positive budget delta at v=%d, got %d", baseVal+50, prev)
	}

	// Symmetric negative delta when finalValue < baseVal.
	for _, pair := range [][2]int{{100, 200}, {50, 500}, {1, 1000}} {
		low, high := pair[0], pair[1]
		pos := CalcValueBudgetDelta(high, low, scalar)
		neg := CalcValueBudgetDelta(low, high, scalar)
		if pos <= 0 {
			t.Errorf("CalcValueBudgetDelta(%d, %d) = %d; want > 0", high, low, pos)
		}
		if neg != -pos {
			t.Errorf("asymmetric delta: (%d,%d)=%d vs (%d,%d)=%d", low, high, neg, high, low, pos)
		}
	}
}

func TestApplyValueStats_StatBiasesShiftDistribution(t *testing.T) {
	cleanup := SeedItemsForTest(map[int]*ItemSpec{
		9201: {
			ItemId:           9201,
			Name:             "Bias Test Blade",
			Type:             Weapon,
			Subtype:          Slashing,
			Value:            100,
			DamageMultiplier: 1.0,
		},
	})
	defer cleanup()

	const runs = 500
	const finalValue = 400 // budget delta = floor(7*20) - floor(7*10) = 70 pts

	neutralStr := 0
	for range runs {
		it := ApplyValueStats(New(9201), finalValue, ValueStatOptions{
			Scalar: 7.0,
		})
		neutralStr += it.GetSpec().StatMods["strength"]
	}

	biasedStr := 0
	for range runs {
		it := ApplyValueStats(New(9201), finalValue, ValueStatOptions{
			Scalar:     7.0,
			StatBiases: map[string]float64{"strength": 5.0},
		})
		biasedStr += it.GetSpec().StatMods["strength"]
	}

	// With a 5x weight multiplier on strength over 500 runs, biased total must
	// substantially exceed neutral total (typically 3x-5x higher).
	if biasedStr <= int(float64(neutralStr)*1.5) || biasedStr < 100 {
		t.Errorf("expected strength bias (5.0) to significantly boost strength rolls: biased=%d, neutral=%d",
			biasedStr, neutralStr)
	}
}

func TestApplyValueStats_NegativeShortfallAndSafetyClamps(t *testing.T) {
	cleanup := SeedItemsForTest(map[int]*ItemSpec{
		9210: {
			ItemId:           9210,
			Name:             "Shortfall Longsword",
			Type:             Weapon,
			Subtype:          Slashing,
			Value:            5000,
			DamageMultiplier: 1.20,
			StatMods:         statmods.StatMods{"strength": 2},
		},
		9211: {
			ItemId:                9211,
			Name:                  "Shortfall Staff",
			Type:                  Weapon,
			Subtype:               Staff,
			Value:                 5000,
			DamageMultiplier:      0.80,
			SpellDamageMultiplier: 1.60,
			StatMods:              statmods.StatMods{"willpower": 2},
		},
		9212: {
			ItemId:               9212,
			Name:                 "Shortfall Cuirass",
			Type:                 Body,
			Subtype:              Wearable,
			Value:                5000,
			PhysicalMitigation:   12,
			MagicalMitigation:    4,
			ConvictionMitigation: 2,
			StatMods:             statmods.StatMods{"vitality": 1},
		},
	})
	defer cleanup()

	opts := ValueStatOptions{
		Scalar:                   7.0,
		MinDamageMultiplier:      0.50,
		MinSpellDamageMultiplier: 0.50,
		MaxStatPenalty:           -5,
	}

	// Run multiple iterations to exercise different random subtraction paths.
	for range 25 {
		// Physical weapon extreme shortfall.
		sword := ApplyValueStats(New(9210), 1, opts)
		sSpec := sword.GetSpec()
		if sSpec.Value != 1 {
			t.Fatalf("sword Value = %d; want 1", sSpec.Value)
		}
		if sSpec.DamageMultiplier < opts.MinDamageMultiplier {
			t.Fatalf("sword DamageMultiplier = %.4f < min %.2f", sSpec.DamageMultiplier, opts.MinDamageMultiplier)
		}
		if sSpec.DamageMultiplier >= 1.20 && len(sSpec.StatMods) == 1 && sSpec.StatMods["strength"] >= 2 {
			t.Fatalf("expected shortfall to subtract stats from sword")
		}
		for k, v := range sSpec.StatMods {
			if v < opts.MaxStatPenalty {
				t.Fatalf("sword StatMods[%q] = %d < max penalty %d", k, v, opts.MaxStatPenalty)
			}
		}

		// Caster weapon extreme shortfall.
		staff := ApplyValueStats(New(9211), 1, opts)
		stSpec := staff.GetSpec()
		if stSpec.DamageMultiplier < opts.MinDamageMultiplier {
			t.Fatalf("staff DamageMultiplier = %.4f < min %.2f", stSpec.DamageMultiplier, opts.MinDamageMultiplier)
		}
		if stSpec.SpellDamageMultiplier < opts.MinSpellDamageMultiplier {
			t.Fatalf("staff SpellDamageMultiplier = %.4f < min %.2f", stSpec.SpellDamageMultiplier, opts.MinSpellDamageMultiplier)
		}
		for k, v := range stSpec.StatMods {
			if v < opts.MaxStatPenalty {
				t.Fatalf("staff StatMods[%q] = %d < max penalty %d", k, v, opts.MaxStatPenalty)
			}
		}

		// Armor extreme shortfall.
		armor := ApplyValueStats(New(9212), 1, opts)
		aSpec := armor.GetSpec()
		if aSpec.PhysicalMitigation < 0 || aSpec.MagicalMitigation < 0 || aSpec.ConvictionMitigation < 0 {
			t.Fatalf("armor mitigations went negative: phys=%d mag=%d conv=%d",
				aSpec.PhysicalMitigation, aSpec.MagicalMitigation, aSpec.ConvictionMitigation)
		}
		if aSpec.PhysicalMitigation == 12 && aSpec.MagicalMitigation == 4 && aSpec.ConvictionMitigation == 2 && aSpec.StatMods["vitality"] == 1 {
			t.Fatalf("expected shortfall to subtract stats from armor")
		}
		for k, v := range aSpec.StatMods {
			if v < opts.MaxStatPenalty {
				t.Fatalf("armor StatMods[%q] = %d < max penalty %d", k, v, opts.MaxStatPenalty)
			}
		}
	}

	// Verify default clamps apply when ValueStatOptions leaves them zero/unset.
	defaultSword := ApplyValueStats(New(9210), 1, ValueStatOptions{Scalar: 7.0})
	dsSpec := defaultSword.GetSpec()
	if dsSpec.DamageMultiplier < 0.50 {
		t.Errorf("default clamp failed: DamageMultiplier = %.4f < 0.50", dsSpec.DamageMultiplier)
	}
	for k, v := range dsSpec.StatMods {
		if v < -5 {
			t.Errorf("default clamp failed: StatMods[%q] = %d < -5", k, v)
		}
	}
}

func TestApplyValueStats_NonGearSkipsAffixesAndStampsValue(t *testing.T) {
	cleanup := SeedItemsForTest(map[int]*ItemSpec{
		9220: {
			ItemId:       9220,
			Name:         "Healing Draught",
			Type:         Potion,
			Subtype:      Drinkable,
			Value:        50,
			Uses:         2,
			Magnitude:    1.5,
			ConditionIds: []int{10},
		},
		9221: {
			ItemId:  9221,
			Name:    "Spiced Stew",
			Type:    Food,
			Subtype: Edible,
			Value:   30,
			Uses:    1,
		},
		9222: {
			ItemId:  9222,
			Name:    "Herbal Tea",
			Type:    Drink,
			Subtype: Edible,
			Value:   25,
			Uses:    1,
		},
		9223: {
			ItemId:  9223,
			Name:    "Rune of Warding",
			Type:    Scroll,
			Subtype: Usable,
			Value:   120,
			Uses:    1,
		},
	})
	defer cleanup()

	cases := []struct {
		name       string
		id         int
		finalValue int
	}{
		{"potion", 9220, 400},
		{"food", 9221, 300},
		{"drink", 9222, 250},
		{"scroll", 9223, 600},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			base := New(tc.id)
			baseSpec := base.GetSpec()

			got := ApplyValueStats(base, tc.finalValue, ValueStatOptions{
				Scalar:     7.0,
				StatBiases: map[string]float64{"strength": 5.0},
			})

			if got.Spec == nil {
				t.Fatalf("expected non-nil Spec on %s", tc.name)
			}
			spec := got.GetSpec()
			if spec.Value != tc.finalValue {
				t.Errorf("%s Value = %d; want %d", tc.name, spec.Value, tc.finalValue)
			}
			if spec.DamageMultiplier != baseSpec.DamageMultiplier ||
				spec.SpellDamageMultiplier != baseSpec.SpellDamageMultiplier ||
				spec.PhysicalMitigation != baseSpec.PhysicalMitigation ||
				spec.MagicalMitigation != baseSpec.MagicalMitigation ||
				spec.ConvictionMitigation != baseSpec.ConvictionMitigation {
				t.Errorf("%s combat fields mutated: got %+v, base %+v", tc.name, spec, baseSpec)
			}
			if len(spec.StatMods) != len(baseSpec.StatMods) {
				t.Errorf("%s StatMods mutated: got %v, want %v", tc.name, spec.StatMods, baseSpec.StatMods)
			}
			if spec.Uses != baseSpec.Uses || spec.Magnitude != baseSpec.Magnitude {
				t.Errorf("%s base fields not preserved: uses=%d/%d mag=%.2f/%.2f",
					tc.name, spec.Uses, baseSpec.Uses, spec.Magnitude, baseSpec.Magnitude)
			}
		})
	}
}
