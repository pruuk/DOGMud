package crafting

import (
	"math"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/contest"
	"github.com/GoMudEngine/GoMud/internal/dice"
	"github.com/GoMudEngine/GoMud/internal/items"
)

// pinQualityBalanceForTest sets CE-3 gathering and refining quality knobs
// explicitly so unit tests do not depend on ambient config state.
func pinQualityBalanceForTest(t *testing.T) {
	t.Helper()
	cfg := configs.GetConfig()
	cfg.Balance.GatherPoorMarginThreshold = 0.25
	cfg.Balance.GatherFineMarginThreshold = 0.85
	cfg.Balance.RefineInputQualityNudge = 0.35
	configs.SetConfigForTest(t, cfg)
}

func TestNormalizeContestMargin(t *testing.T) {
	t.Run("divides margin by AttackRoll.StdDev * sqrt(2)", func(t *testing.T) {
		stdDev := 15.0
		res := contest.Result{
			AttackRoll: dice.RollResult{StdDev: stdDev},
			Margin:     2.0 * stdDev * math.Sqrt2,
			Contested:  true,
			Success:    true,
		}
		got := NormalizeContestMargin(res)
		if math.Abs(got-2.0) > 1e-9 {
			t.Errorf("NormalizeContestMargin() = %v, want 2.0", got)
		}
	})

	t.Run("returns 0 when StdDev <= 0", func(t *testing.T) {
		for _, sd := range []float64{0, -5.0} {
			res := contest.Result{
				AttackRoll: dice.RollResult{StdDev: sd},
				Margin:     42.0,
			}
			if got := NormalizeContestMargin(res); got != 0 {
				t.Errorf("NormalizeContestMargin(StdDev=%v) = %v, want 0", sd, got)
			}
		}
	})
}

func TestRollMaterialQuality(t *testing.T) {
	pinQualityBalanceForTest(t)

	t.Run("without input nudge uses poor and fine thresholds directly", func(t *testing.T) {
		cases := []struct {
			name   string
			margin float64
			input  items.MaterialQuality
			want   items.MaterialQuality
		}{
			{"negative margin is poor", -0.5, items.QualityFine, items.QualityPoor},
			{"below poor threshold is poor", 0.249, items.QualityFine, items.QualityPoor},
			{"at poor threshold is standard", 0.25, items.QualityPoor, items.QualityStandard},
			{"mid margin is standard", 0.55, items.QualityStandard, items.QualityStandard},
			{"just below fine threshold is standard", 0.849, items.QualityFine, items.QualityStandard},
			{"at fine threshold is fine", 0.85, items.QualityPoor, items.QualityFine},
			{"above fine threshold is fine", 1.5, items.QualityStandard, items.QualityFine},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				got := RollMaterialQuality(tc.margin, tc.input, false)
				if got != tc.want {
					t.Errorf("RollMaterialQuality(%v, %v, false) = %v, want %v",
						tc.margin, tc.input, got, tc.want)
				}
			})
		}
	})

	t.Run("with input nudge shifts effective margin by RefineInputQualityNudge", func(t *testing.T) {
		cases := []struct {
			name   string
			margin float64
			input  items.MaterialQuality
			want   items.MaterialQuality
		}{
			// Fine input adds +0.35: 0.55 + 0.35 = 0.90 >= 0.85 -> Fine.
			{"fine input promotes mid standard margin to fine", 0.55, items.QualityFine, items.QualityFine},
			// Fine input adds +0.35: 0.10 + 0.35 = 0.45 -> Standard.
			{"fine input promotes narrow poor margin to standard", 0.10, items.QualityFine, items.QualityStandard},
			// Poor input subtracts 0.35: 0.55 - 0.35 = 0.20 < 0.25 -> Poor.
			{"poor input demotes mid standard margin to poor", 0.55, items.QualityPoor, items.QualityPoor},
			// Poor input subtracts 0.35: 1.00 - 0.35 = 0.65 -> Standard.
			{"poor input demotes moderate fine margin to standard", 1.00, items.QualityPoor, items.QualityStandard},
			// Poor input can still reach Fine on a huge margin: 1.25 - 0.35 = 0.90 >= 0.85.
			{"poor input reaches fine on very high margin", 1.25, items.QualityPoor, items.QualityFine},
			// Standard input applies zero nudge.
			{"standard input applies no nudge", 0.55, items.QualityStandard, items.QualityStandard},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				got := RollMaterialQuality(tc.margin, tc.input, true)
				if got != tc.want {
					t.Errorf("RollMaterialQuality(%v, %v, true) = %v, want %v",
						tc.margin, tc.input, got, tc.want)
				}
			})
		}
	})
}
