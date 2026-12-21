package characters

import (
	"strings"

	"github.com/GoMudEngine/GoMud/internal/items"
)

// handleMatch is the test an item must pass for the item-handle target s
// (items.ParseHandle), and whether s is one: "@<uuid>" is that one item,
// "@pile:<key>" (pile) any copy of that pile as this character sees it
// (SpoiledNow, the split items.StackKey reads). Every handle-first finder
// reads it, so the pile handle reaches every command that takes a handle.
// A finder with a keep filter applies it to a pile's copies (any copy will
// do) and lets an exact "@<uuid>" pick through, as it always did.
func (c *Character) handleMatch(s string) (match func(items.Item) bool, pile, ok bool) {
	h, ok := items.ParseHandle(s)
	if !ok {
		return nil, false, false
	}
	var spoiled func(items.Item) bool
	if h.Pile {
		spoiled = c.SpoiledNow()
	}
	return func(itm items.Item) bool { return h.Matches(itm, spoiled) }, h.Pile, true
}

// FindItemOrBagRef is FindItem, and for an item ref ("!<id>:<uuid>", the
// form Item.ShorthandId writes and the touch deck's identify list sends) the
// component bag too, which FindItem searches only for an "@" handle. A name
// still finds what FindItem finds and nothing more. Identify alone reads it
// (owner ruling 2026-12-05): the other FindItem callers, salvage among them,
// keep their reach.
func (c *Character) FindItemOrBagRef(itemName string) (items.Item, string, bool) {
	if itm, source, ok := c.FindItem(itemName); ok {
		return itm, source, ok
	}
	if !strings.HasPrefix(itemName, "!") {
		return items.Item{}, "", false
	}
	if _, full := items.FindMatchIn(itemName, c.ComponentItems...); full.ItemId > 0 {
		return full, InComponentBag, true
	}
	return items.Item{}, "", false
}

// GetComponentBagContents returns a copy of the items currently stored inside
// the equipped component bag. Returns an empty slice when no bag is equipped or
// it is empty.
func (c *Character) GetComponentBagContents() []items.Item {
	return append([]items.Item{}, c.ComponentItems...)
}

// HasAnyItem reports whether c wears or carries any item across all four
// places (backpack, bandolier, component bag, worn slots) without allocating
// (guard 9: called by the touch deck's Items/Inv face on every round build).
func (c *Character) HasAnyItem() bool {
	if c == nil {
		return false
	}
	if len(c.Items) > 0 || len(c.PotionItems) > 0 || len(c.ComponentItems) > 0 {
		return true
	}
	for _, s := range c.Equipment.AllSlots() {
		if s.Item.ItemId > 0 {
			return true
		}
	}
	return false
}
