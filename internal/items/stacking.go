package items

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"math"
	"reflect"
	"strings"
)

// SameStack reports whether a and b are exact twins: the same stacking
// identity (stackIdentity in stack_identity.go), which is every Item field
// but the ones stackIgnored names, CraftedRound only on the kinds that age,
// and a Spec override by its pointer. One rule for the pack, the panel, the
// deck, storage and the floor list.
func SameStack(a, b Item) bool {
	if a.ItemId != b.ItemId { // part of the identity; skips the walk
		return false
	}
	return bytes.Equal(stackIdentity(a), stackIdentity(b))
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
// and the touch deck's item lists all call it. Each item's identity is
// computed once and grouped by.
func Stacks(list []Item, spoiled func(Item) bool) []Stack {
	var out []Stack
	at := map[string]int{} // identity and spoiled split -> index in out
	for idx, it := range list {
		isSpoiled := spoiled != nil && spoiled(it)
		id := string(stackIdentity(it))
		if isSpoiled {
			id += "\x00spoiled"
		}
		if s, ok := at[id]; ok {
			out[s].Count++
			out[s].Members = append(out[s].Members, idx)
			continue
		}
		at[id] = len(out)
		out = append(out, Stack{Item: it, Count: 1, Spoiled: isSpoiled, Members: []int{idx}})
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
// whether its holder sees it spoiled (Stacks' split). It is a digest of the
// stacking identity SameStack compares (stackIdentity) and the spoiled flag,
// so two items Stacks puts in one stack share it and two it keeps apart never
// do (barring a 2^-128 collision), and it does not change when a copy leaves
// the list or the list is rebuilt. Three places read it: the web panel's
// stack key (Char.Inventory), a touch deck item button's key, and the pile
// ref (PileRef), which finds a copy of the pile when the line runs. Nothing
// parses its inside.
//
// The key is 32 lowercase hex digits, no space, so it survives a typed
// line's word split and a command that lowercases its input (give, plant).
// A Spec override enters the identity as specKey, never its address, since
// the key goes to the client (review A-002).
func StackKey(it Item, spoiled bool) string {
	return stackDigest(stackIdentity(it), spoiled)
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
