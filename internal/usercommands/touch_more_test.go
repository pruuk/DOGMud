package usercommands

import (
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
// Stealth without Sneak and Shadow, so with no lantern no Stealth at all.
func TestMore_AFightOffersWhatTheRegistryAllows(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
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
}

// Every verb More runs is a registered command, so fightAllows reads a real
// flag.
func TestMore_EveryVerbIsACommand(t *testing.T) {
	for _, g := range moreGroups {
		for _, e := range g.entries {
			for _, verb := range e.verbs {
				_, ok := userCommands[verb]
				require.True(t, ok, "%s is a command", verb)
			}
		}
	}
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
			if it.Key == "hood" {
				return it
			}
		}
		return buttons.Item{}
	}
	ctx := interactCtx(user, room)
	hood := hoodNow()
	require.Equal(t, "Hood", hood.Label)
	require.Equal(t, "hood", hood.Line)
	require.True(t, hood.Holds(ctx.Fresh()))
	_, err := Hood("", user, room, 0)
	require.NoError(t, err)
	require.False(t, hood.Holds(ctx.Fresh()), "hooded now: the old Hood is stale")
	unhood := hoodNow()
	require.Equal(t, "Unhood", unhood.Label)
	require.Equal(t, "unhood", unhood.Line)

	_, worn, why = user.Character.Wear(items.New(hoodTestTorchItem))
	require.True(t, worn, why)
	require.Empty(t, hoodNow().Key, "a light with no hood: no Hood")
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
