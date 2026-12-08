package actions

import (
	"strings"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/keywords"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state/perception"
)

// LookKind is what a look resolved to.
type LookKind int

const (
	LookBlind          LookKind = iota // the looker is blinded and sees nothing anywhere
	LookTooDark                        // the room is too dark for the looker's eyes
	LookRoom                           // no target: the room itself
	LookCreature                       // a creature the looker perceives, at clear sight
	LookExit                           // an exit the looker can see through
	LookExitTooDark                    // an exit, but too dark to see through it
	LookExitLocked                     // an exit that is locked, or a room_gate refuses this player (LookResolution.ExitGated)
	LookExitShapes                     // an exit too dark to see through, whose occupants heat shows as shapes (lighting plan 6)
	LookOther                          // anything else: each wrapper's own objects, in its own order
	LookOwnGearByTouch                 // sees nothing, but names an item it wears or carries: known by touch (#218)
	LookFigure                         // a player at shapes names a figure by the aim word (`look figure`, `look 2.shape`)
)

// NoSightLine words the refusal of a looker who sees nothing here, for look,
// scan and search alike. A looker in the dark is told that light, or other
// eyes, would help; a blinded one is not, since light would not (#364).
// refused is false for every kind that sees something.
func NoSightLine(kind LookKind) (line string, refused bool) {
	switch kind {
	case LookBlind:
		return `You can't see anything!`, true
	case LookTooDark:
		return `It is too dark to see. You need light, or eyes that do not need it.`, true
	}
	return ``, false
}

// LookResolution carries every sight rule of both looks (slice 5a).
type LookResolution struct {
	Kind  LookKind
	Sight messaging.SightDecision
	// NamesCreatures is Sight == SightFull: only then is a creature or a pet
	// named, so a shapes-only looker cannot confirm who is standing there.
	NamesCreatures bool
	Target         Actor // LookCreature, LookFigure (never named to the looker for LookFigure)
	// TargetSight is what a player Target makes out of the room (LookFigure
	// only), so the wrapper names the looker to them at their sight.
	TargetSight messaging.SightDecision
	LookAt      string // the target, after a direction alias resolved to an exit
	ExitName    string // the LookExit kinds
	ExitRoomId  int    // LookExit, LookExitShapes, LookExitLocked
	// ExitGated: a LookExitLocked whose stop is a room_gate on this player, not
	// a lock. The player wrapper reads the gate's own line for it.
	ExitGated bool
	// PetUserId is the owner of a pet the looker may name here (clear sight
	// only), 0 otherwise. It is not a kind because the player resolves the
	// pet AFTER carried items and room nouns; each wrapper reads it at its
	// own pet step.
	PetUserId int
	// TouchItem is the worn or carried item a looker who sees nothing found
	// by touch (LookOwnGearByTouch).
	TouchItem items.Item
}

// ResolveLook is the shared look resolution for players and mobs. Order is
// the player's: sight, no target, a figure by the aim word for a player at
// shapes (LookFigure), creature (resolved with the looker as
// viewer, so a creature it does not perceive cannot be named), then a sealed
// crate or a known container defers to the wrapper (LookOther) before any
// exit does, then the exit (with direction aliases), through-sight, lock.
// It has no side effects.
func ResolveLook(actor Actor, lookAt string) LookResolution {
	char := actor.GetCharacter()
	room := actor.GetRoom()
	res := LookResolution{Sight: messaging.ParticipantSight(char, room), LookAt: lookAt}
	res.NamesCreatures = res.Sight == messaging.SightFull

	if res.Sight == messaging.SightNone {
		// Your own gear needs no light: a looker who sees nothing still
		// knows by touch what it wears or carries (#218). Only the item, by
		// name: its description is what sight reads.
		if lookAt != `` {
			if item, _, found := char.FindItem(lookAt); found {
				res.Kind, res.TouchItem = LookOwnGearByTouch, item
				return res
			}
		}
		// The cause, told apart by the same Perception check that
		// ParticipantSight answers SightNone on first: light helps a looker
		// in the dark and does nothing for a blinded one (#364).
		res.Kind = LookTooDark
		if char.Perception != nil && char.Perception.State() == perception.Blinded {
			res.Kind = LookBlind
		}
		return res
	}
	if lookAt == `` {
		res.Kind = LookRoom
		return res
	}

	// A player who makes out shapes looks at a figure by the word the room
	// shows it by, as they aim at one (AimBySight's figures, owner ruling
	// 2026-10-17). It is resolved for no name: the wrapper words what shapes
	// show. A count past the last figure falls through, to the wrapper's
	// refusal.NotHereCreatureLine (#609).
	if res.Sight == messaging.SightShapes && actor.IsPlayer() {
		if n := aimShapeIndex(lookAt); n > 0 {
			if figures := aimFigures(char, actor.GetUserId(), room); n <= len(figures) {
				if target, err := ResolveTargetActor(room, figures[n-1], ResolveTargetOptions{Viewer: char}); err == nil {
					res.Kind, res.Target = LookFigure, target
					if target.IsPlayer() {
						res.TargetSight = messaging.ParticipantSight(target.GetCharacter(), room)
					}
					return res
				}
			}
		}
	}

	if res.NamesCreatures {
		// Someone else first (#606): ResolveTargetActor prefers players over
		// mobs, so a looker whose name shares a word with a mob in the room
		// matched themselves ahead of it. Excluded the way consider and the
		// melee target excludes the actor; the looker is the fallback, so
		// looking at yourself by name still works.
		target, err := ResolveTargetActor(room, lookAt, ResolveTargetOptions{ExcludeUserId: actor.GetUserId(), Viewer: char})
		if err != nil && actor.GetUserId() > 0 {
			target, err = ResolveTargetActor(room, lookAt, ResolveTargetOptions{Viewer: char})
		}
		// A creature or player matched only by part of its name gives way to
		// a room noun named in full (owner 2026-12-07, "Same rule as items";
		// 3n): "look bar" is the bar, not Neva the barmaid. The noun is
		// reached later in each look's chain; a name typed exactly still wins.
		if err == nil && !lookNounBeatsCreature(char, room, target, lookAt) {
			res.Kind, res.Target = LookCreature, target
			return res
		}
		res.PetUserId = room.FindByPetName(lookAt)
		if res.PetUserId == 0 && lookAt == `pet` && actor.IsPlayer() && char.Pet.Exists() {
			res.PetUserId = actor.GetUserId()
		}
	}

	if lookNamesAnObject(actor, lookAt) {
		res.Kind = LookOther
		return res
	}

	exitName, exitRoomId := room.FindKnownExitByName(char, lookAt)
	if exitName == `` {
		if alias := keywords.TryDirectionAlias(lookAt); alias != lookAt {
			if exitName, exitRoomId = room.FindKnownExitByName(char, alias); exitName != `` {
				res.LookAt = alias
			}
		}
	}
	if exitName == `` {
		res.Kind = LookOther
		return res
	}
	res.ExitName, res.ExitRoomId = exitName, exitRoomId

	// Seeing THROUGH an exit needs more light than seeing the room you are
	// standing in (messaging.SeesThroughExit). When the light refuses, heat
	// may still show the next room's occupants as shapes (lighting plan 6,
	// owner ruling O6), through an exit that is not locked.
	if !messaging.SeesThroughExit(char, room) {
		res.Kind = LookExitTooDark
		if next := rooms.LoadRoom(exitRoomId); next != nil && messaging.SensesHeatThroughExit(char, room, next) {
			if info, _ := room.GetExitInfo(exitName); info.Lock.IsLocked() {
				res.Kind = LookExitLocked
			} else if exitQuestGated(actor, room, exitRoomId) {
				res.Kind, res.ExitGated = LookExitLocked, true
			} else {
				res.Kind = LookExitShapes
			}
		}
		return res
	}
	if info, _ := room.GetExitInfo(exitName); info.Lock.IsLocked() {
		res.Kind = LookExitLocked
		return res
	}
	if exitQuestGated(actor, room, exitRoomId) {
		res.Kind, res.ExitGated = LookExitLocked, true
		return res
	}
	res.Kind = LookExit
	return res
}

// exitQuestGated reports whether a room_gate would refuse this player the step
// through an exit, so a look, a scan or a shot stops there as at a locked door.
// It runs no action. A mob's `go` passes a gate, so it sees and shoots through
// one.
func exitQuestGated(actor Actor, room *rooms.Room, destRoomId int) bool {
	ua, ok := actor.(*UserActor)
	return ok && ua.User != nil && questGateBlocksRoomId(ua.User, room.RoomId, destRoomId)
}

// ShotExitClosed reports whether a shot through this exit stops at it: a locked
// exit, or one a room_gate closes to this shooter. ExecuteFire refuses such a
// shot, and the fire command's pre-fire guards resolve no one behind it, so
// neither answers for who stands there.
func ShotExitClosed(actor Actor, room *rooms.Room, exitName string, destRoomId int) bool {
	info, _ := room.GetExitInfo(exitName)
	return info.Lock.IsLocked() || exitQuestGated(actor, room, destRoomId)
}

// lookNounBeatsCreature reports whether a room noun (or a hidden noun char
// has found) named in full takes lookAt from target, a creature or player
// lookAt did not name exactly (rooms.NamedExactly).
func lookNounBeatsCreature(char *characters.Character, room *rooms.Room, target Actor, lookAt string) bool {
	if rooms.NamedExactly(target.GetName(), lookAt) {
		return false
	}
	_, _, _, named := room.NounNamedInFull(char, lookAt)
	return named
}

// lookNamesAnObject reports a sealed crate or a room container the looker
// knows of: the player resolves those between the creature and the exit.
func lookNamesAnObject(actor Actor, lookAt string) bool {
	room := actor.GetRoom()
	if room.MatchesSealedCrate(strings.ToLower(lookAt)) {
		return true
	}
	return room.FindVisibleContainerByName(actor.GetCharacter(), lookAt) != ``
}
