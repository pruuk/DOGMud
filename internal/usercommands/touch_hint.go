package usercommands

import (
	"github.com/GoMudEngine/GoMud/internal/buttons"
)

// Hint brought forward (spec 3 D7, amended by spec 3b section 2 and plan
// 3b-1a amendment M1, owner 2026-12-12): while the player has a quest a bare
// hint answers, or has no quest yet, Hint is a shortcut. hintPlace is the
// one rule of where: row 5's first cell on a sideways phone awake, and
// Interact's place on every grid asleep (buttons.CellHint, the way Wake
// takes the other-exits cell's place); nowhere awake on an upright phone or
// a wide deck, in a fight or in The Void. Its fixed home is More > Hint
// (hintMoreItem).

// init registers the forward Hint's providers, one per cell it may take.
func init() {
	buttons.Register(hintProvider{slot: buttons.CellShortcut1})
	buttons.Register(hintProvider{slot: buttons.CellHint})
}

// hintPlace is the cell ctx's deck shows the forward Hint in (D7, P8, M1),
// "" for none.
func hintPlace(ctx *buttons.Context) string {
	var cell string
	switch {
	case ctx.State == buttons.StateAsleep:
		cell = buttons.CellHint
	case ctx.State == buttons.StateFree && buttons.GridOf(ctx.Deck) == buttons.GridSideways:
		cell = buttons.CellShortcut1
	default:
		return ``
	}
	c := ctx.User.Character
	switch {
	case ctx.Room.RoomId == -1:
		return ``
	case !c.HasActiveQuest() && c.GetFocusQuestId() != 0:
		// Past a first quest with none active: Hint would only say "no
		// current quests", so it stays in More.
		return ``
	}
	return cell
}

// hintButton is Hint's one button, in More and brought forward.
func hintButton() buttons.Item {
	return buttons.Item{Label: `Hint`, Aria: `Hint: what to do next`, Line: `hint`}
}

// hintProvider fills slot when hintPlace says so: row 5's first cell, or
// Interact's place asleep.
type hintProvider struct{ slot string }

// Slot is the cell this provider fills.
func (p hintProvider) Slot() string { return p.slot }

// Kind is hint.
func (hintProvider) Kind() string { return `hint` }

// Face shows Hint in p's cell.
func (p hintProvider) Face(ctx *buttons.Context) (buttons.Face, bool) {
	if hintPlace(ctx) != p.slot {
		return buttons.Face{}, false
	}
	it := hintButton()
	return buttons.Face{Label: it.Label, Aria: it.Aria, Key: `hint`}, true
}

// Line runs hint while it is still in p's cell.
func (p hintProvider) Line(ctx *buttons.Context, long bool) (string, bool) {
	if long || hintPlace(ctx) != p.slot {
		return ``, false
	}
	return `hint`, true
}

// Level opens nothing.
func (hintProvider) Level(*buttons.Context, buttons.Descriptor) (buttons.LevelFace, bool) {
	return buttons.LevelFace{}, false
}
