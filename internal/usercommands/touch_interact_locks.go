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

// openItem acts at once only for a single Unlock on the one lock (ruleLock);
// any other mix opens the level, because a pick can spring a trap (B14).
func openItem(s *interactScan) (buttons.Item, bool) {
	sel := s.selectFor(ruleLock)
	if len(sel.list) == 0 {
		return buttons.Item{}, false
	}
	if len(sel.list) == 1 {
		if acts := s.lockActions(s.locks[sel.list[0].lock]); len(acts) == 1 && acts[0].Key == `unlock` {
			it := acts[0]
			it.Label = `Open`
			return it, true
		}
	}
	return buttons.Item{Label: `Open`, Opens: true, Sub: `open`}, true
}

// openLevel is the one lock's actions, or the pick of locks (ruleLock), each
// opening its actions (the Corpse pattern: object first, then the verbs;
// B5).
func openLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	sel := s.selectFor(ruleLock)
	switch {
	case len(rest) == 0 && len(sel.list) == 1:
		return buttons.LevelFace{Items: s.lockActions(s.locks[sel.list[0].lock])}, true
	case len(rest) == 0 && len(sel.list) > 1:
		lf := buttons.LevelFace{}
		for _, c := range sel.list {
			t := s.locks[c.lock]
			lf.Items = append(lf.Items, buttons.Item{Key: t.name, Label: messaging.CapitalizeStart(t.name), Aria: ruleLock.verb + ` ` + t.name,
				Ref: t.ref, Need: messaging.SightFull, Opens: true, Sub: t.name})
		}
		return lf, true
	case len(rest) == 1:
		for _, c := range sel.list {
			if t := s.locks[c.lock]; t.name == rest[0] {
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

// giveLevel is the item pick (ruleBackpack), then for one item the people
// (ruleRecipient), each press labelled by the person's name, the item's name
// on Back (buttons builds Back from the item's label), "Give <item> to
// <name>" in aria (B21). Each person is bound to the item too (both
// bindings, U16).
func giveLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	carried := s.selectFor(ruleBackpack).list
	switch len(rest) {
	case 0:
		lf := buttons.LevelFace{}
		for _, c := range carried {
			name := s.targetLabel(c)
			lf.Items = append(lf.Items, buttons.Item{Key: c.ref, Label: name, Aria: `Give ` + name, Holds: c.holds(),
				Opens: true, Sub: c.ref})
		}
		return lf, true
	case 1:
		i := slices.IndexFunc(carried, func(c candidate) bool { return c.ref == rest[0] })
		if i < 0 {
			return buttons.LevelFace{}, false
		}
		c := carried[i]
		name := s.targetLabel(c)
		lf := buttons.LevelFace{}
		for _, to := range s.selectFor(ruleRecipient).list {
			it := s.targetItem(ruleRecipient, to, `Give `+name+` to`)
			it.Holds, it.Line = c.holds(), `give `+c.ref+` `+to.ref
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

// plantLevel is the target pick (ruleMark), then for one target the items
// (ruleBackpack), each bound to the target and to itself (U16).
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
		lf := buttons.LevelFace{}
		for _, c := range s.selectFor(ruleBackpack).list {
			name := s.targetLabel(c)
			lf.Items = append(lf.Items, buttons.Item{Key: c.ref, Label: name, Aria: `Plant ` + name + ` on ` + l, Ref: target,
				Need: messaging.SightFull, Holds: c.holds(), Line: `plant ` + c.ref + ` ` + target})
		}
		return lf, true
	}
	return buttons.LevelFace{}, false
}
