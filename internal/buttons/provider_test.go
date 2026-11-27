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
	require.Panics(t, func() { Register(FuncProvider{SlotName: "flee"}) }, "flee is not a slot in 3a-1")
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
