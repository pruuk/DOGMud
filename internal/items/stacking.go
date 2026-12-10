package items

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math"
	"reflect"
	"strings"
)

// SameStack returns true if a and b are interchangeable enough to occupy
// the same bank slot or the same inventory display row.
//
// Two items are the same stack when every per-instance field that
// differentiates them visually or mechanically is equal:
//   - ItemId
//   - Uses
//   - EnchantType
//   - EnchantTier
//   - BottleMultiplier (different bottles age potions at different rates)
//   - Preserved and QuestGiven (a quest's copy, #940)
//   - Spec override: if either item carries a custom Spec (enchant stat
//     mods, renamed items, etc.) the items are treated as distinct unless
//     their overrides are pointer-equal (same source object).
//   - Bauble: every bauble shares one ItemId (the carrier) and has no Spec,
//     so without this check they would all collapse into one row. Two
//     items are the same bauble only if they carry the same catalog id.
//
// Note: EnchantBonus and StatModsType are not yet separate fields on
// Item; their effect is captured by the Spec override check.
func SameStack(a, b Item) bool {
	if a.ItemId != b.ItemId {
		return false
	}
	if a.Bauble != b.Bauble {
		return false
	}
	if a.Uses != b.Uses {
		return false
	}
	// A preserved potion out of its bandolier has rotted (Item.AgingAt), so
	// it never stacks with one that has not.
	if a.Preserved != b.Preserved {
		return false
	}
	// A quest's copy fades when it leaves its holder and a bought one does
	// not (#940), so the two are never one row. Storage never holds a quest
	// copy (it fades on the way in), so its slots are unchanged.
	if a.QuestGiven != b.QuestGiven {
		return false
	}
	if a.EnchantType != b.EnchantType {
		return false
	}
	if a.EnchantTier != b.EnchantTier {
		return false
	}
	// BottleMultiplier: treat zero and non-zero as distinct aging profiles.
	// Compared in bottleStep's steps, the one quantisation StackKey reads
	// too, so the two rules cannot disagree (review A-004).
	if bottleStep(a.BottleMultiplier) != bottleStep(b.BottleMultiplier) {
		return false
	}
	// Custom Spec overrides carry enchant stat mods, renames, etc.
	// Items with any Spec override live in their own slot unless the
	// override pointer is identical (same runtime object — won't happen
	// in practice for separately-loaded items, so effectively: any
	// item with a Spec override never stacks with another item).
	if a.Spec != b.Spec {
		// Both nil is fine (handled above). One nil, one non-nil: not same stack.
		// Both non-nil but different pointers: also not same stack.
		return false
	}
	return true
}

// Stack is one row of identical items: the first one seen stands for the
// rest, and Count says how many.
type Stack struct {
	Item    Item
	Count   int
	Spoiled bool
	Members []int // indices into the list Stacks was given, first-seen order
}

// Stacks groups list by SameStack in first-seen order, keeping spoiled and
// fresh apart when spoiled is given (nil: nothing reads spoiled). It is the
// one stacking rule: inventory, the web panel (Char.Inventory's stack key)
// and the touch deck's item lists all call it.
func Stacks(list []Item, spoiled func(Item) bool) []Stack {
	var out []Stack
	for idx, it := range list {
		isSpoiled := spoiled != nil && spoiled(it)
		merged := false
		for s := range out {
			if out[s].Spoiled == isSpoiled && SameStack(out[s].Item, it) {
				out[s].Count++
				out[s].Members = append(out[s].Members, idx)
				merged = true
				break
			}
		}
		if !merged {
			out = append(out, Stack{Item: it, Count: 1, Spoiled: isSpoiled, Members: []int{idx}})
		}
	}
	return out
}

// SpoiledListTag is the mark a list row puts after a potion its holder can
// tell has spoiled, in brackets: "Healing Salve (turned)".
const SpoiledListTag = `turned`

// QuestGearListTag is the short mark a list row puts after a quest's copy,
// in brackets: "Firebomb (quest gear)".
const QuestGearListTag = `quest gear`

// Marks are the words that tell this stack apart from a same-named one, in
// the order a list row shows them: SpoiledListTag when the stack is spoiled,
// then QuestGearListTag when its item is a quest's copy (#940). Inventory's
// rows and the web panel's tiles (Char.Inventory's mark) both read them.
func (s Stack) Marks() []string {
	var marks []string
	if s.Spoiled {
		marks = append(marks, SpoiledListTag)
	}
	if s.Item.IsQuestGiven() {
		marks = append(marks, QuestGearListTag)
	}
	return marks
}

// Mark is Marks as one phrase, "turned, quest gear": what the web panel's
// tile (Char.Inventory's mark) and a deck item's face carry.
func (s Stack) Mark() string {
	return strings.Join(s.Marks(), `, `)
}

// Key is the stack's stable key, StackKey of its item and its spoiled split.
func (s Stack) Key() string {
	return StackKey(s.Item, s.Spoiled)
}

// StackKey is the stable key of the stack it stands in, spoiled being
// whether its holder sees it spoiled (Stacks' split). It reads every field
// SameStack compares and nothing else, so two items Stacks puts in one stack
// share it and two it keeps apart never do, and it does not change when a
// copy leaves the list or the list is rebuilt. Three places read it: the web
// panel's stack key (Char.Inventory), a touch deck item button's key, and
// the pile ref (PileRef), which finds a copy of the pile when the line runs.
//
// The key holds lowercase hex digits, digits, '.', '-' and 'x' only, no
// space, so it survives a typed line's word split and a command that
// lowercases its input (give, plant). The string fields (EnchantType,
// Bauble) are hex-encoded so their case and any dot stay exact. The bottle's
// rate is counted in bottleStep's steps, the ones SameStack compares. A Spec
// override is keyed by specKey: the identity SameStack compares (its
// pointer), stable while the item lives, never saved, and never the address
// itself, since the key goes to the client (review A-002).
func StackKey(it Item, spoiled bool) string {
	var b strings.Builder
	fmt.Fprintf(&b, `%d.%d.%d.%d.%s.%s.%s.%s.%s`, it.ItemId, it.Uses, it.EnchantTier,
		bottleStep(it.BottleMultiplier), keyFlag(it.Preserved), keyFlag(it.QuestGiven), keyFlag(spoiled),
		hex.EncodeToString([]byte(it.EnchantType)), hex.EncodeToString([]byte(it.Bauble)))
	if it.Spec != nil {
		fmt.Fprintf(&b, `.x%016x`, specKey(it.Spec))
	}
	return b.String()
}

// bottleStep is a bottle's aging rate (Item.BottleMultiplier) in steps of
// 1e-9: the one quantisation SameStack compares and StackKey writes, so two
// items share a stack exactly when they share a step.
func bottleStep(rate float64) int64 {
	return int64(math.Round(rate * 1e9))
}

// specKeySalt is drawn once at process start; specKey mixes it in, so a key
// names a Spec override without showing, or letting a client work back to,
// the override's address.
var specKeySalt = func() [32]byte {
	var salt [32]byte
	_, _ = rand.Read(salt[:]) // crypto/rand.Read never fails (Go 1.24+)
	return salt
}()

// specKey is the opaque 64-bit name of a Spec override's identity: a hash of
// its pointer under specKeySalt. Two items share it exactly when they share
// the override pointer (barring a 2^-64 collision), the identity SameStack
// compares.
func specKey(spec *ItemSpec) uint64 {
	var ptr [8]byte
	binary.LittleEndian.PutUint64(ptr[:], uint64(reflect.ValueOf(spec).Pointer()))
	h := sha256.New()
	h.Write(specKeySalt[:])
	h.Write(ptr[:])
	return binary.LittleEndian.Uint64(h.Sum(nil))
}

// keyFlag is a yes or no in StackKey.
func keyFlag(on bool) string {
	if on {
		return `1`
	}
	return `0`
}

// IsStackable reports whether two instances of this item spec can ever
// occupy the same bank slot. Returns true for types that have no
// meaningful per-instance state beyond what SameStack already checks.
//
// Eligible types:
//   - Items with IsComponent flag (crafting materials — iron ore, leather
//     strips, herbs, etc.)
//   - Food, Drink, Potion, Grenade, Ammo, Botanical
//
// Gear, weapons, quest items, and other types always return false —
// each occupies its own slot with Count == 1.
func (s *ItemSpec) IsStackable() bool {
	if s.IsComponent {
		return true
	}
	switch s.Type {
	case Food, Drink, Potion, Grenade, Ammo, Botanical:
		return true
	default:
		return false
	}
}
