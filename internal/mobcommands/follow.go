package mobcommands

import (
	"github.com/GoMudEngine/GoMud/internal/follow"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
)

// Follow is the mob `follow` command; its body lives with the follow engine.
func Follow(rest string, mob *mobs.Mob, room *rooms.Room) (bool, error) {
	return follow.FollowMob(rest, mob, room)
}
