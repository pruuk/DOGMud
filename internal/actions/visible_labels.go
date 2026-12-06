package actions

import (
	"fmt"
	"strconv"
	"sync/atomic"

	"github.com/GoMudEngine/GoMud/internal/casing"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// figureLabel names a figure at shapes on a touch button (plan 3a-2
// decision B8).
const figureLabel = `Figure`

// VisibleLabelsCalls counts VisibleLabels calls. Test-only: nothing in the
// game reads it; the touch deck's guards read it to hold that the per-round
// top build makes no labels (#779 plan 3d).
var VisibleLabelsCalls atomic.Int64

// VisibleLabels names each thing in v the way the touch deck labels it
// (spec 3, D19), by ref: a creature at clear sight by its name title-cased
// as look renders it (casing.Title), with look's
// " #N" when another perceived creature here shares it
// (rooms.Room.PerceivedMobOrdinals); a corpse with " #N" by serial order
// when another listed corpse shares its name; a figure at shapes as
// "Figure", numbered in aimFigures' order when there are several; anything
// else by its Name. It is built only when a level is built, never in the
// per-round top build (guard 9).
func VisibleLabels(viewer *users.UserRecord, room *rooms.Room, v Visible) map[string]string {
	VisibleLabelsCalls.Add(1)
	out := make(map[string]string, len(v.Things))
	if viewer == nil || viewer.Character == nil || room == nil {
		return out
	}
	ordinals := room.PerceivedMobOrdinals(viewer.Character)
	figures, corpseNames := 0, map[string]int{}
	for _, th := range v.Things {
		switch {
		case th.Shape():
			figures++
		case th.Kind == VisibleCorpse:
			corpseNames[th.Name]++
		}
	}
	figure, corpseSeen := 0, map[string]int{}
	for _, th := range v.Things {
		label := th.Name
		switch {
		case th.Shape():
			figure++
			label = figureLabel
			if figures > 1 {
				label = fmt.Sprintf(`%s #%d`, figureLabel, figure)
			}
		case th.Kind == VisibleCreature:
			// look's own form: FormattedName.String title-cases a mob name.
			label = casing.Title(th.Name)
			if id, _, ok := FigureRef(th.Ref); ok && ordinals[id] > 0 {
				label = fmt.Sprintf(`%s #%d`, label, ordinals[id])
			}
		case th.Kind == VisibleCorpse && corpseNames[th.Name] > 1:
			corpseSeen[th.Name]++
			label = fmt.Sprintf(`%s #%d`, th.Name, corpseSeen[th.Name])
		}
		out[th.Ref] = label
	}
	return out
}

// isFigure reports whether th is one of aimFigures' figures: a player or a
// creature.
func isFigure(th VisibleThing) bool {
	return th.Kind == VisibleCreature || th.Kind == VisiblePlayer
}

// Shape reports whether th is a figure made out only as a shape, which
// VisibleLabels names "Figure" in one numbering for players and creatures
// alike (plan 3a-2 decision B40).
func (th VisibleThing) Shape() bool {
	return isFigure(th) && th.Sight != messaging.SightFull
}

// FigureRef reads one of aimFigures' refs, "#<mob instance id>" or
// "@<user id>" (player true): the one parse of a figure's ref, read by
// aimIdForm, figureThing, VisibleLabels and the touch deck's provider (plan
// 3a-2, review M8). ok is false for anything else, a zero id included.
func FigureRef(ref string) (id int, player bool, ok bool) {
	if len(ref) < 2 || (ref[0] != '#' && ref[0] != '@') {
		return 0, false, false
	}
	n, err := strconv.Atoi(ref[1:])
	if err != nil || n <= 0 {
		return 0, false, false
	}
	return n, ref[0] == '@', true
}
