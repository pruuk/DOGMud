package usercommands

import (
	"slices"

	"github.com/GoMudEngine/GoMud/internal/buttons"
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
