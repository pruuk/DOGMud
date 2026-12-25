package buttons

import (
	"slices"
	"strconv"
	"strings"
)

// step is one opening button passed on the way to a level: the path step it
// opens and its label, which Back names.
type step struct{ sub, title string }

// levelItems is d's level as the player would see it: levelNow's items less
// the ones not here or not seen well enough for their action (itemSeen, spec
// section 11), each group of one replaced by what it holds (#1044), and on
// wide decks each group of two non-Group items flattened into its two items
// (expandItem, plan 3b-3). Folding for a screen reader comes after it
// (buildLevel). The slice is the caller's own, never the provider's.
//
// It asks providers, and they take mu (LastCastOf, LastCraftOf), so neither
// it nor anything that calls it may run while mu is held.
func levelItems(ctx *Context, d Descriptor) (LevelFace, bool) {
	var lf LevelFace
	var seen []Item
	if d.Slot == RoleMore && len(d.Path) == 0 && GridOf(ctx.Deck) == GridWide {
		wp := widePartition(ctx)
		if !wp.ok || len(wp.remaining) == 0 {
			return LevelFace{}, false
		}
		lf = LevelFace{Stay: wp.stay, Step: wp.step}
		seen = wp.remaining
	} else {
		var ok bool
		lf, ok = levelNow(ctx, d)
		if !ok {
			return LevelFace{}, false
		}
		seen = slices.DeleteFunc(slices.Clone(lf.Items), func(it Item) bool { return !itemSeen(ctx, it) })
	}
	allowPair := GridOf(ctx.Deck) == GridWide
	expanded := make([]Item, 0, len(seen))
	for _, it := range seen {
		expanded = append(expanded, expandItem(ctx, d, it, allowPair)...)
	}
	lf.Items = expanded
	return lf, true
}

// expandItem expands it, an item of d's level:
//   - Always applies #1044 1-item roll-up: a Group holding one non-Group
//     option is replaced by it (keeping the group's cell via one.cell).
//   - When allowPair is true (wide decks inside levels, or wide top-deck
//     promotion with >= 2 cells left), flattens a Group holding two non-Group
//     options into those two items in place, each keeping its own cellKey.
//
// An option that is itself a Group, or that would open a level past MaxDepth,
// prevents expansion so the group keeps its own name.
// collapsibleGroup reports whether it is a Group item eligible to roll up,
// settle-skip, or be passed over on Back. A Group carrying an active
// LongTrigger stays visible so its long press remains reachable.
func collapsibleGroup(ctx *Context, it Item) bool {
	return it.Group && !itemHasLongTrigger(ctx, it)
}

func expandItem(ctx *Context, d Descriptor, it Item, allowPair bool) []Item {
	if !collapsibleGroup(ctx, it) || d.depth() >= MaxDepth {
		return []Item{it}
	}
	lf, ok := levelItems(ctx, d.child(it.Sub, it.Label, false))
	if !ok {
		return []Item{it}
	}
	if len(lf.Items) == 1 && !lf.Items[0].Group {
		one := lf.Items[0]
		one.via = append([]step{{it.Sub, it.Label}}, one.via...)
		if (one.Opens || one.LongSub != ``) && cameFrom(d, one).depth() >= MaxDepth {
			return []Item{it}
		}
		one.cell = cellKey(it)
		return []Item{one}
	}
	if allowPair && !lf.Stay && lf.Step == `` && len(lf.Items) == 2 && !lf.Items[0].Group && !lf.Items[1].Group {
		pair := make([]Item, 2)
		parentKey := strconv.Quote(cellKey(it))
		for i, child := range lf.Items {
			child.via = append([]step{{it.Sub, it.Label}}, child.via...)
			if (child.Opens || child.LongSub != ``) && cameFrom(d, child).depth() >= MaxDepth {
				return []Item{it}
			}
			child.cell = parentKey + ` > ` + strconv.Quote(cellKey(child))
			pair[i] = child
		}
		return pair
	}
	return []Item{it}
}

// settle is the level a button opening d really opens, with its items: d,
// or while a level's only item is a group, that group's level (Cast with
// only Rhetoric opens the Rhetoric moves). A level it skips was never shown,
// so Back passes over it as over a rolled-up one.
func settle(ctx *Context, d Descriptor) (Descriptor, LevelFace, bool) {
	for {
		lf, ok := levelItems(ctx, d)
		if !ok || len(lf.Items) != 1 || !collapsibleGroup(ctx, lf.Items[0]) || d.depth() >= MaxDepth {
			return d, lf, ok
		}
		// A group is never itself rolled up, so it hangs from d directly.
		d = d.child(lf.Items[0].Sub, lf.Items[0].Label, true)
	}
}

// cameFrom is the descriptor of the level it was made in: d, the level it is
// drawn in, or for a rolled-up item the level at the end of via.
func cameFrom(d Descriptor, it Item) Descriptor {
	for i, s := range it.via {
		d = d.child(s.sub, s.title, i > 0)
	}
	return d
}

// opened is the descriptor of the level it, an item of d's level, opens on
// a tap, or on a long press when long. Opening a LongSub (or its screen-reader
// foldStep equivalent) from an item at MaxDepth marks the child leafOnly so it
// may sit at MaxLongDepth (4) while preserving full Descriptor.Path ancestry
// for Back and RefreshStay (#1097).
func opened(d Descriptor, it Item, long bool) Descriptor {
	sub := it.Sub
	if long {
		sub = it.LongSub
	}
	base := cameFrom(d, it)
	out := base.child(sub, it.Label, len(it.via) > 0)
	if (long || strings.HasPrefix(sub, foldStep)) && base.depth() == MaxDepth {
		out.leafOnly = true
	}
	return out
}

// backOf is the level Back opens from d: the nearest one above d.TopDepth
// that was shown. A level is passed over while it holds at most rolledUpMax
// options and was rolled up, flattened or skipped (Descriptor.passed), or
// would be skipped if opened now (settle); a passed level that no longer
// builds or is now empty is also passed over so Back and RefreshStay reach
// the visible parent above. ok is false when none is left above d.TopDepth,
// so Back is the client's own, to the top.
func backOf(ctx *Context, d Descriptor) (Descriptor, bool) {
	isWide := GridOf(ctx.Deck) == GridWide
	for len(d.Path) > d.TopDepth {
		passed := len(d.passed) == len(d.Path) && d.passed[len(d.passed)-1]
		d = d.parent()
		lf, ok := levelItems(ctx, d)
		if passed {
			if !ok || len(lf.Items) == 0 {
				continue
			}
			if len(lf.Items) == 1 && (!lf.Items[0].Group || collapsibleGroup(ctx, lf.Items[0])) {
				continue
			}
			// A non-root 2-item group level that still flattens on GridWide
			// stays passed over; a settle-skipped root level, a 2-Group level,
			// or a Stay/Step level is visible and stops Back.
			if isWide && len(d.Path) > 0 && len(lf.Items) == 2 && !lf.Stay && lf.Step == `` && !lf.Items[0].Group && !lf.Items[1].Group {
				continue
			}
			return d, true
		}
		if !ok || len(lf.Items) != 1 || !collapsibleGroup(ctx, lf.Items[0]) {
			return d, true
		}
	}
	return Descriptor{}, false
}

// cellKey is what keeps an item's cell across rebuilds: a rolled-up item has
// its group's, so no cell moves when a menu rolls up or opens out again.
func cellKey(it Item) string {
	if it.cell != `` {
		return it.cell
	}
	return itemKey(it)
}
