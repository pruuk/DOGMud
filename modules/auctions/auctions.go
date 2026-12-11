package auctions

import (
	"embed"
	"errors"
	"fmt"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/GoMudEngine/GoMud/internal/acquire"
	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/baubles"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/menu"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/plugins"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/templates"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
)

var (

	//////////////////////////////////////////////////////////////////////
	// NOTE: The below //go:embed directive is important!
	// It embeds the relative path into the var below it.
	//////////////////////////////////////////////////////////////////////

	//go:embed files/*
	files embed.FS
)

// ////////////////////////////////////////////////////////////////////
// NOTE: The init function in Go is a special function that is
// automatically executed before the main function within a package.
// It is used to initialize variables, set up configurations, or
// perform any other setup tasks that need to be done before the
// program starts running.
// ////////////////////////////////////////////////////////////////////
func init() {

	//
	// We can use all functions only, but this demonstrates
	// how to use a struct
	//
	a := AuctionsModule{
		plug: plugins.New(`auctions`, `1.0`),
		auctionMgr: AuctionManager{
			ActiveAuction:   nil,
			maxHistoryItems: 10,
			PastAuctions:    []PastAuctionItem{},
		},
	}

	//
	// Add the embedded filesystem
	//
	if err := a.plug.AttachFileSystem(files); err != nil {
		panic(err)
	}
	//
	// Register any user/mob commands
	//
	a.plug.AddUserCommand(`auction`, a.auctionCommand, true, false)
	//
	// Register callbacks for load/unload
	//
	a.plug.Callbacks.SetOnLoad(a.load)
	a.plug.Callbacks.SetOnSave(a.save)

	events.RegisterListener(events.NewRound{}, a.newRoundHandler)
	events.RegisterListener(events.StorageItemSeized{}, a.storageSeizedHandler)

	// The bauble catalog sweep reads the lot on the block and the seized lots
	// through this (internal/baubles/sweep.go).
	baubles.RegisterLiveSource(`auctions`, func(visit func(*items.Item)) {
		a.auctionMgr.WalkItems(visit)
	})
}

//////////////////////////////////////////////////////////////////////
// NOTE: What follows is all custom code. For this module.
//////////////////////////////////////////////////////////////////////

// Using a struct gives a way to store longer term data.
type AuctionsModule struct {
	// Keep a reference to the plugin when we create it so that we can call ReadBytes() and WriteBytes() on it.
	plug *plugins.Plugin

	auctionMgr AuctionManager
}

type AuctionUpdate struct {
	State           string // START, REMINDER, BID, END
	ItemName        string
	ItemDescription string
	SellerName      string
	BuyerName       string
	BidAmount       int
}

func (ae AuctionUpdate) Type() string { return `AuctionUpdate` }
func (ae AuctionUpdate) Data(name string) any {
	switch strings.ToLower(name) {
	case `state`:
		return ae.State
	case `itemname`:
		return ae.ItemName
	case `itemdescription`:
		return ae.ItemDescription
	case `sellername`:
		return ae.SellerName
	case `buyername`:
		return ae.BuyerName
	case `bidamount`:
		return ae.BidAmount
	}
	return nil
}

// renderAuction renders an auction template for one view of a broadcast.
// It picks the form by width alone (templates.ProcessForWidth); a test counts
// renders through it.
var renderAuction = templates.ProcessForWidth

// auctionView is what an auction broadcast is rendered for: every reader who
// shares one gets the same text.
type auctionView struct {
	screenReader bool
	width        int
}

// broadcastAuction sends the auction template fname to each reader who has
// not turned auctions off, rendering it once per distinct (screen reader,
// width) among them (spec ruling 11, plan 3b-3). The form is picked by width,
// never measured per reader, and the opt-out is checked before anything is
// rendered. A bid, which once went out rendered at the bidder's width,
// reaches each reader at their own.
func broadcastAuction(fname string, auction *AuctionItem, readers []*users.UserRecord) {
	rendered := map[auctionView]string{}
	for _, u := range readers {
		if on := u.GetConfigOption(`auction`); on != nil && !on.(bool) {
			continue
		}
		view := auctionView{screenReader: u.ScreenReader, width: u.WrapWidth()}
		txt, ok := rendered[view]
		if !ok {
			txt, _ = renderAuction(fname, auction, view.screenReader, view.width)
			rendered[view] = txt
		}
		u.SendText(messaging.CategoryBroadcast, txt)
	}
}

// onlineReaders is every online player, the readers of an auction broadcast.
func onlineReaders() []*users.UserRecord {
	readers := []*users.UserRecord{}
	for _, uid := range users.GetOnlineUserIds() {
		if u := users.GetByUserId(uid); u != nil {
			readers = append(readers, u)
		}
	}
	return readers
}

// restoreNpcBinding rebinds a shopkeeper high bidder to the shop it escrowed
// against, after ActiveAuction is reloaded from disk (the binding is in-memory
// only, so a restart would otherwise strand the shop's gold on refund/relist).
func restoreNpcBinding(a *AuctionItem) {
	if a == nil || !a.HighestBidIsNPC || a.NpcBoundZone == "" {
		return
	}
	if b := buyerByName(a.HighestBidderName); b != nil {
		if sb, ok := b.(shopBinder); ok {
			sb.RestoreBoundShop(a.NpcBoundZone, a.NpcBoundMobId, a.NpcBoundRoomId)
		}
	}
}

func (mod *AuctionsModule) load() {
	// ABSENT is the ordinary first-run case and needs no comment. CORRUPT means
	// auction history and NPC wallet balances were just lost; the file has been
	// quarantined and we continue with defaults, but say so, because a silently
	// reset economy is exactly the kind of thing nobody reports.
	if err := mod.plug.ReadIntoStruct(`auctionhistory`, &mod.auctionMgr); err != nil {
		if errors.Is(err, util.ErrStateCorrupt) {
			mudlog.Error(`auctions.load`, `error`, err,
				`message`, `auction history was unreadable and has been quarantined; starting from defaults`)
		}
	}
	restoreNpcBinding(mod.auctionMgr.ActiveAuction)

	// Restore persisted NPC wallet balances onto the live buyers, keyed by the
	// stable Id rather than the display name.
	for _, b := range npcBuyers {
		w := b.Wallet()
		if w == nil {
			continue
		}
		if bal, ok := mod.auctionMgr.WalletBalances[b.Id()]; ok {
			w.Balance = bal
			continue
		}
		// Saves written before the id-keyed format used the display name.
		// Accept those once; the next save rewrites the file keyed by id, so
		// this fallback ages out on its own without a migration.
		if bal, ok := mod.auctionMgr.WalletBalances[b.Name()]; ok {
			w.Balance = bal
		}
	}

	// Reserve / commission fractions from plugin config (defaults otherwise).
	if v, ok := mod.plug.Config.Get(`AuctionReservePct`).(float64); ok && v > 0 {
		auctionReservePct = v
	}
	if v, ok := mod.plug.Config.Get(`AuctionCommissionPct`).(float64); ok && v >= 0 {
		auctionCommissionPct = v
	}

	// NPC-buyer knobs.
	if v, ok := mod.plug.Config.Get(`AuctionNpcBuyersEnabled`).(bool); ok {
		npcBuyersEnabled = v
	}
	if v, ok := mod.plug.Config.Get(`AuctionNpcBidChance`).(float64); ok && v >= 0 {
		npcBidChancePct = int(v * 100)
	}
	if v, ok := mod.plug.Config.Get(`CollectorMinValue`).(int); ok && v > 0 {
		collectorMinValue = v
	}
	if v, ok := mod.plug.Config.Get(`CollectorPremium`).(float64); ok && v > 0 {
		collectorPremium = v
	}
	if v, ok := mod.plug.Config.Get(`CollectorWalletRegenPerTick`).(int); ok && v >= 0 {
		collectorRegenPerTick = v
	}
	if v, ok := mod.plug.Config.Get(`CraftspersonMinValue`).(int); ok && v > 0 {
		craftMinValue = v
	}
	if v, ok := mod.plug.Config.Get(`CraftspersonPremium`).(float64); ok && v > 0 {
		craftPremium = v
	}
	if v, ok := mod.plug.Config.Get(`AdventurerMinValue`).(int); ok && v > 0 {
		advMinValue = v
	}
	if v, ok := mod.plug.Config.Get(`AdventurerPremium`).(float64); ok && v > 0 {
		advPremium = v
	}
	if v, ok := mod.plug.Config.Get(`AuctionShopkeeperEnabled`).(bool); ok {
		shopkeeperEnabled = v
	}
	if v, ok := mod.plug.Config.Get(`AuctionMinListValue`).(int); ok && v >= 0 {
		auctionMinListValue = v
	}
	if v, ok := mod.plug.Config.Get(`AuctionOfficialEnabled`).(bool); ok {
		officialEnabled = v
	}
	if v, ok := mod.plug.Config.Get(`OfficialPremium`).(float64); ok && v > 0 {
		officialPremium = v
	}
}

func (mod *AuctionsModule) save() error {
	// Snapshot live NPC wallet balances for persistence, keyed by the stable Id.
	// Keying by display name meant renaming a buyer silently reset its balance
	// to the compile-time default on the next load -- the lookup just missed.
	mod.auctionMgr.WalletBalances = map[string]int{}
	for _, b := range npcBuyers {
		if w := b.Wallet(); w != nil {
			mod.auctionMgr.WalletBalances[b.Id()] = w.Balance
		}
	}
	return mod.plug.WriteStruct(`auctionhistory`, mod.auctionMgr)
}

// Module functions
func (mod *AuctionsModule) auctionCommand(rest string, user *users.UserRecord, room *rooms.Room, flags events.EventFlag) (bool, error) {

	if on := user.GetConfigOption(`auction`); on != nil && !on.(bool) {

		user.SendText(messaging.CategoryRefusal,
			`Auctions are disabled. See <ansi fg="command">help set</ansi> to learn how to change this.`,
		)

		return true, nil
	}

	currentAuction := mod.auctionMgr.GetCurrentAuction()

	args := util.SplitButRespectQuotes(strings.ToLower(rest))

	if len(args) == 0 {

		if currentAuction != nil {
			auctionTxt, _ := templates.Process("auctions/auction-update", currentAuction, user.UserId)
			user.SendText(messaging.CategorySystem, auctionTxt)
		} else {
			user.SendText(messaging.CategorySystem, `No current auctions. You can auction something, though!`)
		}
		return true, nil
	}

	if args[0] == `history` {

		headers := []string{"Date", "Item", "Seller", "Buyer", "Winning Bid"}
		formatting := []string{
			`<ansi fg="magenta">%s</ansi>`,
			`<ansi fg="item">%s</ansi>`,
			`<ansi fg="username">%s</ansi>`,
			`<ansi fg="username">%s</ansi>`,
			`<ansi fg="gold">%s</ansi>`,
		}

		rows := [][]string{}

		auctionHistory := mod.auctionMgr.GetAuctionHistory(0)

		for _, aItem := range slices.Backward(auctionHistory) {

			buyerName := aItem.BuyerName
			sellerName := aItem.SellerName
			if aItem.Anonymous {
				buyerName = `Anonymous`
				sellerName = `Anonymous`
			}
			rows = append(rows, []string{
				aItem.EndTime.Format("2006-01-02 15:04:05"),
				aItem.ItemName,
				sellerName,
				buyerName,
				strconv.Itoa(aItem.WinningBid) + " gold",
			})
		}

		// The Item leads each item of the two-line form (plan 3b-3, ruling 6).
		historyTableData := templates.GetTable(`Past Auctions`, headers, rows, formatting).WithLead(1)

		tplTxt, _ := templates.Process("tables/generic", historyTableData, user.UserId)
		user.SendText(messaging.CategoryScreen, tplTxt)

		return true, nil
	}

	if args[0] == `bid` {

		if currentAuction == nil {
			user.SendText(messaging.CategoryRefusal, `There is not an auction to bid on.`)
			return true, nil
		}

		if currentAuction.SellerUserId == user.UserId {
			user.SendText(messaging.CategoryRefusal, `You cannot bid on your own auction.`)
			return true, nil
		}

		if currentAuction.HighestBidUserId == user.UserId {
			user.SendText(messaging.CategoryRefusal, `You are already the highest bidder.`)
			return true, nil
		}

		if len(args) < 2 {
			refusal.Prompt(user, "bid", refusal.HowMuch, "auction bid <amount>")
			return true, nil
		}

		minBid := currentAuction.HighestBid + 1
		if minBid == 0 {
			minBid = currentAuction.MinimumBid
		}

		amt, _ := strconv.Atoi(args[1])
		if amt < minBid {
			user.SendText(messaging.CategoryRefusal, fmt.Sprintf(`You must bid at least <ansi fg="gold">%s gold</ansi>.`, util.FormatNumber(minBid)))
			return true, nil
		}

		// Bid owns the whole money path: it checks the bank, escrows the gold,
		// refunds the previous high bidder and emits the BankChange event.
		//
		// Do NOT add a balance pre-check or a debit here. This block used to do
		// both, against Character.Gold, and both were wrong. Auctions are
		// bank-only by design -- Bid debits the bank, refundUser refunds to the
		// bank, and the seller payout lands in the bank -- so a carried-gold
		// check locked out anyone whose money was banked, and the extra
		// `Character.Gold -= amt` charged a winning bidder TWICE, from two
		// different pools. Because refunds only ever return to the bank, the
		// carried-gold half was destroyed outright. See TestAuctionsAreBankOnly.
		if err := mod.auctionMgr.Bid(user.UserId, amt); err != nil {
			if errors.Is(err, errBidderNotFound) {
				refusal.Failed(user, "bid", err, "userId", user.UserId)
			} else {
				user.SendText(messaging.CategoryRefusal, err.Error())
			}
			return true, nil
		}

		// Broadcast the bid
		broadcastAuction("auctions/auction-bid", currentAuction, onlineReaders())

		sellerName := currentAuction.SellerName
		buyerName := currentAuction.HighestBidderName
		if currentAuction.Anonymous {
			sellerName = `Someone`
			buyerName = `Someone`
		}

		events.AddToQueue(AuctionUpdate{
			State:           `BID`,
			ItemName:        currentAuction.ItemData.NameComplex(),
			ItemDescription: currentAuction.ItemData.GetSpec().Description,
			SellerName:      sellerName,
			BuyerName:       buyerName,
			BidAmount:       currentAuction.HighestBid,
		})

		return true, nil
	}

	// If there is already an auction happening, abort this attempt.
	if currentAuction != nil {
		user.SendText(messaging.CategoryRefusal, `There is already an auction in progress.`)
		return true, nil
	}

	// Check whether the user has an item in their inventory that matches
	// The let-go lookup: an ordinary copy before quest gear (#940).
	matchItem, found := user.Character.FindInBackpackToLetGo(rest)

	if !found {
		refusal.NotCarrying(user, rest)
		return true, nil
	}

	// Trivial items can't be listed — keeps clutter (and cheap shopkeeper
	// relists) off the block.
	if tooTrivialToAuction(matchItem) {
		user.SendText(messaging.CategoryRefusal,
			fmt.Sprintf(`The <ansi fg="item">%s</ansi> is too trivial to interest the auction house.`, matchItem.DisplayName()))
		return true, nil
	}

	// A hot stolen bauble (docs/baubles Phase 6c) cannot be sold in the open
	// while it is still being looked for; that is what fences are for.
	if auctionRefusesStolen(matchItem, room.Zone) {
		user.SendText(messaging.CategoryRefusal,
			fmt.Sprintf(`The auction house will not list the <ansi fg="item">%s</ansi>: it was reported stolen, and not long ago.`, matchItem.DisplayName()))
		return true, nil
	}

	cmdPrompt, _ := user.StartPrompt(`auction`, rest)
	if cmdPrompt == nil {
		return true, nil // refused in a fight; StartPrompt said why (plan 3c O1)
	}
	cmdPrompt.NonModal = true
	questionConfirm := cmdPrompt.AskConfirm(`Auction your `+matchItem.NameComplex()+`?`, `Yes, auction it`, `No`)
	if !questionConfirm.Done {
		user.SendText(messaging.CategoryScreen, menu.Render(*questionConfirm.Menu, user.WrapWidth()))
		return true, nil
	}

	if questionConfirm.Response != `yes` {
		user.SendText(messaging.CategorySystem, `Aborting auction`)
		user.ClearPrompt()
		return true, nil
	}

	questionAmount := cmdPrompt.Ask(`Set a buyout (buy-it-now) price in gold?`, []string{})
	if !questionAmount.Done {
		return true, nil
	}

	amt, _ := strconv.Atoi(questionAmount.Response)
	if amt < 1 {
		user.SendText(messaging.CategoryRefusal, `Aborting auction`)
		user.ClearPrompt()
		return true, nil
	}

	user.ClearPrompt()

	// Quest gear never goes on the block (#940): it fades as it leaves the
	// seller's hands, which is only where StartAuction would have listed it.
	// A listing that could not start leaves it with the seller, as it leaves
	// any item.
	if matchItem.IsQuestGiven() {
		if mod.auctionMgr.CanStartAuction(user.UserId) {
			actions.VanishQuestGiven(user.Character, user.UserId, 0, matchItem, nil)
		} else {
			user.SendText(messaging.CategoryRefusal, `There is already an auction in progress.`)
		}
		return true, nil
	}

	user.SendText(messaging.CategorySystem, fmt.Sprintf("Auctioning your <ansi fg=\"item\">%s</ansi>: buyout <ansi fg=\"gold\">%s gold</ansi>, reserve <ansi fg=\"gold\">%s gold</ansi>.", matchItem.DisplayName(), util.FormatNumber(amt), util.FormatNumber(reserveFrom(amt, auctionReservePct))))

	duration := 60
	if dur, ok := mod.plug.Config.Get(`DurationSeconds`).(int); ok {
		duration = dur
	}

	anonymous := false
	if anon, ok := mod.plug.Config.Get(`Anonymous`).(bool); ok {
		anonymous = anon
	}

	if mod.auctionMgr.StartAuction(matchItem, user.UserId, amt, duration, anonymous) {
		user.Character.RemoveItem(matchItem)

		events.AddToQueue(events.ItemOwnership{
			UserId: user.UserId,
			Item:   matchItem,
			Gained: false,
		})

	}

	return true, nil
}

// storageSeizedHandler enqueues a seized storage item for the auction block. It
// runs on the event queue (same goroutine as newRoundHandler), so no locking.
func (mod *AuctionsModule) storageSeizedHandler(e events.Event) events.ListenerReturn {
	evt, ok := e.(events.StorageItemSeized)
	if !ok {
		return events.Continue
	}
	count := max(evt.Count, 1)
	mod.auctionMgr.SeizedQueue = append(mod.auctionMgr.SeizedQueue, SeizedLot{
		Item:          evt.Item,
		Count:         count,
		ExOwnerUserId: evt.UserId,
		Owed:          evt.Owed,
	})
	return events.Continue
}

func (mod *AuctionsModule) newRoundHandler(e events.Event) events.ListenerReturn {

	evt := e.(events.NewRound)

	auctionNow := mod.auctionMgr.GetCurrentAuction()
	if auctionNow == nil {
		mod.drainSeizedQueue(mod.seizedLotDuration())
		auctionNow = mod.auctionMgr.GetCurrentAuction()
		if auctionNow == nil {
			return events.Continue
		}
		// A freshly-listed seized lot; players see it via the normal reminder
		// broadcast on subsequent rounds. Nothing else to do this tick.
		return events.Continue
	}

	if auctionNow.IsEnded() {

		mod.auctionMgr.EndAuction()

		auctionNow.LastUpdate = evt.TimeNow

		broadcastAuction("auctions/auction-end", auctionNow, onlineReaders())

		// Give the item to the winner and let them know. An NPC win counts as
		// sold too (HighestBidUserId is 0 for an NPC — the item sinks below).
		// Seized lots take a dedicated path (lien settlement, stack delivery,
		// dispose-if-unsold); all other lots use the standard resolution.
		if auctionNow.Seized {
			mod.resolveSeizedLot(auctionNow)
		} else if auctionNow.HighestBidUserId > 0 || auctionNow.HighestBidIsNPC {

			if user := getUser(auctionNow.HighestBidUserId); user != nil {
				if deliverWonItem(user, auctionNow.ItemData) {

					msg := fmt.Sprintf(`<ansi fg="yellow">You have won the auction for the <ansi fg="item">%s</ansi>! It has been added to your backpack.</ansi>`, auctionNow.ItemData.DisplayName())
					user.SendText(messaging.CategorySystem, msg)
				} else {
					user.SendText(messaging.CategorySystem, `<ansi fg="yellow">`+wonByMailNote(auctionNow.ItemData)+`</ansi>`)
				}
			} else {

				msg := fmt.Sprintf(`You won the auction for the <ansi fg="item">%s</ansi> while you were offline.`, auctionNow.ItemData.DisplayName())

				users.SearchOfflineUsers(func(u *users.UserRecord) bool {
					if u.UserId == auctionNow.HighestBidUserId {
						user = u
						return false
					}
					return true
				})

				if user != nil {
					user.Inbox.Add(
						users.Message{
							FromName: `Auction System`,
							Message:  msg,
							Item:     &auctionNow.ItemData,
						},
					)
					users.SaveUser(user)
				}

			}

			if auctionNow.SellerUserId > 0 {

				// The winner already paid at bid time (escrow). The held gold
				// settles to the seller minus the house commission (a gold sink).
				payout := auctionNow.HighestBid - commissionFor(auctionNow.HighestBid, auctionCommissionPct)

				msg := fmt.Sprintf(`Your auction of the <ansi fg="item">%s</ansi> has ended. The highest bid was made by <ansi fg="username">%s</ansi> for <ansi fg="gold">%s gold</ansi> (after the auction house's cut).`, auctionNow.ItemData.DisplayName(), auctionNow.HighestBidderName, util.FormatNumber(payout))

				if sellerUser := users.GetByUserId(auctionNow.SellerUserId); sellerUser != nil {
					sellerUser.Character.Bank += payout
					sellerUser.SendText(messaging.CategorySystem, `<ansi fg="yellow">`+msg+`</ansi>`)

					events.AddToQueue(events.EquipmentChange{
						UserId:     sellerUser.UserId,
						BankChange: payout,
					})

				} else {

					msg := fmt.Sprintf(`Your auction of the <ansi fg="item">%s</ansi> has ended while you were offline. The highest bid was made by <ansi fg="username">%s</ansi> for <ansi fg="gold">%s gold</ansi> (after the auction house's cut).`, auctionNow.ItemData.DisplayName(), auctionNow.HighestBidderName, util.FormatNumber(payout))

					users.SearchOfflineUsers(func(u *users.UserRecord) bool {
						if u.UserId == auctionNow.SellerUserId {
							sellerUser = u
							return false
						}
						return true
					})

					if sellerUser != nil {
						// Gold only — the item went to the winner (do NOT re-attach it).
						sellerUser.Inbox.Add(
							users.Message{
								FromName: `Auction System`,
								Message:  msg,
								Gold:     payout,
							},
						)
						users.SaveUser(sellerUser)
					}

				}
			}

			// An NPC winner takes the item out of circulation — a flavored sink
			// (per-archetype phrase). Broadcast it.
			if auctionNow.HighestBidIsNPC {
				flavor := "for their collection"
				if b := buyerByName(auctionNow.HighestBidderName); b != nil {
					flavor = b.Flavor()
					if r, ok := b.(auctionWinReceiver); ok {
						r.Receive(auctionNow.ItemData) // shopkeeper relists; others no-op sink
					}
				}
				for _, uid := range users.GetOnlineUserIds() {
					if u := users.GetByUserId(uid); u != nil {
						if on := u.GetConfigOption(`auction`); on == nil || on.(bool) {
							u.SendText(messaging.CategoryBroadcast, fmt.Sprintf(`<ansi fg="yellow"><ansi fg="username">%s</ansi> has acquired the <ansi fg="item">%s</ansi> %s.</ansi>`, auctionNow.HighestBidderName, auctionNow.ItemData.DisplayName(), flavor))
						}
					}
				}
			}

		} else if auctionNow.SellerUserId > 0 {

			// No bids: reliably return the item to the seller (online or offline)
			// — bank storage if there's room, else the inbox. Never lost.
			returnUnsoldItem(auctionNow.SellerUserId, auctionNow.ItemData)

			for _, uid := range users.GetOnlineUserIds() {
				if uid == auctionNow.SellerUserId {
					continue
				}
				if u := users.GetByUserId(uid); u != nil {
					auctionOn := u.GetConfigOption(`auction`)
					if auctionOn == nil || auctionOn.(bool) {
						msg := fmt.Sprintf(`<ansi fg="yellow">The auction for the <ansi fg="item">%s</ansi> has ended without a winner. It has been returned to the seller.</ansi>`, auctionNow.ItemData.DisplayName())
						u.SendText(messaging.CategoryBroadcast, msg)
					}
				}
			}

		}

		sellerName := auctionNow.SellerName
		buyerName := auctionNow.HighestBidderName
		if auctionNow.Anonymous {
			sellerName = `(Anonymous)`
			buyerName = `(Anonymous)`
		}

		events.AddToQueue(AuctionUpdate{
			State:           `END`,
			ItemName:        auctionNow.ItemData.NameComplex(),
			ItemDescription: auctionNow.ItemData.GetSpec().Description,
			SellerName:      sellerName,
			BuyerName:       buyerName,
			BidAmount:       auctionNow.HighestBid,
		})

	} else if auctionNow.LastUpdate.IsZero() {

		auctionNow.LastUpdate = evt.TimeNow

		broadcastAuction("auctions/auction-start", auctionNow, onlineReaders())

		sellerName := auctionNow.SellerName
		buyerName := auctionNow.HighestBidderName
		if auctionNow.Anonymous {
			sellerName = `(Anonymous)`
			buyerName = `(Anonymous)`
		}

		events.AddToQueue(AuctionUpdate{
			State:           `START`,
			ItemName:        auctionNow.ItemData.NameComplex(),
			ItemDescription: auctionNow.ItemData.GetSpec().Description,
			SellerName:      sellerName,
			BuyerName:       buyerName,
			BidAmount:       auctionNow.HighestBid,
		})

	} else if time.Since(auctionNow.LastUpdate) > time.Second*time.Duration(mod.plug.Config.Get(`UpdateSeconds`).(int)) {

		auctionNow.LastUpdate = evt.TimeNow

		// Living-world NPC buyers: regen wallets, then maybe place a competing bid
		// (before the update broadcast so it reflects the new bid).
		if npcBuyersEnabled && auctionNow.BuyoutPrice > 0 {
			for _, b := range npcBuyers {
				if w := b.Wallet(); w != nil {
					w.Regen(collectorRegenPerTick)
				}
			}
			if util.Rand(100) < npcBidChancePct {
				if b, bid, ok := nextNpcBid(npcBuyers, auctionNow.ItemData, auctionNow.HighestBid, auctionNow.MinimumBid, auctionNow.HighestBidderName, auctionNow.HighestBidIsNPC); ok {
					mod.auctionMgr.npcBid(b, bid)
				}
			}
		}

		broadcastAuction("auctions/auction-update", auctionNow, onlineReaders())

		sellerName := auctionNow.SellerName
		buyerName := auctionNow.HighestBidderName
		if auctionNow.Anonymous {
			sellerName = `(Anonymous)`
			buyerName = `(Anonymous)`
		}

		events.AddToQueue(AuctionUpdate{
			State:           `REMINDER`,
			ItemName:        auctionNow.ItemData.NameComplex(),
			ItemDescription: auctionNow.ItemData.GetSpec().Description,
			SellerName:      sellerName,
			BuyerName:       buyerName,
			BidAmount:       auctionNow.HighestBid,
		})

	}

	return events.Continue
}

// SeizedLot is a stored item seized from a player who couldn't pay bank-storage
// rent, waiting for a free auction block. It lists anonymously; sale proceeds
// settle a lien (Owed) with the surplus returning to the ex-owner.
type SeizedLot struct {
	Item          items.Item `yaml:"Item"`
	Count         int        `yaml:"Count"`         // >=1; winner receives all Count units
	ExOwnerUserId int        `yaml:"ExOwnerUserId"` // surplus after the lien returns here
	Owed          int        `yaml:"Owed"`          // the lien — unpaid rent to recoup from the sale
}

type AuctionManager struct {
	ActiveAuction   *AuctionItem `yaml:"ActiveAuction,omitempty"`
	maxHistoryItems int
	PastAuctions    []PastAuctionItem `yaml:"PastAuctions,omitempty"`
	WalletBalances  map[string]int    `yaml:"WalletBalances,omitempty"` // NPC persona name -> wallet balance
	SeizedQueue     []SeizedLot       `yaml:"SeizedQueue,omitempty"`    // storage seizures awaiting a free block
}

type AuctionItem struct {
	ItemData          items.Item
	SellerUserId      int
	SellerName        string
	Anonymous         bool
	EndTime           time.Time
	BuyoutPrice       int // seller-set buy-it-now; reserve/min-bid derive from this
	MinimumBid        int // the reserve — derived as BuyoutPrice * auctionReservePct
	HighestBid        int
	HighestBidUserId  int
	HighestBidderName string
	HighestBidIsNPC   bool // sentinel: high bid is an NPC (HighestBidUserId==0, name in HighestBidderName)
	// NpcBound{Zone,MobId,RoomId} record the real shop a shopkeeper high bidder
	// escrowed against, so a refund/relist survives a restart (the shopkeeper's
	// in-memory binding is lost on reload). Empty zone = no shopkeeper binding.
	NpcBoundZone   string `yaml:"NpcBoundZone,omitempty"`
	NpcBoundMobId  int    `yaml:"NpcBoundMobId,omitempty"`
	NpcBoundRoomId int    `yaml:"NpcBoundRoomId,omitempty"`
	LastUpdate     time.Time
	// Seized-lot fields (storage-seizure auction, econ #4). Seized lots list
	// anonymously; the surplus after OwedLien settles to SellerUserId (ex-owner),
	// and the winner receives SeizedCount units.
	Seized      bool `yaml:"Seized,omitempty"`
	OwedLien    int  `yaml:"OwedLien,omitempty"`
	SeizedCount int  `yaml:"SeizedCount,omitempty"`
}

type PastAuctionItem struct {
	ItemName   string
	WinningBid int
	Anonymous  bool
	SellerName string
	BuyerName  string
	EndTime    time.Time
}

func (a *AuctionItem) IsEnded() bool {
	return time.Now().After(a.EndTime)
}

// errBidderNotFound is Bid's error when the bidder's record cannot be found.
// It is a server fault, so the caller logs it through refusal.Failed rather
// than showing its text to the player.
var errBidderNotFound = errors.New("bidder not found")

// getUser is the auctions package's user lookup, overridable in tests. Defaults
// to the live users.GetByUserId.
var getUser = users.GetByUserId

// auctionReservePct / auctionCommissionPct are the reserve and house-commission
// fractions. Defaults here; overridden from plugin config in load().
var (
	auctionReservePct    = 0.25
	auctionCommissionPct = 0.05
	// auctionMinListValue is the minimum intrinsic item value (spec.Value) a
	// player may list on the block; below it the item is too trivial to auction
	// (also keeps trivia out of the shopkeeper's relist stock). 0 disables the
	// floor. Overridden from AuctionMinListValue plugin config in load().
	auctionMinListValue = 100
)

// tooTrivialToAuction reports whether an item's intrinsic value falls below the
// minimum listable value. Gates on spec.Value (not the seller's buyout) so a
// high buyout on junk can't bypass the floor.
func tooTrivialToAuction(item items.Item) bool {
	return auctionMinListValue > 0 && item.GetSpec().Value < auctionMinListValue
}

// auctionClock is the clock for a stolen bauble's heat. A variable for
// tests.
var auctionClock = time.Now

// auctionRefusesStolen reports whether the house turns item away as a
// stolen bauble hot where it is being listed from (zone; baubles.Record.HotIn:
// stolen lately, in this area). Listed from elsewhere it is just a trinket.
func auctionRefusesStolen(item items.Item, zone string) bool {
	return baubles.ItemIsHotIn(item, zone, auctionClock())
}

// reserveFrom derives the reserve / minimum bid from a buyout price. Floors at 1.
func reserveFrom(buyout int, pct float64) int {
	r := max(int(float64(buyout)*pct), 1)
	return r
}

// commissionFor is the house cut of a sale (a gold sink). Rounds down.
func commissionFor(bid int, pct float64) int {
	return int(float64(bid) * pct)
}

// seizedLotDuration is the block time for a seized lot — the same DurationSeconds
// player lots use (default 60). Tolerates a nil plug for tests.
func (mod *AuctionsModule) seizedLotDuration() int {
	if mod.plug != nil {
		if dur, ok := mod.plug.Config.Get(`DurationSeconds`).(int); ok && dur > 0 {
			return dur
		}
	}
	return 60
}

// drainSeizedQueue lists the front seized lot if the block is free. Lists
// directly (not via StartAuction) because the ex-owner may be offline by now.
func (mod *AuctionsModule) drainSeizedQueue(durationSeconds int) {
	if mod.auctionMgr.ActiveAuction != nil || len(mod.auctionMgr.SeizedQueue) == 0 {
		return
	}
	lot := mod.auctionMgr.SeizedQueue[0]
	mod.auctionMgr.SeizedQueue = mod.auctionMgr.SeizedQueue[1:]

	count := max(lot.Count, 1)
	buyout := max(lot.Item.GetSpec().Value*count, 1)

	// Ex-owner name only for records; Anonymous hides it on the block anyway.
	sellerName := ``
	if u := getUser(lot.ExOwnerUserId); u != nil {
		sellerName = u.Character.Name
	}

	mod.auctionMgr.ActiveAuction = &AuctionItem{
		ItemData:          lot.Item,
		SellerUserId:      lot.ExOwnerUserId,
		SellerName:        sellerName,
		Anonymous:         true,
		EndTime:           time.Now().Add(time.Second * time.Duration(durationSeconds)),
		BuyoutPrice:       buyout,
		MinimumBid:        reserveFrom(buyout, auctionReservePct),
		HighestBid:        0,
		HighestBidUserId:  0,
		HighestBidderName: ``,
		Seized:            true,
		OwedLien:          lot.Owed,
		SeizedCount:       count,
	}
}

// deliverWonItem is the one delivery rule for a lot won at auction by an
// online player, regular or seized (owner 2026-12-10): into the winner's pack,
// or into their mailbox with a note when the pack refuses it. It reports
// whether the pack took it; the caller tells the winner once per lot.
func deliverWonItem(winner *users.UserRecord, item items.Item) bool {
	if acquire.AcquireItem(winner, item, acquire.AcquireAuction) {
		return true
	}
	winner.Inbox.Add(users.Message{
		FromName: `Auction System`,
		Message:  wonByMailNote(item),
		Item:     &item,
	})
	return false
}

// wonByMailNote is the note for a won lot the pack could not take.
func wonByMailNote(item items.Item) string {
	return fmt.Sprintf(`You won the auction for <ansi fg="item">%s</ansi>, but your pack was full. It was sent to your mailbox.`, item.DisplayName())
}

// resolveSeizedLot settles a seized lot at end-of-auction: deliver the stack to
// the winner (player or NPC), recoup the lien and return the surplus to the
// ex-owner, or dispose the item if it drew no bids. Mirrors the normal
// resolution but with lien math, Count-aware delivery, and dispose-on-unsold.
func (mod *AuctionsModule) resolveSeizedLot(a *AuctionItem) {
	sold := a.HighestBidUserId > 0 || a.HighestBidIsNPC

	if !sold {
		// No bids — dispose (do NOT return to storage; that would re-trigger the debt).
		if u := getUser(a.SellerUserId); u != nil {
			u.Inbox.Add(users.Message{
				FromName: `Auction System`,
				Message:  fmt.Sprintf(`Your seized <ansi fg="item">%s</ansi> found no buyer at auction and was disposed.`, a.ItemData.DisplayName()),
			})
			u.SendText(messaging.CategorySystem, fmt.Sprintf(`<ansi fg="yellow">Your seized <ansi fg="item">%s</ansi> found no buyer and was disposed.</ansi>`, a.ItemData.DisplayName()))
		} else {
			users.SearchOfflineUsers(func(u *users.UserRecord) bool {
				if u.UserId == a.SellerUserId {
					u.Inbox.Add(users.Message{
						FromName: `Auction System`,
						Message:  fmt.Sprintf(`Your seized %s found no buyer at auction and was disposed.`, a.ItemData.DisplayName()),
					})
					users.SaveUser(u)
					return false
				}
				return true
			})
		}
		return
	}

	count := max(a.SeizedCount, 1)

	// Deliver Count units to a player winner (NPC winner: item sinks/relists below).
	if a.HighestBidUserId > 0 {
		if winner := getUser(a.HighestBidUserId); winner != nil {
			// The winner already paid at bid time, so never silently lose a unit.
			// Each unit takes the one delivery rule (deliverWonItem): the pack,
			// or the mailbox when the pack refuses it.
			mailed := 0
			for n := range count {
				unit := a.ItemData
				if n > 0 {
					unit = unit.SplitCopy() // each unit of a lot is its own copy
				}
				if !deliverWonItem(winner, unit) {
					mailed++
				}
			}
			if mailed < count {
				winner.SendText(messaging.CategorySystem, fmt.Sprintf(`<ansi fg="yellow">You have won the auction for <ansi fg="item">%s</ansi>! It has been added to your backpack.</ansi>`, a.ItemData.DisplayName()))
			}
			if mailed > 0 {
				winner.SendText(messaging.CategorySystem, `<ansi fg="yellow">`+wonByMailNote(a.ItemData)+`</ansi>`)
			}
		} else {
			users.SearchOfflineUsers(func(u *users.UserRecord) bool {
				if u.UserId == a.HighestBidUserId {
					for n := range count {
						unit := a.ItemData
						if n > 0 {
							unit = unit.SplitCopy() // each unit of a lot is its own copy
						}
						u.Inbox.Add(users.Message{
							FromName: `Auction System`,
							Message:  fmt.Sprintf(`You won the auction for <ansi fg="item">%s</ansi> while you were offline.`, a.ItemData.DisplayName()),
							Item:     &unit,
						})
					}
					users.SaveUser(u)
					return false
				}
				return true
			})
		}
	}

	// Lien settlement: surplus after commission + lien returns to the ex-owner.
	afterCommission := a.HighestBid - commissionFor(a.HighestBid, auctionCommissionPct)
	lien := min(a.OwedLien, afterCommission)
	surplus := afterCommission - lien
	if surplus > 0 {
		if seller := getUser(a.SellerUserId); seller != nil {
			seller.Character.Bank += surplus
			events.AddToQueue(events.EquipmentChange{UserId: seller.UserId, BankChange: surplus})
			seller.SendText(messaging.CategorySystem, fmt.Sprintf(`<ansi fg="yellow">Your seized <ansi fg="item">%s</ansi> sold at auction. After the debt and the house's cut, <ansi fg="gold">%s gold</ansi> was returned to your account.</ansi>`, a.ItemData.DisplayName(), util.FormatNumber(surplus)))
		} else {
			users.SearchOfflineUsers(func(u *users.UserRecord) bool {
				if u.UserId == a.SellerUserId {
					u.Inbox.Add(users.Message{
						FromName: `Auction System`,
						Message:  fmt.Sprintf(`Your seized %s sold at auction. After the debt and the house's cut, %s gold was returned to your account.`, a.ItemData.DisplayName(), util.FormatNumber(surplus)),
						Gold:     surplus,
					})
					users.SaveUser(u)
					return false
				}
				return true
			})
		}
	}

	// NPC winner takes the item out of circulation (or a shopkeeper relists it).
	if a.HighestBidIsNPC {
		if b := buyerByName(a.HighestBidderName); b != nil {
			if r, ok := b.(auctionWinReceiver); ok {
				r.Receive(a.ItemData)
			}
		}
	}
}

// CanStartAuction reports whether StartAuction would list a lot for userId
// now: no auction is running and the seller is online. The auction command
// asks it before letting quest gear fade (#940), so the gear fades only where
// a listing would have taken it.
func (am *AuctionManager) CanStartAuction(userId int) bool {
	return am.ActiveAuction == nil && getUser(userId) != nil
}

func (am *AuctionManager) StartAuction(item items.Item, userId int, buyout int, durationSeconds int, anon bool) bool {

	if !am.CanStartAuction(userId) {
		return false
	}

	if u := getUser(userId); u != nil {
		am.ActiveAuction = &AuctionItem{
			ItemData:          item,
			SellerUserId:      userId,
			SellerName:        u.Character.Name,
			Anonymous:         anon,
			EndTime:           time.Now().Add(time.Second * time.Duration(durationSeconds)),
			BuyoutPrice:       buyout,
			MinimumBid:        reserveFrom(buyout, auctionReservePct),
			HighestBid:        0,
			HighestBidUserId:  0,
			HighestBidderName: ``,
		}

		return true
	}

	return false
}

func (am *AuctionManager) GetCurrentAuction() *AuctionItem {
	return am.ActiveAuction
}

func (am *AuctionManager) Bid(userId int, bid int) error {

	if am.ActiveAuction == nil {
		return errors.New("There is not an auction to bid on.")
	}

	if am.ActiveAuction.HighestBidUserId == userId {
		return errors.New("You are already the highest bidder.")
	}

	// Buy-it-now: a bid at/above the buyout caps at buyout and ends the lot.
	buyNow := false
	if am.ActiveAuction.BuyoutPrice > 0 && bid >= am.ActiveAuction.BuyoutPrice {
		bid = am.ActiveAuction.BuyoutPrice
		buyNow = true
	}

	minBid := am.ActiveAuction.MinimumBid
	if am.ActiveAuction.HighestBid > 0 {
		minBid = am.ActiveAuction.HighestBid + 1
	}
	if bid < minBid {
		return fmt.Errorf(`The minimum bid is <ansi fg="gold">%s gold</ansi>`, util.FormatNumber(minBid))
	}

	u := getUser(userId)
	if u == nil {
		return errBidderNotFound
	}
	if u.Character.Bank < bid {
		return fmt.Errorf(`You only have <ansi fg="gold">%s gold</ansi> in the bank.`, util.FormatNumber(u.Character.Bank))
	}

	// Escrow: refund the previous high bidder (user or NPC), then debit this
	// bidder. The held gold (= HighestBid) settles to the seller at resolution.
	am.refundPreviousBidder()
	u.Character.Bank -= bid
	events.AddToQueue(events.EquipmentChange{UserId: u.UserId, BankChange: -bid})

	am.ActiveAuction.HighestBid = bid
	am.ActiveAuction.HighestBidUserId = userId
	am.ActiveAuction.HighestBidIsNPC = false
	am.ActiveAuction.HighestBidderName = u.Character.Name
	am.ActiveAuction.NpcBoundZone, am.ActiveAuction.NpcBoundMobId, am.ActiveAuction.NpcBoundRoomId = "", 0, 0

	if buyNow {
		// End immediately — set just in the past so IsEnded() is unambiguously
		// true on the next resolution tick (avoids equal-instant clock edge cases).
		am.ActiveAuction.EndTime = time.Now().Add(-time.Second)
	}

	return nil
}

// npcBid places a bid for an NPC buyer, escrowing from its wallet and refunding
// whoever held the high bid (user or NPC).
func (am *AuctionManager) npcBid(buyer NpcBuyer, bid int) {
	if am.ActiveAuction == nil {
		return
	}
	am.refundPreviousBidder()
	buyer.Spend(bid)
	am.ActiveAuction.HighestBid = bid
	am.ActiveAuction.HighestBidUserId = 0
	am.ActiveAuction.HighestBidIsNPC = true
	am.ActiveAuction.HighestBidderName = buyer.Name()

	am.ActiveAuction.NpcBoundZone, am.ActiveAuction.NpcBoundMobId, am.ActiveAuction.NpcBoundRoomId = "", 0, 0
	if sb, ok := buyer.(shopBinder); ok {
		if z, m, r, ok2 := sb.BoundShop(); ok2 {
			am.ActiveAuction.NpcBoundZone, am.ActiveAuction.NpcBoundMobId, am.ActiveAuction.NpcBoundRoomId = z, m, r
		}
	}
}

// refundPreviousBidder returns the currently-held escrow to whoever holds the
// high bid — a user (bank) or an NPC (wallet). Safe when there is no bid.
func (am *AuctionManager) refundPreviousBidder() {
	a := am.ActiveAuction
	if a == nil || a.HighestBid <= 0 {
		return
	}
	if a.HighestBidIsNPC {
		if b := buyerByName(a.HighestBidderName); b != nil {
			b.Refund(a.HighestBid)
		}
		return
	}
	if a.HighestBidUserId > 0 {
		refundUser(a.HighestBidUserId, a.HighestBid)
	}
}

// refundUser returns escrowed gold to a bidder, online or offline.
func refundUser(userId int, amount int) {
	if amount <= 0 {
		return
	}
	if u := getUser(userId); u != nil {
		u.Character.Bank += amount
		events.AddToQueue(events.EquipmentChange{UserId: u.UserId, BankChange: amount})
		return
	}
	users.SearchOfflineUsers(func(u *users.UserRecord) bool {
		if u.UserId == userId {
			u.Character.Bank += amount
			users.SaveUser(u)
			return false
		}
		return true
	})
}

// auctionStorageCap bounds how many items an unsold-return pushes into bank
// storage before falling back to the inbox (the storage cap is normally
// room-based, but the seller may be offline / not at a bank).
const auctionStorageCap = 20

// returnUnsoldItem returns an unsold lot to its seller — bank storage if there's
// room, else the inbox. Works whether the seller is online or offline.
func returnUnsoldItem(sellerUserId int, item items.Item) {
	deliver := func(u *users.UserRecord, offline bool) {
		if u.ItemStorage.SlotCount() < auctionStorageCap {
			u.ItemStorage.AddItem(item)
		} else {
			u.Inbox.Add(users.Message{
				FromName: `Auction System`,
				Message:  `Your auction ended with no bids. The item is returned.`,
				Item:     &item,
			})
		}
		if offline {
			users.SaveUser(u)
		}
	}
	if u := getUser(sellerUserId); u != nil {
		deliver(u, false)
		u.SendText(messaging.CategorySystem, `<ansi fg="yellow">Your auction ended with no bids; the item was returned to your bank storage.</ansi>`)
		return
	}
	users.SearchOfflineUsers(func(u *users.UserRecord) bool {
		if u.UserId == sellerUserId {
			deliver(u, true)
			return false
		}
		return true
	})
}

func (am *AuctionManager) EndAuction() {

	if am.ActiveAuction == nil {
		return
	}

	if am.ActiveAuction.HighestBidUserId != 0 {

		am.PastAuctions = append(am.PastAuctions, PastAuctionItem{
			ItemName:   am.ActiveAuction.ItemData.NameComplex(),
			WinningBid: am.ActiveAuction.HighestBid,
			Anonymous:  am.ActiveAuction.Anonymous,
			SellerName: am.ActiveAuction.SellerName,
			BuyerName:  am.ActiveAuction.HighestBidderName,
			EndTime:    am.ActiveAuction.EndTime,
		})

		for len(am.PastAuctions) > am.maxHistoryItems {
			am.PastAuctions = am.PastAuctions[1:]
		}

	}

	am.ActiveAuction = nil

}

func (am *AuctionManager) GetAuctionHistory(totalItems int) []PastAuctionItem {

	if totalItems < 1 {
		return am.PastAuctions
	}

	if totalItems > len(am.PastAuctions) {
		totalItems = len(am.PastAuctions)
	}

	// High bound is the slice end, not totalItems: using totalItems produced
	// an inverted range (e.g. [7:3] for totalItems=3 on a 10-item history).
	return am.PastAuctions[len(am.PastAuctions)-totalItems:]
}

func (am *AuctionManager) GetLastAuction() PastAuctionItem {
	if len(am.PastAuctions) == 0 {
		return PastAuctionItem{}
	}

	return am.PastAuctions[len(am.PastAuctions)-1]
}
