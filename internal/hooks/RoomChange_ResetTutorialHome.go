package hooks

import (
	"slices"
	"strconv"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// ResetTutorialHomeOnLeave puts a route 1 player's home back to the default
// (the Mending Hut) once they leave their tutorial copy (plan 3c O23): Dewey's
// send-off, The Landing's rescue and the tutorial command all move them out
// of it. It clears only the tutorial key, so a home the player chose with
// sethome during the tutorial is kept, and it says nothing.
//
// It must run before CleanupEphemeralRooms, which forgets a freed copy's
// rooms (rooms.GetOriginalRoom then answers 0 for them).
func ResetTutorialHomeOnLeave(e events.Event) events.ListenerReturn {
	evt, ok := e.(events.RoomChange)
	if !ok || evt.UserId == 0 {
		return events.Continue
	}
	if !rooms.IsEphemeralRoomId(evt.FromRoomId) || rooms.SameEphemeralCopy(evt.FromRoomId, evt.ToRoomId) {
		return events.Continue
	}
	user := users.GetByUserId(evt.UserId)
	if user == nil || user.Character == nil || user.Character.GetSetting("home") != characters.TutorialHomeKey {
		return events.Continue
	}
	if !isTutorialRoom(rooms.GetOriginalRoom(evt.FromRoomId)) {
		return events.Continue
	}
	user.Character.SetSetting("home", "")
	return events.Continue
}

// isTutorialRoom reports whether roomId is one of the TutorialRooms.
func isTutorialRoom(roomId int) bool {
	return slices.Contains([]string(configs.GetSpecialRoomsConfig().TutorialRooms), strconv.Itoa(roomId))
}
