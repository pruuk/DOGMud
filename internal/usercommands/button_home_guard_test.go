package usercommands

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/position"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// commandOfLine is the command a line runs, after alias expansion as a
// button's line is expanded (system aliases only): a registered command, or
// the fallback route's (go, cast, emote).
func commandOfLine(user *users.UserRecord, room *rooms.Room, line string) string {
	verb, rest := SplitInput(strings.TrimSpace(line))
	cmd, _ := actions.ExpandAliases(verb, rest, nil)
	if _, ok := userCommands[cmd]; ok {
		return cmd
	}
	switch fallbackRoute(user, room, cmd) {
	case routeGo:
		return `go`
	case routeSpell:
		return `cast`
	case routeEmote:
		return `emote`
	}
	return cmd
}

// itemsPanelVerbs is R16's one exception (spec 3b section 3.2, amended
// 2026-12-09, option A): on Items' item levels these commands count as a
// panel's own item actions, so they may show there as well as at their
// homes (More > Recover, Attack's moves, Interact > Look, Interact > Corpse
// > Salvage). A closed list: any other command homed elsewhere that an Items
// level runs still counts against its one home.
var itemsPanelVerbs = map[string]bool{`quaff`: true, `eat`: true, `drink`: true, `throw`: true, `look`: true, `salvage`: true}

// itemsPanelAction reports whether v is a press R16's exception leaves out
// of homeRoots: an item on one of Items' item levels (a path of one step or
// more under the Items role) whose line runs a command itemsPanelVerbs
// names.
//
// Take out is the list's seventh entry, by its form: get from one of the
// places Take out reaches (itemReach[tkTakeOut], each itemPlace.from: "get
// <ref> from bandolier", "from bag").
// Interact's Get takes from the floor and from a room's containers, so the
// two never run the same thing; a bare get on an Items level still counts.
func itemsPanelAction(v buttons.Visit, cmd, line string) bool {
	if v.Root != buttons.RoleItems || len(v.Path) < 1 {
		return false
	}
	switch cmd {
	case `get`:
		for _, p := range itemReach[tkTakeOut] {
			if strings.HasSuffix(line, ` from `+p.from) {
				return true
			}
		}
		return false
	case `storage`:
		// Store (owner 2026-12-21) is Put in's line; storage's list and
		// Take out stay Interact's alone.
		return strings.HasPrefix(line, `storage add `)
	}
	return itemsPanelVerbs[cmd]
}

// homeRoots walks the deck and maps each command a fixed button runs to the
// top-level trees it is reached from. Shortcut cells, and shortcut items
// wherever they sit (P11), are skipped; a shortcut item only when it names a
// kind from the closed list (buildLevel already panics on one that does not;
// this keeps the guard from trusting that alone). A button that opens a
// level is still pressed: Press refuses its tap, and its long press may run
// a line. Items' item levels' panel actions are left out (itemsPanelAction).
func homeRoots(ctx *buttons.Context) map[string]map[string]bool {
	roots := map[string]map[string]bool{}
	add := func(v buttons.Visit, line string) {
		cmd := commandOfLine(ctx.User, ctx.Room, line)
		if itemsPanelAction(v, cmd, line) {
			return
		}
		if roots[cmd] == nil {
			roots[cmd] = map[string]bool{}
		}
		roots[cmd][v.Root] = true
	}
	buttons.Walk(ctx, func(v buttons.Visit) {
		if v.RootHome == buttons.HomeShortcut {
			return
		}
		if v.Item != nil && v.Item.Home == buttons.HomeShortcut && buttons.ShortcutKinds[v.Item.Kind] {
			return
		}
		if res := v.Press(false); res.OK && res.Line != `` {
			add(v, res.Line)
		}
		if v.Level == nil && v.Button.Long && !v.Button.LongOpens {
			if res := v.Press(true); res.OK && res.Line != `` {
				add(v, res.Line)
			}
		}
	})
	return roots
}

// oneHomeViolations names each command reached from more than one fixed
// tree (R16; leaves of one tree may repeat it).
func oneHomeViolations(roots map[string]map[string]bool) []string {
	var out []string
	for _, cmd := range slices.Sorted(maps.Keys(roots)) {
		if trees := slices.Sorted(maps.Keys(roots[cmd])); len(trees) > 1 {
			out = append(out, fmt.Sprintf("%s is reachable under %s", cmd, strings.Join(trees, " and ")))
		}
	}
	return out
}

// Guard 6 (R16, spec section 11): each command function is reachable under
// exactly one top-level fixed button's tree. The T is one tree (go). Attack
// is the real provider (plan 3c): its tap attacks the one hostile creature.
func TestButtons_EachCommandHasOneHome(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck}
	roots := homeRoots(ctx)
	require.Equal(t, map[string]bool{buttons.RootT: true}, roots[`go`], "premise: the T was walked as one tree")
	require.Equal(t, map[string]bool{buttons.RoleInteract: true}, roots[`look`])
	require.Equal(t, map[string]bool{buttons.RoleAttack: true}, roots[`attack`])
	require.Empty(t, oneHomeViolations(roots))
}

// Guard 6 for plan 3b-1a's eight rows: each command runs from one fixed
// tree, walked with everything that brings its button out (a quest, rank 3,
// a hooded lantern both ways).
func TestButtons_ThreeB1aCommandsHaveOneHome(t *testing.T) {
	user, room := hoodFixture(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	_, worn, why := user.Character.Wear(items.New(hoodTestLanternItem))
	require.True(t, worn, why)
	user.Character.SetSkill(string(skills.Skullduggery), 3)
	user.Character.QuestProgress = map[int]string{31: "start"}
	addSkeleton(t, room, 101)
	want := map[string]string{`help`: buttons.RoleMore, `hint`: buttons.RoleMore,
		`sneak`: buttons.RoleMore, `shadow`: buttons.RoleMore, `hood`: buttons.RoleMore, `unhood`: buttons.RoleMore,
		`scan`: buttons.RoleInteract, `track`: buttons.RoleInteract}
	seen := map[string]bool{}
	for _, hooded := range []bool{false, true} {
		if hooded {
			_, err := Hood("", user, room, 0)
			require.NoError(t, err)
		}
		roots := homeRoots(&buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck})
		require.Empty(t, oneHomeViolations(roots))
		for cmd, root := range want {
			if len(roots[cmd]) > 0 {
				require.Equal(t, map[string]bool{root: true}, roots[cmd], cmd)
				seen[cmd] = true
			}
		}
	}
	for cmd := range want {
		require.True(t, seen[cmd], "%s was walked", cmd)
	}
}

// Guard 6 for plan 3b-1b's rows: each command runs from one fixed tree,
// walked in every posture that brings its button out, with food, a drink,
// a potion and a companion. In a fight Stand is the Flee cell's alone.
func TestButtons_ThreeB1bCommandsHaveOneHome(t *testing.T) {
	user, room := edqScene(t)
	seedSleep(t)
	forgetDeck(t, user)
	c := user.Character
	orig := c.Position
	t.Cleanup(func() { c.Position = orig })
	c.Items = []items.Item{items.New(edqBreadId), items.New(edqTeaId)}
	c.PotionItems = []items.Item{items.New(edqTonicId)}
	withCompanions(t, user, characters.CompanionInfo{MobId: 9902, Name: "Gravelfist", SourceType: characters.CompanionConjured})
	seen := map[string]bool{}
	check := func(deckState string) {
		roots := homeRoots(&buttons.Context{User: user, Room: room, State: deckState, Deck: uprightDeck})
		require.Empty(t, oneHomeViolations(roots), deckState)
		for _, cmd := range []string{`rest`, `sit`, `sleep`, `stand`, `wake`, `eat`, `drink`, `quaff`, `companion`, `dismiss`} {
			if len(roots[cmd]) > 0 {
				seen[cmd] = true
			}
		}
	}
	setCombatPositionParallel(c, position.Standing)
	check(buttons.StateOf(user))
	c.Position = position.NewMachine()
	require.NoError(t, c.Position.TransitionToSitting(state.TransitionReason{Trigger: "test"}))
	check(buttons.StateOf(user))
	setCombatPositionParallel(c, position.Standing)
	fallAsleep(t, user)
	check(buttons.StateOf(user))
	runLine(t, user, "wake")
	// fightKit's fight without its kit: its healing potion rebuilds the
	// conditions registry seedAllRegistries seeded, which edqScene's and
	// seedSleep's own seeds replaced; the bandolier's tonic is the potion.
	fight(t, user)
	engageFoe(t, user, 100)
	setCombatPositionParallel(c, position.Prone)
	require.Equal(t, buttons.StateCombat, buttons.StateOf(user), "premise: a real fight")
	check(buttons.StateCombat)
	for _, cmd := range []string{`sleep`, `stand`, `wake`, `eat`, `drink`, `quaff`, `companion`, `dismiss`} {
		require.True(t, seen[cmd], "%s was walked", cmd)
	}
	require.True(t, seen[`rest`] || seen[`sit`], "rest (or sit, after alias expansion) was walked")
}

// Guard 6 can fail: a command under two fixed trees is named.
func TestButtons_OneHomeGuardCanFail(t *testing.T) {
	cleanup := seedAllRegistries()
	defer cleanup()
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	t.Cleanup(buttons.RegisterForTest(attackProbe("look #100")))
	ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck}
	require.Equal(t, []string{"look is reachable under attack and interact"}, oneHomeViolations(homeRoots(ctx)))
}

// itemsProbe stands in for Items in the exception's can-fail tests: one
// item opening a level whose items run lines, so they sit on an Items item
// level as an item's actions do.
func itemsProbe(lines ...string) buttons.FuncProvider {
	return buttons.FuncProvider{SlotName: buttons.RoleItems,
		FaceFunc: func(*buttons.Context) (buttons.Face, bool) { return buttons.Face{Label: "Items", Opens: true}, true },
		LevelFunc: func(_ *buttons.Context, d buttons.Descriptor) (buttons.LevelFace, bool) {
			if len(d.Path) == 0 {
				return buttons.LevelFace{Items: []buttons.Item{{Key: `thing`, Label: `Thing`, Opens: true, Sub: `thing`}}}, true
			}
			lf := buttons.LevelFace{}
			for i, line := range lines {
				lf.Items = append(lf.Items, buttons.Item{Key: fmt.Sprintf(`a%d`, i), Label: fmt.Sprintf(`Act %d`, i), Line: line})
			}
			return lf, true
		}}
}

// R16's exception (spec 3b section 3.2) can fail: Give is not on its closed
// list, so Give on an Items item level counts against Give's one home; a
// listed verb there does not.
func TestButtons_ItemsExceptionLeavesGiveCounted(t *testing.T) {
	cleanup := seedAllRegistries()
	defer cleanup()
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	t.Cleanup(buttons.RegisterForTest(attackProbe("give ration #100")))
	t.Cleanup(buttons.RegisterForTest(itemsProbe("give ration #100", "look #100")))
	ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck}
	require.Equal(t, []string{"give is reachable under attack and items"}, oneHomeViolations(homeRoots(ctx)))
}

// The exception is only for Items' item levels: a listed verb with a second
// home elsewhere (Attack and Interact both looking) still fails.
func TestButtons_ItemsExceptionLeavesASecondHomeElsewhere(t *testing.T) {
	cleanup := seedAllRegistries()
	defer cleanup()
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	t.Cleanup(buttons.RegisterForTest(attackProbe("look #100")))
	t.Cleanup(buttons.RegisterForTest(itemsProbe("look #100")))
	ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck}
	require.Equal(t, []string{"look is reachable under attack and interact"}, oneHomeViolations(homeRoots(ctx)))
}

// The exception is only for Items' item levels: the Items cell's own tap
// running a listed verb counts.
func TestButtons_ItemsExceptionLeavesTheCellItself(t *testing.T) {
	cleanup := seedAllRegistries()
	defer cleanup()
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	t.Cleanup(buttons.RegisterForTest(buttons.FuncProvider{SlotName: buttons.RoleItems,
		FaceFunc: func(*buttons.Context) (buttons.Face, bool) { return buttons.Face{Label: "Items"}, true },
		LineFunc: func(*buttons.Context, bool) (string, bool) { return "look #100", true }}))
	ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck}
	require.Equal(t, []string{"look is reachable under interact and items"}, oneHomeViolations(homeRoots(ctx)))
}

// Plan 3b-2c, guard 6 on the real Items: walked with something in every
// place (including Readable, Usable, Salvageable, Drink), a floor item to
// take, in a storage room, free, in a fight, and empty-handed (Inv ->
// inventory), each command Items runs has one home but for the exception's
// verbs. Take out's get from the bandolier or the bag is the exception's by
// its form, so get keeps its one home, Interact; Store's storage add
// likewise leaves storage with Interact.
func TestButtons_ItemsCommandsHaveOneHome(t *testing.T) {
	user, room, put := heldScene(t)
	addSkeleton(t, room, 100)
	room.IsStorage = true
	put([]items.Item{items.New(heldBracerId)},
		[]items.Item{items.New(testTonicId), items.New(heldFlaskId)},
		[]items.Item{items.New(testRationId)},
		[]items.Item{items.New(testRationId), items.New(testSellItemId), items.New(heldLetterId), items.New(heldWhetId), items.New(heldScrapId), items.New(heldAleId)})
	floor := items.New(testRationId)
	room.AddItem(floor, false)
	t.Cleanup(func() { room.RemoveItem(floor, false) })
	roots := homeRoots(&buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck})
	for _, cmd := range []string{`drop`, `equip`, `read`, `remove`, `stash`, `use`} {
		require.Equal(t, map[string]bool{buttons.RoleItems: true}, roots[cmd], cmd)
	}
	require.Equal(t, map[string]bool{buttons.RoleInteract: true}, roots[`get`], "premise: the floor item's Get was walked")
	require.Equal(t, map[string]bool{buttons.RoleInteract: true}, roots[`storage`], "premise: Interact's Storage was walked")
	require.Empty(t, oneHomeViolations(roots), "free")

	// Empty-handed: RoleItems emits "inventory" at top level, which is its sole home.
	put(nil, nil, nil, nil)
	emptyRoots := homeRoots(&buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck})
	require.Equal(t, map[string]bool{buttons.RoleItems: true}, emptyRoots[`inventory`], "inventory homed solely under RoleItems")
	require.Empty(t, oneHomeViolations(emptyRoots), "empty-handed")

	put([]items.Item{items.New(heldBracerId)}, []items.Item{items.New(testTonicId), items.New(heldFlaskId)},
		[]items.Item{items.New(testRationId)}, []items.Item{items.New(testRationId), items.New(testSellItemId)})
	fight(t, user)
	roots = homeRoots(&buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck})
	require.Contains(t, roots, `quaff`, "premise: the fight walk reached Items' Quaff or Recover's")
	require.Empty(t, oneHomeViolations(roots), "in a fight")
}

// Store's exception is its form alone: storage remove (Interact > Storage >
// Take out's) on an Items item level counts against storage's one home.
func TestButtons_ItemsExceptionLeavesAStorageRemoveCounted(t *testing.T) {
	cleanup := seedAllRegistries()
	defer cleanup()
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	t.Cleanup(buttons.RegisterForTest(attackProbe("storage remove x")))
	t.Cleanup(buttons.RegisterForTest(itemsProbe("storage remove x", "storage add x")))
	ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck}
	require.Equal(t, []string{"storage is reachable under attack and items"}, oneHomeViolations(homeRoots(ctx)))
}

// Take out's exception is its form alone: a get from the floor on an Items
// item level counts against Get's one home.
func TestButtons_ItemsExceptionLeavesAFloorGetCounted(t *testing.T) {
	cleanup := seedAllRegistries()
	defer cleanup()
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	t.Cleanup(buttons.RegisterForTest(attackProbe("get ration")))
	t.Cleanup(buttons.RegisterForTest(itemsProbe("get ration", "get ration from bag")))
	ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck}
	require.Equal(t, []string{"get is reachable under attack and items"}, oneHomeViolations(homeRoots(ctx)))
}

// Guard 6 can fail through a long press: a top-level button that opens a
// level on a tap and runs a line on a long press is counted.
func TestButtons_OneHomeGuardCountsALongPressOnAnOpeningButton(t *testing.T) {
	cleanup := seedAllRegistries()
	defer cleanup()
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	t.Cleanup(buttons.RegisterForTest(buttons.FuncProvider{SlotName: buttons.RoleAttack,
		FaceFunc: func(*buttons.Context) (buttons.Face, bool) {
			return buttons.Face{Label: "Attack", Opens: true, Long: true}, true
		},
		LineFunc: func(_ *buttons.Context, long bool) (string, bool) { return "look #100", long }}))
	ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck}
	require.Equal(t, []string{"look is reachable under attack and interact"}, oneHomeViolations(homeRoots(ctx)))
}

// Guard 6 can fail through a shortcut item: an Interact item marked
// shortcut that names no kind from the closed list cannot hide Attack's
// command (it is refused as the level builds).
func TestButtons_OneHomeGuardRefusesAShortcutItemWithNoKind(t *testing.T) {
	cleanup := seedAllRegistries()
	defer cleanup()
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	interact := lookAtEverything()
	looks := interact.LevelFunc
	interact.LevelFunc = func(ctx *buttons.Context, d buttons.Descriptor) (buttons.LevelFace, bool) {
		lf, ok := looks(ctx, d)
		lf.Items = append(lf.Items, buttons.Item{Label: "Attack", Home: buttons.HomeShortcut, Line: "attack #100"})
		return lf, ok
	}
	t.Cleanup(buttons.RegisterForTest(interact))
	t.Cleanup(buttons.RegisterForTest(attackProbe("attack #100")))
	ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck}
	require.PanicsWithError(t,
		`buttons: interact level item "Attack" is a shortcut and needs a kind from ShortcutKinds, got ""`,
		func() { homeRoots(ctx) })
}

// Guard 6, shortcuts: the closed list of shortcut providers (R16). Register
// and RegisterForTest refuse a provider outside it (checkProvider), and a
// level refuses a shortcut item outside it as it builds (checkItem).
func TestButtons_ShortcutKindsAreTheClosedList(t *testing.T) {
	require.Equal(t, map[string]bool{"combat-move": true, "contextual": true, "dropped-condition": true,
		"hint": true, "cancel": true, "stand": true}, buttons.ShortcutKinds)
}

// Guard 6 in a fight (plan 3c): target, the moves and Cancel each have one
// fixed home, Attack's tree (Break off was removed, O16); Flee's is its own cell
// ("Combat: Flee"); stomp, knee and tailsweep have no button (K4). The
// combat cells that bring them forward are shortcuts, which the walk skips.
func TestButtons_EachCommandHasOneHomeInAFight(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	fightKit(t, user)
	castSpell(t, user)
	addSkeleton(t, room, 101)
	engageFoe(t, user, 101) // two foes: the tap opens the target pick
	roots := homeRoots(interactCtx(user, room))
	for cmd, root := range map[string]string{`target`: buttons.RoleAttack, `fire`: buttons.RoleAttack,
		`cancel`: buttons.RoleAttack, `flee`: buttons.CellFlee} {
		require.Equal(t, map[string]bool{root: true}, roots[cmd], "%s has one fixed home", cmd)
	}
	require.NotContains(t, roots, `break`, "break is gone (O16)")
	for _, variant := range []string{`stomp`, `knee`, `tailsweep`} {
		require.NotContains(t, roots, variant, "%s is Kick's or Trip's, never a button (K4)", variant)
	}
	require.Empty(t, oneHomeViolations(roots))
}

// Guard 6, the closed list in a fight (R16, plan 3c K2): every combat cell
// shown is a shortcut whose provider names its kind from ShortcutKinds,
// except Flee, a fixed button with no kind; every combat cell's provider is
// registered with that kind, shown or not.
func TestButtons_CombatCellsAreShortcutsButFlee(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	fightKit(t, user)
	castSpell(t, user)
	providers := buttons.Providers()
	for slot, kind := range combatCellKinds {
		p := providers[slot]
		require.NotNil(t, p, "%s has a provider", slot)
		require.Equal(t, kind, p.Kind(), "%s's kind", slot)
		if kind != `` {
			require.True(t, buttons.ShortcutKinds[kind], "%s: %q is on the closed list", slot, kind)
		}
	}
	seen := map[string]bool{}
	buttons.Walk(interactCtx(user, room), func(v buttons.Visit) {
		if _, combat := combatCellKinds[v.Root]; !combat || v.Level != nil {
			return
		}
		seen[v.Root] = true
		want := buttons.HomeShortcut
		if v.Root == buttons.CellFlee {
			want = buttons.HomeFixed
		}
		require.Equal(t, want, v.RootHome, "%s's home", v.Root)
	})
	for _, slot := range []string{buttons.CellFlee, buttons.CellMove1, buttons.CellContext1, buttons.CellContext2} {
		require.True(t, seen[slot], "premise: %s shows (Flee; fire; Cancel and the potion, K9)", slot)
	}
}

// Guard 6, plan 3e M9: out of a fight, while the player sits, Stand comes
// forward in its cell as a shortcut whose provider names the "stand" kind
// from the closed list; the walk skips it, so stand's one fixed home is
// More > Recover's posture row (plan 3b-1b), and no command has two.
func TestButtons_StandIsAShortcutWhileSeated(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	sitDown(t, user)
	p := buttons.Providers()[buttons.CellStand]
	require.NotNil(t, p, "the stand cell has a provider")
	require.True(t, buttons.ShortcutKinds[p.Kind()], "%q is on the closed list", p.Kind())
	ctx := interactCtx(user, room)
	require.Equal(t, buttons.StateFree, ctx.State, "premise: seated is the free state")
	stand := false
	buttons.Walk(ctx, func(v buttons.Visit) {
		if v.Root == buttons.CellStand && v.Level == nil {
			stand = true
			require.Equal(t, buttons.HomeShortcut, v.RootHome)
		}
	})
	require.True(t, stand, "premise: the stand cell shows while seated")
	roots := homeRoots(interactCtx(user, room))
	require.Contains(t, roots, `stand`, "stand's fixed home is More > Recover's posture row (plan 3b-1b)")
	require.Empty(t, oneHomeViolations(roots))
}

// Guard 6, plan 3c K11: out of a fight, while the player casts in a room
// with no other exits, Cancel comes forward in the acting cell as a cancel
// shortcut, and its one fixed home is still Attack's long level.
func TestButtons_CancelHasOneHomeWhileActing(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	castSpell(t, user)
	ctx := interactCtx(user, room)
	require.Equal(t, buttons.StateFree, ctx.State, "premise: casting is the free state")
	acting := false
	buttons.Walk(ctx, func(v buttons.Visit) {
		if v.Root == buttons.CellActing && v.Level == nil {
			acting = true
			require.Equal(t, buttons.HomeShortcut, v.RootHome)
		}
	})
	require.True(t, acting, "premise: room 1's only exit is north, a T exit, so the acting cell shows (K11)")
	roots := homeRoots(interactCtx(user, room))
	require.Equal(t, map[string]bool{buttons.RoleAttack: true}, roots[`cancel`])
	require.Empty(t, oneHomeViolations(roots))
}
