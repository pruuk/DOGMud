package usercommands

import (
	"fmt"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/companionai"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/menu"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/targeting"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// Dismiss severs the player's bond with a companion.
// Behavior depends on how the companion came to be bound:
//   - Charmed (wild animal charmed via the charm spell): the bond-break
//     is thematically a betrayal: the mob turns hostile and remains in
//     the world as a natural mob.
//   - Summoned / Conjured / Raised (companions the player created):
//     these are mage-crafted beings, not independent creatures. Dismiss
//     dissolves them peacefully (no aggro, immediate despawn).
//   - Bonded (driven by the aicompanion module): refused while the module
//     drives it, since parting ways is companion-part's business. With the
//     module switched off it parts peacefully and despawns.
//
// publishReleasedReservation republishes the player's vitals after a companion
// record has been removed.
//
// A fielded companion holds a slice of its owner's Conviction, and
// Char.Vitals carries that figure to the web client as conviction_reserved.
// Nothing else on the dismiss path emits an event, and Char.Vitals is a
// push-only snapshot, so without this the client kept showing a phantom
// reservation for a companion that no longer exists. The prompt bar and
// `status` never had the bug because both read GetPoolReservation live.
//
// It could not be left to the regen tick to correct, either.
// NewRound_AutoHeal only republishes when health actually moved OR when the
// player still has at least one companion, so dismissing the LAST one at full
// health is exactly the case that never self-corrects, and the phantom
// survives until something else happens to the character.
func publishReleasedReservation(user *users.UserRecord) {
	events.AddToQueue(events.CharacterVitalsChanged{UserId: user.UserId})
}

// dismissRefused reports whether dismiss refuses comp: a bonded companion
// while the aicompanion module drives it (companionai.DrivesBonded).
// Dismiss and the touch deck's Dismiss button both read it.
func dismissRefused(comp *characters.CompanionInfo) bool {
	return comp.SourceType == characters.CompanionBonded && companionai.DrivesBonded(comp.MobId)
}

// dismissQuestion is the yes/no question dismiss asks before it acts,
// saying truly what happens to the companion's gear. A companion with no
// live creature is only its record, and the gear saved on the record
// (CompanionInfo Items, Equipment) goes with it; a summoned, conjured,
// raised or bonded one is despawned, its instance destroyed with what it
// carries and wears (mobcommands.Despawn drops nothing); a charmed one,
// or any other kind, stays in the world with its gear and, beside its
// owner, turns on them (the same presence test the betrayal uses below).
func dismissQuestion(user *users.UserRecord, comp *characters.CompanionInfo, mob *mobs.Mob) string {
	ask := `Dismiss ` + comp.Name + `? `
	if mob == nil || comp.SourceType == characters.CompanionSummoned || comp.SourceType == characters.CompanionConjured ||
		comp.SourceType == characters.CompanionRaised || comp.SourceType == characters.CompanionBonded {
		return ask + `Anything it carries or wears is lost.`
	}
	if mob.Character.RoomId == user.Character.RoomId {
		return ask + `It keeps what it carries and wears, and it will attack you.`
	}
	return ask + `It keeps what it carries and wears.`
}

// confirmDismiss asks dismissQuestion before dismiss acts (owner
// 2026-12-12: "Both ask"), one path for typing and the deck, whose prompt
// state shows the answers as choice buttons (plan 3f). It is true once
// the player answered Yes about this same companion. It is false while the
// question is open, on No or Enter (cancelled, said), in a fight (no
// prompt opens; StartPrompt says why), and when the companion list
// changed before the answer (a stale confirm, said): the key stored at the
// ask is compared with the record the name finds now (companionKey).
func confirmDismiss(user *users.UserRecord, rest string, comp *characters.CompanionInfo, mob *mobs.Mob) bool {
	c := user.Character
	key := companionKey(c, companionIndex(c, comp))
	p, _ := user.StartPrompt(`dismiss`, rest)
	if p == nil {
		return false
	}
	p.NonModal = true
	if asked, ok := p.Recall(`companion`); !ok {
		p.Store(`companion`, key)
	} else if asked != key {
		user.ClearPrompt()
		user.SendText(messaging.CategoryRefusal, `Your companions changed before you answered. Nothing was dismissed.`)
		return false
	}
	question := dismissQuestion(user, comp, mob)
	if asked, ok := p.Recall(`question`); !ok {
		p.Store(`question`, question)
	} else if asked != question {
		// #1078: a charmed companion entered or left the room while the
		// question was open, changing whether it will attack on dismissal.
		// Drop the old prompt (and any answer to its old wording) and re-ask
		// cleanly with the current wording so an old Yes can never be reused.
		user.ClearPrompt()
		p, _ = user.StartPrompt(`dismiss`, rest)
		if p == nil {
			return false
		}
		p.NonModal = true
		p.Store(`companion`, key)
		p.Store(`question`, question)
	}
	q := p.AskConfirm(question, `Yes`, `No`)
	if !q.Done {
		user.SendText(messaging.CategoryScreen, menu.Render(*q.Menu, user.WrapWidth()))
		return false
	}
	user.ClearPrompt()
	if q.Response != `yes` {
		user.SendText(messaging.CategorySystem, fmt.Sprintf(`You keep <ansi fg="mobname">%s</ansi>.`, comp.Name))
		return false
	}
	return true
}

// Syntax: dismiss <name>
//
// It asks first (owner 2026-12-12); the question says what happens to the
// companion's gear. A refusal on the run that answers the question clears
// the answered prompt (the deferred ClearFinishedPrompt), so none stays open.
func Dismiss(rest string, user *users.UserRecord,
	room *rooms.Room, flags events.EventFlag) (bool, error) {

	defer user.ClearFinishedPrompt()

	rest = strings.TrimSpace(rest)
	if rest == "" {
		refusal.Prompt(user, "dismiss", refusal.Whom, "dismiss <name>")
		return true, nil
	}

	if len(user.Character.Companions) == 0 {
		refusal.NoCompanion(user)
		return true, nil
	}

	comp := user.Character.GetCompanion(rest)
	if comp == nil {
		user.SendText(messaging.CategoryRefusal, fmt.Sprintf(
			`You have no companion named "%s".`, refusal.Echo(rest),
		))
		return true, nil
	}

	compName := comp.Name
	instanceId := comp.InstanceId
	sourceType := comp.SourceType

	// A bonded companion is a person, not a working: it cannot be dismissed
	// by command. Parting ways happens in conversation, on its own terms.
	// That holds only while something drives THIS companion. With the
	// aicompanion module switched off, its commands (companion-part among
	// them) are gone, the engine still fields the companion from its saved
	// record, and refusing here would leave the owner with no way to end
	// the bond; with the module on but no profile for this companion,
	// nothing will ever take it up, and it is the same.
	if dismissRefused(comp) {
		user.SendText(messaging.CategoryRefusal, fmt.Sprintf(
			`<ansi fg="mobname">%s</ansi> is not yours to dismiss. To part ways, tell them.`,
			compName,
		))
		return true, nil
	}

	mob := mobs.GetInstance(instanceId)

	if !confirmDismiss(user, rest, comp, mob) {
		return true, nil
	}

	if mob == nil {
		// Companion is offline or already gone: just clean up the record.
		user.Character.RemoveCompanionRecord(comp)
		publishReleasedReservation(user)
		user.SendText(messaging.CategorySystem, fmt.Sprintf(
			`Your bond with <ansi fg="mobname">%s</ansi> fades away.`,
			compName,
		))
		return true, nil
	}

	// Break the charm link if one exists.
	if mob.Character.IsCharmed(user.UserId) {
		mob.Character.RemoveCharm()
	}

	// Remove from CharmedMobs tracking on the player.
	user.Character.TrackCharmed(instanceId, false)

	// Remove the companion record before doing anything that might trigger
	// room-wide combat logic.
	user.Character.RemoveCompanionRecord(comp)
	publishReleasedReservation(user)

	isPlayerCrafted := sourceType == characters.CompanionSummoned ||
		sourceType == characters.CompanionConjured ||
		sourceType == characters.CompanionRaised

	// An undriven bonded companion goes its own way peacefully, as it would
	// by companion-part: it was never a creature bent to the owner's will,
	// so there is no betrayal for it to answer. Its mind, kept by the module,
	// is untouched.
	if sourceType == characters.CompanionBonded {
		user.SendText(messaging.CategorySystem, fmt.Sprintf(
			`You part ways with <ansi fg="mobname">%s</ansi>, who turns away and takes a different road.`,
			compName,
		))
		room.SendTextVisual(messaging.CategoryMobEmote,
			fmt.Sprintf(
				`<ansi fg="mobname">%s</ansi> turns away and takes a different road.`,
				compName,
			),
			user.UserId,
		)
		mob.Command("despawn")
		return true, nil
	}

	if isPlayerCrafted {
		// Mage-crafted companion dissolves peacefully (no aggro, immediate despawn).
		user.SendText(messaging.CategorySystem, fmt.Sprintf(
			`You release <ansi fg="mobname">%s</ansi>. It dissolves back into the energies that shaped it.`,
			compName,
		))
		room.SendTextVisual(messaging.CategoryMobEmote,
			fmt.Sprintf(
				`<ansi fg="username">%s</ansi> dismisses `+
					`<ansi fg="mobname">%s</ansi>; it dissolves away.`,
				user.Character.Name, compName,
			),
			user.UserId,
		)
		mob.Command("despawn")
		return true, nil
	}

	// Charmed wild creature: the bond-break is a betrayal; it turns hostile.
	user.SendText(messaging.CategorySystem, fmt.Sprintf(
		`You sever the bond with <ansi fg="mobname">%s</ansi>.`,
		compName,
	))

	// The betrayal only lands if the owner is THERE to receive it. A creature
	// dismissed from another room would otherwise acquire aggro it can carry
	// across zones via patrol and pathto -- the griefing shape the expiry path
	// rules out (U10c spec 3.10), violated by the command next door.
	//
	// This is very hard to reach in play: companions follow their owner
	// closely. It is a guard rather than a fix, and it exists so the two exits
	// from a charmed bond cannot disagree about the same anti-grief rule.
	present := mob.Character.RoomId == user.Character.RoomId
	if present {
		targeting.Commit(&mob.Character, state.ActorRef{UserId: user.UserId}, targeting.ReasonAttack)
		user.SendText(messaging.CategoryMobEmote, messaging.CapitalizeStart(fmt.Sprintf(
			`<ansi fg="mobname">%s</ansi> turns on you with fury!`,
			compName,
		)))
	}

	// Room message (exclude the dismissing player, who already saw it).
	room.SendTextVisual(messaging.CategoryMobEmote,
		fmt.Sprintf(
			`<ansi fg="username">%s</ansi> dismisses `+
				`<ansi fg="mobname">%s</ansi>!`,
			user.Character.Name, compName,
		),
		user.UserId,
	)
	// The dismissal itself is always announced; the hostility only when it
	// actually happened.
	if present {
		room.SendTextVisual(messaging.CategoryMobEmote,
			fmt.Sprintf(
				`<ansi fg="mobname">%s</ansi> turns hostile!`,
				compName,
			),
			user.UserId,
		)
	}

	return true, nil
}
