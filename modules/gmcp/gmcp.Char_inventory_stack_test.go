package gmcp

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// Char.Inventory stacks by the server's one rule (items.Stacks, touch
// 3b-0a): every pack, bandolier and bag item carries its stack's key, equal
// within a true stack and different across a bought and a quest copy or a
// fresh and a turned potion, and the copies that differ carry inventory's
// own words as their mark.
func TestCharInventory_StackKeysAndMarks(t *testing.T) {
	const (
		lantern = 98901
		torch   = 98902
		salve   = 98903
		band    = 98904
		bag     = 98905
		moss    = 98906
		now     = uint64(5_000_000)
	)
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		lantern: {ItemId: lantern, Name: "Brass Lantern", NameSimple: "lantern", Type: items.Object, Subtype: items.Mundane},
		torch:   {ItemId: torch, Name: "Pine Torch", NameSimple: "torch", Type: items.Object, Subtype: items.Mundane},
		salve: {ItemId: salve, Name: "Healing Salve", NameSimple: "salve", Type: items.Potion, Subtype: items.Drinkable,
			Aging: items.AgingThresholds{FermentRounds: 1000, PeakRounds: 5000, DecayRounds: 15000, SpoilRounds: 25000}},
		band: {ItemId: band, Name: "Leather Bandolier", NameSimple: "bandolier", Type: items.Belt, Subtype: items.Wearable,
			IsBandolier: true, BandolierCapacity: 12},
		bag:  {ItemId: bag, Name: "Crafter's Satchel", NameSimple: "satchel", Type: items.ComponentBag, Subtype: items.Wearable, BagCapacity: 10},
		moss: {ItemId: moss, Name: "Moss Sprig", NameSimple: "moss", Type: items.Object, Subtype: items.Mundane, IsComponent: true},
	}))
	util.SetRoundCountForTest(now)
	t.Cleanup(util.ResetRoundCountForTest)

	c := &characters.Character{}
	c.SetSkill(string(skills.Alchemy), 6)
	c.Equipment.Belt = items.New(band) // a plain belt: it does not preserve
	c.Equipment.ComponentBag = items.New(bag)

	aged := func(id int, round uint64) items.Item {
		it := items.New(id)
		it.CraftedRound = round
		return it
	}
	bought := items.New(lantern)
	quest := items.New(lantern)
	quest.QuestGiven = true
	c.Items = []items.Item{bought, items.New(torch), quest, items.New(torch)}
	c.PotionItems = []items.Item{aged(salve, now-10), aged(salve, now-100000), aged(salve, now-10)}
	c.ComponentItems = []items.Item{items.New(moss), items.New(moss)}

	pack := buildBackpackItems(c, 0)
	belt := buildBandolierContainer(c, 0)
	comps := buildComponentBagContainer(c, 0)
	if len(pack) != 4 || belt == nil || len(belt.Items) != 3 || comps == nil || len(comps.Items) != 2 {
		t.Fatalf("fixture did not build: pack %d, belt %+v, bag %+v", len(pack), belt, comps)
	}
	for name, list := range map[string][]GMCPCharModule_Payload_Inventory_Item{
		"pack": pack, "bandolier": belt.Items, "bag": comps.Items,
	} {
		for i, it := range list {
			if it.Stack == "" {
				t.Errorf("%s item %d (%s) has no stack key", name, i, it.Name)
			}
		}
	}

	// Pack: bought lantern, torch, quest lantern, torch.
	if pack[1].Stack != pack[3].Stack {
		t.Errorf("two plain torches must share a stack: %q vs %q", pack[1].Stack, pack[3].Stack)
	}
	// The key is items' one stack key (the deck's button key and the pile
	// ref read it too), so it stays when the first torch leaves.
	if want := items.StackKey(c.Items[1], false); pack[1].Stack != want {
		t.Errorf("a stack's key is items.StackKey: %q vs %q", pack[1].Stack, want)
	}
	if rest := buildBackpackItems(&characters.Character{Items: c.Items[2:]}, 0); rest[1].Stack != pack[1].Stack {
		t.Errorf("the torches' key changed when the first torch left: %q vs %q", rest[1].Stack, pack[1].Stack)
	}
	if pack[0].Stack == pack[2].Stack {
		t.Errorf("a bought and a quest lantern must not share a stack (%q)", pack[0].Stack)
	}
	if pack[0].Mark != "" || pack[2].Mark != "quest gear" {
		t.Errorf("marks: bought %q, quest %q; want \"\" and \"quest gear\"", pack[0].Mark, pack[2].Mark)
	}
	if pack[2].Name != "Brass Lantern" {
		t.Errorf("name stays plain for the icon lookup, got %q", pack[2].Name)
	}

	// Bandolier: fresh, turned, fresh.
	b := belt.Items
	if b[0].Stack != b[2].Stack {
		t.Errorf("two fresh salves must share a stack: %q vs %q", b[0].Stack, b[2].Stack)
	}
	if b[0].Stack == b[1].Stack {
		t.Errorf("a fresh and a turned salve must not share a stack (%q)", b[0].Stack)
	}
	if b[0].Mark != "" || b[1].Mark != "turned" {
		t.Errorf("marks: fresh %q, turned %q; want \"\" and \"turned\"", b[0].Mark, b[1].Mark)
	}

	// Bag: two moss sprigs are one stack.
	if comps.Items[0].Stack != comps.Items[1].Stack {
		t.Errorf("two moss sprigs must share a stack: %q vs %q", comps.Items[0].Stack, comps.Items[1].Stack)
	}
}
