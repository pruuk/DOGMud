package hooks

import (
	"fmt"
	"maps"
	"math"
	"strings"
	"time"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/behaviortree"
	"github.com/GoMudEngine/GoMud/internal/bountyhunter"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/combat"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/crafting"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/goals"
	"github.com/GoMudEngine/GoMud/internal/justice"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/mutations"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/species"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/activity"
	"github.com/GoMudEngine/GoMud/internal/state/life"
	"github.com/GoMudEngine/GoMud/internal/targeting"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/GoMudEngine/GoMud/internal/worldevents"
)

func MobRoundTick(e events.Event) events.ListenerReturn {

	// Stage 38.4: Periodic mob instance saves
	roundCount := util.GetRoundCount()
	saveInterval := uint64(configs.GetBalanceConfig().MobSaveIntervalRounds)
	if saveInterval > 0 && roundCount%saveInterval == 0 {
		for _, mobInstanceId := range mobs.GetAllMobInstanceIds() {
			if mob := mobs.GetInstance(mobInstanceId); mob != nil {
				if err := mobs.SaveMobInstance(mob); err != nil {
					mudlog.Error("MobRoundTick.SaveMobInstance", "mob", mob.Character.Name, "error", err)
				}
			}
		}
	}

	// Stage 38.5.3: Pack scaling — award bonuses and emit events
	for _, bonus := range mobs.TickPackSurvival() {
		sig := worldevents.Local
		if bonus.ReachedMax {
			sig = worldevents.Regional
		}
		if len(bonus.MemberIds) > 0 {
			if firstMob := mobs.GetInstance(bonus.MemberIds[0]); firstMob != nil {
				zone := firstMob.Character.Zone
				region := ""
				if zCfg := rooms.GetZoneConfig(zone); zCfg != nil {
					region = zCfg.Region
				}
				if room := rooms.LoadRoom(firstMob.Character.RoomId); room != nil {
					sendVisualRoomText(room, messaging.CategoryMobEmote, fmt.Sprintf(
						`The <ansi fg="mobname">%s</ansi> pack moves with renewed coordination.`,
						bonus.GroupTag))
				}
				worldevents.EmitWorldEvent(worldevents.WorldEvent{
					Type:         worldevents.PackStrengthened,
					Significance: sig,
					ZoneName:     zone,
					RegionName:   region,
					MobName:      bonus.GroupTag,
					Description: fmt.Sprintf("The %s pack grows stronger through coordinated survival.",
						bonus.GroupTag),
				})
			}
		}
	}

	// Stage 42.8: Pack roaming — coordinate alpha election and pack state
	if mobs.PackRoamingEnabled() {
		mobs.TickPackRoaming()
	}

	// Stage 5.2: Bounty-hunter dispatch sweep — runs ONCE per round, before
	// the per-mob loop so it is never called N times per round.
	bountyhunter.RunDispatchSweep(roundCount)

	//
	// Do mob round maintenance
	//
	mb := configs.GetBalanceConfig()
	activeZones := rooms.SnapshotActiveZones()

	for _, mobInstanceId := range mobs.GetAllMobInstanceIds() {

		mob := mobs.GetInstance(mobInstanceId)

		if mob == nil {
			continue
		}

		room := rooms.LoadRoom(mob.Character.RoomId)
		active := room != nil && activeZones[room.Zone]

		// Idle lane — runs every round regardless of zone activity.
		// Players returning to a cold zone expect timers to have been
		// counting, and DoT ticks can still kill a mob.
		tickMobCooldowns(mob)
		expireMobCombatMemory(mob)
		tickMobCharmDuration(mob)
		// The clock and its expiry belong in the SAME lane. They are one
		// mechanism, and splitting them left a lapsed bond parked at zero for an
		// unbounded time in a cold zone: the creature stayed charmed, stayed a
		// companion, and kept reserving the caster's conviction until a player
		// happened to walk into that zone.
		//
		// This cannot make a grudge fire where it otherwise would not have. The
		// grudge requires the owner to be in the room, and a zone holding a player
		// is active by construction (SnapshotActiveZones counts players per zone),
		// so every grudge-eligible expiry was already reachable from the active
		// lane. What moves here is the QUIET unwind, which now happens on schedule
		// everywhere.
		//
		// Consequence, deliberately accepted: a charm's ExpiredCommand (befriend's
		// CharmExpiredRevert, despawns) can now run in an unpopulated zone. Every
		// other charm setter in the tree uses CharmPermanent or 99999, so in
		// practice nothing but this spell reaches it.
		tickMobCharmState(mob)
		tickMobConditions(mob, mobInstanceId)
		tickMobRecomputeGoals(mob, roundCount) // chunk 4.2 — strategic-layer selection
		if room != nil && mobs.IsGuardMob(mob.Groups) {
			tEnf := time.Now()
			justice.RunGuardEnforcement(mob, room, roundCount)
			util.TrackTime(`Enforcement`, time.Since(tEnf).Seconds())
		}

		// Death check always runs — a DoT tick in an idle zone should
		// still kill the mob. Skip the rest of the loop when the mob dies.
		//
		// U5c: BACKSTOP only, and skipping on DeathQueued rather than on health
		// is the whole point. A mob reaped here is dying but NOT queued, i.e. it
		// reached zero without going through ApplyHarm. Skipping on health would
		// skip exactly the population this exists to reap.
		//
		// The `continue` still fires for any dying mob, queued or not: a mob at
		// zero must not act while its death is in flight.
		if mob.Character.Health <= 0 && mob.Character.IsAlive() {
			if shouldSweepReap(&mob.Character) {
				mudlog.Debug("U5c sweep", "reason", "unattributed death",
					"mob", mob.Character.Name, "instanceId", mobInstanceId)
				mob.Character.Die(state.ActorRef{}, life.TriggerHealthZero)
			}
			continue
		}

		if !active {
			continue
		}

		// Active-only — skipped entirely in idle zones. Progression,
		// state machines coupled to combat, and player-facing work
		// (crafting) all gate behind at least one player in the zone.
		tickMobProneRecovery(mob)
		tickMobMutationAcquisition(mob, &mb)
		if mob.Character.IsInCombat() && shouldFrenzy(mutations.HasMutationFlag(mob.Character.Mutations, "battle-frenzy"), mob.Character.Health, mob.Character.HealthMax.Value) {
			mob.AddCondition(bloodFrenzyConditionId, "blood-frenzy")
		}
		tickMobCrafting(mob)
		revalidateMobStats(mob)
	}

	// Drain behavior tree delayed action queue
	behaviortree.GetEngine().DrainQueue()

	return events.Continue
}

// tickMobCooldowns — matches the current inline block at line 97.
func tickMobCooldowns(mob *mobs.Mob) {
	mob.Character.Cooldowns.RoundTick()
}

// expireMobCombatMemory — current inline block at lines 99–105.
func expireMobCombatMemory(mob *mobs.Mob) {
	if mob.CombatMemory != nil {
		if mobs.CombatMemoryExpired(mob.CombatMemory, util.GetRoundCount(),
			int(configs.GetBalanceConfig().CombatMemoryDuration)) {
			mob.CombatMemory = nil
		}
	}
}

// tickMobProneRecovery — current inline block at lines 107–118.
func tickMobProneRecovery(mob *mobs.Mob) {
	if attemptMade, success := mob.Character.AttemptRecovery(recoveryContest(&mob.Character)); attemptMade {
		if room := rooms.LoadRoom(mob.Character.RoomId); room != nil {
			// Silent to a reader who does not perceive a hidden mob, not
			// "Something ..." (owner R3, #458).
			mName, unseenBy := mobSeenName(mob, room, 0), mobActUnseenBy(room, mob)
			if success {
				sendVisualRoomText(room, messaging.CategoryMobEmote, mName+" clambers to their feet in a rushed panic.", unseenBy...)
			} else {
				sendVisualRoomText(room, messaging.CategoryMobEmote, mName+" attempts to stand, but slips and falls in the chaos of battle.", unseenBy...)
			}
		}
	}
}

// tickMobCharmDuration — current inline block at lines 120–122. Simple
// rounds decrement; the expiry + re-roll dance is a separate helper.
func tickMobCharmDuration(mob *mobs.Mob) {
	if mob.Character.Charmed != nil && mob.Character.Charmed.RoundsRemaining > 0 {
		mob.Character.Charmed.RoundsRemaining--
	}
}

// tickMobConditions — current inline block at lines 124–160.
func tickMobConditions(mob *mobs.Mob, mobInstanceId int) {
	// #220: a light or darkness about to run out on this Trigger has its
	// room snapshotted first, for its end line at the prune.
	keepEndLineSnapshots(&mob.Character, rooms.LoadRoom(mob.Character.RoomId))

	if triggeredConditions := mob.Character.Conditions.Trigger(); len(triggeredConditions) > 0 {
		triggeredConditionIds := []int{}
		for _, condition := range triggeredConditions {
			// Fill a zero TickAmount the way the player tick does; before
			// this, every event-applied mob heal-over-time and
			// damage-over-time skipped the branch below and never landed.
			// Read the RETURNED amount, not condition.TickAmount.
			mobConditionSpec := conditions.GetConditionSpec(condition.ConditionId)
			if tickAmt := fillZeroTickAmount(&mob.Character, condition, mobConditionSpec); tickAmt != 0 {
				if mobConditionSpec != nil {
					// condition.TickAmount is SIGNED: conditions.ComputeTickAmount returns a
					// negative value for TickPercent < 0, so this is a
					// damage-over-time delivery path as well as a regen one.
					// Routing it to ApplyRestore alone would silently delete every
					// DoT condition, because ApplyRestore no-ops on non-positive input.
					// Hence the sign split; ApplyHarm takes a POSITIVE amount, so
					// negate.
					//
					// The harm is the record's caster's (#240): a tick that kills
					// names them, and a health tick credits them in the damage
					// map every mob-death consumer reads. A record nobody cast
					// harms anonymously, as before.
					switch mobConditionSpec.TickPool {
					case "health":
						if tickAmt > 0 {
							mob.Character.ApplyRestore(characters.PoolHealth, tickAmt)
						} else if tickAmt < 0 {
							creditMobHarm(mob, condition.Caster, -tickAmt)
							mob.Character.ApplyHarm(characters.PoolHealth, -tickAmt, condition.Caster)
							cancelDamageConditions(&mob.Character)
							// See tickCauseFor and deathCauseFor: captures the
							// cause at tick-landing time so a record already
							// Expired or pruned by the time a death is
							// announced still has one. Nothing reads a mob's
							// cause yet — mob deaths do not announce one —
							// this is stamped for symmetry with the player
							// tick path.
							if cause := tickCauseFor(mobConditionSpec); cause != "" {
								mob.Character.LastTickCause = cause
								mob.Character.LastTickCauseRound = util.GetRoundCount()
							}
						}
					case "stamina":
						if tickAmt > 0 {
							mob.Character.ApplyRestore(characters.PoolStamina, tickAmt)
						} else if tickAmt < 0 {
							mob.Character.ApplyHarm(characters.PoolStamina, -tickAmt, condition.Caster)
						}
					case "conviction":
						if tickAmt > 0 {
							mob.Character.ApplyRestore(characters.PoolConviction, tickAmt)
						} else if tickAmt < 0 {
							mob.Character.ApplyHarm(characters.PoolConviction, -tickAmt, condition.Caster)
						}
					}
				}
			}
			// Trigger text. The player round tick has always sent it; this mob
			// tick never did, so a mob holding a trigger-text condition showed
			// nothing. Room line only, because a mob has no client. Visual,
			// because the text describes what the room sees. Sent on every
			// trigger, including the expiring one (whole-branch review,
			// slice 1): PruneConditions' end narration is a separate, later line
			// for the record's close, not a substitute for the trigger text
			// on a one-trigger record. Same shape as the mob branch of
			// PruneConditions, so the line gets the same condition colour.
			if trigSpec := conditions.GetConditionSpec(condition.ConditionId); trigSpec != nil && len(trigSpec.Narration(conditions.PhaseTrigger).Observer) > 0 {
				if room := rooms.LoadRoom(mob.Character.RoomId); room != nil {
					holderName, holderPlainName := conditionMobNames(mob)
					roles := trigSpec.Narrate(conditions.PhaseTrigger, holderName, holderPlainName)
					if roles.Observer != "" {
						// HidingNames: see the user-side twin and
						// Condition_ApplyConditions.go. A bare {actee_plain} is
						// invisible to tag-based Anonymize. Only to the
						// players who perceive the mob (#458).
						room.SendTextVisualHidingNames(messaging.CategoryConditionApply,
							roles.Observer,
							[]string{mob.Character.GetCharacterName(false)},
							conditionLineUnseenBy(room, &mob.Character)...)
					}
				}
			}
			triggeredConditionIds = append(triggeredConditionIds, condition.ConditionId)
		}
		events.AddToQueue(events.ConditionsTriggered{MobInstanceId: mobInstanceId, ConditionIds: triggeredConditionIds})
	}
}

// tickMobMutationAcquisition — current inline block at lines 162–260.
func tickMobMutationAcquisition(mob *mobs.Mob, mb *configs.Balance) {
	// Machines/constructs never acquire mutations — the Chrysalis is biological.
	if sp := species.GetSpecies(mob.Character.SpeciesId); sp != nil && sp.MutationImmune {
		return
	}
	if !(bool(mb.MobMutationEnabled) && mob.Character.IsInCombat()) {
		return
	}
	canAcquire := len(mob.Character.Mutations) < int(mb.MutationMaxCount)
	canDeepen := mutations.CanDeepen(mob.Character.Mutations)
	if !(canAcquire || canDeepen) {
		return
	}
	mob.Character.MutationProgress += float64(mb.MutationProgressGainPerRound) * float64(mb.MobMutationRate)
	load := mutations.GetMutationLoad(mob.Character.Mutations)
	threshold := float64(mb.MutationBaseProgress) *
		math.Pow(float64(mb.MutationProgressScale), load)
	if mob.Character.MutationProgress < threshold {
		return
	}
	// Progress resets, and graph drift fades, only when something was granted:
	// a tick where nothing fits keeps its progress for the next one (#680).
	doDeepen := false
	if canAcquire && canDeepen {
		if util.Rand(100) < int(mb.MutationDeepenChance*100) {
			doDeepen = true
		}
	} else if canDeepen && !canAcquire {
		doDeepen = true
	}

	if doDeepen {
		if mutId := mutations.RollDeepening(mob.Character.Mutations); mutId != "" {
			resetMobMutationProgress(mob, mb)
			mob.Character.Mutations[mutId]++
			newLevel := mob.Character.Mutations[mutId]
			if spec := mutations.GetMutation(mutId); spec != nil {
				if room := rooms.LoadRoom(mob.Character.RoomId); room != nil {
					sendVisualRoomText(room, messaging.CategoryMutation, fmt.Sprintf(
						`<ansi fg="magenta">The mutation in <ansi fg="mobname">%s</ansi> intensifies.</ansi>`,
						mob.Character.Name))
				}
				sig := worldevents.Local
				if spec.Rarity >= 5 {
					sig = worldevents.Regional
				}
				if newLevel >= int(mb.MutationMaxLevel) {
					if sig < worldevents.Global {
						sig++
					}
				}
				zone := mob.Character.Zone
				region := ""
				if zCfg := rooms.GetZoneConfig(zone); zCfg != nil {
					region = zCfg.Region
				}
				worldevents.EmitWorldEvent(worldevents.WorldEvent{
					Type:         worldevents.MobMutationAdvanced,
					Significance: sig,
					ZoneName:     zone,
					RegionName:   region,
					MobName:      mob.Character.Name,
					Description: fmt.Sprintf("%s's %s deepens to level %d",
						mob.Character.Name, spec.Name, newLevel),
				})
			}
			return
		}
		// No owned mutation could take another rank: fall through to acquiring.
	}

	if canAcquire {
		// The roll reads the drift as faded by this mutation event; the faded
		// copy is kept only if something is granted.
		decayed := maps.Clone(mob.Character.ClusterAffinity)
		mutations.DecayAffinity(decayed, float64(mb.MutationAffinityDecay))
		sp := species.GetSpecies(mob.Character.SpeciesId)
		aff := mutations.EffectiveAffinity(mob.Character.Mutations, decayed)
		pool := mutations.GetGraphPool(mob.Character.Mutations, aff, sp)
		if mutId := mutations.RollAcquisition(pool); mutId != "" {
			mob.Character.ClusterAffinity = decayed
			mob.Character.MutationProgress = 0
			applyAcquiredMutation(mob, mutId)
		}
	}
}

// resetMobMutationProgress clears a mob's mutation progress after a grant and
// fades its mutation-graph drift so recent behavior dominates.
func resetMobMutationProgress(mob *mobs.Mob, mb *configs.Balance) {
	mob.Character.MutationProgress = 0
	mutations.DecayAffinity(mob.Character.ClusterAffinity, float64(mb.MutationAffinityDecay))
}

// applyAcquiredMutation applies a newly rolled mutation to a mob:
// records it, announces it (room text + world event), and re-evaluates
// the mob's archetype against its mutation pulls (2026-07-10 shift
// feature — acquisition only; deepening never re-archetypes).
// Extracted from tickMobMutationAcquisition so the deterministic
// side-effect path is testable without the RNG/threshold plumbing.
func applyAcquiredMutation(mob *mobs.Mob, mutId string) {
	if mob.Character.Mutations == nil {
		mob.Character.Mutations = make(map[string]int)
	}
	mob.Character.Mutations[mutId] = 1
	if spec := mutations.GetMutation(mutId); spec != nil {
		if room := rooms.LoadRoom(mob.Character.RoomId); room != nil {
			sendVisualRoomText(room, messaging.CategoryMutation, fmt.Sprintf(
				`<ansi fg="magenta">Something shifts in <ansi fg="mobname">%s</ansi>. %s</ansi>`,
				mob.Character.Name, spec.Visual))
		}
		sig := worldevents.Local
		if spec.Rarity >= 8 {
			sig = worldevents.Global
		} else if spec.Rarity >= 5 {
			sig = worldevents.Regional
		}
		zone := mob.Character.Zone
		region := ""
		if zCfg := rooms.GetZoneConfig(zone); zCfg != nil {
			region = zCfg.Region
		}
		worldevents.EmitWorldEvent(worldevents.WorldEvent{
			Type:         worldevents.MobMutationGained,
			Significance: sig,
			ZoneName:     zone,
			RegionName:   region,
			MobName:      mob.Character.Name,
			Description: fmt.Sprintf("%s has manifested a mutation: %s",
				mob.Character.Name, spec.Name),
		})
	}

	behaviortree.ReevaluateArchetypeShift(mob)
}

// tickMobCharmState handles a charm reaching the end of its clock.
//
// For a CHARMED COMPANION the expiry is the grudge: the creature breaks free
// and turns on the caster. That is the whole risk half of charm's risk/reward
// -- a bond whose length the player was never told is a bond they cannot plan
// around, and something they geared and trained may be standing next to them
// when it lapses.
//
// The re-roll ladder that used to live here is gone (U10c Slice C). Duration is
// decided once, by the margin that won the contest.
func tickMobCharmState(mob *mobs.Mob) {
	if !mob.Character.IsCharmed() || mob.Character.Charmed.RoundsRemaining != 0 {
		// characters.CharmPermanent is -1, not 0, and tickMobCharmDuration only
		// decrements while RoundsRemaining > 0. A permanent bond therefore never
		// reaches this branch from either direction.
		return
	}

	cmd := mob.Character.Charmed.ExpiredCommand

	charmedUserId := mob.Character.GetCharmedUserId()
	var owner *users.UserRecord
	if charmedUserId > 0 {
		owner = users.GetByUserId(charmedUserId)
	}

	// -- Was this a charmed COMPANION? --------------------------------------
	// Five other systems put a creature in Charmed state -- summons, brood
	// spawns, the homunculus, befriend, and behaviour-tree companions -- and
	// applyMobEffect_charm is the only producer of CompanionCharmed in the
	// codebase.
	//
	// This is deliberately SEPARATE from the grudge decision below. The gates
	// decide whether the creature ATTACKS; they must never decide whether the
	// bookkeeping happens. Slice C conflated the two and shipped a bond that,
	// when it lapsed with its owner in another room, broke the charm but left
	// the CompanionInfo record in place -- holding its conviction reservation
	// and its companion slot forever, and still being dragged along by
	// the old companion transport, which iterated Companions with no charm
	// check (the follow engine's walk and carry ask isCompanionOf).
	wasCompanion := false
	if owner != nil {
		if comp := owner.Character.GetCompanionByInstanceId(mob.InstanceId); comp != nil &&
			comp.SourceType == characters.CompanionCharmed {
			wasCompanion = true
		}
	}

	// -- Gate 1: only a charmed companion grudges ----------------------------
	// A conjured creature turning on its conjurer would be a bug, not a
	// mechanic.
	grudge := wasCompanion

	// -- Gate 2: the owner must be PRESENT to receive it ---------------------
	// A bond lapsing while the caster is elsewhere must not manufacture a
	// creature that hunts them across zones. Aggro at range is how charm would
	// become a griefing tool rather than a gamble (spec 3.10).
	if grudge && owner.Character.RoomId != mob.Character.RoomId {
		grudge = false
	}

	// -- Gate 3: the owner must not be LEAVING -------------------------------
	// A clean logout cannot reach this: saveCompanionState destroys every
	// companion instance before HandleLeave's Expire() loop runs, so the mob is
	// gone by the time any tick could see it. LINK-DEAD is the live case -- a
	// zombied player stays in the room while the clock keeps running, and
	// firing a grudge at someone whose connection just dropped is indefensible.
	// (users.go's own link-dead cleanup zeroes RoundsRemaining, but only for the
	// tutorial Guide, which is not a charmed companion.)
	if grudge && owner.Character.HasAdjective(`zombie`) {
		grudge = false
	}

	if grudge {
		owner.SendText(messaging.CategorySpellMental, fmt.Sprintf(
			`<ansi fg="red-bold">%s breaks free of your control!</ansi>`, mob.Character.Name))
		if room := rooms.LoadRoom(mob.Character.RoomId); room != nil {
			sendVisualRoomText(room, messaging.CategoryMobEmote, fmt.Sprintf(
				`<ansi fg="red">%s snarls and turns on %s!</ansi>`,
				mob.Character.Name, owner.Character.Name), owner.UserId)
		}
	}

	// -- Bookkeeping, which is NOT gated -------------------------------------
	// Order is dismiss.go's, for dismiss.go's recorded reason: drop the
	// companion record BEFORE anything that can trigger room-wide combat logic,
	// or aggro re-enters combat resolution while the pet is half removed --
	// still on Companions, no longer charmed.
	mob.Character.RemoveCharm()
	if owner != nil {
		owner.Character.TrackCharmed(mob.InstanceId, false)
	}

	if wasCompanion {
		owner.Character.RemoveCompanion(mob.InstanceId)

		// RemoveCompanion alone does not give the conviction back. The
		// reservation is DERIVED from the live companion slice during
		// RecalculateStats, and the bar the player is staring at is refreshed
		// by the event -- which matters most when the bond broke in their face,
		// because they are now being attacked.
		owner.Character.RecalculateStats()
		events.AddToQueue(events.CharacterVitalsChanged{UserId: owner.UserId})
	}

	// Only now may aggro be set.
	if grudge {
		targeting.Commit(&mob.Character, state.ActorRef{UserId: owner.UserId}, targeting.ReasonAttack)
	}

	runCharmExpiredCommand(mob, cmd)
}

// runCharmExpiredCommand fires the semicolon-separated ExpiredCommand string a
// charm may carry (befriend uses it to revert the mob).
func runCharmExpiredCommand(mob *mobs.Mob, cmd string) {
	if cmd == `` {
		return
	}
	for c := range strings.SplitSeq(cmd, `;`) {
		if c = strings.TrimSpace(c); len(c) > 0 {
			mob.Command(c)
		}
	}
}

// tickMobCrafting advances or completes an active mob crafting operation.
// The mob-only combat-cancel block that previously lived here has been
// deleted — Activity_Cascades.go (Task 5) now handles combat-entry cancel
// for both mobs and players via the cascade observer (parity per AC-038).
func tickMobCrafting(mob *mobs.Mob) {
	if mob.Character.Activity == nil || !mob.Character.Activity.IsCrafting() {
		return
	}
	cd, complete := mob.Character.Activity.AdvanceCraftingRound()
	if !complete {
		return
	}
	recipe := crafting.GetRecipe(cd.RecipeId)
	_ = mob.Character.Activity.TransitionToFree(state.TransitionReason{
		Trigger: activity.TriggerCraftComplete,
		Actor:   mob.Character.Activity.Self(),
	})
	if recipe == nil {
		return
	}
	sl := mob.Character.Skills[recipe.Skill]

	// U10b-1b: the same contest players get. SelectIngredients names the
	// concrete items ConsumeIngredients will take below, so difficulty rides on
	// the materials actually spent rather than on the recipe's declared tags.
	consumed := crafting.SelectIngredients(
		mob.Character.Items, mob.Character.ComponentItems, recipe)
	craftScore := crafting.CraftScore(
		float64(mob.Character.GetStatValue(crafting.CraftPrimaryStat(recipe))), sl)
	// sight ramp (plan 5b): the crafter needs to see.
	sightMult := messaging.SightMult(&mob.Character, combat.SightRoom(rooms.LoadRoom(mob.Character.RoomId)))
	craftScore *= sightMult
	craftDiff := crafting.CraftDifficulty(
		recipe.SkillMinimum, crafting.DearestMaterialTier(consumed))
	contestRes := crafting.RunCraftContest(craftScore, craftDiff)

	salvageScore := crafting.CraftScore(
		float64(mob.Character.GetStatValue(skills.GetSkillPrimaryStat(string(skills.Salvage)))),
		mob.Character.GetSkillLevel(skills.Salvage)) * sightMult
	compRes, err := crafting.CompleteCraft(crafting.CraftCompletionRequest{
		Recipe:        recipe,
		CraftSkill:    mob.Character.CraftQualityLevel(sl),
		MakerName:     mob.Character.Name,
		CraftedRound:  util.GetRoundCount(),
		ConsumedItems: consumed,
		ContestResult: contestRes,
		HasContest:    true,
		SalvageScore:  salvageScore,
		SalvageDiff:   craftDiff,
	})
	if err != nil {
		mudlog.Warn("tickMobCrafting", "mob", mob.Character.Name, "recipe", recipe.RecipeId, "error", err)
		return
	}

	// U10b-1 Task 16: above the branch, so a failed mob craft trains at
	// ProgressionFailureFraction rather than nothing.
	mob.Character.AwardResolved(0, compRes.Succeeded,
		mob.Character.CandidateFor(recipe.Skill))

	mob.Character.Items, mob.Character.ComponentItems =
		crafting.ConsumeIngredients(
			mob.Character.Items,
			mob.Character.ComponentItems,
			recipe)

	room := rooms.LoadRoom(mob.Character.RoomId)
	if compRes.Succeeded {
		for _, out := range compRes.Outputs {
			if !mob.Character.StoreItem(out) && out.ItemId > 0 && room != nil {
				// Too much to carry: the made item falls at the crafter's
				// feet rather than vanishing (#696).
				room.AddItem(out, false)
			}
		}
		if room != nil {
			actions.NarrateCraftPhase(actions.NewMobActorInRoom(mob, room), recipe, crafting.PhaseSuccess, room)
		}
	} else {
		for _, salv := range compRes.Salvaged {
			if !mob.Character.StoreItem(salv) && salv.ItemId > 0 && room != nil {
				room.AddItem(salv, false)
			}
		}
		if room != nil {
			actions.NarrateCraftPhase(actions.NewMobActorInRoom(mob, room), recipe, crafting.PhaseFailure, room)
		}
	}
}

// revalidateMobStats — current inline line 402.
func revalidateMobStats(mob *mobs.Mob) {
	mob.Character.Validate()
}

// tickMobRecomputeGoals runs the chunk-4.2 goal-selection pipeline
// once per round for the given mob. Cheap-paths to no-op when the
// mob has zero goals (the common case at 4.2 ship — 4.3/4.5 populate
// goals). The configs.Balance.GoalSelectTickEnabled gate is wired in
// Task 9 when the field exists.
func tickMobRecomputeGoals(mob *mobs.Mob, nowRound uint64) {
	if mob == nil {
		return
	}
	// Config gate — disabled means tick path is off (eager mutation
	// recompute still runs to keep cache consistent).
	if !bool(configs.GetBalanceConfig().GoalSelectTickEnabled) {
		return
	}
	templateId := int(mob.MobId)
	name := util.ConvertForFilename(mob.Character.Name)
	if len(goals.GoalsOf(templateId, name)) == 0 {
		return // cheap path: no goals to select among
	}
	if shouldPruneGoals(nowRound, templateId, int(configs.GetBalanceConfig().GoalPruneIntervalRounds)) {
		goals.Prune(templateId, name, mob, time.Now().UTC(), nowRound)
	}
	goals.Recompute(templateId, name, mob, nowRound)
}

// shouldPruneGoals gates the 4.6 prune sweep: runs every `interval`
// rounds, staggered per mob template so all mobs don't prune on the same
// tick. interval <= 0 disables pruning.
func shouldPruneGoals(nowRound uint64, templateId, interval int) bool {
	if interval <= 0 {
		return false
	}
	return (nowRound+uint64(templateId))%uint64(interval) == 0
}
