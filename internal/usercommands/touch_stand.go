package usercommands

import (
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
)

// The touch deck's getting-up shortcut out of a fight (#779; plan 3e task
// 12, owner rulings E8 and Q1, decision M9; plan 3b-0b). While the player
// sleeps, Wake comes forward in the other-exits cell (buttons.CellStand);
// while they sit or lie on the floor awake, Stand does, always: the other
// exits wait until the player is up. forwardPosture, postureRow's
// getting-up entry, picks between them, and the cell's kind stays `stand`
// for both. It
// outranks Cancel's acting cell. While the position puts a cast at risk
// Stand wears the hazard edge Cast wears, so the two read as one cue (E8);
// Wake wears none. In a fight Stand is Flee's cell (plan 3c O15), and a
// sleeper in a fight is in the combat state, so no Wake shows there. Its
// fixed home is More > Recover's posture row (plan 3b-1b, `postureRow`).

// init registers the stand cell's provider.
func init() { buttons.Register(standProvider{}) }

// kindStand is the stand cell's shortcut kind (buttons.ShortcutKinds).
const kindStand = `stand`

// standProvider fills CellStand out of a fight: Wake or Stand.
type standProvider struct{}

// Slot is the stand cell.
func (standProvider) Slot() string { return buttons.CellStand }

// Kind is the stand shortcut kind, for Wake and Stand alike.
func (standProvider) Kind() string { return kindStand }

// posture is a move in Recover's posture row, and the stand cell's
// getting-up button when it is Wake or Stand: its face key (its shortcut
// id's content key), label, spoken label and line.
type posture struct {
	key, label, aria, line string
}

// postureWake is the stand cell's button while the player sleeps.
var postureWake = posture{key: `wake`, label: `Wake`, aria: `Wake up`, line: `wake`}

// postureStand is the stand cell's button while the player sits or lies down.
var postureStand = posture{key: kindStand, label: `Stand`, aria: `Stand up`, line: `stand`}

// postureRest and postureSleep are Recover's moves for a player at ease
// (plan 3b-1b). They never come forward into the stand cell.
var (
	postureRest  = posture{key: `rest`, label: `Rest`, aria: `Sit down and rest`, line: `rest`}
	postureSleep = posture{key: `sleep`, label: `Sleep`, aria: `Lie down and sleep`, line: `sleep`}
)

// postureRow is the one posture rule (spec 3b section 1.2, P10): the moves
// c's position offers now, in More > Recover's order. Asleep, Wake (the
// dispatcher wakes a sleeper on any command but sit and rest, so `wake` is
// the line the game tells a sleeper to type); sitting, Sleep then Stand (a
// free stand, actions.StandFromSitting); prone or supine alone, Stand;
// standing, Rest then Sleep (sleep from your feet sits you down first,
// actions.Sleep; owner 2026-12-14). A grapple offers none: stand refuses it
// and no command ends a hold a player is in (V33).
func postureRow(c *characters.Character) []posture {
	switch {
	case c == nil:
		return nil
	case c.HasConditionFlag(conditions.Sleeping):
		return []posture{postureWake}
	case c.IsSitting():
		return []posture{postureSleep, postureStand}
	case c.IsProne() || c.IsSupine():
		return []posture{postureStand}
	case c.IsStanding():
		return []posture{postureRest, postureSleep}
	}
	return nil
}

// forwardPosture is postureRow's getting-up entry, Wake or Stand, which the
// stand cell shows; ok false when the position offers none. In a fight the
// Flee cell's Stand is fleeProvider's (plan 3c O15), not this.
func forwardPosture(c *characters.Character) (posture, bool) {
	for _, p := range postureRow(c) {
		if p == postureWake || p == postureStand {
			return p, true
		}
	}
	return posture{}, false
}

// Face is the getting-up move out of a fight (forwardPosture): Wake while
// asleep, Stand while seated or down, Stand with the hazard edge while a
// cast is at risk; it reads the conditions and two position fields on a
// free round (guard 9).
func (standProvider) Face(ctx *buttons.Context) (buttons.Face, bool) {
	if ctx == nil || ctx.User == nil || fighting(ctx) {
		return buttons.Face{}, false
	}
	p, ok := forwardPosture(ctx.User.Character)
	if !ok {
		return buttons.Face{}, false
	}
	f := buttons.Face{Label: p.label, Aria: p.aria, Key: p.key}
	if p == postureStand {
		f.Warn = warnIfAtRisk(ctx.User.Character)
	}
	return f, true
}

// Line is the getting-up move's line while there still is one.
func (standProvider) Line(ctx *buttons.Context, _ bool) (string, bool) {
	if ctx == nil || ctx.User == nil {
		return ``, false
	}
	p, ok := forwardPosture(ctx.User.Character)
	if !ok {
		return ``, false
	}
	return p.line, true
}

// Level opens nothing.
func (standProvider) Level(*buttons.Context, buttons.Descriptor) (buttons.LevelFace, bool) {
	return buttons.LevelFace{}, false
}
