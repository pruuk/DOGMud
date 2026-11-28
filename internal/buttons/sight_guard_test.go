package buttons

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// sightLines walks the deck and returns every line the levels' built items
// run: a button the level draws, so one that was never built is absent even
// before a press could refuse it (spec section 11). Every built item's press
// must also be good, so a drawn button is never stale.
func sightLines(t *testing.T, ctx *Context) []string {
	t.Helper()
	lines := []string{}
	Walk(ctx, func(v Visit) {
		if v.Item == nil || v.Item.Opens {
			return
		}
		lines = append(lines, v.Item.Line)
		require.True(t, v.Press(false).OK, "a built item %q presses", v.Item.Line)
	})
	return lines
}

// Guard 5 (spec section 11): what the player cannot see yields no button.
// "{pebble}" stands for the floor pebble's id form.
func TestSightGuard_WhatCannotBeSeenYieldsNoButton(t *testing.T) {
	for name, tc := range map[string]struct {
		lamp    int
		setup   func(t *testing.T, viewer *users.UserRecord, room *rooms.Room)
		absent  []string
		present []string
	}{
		"a hidden creature": {lamp: 60, setup: func(t *testing.T, _ *users.UserRecord, _ *rooms.Room) {
			conceal(t, &mobs.GetInstance(fixtureGuard).Character)
		}, absent: []string{"look #761", "talk #761"}, present: []string{"look @9763"}},
		"a creature in the dark": {lamp: 0, absent: []string{"look #761", "talk #761", "look @9763"}},
		"a sneaking player": {lamp: 60, setup: func(t *testing.T, _ *users.UserRecord, _ *rooms.Room) {
			conceal(t, users.GetByUserId(fixtureOther).Character)
		}, absent: []string{"look @9763", "talk @9763"}, present: []string{"look #761"}},
		"a shadowing player": {lamp: 60, setup: func(t *testing.T, viewer *users.UserRecord, _ *rooms.Room) {
			other := users.GetByUserId(fixtureOther)
			conceal(t, other.Character)
			other.Character.SetMiscData("shadow-target-user", viewer.UserId)
		}, absent: []string{"look @9763", "talk @9763"}},
		"an unseen item": {lamp: 0, absent: []string{"look {pebble}"}},
		"a merchant in the dark": {lamp: 0, setup: func(t *testing.T, viewer *users.UserRecord, room *rooms.Room) {
			mobs.GetInstance(fixtureGuard).Character.Shop = characters.Shop{{ItemId: pebbleId, Quantity: 1}}
			require.True(t, actions.MerchantHere(room, viewer.UserId), "premise: MerchantHere ignores light")
		}, absent: []string{"look #761", "talk #761"}},
		"an NPC seen as a shape": {lamp: 30, absent: []string{"talk #761"}, present: []string{"look #761"}},
	} {
		t.Run(name, func(t *testing.T) {
			viewer, room := deckFixture(t, tc.lamp)
			t.Cleanup(RegisterForTest(lookProbe(false)))
			if tc.setup != nil {
				tc.setup(t, viewer, room)
			}
			pebble := room.Items[0].ShorthandId()
			lines := sightLines(t, ctxFor(viewer, room, upright))
			for _, l := range tc.absent {
				require.NotContains(t, lines, strings.ReplaceAll(l, "{pebble}", pebble))
			}
			for _, l := range tc.present {
				require.Contains(t, lines, strings.ReplaceAll(l, "{pebble}", pebble))
			}
		})
	}
}

// blindProbe stands in for a provider that does not ask ctx.Visible(): its
// level offers "look <ref>" and "talk <ref>" for each ref it is given,
// whether or not the player sees it.
func blindProbe(refs ...string) FuncProvider {
	return FuncProvider{
		SlotName: RoleInteract,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: "Interact", Opens: true}, true },
		LevelFunc: func(*Context, Descriptor) (LevelFace, bool) {
			lf := LevelFace{}
			for _, ref := range refs {
				lf.Items = append(lf.Items,
					Item{Key: "look " + ref, Label: ref, Ref: ref, Need: messaging.SightShapes, Line: "look " + ref},
					Item{Key: "talk " + ref, Label: "Talk: " + ref, Ref: ref, Need: messaging.SightFull, Line: "talk " + ref})
			}
			return lf, true
		},
	}
}

// Guard 5, the framework's own filter (review, #779): a provider that offers
// a hidden creature's ref built directly, never read from ctx.Visible(),
// still draws no button for it; buildLevel drops what the player does not
// see. The sneaking player's case shows the same for a player's ref.
func TestSightGuard_TheLevelDropsAnOfferedRefThePlayerCannotSee(t *testing.T) {
	for name, tc := range map[string]struct {
		hide    func(t *testing.T)
		absent  []string
		present []string
	}{
		"a hidden creature": {hide: func(t *testing.T) { conceal(t, &mobs.GetInstance(fixtureGuard).Character) },
			absent: []string{"look #761", "talk #761"}, present: []string{"look @9763", "talk @9763"}},
		"a sneaking player": {hide: func(t *testing.T) { conceal(t, users.GetByUserId(fixtureOther).Character) },
			absent: []string{"look @9763", "talk @9763"}, present: []string{"look #761", "talk #761"}},
	} {
		t.Run(name, func(t *testing.T) {
			viewer, room := deckFixture(t, 60)
			t.Cleanup(RegisterForTest(blindProbe("#761", "@9763")))
			tc.hide(t)
			lines := sightLines(t, ctxFor(viewer, room, upright))
			for _, l := range tc.absent {
				require.NotContains(t, lines, l)
			}
			for _, l := range tc.present {
				require.Contains(t, lines, l)
			}
		})
	}
}

// Guard 5, exits: an unfound secret exit lights no movement button; found,
// it does.
func TestSightGuard_AHiddenExitLightsNoButton(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	cells := cellsOf(BuildTop(ctxFor(viewer, room, upright)))
	require.True(t, cells[6].Dim, "secret west unfound")
	require.True(t, cells[3].Dim, "secret trapdoor unfound")
	viewer.Character.LearnSecretExit(fixtureRoom, "west")
	viewer.Character.LearnSecretExit(fixtureRoom, "trapdoor")
	cells = cellsOf(BuildTop(ctxFor(viewer, room, upright)))
	require.False(t, cells[6].Dim)
	require.False(t, cells[3].Dim)
}

// Guard 5 can fail: lit, with nothing hidden, the same walk finds every line
// the cases above leave out.
func TestSightGuard_CanFail(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(lookProbe(false)))
	lines := sightLines(t, ctxFor(viewer, room, upright))
	for _, l := range []string{"look #761", "talk #761", "look @9763", "talk @9763", "look " + room.Items[0].ShorthandId()} {
		require.Contains(t, lines, l)
	}
}
