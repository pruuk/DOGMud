package configs

// validateMobs sets defaults for mob AI, regen, damage, progression,
// mutations, pack scaling, gossip, moon phases, and manifestation fields.
func (b *Balance) validateMobs() {
	// ── MOB AI ───────────────────────────────────────────────────────────────
	if b.CombatMemoryDuration < 1 {
		b.CombatMemoryDuration = 300
	}
	if !bool(b.MobAIEnabled) {
		b.MobAIEnabled = true
	}
	if b.MobReactionDelayMin <= 0 {
		b.MobReactionDelayMin = 0.25
	}
	if b.MobReactionDelayMax <= 0 {
		b.MobReactionDelayMax = 2.0
	}
	if b.MobBTreeReactionBase <= 0 {
		b.MobBTreeReactionBase = 2.0
	}
	if b.MobBTreeReactionPerceptionScale < 1 {
		b.MobBTreeReactionPerceptionScale = 100
	}

	// ── MOB SCHEDULES ────────────────────────────────────────────────────────
	if b.ScheduleMaxPathRetries < 1 {
		b.ScheduleMaxPathRetries = 20
	}

	// ── MOB SLEEP & WAKE ─────────────────────────────────────────────────────
	if b.SleepRegenMultiplier <= 0 {
		b.SleepRegenMultiplier = 5.0
	}
	if b.SitRegenMultiplier <= 0 {
		b.SitRegenMultiplier = 2.0
	}
	if b.ScheduleWakeGraceRounds < 1 {
		b.ScheduleWakeGraceRounds = 50
	}

	// ── NPC-NPC IDLE CONVERSATIONS ───────────────────────────────────────────
	// 0 is the off switch for each (#317), so not `<= 0`; an absent key
	// still reaches the default through the -1 sentinel seeded in
	// newUnloadedConfig.
	if b.ConversationBaseChancePct < 0 {
		b.ConversationBaseChancePct = 1.0
	}
	if b.ConversationPlayerArrivalBoostPct < 0 {
		b.ConversationPlayerArrivalBoostPct = 25
	}
	if b.ConversationCooldownRounds < 0 {
		b.ConversationCooldownRounds = 50
	}

	// ── MOB REGEN ────────────────────────────────────────────────────────────
	clampPct := func(v *ConfigFloat, def ConfigFloat) {
		if *v <= 0 {
			*v = def
		}
		if *v > 1.0 {
			*v = 1.0
		}
	}
	clampPct(&b.MobHealthRegenPct, 0.01)
	clampPct(&b.MobStaminaRegenPct, 0.02)
	clampPct(&b.MobConvictionRegenPct, 0.02)

	// ── MOB DAMAGE ───────────────────────────────────────────────────────────
	// Absent keys must reproduce TODAY's split, not zero: a zero pair makes
	// every archetype distribution degenerate. Weights are RELATIVE and are
	// normalised at the point of use, so they need not sum to anything.
	if b.ArchetypePrimaryStatWeight <= 0 {
		b.ArchetypePrimaryStatWeight = ConfigFloat(0.80 / 3)
	}
	if b.ArchetypeSecondaryStatWeight <= 0 {
		b.ArchetypeSecondaryStatWeight = ConfigFloat(0.20 / 3)
	}
	// A secondary weight above the primary would invert the archetype, making a
	// "fighting" mob favour mental stats. Clamp rather than honour it.
	if b.ArchetypeSecondaryStatWeight > b.ArchetypePrimaryStatWeight {
		b.ArchetypeSecondaryStatWeight = b.ArchetypePrimaryStatWeight
	}

	if b.MobDamageMultiplier <= 0 {
		b.MobDamageMultiplier = 1.0
	}

	// ── MOB PROGRESSION ──────────────────────────────────────────────────────
	if b.MobProgressionRate <= 0 || b.MobProgressionRate > 1.0 {
		b.MobProgressionRate = 0.5
	}
	if b.MobStatCap < 1 {
		b.MobStatCap = 200
	}
	// Safety default: a config that omits this must get the cap back, not lose
	// it. There is no off-switch reading of 0 here -- a zero gain cap would
	// freeze every mob at spawn.
	if b.MobStatTrainingCap <= 0 {
		b.MobStatTrainingCap = 50
	}
	if b.MobSkillCap < 1 {
		b.MobSkillCap = 3
	}
	// Safety defaults: 0 is not an off-switch for either. A zero soft cap
	// would divide the curve by zero's guard and a zero hard cap would freeze
	// every mob's skills at spawn.
	if b.MobSkillSoftCap <= 0 {
		b.MobSkillSoftCap = 20
	}
	if b.MobSkillTrainingCap <= 0 {
		b.MobSkillTrainingCap = 25
	}
	// Cross-field invariant: a hard cap at or below the soft cap makes the
	// soft cap unreachable and the curve's second segment dead.
	if b.MobSkillTrainingCap <= b.MobSkillSoftCap {
		b.MobSkillTrainingCap = b.MobSkillSoftCap + 1
	}
	if b.MobSaveIntervalRounds < 1 {
		b.MobSaveIntervalRounds = 100
	}
	if b.MobInstanceMaxAgeDays < 1 {
		b.MobInstanceMaxAgeDays = 7
	}

	// ── MOB MUTATIONS ────────────────────────────────────────────────────────
	if b.MobMutationRate <= 0 || b.MobMutationRate > 1.0 {
		b.MobMutationRate = 0.3
	}

	// ── PACK SCALING ─────────────────────────────────────────────────────────
	if b.PackSurvivalRounds < 1 {
		b.PackSurvivalRounds = 10
	}
	if b.PackBonusTrainingPts < 1 {
		b.PackBonusTrainingPts = 1
	}
	if b.PackMaxBonus < 1 {
		b.PackMaxBonus = 5
	}
	if b.PackMaxSize == 0 {
		b.PackMaxSize = -1
	}
	if b.PackScatterRounds < 0 {
		b.PackScatterRounds = 2
	}

	// ── PACK ROAMING ────────────────────────────────────────────────────────
	// (PackMaxSize and PackScatterRounds covered in PACK SCALING above)

	// ── GOSSIP ───────────────────────────────────────────────────────────────
	// 0 turns gossip off (#317); an absent key reaches 75 through the -1
	// sentinel. 1 to 19 keep the old floor and read as 75.
	if b.GossipIntervalRounds < 0 || (b.GossipIntervalRounds > 0 && b.GossipIntervalRounds < 20) {
		b.GossipIntervalRounds = 75
	}
	// 0 turns hints off; an absent key reaches 150 (10 minutes) through the -1 sentinel.
	if b.GossipHintIntervalRounds < 0 {
		b.GossipHintIntervalRounds = 150
	}

	// ── AMBIENT (#317) ───────────────────────────────────────────────────────
	// Defaults are today's behaviour. 0 is legal and means off for every
	// knob but the report window, so the guards are `< 0`, reached by an
	// absent key through the -1 sentinels in newUnloadedConfig.
	if b.MobIdleChatterScale < 0 {
		b.MobIdleChatterScale = 1.0
	}
	if b.MobIdleMovementScale < 0 {
		b.MobIdleMovementScale = 1.0
	}
	if b.RoomIdleChancePct < 0 {
		b.RoomIdleChancePct = 5
	} else if b.RoomIdleChancePct > 100 {
		b.RoomIdleChancePct = 100
	}
	if b.TipIntervalRounds < 0 {
		b.TipIntervalRounds = 75
	}
	if b.AmbientListenerBudgetRounds < 0 {
		b.AmbientListenerBudgetRounds = 0
	}
	if b.AmbientRepeatLimit < 0 {
		b.AmbientRepeatLimit = 0
	}
	if b.AmbientRepeatWindowRounds < 0 {
		b.AmbientRepeatWindowRounds = 0
	}
	if b.AmbientTelemetryReportMinutes <= 0 {
		b.AmbientTelemetryReportMinutes = 5
	}

	// ── MOON PHASES ───────────────────────────────────────────────────────────
	if b.MoonStatModMax <= 0 {
		b.MoonStatModMax = 0.05
	}

	// ── MANIFESTATION ────────────────────────────────────────────────────────
	if b.ManifestStatScaleChaFactor < 1 {
		b.ManifestStatScaleChaFactor = 150
	}
	if b.ManifestStatScaleSkillFactor <= 0 {
		b.ManifestStatScaleSkillFactor = 0.02
	}

	// ── COMPANION CONVICTION ECONOMY ──────────────────────────────────────────
	if b.CompanionReserveSkillPct <= 0 {
		b.CompanionReserveSkillPct = 0.01
	}
	if b.CompanionReserveSkillCap <= 0 {
		b.CompanionReserveSkillCap = 0.55
	}
	if b.CompanionReserveMutPctPerRank <= 0 {
		b.CompanionReserveMutPctPerRank = 0.06
	}
	if b.CompanionReserveMutCap <= 0 {
		b.CompanionReserveMutCap = 0.24
	}
	if b.CompanionReserveTotalCap <= 0 {
		b.CompanionReserveTotalCap = 0.79
	}
	if b.FollowRejoinRounds <= 0 {
		b.FollowRejoinRounds = 8
	}
	if b.CompanionSoftCap < 1 {
		b.CompanionSoftCap = 5
	}
	if b.CompanionSoftCapApex < 1 {
		b.CompanionSoftCapApex = 7
	}
	if b.CompanionReserveDefault < 1 {
		// 2026-08-03: 350 → 280 alongside the -20% pass on every spell's
		// authored reserve, so charm (which uses this unscaled) prices like the
		// skeleton tier it always matched. U7b turned it into the BASE every
		// summon_pet_multiplier scales, so it now sets the whole ladder.
		b.CompanionReserveDefault = 280
	}
	if b.CharmDurationMinRounds < 1 {
		// ~3.4 minutes at RoundSeconds 4. What a scraped win buys, and what a
		// FLOORED win buys -- a mercy-granted success is not a dominant one.
		b.CharmDurationMinRounds = 30
	}
	if b.CharmDurationMaxRounds < 1 {
		// ~30 minutes. Deliberately short enough that a bond usually begins and
		// ends inside one session, which is what makes the destroy-on-logout
		// rule (spec 13) an edge case rather than a strategy.
		b.CharmDurationMaxRounds = 450
	}
	if b.CharmDurationMaxRounds < b.CharmDurationMinRounds {
		// A misconfigured pair must not invert the mechanic. Collapsing to a
		// fixed duration is strictly better than a curve that runs backwards.
		b.CharmDurationMaxRounds = b.CharmDurationMinRounds
	}
	if b.HomunculusCraftScale <= 0 {
		b.HomunculusCraftScale = 4.0
	}
	if b.HomunculusConvictionReserve < 1 {
		b.HomunculusConvictionReserve = 300
	}

	// ── GOAL SELECTION ───────────────────────────────────────────────────────
	if b.GoalSelectSwitchMargin <= 0 {
		b.GoalSelectSwitchMargin = 5.0
	}
	if b.GoalSelectMinHoldRounds < 1 {
		b.GoalSelectMinHoldRounds = 100
	}
	if !bool(b.GoalSelectTickEnabled) {
		// Default true: most installs want the tick path on.
		b.GoalSelectTickEnabled = true
	}
	if b.GoalPruneIntervalRounds < 1 {
		b.GoalPruneIntervalRounds = 50
	}
	if b.GoalAbandonDormantRounds < 1 {
		b.GoalAbandonDormantRounds = 600
	}
	if b.GuardWarnGraceRounds < 1 {
		b.GuardWarnGraceRounds = 50
	}
	if b.JusticeCrimeLookbackRounds < 1 {
		b.JusticeCrimeLookbackRounds = 1000
	}
	if b.JusticeBountyExpiryRounds < 1 {
		b.JusticeBountyExpiryRounds = 5000
	}
	if b.JusticeBountyMurderMult < 1 {
		b.JusticeBountyMurderMult = 2.0
	}
	if b.JusticeBountyRepMultMax < 1 {
		b.JusticeBountyRepMultMax = 2.0
	}
	if b.ArrestResistGraceRounds < 1 {
		b.ArrestResistGraceRounds = 3
	}
	if b.JusticeFineDecayPerRound < 1 {
		b.JusticeFineDecayPerRound = 5
	}
	if b.JusticeArrestRepReset == 0 {
		b.JusticeArrestRepReset = -10
	}
}
