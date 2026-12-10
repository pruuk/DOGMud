package auctions

import (
	"testing"
	"time"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// One delivery rule for every auction (owner 2026-12-10): a won lot goes into
// the pack, or reaches the mailbox when the pack refuses it.

const wonDeliverySpecId = 5102

func endedRegularLot(t *testing.T, weight float64) *AuctionsModule {
	t.Helper()
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		wonDeliverySpecId: {ItemId: wonDeliverySpecId, Name: "iron anvil", Type: items.Object, Value: 50, Weight: weight},
	}))
	mod := &AuctionsModule{auctionMgr: AuctionManager{}}
	mod.auctionMgr.ActiveAuction = &AuctionItem{
		ItemData:          items.New(wonDeliverySpecId),
		HighestBid:        300,
		HighestBidUserId:  88,
		HighestBidderName: "Winner",
		EndTime:           time.Now().Add(-time.Second),
	}
	return mod
}

func TestRegularAuction_FullPackWinnerGetsItByMail(t *testing.T) {
	winner := &users.UserRecord{UserId: 88, Character: &characters.Character{}}
	winner.Character.Stats.Strength.ValueAdj = 100
	limit := winner.Character.CarryCapacity() * 2.0 // CanCarry's limit
	require.Greater(t, limit, 0.0)
	mod := endedRegularLot(t, limit*1.5) // more than the pack can ever take
	defer fakeUsers(winner)()

	mod.newRoundHandler(events.NewRound{TimeNow: time.Now()})

	require.Empty(t, winner.Character.Items, "the pack refused the lot")
	mailed := inboxItems(winner.Inbox)
	require.Len(t, mailed, 1, "the lot reaches the mailbox, one copy")
	require.Equal(t, wonDeliverySpecId, mailed[0].ItemId)
}

func TestRegularAuction_RoomyWinnerGetsItInThePack(t *testing.T) {
	winner := &users.UserRecord{UserId: 88, Character: &characters.Character{}}
	mod := endedRegularLot(t, 0)
	defer fakeUsers(winner)()

	mod.newRoundHandler(events.NewRound{TimeNow: time.Now()})

	require.Len(t, winner.Character.Items, 1, "the lot goes into the pack")
	require.Empty(t, winner.Inbox, "nothing is mailed")
}
