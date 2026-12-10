package auctions

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v2"
)

// A seized lot of 3 reaches its winner as 3 copies, each with its own id and
// its own slices: one copy's adjectives changing leaves the others alone.

const seizedCopySpecId = 5101

// seizedLotOfThree seeds the lot's spec at weight and lists a seized lot of 3
// won by user 88. The lot's adjectives have room to grow, so a copy that
// shared their backing array would show another copy's edit.
func seizedLotOfThree(t *testing.T, weight float64) *AuctionsModule {
	t.Helper()
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		seizedCopySpecId: {ItemId: seizedCopySpecId, Name: "silk bolt", Type: items.Object, Value: 50, Weight: weight},
	}))
	lot := items.New(seizedCopySpecId)
	lot.Adjectives = make([]string, 1, 4)
	lot.Adjectives[0] = "fine"
	mod := &AuctionsModule{auctionMgr: AuctionManager{}}
	mod.auctionMgr.ActiveAuction = &AuctionItem{
		ItemData:         lot,
		SellerUserId:     77,
		HighestBid:       300,
		HighestBidUserId: 88,
		Seized:           true,
		OwedLien:         1,
		SeizedCount:      3,
	}
	return mod
}

// assertOwnCopies checks the delivered units: 3 of them, 3 ids, and an edit
// to one copy's adjectives reaches no other copy.
func assertOwnCopies(t *testing.T, got []items.Item) {
	t.Helper()
	require.Len(t, got, 3, "every unit of the lot is delivered")
	ids := map[string]bool{}
	for _, itm := range got {
		require.Equal(t, seizedCopySpecId, itm.ItemId)
		ids[itm.UUID.String()] = true
	}
	assert.Len(t, ids, 3, "each unit has its own id")
	for i := range got {
		got[i].Adjectives[0] = "changed"
		for j := range got {
			if j != i {
				assert.Equal(t, "fine", got[j].Adjectives[0], "copy %d's edit reached copy %d", i, j)
			}
		}
		got[i].Adjectives[0] = "fine"
	}
}

func inboxItems(inbox users.Inbox) []items.Item {
	var out []items.Item
	for _, m := range inbox {
		if m.Item != nil {
			out = append(out, *m.Item)
		}
	}
	return out
}

func TestResolveSeizedLot_RoomyWinnerGetsThreeOwnCopies(t *testing.T) {
	mod := seizedLotOfThree(t, 0)
	winner := &users.UserRecord{UserId: 88, Character: &characters.Character{}}
	exOwner := &users.UserRecord{UserId: 77, Character: &characters.Character{}}
	defer fakeUsers(winner, exOwner)()

	mod.resolveSeizedLot(mod.auctionMgr.ActiveAuction)

	require.Empty(t, winner.Inbox, "a winner with room gets nothing by mail")
	assertOwnCopies(t, winner.Character.Items)
}

func TestResolveSeizedLot_PackFitsOneMailsTwoOwnCopies(t *testing.T) {
	winner := &users.UserRecord{UserId: 88, Character: &characters.Character{}}
	winner.Character.Stats.Strength.ValueAdj = 100
	limit := winner.Character.CarryCapacity() * 2.0 // CanCarry's limit
	require.Greater(t, limit, 0.0)
	// One unit fits under the limit, a second would pass it.
	mod := seizedLotOfThree(t, limit*0.6)
	exOwner := &users.UserRecord{UserId: 77, Character: &characters.Character{}}
	defer fakeUsers(winner, exOwner)()

	mod.resolveSeizedLot(mod.auctionMgr.ActiveAuction)

	require.Len(t, winner.Character.Items, 1, "one unit fits the pack")
	mailed := inboxItems(winner.Inbox)
	require.Len(t, mailed, 2, "the rest is mailed")
	assertOwnCopies(t, append(append([]items.Item{}, winner.Character.Items...), mailed...))
}

func TestResolveSeizedLot_OfflineWinnerMailedThreeOwnCopies(t *testing.T) {
	mudlog.SetupLogger(nil, "", "", false) // SaveUser logs each save
	dir := t.TempDir()
	prev := configs.GetFilePathsConfig()
	require.NoError(t, configs.AddOverlayOverrides(map[string]any{"FilePaths.DataFiles": dir}))
	t.Cleanup(func() {
		_ = configs.AddOverlayOverrides(map[string]any{"FilePaths.DataFiles": prev.DataFiles.String()})
	})
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "users"), 0o755))

	offline := users.NewUserRecord(88, 0)
	offline.Username = "seizedlotwinner"
	offline.Character.Name = "Seizedlotwinner"
	require.NoError(t, users.SaveUser(offline))

	mod := seizedLotOfThree(t, 0)
	exOwner := &users.UserRecord{UserId: 77, Character: &characters.Character{}}
	defer fakeUsers(exOwner)() // the winner is not online

	mod.resolveSeizedLot(mod.auctionMgr.ActiveAuction)

	raw, err := os.ReadFile(filepath.Join(dir, "users", "88.yaml"))
	require.NoError(t, err)
	var saved users.UserRecord
	require.NoError(t, yaml.Unmarshal(raw, &saved))
	// An item's UUID is not saved (yaml:"-") and a reload decodes fresh
	// slices, so the saved file cannot show a shared id or a shared array:
	// this case checks the 3 units arrive whole.
	got := inboxItems(saved.Inbox)
	require.Len(t, got, 3, "every unit of the lot is mailed")
	for _, itm := range got {
		assert.Equal(t, seizedCopySpecId, itm.ItemId)
		assert.Equal(t, []string{"fine"}, itm.Adjectives)
	}
}
