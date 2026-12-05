package buttons

import (
	"encoding/json"
	"maps"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

func cellsOf(top Top) map[int]Button {
	out := map[int]Button{}
	for _, b := range top.Top {
		out[b.Cell] = b
	}
	return out
}

// probe is a provider for slot that shows face and runs line.
func probe(slot string, face Face, line string) FuncProvider {
	return FuncProvider{SlotName: slot,
		FaceFunc: func(*Context) (Face, bool) { return face, true },
		LineFunc: func(*Context, bool) (string, bool) { return line, line != `` }}
}

// Decision A1: with no provider the free top level is the T and the
// other-exits button, as data on the client's grid.
func TestBuildTop_NoProvidersIsTheMovementSkeleton(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	top := BuildTop(ctxFor(viewer, room, upright))
	require.Equal(t, StateFree, top.State)
	cells := cellsOf(top)
	require.Len(t, cells, 7)
	for cell, want := range map[int]string{0: "m5", 1: "m1", 2: "m6", 6: "m4", 7: "m2", 8: "m3"} {
		require.Equal(t, want, cells[cell].Id, "cell %d", cell)
		require.Equal(t, KindMove, cells[cell].Kind)
		require.Equal(t, HomeFixed, cells[cell].Home)
	}
	require.False(t, cells[1].Dim, "north is an exit here")
	require.Equal(t, "Go north", cells[1].Aria)
	require.True(t, cells[7].Dim, "no exit south")
	require.Equal(t, "No way south", cells[7].Aria)
	require.True(t, cells[6].Dim, "an unfound secret west is no way west")
	other := cells[3]
	require.Equal(t, KindOtherExits, other.Kind)
	require.Regexp(t, issuedIdShape, other.Id)
	require.Equal(t, RoleId(viewer.UserId, CellOtherExits), other.Id, "decision A19")
	require.True(t, other.Dim, "the only other exit is an unfound secret trapdoor")
	require.Equal(t, "No other exits", other.Aria)
	viewer.Character.LearnSecretExit(fixtureRoom, "trapdoor")
	require.False(t, cellsOf(BuildTop(ctxFor(viewer, room, upright)))[3].Dim, "found, it lights the other-exits button")
}

// In the dark every T button stays live: the dark offers the fixed ids.
func TestBuildTop_TheDarkKeepsTheTLive(t *testing.T) {
	viewer, room := deckFixture(t, 0)
	require.Equal(t, messaging.SightNone, messaging.ParticipantSight(viewer.Character, room), "premise")
	cells := cellsOf(BuildTop(ctxFor(viewer, room, upright)))
	for _, c := range []int{0, 1, 2, 6, 7, 8} {
		require.False(t, cells[c].Dim, "cell %d", c)
	}
	require.True(t, cells[3].Dim, "the dark lists no other exit")
}

// D25 and A1: a fight keeps the roles and drops the T; sleep keeps the T and
// drops the other-exits button; a prompt and a talk show nothing yet.
func TestBuildTop_EachStateShowsItsCells(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(probe(RoleAttack, Face{Label: "Attack"}, "attack #761")))
	t.Cleanup(RegisterForTest(lookProbe(false)))

	putToSleep(t, viewer)
	top := BuildTop(ctxFor(viewer, room, upright))
	require.Equal(t, StateAsleep, top.State)
	cells := cellsOf(top)
	require.Contains(t, cells, 1, "the T stays while asleep")
	require.NotContains(t, cells, 3, "the other-exits cell is Wake's (D26)")
	require.Contains(t, cells, 9, "the roles stay")
	require.NotContains(t, cells, 5, "Interact's cell is empty asleep (R22)")

	fighter := users.GetByUserId(fixtureOther)
	startFight(t, fighter)
	top = BuildTop(ctxFor(fighter, room, upright))
	require.Equal(t, StateCombat, top.State)
	require.Len(t, top.Top, 2, "Attack and Interact: the T and other exits give way")
	fight := cellsOf(top)
	require.Contains(t, fight, 9, "Attack")
	require.Contains(t, fight, 5, "Interact stays in a fight (D24)")
}

// The sideways phone (R19): the same buttons, rows of three, row 5's
// shortcut cells; a reserved cell is never used.
func TestBuildTop_TheSidewaysPhone(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(probe(RoleMore, Face{Label: "More", Opens: true}, "")))
	cells := cellsOf(BuildTop(ctxFor(viewer, room, sideways)))
	for cell, want := range map[int]string{0: "m5", 1: "m1", 2: "m6", 3: "m4", 4: "m2", 5: "m3"} {
		require.Equal(t, want, cells[cell].Id, "cell %d", cell)
	}
	require.Equal(t, KindOtherExits, cells[6].Kind)
	require.Equal(t, RoleId(viewer.UserId, RoleMore), cells[11].Id)
	require.NotContains(t, cells, 14, "Menu is the client's")
	kept := upright
	kept.Reserved = []int{3}
	require.NotContains(t, cellsOf(BuildTop(ctxFor(viewer, room, kept))), 3, "a reserved cell stays empty")
}

// No deck, a hidden deck or a shape the layouts do not know: nothing.
func TestBuildTop_NoKnownDeckSendsNothing(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	for _, d := range []connections.DeckReport{{}, {Reported: true, Rows: 2, Cols: 6}, {Reported: true, Rows: 3, Cols: 4, Touch: true}} {
		require.Empty(t, BuildTop(ctxFor(viewer, room, d)).Top, "%+v", d)
	}
	require.Empty(t, BuildTop(ctxFor(viewer, nil, upright)).Top)
}

// A role keeps its id across builds; its button takes its face.
func TestBuildTop_ARoleShowsItsFaceUnderItsSessionId(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(probe(RoleInteract, Face{Label: "Interact", Opens: true, LongOpens: true}, "")))
	a := cellsOf(BuildTop(ctxFor(viewer, room, upright)))[5]
	b := cellsOf(BuildTop(ctxFor(viewer, room, upright)))[5]
	require.Equal(t, a.Id, b.Id)
	require.Equal(t, RoleId(viewer.UserId, RoleInteract), a.Id)
	require.Equal(t, Button{Id: a.Id, Cell: 5, Label: "Interact", Aria: "Interact", Kind: KindCommand, Home: HomeFixed,
		Long: true, Opens: true, LongOpens: true}, a, "a long level implies the long mark")
}

// Section 6: a shortcut cell's id changes with its content and the
// signature with it; the upright deck has no shortcut cell (A8).
func TestBuildTop_AShortcutsIdFollowsItsContent(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	key := "hint"
	t.Cleanup(RegisterForTest(FuncProvider{SlotName: CellShortcut1, KindName: "hint",
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: "Hint", Key: key}, true }}))
	first := BuildTop(ctxFor(viewer, room, sideways))
	hint := cellsOf(first)[12]
	require.Equal(t, HomeShortcut, hint.Home)
	require.Equal(t, Signature(first), Signature(BuildTop(ctxFor(viewer, room, sideways))), "nothing changed, nothing to send")
	key = "hint again"
	second := BuildTop(ctxFor(viewer, room, sideways))
	require.NotEqual(t, hint.Id, cellsOf(second)[12].Id, "new content, new id")
	require.NotEqual(t, Signature(first), Signature(second), "the label is the same; the id carries the change (A3)")
	require.Equal(t, entryNone, lookup(viewer.UserId, hint.Id).kind, "the old id is stale")
	BuildTop(ctxFor(viewer, room, upright))
	require.Equal(t, entryNone, lookup(viewer.UserId, cellsOf(second)[12].Id).kind, "no cell upright: the id is dropped")
}

// The signature changes with any field the client draws.
func TestSignature_ChangesWithWhatTheClientDraws(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(FuncProvider{SlotName: RoleAttack,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: "Attack"}, true }}))
	base := BuildTop(ctxFor(viewer, room, upright))
	require.NotEmpty(t, base.Top, "premise")
	before := Signature(base)
	flips := map[string]func(b *Button){
		"Id":        func(b *Button) { b.Id += "x" },
		"Cell":      func(b *Button) { b.Cell++ },
		"Label":     func(b *Button) { b.Label += "x" },
		"Aria":      func(b *Button) { b.Aria += "x" },
		"Icon":      func(b *Button) { b.Icon += "x" },
		"Kind":      func(b *Button) { b.Kind += "x" },
		"Home":      func(b *Button) { b.Home += "x" },
		"Dim":       func(b *Button) { b.Dim = !b.Dim },
		"Long":      func(b *Button) { b.Long = !b.Long },
		"Opens":     func(b *Button) { b.Opens = !b.Opens },
		"LongOpens": func(b *Button) { b.LongOpens = !b.LongOpens },
		"Pin":       func(b *Button) { b.Pin = !b.Pin },
		"Plain":     func(b *Button) { b.Plain = !b.Plain },
		"Health":    func(b *Button) { b.Health++ },
		"Flee":      func(b *Button) { b.Flee = !b.Flee },
		"Warn":      func(b *Button) { b.Warn += "x" },
	}
	for name, flip := range flips {
		changed := Top{State: base.State, Top: append([]Button(nil), base.Top...)}
		flip(&changed.Top[0])
		require.NotEqual(t, before, Signature(changed), "flipping %s", name)
	}
	state := base
	state.State = StateAsleep
	require.NotEqual(t, before, Signature(state), "the state is drawn")
	noted := base
	noted.Note = "Type your answer"
	require.NotEqual(t, before, Signature(noted), "the note is drawn")
	sided := base
	sided.Side = []Button{{Id: "x", Label: "Bash"}}
	require.NotEqual(t, before, Signature(sided), "Side is drawn, on the Health tab (plan 3c O3)")
	reset := BuildTop(ctxFor(viewer, room, upright))
	sig := Signature(reset)
	reset.Reset = true
	require.Equal(t, sig, Signature(reset), "reset is not content")
}

// Provider text may hold any character: two buttons whose fields only differ
// in where a separator sits must not share a signature.
func TestSignature_FieldBoundariesAreUnambiguous(t *testing.T) {
	a := Top{State: StateFree, Top: []Button{{Id: "b1", Label: "a|b", Aria: "c"}}}
	b := Top{State: StateFree, Top: []Button{{Id: "b1", Label: "a", Aria: "b|c"}}}
	require.NotEqual(t, Signature(a), Signature(b), "label a|b, aria c")
	c := Top{State: StateFree, Top: []Button{{Id: "b1", Label: "a\nb1"}, {Id: "z"}}}
	d := Top{State: StateFree, Top: []Button{{Id: "b1", Label: "a"}, {Id: "b1"}, {Id: "z"}}}
	require.NotEqual(t, Signature(c), Signature(d), "a newline in a label")
}

// kindProbe is a shortcut provider for slot, of kind, that shows label
// (its content key too) and runs line.
func kindProbe(slot, kind, label, line string) FuncProvider {
	return FuncProvider{SlotName: slot, KindName: kind,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: label, Key: label}, true },
		LineFunc: func(*Context, bool) (string, bool) { return line, line != `` }}
}

// combatProbes fills every combat cell and both row 5 cells with a probe
// labelled with its cell's name.
func combatProbes(t *testing.T) {
	t.Helper()
	t.Cleanup(RegisterForTest(probe(CellFlee, Face{Label: CellFlee, Key: "flee"}, "flee")))
	for _, c := range []string{CellMove1, CellMove2, CellMove3, CellMove4} {
		t.Cleanup(RegisterForTest(kindProbe(c, `combat-move`, c, "bash")))
	}
	for _, c := range []string{CellContext1, CellContext2, CellContext3} {
		t.Cleanup(RegisterForTest(kindProbe(c, `contextual`, c, "taunt")))
	}
	t.Cleanup(RegisterForTest(kindProbe(CellShortcut1, `hint`, CellShortcut1, "hint")))
	t.Cleanup(RegisterForTest(kindProbe(CellShortcut2, `dropped-condition`, CellShortcut2, "cast ward")))
}

// cellsByLabel is each button of top's cell, by its label.
func cellsByLabel(top Top) map[string]int {
	out := map[string]int{}
	for _, b := range top.Top {
		out[b.Label] = b.Cell
	}
	return out
}

// K1, K2, S45: in a fight the top is the approved mockup's, cell for cell,
// on both grids: Flee, the four moves, the contextual slots, the roles and
// sideways shortcut-2; the T, the other-exits cell and shortcut-1 give way.
// Flee carries a session id like a role; a move is a shortcut whose id is
// its content's.
func TestBuildTop_TheCombatCellsTakeTheMockupsCells(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	combatProbes(t)
	t.Cleanup(RegisterForTest(probe(RoleAttack, Face{Label: "Attack"}, "attack #761")))
	startFight(t, viewer)
	for name, deck := range map[string]connections.DeckReport{"upright": upright, "sideways": sideways} {
		t.Run(name, func(t *testing.T) {
			want := map[string]int{"Attack": 9}
			maps.Copy(want, combatPlaces[name])
			if name == "sideways" {
				want[CellShortcut2] = 13
			}
			top := BuildTop(ctxFor(viewer, room, deck))
			require.Equal(t, StateCombat, top.State)
			require.Equal(t, want, cellsByLabel(top), "only the combat cells, the roles and shortcut-2")
			cells := cellsOf(top)
			require.Equal(t, ShortcutId(viewer.UserId, CellFlee, "flee"), cells[0].Id, "Flee's id is keyed by its face (O15)")
			require.Equal(t, cells[0].Id, cellsOf(BuildTop(ctxFor(viewer, room, deck)))[0].Id, "the same face keeps its id")
			require.Equal(t, HomeFixed, cells[0].Home)
			require.Equal(t, ShortcutId(viewer.UserId, CellMove1, CellMove1), cells[1].Id, "a move's id is its content's (K2)")
			require.Equal(t, HomeShortcut, cells[1].Home)
			require.True(t, cells[1].Plain, "a special attack is drawn plain (O6, K21)")
			require.False(t, cells[0].Plain, "Flee is a fixed cell")
			for _, b := range top.Top {
				require.Equal(t, b.Id == cells[0].Id, b.Flee, "only Flee is marked Flee (the Map tab finds it by the mark, K17)")
			}
			require.False(t, cells[combatPlaces[name][CellContext1]].Plain, "a contextual slot keeps its dotted edge")
			require.Nil(t, BuildTop(ctxFor(viewer, room, deck)).Side, "in a fight the moves are on the grid (K29)")
			require.Equal(t, PressResult{Line: "bash", OK: true}, Press(ctxFor(viewer, room, deck), cells[1].Id, false))
		})
	}
}

// K1: out of a fight no combat cell shows, free or asleep; shortcut-1
// shows in both, and the other-exits button when free.
func TestBuildTop_TheCombatCellsShowOnlyInAFight(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	combatProbes(t)
	free := BuildTop(ctxFor(viewer, room, sideways))
	require.Equal(t, KindOtherExits, cellsOf(free)[6].Kind)
	labels := cellsByLabel(free)
	require.Equal(t, 12, labels[CellShortcut1])
	for _, c := range combatCells {
		require.NotContains(t, labels, c, "%s while free", c)
	}
	putToSleep(t, viewer)
	asleep := cellsByLabel(BuildTop(ctxFor(viewer, room, sideways)))
	require.Equal(t, 12, asleep[CellShortcut1])
	for _, c := range combatCells {
		require.NotContains(t, asleep, c, "%s while asleep", c)
	}
}

// K11's cell: Cancel's acting cell shares the other-exits cell's place in
// the free state. While its provider shows a face the other-exits button
// yields the cell; once it shows none the other-exits button is back with
// its session id. Both grids.
func TestBuildTop_TheActingCellTakesTheOtherExitsPlaceWhileItShows(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	showing := true
	t.Cleanup(RegisterForTest(FuncProvider{SlotName: CellActing, KindName: `cancel`,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: "Cancel", Key: "cancel"}, showing },
		LineFunc: func(*Context, bool) (string, bool) { return "cancel", true }}))
	for name, tc := range map[string]struct {
		deck connections.DeckReport
		cell int
	}{"upright": {upright, 3}, "sideways": {sideways, 6}} {
		t.Run(name, func(t *testing.T) {
			showing = true
			top := BuildTop(ctxFor(viewer, room, tc.deck))
			acting := cellsOf(top)[tc.cell]
			require.Equal(t, "Cancel", acting.Label)
			require.Equal(t, HomeShortcut, acting.Home)
			require.Equal(t, ShortcutId(viewer.UserId, CellActing, "cancel"), acting.Id)
			for _, b := range top.Top {
				require.NotEqual(t, KindOtherExits, b.Kind, "the other-exits button yields its cell")
			}
			require.Equal(t, PressResult{Line: "cancel", OK: true}, Press(ctxFor(viewer, room, tc.deck), acting.Id, false))

			showing = false
			back := cellsOf(BuildTop(ctxFor(viewer, room, tc.deck)))[tc.cell]
			require.Equal(t, KindOtherExits, back.Kind, "no face: the other-exits button is back")
			require.Equal(t, RoleId(viewer.UserId, CellOtherExits), back.Id)
		})
	}
}

// Plan 3e M9: Stand's cell outranks Cancel's acting cell for the
// other-exits place. While both show a face, Stand holds the cell and the
// acting cell's provider is not asked; once Stand shows none, Cancel is
// back; with neither, the other-exits button. Both grids.
func TestBuildTop_StandOutranksTheActingCell(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	standing, actingAsked := true, 0
	t.Cleanup(RegisterForTest(FuncProvider{SlotName: CellStand, KindName: `stand`,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: "Stand", Key: "stand", Warn: "position"}, standing },
		LineFunc: func(*Context, bool) (string, bool) { return "stand", true }}))
	t.Cleanup(RegisterForTest(FuncProvider{SlotName: CellActing, KindName: `cancel`,
		FaceFunc: func(*Context) (Face, bool) { actingAsked++; return Face{Label: "Cancel", Key: "cancel"}, true },
		LineFunc: func(*Context, bool) (string, bool) { return "cancel", true }}))
	for name, tc := range map[string]struct {
		deck connections.DeckReport
		cell int
	}{"upright": {upright, 3}, "sideways": {sideways, 6}} {
		t.Run(name, func(t *testing.T) {
			standing, actingAsked = true, 0
			top := BuildTop(ctxFor(viewer, room, tc.deck))
			cell := cellsOf(top)[tc.cell]
			require.Equal(t, "Stand", cell.Label)
			require.Equal(t, "position", cell.Warn)
			require.Equal(t, ShortcutId(viewer.UserId, CellStand, "stand"), cell.Id)
			require.Zero(t, actingAsked, "Stand shows: the acting cell is not asked")
			n := 0
			for _, b := range top.Top {
				require.NotEqual(t, KindOtherExits, b.Kind, "the other-exits button yields its cell")
				if b.Cell == tc.cell {
					n++
				}
			}
			require.Equal(t, 1, n, "one button in the cell")
			require.Equal(t, PressResult{Line: "stand", OK: true}, Press(ctxFor(viewer, room, tc.deck), cell.Id, false))

			standing = false
			back := cellsOf(BuildTop(ctxFor(viewer, room, tc.deck)))[tc.cell]
			require.Equal(t, "Cancel", back.Label, "Stand shows none: Cancel is back")
			require.False(t, Press(ctxFor(viewer, room, tc.deck), cell.Id, false).OK, "the old Stand is stale")
		})
	}
}

// K11: HasOtherExits is the other-exits button's own reading of the room
// (deckWays), which Cancel's acting provider (Task 7) reads. The fixture's
// one known exit is north, a T exit; the unfound secret west exit and
// trapdoor are not known; a portal is another exit.
func TestHasOtherExits_ReadsWhatTheOtherExitsButtonReads(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	require.False(t, HasOtherExits(ctxFor(viewer, room, upright)))
	require.True(t, cellsOf(BuildTop(ctxFor(viewer, room, upright)))[3].Dim, "premise: the other-exits button agrees")
	room.Exits["portal"] = exit.RoomExit{RoomId: fixtureNext}
	t.Cleanup(func() { delete(room.Exits, "portal") })
	require.True(t, HasOtherExits(ctxFor(viewer, room, upright)))
	require.False(t, cellsOf(BuildTop(ctxFor(viewer, room, upright)))[3].Dim, "and lights with it")
}

// topButton is the button in top labelled label.
func topButton(t *testing.T, top Top, label string) Button {
	t.Helper()
	for _, b := range top.Top {
		if b.Label == label {
			return b
		}
	}
	t.Fatalf("no %q at the top", label)
	return Button{}
}

// Plan 3e E8, Q2: a face's Warn reaches its Button and the wire as "warn";
// a face without one sends no warn key at all.
func TestTop_AFacesWarnReachesTheWire(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(probe(RoleCast, Face{Label: "Cast", Warn: "position"}, "cast sparks")))
	t.Cleanup(RegisterForTest(probe(RoleAttack, Face{Label: "Attack"}, "attack")))
	top := BuildTop(ctxFor(viewer, room, upright))

	cast := topButton(t, top, "Cast")
	require.Equal(t, "position", cast.Warn)
	raw, err := json.Marshal(cast)
	require.NoError(t, err)
	require.Contains(t, string(raw), `"warn":"position"`)

	raw, err = json.Marshal(topButton(t, top, "Attack"))
	require.NoError(t, err)
	require.NotContains(t, string(raw), `"warn"`, "omitted when empty")
}
