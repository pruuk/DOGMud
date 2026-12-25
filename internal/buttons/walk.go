package buttons

import "slices"

// RootT names the movement cells' one tree for the guards: the six T
// buttons and the other-exits button are the one home of go.
const RootT = `T`

// Visit is one button Walk found.
type Visit struct {
	Root     string // the top-level slot it hangs from; RootT for movement
	RootHome string // that top-level button's home
	Depth    int    // 0 for a top-level button, else its level's depth
	// Shown counts the levels shown on the way, this one included: 0 for a
	// top-level button, 1 for a level one of those opened. It is less than
	// Depth below a menu that was rolled up or skipped (rollup.go).
	Shown int
	// LeafOnly is true when this visit sits inside a leaf-only LongSub picker
	// at MaxLongDepth (#1097).
	LeafOnly bool
	Button   Button
	Level    *Level // the level it sits in; nil at the top
	Item     *Item  // the level item behind it; nil at the top
	// Path is the steps (each opening item's Sub) from the top-level
	// button to the level it sits in, as its Descriptor holds them; nil at
	// the top. A guard reads what an item was chosen under from it.
	Path []string
	// Opens is the Path of the level the item opens, on its tap or else on
	// its long press (checkItem lets an item open only one way), past any
	// menu rolled up or skipped on the way; nil at the top and for an item
	// that opens nothing.
	Opens []string
	// Press presses it against the world as it is now (a fresh context).
	// Valid only during the visit.
	Press func(long bool) PressResult
}

// Walk visits every button ctx's deck offers: each top-level button, then
// every item of the levels a tap or a long press opens, on a top-level
// button or on an item, down to MaxDepth. An item at MaxDepth that would
// open a fourth level is visited and not followed. It is for the guards: it
// replaces the player's open level as it goes and leaves none open.
func Walk(ctx *Context, visit func(Visit)) { walk(ctx, false, visit) }

// WalkFresh is Walk with every level built on its own ctx.Fresh(), as
// production builds each Open on a new context: a level that leans on what
// the top build or another level left in ctx's memo shows up as a
// difference between the two walks (plan 3d's golden record).
func WalkFresh(ctx *Context, visit func(Visit)) { walk(ctx, true, visit) }

// walk is Walk and WalkFresh: fresh builds each level on ctx.Fresh().
func walk(ctx *Context, fresh bool, visit func(Visit)) {
	uid := ctx.User.UserId
	for _, b := range BuildTop(ctx).Top {
		root, home := RootT, HomeFixed
		id := b.Id
		e := lookup(uid, id)
		if b.Kind == KindCommand {
			root, home = e.slot, b.Home
		}
		visit(Visit{Root: root, RootHome: home, Button: b,
			Press: func(long bool) PressResult { return pressTop(ctx.Fresh(), id, long) }})
		if b.Kind != KindCommand {
			continue
		}
		if e.kind == entryWide {
			rootDesc, it, ok := wideResolve(ctx, e.key)
			if !ok {
				continue
			}
			if b.Opens {
				if d, ok := openItem(rootDesc, it, false); ok && d.depth() <= d.allowedDepth() {
					d.TopDepth = len(d.Path)
					walkLevel(ctx, fresh, d, 1, root, home, id, visit)
				}
			}
			if b.LongOpens {
				if d, ok := openItem(rootDesc, it, true); ok && d.depth() <= d.allowedDepth() {
					d.TopDepth = len(d.Path)
					walkLevel(ctx, fresh, d, 1, root, home, id, visit)
				}
			}
			continue
		}
		key := e.key
		if b.Opens {
			walkLevel(ctx, fresh, Descriptor{Slot: root, Key: key, Titles: []string{b.Label}}, 1, root, home, id, visit)
		}
		if b.LongOpens {
			walkLevel(ctx, fresh, Descriptor{Slot: root, Key: key, Long: true, Titles: []string{b.Label}}, 1, root, home, id, visit)
		}
	}
	ExpireLevel(uid)
}

// walkLevel visits the level a button opening d really opens, the shown-th
// on the way: its pressable items first, while it is the open level, then
// the levels its opening items lead to. With fresh the level is built on
// ctx.Fresh().
func walkLevel(ctx *Context, fresh bool, d Descriptor, shown int, root, home, parent string, visit func(Visit)) {
	build := ctx
	if fresh {
		build = ctx.Fresh()
	}
	res := buildLevel(build, d, 0, parent)
	if res.Reset {
		return
	}
	lv := res.Level
	// The open level's own descriptor: settle may have moved it below d.
	mu.Lock()
	d = heldBy[ctx.User.UserId].level.desc
	mu.Unlock()
	var deeper []Descriptor
	for _, b := range lv.Items {
		it := lookup(ctx.User.UserId, b.Id).item
		v := Visit{Root: root, RootHome: home, Depth: d.depth(), Shown: shown, LeafOnly: d.leafOnly, Button: b, Level: &lv, Item: &it, Path: slices.Clone(d.Path)}
		id := b.Id
		v.Press = func(long bool) PressResult { return Press(ctx.Fresh(), id, long) }
		if it.Opens || it.LongSub != `` {
			to := opened(d, it, !it.Opens)
			v.Opens = to.Path
			if to.depth() <= to.allowedDepth() {
				deeper = append(deeper, to)
				reached, _, _ := settle(build, to)
				v.Opens = reached.Path
			}
		}
		visit(v)
	}
	for _, to := range deeper {
		walkLevel(ctx, fresh, to, shown+1, root, home, parent, visit)
	}
}

// pressTop presses a top-level button: a movement id as Room.Info's buttons
// do (Resolve), anything else through Press.
func pressTop(ctx *Context, id string, long bool) PressResult {
	if line, ok := Resolve(ctx.User.UserId, ctx.Room.RoomId, id); ok {
		return PressResult{Line: line, OK: true}
	}
	return Press(ctx, id, long)
}
