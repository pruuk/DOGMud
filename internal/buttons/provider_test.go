package buttons

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// R16 and guard 6: a role takes no shortcut kind, a shortcut cell takes one
// from the closed list, nothing else is a slot, and a slot has one provider.
func TestRegister_RefusesWhatTheClosedListsDoNotAllow(t *testing.T) {
	require.Panics(t, func() { Register(FuncProvider{SlotName: RoleInteract, KindName: "hint"}) }, "a role takes no kind")
	require.Panics(t, func() { Register(FuncProvider{SlotName: CellShortcut1, KindName: "potion"}) }, "potion is not a shortcut kind")
	require.Panics(t, func() { Register(FuncProvider{SlotName: "dodge"}) }, "dodge is not a slot")
	t.Cleanup(RegisterForTest(FuncProvider{SlotName: RoleMore}))
	require.Panics(t, func() { Register(FuncProvider{SlotName: RoleMore}) }, "one provider per slot")
	_, kept := Providers()[RoleInteract]
	require.False(t, kept, "a refused provider is not kept")
	require.Panics(t, func() { RegisterForTest(FuncProvider{SlotName: CellShortcut2}) }, "the test door checks too")
}

func TestRegisterForTest_RestoresWhatWasThere(t *testing.T) {
	labelled := func(label string) FuncProvider {
		return FuncProvider{SlotName: RoleCast, FaceFunc: func(*Context) (Face, bool) { return Face{Label: label}, true }}
	}
	undoOne := RegisterForTest(labelled("one"))
	undoTwo := RegisterForTest(labelled("two"))
	face, _ := providerFor(RoleCast).Face(nil)
	require.Equal(t, "two", face.Label)
	undoTwo()
	face, _ = providerFor(RoleCast).Face(nil)
	require.Equal(t, "one", face.Label)
	undoOne()
	require.Nil(t, providerFor(RoleCast))
}

func TestFuncProvider_NilFunctionsDoNothing(t *testing.T) {
	var p Provider = FuncProvider{SlotName: RoleTarget}
	_, ok := p.Face(nil)
	require.False(t, ok)
	_, ok = p.Line(nil, false)
	require.False(t, ok)
	_, ok = p.Level(nil, Descriptor{})
	require.False(t, ok)
}

// Review (#779): a descriptor's key names one level. The level a shortcut
// cell opens under one content is not the level it opens under another, and
// a path of one empty step is one level deeper than no path, so neither
// pair shares cell memory or a site.
func TestDescriptorKey_NamesOneLevel(t *testing.T) {
	require.NotEqual(t, Descriptor{Slot: RoleCast}.key(), Descriptor{Slot: RoleCast, Path: []string{""}}.key(),
		"no path and a path of one empty step")
	require.NotEqual(t, Descriptor{Slot: CellShortcut1, Key: "potion:12"}.key(), Descriptor{Slot: CellShortcut1, Key: "potion:13"}.key(),
		"one shortcut cell under two contents")
	require.NotEqual(t, Descriptor{Slot: RoleCast, Path: []string{"a\x1fb"}}.key(), Descriptor{Slot: RoleCast, Path: []string{"a", "b"}}.key(),
		"a step holding the separator")
	require.Equal(t, Descriptor{Slot: RoleCast, Path: []string{"elemental"}, Titles: []string{"Cast"}}.key(),
		Descriptor{Slot: RoleCast, Path: []string{"elemental"}, Titles: []string{"Spells"}}.key(), "a title only names Back, not the level")
}

// K2, K11: Flee is a fixed cell and takes no kind; each move cell takes
// combat-move, each contextual cell contextual, the acting cell cancel, and
// no other kind; row 5's cells still take any kind from ShortcutKinds. Only
// the refused ones go through Register (a valid one would stay registered
// for the whole test binary); a valid one is registered and undone at once.
func TestRegister_TheCombatCellsTakeTheirOwnKinds(t *testing.T) {
	for _, tc := range []struct {
		slot, kind string
		ok         bool
	}{
		{CellFlee, ``, true}, {CellFlee, `combat-move`, false},
		{CellMove1, `combat-move`, true}, {CellMove4, `combat-move`, true},
		{CellMove2, `contextual`, false}, {CellMove3, ``, false},
		{CellContext1, `contextual`, true}, {CellContext3, `contextual`, true},
		{CellContext2, `combat-move`, false}, {CellContext1, `hint`, false},
		{CellActing, `cancel`, true}, {CellActing, `hint`, false}, {CellActing, ``, false},
		{CellStand, `stand`, true}, {CellStand, `cancel`, false}, {CellStand, ``, false},
		{CellActing, `stand`, false}, {CellShortcut1, `stand`, true},
		{CellHint, `hint`, true}, {CellHint, `stand`, false}, {CellHint, ``, false},
		{CellShortcut1, `combat-move`, true}, {CellShortcut2, `cancel`, true},
	} {
		p := FuncProvider{SlotName: tc.slot, KindName: tc.kind}
		if tc.ok {
			require.NotPanics(t, func() { RegisterForTest(p)() }, "%s with %q", tc.slot, tc.kind)
			continue
		}
		require.Panics(t, func() { Register(p) }, "%s with %q", tc.slot, tc.kind)
		require.Panics(t, func() { RegisterForTest(p) }, "%s with %q: the test door checks too", tc.slot, tc.kind)
	}
}
