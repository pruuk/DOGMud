package users

import (
	"slices"

	"github.com/GoMudEngine/GoMud/internal/items"
)

// StorageSlot holds one logical "stack" of items in the bank.
// Stackable item types (components, food, potions, etc.) accumulate
// Count here so that 50 iron ore occupies a single slot.
// Non-stackable types always have Count == 1.
type StorageSlot struct {
	Item  items.Item `yaml:"item"`
	Count int        `yaml:"count"` // >= 1
}

// Storage is the per-player bank inventory.
//
// The canonical field is Slots. The legacy Items field is kept with
// omitempty for one release so that existing YAML files continue to
// deserialise cleanly. The migration path in
// characters/migrations.go folds Items into Slots on first load and
// sets Items to nil so the next save writes only Slots.
type Storage struct {
	Slots []StorageSlot `yaml:"slots,omitempty"`

	// Legacy field — read on load for migration, then cleared.
	// DO NOT remove until the next release after migration ships.
	Items []items.Item `yaml:"items,omitempty"`
}

// SlotCount returns the number of occupied slots (stacks), which is
// what the room's storagecapacity is measured against.
func (s *Storage) SlotCount() int {
	return len(s.Slots)
}

// GetItems returns one copy of each item in storage, one per logical
// unit (i.e. a slot with Count 3 contributes three separate Item
// values). This is the legacy-compatible view used by callers that
// iterate over individual items.
func (s *Storage) GetItems() []items.Item {
	out := make([]items.Item, 0, len(s.Slots))
	for _, slot := range s.Slots {
		for i := 0; i < slot.Count; i++ {
			out = append(out, slot.Item)
		}
	}
	return out
}

// GetSlots returns a copy of the slot list. Prefer this over GetItems
// when you need to reason about stacks (e.g. display, fee billing).
func (s *Storage) GetSlots() []StorageSlot {
	return append([]StorageSlot{}, s.Slots...)
}

// FindItem searches for the first item matching itemName, using the
// same fuzzy-match logic as items.FindMatchIn. An item handle ("@<uuid>")
// is read first, by the handle grammar the character's finders read
// (items.FindHandleIn): the slot whose stored item has that UUID, and never
// a name match. A slot keeps the item it was first given while its count
// drops, so its handle holds until the slot empties; the touch deck's Take
// out names a slot so. A pile ref ("@pile:<key>") finds nothing here: its
// key carries the holder's spoiled split, which storage has no reading of,
// and no deck line sends one to storage remove.
func (s *Storage) FindItem(itemName string) (items.Item, bool) {
	if itemName == `` {
		return items.Item{}, false
	}

	// Build a flat list of representative items (one per slot).
	reps := make([]items.Item, 0, len(s.Slots))
	for _, slot := range s.Slots {
		reps = append(reps, slot.Item)
	}

	if itm, found, isHandle := items.FindHandleIn(itemName, reps, nil); isHandle {
		return itm, found
	}

	closeMatch, fullMatch := items.FindMatchIn(itemName, reps...)

	if fullMatch.ItemId != 0 {
		return fullMatch, true
	}
	if closeMatch.ItemId != 0 {
		return closeMatch, true
	}
	return items.Item{}, false
}

// AddItem deposits one unit of itm into storage. If the item's spec
// is stackable and an identical stack already exists (per SameStack),
// the existing slot's Count is incremented. Otherwise a new slot is
// appended. Returns false if the item is invalid.
func (s *Storage) AddItem(i items.Item) bool {
	if i.ItemId < 1 {
		return false
	}

	spec := i.GetSpec()

	if spec.IsStackable() {
		// Look for an existing matching stack.
		twin := items.TwinOf(i)
		for idx := range s.Slots {
			if twin(s.Slots[idx].Item) {
				s.Slots[idx].Count++
				return true
			}
		}
	}

	// New slot (also the path for non-stackable types).
	s.Slots = append(s.Slots, StorageSlot{Item: i, Count: 1})
	return true
}

// TakeOne removes one unit matching i from storage and returns the copy to
// hand its taker. A stackable slot that still holds more keeps its own item
// (and so its handle, FindItem) and hands out a twin with its own id
// (items.Item.SplitCopy); its last unit is the slot's own item. undo puts
// storage back exactly as it was, for a taker who cannot carry the unit.
// ok is false when no slot matches.
func (s *Storage) TakeOne(i items.Item) (unit items.Item, undo func(), ok bool) {
	idx := s.slotOf(i)
	if idx < 0 {
		return items.Item{}, nil, false
	}
	slot := s.Slots[idx]
	if slot.Count > 1 {
		s.Slots[idx].Count--
		return slot.Item.SplitCopy(), func() { s.Slots[idx].Count++ }, true
	}
	s.Slots = slices.Delete(s.Slots, idx, idx+1)
	return slot.Item, func() { s.Slots = slices.Insert(s.Slots, idx, slot) }, true
}

// slotOf is the index of the slot holding a unit of i, -1 when none: a
// stackable item's first twin slot, any other item's slot by id.
func (s *Storage) slotOf(i items.Item) int {
	spec := i.GetSpec() // GetSpec returns a value; IsStackable takes a pointer
	if !spec.IsStackable() {
		for idx := range s.Slots {
			if s.Slots[idx].Item.Equals(i) {
				return idx
			}
		}
		return -1
	}
	twin := items.TwinOf(i)
	for idx := range s.Slots {
		if twin(s.Slots[idx].Item) {
			return idx
		}
	}
	return -1
}

// RemoveSlot removes the entire slot at position idx (0-based) and
// returns the slot that was removed. Panics if idx is out of range.
// Used by fee forfeiture to drop a whole stack at once.
func (s *Storage) RemoveSlot(idx int) StorageSlot {
	slot := s.Slots[idx]
	s.Slots = append(s.Slots[:idx], s.Slots[idx+1:]...)
	return slot
}

// AllItemPtrs returns pointers to every stored item, covering both the
// canonical Slots list and the legacy Items list (which MigrateStorageSlots
// folds away later in the load sequence).
//
// Mutating through these pointers edits storage in place, which is the point:
// one-time item migrations need to reach banked items, and Storage's other
// accessors all hand back copies.
//
// A stacked slot yields ONE pointer, not Count pointers -- the stack shares a
// single Item value, so a migration must apply to it exactly once.
func (s *Storage) AllItemPtrs() []*items.Item {
	if s == nil {
		return nil
	}
	out := make([]*items.Item, 0, len(s.Slots)+len(s.Items))
	for i := range s.Slots {
		out = append(out, &s.Slots[i].Item)
	}
	for i := range s.Items {
		out = append(out, &s.Items[i])
	}
	return out
}
