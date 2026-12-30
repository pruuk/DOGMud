package crafting

import (
	"math"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/contest"
	"github.com/GoMudEngine/GoMud/internal/items"
)

// NormalizeContestMargin converts contest.Result.Margin into a scale-free
// z-score by dividing by AttackRoll.StdDev * sqrt(2). Returns 0 when
// AttackRoll.StdDev <= 0.
func NormalizeContestMargin(res contest.Result) float64 {
	if res.AttackRoll.StdDev <= 0 {
		return 0
	}
	return res.Margin / (res.AttackRoll.StdDev * math.Sqrt2)
}

// RollMaterialQuality maps a normalized contest margin onto one of the three
// stackable material quality grades using GatherPoorMarginThreshold and
// GatherFineMarginThreshold. When applyInputNudge is true (refining), a Fine
// input shifts the effective margin upward by RefineInputQualityNudge and a
// Poor input shifts it downward by the same amount.
func RollMaterialQuality(normMargin float64, inputQuality items.MaterialQuality, applyInputNudge bool) items.MaterialQuality {
	b := configs.GetBalanceConfig()
	effective := normMargin
	if applyInputNudge {
		nudge := float64(b.RefineInputQualityNudge)
		switch inputQuality {
		case items.QualityFine:
			effective += nudge
		case items.QualityPoor:
			effective -= nudge
		}
	}
	if effective < float64(b.GatherPoorMarginThreshold) {
		return items.QualityPoor
	}
	if effective >= float64(b.GatherFineMarginThreshold) {
		return items.QualityFine
	}
	return items.QualityStandard
}
