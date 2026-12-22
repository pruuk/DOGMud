package buttons

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/stretchr/testify/require"
)

func wideDeck(cols int, reserved ...int) connections.DeckReport {
	if reserved == nil {
		reserved = []int{}
	}
	return connections.DeckReport{Reported: true, Rows: 2, Cols: cols, Reserved: reserved, Touch: true}
}

func TestWide_TwoItemGroupFlattensOnlyOnWideDeck(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	menus(t, map[string][]Item{
		``:        {act(`look`), group(`stealth`), group(`triple`), group(`nested`)},
		`stealth`: {act(`sneak`), act(`hood`)},
		`triple`:  {act(`a`), act(`b`), act(`c`)},
		`nested`:  {act(`x`), group(`inner`)},
		`nested/inner`: {
			act(`i1`), act(`i2`), act(`i3`),
		},
	})

	// Phone upright: 2-item group stays grouped.
	lvPhone := openInteract(t, ctxFor(viewer, room, upright), 1)
	require.Equal(t, []string{`look`, `stealth`, `triple`, `nested`}, labelsOf(lvPhone))

	// Phone sideways: 2-item group stays grouped.
	ExpireLevel(viewer.UserId)
	lvSide := openInteract(t, ctxFor(viewer, room, sideways), 2)
	require.Equal(t, []string{`look`, `stealth`, `triple`, `nested`}, labelsOf(lvSide))

	// Wide deck: 2-item non-Group group flattens in place; 3-item and nested-Group stay grouped.
	ExpireLevel(viewer.UserId)
	ctxWide := ctxFor(viewer, room, wideDeck(10))
	lvWide := openInteract(t, ctxWide, 3)
	require.Equal(t, []string{`look`, `sneak`, `hood`, `triple`, `nested`}, labelsOf(lvWide))
	require.False(t, lvWide.Items[1].Opens)
	require.False(t, lvWide.Items[2].Opens)
	require.Equal(t, `sneak`, Press(ctxWide.Fresh(), lvWide.Items[1].Id, false).Line)
	require.Equal(t, `hood`, Press(ctxWide.Fresh(), lvWide.Items[2].Id, false).Line)
}

func TestWide_FlattenedTwoItemChildrenKeepDistinctCellKeys(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	// First build: look, stealth (flattens to sneak, hood), rest.
	showLook := true
	menuFunc(t, func(path string) (LevelFace, bool) {
		switch path {
		case ``:
			items := []Item{}
			if showLook {
				items = append(items, act(`look`))
			}
			items = append(items, group(`stealth`), act(`rest`))
			return LevelFace{Items: items}, true
		case `stealth`:
			return LevelFace{Items: []Item{act(`sneak`), act(`hood`)}}, true
		}
		return LevelFace{}, false
	})

	ctx := ctxFor(viewer, room, wideDeck(10))
	lv1 := openInteract(t, ctx, 1)
	require.Equal(t, []string{`look`, `sneak`, `hood`, `rest`}, labelsOf(lv1))
	sneakCell := lv1.Items[1].Cell
	hoodCell := lv1.Items[2].Cell
	require.NotEqual(t, sneakCell, hoodCell)

	// Rebuild with look gone: both sneak and hood must keep their own memoized cells.
	showLook = false
	lv2 := openInteract(t, ctx, 2)
	byLabel := map[string]int{}
	for _, b := range lv2.Items {
		byLabel[b.Label] = b.Cell
	}
	require.Equal(t, sneakCell, byLabel[`sneak`])
	require.Equal(t, hoodCell, byLabel[`hood`])
}

func TestWide_TwoItemFlatteningRespectsMaxDepth(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	// depth 1 = Interact root; depth 2 = sub; depth 3 = g (Group with 2 openers whose sub-levels would be depth 4 > MaxDepth).
	menus(t, map[string][]Item{
		``:         {pick(`sub`)},
		`sub`:      {act(`stay`), group(`g`)},
		`sub/g`:    {pick(`p1`), pick(`p2`)},
		`sub/g/p1`: {act(`x`)},
		`sub/g/p2`: {act(`y`)},
	})
	ctx := ctxFor(viewer, room, wideDeck(10))
	root := openInteract(t, ctx, 1)
	sub := openOn(t, ctx, root.Items[0].Id)
	// At depth 2, g is at depth 2 and its children p1, p2 open depth 4 (cameFrom(sub, p1).depth() == 3 >= MaxDepth),
	// so g must NOT flatten.
	require.Equal(t, []string{`stay`, `g`}, labelsOf(sub))
}

func TestWide_BackOfRespectsTopDepthAndTwoItemPassedAncestors(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	recoverItems := []Item{pick(`eat`), pick(`quaff`)}
	menuFunc(t, func(path string) (LevelFace, bool) {
		switch path {
		case ``:
			return LevelFace{Items: []Item{group(`recover`)}}, true
		case `recover`:
			return LevelFace{Items: recoverItems}, true
		case `recover/quaff`:
			return LevelFace{Items: []Item{act(`tea`)}}, true
		}
		return LevelFace{}, false
	})

	ctx := ctxFor(viewer, room, wideDeck(10))

	// TopDepth == 1 at path [recover]: no Back (client's own Back to Top).
	d1 := Descriptor{Slot: RoleInteract, Path: []string{`recover`}, Titles: []string{`Interact`, `recover`}, TopDepth: 1}
	_, ok := backOf(ctx, d1)
	require.False(t, ok)

	// TopDepth == 1 at path [recover, quaff] (not passed): Back goes to [recover].
	d1Child := d1.child(`quaff`, `quaff`, false)
	require.Equal(t, 1, d1Child.TopDepth)
	up, ok := backOf(ctx, d1Child)
	require.True(t, ok)
	require.Equal(t, []string{`recover`}, up.Path)
	require.Equal(t, 1, up.TopDepth)

	// TopDepth == 2 at path [recover, quaff]: no Back even if recover grows to 3 items.
	d2 := Descriptor{Slot: RoleInteract, Path: []string{`recover`, `quaff`}, Titles: []string{`Interact`, `recover`, `quaff`}, TopDepth: 2}
	_, ok = backOf(ctx, d2)
	require.False(t, ok)
	recoverItems = []Item{pick(`eat`), pick(`quaff`), act(`rest`)}
	_, ok = backOf(ctx, d2)
	require.False(t, ok)

	// Wide deck passed 2-item ancestor (TopDepth == 0): when recover has 2 items, backOf passes over it to root.
	recoverItems = []Item{pick(`eat`), pick(`quaff`)}
	dPassed := Descriptor{
		Slot:   RoleInteract,
		Path:   []string{`recover`, `quaff`},
		Titles: []string{`Interact`, `recover`, `quaff`},
		passed: []bool{false, true},
	}
	up, ok = backOf(ctx, dPassed)
	require.True(t, ok)
	require.Empty(t, up.Path, "2-item passed ancestor is skipped on GridWide")

	// When recover grows to 3 items, backOf stops at [recover].
	recoverItems = []Item{pick(`eat`), pick(`quaff`), act(`rest`)}
	up, ok = backOf(ctx, dPassed)
	require.True(t, ok)
	require.Equal(t, []string{`recover`}, up.Path)
}

func TestWide_RefreshStayResetsToTopAtTopDepth(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	hasTea := true
	menuFunc(t, func(path string) (LevelFace, bool) {
		switch path {
		case ``:
			return LevelFace{Items: []Item{group(`recover`)}}, true
		case `recover`:
			return LevelFace{Items: []Item{pick(`eat`), pick(`quaff`)}}, true
		case `recover/quaff`:
			if !hasTea {
				return LevelFace{}, false
			}
			return LevelFace{Items: []Item{act(`tea`)}, Stay: true}, true
		}
		return LevelFace{}, false
	})

	ctx := ctxFor(viewer, room, wideDeck(10))

	// Depth-2 stay level with TopDepth == 2: when it empties, RefreshStay resets to Top (does not land in [recover]).
	d2 := Descriptor{
		Slot:     RoleInteract,
		Path:     []string{`recover`, `quaff`},
		Titles:   []string{`Interact`, `recover`, `quaff`},
		TopDepth: 2,
	}
	res := buildLevel(ctx, d2, 1, `p1`)
	require.False(t, res.Reset)
	require.Nil(t, res.Level.Back)

	NoteStay(viewer.UserId)
	hasTea = false
	ref, ok := RefreshStay(ctx.Fresh())
	require.True(t, ok)
	require.True(t, ref.Reset, "emptied TopDepth==2 stay level must Reset to Top")

	// Depth-1 stay level with TopDepth == 1: when it empties, RefreshStay resets to Top.
	hasChar := true
	menuFunc(t, func(path string) (LevelFace, bool) {
		switch path {
		case ``:
			return LevelFace{Items: []Item{group(`character`)}}, true
		case `character`:
			if !hasChar {
				return LevelFace{}, false
			}
			return LevelFace{Items: []Item{act(`score`)}, Stay: true}, true
		}
		return LevelFace{}, false
	})
	d1 := Descriptor{
		Slot:     RoleInteract,
		Path:     []string{`character`},
		Titles:   []string{`Interact`, `character`},
		TopDepth: 1,
	}
	res = buildLevel(ctx.Fresh(), d1, 2, `p2`)
	require.False(t, res.Reset)
	require.Nil(t, res.Level.Back)

	NoteStay(viewer.UserId)
	hasChar = false
	ref, ok = RefreshStay(ctx.Fresh())
	require.True(t, ok)
	require.True(t, ref.Reset, "emptied TopDepth==1 stay level must Reset to Top")
}
