package characters

import (
	"strings"

	"github.com/GoMudEngine/GoMud/internal/items"
)

// ItemHandleSigil prefixes an opaque item handle (the item's UUID string).
// When a finder receives a target beginning with this sigil, it resolves the
// remainder against the actor's OWN reachable item collections only (backpack,
// worn, bandolier, component-bag contents) — never another player's items.
// This lets the web inventory panel target an exact item instance so it can
// never grab the wrong duplicate. The sigil is unused by command target /
// emote / say parsing (verified against usercommands + items disambiguation).
const ItemHandleSigil = "@"

// isItemHandle reports whether s is an item-handle target. When it is, the
// returned string is the bare handle (the UUID string) with the sigil and any
// surrounding whitespace trimmed.
func isItemHandle(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, ItemHandleSigil) {
		return "", false
	}
	return strings.TrimSpace(strings.TrimPrefix(s, ItemHandleSigil)), true
}

// PileRefPrefix starts a pile handle after the sigil: "@pile:<key>", where
// key is items.StackKey of a stack. It names no one copy: the handle finds
// the first copy, in the order the finder searches, whose stack key (with
// this character's spoiled test, SpoiledNow) is key, when the line runs. A
// touch deck item button for a stack sends it, so two quick taps act on two
// copies as typing the line twice would (owner ruling 2026-12-10, after
// moving-by-touch ruling 8). A UUID never starts with "pile:", so every
// "@<uuid>" handle reads as before.
const PileRefPrefix = "pile:"

// PileRef is the handle naming a copy of the pile with stack key key.
func PileRef(key string) string {
	return ItemHandleSigil + PileRefPrefix + key
}

// handleMatch is the test an item must pass for the item-handle target s,
// and whether s is one: "@<uuid>" is that one item, "@pile:<key>" any copy
// of that pile (PileRefPrefix). Every handle-first finder reads it, so the
// pile handle reaches every command that takes a handle.
func (c *Character) handleMatch(s string) (func(items.Item) bool, bool) {
	handle, ok := isItemHandle(s)
	if !ok {
		return nil, false
	}
	if key, pile := strings.CutPrefix(handle, PileRefPrefix); pile {
		spoiled := c.SpoiledNow()
		return func(itm items.Item) bool { return itm.ItemId > 0 && items.StackKey(itm, spoiled(itm)) == key }, true
	}
	return func(itm items.Item) bool { return itemMatchesHandle(itm, handle) }, true
}

// itemMatchesHandle reports whether itm is a real item whose UUID equals the
// given handle string.
func itemMatchesHandle(itm items.Item, handle string) bool {
	return itm.ItemId > 0 && itm.UUID.String() == handle
}

// FindHandleIn is the item of list the item handle s ("@<uuid>") names, as
// the character's finders read one, for a holder that is no character:
// storage (users.Storage.FindItem), whose slots the touch deck's Take out
// names by handle. isHandle reports whether s is a handle at all; when it
// is, the caller looks no further, so a handle is never read as a name. A
// pile ref names no copy here (it needs the holder's spoiled test): it is a
// handle that finds nothing.
func FindHandleIn(s string, list []items.Item) (itm items.Item, found, isHandle bool) {
	handle, ok := isItemHandle(s)
	if !ok {
		return items.Item{}, false, false
	}
	for _, it := range list {
		if itemMatchesHandle(it, handle) {
			return it, true, true
		}
	}
	return items.Item{}, false, true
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
		return full, "components", true
	}
	return items.Item{}, "", false
}

// GetComponentBagContents returns a copy of the items currently stored inside
// the equipped component bag. Returns an empty slice when no bag is equipped or
// it is empty.
func (c *Character) GetComponentBagContents() []items.Item {
	return append([]items.Item{}, c.ComponentItems...)
}
