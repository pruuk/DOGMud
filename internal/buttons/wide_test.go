package buttons

import (
	"strings"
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

// moreMenus registers RoleMore with the levels of m (keyed by path).
func moreMenus(t *testing.T, build func(ctx *Context, path string) (LevelFace, bool)) {
	t.Helper()
	t.Cleanup(RegisterForTest(FuncProvider{
		SlotName:  RoleMore,
		FaceFunc:  func(*Context) (Face, bool) { return Face{Label: `More`, Opens: true}, true },
		LevelFunc: func(ctx *Context, d Descriptor) (LevelFace, bool) { return build(ctx, strings.Join(d.Path, `/`)) },
	}))
}

func topByCell(top Top) map[int]Button {
	out := map[int]Button{}
	for _, b := range top.Top {
		out[b.Cell] = b
	}
	return out
}

func findTopLabel(top Top, label string) (Button, bool) {
	for _, b := range top.Top {
		if b.Label == label {
			return b, true
		}
	}
	return Button{}, false
}

func TestWide_ExtraCellsRowMajorAndReserved(t *testing.T) {
	require.Nil(t, extraCells(upright))
	require.Nil(t, extraCells(sideways))
	// 8x2: row 0 cols 6,7 -> 6,7; row 1 cols 6,7 -> 14,15
	require.Equal(t, []int{6, 7, 14, 15}, extraCells(wideDeck(8)))
	// Reserved cells (e.g. Menu at bottom-right cell 15, plus 6) are skipped.
	require.Equal(t, []int{7, 14}, extraCells(wideDeck(8, 6, 15)))
}

func TestWide_PromotionOrderUnlistedFallbackAndMoreBlank(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	moreMenus(t, func(_ *Context, path string) (LevelFace, bool) {
		switch path {
		case ``:
			// Intentionally out of R8 order plus an unlisted item "custom" and Hint.
			return LevelFace{Items: []Item{
				{Key: GroupHelp, Label: `Help`, Line: `help`, LongSub: GroupHelp},
				{Key: `custom`, Label: `Custom`, Line: `custom`},
				{Key: GroupHint, Label: `Hint`, Line: `hint`},
				group(GroupStealth),
				group(GroupCharacter),
				group(GroupRecover),
			}}, true
		case GroupCharacter:
			return LevelFace{Items: []Item{act(`status`), act(`skills`), act(`bounties`)}}, true
		case GroupRecover:
			return LevelFace{Items: []Item{act(`rest`), act(`sleep`), act(`eat`)}}, true
		case GroupStealth:
			return LevelFace{Items: []Item{act(`sneak`), act(`hood`), act(`shadow`)}}, true
		case GroupHelp:
			return LevelFace{Items: []Item{act(`basics`)}}, true
		}
		return LevelFace{}, false
	})

	// 10x2 has 8 extra cells: row 0 = 6,7,8,9; row 1 = 16,17,18,19.
	// 6 items total: Character, Recover, Stealth, Help, Custom (unlisted before Hint), Hint.
	// All fit -> More at (1, 5) = cell 15 must be blank!
	ctx := ctxFor(viewer, room, wideDeck(10))
	top := BuildTop(ctx)
	byCell := topByCell(top)
	require.Equal(t, GroupCharacter, byCell[6].Label)
	require.Equal(t, GroupRecover, byCell[7].Label)
	require.Equal(t, GroupStealth, byCell[8].Label)
	require.Equal(t, `Help`, byCell[9].Label)
	require.Equal(t, `Custom`, byCell[16].Label)
	require.Equal(t, `Hint`, byCell[17].Label)
	_, hasMore := byCell[15] // (1, 5) on 10-col deck
	require.False(t, hasMore, "More must be omitted when all items fit")

	// Help tap runs `help`; Help long-press opens Help level with Back == nil.
	helpBtn := byCell[9]
	require.True(t, helpBtn.Long)
	require.True(t, helpBtn.LongOpens)
	require.False(t, helpBtn.Opens)
	pr := Press(ctx.Fresh(), helpBtn.Id, false)
	require.True(t, pr.OK)
	require.Equal(t, `help`, pr.Line)
	openHelp := Open(ctx.Fresh(), helpBtn.Id, 1, true)
	require.False(t, openHelp.Reset)
	require.Nil(t, openHelp.Level.Back)
	require.Equal(t, []string{`basics`}, labelsOf(openHelp.Level))

	// 7x2 has 2 extra cells: row 0 = 6, row 1 = 13.
	// Only Character (6) and Recover (13) fit; More at (1, 5) = cell 12 stays and holds only remaining items.
	ctx7 := ctxFor(viewer, room, wideDeck(7))
	top7 := BuildTop(ctx7)
	byCell7 := topByCell(top7)
	require.Equal(t, GroupCharacter, byCell7[6].Label)
	require.Equal(t, GroupRecover, byCell7[13].Label)
	moreBtn, hasMore7 := byCell7[12]
	require.True(t, hasMore7, "More must remain when items overflow")
	moreLv := Open(ctx7.Fresh(), moreBtn.Id, 2, false)
	require.False(t, moreLv.Reset)
	// Disjoint: Character and Recover are NOT in More; Stealth, Custom, Hint, Help remain.
	moreLabels := labelsOf(moreLv.Level)
	require.NotContains(t, moreLabels, GroupCharacter)
	require.NotContains(t, moreLabels, GroupRecover)
	require.Contains(t, moreLabels, GroupStealth)
	require.Contains(t, moreLabels, `Custom`)
	require.Contains(t, moreLabels, `Hint`)
	require.Contains(t, moreLabels, `Help`)
}

func TestWide_TopDeckOneItemRollUpAndTwoItemSplitAndFallback(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	stealthItems := []Item{act(`sneak`)}
	moreMenus(t, func(_ *Context, path string) (LevelFace, bool) {
		switch path {
		case ``:
			return LevelFace{Items: []Item{group(GroupCharacter), group(GroupStealth), {Key: GroupHint, Label: `Hint`, Line: `hint`}}}, true
		case GroupCharacter:
			return LevelFace{Items: []Item{act(`status`), act(`skills`), act(`bounties`)}}, true
		case GroupStealth:
			return LevelFace{Items: stealthItems}, true
		}
		return LevelFace{}, false
	})

	// 7x2 (2 extra cells: 6, 13):
	// Case 1: Stealth has 1 item (sneak) -> #1044 rolls up to `sneak` at cell 13, Hint stays in More.
	ctx7 := ctxFor(viewer, room, wideDeck(7))
	top1 := BuildTop(ctx7)
	sneakBtn, ok := findTopLabel(top1, `sneak`)
	require.True(t, ok, "1-item Stealth rolls up onto top deck")
	require.Equal(t, 13, sneakBtn.Cell)
	require.Equal(t, `sneak`, Press(ctx7.Fresh(), sneakBtn.Id, false).Line)

	// Case 2: Stealth grows to 2 items (sneak, hood) on 7x2 -> only 1 cell left (cell 13), so falls back to 1 opening group button `stealth` with a NEW id (no parent-key aliasing!).
	stealthItems = []Item{act(`sneak`), act(`hood`)}
	top2 := BuildTop(ctx7.Fresh())
	stealthBtn, ok := findTopLabel(top2, GroupStealth)
	require.True(t, ok, "2-item group with 1 cell left falls back to 1 opening group button")
	require.Equal(t, 13, stealthBtn.Cell)
	require.True(t, stealthBtn.Opens)
	require.NotEqual(t, sneakBtn.Id, stealthBtn.Id, "rolled-up child id must not alias parent group id")

	// Case 3: On 8x2 (4 extra cells: 6, 7, 14, 15), 2-item Stealth splits into `sneak` (7) and `hood` (14), Hint takes 15, More is blank.
	ctx8 := ctxFor(viewer, room, wideDeck(8))
	top3 := BuildTop(ctx8)
	byCell8 := topByCell(top3)
	require.Equal(t, GroupCharacter, byCell8[6].Label)
	require.Equal(t, `sneak`, byCell8[7].Label)
	require.Equal(t, `hood`, byCell8[14].Label)
	require.Equal(t, `Hint`, byCell8[15].Label)
	_, hasMore := byCell8[13] // (1, 5) on 8-col deck
	require.False(t, hasMore)
	require.Equal(t, `sneak`, Press(ctx8.Fresh(), byCell8[7].Id, false).Line)
	require.Equal(t, `hood`, Press(ctx8.Fresh(), byCell8[14].Id, false).Line)
}

func TestWide_PromotedOpenersDepth1AndDepth2HaveNoBack(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	recoverItems := []Item{pick(`eat`), pick(`quaff`)}
	moreMenus(t, func(_ *Context, path string) (LevelFace, bool) {
		switch path {
		case ``:
			return LevelFace{Items: []Item{group(GroupCharacter), group(GroupRecover)}}, true
		case GroupCharacter:
			return LevelFace{Items: []Item{pick(`titles`), act(`skills`), act(`bounties`)}}, true
		case GroupCharacter + `/titles`:
			return LevelFace{Items: []Item{act(`hero`)}}, true
		case GroupRecover:
			return LevelFace{Items: recoverItems}, true
		case GroupRecover + `/eat`:
			return LevelFace{Items: []Item{act(`bread`)}}, true
		case GroupRecover + `/quaff`:
			return LevelFace{Items: []Item{act(`tea`)}}, true
		}
		return LevelFace{}, false
	})

	ctx := ctxFor(viewer, room, wideDeck(10))
	top := BuildTop(ctx)

	// Depth-1 promoted group: Character opens with Back == nil; child `titles` has Back to character.
	charBtn, ok := findTopLabel(top, GroupCharacter)
	require.True(t, ok)
	charLv := Open(ctx.Fresh(), charBtn.Id, 1, false)
	require.False(t, charLv.Reset)
	require.Nil(t, charLv.Level.Back)
	titlesLv := Open(ctx.Fresh(), charLv.Level.Items[0].Id, 2, false)
	require.False(t, titlesLv.Reset)
	require.NotNil(t, titlesLv.Level.Back)
	require.Equal(t, `Back to `+GroupCharacter, titlesLv.Level.Back.Aria)

	// Depth-2 promoted flattened opener: `quaff` opens directly with Back == nil even if recover grows to 3 items.
	quaffBtn, ok := findTopLabel(top, `quaff`)
	require.True(t, ok)
	require.True(t, quaffBtn.Opens)
	quaffLv := Open(ctx.Fresh(), quaffBtn.Id, 3, false)
	require.False(t, quaffLv.Reset)
	require.Nil(t, quaffLv.Level.Back, "flattened top-deck opener must have Back == nil")
	require.Equal(t, []string{`tea`}, labelsOf(quaffLv.Level))

	// Even if recover grows to 3 items, TopDepth == 2 keeps Back == nil on quaff.
	recoverItems = []Item{pick(`eat`), pick(`quaff`), act(`rest`)}
	mu.Lock()
	quaffDesc := heldBy[viewer.UserId].level.desc
	mu.Unlock()
	_, hasBack := backOf(ctx.Fresh(), quaffDesc)
	require.False(t, hasBack)
}

func TestWide_AsleepCellHintDedupAndPreBuildTopLiveValidation(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	cellHintActive := true
	t.Cleanup(RegisterForTest(FuncProvider{
		SlotName: CellHint,
		KindName: `hint`,
		FaceFunc: func(*Context) (Face, bool) {
			if !cellHintActive {
				return Face{}, false
			}
			return Face{Label: `Hint`, Key: `hint`}, true
		},
		LineFunc: func(*Context, bool) (string, bool) { return `hint`, true },
	}))
	moreMenus(t, func(_ *Context, path string) (LevelFace, bool) {
		switch path {
		case ``:
			return LevelFace{Items: []Item{
				group(GroupCharacter),
				group(GroupStealth),
				{Key: GroupHint, Label: `Hint`, Line: `hint`},
			}}, true
		case GroupCharacter:
			return LevelFace{Items: []Item{act(`status`), act(`skills`), act(`bounties`)}}, true
		case GroupStealth:
			return LevelFace{Items: []Item{act(`sneak`), act(`hood`)}}, true
		}
		return LevelFace{}, false
	})

	// Awake on 10x2: Sneak is promoted to top deck.
	ctxAwake := ctxFor(viewer, room, wideDeck(10))
	topAwake := BuildTop(ctxAwake)
	sneakBtn, ok := findTopLabel(topAwake, `sneak`)
	require.True(t, ok)

	// Player falls asleep BEFORE BuildTop runs: pressing sneak must be refused by live wideResolve!
	putToSleep(t, viewer)
	ctxAsleep := ctxFor(viewer, room, wideDeck(10))
	require.Equal(t, StateAsleep, ctxAsleep.State)
	require.False(t, Press(ctxAsleep.Fresh(), sneakBtn.Id, false).OK, "pre-BuildTop asleep press on Stealth must be refused")

	// Asleep BuildTop with CellHint active at (0, 5): Hint is NOT duplicated in cols 6+, Stealth is absent (R22), More is blank.
	topAsleep1 := BuildTop(ctxAsleep.Fresh())
	hintCount := 0
	for _, b := range topAsleep1.Top {
		if b.Label == `Hint` {
			hintCount++
			require.Equal(t, 5, b.Cell, "asleep Hint sits at CellHint (0, 5)")
		}
		require.NotEqual(t, `sneak`, b.Label)
		require.NotEqual(t, `hood`, b.Label)
		require.NotEqual(t, GroupStealth, b.Label)
	}
	require.Equal(t, 1, hintCount, "asleep CellHint must not duplicate Hint onto cols 6+")
	_, hasMore1 := topByCell(topAsleep1)[15]
	require.False(t, hasMore1, "asleep More is blank when Character fits and CellHint covers Hint")

	// Asleep BuildTop with CellHint inactive: Hint promotes to col 6+ (cell 7) and More is still blank.
	cellHintActive = false
	topAsleep2 := BuildTop(ctxAsleep.Fresh())
	byCell2 := topByCell(topAsleep2)
	require.Equal(t, GroupCharacter, byCell2[6].Label)
	require.Equal(t, `Hint`, byCell2[7].Label)
	_, hasMore2 := byCell2[15]
	require.False(t, hasMore2)
}

func TestWide_EvictsWideTopOnPhoneResize(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	moreMenus(t, func(_ *Context, path string) (LevelFace, bool) {
		if path == `` {
			return LevelFace{Items: []Item{{Key: GroupHint, Label: `Hint`, Line: `hint`}}}, true
		}
		return LevelFace{}, false
	})

	ctxWide := ctxFor(viewer, room, wideDeck(10))
	hintBtn, ok := findTopLabel(BuildTop(ctxWide), `Hint`)
	require.True(t, ok)

	// Switch to upright phone deck -> BuildTop evicts wideTop.
	_ = BuildTop(ctxFor(viewer, room, upright))
	require.False(t, Press(ctxFor(viewer, room, upright), hintBtn.Id, false).OK)

	// Switching back to wide issues a fresh id (old wide id was evicted, not resurrected).
	hintBtn2, ok := findTopLabel(BuildTop(ctxWide.Fresh()), `Hint`)
	require.True(t, ok)
	require.NotEqual(t, hintBtn.Id, hintBtn2.Id)
}

func TestWide_CellContext3InSpareCombatCellAndWalk(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	startFight(t, viewer)
	t.Cleanup(RegisterForTest(FuncProvider{
		SlotName: CellContext3,
		KindName: `contextual`,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: `Bash`, Key: `bash`}, true },
		LineFunc: func(*Context, bool) (string, bool) { return `bash`, true },
	}))
	moreMenus(t, func(_ *Context, path string) (LevelFace, bool) {
		switch path {
		case ``:
			return LevelFace{Items: []Item{group(GroupCharacter), {Key: GroupHint, Label: `Hint`, Line: `hint`}}}, true
		case GroupCharacter:
			return LevelFace{Items: []Item{act(`status`), act(`skills`), act(`bounties`)}}, true
		}
		return LevelFace{}, false
	})

	// 8x2 (4 extra cells: 6, 7, 14, 15): Character=6, Hint=7, CellContext3=14!
	ctx8 := ctxFor(viewer, room, wideDeck(8))
	top8 := BuildTop(ctx8)
	byCell8 := topByCell(top8)
	require.Equal(t, GroupCharacter, byCell8[6].Label)
	require.Equal(t, `Hint`, byCell8[7].Label)
	ctx3Btn := byCell8[14]
	require.Equal(t, `Bash`, ctx3Btn.Label)
	require.Equal(t, HomeShortcut, ctx3Btn.Home)
	require.Equal(t, `bash`, Press(ctx8.Fresh(), ctx3Btn.Id, false).Line)

	// On 7x2 (2 extra cells: 6, 13): Character=6, Hint=13 -> 0 spare cells, so old CellContext3 id is refused live!
	ctx7 := ctxFor(viewer, room, wideDeck(7))
	require.False(t, Press(ctx7, ctx3Btn.Id, false).OK, "CellContext3 press must be refused when no spare cell exists")

	// Walk on 8x2 visits CellContext3 under Root==CellContext3 (HomeShortcut) and promoted More items under Root==RoleMore (HomeFixed).
	var sawCtx3, sawHint, sawStatus bool
	Walk(ctx8.Fresh(), func(v Visit) {
		switch v.Button.Label {
		case `Bash`:
			sawCtx3 = true
			require.Equal(t, CellContext3, v.Root)
			require.Equal(t, HomeShortcut, v.RootHome)
		case `Hint`:
			sawHint = true
			require.Equal(t, RoleMore, v.Root)
			require.Equal(t, HomeFixed, v.RootHome)
		case `status`:
			sawStatus = true
			require.Equal(t, RoleMore, v.Root)
			require.Equal(t, HomeFixed, v.RootHome)
		}
	})
	require.True(t, sawCtx3)
	require.True(t, sawHint)
	require.True(t, sawStatus)
}

// CAR A-001: Screen-reader mode folds promoted LongSub items (e.g. Help) into
// tap-to-open fold:help levels so screen-reader clients without long press can
// still reach Help categories and run Help from item 0.
func TestWide_ScreenReaderFoldsPromotedLongSub(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	moreMenus(t, func(_ *Context, path string) (LevelFace, bool) {
		switch path {
		case ``:
			return LevelFace{Items: []Item{
				{Key: GroupHelp, Label: `Help`, Line: `help`, LongSub: GroupHelp},
				{Key: GroupHint, Label: `Hint`, Line: `hint`},
			}}, true
		case GroupHelp:
			return LevelFace{Items: []Item{act(`basics`), act(`combat`)}}, true
		}
		return LevelFace{}, false
	})

	ctx := ctxFor(viewer, room, wideDeck(10))
	ctx.ScreenReader = true
	top := BuildTop(ctx)
	helpBtn, ok := findTopLabel(top, `Help`)
	require.True(t, ok)
	require.True(t, helpBtn.Opens, "screen-reader promoted Help must open on tap")
	require.False(t, helpBtn.Long, "screen-reader promoted Help must not require long press")
	require.False(t, helpBtn.LongOpens)

	lv := Open(ctx.Fresh(), helpBtn.Id, 1, false)
	require.False(t, lv.Reset)
	require.Nil(t, lv.Level.Back)
	require.Equal(t, []string{`Help`, `basics`, `combat`}, labelsOf(lv.Level))
	pr := Press(ctx.Fresh(), lv.Level.Items[0].Id, false)
	require.True(t, pr.OK)
	require.Equal(t, `help`, pr.Line)
}

// CAR A-002: Promoted wide-deck IDs must be refused in choice states (D25).
func TestWide_ChoiceStatesRefuseWideTopButtons(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	moreMenus(t, func(_ *Context, path string) (LevelFace, bool) {
		switch path {
		case ``:
			return LevelFace{Items: []Item{
				group(GroupCharacter),
				{Key: GroupHint, Label: `Hint`, Line: `hint`},
			}}, true
		case GroupCharacter:
			return LevelFace{Items: []Item{act(`status`), act(`skills`), act(`bounties`)}}, true
		}
		return LevelFace{}, false
	})

	ctxFree := ctxFor(viewer, room, wideDeck(10))
	top := BuildTop(ctxFree)
	hintBtn, ok := findTopLabel(top, `Hint`)
	require.True(t, ok)
	charBtn, ok := findTopLabel(top, GroupCharacter)
	require.True(t, ok)

	for _, choiceState := range []string{StatePrompt, StatePages, StateDialogue} {
		ctxChoice := &Context{User: viewer, Room: room, State: choiceState, Deck: wideDeck(10)}
		require.False(t, Press(ctxChoice, hintBtn.Id, false).OK, "Press must refuse wide id in %s", choiceState)
		require.True(t, Open(ctxChoice, charBtn.Id, 1, false).Reset, "Open must Reset wide id in %s", choiceState)
	}
}

// CAR A-003: When all More items fit on GridWide, stale Open(moreId), Back to
// emptied More, and RefreshStay stepping back to emptied More all return Reset.
func TestWide_EmptiedMoreReturnsReset(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	showExtra := true
	hasTea := true
	moreMenus(t, func(_ *Context, path string) (LevelFace, bool) {
		switch path {
		case ``:
			items := []Item{group(GroupCharacter), group(GroupRecover)}
			if showExtra {
				items = append(items, group(GroupStealth), Item{Key: GroupHint, Label: `Hint`, Line: `hint`})
			}
			return LevelFace{Items: items}, true
		case GroupCharacter:
			return LevelFace{Items: []Item{act(`s1`), act(`s2`), act(`s3`)}}, true
		case GroupRecover:
			return LevelFace{Items: []Item{act(`r1`), act(`r2`), act(`r3`)}}, true
		case GroupStealth:
			if !hasTea {
				return LevelFace{}, false
			}
			return LevelFace{Items: []Item{act(`sneak`), act(`hood`), act(`shadow`)}, Stay: true}, true
		}
		return LevelFace{}, false
	})

	// On 10x2, all 3 groups fit -> More is omitted -> stale Open(moreId) returns Reset.
	ctx10 := ctxFor(viewer, room, wideDeck(10))
	_ = BuildTop(ctx10)
	moreId := RoleId(viewer.UserId, RoleMore)
	require.True(t, Open(ctx10.Fresh(), moreId, 1, false).Reset, "stale Open on omitted More must Reset")

	// On 7x2 (2 extra cells), Stealth overflows into More. Open More -> Stealth.
	ctx7 := ctxFor(viewer, room, wideDeck(7))
	_ = BuildTop(ctx7)
	moreLv := Open(ctx7.Fresh(), moreId, 2, false)
	require.False(t, moreLv.Reset)
	stealthLv := Open(ctx7.Fresh(), moreLv.Level.Items[0].Id, 3, false)
	require.False(t, stealthLv.Reset)
	require.NotNil(t, stealthLv.Level.Back)

	// While inside Stealth, Stealth empties -> More now has 0 remaining items -> RefreshStay resets to Top (not blank More).
	NoteStay(viewer.UserId)
	showExtra = false
	hasTea = false
	ref, ok := RefreshStay(ctx7.Fresh())
	require.True(t, ok)
	require.True(t, ref.Reset, "RefreshStay stepping back to emptied More must Reset to Top")
}

// CAR A-004: Sibling 2-item groups sharing child keys keep stable, non-swapping
// cells across rebuilds on GridWide.
func TestWide_SiblingTwoItemGroupsKeepStableCells(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	menus(t, map[string][]Item{
		``:   {group(`g1`), group(`g2`)},
		`g1`: {{Key: `look`, Label: `Look`, Line: `look g1`}, {Key: `use`, Label: `Use`, Line: `use g1`}},
		`g2`: {{Key: `look`, Label: `Look`, Line: `look g2`}, {Key: `use`, Label: `Use`, Line: `use g2`}},
	})
	ctx := ctxFor(viewer, room, wideDeck(10))
	lv1 := openInteract(t, ctx, 1)
	require.Len(t, lv1.Items, 4)
	lines1 := make([]string, 4)
	for i, b := range lv1.Items {
		lines1[i] = Press(ctx.Fresh(), b.Id, false).Line
	}

	// Reopen: cell order must remain identical (no swapping).
	lv2 := openInteract(t, ctx, 2)
	lines2 := make([]string, 4)
	for i, b := range lv2.Items {
		lines2[i] = Press(ctx.Fresh(), b.Id, false).Line
	}
	require.Equal(t, lines1, lines2, "sibling 2-item flattened groups must not swap cells on rebuild")
}

// CAR A-005 & A-007: On GridWide, backOf stops on a visible 2-option
// settle-skipped menu (e.g. 2 multi-action groups), and expandItem does not
// flatten a 2-item Stay: true group.
func TestWide_BackStopsOnTwoGroupSettleAndPreservesStay(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	// A-005: settle skips Interact root when only 1 group (rex) exists; once fido joins (2 groups), Back stops at Interact.
	twoGroups := false
	menuFunc(t, func(path string) (LevelFace, bool) {
		switch path {
		case ``:
			if !twoGroups {
				return LevelFace{Items: []Item{group(`rex`)}}, true
			}
			return LevelFace{Items: []Item{group(`rex`), group(`fido`)}}, true
		case `rex`:
			return LevelFace{Items: []Item{act(`look`), act(`assist`), act(`dismiss`)}}, true
		case `fido`:
			return LevelFace{Items: []Item{act(`look`), act(`assist`), act(`dismiss`)}}, true
		}
		return LevelFace{}, false
	})
	ctx := ctxFor(viewer, room, wideDeck(10))
	rexLv := openInteract(t, ctx, 1)
	require.Equal(t, []string{`look`, `assist`, `dismiss`}, labelsOf(rexLv))
	twoGroups = true
	mu.Lock()
	rexDesc := heldBy[viewer.UserId].level.desc
	mu.Unlock()
	up, ok := backOf(ctx.Fresh(), rexDesc)
	require.True(t, ok, "Back must stop at visible 2-group settle-skipped parent on GridWide")
	require.Empty(t, up.Path)

	// A-007: a lone 2-item Stay: true group settles into its own Stay level instead of flattening and dropping Stay.
	ExpireLevel(viewer.UserId)
	menuFunc(t, func(path string) (LevelFace, bool) {
		switch path {
		case ``:
			return LevelFace{Items: []Item{group(`rex`)}}, true
		case `rex`:
			return LevelFace{Items: []Item{act(`look`), act(`assist`)}, Stay: true}, true
		}
		return LevelFace{}, false
	})
	stayLv := openInteract(t, ctx.Fresh(), 2)
	require.True(t, stayLv.Stay, "2-item Stay group must preserve Stay: true on GridWide")
	require.Equal(t, []string{`look`, `assist`}, labelsOf(stayLv))
}
