package buttons

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/awareness"
	"github.com/stretchr/testify/require"
)

func conceal(t *testing.T, c *characters.Character) {
	t.Helper()
	if c.Awareness == nil {
		c.Awareness = awareness.NewMachine()
	}
	r := state.TransitionReason{Trigger: "buttons_test"}
	require.NoError(t, c.Awareness.TransitionToConcealing(awareness.ConcealingData{}, r))
	c.Awareness.ResolveConcealment(true, r)
	require.True(t, c.IsHidden(), "premise: hidden")
}

// lookProbe stands in for Interact (3a-2 builds the real one): its level
// lists "look <ref>" for each thing VisibleHere finds (a shape will do) and,
// for a player or a creature, "talk <ref>", which needs the name (D18).
func lookProbe(stay bool) FuncProvider {
	return FuncProvider{
		SlotName: RoleInteract,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: "Interact", Opens: true}, true },
		LevelFunc: func(ctx *Context, d Descriptor) (LevelFace, bool) {
			lf := LevelFace{Stay: stay}
			for _, th := range ctx.Visible().Things {
				lf.Items = append(lf.Items, Item{Key: "look " + th.Ref, Label: th.Name, Ref: th.Ref,
					Need: messaging.SightShapes, Line: "look " + th.Ref})
				if th.Kind == actions.VisibleCreature || th.Kind == actions.VisiblePlayer {
					lf.Items = append(lf.Items, Item{Key: "talk " + th.Ref, Label: "Talk: " + th.Name, Ref: th.Ref,
						Need: messaging.SightFull, Line: "talk " + th.Ref})
				}
			}
			return lf, true
		},
	}
}

// castProbe offers three levels under Cast's long press, as plan 3e will:
// schools, a school's spells, a spell's targets. With deepOpens the last
// level also offers an item that would open a fourth.
func castProbe(deepOpens bool) FuncProvider {
	return FuncProvider{
		SlotName: RoleCast,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: "Cast", Long: true, LongOpens: true}, true },
		LineFunc: func(_ *Context, long bool) (string, bool) { return "cast sparks", !long },
		LevelFunc: func(_ *Context, d Descriptor) (LevelFace, bool) {
			switch len(d.Path) {
			case 0:
				return LevelFace{Items: []Item{{Label: "Elemental", Opens: true, Sub: "elemental"}}}, true
			case 1:
				return LevelFace{Items: []Item{{Label: "Sparks", Opens: true, Sub: "sparks"}}}, true
			case 2:
				out := []Item{{Label: "Gate Guard", Ref: "#761", Need: messaging.SightShapes, Line: "cast sparks #761"}}
				if deepOpens {
					out = append(out, Item{Label: "Deeper", Opens: true, Sub: "deeper"})
				}
				return LevelFace{Items: out}, true
			}
			return LevelFace{}, false
		},
	}
}

// linesOf presses every item of lv (a press changes nothing) and maps each
// line to its button.
func linesOf(t *testing.T, ctx *Context, lv Level) map[string]Button {
	t.Helper()
	out := map[string]Button{}
	for _, b := range lv.Items {
		if res := Press(ctx.Fresh(), b.Id, false); res.OK {
			out[res.Line] = b
		}
	}
	return out
}

func addGuard(t *testing.T, room *rooms.Room, id int) {
	t.Helper()
	m := &mobs.Mob{MobId: 1, InstanceId: id, Zone: "DeckZone"}
	m.Character.Name = "Gate Guard"
	m.Character.RoomId = room.RoomId
	mobs.SetInstanceForTest(id, m)
	t.Cleanup(func() { mobs.SetInstanceForTest(id, nil) })
	room.AddMob(id)
}

// shapeViolations is guard 4 (menu shape) over Walk: no level past three
// (except a leaf-only LongSub picker at MaxLongDepth = 4, #1097), nothing at
// depth 3 that opens a fourth level unless it is a screen-reader folded
// LongSub, nothing inside a leaf-only level that opens further, Shown <= Depth,
// Back from the second level shown on and never on the first shown (P4; a
// menu rolled up or skipped is not shown, #1044).
func shapeViolations(ctx *Context) []string {
	var out []string
	Walk(ctx, func(v Visit) {
		if v.Level == nil {
			return
		}
		name := fmt.Sprintf("%s at depth %d: %s", v.Root, v.Depth, v.Button.Label)
		maxAllowed := MaxDepth
		if v.LeafOnly {
			maxAllowed = MaxLongDepth
		}
		if v.Depth > maxAllowed {
			out = append(out, name+" is past allowed depth")
		}
		if v.Shown > v.Depth {
			out = append(out, name+" has Shown > Depth")
		}
		if v.LeafOnly && (v.Button.Opens || v.Button.LongOpens) {
			out = append(out, name+" opens a level from a leaf-only picker")
		}
		if v.Depth == MaxDepth && v.Button.Opens && !(ctx.ScreenReader && v.Item != nil && strings.HasPrefix(v.Item.Sub, foldStep)) {
			out = append(out, name+" opens a fourth level")
		}
		if v.Shown >= 2 && v.Level.Back == nil {
			out = append(out, name+" has no Back")
		}
		if v.Shown == 1 && v.Level.Back != nil {
			out = append(out, name+": the first level's Back is the client's")
		}
	})
	return out
}

// Guard 4 and R10: three levels at most; Back from the second level names
// where it goes, and rebuilds its parent with the Back's seq.
func TestLevels_AtMostThreeDeepWithBackFromTheSecond(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(castProbe(false)))
	require.Empty(t, shapeViolations(ctxFor(viewer, room, upright)))

	ctx := ctxFor(viewer, room, upright)
	cast := RoleId(viewer.UserId, RoleCast)
	require.True(t, Open(ctx, cast, 1, false).Reset, "Cast's tap opens nothing")
	l1 := Open(ctx, cast, 1, true)
	require.False(t, l1.Reset)
	require.Nil(t, l1.Level.Back)
	require.Equal(t, cast, l1.Level.Parent)
	require.Equal(t, StateFree, l1.Level.State)
	require.Equal(t, fixtureRoom, l1.Level.Room)
	l2 := Open(ctx, l1.Level.Items[0].Id, 2, false)
	require.NotNil(t, l2.Level.Back)
	require.Equal(t, "Cast", l2.Level.Back.Label)
	require.Equal(t, "Back to Cast", l2.Level.Back.Aria)
	require.Equal(t, KindBack, l2.Level.Back.Kind)
	l3 := Open(ctx, l2.Level.Items[0].Id, 3, false)
	require.Equal(t, "Elemental", l3.Level.Back.Label)
	back := Open(ctx, l3.Level.Back.Id, 4, false)
	require.False(t, back.Reset)
	require.Equal(t, 4, back.Level.Seq)
	require.Equal(t, "Sparks", back.Level.Items[0].Label, "Back rebuilds the parent")
}

// Guard 4 can fail: an item at the third level that would open a fourth is
// reported, and the server refuses to open it.
func TestLevels_ShapeGuardCanFail(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(castProbe(true)))
	require.Contains(t, shapeViolations(ctxFor(viewer, room, upright)), "cast at depth 3: Deeper opens a fourth level")
	ctx := ctxFor(viewer, room, upright)
	l1 := Open(ctx, RoleId(viewer.UserId, RoleCast), 1, true)
	l2 := Open(ctx, l1.Level.Items[0].Id, 2, false)
	l3 := Open(ctx, l2.Level.Items[0].Id, 3, false)
	var deeper string
	for _, b := range l3.Level.Items {
		if b.Label == "Deeper" {
			deeper = b.Id
		}
	}
	require.True(t, Open(ctx, deeper, 4, false).Reset)
}

// Guard 4 and A7: an item keeps its cell when a creature leaves or arrives;
// a newcomer takes a freed cell.
func TestLevels_ItemsKeepTheirCellsWhenACreatureComesOrGoes(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	addGuard(t, room, 762)
	addGuard(t, room, 763)
	t.Cleanup(RegisterForTest(lookProbe(false)))
	interact := RoleId(viewer.UserId, RoleInteract)
	open := func(seq int) map[string]Button {
		ctx := ctxFor(viewer, room, upright)
		res := Open(ctx, interact, seq, false)
		require.False(t, res.Reset)
		return linesOf(t, ctx, res.Level)
	}
	first := open(1)
	require.Contains(t, first, "look #762")
	room.RemoveMob(762)
	second := open(2)
	require.NotContains(t, second, "look #762")
	for line, b := range second {
		require.Equal(t, first[line].Cell, b.Cell, "%s keeps its cell when a guard leaves", line)
	}
	addGuard(t, room, 764)
	third := open(3)
	freed := []int{first["look #762"].Cell, first["talk #762"].Cell}
	require.Contains(t, freed, third["look #764"].Cell, "a newcomer takes a freed cell")
	require.Contains(t, freed, third["talk #764"].Cell)
	for line, b := range second {
		require.Equal(t, b.Cell, third[line].Cell, "%s keeps its cell when a guard arrives", line)
	}
}

// P1: a press in a stay level is answered, once its line has run, by the
// same level rebuilt with the seq and parent it was opened with; one
// refresh per noted press; the other items keep their cells.
func TestLevels_AStayPressRefreshesTheLevelWithItsSeq(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	room.AddItem(items.New(pebbleId), false)
	room.AddItem(items.New(pebbleId), false)
	t.Cleanup(RegisterForTest(lookProbe(true)))
	ctx := ctxFor(viewer, room, upright)
	interact := RoleId(viewer.UserId, RoleInteract)
	lv := Open(ctx, interact, 9, false).Level
	require.True(t, lv.Stay)
	lines := linesOf(t, ctx, lv)
	taken := room.Items[0]
	line := "look " + taken.ShorthandId()
	res := Press(ctx.Fresh(), lines[line].Id, false)
	require.True(t, res.OK)
	require.True(t, res.Stay)
	require.Equal(t, line, res.Line)
	NoteStay(viewer.UserId)
	room.RemoveItem(taken, false) // the line ran

	refreshed, ok := RefreshStay(ctx.Fresh())
	require.True(t, ok)
	require.False(t, refreshed.Reset)
	require.Equal(t, 9, refreshed.Level.Seq)
	require.Equal(t, interact, refreshed.Level.Parent)
	again := linesOf(t, ctx, refreshed.Level)
	require.NotContains(t, again, line)
	require.Len(t, again, len(lines)-1)
	for l, b := range again {
		require.Equal(t, lines[l].Cell, b.Cell, l)
	}
	_, ok = RefreshStay(ctx.Fresh())
	require.False(t, ok, "one refresh per noted press")
}

// Section 6: a level item is checked at press time; a creature that hid
// since the level was built is stale.
func TestLevels_APressChecksItsObjectAtPressTime(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(lookProbe(false)))
	ctx := ctxFor(viewer, room, upright)
	talk := linesOf(t, ctx, Open(ctx, RoleId(viewer.UserId, RoleInteract), 1, false).Level)["talk #761"]
	require.True(t, Press(ctx.Fresh(), talk.Id, false).OK, "premise")
	conceal(t, &mobs.GetInstance(fixtureGuard).Character)
	require.False(t, Press(ctx.Fresh(), talk.Id, false).OK)
}

// Section 6: a level expires as a whole on another Open, a room change or a
// state change. A press on an item after a state change runs the item as
// the level builds it now (owner ruling 2026-12-05,
// TestLevels_APressAfterAStateChangeRunsTheItemAsItIsNow).
func TestLevels_ExpireOnAnotherOpenARoomChangeOrAStateChange(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(lookProbe(false)))
	t.Cleanup(RegisterForTest(castProbe(false)))
	interact := RoleId(viewer.UserId, RoleInteract)
	ctx := ctxFor(viewer, room, upright)
	look := linesOf(t, ctx, Open(ctx, interact, 1, false).Level)["look #761"]
	Open(ctx, RoleId(viewer.UserId, RoleCast), 2, true)
	require.False(t, Press(ctx.Fresh(), look.Id, false).OK, "another Open")

	look = linesOf(t, ctx, Open(ctx, interact, 3, false).Level)["look #761"]
	elsewhere := ctxFor(viewer, rooms.LoadRoom(fixtureNext), upright)
	require.False(t, Press(elsewhere, look.Id, false).OK, "a room change")

	startFight(t, viewer)
	res := Press(ctx.Fresh(), look.Id, false)
	require.True(t, res.OK, "a state change: the level still builds the item, so it runs")
	require.Equal(t, "look #761", res.Line)
	st, open := OpenLevelState(viewer.UserId)
	require.True(t, open)
	require.Equal(t, StateFree, st, "the level remembers the state it was built in")
	require.True(t, ExpireLevel(viewer.UserId))
	require.False(t, ExpireLevel(viewer.UserId), "nothing left to expire")
}

// Owner ruling 2026-12-05 ("After a kill: Do what it does now: The press
// runs as the same button would now"): a press on an item of a level a
// state change expired finds the item with the same key in the level as it
// builds now and runs that, its line as it is now; an item the level no
// longer has, a level from another room, one expired in its own state (a
// reset) and one replaced by another Open stay stale.
func TestLevels_APressAfterAStateChangeRunsTheItemAsItIsNow(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(lookProbe(false)))
	t.Cleanup(RegisterForTest(FuncProvider{
		SlotName: RoleCast,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: "Cast", Long: true, LongOpens: true}, true },
		LineFunc: func(_ *Context, long bool) (string, bool) { return "cast spike", !long },
		LevelFunc: func(ctx *Context, d Descriptor) (LevelFace, bool) {
			if ctx.State == StateCombat {
				return LevelFace{Stay: true, Items: []Item{{Key: "spike", Label: "Spike", Line: "cast spike"}}}, true
			}
			return LevelFace{Stay: true, Items: []Item{{Key: "spike", Label: "Spike", Line: "cast spike #761"},
				{Key: "mend", Label: "Mend", Line: "cast mend"}}}, true
		},
	}))
	cast := RoleId(viewer.UserId, RoleCast)
	ctx := ctxFor(viewer, room, upright)
	open := func() map[string]Button { return linesOf(t, ctx.Fresh(), Open(ctx.Fresh(), cast, 1, true).Level) }
	endFight := func() { viewer.Character.CombatPhase.ForceIdle(state.TransitionReason{}) }
	t.Cleanup(endFight)
	lv := open()
	spike, mend := lv["cast spike #761"], lv["cast mend"]
	require.NotEmpty(t, spike.Id, "premise")

	startFight(t, viewer)
	res := Press(ctx.Fresh(), spike.Id, false)
	require.True(t, res.OK, "the state changed, the level not yet expired: the item as it is now")
	require.Equal(t, "cast spike", res.Line)
	require.False(t, res.Stay, "its level is gone")
	require.False(t, ExpiredItem(viewer.UserId, spike.Id), "premise: still the open level")
	require.True(t, ExpireLevel(viewer.UserId), "the watcher expires it")
	require.True(t, ExpiredItem(viewer.UserId, spike.Id), "a prompt reads it as stale (C88)")
	res = Press(ctx.Fresh(), spike.Id, false)
	require.True(t, res.OK, "expired by the state change: still the item as it is now")
	require.Equal(t, "cast spike", res.Line)
	require.False(t, Press(ctx.Fresh(), mend.Id, false).OK, "an item the level no longer has: stale")
	elsewhere := ctxFor(viewer, rooms.LoadRoom(fixtureNext), upright)
	require.False(t, Press(elsewhere, spike.Id, false).OK, "another room: stale")

	endFight()
	spike = open()["cast spike #761"]
	require.True(t, ExpireLevel(viewer.UserId), "a reset in the same state")
	require.False(t, Press(ctx.Fresh(), spike.Id, false).OK, "expired in its own state: stale")

	spike = open()["cast spike #761"]
	startFight(t, viewer)
	require.True(t, ExpireLevel(viewer.UserId))
	Open(ctx.Fresh(), RoleId(viewer.UserId, RoleInteract), 2, false)
	require.False(t, Press(ctx.Fresh(), spike.Id, false).OK, "another Open: stale")
	require.False(t, ExpiredItem(viewer.UserId, spike.Id), "another Open: held as nothing")
}

// P4: Back from a parent that no longer applies answers reset.
func TestLevels_BackFromAParentThatNoLongerAppliesResets(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	school := true
	t.Cleanup(RegisterForTest(FuncProvider{
		SlotName: RoleCast,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: "Cast", Opens: true}, true },
		LevelFunc: func(_ *Context, d Descriptor) (LevelFace, bool) {
			if len(d.Path) == 0 {
				return LevelFace{Items: []Item{{Label: "Elemental", Opens: true, Sub: "elemental"}}}, school
			}
			return LevelFace{Items: []Item{{Label: "Sparks", Line: "cast sparks"}}}, true
		},
	}))
	ctx := ctxFor(viewer, room, upright)
	l1 := Open(ctx, RoleId(viewer.UserId, RoleCast), 1, false)
	l2 := Open(ctx, l1.Level.Items[0].Id, 2, false)
	require.NotNil(t, l2.Level.Back)
	school = false
	require.True(t, Open(ctx.Fresh(), l2.Level.Back.Id, 3, false).Reset)
}

// A6: more is set when the list runs past the cells the level owns.
func TestLevels_MoreWhenTheListRunsPastTheDeck(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	n := 12
	t.Cleanup(RegisterForTest(FuncProvider{
		SlotName: RoleMore,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: "More", Opens: true}, true },
		LevelFunc: func(*Context, Descriptor) (LevelFace, bool) {
			lf := LevelFace{}
			for i := range n {
				lf.Items = append(lf.Items, Item{Key: fmt.Sprint(i), Label: fmt.Sprint(i), Line: "help"})
			}
			return lf, true
		},
	}))
	// Every level has a Back in its first cell, the client's own on a first
	// level (P4, plan 3a-2 decision B6), so an upright level owns 11 cells.
	more := RoleId(viewer.UserId, RoleMore)
	n = 11
	require.False(t, Open(ctxFor(viewer, room, upright), more, 1, false).Level.More, "11 items fill the 11 cells beside Back")
	n = 12
	require.True(t, Open(ctxFor(viewer, room, upright), more, 2, false).Level.More)
	n = 13
	require.False(t, Open(ctxFor(viewer, room, sideways), more, 3, false).Level.More, "sideways owns 13 cells (Menu is the client's, Back takes one)")
	n = 14
	require.True(t, Open(ctxFor(viewer, room, sideways), more, 4, false).Level.More)
}

// A20 and A22: what Open and Press refuse.
func TestOpenAndPress_RefuseWhatTheyMust(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(FuncProvider{SlotName: RoleAttack,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: "Attack"}, true },
		LineFunc: func(_ *Context, long bool) (string, bool) {
			if long {
				return "kick #761", true
			}
			return "attack #761", true
		}}))
	t.Cleanup(RegisterForTest(castProbe(false)))
	ctx := ctxFor(viewer, room, upright)
	attack, cast := RoleId(viewer.UserId, RoleAttack), RoleId(viewer.UserId, RoleCast)
	require.True(t, Open(ctx, "b00000000", 1, false).Reset, "an id never issued")
	require.True(t, Open(ctx, attack, 1, false).Reset, "Attack opens nothing")
	require.Equal(t, "attack #761", Press(ctx, attack, false).Line)
	require.Equal(t, "attack #761", Press(ctx, attack, true).Line, "a long press on a button without long is a tap")
	require.Equal(t, "cast sparks", Press(ctx, cast, false).Line)
	require.False(t, Press(ctx, cast, true).OK, "a long press that opens a level is opened, never pressed")
	require.False(t, Press(ctx, "m1", false).OK, "movement ids are Resolve's")
	viewer.StartPrompt("mail", "Keshd")
	inPrompt := ctxFor(viewer, room, upright)
	require.Equal(t, StatePrompt, inPrompt.State)
	require.False(t, Press(inPrompt, attack, false).OK, "the prompt state shows no Attack")
	require.True(t, Open(inPrompt, cast, 2, true).Reset)
}

// R10: the server refuses a fourth level itself, whatever a provider builds.
func TestLevels_TheServerRefusesAFourthLevelWhateverTheProviderBuilds(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(FuncProvider{
		SlotName: RoleCast,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: "Cast", Opens: true}, true },
		LevelFunc: func(_ *Context, d Descriptor) (LevelFace, bool) {
			return LevelFace{Items: []Item{{Label: "Deeper", Opens: true, Sub: fmt.Sprint(len(d.Path))}}}, true
		},
	}))
	ctx := ctxFor(viewer, room, upright)
	l := Open(ctx, RoleId(viewer.UserId, RoleCast), 1, false)
	for depth := 2; depth <= MaxDepth; depth++ {
		l = Open(ctx, l.Level.Items[0].Id, depth, false)
		require.False(t, l.Reset, "depth %d", depth)
	}
	require.True(t, Open(ctx, l.Level.Items[0].Id, 4, false).Reset, "a fourth level is refused")
}

// A noted press belongs to the level it was made in: a later level (here a
// non-stay one) is never rebuilt for it.
func TestLevels_AStayNoteDoesNotCarryToTheNextLevel(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(lookProbe(true)))
	t.Cleanup(RegisterForTest(castProbe(false)))
	ctx := ctxFor(viewer, room, upright)
	lv := Open(ctx, RoleId(viewer.UserId, RoleInteract), 1, false).Level
	pressed := Press(ctx.Fresh(), lv.Items[0].Id, false)
	require.True(t, pressed.OK)
	require.True(t, pressed.Stay)
	NoteStay(viewer.UserId)
	require.False(t, Open(ctx, RoleId(viewer.UserId, RoleCast), 2, true).Reset)
	_, ok := RefreshStay(ctx.Fresh())
	require.False(t, ok, "Cast's level was not the noted one, and does not stay")
}

// Several noted presses in one stay level each get a refresh.
func TestLevels_EachNotedStayPressRefreshesOnce(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(lookProbe(true)))
	ctx := ctxFor(viewer, room, upright)
	Open(ctx, RoleId(viewer.UserId, RoleInteract), 5, false)
	NoteStay(viewer.UserId)
	NoteStay(viewer.UserId)
	for i := range 2 {
		res, ok := RefreshStay(ctx.Fresh())
		require.True(t, ok, "refresh %d", i)
		require.Equal(t, 5, res.Level.Seq)
	}
	_, ok := RefreshStay(ctx.Fresh())
	require.False(t, ok)
}

// An item with no object (a spell, a recipe) is checked against the room it
// was built in.
func TestLevels_AnItemWithNoObjectGoesStaleOnARoomChange(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(FuncProvider{
		SlotName: RoleCast,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: "Cast", Opens: true}, true },
		LevelFunc: func(*Context, Descriptor) (LevelFace, bool) {
			return LevelFace{Items: []Item{{Label: "Sparks", Line: "cast sparks"}}}, true
		},
	}))
	ctx := ctxFor(viewer, room, upright)
	spell := Open(ctx, RoleId(viewer.UserId, RoleCast), 1, false).Level.Items[0]
	require.True(t, Press(ctx.Fresh(), spell.Id, false).OK, "premise")
	elsewhere := ctxFor(viewer, rooms.LoadRoom(fixtureNext), upright)
	require.False(t, Press(elsewhere, spell.Id, false).OK, "a room change")
}

// A level opens from a shortcut's content; Back, a deeper Open and a stay
// rebuild are stale once the shortcut shows other content.
func TestLevels_AShortcutsLevelsGoStaleWhenItsContentChanges(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	key := "ward"
	t.Cleanup(RegisterForTest(FuncProvider{
		SlotName: CellShortcut1, KindName: "contextual",
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: "Ward", Opens: true, Key: key}, true },
		LevelFunc: func(_ *Context, d Descriptor) (LevelFace, bool) {
			return LevelFace{Stay: true, Items: []Item{
				{Label: "More", Opens: true, Sub: fmt.Sprint(len(d.Path))},
				{Label: "Act", Line: "cast " + key},
			}}, true
		},
	}))
	open := func() (*Context, OpenResult) {
		key = "ward"
		ctx := ctxFor(viewer, room, sideways)
		id := cellsOf(BuildTop(ctx))[12].Id
		return ctx, Open(ctx, id, 1, false)
	}
	ctx, l1 := open()
	require.False(t, l1.Reset, "premise")
	key = "bless"
	require.True(t, Open(ctx.Fresh(), l1.Level.Items[0].Id, 2, false).Reset, "a deeper Open")
	require.False(t, Press(ctx.Fresh(), l1.Level.Items[1].Id, false).OK, "a leaf Press")

	ctx, l1 = open()
	l2 := Open(ctx, l1.Level.Items[0].Id, 2, false)
	require.False(t, l2.Reset, "premise")
	key = "bless"
	require.True(t, Open(ctx.Fresh(), l2.Level.Back.Id, 3, false).Reset, "Back")

	ctx, _ = open()
	NoteStay(viewer.UserId)
	key = "bless"
	res, ok := RefreshStay(ctx.Fresh())
	require.True(t, ok)
	require.True(t, res.Reset, "a stay rebuild")
}

// R16, guard 6: a level item brought forward as a shortcut names a kind from
// the closed list, any other item names none, and a home is fixed or
// shortcut. A level breaking it panics as it builds, seen or not.
func TestLevels_AShortcutItemNamesAKindFromTheClosedList(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	var items []Item
	t.Cleanup(RegisterForTest(FuncProvider{
		SlotName:  RoleInteract,
		FaceFunc:  func(*Context) (Face, bool) { return Face{Label: "Interact", Opens: true}, true },
		LevelFunc: func(*Context, Descriptor) (LevelFace, bool) { return LevelFace{Items: items}, true },
	}))
	open := func(it Item) OpenResult {
		items = []Item{it}
		ctx := ctxFor(viewer, room, upright)
		return Open(ctx, RoleId(viewer.UserId, RoleInteract), 1, false)
	}
	require.False(t, open(Item{Label: "Hint", Home: HomeShortcut, Kind: "hint", Line: "hint"}).Reset, "D7's Hint item")
	require.False(t, open(Item{Label: "Look", Line: "look"}).Reset, "a fixed item with no kind")
	require.False(t, open(Item{Label: "Look", Home: HomeFixed, Line: "look"}).Reset, "a fixed item with no kind")
	require.PanicsWithError(t, `buttons: interact level item "Attack" is a shortcut and needs a kind from ShortcutKinds, got ""`,
		func() { open(Item{Label: "Attack", Home: HomeShortcut, Line: "attack #100"}) }, "no kind")
	require.Panics(t, func() { open(Item{Label: "Attack", Home: HomeShortcut, Kind: "potion", Line: "attack #100"}) },
		"a kind outside the list")
	require.Panics(t, func() {
		open(Item{Label: "Attack", Home: HomeShortcut, Ref: "#999999", Need: messaging.SightShapes, Line: "attack #999999"})
	}, "an item not seen is checked too")
	require.Panics(t, func() { open(Item{Label: "Look", Kind: "hint", Line: "look"}) }, "a kind on a fixed item")
	require.Panics(t, func() { open(Item{Label: "Look", Home: "pinned", Line: "look"}) }, "a home outside fixed and shortcut")
}

// Plan 3b-0a Task 4: an item's face reaches its Button (and a screen
// reader's folded tap); an item without one sends no "item" key.
func TestLevels_AnItemsFaceReachesItsButtonAndItsFoldedTap(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	face := &ItemFace{Name: "Veilbloom Petal", Type: "object", Subtype: "", Count: 97, Mark: "turned"}
	t.Cleanup(RegisterForTest(FuncProvider{SlotName: RoleInteract,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: "Interact", Opens: true}, true },
		LevelFunc: func(_ *Context, d Descriptor) (LevelFace, bool) {
			if len(d.Path) == 1 && d.Path[0] == "more" {
				return LevelFace{Items: []Item{{Key: "list", Label: "List", Line: "list"}}}, true
			}
			return LevelFace{Items: []Item{
				{Key: "petal", Label: "Petal", Line: "look petal", Item: face, LongSub: "more"},
				{Key: "rest", Label: "Rest", Line: "rest"},
			}}, true
		}}))
	ctx := ctxFor(viewer, room, upright)
	first := Open(ctx, RoleId(viewer.UserId, RoleInteract), 1, false).Level
	petal, rest := itemByKey(t, ctx, first, "petal"), itemByKey(t, ctx, first, "rest")
	require.Equal(t, face, petal.Item)
	require.Nil(t, rest.Item)
	withFace, err := json.Marshal(petal)
	require.NoError(t, err)
	require.Contains(t, string(withFace), `"item":{"name":"Veilbloom Petal","type":"object","subtype":"","count":97,"mark":"turned"}`)
	without, err := json.Marshal(rest)
	require.NoError(t, err)
	require.NotContains(t, string(without), `"item"`)

	ctx.ScreenReader = true
	first = Open(ctx, RoleId(viewer.UserId, RoleInteract), 2, false).Level
	folded := Open(ctx.Fresh(), itemByKey(t, ctx, first, "petal").Id, 3, false).Level
	require.Equal(t, "Petal", folded.Items[0].Label, "premise: the folded tap")
	require.Equal(t, face, folded.Items[0].Item, "the folded tap keeps the face")
}

// #1007: AriaNote is appended after any #N clash number, whether Aria is set
// or defaulted from fullLabels, and survives screen-reader LongSub folding.
func TestLevels_AriaNoteAppendedAfterClashNumber(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(FuncProvider{
		SlotName: RoleInteract,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: "Interact", Opens: true}, true },
		LevelFunc: func(_ *Context, d Descriptor) (LevelFace, bool) {
			if len(d.Path) == 1 && d.Path[0] == "more" {
				return LevelFace{Items: []Item{{Key: "list", Label: "List", Line: "list"}}}, true
			}
			return LevelFace{Items: []Item{
				{Key: "ring1", Label: "Copper Ring", Aria: "Test Bond on your Copper Ring", AriaNote: " (you lack the materials)", Line: "craft bond ring#1"},
				{Key: "ring2", Label: "Copper Ring", Aria: "Test Bond on your Copper Ring", AriaNote: " (you lack the materials)", Line: "craft bond ring#2"},
				{Key: "stone1", Label: "Stone", AriaNote: " (heavy)", Line: "get stone#1"},
				{Key: "stone2", Label: "Stone", AriaNote: " (heavy)", Line: "get stone#2"},
				{Key: "craft", Label: "Craft", Aria: "Craft Iron Sword", AriaNote: " (you lack the materials)", Line: "craft iron sword", LongSub: "more"},
			}}, true
		},
	}))
	ctx := ctxFor(viewer, room, upright)
	lv := Open(ctx, RoleId(viewer.UserId, RoleInteract), 1, false).Level
	require.Equal(t, "Test Bond on your Copper Ring #1 (you lack the materials)", itemByKey(t, ctx, lv, "ring1").Aria)
	require.Equal(t, "Test Bond on your Copper Ring #2 (you lack the materials)", itemByKey(t, ctx, lv, "ring2").Aria)
	require.Equal(t, "Stone #1 (heavy)", itemByKey(t, ctx, lv, "stone1").Aria)
	require.Equal(t, "Stone #2 (heavy)", itemByKey(t, ctx, lv, "stone2").Aria)
	require.Equal(t, "Craft Iron Sword (you lack the materials)", itemByKey(t, ctx, lv, "craft").Aria)

	ctx.ScreenReader = true
	sr := Open(ctx, RoleId(viewer.UserId, RoleInteract), 2, false).Level
	folded := Open(ctx.Fresh(), itemByKey(t, ctx, sr, "craft").Id, 3, false).Level
	require.Equal(t, "Craft Iron Sword (you lack the materials)", folded.Items[0].Aria, "folded tap keeps AriaNote")
}
