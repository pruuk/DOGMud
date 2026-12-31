package items

import (
	"fmt"
	"math"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/configs"
)

// effectiveValueForSpec computes the live gold value for item using an already
// resolved spec, matching Item.EffectiveValue without re-querying the item
// registry when item.Spec is nil.
func effectiveValueForSpec(item *Item, spec ItemSpec) int {
	if item.Spec != nil {
		return item.Spec.Value
	}
	if spec.Worthless || spec.Value <= 0 {
		return 0
	}
	return max(int(math.Round(float64(spec.Value)*item.MaterialQuality.ValueMultiplier())), 1)
}

// GearColorTag returns the ANSI foreground color tag name for combat gear based
// on its effective gold value and the configured GearColor*Min balance
// thresholds. It returns "" for nil/invalid items, non-gear types, worthless
// items, items with an explicit authored DisplayName (preserving :colorpattern
// and custom display overrides), and common-tier gear that uses the default
// item color.
func GearColorTag(item *Item, spec ItemSpec) string {
	if item == nil || item.ItemId < 1 || !isGearType(spec.Type) || spec.Worthless || spec.DisplayName != "" {
		return ""
	}
	b := configs.GetBalanceConfig()
	val := effectiveValueForSpec(item, spec)
	switch {
	case val < int(b.GearColorCommonMin):
		return "black-bold"
	case val < int(b.GearColorGoodMin):
		return ""
	case val < int(b.GearColorRareMin):
		return "green"
	case val < int(b.GearColorEpicMin):
		return "cyan"
	case val < int(b.GearColorLegendaryMin):
		return "magenta-bold"
	default:
		return "yellow-bold"
	}
}

// ApplyGearColor wraps text in the item's power-level ANSI foreground color tag
// when GearColorTag returns a non-empty color. It is idempotent: empty text,
// text that already contains an "<ansi fg=" tag, and items with no color tag
// are returned unchanged.
func ApplyGearColor(item *Item, spec ItemSpec, text string) string {
	if text == "" || strings.Contains(text, "<ansi fg=") {
		return text
	}
	tag := GearColorTag(item, spec)
	if tag == "" {
		return text
	}
	return fmt.Sprintf(`<ansi fg="%s">%s</ansi>`, tag, text)
}
