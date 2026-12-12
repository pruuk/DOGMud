package usercommands

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// moreLevel is More's level at path on ctx, in order; nil when it does not
// apply.
func moreLevel(t *testing.T, ctx *buttons.Context, path ...string) []buttons.Item {
	t.Helper()
	lf, ok := moreProvider{}.Level(ctx, buttons.Descriptor{Slot: buttons.RoleMore, Path: path})
	if !ok {
		return nil
	}
	return lf.Items
}

// moreKeys is moreLevel's item keys, on the upright deck.
func moreKeys(t *testing.T, user *users.UserRecord, room *rooms.Room, path ...string) []string {
	t.Helper()
	keys := []string{}
	for _, it := range moreLevel(t, interactCtx(user, room), path...) {
		keys = append(keys, it.Key)
	}
	return keys
}

// Spec 3b section 2: More's level is its groups with something in them;
// with no skill and no lantern only Help; Help holds Hint and Help, always.
// Every item speaks.
func TestMore_HelpAlwaysStealthWhenItApplies(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	user.Character.QuestProgress = map[int]string{44: "start"}
	require.Equal(t, []string{buttons.GroupHelp}, moreKeys(t, user, room))
	require.Equal(t, []string{"hint", "help"}, moreKeys(t, user, room, buttons.GroupHelp))
	user.Character.QuestProgress = map[int]string{44: "end"}
	require.Equal(t, []string{"hint", "help"}, moreKeys(t, user, room, buttons.GroupHelp), "Hint's fixed home stays with no quest")

	user.Character.SetSkill(string(skills.Skullduggery), 1)
	require.Equal(t, []string{buttons.GroupStealth, buttons.GroupHelp}, moreKeys(t, user, room))
	require.Equal(t, []string{"sneak"}, moreKeys(t, user, room, buttons.GroupStealth), "rank 1: no Shadow")

	user.Character.SetSkill(string(skills.Skullduggery), 3)
	require.Equal(t, []string{"sneak", "shadow"}, moreKeys(t, user, room, buttons.GroupStealth), "rank 3, the Skeleton and Bobrick seen")
	require.NotEmpty(t, moreKeys(t, user, room, buttons.GroupStealth, "shadow"), "Shadow opens the pick")

	ctx := interactCtx(user, room)
	for _, path := range [][]string{nil, {buttons.GroupHelp}, {buttons.GroupStealth}} {
		for _, it := range moreLevel(t, ctx, path...) {
			require.NotEmpty(t, it.Aria, "%v %s speaks", path, it.Key)
		}
	}
}

// In a fight, More offers what the registry allows there (H14): Help whole,
// Stealth without Sneak and Shadow, so with no lantern no Stealth at all,
// and with a worn hooded lantern Stealth holds the hood face alone (hood is
// allowed in a fight, not when downed, so the test tells the two flags apart).
func TestMore_AFightOffersWhatTheRegistryAllows(t *testing.T) {
	user, room := hoodFixture(t)
	user.Character.SetSkill(string(skills.Skullduggery), 3)
	fight := &buttons.Context{User: user, Room: room, State: buttons.StateCombat, Deck: uprightDeck}
	keys := func(path ...string) []string {
		out := []string{}
		for _, it := range moreLevel(t, fight, path...) {
			out = append(out, it.Key)
		}
		return out
	}
	require.Equal(t, []string{buttons.GroupHelp}, keys())
	require.Equal(t, []string{"hint", "help"}, keys(buttons.GroupHelp))
	require.Nil(t, moreLevel(t, fight, buttons.GroupStealth, "shadow"), "Shadow's pick does not open in a fight")

	_, worn, why := user.Character.Wear(items.New(hoodTestLanternItem))
	require.True(t, worn, why)
	require.Equal(t, []string{buttons.GroupStealth, buttons.GroupHelp}, keys())
	require.Equal(t, []string{"hood"}, keys(buttons.GroupStealth), "Sneak and Shadow are not allowed in a fight; Hood is")
}

// Every verb More runs is a registered command, so fightAllows reads a real
// flag, and every built item's line runs one of its entry's verbs.
func TestMore_EveryVerbIsACommand(t *testing.T) {
	for _, g := range moreGroups {
		for _, e := range g.entries {
			for _, verb := range e.verbs {
				_, ok := userCommands[verb]
				require.True(t, ok, "%s is a command", verb)
			}
		}
	}
	user, room := hoodFixture(t)
	user.Character.SetSkill(string(skills.Skullduggery), 3)
	_, worn, why := user.Character.Wear(items.New(hoodTestLanternItem))
	require.True(t, worn, why)
	s := interactScanOf(interactCtx(user, room))
	checked := 0
	for _, g := range moreGroups {
		for _, e := range g.entries {
			it, ok := e.item(s)
			if !ok || it.Line == `` {
				continue
			}
			verb, _, _ := strings.Cut(it.Line, ` `)
			require.Contains(t, e.verbs, verb, "%s's line runs one of its verbs", e.key)
			checked++
		}
	}
	require.Equal(t, 4, checked, "premise: sneak, hood, hint and help each built a line")
}

// Hood shows with a worn hooded lantern, as Hood or Unhood by its state; a
// press after the state changed is refused (Holds); a light with no hood
// shows none.
func TestMore_HoodFollowsTheLantern(t *testing.T) {
	user, room := hoodFixture(t)
	_, worn, why := user.Character.Wear(items.New(hoodTestLanternItem))
	require.True(t, worn, why)
	hoodNow := func() buttons.Item {
		for _, it := range moreLevel(t, interactCtx(user, room), buttons.GroupStealth) {
			if it.Key == "hood" || it.Key == "unhood" {
				return it
			}
		}
		return buttons.Item{}
	}
	forgetDeck(t, user)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	stealth := openStealth(t, user, room, 1)
	hoodId := stealthButton(stealth, "Hood your lantern")
	require.NotEmpty(t, hoodId, "premise: Hood is listed")
	hood := hoodNow()
	require.Equal(t, "Hood", hood.Label)
	require.Equal(t, "hood", hood.Line)
	require.Equal(t, buttons.PressResult{Line: "hood", OK: true}, buttons.Press(interactCtx(user, room), hoodId, false))
	_, err := Hood("", user, room, 0)
	require.NoError(t, err)
	require.False(t, buttons.Press(interactCtx(user, room), hoodId, false).OK, "hooded now: the old Hood is stale")
	unhood := hoodNow()
	require.Equal(t, "Unhood", unhood.Label)
	require.Equal(t, "unhood", unhood.Line)

	_, worn, why = user.Character.Wear(items.New(hoodTestTorchItem))
	require.True(t, worn, why)
	require.Empty(t, hoodNow().Key, "a light with no hood: no Hood")
}

// openStealth opens More, then Stealth, as the client does, and returns
// Stealth's level.
func openStealth(t *testing.T, user *users.UserRecord, room *rooms.Room, seq int) buttons.Level {
	t.Helper()
	more := buttons.Open(interactCtx(user, room), buttons.RoleId(user.UserId, buttons.RoleMore), seq, false).Level
	var group string
	for _, b := range more.Items {
		if strings.HasPrefix(b.Aria, "Stealth") {
			group = b.Id
		}
	}
	require.NotEmpty(t, group, "premise: More lists Stealth")
	return buttons.Open(interactCtx(user, room), group, seq+1, false).Level
}

// stealthButton is the id of the item of lv whose aria is aria, or "".
func stealthButton(lv buttons.Level, aria string) string {
	for _, b := range lv.Items {
		if b.Aria == aria {
			return b.Id
		}
	}
	return ""
}

// A-001: Hood and Unhood are two items, so a Hood tapped before a fight
// began, after the lantern was hooded, is stale in the fight too (itemNow
// finds no Hood there), never run as Unhood.
func TestMore_AStaleHoodIsNotRunAsUnhoodAfterAStateChange(t *testing.T) {
	user, room := hoodFixture(t)
	forgetDeck(t, user)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	_, worn, why := user.Character.Wear(items.New(hoodTestLanternItem))
	require.True(t, worn, why)
	hoodId := stealthButton(openStealth(t, user, room, 1), "Hood your lantern")
	require.NotEmpty(t, hoodId, "premise: Hood is listed")
	_, err := Hood("", user, room, 0)
	require.NoError(t, err)
	fight(t, user)
	require.True(t, buttons.ExpireLevel(user.UserId), "the state change expires the level")
	require.False(t, buttons.Press(interactCtx(user, room), hoodId, false).OK, "the Hood press is stale, not an Unhood")
}

// B31: a Shadow pick whose creature left is refused at the press.
func TestMore_StaleShadowPressIsRefused(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	user.Character.SetSkill(string(skills.Skullduggery), 3)
	ctx := interactCtx(user, room)
	var shadowId, shadowRef string
	buttons.Walk(ctx, func(v buttons.Visit) {
		if v.Root != buttons.RoleMore || v.Item == nil {
			return
		}
		if shadowId == `` && v.Item.Ref != `` && len(v.Path) > 0 && v.Path[len(v.Path)-1] == `shadow` {
			shadowId, shadowRef = v.Button.Id, v.Item.Ref
		}
	})
	require.NotEmpty(t, shadowId, "premise: a creature to shadow")
	hideRef(t, room)(shadowRef)
	require.False(t, buttons.Press(ctx.Fresh(), shadowId, false).OK, "the creature left")
}

// Spec 3b section 6: asleep, More's level and every group it allows are
// rendered and list nothing built from the room, on a phone held both ways
// and a wide deck. The premise shows the walk finds a room list awake.
func TestMore_AsleepListsNothingFromTheRoom(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	seedSleep(t)
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	user.Character.SetSkill(string(skills.Skullduggery), 3)
	wide := connections.DeckReport{Reported: true, Rows: 2, Cols: 9, Reserved: []int{}, Touch: true}
	walkMore := func(ctx *buttons.Context) (roomLines, lines []string) {
		buttons.Walk(ctx, func(v buttons.Visit) {
			if v.Root != buttons.RoleMore || v.Item == nil {
				return
			}
			lines = append(lines, v.Item.Line)
			if v.Item.Ref != `` {
				roomLines = append(roomLines, v.Item.Line)
			}
		})
		return roomLines, lines
	}
	awake, _ := walkMore(interactCtx(user, room))
	require.NotEmpty(t, awake, "premise: awake, Shadow lists who is here")
	fallAsleep(t, user)
	for _, deck := range []connections.DeckReport{uprightDeck, sidewaysTestDeck, wide} {
		ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: deck}
		require.Equal(t, buttons.StateAsleep, ctx.State)
		roomLines, lines := walkMore(ctx)
		require.Empty(t, roomLines, "asleep on %dx%d", deck.Rows, deck.Cols)
		require.Contains(t, lines, `hint`, "asleep on %dx%d: Help was rendered", deck.Rows, deck.Cols)
		require.Contains(t, lines, `help`)
		require.NotContains(t, lines, `sneak`, "Stealth hidden")
	}
}
