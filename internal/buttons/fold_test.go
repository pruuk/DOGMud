package buttons

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/stretchr/testify/require"
)

// lookLongProbe is Interact as 7.1 shapes Look: a tap runs "look", a long
// press opens "what is here" (one item per thing seen).
func lookLongProbe() FuncProvider {
	return FuncProvider{SlotName: RoleInteract,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: "Interact", Opens: true}, true },
		LevelFunc: func(ctx *Context, d Descriptor) (LevelFace, bool) {
			switch {
			case len(d.Path) == 0:
				return LevelFace{Items: []Item{{Key: "look", Label: "Look", Line: "look", LongSub: "look"}}}, true
			case len(d.Path) == 1 && d.Path[0] == "look":
				lf := LevelFace{}
				for _, th := range ctx.Visible().Things {
					lf.Items = append(lf.Items, Item{Label: th.Name, Ref: th.Ref, Need: messaging.SightShapes, Line: "look " + th.Ref})
				}
				return lf, true
			}
			return LevelFace{}, false
		}}
}

// itemByKey is the button in lv whose item has key, through lookup.
func itemByKey(t *testing.T, ctx *Context, lv Level, key string) Button {
	t.Helper()
	for _, b := range lv.Items {
		if itemKey(lookup(ctx.User.UserId, b.Id).item) == key {
			return b
		}
	}
	t.Fatalf("no item %q in the level", key)
	return Button{}
}

// B2: a long press on an item with LongSub opens its level, one deeper, with
// a Back; the button carries the mark; a long Press on it is stale and a
// tap runs its line.
func TestLevels_ALongPressOpensAnItemsLongLevel(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(lookLongProbe()))
	ctx := ctxFor(viewer, room, upright)
	first := Open(ctx, RoleId(viewer.UserId, RoleInteract), 1, false).Level
	look := itemByKey(t, ctx, first, "look")
	require.True(t, look.Long, "the corner mark")
	require.True(t, look.LongOpens)
	require.False(t, look.Opens)
	require.False(t, Press(ctx.Fresh(), look.Id, true).OK, "a long press opens, never presses")
	require.Equal(t, "look", Press(ctx.Fresh(), look.Id, false).Line)

	first = Open(ctx, RoleId(viewer.UserId, RoleInteract), 2, false).Level
	look = itemByKey(t, ctx, first, "look")
	res := Open(ctx, look.Id, 3, true)
	require.False(t, res.Reset)
	require.NotNil(t, res.Level.Back, "a second level has the server's Back")
	require.Len(t, res.Level.Items, 3, "Keshd, the guard and the pebble")
}

// D30, B3: a screen reader gets no long press. The item's tap opens its long
// level, whose first item is the item's own tap; no level is added, and the
// fold survives Back and a rebuild.
func TestLevels_AScreenReaderFoldsALongLevelIntoTheTap(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(lookLongProbe()))
	ctx := ctxFor(viewer, room, upright)
	ctx.ScreenReader = true
	first := Open(ctx, RoleId(viewer.UserId, RoleInteract), 1, false).Level
	look := itemByKey(t, ctx, first, "look")
	require.False(t, look.Long, "no long press for a screen reader")
	require.True(t, look.Opens, "the tap opens the long level")

	folded := Open(ctx, look.Id, 2, false).Level
	require.Len(t, folded.Items, 4, "the tap's own item, then the three things")
	tap := folded.Items[0]
	require.Equal(t, "Look", tap.Label)
	require.Equal(t, "look", Press(ctx.Fresh(), tap.Id, false).Line, "the folded tap runs the item's line")

	back := Open(ctx, folded.Back.Id, 3, false).Level
	look = itemByKey(t, ctx, back, "look")
	again := Open(ctx, look.Id, 4, false).Level
	require.Equal(t, "Look", again.Items[0].Label, "the fold is re-read on every build")
}

// B2: an item may open on a tap or on a long press, never both, and no step
// may start with the fold marker.
func TestCheckItem_RefusesAnItemThatOpensBothWaysOrNamesAFoldStep(t *testing.T) {
	require.Error(t, checkItem(RoleInteract, Item{Label: "x", Opens: true, Sub: "a", LongSub: "b"}))
	require.Error(t, checkItem(RoleInteract, Item{Label: "x", Opens: true, Sub: foldStep + "a"}))
	require.Error(t, checkItem(RoleInteract, Item{Label: "x", Line: "look", LongSub: foldStep + "a"}))
	require.NoError(t, checkItem(RoleInteract, Item{Label: "x", Line: "look", LongSub: "a"}))
}

// Guard 4 with a long level: Walk follows LongSub, so the walk reaches the
// long level's items, at depth 2, and never past MaxDepth, folded or not.
func TestWalk_FollowsAnItemsLongLevel(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(lookLongProbe()))
	for _, sr := range []bool{false, true} {
		ctx := ctxFor(viewer, room, upright)
		ctx.ScreenReader = sr
		lines := map[string]int{}
		Walk(ctx, func(v Visit) {
			require.LessOrEqual(t, v.Depth, MaxDepth)
			if v.Item != nil && !v.Item.Opens {
				lines[v.Press(false).Line] = v.Depth
			}
		})
		require.Equal(t, 2, lines["look #761"], "screen reader %v: the long level's item at depth 2", sr)
	}
}

// B31 (review M9): an item bound to an object Visible does not list carries
// a Holds check; a press after it stops holding is refused as stale, and
// Open refuses it too, so the button never acts on what is gone.
func TestLevels_HoldsGatesThePressAndTheOpen(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	ctx := ctxFor(viewer, room, upright)
	held := true
	t.Cleanup(RegisterForTest(FuncProvider{SlotName: RoleInteract,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: "Interact", Opens: true}, true },
		LevelFunc: func(_ *Context, d Descriptor) (LevelFace, bool) {
			hold := func(*Context) bool { return held }
			return LevelFace{Items: []Item{
				{Key: "sell", Label: "Sell", Line: "sell !1:x", Holds: hold},
				{Key: "more", Label: "More", Opens: true, Sub: "more", Holds: hold},
			}}, true
		}}))
	lv := Open(ctx, RoleId(viewer.UserId, RoleInteract), 1, false).Level
	require.True(t, Press(ctx.Fresh(), lv.Items[0].Id, false).OK, "premise: it holds, the press runs")
	lv = Open(ctx.Fresh(), RoleId(viewer.UserId, RoleInteract), 2, false).Level
	held = false
	require.False(t, Press(ctx.Fresh(), lv.Items[0].Id, false).OK, "gone since the build: stale")
	require.True(t, Open(ctx.Fresh(), lv.Items[1].Id, 3, false).Reset, "an item that opens is refused the same way")
}

// B31 with D30: the tap a screen reader fold puts first in the long level
// keeps its item's Holds, so a press after the object left is stale there
// too.
func TestLevels_AFoldedTapKeepsItsHolds(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	ctx := ctxFor(viewer, room, upright)
	ctx.ScreenReader = true
	held := true
	t.Cleanup(RegisterForTest(FuncProvider{SlotName: RoleInteract,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: "Interact", Opens: true}, true },
		LevelFunc: func(_ *Context, d Descriptor) (LevelFace, bool) {
			if len(d.Path) == 1 && d.Path[0] == "offers" {
				return LevelFace{Items: []Item{{Key: "list", Label: "List", Line: "list"}}}, true
			}
			hold := func(*Context) bool { return held }
			return LevelFace{Items: []Item{
				{Key: "sell", Label: "Sell", Line: "sell !1:x", LongSub: "offers", Holds: hold},
			}}, true
		}}))
	first := Open(ctx, RoleId(viewer.UserId, RoleInteract), 1, false).Level
	sell := itemByKey(t, ctx, first, "sell")
	require.True(t, sell.Opens, "premise: folded, the tap opens the long level")
	folded := Open(ctx.Fresh(), sell.Id, 2, false).Level
	require.Len(t, folded.Items, 2, "premise: the folded tap, then List")
	tap := folded.Items[0]
	require.Equal(t, "Sell", tap.Label)
	held = false
	require.False(t, Press(ctx.Fresh(), tap.Id, false).OK, "gone since the build: the folded tap is stale")
}

// Plan 3e E8: a level item's Warn reaches its Button, and a screen reader's
// folded tap keeps it.
func TestLevels_AnItemsWarnReachesItsButtonAndItsFoldedTap(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(FuncProvider{SlotName: RoleInteract,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: "Interact", Opens: true}, true },
		LevelFunc: func(_ *Context, d Descriptor) (LevelFace, bool) {
			if len(d.Path) == 1 && d.Path[0] == "targets" {
				return LevelFace{Items: []Item{{Key: "list", Label: "List", Line: "list"}}}, true
			}
			return LevelFace{Items: []Item{
				{Key: "sparks", Label: "Sparks", Line: "cast sparks", LongSub: "targets", Warn: "position"},
				{Key: "rest", Label: "Rest", Line: "rest"},
			}}, true
		}}))
	ctx := ctxFor(viewer, room, upright)
	first := Open(ctx, RoleId(viewer.UserId, RoleInteract), 1, false).Level
	require.Equal(t, "position", itemByKey(t, ctx, first, "sparks").Warn)
	require.Empty(t, itemByKey(t, ctx, first, "rest").Warn)

	ctx.ScreenReader = true
	first = Open(ctx, RoleId(viewer.UserId, RoleInteract), 2, false).Level
	sparks := itemByKey(t, ctx, first, "sparks")
	require.Equal(t, "position", sparks.Warn)
	folded := Open(ctx.Fresh(), sparks.Id, 3, false).Level
	require.Equal(t, "Sparks", folded.Items[0].Label, "premise: the folded tap")
	require.Equal(t, "position", folded.Items[0].Warn, "the folded tap keeps the warn")
}

// #1097: a LongSub picker opened from an item at MaxDepth sits at MaxLongDepth
// (4) as a leaf-only level on both touch long-press and screen-reader tap,
// preserving full Descriptor.Path ancestry so Back returns to the depth-3
// parent ("Buy"), and passing Guard 4 (shapeViolations) with Shown <= Depth.
func TestLevels_LeafOnlyLongSubAtMaxDepthPreservesBackAndPassesGuard4(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(FuncProvider{SlotName: RoleInteract,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: "Interact", Opens: true}, true },
		LevelFunc: func(ctx *Context, d Descriptor) (LevelFace, bool) {
			switch {
			case len(d.Path) == 0:
				return LevelFace{Items: []Item{{Key: "shop", Label: "Shop", Opens: true, Sub: "shop"}}}, true
			case len(d.Path) == 1 && d.Path[0] == "shop":
				return LevelFace{Items: []Item{{Key: "buy", Label: "Buy", Opens: true, Sub: "buy"}}}, true
			case len(d.Path) == 2 && d.Path[0] == "shop" && d.Path[1] == "buy":
				return LevelFace{Stay: true, Items: []Item{
					{Key: "item:9", Label: "Wire", Line: "buy wire", LongSub: "qty:item:9"},
				}}, true
			case len(d.Path) == 3 && d.Path[0] == "shop" && d.Path[1] == "buy" && d.Path[2] == "qty:item:9":
				items := []Item{{Key: "x5", Label: "x5", Line: "buy 5 wire"}}
				if !ctx.ScreenReader {
					items = append([]Item{{Key: "x1", Label: "x1", Line: "buy wire"}}, items...)
				}
				return LevelFace{Stay: true, Items: items}, true
			}
			return LevelFace{}, false
		}}))

	for _, sr := range []bool{false, true} {
		ctx := ctxFor(viewer, room, upright)
		ctx.ScreenReader = sr
		require.Empty(t, shapeViolations(ctx.Fresh()), "Guard 4 passes for sr=%v", sr)

		lvl1 := Open(ctx, RoleId(viewer.UserId, RoleInteract), 1, false).Level
		lvl2 := Open(ctx.Fresh(), itemByKey(t, ctx, lvl1, "shop").Id, 2, false).Level
		lvl3 := Open(ctx.Fresh(), itemByKey(t, ctx, lvl2, "buy").Id, 3, false).Level
		wire := itemByKey(t, ctx, lvl3, "item:9")
		if sr {
			require.True(t, wire.Opens, "screen reader folds LongSub onto tap")
			require.False(t, wire.Long, "screen reader gets no long press")
		} else {
			require.True(t, wire.LongOpens, "touch opens LongSub on long press")
			require.Equal(t, "buy wire", Press(ctx.Fresh(), wire.Id, false).Line)
		}
		qty := Open(ctx.Fresh(), wire.Id, 4, !sr)
		require.False(t, qty.Reset, "leaf-only LongSub opens at MaxLongDepth=%d (sr=%v)", MaxLongDepth, sr)
		require.Len(t, qty.Level.Items, 2)
		if sr {
			require.Equal(t, "Wire", qty.Level.Items[0].Label, "foldedTap prepends the 1x tap")
			require.Equal(t, "buy wire", Press(ctx.Fresh(), qty.Level.Items[0].Id, false).Line)
		} else {
			require.Equal(t, "x1", qty.Level.Items[0].Label)
		}
		require.Equal(t, "buy 5 wire", Press(ctx.Fresh(), qty.Level.Items[1].Id, false).Line)
		require.NotNil(t, qty.Level.Back)
		require.Equal(t, "Buy", qty.Level.Back.Label, "Back returns to Buy, not Shop")

		backRes := Open(ctx.Fresh(), qty.Level.Back.Id, 5, false)
		require.False(t, backRes.Reset)
		require.NotNil(t, backRes.Level.Back)
		require.Equal(t, "Shop", backRes.Level.Back.Label)

		sawQty := false
		Walk(ctx.Fresh(), func(v Visit) {
			require.LessOrEqual(t, v.Shown, v.Depth)
			if v.Item != nil && v.Item.Line == "buy 5 wire" {
				sawQty = true
				require.Equal(t, MaxLongDepth, v.Depth)
				require.True(t, v.LeafOnly)
			}
		})
		require.True(t, sawQty, "Walk reached leaf-only LongSub level (sr=%v)", sr)
	}
}
