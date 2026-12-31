package items

import (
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
	common, good, rare, epic, legendary := configs.GetGearColorThresholds()
	val := item.effectiveValueFrom(spec)
	switch {
	case val < common:
		return "black-bold"
	case val < good:
		return ""
	case val < rare:
		return "green"
	case val < epic:
		return "cyan"
	case val < legendary:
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
	return `<ansi fg="` + tag + `">` + text + `</ansi>`
}
