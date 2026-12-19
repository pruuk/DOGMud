package items

import "strings"

// ItemHandleSigil prefixes an opaque item handle (the item's UUID string).
// When a finder receives a target beginning with this sigil, it resolves the
// remainder against the holder's OWN items only (a character's backpack,
// worn, bandolier and component-bag contents; a player's storage), never
// another player's items. This lets the web inventory panel target an exact
// item instance so it can never grab the wrong duplicate. The sigil is
// unused by command target / emote / say parsing (verified against
// usercommands + items disambiguation).
const ItemHandleSigil = "@"

// PileRefPrefix starts a pile handle after the sigil: "@pile:<key>", where
// key is StackKey of a stack. It names no one copy: the handle finds the
// first copy, in the order the finder searches, whose stack key (with its
// holder's spoiled test) is key, when the line runs. A touch deck item
// button for a stack sends it, so two quick taps act on two copies as
// typing the line twice would (owner ruling 2026-12-10, after
// moving-by-touch ruling 8). A UUID never starts with "pile:", so every
// "@<uuid>" handle reads as before.
const PileRefPrefix = "pile:"

// PileRef is the handle naming a copy of the pile with stack key key.
func PileRef(key string) string {
	return ItemHandleSigil + PileRefPrefix + key
}

// Handle is an item handle a target names: "@<uuid>" is the one item whose
// UUID string is UUID, "@pile:<key>" (Pile) any copy of the pile whose stack
// key is PileKey. It is the one reading of the handle grammar: the
// character's finders and storage's both parse with ParseHandle.
type Handle struct {
	UUID    string // the bare handle, for "@<uuid>"
	Pile    bool   // a pile ref, "@pile:<key>"
	PileKey string // the stack key, for a pile ref
}

// ParseHandle reads s as an item handle; ok is false when s is none (it is
// then a name, or another ref form). Surrounding whitespace is trimmed, on
// both sides of the sigil.
func ParseHandle(s string) (h Handle, ok bool) {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, ItemHandleSigil) {
		return Handle{}, false
	}
	rest := strings.TrimSpace(strings.TrimPrefix(s, ItemHandleSigil))
	if key, pile := strings.CutPrefix(rest, PileRefPrefix); pile {
		return Handle{Pile: true, PileKey: key}, true
	}
	return Handle{UUID: rest}, true
}

// IsHandle reports whether s is an item handle of either form.
func IsHandle(s string) bool {
	_, ok := ParseHandle(s)
	return ok
}

// Matches reports whether itm is a real item h names. spoiled is the
// holder's spoiled test, the split StackKey reads for a pile ref. A holder
// with none (nil: storage, whose slots carry no holder's alchemy) cannot
// read a pile ref, which then matches nothing.
func (h Handle) Matches(itm Item, spoiled func(Item) bool) bool {
	if itm.ItemId <= 0 {
		return false
	}
	if !h.Pile {
		return itm.UUID.String() == h.UUID
	}
	return spoiled != nil && StackKey(itm, spoiled(itm)) == h.PileKey
}

// FindHandleIn is the item of list the item handle s names. spoiled is the
// holder's spoiled test, nil for a holder with none (storage,
// users.Storage.FindItem, whose slots the touch deck's Take out names by
// "@<uuid>"), which then finds nothing by a pile ref (Matches). isHandle reports whether s is a
// handle at all; when it is, the caller looks no further, so a handle is
// never read as a name.
func FindHandleIn(s string, list []Item, spoiled func(Item) bool) (itm Item, found, isHandle bool) {
	h, ok := ParseHandle(s)
	if !ok {
		return Item{}, false, false
	}
	for _, it := range list {
		if h.Matches(it, spoiled) {
			return it, true, true
		}
	}
	return Item{}, false, true
}
