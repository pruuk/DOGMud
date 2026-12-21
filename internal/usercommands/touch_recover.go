package usercommands

import (
	"slices"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/messaging"
)

// More > Recover (spec 3b section 2, plan 3b-1b): the posture row for the
// player's position (postureRow, the one posture rule the stand cell reads
// too), then Eat or drink and Quaff. Dropped buffs to renew come with slice
// 3g. Asleep, the layout shows Recover (moreGroupShown) and its entries
// show what they find; More adds no asleep rule of its own (spec 2).

// postureOffered is the one rule a posture button shows by and is pressed
// by: out of a fight, postureRow offers p. In a fight Stand is the Flee
// cell's (plan 3c O15), and a command has one fixed home on the deck at a
// time (R16); Rest, Sleep and Wake are not allowed in a fight anyway
// (fightAllows).
func postureOffered(ctx *buttons.Context, p posture) bool {
	return ctx.State != buttons.StateCombat && slices.Contains(postureRow(ctx.User.Character), p)
}

// postureItem is Recover's button for p while postureOffered holds; its
// press check is holdsPosture.
func postureItem(p posture) func(s *interactScan) (buttons.Item, bool) {
	return func(s *interactScan) (buttons.Item, bool) {
		if !postureOffered(s.ctx, p) {
			return buttons.Item{}, false
		}
		return buttons.Item{Key: p.key, Label: p.label, Aria: p.aria, Line: p.line, Holds: holdsPosture(p)}, true
	}
}

// holdsPosture is a posture button's press check (B31): postureOffered
// still holds, so a Stand built while sitting never runs once the player
// stood, and one built before a fight never runs in it.
func holdsPosture(p posture) func(*buttons.Context) bool {
	return func(ctx *buttons.Context) bool { return postureOffered(ctx, p) }
}

// eatItem opens Eat or drink while something eat takes is carried.
func eatItem(s *interactScan) (buttons.Item, bool) {
	if s.countOf(ruleFood.key()) == 0 {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: `Eat or drink`, Aria: `Eat or drink something you carry`, Opens: true, Sub: `eat`}, true
}

// eatLevel lists the food and drink, one button per stack (pilesOf); each
// line says eat or drink by the item's type, as the game's own line does
// (actions.ConsumeFood), and names its pile. The level stays open, so a
// second tap eats another.
func eatLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	if len(rest) != 0 {
		return buttons.LevelFace{}, false
	}
	lf := buttons.LevelFace{Stay: true}
	for _, p := range pilesOf(s, ruleFood) {
		verb := actions.EatWord(p.st.Item)
		action := messaging.CapitalizeStart(verb) + ` `
		it := s.pileItem(p, func(label string) string { return action + label })
		it.Line = verb + ` ` + p.ref()
		lf.Items = append(lf.Items, it)
	}
	return lf, len(lf.Items) > 0
}

// quaffItem opens Quaff while a potion is carried.
func quaffItem(s *interactScan) (buttons.Item, bool) {
	if s.countOf(rulePotion.key()) == 0 {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: `Quaff`, Aria: `Quaff a potion`, Opens: true, Sub: `quaff`}, true
}

// quaffLevel lists the potions, the bandolier's first, one button per
// stack, each line naming its pile. The level stays open.
func quaffLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	if len(rest) != 0 {
		return buttons.LevelFace{}, false
	}
	lf := buttons.LevelFace{Stay: true}
	for _, p := range pilesOf(s, rulePotion) {
		it := s.pileItem(p, func(label string) string { return `Quaff ` + label })
		it.Line = `quaff ` + p.ref()
		lf.Items = append(lf.Items, it)
	}
	return lf, len(lf.Items) > 0
}
