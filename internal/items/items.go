package items

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"math"

	"github.com/GoMudEngine/GoMud/internal/casing"
	"github.com/GoMudEngine/GoMud/internal/colorpatterns"
	"github.com/GoMudEngine/GoMud/internal/dice"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/GoMudEngine/GoMud/internal/uuid"
)

//
// Item is used for item instances
// Flat specs are found by loading the spec of the item id.
// Anything in this struct is mutable.
//

var (
	ItemDisabledSlot = Item{ItemId: -1}

	// -short suffix should also be defined in case shorthand symbols are preferred
	adjectiveSwaps = map[string]string{
		// Is the item exploding?
		`exploding`:       `<ansi fg="red">!!!Exploding!!!</ansi>`,
		`exploding-short`: `<ansi fg="red">!!!/ansi>`,
	}
)

const (
	// TODO: Centralize these types somewhere, eventually?
	UUIDItem = uuid.IDType(0b00000001)
)

// Instance properties that may change
type Item struct {
	ItemId           int             `yaml:"itemid,omitempty"`
	UUID             uuid.UUID       `yaml:"-"`                           // `yaml:"uuid,omitempty"`
	Blob             string          `yaml:"blob,omitempty"`              // Does this item have a blob? Should be base64 encoded.
	Uses             int             `yaml:"uses,omitempty"`              // How many uses it has left
	Loaded           bool            `yaml:"loaded,omitempty"`            // Ranged weapons: projectile chambered/nocked
	DropChance       int             `yaml:"dropchance,omitempty"`        // Per-instance drop chance 1-100 used by ShouldDrop. 0 = unset, use caller's defaultChance.
	LastUsedRound    uint64          `yaml:"lastusedround,omitempty"`     // Last round this item was used
	CraftedRound     uint64          `yaml:"crafted_round,omitempty"`     // Round when this item was crafted
	CraftSkill       int             `yaml:"craft_skill,omitempty"`       // Crafter's skill level at craft time
	BottleMultiplier float64         `yaml:"bottle_multiplier,omitempty"` // Aging speed from the bottle used during crafting
	MakerName        string          `yaml:"maker_name,omitempty"`        // Cosmetic crafter attribution (skill 30+)
	MaterialQuality  MaterialQuality `yaml:"material_quality,omitempty"`  // Raw material grade (0=standard, 1=poor, 2=fine)
	CraftedData      *CraftedMeta    `yaml:"crafted_data,omitempty"`      // Provenance and salvage-wear metadata for CE-1 staged crafts
	Preserved        bool            `yaml:"preserved,omitempty"`         // Held by a preserving bandolier; anywhere else it has rotted (Item.AgingAt)
	Spec             *ItemSpec       `yaml:"overrides,omitempty"`
	Affixed          bool            `yaml:"affixed,omitempty"`         // Instance-loot affix-scaled item (sellable + value-scaled; distinct from enchanted)
	Uncursed         bool            `yaml:"uncursed,omitempty"`        // Is this item uncursed?
	Enchantments     uint8           `yaml:"enchantments,omitempty"`    // Is this item enchanted?
	Adjectives       []string        `yaml:"adjectives,omitempty"`      // Decorative text for the name of the item (e.g. "exploding")
	EnchantTier      int             `yaml:"enchanttier,omitempty"`     // Current enchantment power tier (0+)
	EnchantUses      int             `yaml:"enchantuses,omitempty"`     // Accumulated uses toward next tier
	EnchantType      string          `yaml:"enchanttype,omitempty"`     // Enchantment type ID (links to enchantment def)
	EnchantBaseline  *SpecBaseline   `yaml:"enchantbaseline,omitempty"` // Numeric spec BEFORE any enchantment; see SpecBaseline
	ReservePool      string          `yaml:"reservepool,omitempty"`     // "health", "stamina", or "conviction"
	StashedBy        int             `yaml:"stashedby,omitempty"`       // userid of whoever stashed this item
	QuestGiven       bool            `yaml:"questgiven,omitempty"`      // A quest handed out this copy (acquire.AcquireItemForChar marks it); it fades when it leaves its holder. See IsQuestGiven
	DetuneMigrated   bool            `yaml:"detunemigrated,omitempty"`  // U10d: this ranged weapon is already on the post-detune line; see detune_migration.go
	Bauble           string          `yaml:"bauble,omitempty"`          // Bauble catalog record id (internal/baubles); the name, description, value and weight come from the catalog
	BaubleSpot       string          `yaml:"baublespot,omitempty"`      // Where a found bauble lies in its room ("on the bookshelf"); cleared once anyone carries it
	BaubleHousehold  int             `yaml:"baublehousehold,omitempty"` // Room id of the household a found bauble belongs to; taking it there is theft. Cleared once carried
	BaubleLeftAt     int64           `yaml:"baubleleftat,omitempty"`    // Unix seconds a found bauble was left lying untaken; it vanishes BaubleUntakenHours later. Cleared once carried
	tempDataStore    map[string]any  // Temporary data store for this item. Not saved to disk.
}

// NewItemUUID mints a fresh per-instance item UUID. Used when handing an
// existing item a new identity (e.g. reselling a shop-stored affixed item whose
// UUID was not persisted).
func NewItemUUID() uuid.UUID {
	return uuid.New(UUIDItem)
}

func New(itemId int) Item {
	itemSpec := GetItemSpec(itemId)

	newItm := Item{}
	if itemSpec != nil {
		newItm.UUID = uuid.New(UUIDItem)
		newItm.ItemId = itemId
		if itemSpec.Uses > 0 {
			newItm.Uses = itemSpec.Uses
		}
		// Anything minted now is already on the post-U10d ranged line, so stamp
		// it as migrated. Only the eight detuned bow ids carry the flag, to keep
		// it out of every other item's save footprint. See MigrateDetunedBow.
		if _, isDetunedBow := preDetuneBowMultipliers[itemId]; isDetunedBow {
			newItm.DetuneMigrated = true
		}
	}

	newItm.Validate()

	return newItm
}

// ShouldDrop rolls 1-100 against this item's per-instance DropChance and
// returns true if the item should drop. If DropChance is unset (<= 0), it
// uses defaultChance instead, and a defaultChance of 0 or less means the item
// never drops (#585: the caller has already resolved "absent" to its own
// default, so a 0 here is an authored never). Used by mob death-loot logic
// for both carried and equipped items; the only difference is what
// defaultChance the call site passes: carried items pass 100 (always drop
// unless a per-item chance lowers it), equipped items pass
// mob.EquippedDropChance() (gated by the mob-wide chance unless a per-item
// chance overrides it).
//
// A per-item DropChance of 0 still means unset: the field is omitempty, so a
// saved 0 cannot be told from an absent key, and no item data authors one.
func (i Item) ShouldDrop(defaultChance int) bool {
	chance := i.DropChance
	if chance <= 0 {
		chance = defaultChance
	}
	if chance <= 0 {
		return false
	}
	if chance >= 100 {
		return true
	}
	return util.Rand(100) < chance
}

func (i *Item) HasAdjective(adj string) bool {
	if i.Adjectives == nil {
		return false
	}

	return slices.Contains(i.Adjectives, adj)
}

func (i *Item) SetAdjective(adj string, addToList bool) {
	if i.Adjectives == nil {
		i.Adjectives = []string{}
	}
	for idx, a := range i.Adjectives {
		if a == adj {
			if addToList {
				return
			} else {
				i.Adjectives = append(i.Adjectives[:idx], i.Adjectives[idx+1:]...)
				return
			}
		}
	}
	if addToList {
		i.Adjectives = append(i.Adjectives, adj)
	}
}

// performs a break test and returns true if the item breaks
// Pass a uint8 to increase the chance of breaking.
func (i *Item) BreakTest(increaseChance ...int) bool {
	bc := i.GetSpec().BreakChance
	if bc < 1 {
		return false
	}
	randNum := uint8(util.Rand(100))
	if len(increaseChance) > 0 {
		if uint8(increaseChance[0]) >= randNum {
			randNum = 0
		} else {
			randNum -= uint8(increaseChance[0])
		}
	}
	return bc > randNum
}

func (i *Item) SetTempData(key string, value any) {

	if i.tempDataStore == nil {
		i.tempDataStore = make(map[string]any)
	}

	if value == nil {
		delete(i.tempDataStore, key)
		return
	}
	i.tempDataStore[key] = value
}

func (i *Item) GetTempData(key string) any {

	if i.tempDataStore == nil {
		i.tempDataStore = make(map[string]any)
	}

	if value, ok := i.tempDataStore[key]; ok {
		return value
	}
	return nil
}

// HasChrysalisEnchantment returns true if the item has a Chrysalis enchantment bound to it.
func (i *Item) HasChrysalisEnchantment() bool {
	return i.EnchantType != ""
}

func (i Item) IsDisabled() bool {
	return i.ItemId < 0
}

// IsRangedWeapon reports whether this item is a shooting-subtype weapon
// (bow, crossbow, pistol, sling).
func (i *Item) IsRangedWeapon() bool {
	if i.ItemId == 0 {
		return false
	}
	spec := i.GetSpec()
	return spec.Type == Weapon && spec.Subtype == Shooting
}

func (i *Item) Validate() {
	if i.ItemId < 1 {
		return
	}

	// Make sure has a uid
	if i.UUID.IsNil() {
		i.UUID = uuid.New(UUIDItem)
	}

	iSpec := i.GetSpec()
	if iSpec.ItemId > 0 {
		if i.Uses == 0 && iSpec.Uses > 0 {
			i.Uses = iSpec.Uses
		}
	}

}

func (i *Item) GetLongDescription() string {
	return i.longDescriptionFrom(i.GetSpec())
}

// longDescriptionFrom is GetLongDescription over a spec already resolved
// (GetSpec, or GetSpecFor for one viewer).
func (i *Item) longDescriptionFrom(iSpec ItemSpec) string {

	longDesc := strings.Builder{}

	longDesc.WriteString(i.EffectiveDescription(iSpec))

	if iSpec.Type == Readable {

		longDesc.WriteString("\n")
		longDesc.WriteString(` - You should probably <ansi fg="command">read</ansi> this.`)

	} else if iSpec.Subtype == Drinkable {

		longDesc.WriteString("\n")
		longDesc.WriteString(` - You could probably <ansi fg="command">quaff</ansi> this.`)

	} else if iSpec.Subtype == Edible {

		longDesc.WriteString("\n")
		if iSpec.Type == Drink {
			longDesc.WriteString(` - You could probably <ansi fg="command">drink</ansi> this.`)
		} else {
			longDesc.WriteString(` - You could probably <ansi fg="command">eat</ansi> this.`)
		}

	} else if iSpec.Type == Lockpicks {

		longDesc.WriteString("\n")
		longDesc.WriteString(` - These are used with the <ansi fg="command">picklock</ansi> command.`)

	} else if iSpec.Type == Key {

		longDesc.WriteString("\n")
		longDesc.WriteString(` - When you find the right door, keys are added to your <ansi fg="command">keyring</ansi> automatically.`)

	} else if iSpec.Subtype == Wearable {

		longDesc.WriteString("\n")
		longDesc.WriteString(fmt.Sprintf(`- It looks like wearable %s equipment.`, iSpec.Type))

	} else if iSpec.Type == Weapon {

		longDesc.WriteString("\n")
		longDesc.WriteString(fmt.Sprintf(`- It looks like a %d-Handed weapon.`, iSpec.Hands))

		if iSpec.Subtype == Claws {

			longDesc.WriteString("\n")
			longDesc.WriteString(`- It looks like a claws weapon. These can be dual wielded without training.`)

		} else if iSpec.Subtype == Shooting {

			longDesc.WriteString("\n")
			longDesc.WriteString(`- This can be fired into adjacent areas. (<ansi fg="command">help fire</ansi>)`)

		}

		if iSpec.WaitRounds > 0 {

			longDesc.WriteString("\n")
			longDesc.WriteString(fmt.Sprintf(`- It requires an extra %d round(s) between attacks.`, iSpec.WaitRounds))

		}

	} else if iSpec.Subtype == Usable {

		longDesc.WriteString("\n")
		longDesc.WriteString(` - You could probably <ansi fg="command">use</ansi> this.`)

	}

	if i.MakerName != "" && !i.HasEmbeddedMaker(iSpec) {
		longDesc.WriteString("\n")
		longDesc.WriteString(fmt.Sprintf(
			` - <ansi fg="yellow-bold">Made by %s</ansi>`, i.MakerName))
	}

	return longDesc.String()
}

func (i *Item) IsBetterThan(otherItm Item) bool {

	if otherItm.ItemId < 1 {
		return i.ItemId > 0 // As long as the other item isn't also zero, it's better.
	}
	// Whichever is higher value is better
	return i.GetSpec().Value > otherItm.GetSpec().Value
}

func (i *Item) GetSpec() ItemSpec {
	if i.Spec != nil {
		return *i.Spec
	}
	iSpec := GetItemSpec(i.ItemId)
	if iSpec == nil {
		iSpec = &ItemSpec{}
	}
	if i.Bauble != `` {
		return baubleSpec(*iSpec, i.Bauble)
	}
	return *iSpec
}

func (i *Item) AddWornCondition(conditionId int) {
	if i.Spec == nil {
		specCopy := *GetItemSpec(i.ItemId)
		i.Spec = &specCopy
	}

	i.Spec.WornConditionIds = append(i.Spec.WornConditionIds, conditionId)
}

func (i *Item) Rename(newName string, displayNameOrStyle ...string) {
	if i.Spec == nil {
		specCopy := *GetItemSpec(i.ItemId)
		i.Spec = &specCopy
	}

	i.Spec.Name = newName

	if len(displayNameOrStyle) > 0 {
		// Just in case color short tags are being used...
		i.Spec.DisplayName = util.ConvertColorShortTags(displayNameOrStyle[0])

	} else {
		i.Spec.DisplayName = ``
	}
}

func (i *Item) Redescribe(newDescription string) {
	if i.Spec == nil {
		specCopy := *GetItemSpec(i.ItemId)
		i.Spec = &specCopy
	}

	i.Spec.Description = newDescription
}

func (i *Item) IsEnchanted() bool {
	return i.Enchantments > 0
}

func (i *Item) UnEnchant() {
	if i.IsEnchanted() {
		i.Spec = nil
		i.Enchantments = 0
	}
}

// The legacy upstream Item.Enchant (damage/defense/stat bonus enchanting) was
// removed 2026-08-03 with the DamageReduction field it wrote — the Chrysalis
// enchantment system (internal/enchantments) is the only live enchant path.
// UnEnchant above stays: it only clears Spec/Enchantments.

func (i *Item) Uncurse() {
	i.Uncursed = true
}

func (i *Item) IsCursed() bool {
	return i.GetSpec().Cursed && !i.Uncursed
}

// Gets the specifics of the item damage
// Considers overrides
func (i *Item) GetDiceRoll() (attacks int, dCount int, dSides int, bonus int, conditionOnCrit []int) {
	if i.ItemId < 1 {
		return 1, 1, 3, 0, []int{} // Default Damages
	}
	dmg := i.GetDamage()
	return dmg.Attacks, dmg.DiceCount, dmg.SideCount, dmg.BonusDamage, dmg.CritConditionIds
}

// Gets distribution damage parameters for the item.
// Returns (attacks, baseDamage, variance, critConditions).
// If the item uses BaseDamage/Variance, returns those directly.
// Otherwise, converts legacy dice notation to distribution parameters.
func (i *Item) GetDistributionDamage() (attacks int, baseDamage float64, variance float64, conditionOnCrit []int) {
	if i.ItemId < 1 {
		return 1, 2.0, 1.0, []int{} // Default unarmed
	}
	dmg := i.GetDamage()
	attacks = max(dmg.Attacks, 1)
	if dmg.BaseDamage > 0 {
		return attacks, float64(dmg.BaseDamage), float64(dmg.Variance), dmg.CritConditionIds
	}
	// Fallback: convert legacy dice to distribution
	mean, stdDev := dice.DiceToDistribution(dmg.DiceCount, dmg.SideCount, dmg.BonusDamage)
	return attacks, math.Round(mean), math.Round(stdDev), dmg.CritConditionIds
}

func (i *Item) IsSpecial() bool {
	iSpec := i.GetSpec()
	if len(i.Blob) > 0 {
		return true
	}
	if iSpec.Uses > 0 && iSpec.Uses != i.Uses {
		return true
	}
	if i.Spec != nil {
		return true
	}

	return false
}

func (i *Item) GetDamage() Damage {
	return i.GetSpec().Damage
}

// IsQuestGiven reports whether a quest handed out this copy (a dialogue
// topic's givesItem or a quest trigger's give_item; owner ruling 2026-11-22,
// #940). Such a copy is ordinary gear while its holder keeps it and fades
// away whenever it leaves their hands (actions.VanishQuestGiven); shops never
// buy it. The mark is on the copy, not the template: a bought or looted copy
// of the same item is unmarked.
func (i Item) IsQuestGiven() bool {
	return i.QuestGiven
}

func (i *Item) Equals(b Item) bool {
	return i.ItemId == b.ItemId && i.UUID == b.UUID
}

func (i *Item) IsValid() bool {

	if itemInfo := GetItemSpec(i.ItemId); itemInfo != nil {
		return true
	}
	return false
}

func (i *Item) GetBlob() string {
	if len(i.Blob) == 0 {
		return ``
	}

	decoded := util.Decode(i.Blob)
	return string(util.Decompress(decoded))
}

func (i *Item) SetBlob(blob string) {
	compressed := util.Compress([]byte(blob))
	i.Blob = util.Encode(compressed)
}

func (i *Item) AttrString() string {

	flags := []string{}

	if i.IsCursed() {
		flags = append(flags, `<ansi fg="item-cursed">c</ansi>`)
	}
	if i.IsEnchanted() {
		flags = append(flags, `<ansi fg="item-enchanted">e</ansi>`)
	}

	if len(flags) == 0 {
		return ``
	}

	return fmt.Sprintf(`<ansi fg="item-flags">[%s]</ansi>`, strings.Join(flags, ``))
}

func (i *Item) DisplayName() string {
	return i.displayNameFrom(i.GetSpec())
}

// SpecDisplayName is the display name an item of itemId would show, read from
// its spec without minting an item; "" when no spec exists.
func SpecDisplayName(itemId int) string {
	spec := GetItemSpec(itemId)
	if spec == nil {
		return ``
	}
	itm := Item{ItemId: itemId}
	return itm.displayNameFrom(*spec)
}

// WithMaterialQuality applies the Poor/Fine quality label to name. Standard
// (and unknown) quality returns name unchanged. When name opens with a leading
// article ("A ", "An ", "The ", "Some ", case-insensitive, after any leading
// ANSI tags or quest star), the quality word is inserted after the article and
// "An" is normalized to "A" because both "Poor" and "Fine" start with a
// consonant ("A Cluster of Wild Plums" -> "A Fine Cluster of Wild Plums",
// "An Ancient Shard" -> "A Poor Ancient Shard").
func WithMaterialQuality(name string, q MaterialQuality) string {
	var label string
	switch q {
	case QualityPoor:
		label = `Poor `
	case QualityFine:
		label = `Fine `
	default:
		return name
	}
	lead, body := nameLead(name)
	if first, rest, ok := leadingArticle(body); ok {
		switch strings.ToLower(first) {
		case `a`, `an`:
			article := `A`
			if len(first) > 0 && unicode.IsLower(rune(first[0])) {
				article = `a`
			}
			return lead + article + ` ` + label + rest
		default:
			return lead + first + ` ` + label + rest
		}
	}
	return label + name
}

// displayNameFrom is DisplayName over a spec already resolved (GetSpec, or
// GetSpecFor for one viewer).
func (i *Item) displayNameFrom(spec ItemSpec) string {
	if i.ItemId < 1 { // Used to represent item slots that are disabled
		if i.ItemId == 0 { // Used to represent item slots that are empty
			return `<ansi fg="item-nothing">-nothing-</ansi>`
		} else {
			return `<ansi fg="item-nothing">***disabled***</ansi>`
		}
	}

	questPrefix := ``
	if spec.QuestToken != `` {
		questPrefix = `<ansi fg="questflag">★</ansi>`
	}

	var suffix strings.Builder
	if adjLen := len(i.Adjectives); adjLen > 0 {
		suffix.WriteString(` <ansi fg="black-bold">(`)
		for i, adj := range i.Adjectives {
			if newAdj, ok := adjectiveSwaps[adj]; ok {
				suffix.WriteString(newAdj)
			} else {
				suffix.WriteString(adj)
			}
			if i < adjLen-1 {
				suffix.WriteString(`|`)
			}
		}
		suffix.WriteString(`)</ansi>`)
	}

	// Normalize the bare template name to canonical smart Title case. This is a
	// no-op on canonical templates (casing.Title is idempotent) but self-heals
	// stale per-instance name snapshots baked before the one-time template
	// casing sweep — e.g. an affixed drop minted as "drowned claws" renders as
	// "Drowned Claws" to match its (now Title-cased) template. An authored
	// DisplayName override is deliberate (and may carry ansi tags), so it is
	// rendered verbatim.
	return questPrefix + i.BaseDisplayNameFrom(spec) + suffix.String()
}

// BaseDisplayNameFrom renders the item's styled base name for an already
// resolved spec without quest-star prefixes or enchant/status adjectives.
// It honors authored spec.DisplayName (:colorpattern and literal overrides),
// normalizes spec.Name via casing.Title, applies Poor/Fine MaterialQuality
// prefixes, and applies gear power-level color bands when spec.DisplayName is
// empty.
func (i *Item) BaseDisplayNameFrom(spec ItemSpec) string {
	if i.ItemId < 1 {
		if i.ItemId == 0 {
			return `<ansi fg="item-nothing">-nothing-</ansi>`
		}
		return `<ansi fg="item-nothing">***disabled***</ansi>`
	}
	if spec.DisplayName != `` {
		if spec.DisplayName[0:1] == `:` {
			return WithMaterialQuality(colorpatterns.ApplyColorPattern(casing.Title(spec.Name), spec.DisplayName[1:]), i.MaterialQuality)
		}
		return WithMaterialQuality(spec.DisplayName, i.MaterialQuality)
	}
	return ApplyGearColor(i, spec, WithMaterialQuality(casing.Title(spec.Name), i.MaterialQuality))
}

func (i *Item) Name() string {

	if i.ItemId < 1 { // Used to represent item slots that are disabled
		if i.ItemId == 0 { // Used to represent item slots that are empty
			return `-nothing-`
		} else {
			return `***disabled***`
		}
	}

	return i.GetSpec().Name
}

func (i *Item) ShorthandId() string {
	if i.ItemId < 1 { // Used to represent item slots that are disabled
		return ``
	}

	return fmt.Sprintf(`!%d:%s`, i.ItemId, i.UUID.String())
}

func (i *Item) NameSimple() string {

	if i.ItemId < 1 { // Used to represent item slots that are disabled
		if i.ItemId == 0 { // Used to represent item slots that are empty
			return `-nothing-`
		} else {
			return `***disabled***`
		}
	}

	return i.GetSpec().NameSimple
}

func (i *Item) NameComplex() string {

	if i.ItemId < 1 { // Used to represent item slots that are disabled
		if i.ItemId == 0 { // Used to represent item slots that are empty
			return `<ansi fg="item-nothing">-nothing-</ansi>`
		} else {
			return `<ansi fg="item-nothing">***disabled***</ansi>`
		}
	}

	nm := i.DisplayName()

	if i.GetSpec().Damage.BonusDamage > 0 {
		nm = fmt.Sprintf(`%s <ansi fg="item-bonus-damage">+%d</ansi>`, nm, i.GetSpec().Damage.BonusDamage)
	}
	flagsStr := i.AttrString()
	if flagsStr != `` {
		nm = fmt.Sprintf(`%s %s`, flagsStr, nm)
	}
	return nm
}

func (i *Item) NameMatch(input string, allowContains bool) (partialMatch bool, fullMatch bool) {

	if i.ItemId < 1 { // Used to represent item slots that are empty
		return false, false
	}

	// Apostrophe-insensitive on both sides — "healers root" matches
	// "Healer's Root" (see util.NormalizeForMatch).
	input = util.NormalizeForMatch(input)
	simpleName := util.NormalizeForMatch(i.Name())

	// Also check against the display name which includes enchant adjectives.
	// This lets "devouring staff" and "staff" disambiguate correctly.
	displayName := util.NormalizeForMatch(i.NameSimple())
	// Build adjective-prefixed name for matching (e.g. "devouring staff")
	adjName := ""
	if len(i.Adjectives) > 0 {
		adjName = util.NormalizeForMatch(strings.Join(i.Adjectives, " ") + " " + i.NameSimple())
	}

	// Check all name variants. Every bauble also answers to the generic
	// bauble keywords, whatever its generated name.
	names := []string{simpleName, displayName, adjName}
	baublePartial := false
	if i.Bauble != `` {
		names = append(names, baubleKeywords...)
		// Baubles are named by the model, so players will refer to them by any
		// word of the name: `get doll` or `look childs doll` for "Small
		// Child's Doll" (see baubleWordMatch). Such a word match is only ever
		// a PARTIAL match: a bauble is a full match for its exact name or its
		// keyword (checked below like any item's), so it never outranks a
		// real item the player named in full, and among partial matches
		// FindMatchIn prefers the real item.
		// A finder-only bauble's i.Name() is its generic name, so it matches
		// by its generic words alone. Its hidden words never match, for its
		// finder either: matching is viewer-agnostic, and a hidden word that
		// matched would confirm the hidden text to anyone who typed it.
		wordPart, wordFull := baubleWordMatch(input, simpleName, displayName, withoutPossessives(i.Name()))
		baublePartial = wordPart || wordFull
	}
	for _, name := range names {
		if name == "" {
			continue
		}
		if allowContains {
			if strings.Contains(name, input) {
				if name == input {
					return true, true
				}
				return true, false
			}
		}
		if strings.HasPrefix(name, input) {
			if name == input {
				return true, true
			}
			return true, false
		}
	}

	return baublePartial, false
}

func (i *Item) StatMod(statName ...string) int {

	if i.ItemId < 1 {
		return 0
	}

	itemInfo := i.GetSpec()

	return itemInfo.StatMods.Get(statName...)
}

func startsWithVowel(s string) bool {
	if len(s) == 0 {
		return false
	}

	firstChar := unicode.ToLower(rune(s[0]))
	return firstChar == 'a' || firstChar == 'e' || firstChar == 'i' || firstChar == 'o' || firstChar == 'u'
}

// Provided a name and a list of items, find the first item that matches the name
// Will first provide a pair of starts-width and exact matches,
// and if not found then a contains.
func FindMatchIn(itemName string, items ...Item) (pMatch Item, fMatch Item) {

	if len(itemName) > 1 {
		if itemName[0] == '!' { // Special meaning to specify an item

			var itemIdMatch int = 0
			var itemUUIDMatch uuid.UUID = uuid.UUID{}

			parts := strings.Split(itemName[1:], `:`)
			itemIdMatch, _ = strconv.Atoi(parts[0])

			if len(parts) > 1 {
				itemUUIDMatch, _ = uuid.FromString(parts[1])
			}

			for _, itm := range items {

				// If a uid was included, it takes priority over qualifying/disqualifying
				if !itemUUIDMatch.IsNil() {
					if itm.UUID != itemUUIDMatch {
						continue
					}
					return itm, itm
				}

				if itemIdMatch > 0 {
					if itm.ItemId != itemIdMatch {
						continue
					}
					return itm, itm
				}
			}
			return Item{}, Item{}
		}
	}

	itemName, itemNumber := util.GetMatchNumber(itemName)

	// With a bauble in the list and no explicit N., the real items are
	// chosen among themselves by the list-order rule below, exactly as if
	// no bauble were there, and only that choice is weighed against the
	// best bauble (findMatchWithBaubles). An explicit N. counts every
	// match in list order.
	if itemNumber == 1 && anyBauble(items) {
		return findMatchWithBaubles(itemName, items)
	}
	return findMatchInOrder(itemName, itemNumber, items)
}

// ContainsRank is the best util.ContainsRank over the names NameMatch reads
// (name, simple name, adjective-prefixed name); 2 when only a bauble keyword
// or bauble word matched. matchStrength (bauble.go) stays separate: it weighs
// a bauble against a real item and also reads typed-word order and keywords.
// Callers that pick among matching items by their own order (the bandolier's
// oldest-first) use it to rank first and keep their order as the tie-break.
func (i *Item) ContainsRank(input string) int {
	best := 2
	names := []string{i.Name(), i.NameSimple()}
	if len(i.Adjectives) > 0 {
		names = append(names, strings.Join(i.Adjectives, " ")+" "+i.NameSimple())
	}
	for _, n := range names {
		if n == "" || !strings.Contains(util.NormalizeForMatch(n), util.NormalizeForMatch(input)) {
			continue
		}
		if r := util.ContainsRank(input, n); r < best {
			best = r
		}
	}
	return best
}

// findMatchInOrder is FindMatchIn's list-order rule: the itemNumber-th full
// match, else the itemNumber-th partial match, else the itemNumber-th item
// whose name merely contains itemName.
func findMatchInOrder(itemName string, itemNumber int, items []Item) (pMatch Item, fMatch Item) {

	var matchItem Item
	var closeMatchItem Item

	var matchItemCt int = 0
	var closeMatchItemCt int = 0

	for _, i := range items {

		part, full := i.NameMatch(itemName, false)

		if part {
			closeMatchItemCt++
			if closeMatchItemCt == itemNumber {
				closeMatchItem = i
			}
		}

		if full {
			matchItemCt++
			if matchItemCt == itemNumber {
				matchItem = i
				break
			}
		}

	}

	// If no "starts with" or "exact" matches are found, try and find the first items that contain the supplied name
	// Note: Can't have an exact match if there was never a close match
	// The candidates are ranked and numbered by util.FallbackOrder, the same
	// order util.FindMatchIndexIn uses (#865): starts-with hits first, then
	// whole-word, word-start and mid-word contains hits.
	if closeMatchItem.ItemId == 0 {
		isPrefix := make([]bool, len(items))
		ranks := make([]int, len(items))
		for idx := range items {
			isPrefix[idx], _ = items[idx].NameMatch(itemName, false)
			ranks[idx] = -1
			if part, _ := items[idx].NameMatch(itemName, true); part {
				ranks[idx] = items[idx].ContainsRank(itemName)
			}
		}
		if order := util.FallbackOrder(isPrefix, ranks); itemNumber >= 1 && itemNumber <= len(order) {
			closeMatchItem = items[order[itemNumber-1]]
		}
	}

	if matchItem.ItemId > 0 {
		return Item{}, matchItem
	}

	if closeMatchItem.ItemId > 0 {
		return closeMatchItem, Item{}
	}

	return Item{}, Item{}
}
