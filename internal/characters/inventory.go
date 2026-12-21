package characters

import (
	"sort"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/gamelock"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/mutations"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// CarryCapacity returns weight capacity in pounds. When
// carryCapacityOverride is set (Stage 3.4 special mobs), returns it
// directly. Otherwise computes Strength × config multiplier.
func (c *Character) CarryCapacity() float64 {
	if c.carryCapacityOverride > 0 {
		return c.carryCapacityOverride
	}
	bal := configs.GetBalanceConfig()
	base := float64(c.Stats.Strength.ValueAdj) * float64(bal.CarryCapacityMultiplier)
	// Chrysifier's Faithwrought lets a maker haul their whole workshop.
	return base * (1.0 + mutations.GetCarryCapacityMultiplier(c.Mutations))
}

// EncumbranceTier maps a carried weight and a carry capacity onto the
// player-facing burden word and the ansi color it is drawn in.
//
// This lives here, rather than next to either of its callers, because it has
// two of them: the `inventory` command and the `encumbranceQuality` template
// function that puts the same word on the `status` sheet. Two copies of the
// thresholds would drift, and the drift would be invisible (both would render
// a plausible word, just not the same one for the same load).
//
// Deliberately returns a WORD and never a number. Carried weight now prices
// every physical action through costs.EncumbranceMultiplier, which makes it a
// balance value, and balance values are not shown to players.
//
// A capacity of zero or less reports "crushed": that is the correct reading
// for an actor who cannot carry anything, and it also keeps the division
// below safe.
func EncumbranceTier(carried, capacity float64) (label, color string) {
	if capacity <= 0 {
		return "crushed", "magenta-bold"
	}
	switch ratio := carried / capacity; {
	case ratio <= 0.25:
		return "light", "green"
	case ratio <= 0.50:
		return "moderate", "yellow"
	case ratio <= 0.75:
		return "heavy", "red"
	case ratio <= 1.00:
		return "overburdened", "red-bold"
	default:
		return "crushed", "magenta-bold"
	}
}

// GetCarriedWeight returns the total weight of all carried items in pounds
func (c *Character) GetCarriedWeight() float64 {
	// Backpack item weights
	backpackWeight := 0.0
	for _, item := range c.Items {
		backpackWeight += item.GetSpec().GetWeight()
	}
	// Apply Back slot weight reduction to backpack contents
	if c.Equipment.Back.ItemId > 0 {
		reduction := c.Equipment.Back.GetSpec().WeightReduction
		if reduction > 0 && reduction <= 1.0 {
			backpackWeight *= (1.0 - reduction)
		}
	}

	// Component bag item weights
	componentWeight := 0.0
	for _, item := range c.ComponentItems {
		componentWeight += item.GetSpec().GetWeight()
	}
	// Apply ComponentBag weight reduction
	if c.Equipment.ComponentBag.ItemId > 0 {
		reduction := c.Equipment.ComponentBag.GetSpec().WeightReduction
		if reduction > 0 && reduction <= 1.0 {
			componentWeight *= (1.0 - reduction)
		}
	}

	// Potion bandolier item weights
	potionWeight := 0.0
	for _, item := range c.PotionItems {
		potionWeight += item.GetSpec().GetWeight()
	}
	// Apply bandolier weight reduction
	if c.Equipment.Belt.ItemId > 0 {
		beltSpec := c.Equipment.Belt.GetSpec()
		if beltSpec.IsBandolier && beltSpec.WeightReduction > 0 && beltSpec.WeightReduction <= 1.0 {
			potionWeight *= (1.0 - beltSpec.WeightReduction)
		}
	}

	// Equipped item weights (all slots via GetAllItems)
	// Equipped items count at 50% weight — wearing something distributes
	// its load across your body rather than stuffing it in a bag.
	equippedWeight := 0.0
	for _, item := range c.Equipment.GetAllItems() {
		equippedWeight += item.GetSpec().GetWeight() * 0.5
	}

	return backpackWeight + componentWeight + potionWeight + equippedWeight
}

func (c *Character) FindKeyInBackpack(lockId string) (items.Item, bool) {

	lockId = strings.ToLower(lockId)

	for _, itm := range c.GetAllBackpackItems() {
		itmSpec := itm.GetSpec()
		if itmSpec.Type != items.Key {
			continue
		}

		if itmSpec.KeyLockId == lockId {
			return itm, true
		}
	}

	return items.Item{}, false
}

// HasKey reports whether the key ring holds a physical key for lockId, and
// whether it holds the lock's combination as it stands now (Lock.Sequence, the
// one picklock asks for). Every relock gets a new combination, so one learned
// before the lock last relocked, by SetLocked or on its timer, no longer
// counts, and one learned at the current rotation does.
func (c *Character) HasKey(lockId string, lock gamelock.Lock) (hasKey bool, hasSequence bool) {

	return c.GetKey(`key-`+lockId) != ``, c.GetKey(lockId) == lock.Sequence(lockId)
}

func (c *Character) KeyCount() int {
	c.DropStaleLockSolutions()
	return len(c.KeyRing)
}

// GetKey returns a keyring entry: a physical key's item id for "key-<lockId>",
// or the lock solution (complete or partial) learned for lockId. A lock
// solution learned before the server last restarted is gone (owner ruling
// 2026-11-18: a solution is good only until a restart).
func (c *Character) GetKey(lockId string) string {
	c.DropStaleLockSolutions()
	return c.KeyRing[strings.ToLower(lockId)]
}

// SetKey stores a keyring entry, or removes it when sequence is empty. A
// lock solution is stamped with this boot, so the next restart drops it.
func (c *Character) SetKey(lockId string, sequence string) {
	c.DropStaleLockSolutions()
	lockId = strings.ToLower(lockId)
	if len(sequence) == 0 {
		delete(c.KeyRing, lockId)
		return
	}
	c.KeyRing[lockId] = strings.ToUpper(sequence)
	if !isPhysicalKeyEntry(lockId) {
		c.KeyRingBoot = util.BootID()
	}
}

// DropStaleLockSolutions removes every lock solution (complete or partial)
// learned before the server last restarted, keeping physical keys, which do
// not depend on the lock seed. Locks get a new secret seed at every boot
// (util.LockSequence), so an old solution no longer opens anything and must
// not be shown as known.
func (c *Character) DropStaleLockSolutions() {
	if c.KeyRing == nil {
		c.KeyRing = make(map[string]string)
	}
	if c.KeyRingBoot == util.BootID() {
		return
	}
	for lockId := range c.KeyRing {
		if !isPhysicalKeyEntry(lockId) {
			delete(c.KeyRing, lockId)
		}
	}
	c.KeyRingBoot = ``
}

// isPhysicalKeyEntry reports whether a keyring entry records a physical key
// ("key-<lockId>" holding the key's item id) rather than a lock solution.
func isPhysicalKeyEntry(entry string) bool {
	return strings.HasPrefix(entry, `key-`)
}

// GetRandomStealableItem picks a random carried item a thief may take. A
// NeverDrops item never qualifies: it is gear that exists only on its mob, and
// a crit disarm can knock one into the pack (death skips it the same way).
func (c *Character) GetRandomStealableItem() (items.Item, bool) {
	stealable := make([]items.Item, 0, len(c.Items))
	for _, i := range c.Items {
		if !i.GetSpec().NeverDrops {
			stealable = append(stealable, i)
		}
	}
	if len(stealable) == 0 {
		return items.Item{}, false
	}
	return stealable[util.Rand(len(stealable))], true
}

func (c *Character) StoreItem(i items.Item) bool {
	if i.ItemId < 1 {
		return false
	}

	i.Validate()

	// A found bauble someone carries is no longer lying anywhere: it shows no
	// spot, belongs to no household and never vanishes (items/bauble_placement.go).
	i.ClearBaublePlacement()

	// A mob given a treed item joins the item tick (lighting 5e). Harmless
	// when the store below refuses: the tick drops a holder with nothing.
	c.IndexTreedItem(i)

	if !c.CanCarry(i) {
		return false
	}

	// Auto-route component items to the component bag
	iSpec := i.GetSpec()
	if iSpec.IsComponent && c.Equipment.ComponentBag.ItemId > 0 {
		bagSpec := c.Equipment.ComponentBag.GetSpec()
		if bagSpec.BagCapacity > 0 && len(c.ComponentItems) < bagSpec.BagCapacity {
			c.ComponentItems = append(c.ComponentItems, i)
			return true
		}
	}

	// Auto-route potions and throwables to the bandolier
	if (iSpec.Type == items.Potion || (iSpec.Subtype == items.Drinkable && len(iSpec.ConditionIds) > 0) || iSpec.IsThrowable()) && c.Equipment.Belt.ItemId > 0 {
		beltSpec := c.Equipment.Belt.GetSpec()
		// An ambient bandolier (the Vitalis) refuses a potion whose held
		// effect would not help, a spoiled one, or one whose effect a slotted
		// potion already gives (it holds one record per condition, so a second
		// would be a wasted slot that only stacks regen). It goes to the
		// backpack (#794); only one belt is worn, so there is no other
		// bandolier. Ordinary storage bandoliers still take duplicates.
		refused := c.AmbientBandolierRefuses(i, util.GetRoundCount())
		if !refused && beltSpec.IsBandolier && beltSpec.BandolierCapacity > 0 && len(c.PotionItems) < beltSpec.BandolierCapacity {
			c.slotPotion(i)
			return true
		}
	}

	c.Items = append(c.Items, i)

	return true
}

// CanCarry reports whether StoreItem's weight limit admits i: carried weight
// may reach twice carry capacity (overloaded, but possible). A plant asks it
// before quest gear fades, so a target that could not take the item leaves
// it with the thief as it leaves any item (#696, #940).
func (c *Character) CanCarry(i items.Item) bool {
	return c.GetCarriedWeight()+i.GetSpec().GetWeight() <= c.CarryCapacity()*2.0
}

// ReturnToPack puts an item the character was already carrying (one just
// taken off the body) back into its pack. It never refuses: StoreItem's
// weight limit guards against picking up more, not against keeping what the
// character already held, so when StoreItem would refuse the item goes into
// the backpack anyway. Never the ground (owner, 2026-10-06: a disarmed
// weapon stays with its owner).
func (c *Character) ReturnToPack(i items.Item) {
	if i.ItemId < 1 || c.StoreItem(i) {
		return
	}
	c.Items = append(c.Items, i)
	c.IndexTreedItem(i)
}

func (c *Character) RemoveItem(i items.Item) bool {
	for j := len(c.Items) - 1; j >= 0; j-- {
		if c.Items[j].Equals(i) {
			c.Items = append(c.Items[:j], c.Items[j+1:]...)
			return true
		}
	}
	for j := len(c.ComponentItems) - 1; j >= 0; j-- {
		if c.ComponentItems[j].Equals(i) {
			c.ComponentItems = append(c.ComponentItems[:j], c.ComponentItems[j+1:]...)
			return true
		}
	}
	for j := len(c.PotionItems) - 1; j >= 0; j-- {
		if c.PotionItems[j].Equals(i) {
			c.PotionItems = append(c.PotionItems[:j], c.PotionItems[j+1:]...)
			return true
		}
	}
	return false
}

// RemoveItemAt removes the backpack item at idx (c.Items) and reports it, for
// a caller that already holds the index of the copy it means: twins that share
// an id make RemoveItem's search pick the wrong one. Like RemoveItem it only
// deletes from the slice.
func (c *Character) RemoveItemAt(idx int) (items.Item, bool) {
	if idx < 0 || idx >= len(c.Items) {
		return items.Item{}, false
	}
	itm := c.Items[idx]
	c.Items = append(c.Items[:idx], c.Items[idx+1:]...)
	return itm, true
}

// Copies over an existing item with a new item
// Returns true if successfully replaces an item
func (c *Character) UpdateItem(originalItm items.Item, replacement items.Item) bool {
	for j := len(c.Items) - 1; j >= 0; j-- {
		if c.Items[j].Equals(originalItm) {
			// If the number of uses remaining has decremented from the original item
			// The item gets destroyed from existence
			if originalItm.Uses >= 1 && replacement.Uses < 1 {
				c.Items = append(c.Items[:j], c.Items[j+1:]...)
			} else {
				c.Items[j] = replacement
			}
			return true
		}
	}
	return false
}

func (c *Character) UseItem(i items.Item) int {
	for j := len(c.Items) - 1; j >= 0; j-- {
		if c.Items[j].Equals(i) {
			usesLeft := c.Items[j].Uses
			if usesLeft > 0 {
				usesLeft--
			}
			if usesLeft <= 0 {
				c.Items = append(c.Items[:j], c.Items[j+1:]...)
			} else {
				c.Items[j].Uses = usesLeft
				c.Items[j].LastUsedRound = util.GetRoundCount()
			}

			return usesLeft
		}
	}

	return 0
}

// FindInPotions searches the bandolier for a matching potion, oldest first.
func (c *Character) FindInPotions(itemName string) (items.Item, bool) {
	return c.FindInPotionsWhere(itemName, nil)
}

// FindInPotionsWhere is FindInPotions over only the bandolier items that
// keep() accepts (nil keep = no filter), the bandolier twin of
// FindInBackpackWhere: the food body wants the oldest edible match, not the
// oldest match. N.item and item#N count within keep(), oldest first.
func (c *Character) FindInPotionsWhere(itemName string, keep func(items.Item) bool) (items.Item, bool) {
	if itemName == `` || len(c.PotionItems) == 0 {
		return items.Item{}, false
	}

	// Handle-first, as FindInBackpackWhere does: the web client's Bandolier
	// tab sends "quaff @<uuid>", which names one exact instance and must
	// never fall through to name matching.
	if match, _, ok := c.handleMatch(itemName); ok {
		for _, item := range c.PotionItems {
			if match(item) && (keep == nil || keep(item)) {
				return item, true
			}
		}
		return items.Item{}, false
	}

	// An explicit N. counts over the list: the match below sees one item at a
	// time, so it would only ever find a first.
	if _, n := util.GetMatchNumber(itemName); n > 1 {
		pool := make([]items.Item, 0, len(c.PotionItems))
		for _, item := range c.PotionItems {
			if keep == nil || keep(item) {
				pool = append(pool, item)
			}
		}
		sort.SliceStable(pool, func(a, b int) bool { return pool[a].CraftedRound < pool[b].CraftedRound })
		closeMatch, fullMatch := items.FindMatchIn(itemName, pool...)
		if fullMatch.ItemId != 0 {
			return fullMatch, true
		}
		return closeMatch, closeMatch.ItemId != 0
	}

	// Best name match first (items.ContainsRank: whole word, word start,
	// mid-word, #865), and within one rank the oldest (lowest CraftedRound)
	// wins, the deliberate consumption priority.
	typed, _ := util.GetMatchNumber(itemName) // "1.pot" ranks by "pot"
	oldestIdx := -1
	bestRank := 3
	var oldestRound uint64 = ^uint64(0)

	for idx := range c.PotionItems {
		if keep != nil && !keep(c.PotionItems[idx]) {
			continue
		}
		closeMatch, fullMatch := items.FindMatchIn(itemName, c.PotionItems[idx])
		matched := fullMatch.ItemId != 0 || closeMatch.ItemId != 0
		if !matched {
			continue
		}
		rank := c.PotionItems[idx].ContainsRank(typed)
		if rank < bestRank || (rank == bestRank && c.PotionItems[idx].CraftedRound < oldestRound) {
			oldestIdx = idx
			bestRank = rank
			oldestRound = c.PotionItems[idx].CraftedRound
		}
	}

	if oldestIdx >= 0 {
		return c.PotionItems[oldestIdx], true
	}

	return items.Item{}, false
}

// UseItemFromPotions consumes a potion from the bandolier.
func (c *Character) UseItemFromPotions(i items.Item) int {
	for j := len(c.PotionItems) - 1; j >= 0; j-- {
		if c.PotionItems[j].Equals(i) {
			usesLeft := c.PotionItems[j].Uses
			if usesLeft > 0 {
				usesLeft--
			}
			if usesLeft <= 0 {
				c.PotionItems = append(c.PotionItems[:j], c.PotionItems[j+1:]...)
			} else {
				c.PotionItems[j].Uses = usesLeft
				c.PotionItems[j].LastUsedRound = util.GetRoundCount()
			}
			return usesLeft
		}
	}
	return 0
}

// FindInComponents searches the component bag, a pile ref first
// (FindInComponentsWhere).
func (c *Character) FindInComponents(itemName string) (items.Item, bool) {
	return c.FindInComponentsWhere(itemName, nil)
}

func (c *Character) FindInBackpack(itemName string) (items.Item, bool) {
	return c.FindInBackpackWhere(itemName, nil)
}

// FindInBackpackWhere resolves itemName against only the backpack items that
// keep() accepts (nil keep = no filter), so a command can prefer targets it
// can actually act on: `wear stillwater` lands on the wearable pendant, not
// the raw pearl that happens to share the noun (2026-04-25 papercut).
// Callers should fall back to the unfiltered FindInBackpack when the
// filtered pass misses, so the classic flavor rejections still fire when the
// only match genuinely is the wrong kind of item.
//
// A handle (UUID) reference is an explicit instance pick and bypasses the
// filter; a pile ref (items.PileRef) names any copy, so the filter picks
// among them. N.item / item#N disambiguation counts within the FILTERED set:
// `eat 2.bread` means the second edible bread.
func (c *Character) FindInBackpackWhere(itemName string, keep func(items.Item) bool) (items.Item, bool) {

	if itemName == `` {
		return items.Item{}, false
	}

	// Handle-first: resolve an exact item instance by opaque handle (UUID)
	// against the backpack only, or a copy of a pile (items.PileRef).
	// Owner-scoped by construction.
	if match, pile, ok := c.handleMatch(itemName); ok {
		for _, item := range c.Items {
			if match(item) && (!pile || keep == nil || keep(item)) {
				return item, true
			}
		}
		return items.Item{}, false
	}

	pool := c.Items
	if keep != nil {
		pool = make([]items.Item, 0, len(c.Items))
		for _, item := range c.Items {
			if keep(item) {
				pool = append(pool, item)
			}
		}
	}

	closeMatchItem, matchItem := items.FindMatchIn(itemName, pool...)

	if matchItem.ItemId != 0 {
		return matchItem, true
	}

	if closeMatchItem.ItemId != 0 {
		return closeMatchItem, true
	}

	return items.Item{}, false
}

func (c *Character) FindOnBody(itemName string) (items.Item, bool) {

	if itemName == `` {
		return items.Item{}, false
	}

	// Handle-first: resolve an exact worn item instance by opaque handle (UUID).
	if match, _, ok := c.handleMatch(itemName); ok {
		for _, item := range c.GetAllWornItems() {
			if match(item) {
				return item, true
			}
		}
		return items.Item{}, false
	}

	slots := c.Equipment.AllSlots()
	matchItems := make([]items.Item, 0, len(slots))
	for _, s := range slots {
		matchItems = append(matchItems, *s.Item)
	}
	partialMatch, fullMatch := items.FindMatchIn(itemName, matchItems...)

	if fullMatch.ItemId != 0 {
		return fullMatch, true
	}

	if partialMatch.ItemId != 0 {
		return partialMatch, true
	}

	return items.Item{}, false
}

// The words FindItem says a carried item is in (its source), the same for a
// name and for a handle: look prints them ("You look at the Firebomb in your
// bandolier:") and salvage takes only an item in the first two.
const (
	InBackpack     = "in your backpack"
	InBandolier    = "in your bandolier"
	InComponentBag = "in your component bag"
)

// FindItem searches backpack, bandolier and equipped items as a single pool
// for disambiguation. Returns the item, where it is (InBackpack and its
// siblings, or the worn slot: "wielded", "worn - head"), and whether found. A
// handle (items.ParseHandle) is read first, over the same pool and then the
// component bag's contents, which a name never reaches.
func (c *Character) FindItem(itemName string) (items.Item, string, bool) {
	if itemName == "" {
		return items.Item{}, "", false
	}

	// Build combined pool of all items with source labels
	type candidate struct {
		item   items.Item
		source string
	}
	var pool []candidate

	for _, item := range c.Items {
		if item.ItemId > 0 {
			pool = append(pool, candidate{item, InBackpack})
		}
	}

	for _, item := range c.PotionItems {
		if item.ItemId > 0 {
			pool = append(pool, candidate{item, InBandolier})
		}
	}

	slotItems := []struct {
		item   items.Item
		source string
	}{
		{c.Equipment.Weapon, "wielded"},
		{c.Equipment.Offhand, "offhand"},
		{c.Equipment.ExtraArm1, "arm 3"},
		{c.Equipment.ExtraArm2, "arm 4"},
		{c.Equipment.ExtraArm3, "arm 5"},
		{c.Equipment.ExtraArm4, "arm 6"},
		{c.Equipment.Head, "worn - head"},
		{c.Equipment.Neck, "worn - neck"},
		{c.Equipment.Shoulders, "worn - shoulders"},
		{c.Equipment.Body, "worn - body"},
		{c.Equipment.Back, "worn - back"},
		{c.Equipment.Belt, "worn - belt"},
		{c.Equipment.Wrist1, "worn - wrist 1"},
		{c.Equipment.Wrist2, "worn - wrist 2"},
		{c.Equipment.ExtraWrist1, "worn - wrist 3"},
		{c.Equipment.ExtraWrist2, "worn - wrist 4"},
		{c.Equipment.ExtraWrist3, "worn - wrist 5"},
		{c.Equipment.ExtraWrist4, "worn - wrist 6"},
		{c.Equipment.Gloves, "worn - gloves"},
		{c.Equipment.Ring, "worn - ring"},
		{c.Equipment.Ring2, "worn - ring"},
		{c.Equipment.Legs, "worn - legs"},
		{c.Equipment.Feet, "worn - feet"},
		{c.Equipment.Tail, "worn - tail"},
		{c.Equipment.ComponentBag, "worn - componentbag"},
		{c.Equipment.Light, "worn - light"},
	}
	for _, slot := range slotItems {
		if slot.item.ItemId > 0 {
			pool = append(pool, candidate{slot.item, slot.source})
		}
	}

	if match, pile, ok := c.handleMatch(itemName); ok {
		if pile {
			// Pile refs name carried stacks: search backpack, bandolier, and
			// component bag before worn slots so a carried pile in the bag
			// never shadows onto a worn twin, while worn-only lookups still
			// find worn gear for salvage/appraise/look.
			for _, held := range pool {
				if (held.source == InBackpack || held.source == InBandolier) && match(held.item) {
					return held.item, held.source, true
				}
			}
			for _, item := range c.ComponentItems {
				if match(item) {
					return item, InComponentBag, true
				}
			}
			for _, held := range pool {
				if held.source != InBackpack && held.source != InBandolier && match(held.item) {
					return held.item, held.source, true
				}
			}
			return items.Item{}, "", false
		}
		for _, held := range pool {
			if match(held.item) {
				return held.item, held.source, true
			}
		}
		for _, item := range c.ComponentItems {
			if match(item) {
				return item, InComponentBag, true
			}
		}
		return items.Item{}, "", false
	}

	// Extract items for FindMatchIn
	poolItems := make([]items.Item, len(pool))
	for i, c := range pool {
		poolItems[i] = c.item
	}

	closeMatch, fullMatch := items.FindMatchIn(itemName, poolItems...)

	// Find source for the match
	findSource := func(match items.Item) string {
		for _, c := range pool {
			if c.item.ItemId == match.ItemId && c.item.UUID == match.UUID {
				return c.source
			}
		}
		return InBackpack
	}

	if fullMatch.ItemId != 0 {
		return fullMatch, findSource(fullMatch), true
	}
	if closeMatch.ItemId != 0 {
		return closeMatch, findSource(closeMatch), true
	}

	return items.Item{}, "", false
}

func (c *Character) GetAllBackpackItems() []items.Item {
	return append([]items.Item{}, c.Items...)
}

// GetAllCarriedItems returns items from all pools (backpack, component bag, bandolier).
// Used by scripting APIs that need to find items regardless of which pool they're in.
func (c *Character) GetAllCarriedItems() []items.Item {
	all := append([]items.Item{}, c.Items...)
	all = append(all, c.ComponentItems...)
	all = append(all, c.PotionItems...)
	return all
}

// CarriesItem reports whether the character has an item with this id anywhere
// on them: backpack, component bag, bandolier or worn.
func (c *Character) CarriesItem(itemId int) bool {
	for _, itm := range c.GetAllCarriedItems() {
		if itm.ItemId == itemId {
			return true
		}
	}
	return c.WearsItem(itemId)
}

// WearsItem reports whether the character has an item with this id on the
// body: in hand or in any worn slot.
func (c *Character) WearsItem(itemId int) bool {
	for _, itm := range c.GetAllWornItems() {
		if itm.ItemId == itemId {
			return true
		}
	}
	return false
}

// SortComponentItems moves is_component items from backpack into ComponentItems
// up to the equipped bag's capacity. Returns the count of items moved.
func (c *Character) SortComponentItems() int {
	if c.Equipment.ComponentBag.ItemId < 1 {
		return 0
	}
	bagSpec := c.Equipment.ComponentBag.GetSpec()
	capacity := bagSpec.BagCapacity
	if capacity <= 0 {
		return 0
	}

	moved := 0
	remaining := make([]items.Item, 0, len(c.Items))
	for _, item := range c.Items {
		if item.GetSpec().IsComponent && len(c.ComponentItems) < capacity {
			c.ComponentItems = append(c.ComponentItems, item)
			moved++
		} else {
			remaining = append(remaining, item)
		}
	}
	c.Items = remaining
	return moved
}

// SortPotionItems moves drinkable items from backpack into PotionItems
// up to the equipped bandolier's capacity. Returns the count of items moved
// and the items an ambient bandolier refused, with why
// (AmbientBandolierRefusal: a kind that would not help, a spoiled potion, or
// one whose effect a slotted potion already gives), which stay in the
// backpack; the sort command names them to the player.
func (c *Character) SortPotionItems() (moved int, refused []BandolierRelease) {
	if c.Equipment.Belt.ItemId < 1 {
		return 0, nil
	}
	beltSpec := c.Equipment.Belt.GetSpec()
	if !beltSpec.IsBandolier {
		return 0, nil
	}
	capacity := beltSpec.BandolierCapacity
	if capacity <= 0 {
		return 0, nil
	}

	now := util.GetRoundCount()
	remaining := make([]items.Item, 0, len(c.Items))
	for _, item := range c.Items {
		spec := item.GetSpec()
		if (spec.Subtype == items.Drinkable || spec.IsThrowable()) && len(c.PotionItems) < capacity {
			if why := c.AmbientBandolierRefusal(item, now); why != BandolierTakes {
				refused = append(refused, BandolierRelease{Item: item, Why: why})
				remaining = append(remaining, item)
				continue
			}
			c.slotPotion(item)
			moved++
		} else {
			remaining = append(remaining, item)
		}
	}
	c.Items = remaining
	return moved, refused
}
