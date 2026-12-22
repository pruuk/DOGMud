package buttons

import (
	"slices"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/connections"
)

// wideGroupOrder is the fixed R8 order in which More's top-level groups
// promote into the extra columns of a wide deck (plan 3b-3). GroupHint is
// handled after all groups (and after any unlisted items) so groups fill
// first and More stays visible if Hint has no spare cell.
var wideGroupOrder = []string{
	GroupCharacter,
	GroupCompanions,
	GroupRecover,
	GroupParty,
	GroupPeople,
	GroupStealth,
	GroupHelp,
}

// widePromoted is one expanded More item placed into an extra top-deck cell
// on a wide deck.
type widePromoted struct {
	cell int
	key  string
	item Item
}

// extraCells returns the cell indices past column 5 on a wide deck in
// row-major order (Row 0 cols 6..Cols-1, then Row 1 cols 6..Cols-1),
// skipping any cell listed in d.Reserved. Returns nil for non-wide grids.
func extraCells(d connections.DeckReport) []int {
	if GridOf(d) != GridWide {
		return nil
	}
	out := make([]int, 0, 2*(d.Cols-6))
	for row := 0; row < d.Rows; row++ {
		for col := 6; col < d.Cols; col++ {
			idx := row*d.Cols + col
			if !slices.Contains(d.Reserved, idx) {
				out = append(out, idx)
			}
		}
	}
	return out
}

// cellHintShown reports whether CellHint (asleep Hint at Interact's place)
// is actually shown on ctx's deck right now: state shows CellHint, its cell
// is not reserved, and its provider returns a face.
func cellHintShown(ctx *Context) bool {
	if !cellShown(ctx.State, CellHint) {
		return false
	}
	if _, placed := CellIndex(ctx.Deck, CellHint); !placed {
		return false
	}
	p := providerFor(CellHint)
	if p == nil {
		return false
	}
	_, ok := p.Face(ctx)
	return ok
}

// wideItemKey uniquely identifies a promoted wide-deck item by its full
// via-path plus child itemKey (never by the parent group's cell key), so a
// rolled-up child id cannot alias its parent group id when the group grows.
func wideItemKey(it Item) string {
	if len(it.via) == 0 {
		return `wide:` + itemKey(it)
	}
	var b strings.Builder
	b.WriteString(`wide:`)
	for _, s := range it.via {
		b.WriteString(s.sub)
		b.WriteByte('/')
	}
	b.WriteString(itemKey(it))
	return b.String()
}

// widePartition splits RoleMore's live top-level items on a wide deck into
// items promoted onto extraCells, items remaining in More, and any spare
// extraCells left over after promotion (available for CellContext3 in
// combat). Returns nil slices on non-wide grids.
func widePartition(ctx *Context) (promoted []widePromoted, remaining []Item, spareCells []int) {
	if GridOf(ctx.Deck) != GridWide {
		return nil, nil, nil
	}
	cells := extraCells(ctx.Deck)
	rootDesc := Descriptor{Slot: RoleMore}
	lf, ok := levelNow(ctx, rootDesc)
	if !ok {
		return nil, nil, cells
	}

	// Filter by sight/Holds and separate GroupHint from the rest.
	byKey := make(map[string]Item, len(lf.Items))
	var orderKeys []string
	var hintItem Item
	hasHint := false
	for _, it := range lf.Items {
		if !itemSeen(ctx, it) {
			continue
		}
		k := itemKey(it)
		if k == GroupHint {
			hintItem, hasHint = it, true
			continue
		}
		byKey[k] = it
		orderKeys = append(orderKeys, k)
	}

	// Order non-Hint items by fixed R8 order, then any unlisted items in
	// their original provider order.
	ordered := make([]Item, 0, len(orderKeys))
	used := make(map[string]bool, len(orderKeys))
	for _, k := range wideGroupOrder {
		if it, found := byKey[k]; found {
			ordered = append(ordered, it)
			used[k] = true
		}
	}
	for _, k := range orderKeys {
		if !used[k] {
			ordered = append(ordered, byKey[k])
		}
	}

	ci := 0
	for _, it := range ordered {
		cellsLeft := len(cells) - ci
		if cellsLeft <= 0 {
			remaining = append(remaining, it)
			continue
		}
		expanded := expandItem(ctx, rootDesc, it, cellsLeft >= 2)
		if len(expanded) <= cellsLeft {
			for _, ex := range expanded {
				promoted = append(promoted, widePromoted{cell: cells[ci], key: wideItemKey(ex), item: ex})
				ci++
			}
		} else {
			remaining = append(remaining, it)
		}
	}

	// GroupHint: already placed if CellHint shows at (0, 5); otherwise
	// promote into the next free extra cell or keep in More.
	if hasHint && !cellHintShown(ctx) {
		if ci < len(cells) {
			promoted = append(promoted, widePromoted{cell: cells[ci], key: wideItemKey(hintItem), item: hintItem})
			ci++
		} else {
			remaining = append(remaining, hintItem)
		}
	}

	return promoted, remaining, cells[ci:]
}

// wideMoreRemaining returns the RoleMore top-level items not promoted onto
// the top deck on a wide grid.
func wideMoreRemaining(ctx *Context) []Item {
	_, remaining, _ := widePartition(ctx)
	return remaining
}

// wideContext3Cell returns the first spare extra cell for CellContext3 in
// combat on a wide deck, or ok false when not wide, not in combat, or no
// spare cell remains.
func wideContext3Cell(ctx *Context) (int, bool) {
	if GridOf(ctx.Deck) != GridWide || ctx.State != StateCombat {
		return 0, false
	}
	_, _, spare := widePartition(ctx)
	if len(spare) == 0 {
		return 0, false
	}
	return spare[0], true
}

// HasContext3 reports whether ctx's deck places CellContext3 right now:
// via CellIndex on sideways phones, or in a spare extra cell on wide decks
// in combat.
func HasContext3(ctx *Context) bool {
	if _, ok := CellIndex(ctx.Deck, CellContext3); ok {
		return true
	}
	_, ok := wideContext3Cell(ctx)
	return ok
}

// wideTopButtons builds the extra-column buttons for BuildTop on a wide
// deck: promoted More items plus CellContext3 in the first spare cell during
// combat. showMore is true while at least one More item did not fit.
func wideTopButtons(ctx *Context) (btns []Button, showMore bool) {
	uid := ctx.User.UserId
	promoted, remaining, spare := widePartition(ctx)
	ids := syncWideTop(uid, promoted)

	btns = make([]Button, 0, len(promoted)+1)
	for i, p := range promoted {
		home := p.item.Home
		if home == `` {
			home = HomeFixed
		}
		aria := p.item.Aria
		if aria == `` {
			aria = p.item.Label
		}
		btns = append(btns, Button{
			Id:        ids[i],
			Cell:      p.cell,
			Label:     ShortLabel(p.item.Label, ctx.Deck.CellChars),
			Aria:      aria,
			Icon:      p.item.Icon,
			Item:      p.item.Item,
			Kind:      KindCommand,
			Home:      home,
			Dim:       p.item.Dim,
			Warn:      p.item.Warn,
			Opens:     p.item.Opens,
			Long:      p.item.LongSub != ``,
			LongOpens: p.item.LongSub != ``,
		})
	}

	// CellContext3 in the first spare extra cell during combat.
	if ctx.State == StateCombat && len(spare) > 0 {
		if p := providerFor(CellContext3); p != nil {
			if face, ok := p.Face(ctx); ok {
				b := Button{
					Id:        ShortcutId(uid, CellContext3, face.Key),
					Cell:      spare[0],
					Label:     shortFaceLabel(CellContext3, face.Label, ctx.Deck.CellChars),
					Aria:      face.Aria,
					Icon:      face.Icon,
					Kind:      KindCommand,
					Home:      HomeShortcut,
					Dim:       face.Dim,
					Long:      face.Long || face.LongOpens,
					Opens:     face.Opens,
					LongOpens: face.LongOpens,
					Health:    healthSlots[ctx.State][CellContext3],
					Warn:      face.Warn,
				}
				if b.Aria == `` {
					b.Aria = face.Label
				}
				btns = append(btns, b)
			} else {
				dropShortcut(uid, CellContext3)
			}
		} else {
			dropShortcut(uid, CellContext3)
		}
	} else {
		dropShortcut(uid, CellContext3)
	}

	return btns, len(remaining) > 0
}

// wideResolve re-validates a promoted wide-deck button against the live
// state and grid on Open or Press, blocking stale presses before BuildTop
// runs (e.g. falling asleep, entering combat, or resizing to a phone).
func wideResolve(ctx *Context, key string) (Descriptor, Item, bool) {
	if GridOf(ctx.Deck) != GridWide {
		return Descriptor{}, Item{}, false
	}
	promoted, _, _ := widePartition(ctx)
	for _, p := range promoted {
		if p.key == key {
			return Descriptor{Slot: RoleMore}, p.item, true
		}
	}
	return Descriptor{}, Item{}, false
}
