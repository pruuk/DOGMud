package guards

import (
	"fmt"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/fileloader"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
)

// twoMerchantRooms names every room whose spawn list holds two or more
// entries for mobs that run a shop (two templates, or one template twice).
func twoMerchantRooms(list []*rooms.Room, templates map[int]*mobs.Mob) []string {
	out := []string{}
	for _, r := range list {
		names := []string{}
		for _, si := range r.SpawnInfo {
			if tmpl, ok := templates[si.MobId]; ok && tmpl.HasShop() {
				names = append(names, fmt.Sprintf("%d %s", si.MobId, tmpl.Character.Name))
			}
		}
		if len(names) >= 2 {
			out = append(out, fmt.Sprintf("room %d spawns %d merchants %v", r.RoomId, len(names), names))
		}
	}
	return out
}

// wanderingMerchantClashes names every merchant spawn whose wandering can
// reach a room where another merchant spawns (owner ruling R23 at run time,
// plan 3a-2 decision B42). The walk is the package's existing wanderReach
// (shop_night_trade_guard_test.go:408, F92; the night-trade, coulee and quest
// giver guards call it): breadth first to MaxWander + 1 exits, -1 meaning the
// whole zone, the home zone only, every exit including locked and secret
// ones, so it errs wide. It reads rooms.LoadRoom, so a caller in a can-fail
// test seeds the rooms first (see the _CanFail test). A spawn entry's
// maxwander overrides its template's when non-zero
// (internal/rooms/rooms.go:1231-1233; the night-trade guard applies the same
// rule inline, shop_night_trade_guard_test.go:160-162).
func wanderingMerchantClashes(t *testing.T, list []*rooms.Room, templates map[int]*mobs.Mob) []string {
	t.Helper()
	merchantsAt := map[int][]string{}
	for _, r := range list {
		for _, si := range r.SpawnInfo {
			if tmpl, ok := templates[si.MobId]; ok && tmpl.HasShop() {
				merchantsAt[r.RoomId] = append(merchantsAt[r.RoomId], fmt.Sprintf("%d %s", si.MobId, tmpl.Character.Name))
			}
		}
	}
	out := []string{}
	for _, home := range list {
		for _, si := range home.SpawnInfo {
			tmpl, ok := templates[si.MobId]
			if !ok || !tmpl.HasShop() {
				continue
			}
			maxWander := tmpl.MaxWander
			if si.MaxWander != 0 {
				maxWander = si.MaxWander
			}
			if maxWander == 0 {
				continue
			}
			// wanderReach lists the rooms other than home, never home itself.
			for _, r := range wanderReach(t, home, maxWander) {
				if len(merchantsAt[r.RoomId]) == 0 {
					continue
				}
				out = append(out, fmt.Sprintf("%d %s (room %d, maxwander %d) can wander to room %d, where %v spawn",
					si.MobId, tmpl.Character.Name, home.RoomId, maxWander, r.RoomId, merchantsAt[r.RoomId]))
			}
		}
	}
	return out
}

// merchantWorld loads the real world for the R23 guards: every room and
// every mob template, read from disk as the shop night-trade guard reads
// them, each count checked so an empty load cannot pass.
func merchantWorld(t *testing.T) ([]*rooms.Room, map[int]*mobs.Mob) {
	t.Helper()
	loadWorldRooms(t)
	dataPath := configs.GetFilePathsConfig().DataFiles.String() + `/mobs`
	templates, err := fileloader.LoadAllFlatFiles[int, *mobs.Mob](dataPath)
	if err != nil {
		t.Fatalf("loading mob templates from %s: %v", dataPath, err)
	}
	shops := 0
	for _, m := range templates {
		if m.HasShop() {
			shops++
		}
	}
	if shops < 90 {
		t.Fatalf("only %d mob templates run a shop: the probe is not seeing the merchants", shops)
	}
	ids := rooms.GetAllRoomIds()
	if len(ids) < 1000 {
		t.Fatalf("loaded only %d rooms: the walk is not seeing the world", len(ids))
	}
	list := make([]*rooms.Room, 0, len(ids))
	for _, id := range ids {
		r := rooms.LoadRoom(id)
		if r == nil {
			t.Fatalf("room %d failed to load", id)
		}
		list = append(list, r)
	}
	return list, templates
}

// TestNoRoomSpawnsTwoMerchants holds owner ruling R23 (2026-11-28): no room
// holds two merchants. The touch deck's Shop acts on the room's one merchant
// as typing does (touch arc plan 3a-2), so content keeps each merchant in a
// room of their own rather than the game growing per-merchant shop grammar.
func TestNoRoomSpawnsTwoMerchants(t *testing.T) {
	list, templates := merchantWorld(t)
	for _, p := range twoMerchantRooms(list, templates) {
		t.Errorf("%s: give each merchant a room of their own (owner ruling R23, 2026-11-28)", p)
	}
}

// TestNoMerchantWandersIntoAnotherMerchantsRoom holds R23 at run time: a
// merchant who wanders never reaches a room where another merchant spawns.
// The fix is the wanderer's maxwander (plan 3a-2 decision B42).
func TestNoMerchantWandersIntoAnotherMerchantsRoom(t *testing.T) {
	list, templates := merchantWorld(t)
	for _, p := range wanderingMerchantClashes(t, list, templates) {
		t.Errorf("%s: lower the wanderer's maxwander so no other merchant's room is in reach (owner ruling R23)", p)
	}
}

// shopMob is a mob template that runs a shop, for the can-fail tests.
func shopMob(id int, name string) *mobs.Mob {
	m := &mobs.Mob{MobId: mobs.MobId(id)}
	m.Character.Name = name
	m.Character.Shop = characters.Shop{{ItemId: 1}}
	return m
}

// The wander check can fail: maxwander 1 reaches two exits (the +1 is the
// game's own count), a spawn's override counts, 0 never wanders, and a
// wanderer keeps to its zone. wanderReach reads rooms.LoadRoom, so the three
// rooms are seeded into the room manager first, as
// screen_trailing_blank_test.go:33 seeds one (SeedRoomsForTest returns the
// cleanup; internal/rooms/test_helpers.go:29-54; a nil zone map is fine, as in
// internal/acquire/acquire_or_drop_test.go:21).
func TestNoMerchantWandersIntoAnotherMerchantsRoom_CanFail(t *testing.T) {
	ana, bo := shopMob(1, "Ana"), shopMob(2, "Bo")
	templates := map[int]*mobs.Mob{1: ana, 2: bo}
	r1 := &rooms.Room{RoomId: 1, Zone: "Z", SpawnInfo: []rooms.SpawnInfo{{MobId: 1}}, Exits: map[string]exit.RoomExit{"east": {RoomId: 2}}}
	r2 := &rooms.Room{RoomId: 2, Zone: "Z", Exits: map[string]exit.RoomExit{"west": {RoomId: 1}, "east": {RoomId: 3}}}
	r3 := &rooms.Room{RoomId: 3, Zone: "Z", SpawnInfo: []rooms.SpawnInfo{{MobId: 2}}, Exits: map[string]exit.RoomExit{"west": {RoomId: 2}}}
	t.Cleanup(rooms.SeedRoomsForTest(map[int]*rooms.Room{1: r1, 2: r2, 3: r3}, nil))
	list := []*rooms.Room{r1, r2, r3}
	if got := wanderingMerchantClashes(t, list, templates); len(got) != 0 {
		t.Fatalf("maxwander 0 never wanders: %v", got)
	}
	ana.MaxWander = 1
	if got := wanderingMerchantClashes(t, list, templates); len(got) != 1 {
		t.Fatalf("maxwander 1 reaches room 3, two exits away: %v", got)
	}
	ana.MaxWander = 0
	r1.SpawnInfo[0].MaxWander = 1
	if got := wanderingMerchantClashes(t, list, templates); len(got) != 1 {
		t.Fatalf("a spawn's maxwander overrides the template's: %v", got)
	}
	r3.Zone = "Elsewhere"
	if got := wanderingMerchantClashes(t, list, templates); len(got) != 0 {
		t.Fatalf("a wanderer keeps to its zone: %v", got)
	}
}

// TestNoRoomSpawnsTwoMerchants_CanFail proves the check can see two
// merchants, and does not count a mob with no shop.
func TestNoRoomSpawnsTwoMerchants_CanFail(t *testing.T) {
	templates := map[int]*mobs.Mob{1: shopMob(1, "Ana"), 2: shopMob(2, "Bo"), 3: {MobId: 3}}
	r := &rooms.Room{RoomId: 1, SpawnInfo: []rooms.SpawnInfo{{MobId: 1}, {MobId: 3}}}
	if got := twoMerchantRooms([]*rooms.Room{r}, templates); len(got) != 0 {
		t.Fatalf("one merchant and a mob with no shop: %v", got)
	}
	r.SpawnInfo = append(r.SpawnInfo, rooms.SpawnInfo{MobId: 2})
	if got := twoMerchantRooms([]*rooms.Room{r}, templates); len(got) != 1 {
		t.Fatalf("two merchants must be named once: %v", got)
	}
}
