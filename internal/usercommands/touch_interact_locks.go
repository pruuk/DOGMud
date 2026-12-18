package usercommands

import (
	"slices"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/skills"
)

// Interact's lock and hand rows (spec 7.1, P25): Open, Give, Steal, Plant.

// quoteName readies a name for a command that reads one word
// (util.SplitButRespectQuotes): a name holding a space goes in double quotes
// (plan 3a-2 decision B15).
func quoteName(name string) string {
	if strings.ContainsAny(name, " \t") {
		return `"` + name + `"`
	}
	return name
}

// lockActions are one lock's items (B14): Unlock with a key, Pick lock with
// Skullduggery 1 and lockpicks (findLockpicks, picklock's own check), Lock
// an unlocked one with a key, Defuse with actions.DefuseMinRank and a disarm
// kit (actions.FindDisarmKit, defuse's own check) on any locked one (review
// M3). Each is labelled by its verb alone and names the lock in its aria:
// the lock is chosen first, as a corpse is (B5), so a verb never eats the
// lock's name in a six-character cell. Defuse on an untrapped lock answers
// "You don't detect any traps on that." as typing does
// (actions/defuse.go:205-207, 226-228), so the button tells nothing typing
// does not.
func (s *interactScan) lockActions(t lockTarget) []buttons.Item {
	rank := s.user.Character.GetSkillLevel(skills.Skullduggery)
	_, picks := findLockpicks(s.user.Character)
	_, kit := actions.FindDisarmKit(s.user.Character)
	key, locked, q := holdsKey(s.user, t), t.lock.IsLocked(), quoteName(t.name)
	out := []buttons.Item{}
	add := func(verb, label, aria, line string) {
		out = append(out, buttons.Item{Key: verb, Label: label, Aria: aria, Ref: t.ref,
			Need: messaging.SightFull, Line: line})
	}
	if locked && key {
		add(`unlock`, `Unlock`, `Unlock the `+t.name, `unlock `+q)
	}
	if locked && rank >= 1 && picks {
		add(`picklock`, `Pick lock`, `Pick the lock on the `+t.name, `picklock `+q)
	}
	if !locked && key {
		add(`lock`, `Lock`, `Lock the `+t.name, `lock `+q)
	}
	if locked && rank >= actions.DefuseMinRank && kit {
		add(`defuse`, `Defuse`, `Look for a trap on the `+t.name+` and disarm it`, `defuse `+t.name)
	}
	return out
}

// openItem opens the locks (ruleLock). With one lock the menu only groups
// what can be done to it, so a lone Unlock, Lock or Pick lock takes its
// place (#1044). A lone Defuse keeps Open in front of it: it rolls once and
// can spring the trap, where Pick lock opens its own mini-game first. With
// several locks Open asks which.
func openItem(s *interactScan) (buttons.Item, bool) {
	sel := s.selectFor(ruleLock)
	if len(sel.list) == 0 {
		return buttons.Item{}, false
	}
	group := false
	if len(sel.list) == 1 {
		acts := s.lockActions(s.locks[sel.list[0].idx])
		group = len(acts) != 1 || acts[0].Key != `defuse`
	}
	return buttons.Item{Label: `Open`, Opens: true, Sub: `open`, Group: group}, true
}

// openLevel is the one lock's actions, or the pick of locks (ruleLock), each
// opening its actions (the Corpse pattern: object first, then the verbs;
// B5).
func openLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	sel := s.selectFor(ruleLock)
	switch {
	case len(rest) == 0 && len(sel.list) == 1:
		return buttons.LevelFace{Items: s.lockActions(s.locks[sel.list[0].idx])}, true
	case len(rest) == 0 && len(sel.list) > 1:
		lf := buttons.LevelFace{}
		for _, c := range sel.list {
			t := s.locks[c.idx]
			lf.Items = append(lf.Items, buttons.Item{Key: t.name, Label: messaging.CapitalizeStart(t.name), Aria: ruleLock.verb + ` ` + t.name,
				Ref: t.ref, Need: messaging.SightFull, Opens: true, Sub: t.name})
		}
		return lf, true
	case len(rest) == 1:
		for _, c := range sel.list {
			if t := s.locks[c.idx]; t.name == rest[0] {
				return buttons.LevelFace{Items: s.lockActions(t)}, true
			}
		}
	}
	return buttons.LevelFace{}, false
}

// giveRowItem opens the item pick when there is something to give and
// someone to give it to. (Not giveItem: a test helper of this package
// holds that name, conversation_give_test.go.)
func giveRowItem(s *interactScan) (buttons.Item, bool) {
	if len(s.selectFor(ruleBackpack).list) == 0 || len(s.selectFor(ruleRecipient).list) == 0 {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: `Give`, Opens: true, Sub: `give`}, true
}

// giveLevel is the stack pick (pilesOf ruleBackpack: one button per stack, keyed and
// opened by its stack key), then for one stack the people (ruleRecipient),
// each press labelled by the person's name, the stack's label on Back
// (buttons builds Back from the item's label), "Give <item> to <name>" in
// aria (B21). Each person is bound to the pile too (both bindings, U16), and
// the line names the pile, so a copy is chosen when it runs. The people's
// level stays open after a press.
func giveLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	piles := pilesOf(s, ruleBackpack)
	switch len(rest) {
	case 0:
		lf := buttons.LevelFace{}
		for _, p := range piles {
			it := s.pileItem(p, func(label string) string { return `Give ` + label })
			it.Opens, it.Sub = true, p.key
			lf.Items = append(lf.Items, it)
		}
		return lf, true
	case 1:
		i := slices.IndexFunc(piles, func(p carriedPile) bool { return p.key == rest[0] })
		if i < 0 {
			return buttons.LevelFace{}, false
		}
		p := piles[i]
		name := s.pileLabel(p)
		// The people stay open after a press (rebuilt once the line ran), so
		// pressing the same person again gives another copy of the pile.
		lf := buttons.LevelFace{Stay: true}
		for _, to := range s.selectFor(ruleRecipient).list {
			it := s.targetItem(ruleRecipient, to, `Give `+name+` to`)
			it.Holds, it.Line = carriesPile(p.key), `give `+p.ref()+` `+to.ref
			lf.Items = append(lf.Items, it)
		}
		return lf, true
	}
	return buttons.LevelFace{}, false
}

// thief reports Skullduggery 1, which steal and plant need (F46).
func (s *interactScan) thief() bool {
	return s.user.Character.GetSkillLevel(skills.Skullduggery) >= 1
}

// stealItem always picks a target (ruleMark): a theft never runs from one
// tap.
func stealItem(s *interactScan) (buttons.Item, bool) {
	if !s.thief() || len(s.selectFor(ruleMark).list) == 0 {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: `Steal`, Opens: true, Sub: `steal`}, true
}

// stealLevel picks whom to steal from.
func stealLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	return s.selPickLevel(rest, s.selectFor(ruleMark), ruleMark.verb)
}

// plantItem picks a target, then the item (7.1).
func plantItem(s *interactScan) (buttons.Item, bool) {
	if !s.thief() || len(s.selectFor(ruleMark).list) == 0 || len(s.selectFor(ruleBackpack).list) == 0 {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: `Plant`, Opens: true, Sub: `plant`}, true
}

// plantLevel is the target pick (ruleMark), then for one target the carried
// stacks (pilesOf ruleBackpack), each bound to the target and to its pile (U16),
// its line naming the pile; that level stays open after a press.
func plantLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	marks := s.selectFor(ruleMark).list
	switch len(rest) {
	case 0:
		lf := buttons.LevelFace{}
		for _, c := range marks {
			// A mark opens its item pick: no line of its own (ruleMark's is
			// steal's).
			it := s.targetItem(ruleMark, c, `Plant something on`)
			it.Line, it.Opens, it.Sub = ``, true, c.ref
			lf.Items = append(lf.Items, it)
		}
		return lf, true
	case 1:
		// Only a mark the first level offers: a creature seen clearly.
		target := rest[0]
		i := slices.IndexFunc(marks, func(c candidate) bool { return c.ref == target })
		if i < 0 {
			return buttons.LevelFace{}, false
		}
		l := s.targetLabel(marks[i])
		// The stacks stay open after a press (rebuilt once the line ran).
		lf := buttons.LevelFace{Stay: true}
		for _, p := range pilesOf(s, ruleBackpack) {
			it := s.pileItem(p, func(label string) string { return `Plant ` + label + ` on ` + l })
			it.Ref, it.Need, it.Line = target, messaging.SightFull, `plant `+p.ref()+` `+target
			lf.Items = append(lf.Items, it)
		}
		return lf, true
	}
	return buttons.LevelFace{}, false
}
