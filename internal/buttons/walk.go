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
	Button   Button
	Level    *Level // the level it sits in; nil at the top
	Item     *Item  // the level item behind it; nil at the top
	// Path is the steps (each opening item's Sub) from the top-level
	// button to the level it sits in, as its Descriptor holds them; nil at
	// the top. A guard reads what an item was chosen under from it.
	Path []string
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
		if b.Kind == KindCommand {
			root, home = lookup(uid, b.Id).slot, b.Home
		}
		id := b.Id
		key := lookup(uid, id).key
		visit(Visit{Root: root, RootHome: home, Button: b,
			Press: func(long bool) PressResult { return pressTop(ctx.Fresh(), id, long) }})
		if b.Kind != KindCommand {
			continue
		}
		if b.Opens {
			walkLevel(ctx, fresh, Descriptor{Slot: root, Key: key, Titles: []string{b.Label}}, root, home, id, visit)
		}
		if b.LongOpens {
			walkLevel(ctx, fresh, Descriptor{Slot: root, Key: key, Long: true, Titles: []string{b.Label}}, root, home, id, visit)
		}
	}
	ExpireLevel(uid)
}

// walkLevel visits the level d names: its pressable items first, while it is
// the open level, then the levels its opening items lead to. With fresh the
// level is built on ctx.Fresh().
func walkLevel(ctx *Context, fresh bool, d Descriptor, root, home, parent string, visit func(Visit)) {
	build := ctx
	if fresh {
		build = ctx.Fresh()
	}
	res := buildLevel(build, d, 0, parent)
	if res.Reset {
		return
	}
	lv := res.Level
	type step struct{ sub, title string }
	var deeper []step
	for _, b := range lv.Items {
		it := lookup(ctx.User.UserId, b.Id).item
		v := Visit{Root: root, RootHome: home, Depth: d.depth(), Button: b, Level: &lv, Item: &it, Path: slices.Clone(d.Path)}
		id := b.Id
		if it.Opens {
			v.Press = func(bool) PressResult { return PressResult{} }
			deeper = append(deeper, step{it.Sub, it.Label})
		} else {
			v.Press = func(long bool) PressResult { return Press(ctx.Fresh(), id, long) }
		}
		if it.LongSub != `` {
			deeper = append(deeper, step{it.LongSub, it.Label})
		}
		visit(v)
	}
	if d.depth() >= MaxDepth {
		return
	}
	for _, s := range deeper {
		walkLevel(ctx, fresh, d.child(s.sub, s.title), root, home, parent, visit)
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
