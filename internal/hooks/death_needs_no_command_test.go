package hooks

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/life"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// O23 (owner, 2026-12-04) removes the player command suicide. Death at zero
// health never ran through it: the combat sweep calls Die directly once
// shouldSweepReap holds, and a queued CharacterDied reaches Die through
// RouteAttributedDeath. These pin both paths end with the player Alive at
// home with a death recorded, so deleting the command cannot touch death.

const deathHomeRoom = 5209 // characters.HomeLocations["default"]

// deadPlayer is a player at zero health, alive, in room 1, with the death
// cleanup and respawn teleport observers wired, and room 1 and their home
// room seeded.
func deadPlayer(t *testing.T, userId int) *users.UserRecord {
	t.Helper()
	if got := characters.HomeLocations["default"]; got != deathHomeRoom {
		t.Fatalf("fixture: the default home is room %d, not %d", got, deathHomeRoom)
	}
	here := &rooms.Room{RoomId: 1, Zone: "TestZone", Title: "Here", Exits: map[string]exit.RoomExit{}, Biome: "default"}
	home := &rooms.Room{RoomId: deathHomeRoom, Zone: "TestZone", Title: "Home", Exits: map[string]exit.RoomExit{}, Biome: "default"}
	t.Cleanup(rooms.SeedRoomsForTest(map[int]*rooms.Room{1: here, deathHomeRoom: home},
		map[string]*rooms.ZoneConfig{"TestZone": {Name: "TestZone", RoomId: 1,
			RoomIds: map[int]struct{}{1: {}, deathHomeRoom: {}}}}))

	u := users.NewTestUser(userId, "dyingplayer", "Dyingplayer", uint64(userId)+5000)
	u.Character.Life = life.NewMachine()
	u.Character.HealthMax.Value = 100
	u.Character.Health = 0
	u.Character.RoomId = 1
	u.Character.DeathQueued = false
	here.AddPlayer(u.UserId)
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{u.UserId: u}))
	wirePlayerDeathCleanup(u.Character)
	wireRespawnTeleport(u.Character)
	t.Cleanup(func() { events.DrainAllQueuedEventsForTest() })
	return u
}

// requireRespawnedAtHome checks the death ran its whole course.
func requireRespawnedAtHome(t *testing.T, u *users.UserRecord, path string) {
	t.Helper()
	if !u.Character.IsAlive() {
		t.Fatalf("%s: the player is not Alive after the death (Life %v)", path, u.Character.Life.State())
	}
	if u.Character.RoomId != deathHomeRoom {
		t.Fatalf("%s: the player is in room %d, want their home %d (the respawn teleport ran)", path, u.Character.RoomId, deathHomeRoom)
	}
	if got := u.Character.KD.GetMobDeaths(); got != 1 {
		t.Fatalf("%s: %d deaths recorded, want 1", path, got)
	}
}

func TestDeath_AtZeroHealthNeedsNoCommand(t *testing.T) {
	t.Run("the combat sweep", func(t *testing.T) {
		u := deadPlayer(t, 6101)
		if !shouldSweepReap(u.Character) {
			t.Fatal("premise: the sweep reaps a player at zero health")
		}
		// As NewRound_DoCombat.go's backstop does.
		u.Character.Die(state.ActorRef{}, life.TriggerHealthZero)
		requireRespawnedAtHome(t, u, "the combat sweep")
	})

	t.Run("a queued CharacterDied", func(t *testing.T) {
		u := deadPlayer(t, 6102)
		u.Character.DeathQueued = true
		RouteAttributedDeath(events.CharacterDied{
			UserId:              u.UserId,
			KillerMobInstanceId: 4242,
			Trigger:             life.TriggerHealthZero,
		})
		requireRespawnedAtHome(t, u, "RouteAttributedDeath")
	})
}
