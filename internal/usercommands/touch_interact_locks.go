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

// actionableLocks are the locks the player can do something with.
func (s *interactScan) actionableLocks() []lockTarget {
	out := []lockTarget{}
	for _, t := range s.lockTargets() {
		if len(s.lockActions(t)) > 0 {
			out = append(out, t)
		}
	}
	return out
}

// openItem acts at once only for a single Unlock on the one lock; any other
// mix opens the level, because a pick can spring a trap (B14).
func openItem(s *interactScan) (buttons.Item, bool) {
	locks := s.actionableLocks()
	if len(locks) == 0 {
		return buttons.Item{}, false
	}
	if len(locks) == 1 {
		if acts := s.lockActions(locks[0]); len(acts) == 1 && acts[0].Key == `unlock` {
			it := acts[0]
			it.Label = `Open`
			return it, true
		}
	}
	return buttons.Item{Label: `Open`, Opens: true, Sub: `open`}, true
}

// openLevel is the one lock's actions, or the pick of locks, each opening
// its actions (the Corpse pattern: object first, then the verbs; B5).
func openLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	locks := s.actionableLocks()
	switch {
	case len(rest) == 0 && len(locks) == 1:
		return buttons.LevelFace{Items: s.lockActions(locks[0])}, true
	case len(rest) == 0 && len(locks) > 1:
		lf := buttons.LevelFace{}
		for _, t := range locks {
			lf.Items = append(lf.Items, buttons.Item{Key: t.name, Label: messaging.CapitalizeStart(t.name), Aria: `The ` + t.name,
				Ref: t.ref, Need: messaging.SightFull, Opens: true, Sub: t.name})
		}
		return lf, true
	case len(rest) == 1:
		for _, t := range locks {
			if t.name == rest[0] {
				return buttons.LevelFace{Items: s.lockActions(t)}, true
			}
		}
	}
	return buttons.LevelFace{}, false
}

// recipients are the creatures and players the player can name (tkPerson).
func (s *interactScan) recipients() []actions.VisibleThing {
	return s.visibleOf(candKey{kind: tkPerson})
}

// giveRowItem opens the item pick when there is something to give and
// someone to give it to. (Not giveItem: a test helper of this package
// holds that name, conversation_give_test.go.)
func giveRowItem(s *interactScan) (buttons.Item, bool) {
	if len(s.carried()) == 0 || len(s.recipients()) == 0 {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: `Give`, Opens: true, Sub: `give`}, true
}

// giveLevel is the item pick, then for one item the people, each press
// labelled by the person's name, the item's name on Back (buttons builds
// Back from the item's label), "Give <item> to <name>" in aria (B21).
func giveLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	switch len(rest) {
	case 0:
		lf := buttons.LevelFace{}
		for _, c := range s.carried() {
			lf.Items = append(lf.Items, buttons.Item{Key: c.ref, Label: c.name, Aria: `Give ` + c.name, Holds: carries(c.ref),
				Opens: true, Sub: c.ref})
		}
		return lf, true
	case 1:
		c, ok := s.carriedNamed(rest[0])
		if !ok {
			return buttons.LevelFace{}, false
		}
		lf := buttons.LevelFace{}
		for _, th := range s.recipients() {
			l := s.label(th.Ref)
			lf.Items = append(lf.Items, buttons.Item{Key: s.cellKey(th), Label: l, Aria: `Give ` + c.name + ` to ` + l, Ref: th.Ref,
				Need: messaging.SightFull, Holds: carries(c.ref), Line: `give ` + c.ref + ` ` + th.Ref})
		}
		return lf, true
	}
	return buttons.LevelFace{}, false
}

// thief reports Skullduggery 1, which steal and plant need (F46).
func (s *interactScan) thief() bool {
	return s.user.Character.GetSkillLevel(skills.Skullduggery) >= 1
}

// marks are the creatures a thief can name.
func (s *interactScan) marks() []actions.VisibleThing {
	return s.things(actions.VisibleCreature, messaging.SightFull)
}

// stealItem always picks a target: a theft never runs from one tap.
func stealItem(s *interactScan) (buttons.Item, bool) {
	if !s.thief() || len(s.marks()) == 0 {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: `Steal`, Opens: true, Sub: `steal`}, true
}

// stealLevel picks whom to steal from.
func stealLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	return s.pickLevel(rest, s.marks(), messaging.SightFull, `Steal from`, lineFor(`steal`))
}

// plantItem picks a target, then the item (7.1).
func plantItem(s *interactScan) (buttons.Item, bool) {
	if !s.thief() || len(s.marks()) == 0 || len(s.carried()) == 0 {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: `Plant`, Opens: true, Sub: `plant`}, true
}

// plantLevel is the target pick, then for one target the items.
func plantLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	switch len(rest) {
	case 0:
		lf := buttons.LevelFace{}
		for _, th := range s.marks() {
			l := s.label(th.Ref)
			lf.Items = append(lf.Items, buttons.Item{Key: s.cellKey(th), Label: l, Aria: `Plant something on ` + l, Ref: th.Ref,
				Need: messaging.SightFull, Opens: true, Sub: th.Ref})
		}
		return lf, true
	case 1:
		// Only a mark the first level offers: a creature seen clearly.
		target := rest[0]
		if !slices.ContainsFunc(s.marks(), func(th actions.VisibleThing) bool { return th.Ref == target }) {
			return buttons.LevelFace{}, false
		}
		l := s.label(target)
		lf := buttons.LevelFace{}
		for _, c := range s.carried() {
			lf.Items = append(lf.Items, buttons.Item{Key: c.ref, Label: c.name, Aria: `Plant ` + c.name + ` on ` + l, Ref: target,
				Need: messaging.SightFull, Holds: carries(c.ref), Line: `plant ` + c.ref + ` ` + target})
		}
		return lf, true
	}
	return buttons.LevelFace{}, false
}
