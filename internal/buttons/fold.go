package buttons

import (
	"slices"
	"strings"
)

// foldStep starts a path step a screen reader fold made (D30): an item's
// LongSub reached by a tap. Providers never see it: buildLevel hands them
// the path with it stripped (cleanPath), and checkItem refuses a provider
// step that starts with it.
const foldStep = `fold:`

// foldItem is it as a screen reader connection gets it (D30): such a client
// has no long press, so an item whose long press opens a level opens it on a
// tap instead, through a folded step. Any other item is unchanged.
func foldItem(it Item) Item {
	if it.LongSub == `` {
		return it
	}
	it.Opens, it.Sub, it.LongSub = true, foldStep+it.LongSub, ``
	return it
}

// cleanPath is d as its provider sees it: every folded step back to the
// LongSub it was made from.
func cleanPath(d Descriptor) Descriptor {
	out := d
	out.Path = slices.Clone(d.Path)
	for i, step := range out.Path {
		out.Path[i] = strings.TrimPrefix(step, foldStep)
	}
	return out
}

// foldedTap is the first item of a folded level: the tap of the item whose
// LongSub d's last step folded, read from the parent level as the provider
// builds it now, so Back and a stay refresh rebuild it with current data.
// It returns nil, true when d's last step is not folded or the item has no
// tap line; nil, false when the parent no longer offers that item, so the
// level no longer applies.
func foldedTap(ctx *Context, p Provider, d Descriptor) (*Item, bool) {
	if len(d.Path) == 0 || !strings.HasPrefix(d.Path[len(d.Path)-1], foldStep) {
		return nil, true
	}
	sub := strings.TrimPrefix(d.Path[len(d.Path)-1], foldStep)
	parent, ok := p.Level(ctx, cleanPath(d.parent()))
	if !ok {
		return nil, false
	}
	for _, cand := range parent.Items {
		if cand.LongSub != sub {
			continue
		}
		if cand.Line == `` {
			return nil, true
		}
		tap := Item{Key: foldStep + itemKey(cand), Label: cand.Label, Aria: cand.Aria, AriaNote: cand.AriaNote, Icon: cand.Icon, Item: cand.Item, Dim: cand.Dim, Warn: cand.Warn,
			Home: cand.Home, Kind: cand.Kind, Ref: cand.Ref, Need: cand.Need, Line: cand.Line, Holds: cand.Holds}
		return &tap, true
	}
	return nil, false
}
