package follow

import (
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// StepPack steps alpha's packmates in room through exitName after it, and
// returns how many were sent. mobcommands.Wander calls it, the one trigger of
// kind pack (spec 1.3), right after it queues the alpha's own go: the alpha
// and its pack still stand in room. Which packmates may go is
// mobs.PackmateMayStep's answer; canStep is its price check. A mob that
// follows alpha by an earlier kind too is listed under that kind, and steps
// after the alpha's walk instead.
func StepPack(alpha *mobs.Mob, room *rooms.Room, exitName string, toRoomId int, canStep func(*mobs.Mob) bool) int {
	if alpha == nil || room == nil {
		return 0
	}
	leader := Who{MobInstanceId: alpha.InstanceId}
	sent := 0
	for _, f := range FollowersOf(leader, room) {
		if f.Kind != KindPack {
			continue
		}
		if _, busy := pending[f.Who]; busy {
			continue // one pending step per follower (spec 1.2)
		}
		if !mobs.PackmateMayStep(f.Who.Mob(), canStep) {
			continue
		}
		stepFollower(f, leader, &alpha.Character, room, step{
			round:    util.GetRoundCount(),
			leader:   leader,
			kind:     KindPack,
			exit:     exitName,
			fromRoom: room.RoomId,
			toRoom:   toRoomId,
		})
		if _, ok := pending[f.Who]; ok {
			sent++
		}
	}
	return sent
}
