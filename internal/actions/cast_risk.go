package actions

import (
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/state/control"
	"github.com/GoMudEngine/GoMud/internal/state/position"
)

// CastAtRisk reports whether char's position would put a cast at risk this
// round: the value the casting round rolls against (PositionDisruptionDmgEquiv)
// is above zero. The touch deck's hazard stripes read it (owner 2026-12-05 E8).
func CastAtRisk(char *characters.Character) bool {
	if char == nil || char.Position == nil {
		return false
	}
	// Read exactly as processFoldRound reads them (internal/hooks).
	posState := char.Position.State()
	var ctrlState control.State
	if char.Control != nil {
		ctrlState = char.Control.State()
	}
	return position.PositionDisruptionDmgEquiv(posState, ctrlState) > 0
}
