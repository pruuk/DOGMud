package usercommands

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/GoMudEngine/GoMud/internal/acquire"
	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/baubles"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/templates"
	"github.com/GoMudEngine/GoMud/internal/term"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
)

func Storage(rest string, user *users.UserRecord, room *rooms.Room, flags events.EventFlag) (bool, error) {

	if !room.IsStorage {

		user.SendText(messaging.CategoryRefusal, `You are not at a storage location.`+term.CRLFStr)

		// The hint names no container: the player found it by looking, and a
		// hidden one must not be named (spec section 2).
		if len(room.Containers) > 0 {
			user.SendText(messaging.CategoryRefusal, `Try <ansi fg="command">put <item> <container></ansi>.`+term.CRLFStr)
		}

		return true, nil
	}

	// Display storage list (no args, or bare "storage remove" which historically
	// showed the list before args were required).
	if rest == `` || rest == `remove` {

		slots := user.ItemStorage.GetSlots()
		slotNames := []string{}
		for _, slot := range slots {
			name := slot.Item.NameComplex()
			if slot.Count > 1 {
				name = fmt.Sprintf(`%s <ansi fg="uses-left">(x%d)</ansi>`, name, slot.Count)
			}
			slotNames = append(slotNames, name)
		}

		storageTxt, _ := templates.Process("character/storage", slotNames, user.UserId)
		user.SendText(messaging.CategoryScreen, storageTxt)

		return true, nil
	}

	if rest == `add` {
		refusal.Prompt(user, "storage add", refusal.What, "storage add <item>")
		return true, nil
	}

	args := util.SplitButRespectQuotes(strings.ToLower(rest))

	if len(args) < 2 || (args[0] != `add` && args[0] != `remove`) {
		user.SendText(messaging.CategoryUsage, `Try <ansi fg="command">help storage</ansi> for more information about storage.`+term.CRLFStr)
		return true, nil
	}

	action := args[0]
	remaining := args[1:]

	// Parse optional leading quantity: "5 iron-ore", "all iron-ore", "all"
	qty := 1        // default: move 1
	qtyAll := false // true when user said "all"
	nameArgs := remaining

	if len(remaining) > 0 {
		if remaining[0] == `all` {
			qtyAll = true
			nameArgs = remaining[1:] // may be empty (add all) or have a name (add all iron-ore)
		} else if n, err := strconv.Atoi(remaining[0]); err == nil && n > 0 && (len(remaining) > 1 || action != `remove`) {
			// For remove, a number is a quantity only when a name follows.
			// A lone number is a slot: "storage remove 3" (#308).
			qty = n
			nameArgs = remaining[1:]
		}
	}

	itemName := strings.Join(nameArgs, ` `)

	// ------------------------------------------------------------------ ADD
	if action == `add` {

		storageCap := room.StorageCapacity
		if storageCap <= 0 {
			storageCap = 20
		}
		if user.ItemStorage.SlotCount() >= storageCap {
			user.SendText(messaging.CategoryRefusal, `Your storage is full.`)
			return true, nil
		}

		// storage add all — deposit everything from backpack AND component bag
		if qtyAll && itemName == `` {
			allItems := append([]items.Item{}, user.Character.GetAllBackpackItems()...)
			allItems = append(allItems, user.Character.ComponentItems...)

			deposited := 0
			refused := []string{}
			for _, itm := range allItems {
				if user.ItemStorage.SlotCount() >= storageCap {
					break
				}
				if storageRefusesStolen(itm, room) {
					refused = append(refused, itm.DisplayName())
					continue
				}
				if stored, _ := storageAddQuiet(user, itm); stored {
					deposited++
				}
			}
			if deposited > 0 {
				user.SendText(messaging.CategorySystem, fmt.Sprintf(`You placed %d item(s) into storage.`, deposited))
			}
			for _, name := range refused {
				storageSayStolen(user, name)
			}
			return true, nil
		}

		// storage add all iron-ore — deposit all matching units
		if qtyAll {
			deposited, fadedAny := 0, false
			var hot items.Item
			var moved storageMoved
			for {
				if user.ItemStorage.SlotCount() >= storageCap {
					// Filled by this loop (a full store was refused above), so
					// deposited > 0; only a stolen item still needs saying.
					_, _, stolen := storageFindAddable(user, itemName, room)
					hot = stolen
					break
				}
				itm, found, stolen := storageFindAddable(user, itemName, room)
				if !found {
					hot = stolen
					break
				}
				stored, faded := storageAddQuiet(user, itm)
				if faded {
					fadedAny = true
					continue
				}
				if !stored {
					break
				}
				deposited++
				moved.add(itm)
			}
			switch {
			case deposited == 0 && hot.ItemId != 0:
				// the refusal below says why
			case deposited == 0 && fadedAny:
				// each faded copy said so itself
			case deposited == 0:
				refusal.NotCarrying(user, itemName)
			default:
				storageSayPlaced(user, deposited, storageWord(itemName, moved, true))
			}
			if hot.ItemId != 0 {
				storageSayStolen(user, hot.DisplayName())
			}
			return true, nil
		}

		// storage add [N] iron-ore
		if itemName == `` {
			refusal.Prompt(user, "storage add", refusal.What, "storage add <item>")
			return true, nil
		}

		deposited, faded := 0, 0
		var moved storageMoved
		for i := 0; i < qty; i++ {
			if user.ItemStorage.SlotCount() >= storageCap {
				user.SendText(messaging.CategoryRefusal, `Your storage is full.`)
				break
			}
			itm, found, hot := storageFindAddable(user, itemName, room)
			if !found {
				switch {
				case hot.ItemId != 0:
					storageSayStolen(user, hot.DisplayName())
				case deposited > 0:
					user.SendText(messaging.CategorySystem, fmt.Sprintf(`You only had %d to deposit.`, deposited))
				case faded > 0:
					// each faded copy said so itself
				default:
					refusal.NotCarrying(user, itemName)
				}
				break
			}
			stored, fadedNow := storageAddQuiet(user, itm)
			if fadedNow {
				faded++
				continue
			}
			if !stored {
				break
			}
			deposited++
			moved.add(itm)
		}
		if deposited > 0 { // with none, the refusal was sent above
			storageSayPlaced(user, deposited, storageWord(itemName, moved, true))
		}

		return true, nil
	}

	// --------------------------------------------------------------- REMOVE
	// storage remove all — retrieve everything
	if qtyAll && itemName == `` {
		retrieved := 0
		for _, slot := range user.ItemStorage.GetSlots() {
			for i := 0; i < slot.Count; i++ {
				if !storageRemoveQuiet(user, slot.Item) {
					user.SendText(messaging.CategoryRefusal, `You can't carry the rest.`)
					break
				}
				retrieved++
			}
		}
		if retrieved > 0 {
			user.SendText(messaging.CategorySystem, fmt.Sprintf(`You retrieved %d item(s) from storage.`, retrieved))
		}
		return true, nil
	}

	// Support "all.itemname" diku syntax as sugar for "all iron-ore"
	if strings.HasPrefix(itemName, `all.`) {
		qtyAll = true
		itemName = itemName[4:]
	}

	// storage remove all.iron-ore (or "all iron-ore")
	if qtyAll {
		retrieved := 0
		var moved storageMoved
		for {
			itm, found := user.ItemStorage.FindItem(itemName)
			if !found {
				break
			}
			if !storageRemoveQuiet(user, itm) {
				if retrieved > 0 {
					user.SendText(messaging.CategoryRefusal, `You can't carry the rest.`)
				}
				break
			}
			retrieved++
			moved.add(itm)
		}
		if retrieved == 0 {
			refusal.NotInStorage(user, itemName)
		} else {
			storageSayRetrieved(user, retrieved, storageWord(itemName, moved, false))
		}
		return true, nil
	}

	// Numeric slot index: "storage remove 3"
	if itmIdx, err := strconv.Atoi(itemName); err == nil && itmIdx > 0 {
		slots := user.ItemStorage.GetSlots()
		itmIdx-- // convert to 0-based
		if itmIdx >= len(slots) {
			refusal.NotInStorage(user, "")
			return true, nil
		}
		storageRemoveOne(user, slots[itmIdx].Item)
		return true, nil
	}

	// storage remove [N] iron-ore, and storage remove @<uuid>, one of the
	// slot whose stored item has that handle (Storage.FindItem reads it
	// first): the touch deck's Take out line.
	retrieved := 0
	var moved storageMoved
	for i := 0; i < qty; i++ {
		itm, found := user.ItemStorage.FindItem(itemName)
		if !found {
			if retrieved > 0 {
				user.SendText(messaging.CategorySystem, fmt.Sprintf(`You can only retrieve %d from storage.`, retrieved))
			} else {
				refusal.NotInStorage(user, itemName)
			}
			break
		}
		if !storageRemoveOne(user, itm) {
			if retrieved == 0 {
				user.SendText(messaging.CategoryRefusal, `You can't carry that!`)
			} else {
				user.SendText(messaging.CategoryRefusal, `You can't carry the rest.`)
			}
			break
		}
		retrieved++
		moved.add(itm)
	}
	if retrieved > 1 {
		storageSayRetrieved(user, retrieved, storageWord(itemName, moved, false))
	}

	return true, nil
}

// storageMoved tallies the items one storage line moved, for its reply.
type storageMoved struct {
	name  string // the first moved item's DisplayName
	mixed bool   // the moved items do not all share that name
	any   bool
}

// add counts itm as moved.
func (m *storageMoved) add(itm items.Item) {
	name := itm.DisplayName()
	switch {
	case !m.any:
		m.name, m.any = name, true
	case name != m.name:
		m.mixed = true
	}
}

// storageWord is what a storage reply calls the items a line moved, the one
// place that is chosen (review A-003). A handle or a pile ref is never shown:
// the reply names the item. Storage add (byItem, plan 3b-0a Task 8) names the
// item too when every moved item shares one name. Otherwise the reply echoes
// what the player typed, as it always did, so typed `storage remove` lines
// read as on master.
func storageWord(typed string, m storageMoved, byItem bool) string {
	if m.any && (items.IsHandle(typed) || (byItem && !m.mixed)) {
		return m.name
	}
	return typed
}

// storageSayPlaced tells the player n of word (storageWord) went into
// storage.
func storageSayPlaced(user *users.UserRecord, n int, word string) {
	if n == 1 {
		user.SendText(messaging.CategorySystem, fmt.Sprintf(`You placed the <ansi fg="itemname">%s</ansi> into storage.`, word))
		return
	}
	user.SendText(messaging.CategorySystem, fmt.Sprintf(`You placed %d <ansi fg="itemname">%s</ansi> into storage.`, n, word))
}

// storageSayRetrieved tells the player n of word (storageWord, or one slot's
// item name) came out of storage.
func storageSayRetrieved(user *users.UserRecord, n int, word string) {
	if n == 1 {
		user.SendText(messaging.CategorySystem, fmt.Sprintf(`You removed the <ansi fg="itemname">%s</ansi> from storage.`, word))
		return
	}
	user.SendText(messaging.CategorySystem, fmt.Sprintf(`You retrieved %d <ansi fg="itemname">%s</ansi> from storage.`, n, word))
}

// storageNow is the clock for a stolen bauble's heat. A variable for tests.
var storageNow = time.Now

// storageCool reports whether storage in zone at now takes itm rather than
// refusing it as stolen: it is no bauble hot there (baubles.Record.HotIn:
// stolen lately, in this area), which no vault in the area will hold while
// it is still being looked for (docs/baubles Phase 6c). Every storage add
// path reads it.
func storageCool(itm items.Item, zone string, now time.Time) bool {
	return !baubles.ItemIsHotIn(itm, zone, now)
}

// storageTakes reports whether storage add stores itm: it is cool
// (storageCool) and no quest's copy, which storage add fades on the way in
// (#940, storageAddQuiet). The touch deck's Put in lists only such items
// (tkStorable) and its press checks the same (storesPile). Typed storage
// add still finds a quest's copy (storageFindAddable reads storageCool
// alone), so typing it fades the copy as before.
func storageTakes(itm items.Item, zone string, now time.Time) bool {
	return storageCool(itm, zone, now) && !itm.IsQuestGiven()
}

// storageRefusesStolen reports whether storage in room turns itm away now
// as stolen (storageCool).
func storageRefusesStolen(itm items.Item, room *rooms.Room) bool {
	return !storageCool(itm, room.Zone, storageNow())
}

// storageFindAddable finds the item storage add stores, in the backpack,
// then the component bag: a hot stolen bauble is passed over
// (storageCool), so `storage add doll` stores a cool doll when the player
// carries a hot one too. When the only match is hot, found is false and hot
// is that bauble, for the refusal. Both lookups read a handle first, so a
// pile ref (the touch deck's Put in line) finds a copy of its pile in
// either.
func storageFindAddable(user *users.UserRecord, itemName string, room *rooms.Room) (itm items.Item, found bool, hot items.Item) {
	now := storageNow()
	// The let-go lookups: an ordinary copy before quest gear (#940).
	cool := func(i items.Item) bool { return storageCool(i, room.Zone, now) }
	if itm, ok := user.Character.FindInBackpackToLetGoWhere(itemName, cool); ok {
		// An item handle (@uuid) is an explicit pick that bypasses the
		// filter, so the pick is checked itself.
		if !cool(itm) {
			return items.Item{}, false, itm
		}
		return itm, true, items.Item{}
	}
	if itm, ok := user.Character.FindInComponentsToLetGo(itemName); ok {
		return itm, true, items.Item{}
	}
	if stolen, ok := user.Character.FindInBackpack(itemName); ok {
		return items.Item{}, false, stolen // every match is hot
	}
	return items.Item{}, false, items.Item{}
}

// storageSayStolen tells the player why storage turned name away.
func storageSayStolen(user *users.UserRecord, name string) {
	user.SendText(messaging.CategoryRefusal, fmt.Sprintf(`The keepers won't take the <ansi fg="itemname">%s</ansi>: it was reported stolen.`, name))
}

// storageAddQuiet transfers one unit of itm from the player to storage.
// No player-facing message is sent; the caller is expected to print a
// summary. stored is false if RemoveItem fails (item not on player). Quest
// gear is never stored: it fades (#940), with its own line, and faded is
// true; a loop goes on to the next item rather than stopping.
func storageAddQuiet(user *users.UserRecord, itm items.Item) (stored bool, faded bool) {
	if actions.VanishQuestGiven(user.Character, user.UserId, 0, itm, nil) {
		return false, true
	}
	if !user.Character.RemoveItem(itm) {
		return false, false
	}
	user.ItemStorage.AddItem(itm)
	events.AddToQueue(events.ItemOwnership{
		UserId: user.UserId,
		Item:   itm,
		Gained: false,
	})
	return true, false
}

// storageRemoveQuiet transfers one unit of itm from storage to the player.
// No player-facing message is sent; the caller is expected to print a
// summary. Returns false, storage untouched, if storage holds none or the
// player cannot carry it. The player gets the unit Storage.TakeOne hands
// out, a copy with its own id, never the slot's item itself while the slot
// holds more.
func storageRemoveQuiet(user *users.UserRecord, itm items.Item) bool {
	_, ok := storageRemoveQuietUnit(user, itm)
	return ok
}

// storageRemoveQuietUnit is storageRemoveQuiet returning the exact acquired
// unit (with its post-TakeOne / post-Validate UUID) so callers that track
// UUID-bound IngredientChoiceKeys can rebind them 1-to-1 after storage pull.
func storageRemoveQuietUnit(user *users.UserRecord, itm items.Item) (items.Item, bool) {
	unit, undo, ok := user.ItemStorage.TakeOne(itm)
	if !ok {
		return items.Item{}, false
	}
	unit.Validate()
	if !acquire.AcquireItem(user, unit, acquire.AcquireStorage) {
		undo()
		return items.Item{}, false
	}
	return unit, true
}

// storageRemoveOne transfers one unit of itm from storage to the player and
// sends a confirmation message. Returns false if carry capacity blocks it.
func storageRemoveOne(user *users.UserRecord, itm items.Item) bool {
	if !storageRemoveQuiet(user, itm) {
		return false
	}
	storageSayRetrieved(user, 1, itm.DisplayName())
	return true
}
