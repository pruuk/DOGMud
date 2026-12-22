package usercommands

import (
	"fmt"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/spells"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// Assess lets a player evaluate a corpse to determine its essence and what
// undead forms it could support. It is the primary way to decide which
// raise spell to use before animating a corpse.
func Assess(rest string, user *users.UserRecord, room *rooms.Room, flags events.EventFlag) (bool, error) {

	rest = strings.TrimSpace(rest)
	if rest == `` {
		refusal.Prompt(user, "assess", refusal.What, "assess <corpse>")
		return true, nil
	}

	// The index, not FindCorpse's copy: the assessed-by mark below must land
	// on r.Corpses[idx] (the loot path does the same).
	corpseIdx := room.FindCorpseIndex(rest, user.Character)
	if corpseIdx < 0 {
		refusal.NotHereThing(user)
		return true, nil
	}
	corpse := room.Corpses[corpseIdx]

	if corpse.Character.IsCharmed() {
		user.SendText(messaging.CategorySystem, `These remains were bound to a master. The essence is spent. There is nothing left to raise.`)
		return true, nil
	}

	// #617: one reading per player per corpse. A repeat would train
	// Manifestation again from the same remains every cooldown.
	if corpse.WasAssessedBy(user.UserId) {
		user.SendText(messaging.CategorySystem, `You have already studied these remains. They have nothing more to tell you.`)
		return true, nil
	}

	assessCooldown := int(configs.GetBalanceConfig().AssessCooldownRounds)
	if !user.Character.TryCooldown(`assess`, fmt.Sprintf("%d rounds", assessCooldown)) {
		refusal.Cooldown(user, "assess again")
		return true, nil
	}

	room.Corpses[corpseIdx].MarkAssessedBy(user.UserId)

	// StatPoolTotal is "how much creature is there" — the authored stat pool
	// plus everything progression added, with the species baseline and
	// equipment excluded. Used here as a proxy for the creature's total power.
	totalTraining := corpse.Character.StatPoolTotal()

	// Describe the power level without exposing raw numbers. Each phrase
	// completes the sentence "You sense ..." on its own, so it needs no
	// dash and no second clause bolted on afterwards.
	var essenceDesc string
	switch {
	case totalTraining >= 500:
		essenceDesc = `overwhelming essence in these remains, more than death can hold`
	case totalTraining >= 300:
		essenceDesc = `immense essence in these remains, a truly mighty creature in life`
	case totalTraining >= 200:
		essenceDesc = `powerful essence in these remains, formidable in life`
	case totalTraining >= 120:
		essenceDesc = `substantial essence in these remains, a strong life force`
	case totalTraining >= 60:
		essenceDesc = `moderate essence in these remains`
	case totalTraining >= 30:
		essenceDesc = `faint residual essence in these remains`
	default:
		essenceDesc = `barely a trace of essence in these remains`
	}

	// The remains are named only at clear sight (#428 review): below it
	// FindCorpse matches only the word "corpse" (#435), so a shapes-only
	// player reaches a corpse without learning whose it is.
	user.SendText(messaging.CategorySystem, messaging.HideNames(
		`You study the remains of <ansi fg="mob-corpse">`+corpse.Character.Name+`</ansi>.`,
		[]string{corpse.Character.Name}, messaging.ParticipantSight(user.Character, room)))
	user.SendText(messaging.CategorySystem, `You sense `+essenceDesc+`.`)

	// A player's remains never answer the call: actions.SelectRaiseCorpse skips any
	// corpse carrying a UserId, so listing forms below would promise a summon
	// that raise then refuses with "You cannot find suitable remains here".
	//
	// The essence reading above stays, because it is informative. After U10b-0
	// it reflects the whole character rather than only their trained points,
	// which is what turned this from a rare mismatch into a common one: a
	// player corpse used to score below the lowest form's gate and quietly list
	// nothing at all.
	if corpse.UserId != 0 {
		user.SendText(messaging.CategorySystem,
			`Whatever this was in life cannot be called back. The dead of your own kind are beyond your craft.`)
		// U10b-1 Task 18c: won unconditionally true. `assess` runs NO contest
		// at all -- there is no dice roll anywhere in this command, only a
		// reading -- so nothing can be lost and there is no losing branch to
		// pay a fraction on. Same treatment venom coat and an instant recipe
		// get.
		user.Character.AwardResolved(user.UserId, true,
			user.Character.CandidateFor(string(skills.Manifestation)))
		return true, nil
	}

	// List which undead types this corpse could support, driven by the raise
	// spells' own summon_min_corpse_pool gates so assess and the spells can
	// never disagree. For each supported form, also work out the Conviction
	// it would reserve for THIS caster (skill/mutation-reduced) so the
	// reservation can be disclosed before anything is summoned.
	type raiseGroup struct {
		band       string
		forms      []string
		maxReserve int
	}

	var supported []string
	var groups []*raiseGroup
	for _, form := range []string{`skeleton`, `zombie`, `wraith`, `spectre`, `vampire`, `golem`} {
		sp := spells.GetSpell(`raise-` + form)
		if sp == nil || !sp.SummonRequiresCorpse || totalTraining < sp.SummonMinCorpsePool {
			continue
		}
		supported = append(supported, form)

		reserve := user.Character.CalcCompanionReserve(
			characters.CompanionReserveBase(sp.SummonPetMultiplier))
		band := convictionReserveBand(reserve, user.Character.ConvictionMax.Value)
		var grp *raiseGroup
		for _, g := range groups {
			if g.band == band {
				grp = g
				break
			}
		}
		if grp == nil {
			grp = &raiseGroup{band: band}
			groups = append(groups, grp)
		}
		grp.forms = append(grp.forms, form)
		if reserve > grp.maxReserve {
			grp.maxReserve = reserve
		}
	}

	if len(supported) == 0 {
		user.SendText(messaging.CategorySystem, `The essence is too faint to animate any form.`)
	} else {
		user.SendText(messaging.CategorySystem, `It could sustain: `+strings.Join(supported, `, `)+`.`)
		// Disclose the Conviction reservation per band — descriptive, never
		// a raw number (see the player-facing messages rule in CLAUDE.md).
		for _, g := range groups {
			line := fmt.Sprintf(`Raising %s would set aside %s of your conviction while it serves.`,
				joinRaiseForms(g.forms), g.band)
			if user.Character.WouldBreachReservationCap(characters.PoolConviction, g.maxReserve) {
				line += ` You could not spare that right now.`
			}
			user.SendText(messaging.CategorySystem, line)
		}
	}

	// Trigger manifestation skill progression. Uncontested -- see the note on
	// the player-corpse path above.
	user.Character.AwardResolved(user.UserId, true,
		user.Character.CandidateFor(string(skills.Manifestation)))

	return true, nil
}

// convictionReserveBand maps a companion's Conviction reservation to a
// descriptive band relative to the caster's pool — player-facing text never
// shows the raw number.
func convictionReserveBand(reserve, maxPool int) string {
	if maxPool <= 0 || reserve >= maxPool {
		return `more than your spirit could hold`
	}
	return reserveShareBand(reserve, maxPool)
}

// reserveShareBand is the pool-agnostic half of convictionReserveBand: it names
// what SHARE of a pool a reservation holds, with no flavour committing it to
// Conviction. `stand` uses it to disclose a stamina reservation. Player-facing
// text never shows the raw number.
//
// The edges now live in characters.ReserveShareBand, because the cap refusals
// on `Wear`, summon, charm and the two auto-spawn paths need the same words and
// cannot import usercommands. Kept as a package-local name so assess.go and
// stand.go read unchanged.
func reserveShareBand(reserve, maxPool int) string {
	return characters.ReserveShareBand(reserve, maxPool)
}

// joinRaiseForms renders a form list as prose: "a skeleton", "a skeleton or
// zombie", "a skeleton, zombie, or wraith".
func joinRaiseForms(forms []string) string {
	switch len(forms) {
	case 0:
		return ``
	case 1:
		return `a ` + forms[0]
	case 2:
		return `a ` + forms[0] + ` or ` + forms[1]
	default:
		return `a ` + strings.Join(forms[:len(forms)-1], `, `) + `, or ` + forms[len(forms)-1]
	}
}
