package crafting

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/items"
)

// ShouldStampMakerName is the shared predicate for MakerName stamping on
// craft completion (CompleteCraft). Under CE-5, makers are always credited at
// every skill level (0, 15, 30, 100) on gear, consumables, and crafted
// components, while ordinary non-component Object items remain unstamped.
func TestShouldStampMakerName(t *testing.T) {
	skills := []int{0, 15, 30, 100}

	tests := []struct {
		name string
		spec items.ItemSpec
		want bool
	}{
		{
			name: "weapon stamps at all skill levels",
			spec: items.ItemSpec{Type: items.Weapon},
			want: true,
		},
		{
			name: "consumable potion stamps at all skill levels",
			spec: items.ItemSpec{Type: items.Potion},
			want: true,
		},
		{
			name: "Object-typed component stamps at all skill levels",
			spec: items.ItemSpec{Type: items.Object, IsComponent: true},
			want: true,
		},
		{
			name: "non-Object component stamps at all skill levels",
			spec: items.ItemSpec{Type: items.Gemstone, IsComponent: true},
			want: true,
		},
		{
			name: "plain non-component Object never stamps",
			spec: items.ItemSpec{Type: items.Object, IsComponent: false},
			want: false,
		},
	}

	for _, tt := range tests {
		for _, skill := range skills {
			t.Run(tt.name, func(t *testing.T) {
				if got := ShouldStampMakerName(skill, tt.spec); got != tt.want {
					t.Errorf("ShouldStampMakerName(%d, Type=%s IsComponent=%v) = %v, want %v",
						skill, tt.spec.Type, tt.spec.IsComponent, got, tt.want)
				}
			})
		}
	}
}
