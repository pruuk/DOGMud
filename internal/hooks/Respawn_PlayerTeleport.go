package hooks

import (
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/life"
	"github.com/GoMudEngine/GoMud/internal/targeting"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// wireRespawnTeleport subscribes to player Life Dead→Respawning
// transitions and teleports the player to their configured home /
// graveyard room. Mob actors are skipped (player-only observer).
// It is the only respawn teleport: Character.Die runs Dead→Respawning for
// every player death.
func wireRespawnTeleport(c *characters.Character) {
	c.Life.Inner().AfterTransition("respawn_teleport",
		func(from, to life.State, r state.TransitionReason) {
			if from != life.Dead || to != life.Respawning {
				return
			}
			// Only fire for player characters.
			if c.GetUserId() == 0 {
				return
			}
			u := users.GetByUserId(c.GetUserId())
			if u == nil {
				return
			}

			if dest := respawnRoom(c); rooms.MoveToRoom(u.UserId, dest) != nil {
				mudlog.Error("respawn_teleport", "userId", u.UserId, "room", dest, "msg", "could not move the respawned player home")
			}

			// Belt-and-suspenders: re-clear aggro after MoveToRoom in
			// case any code path reassigned aggro during the room
			// transition (e.g., mob combat round processed mid-move).
			targeting.Release(c, targeting.ReasonDisengage)
		})
}

// respawnRoom is where c wakes (O23): a route 1 player who dies inside their
// tutorial copy wakes in that copy's Proving; anyone else, and the tutorial
// key anywhere else, goes home (ResolveRespawnRoom falls back to 5209).
func respawnRoom(c *characters.Character) int {
	if c.GetSetting("home") == characters.TutorialHomeKey {
		if id, ok := rooms.CopyOfIn(characters.TutorialRespawnRoom, c.RoomId); ok {
			return id
		}
	}
	return c.ResolveRespawnRoom()
}

func init() {
	characters.OnCharacterCreated(wireRespawnTeleport)
}
