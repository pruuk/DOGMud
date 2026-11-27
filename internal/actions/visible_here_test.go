package actions

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/awareness"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// visibleFixture is room 9740 with a viewer, another player (Keshv), a
// creature (Gate Guard), a pebble and a fixed wall sconce on the floor, a
// guard's corpse, a chest, an ash urn and a hidden cache. lamp 60 is clear sight, 30 shapes, 0 none (the same lamp
// levels the gmcp sight fixture uses).
func visibleFixture(t *testing.T, lamp int) (*users.UserRecord, *rooms.Room) {
	t.Helper()
	mudlog.SetupLogger(nil, ``, ``, false)
	t.Cleanup(rooms.SeedBiomesForTest(map[string]*rooms.BiomeInfo{"default": {BiomeId: "default"}}))
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		999961: {ItemId: 999961, Name: "Grey Pebble", Type: items.Object},
		999962: {ItemId: 999962, Name: "Wall Sconce", Type: items.Object, Fixture: items.FixtureLight},
	}))
	zero := 0.0
	room := &rooms.Room{RoomId: 9740, Zone: "VisibleZone", Biome: "default", SkyLight: &zero,
		Title: "Yard", Description: "A packed earth yard.",
		Items:      []items.Item{items.New(999961), items.New(999962)},
		Containers: map[string]rooms.Container{"chest": {}, "ash urn": {}, "cache": {Hidden: true}}}
	if lamp > 0 {
		room.Lamp = rooms.LampPtr(lamp)
	}
	t.Cleanup(rooms.SeedRoomsForTest(
		map[int]*rooms.Room{9740: room},
		map[string]*rooms.ZoneConfig{"VisibleZone": {Name: "VisibleZone", RoomId: 9740, RoomIds: map[int]struct{}{9740: {}}}},
	))
	guard := &mobs.Mob{MobId: 1, InstanceId: 741, Zone: "VisibleZone"}
	guard.Character.Name = "Gate Guard"
	guard.Character.RoomId = 9740
	t.Cleanup(mobs.SeedMobsForTest(map[int]*mobs.Mob{1: {MobId: 1, Zone: "VisibleZone"}}, map[int]*mobs.Mob{741: guard}))
	room.AddMob(741)
	viewer := users.NewTestUser(9742, "seer", "Seer", 97742)
	viewer.Character.RoomId = 9740
	kesh := users.NewTestUser(9743, "keshv", "Keshv", 97743)
	kesh.Character.RoomId = 9740
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{9742: viewer, 9743: kesh}))
	room.AddPlayer(9742)
	room.AddPlayer(9743)
	room.AddCorpse(rooms.Corpse{MobId: 1, Character: characters.Character{Name: "Gate Guard"}})
	return viewer, room
}

func concealForVisible(t *testing.T, c *characters.Character) {
	t.Helper()
	if c.Awareness == nil {
		c.Awareness = awareness.NewMachine()
	}
	r := state.TransitionReason{Trigger: "visible_here_test"}
	require.NoError(t, c.Awareness.TransitionToConcealing(awareness.ConcealingData{}, r))
	c.Awareness.ResolveConcealment(true, r)
	require.True(t, c.IsHidden(), "premise: hidden")
}

func refsOf(v Visible) []string {
	out := []string{}
	for _, th := range v.Things {
		out = append(out, th.Ref)
	}
	return out
}

// D18 at clear sight: players (not the viewer), then creatures, then floor
// items, corpses and the containers the viewer can see, each by its id form,
// named, at SightFull. The hidden cache and the fixed sconce are left out, as
// look leaves them out, and containers come sorted by name.
func TestVisibleHere_ListsWhatLookShowsAtClearSight(t *testing.T) {
	viewer, room := visibleFixture(t, 60)
	require.Equal(t, messaging.SightFull, messaging.ParticipantSight(viewer.Character, room), "premise")
	v := VisibleHere(viewer, room)
	require.Equal(t, messaging.SightFull, v.Sight)
	pebble, corpse := room.Items[0].ShorthandId(), room.Corpses[0].ShorthandId()
	require.Equal(t, []string{"@9743", "#741", pebble, corpse, "ash urn", "chest"}, refsOf(v))
	want := map[string]VisibleThing{
		"@9743": {Kind: VisiblePlayer, Ref: "@9743", Name: "Keshv", Sight: messaging.SightFull},
		"#741":  {Kind: VisibleCreature, Ref: "#741", Name: "Gate Guard", Sight: messaging.SightFull},
		corpse:  {Kind: VisibleCorpse, Ref: corpse, Name: room.Corpses[0].NameAt(messaging.SightFull), Sight: messaging.SightFull},
		"chest": {Kind: VisibleContainer, Ref: "chest", Name: "chest", Sight: messaging.SightFull},
	}
	for ref, w := range want {
		got, ok := v.Find(ref)
		require.True(t, ok, ref)
		require.Equal(t, w, got, ref)
	}
	got, ok := v.Find(pebble)
	require.True(t, ok)
	require.Equal(t, VisibleItem, got.Kind)
	require.True(t, v.Sees("#741", messaging.SightFull))
	require.False(t, v.Sees("#999", messaging.SightShapes), "a ref that is not here is not seen")
}

// At shapes no creature, player or corpse is named, and a thing that needs
// clear sight (Talk) is not seen while one that takes a shape (Consider) is.
func TestVisibleHere_ShapesNameNoOne(t *testing.T) {
	viewer, room := visibleFixture(t, 30)
	require.Equal(t, messaging.SightShapes, messaging.ParticipantSight(viewer.Character, room), "premise")
	v := VisibleHere(viewer, room)
	for _, ref := range []string{"@9743", "#741"} {
		th, ok := v.Find(ref)
		require.True(t, ok, ref)
		require.Equal(t, messaging.UnseenNoun(messaging.SightShapes), th.Name, ref)
		require.Equal(t, messaging.SightShapes, th.Sight)
		require.False(t, v.Sees(ref, messaging.SightFull), "%s is not named", ref)
		require.True(t, v.Sees(ref, messaging.SightShapes), "%s is a shape", ref)
	}
	corpse, _ := v.Find(room.Corpses[0].ShorthandId())
	require.Equal(t, room.Corpses[0].NameAt(messaging.SightShapes), corpse.Name)
	// look lists the floor and the containers by name at shapes, so they
	// are named: a later Get or Open asks for SightFull and gets it.
	pebble, ok := v.Find(room.Items[0].ShorthandId())
	require.True(t, ok)
	require.Equal(t, messaging.SightFull, pebble.Sight)
	require.True(t, v.Sees(pebble.Ref, messaging.SightFull))
	chest, ok := v.Find("chest")
	require.True(t, ok)
	require.Equal(t, messaging.SightFull, chest.Sight)
	require.True(t, v.Sees("chest", messaging.SightFull))
}

// Guard 5's base: the dark shows nothing at all.
func TestVisibleHere_TheDarkShowsNothing(t *testing.T) {
	viewer, room := visibleFixture(t, 0)
	require.Equal(t, messaging.SightNone, messaging.ParticipantSight(viewer.Character, room), "premise")
	v := VisibleHere(viewer, room)
	require.Equal(t, messaging.SightNone, v.Sight)
	require.Empty(t, v.Things)
}

// aimFigures' hiding rule: a hidden creature and a sneaking player are not
// listed; the list of creatures is exactly the aim rule's.
func TestVisibleHere_SharesTheAimRule(t *testing.T) {
	viewer, room := visibleFixture(t, 60)
	concealForVisible(t, &mobs.GetInstance(741).Character)
	concealForVisible(t, users.GetByUserId(9743).Character)
	v := VisibleHere(viewer, room)
	require.NotContains(t, refsOf(v), "#741")
	require.NotContains(t, refsOf(v), "@9743")
	creatures := []string{}
	for _, th := range v.Things {
		if th.Kind == VisiblePlayer || th.Kind == VisibleCreature {
			creatures = append(creatures, th.Ref)
		}
	}
	require.Equal(t, aimFigures(viewer.Character, viewer.UserId, room), creatures)
}

// No viewer or no room sees nothing.
func TestVisibleHere_NilSeesNothing(t *testing.T) {
	require.Empty(t, VisibleHere(nil, &rooms.Room{}).Things)
	require.Empty(t, VisibleHere(users.NewTestUser(1, "a", "A", 1), nil).Things)
}
