package buttons

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// groupKeys are More's top-level items in deck order (plan 3b-1a M2).
var groupKeys = []string{GroupCharacter, GroupCompanions, GroupRecover, GroupParty, GroupPeople, GroupStealth, GroupHint, GroupHelp}

// groupProbe fills slot with one item per group key and, under each, one
// item, so the asleep rule can be seen at both depths.
func groupProbe(t *testing.T, slot string) {
	t.Helper()
	t.Cleanup(RegisterForTest(FuncProvider{
		SlotName: slot,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: slot, Opens: true}, true },
		LevelFunc: func(_ *Context, d Descriptor) (LevelFace, bool) {
			if len(d.Path) == 0 {
				lf := LevelFace{}
				for _, g := range groupKeys {
					lf.Items = append(lf.Items, Item{Key: g, Label: g, Opens: true, Sub: g})
				}
				return lf, true
			}
			return LevelFace{Items: []Item{{Key: "x", Label: "x", Line: "help"}}}, true
		},
	}))
}

// levelLabels is the labels of the level ctx opens on the role's button.
func levelLabels(ctx *Context, role string, seq int) []string {
	labels := []string{}
	for _, b := range Open(ctx, RoleId(ctx.User.UserId, role), seq, false).Level.Items {
		labels = append(labels, b.Label)
	}
	return labels
}

// Spec 3b section 2 (R22 on More), plan 3b-1a M2: asleep, More's level
// holds only Character, Recover, Hint and Help, and a group it hides does
// not open.
func TestMore_AsleepHoldsOnlyWhatReadsNoRoom(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	groupProbe(t, RoleMore)
	require.Equal(t, groupKeys, levelLabels(ctxFor(viewer, room, upright), RoleMore, 1), "awake: every group")

	putToSleep(t, viewer)
	ctx := ctxFor(viewer, room, upright)
	require.Equal(t, StateAsleep, ctx.State, "premise: asleep")
	require.Equal(t, []string{GroupCharacter, GroupRecover, GroupHint, GroupHelp}, levelLabels(ctx, RoleMore, 2))

	_, ok := levelNow(ctx, Descriptor{Slot: RoleMore, Path: []string{GroupStealth}, Titles: []string{"More", "Stealth"}})
	require.False(t, ok, "a hidden group does not open asleep")
	_, ok = levelNow(ctx, Descriptor{Slot: RoleMore, Path: []string{GroupHelp}, Titles: []string{"More", "Help"}})
	require.True(t, ok, "Help opens asleep")
}

// The rule is More's only: Cast's items keyed like groups all stay asleep.
func TestMore_AsleepRuleTouchesOnlyMore(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	groupProbe(t, RoleCast)
	putToSleep(t, viewer)
	ctx := ctxFor(viewer, room, upright)
	require.Equal(t, groupKeys, levelLabels(ctx, RoleCast, 1))
	_, ok := levelNow(ctx, Descriptor{Slot: RoleCast, Path: []string{GroupPeople}, Titles: []string{"Cast", "People"}})
	require.True(t, ok)
}
