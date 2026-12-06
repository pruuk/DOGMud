package actions

import (
	"maps"
	"slices"
	"sync/atomic"

	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// VisibleKind is what a VisibleThing is.
type VisibleKind string

const (
	// VisiblePlayer is another player.
	VisiblePlayer VisibleKind = `player`
	// VisibleCreature is a mob.
	VisibleCreature VisibleKind = `creature`
	// VisibleItem is an item on the floor.
	VisibleItem VisibleKind = `item`
	// VisibleCorpse is a corpse.
	VisibleCorpse VisibleKind = `corpse`
	// VisibleContainer is a container.
	VisibleContainer VisibleKind = `container`
)

// VisibleThing is one thing a viewer can see in a room (touch arc spec 3,
// D18).
type VisibleThing struct {
	Kind VisibleKind
	// Ref names it the way a typed line can (D17): "@<userId>",
	// "#<mobInstanceId>", an item's "!<ItemId>:<uuid>", a corpse's
	// "corpse!<serial>", a container's name.
	Ref string
	// Name is what the viewer reads: the name at clear sight; below it a
	// player or creature is messaging.UnseenNoun and a corpse its hidden name.
	Name string
	// Sight is how well the viewer makes it out: messaging.SightFull (named)
	// or messaging.SightShapes (a shape). Only a player, a creature or a
	// corpse can be a shape. Floor items and containers are always
	// SightFull, because look names them whenever the room is not dark.
	Sight messaging.SightDecision
}

// Visible is everything VisibleHere found, in room order: players, then
// creatures (aimFigures' order), then floor items, corpses and containers.
type Visible struct {
	Sight  messaging.SightDecision
	Things []VisibleThing
}

// Find returns the thing ref names, and whether it is here.
func (v Visible) Find(ref string) (VisibleThing, bool) {
	for _, th := range v.Things {
		if th.Ref == ref {
			return th, true
		}
	}
	return VisibleThing{}, false
}

// Sees reports whether ref is here and made out at least as well as need:
// messaging.SightFull asks for a named thing (Talk), messaging.SightShapes
// takes a shape (Consider). SightDecision runs best to worst.
func (v Visible) Sees(ref string, need messaging.SightDecision) bool {
	th, ok := v.Find(ref)
	return ok && th.Sight <= need
}

// VisibleHereCalls counts VisibleHere calls. Test-only: nothing in the game
// reads it; the touch deck's guards read it to pin how many scans of the
// room one top build makes (#779 plan 3d).
var VisibleHereCalls atomic.Int64

// VisibleHere lists what viewer can see in room (D18), from the two rules
// that already decide it and a copy of neither: the light rule look reads
// (messaging.ParticipantSight; the dark shows nothing) and aimFigures' hiding
// rule (Character.Perceives) for players and creatures, with look's own
// ground rules for the rest: floor items that are valid and not fixtures,
// containers the viewer can see (Room.ContainerVisibleTo), and corpses that
// look lists (Corpse.Listed), named as Corpse.NameAt names them. A nil viewer or room
// sees nothing.
func VisibleHere(viewer *users.UserRecord, room *rooms.Room) Visible {
	VisibleHereCalls.Add(1)
	if viewer == nil || viewer.Character == nil || room == nil {
		return Visible{Sight: messaging.SightNone, Things: []VisibleThing{}}
	}
	sight := messaging.ParticipantSight(viewer.Character, room)
	v := Visible{Sight: sight, Things: []VisibleThing{}}
	if sight == messaging.SightNone {
		return v
	}
	for _, ref := range aimFigures(viewer.Character, viewer.UserId, room) {
		v.Things = append(v.Things, figureThing(ref, sight))
	}
	for i := range room.Items {
		it := &room.Items[i]
		if !it.IsValid() || it.IsFixture() {
			continue
		}
		v.Things = append(v.Things, VisibleThing{Kind: VisibleItem, Ref: it.ShorthandId(), Name: it.DisplayNameFor(viewer.UserId), Sight: messaging.SightFull})
	}
	for i := range room.Corpses {
		c := &room.Corpses[i] // no copy: a Corpse holds a whole Character
		if !c.Listed() {
			continue
		}
		v.Things = append(v.Things, VisibleThing{Kind: VisibleCorpse, Ref: c.ShorthandId(), Name: c.NameAt(sight), Sight: sight})
	}
	for _, name := range slices.Sorted(maps.Keys(room.Containers)) {
		if !room.ContainerVisibleTo(viewer.Character, name) {
			continue
		}
		v.Things = append(v.Things, VisibleThing{Kind: VisibleContainer, Ref: name, Name: name, Sight: messaging.SightFull})
	}
	return v
}

// figureThing is one of aimFigures' refs as a VisibleThing: named at clear
// sight, a figure below it.
func figureThing(ref string, sight messaging.SightDecision) VisibleThing {
	th := VisibleThing{Ref: ref, Sight: sight, Name: messaging.UnseenNoun(sight)}
	id, player, _ := FigureRef(ref)
	if player {
		th.Kind = VisiblePlayer
		if u := users.GetByUserId(id); u != nil && sight == messaging.SightFull {
			th.Name = u.Character.Name
		}
		return th
	}
	th.Kind = VisibleCreature
	if m := mobs.GetInstance(id); m != nil && sight == messaging.SightFull {
		th.Name = m.Character.Name
	}
	return th
}
