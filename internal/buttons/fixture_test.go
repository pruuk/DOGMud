package buttons

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/combatphase"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

const (
	fixtureRoom   = 9760
	fixtureNext   = 9761
	fixtureViewer = 9762
	fixtureOther  = 9763
	fixtureGuard  = 761
	pebbleId      = 999971
)

var (
	upright  = connections.DeckReport{Reported: true, Rows: 2, Cols: 6, Reserved: []int{}, Touch: true}
	sideways = connections.DeckReport{Reported: true, Rows: 5, Cols: 3, Reserved: []int{14}, Touch: true}
)

// deckFixture is room 9760: an exit north, an unfound secret exit west and
// an unfound secret trapdoor; the viewer (9762), Keshd (9763), a Gate Guard
// (mob 761) and a Grey Pebble. lamp 60 is clear sight, 30 shapes, 0 none.
func deckFixture(t *testing.T, lamp int) (*users.UserRecord, *rooms.Room) {
	t.Helper()
	mudlog.SetupLogger(nil, ``, ``, false)
	t.Cleanup(rooms.SeedBiomesForTest(map[string]*rooms.BiomeInfo{"default": {BiomeId: "default"}}))
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		pebbleId: {ItemId: pebbleId, Name: "Grey Pebble", Type: items.Object},
	}))
	zero := 0.0
	room := &rooms.Room{RoomId: fixtureRoom, Zone: "DeckZone", Biome: "default", SkyLight: &zero,
		Title: "Yard", Description: "A packed earth yard.",
		Exits: map[string]exit.RoomExit{
			"north":    {RoomId: fixtureNext},
			"west":     {RoomId: fixtureNext, Secret: true},
			"trapdoor": {RoomId: fixtureNext, Secret: true},
		},
		Items: []items.Item{items.New(pebbleId)}}
	if lamp > 0 {
		room.Lamp = rooms.LampPtr(lamp)
	}
	next := &rooms.Room{RoomId: fixtureNext, Zone: "DeckZone", Biome: "default"}
	t.Cleanup(rooms.SeedRoomsForTest(
		map[int]*rooms.Room{fixtureRoom: room, fixtureNext: next},
		map[string]*rooms.ZoneConfig{"DeckZone": {Name: "DeckZone", RoomId: fixtureRoom,
			RoomIds: map[int]struct{}{fixtureRoom: {}, fixtureNext: {}}}},
	))
	guard := &mobs.Mob{MobId: 1, InstanceId: fixtureGuard, Zone: "DeckZone"}
	guard.Character.Name = "Gate Guard"
	guard.Character.RoomId = fixtureRoom
	t.Cleanup(mobs.SeedMobsForTest(map[int]*mobs.Mob{1: {MobId: 1, Zone: "DeckZone"}}, map[int]*mobs.Mob{fixtureGuard: guard}))
	room.AddMob(fixtureGuard)
	viewer := users.NewTestUser(fixtureViewer, "decker", "Decker", 97762)
	viewer.Character.RoomId = fixtureRoom
	other := users.NewTestUser(fixtureOther, "keshd", "Keshd", 97763)
	other.Character.RoomId = fixtureRoom
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{fixtureViewer: viewer, fixtureOther: other}))
	room.AddPlayer(fixtureViewer)
	room.AddPlayer(fixtureOther)
	t.Cleanup(func() { Forget(fixtureViewer); Forget(fixtureOther) })
	return viewer, room
}

// ctxFor is the context a deck connection reporting deck would get.
func ctxFor(u *users.UserRecord, room *rooms.Room, deck connections.DeckReport) *Context {
	return &Context{User: u, Room: room, State: StateOf(u), Deck: deck}
}

func startFight(t *testing.T, u *users.UserRecord) {
	t.Helper()
	require.NoError(t, u.Character.CombatPhase.TransitionToEngaging(
		combatphase.EngagingData{Target: state.ActorRef{MobInstanceId: fixtureGuard}}, state.TransitionReason{}))
	require.True(t, u.Character.IsInCombat(), "premise: fighting")
}

// putToSleep gives u condition 15 with its shipped sleeping flag.
func putToSleep(t *testing.T, u *users.UserRecord) {
	t.Helper()
	t.Cleanup(conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		15: {ConditionId: 15, Name: "Sleeping", TriggerCount: 1000000, Flags: []conditions.Flag{conditions.Sleeping}},
	}))
	require.NoError(t, u.Character.AddCondition(15, false))
	require.True(t, u.Character.HasConditionFlag(conditions.Sleeping), "premise: asleep")
}
