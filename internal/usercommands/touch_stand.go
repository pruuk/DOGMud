package usercommands

import (
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
)

// The touch deck's Stand shortcut out of a fight (#779; plan 3e task 12,
// owner rulings E8 and Q1, decision M9). While the player sits or lies on
// the floor out of a fight, Stand comes forward in the other-exits cell
// (buttons.CellStand), always, as Wake does while asleep: the other exits
// wait until the player stands. It outranks Cancel's acting cell. While the
// position puts a cast at risk it wears the hazard edge Cast wears, so the
// two read as one cue (E8). In a fight Stand is Flee's cell (plan 3c O15).
// Its fixed home is More > Recover, which plan 3b builds (P24).

// init registers Stand.
func init() { buttons.Register(standProvider{}) }

// kindStand is the stand cell's shortcut kind (buttons.ShortcutKinds).
const kindStand = `stand`

// standProvider fills CellStand out of a fight.
type standProvider struct{}

// Slot is the stand cell.
func (standProvider) Slot() string { return buttons.CellStand }

// Kind is the stand shortcut kind.
func (standProvider) Kind() string { return kindStand }

// standsUp reports whether stand would get c up: c sits (a free stand,
// actions.StandFromSitting) or lies prone or supine alone (stand's own
// gate, stand.go). A grapple is not stood out of (stand refuses it, and no
// command ends a hold a player is in, V33).
func standsUp(c *characters.Character) bool {
	return c.IsSitting() || c.IsProne() || c.IsSupine()
}

// Face is Stand while the player is seated or down out of a fight, with the
// hazard edge while a cast is at risk; it reads two position fields on a
// free round (guard 9).
func (standProvider) Face(ctx *buttons.Context) (buttons.Face, bool) {
	if ctx == nil || ctx.User == nil || ctx.User.Character == nil || fighting(ctx) || !standsUp(ctx.User.Character) {
		return buttons.Face{}, false
	}
	return buttons.Face{Label: `Stand`, Aria: `Stand up`, Key: kindStand, Warn: warnIfAtRisk(ctx.User.Character)}, true
}

// Line stands while the player is still seated or down.
func (standProvider) Line(ctx *buttons.Context, _ bool) (string, bool) {
	if ctx == nil || ctx.User == nil || ctx.User.Character == nil || !standsUp(ctx.User.Character) {
		return ``, false
	}
	return `stand`, true
}

// Level opens nothing.
func (standProvider) Level(*buttons.Context, buttons.Descriptor) (buttons.LevelFace, bool) {
	return buttons.LevelFace{}, false
}
