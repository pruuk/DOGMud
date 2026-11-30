package buttons

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/menu"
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

func TestBuildTop_APromptAndATalkShowNothingYet(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(probe(RoleAttack, Face{Label: "Attack"}, "attack #761")))
	_, opened := viewer.OpenMenu(menu.Menu{Heading: "Talk with the guard",
		Entries: []menu.Entry{{Id: "rumours", Label: "Rumours"}}, Leave: "Leave"}, menu.Session{})
	require.True(t, opened)
	top := BuildTop(ctxFor(viewer, room, upright))
	require.Equal(t, StateDialogue, top.State)
	require.Empty(t, top.Top)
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
	}
	for name, flip := range flips {
		changed := Top{State: base.State, Top: append([]Button(nil), base.Top...)}
		flip(&changed.Top[0])
		require.NotEqual(t, before, Signature(changed), "flipping %s", name)
	}
	state := base
	state.State = StateAsleep
	require.NotEqual(t, before, Signature(state), "the state is drawn")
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
