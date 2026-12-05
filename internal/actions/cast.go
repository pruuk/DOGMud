package actions

import (
	"fmt"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/combatvocab"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/spells"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// CastResult holds all shared output from InitiateCast. The caller (user or
// mob wrapper) uses this to apply wrapper-specific logic and then commit the
// cast via the Activity machine.
type CastResult struct {
	// SpellInfo is the resolved spell data. Non-nil on success.
	SpellInfo *spells.SpellData

	// Initiated is true when all shared checks passed and cast data is ready.
	Initiated bool

	// Early-exit flags — exactly one will be true when Initiated is false.
	InvalidSpell   bool // spell not found by ID or name
	SpellNotKnown  bool // actor does not know the spell (player check only)
	AlreadyCasting bool // character already has an Activity cast in progress
	OnCooldown     bool // special-move (or conjure) cooldown blocked the cast
	// SharedCooldown is true when OnCooldown came from the shared special-move
	// timer, not the conjure one, so the refusal can say why (#264).
	SharedCooldown bool
	NoTarget       bool // required target could not be resolved

	// RefusalExplained is set alongside NoTarget when the refusal has ALREADY
	// been narrated to the actor with a specific reason -- a protected NPC, a
	// player target for a mob-only spell, or a person PvP rules protect here.
	//
	// Without it the caller adds its generic "You need a target to cast that
	// spell", which flatly contradicts the line before it: the player DID name a
	// target and was told why it was refused, then gets told they named nobody.
	// A 2026-08-24 playtest caught both paths back to back:
	//
	//	You can't target Food Vendor with a harmful spell.
	//	You need a target to cast that spell.
	//
	//	You cannot bend another person's mind to your will.
	//	You need a target to cast that spell.
	RefusalExplained bool

	// Computed values exposed so the wrapper can apply its own logic.
	FoldsNeeded   int
	FoldsPerRound int
	TotalCost     int // conviction cost (base, no multiplier applied)

	// Resolved targets and rest string.
	TargetUserIds        []int
	TargetMobInstanceIds []int
	SpellRest            string
}

// CastCooldown is the cooldown a cast of spell claims (key, rounds):
// corpse-free summons their own long `conjure` key, every other spell the
// shared special-move budget. InitiateCast claims it and castReadiness
// checks it, so a button, a trigger and the cast agree (owner 2026-12-05 E4).
//
// Corpse-free summons need no corpse and no target, so sharing the 4-round
// special-move budget let conjure-water run at the 225/hr ceiling standing
// still, with a free summon/dismiss loop (dismiss has no cooldown and costs
// no slot). Discriminated on SummonMobId: raise spells carry it too but are
// excluded by SummonRequiresCorpse, and charm has no SummonMobId at all, so
// it stays a normal combat action on the shared budget.
func CastCooldown(spell *spells.SpellData) (key string, rounds int) {
	cfg := configs.GetBalanceConfig()
	if spell.SummonMobId > 0 && !spell.SummonRequiresCorpse {
		return `conjure`, int(cfg.ConjureCooldown)
	}
	return SpecialMoveCooldownTag, int(cfg.SpecialMoveCooldown)
}

// InitiateCast performs all shared cast setup logic for both player and mob
// callers:
//
//  1. Spell lookup (by ID then by display-name prefix)
//  2. Already-casting guard
//  3. Special-move cooldown gate (shared with bash / kick / trip)
//  4. Target resolution by spell type
//  5. Fold calculation
//  6. CastingState construction (NOT applied to char — caller does that)
//
// Player-only concerns (initiation roll, conviction pre-check, mutation
// modifiers, skill events, onCast script) are intentionally left to the
// caller.
//
// spellName is the raw first token (spell ID or partial display name).
// targetName is the remainder of the command line after the spell name.
// For mob callers, spellName should already be lowercased.
func InitiateCast(actor Actor, spellName, targetName string) CastResult {
	char := actor.GetCharacter()
	room := actor.GetRoom()

	// 1. Spell lookup — by exact ID first, then display-name prefix.
	spellInfo := spells.GetSpell(spellName)
	if spellInfo == nil {
		spellInfo = spells.FindSpellByName(spellName)
	}
	if spellInfo == nil {
		return CastResult{InvalidSpell: true}
	}

	// 2. Already casting?
	if char.Activity != nil && char.Activity.IsCasting() {
		return CastResult{SpellInfo: spellInfo, AlreadyCasting: true}
	}

	// 2b. Sight (follow-up slice A). A player must see what a targeted cast
	// aims at. The refusal is narrated and nothing has been spent.
	aim, refused := admitCastAim(actor, spellInfo, targetName)
	if refused {
		return CastResult{SpellInfo: spellInfo, NoTarget: true, RefusalExplained: true}
	}
	targetName = aim.targetName

	// 3. Resolve targets by spell type.
	// Cooldown is applied AFTER target resolution so that typos,
	// missing targets, and invalid targets don't consume the cooldown.
	targetUserIds := []int{}
	targetMobInstanceIds := []int{}
	spellRest := ``

	// The last arm below (Targeting == TargetSelf) is the catch-all: no other
	// case matches a self cast. validateAxes guarantees a self cast is
	// non-harm, so that arm never needs a harm/help split of its own.
	switch {

	case spellInfo.IsHarm() && spellInfo.Targeting == combatvocab.TargetSingle:
		if targetName != `` {
			pId, mId := room.FindByNameSeenBy(castViewer(actor), targetName)
			if mId > 0 {
				// Companions, non-combatants and player_attack_immune mobs are
				// off-limits to harmful spells, exactly as they are to melee.
				if rejectHarmTarget(actor, mId) {
					return CastResult{SpellInfo: spellInfo, NoTarget: true, RefusalExplained: true}
				}
				targetMobInstanceIds = append(targetMobInstanceIds, mId)
			} else if pId > 0 {
				// Charm is mob-only, which the helpfile has always said and
				// nothing enforced. Refused HERE, at target validation, so the
				// player is told before spending a 36-fold channel and 120
				// conviction on it.
				//
				// Until U10c this was a silent no-op: charm declares
				// damage_type social now, but back then it declared no
				// target_defense_type, so a player target took resolveSpell's
				// uncontested shortcut into the player-target effect switch,
				// which had no charm arm. Now that charm routes to the (spell, social)
				// pairing, leaving it unguarded would be worse -- a real
				// contest charging the victim conviction for a defy and
				// training their rhetoric, still for no effect. Mind control
				// of another character is a PvP feature with its own design
				// questions; see spec 14.
				if spellInfo.EffectType == "charm" {
					actor.SendText(messaging.CategoryRefusal,
						`You cannot bend another person's mind to your will.`)
					return CastResult{SpellInfo: spellInfo, NoTarget: true, RefusalExplained: true}
				}
				// Players cannot self-target harmful single spells; mobs can
				// since they would never target themselves this way in practice.
				if actor.IsPlayer() && pId == actor.GetUserId() {
					return CastResult{SpellInfo: spellInfo, NoTarget: true}
				}
				// PvP check: block targeting other players if PvP isn't allowed
				if actor.IsPlayer() {
					casterUser := users.GetByUserId(actor.GetUserId())
					targetUser := users.GetByUserId(pId)
					if casterUser != nil && targetUser != nil {
						if pvpErr := room.CanPvp(casterUser, targetUser); pvpErr != nil {
							actor.SendText(messaging.CategoryRefusal, pvpErr.Error())
							return CastResult{SpellInfo: spellInfo, NoTarget: true, RefusalExplained: true}
						}
					}
				}
				targetUserIds = append(targetUserIds, pId)
			} else {
				return CastResult{SpellInfo: spellInfo, NoTarget: true}
			}
		} else if actor.IsPlayer() {
			// Player fallback: current aggro → party leader's aggro.
			// A player_attack_immune mob can still fight, so it can put itself
			// in the player's aggro slot. That must not become a licence to
			// spell it — the same policy applies to the implicit target.
			pId, mId := resolvePlayerAggroTarget(actor, room, !aim.ownFoeOnly)
			if mId > 0 {
				if rejectHarmTarget(actor, mId) {
					return CastResult{SpellInfo: spellInfo, NoTarget: true, RefusalExplained: true}
				}
				targetMobInstanceIds = append(targetMobInstanceIds, mId)
			} else if pId > 0 {
				// A player foe is skipped, not refused, when PvP forbids it:
				// the empty-target guard below then answers as it would
				// for no foe at all.
				if fallbackPvpAllowed(actor, room, pId) {
					targetUserIds = append(targetUserIds, pId)
				}
			} else {
				return CastResult{SpellInfo: spellInfo, NoTarget: true}
			}
		} else {
			// Mob fallback: current aggro → any fighter targeting this mob.
			pId, mId := resolveMobAggroTarget(actor, room)
			if mId > 0 {
				targetMobInstanceIds = append(targetMobInstanceIds, mId)
			} else if pId > 0 {
				targetUserIds = append(targetUserIds, pId)
			}
			// Mobs do not return NoTarget for HarmSingle — the guard below handles it.
		}

	case spellInfo.IsHarm() && spellInfo.Targeting == combatvocab.TargetMulti:
		// HarmMulti enforced no target policy at all before finding 3, so a
		// chain-lightning style spell could open on a protected NPC that melee
		// and HarmSingle both refused.
		if targetName != `` {
			pId, mId := room.FindByNameSeenBy(castViewer(actor), targetName)
			if mId > 0 {
				if rejectHarmTarget(actor, mId) {
					return CastResult{SpellInfo: spellInfo, NoTarget: true, RefusalExplained: true}
				}
				targetMobInstanceIds = append(targetMobInstanceIds, mId)
			} else if pId > 0 {
				// PvP check, as HarmSingle makes it: a named person is a
				// player target whatever the spell's shape.
				if actor.IsPlayer() {
					casterUser := users.GetByUserId(actor.GetUserId())
					targetUser := users.GetByUserId(pId)
					if casterUser != nil && targetUser != nil {
						if pvpErr := room.CanPvp(casterUser, targetUser); pvpErr != nil {
							actor.SendText(messaging.CategoryRefusal, pvpErr.Error())
							return CastResult{SpellInfo: spellInfo, NoTarget: true, RefusalExplained: true}
						}
					}
				}
				targetUserIds = append(targetUserIds, pId)
			}
		} else if actor.IsPlayer() {
			pId, mId := resolvePlayerAggroTarget(actor, room, !aim.ownFoeOnly)
			if mId > 0 {
				if rejectHarmTarget(actor, mId) {
					return CastResult{SpellInfo: spellInfo, NoTarget: true, RefusalExplained: true}
				}
				targetMobInstanceIds = append(targetMobInstanceIds, mId)
			} else if pId > 0 {
				// Skipped, as HarmSingle's fallback skips it, when PvP forbids it.
				if fallbackPvpAllowed(actor, room, pId) {
					targetUserIds = append(targetUserIds, pId)
				}
			}
		} else {
			// Mob HarmMulti: all fighters targeting this mob.
			targetUserIds, targetMobInstanceIds = resolveMobHarmMultiTargets(actor, room)
		}

	case !spellInfo.IsHarm() && spellInfo.Targeting == combatvocab.TargetSingle:
		if actor.IsPlayer() {
			if targetName != `` && targetName != actor.GetName() {
				pId, mId := room.FindByNameSeenBy(actor.GetCharacter(), targetName)
				if pId > 0 {
					targetUserIds = append(targetUserIds, pId)
				} else if mId > 0 {
					// A mob is a help target when it is on the caster's side:
					// the one rule area help uses too (HelpCharmAlly).
					if m := mobs.GetInstance(mId); m != nil && HelpSingleMobAllowed(actor, m) {
						targetMobInstanceIds = append(targetMobInstanceIds, mId)
					} else {
						return CastResult{SpellInfo: spellInfo, NoTarget: true}
					}
				} else {
					return CastResult{SpellInfo: spellInfo, NoTarget: true}
				}
			} else {
				targetUserIds = append(targetUserIds, actor.GetUserId()) // default to self
			}
		} else {
			// Mob HelpSingle: named target on the caster's side, or self. A
			// charmed mob stands on its owner's side, so any player and the
			// party's companions; an uncharmed mob helps mobs on no player's
			// side and no player (HelpSingleMobAllowed). A refused target is
			// NoTarget, as the player branch answers.
			if targetName != `` {
				pId, mId := room.FindByNameSeenBy(castViewer(actor), targetName)
				if pId > 0 {
					if actor.GetCharacter().GetCharmedUserId() == 0 {
						return CastResult{SpellInfo: spellInfo, NoTarget: true}
					}
					targetUserIds = append(targetUserIds, pId)
				} else if mId > 0 {
					if m := mobs.GetInstance(mId); m != nil && HelpSingleMobAllowed(actor, m) {
						targetMobInstanceIds = append(targetMobInstanceIds, mId)
					} else {
						return CastResult{SpellInfo: spellInfo, NoTarget: true}
					}
				} else {
					// Named, but no one by that name is here (#480 playtest:
					// the Repair Frame's delayed repair-pulse ran after its
					// boss died, began with no target, and narrated "arcing
					// toward ."). NoTarget, as the player branch answers.
					return CastResult{SpellInfo: spellInfo, NoTarget: true}
				}
			} else {
				targetMobInstanceIds = append(targetMobInstanceIds, actor.GetMobInstanceId())
			}
		}

	case !spellInfo.IsHarm() && spellInfo.Targeting == combatvocab.TargetMulti:
		if actor.IsPlayer() {
			// Player: seed with self; spell script expands to party at resolution.
			targetUserIds = append(targetUserIds, actor.GetUserId())
		} else {
			// Mob HelpMulti: self + same-kind mobs (or charmed owner's party).
			targetMobInstanceIds, targetUserIds = resolveMobHelpMultiTargets(actor, room)
		}

	case spellInfo.IsHarm() && spellInfo.Targeting == combatvocab.TargetArea:
		// Exclude self from harm area — don't damage yourself
		for _, pId := range room.GetPlayers() {
			if pId != actor.GetUserId() {
				// PvP check: skip other players if PvP isn't allowed here
				if actor.IsPlayer() {
					casterUser := users.GetByUserId(actor.GetUserId())
					targetUser := users.GetByUserId(pId)
					if casterUser != nil && targetUser != nil {
						if pvpErr := room.CanPvp(casterUser, targetUser); pvpErr != nil {
							continue
						}
					}
				}
				targetUserIds = append(targetUserIds, pId)
			}
		}
		for _, mId := range room.GetMobs() {
			if mId != actor.GetMobInstanceId() {
				// Spare companions, non-combatants and attack-immune mobs.
				// Area harm previously spared only the caster's own companion,
				// so a fireball hit protected NPCs standing in the room.
				if actor.IsPlayer() && mobs.CheckPlayerHarm(mobs.GetInstance(mId)).Blocked() {
					continue
				}
				// A wild mob caster's area harm spares its allies (#480), so
				// an ally is no target: with only allies here the cast is
				// refused below rather than begun, committed and fizzled.
				if !actor.IsPlayer() {
					caster, target := mobs.GetInstance(actor.GetMobInstanceId()), mobs.GetInstance(mId)
					if caster != nil && target != nil && caster.AreaHarmSpares(target) {
						continue
					}
				}
				targetMobInstanceIds = append(targetMobInstanceIds, mId)
			}
		}

	case !spellInfo.IsHarm() && spellInfo.Targeting == combatvocab.TargetArea:
		targetUserIds = room.GetPlayers()
		targetMobInstanceIds = room.GetMobs()

	case spellInfo.Targeting == combatvocab.TargetSelf:
		spellRest = targetName
	}

	// 3a. Harm spells require at least one resolved target.
	//
	// HarmArea is included (U7b admission rule): a cast that cannot possibly
	// land must be refused BEFORE any resources are spent. Without this, an
	// area spell cast in a room with no valid targets ran the full multi-round
	// cast, charged conviction, and then reported "finds no targets" at
	// resolution. Targets that leave mid-cast (or dodge at resolution) still
	// legitimately consume the cast — only the found-zero-at-initiation case
	// is a refusal.
	if spellInfo.IsHarm() {
		if len(targetUserIds) == 0 && len(targetMobInstanceIds) == 0 {
			return CastResult{SpellInfo: spellInfo, NoTarget: true}
		}
	}

	// 4. Special-move cooldown — shared slot with bash/kick/trip.
	// Applied AFTER target resolution so invalid targets don't waste it.
	// Scripted boss abilities flagged ignore_move_cooldown bypass this
	// player-balance gate: their cadence is controlled by the behavior tree,
	// and sharing the slot lets one ability (e.g. a recharge drain) permanently
	// block another that fires right after it (the discharge it arms).
	if !spellInfo.IgnoreMoveCooldown {
		cooldownKey, cooldownRounds := CastCooldown(spellInfo)
		if !char.TryCooldown(cooldownKey, fmt.Sprintf(`%d rounds`, cooldownRounds)) {
			return CastResult{SpellInfo: spellInfo, OnCooldown: true,
				SharedCooldown: cooldownKey == SpecialMoveCooldownTag}
		}
	}

	// 5. Fold calculation — school-aware stat/skill selection.
	baseFolds := spellInfo.BaseFolds
	if baseFolds < 1 {
		baseFolds = 4
	}
	foldsNeeded := characters.NextPowerOfTwo(baseFolds)
	primaryStat, spellSkillLevel := GetSpellStatAndSkill(char, spellInfo)
	foldsPerRound := characters.CalcFoldsPerRound(primaryStat, spellSkillLevel)

	// 6. Conviction cost (base, no multiplier — caller applies mutations).
	totalCost := spellInfo.Cost

	return CastResult{
		SpellInfo:            spellInfo,
		Initiated:            true,
		FoldsNeeded:          foldsNeeded,
		FoldsPerRound:        foldsPerRound,
		TotalCost:            totalCost,
		TargetUserIds:        targetUserIds,
		TargetMobInstanceIds: targetMobInstanceIds,
		SpellRest:            spellRest,
	}
}

// GetSpellStatAndSkill returns the primary stat value and skill level used for
// fold calculation for a given spell. Manifestation spells use Charisma +
// manifestation skill; all other spells use Perception + spellcasting.
func GetSpellStatAndSkill(char *characters.Character, spellData *spells.SpellData) (statValue int, skillLevel int) {
	if spellData.HasSchool(spells.SchoolManifestation) {
		return char.Stats.Charisma.ValueAdj,
			char.GetSkillLevel(skills.Manifestation)
	}
	// Default: perception + spellcasting (traditional magic)
	return char.GetEffectivePerception(),
		char.GetSkillLevel(skills.Spellcasting)
}

// ---------------------------------------------------------------------------
// Internal target resolution helpers
// ---------------------------------------------------------------------------

// rejectHarmTarget applies the shared player-harm authorization policy
// (mobs.CheckPlayerHarm) to a prospective mob target of a harmful spell.
//
// It returns true when the cast must be refused, having already sent the
// caster the reason. Mob casters are never gated: these protections describe
// what *players* may do, and a hostile mob is free to fight another mob.
func rejectHarmTarget(actor Actor, mobInstanceId int) bool {
	if !actor.IsPlayer() {
		return false
	}

	m := mobs.GetInstance(mobInstanceId)
	if m == nil {
		return false
	}

	switch mobs.CheckPlayerHarm(m) {
	case mobs.HarmBlockedCompanion:
		actor.SendText(messaging.CategoryRefusal, "You can't target a companion with a harmful spell.")
		return true
	case mobs.HarmBlockedNonCombatant, mobs.HarmBlockedAttackImmune:
		// The name is only the caster.s to hear if they can make the mob out.
		// A shapes-only caster aimed at `3.shape` and must not be handed
		// "Skeleton" back by the refusal (follow-up slice A).
		// Tagged, so a name's own article reads lowercase here (#572).
		line := fmt.Sprintf(`You can't target <ansi fg="mobname">%s</ansi> with a harmful spell.`, m.Character.Name)
		if room := actor.GetRoom(); room != nil {
			line = messaging.HideNames(line, []string{m.Character.Name},
				messaging.ParticipantSight(actor.GetCharacter(), room))
		}
		actor.SendText(messaging.CategoryRefusal, line)
		// Let the mob's behavior tree react to the refused aggression, the
		// same way a refused melee attack does.
		mobs.FireAttackRejected(m, actor.GetUserId())
		return true
	}

	return false
}

// HelpCharmAlly reports whether m is charmed by sideUserId or by a member of
// sideUserId's party (owner ruling, 2026-09-28): the companions a helpful
// spell cast from sideUserId's side may land on. It is the one rule for
// single-target help (HelpSingleMobAllowed, here) and for area help
// (hooks.spellHelpAreaTargets). parties.Get also returns the party of an
// invitee, so the side must be a member itself.
func HelpCharmAlly(m *mobs.Mob, sideUserId int) bool {
	charmer := m.Character.GetCharmedUserId()
	if charmer == 0 {
		return false
	}
	if charmer == sideUserId {
		return true
	}
	p := parties.Get(sideUserId)
	return p != nil && p.IsMember(sideUserId) && p.IsMember(charmer)
}

// HelpSingleMobAllowed reports whether a single-target help spell from actor
// may land on the mob m, by the side area help uses. A player, or a mob
// charmed by a player, stands on that player's side (HelpCharmAlly). A
// mob may always help itself. An uncharmed mob helps mobs on no player's
// side: its packmates, and a boss add's named boss (the Repair Frame heals
// Warden-Prime by name, which is not a packmate). The touch deck's spell
// target list asks it of each creature it would list (plan 3e M12), so the
// deck never offers a creature cast refuses.
func HelpSingleMobAllowed(actor Actor, m *mobs.Mob) bool {
	sideUserId := actor.GetUserId()
	if !actor.IsPlayer() {
		if m.InstanceId == actor.GetMobInstanceId() {
			return true
		}
		sideUserId = actor.GetCharacter().GetCharmedUserId()
		if sideUserId == 0 {
			return m.Character.GetCharmedUserId() == 0
		}
	}
	return HelpCharmAlly(m, sideUserId)
}

// resolvePlayerAggroTarget returns the player's current aggro target, falling
// back to the party leader's aggro target if the player has no aggro of their
// own and leaderFallback is set. A caster who makes out shapes only aims at
// their OWN foe (follow-up slice A), so the fallback is off for them.
// Returns (userId, mobInstanceId) with at most one non-zero.
func resolvePlayerAggroTarget(actor Actor, room *rooms.Room, leaderFallback bool) (int, int) {
	char := actor.GetCharacter()
	if tgt := char.CurrentCombatTarget(); !tgt.IsZero() {
		if tgt.MobInstanceId > 0 {
			return 0, tgt.MobInstanceId
		}
		if tgt.UserId > 0 {
			return tgt.UserId, 0
		}
	}
	if !leaderFallback {
		return 0, 0
	}
	// Party leader fallback.
	if p := parties.Get(actor.GetUserId()); p != nil {
		if leaderUser := users.GetByUserId(p.LeaderUserId); leaderUser != nil {
			leaderTgt := leaderUser.Character.CurrentCombatTarget()
			if leaderUser.Character.RoomId == char.RoomId && !leaderTgt.IsZero() {
				if leaderTgt.MobInstanceId > 0 {
					return 0, leaderTgt.MobInstanceId
				}
				if leaderTgt.UserId > 0 {
					return leaderTgt.UserId, 0
				}
			}
		}
	}
	return 0, 0
}

// resolveMobAggroTarget returns the mob's current aggro target, falling back
// to the first fighter in the room that is aggro toward this mob.
func resolveMobAggroTarget(actor Actor, room *rooms.Room) (int, int) {
	char := actor.GetCharacter()
	mobId := actor.GetMobInstanceId()

	if tgt := char.CurrentCombatTarget(); !tgt.IsZero() {
		if tgt.UserId > 0 {
			return tgt.UserId, 0
		}
		if tgt.MobInstanceId > 0 {
			return 0, tgt.MobInstanceId
		}
	}

	// First player in room that is fighting this mob.
	for _, pUserId := range room.GetPlayers(rooms.FindFightingMob) {
		if u := users.GetByUserId(pUserId); u != nil {
			if u.Character.IsAggro(0, mobId) {
				return pUserId, 0
			}
		}
	}

	// First mob in room that is fighting this mob.
	for _, mId := range room.GetMobs(rooms.FindFightingMob) {
		if m := mobs.GetInstance(mId); m != nil {
			if m.Character.IsAggro(0, mobId) {
				return 0, mId
			}
		}
	}

	return 0, 0
}

// resolveMobHarmMultiTargets collects all players/mobs in the room that are
// aggro toward the casting mob (mirrors the mob cast.go HarmMulti logic).
func resolveMobHarmMultiTargets(actor Actor, room *rooms.Room) ([]int, []int) {
	mobId := actor.GetMobInstanceId()
	targetUserIds := []int{}
	targetMobInstanceIds := []int{}

	for _, mId := range room.GetMobs(rooms.FindFightingMob) {
		if m := mobs.GetInstance(mId); m != nil {
			if m.Character.IsAggro(0, mobId) || m.HatesSpecies(m.Character.Species()) {
				targetMobInstanceIds = append(targetMobInstanceIds, mId)
			}
		}
	}
	for _, uId := range room.GetPlayers(rooms.FindFightingMob) {
		if u := users.GetByUserId(uId); u != nil {
			if u.Character.IsAggro(0, mobId) {
				targetUserIds = append(targetUserIds, uId)
			}
		}
	}

	return targetUserIds, targetMobInstanceIds
}

// resolveMobHelpMultiTargets builds the HelpMulti target list for a mob:
// self + same-kind mobs (uncharmed) or charmed owner + party (charmed).
// Returns (mobInstanceIds, userIds) — note parameter order matches usage.
func resolveMobHelpMultiTargets(actor Actor, room *rooms.Room) ([]int, []int) {
	mob := actor.(*MobActor).Mob
	targetMobInstanceIds := []int{mob.InstanceId}
	targetUserIds := []int{}

	if !mob.Character.IsCharmed() {
		for _, mInstId := range room.GetMobs() {
			if m := mobs.GetInstance(mInstId); m != nil && m.MobId == mob.MobId {
				targetMobInstanceIds = append(targetMobInstanceIds, mInstId)
			}
		}
	} else {
		ownerId := mob.Character.Charmed.UserId
		targetUserIds = append(targetUserIds, ownerId)
		if p := parties.Get(ownerId); p != nil {
			for _, partyUserId := range p.GetMembers() {
				if partyUserId == ownerId {
					continue
				}
				if partyUser := users.GetByUserId(partyUserId); partyUser != nil {
					targetUserIds = append(targetUserIds, partyUserId)
					targetMobInstanceIds = append(targetMobInstanceIds, partyUser.Character.GetCharmIds()...)
				}
			}
		}
	}

	return targetMobInstanceIds, targetUserIds
}

// fallbackPvpAllowed reports whether a player caster's no-target fallback may
// take the player pId as its target. It asks Room.CanPvp, the same check the
// named-target branches make, but tells the caster nothing: the caster named
// no one, so a skipped foe is simply not a target.
func fallbackPvpAllowed(actor Actor, room *rooms.Room, pId int) bool {
	casterUser := users.GetByUserId(actor.GetUserId())
	targetUser := users.GetByUserId(pId)
	if casterUser == nil || targetUser == nil {
		return true
	}
	return room.CanPvp(casterUser, targetUser) == nil
}
