package usercommands

import (
	"slices"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/combatvocab"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/spells"
)

// Spell targeting on the touch deck (#779, plan 3e task 11; owner
// 2026-12-05 E5 to E7, decision M12). A spell's tap casts at once: a
// harmful one at the foe in a fight and, out of one, by Attack's tap rule
// (the one hostile creature here, else the target list opens; dim with
// nothing here to cast at); a helpful one at the player. Its long press
// lists the targets it may legally be cast at, and never one it may not.
// Each list asks the gate cast itself runs: Attack's pick, built on
// mobs.CheckPlayerHarm (the policy rejectHarmTarget applies), for a harmful
// spell; actions.HelpSingleMobAllowed for a creature a helpful spell would
// land on; actions.FindRaiseCorpse, the raise's own corpse gate, for a
// raise; Character.FindItem, the item identify reads, for identify. Below
// full sight every shape is listed, as Attack's pick lists them (E7, B40):
// telling which shape is a legal target would tell which is which, so the
// game refuses an illegal one as typed. legalTarget is the one test the
// lists and Cast's repeat both use.

// spellAim is how a spell takes a target on the deck.
type spellAim int

const (
	// aimsNone casts with no target and has no target list: an area spell,
	// a self spell, a helpful multi spell (a player's lands on them and
	// their party whatever is named, InitiateCast), a corpse-free summon
	// (resolveCompanionSummon reads no target, so summon-hive-swarm and
	// summon-steppe-spirit, though `single`, aim at no one) and the fold
	// pair (castCasterOnly).
	aimsNone spellAim = iota
	// aimsFoe is a harmful single or multi spell.
	aimsFoe
	// aimsAlly is a helpful single spell.
	aimsAlly
	// aimsCorpse raises a corpse (SummonRequiresCorpse).
	aimsCorpse
	// aimsItem reads a carried item (effect identify).
	aimsItem
)

// castCasterOnly are the helpful `single` spells whose effect lands on the
// caster whoever is named: fold-anchor and fold-recall run Go hooks that act
// on the caster alone (hooks/spell_resolution.go, the "fold-anchor" and
// "fold-recall" arms of resolveSpell's hook switch), so another target would
// be a list the spell does not honour (E5).
var castCasterOnly = map[string]bool{`fold-anchor`: true, `fold-recall`: true}

// spellAimOf is sp's kind.
func spellAimOf(sp *spells.SpellData) spellAim {
	switch {
	case sp.SummonRequiresCorpse:
		return aimsCorpse
	case sp.EffectType == `identify`:
		return aimsItem
	case sp.Targeting == combatvocab.TargetArea, sp.Targeting == combatvocab.TargetSelf,
		sp.SummonMobId > 0, castCasterOnly[sp.SpellId]:
		return aimsNone
	case sp.IsHarm():
		return aimsFoe
	case sp.Targeting == combatvocab.TargetSingle:
		return aimsAlly
	}
	return aimsNone
}

// spellTap is what cs's button tap does (E5, E6, M12): a bare spell casts;
// a harmful one casts at the foe in a fight (the game aims it, V24) and out
// of one follows Attack's tap rule (oneHostile), opening the list when the
// rule names no one and dim when nothing here is listed; a helpful one
// casts at the player; a raise takes the one raisable corpse here, opens
// the list of several, and is dim with none; identify opens the carried
// items, dim when there are none.
func (s *castScan) spellTap(cs knownSpell) castTap {
	sp := cs.spell
	tap := castTap{cs: cs, line: castLine(sp, ``)}
	switch spellAimOf(sp) {
	case aimsFoe:
		if s.combat {
			return tap
		}
		a := attackScanOf(s.ctx)
		if foe, ok := a.oneHostile(); ok {
			tap.line, tap.ref = castLine(sp, foe.Ref), foe.Ref
			return tap
		}
		if len(a.targets) == 0 {
			tap.dim = true
			return tap
		}
		tap.line, tap.opens = ``, true
	case aimsCorpse:
		switch corpses := s.raiseCorpses(sp); len(corpses) {
		case 0:
			tap.dim = true
		case 1:
			tap.line, tap.ref = castLine(sp, corpses[0].Ref), corpses[0].Ref
		default:
			tap.line, tap.opens = ``, true
		}
	case aimsItem:
		if len(s.identifyItems()) == 0 {
			tap.dim = true
		} else {
			tap.line, tap.opens = ``, true
		}
	}
	return tap
}

// targets are the figures or corpses a targeted spell may be cast at (nil
// for a bare spell and for identify, whose targets are carried items).
// Helpful spells list the player too, as their own item (targetLevel).
func (s *castScan) targets(sp *spells.SpellData) []actions.VisibleThing {
	switch spellAimOf(sp) {
	case aimsFoe:
		return attackScanOf(s.ctx).targets
	case aimsAlly:
		return s.helpTargets()
	case aimsCorpse:
		return s.raiseCorpses(sp)
	}
	return nil
}

// legalTarget reports whether ref is one of the targets sp's list holds
// now: the test Cast's repeat makes of the last cast's target (M6).
func (s *castScan) legalTarget(sp *spells.SpellData, ref string) bool {
	return slices.ContainsFunc(s.targets(sp), func(th actions.VisibleThing) bool { return th.Ref == ref })
}

// hasTargetLevel reports whether cs's long press lists a target besides
// what its tap does: identify's tap already opens its list, and a helpful
// spell listing only the player would repeat its tap.
func (s *castScan) hasTargetLevel(cs knownSpell) bool {
	return spellAimOf(cs.spell) != aimsItem && len(s.targets(cs.spell)) > 0
}

// helpTargets are what a helpful single spell may land on besides the
// player (M12): every shape below full sight (E7), each player seen, and
// each creature seen that HelpSingleMobAllowed puts on the player's side,
// the gate InitiateCast runs for a named creature.
func (s *castScan) helpTargets() []actions.VisibleThing {
	actor := actions.NewUserActorInRoom(s.ctx.User, s.ctx.Room)
	out := []actions.VisibleThing{}
	for _, th := range s.ctx.Visible().Things {
		switch {
		case th.Shape(), th.Kind == actions.VisiblePlayer:
			out = append(out, th)
		case th.Kind == actions.VisibleCreature:
			if m := mobOf(th.Ref); m != nil && actions.HelpSingleMobAllowed(actor, m) {
				out = append(out, th)
			}
		}
	}
	return out
}

// raiseCorpses are the corpses here, made out at least as shapes, that sp
// would raise: those FindRaiseCorpse, the gate the cast runs, accepts by
// their "corpse!<serial>" ref (P15).
func (s *castScan) raiseCorpses(sp *spells.SpellData) []actions.VisibleThing {
	out := []actions.VisibleThing{}
	for _, th := range s.ctx.Visible().Things {
		if th.Kind != actions.VisibleCorpse || th.Ref == `` || th.Sight > messaging.SightShapes {
			continue
		}
		if idx, _, _ := actions.FindRaiseCorpse(s.ctx.Room, s.ctx.User.Character, sp, th.Ref); idx >= 0 {
			out = append(out, th)
		}
	}
	return out
}

// identifyItems are what identify can read: the items the player carries in
// the backpack, then the items worn, each found by its ref through
// Character.FindItem, identify's own lookup.
func (s *castScan) identifyItems() []carriedItem {
	out := attackScanOf(s.ctx).carried()
	for _, it := range s.ctx.User.Character.GetAllWornItems() {
		if !it.IsValid() {
			continue
		}
		out = append(out, carriedItem{ref: it.ShorthandId(), name: it.DisplayNameFor(s.ctx.User.UserId)})
	}
	return out
}

// targetLevel is cs's target list (E5): for a helpful spell the player
// first, then helpTargets; for a harmful one Attack's pick; for a raise the
// raisable corpses; for identify the carried items. Every figure and corpse
// item is bound to its ref, so the level drops one no longer seen.
func (s *castScan) targetLevel(cs knownSpell) (buttons.LevelFace, bool) {
	sp := cs.spell
	a := attackScanOf(s.ctx)
	lf := buttons.LevelFace{}
	switch spellAimOf(sp) {
	case aimsFoe:
		lf.Items = a.pick(a.targets, messaging.SightShapes, sp.Name+` at`, func(ref string) string { return castLine(sp, ref) })
	case aimsAlly:
		lf.Items = append(lf.Items, buttons.Item{Key: `self`, Label: `You`, Aria: sp.Name + ` on yourself`, Line: castLine(sp, ``)})
		lf.Items = append(lf.Items, a.pick(s.helpTargets(), messaging.SightShapes, sp.Name+` on`, func(ref string) string { return castLine(sp, ref) })...)
	case aimsCorpse:
		lf.Items = a.pick(s.raiseCorpses(sp), messaging.SightShapes, sp.Name+` on`, func(ref string) string { return castLine(sp, ref) })
	case aimsItem:
		for _, c := range s.identifyItems() {
			lf.Items = append(lf.Items, buttons.Item{Key: c.ref, Label: c.name, Aria: sp.Name + ` ` + c.name,
				Holds: findsItem(c.ref), Line: castLine(sp, c.ref)})
		}
	}
	return lf, len(lf.Items) > 0
}

// findsItem is an identify item's press-time check: the item is still one
// Character.FindItem finds by its ref, as identify will look it up.
func findsItem(ref string) func(*buttons.Context) bool {
	return func(ctx *buttons.Context) bool {
		_, _, ok := ctx.User.Character.FindItem(ref)
		return ok
	}
}
