package items

import (
	"fmt"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/configs"
)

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
	val := item.effectiveValueFrom(spec)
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
