package usercommands

import (
	"fmt"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/combatvocab"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/gametime"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mutations"
	"github.com/GoMudEngine/GoMud/internal/questengine"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/spells"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/activity"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// Cast initiates fold-based spellcasting (Stage 11.2).
// Each round the combat hook adds folds until FoldsNeeded is reached,
// then Stage 11.4 resolves the actual spell effect.
func Cast(rest string, user *users.UserRecord, room *rooms.Room, flags events.EventFlag) (bool, error) {

	// 0. Dead characters can't cast (Health <= 0).
	if user.Character.IsDisabled() {
		user.SendText(messaging.CategoryRefusal, `<ansi fg="red">You can't cast. You are dead.</ansi>`)
		return true, nil
	}

	// 1. Spellcasting or manifestation skill required (checked again after spell
	//    lookup for a better error message, but we need at least one non-zero).
	skillLevel := user.Character.GetSkillLevel(skills.Spellcasting)
	manifestLevel := user.Character.GetSkillLevel(skills.Manifestation)
	if skillLevel == 0 && manifestLevel == 0 {
		user.SendText(messaging.CategoryRefusal, `<ansi fg="red">You have no spellcasting skill.</ansi>`)
		return true, nil
	}

	// 2. Parse spell name and optional target from rest
	rest = strings.TrimSpace(rest)
	if rest == `` {
		refusal.Prompt(user, "cast", refusal.What, "cast <spell> <name>")
		return true, nil
	}

	// Greedy longest-match: try the whole rest as a spell (id, alias, or full
	// multi-word display name), then drop the last word and retry. The leftover
	// trailing words are the target. This lets "cast conviction ward on bob"
	// and single-word aliases ("cast ward") both resolve. Downstream plumbing
	// (skill check, InitiateCast, cooldowns, quests) is keyed by the canonical
	// spellid, so we assign spellInfo.SpellId to spellName below.
	//
	// spells.ResolveSpellGreedy is shared with actions.castReadiness (the
	// read-only probe behind the client action queue) so the two cannot
	// drift on which spell names resolve.
	spellInfo, targetName := spells.ResolveSpellGreedy(rest)
	if spellInfo == nil {
		// Echo only the first word, the last spell name the greedy lookup
		// tried: the words after it may be a target the player found by
		// looking (spec section 2). rest is non-empty, so Fields has one.
		user.SendText(messaging.CategoryRefusal, fmt.Sprintf(
			`<ansi fg="red">There is no spell called '%s'.</ansi> `+
				`Try <ansi fg="command">spells</ansi>.`,
			refusal.Echo(strings.Fields(rest)[0])))
		return true, nil
	}

	// The room target resolver (FindByName) doesn't tolerate a leading
	// preposition, so strip one "on"/"at" so "cast heal on bob" works.
	if targetName != `` {
		tw := strings.Fields(targetName)
		if len(tw) > 0 && (strings.ToLower(tw[0]) == `on` || strings.ToLower(tw[0]) == `at`) {
			targetName = strings.TrimSpace(strings.Join(tw[1:], ` `))
		}
	}

	spellName := spellInfo.SpellId

	if !user.Character.HasSpell(spellInfo.SpellId) {
		user.SendText(messaging.CategoryRefusal, fmt.Sprintf(`<ansi fg="red">You haven't learned the spell "%s".</ansi>`, spellInfo.Name))
		return true, nil
	}

	// 3b. Verify the player has the skill appropriate for this spell's school.
	if spellInfo.HasSchool(spells.SchoolManifestation) {
		if manifestLevel == 0 {
			user.SendText(messaging.CategoryRefusal, `<ansi fg="red">You have no manifestation skill.</ansi>`)
			return true, nil
		}
	} else {
		if skillLevel == 0 {
			user.SendText(messaging.CategoryRefusal, `<ansi fg="red">You have no spellcasting skill.</ansi>`)
			return true, nil
		}
	}

	// 4. Already casting?
	if user.Character.Activity != nil && user.Character.Activity.IsCasting() {
		cs, _ := user.Character.Activity.CastingData()
		user.SendText(messaging.CategorySpellFold, spells.GetCastMessage("already_casting", cs.SpellId))
		return true, nil
	}

	// 4.5. Can't cast while doing anything else (crafting, salvaging, etc.)
	// Use IsFree() rather than checking CraftingState directly so that all
	// Activity machine states are covered through the migration window.
	if !user.Character.IsFree() {
		refusal.WhileBusy(user, "cast")
		return true, nil
	}

	// 5. Conviction check — must have enough for the full cast.
	// Stage 12.1: Apply conviction_cost_multiplier from Magical Resistance mutation.
	convMult := 1.0 + mutations.GetConvictionCostMultiplier(user.Character.Mutations)
	totalConvictionCost := spellInfo.GetTotalConvictionCost(convMult)
	if totalConvictionCost > 0 && user.Character.Conviction < totalConvictionCost {
		user.SendText(messaging.CategoryRefusal, fmt.Sprintf(
			`<ansi fg="red">You don't have the conviction to cast %s.</ansi>`,
			spellInfo.Name))
		return true, nil
	}

	// 6. Component check — must have the required item in inventory.
	// Two separate mechanisms: ComponentTag (generic tag-based, consumed at
	// resolution) and SummonComponentId (specific item id, used by summon
	// spells and consumed in companion_summon.go). Both pre-validated here
	// so a missing component rejects the cast BEFORE the animation runs.
	if spellInfo.ComponentTag != "" {
		found := false
		for _, itm := range user.Character.Items {
			if itm.GetSpec().ComponentTag == spellInfo.ComponentTag {
				found = true
				break
			}
		}
		if !found {
			user.SendText(messaging.CategoryRefusal, fmt.Sprintf(
				`<ansi fg="red">%s requires a %s in your inventory.</ansi>`,
				spellInfo.Name, spellInfo.ComponentTag))
			return true, nil
		}
	}
	if spellInfo.SummonComponentId > 0 {
		found := false
		for _, itm := range user.Character.Items {
			if itm.ItemId == spellInfo.SummonComponentId {
				found = true
				break
			}
		}
		if !found {
			// The fallback never shows the item id: a player cannot act on it.
			componentName := "component"
			if spec := items.GetItemSpec(spellInfo.SummonComponentId); spec != nil && spec.NameSimple != "" {
				componentName = spec.NameSimple
			} else if spec != nil && spec.Name != "" {
				componentName = spec.Name
			}
			user.SendText(messaging.CategoryRefusal, fmt.Sprintf(
				`<ansi fg="red">%s requires a %s in your inventory.</ansi>`,
				spellInfo.Name, componentName))
			return true, nil
		}
	}

	// 6a. A raise needs a usable corpse. Checked before the binding gates
	// below (#282): selection spends nothing, and a player at the reservation
	// ceiling with no usable corpse must hear about the corpse, not free up
	// reserve only to fail again for it. Refused here, at initiation, so a
	// raise that cannot land never channels or spends (U7b admission rule).
	// Raise spells target self, so InitiateCast hands targetName on as the
	// SpellRest that resolution's backstop gate reads; both parse it alike.
	// raiseCorpseRef is the corpse this raise chose, as "corpse!<serial>"
	// ("" for any other spell, or a corpse with no serial), kept for the
	// last-cast record (lastCastRef).
	var raiseCorpseRef string
	if spellInfo.SummonRequiresCorpse {
		idx, _, refusalLine := actions.FindRaiseCorpse(room, user.Character, spellInfo, targetName)
		if idx < 0 {
			user.SendText(messaging.CategoryRefusal, refusalLine)
			return true, nil
		}
		if room != nil && idx < len(room.Corpses) {
			raiseCorpseRef = room.Corpses[idx].ShorthandId()
		}
	}

	// 6a'. Identify needs something to read (owner ruling 2026-12-05, #779):
	// refused here, before the cast channels or claims the special-move
	// timer, as a raise with no corpse is, when holdsAnItem finds nothing.
	// holdsAnItem counts any item with a spec in the backpack, any equipment
	// slot (Worn.AllSlots), the potion bandolier or the component bag.
	// Character.FindItem, which resolveIdentify reads when the cast lands,
	// searches all four only for an "@<uuid>" handle; for anything else (a
	// name, or the "!<id>:<uuid>" ref the touch deck sends) it searches the
	// backpack, the bandolier and the same equipment slots, not the
	// component bag. So a player holding only component-bag items passes
	// this gate and is refused at landing ("You aren't carrying ..."), as an
	// empty or unknown name is. Players only: mobs never reach this command,
	// and resolveSpell's identify is player-only.
	if spellInfo.EffectType == `identify` && !holdsAnItem(user.Character) {
		refusal.NothingToIdentify(user)
		return true, nil
	}

	// 6b. U7b: refuse an unsustainable binding at INITIATION, before any
	// conviction moves.
	//
	// Spell conviction is charged per round as the cast channels (the upkeep
	// ApplyCost in combat_shared_helpers.go), while the reservation gates in
	// companion_summon.go and charm_spell.go sit at RESOLUTION. So a doomed
	// summon used to channel to completion, spend the whole cost, and only then
	// refuse -- measured at a full pool's worth of conviction for a refused
	// elemental, and it could even roll skill progression on the way. Both
	// `help companion` and `help manifestation` promise the refusal costs
	// nothing; this is what makes that true.
	//
	// The resolution-time checks STAY as a backstop and must not be removed. A
	// multi-round channel gives the world time to move the ceiling out from
	// under a cast that was affordable when it began: gear comes off, a condition
	// lapses and shrinks the pool, another companion arrives.
	//
	// SummonPetMultiplier is 0 for charm, and CompanionReserveBase(0) is the
	// unscaled default -- exactly what charm_spell.go prices. Keeping one
	// expression for both is what stops the two seams disagreeing.
	if spellInfo.SummonMobId > 0 || spellInfo.EffectType == `charm` {
		if len(user.Character.Companions) >= user.Character.GetMaxCompanions() {
			refusal.CompanionsFull(user)
			return true, nil
		}
		reserve := user.Character.CalcCompanionReserve(
			characters.CompanionReserveBase(spellInfo.SummonPetMultiplier))
		if user.Character.WouldBreachReservationCap(characters.PoolConviction, reserve) {
			user.SendText(messaging.CategorySpellManifestation,
				user.Character.ReservationRefusal(characters.PoolConviction, reserve))
			return true, nil
		}
	}

	// The player-only spell-initiation roll was deleted here (roadmap U0).
	// CalcInitiationChance clamped at 95 while a maxed caster's computed value
	// was 1372, so mastery could never touch it: every caster failed one cast in
	// twenty forever, each failure costing a 2-round cooldown. Concentration
	// break (see checkConcentrationBreak) already covers the design intent, and
	// unlike the initiation gate it responds to skill.

	// 8. Stage 17.2: The Eye modulates Perception → folds-per-round for mutated
	// traditional casters. Manifestation spells use Charisma instead and are
	// NOT modulated by The Eye.
	isManifestation := spellInfo.HasSchool(spells.SchoolManifestation)
	var primaryStatForCast int
	if isManifestation {
		primaryStatForCast = user.Character.Stats.Charisma.ValueAdj
	} else {
		primaryStatForCast = user.Character.GetEffectivePerception()
		if len(user.Character.Mutations) > 0 {
			eyeFrac := (gametime.GetEyePhase() - 0.5) * 2 * float64(configs.GetBalanceConfig().MoonStatModMax)
			primaryStatForCast += int(float64(primaryStatForCast) * eyeFrac)
		}
	}

	// 9. Shared initiation logic.
	actor := &actions.UserActor{User: user, Room: room}
	result := actions.InitiateCast(actor, spellName, targetName)

	switch {
	case result.OnCooldown:
		refusal.Cooldown(user, "cast")
		if result.SharedCooldown {
			user.SendText(messaging.CategoryRefusal, refusal.CastSharesSpecialMoveText)
		}
		return true, nil
	case result.NoTarget:
		// The refusal may already have been narrated with a specific reason -- a
		// protected NPC, or a player target for a mob-only spell. Adding the
		// generic line after one of those contradicts it: the player named a
		// target, was told why it was refused, and is then told they named
		// nobody. Caught by the 2026-08-24 charm playtest on two paths.
		if result.RefusalExplained {
			return true, nil
		}
		// HarmSingle / HarmArea / HelpSingle can set this; supply a
		// context-aware message.
		if !spellInfo.IsHarm() && spellInfo.Targeting == combatvocab.TargetSingle {
			refusal.NotHereCreature(user)
		} else if spellInfo.IsHarm() && spellInfo.Targeting == combatvocab.TargetArea {
			// Refused before any resources were spent (U7b admission rule).
			user.SendText(messaging.CategoryRefusal, `<ansi fg="red">There is nothing here for that spell to strike.</ansi>`)
		} else {
			refusal.NoTarget(user, "cast "+spellInfo.SpellId)
		}
		return true, nil
	case !result.Initiated:
		// Catch-all for any other early exit (AlreadyCasting was handled above;
		// InvalidSpell was handled above). Should not normally be reached.
		return true, nil
	}

	// 10. Compute final folds-per-round and total conviction cost.
	// Apply stat override for folds-per-round when The Eye (or manifestation
	// path) requires a different stat than what InitiateCast used.
	foldsPerRound := result.FoldsPerRound
	var baseStatForCast int
	if isManifestation {
		baseStatForCast = user.Character.Stats.Charisma.ValueAdj
	} else {
		baseStatForCast = user.Character.GetEffectivePerception()
	}
	if primaryStatForCast != baseStatForCast {
		manifestSkill := user.Character.GetSkillLevel(skills.Manifestation)
		castSkill := user.Character.GetSkillLevel(skills.Spellcasting)
		var overrideSkill int
		if isManifestation {
			overrideSkill = manifestSkill
		} else {
			overrideSkill = castSkill
		}
		foldsPerRound = characters.CalcFoldsPerRound(primaryStatForCast, overrideSkill)
	}

	// 11 + 12. Build CastingData and commit to Activity machine (sole truth).
	castData := activity.CastingData{
		SpellId:              result.SpellInfo.SpellId,
		FoldsNeeded:          result.FoldsNeeded,
		FoldsAccumulated:     0,
		FoldsPerRound:        foldsPerRound,
		TotalConvictionCost:  totalConvictionCost,
		ConvictionSpent:      0,
		TargetUserIds:        result.TargetUserIds,
		TargetMobInstanceIds: result.TargetMobInstanceIds,
		SpellRest:            result.SpellRest,
	}
	if err := user.Character.Activity.TransitionToCasting(
		castData,
		state.TransitionReason{
			Trigger: activity.TriggerCastBegin,
			Actor:   state.ActorRef{UserId: user.UserId},
		},
	); err != nil {
		// Activity machine refused — already busy with something. This
		// path should not be reached (IsFree() check above guards it),
		// but handle defensively.
		refusal.WhileBusy(user, "cast")
		return true, nil
	}

	// 12a. Remember the cast the moment it begins (owner E3: every cast you
	// start, even one that breaks), for the deck's Cast tap.
	buttons.SetLastCast(user.UserId, buttons.LastCast{
		SpellId: spellInfo.SpellId,
		Target:  lastCastRef(spellInfo, castData, user.UserId, raiseCorpseRef),
	})

	// 12b. Cast-start lines through the one body every caster shares
	// (messaging M6 slice 4): the caster's, the target's own, the room's.
	if castRoom := rooms.LoadRoom(user.Character.RoomId); castRoom != nil {
		actions.NarrateSpellPhase(actions.NewUserActorInRoom(user, castRoom), spellInfo, spells.PhaseCast,
			result.TargetUserIds, result.TargetMobInstanceIds, castRoom, messaging.CategorySpellFold)
	}

	// 13. Go onCast hooks — run before JS, can abort the cast.
	if spellInfo.SpellId == "fold-recall" {
		currentRoomId := user.Character.RoomId
		blocked := false
		if currentRoom := rooms.LoadRoom(currentRoomId); currentRoom != nil {
			if allowed, ok := currentRoom.GetTempData("allow_recall").(bool); ok && !allowed {
				user.SendText(messaging.CategoryRefusal, "Something about this place prevents you from recalling.")
				blocked = true
			}
		}
		if !blocked {
			anchorRoom := 0
			if v := user.Character.GetMiscData("fold-anchor-room"); v != nil {
				switch val := v.(type) {
				case int:
					anchorRoom = val
				case float64:
					anchorRoom = int(val)
				}
			}
			if anchorRoom <= 0 {
				user.SendText(messaging.CategoryRefusal, `You have no anchor to return to. `+
					`Try <ansi fg="command">cast fold-anchor</ansi>.`)
				blocked = true
			} else if anchorRoom == currentRoomId {
				user.SendText(messaging.CategoryRefusal, "You are already standing on your anchor.")
				blocked = true
			}
		}
		if blocked {
			// Abort the cast — undo Activity machine.
			if user.Character.Activity != nil && user.Character.Activity.IsCasting() {
				_ = user.Character.Activity.TransitionToFree(state.TransitionReason{
					Trigger: activity.TriggerCastCancel,
					Actor:   state.ActorRef{UserId: user.UserId},
				})
			}
			return true, nil
		}
	}

	// 14. Announce the cast start. Skill progression fires when the spell
	// resolves (hooks/spell_resolution.go: one award per resolved cast), not
	// here and not in InitiateCast.
	user.SendText(messaging.CategorySpellFold, spells.GetCastMessage("cast_started", spellInfo.Name))

	// Quest engine: command notification — the cast successfully initiated.
	// Lets quests gate a step on the `cast` command (the newbie Folding
	// spoke's "cast at the practice mark" beat). Mirrors forage/drink/throw.
	// Noun is the canonical spell id, so a step can ask for one spell
	// whichever alias the player typed; a trigger with no noun matches any.
	questengine.NotifyCommand(user, room.RoomId, "cast", castTargets(user.UserId, result, spellInfo.SpellId)...)

	return true, nil
}

// lastCastRef is the target ref the deck's Cast tap repeats a cast with
// (buttons.LastCast.Target): "" for an area spell (it names no one), the
// raise's chosen corpse as "corpse!<serial>" (raiseCorpseRef, "" when it has
// no serial), else the first mob as "#<instanceId>", else the first player
// other than the caster as "@<userId>", else "" (a self spell).
func lastCastRef(spellInfo *spells.SpellData, castData activity.CastingData, casterUserId int, raiseCorpseRef string) string {
	if spellInfo.Targeting == combatvocab.TargetArea {
		return ""
	}
	if spellInfo.SummonRequiresCorpse {
		return raiseCorpseRef
	}
	if len(castData.TargetMobInstanceIds) > 0 {
		return fmt.Sprintf("#%d", castData.TargetMobInstanceIds[0])
	}
	for _, uid := range castData.TargetUserIds {
		if uid != casterUserId {
			return fmt.Sprintf("@%d", uid)
		}
	}
	return ""
}

// castTargets is one command-event target per creature the cast was aimed
// at, each carrying the canonical spell id, so `noun: <spell>` and a target
// filter both work; a cast at no creature (an area with nobody in it, a
// summon) is one target of none.
func castTargets(casterUserId int, result actions.CastResult, spellId string) []questengine.Target {
	var out []questengine.Target
	for _, uid := range result.TargetUserIds {
		out = append(out, questengine.TargetActor(casterUserId, uid, 0).WithNoun(spellId))
	}
	for _, mid := range result.TargetMobInstanceIds {
		out = append(out, questengine.TargetActor(casterUserId, 0, mid).WithNoun(spellId))
	}
	if len(out) == 0 {
		out = append(out, questengine.NoTarget().WithNoun(spellId))
	}
	return out
}
