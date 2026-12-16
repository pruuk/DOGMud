package actions

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// PlayerMoveBlock is the one silent test of whether a player could take a
// step (follow unification F1b, Task 1). Each row is a fresh player standing
// in a room with an exit to a second room; the order of the refusals is Go's.
func TestPlayerMoveBlock(t *testing.T) {
	seedFleeConditions(t)
	seedMoveBiomes(t)

	here := &rooms.Room{RoomId: fleeParityRoomId, Exits: map[string]exit.RoomExit{
		"north": {RoomId: fleeParityNorthId},
	}}
	// A cliff, so one step costs at least one whole stamina point: on a road
	// under the test binary's defaults the first step is a fraction, which
	// the carry banks, so a player at 0 stamina could still take it.
	north := &rooms.Room{RoomId: fleeParityNorthId, Biome: moveCliffBiome}

	exhaust := func(t *testing.T, u *users.UserRecord) {
		u.Character.Stamina = 0
	}

	cases := []struct {
		name  string
		setup func(t *testing.T, u *users.UserRecord)
		dest  *rooms.Room
		want  MoveBlock
	}{
		{"nothing wrong", nil, north, MoveFree},
		{"in a fight", func(t *testing.T, u *users.UserRecord) { engageForFlee(t, u.Character) }, north, MoveBlockedFighting},
		{"quest-sequence lock", func(t *testing.T, u *users.UserRecord) {
			u.SetTempData("questSequenceLock", "Hold.")
		}, north, MoveBlockedQuestLock},
		{"empty quest lock is no lock", func(t *testing.T, u *users.UserRecord) {
			u.SetTempData("questSequenceLock", "")
		}, north, MoveFree},
		{"no-movement condition", func(t *testing.T, u *users.UserRecord) {
			addFleeCond(fleeRootCondId)(t, u.Character)
		}, north, MoveBlockedNoMovement},
		{"dead", func(t *testing.T, u *users.UserRecord) { u.Character.Health = 0 }, north, MoveBlockedDead},
		{"dead with no exit found", func(t *testing.T, u *users.UserRecord) { u.Character.Health = 0 }, nil, MoveFree},
		{"exhausted", exhaust, north, MoveBlockedExhausted},
		{"exhausted with no exit found", exhaust, nil, MoveFree},
		{"fighting and exhausted", func(t *testing.T, u *users.UserRecord) {
			exhaust(t, u)
			engageForFlee(t, u.Character)
		}, north, MoveBlockedFighting},
		{"dead and exhausted", func(t *testing.T, u *users.UserRecord) {
			exhaust(t, u)
			u.Character.Health = 0
		}, north, MoveBlockedDead},
		{"quest lock and no-movement condition", func(t *testing.T, u *users.UserRecord) {
			u.SetTempData("questSequenceLock", "Hold.")
			addFleeCond(fleeRootCondId)(t, u.Character)
		}, north, MoveBlockedQuestLock},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := newFleeParityChar()
			c.Health = 100
			u := &users.UserRecord{UserId: fleeParityUserId, Character: c}
			if tc.setup != nil {
				tc.setup(t, u)
			}
			require.Equal(t, tc.want, PlayerMoveBlock(u, tc.dest))
		})
	}

	t.Run("quest lock text", func(t *testing.T) {
		u := &users.UserRecord{UserId: fleeParityUserId, Character: newFleeParityChar()}
		require.Equal(t, ``, PlayerMoveBlockText(u))
		u.SetTempData("questSequenceLock", "Hold.")
		require.Equal(t, "Hold.", PlayerMoveBlockText(u))
	})

	// The quote is the price ChargeMove charges: a player the predicate lets
	// through is one ChargeMove pays for, and one it refuses ChargeMove refuses.
	t.Run("quote agrees with the charge", func(t *testing.T) {
		sawRefused, sawPaid := false, false
		for stamina := 0; stamina <= 5; stamina++ {
			c := newFleeParityChar()
			c.Health = 100
			c.Stamina = stamina
			u := &users.UserRecord{UserId: fleeParityUserId, Character: c}
			blocked := PlayerMoveBlock(u, north) == MoveBlockedExhausted
			charged := ChargeMove(NewUserActorInRoom(u, here), north)
			require.Equal(t, blocked, !charged.OK(), "stamina %d", stamina)
			sawRefused = sawRefused || blocked
			sawPaid = sawPaid || !blocked
		}
		// The sweep crosses the threshold, so the agreement is tested on both
		// sides of it, not only where both always say yes.
		require.True(t, sawRefused && sawPaid, "the stamina sweep must cover a refusal and a paid step")
	})
}

// MobMoveBlock is mob go's own silent can-walk test (follow unification F2a,
// Task 2). Fighting is not a mob refusal: a companion walks out of a fight.
func TestMobMoveBlock(t *testing.T) {
	seedFleeConditions(t)
	seedMoveBiomes(t)

	here := &rooms.Room{RoomId: fleeParityRoomId, Exits: map[string]exit.RoomExit{
		"north": {RoomId: fleeParityNorthId},
	}}
	// A cliff, so one step costs at least one whole stamina point.
	north := &rooms.Room{RoomId: fleeParityNorthId, Biome: moveCliffBiome}

	newMob := func() *mobs.Mob {
		m := newAggroAttackerMob(9821)
		m.Character = *newFleeParityChar()
		m.Character.Health = 100
		return m
	}
	exhaust := func(t *testing.T, m *mobs.Mob) { m.Character.Stamina = 0 }

	cases := []struct {
		name  string
		setup func(t *testing.T, m *mobs.Mob)
		dest  *rooms.Room
		want  MoveBlock
	}{
		{"nothing wrong", nil, north, MoveFree},
		{"no-movement condition", func(t *testing.T, m *mobs.Mob) {
			addFleeCond(fleeRootCondId)(t, &m.Character)
		}, north, MoveBlockedNoMovement},
		{"no-movement condition with no exit found", func(t *testing.T, m *mobs.Mob) {
			addFleeCond(fleeRootCondId)(t, &m.Character)
		}, nil, MoveBlockedNoMovement},
		{"exhausted", exhaust, north, MoveBlockedExhausted},
		{"exhausted with no exit found", exhaust, nil, MoveFree},
		{"rooted and exhausted", func(t *testing.T, m *mobs.Mob) {
			exhaust(t, m)
			addFleeCond(fleeRootCondId)(t, &m.Character)
		}, north, MoveBlockedNoMovement},
		{"in a fight, nothing else wrong", func(t *testing.T, m *mobs.Mob) {
			engageForFlee(t, &m.Character)
		}, north, MoveFree},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := newMob()
			if tc.setup != nil {
				tc.setup(t, m)
			}
			require.Equal(t, tc.want, MobMoveBlock(m, tc.dest))
		})
	}

	// The quote is the price ChargeMove charges.
	t.Run("quote agrees with the charge", func(t *testing.T) {
		sawRefused, sawPaid := false, false
		for stamina := 0; stamina <= 5; stamina++ {
			m := newMob()
			m.Character.Stamina = stamina
			blocked := MobMoveBlock(m, north) == MoveBlockedExhausted
			charged := ChargeMove(NewMobActorInRoom(m, here), north)
			require.Equal(t, blocked, !charged.OK(), "stamina %d", stamina)
			sawRefused = sawRefused || blocked
			sawPaid = sawPaid || !blocked
		}
		require.True(t, sawRefused && sawPaid, "the stamina sweep must cover a refusal and a paid step")
	})
}
