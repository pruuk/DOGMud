package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// withCompanions gives user these companion records for the test.
func withCompanions(t *testing.T, user *users.UserRecord, cs ...characters.CompanionInfo) {
	t.Helper()
	was := user.Character.Companions
	t.Cleanup(func() { user.Character.Companions = was })
	user.Character.Companions = cs
}

// Spec 3b section 2 ("List all"): Companions shows with a companion, in any
// room, one button per companion; each opens Look, Assist by its state and
// Dismiss, every line naming the companion as GetCompanion finds it, and
// every button bound to that record (holdsCompanion, assistIs).
func TestCompanions_ListAllAndTheirActions(t *testing.T) {
	user, room := edqScene(t)
	forgetDeck(t, user)
	withCompanions(t, user)
	require.NotContains(t, moreKeys(t, user, room), buttons.GroupCompanions, "no companion: no group")

	withCompanions(t, user, characters.CompanionInfo{MobId: 9902, Name: "Gravelfist", SourceType: characters.CompanionConjured})
	require.Equal(t, buttons.GroupCompanions, moreKeys(t, user, room)[1], "right after Character")
	list := moreLevel(t, interactCtx(user, room), buttons.GroupCompanions)
	require.Len(t, list, 1)
	require.Equal(t, "Gravelfist", list[0].Label)
	acts := moreLevel(t, interactCtx(user, room), buttons.GroupCompanions, list[0].Sub)
	lines := []string{}
	for _, it := range acts {
		lines = append(lines, it.Line)
		require.NotEmpty(t, it.Aria)
		require.NotNil(t, it.Holds)
	}
	require.Equal(t, []string{"companion Gravelfist", "companion Gravelfist assist on", "dismiss Gravelfist"}, lines)
	require.Equal(t, "Assist: off", acts[1].Label)
}

// twinWolves are two records identical in every field but their place in
// the list: two fallen bonded companions of one template keep instance id
// 0 (J27), the case no record field tells apart.
func twinWolves() []characters.CompanionInfo {
	w := characters.CompanionInfo{MobId: 9901, Name: "Spirit Wolf", SourceType: characters.CompanionSummoned}
	return []characters.CompanionInfo{w, w}
}

// actionLines is the lines of the companion level under list item it.
func actionLines(t *testing.T, ctx *buttons.Context, it buttons.Item) []string {
	t.Helper()
	out := []string{}
	for _, a := range moreLevel(t, ctx, buttons.GroupCompanions, it.Sub) {
		out = append(out, a.Line)
	}
	return out
}

// Twins: two companions of one name are numbered as look numbers twins
// (D19), each path opens its own record's actions, and each line reaches
// its own (GetCompanion's N.name).
func TestCompanions_TwinsAreNumbered(t *testing.T) {
	user, room := edqScene(t)
	forgetDeck(t, user)
	withCompanions(t, user, twinWolves()...)
	ctx := interactCtx(user, room)
	list := moreLevel(t, ctx, buttons.GroupCompanions)
	require.Equal(t, []string{"Spirit Wolf #1", "Spirit Wolf #2"}, []string{list[0].Label, list[1].Label})
	require.NotEqual(t, list[0].Sub, list[1].Sub, "each record has its own path")
	require.Equal(t, "companion Spirit Wolf", actionLines(t, ctx, list[0])[0])
	require.Equal(t, "companion 2.Spirit Wolf", actionLines(t, ctx, list[1])[0])
	require.Same(t, &user.Character.Companions[1], user.Character.GetCompanion("2.Spirit Wolf"))
}

// B31 for twins identical but for position: once #1 leaves (typed, or from
// another client), every button and path built before is refused, though
// "Spirit Wolf" still finds a record equal to #1 in every field.
func TestCompanions_TwinsAStalePressIsRefused(t *testing.T) {
	user, room := edqScene(t)
	forgetDeck(t, user)
	withCompanions(t, user, twinWolves()...)
	ctx := interactCtx(user, room)
	list := moreLevel(t, ctx, buttons.GroupCompanions)
	one := openPathOn(t, ctx, buttons.RoleMore, "Companions", "Spirit Wolf #1")
	look := buttonByAria(t, one, "Look at Spirit Wolf")
	user.Character.Companions = user.Character.Companions[1:] // #1 leaves elsewhere
	require.Len(t, user.Character.Companions, 1, "premise: #1 is gone")
	require.NotNil(t, user.Character.GetCompanion("Spirit Wolf"), "premise: the name still finds a twin")
	require.False(t, buttons.Press(ctx.Fresh(), look.Id, false).OK, "#1's Look is stale")
	require.Empty(t, moreLevel(t, interactCtx(user, room), buttons.GroupCompanions, list[0].Sub), "#1's path is refused")
	require.Empty(t, moreLevel(t, interactCtx(user, room), buttons.GroupCompanions, list[1].Sub), "#2's old path too: the list changed")
}

// A double tap on Dismiss sends one companion away, never its twin: the
// first press asks (the deck goes to the question, J55); the second press
// on the old button is refused there; Yes dismisses #1 alone, and the old
// level does not come back (the rebuild finds the list changed, J42): the
// deck goes back one step (owner 2026-12-21), past the list of one twin, to
// More.
func TestCompanions_DismissTwiceInARowTakesOne(t *testing.T) {
	user, room := edqScene(t)
	forgetDeck(t, user)
	withCompanions(t, user, twinWolves()...)
	t.Cleanup(user.ClearPrompt)
	ctx := interactCtx(user, room)
	one := openPathOn(t, ctx, buttons.RoleMore, "Companions", "Spirit Wolf #1")
	dismiss := buttonByAria(t, one, "Dismiss Spirit Wolf")
	res := buttons.Press(ctx.Fresh(), dismiss.Id, false)
	require.True(t, res.OK)
	runLine(t, user, res.Line)
	require.Len(t, user.Character.Companions, 2, "asked, not yet dismissed")
	require.False(t, buttons.Press(ctx.Fresh(), dismiss.Id, false).OK, "the second tap is refused")
	answerPrompt(t, user, "1")
	require.Len(t, user.Character.Companions, 1, "one twin is left")
	buttons.NoteStay(user.UserId)
	refreshed, ok := buttons.RefreshStay(ctx.Fresh())
	require.True(t, ok)
	require.False(t, refreshed.Reset, "More still builds")
	require.Contains(t, levelLabels(refreshed.Level), "Companions", "the old level does not come back: More does")
}

// B31: a companion's buttons are refused once it is gone, never run on
// another: after the Spirit Wolf is dismissed, "spirit wolf" would find
// the Spirit Wolfhound (GetCompanion's close match), so a binding by name
// would pass here. The deck's state stays free, so the level is still
// current and Press runs Holds (J41).
func TestCompanions_AStalePressIsRefused(t *testing.T) {
	user, room := edqScene(t)
	forgetDeck(t, user)
	withCompanions(t, user,
		characters.CompanionInfo{MobId: 9901, Name: "Spirit Wolf", SourceType: characters.CompanionSummoned},
		characters.CompanionInfo{MobId: 9903, Name: "Spirit Wolfhound", SourceType: characters.CompanionSummoned})
	ctx := interactCtx(user, room)
	wolf := openPathOn(t, ctx, buttons.RoleMore, "Companions", "Spirit Wolf")
	look := buttonByAria(t, wolf, "Look at Spirit Wolf")
	user.Character.Companions = user.Character.Companions[1:] // the wolf leaves elsewhere
	require.Len(t, user.Character.Companions, 1, "premise: the wolf is gone")
	require.NotNil(t, user.Character.GetCompanion("Spirit Wolf"), "premise: the name now finds the Wolfhound")
	require.False(t, buttons.Press(ctx.Fresh(), look.Id, false).OK, "the wolf's Look is stale")
}

// Assist shows its state and a late tap is refused; Dismiss is left out
// while the AI module drives a bonded companion, as dismiss refuses.
func TestCompanions_AssistStateAndDismissRule(t *testing.T) {
	user, room := edqScene(t)
	forgetDeck(t, user)
	withCompanions(t, user, characters.CompanionInfo{MobId: 9904, Name: "Mara", SourceType: characters.CompanionBonded, AutoAssist: true})
	ctx := interactCtx(user, room)
	mara := openPathOn(t, ctx, buttons.RoleMore, "Companions") // her actions at once: the one companion (#1044)
	assist := buttonByAria(t, mara, "Mara's auto-assist is on")
	require.Equal(t, "Assist: on", assist.Label)
	runLine(t, user, "companion Mara assist off")
	require.False(t, buttons.Press(ctx.Fresh(), assist.Id, false).OK, "the old Assist: on is stale")

	keys := func() []string {
		out := []string{}
		list := moreLevel(t, interactCtx(user, room), buttons.GroupCompanions)
		for _, it := range moreLevel(t, interactCtx(user, room), buttons.GroupCompanions, list[0].Sub) {
			out = append(out, it.Key)
		}
		return out
	}
	require.Equal(t, []string{"look", "assist on", "dismiss"}, keys(), "no module drives Mara")
	require.Equal(t, "Mara: look, assist, dismiss", moreLevel(t, interactCtx(user, room), buttons.GroupCompanions)[0].Aria)
	drives(t, 9904)
	require.Equal(t, []string{"look", "assist on"}, keys(), "driven: dismiss would refuse, so no Dismiss")
	require.Equal(t, "Mara: look, assist", moreLevel(t, interactCtx(user, room), buttons.GroupCompanions)[0].Aria,
		"the list's aria names only what the level offers")
}

// The two Assist states are two items (keyed apart, as Hood and Unhood
// are), so an Assist: on tapped after auto-assist was turned off and a
// fight began is stale (itemNow finds no "assist off" there), never run
// as the rebuilt Assist: off, which would turn it back on.
func TestCompanions_AStaleAssistIsNotRunAsTheOtherAfterAStateChange(t *testing.T) {
	user, room := edqScene(t)
	forgetDeck(t, user)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	withCompanions(t, user, characters.CompanionInfo{MobId: 9904, Name: "Mara", SourceType: characters.CompanionBonded, AutoAssist: true})
	ctx := interactCtx(user, room)
	mara := openPathOn(t, ctx, buttons.RoleMore, "Companions") // her actions at once: the one companion (#1044)
	assist := buttonByAria(t, mara, "Mara's auto-assist is on")
	require.True(t, buttons.Press(ctx.Fresh(), assist.Id, false).OK, "probe: before the change the press holds")
	runLine(t, user, "companion Mara assist off")
	require.False(t, user.Character.Companions[0].AutoAssist, "premise: turned off by typing")
	fight(t, user)
	require.True(t, buttons.ExpireLevel(user.UserId), "the state change expires the level")
	require.False(t, buttons.Press(interactCtx(user, room), assist.Id, false).OK, "the old Assist: on is stale, not an Assist: off")
}

// Assist relabels in place: auto-assist is not in companionKey, so after a
// toggle the companion's path still builds and shows the new state.
func TestCompanions_AssistRelabelsInPlace(t *testing.T) {
	user, room := edqScene(t)
	forgetDeck(t, user)
	withCompanions(t, user, characters.CompanionInfo{MobId: 9902, Name: "Gravelfist", SourceType: characters.CompanionConjured})
	sub := moreLevel(t, interactCtx(user, room), buttons.GroupCompanions)[0].Sub
	runLine(t, user, "companion Gravelfist assist on")
	require.True(t, user.Character.Companions[0].AutoAssist, "premise: turned on")
	acts := moreLevel(t, interactCtx(user, room), buttons.GroupCompanions, sub)
	require.NotEmpty(t, acts, "the path built before the toggle still builds")
	require.Equal(t, "Assist: on", acts[1].Label)
}

// A twin's N. ref goes through the real command to its own record: the
// parser cuts " assist on" before GetCompanion, so "2.Spirit Wolf" reaches
// the second twin and leaves the first alone.
func TestCompanions_ATwinsRefReachesItsOwnRecord(t *testing.T) {
	user, room := edqScene(t)
	forgetDeck(t, user)
	withCompanions(t, user, twinWolves()...)
	ctx := interactCtx(user, room)
	two := openPathOn(t, ctx, buttons.RoleMore, "Companions", "Spirit Wolf #2")
	assist := buttonByAria(t, two, "Spirit Wolf's auto-assist is off")
	res := buttons.Press(ctx.Fresh(), assist.Id, false)
	require.True(t, res.OK)
	require.Equal(t, "companion 2.Spirit Wolf assist on", res.Line)
	runLine(t, user, res.Line)
	require.False(t, user.Character.Companions[0].AutoAssist, "#1 untouched")
	require.True(t, user.Character.Companions[1].AutoAssist, "#2 turned on")
}

// Asleep, Companions is hidden (moreGroupShown).
func TestCompanions_HiddenAsleep(t *testing.T) {
	user, room := edqScene(t)
	seedSleep(t)
	forgetDeck(t, user)
	withCompanions(t, user, characters.CompanionInfo{MobId: 9902, Name: "Gravelfist", SourceType: characters.CompanionConjured})
	fallAsleep(t, user)
	lv := buttons.Open(interactCtx(user, room), buttons.RoleId(user.UserId, buttons.RoleMore), 1, false).Level
	for _, b := range lv.Items {
		require.NotEqual(t, "Companions", b.Label)
	}
}

// In a fight dismiss cannot ask (no prompt opens, J56), so Dismiss is left
// out (fightAllows reads the registry); Look and Assist stay.
func TestCompanions_NoDismissInAFight(t *testing.T) {
	// Not edqScene: its aimScene swaps the conditions fightKit's healing
	// potion adds to (TestRecover_InAFightOnlyQuaff does the same).
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	withCompanions(t, user, characters.CompanionInfo{MobId: 9902, Name: "Gravelfist", SourceType: characters.CompanionConjured})
	fightKit(t, user)
	ctx := interactCtx(user, room)
	require.Equal(t, buttons.StateCombat, ctx.State, "premise: a real fight")
	list := moreLevel(t, ctx, buttons.GroupCompanions)
	keys := []string{}
	for _, it := range moreLevel(t, ctx, buttons.GroupCompanions, list[0].Sub) {
		keys = append(keys, it.Key)
	}
	require.Equal(t, []string{"look", "assist on"}, keys)
	require.Equal(t, "Gravelfist: look, assist", list[0].Aria, "the list's aria names only what the level offers")
}
