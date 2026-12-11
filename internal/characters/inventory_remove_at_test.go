package characters

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/items"
)

// RemoveItemAt removes the copy at the index, not a twin that shares its id.
func TestRemoveItemAt(t *testing.T) {
	const bundleId = 94711
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		bundleId: {ItemId: bundleId, Name: "Bundle of Arrows", Type: items.Object},
	}))
	first := items.New(bundleId)
	first.Uses = 1
	twin := first
	twin.Uses = 5
	third := items.New(bundleId)
	third.Uses = 9

	c := New()
	c.Items = []items.Item{first, twin, third}

	got, ok := c.RemoveItemAt(0)
	if !ok || got.Uses != 1 {
		t.Fatalf("RemoveItemAt(0) = %+v, %v; want the first copy (Uses 1), true", got, ok)
	}
	if len(c.Items) != 2 || c.Items[0].Uses != 5 || c.Items[1].Uses != 9 {
		t.Fatalf("pack after removal = %+v; want the twin (5) and the third (9)", c.Items)
	}

	for _, idx := range []int{-1, 2, 99} {
		if got, ok := c.RemoveItemAt(idx); ok || got.ItemId != 0 {
			t.Errorf("RemoveItemAt(%d) = %+v, %v; want zero item, false", idx, got, ok)
		}
	}
	if len(c.Items) != 2 {
		t.Errorf("an out-of-range removal changed the pack: %+v", c.Items)
	}
}
