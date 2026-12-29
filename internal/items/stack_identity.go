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

// stackFieldSpec caches one exported, non-ignored Item field for stackIdentity,
// using a direct non-reflection encoder for known fields and falling back to
// reflect automatically if a new exported field is added to Item.
type stackFieldSpec struct {
	prefix         string
	isCraftedRound bool
	write          func(b *bytes.Buffer, it *Item)
}

// stackFields is precomputed once from reflect.TypeFor[Item]() so stackIdentity
// keeps automatic field-discovery semantics with zero per-call reflection on
// known Item fields.
var stackFields []stackFieldSpec

// init precomputes the exported, non-ignored Item field descriptors for stackIdentity.
func init() {
	t := reflect.TypeFor[Item]()
	stackFields = make([]stackFieldSpec, 0, t.NumField())
	for i := range t.NumField() {
		f := t.Field(i)
		if !f.IsExported() {
			continue // tempDataStore: unsaved scratch
		}
		if _, skip := stackIgnored[f.Name]; skip {
			continue
		}
		idx := i
		sf := stackFieldSpec{
			prefix:         f.Name + "=",
			isCraftedRound: f.Name == "CraftedRound",
		}
		switch f.Name {
		case "ItemId":
			sf.write = func(b *bytes.Buffer, it *Item) { writeField(b, strconv.Itoa(it.ItemId)) }
		case "Blob":
			sf.write = func(b *bytes.Buffer, it *Item) { writeField(b, it.Blob) }
		case "Uses":
			sf.write = func(b *bytes.Buffer, it *Item) { writeField(b, strconv.Itoa(it.Uses)) }
		case "LastUsedRound":
			sf.write = func(b *bytes.Buffer, it *Item) { writeField(b, strconv.FormatUint(it.LastUsedRound, 10)) }
		case "CraftedRound":
			sf.write = func(b *bytes.Buffer, it *Item) { writeField(b, strconv.FormatUint(it.CraftedRound, 10)) }
		case "CraftSkill":
			sf.write = func(b *bytes.Buffer, it *Item) { writeField(b, strconv.Itoa(it.CraftSkill)) }
		case "BottleMultiplier":
			sf.write = func(b *bytes.Buffer, it *Item) { writeField(b, strconv.FormatInt(bottleStep(it.BottleMultiplier), 10)) }
		case "MakerName":
			sf.write = func(b *bytes.Buffer, it *Item) { writeField(b, it.MakerName) }
		case "MaterialQuality":
			sf.write = func(b *bytes.Buffer, it *Item) { writeField(b, strconv.FormatUint(uint64(it.MaterialQuality), 10)) }
		case "CraftedData":
			sf.write = func(b *bytes.Buffer, it *Item) {
				if it.CraftedData == nil {
					writeField(b, "nil")
				} else {
					encodeValue(b, reflect.ValueOf(it.CraftedData))
				}
			}
		case "Preserved":
			sf.write = func(b *bytes.Buffer, it *Item) { writeField(b, strconv.FormatBool(it.Preserved)) }
		case "Spec":
			sf.write = func(b *bytes.Buffer, it *Item) {
				if it.Spec == nil {
					writeField(b, "nil")
				} else if it.CraftedData != nil && it.Spec.IsStackable() {
					// Stackable crafted items (components, potions, food, ammo) hash
					// Spec by canonical value so batch outputs and YAML-reloaded twins
					// stack cleanly while distinct rolls stay separate.
					encodeValue(b, reflect.ValueOf(it.Spec))
				} else {
					writeField(b, strconv.FormatUint(specKey(it.Spec), 16))
				}
			}
		case "Affixed":
			sf.write = func(b *bytes.Buffer, it *Item) { writeField(b, strconv.FormatBool(it.Affixed)) }
		case "Uncursed":
			sf.write = func(b *bytes.Buffer, it *Item) { writeField(b, strconv.FormatBool(it.Uncursed)) }
		case "Enchantments":
			sf.write = func(b *bytes.Buffer, it *Item) { writeField(b, strconv.FormatUint(uint64(it.Enchantments), 10)) }
		case "Adjectives":
			sf.write = func(b *bytes.Buffer, it *Item) {
				writeField(b, strconv.Itoa(len(it.Adjectives)))
				for _, a := range it.Adjectives {
					writeField(b, a)
				}
			}
		case "EnchantTier":
			sf.write = func(b *bytes.Buffer, it *Item) { writeField(b, strconv.Itoa(it.EnchantTier)) }
		case "EnchantUses":
			sf.write = func(b *bytes.Buffer, it *Item) { writeField(b, strconv.Itoa(it.EnchantUses)) }
		case "EnchantType":
			sf.write = func(b *bytes.Buffer, it *Item) { writeField(b, it.EnchantType) }
		case "EnchantBaseline":
			sf.write = func(b *bytes.Buffer, it *Item) {
				if it.EnchantBaseline == nil {
					writeField(b, "nil")
				} else {
					encodeValue(b, reflect.ValueOf(it.EnchantBaseline))
				}
			}
		case "ReservePool":
			sf.write = func(b *bytes.Buffer, it *Item) { writeField(b, it.ReservePool) }
		case "QuestGiven":
			sf.write = func(b *bytes.Buffer, it *Item) { writeField(b, strconv.FormatBool(it.QuestGiven)) }
		case "Bauble":
			sf.write = func(b *bytes.Buffer, it *Item) { writeField(b, it.Bauble) }
		default:
			sf.write = func(b *bytes.Buffer, it *Item) {
				encodeValue(b, reflect.ValueOf(*it).Field(idx))
			}
		}
		stackFields = append(stackFields, sf)
	}
}

// stackIdentity is it's stacking identity: every field but the ignored ones,
// in field order, each as name, then a length-prefixed value. SameStack,
// Stacks and StackKey all read it, so they cannot disagree.
func stackIdentity(it Item) []byte {
	var b bytes.Buffer
	b.Grow(512) // one allocation for a typical item, not a doubling series
	for _, sf := range stackFields {
		if sf.isCraftedRound && !stacksByRound(it) {
			continue
		}
		b.WriteString(sf.prefix)
		sf.write(&b, &it)
	}
	return b.Bytes()
}

// TwinOf is SameStack with i's identity worked out once: the test a loop
// over many candidates (a bank's slots) runs.
func TwinOf(i Item) func(Item) bool {
	id := stackIdentity(i)
	return func(o Item) bool {
		// ItemId is part of the identity, so a different one settles it
		// without the reflection walk: most slots of a bank fail here.
		if o.ItemId != i.ItemId {
			return false
		}
		return bytes.Equal(id, stackIdentity(o))
	}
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
	c.CraftedData = i.CraftedData.Clone()
	c.tempDataStore = nil
	return c
}
