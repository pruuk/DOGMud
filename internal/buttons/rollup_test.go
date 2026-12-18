package buttons

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// menuFunc registers Interact with the levels build makes, asked by path.
func menuFunc(t *testing.T, build func(path string) (LevelFace, bool)) {
	t.Helper()
	t.Cleanup(RegisterForTest(FuncProvider{SlotName: RoleInteract,
		FaceFunc:  func(*Context) (Face, bool) { return Face{Label: `Interact`, Opens: true}, true },
		LevelFunc: func(_ *Context, d Descriptor) (LevelFace, bool) { return build(strings.Join(d.Path, `/`)) }}))
}

// menus registers Interact with the levels of m, keyed by their path.
func menus(t *testing.T, m map[string][]Item) {
	t.Helper()
	menuFunc(t, func(path string) (LevelFace, bool) {
		items, ok := m[path]
		return LevelFace{Items: items}, ok
	})
}

func group(key string) Item { return Item{Key: key, Label: key, Opens: true, Sub: key, Group: true} }
func pick(key string) Item  { return Item{Key: key, Label: key, Opens: true, Sub: key} }
func act(key string) Item   { return Item{Key: key, Label: key, Line: key} }

// openInteract opens Interact from the top level as a tap on its button does.
func openInteract(t *testing.T, ctx *Context, seq int) Level {
	t.Helper()
	id := RoleId(ctx.User.UserId, RoleInteract)
	for _, b := range BuildTop(ctx.Fresh()).Top {
		if b.Id == id {
			res := Open(ctx.Fresh(), id, seq, false)
			require.False(t, res.Reset, "Interact opens")
			return res.Level
		}
	}
	t.Fatal("no Interact on the top level")
	return Level{}
}

// openOn opens id, a button of the open level, with a tap.
func openOn(t *testing.T, ctx *Context, id string) Level {
	t.Helper()
	res := Open(ctx.Fresh(), id, 2, false)
	require.False(t, res.Reset)
	return res.Level
}

// labelsOf is what lv's buttons read, in cell order.
func labelsOf(lv Level) []string {
	out := []string{}
	for _, b := range lv.Items {
		out = append(out, b.Label)
	}
	return out
}

// #1044: a menu that only groups actions, and holds one, is that action.
func TestRollUp_AGroupOfOneBecomesItsAction(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	m := map[string][]Item{``: {act(`look`), group(`corpse`)}, `corpse`: {act(`assess`)}}
	menus(t, m)
	ctx := ctxFor(viewer, room, upright)
	lv := openInteract(t, ctx, 1)
	require.Equal(t, []string{`look`, `assess`}, labelsOf(lv))
	require.False(t, lv.Items[1].Opens)
	res := Press(ctx.Fresh(), lv.Items[1].Id, false)
	require.True(t, res.OK)
	require.Equal(t, `assess`, res.Line)
	require.Equal(t, []Item{act(`look`), group(`corpse`)}, m[``], "the provider's own slice is never written")
}

// Owner 2026-12-18: "continue to roll up if it is the only option".
func TestRollUp_RepeatsAllTheWayUp(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	menus(t, map[string][]Item{``: {act(`look`), group(`a`)}, `a`: {group(`b`)}, `a/b`: {act(`c`)}})
	ctx := ctxFor(viewer, room, upright)
	lv := openInteract(t, ctx, 1)
	require.Equal(t, []string{`look`, `c`}, labelsOf(lv))
	require.Equal(t, `c`, Press(ctx.Fresh(), lv.Items[1].Id, false).Line)
}

// An action that asks which one comes up too, and still asks; Back passes
// over the menu it came out of.
func TestRollUp_AnActionThatAsksWhichOpensItsList(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	menus(t, map[string][]Item{``: {act(`look`), group(`craft`)}, `craft`: {pick(`disenchant`)},
		`craft/disenchant`: {act(`ring`), act(`sword`)}})
	ctx := ctxFor(viewer, room, upright)
	lv := openInteract(t, ctx, 1)
	require.Equal(t, []string{`look`, `disenchant`}, labelsOf(lv))
	list := openOn(t, ctx, lv.Items[1].Id)
	require.Equal(t, []string{`ring`, `sword`}, labelsOf(list))
	require.NotNil(t, list.Back)
	require.Equal(t, `Back to Interact`, list.Back.Aria)
	require.Equal(t, []string{`look`, `disenchant`}, labelsOf(openOn(t, ctx, list.Back.Id)))
}

// Owner 2026-12-18, on Steal with one Skeleton here: "Each is a real decision".
func TestRollUp_APickNeverRolls(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	menus(t, map[string][]Item{``: {act(`look`), pick(`steal`)}, `steal`: {act(`skeleton`)}})
	ctx := ctxFor(viewer, room, upright)
	lv := openInteract(t, ctx, 1)
	require.Equal(t, []string{`look`, `steal`}, labelsOf(lv))
	require.True(t, lv.Items[1].Opens)
	require.Equal(t, []string{`skeleton`}, labelsOf(openOn(t, ctx, lv.Items[1].Id)))
}

// Owner 2026-12-18, on skipping a middle menu: "A works great here".
func TestRollUp_AMiddleMenuIsSkipped(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	m := map[string][]Item{``: {group(`rhetoric`)}, `rhetoric`: {act(`taunt`), act(`rally`)}}
	menus(t, m)
	ctx := ctxFor(viewer, room, upright)
	lv := openInteract(t, ctx, 1)
	require.Equal(t, []string{`taunt`, `rally`}, labelsOf(lv))
	require.Nil(t, lv.Back, "the first level shown: its Back is the client's")

	// Two menus in a row, each the only choice, are both skipped.
	m[`rhetoric`] = []Item{group(`war`)}
	m[`rhetoric/war`] = []Item{act(`shout`), act(`roar`)}
	lv = openInteract(t, ctx, 2)
	require.Equal(t, []string{`shout`, `roar`}, labelsOf(lv))
	require.Nil(t, lv.Back)

	// A lone option that asks which is shown, and Back returns to it.
	m[`rhetoric`] = []Item{pick(`war`)}
	lv = openInteract(t, ctx, 3)
	require.Equal(t, []string{`war`}, labelsOf(lv))
	lv = openOn(t, ctx, lv.Items[0].Id)
	require.Equal(t, []string{`shout`, `roar`}, labelsOf(lv))
	require.NotNil(t, lv.Back)
	require.Equal(t, `Back to Interact`, lv.Back.Aria)
	back := openOn(t, ctx, lv.Back.Id)
	require.Equal(t, []string{`war`}, labelsOf(back))
	require.Nil(t, back.Back)
}

func TestRollUp_SkipsBelowTheTop(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	menus(t, map[string][]Item{``: {act(`look`), pick(`companions`)}, `companions`: {group(`rex`)},
		`companions/rex`: {act(`assist`), act(`dismiss`)}})
	ctx := ctxFor(viewer, room, upright)
	lv := openOn(t, ctx, openInteract(t, ctx, 1).Items[1].Id)
	require.Equal(t, []string{`assist`, `dismiss`}, labelsOf(lv))
	require.NotNil(t, lv.Back)
	require.Equal(t, `Back to Interact`, lv.Back.Aria)
	require.Equal(t, []string{`look`, `companions`}, labelsOf(openOn(t, ctx, lv.Back.Id)))
}

func TestRollUp_BackStopsWhereASecondOptionAppeared(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	m := map[string][]Item{``: {act(`look`), pick(`companions`)}, `companions`: {group(`rex`)},
		`companions/rex`:  {act(`assist`), act(`dismiss`)},
		`companions/fido`: {act(`assist`), act(`dismiss`)}}
	menus(t, m)
	ctx := ctxFor(viewer, room, upright)
	lv := openOn(t, ctx, openInteract(t, ctx, 1).Items[1].Id)
	m[`companions`] = []Item{group(`rex`), group(`fido`)}
	back := openOn(t, ctx, lv.Back.Id)
	require.Equal(t, []string{`rex`, `fido`}, labelsOf(back))
	require.NotNil(t, back.Back)
}

// A skipped menu whose one group falls to a single action while the player
// is below it would show that action again, so Back passes over it.
func TestRollUp_BackPassesASkippedMenuThatNowHoldsOneAction(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	m := map[string][]Item{``: {act(`look`), pick(`companions`)}, `companions`: {group(`rex`)},
		`companions/rex`: {act(`assist`), act(`dismiss`)}}
	menus(t, m)
	ctx := ctxFor(viewer, room, upright)
	lv := openOn(t, ctx, openInteract(t, ctx, 1).Items[1].Id)
	m[`companions/rex`] = []Item{act(`assist`)}
	require.Equal(t, []string{`look`, `companions`}, labelsOf(openOn(t, ctx, lv.Back.Id)))
}

func TestRollUp_OnlyWhatThePlayerSeesCounts(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	gone := act(`salvage`)
	gone.Holds = func(*Context) bool { return false }
	menus(t, map[string][]Item{``: {act(`look`), group(`corpse`)}, `corpse`: {act(`assess`), gone}})
	require.Equal(t, []string{`look`, `assess`}, labelsOf(openInteract(t, ctxFor(viewer, room, upright), 1)))
}

// Owner ruling 2026-12-05 ("Do what it does now"): a late press runs its own
// action while that is still offered, rolled up now or not, and never
// another one in its place.
func TestRollUp_ALatePressRunsOnlyItsOwnAction(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	m := map[string][]Item{``: {act(`look`), group(`corpse`)}, `corpse`: {act(`assess`)}}
	menus(t, m)
	ctx := ctxFor(viewer, room, upright)
	assess := openInteract(t, ctx, 1).Items[1]
	require.Equal(t, `assess`, assess.Label, "premise: rolled up")
	startFight(t, viewer)
	require.True(t, ExpireLevel(viewer.UserId))

	require.Equal(t, PressResult{Line: `assess`, OK: true}, Press(ctx.Fresh(), assess.Id, false), "still the only action")
	m[`corpse`] = []Item{act(`assess`), act(`salvage`)}
	require.Equal(t, PressResult{Line: `assess`, OK: true}, Press(ctx.Fresh(), assess.Id, false), "a second action beside it")
	m[`corpse`] = []Item{act(`salvage`)}
	require.False(t, Press(ctx.Fresh(), assess.Id, false).OK, "another action never runs in its place")
}

// Guard 4: a menu rolling up or opening out again moves no cell.
func TestRollUp_KeepsItsPlace(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	m := map[string][]Item{``: {group(`a`), group(`b`), act(`look`)},
		`a`: {act(`a1`), act(`a2`)}, `b`: {act(`b1`)}, `new`: {act(`n1`), act(`n2`)}}
	menus(t, m)
	ctx := ctxFor(viewer, room, upright)
	require.Equal(t, []string{`a`, `b1`, `look`}, labelsOf(openInteract(t, ctx, 1)))
	m[``] = []Item{group(`a`), group(`new`), group(`b`), act(`look`)}
	m[`b`] = []Item{act(`b1`), act(`b2`)}
	require.Equal(t, []string{`a`, `b`, `look`, `new`}, labelsOf(openInteract(t, ctx, 2)))
}

// The one option has a long level: a long press opens it, and so does a
// screen reader's tap (D30), its first item the option's own tap.
func TestRollUp_AScreenReaderStillReachesTheLongLevel(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	menus(t, map[string][]Item{``: {act(`look`), group(`school`)},
		`school`:         {{Key: `spike`, Label: `spike`, Line: `cast spike`, LongSub: `targets`}},
		`school/targets`: {act(`guard`)}})
	ctx := ctxFor(viewer, room, upright)
	spike := openInteract(t, ctx, 1).Items[1]
	require.Equal(t, `cast spike`, Press(ctx.Fresh(), spike.Id, false).Line)
	long := Open(ctx.Fresh(), spike.Id, 2, true)
	require.False(t, long.Reset)
	require.Equal(t, []string{`guard`}, labelsOf(long.Level))
	require.Equal(t, []string{`look`, `spike`}, labelsOf(openOn(t, ctx, long.Level.Back.Id)))

	ctx.ScreenReader = true
	spike = openInteract(t, ctx, 3).Items[1]
	require.True(t, spike.Opens, "the tap opens the long level")
	folded := openOn(t, ctx, spike.Id)
	require.Equal(t, []string{`spike`, `guard`}, labelsOf(folded))
	require.Equal(t, `cast spike`, Press(ctx.Fresh(), folded.Items[0].Id, false).Line)
	require.Equal(t, []string{`look`, `spike`}, labelsOf(openOn(t, ctx, folded.Back.Id)))
}

// R10's three levels are counted along the real path, so what a rolled-up
// button opens is never past them.
func TestRollUp_AtTheDeepestLevel(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	m := map[string][]Item{``: {act(`look`), group(`a`), pick(`p`)},
		`a`: {pick(`list`)}, `a/list`: {act(`one`), act(`two`)},
		`p`: {act(`rest`), group(`g`)}, `p/g`: {act(`only`)}}
	menus(t, m)
	ctx := ctxFor(viewer, room, upright)
	lv := openInteract(t, ctx, 1)
	require.Equal(t, []string{`look`, `list`, `p`}, labelsOf(lv))
	require.Equal(t, []string{`one`, `two`}, labelsOf(openOn(t, ctx, lv.Items[1].Id)), "a list at the third level")
	p := openOn(t, ctx, openInteract(t, ctx, 2).Items[2].Id)
	require.Equal(t, []string{`rest`, `only`}, labelsOf(p), "a group at the second level rolls up")
	require.Empty(t, shapeViolations(ctx))

	// An option that would open a fourth level stays behind its menu, where
	// the shape guard reports it: brought up, it would look like a good
	// button one level higher and answer Reset.
	m[`p/g`] = []Item{pick(`deep`)}
	p = openOn(t, ctx, openInteract(t, ctx, 3).Items[2].Id)
	require.Equal(t, []string{`rest`, `g`}, labelsOf(p))
	require.Contains(t, shapeViolations(ctx), `interact at depth 3: deep opens a fourth level`)
}

func TestRollUp_AStayLevelReachedPastAMenuRefreshes(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	m := map[string][]Item{``: {act(`look`), pick(`companions`)}, `companions`: {group(`rex`)},
		`companions/rex`: {act(`assist`), act(`dismiss`)}}
	menuFunc(t, func(path string) (LevelFace, bool) {
		items, ok := m[path]
		return LevelFace{Items: items, Stay: path == `companions/rex`}, ok
	})
	ctx := ctxFor(viewer, room, upright)
	res := Open(ctx.Fresh(), openInteract(t, ctx, 1).Items[1].Id, 7, false)
	require.True(t, res.Level.Stay, "premise")
	pressed := Press(ctx.Fresh(), res.Level.Items[0].Id, false)
	require.True(t, pressed.OK)
	require.True(t, pressed.Stay)
	NoteStay(viewer.UserId)
	again, ok := RefreshStay(ctx.Fresh())
	require.True(t, ok)
	require.False(t, again.Reset)
	require.Equal(t, 7, again.Level.Seq)
	require.Equal(t, res.Level.Parent, again.Level.Parent)
	require.Equal(t, []string{`assist`, `dismiss`}, labelsOf(again.Level))
	require.Equal(t, `Back to Interact`, again.Level.Back.Aria)
}

// Providers read the player's records (LastCastOf, LastCraftOf), which take
// mu, so no level may be read while buildLevel holds it. The provider tries
// the lock itself: a plain read under it would hang the whole test run, its
// cleanup included, in place of failing here.
func TestRollUp_ProvidersMayReadTheirRecords(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	m := map[string][]Item{``: {act(`look`), group(`craft`), pick(`companions`)},
		`craft`: {pick(`disenchant`)}, `craft/disenchant`: {act(`ring`), act(`sword`)},
		`companions`: {group(`rex`)}, `companions/rex`: {act(`assist`), act(`dismiss`)}}
	reads, locked := 0, []string{}
	menuFunc(t, func(path string) (LevelFace, bool) {
		if mu.TryLock() {
			mu.Unlock()
			LastCastOf(viewer.UserId)
			LastCraftOf(viewer.UserId, `forge`)
			reads++
		} else {
			locked = append(locked, path)
		}
		items, ok := m[path]
		return LevelFace{Items: items, Stay: true}, ok
	})
	ctx := ctxFor(viewer, room, upright)
	for i := range 2 {
		lv := openOn(t, ctx, openInteract(t, ctx, 1).Items[i+1].Id)
		NoteStay(viewer.UserId)
		again, ok := RefreshStay(ctx.Fresh())
		require.True(t, ok)
		require.Equal(t, labelsOf(lv), labelsOf(again.Level))
		require.Len(t, openOn(t, ctx, again.Level.Back.Id).Items, 3)
	}
	require.NotZero(t, reads, "premise: the provider was asked")
	require.Empty(t, locked, "levels read while mu is held")
}

// The guards see what a player sees: Walk reaches a rolled-up action, what a
// rolled-up button opens and the level past a skipped menu, each by its real
// path.
func TestRollUp_WalkReachesWhatItOpens(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	menus(t, map[string][]Item{
		``: {act(`look`), group(`a`), group(`craft`), pick(`companions`),
			{Key: `gaze`, Label: `gaze`, Line: `gaze`, LongSub: `around`}},
		`a`: {act(`c`)}, `craft`: {pick(`disenchant`)}, `craft/disenchant`: {act(`ring`), act(`sword`)},
		`companions`: {group(`rex`)}, `companions/rex`: {act(`assist`), act(`dismiss`)},
		`around`: {act(`tree`), act(`well`)}})
	type seen struct {
		depth, shown int
		path, opens  string
	}
	for _, fresh := range []bool{false, true} {
		ctx := ctxFor(viewer, room, upright)
		got := map[string]seen{}
		walk(ctx, fresh, func(v Visit) {
			if v.Item == nil {
				require.Zero(t, v.Shown, "a top-level button")
				return
			}
			require.NotContains(t, got, v.Item.Key, "visited once")
			got[v.Item.Key] = seen{v.Depth, v.Shown, strings.Join(v.Path, `/`), strings.Join(v.Opens, `/`)}
			if !v.Item.Opens {
				require.Equal(t, PressResult{Line: v.Item.Line, OK: true}, v.Press(false), v.Item.Key)
			}
		})
		require.Equal(t, map[string]seen{
			`look`:       {1, 1, ``, ``},
			`c`:          {1, 1, ``, ``},
			`disenchant`: {1, 1, ``, `craft/disenchant`},
			`companions`: {1, 1, ``, `companions/rex`},
			`gaze`:       {1, 1, ``, `around`},
			`ring`:       {3, 2, `craft/disenchant`, ``},
			`sword`:      {3, 2, `craft/disenchant`, ``},
			`assist`:     {3, 2, `companions/rex`, ``},
			`dismiss`:    {3, 2, `companions/rex`, ``},
			`tree`:       {2, 2, `around`, ``},
			`well`:       {2, 2, `around`, ``},
		}, got, "fresh %v", fresh)
	}
	require.Empty(t, shapeViolations(ctxFor(viewer, room, upright)))
}

// Two menus may each roll up an action under the same key: each button keeps
// its own line, its own failure record (Site) and, pressed late, its own
// action.
func TestRollUp_TwoActionsUnderOneKeyStayApart(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	use := func(what string) []Item { return []Item{{Key: `use`, Label: `use ` + what, Line: `use ` + what}} }
	menus(t, map[string][]Item{``: {group(`a`), group(`b`)}, `a`: use(`axe`), `b`: use(`bow`)})
	ctx := ctxFor(viewer, room, upright)
	lv := openInteract(t, ctx, 1)
	require.Equal(t, []string{`use axe`, `use bow`}, labelsOf(lv))
	axe, bow := lv.Items[0].Id, lv.Items[1].Id
	require.NotEqual(t, Site(viewer.UserId, axe), Site(viewer.UserId, bow))
	require.Equal(t, `use axe`, Press(ctx.Fresh(), axe, false).Line)
	require.Equal(t, `use bow`, Press(ctx.Fresh(), bow, false).Line)
	startFight(t, viewer)
	require.True(t, ExpireLevel(viewer.UserId))
	require.Equal(t, `use axe`, Press(ctx.Fresh(), axe, false).Line)
	require.Equal(t, `use bow`, Press(ctx.Fresh(), bow, false).Line)
}

func TestCheckItem_RefusesAGroupThatOpensNothing(t *testing.T) {
	require.EqualError(t, checkItem(RoleInteract, Item{Label: `x`, Line: `x`, Group: true}),
		`buttons: interact level item "x" is a group and opens nothing`)
	require.NoError(t, checkItem(RoleInteract, group(`x`)))
}
