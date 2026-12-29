package configs

// validateSpells sets defaults for spell costs, spellcasting parameters,
// and enchantment fields.
func (b *Balance) validateSpells() {
	// `<= 0`, not `< 0`: a pacing floor, not an off-switch. Conjure and the
	// corpse-free summons need no corpse and no target, so with no cooldown of
	// their own they ran at the shared special-move ceiling -- 225 casts/hour,
	// standing still, at ~100% engagement. That made manifestation the easiest
	// track in the game to grind. Sized to roughly the raise+assess rate.
	if b.ConjureCooldown <= 0 {
		b.ConjureCooldown = 36
	}

	// ── SPELL COSTS ──────────────────────────────────────────────────────────
	if b.SpellConvictionCostMultiplier <= 0 {
		b.SpellConvictionCostMultiplier = 1.0
	}
	if b.SpellHealthCostMultiplier <= 0 {
		b.SpellHealthCostMultiplier = 1.0
	}
	if b.SelfCastProgressionMultiplier <= 0 {
		b.SelfCastProgressionMultiplier = 0.5
	}

	// ── SPELLCASTING ─────────────────────────────────────────────────────────
	if b.SpellFoldsSkillFactor < 1 {
		b.SpellFoldsSkillFactor = 25
	}
	if b.SpellDamageScale <= 0 {
		b.SpellDamageScale = 1.0
	}
	if b.SpellDiscoveryBaseChance <= 0 {
		b.SpellDiscoveryBaseChance = 5.0
	}
	// `<= 0`, NOT `< 0`. See the field comments: an absent key must not read as
	// 0 and silently ungate spell discovery. There is no 0 off-switch here on
	// purpose; a very small ratio is the way to relax the gate.
	if b.SpellDiscoverySkillPerDifficulty <= 0 {
		b.SpellDiscoverySkillPerDifficulty = 1.0
	}
	if b.DiscoveryDifficultyWeightScale <= 0 {
		b.DiscoveryDifficultyWeightScale = 0.02
	}
	if b.SpellDiscoveryDecayRate <= 0 {
		b.SpellDiscoveryDecayRate = 0.1
	}
	if b.ConcentrationFloor <= 0 || b.ConcentrationFloor > 0.5 {
		b.ConcentrationFloor = 0.02
	}
	if b.ConcentrationDamageThresholdPct < 1 {
		b.ConcentrationDamageThresholdPct = 10
	}

	// Cast disruption by position (plan 3e). `<= 0` reverts: there is no zero
	// off-switch, so a deleted key never silently turns a roll off.
	for _, k := range []struct {
		knob *ConfigInt
		def  ConfigInt
	}{
		{&b.CastDisruptionSitting, 9},
		{&b.CastDisruptionProne, 30},
		{&b.CastDisruptionSupine, 25},
		{&b.CastDisruptionClinch, 40},
		{&b.CastDisruptionBackStandingHolding, 35},
		{&b.CastDisruptionBackStandingHeld, 50},
		{&b.CastDisruptionMountHolding, 35},
		{&b.CastDisruptionMountHeld, 60},
		{&b.CastDisruptionSideControlHolding, 30},
		{&b.CastDisruptionSideControlHeld, 55},
		{&b.CastDisruptionKneeOnBellyHolding, 30},
		{&b.CastDisruptionKneeOnBellyHeld, 50},
		{&b.CastDisruptionNorthSouthHolding, 30},
		{&b.CastDisruptionNorthSouthHeld, 45},
		{&b.CastDisruptionCrucifixHolding, 35},
		{&b.CastDisruptionCrucifixHeld, 70},
		{&b.CastDisruptionBackGroundHolding, 35},
		{&b.CastDisruptionBackGroundHeld, 65},
		{&b.CastDisruptionHalfGuardHolding, 30},
		{&b.CastDisruptionHalfGuardHeld, 40},
		{&b.CastDisruptionGuardHolding, 25},
		{&b.CastDisruptionGuardHeld, 40},
		{&b.CastDisruptionTurtleHolding, 35},
		{&b.CastDisruptionTurtleHeld, 45},
	} {
		if *k.knob <= 0 {
			*k.knob = k.def
		}
	}

	// ── POOL RESERVATION ─────────────────────────────────────────────────────
	if b.PoolReservationCapPct <= 0 || b.PoolReservationCapPct > 1 {
		// 0.66 (U7b). Both guards matter: <= 0 is "absent from config.yaml", and
		// > 1 would make the cap unreachable and silently disable the ceiling,
		// which is the one failure mode nobody would notice until U8 shipped.
		b.PoolReservationCapPct = 0.66
	}
	if b.MutationReserveUnitPct <= 0 || b.MutationReserveUnitPct > b.PoolReservationCapPct {
		// 0.11 (#680): six units fill the 0.66 ceiling. A unit wider than the
		// ceiling would make every reserving rank unreachable.
		b.MutationReserveUnitPct = 0.11
	}

	// ── ENCHANTMENTS ─────────────────────────────────────────────────────────
	if b.EnchantTierUpBaseChance <= 0 {
		b.EnchantTierUpBaseChance = 0.02
	}
	if b.EnchantTierUsesBase < 1 {
		b.EnchantTierUsesBase = 25
	}
	if b.EnchantTierUsesScale <= 0 {
		b.EnchantTierUsesScale = 2.5
	}
	if b.EnchantRemovalPenaltyRounds < 1 {
		b.EnchantRemovalPenaltyRounds = 50
	}
	if b.EnchantMaxTier < 1 {
		b.EnchantMaxTier = 4
	}
	if b.EnchantValueBonusPerTier <= 0 {
		b.EnchantValueBonusPerTier = 25
	}
}
