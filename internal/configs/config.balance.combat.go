package configs

import "math"

func validPositiveActionCost(v ConfigFloat) bool {
	f := float64(v)
	return f > 0 && !math.IsNaN(f) && !math.IsInf(f, 0)
}

// validateMitigationCurve fills one channel's mitigation curve (#465): knee,
// ceiling (the channel's MitigationCap), aim and bend. An absent key reads 0
// and takes the default, so 0 is not expressible for any of the four (an aim
// of 0.0001 is the approach-only curve in practice). Written `!(x > 0)` so a
// NaN from YAML `.nan` falls back too. The ceiling stays at or under 0.95, so
// nothing is ever close to immune. A knee not below the ceiling takes the
// default knee; a ceiling at or under even that takes the whole default
// curve. The defaults are the shipped values, so a test binary (which never
// loads config.yaml) runs the shipped curve.
func validateMitigationCurve(knee, ceiling, aim, bend *ConfigFloat) {
	if !(*ceiling > 0) || *ceiling > 0.95 {
		*ceiling = 0.90
	}
	if !(*knee > 0) || *knee >= *ceiling {
		*knee = 0.50
	}
	if *knee >= *ceiling {
		*knee, *ceiling = 0.50, 0.90
	}
	if !validPositiveActionCost(*aim) {
		*aim = 0.05
	}
	if !validPositiveActionCost(*bend) {
		*bend = 0.40
	}
}

// validateCombat sets defaults for combat rolls, defense, prone/grapple,
// special moves, skullduggery, darkness, damage channels, mitigation curves,
// and toxicity fields.
// defaultStealMinRank is the skullduggery rank a theft needs (#375 phase 7,
// a hardcoded 2 until then). Every character starts at rank 1.
const defaultStealMinRank = 1

// validateCombatSteal bounds the theft rank gate and the pickpocket pause.
// StealMinRank below 1 (an absent key reads 0) takes the default: rank 0 is
// no skill at all. For the pause, zero is an absent key, so it takes the
// default (a pause of nothing would give the roll away at once). Written
// `!(x > 0)` so a NaN from YAML `.nan` is caught too (see the warning on
// ContestGapSaturation below).
func (b *Balance) validateCombatSteal() {
	if b.StealMinRank < 1 {
		b.StealMinRank = defaultStealMinRank
	}
	if !(b.StealPocketSeconds > 0) {
		b.StealPocketSeconds = defaultStealPocketSeconds
	}
	if !(b.StealPocketMinSeconds > 0) {
		b.StealPocketMinSeconds = defaultStealPocketMinSeconds
	}
	if !(b.StealPocketMaxSeconds > 0) {
		b.StealPocketMaxSeconds = defaultStealPocketMaxSeconds
	}
	if b.StealPocketMaxSeconds > maxStealPocketSeconds {
		b.StealPocketMaxSeconds = maxStealPocketSeconds
	}
	if b.StealPocketMinSeconds > b.StealPocketMaxSeconds {
		b.StealPocketMinSeconds = b.StealPocketMaxSeconds
	}
}

// The dual-wield penalty's defaults are the shipped values, so a test binary
// (which never loads config.yaml) runs the shipped penalty.
const (
	defaultDualWieldPenaltyBase        = 50
	defaultDualWieldPenaltyReduction   = 40
	defaultDualWieldPenaltyRankDivisor = 50
	defaultDualWieldPenaltyFloor       = 10
	defaultDualWieldPenaltyPerExtraArm = 20
)

// validateCombatDualWield bounds the dual-wield penalty knobs. An absent key
// reads 0 and takes the default, the bleed-stack shape: none of the five has a
// legal zero (the divisor would divide by zero; a base of 1 and a floor of 1 is
// the way to all but switch the penalty off). A floor above the base would make
// the skill term meaningless, so it is capped at the base.
func (b *Balance) validateCombatDualWield() {
	if b.DualWieldPenaltyBase < 1 {
		b.DualWieldPenaltyBase = defaultDualWieldPenaltyBase
	}
	if b.DualWieldPenaltyReduction < 1 {
		b.DualWieldPenaltyReduction = defaultDualWieldPenaltyReduction
	}
	if b.DualWieldPenaltyRankDivisor < 1 {
		b.DualWieldPenaltyRankDivisor = defaultDualWieldPenaltyRankDivisor
	}
	if b.DualWieldPenaltyFloor < 1 {
		b.DualWieldPenaltyFloor = defaultDualWieldPenaltyFloor
	}
	if b.DualWieldPenaltyFloor > b.DualWieldPenaltyBase {
		b.DualWieldPenaltyFloor = b.DualWieldPenaltyBase
	}
	if b.DualWieldPenaltyPerExtraArm < 1 {
		b.DualWieldPenaltyPerExtraArm = defaultDualWieldPenaltyPerExtraArm
	}
}

func (b *Balance) validateCombat() {
	// ── ROLL SPREAD ──────────────────────────────────────────────────────────
	if b.RollSpread < 0.05 || b.RollSpread > 0.50 {
		b.RollSpread = 0.15
	}

	b.validateCombatDualWield()

	// ── COMBAT: ATTACK COSTS ─────────────────────────────────────────────────
	// U7 Task 7: one swing, priced by costs.Calc. Seeded at parity with
	// DefenceBaseStaminaCost and a neutral modifier -- attacking is the reference
	// the three defence modifiers are tuned against, so it starts at 1.0 x 1.0
	// and moves only when play says it should.
	if b.AttackBaseStaminaCost <= 0 {
		b.AttackBaseStaminaCost = 1.0
	}
	if b.AttackCostModifier <= 0 {
		b.AttackCostModifier = 1.0
	}

	// ── COMBAT: DEFENSE COSTS ────────────────────────────────────────────────
	// U7 Task 6: one shared base plus three per-action modifiers, composed by
	// costs.Calc. The base is 1.0 rather than the old 2/4/5 because the formula
	// now multiplies it by encumbrance and by the inverse-skill term, either of
	// which can more than double it on its own; starting from the old numbers
	// would have made a laden novice unable to defend at all.
	if b.DefenceBaseStaminaCost <= 0 {
		b.DefenceBaseStaminaCost = 1.0
	}
	// Dodge is deliberately dearest and parry cheapest: moving the whole body out
	// of the way is more tiring than interposing a weapon, with a shield between
	// the two.
	if b.DodgeCostModifier <= 0 {
		b.DodgeCostModifier = 1.25
	}
	if b.ParryCostModifier <= 0 {
		b.ParryCostModifier = 1.10
	}
	if b.BlockCostModifier <= 0 {
		b.BlockCostModifier = 1.15
	}
	// U6 Task 12: paid in conviction, not stamina. Seeded at 2, matching dodge --
	// the cheapest physical defence -- because neither has been played against
	// yet and the conviction pool is smaller than stamina for most builds. First
	// retune is a config edit.
	if b.QuellBaseConvictionCost < 1 {
		b.QuellBaseConvictionCost = 2
	}
	if b.DefyBaseConvictionCost < 1 {
		b.DefyBaseConvictionCost = 2
	}

	// ── COMBAT: DEFENSE EFFECTIVENESS ────────────────────────────────────────
	if b.DodgeEffectiveness <= 0 {
		b.DodgeEffectiveness = 1.0
	}
	if b.ParryEffectiveness <= 0 {
		b.ParryEffectiveness = 1.0
	}
	if b.BlockEffectiveness <= 0 {
		b.BlockEffectiveness = 1.0
	}
	// U6: the two non-physical defences get the same per-defence dial as the
	// physical three, so all five are tunable the same way. Shipped at 1.0
	// (neutral) rather than tuned, because nothing has been played against them
	// yet -- they exist so the first retune is a config edit and not a code
	// change.
	if b.QuellEffectiveness <= 0 {
		b.QuellEffectiveness = 1.0
	}
	if b.DefyEffectiveness <= 0 {
		b.DefyEffectiveness = 1.0
	}

	// ── COMBAT: PRONE & GRAPPLE ──────────────────────────────────────────────
	if b.ProneAttackMultiplier <= 0 {
		b.ProneAttackMultiplier = 0.80
	}
	if b.ProneDodgePenalty <= 0 || b.ProneDodgePenalty > 1.0 {
		b.ProneDodgePenalty = 0.70
	}
	if b.ProneParryPenalty <= 0 || b.ProneParryPenalty > 1.0 {
		b.ProneParryPenalty = 0.80
	}
	if b.ProneBlockPenalty <= 0 || b.ProneBlockPenalty > 1.0 {
		b.ProneBlockPenalty = 0.90
	}
	if b.ProneDamagePenalty <= 0 || b.ProneDamagePenalty > 1.0 {
		b.ProneDamagePenalty = 0.80
	}
	// Chunk 5.11c: grapple positional multipliers on the attack score.
	if b.GrappleGroundControlAttackMultiplier <= 0 {
		b.GrappleGroundControlAttackMultiplier = 1.15
	}
	if b.GrappleStandingControlAttackMultiplier <= 0 {
		b.GrappleStandingControlAttackMultiplier = 1.08
	}
	if b.GrappleGroundedVulnerabilityMultiplier <= 0 {
		b.GrappleGroundedVulnerabilityMultiplier = 1.15
	}
	// U6b Task 13: AttemptGrapple's prone literals, knobbed. Score
	// multipliers, not off-switches — a non-positive value is a config error
	// and falls back to the default rather than zeroing a side's score.
	if b.GrappleProneAttackerMod <= 0 {
		b.GrappleProneAttackerMod = 0.5
	}
	if b.GrappleProneDefenderMod <= 0 {
		b.GrappleProneDefenderMod = 0.3
	}
	// U6b Task 14: the drift aggressor edge is a score multiplier, not an
	// off-switch — a non-positive value is a config error and falls back to
	// the modelled default (see config.balance.go for the solve provenance).
	if b.GrappleAggressorDriftBonus <= 0 {
		b.GrappleAggressorDriftBonus = 1.038
	}
	if b.ProneVulnerabilityMultiplier <= 0 {
		b.ProneVulnerabilityMultiplier = 1.15
	}

	// ── SPECIAL MOVES ────────────────────────────────────────────────────────
	if !validPositiveActionCost(b.SpecialMoveBaseStaminaCost) {
		b.SpecialMoveBaseStaminaCost = 4
	}
	if b.SpecialMoveCooldown < 1 {
		b.SpecialMoveCooldown = 5
	}
	if b.TauntHoldRounds < 1 {
		b.TauntHoldRounds = 4
	}
	if !validPositiveActionCost(b.RhetoricActionBaseConvictionCost) {
		b.RhetoricActionBaseConvictionCost = 4
	}
	if b.RallyDurationRounds <= 0 {
		b.RallyDurationRounds = 25
	}
	if b.WarcryDurationRounds <= 0 {
		b.WarcryDurationRounds = 25
	}

	// ── BLEED STACKS (slice 1b) ──
	// Every guard is `< 1`. A zero stack length never ticks, a zero divisor
	// divides by zero, and a zero floor lets a weak attacker's stack tick for
	// nothing, so none of the three has a legal zero. An absent key reads 0
	// and takes the default, and each default is the shipped value.
	if b.RakeBleedRounds < 1 {
		b.RakeBleedRounds = 10
	}
	if b.RakeBleedStrengthDivisor < 1 {
		b.RakeBleedStrengthDivisor = 50
	}
	if b.RakeBleedMin < 1 {
		b.RakeBleedMin = 1
	}
	if b.MaulBleedRounds < 1 {
		b.MaulBleedRounds = 12
	}
	if b.MaulBleedStrengthDivisor < 1 {
		b.MaulBleedStrengthDivisor = 35
	}
	if b.MaulBleedMin < 1 {
		b.MaulBleedMin = 1
	}
	if b.HamstringBleedRounds < 1 {
		b.HamstringBleedRounds = 12
	}
	if b.HamstringBleedStrengthDivisor < 1 {
		b.HamstringBleedStrengthDivisor = 50
	}
	if b.HamstringBleedMin < 1 {
		b.HamstringBleedMin = 1
	}
	if b.DrainBleedRounds < 1 {
		b.DrainBleedRounds = 10
	}
	if b.DrainBleedStrengthDivisor < 1 {
		b.DrainBleedStrengthDivisor = 50
	}
	if b.DrainBleedMin < 1 {
		b.DrainBleedMin = 1
	}
	if b.ThrottleBleedRounds < 1 {
		b.ThrottleBleedRounds = 8
	}
	if b.ThrottleBleedStrengthDivisor < 1 {
		b.ThrottleBleedStrengthDivisor = 33
	}
	if b.ThrottleBleedMin < 1 {
		b.ThrottleBleedMin = 1
	}

	// ── MUTATION: WINGED FLIGHT ──
	if b.FlightOpposedEdge < 1 {
		b.FlightOpposedEdge = 25
	}
	if b.FlightMoveStaminaMult <= 0 {
		b.FlightMoveStaminaMult = 0.5
	}
	if b.FlightFleeStaminaMult <= 0 {
		b.FlightFleeStaminaMult = 0.5
	}
	if b.FleeStaminaCost <= 0 {
		b.FleeStaminaCost = 10
	}

	// ── RANGED ───────────────────────────────────────────────────────────────
	if !validPositiveActionCost(b.ShootBaseStaminaCost) {
		b.ShootBaseStaminaCost = 2
	}
	if !validPositiveActionCost(b.ReloadBaseStaminaCost) {
		b.ReloadBaseStaminaCost = 1
	}
	if b.RangedShotScale <= 0 {
		b.RangedShotScale = 1.0
	}

	// ── SKULLDUGGERY ─────────────────────────────────────────────────────────
	if !validPositiveActionCost(b.SneakBaseStaminaCost) {
		b.SneakBaseStaminaCost = 2.5
	}
	if b.SneakFailCooldown < 0 {
		b.SneakFailCooldown = 3
	}
	// ⚠️ Written `!(k > 0)`, NOT `k < 0`, and the difference is not style.
	// NaN fails EVERY ordinary comparison, so `if k < 0` and `if k <= 0` are
	// both false for NaN and would let it through -- and ConfigFloat is a bare
	// float64 alias with no unmarshaller, so YAML `.nan` reaches this struct.
	// A NaN here makes every defence score NaN, `Margin > 0` false, and the
	// attacker silently never wins a contest anywhere in the game.
	//
	// 0 is the OFF value and is also what an absent key unmarshals to, so
	// absence is safe here by construction rather than by the usual guard. There
	// is deliberately no upper bound: k is a saturation scale, not a
	// probability, and larger simply means flatter.
	if !(b.ContestGapSaturation > 0) {
		b.ContestGapSaturation = 0
	}

	if b.StealHiddenBonus < 0 {
		b.StealHiddenBonus = 25
	}
	if b.StealCooldown < 0 {
		b.StealCooldown = 60
	}
	b.validateCombatSteal()
	if b.ShadowCooldown < 0 {
		b.ShadowCooldown = 5
	}
	if b.HiddenMoveStaminaMultiplier <= 0 {
		b.HiddenMoveStaminaMultiplier = 3.0
	}
	if b.SneakModEmitsLightDarkRoom <= 0 {
		b.SneakModEmitsLightDarkRoom = 0.5
	}
	if b.SneakModEmitsLightLitRoom <= 0 {
		b.SneakModEmitsLightLitRoom = 0.85
	}
	if b.SneakModNoLightLitRoom <= 0 {
		b.SneakModNoLightLitRoom = 0.9
	}
	// An observer who sees nothing hears a sneaker at this fraction of its
	// detection score (sight gates close-out, #333, owner 2026-10-08). Above
	// 1 the ear would beat the eye, so it is rejected like an absent key.
	if !(b.SneakHearingMult > 0) || b.SneakHearingMult > 1 {
		b.SneakHearingMult = 0.75
	}

	// ── REACH UTILITY CURVE (chunk 4c) ───────────────────────────────────────
	if b.ReachStandingGrappleRadius <= 0 {
		b.ReachStandingGrappleRadius = 0.5
	}
	if b.ReachGroundGrappleRadius <= 0 {
		b.ReachGroundGrappleRadius = 0.3
	}
	if b.ReachUtilityFloor <= 0 {
		b.ReachUtilityFloor = 0.15
	}

	// ── CHUNK 4D: SUBMISSION TICK ────────────────────────────────────────────
	if b.SubmissionAttemptAlpha <= 0 {
		b.SubmissionAttemptAlpha = 1.0
	}
	if b.SubmissionAttemptCritZ <= 0 {
		b.SubmissionAttemptCritZ = 2.0
	}
	// U6b Task 13: the sub-only skill weight knob is deleted (both sub-roll
	// sides use the global SkillWeight) and so is the sub crit z-threshold (the
	// stun-crit tier is a margin crit vs CritBarFor now; the z knob had no reader left).
	if b.SubBadZThreshold == 0 {
		b.SubBadZThreshold = -1.0
	}
	if b.SubGoldLossFraction < 0 || b.SubGoldLossFraction > 1.0 {
		b.SubGoldLossFraction = 0.20
	}

	// ── CHUNK 4E: THIRD-PARTY INTERFERENCE ──────────────────────────────────
	// ControlDegradeOnOutsideHit is a ConfigBool — no zero-check needed.
	// SubInterruptDamageThresholdPct: valid range [0.0, 1.0]. 0.0 means
	// crit-only path; negative values are nonsensical, clamp to 0.
	if b.SubInterruptDamageThresholdPct < 0 {
		b.SubInterruptDamageThresholdPct = 0
	}
	if b.SubInterruptDamageThresholdPct > 1.0 {
		b.SubInterruptDamageThresholdPct = 0.10
	}

	// ── GRAPPLE THRESHOLDS ───────────────────────────────────────────────────
	if b.GrappleStaminaLowThreshold <= 0 || b.GrappleStaminaLowThreshold >= 1.0 {
		b.GrappleStaminaLowThreshold = 0.25
	}

	// ── GRAPPLE CONTROL AXIS (chunk 4b) ──────────────────────────────────────
	if b.GrappleStaminaPenaltyMax <= 0 || b.GrappleStaminaPenaltyMax > 1.0 {
		b.GrappleStaminaPenaltyMax = 0.60
	}
	if b.GrappleStaminaPenaltyCurve <= 0 {
		b.GrappleStaminaPenaltyCurve = 1.5
	}
	if b.GrappleEncumbrancePenaltyMax <= 0 || b.GrappleEncumbrancePenaltyMax > 1.0 {
		b.GrappleEncumbrancePenaltyMax = 0.80
	}
	if b.GrappleEncumbrancePenaltyCurve <= 0 {
		b.GrappleEncumbrancePenaltyCurve = 1.5
	}
	if !validPositiveActionCost(b.GrappleStaminaCostPerRound) {
		b.GrappleStaminaCostPerRound = 2
	}
	if b.GrappleControllerCostMultiplier <= 0 {
		b.GrappleControllerCostMultiplier = 1.0
	}
	if b.GrappleControlledCostMultiplier <= 0 {
		b.GrappleControlledCostMultiplier = 2.0
	}
	if b.PositionConsistencyCheckRounds <= 0 {
		b.PositionConsistencyCheckRounds = 10
	}

	// ── DARKNESS ─────────────────────────────────────────────────────────────
	if b.DarknessCombatPenalty <= 0 || b.DarknessCombatPenalty > 1.0 {
		b.DarknessCombatPenalty = 0.80
	}
	if b.DazzleCap <= 0 || b.DazzleCap > 1.0 {
		b.DazzleCap = 0.80
	}

	// ── DAMAGE ───────────────────────────────────────────────────────────────
	if b.MeleeDamageScale <= 0 {
		b.MeleeDamageScale = 0.30
	}
	if b.RhetoricDamageScale <= 0 {
		b.RhetoricDamageScale = 1.0
	}
	validateMitigationCurve(&b.PhysicalMitigationKnee, &b.PhysicalMitigationCap,
		&b.PhysicalMitigationAim, &b.PhysicalMitigationBend)
	validateMitigationCurve(&b.MagicalMitigationKnee, &b.MagicalMitigationCap,
		&b.MagicalMitigationAim, &b.MagicalMitigationBend)
	validateMitigationCurve(&b.ConvictionMitigationKnee, &b.ConvictionMitigationCap,
		&b.ConvictionMitigationAim, &b.ConvictionMitigationBend)

	// ── CRIT DAMAGE (chunk 5.11g) ───────────────────────────────────────────
	// Both defaults are non-zero, so both must default on <= 0: an absent key
	// unmarshals to the zero value, and the only way absence can fall back to
	// the Go default is to treat 0 as unset. The cost is that "0" is not
	// expressible in YAML for either knob — to disable skill scaling, set
	// CritDamagePerSkill to a negligible value rather than to 0.
	if b.CritDamageBase <= 0 {
		b.CritDamageBase = 2.0
	}
	if b.CritDamagePerSkill <= 0 {
		b.CritDamagePerSkill = 0.05
	}
	if b.CritDamageRankCap < 0 {
		b.CritDamageRankCap = 0
	}

	// ── SURPRISE ATTACK (chunk U10d) ────────────────────────────────────────
	// All three default to 1.0 on ANY non-positive value, including the zero an
	// absent YAML key unmarshals to. Deliberately NOT the `< 0 || > 1.0` shape
	// the deleted SurpriseAttack*Penalty knobs used: that shape leaves an absent
	// key at 0 forever, which is exactly why those five were silently inert.
	// 0 is nonsense for these; disabling is 1.0.
	if b.SurpriseOpeningStrikeMultiplier <= 0 {
		b.SurpriseOpeningStrikeMultiplier = 1.0
	}
	if b.SurpriseRangedStrikeMultiplier <= 0 {
		b.SurpriseRangedStrikeMultiplier = 1.0
	}
	if b.RangedUnengagedDamageMultiplier <= 0 {
		b.RangedUnengagedDamageMultiplier = 1.0
	}

	// Crit floors (chunk 5.11e). Unlike the knobs above, 0 IS meaningful here
	// and must survive: it is the off switch if the mechanic plays badly. So
	// only a negative value is corrected, and an absent key legitimately reads
	// as 0 rather than as the 0.01 default. Both are written explicitly in
	// _datafiles/config.yaml so absence never arises in practice.
	if b.MinAttackCritChance < 0 || b.MinAttackCritChance > 1.0 {
		b.MinAttackCritChance = 0.01
	}
	if b.MinDefenseCritChance < 0 || b.MinDefenseCritChance > 1.0 {
		b.MinDefenseCritChance = 0.01
	}

	// Crit bar (U6b). Slope 0 is legal (a flat bar); only a negative slope is
	// corrected. Floor must be positive.
	if b.CritBarSkillSlope < 0 {
		b.CritBarSkillSlope = 0.05
	}
	if b.CritBarFloor <= 0 {
		b.CritBarFloor = 1.5
	}
	// Ceiling 0 is LEGAL and means UNCAPPED -- the documented off-switch that
	// restores the pre-U6b unbounded bar. Do NOT use the <=0 idiom here: a
	// validator that "corrects" 0 back to 3.0 makes uncapping impossible.
	// Only a negative ceiling is corrected.
	if b.CritBarCeiling < 0 {
		b.CritBarCeiling = 3.0
	}

	// Both cutoffs are validated as a PAIR: an inverted or out-of-range pair
	// reverts both, so a typo cannot half-apply and ship a band layout nobody
	// authored.
	if b.AttackBandNormalThresholdPct <= 0 || b.AttackBandHeavyThresholdPct > 100 ||
		b.AttackBandNormalThresholdPct >= b.AttackBandHeavyThresholdPct {
		b.AttackBandNormalThresholdPct = 30
		b.AttackBandHeavyThresholdPct = 75
	}

	// DefenceBandNormalThreshold: 0 is not legal for the same reason
	// AttackBandNormalThresholdPct rejects it above -- a Go test binary never
	// loads config.yaml, so a permissive check would leave every test at zero
	// and retire the Weak defence band repo-wide.
	if b.DefenceBandNormalThreshold <= 0 || b.DefenceBandNormalThreshold > 5.0 {
		b.DefenceBandNormalThreshold = 0.5
	}

	// WeatherStrongFeltThreshold: 0 is not legal for the same reason
	// DefenceBandNormalThreshold rejects it above -- a Go test binary never
	// loads config.yaml, so a permissive check would leave every test at zero
	// and make every indoor/underground weather emote read Strong repo-wide.
	if b.WeatherStrongFeltThreshold <= 0 || b.WeatherStrongFeltThreshold > 1.0 {
		b.WeatherStrongFeltThreshold = 0.5
	}

	// `< 0`, not `<= 0`: CounterDamagePercent 0 is the documented off-switch
	// (counters connect but deal nothing); the <= idiom would silently restore
	// the default and make disabling counter damage impossible.
	if b.CounterDamagePercent < 0 {
		b.CounterDamagePercent = 0.5
	}

	// ── TOXICITY ────────────────────────────────────────────────────────────
	if b.ToxicityDecayPerTick <= 0 {
		b.ToxicityDecayPerTick = 1.0
	}
	// ToxicityBaseMax is a flat floor on tolerance, and 0 is the SHIPPED value:
	// tolerance is earned entirely from alchemy and vitality. Guard only against
	// a negative. The old `<= 0 -> 100` guard made that legal zero unreachable,
	// silently restoring a flat 100 ceiling and reverting the whole tolerance
	// model with nothing failing anywhere. ConfigFloat is a bare float64, so an
	// absent key and an explicit 0 are indistinguishable -- which is exactly why
	// the default has to BE zero rather than be patched in by a guard.
	if b.ToxicityBaseMax < 0 {
		b.ToxicityBaseMax = 0
	}
	// The next two are DIVISORS in Character.GetToxicityMax and must never be
	// zero, so the `<= 0` shape is correct here and must stay. Do not "tidy"
	// them to match ToxicityBaseMax above -- the difference is deliberate.
	if b.ToxicityAlchemyScale <= 0 {
		b.ToxicityAlchemyScale = 2.5
	}
	if b.ToxicityVitalityScale <= 0 {
		b.ToxicityVitalityScale = 3
	}
	if b.ToxicitySicknessDamagePct <= 0 {
		b.ToxicitySicknessDamagePct = 0.02
	}
	if b.ToxicityHighDecaySlowMult <= 0 {
		b.ToxicityHighDecaySlowMult = 0.5
	}

	// ── BLOOM ───────────────────────────────────────────────────────────────
	if b.BloomAddictionPerDose <= 0 {
		b.BloomAddictionPerDose = 1
	}
	if b.BloomAddictionDecayRounds <= 0 {
		b.BloomAddictionDecayRounds = 300
	}
	if b.BloomWithdrawalOnsetRounds <= 0 {
		b.BloomWithdrawalOnsetRounds = 60
	}
	if b.BloomMutationAdvanceChance <= 0 {
		b.BloomMutationAdvanceChance = 0.50
	}
	if b.BloomNewMutationChance <= 0 {
		b.BloomNewMutationChance = 0.10
	}
	if b.BloomCommunionRounds <= 0 {
		b.BloomCommunionRounds = 30
	}
	if b.BloomCrashRoundsMult <= 0 {
		b.BloomCrashRoundsMult = 2.5
	}
	if b.BloomDealerWafersPerDay <= 0 {
		b.BloomDealerWafersPerDay = 3
	}
	if b.BloomDealerWindowHours <= 0 {
		b.BloomDealerWindowHours = 24
	}
}
