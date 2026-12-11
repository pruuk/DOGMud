# Stack identity (PRIVATE) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Status:** draft for the owner, 2026-12-10. Not approved; not to be built until it is.

**PRIVATE.** Exploit-class, live on master. Branch `private/storage-stack-identity` in
`C:\Users\Calabe Davis\workspace\worktrees\DOGMud-storage-private`. Never push it to `origin`, never
open a public PR or issue about it. It goes to a GitHub security-advisory private fork (Task 6).
Commit subjects stay neutral ("items: one stacking identity"), never "exploit" or "dupe".

**Goal:** one stacking identity for items, so storage, the pack, the panel, the deck and the floor
list group only exact twins, and every copy taken out of a group has its own id.

**Architecture:** `internal/items/stack_identity.go` encodes an item's identity by walking its
fields with reflection, skipping one ignore set; `SameStack` compares identities and `StackKey`
digests one. `users.Storage.TakeOne` removes one unit atomically and returns the copy to hand out,
fresh id included (`items.Item.SplitCopy`). Reload removes by index; the floor list calls
`items.Stacks`.

**Tech Stack:** Go, testify.

**Spec:** `docs/superpowers/specs/2026-12-10-stack-identity-design.md` (approved 2026-12-10).

---

## Facts verified against source (master `8822b7abe`, 2026-12-10)

The spec's F1 to F21 hold; these are the ones the tasks build on, re-read for this plan.

| # | Fact | Where |
|---|------|-------|
| P1 | `SameStack(a, b Item) bool`, `Stacks(list []Item, spoiled func(Item) bool) []Stack`, `StackKey(it Item, spoiled bool) string`, `bottleStep`, `specKey(*ItemSpec) uint64` | `internal/items/stacking.go:33`, `:93`, `:162`, `:174`, `:192` |
| P2 | Nothing parses a key's inside: `Handle.Matches` compares `StackKey(itm, spoiled(itm)) == h.PileKey` whole | `internal/items/handle.go:62-71`; grep `Split(.*[Kk]ey` |
| P3 | Existing key tests: `TestStackKey_AgreesWithSameStack`, `_SpecOverrideHidesItsAddress` (regex `^[0-9a-f.x-]+$`), `_SpoiledSplits`, `_StableAndOneLowercaseWord` | `internal/items/stacking_test.go:173-240` |
| P4 | Test specs 501 component, 502 potion, 503 sword, 504 food, 505 grenade, 506 ammo, 507 botanical are registered in `stacking_test.go`'s `init` | `internal/items/stacking_test.go:12-21` |
| P5 | Item types `Potion`, `Food`, `Drink` are `ItemType` constants | `internal/items/itemspec.go:140-141` (and `Drink` beside them) |
| P6 | `SpecBaseline` holds `Damage`, floats, ints and `StatMods map[string]int` | `internal/items/spec_baseline.go:28-35` |
| P7 | `Storage.FindItem` finds a slot by its item's `UUID` ("a slot keeps the item it was first given while its count drops, so its handle holds") | `internal/users/storage.go:55-88` |
| P8 | `storageRemoveQuiet` callers: `storage.go:228`, `:256`, `storageRemoveOne` (`:281`, `:300`), `craft.go:273` | grep `storageRemoveQuiet\|storageRemoveOne` |
| P9 | `acquire.AcquireItem(user, itm, reason) bool` stores the item or returns false (carry) | `internal/acquire/acquire.go:52-75` |
| P10 | Auction delivery loops `for range count` hand out `a.ItemData` to an online winner (pack, else mail) and to an offline winner (mail) | `modules/auctions/auctions.go:963-990` |
| P11 | `buy.go:628`: `bought.UUID = items.NewItemUUID()` | `internal/actions/buy.go:628` |
| P12 | Reload picks the first `Equals` bundle with `Uses > 0` (`bundleIdx`), then on empty calls `char.RemoveItem(char.Items[bundleIdx])`, which searches from the END by `ItemId`+`UUID` | `internal/actions/combat_reload.go:119-141`, `internal/characters/inventory.go:284-296` |
| P13 | Reload tests build bundles with `reloadAmmoBundle(itemId, tag, uses)`; `TestReload_LastUse_RemovesBundle` | `internal/actions/combat_reload_test.go:414-426` |
| P14 | Floor list: `look.go:853-887` builds its own key; `markedListName(marks, plainBase, shownBase, name, nameFormatted)` adds marks for `inventory` | `internal/usercommands/look.go:853-887`, `internal/usercommands/inventory.go:315-326` |
| P15 | `GetSpec()` returns `ItemSpec` by value and `IsStackable` has a pointer receiver, so `i.GetSpec().IsStackable()` does not compile; storage takes `spec := i.GetSpec()` first | `internal/items/items.go:335`, `stacking.go:222`, `internal/users/storage.go:99-101` |
| P16 | `stacking.go` imports `fmt` and `encoding/hex` only for today's `StackKey` body | `internal/items/stacking.go:3-12`, `:165-169` |
| P17 | The quest-gear guard counts every call to a method named `RemoveItem`, per file and function: `combat_reload.go|chamberNextRound` 1 (consumed), `usercommands/storage.go|storageRemoveQuiet` 1 (not-a-leave) | `internal/guards/quest_given_ways_out_guard_test.go:13-40`, `:91`, `:136` |
| P18 | `Storage.RemoveItem`'s only production caller is `storageRemoveQuiet` | grep `ItemStorage.RemoveItem` |
| P19 | `Damage.CritConditionIds []int` sits inside `SpecBaseline.Damage` | `internal/items/itemspec.go:251` |
| P20 | Quest gear fades the moment it leaves its holder, so a player cannot lay a quest copy on the floor | `internal/items/context.md` (#940), `actions.VanishQuestGiven` |
| P21 | Maker names are stamped only at craft skill 30 and up (`crafting.ShouldStampMakerName`), so a new character's lesson crafts carry none | `internal/actions/craft.go:236-240` |

## Decisions taken without asking

| Decision | Why | If wrong |
|---|---|---|
| `StackKey` is the first 32 hex digits of a SHA-256 of the identity and spoiled flag | 128 bits; lowercase hex survives a typed line (P2) | Longer digest |
| Floats other than `BottleMultiplier` encode with `strconv.FormatFloat(f, 'g', -1, 64)` | Exact; `BottleMultiplier` keeps `bottleStep` as today | Quantise others too |
| Maps encode with sorted keys | Deterministic | None |
| The craft pull is covered by the `storageRemoveQuiet` test, not a craft test | It calls the same function (P8) | Add a craft test |
| The hands-on test covers the floor list only; the storage fix is proven by tests | A new character's crafts carry no maker name (P21) and quest gear cannot lie on a floor (P20), so no ordinary steps reach the storage case; owner rule: hand the owner only tests he can see | Owner names a character and steps |
| Reload removes through a new `Character.RemoveItemAt(idx)`, and the quest-gear guard counts that name too | A raw slice delete would be invisible to the guard (P17); counting one more name tightens the guard, it does not loosen it | Keep `RemoveItem` and reclassify |
| `Storage.RemoveItem` is deleted | Its one caller moves to `TakeOne` (P18); a kept wrapper would hand out the slot's own id to the next caller (review A-011) | Keep it as a wrapper |

## Owner rulings during the build (2026-12-10, after the code review)

Both were found by the skeptics code review (report `docs/superpowers/plans/skeptics-reviews/`),
asked, and answered with the recommended option:

- **Regular auctions:** "One delivery rule for every auction: into the pack, or mailed with a
  note if it won't fit." (Before: an online winner whose pack refused the item lost it, and the
  seller was still paid.)
- **Craft pull from storage:** "For those recipes only [require_own_components], the storage
  pull skips other crafters' components, so it takes yours or reports what's missing."

## File map

- Create `internal/items/stack_identity.go`: `stackIdentity`, the ignore set, the encoder,
  `(Item) SplitCopy`.
- Modify `internal/items/stacking.go`: `SameStack`, `Stacks`, `StackKey` on the identity; docs.
- Create `internal/items/stack_identity_test.go`.
- Modify `internal/items/stacking_test.go` (key format tests).
- Modify `internal/users/storage.go` (`TakeOne`), `internal/users/storage_test.go`.
- Modify `internal/usercommands/storage.go` (`storageRemoveQuiet`).
- Modify `modules/auctions/auctions.go` (delivery), `internal/actions/buy.go:628`.
- Modify `internal/actions/combat_reload.go`, `internal/actions/combat_reload_test.go`.
- Modify `internal/usercommands/look.go`; a floor test in `internal/usercommands`.
- Docs: `internal/items/context.md`, `internal/users/context.md`, `internal/usercommands/context.md`,
  `docs/PATCH_NOTES.md`.

---

### Task 1: One stacking identity

**Files:** create `internal/items/stack_identity.go`, `internal/items/stack_identity_test.go`;
modify `internal/items/stacking.go`, `internal/items/stacking_test.go`.

- [ ] **Step 1: write the failing tests** in `internal/items/stack_identity_test.go`:

```go
package items

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// perturb sets field f of it to a value unlike its zero value, by kind.
func perturb(t *testing.T, it *Item, name string) {
	t.Helper()
	v := reflect.ValueOf(it).Elem().FieldByName(name)
	switch name {
	case "UUID":
		it.UUID = NewItemUUID()
		return
	case "Spec":
		it.Spec = &ItemSpec{ItemId: it.ItemId, Name: "renamed"}
		return
	case "EnchantBaseline":
		it.EnchantBaseline = &SpecBaseline{PhysicalMitigation: 3}
		return
	}
	switch v.Kind() {
	case reflect.String:
		v.SetString("x")
	case reflect.Int, reflect.Int64, reflect.Int32:
		v.SetInt(7)
	case reflect.Uint, reflect.Uint64, reflect.Uint8:
		v.SetUint(7)
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Float64:
		v.SetFloat(0.5)
	case reflect.Slice:
		v.Set(reflect.ValueOf([]string{"x"}))
	default:
		t.Fatalf("perturb: field %s has kind %s; teach perturb this kind", name, v.Kind())
	}
}

// The spec's ignore set, written out here and NOT read from stackIgnored, so
// adding a field to the production set (MakerName, LastUsedRound...) fails
// this test until the spec and this list change too (review A-003).
var specIgnored = map[string]bool{
	"UUID": true, "Loaded": true, "DropChance": true, "StashedBy": true, "DetuneMigrated": true,
	"BaubleSpot": true, "BaubleHousehold": true, "BaubleLeftAt": true,
}

// The kinds whose CraftedRound splits a stack (owner A), written out here.
var roundSplits = map[int]bool{501: false, 502: true, 503: false, 504: true, 506: false, 508: true}

func TestStackIdentity_IgnoreSetIsTheSpecs(t *testing.T) {
	got := map[string]bool{}
	for name := range stackIgnored {
		got[name] = true
	}
	assert.Equal(t, specIgnored, got)
	for id, splits := range roundSplits {
		assert.Equal(t, splits, stacksByRound(Item{ItemId: id}), "item %d", id)
	}
}

// Every exported field of Item either splits a stack or is in the spec's
// ignore set, on a component, a potion, food, drink and a weapon.
func TestStackIdentity_FieldByField(t *testing.T) {
	typ := reflect.TypeOf(Item{})
	for i := 0; i < typ.NumField(); i++ {
		f := typ.Field(i)
		if !f.IsExported() {
			continue // tempDataStore: unexported, unsaved
		}
		for id, splitsByRound := range roundSplits {
			base := Item{ItemId: id}
			a, b := base, base
			perturb(t, &b, f.Name)
			same := specIgnored[f.Name] || (f.Name == "CraftedRound" && !splitsByRound)
			assert.Equal(t, same, SameStack(a, b), "%s on item %d", f.Name, id)
			assert.Equal(t, same, StackKey(a, false) == StackKey(b, false), "%s on item %d: the key", f.Name, id)
		}
	}
}

func TestStackIdentity_NormalForms(t *testing.T) {
	never := Item{ItemId: 505}
	addedThenRemoved := Item{ItemId: 505}
	addedThenRemoved.SetAdjective("exploding", true)
	addedThenRemoved.SetAdjective("exploding", false)
	require.NotNil(t, addedThenRemoved.Adjectives, "premise: SetAdjective leaves an empty slice")
	assert.True(t, SameStack(never, addedThenRemoved), "nil and empty adjectives are one stack")
	assert.Equal(t, StackKey(never, false), StackKey(addedThenRemoved, false))

	oneWord := Item{ItemId: 505, Adjectives: []string{"a b"}}
	twoWords := Item{ItemId: 505, Adjectives: []string{"a", "b"}}
	assert.False(t, SameStack(oneWord, twoWords))
	assert.NotEqual(t, StackKey(oneWord, false), StackKey(twoWords, false))

	b1 := Item{ItemId: 503, EnchantBaseline: &SpecBaseline{PhysicalMitigation: 3, StatMods: map[string]int{"str": 1, "agi": 2}}}
	b2 := Item{ItemId: 503, EnchantBaseline: &SpecBaseline{PhysicalMitigation: 3, StatMods: map[string]int{"agi": 2, "str": 1}}}
	assert.True(t, SameStack(b1, b2), "equal baselines behind distinct pointers are one stack")
	assert.Equal(t, StackKey(b1, false), StackKey(b2, false))

	// Different contents behind the pointer split (review A-002).
	for name, other := range map[string]*SpecBaseline{
		"a scalar":     {PhysicalMitigation: 4, StatMods: map[string]int{"str": 1, "agi": 2}},
		"a map value":  {PhysicalMitigation: 3, StatMods: map[string]int{"str": 1, "agi": 3}},
		"a map key":    {PhysicalMitigation: 3, StatMods: map[string]int{"str": 1, "dex": 2}},
		"a nested slice": {PhysicalMitigation: 3, StatMods: map[string]int{"str": 1, "agi": 2},
			Damage: Damage{CritConditionIds: []int{9}}},
	} {
		c := Item{ItemId: 503, EnchantBaseline: other}
		assert.False(t, SameStack(b1, c), name)
		assert.NotEqual(t, StackKey(b1, false), StackKey(c, false), name)
	}
}

// Owner A: crafted copies stack only as exact twins; the round counts on
// food, drink and potions, by kind (review A-005).
func TestStackIdentity_CraftedTwins(t *testing.T) {
	mine := Item{ItemId: 501, MakerName: "Ana", CraftSkill: 40, CraftedRound: 100}
	assert.False(t, SameStack(mine, Item{ItemId: 501, MakerName: "Bo", CraftSkill: 40, CraftedRound: 100}), "another maker")
	assert.False(t, SameStack(mine, Item{ItemId: 501, MakerName: "Ana", CraftSkill: 41, CraftedRound: 100}), "another skill")
	assert.True(t, SameStack(mine, Item{ItemId: 501, MakerName: "Ana", CraftSkill: 40, CraftedRound: 900}), "a component from another round")
	for _, id := range []int{502, 504} { // potion, food
		a := Item{ItemId: id, MakerName: "Ana", CraftSkill: 40, CraftedRound: 100}
		b := Item{ItemId: id, MakerName: "Ana", CraftSkill: 40, CraftedRound: 900}
		assert.False(t, SameStack(a, b), "item %d from another round", id)
	}
}

// SplitCopy is a twin with its own id that shares no mutable memory but
// Spec, which it shares on purpose (review A-006).
func TestSplitCopy(t *testing.T) {
	a := New(505)
	a.SetAdjective("exploding", true)
	a.EnchantBaseline = &SpecBaseline{StatMods: map[string]int{"str": 1}, Damage: Damage{CritConditionIds: []int{4}}}
	b := a.SplitCopy()
	assert.NotEqual(t, a.UUID, b.UUID)
	assert.True(t, SameStack(a, b))
	b.Adjectives[0] = "changed"
	b.EnchantBaseline.StatMods["str"] = 9
	b.EnchantBaseline.Damage.CritConditionIds[0] = 8
	assert.Equal(t, "exploding", a.Adjectives[0])
	assert.Equal(t, 1, a.EnchantBaseline.StatMods["str"])
	assert.Equal(t, 4, a.EnchantBaseline.Damage.CritConditionIds[0])
}

// Every slice, map or pointer field of Item is either cloned by SplitCopy
// or shared on purpose; a new reference field fails until one is decided.
func TestSplitCopy_EveryReferenceFieldIsDecided(t *testing.T) {
	decided := map[string]string{
		"Adjectives":      "cloned",
		"EnchantBaseline": "cloned, with its map and slices",
		"Spec":            "shared on purpose: a copy with its own Spec pointer would never stack",
	}
	typ := reflect.TypeOf(Item{})
	for i := 0; i < typ.NumField(); i++ {
		f := typ.Field(i)
		if !f.IsExported() {
			continue
		}
		switch f.Type.Kind() {
		case reflect.Slice, reflect.Map, reflect.Pointer:
			_, ok := decided[f.Name]
			assert.True(t, ok, "SplitCopy: decide whether %s is cloned or shared", f.Name)
		}
	}
}
```

Register a drink test spec in `stacking_test.go`'s `init` beside the others (P4):
`RegisterTestItemSpec(&ItemSpec{ItemId: 508, Name: "test-drink", Type: Drink, Value: 2})`.
`UUID` is an array type (`uuid.UUID`), not a slice, so the reference test does not list it; check
that against `items.go`'s import.

- [ ] **Step 2: run, see them fail to compile** (`stackIgnored`, `stacksByRound`, `SplitCopy`
  undefined): `go test ./internal/items/ -run 'TestStackIdentity|TestSplitCopy' -count=1`.

- [ ] **Step 3: implement** `internal/items/stack_identity.go`:

```go
package items

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"maps"
	"reflect"
	"slices"
	"strconv"
)

// stackIgnored is every Item field that never splits a stack, with why
// (spec 2026-12-10 section 1). Every other field is compared: a field added
// to Item is part of a copy's identity until someone adds it here with a
// reason. CraftedRound is not here: stacksByRound decides it per item.
var stackIgnored = map[string]string{
	"UUID":            "the one thing a stack abstracts over",
	"Loaded":          "ranged weapons only, never a stacking kind; a loaded bow is the same bow",
	"DropChance":      "read only when a mob dies holding the item",
	"StashedBy":       "set only while the item lies stashed",
	"DetuneMigrated":  "a one-time migration marker",
	"BaubleSpot":      "placement of a found bauble, cleared once carried",
	"BaubleHousehold": "placement of a found bauble, cleared once carried",
	"BaubleLeftAt":    "placement of a found bauble, cleared once carried",
}

// stacksByRound reports whether it's CraftedRound is part of its identity:
// on food, drink and potions, the kinds that age, decided by kind and not by
// the spec's live aging thresholds, so a later aging change cannot merge
// copies of different ages (owner 2026-12-10 choice A; review A-005).
func stacksByRound(it Item) bool {
	switch it.GetSpec().Type {
	case Food, Drink, Potion:
		return true
	}
	return false
}

// stackIdentity is it's stacking identity: every field but the ignored ones,
// in field order, each as name, then a length-prefixed value. SameStack and
// StackKey both read it, so they cannot disagree.
func stackIdentity(it Item) []byte {
	var b bytes.Buffer
	v := reflect.ValueOf(it)
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue // tempDataStore: unsaved scratch
		}
		if _, skip := stackIgnored[f.Name]; skip {
			continue
		}
		if f.Name == "CraftedRound" && !stacksByRound(it) {
			continue
		}
		b.WriteString(f.Name)
		b.WriteByte('=')
		switch f.Name {
		case "Spec": // by identity, as before: a copy with its own stats never stacks
			if it.Spec == nil {
				writeField(&b, "nil")
			} else {
				writeField(&b, strconv.FormatUint(specKey(it.Spec), 16))
			}
		case "BottleMultiplier": // the one quantisation (bottleStep)
			writeField(&b, strconv.FormatInt(bottleStep(it.BottleMultiplier), 10))
		default:
			encodeValue(&b, v.Field(i))
		}
	}
	return b.Bytes()
}

// writeField writes s length-prefixed, so no value can run into the next.
func writeField(b *bytes.Buffer, s string) {
	b.WriteString(strconv.Itoa(len(s)))
	b.WriteByte(':')
	b.WriteString(s)
}

// encodeValue writes v in its normal form: an empty and a nil slice or map
// are the same; slices keep their order; maps go in key order; a pointer is
// "nil" or the value it points at.
func encodeValue(b *bytes.Buffer, v reflect.Value) {
	switch v.Kind() {
	case reflect.String:
		writeField(b, v.String())
	case reflect.Bool:
		writeField(b, strconv.FormatBool(v.Bool()))
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		writeField(b, strconv.FormatInt(v.Int(), 10))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		writeField(b, strconv.FormatUint(v.Uint(), 10))
	case reflect.Float32, reflect.Float64:
		writeField(b, strconv.FormatFloat(v.Float(), 'g', -1, 64))
	case reflect.Slice, reflect.Array:
		writeField(b, strconv.Itoa(v.Len()))
		for i := 0; i < v.Len(); i++ {
			encodeValue(b, v.Index(i))
		}
	case reflect.Map:
		keys := v.MapKeys()
		slices.SortFunc(keys, func(x, y reflect.Value) int {
			var bx, by bytes.Buffer
			encodeValue(&bx, x)
			encodeValue(&by, y)
			return bytes.Compare(bx.Bytes(), by.Bytes())
		})
		writeField(b, strconv.Itoa(len(keys)))
		for _, k := range keys {
			encodeValue(b, k)
			encodeValue(b, v.MapIndex(k))
		}
	case reflect.Pointer:
		if v.IsNil() {
			writeField(b, "nil")
			return
		}
		b.WriteByte('*')
		encodeValue(b, v.Elem())
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).IsExported() {
				encodeValue(b, v.Field(i))
			}
		}
	default:
		panic("stackIdentity: field kind " + v.Kind().String() + " has no normal form; add one")
	}
}

// stackDigest is the key form of an identity: 32 lowercase hex digits.
func stackDigest(identity []byte, spoiled bool) string {
	h := sha256.New()
	h.Write(identity)
	if spoiled {
		h.Write([]byte{1})
	} else {
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))[:32]
}

// SplitCopy is a twin of i with its own id: the copy a group (a storage
// slot, a seized lot, a shop shelf) hands out. It clones every slice, map
// and pointer but Spec, which it shares on purpose, as every copy of a
// stack does: a copy with its own Spec pointer would never stack again.
func (i Item) SplitCopy() Item {
	c := i
	c.UUID = NewItemUUID()
	c.Adjectives = slices.Clone(i.Adjectives)
	if i.EnchantBaseline != nil {
		bl := *i.EnchantBaseline
		bl.StatMods = maps.Clone(i.EnchantBaseline.StatMods)
		bl.Damage.CritConditionIds = slices.Clone(i.EnchantBaseline.Damage.CritConditionIds)
		c.EnchantBaseline = &bl
	}
	c.tempDataStore = nil
	return c
}
```

Read `Damage` (`internal/items/itemspec.go`) for any other slice or map field and clone it too.

Check `Damage` (inside `SpecBaseline`) and every `Item` field kind against `encodeValue`: if any
kind reaches the `panic`, add its case and a `NormalForms` case for it. Check `reflect.Pointer`
exists in the repo's Go version (`go.mod`); otherwise `reflect.Ptr`.

Then in `internal/items/stacking.go`:

```go
// SameStack reports whether a and b are exact twins: the same stacking
// identity (stack_identity.go). One rule for the pack, the panel, the deck,
// storage and the floor list.
func SameStack(a, b Item) bool {
	return bytes.Equal(stackIdentity(a), stackIdentity(b))
}
```

`Stacks` computes each item's identity once and groups by it (plus the spoiled split), in
first-seen order:

```go
func Stacks(list []Item, spoiled func(Item) bool) []Stack {
	var out []Stack
	at := map[string]int{} // identity + spoiled -> index in out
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
```

`StackKey(it, spoiled)` returns `stackDigest(stackIdentity(it), spoiled)`. Rewrite the doc comments
of `SameStack` and `StackKey` to describe the identity (remove the field lists and the dotted
format). Remove `keyFlag` if nothing else uses it. Imports (P16): `stacking.go` drops `fmt` and
`encoding/hex` if nothing else in it uses them, and adds `bytes`; run `go build ./internal/items/`.

- [ ] **Step 4: update the key format tests** in `stacking_test.go`: in
  `TestStackKey_SpecOverrideHidesItsAddress` the regex becomes `^[0-9a-f]{32}$`; add to
  `TestStackKey_AgreesWithSameStack`'s variants `{ItemId: 501, MakerName: "Ana"}`,
  `{ItemId: 501, MakerName: "Bo"}`, `{ItemId: 502, CraftedRound: 5}`, `{ItemId: 502, CraftedRound: 6}`,
  `{ItemId: 501, CraftedRound: 5}`, `{ItemId: 501, CraftedRound: 6}`.

- [ ] **Step 5: run** `go test ./internal/items/ -count=1` (all pass), then
  `go test ./internal/characters/ ./internal/actions/ ./internal/usercommands/ ./modules/gmcp/ ./internal/questengine/ ./internal/questloop/ -count=1`.
  A failure that pins the old dotted key is updated to build its key with `StackKey`; any other
  failure is a real change: stop and report it.

- [ ] **Step 6:** `gofmt -l internal/` prints nothing; commit
  `items: one stacking identity for SameStack, Stacks and StackKey`.

### Task 2: Storage hands out its own copy

**Files:** modify `internal/users/storage.go`, `internal/users/storage_test.go`,
`internal/usercommands/storage.go`, `modules/auctions/auctions.go`, `internal/actions/buy.go`.

- [ ] **Step 1: failing tests** in `internal/users/storage_test.go` (read the file first for its
  spec registration; reuse a registered component and potion id, or register them as the file does):

```go
// Owner A in storage: copies from two makers keep their own names.
func TestStorage_TakeOneKeepsEachMakersCopy(t *testing.T) {
	var s Storage
	mine, theirs := newComp(t), newComp(t)
	mine.MakerName, theirs.MakerName = "Ana", "Bo"
	require.True(t, s.AddItem(mine))
	require.True(t, s.AddItem(theirs))
	require.Equal(t, 2, s.SlotCount(), "two makers, two slots")
	got := map[string]int{}
	for _, itm := range s.GetItems() {
		unit, _, ok := s.TakeOne(itm)
		require.True(t, ok)
		got[unit.MakerName]++
	}
	assert.Equal(t, map[string]int{"Ana": 1, "Bo": 1}, got)
	assert.Equal(t, 0, s.SlotCount())
}

// Potions keep their own age and skill.
func TestStorage_PotionsKeepTheirOwnAge(t *testing.T) {
	var s Storage
	fresh, old := newPotion(t), newPotion(t)
	fresh.CraftedRound, fresh.CraftSkill = 900, 60
	old.CraftedRound, old.CraftSkill = 100, 20
	s.AddItem(fresh)
	s.AddItem(old)
	rounds := map[uint64]int{}
	for _, itm := range s.GetItems() {
		unit, _, ok := s.TakeOne(itm)
		require.True(t, ok)
		rounds[unit.CraftedRound] = unit.CraftSkill
	}
	assert.Equal(t, map[uint64]int{900: 60, 100: 20}, rounds)
}

// Every unit out of one slot has its own id; the slot keeps its own until
// its last unit (Storage.FindItem's handle, P7).
func TestStorage_TakeOneGivesEachUnitItsOwnId(t *testing.T) {
	var s Storage
	ore := newComp(t)
	for range 3 {
		s.AddItem(ore)
	}
	require.Equal(t, 1, s.SlotCount())
	slotId := s.Slots[0].Item.UUID
	seen := map[string]bool{}
	for n := 3; n > 0; n-- {
		unit, _, ok := s.TakeOne(ore)
		require.True(t, ok)
		assert.False(t, seen[unit.UUID.String()], "a fresh id each time")
		seen[unit.UUID.String()] = true
		if n > 1 {
			assert.NotEqual(t, slotId, unit.UUID)
			assert.Equal(t, slotId, s.Slots[0].Item.UUID, "the slot keeps its id")
			assert.Equal(t, n-1, s.Slots[0].Count)
		} else {
			assert.Equal(t, slotId, unit.UUID, "the last unit is the slot's own item")
		}
	}
	assert.Equal(t, 0, s.SlotCount())
}

// Undo puts storage back exactly as it was: same slots, same order, same count.
func TestStorage_TakeOneUndo(t *testing.T) {
	var s Storage
	a, b := newComp(t), newPotion(t)
	s.AddItem(a)
	s.AddItem(a)
	s.AddItem(b)
	before := s.GetSlots()
	_, undo, ok := s.TakeOne(a)
	require.True(t, ok)
	undo()
	assert.Equal(t, before, s.GetSlots())
	_, undo, ok = s.TakeOne(b) // the last unit of its slot
	require.True(t, ok)
	undo()
	assert.Equal(t, before, s.GetSlots())
}

func TestStorage_TakeOneOfNothing(t *testing.T) {
	var s Storage
	_, _, ok := s.TakeOne(newComp(t))
	assert.False(t, ok)
}
```

`newComp(t)` and `newPotion(t)` return `items.New(<id>)` of a registered component and potion
spec; write them beside the tests if the file has no such helpers.

- [ ] **Step 2: run, see them fail** (`TakeOne` undefined):
  `go test ./internal/users/ -run TestStorage_TakeOne -count=1`.

- [ ] **Step 3: implement** in `internal/users/storage.go`:

```go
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
	spec := i.GetSpec() // GetSpec returns a value; IsStackable takes a pointer (P15)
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
```

Add to `internal/items/stack_identity.go` (Task 1's file; this task adds it):

```go
// TwinOf is SameStack with i's identity worked out once: the test a loop
// over many candidates (a bank's slots) runs.
func TwinOf(i Item) func(Item) bool {
	id := stackIdentity(i)
	return func(o Item) bool { return bytes.Equal(id, stackIdentity(o)) }
}
```

`AddItem`'s merge loop uses `items.TwinOf(i)` the same way. Delete `Storage.RemoveItem` (P18,
review A-011): its one caller moves to `TakeOne`; move any test that called it onto `TakeOne`.
Update `internal/users/context.md`'s retrieval example (FindItem, StoreItem, RemoveItem) to
FindItem, `TakeOne`, acquire, `undo` on refusal. Add the `slices` import.

In `internal/usercommands/storage.go`:

```go
// storageRemoveQuiet transfers one unit of itm from storage to the player.
// No player-facing message is sent; the caller is expected to print a
// summary. Returns false, storage untouched, if storage holds none or the
// player cannot carry it.
func storageRemoveQuiet(user *users.UserRecord, itm items.Item) bool {
	unit, undo, ok := user.ItemStorage.TakeOne(itm)
	if !ok {
		return false
	}
	if !acquire.AcquireItem(user, unit, acquire.AcquireStorage) {
		undo()
		return false
	}
	return true
}
```

Read `storageRemoveOne` and the callers (P8): `storageSayRetrieved(user, 1, itm.DisplayName())`
still reads the same name, so they need no change. Fix the comment at `craft.go:270-272` ("places
the item on the character FIRST and only removes it from storage if that succeeds") to say storage
is put back when the player cannot carry it.

In `modules/auctions/auctions.go`, each delivery loop over `count` (P10, both the online and the
offline winner) hands `unit`, where:

```go
for n := range count {
	unit := a.ItemData
	if n > 0 {
		unit = unit.SplitCopy() // each unit of a lot is its own copy
	}
	...use unit where the loop used a.ItemData / itemCopy...
}
```

Keep `a.ItemData.DisplayName()` in the messages.

In `internal/actions/buy.go:628`: `bought = bought.SplitCopy()` replaces
`bought.UUID = items.NewItemUUID()`.

- [ ] **Step 4: auction tests**: read `modules/auctions/*_test.go` for how a finished lot is
  delivered in tests; add three cases for a seized lot of 3 (P10, review A-005): a winner with room
  (3 copies in the pack); a winner whose pack fits 1 (1 in the pack, 2 in the inbox); an offline
  winner (3 in the inbox). In each, the 3 copies have 3 different `UUID`s, and changing one
  delivered copy's `Adjectives` leaves the others unchanged. If no test reaches the delivery,
  report that and add the smallest test that does.

- [ ] **Step 5: command-level tests** in `internal/usercommands/storage_take_test.go` (review
  A-004). Read an existing `internal/usercommands` storage test for how it builds a user with
  storage and a registered component spec, then:
  - `TestStorageRemoveQuiet_RefusedLeavesStorageAsItWas`: a player who cannot carry (fill the pack
    past `StoreItem`'s limit, as the carry tests do) holds a slot of 3; `storageRemoveQuiet`
    returns false; `GetSlots()` and the pack are unchanged.
  - `TestStorageRemoveQuiet_EachUnitItsOwnId`: with room, three calls on that slot put 3 copies
    with 3 different `UUID`s in the pack and empty the slot.
  - `TestStorageRemoveQuiet_OwnComponentsStayOwn`: deposit a component with `MakerName` set to the
    player's name and one with another name; take both out; `crafting.CheckOwnComponents` (read
    its signature, `internal/crafting/crafting.go:552`) accepts the player's copy and refuses the other.

- [ ] **Step 6: the quest-gear guard** (P17): `storageRemoveQuiet` no longer calls `RemoveItem`;
  remove its entry from `internal/guards/quest_given_ways_out_guard_test.go` (the guard fails on
  a listed function that makes fewer calls). Run `go test . ./internal/guards/ -count=1`.

- [ ] **Step 7: run** `go test ./internal/users/ ./internal/usercommands/ ./modules/auctions/ ./internal/actions/ . ./internal/guards/ -count=1`;
  gofmt; commit `storage: hand out each unit as its own copy`.

### Task 3: Reload removes the bundle it emptied

**Files:** `internal/actions/combat_reload.go`, `internal/actions/combat_reload_test.go`.

- [ ] **Step 1: failing test**, after `TestReload_LastUse_RemovesBundle`:

```go
// Two bundles that share an id (P12): emptying the first removes the first,
// not the full one at the end of the pack.
func TestReload_LastUse_RemovesTheBundleItEmptied(t *testing.T) {
	char := characters.New()
	char.Equipment.Weapon = reloadRangedWeapon(1, "arrows")
	first := reloadAmmoBundle(3, "arrows", 1)
	twin := first
	twin.Uses = 5
	char.Items = append(char.Items, first, twin)
	actor := newStubActor(char, newTestRoom())

	res := chamberNextRound(actor)

	require.True(t, res.BundleEmptied)
	require.Len(t, char.Items, 1)
	assert.Equal(t, 5, char.Items[0].Uses, "the full bundle stays")
}
```

- [ ] **Step 2: run, see it fail** (`Uses` 0 survives):
  `go test ./internal/actions/ -run TestReload_LastUse -count=1`.
- [ ] **Step 3:** add to `internal/characters/inventory.go`, beside `RemoveItem`:

```go
// RemoveItemAt removes the backpack item at idx (c.Items) and reports it,
// for a caller that already holds the index of the copy it means: twins
// that share an id make RemoveItem's search pick the wrong one.
func (c *Character) RemoveItemAt(idx int) (items.Item, bool) {
	if idx < 0 || idx >= len(c.Items) {
		return items.Item{}, false
	}
	itm := c.Items[idx]
	c.Items = slices.Delete(c.Items, idx, idx+1)
	return itm, true
}
```

  Read `RemoveItem` (`inventory.go:284-296`) first: if it does anything besides the slice delete,
  `RemoveItemAt` does the same. In `chamberNextRound`, `char.RemoveItemAt(bundleIdx)` replaces
  `char.RemoveItem(char.Items[bundleIdx])`; fix the comment above it.
- [ ] **Step 4: the guard counts it** (P17, review A-010): in
  `quest_given_ways_out_guard_test.go`, the call match takes `RemoveItemAt` as well as
  `RemoveItem` (one more name, so a removal by index can never slip past the guard); the
  `chamberNextRound` entry stays `{removeConsumed, 1, ...}`. Update the guard's top comment to
  name both. Run `go test . ./internal/guards/ -count=1`.
- [ ] **Step 5:** run `go test ./internal/actions/ ./internal/characters/ . ./internal/guards/ -count=1`;
  gofmt; commit `actions: reload removes the bundle it emptied`.

### Task 4: The floor list follows the one rule

**Files:** `internal/usercommands/look.go:853-887`; a test file
`internal/usercommands/look_floor_stack_test.go`.

- [ ] **Step 1: failing test.** Read `look_corpse_observer_hiding_test.go` for how a test builds
  a lit room, puts a viewer in it and reads `look`'s text; build the same scene and put on the
  floor: a bought copy and a quest copy (`QuestGiven: true`) of one item; two copies of a second
  item with different `Uses`; two exact twins of a third. Assert the text shows the first item on
  two lines, one ending `(quest gear)`; the second item on two lines; the third once with
  `(x2)`. Run it: it fails (today: one line each for the first two).
- [ ] **Step 2: implement**:

```go
	// The floor list groups by the one stacking rule (items.Stacks), as the
	// pack and the panel do, with the same marks (owner 2026-12-10).
	var floor []items.Item
	for _, item := range room.Items {
		if !item.IsValid() {
			room.RemoveItem(item, false)
			continue
		}
		// A fixture shows as part of the room, above (R9).
		if item.IsFixture() {
			continue
		}
		floor = append(floor, item)
	}
	for _, st := range items.Stacks(floor, nil) {
		// A found bauble left lying shows where: "(on the bookshelf)".
		name := st.Item.DisplayNameFor(user.UserId) + st.Item.BaubleSpotSuffix()
		_, shown := markedListName(st.Marks(), name, name, name, name)
		if st.Count > 1 {
			shown = fmt.Sprintf(`%s <ansi fg="uses-left">(x%d)</ansi>`, shown, st.Count)
		}
		groundStuff = append(groundStuff, shown)
	}
```

  Check what `markedListName`'s formatted form adds (P14) against how `groundStuff` entries are
  coloured today; keep today's colours for unmarked lines.
- [ ] **Step 3:** run `go test ./internal/usercommands/ -count=1`; update any pinned look text that
  this changes only where the new grouping explains it; gofmt; commit
  `look: the floor list groups by the one stacking rule`.

### Task 5: Docs and checks

- [ ] **Step 1:** `internal/items/context.md` (the identity, the ignore set, `SplitCopy`),
  `internal/users/context.md` (`TakeOne`), `internal/usercommands/context.md` (the floor list,
  `storageRemoveQuiet`). Run `python tools/context_md_audit.py` and compare its count with master.
- [ ] **Step 2:** `docs/PATCH_NOTES.md`, neutral wording: "Crafted goods now keep who made them,
  and potions and food keep their own age, in storage and in your pack. Batches made at different
  times or by different crafters are listed apart. The list of things on the floor groups items the
  way your pack does."
- [ ] **Step 3:** gates (`dogmud-shipping`): gofmt, `go build ./...`, `go test ./...`, every jstest
  and `node --check`, `bash tools/lint.sh`, a boot check (Server Ready, no panic).
- [ ] **Step 4:** a benchmark sanity check (review A-012), before and after: `Stacks` over 200
  items, and `Storage.AddItem` plus `TakeOne` against a bank of 100 slots; report the numbers to
  the owner (no pass/fail bound).
- [ ] **Step 5:** skeptics CAR on the branch diff; field-feedback entry; fix what holds up.

### Task 6: Private fork, hands-on, merge

- [ ] **Step 1:** ask the owner before creating the security advisory and its private fork
  (outward-facing). On yes, create it as on 2026-11-18 and push the branch there only.
- [ ] **Step 2: hands-on (owner or Malia), ordinary player steps, floor list only** (Decisions:
  the storage case has no ordinary-steps route, P20 and P21; tests prove it): with a bow, buy two
  Quivers of Arrows (item 30062, 24 uses, sold where blacksmithing goods are) and shoot a few
  arrows at a mob so one quiver is part used; drop both: `look` shows two lines (today it shows one
  line, `(x2)`, because the floor key ignores uses left, P14). Two untouched quivers dropped show
  one line with `(x2)`. Also check `storage` still stores and takes out ordinary stackables (a few
  Small Red Potions) on one row. Potions and rations are single use (30001, 30013), so they cannot
  make a part-used copy. Before handing this to the owner, walk the route once on a test server to
  confirm a shop in reach sells the quiver and a bow.
- [ ] **Step 3:** merge as on 2026-11-18 (to master, owner's say), no deploy until the touch arc's
  deploy (owner 2026-12-10).
