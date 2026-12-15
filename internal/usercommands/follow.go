package usercommands

import (
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/follow"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// Follow is the player's `follow` command. Its body lives with the follow
// engine (internal/follow), as shadow's lives in actions.
func Follow(rest string, user *users.UserRecord, room *rooms.Room, flags events.EventFlag) (bool, error) {
	return follow.FollowUser(rest, user, room, flags)
}
