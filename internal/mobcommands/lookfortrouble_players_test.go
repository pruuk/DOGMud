package mobcommands

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/factions"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/species"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

const (
	troubleMobInstance = 311
	troubleUserId      = 31
	troubleRoomId      = 9311
	troubleGraceId     = 9711 // a test condition carrying NoAggroTarget
	troubleFaction     = "test_wardens"

	troubleRivalInstance = 312
	troubleRivalGroup    = "rivals"
)

// troubleWithOnePlayer runs LookForTrouble for one fresh mob (species Human)
// in a room holding one player (species Elf) and no other mob, and returns
// the lines it queued for the mob. With one candidate the pick is not
// random. mobSetup and userSetup shape the case; the faction, the grace
// condition and both species are registered before either runs.
func troubleWithOnePlayer(t *testing.T, mobSetup func(*mobs.Mob), userSetup func(*users.UserRecord)) []string {
	t.Helper()
	// Registered before t.Setenv, so it runs after the environment is put
	// back: the registry reloads from wherever it loaded before.
	t.Cleanup(func() {
		_ = factions.LoadAllDefinitions()
		factions.ClearCache()
	})
	dir := t.TempDir()
	t.Setenv("DOGMUD_FACTIONS_DIR_OVERRIDE", dir)
	t.Setenv("DOGMUD_FACTIONS_REP_DIR_OVERRIDE", t.TempDir())
	require.NoError(t, os.WriteFile(filepath.Join(dir, troubleFaction+".yaml"), []byte(
		"faction_id: "+troubleFaction+"\ndisplay_name: \"Wardens\"\ndescription: \"x\"\ndefault_rep: 0\nallies: []\nenemies: []\n"), 0644))
	require.NoError(t, factions.LoadAllDefinitions())
	factions.ClearCache()

	t.Cleanup(species.SeedSpeciesForTest(map[int]*species.Species{
		1: {SpeciesId: 1, Name: "Human"},
		2: {SpeciesId: 2, Name: "Elf"},
	}))
	// A TriggerCount of 0 would add the record already expired (TriggersLeft
	// 0), which HasFlag skips, so the grace would never hold.
	t.Cleanup(conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		troubleGraceId: {ConditionId: troubleGraceId, Name: "Test Grace", TriggerCount: 10,
			Flags: []conditions.Flag{conditions.NoAggroTarget}},
	}))

	mob := &mobs.Mob{
		MobId:      9311,
		InstanceId: troubleMobInstance,
		HomeRoomId: troubleRoomId,
		Character: characters.Character{
			Name:       "Ridge Wolf",
			RoomId:     troubleRoomId,
			Health:     100,
			Conditions: conditions.New(),
			Cooldowns:  map[string]int{},
			SpeciesId:  1,
		},
	}
	mob.Character.HealthMax.Value = 100
	if mobSetup != nil {
		mobSetup(mob)
	}
	mobs.SetInstanceForTest(troubleMobInstance, mob)
	t.Cleanup(func() { mobs.SetInstanceForTest(troubleMobInstance, nil) })

	u := users.NewTestUser(troubleUserId, "trouble", "Troublemaker", 0)
	u.Character.RoomId = troubleRoomId
	u.Character.SpeciesId = 2
	if userSetup != nil {
		userSetup(u)
	}
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{troubleUserId: u}))

	// A rival mob (group troubleRivalGroup) shares the room. A wolf whose
	// mobSetup adds Hates: troubleRivalGroup would queue "attack #312" through
	// LookForTrouble's hated-mob loop, so the non-combatant and charmed cases
	// can only stay silent if LookForTrouble's own gate holds.
	rival := &mobs.Mob{
		MobId:      9312,
		InstanceId: troubleRivalInstance,
		HomeRoomId: troubleRoomId,
		Groups:     []string{troubleRivalGroup},
		Character: characters.Character{
			Name:       "Rival",
			RoomId:     troubleRoomId,
			Health:     100,
			Conditions: conditions.New(),
			Cooldowns:  map[string]int{},
			SpeciesId:  2,
		},
	}
	mobs.SetInstanceForTest(troubleRivalInstance, rival)
	t.Cleanup(func() { mobs.SetInstanceForTest(troubleRivalInstance, nil) })

	room := &rooms.Room{RoomId: troubleRoomId, Zone: "TroubleZone", Title: "Ridge"}
	room.AddPlayer(troubleUserId)
	t.Cleanup(func() { room.RemovePlayer(troubleUserId) })
	room.AddMob(troubleRivalInstance)
	t.Cleanup(func() { room.RemoveMob(troubleRivalInstance) })

	events.DrainQueuedInputsForTest(troubleMobInstance)
	handled, err := LookForTrouble("", mob, room)
	require.NoError(t, err)
	require.True(t, handled)
	return events.DrainQueuedInputsForTest(troubleMobInstance)
}

// Plan 3c K14: which player a mob picks a fight with, pinned before the rule
// moves into actions.HostileTo, so the move is proven to change nothing.
func TestLookForTrouble_WhichPlayerAMobPicks(t *testing.T) {
	picks := []string{"attack @31"}
	cases := []struct {
		name string
		mob  func(*mobs.Mob)
		user func(*users.UserRecord)
		want []string
	}{
		{"an auto-aggro mob picks the player",
			func(m *mobs.Mob) { m.AutoAggro = true }, nil, picks},
		{"a mob that hates the player's species picks them",
			func(m *mobs.Mob) { m.Hates = []string{"elf"} }, nil, picks},
		{"a mob that hates the rival mob picks the rival (control for the cases below)",
			func(m *mobs.Mob) { m.Hates = []string{troubleRivalGroup} }, nil, []string{"attack #312"}},
		{"a mob with no reason leaves them",
			nil, nil, nil},
		{"respawn grace hides the player",
			func(m *mobs.Mob) { m.AutoAggro = true },
			func(u *users.UserRecord) { require.NoError(t, u.Character.AddCondition(troubleGraceId, false)) }, nil},
		{"a player of no known species is skipped",
			func(m *mobs.Mob) { m.AutoAggro = true },
			func(u *users.UserRecord) { u.Character.SpeciesId = 999 }, nil},
		{"a faction at peace leaves them",
			func(m *mobs.Mob) { m.AutoAggro = true; m.Groups = []string{troubleFaction} },
			func(u *users.UserRecord) { factions.SetRep(troubleFaction, troubleUserId, 30) }, nil},
		{"a faction not at peace picks them",
			func(m *mobs.Mob) { m.AutoAggro = true; m.Groups = []string{troubleFaction} }, nil, picks},
		{"a downed player is never picked",
			func(m *mobs.Mob) { m.AutoAggro = true },
			func(u *users.UserRecord) { u.Character.Health = 0 }, nil},
		{"a non-combatant never picks",
			func(m *mobs.Mob) {
				m.AutoAggro = true
				m.NonCombatant = true
				m.Hates = []string{troubleRivalGroup}
			}, nil, nil},
		{"a charmed mob never picks",
			func(m *mobs.Mob) {
				m.AutoAggro = true
				m.Hates = []string{troubleRivalGroup}
				m.Character.Charmed = characters.NewCharm(troubleUserId, -1, "")
			}, nil, nil},
		{"a mob already fighting picks no one new",
			func(m *mobs.Mob) { m.AutoAggro = true; m.Character.SetAggro(0, 999, characters.DefaultAttack) }, nil, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := troubleWithOnePlayer(t, tc.mob, tc.user)
			if tc.want == nil {
				require.Empty(t, got)
				return
			}
			require.Equal(t, tc.want, got)
		})
	}
}
