package usercommands

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/colorpatterns"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/stretchr/testify/require"
)

// The `inventory` screen, locked byte for byte (touch 3b-0a). The pack, a
// worn bandolier and the component bag each stack by items.SameStack, with
// spoiled potions kept apart in the pack and the bandolier only. Run with
// UPDATE_INVENTORY_GOLDEN=1 to rewrite testdata/inventory.golden.
const (
	igRation   = 98801
	igLantern  = 98802
	igSword    = 98803
	igPotion   = 98804
	igBand     = 98805
	igBag      = 98806
	igHerb     = 98807
	igWand     = 98808
	igNow      = uint64(5_000_000)
	igGoldenFn = "inventory.golden"
)

// igScene seeds the golden's items and round, and gives test user 1 the
// Alchemy rank alchemy, a plain bandolier and a component bag; everything
// is restored after the test.
func igScene(t *testing.T, alchemy int) (*users.UserRecord, *rooms.Room) {
	t.Helper()
	t.Cleanup(seedAllRegistries())
	useDogmudTemplates(t)
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		igRation:  {ItemId: igRation, Name: "Trail Ration", NameSimple: "ration", Type: items.Food, Subtype: items.Edible, Weight: 0.5, Value: 2},
		igLantern: {ItemId: igLantern, Name: "Brass Lantern", NameSimple: "lantern", Type: items.Object, Subtype: items.Mundane, Weight: 1, Value: 5},
		igSword:   {ItemId: igSword, Name: "Iron Sword", NameSimple: "sword", Type: items.Weapon, Subtype: items.Slashing, Weight: 3, Value: 9},
		igPotion: {ItemId: igPotion, Name: "Healing Salve", NameSimple: "salve", Type: items.Potion, Subtype: items.Drinkable,
			Weight: 0.1, Value: 4, Aging: items.AgingThresholds{FermentRounds: 1000, PeakRounds: 5000, DecayRounds: 15000, SpoilRounds: 25000}},
		igBand: {ItemId: igBand, Name: "Leather Bandolier", NameSimple: "bandolier", Type: items.Belt, Subtype: items.Wearable,
			IsBandolier: true, BandolierCapacity: 12, Weight: 1, Value: 8},
		igBag:  {ItemId: igBag, Name: "Crafter's Satchel", NameSimple: "satchel", Type: items.ComponentBag, Subtype: items.Wearable, Weight: 1, Value: 8},
		igHerb: {ItemId: igHerb, Name: "Moss Sprig", NameSimple: "moss", Type: items.Object, Subtype: items.Mundane, IsComponent: true, Weight: 0.1, Value: 1},
		igWand: {ItemId: igWand, Name: "Spark Wand", NameSimple: "wand", Type: items.Object, Subtype: items.Usable, Uses: 3, Weight: 0.5, Value: 7},
	}))
	util.SetRoundCountForTest(igNow)
	t.Cleanup(util.ResetRoundCountForTest)

	user, room := getTestUserAndRoom(t)
	c := user.Character
	origItems, origPotions, origComps, origEq, origSkills :=
		c.Items, c.PotionItems, c.ComponentItems, c.Equipment, c.Skills
	t.Cleanup(func() {
		c.Items, c.PotionItems, c.ComponentItems, c.Equipment, c.Skills =
			origItems, origPotions, origComps, origEq, origSkills
	})

	c.Skills = map[string]int{}
	c.SetSkill(string(skills.Alchemy), alchemy)
	c.Equipment.Belt = items.New(igBand) // a plain belt: it does not preserve
	c.Equipment.ComponentBag = items.New(igBag)
	return user, room
}

// igMany is n new copies of item id, each changed by the edits.
func igMany(id, n int, edits ...func(*items.Item)) []items.Item {
	var out []items.Item
	for range n {
		it := items.New(id)
		for _, edit := range edits {
			edit(&it)
		}
		out = append(out, it)
	}
	return out
}

// The golden's item edits.
func igSpoiledAge(it *items.Item) { it.CraftedRound = igNow - 100000 }
func igFreshAge(it *items.Item)   { it.CraftedRound = igNow - 10 }
func igQuestGiven(it *items.Item) { it.QuestGiven = true }

// igInventory is what `inventory` prints for user, line endings normalised.
func igInventory(t *testing.T, user *users.UserRecord, room *rooms.Room) string {
	t.Helper()
	events.DrainQueuedMessagesForTest(user.UserId)
	handled, err := Inventory("", user, room, 0)
	require.NoError(t, err)
	require.True(t, handled)
	return strings.ReplaceAll(strings.Join(events.DrainQueuedMessagesForTest(user.UserId), "\n"), "\r\n", "\n")
}

func TestInventoryGolden(t *testing.T) {
	user, room := igScene(t, 6)
	c := user.Character

	enchanted := func(it *items.Item) { it.EnchantType = "flaming"; it.EnchantTier = 2 }
	charged := func(it *items.Item) { it.Uses = 3 }

	var pack []items.Item
	pack = append(pack, igMany(igRation, 3)...)
	pack = append(pack, igMany(igLantern, 1)...)
	pack = append(pack, igMany(igLantern, 1, igQuestGiven)...)
	pack = append(pack, igMany(igSword, 1)...)
	pack = append(pack, igMany(igSword, 1, enchanted)...)
	pack = append(pack, igMany(igPotion, 2, igFreshAge)...)
	pack = append(pack, igMany(igPotion, 1, igSpoiledAge)...)
	pack = append(pack, igMany(igWand, 1, charged)...)
	c.Items = pack

	var belt []items.Item
	belt = append(belt, igMany(igPotion, 2, igFreshAge)...)
	belt = append(belt, igMany(igPotion, 1, igSpoiledAge)...)
	c.PotionItems = belt

	c.ComponentItems = igMany(igHerb, 5)

	// The template is CRLF; .gitattributes pins *.golden to LF, so compare
	// with line endings normalised (the screen's text is otherwise exact).
	out := igInventory(t, user, room)

	// The fixture really holds the cases the golden is for.
	require.Contains(t, out, "(turned)")
	require.Contains(t, out, "(quest gear)")
	require.Contains(t, out, "Trail Ration")
	require.Contains(t, out, "(x3)")
	require.Contains(t, out, "Moss Sprig")
	require.Contains(t, out, "(x5)")

	path := filepath.Join("testdata", igGoldenFn)
	if os.Getenv("UPDATE_INVENTORY_GOLDEN") != "" {
		require.NoError(t, os.MkdirAll("testdata", 0o755))
		require.NoError(t, os.WriteFile(path, []byte(out), 0o644))
	}
	want, err := os.ReadFile(path)
	require.NoError(t, err, "run once with UPDATE_INVENTORY_GOLDEN=1")
	require.Equal(t, string(want), out)
}

// The marks the golden does not hold (review A-007): a turned quest-given
// salve reads "(turned)" then "(quest gear)", in the pack and the
// bandolier; a quest-given component in the bag reads "(quest gear)"; and
// below Alchemy 6 nothing reads "(turned)", though the quest mark stays.
func TestInventory_TurnedQuestGearAndTheAlchemyGate(t *testing.T) {
	turnedQuest := `<ansi fg="8">Healing Salve (turned)</ansi> <ansi fg="uses-left">(quest gear)</ansi>`
	questHerb := `<ansi fg="itemname">Moss Sprig</ansi> <ansi fg="uses-left">(quest gear)</ansi>`

	for _, alchemy := range []int{6, 5} {
		user, room := igScene(t, alchemy)
		c := user.Character
		c.Items = igMany(igPotion, 1, igSpoiledAge, igQuestGiven)
		c.PotionItems = igMany(igPotion, 1, igSpoiledAge, igQuestGiven)
		c.ComponentItems = igMany(igHerb, 1, igQuestGiven)
		out := igInventory(t, user, room)

		row := func(label string) string {
			t.Helper()
			for line := range strings.SplitSeq(out, "\n") {
				if strings.HasPrefix(line, " "+label) {
					return line
				}
			}
			t.Fatalf("Alchemy %d: no %q row in\n%s", alchemy, label, out)
			return ""
		}
		require.Contains(t, row("Components:"), questHerb, "Alchemy %d: a quest-given component in the bag", alchemy)
		for _, label := range []string{"Carrying:", "Bandolier:"} {
			line := row(label)
			if alchemy >= 6 {
				require.Contains(t, line, turnedQuest, "Alchemy %d, %s: turned, then quest gear", alchemy, label)
				continue
			}
			require.NotContains(t, line, "(turned)", "Alchemy %d, %s: a novice cannot tell", alchemy, label)
			require.Contains(t, line, `<ansi fg="itemname">Healing Salve</ansi> <ansi fg="uses-left">(quest gear)</ansi>`,
				"Alchemy %d, %s: the quest mark stays", alchemy, label)
		}
	}
}

func TestInventory_MaterialQualityPrefixesInCarryingAndComponents(t *testing.T) {
	user, room := igScene(t, 6)
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		igBand: {ItemId: igBand, Name: "Leather Bandolier", NameSimple: "bandolier", Type: items.Belt, Subtype: items.Wearable, IsBandolier: true, BandolierCapacity: 12, Weight: 1, Value: 8},
		igBag:  {ItemId: igBag, Name: "Crafter's Satchel", NameSimple: "satchel", Type: items.ComponentBag, Subtype: items.Wearable, Weight: 1, Value: 8},
		igHerb: {ItemId: igHerb, Name: "Iron Ingot", NameSimple: "ingot", Type: items.Object, Subtype: items.Mundane, IsComponent: true, MaterialTier: 1, Weight: 0.5, Value: 5},
	}))

	poor := func(it *items.Item) { it.MaterialQuality = items.QualityPoor }
	fine := func(it *items.Item) { it.MaterialQuality = items.QualityFine }

	c := user.Character
	c.Items = append(append(igMany(igHerb, 6), igMany(igHerb, 2, fine)...), igMany(igHerb, 1, poor)...)
	c.ComponentItems = append(igMany(igHerb, 3), igMany(igHerb, 2, fine)...)
	c.PotionItems = nil

	out := igInventory(t, user, room)

	require.Contains(t, out, `<ansi fg="itemname">Iron Ingot</ansi> <ansi fg="uses-left">(x6)</ansi>`)
	require.Contains(t, out, `<ansi fg="itemname">Fine Iron Ingot</ansi> <ansi fg="uses-left">(x2)</ansi>`)
	require.Contains(t, out, `<ansi fg="itemname">Poor Iron Ingot</ansi>`)
	require.Contains(t, out, `<ansi fg="itemname">Iron Ingot</ansi> <ansi fg="uses-left">(x3)</ansi>`)
}

func TestInventory_GearColorBandsInCarrying(t *testing.T) {
	user, room := igScene(t, 6)
	t.Cleanup(colorpatterns.SeedColorPatternForTest("gold", []int{172, 214, 220, 226}))
	const (
		igStarter = 98821
		igCommon  = 98822
		igGood    = 98823
		igRare    = 98824
		igEpic    = 98825
		igLegend  = 98826
		igCustom  = 98827
		igLiteral = 98828
		igPlainDN = 98829
	)
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		igBand:    {ItemId: igBand, Name: "Leather Bandolier", NameSimple: "bandolier", Type: items.Belt, Subtype: items.Wearable, IsBandolier: true, BandolierCapacity: 12, Weight: 1, Value: 8},
		igBag:     {ItemId: igBag, Name: "Crafter's Satchel", NameSimple: "satchel", Type: items.ComponentBag, Subtype: items.Wearable, Weight: 1, Value: 8},
		igHerb:    {ItemId: igHerb, Name: "Iron Ingot", NameSimple: "ingot", Type: items.Object, Subtype: items.Mundane, IsComponent: true, Weight: 0.5, Value: 500},
		igStarter: {ItemId: igStarter, Name: "Rusty Dirk", NameSimple: "dirk", Type: items.Weapon, Subtype: items.Stabbing, Weight: 1, Value: 10},
		igCommon:  {ItemId: igCommon, Name: "Iron Mace", NameSimple: "mace", Type: items.Weapon, Subtype: items.Bludgeoning, Weight: 2, Value: 50},
		igGood:    {ItemId: igGood, Name: "Steel Sword", NameSimple: "sword", Type: items.Weapon, Subtype: items.Slashing, Weight: 2, Value: 150},
		igRare:    {ItemId: igRare, Name: "Mithril Helm", NameSimple: "helm", Type: items.Head, Subtype: items.Wearable, Weight: 1, Value: 400},
		igEpic:    {ItemId: igEpic, Name: "Void Plate", NameSimple: "plate", Type: items.Body, Subtype: items.Wearable, Weight: 5, Value: 1000},
		igLegend:  {ItemId: igLegend, Name: "Sunblade", NameSimple: "blade", Type: items.Weapon, Subtype: items.Slashing, Weight: 2, Value: 2500},
		igCustom:  {ItemId: igCustom, Name: "Blackrazor", NameSimple: "blackrazor", Type: items.Weapon, Subtype: items.Slashing, Weight: 2, Value: 3000, DisplayName: ":gold"},
		igLiteral: {ItemId: igLiteral, Name: "Frostbrand", NameSimple: "frostbrand", Type: items.Weapon, Subtype: items.Slashing, Weight: 2, Value: 3000, DisplayName: `<ansi fg="cyan-bold">Frostbrand</ansi>`},
		igPlainDN: {ItemId: igPlainDN, Name: "Old Relic", NameSimple: "relic", Type: items.Weapon, Subtype: items.Bludgeoning, Weight: 2, Value: 3000, DisplayName: "Ancient Relic"},
	}))

	c := user.Character
	c.Items = []items.Item{
		items.New(igStarter),
		items.New(igCommon),
		items.New(igGood),
		items.New(igRare),
		items.New(igEpic),
		items.New(igLegend),
		items.New(igCustom),
		items.New(igLiteral),
		items.New(igPlainDN),
		items.New(igHerb),
	}
	c.ComponentItems = nil
	c.PotionItems = nil

	out := igInventory(t, user, room)

	require.Contains(t, out, `<ansi fg="black-bold">Rusty Dirk</ansi>`)
	require.Contains(t, out, `<ansi fg="itemname">Iron Mace</ansi>`)
	require.Contains(t, out, `<ansi fg="green">Steel Sword</ansi>`)
	require.Contains(t, out, `<ansi fg="cyan">Mithril Helm</ansi>`)
	require.Contains(t, out, `<ansi fg="magenta-bold">Void Plate</ansi>`)
	require.Contains(t, out, `<ansi fg="yellow-bold">Sunblade</ansi>`)
	wantCustom := colorpatterns.ApplyColorPattern("Blackrazor", "gold")
	require.Contains(t, wantCustom, `<ansi fg=`)
	require.Contains(t, out, wantCustom)
	require.NotContains(t, out, `<ansi fg="itemname">Blackrazor</ansi>`)
	require.NotContains(t, out, `<ansi fg="itemname">`+wantCustom)
	require.Contains(t, out, `<ansi fg="cyan-bold">Frostbrand</ansi>`)
	require.NotContains(t, out, `<ansi fg="itemname"><ansi fg="cyan-bold">Frostbrand`)
	require.Contains(t, out, `<ansi fg="itemname">Ancient Relic</ansi>`)
	require.Contains(t, out, `<ansi fg="itemname">Iron Ingot</ansi>`)

	// Zero nested <ansi fg="itemname"><ansi fg=...> double-wrapping on Carrying:.
	require.NotContains(t, out, `<ansi fg="itemname"><ansi fg="black-bold">Rusty Dirk`)
	require.NotContains(t, out, `<ansi fg="itemname"><ansi fg="green">Steel Sword`)
	require.NotContains(t, out, `<ansi fg="itemname"><ansi fg="cyan">Mithril Helm`)
	require.NotContains(t, out, `<ansi fg="itemname"><ansi fg="magenta-bold">Void Plate`)
	require.NotContains(t, out, `<ansi fg="itemname"><ansi fg="yellow-bold">Sunblade`)
}
