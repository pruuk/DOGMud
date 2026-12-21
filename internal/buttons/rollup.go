package buttons

import "slices"

// step is one opening button passed on the way to a level: the path step it
// opens and its label, which Back names.
type step struct{ sub, title string }

// levelItems is d's level as the player would see it: levelNow's items less
// the ones not here or not seen well enough for their action (itemSeen, spec
// section 11), each group of one replaced by what it holds (rollUp). Folding
// for a screen reader comes after it (buildLevel). The slice is the caller's
// own, never the provider's.
//
// It asks providers, and they take mu (LastCastOf, LastCraftOf), so neither
// it nor anything that calls it may run while mu is held.
func levelItems(ctx *Context, d Descriptor) (LevelFace, bool) {
	lf, ok := levelNow(ctx, d)
	if !ok {
		return LevelFace{}, false
	}
	lf.Items = slices.DeleteFunc(slices.Clone(lf.Items), func(it Item) bool { return !itemSeen(ctx, it) })
	for i, it := range lf.Items {
		lf.Items[i] = rollUp(ctx, d, it)
	}
	return lf, true
}

// rollUp is it, an item of d's level, or the one option its level holds when
// it is a group of one (#1044). levelItems has rolled up that level first,
// so a chain of groups comes all the way up. An option that is a group
// itself (then not of one) is not brought up: the group keeps its own name,
// and settle skips the menu between them. Nor is an option that would open
// a level past MaxDepth: Open refuses that, and one level higher it would
// read as a good button, to the player and to guard 4.
func rollUp(ctx *Context, d Descriptor, it Item) Item {
	if !it.Group || d.depth() >= MaxDepth {
		return it
	}
	lf, ok := levelItems(ctx, d.child(it.Sub, it.Label, false))
	if !ok || len(lf.Items) != 1 || lf.Items[0].Group {
		return it
	}
	one := lf.Items[0]
	one.via = append([]step{{it.Sub, it.Label}}, one.via...)
	if (one.Opens || one.LongSub != ``) && cameFrom(d, one).depth() >= MaxDepth {
		return it
	}
	one.cell = cellKey(it)
	return one
}

// settle is the level a button opening d really opens, with its items: d,
// or while a level's only item is a group, that group's level (Cast with
// only Rhetoric opens the Rhetoric moves). A level it skips was never shown,
// so Back passes over it as over a rolled-up one.
func settle(ctx *Context, d Descriptor) (Descriptor, LevelFace, bool) {
	for {
		lf, ok := levelItems(ctx, d)
		if !ok || len(lf.Items) != 1 || !lf.Items[0].Group || d.depth() >= MaxDepth {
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
// a tap, or on a long press when long.
func opened(d Descriptor, it Item, long bool) Descriptor {
	sub := it.Sub
	if long {
		sub = it.LongSub
	}
	return cameFrom(d, it).child(sub, it.Label, len(it.via) > 0)
}

// backOf is the level Back opens from d: the nearest one above that was
// shown. A level is passed over while it holds one option and was rolled up
// or skipped (Descriptor.passed), or would be skipped if opened now
// (settle); a passed level that no longer builds or is now empty is also
// passed over so Back and RefreshStay reach the visible parent above. ok is
// false when none is left, so Back is the client's own, to the top.
func backOf(ctx *Context, d Descriptor) (Descriptor, bool) {
	for len(d.Path) > 0 {
		passed := len(d.passed) == len(d.Path) && d.passed[len(d.passed)-1]
		d = d.parent()
		lf, ok := levelItems(ctx, d)
		if (passed && ok && len(lf.Items) > 1) || (!passed && (!ok || len(lf.Items) != 1 || !lf.Items[0].Group)) {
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
