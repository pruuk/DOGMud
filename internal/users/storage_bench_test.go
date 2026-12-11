package users

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/items"
)

// BenchmarkStorageAddTake100 is Storage.AddItem then TakeOne against a bank of
// 100 slots (stack identity plan Task 5, review A-012). The unit sits in the
// last slot, the worst case for the scan. It has no pass or fail bound.
func BenchmarkStorageAddTake100(b *testing.B) {
	s := &Storage{}
	for id := range 100 {
		registerSpec(920000+id, items.Object, true)
		s.AddItem(items.Item{ItemId: 920000 + id})
	}
	// Two units in the last slot, so the take hands out a copy and the add
	// puts the count back; the bank keeps its shape.
	last := items.Item{ItemId: 920099}
	s.AddItem(last)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.AddItem(last)
		if _, _, ok := s.TakeOne(last); !ok {
			b.Fatal("TakeOne found no slot")
		}
	}
}
