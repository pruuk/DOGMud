package actions

import (
	"fmt"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// aimWord is what a player who makes out shapes aims at: `figure`, `2.figure`,
// `figure#2`. It is messaging.FigureWord, the word every line shows such a
// creature by ("Also here: a figure"), so the word the room shows is the word
// that targets (2026-10-17 pre-deploy playtest). No dogmud mob name uses it.
const aimWord = messaging.FigureWord

// aimWordAlias is the older aim word (#454), still accepted: the shapes-only
// lines say "You can only make out shapes here.", so a player may well type
// it. Every hint names aimWord.
const aimWordAlias = "shape"

// isAimWord reports whether word is one a shapes-only player aims with.
func isAimWord(word string) bool {
	return word == aimWord || word == aimWordAlias
}

// The refusals a player's sight gives a typed name (#454). Neither echoes the
// name, so a creature that is there and a name that matches nothing read the
// same.
const (
	// aimShapesLine opens the hint a player who makes out shapes only reads
	// when they typed a name.
	aimShapesLine = `You can only make out shapes here.`
	// aimHintWidth is the widest the hint's second line may be, in visible
	// columns (the 80-column rule, dogmud-player-copy).
	aimHintWidth = 80
)

// AimBySight judges a creature name a player typed against what the player
// makes out of room (#454, lifted from the cast's own rule, follow-up slice A):
//
//	clear sight:  every name, as typed
//	shapes only:  `figure`, `N.figure`, `figure#N` (or the same with the
//	              alias `shape`), or an id form (`@N`, `#N`); a typed name
//	              gets a hint naming verb
//	no sight:     nothing
//
// It returns the name to resolve, with a shape rewritten to "@<userId>" or
// "#<mobInstanceId>" (forms FindByName already resolves), and refusal: the
// line to tell the player, or "" when the name is admitted. verb is what the
// player types before the name, e.g. "kick" or "give torch"; the hint repeats
// it. An empty name is admitted at shapes (the caller decides what no name
// means) and refused with no sight.
//
// It does not return the sight it judged: a caller that also needs it calls
// messaging.ParticipantSight itself (a recorded choice, see context.md).
//
// Player actors only: a mob acts on shapes and needs no hint (D8). An id form
// is admitted at shapes because it is what a shape becomes, and what the
// game's own party auto-assist types (`attack #N`).
func AimBySight(viewer *characters.Character, selfUserId int, room *rooms.Room, name, verb string) (string, string) {
	if room == nil {
		return name, ``
	}
	return aimAtSight(viewer, selfUserId, room, messaging.ParticipantSight(viewer, room), name, verb)
}

// aimAtSight is AimBySight at a sight the caller already judged.
func aimAtSight(viewer *characters.Character, selfUserId int, room *rooms.Room, sight messaging.SightDecision, name, verb string) (string, string) {
	shape := aimShapeIndex(name)
	switch sight {
	case messaging.SightNone:
		if name == `` || aimNamesAShape(name) {
			return name, refusal.NothingToAimLine
		}
		return name, refusal.NotHereCreatureLine
	case messaging.SightShapes:
		if name == `` || aimIdForm(name) {
			return name, ``
		}
		if shape == 0 {
			return name, AimShapesHint(verb)
		}
	}

	if shape > 0 {
		figures := aimFigures(viewer, selfUserId, room)
		if shape > len(figures) {
			return name, refusal.NotHereCreatureLine
		}
		return figures[shape-1], ``
	}
	return name, ``
}

// AimShapesHint is the hint a player who makes out shapes only reads when
// they typed a name: two lines, the second naming verb with the aim word
// (the word the room shows) after it. A verb too long for the second line to
// fit 80 columns drops out of it.
func AimShapesHint(verb string) string {
	try := fmt.Sprintf(`Try <ansi fg="command">%s %s</ansi> or <ansi fg="command">%s 2.%s</ansi>.`, verb, aimWord, verb, aimWord)
	if verb == `` || len(fmt.Sprintf(`Try  %s or  2.%s.`, aimWord, aimWord))+2*len([]rune(verb)) > aimHintWidth {
		try = fmt.Sprintf(`Use <ansi fg="command">%s</ansi> or <ansi fg="command">2.%s</ansi> in place of a name.`, aimWord, aimWord)
	}
	return aimShapesLine + "\n" + try
}

// aimNamesAShape reports whether the player typed an aim word at all,
// including `all.figure`, which names no single figure. aimShapeIndex returns
// 0 for that, and without this the refusal would call it a typed name.
func aimNamesAShape(name string) bool {
	if name == `` {
		return false
	}
	word, _ := util.GetMatchNumber(name)
	return isAimWord(word)
}

// NamesAFigure reports whether name is the aim word in any of its forms
// (`figure`, `3.figure`, `shape#2`, `all.figure`): a name for a creature.
// look reads a missing one as refusal.NotHereCreatureLine (#609).
func NamesAFigure(name string) bool {
	return aimNamesAShape(name)
}

// aimShapeIndex is N for `figure`, `N.figure` or `figure#N` (or the alias),
// and 0 otherwise.
func aimShapeIndex(name string) int {
	if name == `` {
		return 0
	}
	word, n := util.GetMatchNumber(name)
	if !isAimWord(word) || n < 1 {
		return 0
	}
	return n
}

// aimIdForm reports whether name is "@<userId>" or "#<mobInstanceId>", the
// form a shape is rewritten to. FindByNameSeenBy still applies the viewer's
// Perceives to it, so it reaches exactly the figures a shape reaches.
func aimIdForm(name string) bool {
	_, _, ok := FigureRef(name)
	return ok
}

// aimFigures lists what the viewer makes out as shapes: the other players
// they perceive, in room order, then the mobs they perceive that stand in
// this room, in room order.
// Each is a name FindByName resolves: "@<userId>" or "#<mobInstanceId>".
func aimFigures(viewer *characters.Character, selfUserId int, room *rooms.Room) []string {
	figures := []string{}
	for _, uid := range room.GetPlayers() {
		if uid == selfUserId {
			continue
		}
		if u := users.GetByUserId(uid); u != nil && viewer.Perceives(u.Character) {
			figures = append(figures, fmt.Sprintf(`@%d`, uid))
		}
	}
	for _, mid := range room.GetMobs() {
		// A mob listed here whose own room is elsewhere is a stale listing:
		// look's roster never shows it, so no aim names it either (plan
		// 3a-2 decision B7).
		if m := mobs.GetInstance(mid); m != nil && m.Character.RoomId == room.RoomId && viewer.Perceives(&m.Character) {
			figures = append(figures, fmt.Sprintf(`#%d`, mid))
		}
	}
	return figures
}

// UserActorAtSight is the actor a player command that names a creature hands
// to its action (#454). At clear sight, or with no sight (where nothing
// resolves), it is &UserActor{User: user, Room: room}. A player who makes out
// shapes only aimed at a shape and never learned the name, so every line the
// action tells them anonymizes the identity tags it carries ("a figure"), as
// a room line already does for them.
func UserActorAtSight(user *users.UserRecord, room *rooms.Room) Actor {
	actor := &UserActor{User: user, Room: room}
	if room == nil || messaging.ParticipantSight(user.Character, room) != messaging.SightShapes {
		return actor
	}
	return &shapesUserActor{Actor: actor}
}

// shapesUserActor is a UserActor whose own lines name no one (see
// UserActorAtSight).
type shapesUserActor struct {
	Actor
}

func (a *shapesUserActor) SendText(cat messaging.Category, msg string) {
	a.Actor.SendText(cat, messaging.Anonymize(msg))
}
