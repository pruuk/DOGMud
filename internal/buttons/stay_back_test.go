package buttons

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// stayMenus registers Interact with the levels of m, keyed by their path;
// a level two steps down stays open, as an item's actions do. A level with
// nothing in it does not build.
func stayMenus(t *testing.T, m map[string][]Item) {
	t.Helper()
	menuFunc(t, func(path string) (LevelFace, bool) {
		items, ok := m[path]
		return LevelFace{Items: items, Stay: strings.Contains(path, `/`)}, ok && len(items) > 0
	})
}

// buttonOf is lv's button labelled label.
func buttonOf(t *testing.T, lv Level, label string) Button {
	t.Helper()
	for _, b := range lv.Items {
		if b.Label == label {
			return b
		}
	}
	t.Fatalf("no %q in %v", label, labelsOf(lv))
	return Button{}
}

// stayOpen opens Interact > path... and notes one press in the last level,
// which must stay; it returns the last level.
func stayOpen(t *testing.T, ctx *Context, path ...string) Level {
	t.Helper()
	lv := openInteract(t, ctx, 1)
	for _, step := range path {
		lv = openOn(t, ctx, buttonOf(t, lv, step).Id)
	}
	require.True(t, lv.Stay, "premise: %s stays open", strings.Join(path, ` > `))
	NoteStay(ctx.User.UserId)
	return lv
}

// Owner 2026-12-21 ("Back one step"): a stay level the press left unbuilt
// comes back as the level above it, with the stay level's seq and parent
// (so the client takes it as the refresh) and that level's own Back.
func TestStayBack_AGoneLevelLandsOnTheOneAbove(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	m := map[string][]Item{``: {act(`look`), pick(`bag`)}, `bag`: {pick(`a`), pick(`b`)},
		`bag/a`: {act(`drop a`)}, `bag/b`: {act(`drop b`)}}
	stayMenus(t, m)
	ctx := ctxFor(viewer, room, upright)
	a := stayOpen(t, ctx, `bag`, `a`)
	delete(m, `bag/a`)
	m[`bag`] = []Item{pick(`b`)}

	res, ok := RefreshStay(ctx.Fresh())
	require.True(t, ok)
	require.False(t, res.Reset, "the level above still builds")
	require.Equal(t, []string{`b`}, labelsOf(res.Level))
	require.Equal(t, a.Seq, res.Level.Seq, "the stay level's seq, so the client takes it")
	require.Equal(t, a.Parent, res.Level.Parent, "and its parent")
	require.NotNil(t, res.Level.Back)
	require.Equal(t, `Back to Interact`, res.Level.Back.Aria)
	require.False(t, res.Level.Stay, "premise: the level above does not stay")
	require.Equal(t, []string{`look`, `bag`}, labelsOf(openOn(t, ctx, res.Level.Back.Id)), "its Back is current")
}

// The level above that does not build either: the top, as before. Any
// second noted press is cleared with the expired level.
func TestStayBack_AGoneLevelWithNothingAboveResets(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	m := map[string][]Item{``: {act(`look`), pick(`bag`)}, `bag`: {pick(`a`)}, `bag/a`: {act(`drop a`)}}
	stayMenus(t, m)
	ctx := ctxFor(viewer, room, upright)
	stayOpen(t, ctx, `bag`, `a`)
	NoteStay(viewer.UserId)
	delete(m, `bag/a`)
	delete(m, `bag`)
	m[``] = []Item{act(`look`)}

	res, ok := RefreshStay(ctx.Fresh())
	require.True(t, ok)
	require.True(t, res.Reset)
	_, ok = RefreshStay(ctx.Fresh())
	require.False(t, ok, "ExpireLevel cleared the dead stay level and its remaining press")
}

// A first level that stays and no longer builds has no level above it: the
// top.
func TestStayBack_AFirstLevelResets(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	items := []Item{act(`quaff`)}
	t.Cleanup(RegisterForTest(FuncProvider{SlotName: RoleInteract,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: `Interact`, Opens: true}, true },
		LevelFunc: func(*Context, Descriptor) (LevelFace, bool) {
			return LevelFace{Items: items, Stay: true}, len(items) > 0
		}}))
	ctx := ctxFor(viewer, room, upright)
	require.True(t, openInteract(t, ctx, 1).Stay, "premise")
	NoteStay(viewer.UserId)
	items = nil
	res, ok := RefreshStay(ctx.Fresh())
	require.True(t, ok)
	require.True(t, res.Reset)
}

// A stay level that still builds is rebuilt in place, as before.
func TestStayBack_ALevelThatStillBuildsIsRebuilt(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	m := map[string][]Item{``: {act(`look`), pick(`bag`)}, `bag`: {pick(`a`), pick(`b`)},
		`bag/a`: {act(`eat a`), act(`drop a`)}}
	stayMenus(t, m)
	ctx := ctxFor(viewer, room, upright)
	a := stayOpen(t, ctx, `bag`, `a`)
	m[`bag/a`] = []Item{act(`drop a`)}

	res, ok := RefreshStay(ctx.Fresh())
	require.True(t, ok)
	require.False(t, res.Reset)
	require.Equal(t, []string{`drop a`}, labelsOf(res.Level))
	require.Equal(t, a.Seq, res.Level.Seq)
	require.True(t, res.Level.Stay)
	require.Equal(t, `Back to bag`, res.Level.Back.Aria)
}

// A level above that was rolled up (a group of one, never shown) is passed
// over as Back passes it: the landing is the level the player saw.
func TestStayBack_ARolledUpLevelIsPassedOver(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	m := map[string][]Item{``: {act(`look`), group(`bag`)}, `bag`: {pick(`a`)}, `bag/a`: {act(`drop a`)}}
	stayMenus(t, m)
	ctx := ctxFor(viewer, room, upright)
	require.Equal(t, []string{`look`, `a`}, labelsOf(openInteract(t, ctx, 1)), "premise: bag rolls up")
	a := stayOpen(t, ctx, `a`)
	require.Equal(t, `Back to Interact`, a.Back.Aria, "premise: Back passes over bag")
	delete(m, `bag/a`)
	m[`bag`] = []Item{pick(`c`)}

	res, ok := RefreshStay(ctx.Fresh())
	require.True(t, ok)
	require.False(t, res.Reset)
	require.Equal(t, []string{`look`, `c`}, labelsOf(res.Level), "Interact, with bag rolled up again")
	require.Nil(t, res.Level.Back, "the first level: Back is the client's own")
}

// A rolled-up level above that becomes empty when its sole child goes is
// still passed over, landing on the visible parent the player came from.
func TestStayBack_AnEmptyRolledUpLevelIsPassedOver(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	m := map[string][]Item{``: {act(`look`), group(`bag`)}, `bag`: {pick(`a`)}, `bag/a`: {act(`drop a`)}}
	stayMenus(t, m)
	ctx := ctxFor(viewer, room, upright)
	require.Equal(t, []string{`look`, `a`}, labelsOf(openInteract(t, ctx, 1)), "premise: bag rolls up")
	a := stayOpen(t, ctx, `a`)
	require.Equal(t, `Back to Interact`, a.Back.Aria, "premise: Back passes over bag")
	delete(m, `bag/a`)
	delete(m, `bag`)
	m[``] = []Item{act(`look`)}

	res, ok := RefreshStay(ctx.Fresh())
	require.True(t, ok)
	require.False(t, res.Reset, "Interact still builds even though rolled-up bag is empty")
	require.Equal(t, []string{`look`}, labelsOf(res.Level))
	require.Nil(t, res.Level.Back, "the first level: Back is the client's own")
}

// The presses still waiting were made in the level that went: none of them
// rebuilds the level above.
func TestStayBack_WaitingPressesDoNotCarryUp(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	m := map[string][]Item{``: {act(`look`), pick(`bag`)}, `bag`: {pick(`a`), pick(`b`)},
		`bag/a`: {act(`drop a`)}, `bag/b`: {act(`drop b`)}}
	stayMenus(t, m)
	ctx := ctxFor(viewer, room, upright)
	stayOpen(t, ctx, `bag`, `a`)
	NoteStay(viewer.UserId)
	delete(m, `bag/a`)
	m[`bag`] = []Item{pick(`b`)}

	res, ok := RefreshStay(ctx.Fresh())
	require.True(t, ok)
	require.False(t, res.Reset, "premise")
	_, ok = RefreshStay(ctx.Fresh())
	require.False(t, ok)
}
