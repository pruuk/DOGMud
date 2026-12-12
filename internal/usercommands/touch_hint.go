package usercommands

import (
	"github.com/GoMudEngine/GoMud/internal/buttons"
)

// Hint brought forward (spec 3 D7, amended by spec 3b section 2): while the
// player has a quest a bare hint answers, or has no quest yet, Hint is a
// shortcut. hintPlace is the one rule of where: Interact's last item on an
// upright phone and (until plan 3b-3) a wide deck, row 5's first cell on a
// sideways phone, nowhere asleep, in a fight or in The Void. Its fixed home
// is More > Help (hintHelpItem).

// init registers the forward Hint's row 5 provider.
func init() { buttons.Register(hintProvider{}) }

// Where the forward Hint goes.
const (
	hintNowhere = iota
	hintInInteract
	hintOnRow5
)

// hintPlace is where ctx's deck shows the forward Hint (D7, P8).
func hintPlace(ctx *buttons.Context) int {
	c := ctx.User.Character
	switch {
	case ctx.State != buttons.StateFree, ctx.Room.RoomId == -1:
		return hintNowhere
	case !c.HasActiveQuest() && c.GetFocusQuestId() != 0:
		// Past a first quest with none active: Hint would only say "no
		// current quests", so it stays in More > Help.
		return hintNowhere
	case buttons.GridOf(ctx.Deck) == buttons.GridSideways:
		return hintOnRow5
	}
	return hintInInteract
}

// hintButton is Hint's one button, in More > Help and brought forward.
func hintButton() buttons.Item {
	return buttons.Item{Label: `Hint`, Aria: `Hint: what to do next`, Line: `hint`}
}

// hintItem is Interact's last item when hintPlace says so, a shortcut of
// kind hint (P11).
func hintItem(s *interactScan) (buttons.Item, bool) {
	if hintPlace(s.ctx) != hintInInteract {
		return buttons.Item{}, false
	}
	it := hintButton()
	it.Home, it.Kind = buttons.HomeShortcut, `hint`
	return it, true
}

// hintProvider fills row 5's first cell when hintPlace says so.
type hintProvider struct{}

// Slot is row 5's first cell.
func (hintProvider) Slot() string { return buttons.CellShortcut1 }

// Kind is hint.
func (hintProvider) Kind() string { return `hint` }

// Face shows Hint on row 5.
func (hintProvider) Face(ctx *buttons.Context) (buttons.Face, bool) {
	if hintPlace(ctx) != hintOnRow5 {
		return buttons.Face{}, false
	}
	it := hintButton()
	return buttons.Face{Label: it.Label, Aria: it.Aria, Key: `hint`}, true
}

// Line runs hint while it is still on row 5.
func (hintProvider) Line(ctx *buttons.Context, long bool) (string, bool) {
	if long || hintPlace(ctx) != hintOnRow5 {
		return ``, false
	}
	return `hint`, true
}

// Level opens nothing.
func (hintProvider) Level(*buttons.Context, buttons.Descriptor) (buttons.LevelFace, bool) {
	return buttons.LevelFace{}, false
}
