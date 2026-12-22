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

// widePartitionMemo is the Context.Memo key for widePartition.
const widePartitionMemo = `wide-partition`

// widePromoted is one expanded More item placed into an extra top-deck cell
// on a wide deck.
type widePromoted struct {
	cell int
	key  string
	item Item
}

// widePart is the memoized result of partitioning RoleMore on a wide deck.
type widePart struct {
	ok        bool
	stay      bool
	step      string
	promoted  []widePromoted
	remaining []Item
	spare     []int
}

// extraCells returns the cell indices past column 5 on a wide deck in
// row-major order (Row 0 cols 6..Cols-1, then Row 1 cols 6..Cols-1),
// skipping any cell listed in d.Reserved. Returns nil for non-wide grids.
func extraCells(d connections.DeckReport) []int {
	if GridOf(d) != GridWide {
		return nil
	}
	out := make([]int, 0, 2*(d.Cols-6))
	for row := range d.Rows {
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
// combat). Memoized per Context so combat BuildTop, CellContext3, More open,
// and Walk scan RoleMore once per context. Returns zero widePart when not on
// a wide grid or when cellShown hides RoleMore (choice states, D25).
func widePartition(ctx *Context) widePart {
	if GridOf(ctx.Deck) != GridWide || !cellShown(ctx.State, RoleMore) {
		return widePart{}
	}
	return ctx.Memo(widePartitionMemo, func() any { return computeWidePartition(ctx) }).(widePart)
}

// computeWidePartition computes RoleMore's wide-deck promotion, remaining
// items, and spare extra cells for widePartition's Context.Memo entry.
func computeWidePartition(ctx *Context) widePart {
	cells := extraCells(ctx.Deck)
	rootDesc := Descriptor{Slot: RoleMore}
	lf, ok := levelNow(ctx, rootDesc)
	if !ok {
		return widePart{spare: cells}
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

	var promoted []widePromoted
	var remaining []Item
	promote := func(cell int, ex Item) {
		// Apply D30 screen-reader fold once on promoted items (after
		// expandItem's MaxDepth checks, leaving remaining raw for buildLevel).
		if ctx.ScreenReader {
			ex = foldItem(ex)
		}
		promoted = append(promoted, widePromoted{cell: cell, key: wideItemKey(ex), item: ex})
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
				promote(cells[ci], ex)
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
			promote(cells[ci], hintItem)
			ci++
		} else {
			remaining = append(remaining, hintItem)
		}
	}

	return widePart{
		ok:        true,
		stay:      lf.Stay,
		step:      lf.Step,
		promoted:  promoted,
		remaining: remaining,
		spare:     cells[ci:],
	}
}

// wideContext3Cell returns the first spare extra cell for CellContext3 in
// combat on a wide deck, or ok false when not wide, not in combat, or no
// spare cell remains.
func wideContext3Cell(ctx *Context) (int, bool) {
	if GridOf(ctx.Deck) != GridWide || ctx.State != StateCombat {
		return 0, false
	}
	wp := widePartition(ctx)
	if len(wp.spare) == 0 {
		return 0, false
	}
	return wp.spare[0], true
}

// wideShortcut2Cell returns the first spare extra cell for CellShortcut2
// (renew offer) out of combat on a wide deck after GroupHint (§9.2), or ok
// false when not wide, not in StateFree, or no spare cell remains.
func wideShortcut2Cell(ctx *Context) (int, bool) {
	if GridOf(ctx.Deck) != GridWide || ctx.State != StateFree {
		return 0, false
	}
	wp := widePartition(ctx)
	if len(wp.spare) == 0 {
		return 0, false
	}
	return wp.spare[0], true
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
	wp := widePartition(ctx)
	ids := syncWideTop(uid, wp.promoted)

	btns = make([]Button, 0, len(wp.promoted)+1)
	for i, p := range wp.promoted {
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
			Label:     shortFaceLabel(p.key, p.item.Label, ctx.Deck.CellChars),
			Aria:      aria,
			Icon:      p.item.Icon,
			Kind:      KindCommand,
			Home:      home,
			Dim:       p.item.Dim,
			Warn:      p.item.Warn,
			Opens:     p.item.Opens,
			Long:      p.item.LongSub != `` || itemHasLongTrigger(ctx, p.item),
			LongOpens: p.item.LongSub != ``,
		})
	}

	// CellContext3 in the first spare extra cell during combat, or
	// CellShortcut2 (renew offer) in the first spare extra cell in StateFree
	// after GroupHint (§9.2). Both reuse placedButtonAt so Face/Button fields
	// and dropShortcut stay unified.
	if ctx.State == StateCombat && len(wp.spare) > 0 {
		if b, ok := placedButtonAt(ctx, CellContext3, wp.spare[0], true, true); ok {
			btns = append(btns, b)
		}
		dropShortcut(uid, CellShortcut2)
	} else if ctx.State == StateFree && len(wp.spare) > 0 {
		if b, ok := placedButtonAt(ctx, CellShortcut2, wp.spare[0], true, true); ok {
			btns = append(btns, b)
		}
		dropShortcut(uid, CellContext3)
	} else {
		dropShortcut(uid, CellContext3)
		dropShortcut(uid, CellShortcut2)
	}

	return btns, len(wp.remaining) > 0
}

// wideResolve re-validates a promoted wide-deck button against the live
// state and grid on Open or Press, blocking stale presses before BuildTop
// runs (e.g. falling asleep, entering combat, entering a choice state, or
// resizing to a phone).
func wideResolve(ctx *Context, key string) (Descriptor, Item, bool) {
	wp := widePartition(ctx)
	for _, p := range wp.promoted {
		if p.key == key {
			return Descriptor{Slot: RoleMore}, p.item, true
		}
	}
	return Descriptor{}, Item{}, false
}
