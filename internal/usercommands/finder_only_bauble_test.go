package usercommands

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/baubles"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/gametime"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/stretchr/testify/require"
)

// finderBaubleScene seeds a lit test room (midsummer noon, so look is not
// refused as blind, look_item_noun_test.go) and a Curious Trinket spec, and
// returns the test user, the room, and a maker of a Painted Wooden Horse
// bauble found by the given user.
func finderBaubleScene(t *testing.T) (*users.UserRecord, *rooms.Room, func(finder int) items.Item) {
	t.Helper()
	t.Cleanup(seedAllRegistries())
	cfg := configs.GetConfig()
	cfg.Timing.RoundsPerDay = 20
	configs.SetConfigForTest(t, cfg)
	gametime.ClearDateCacheForTest()
	t.Cleanup(gametime.ClearDateCacheForTest)
	util.SetRoundCountForTest(uint64(3430))
	t.Cleanup(util.ResetRoundCountForTest)

	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		items.BaubleItemId: {ItemId: items.BaubleItemId, Name: "Curious Trinket", NameSimple: "trinket",
			Type: items.Object, Subtype: items.Mundane, Weight: 0.2, Value: 1, NotSalable: true},
	}))
	baubles.SetDirForTest(t.TempDir())
	t.Cleanup(func() { items.SetBaubleResolver(nil) })

	user, room := getTestUserAndRoom(t)
	horse := func(finder int) items.Item {
		rec, err := baubles.Create(baubles.Record{Name: "Painted Wooden Horse", NameSimple: "horse", Tier: baubles.TierCheap,
			Value: 3, WeightLbs: 0.5, Description: "A child's toy horse, its red paint flaking.", Status: baubles.StatusReady,
			PlayerKey: true, Moderated: false, FoundByUserId: finder})
		require.NoError(t, err)
		itm := items.New(items.BaubleItemId)
		itm.Bauble = rec.Id
		return itm
	}
	return user, room, horse
}

// A finder-only bauble (owner ruling 2026-09-29): its finder reads its own
// text in `inventory` and `look`; anyone else carrying it reads "Trinket".
func TestFinderOnlyBaubleReadsByViewer(t *testing.T) {
	user, room, horse := finderBaubleScene(t)
	origItems := user.Character.Items
	t.Cleanup(func() { user.Character.Items = origItems })

	for _, finder := range []int{user.UserId, user.UserId + 1000} {
		user.Character.Items = []items.Item{horse(finder)}

		events.DrainQueuedMessagesForTest(user.UserId)
		_, _ = Inventory("", user, room, 0)
		_, _ = Look("trinket", user, room, 0)
		out := strings.Join(events.DrainQueuedMessagesForTest(user.UserId), "\n")
		mine := finder == user.UserId
		if strings.Contains(out, "Painted Wooden Horse") != mine || strings.Contains(out, "toy horse") != mine {
			t.Errorf("found by %d, read by %d: the horse shows %v, want %v:\n%s", finder, user.UserId, !mine, mine, out)
		}
		require.Contains(t, out, "You look at the", "look reached the carried trinket")
	}
}

// `look in <container>` names a bauble inside as the looker sees it, as the
// touch deck's Take buttons for that container do (touch_interact_floor.go
// containerContents): its finder reads its own name, anyone else "Trinket".
func TestFinderOnlyBaubleReadsByViewerInsideAContainer(t *testing.T) {
	user, room, horse := finderBaubleScene(t)
	useDogmudTemplates(t) // the "Inside:" box (descriptions/insidecontainer)
	orig := room.Containers
	t.Cleanup(func() { room.Containers = orig })

	for _, finder := range []int{user.UserId, user.UserId + 1000} {
		room.Containers = map[string]rooms.Container{"chest": {Items: []items.Item{horse(finder)}}}

		events.DrainQueuedMessagesForTest(user.UserId)
		_, _ = Look("in chest", user, room, 0)
		out := strings.Join(events.DrainQueuedMessagesForTest(user.UserId), "\n")
		require.Contains(t, out, "Inside", "look reached the chest")
		mine := finder == user.UserId
		require.Equal(t, mine, strings.Contains(out, "Painted Wooden Horse"), "found by %d, read by %d:\n%s", finder, user.UserId, out)
		require.Equal(t, !mine, strings.Contains(out, ">Trinket<"), "found by %d, read by %d:\n%s", finder, user.UserId, out)
	}
}
