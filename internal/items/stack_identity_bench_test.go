package items

import "testing"

// BenchmarkStacks200 is Stacks over 200 mixed items (stack identity plan
// Task 5, review A-012): 20 item kinds, three enchant tiers, two makers,
// and potions and food at several craft rounds. It has no pass or fail bound;
// the numbers are reported before and after the one stacking identity.
func BenchmarkStacks200(b *testing.B) {
	types := []ItemType{Potion, Food, Drink, Object, Weapon}
	for id := range 20 {
		RegisterTestItemSpec(&ItemSpec{
			ItemId: 910000 + id,
			Name:   "bench-item",
			Type:   types[id%len(types)],
			Value:  10,
		})
	}
	list := make([]Item, 0, 200)
	for n := range 200 {
		it := Item{
			ItemId:       910000 + n%20,
			EnchantTier:  n % 3,
			CraftedRound: uint64(n % 4),
		}
		if n%5 == 0 {
			it.MakerName = "Crafter"
		}
		list = append(list, it)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = Stacks(list, nil)
	}
}
