package usercommands

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/crafting"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/gamelock"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mutations"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/awareness"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// touchScene is one of spec section 11's fixtures, as plan 3a-2 builds it.
type touchScene struct {
	name  string
	setup func(t *testing.T, user *users.UserRecord, room *rooms.Room)
	// succeed are line prefixes that must run without a refusal in this
	// scene (P20), in this order; every other line must only parse and name
	// its object.
	succeed []string
	// offers are line prefixes some button must press to (walked, not run),
	// so a scene that loses the action it was built for fails.
	offers []string
	sr     bool // a screen reader connection (D30)
}

// touchScenes are 3a-2's share of the fixture list.
var touchScenes = []touchScene{
	// Consider and search share the special-move timer (refusal.Cooldown), so
	// one scene can run only one of them; consider runs in the fight scene.
	{name: "an NPC room", setup: func(t *testing.T, _ *users.UserRecord, _ *rooms.Room) {
		talkative(t, 100)
	}, succeed: []string{"look #100", "search", "look"}},
	{name: "a fight with two foes", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
		addSkeleton(t, r, 101)
		fight(t, u)
	}, succeed: []string{"consider #101", "look #101"}},
	{name: "a forge", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
		forgeRecipe(t, u)
		// The materials, so the recipe is live and craft runs (review M10).
		carry(t, u, items.Item{ItemId: 90003, Spec: &items.ItemSpec{ItemId: 90003, Name: "iron ore", Type: items.Object, ComponentTag: "ore"}})
		r.Station = "forge"
		t.Cleanup(func() { r.Station = "" })
	}, succeed: []string{"craft Test Bar"}},
	{name: "a Walking Chrysalis enchanter", setup: func(t *testing.T, u *users.UserRecord, _ *rooms.Room) {
		forgeRecipe(t, u)
		t.Cleanup(mutations.SeedMutationsForTest(map[string]*mutations.MutationSpec{
			"walking-chrysalis": {Pros: []mutations.MutationEffect{{Type: "flag", Target: "portable-workshop"}}}}))
		u.Character.Mutations = map[string]int{"walking-chrysalis": 1}
	}, offers: []string{"craft Test Bar"}},
	// The spec's "a shop with two merchants" is a shop with one: no room
	// holds two (owner ruling R23, held by the content guard of Task 9).
	{name: "a shop", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
		shopkeeper(t, r, 102, "Ana")
		u.Character.Gold = 1000
		carry(t, u, items.New(10001))
	}, offers: []string{"sell !", "appraise !", "offer !"}, succeed: []string{"list", "buy "}},
	{name: "a bank", setup: func(t *testing.T, _ *users.UserRecord, r *rooms.Room) {
		r.IsBank = true
		t.Cleanup(func() { r.IsBank = false })
	}, succeed: []string{"bank"}},
	{name: "two same-stem corpses, one removed", setup: func(t *testing.T, _ *users.UserRecord, r *rooms.Room) {
		orig := r.Corpses
		t.Cleanup(func() { r.Corpses = orig })
		r.AddCorpse(rooms.Corpse{MobId: 1, Character: characters.Character{Name: "Skeleton"}, Loot: rooms.Container{Gold: 3}})
		r.AddCorpse(rooms.Corpse{MobId: 1, Character: characters.Character{Name: "Skeleton"}, Loot: rooms.Container{Gold: 3}})
	}, offers: []string{"look corpse!", "loot corpse!", "salvage corpse!"}, succeed: []string{"assess corpse!"}},
	{name: "a player corpse", setup: func(t *testing.T, _ *users.UserRecord, r *rooms.Room) {
		orig := r.Corpses
		t.Cleanup(func() { r.Corpses = orig })
		r.AddCorpse(rooms.Corpse{UserId: 2, Character: characters.Character{Name: "Bobrick"}})
	}, succeed: []string{"assess corpse!"}},
	{name: "a thief", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
		u.Character.SetSkill(string(skills.Skullduggery), 3)
		t.Cleanup(func() { u.Character.SetSkill(string(skills.Skullduggery), 0) })
		orig := r.Containers
		t.Cleanup(func() { r.Containers = orig })
		r.Containers = map[string]rooms.Container{"iron chest": {Lock: gamelock.Lock{Difficulty: 5}}}
		carry(t, u, items.New(10001))
		// Pick lock and Defuse show only with the tools their commands need (M3).
		carry(t, u, items.Item{ItemId: 90001, Spec: &items.ItemSpec{ItemId: 90001, Name: "lockpicks", Type: items.Lockpicks}})
		carry(t, u, items.Item{ItemId: 90002, Spec: &items.ItemSpec{ItemId: 90002, Name: "Basic Disarm Kit", Type: items.Object}})
	}, offers: []string{`picklock "iron chest"`, "defuse iron chest", "steal #100", "plant !", "give !"}},
	{name: "a forage biome", setup: func(t *testing.T, _ *users.UserRecord, r *rooms.Room) {
		t.Cleanup(rooms.SeedBiomesForTest(map[string]*rooms.BiomeInfo{"forest": {BiomeId: "forest"}}))
		orig := r.Biome
		t.Cleanup(func() { r.Biome = orig })
		r.Biome = "forest"
	}, succeed: []string{"forage"}},
	{name: "a storage room", setup: func(t *testing.T, _ *users.UserRecord, r *rooms.Room) {
		r.IsStorage = true
		t.Cleanup(func() { r.IsStorage = false })
	}, offers: []string{"stow"}, succeed: []string{"storage"}},
	// Guard 7's label half on a built level (B5): two things of one name in
	// Get's pick must not read alike.
	{name: "two swords on the floor", setup: func(t *testing.T, _ *users.UserRecord, r *rooms.Room) {
		a, b := items.New(10001), items.New(10001)
		r.AddItem(a, false)
		r.AddItem(b, false)
		t.Cleanup(func() { r.RemoveItem(a, false); r.RemoveItem(b, false) })
	}, offers: []string{"get all"}, succeed: []string{"get !"}},
	// The asleep player is guard 5's (TestTouchGuard_ASleeperSeesNoInteract):
	// asleep, Interact's cell is empty and nothing opens (owner ruling R22),
	// so it has no buttons to round-trip here.
	// Folded (D30): Look's tap is the first item of its long level, so the
	// walk reaches "look" and the long level's "look #100" with no long press.
	{name: "a screen reader in the NPC room", sr: true, offers: []string{"look #100"}, succeed: []string{"look"}},
}

// putAsleep puts u to sleep with wake_sight_test's sleep condition, seeded
// here (a reseed replaces the registry; seedAllRegistries restores it).
func putAsleep(t *testing.T, u *users.UserRecord) {
	t.Helper()
	t.Cleanup(conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		wakeSightSleepId: {ConditionId: wakeSightSleepId, Name: "Test Sleep", RoundInterval: 1, TriggerCount: 100,
			Flags: []conditions.Flag{conditions.Sleeping}}}))
	putToSleep(t, u.Character)
	require.Equal(t, buttons.StateAsleep, buttons.StateOf(u), "premise: asleep")
}

// sceneNamed is the scene of that name, so a test never leans on its index.
func sceneNamed(t *testing.T, name string) touchScene {
	t.Helper()
	for _, sc := range touchScenes {
		if sc.name == name {
			return sc
		}
	}
	t.Fatalf("no scene %q", name)
	return touchScene{}
}

// carry puts itm in u's backpack for the test.
func carry(t *testing.T, u *users.UserRecord, itm items.Item) {
	t.Helper()
	require.True(t, u.Character.StoreItem(itm), "premise: %s carried", itm.ShorthandId())
	t.Cleanup(func() { u.Character.RemoveItem(itm) })
}

// forgeRecipe teaches u an instant forge recipe needing one "ore" component
// (crafting.HasIngredients counts items by ItemSpec.ComponentTag,
// internal/crafting/crafting.go:267-293); the forge scene carries the ore,
// the Walking Chrysalis scene does not, so both a live and a dimmed recipe
// are walked. TimeRounds 0 and a SuccessMessage are craftQuestRecipe's
// (quest_command_success_engine_test.go): the craft completes at once.
func forgeRecipe(t *testing.T, u *users.UserRecord) {
	t.Helper()
	crafting.RegisterRecipeForTest(&crafting.RecipeSpec{RecipeId: "t-bar", Name: "Test Bar", Skill: "smithing", Station: "forge",
		TimeRounds: 0, SuccessMessage: "You finish your work.",
		Ingredients: []crafting.RecipeIngredient{{ItemTag: "ore", Quantity: 1}}, Output: crafting.RecipeOutput{ItemId: 10001, Quantity: 1}})
	t.Cleanup(func() { crafting.UnregisterRecipeForTest("t-bar") })
	u.Character.KnownRecipes = map[string]int{"t-bar": 1}
}

// pressedLine is one pressable button Walk found and what its press gave.
type pressedLine struct {
	ref, line string
	dim       bool
	depth     int
}

// walkScene walks sc's deck and presses every item, returning the lines. The
// deck reports six characters a cell line, as the web client does (B24), so
// every label is shortened as a phone shows it.
func walkScene(t *testing.T, sc touchScene, user *users.UserRecord, room *rooms.Room) []pressedLine {
	t.Helper()
	deck := uprightDeck
	deck.CellChars = 6
	ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: deck, ScreenReader: sc.sr}
	var out []pressedLine
	buttons.Walk(ctx, func(v buttons.Visit) {
		require.LessOrEqual(t, v.Depth, buttons.MaxDepth, "%s: guard 4, at most three levels", sc.name)
		if v.Depth >= 2 {
			require.NotNil(t, v.Level.Back, "%s: guard 4, Back from the second level", sc.name)
		}
		if v.Level != nil {
			// Guard 7, labels (B5): no two items of one built level read alike.
			seen := map[string]bool{}
			for _, b := range v.Level.Items {
				require.False(t, seen[b.Label], "%s: guard 7, two items of one level both read %q", sc.name, b.Label)
				seen[b.Label] = true
			}
		}
		if sc.sr {
			require.False(t, v.Button.Long, "%s: D30, no long press for a screen reader", sc.name)
		}
		if v.Item == nil || v.Item.Opens || v.Root != buttons.RoleInteract {
			return
		}
		res := v.Press(false)
		require.True(t, res.OK, "%s: %q must press", sc.name, v.Item.Line)
		out = append(out, pressedLine{ref: v.Item.Ref, line: res.Line, dim: v.Item.Dim, depth: v.Depth})
	})
	return out
}

// namesRef reports whether line names ref as one of its words (a quoted
// two-word name counts as named).
func namesRef(line, ref string) bool {
	if ref == `` {
		return true
	}
	return strings.Contains(line, ` `+ref) || strings.Contains(line, ` "`+ref+`"`)
}

// buysFromTheOneMerchant is decision B11's one line that does not name the
// object its button is bound to: a Buy row is bound to the dealer (so it is
// stale once the dealer is not seen clearly) and runs "buy <row>", which
// deals with the room's merchant as typing does (owner ruling R23). It holds
// only for a buy line bound to the room's only merchant, a mob, with no
// merchant player here.
func buysFromTheOneMerchant(room *rooms.Room, l pressedLine) bool {
	verb, _ := SplitInput(l.line)
	mobs := room.GetMobs(rooms.FindMerchant)
	return verb == `buy` && len(mobs) == 1 && len(room.GetPlayers(rooms.FindMerchant)) == 0 &&
		l.ref == `#`+strconv.Itoa(mobs[0])
}

// runLine runs line as a button line and returns the queued messages.
func runLine(t *testing.T, user *users.UserRecord, line string) []string {
	t.Helper()
	events.DrainQueuedMessagesForTest(user.UserId)
	verb, rest := SplitInput(line)
	handled, err := TryCommand(verb, rest, user.UserId, events.CmdTyped|events.CmdButton)
	require.NoError(t, err, line)
	require.True(t, handled, line)
	return events.DrainQueuedMessagesForTest(user.UserId)
}

// Guard 1 (spec section 11, P20) and guard 4 with the real Interact: in each
// scene every pressable button resolves through the real press path to a
// line the parser takes (as a button line) that names the object the button
// showed (D17); the scene's own lines run without a refusal; no level is
// deeper than three and every second level has Back.
func TestTouchGuard_EveryInteractButtonRoundTrips(t *testing.T) {
	for _, sc := range touchScenes {
		t.Run(sc.name, func(t *testing.T) {
			t.Cleanup(seedAllRegistries())
			user, room := getTestUserAndRoom(t)
			t.Cleanup(func() { buttons.Forget(user.UserId) })
			if sc.setup != nil {
				sc.setup(t, user, room)
			}
			lines := walkScene(t, sc, user, room)
			require.NotEmpty(t, lines, "premise: the scene offers buttons")
			for _, want := range append(append([]string{}, sc.offers...), sc.succeed...) {
				require.True(t, slices.ContainsFunc(lines, func(l pressedLine) bool { return strings.HasPrefix(l.line, want) }),
					"%s: premise: a button runs %q", sc.name, want)
			}
			for _, l := range lines {
				require.True(t, isKnownButtonLine(user, room, l.line), "%q must be a line the parser accepts", l.line)
				require.True(t, namesRef(l.line, l.ref) || buysFromTheOneMerchant(room, l), "%q must name %q", l.line, l.ref)
			}
			for _, want := range sc.succeed {
				found := false
				for _, l := range lines {
					if l.line != want && !strings.HasPrefix(l.line, want) {
						continue
					}
					found = true
					for _, msg := range runLine(t, user, l.line) {
						require.False(t, isRefused(msg), "%s: %q was refused: %q", sc.name, l.line, msg)
					}
					break
				}
				require.True(t, found, "%s: premise: a button runs %q", sc.name, want)
			}
		})
	}
}

// Guard 1's stale half: in the two-corpse scene the older corpse is removed
// by index after the level was built; its button is stale and the other's
// still presses (D16).
func TestTouchGuard_ARemovedCorpsesButtonIsStale(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	sceneNamed(t, "two same-stem corpses, one removed").setup(t, user, room)
	gone, kept := room.Corpses[len(room.Corpses)-2].ShorthandId(), room.Corpses[len(room.Corpses)-1].ShorthandId()
	ctx := interactCtx(user, room)
	lv := buttons.Open(ctx, buttons.RoleId(user.UserId, buttons.RoleInteract), 1, false).Level
	var loot string
	for _, b := range lv.Items {
		if b.Label == "Loot" {
			loot = b.Id
		}
	}
	require.NotEmpty(t, loot, "premise: two lootable corpses give a Loot pick")
	pick := buttons.Open(ctx, loot, 2, false).Level
	ids := map[string]string{}
	for _, b := range pick.Items {
		ids[b.Aria] = b.Id
	}
	require.Len(t, ids, 2, "premise: one button per corpse")
	removeCorpseByIndex(room, gone)
	stale, live := 0, 0
	for _, id := range ids {
		if res := buttons.Press(ctx.Fresh(), id, false); res.OK {
			require.Contains(t, res.Line, kept)
			live++
		} else {
			stale++
		}
	}
	require.Equal(t, 1, stale, "the removed corpse's button is stale")
	require.Equal(t, 1, live)
}

// Guard 1's stay half: a three-item floor, Get's pick pressed twice. Each
// press runs, the level refreshes after its line (P1), and the second press
// takes the second item.
func TestTouchGuard_AThreeItemFloorPressedTwiceInAStayLevel(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	swords := []items.Item{items.New(10001), items.New(10001), items.New(10001)}
	for _, s := range swords {
		room.AddItem(s, false)
	}
	t.Cleanup(func() {
		for _, s := range swords {
			room.RemoveItem(s, false)
		}
	})
	ctx := interactCtx(user, room)
	lv := buttons.Open(ctx, buttons.RoleId(user.UserId, buttons.RoleInteract), 1, false).Level
	var get string
	for _, b := range lv.Items {
		if b.Label == "Get" {
			get = b.Id
		}
	}
	pick := buttons.Open(ctx, get, 2, false).Level
	require.True(t, pick.Stay)
	require.Len(t, pick.Items, 4, "premise: three swords and All")
	for round := range 2 {
		res := buttons.Press(ctx.Fresh(), pick.Items[0].Id, false)
		require.True(t, res.OK && res.Stay, "round %d", round)
		runLine(t, user, res.Line)
		buttons.NoteStay(user.UserId)
		refreshed, ok := buttons.RefreshStay(ctx.Fresh())
		require.True(t, ok)
		require.False(t, refreshed.Reset)
		pick = refreshed.Level
		require.Equal(t, 2, pick.Seq, "the refresh keeps the first seq (P1)")
	}
	require.Len(t, pick.Items, 2, "one sword left, and All")
}

// Guard 4 (spec: "added or removed"): one creature arriving or leaving moves
// no other item. Every Skeleton has something to say, so Talk is a pick.
func TestTouchGuard_ItemsKeepTheirCellsWhenACreatureComesOrGoes(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	addSkeleton(t, room, 101)
	talkative(t, 100, 101)
	ctx := interactCtx(user, room)
	// talkCells opens Interact, then Talk's pick, and maps each pick's line
	// (stable, unlike its "#N" label) to its cell.
	talkCells := func(seq int) map[string]int {
		top := buttons.Open(ctx.Fresh(), buttons.RoleId(user.UserId, buttons.RoleInteract), seq, false).Level
		var talk string
		for _, b := range top.Items {
			if b.Label == "Talk" {
				talk = b.Id
			}
		}
		require.NotEmpty(t, talk, "premise: two creatures give a Talk pick")
		pick := buttons.Open(ctx.Fresh(), talk, seq+1, false).Level
		out := map[string]int{}
		for _, b := range pick.Items {
			out[buttons.Press(ctx.Fresh(), b.Id, false).Line] = b.Cell
		}
		return out
	}
	before := talkCells(1)
	require.Len(t, before, 2, "premise: two creatures are offered")
	addSkeleton(t, room, 102)
	talkative(t, 102)
	after := talkCells(3)
	require.Len(t, after, 3, "premise: the third creature is offered")
	for line, cell := range before {
		require.Equal(t, cell, after[line], "%s kept its cell", line)
	}
	// The removal half: the middle Skeleton leaves. Its twins renumber
	// ("Skeleton #2" is now 102), and neither moves into the cell 101 left.
	room.RemoveMob(101)
	gone := talkCells(5)
	require.Len(t, gone, 2, "premise: two creatures are offered")
	require.NotContains(t, gone, "talk #101")
	for line, cell := range gone {
		require.Equal(t, after[line], cell, "%s kept its cell when another left", line)
	}
}

// sightScene is one of guard 5's cases: what it hides and from whom.
type sightScene struct {
	name   string
	setup  func(t *testing.T, user *users.UserRecord, room *rooms.Room)
	hidden []string // refs no button may name
	none   []string // action keys that must not show
	names  []string // words no label or aria anywhere on the deck may hold (review I5)
}

// deckWords is every label and aria the deck shows user: the top, every
// level Walk reaches, and each level's Back.
func deckWords(t *testing.T, user *users.UserRecord, room *rooms.Room) []string {
	t.Helper()
	ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck}
	var out []string
	buttons.Walk(ctx, func(v buttons.Visit) {
		out = append(out, v.Button.Label, v.Button.Aria)
		if v.Level != nil && v.Level.Back != nil {
			out = append(out, v.Level.Back.Label, v.Level.Back.Aria)
		}
	})
	return out
}

// concealChar hides c from anyone without see-hidden, on a fresh awareness
// machine (shop_wake_test's hideForTest is this for a player).
func concealChar(t *testing.T, c *characters.Character) {
	t.Helper()
	c.Awareness = awareness.NewMachine()
	r := state.TransitionReason{Trigger: "touch_guard"}
	require.NoError(t, c.Awareness.TransitionToConcealing(awareness.ConcealingData{}, r))
	c.Awareness.ResolveConcealment(true, r)
	require.True(t, c.IsHidden(), "premise: hidden")
}

// setLamp sets room's lamp, with no sky light (the seeded room takes some),
// and checks the sight it gives user.
func setLamp(t *testing.T, user *users.UserRecord, room *rooms.Room, lamp int, want messaging.SightDecision) {
	t.Helper()
	sky, orig := room.SkyLight, room.Lamp
	t.Cleanup(func() { room.SkyLight, room.Lamp = sky, orig })
	room.SkyLight, room.Lamp = rooms.SkyLightPtr(0), rooms.LampPtr(lamp)
	require.Equal(t, want, messaging.ParticipantSight(user.Character, room), "premise: sight")
}

// Guard 5 (spec section 11) and P28 with the real Interact: what the player
// cannot see yields no button.
func TestTouchGuard_WhatCannotBeSeenYieldsNoButton(t *testing.T) {
	for _, sc := range []sightScene{
		{name: "a hidden creature", setup: func(t *testing.T, _ *users.UserRecord, _ *rooms.Room) {
			concealChar(t, &mobOf("#100").Character)
		}, hidden: []string{"#100"}, none: []string{"talk", "consider"}},
		{name: "a creature in the dark", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
			setLamp(t, u, r, 0, messaging.SightNone)
		}, hidden: []string{"#100", "@2"}, none: []string{"talk", "consider", "give"}},
		{name: "a sneaking player", setup: func(t *testing.T, _ *users.UserRecord, _ *rooms.Room) {
			concealChar(t, users.GetByUserId(2).Character)
		}, hidden: []string{"@2"}, names: []string{"Bobrick"}},
		{name: "an NPC seen as a shape", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
			talkative(t, 100)
			setLamp(t, u, r, 30, messaging.SightShapes)
		}, none: []string{"talk", "give", "steal"}, names: []string{"Skeleton", "Bobrick"}},
		{name: "a merchant in the dark", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
			shopkeeper(t, r, 102, "Ana")
			setLamp(t, u, r, 30, messaging.SightShapes)
		}, none: []string{"shop"}, names: []string{"Ana"}},
		// R23 section, review C2: MerchantHere ignores perception, so a
		// hidden merchant in a lit room must not make Shop appear.
		{name: "a hidden merchant yields no Shop", setup: func(t *testing.T, _ *users.UserRecord, r *rooms.Room) {
			ana := shopkeeper(t, r, 102, "Ana")
			concealChar(t, &ana.Character)
		}, hidden: []string{"#102"}, none: []string{"shop"}, names: []string{"Ana"}},
		// Review I5: a concealed player shadowing the viewer. The viewer may
		// sense pursuit (actions.ShadowSenseRoll), but no button names who.
		{name: "a shadowing player", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
			bob := users.GetByUserId(2)
			concealChar(t, bob.Character)
			res := actions.Shadow(actions.NewUserActorInRoom(bob, r), actions.ShadowOptions{TargetUserId: u.UserId})
			require.True(t, res.Succeeded, "premise: Bobrick shadows the viewer: %+v", res)
			t.Cleanup(func() { actions.DropShadow(bob.Character) })
		}, hidden: []string{"@2"}, none: []string{"give"}, names: []string{"Bobrick"}},
		// Review I5: an item on the floor the viewer has not found (added
		// hidden) gets no Get.
		{name: "an unseen item", setup: func(t *testing.T, _ *users.UserRecord, r *rooms.Room) {
			hid := items.New(10001)
			r.AddItem(hid, true)
			t.Cleanup(func() { r.RemoveItem(hid, true) })
		}, none: []string{"get"}, names: []string{"Iron Sword"}},
		{name: "a hidden exit", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
			u.Character.SetSkill(string(skills.Skullduggery), 1)
			t.Cleanup(func() { u.Character.SetSkill(string(skills.Skullduggery), 0) })
			// Lockpicks, so Pick lock (and with it Open) would show for this
			// lock if the exit were not filtered (picklock's own gate, M3).
			carry(t, u, items.Item{ItemId: 90001, Spec: &items.ItemSpec{ItemId: 90001, Name: "lockpicks", Type: items.Lockpicks}})
			// Premise: the same thief at an ordinary locked exit gets Open, so
			// the hidden exit's missing Open is the secret filter's doing.
			r.Exits["east"] = exit.RoomExit{RoomId: 2, Lock: gamelock.Lock{Difficulty: 5}}
			require.Contains(t, interactItems(t, u, r), "open", "premise: an ordinary locked exit shows Open")
			delete(r.Exits, "east")
			addLockedSecretExit(t, r)
		}, none: []string{"open"}},
		{name: "a blinded player (P28)", setup: func(t *testing.T, u *users.UserRecord, _ *rooms.Room) {
			blindForSpeechTest(t, u)
		}, hidden: []string{"#100", "@2"}, none: []string{"talk", "consider"}},
		{name: "a locked container's contents (P28)", setup: func(t *testing.T, _ *users.UserRecord, r *rooms.Room) {
			orig := r.Containers
			t.Cleanup(func() { r.Containers = orig })
			r.Containers = map[string]rooms.Container{"chest": {Lock: gamelock.Lock{Difficulty: 5}, Items: []items.Item{items.New(10001)}}}
		}, none: []string{"container"}},
		{name: "an invisible creature (P28, B30)", setup: func(t *testing.T, _ *users.UserRecord, r *rooms.Room) {
			addSkeleton(t, r, 101)
			concealChar(t, &mobOf("#101").Character)
		}, hidden: []string{"#101"}},
	} {
		t.Run(sc.name, func(t *testing.T) {
			t.Cleanup(seedAllRegistries())
			user, room := getTestUserAndRoom(t)
			t.Cleanup(func() { buttons.Forget(user.UserId) })
			sc.setup(t, user, room)
			top := interactItems(t, user, room)
			for _, k := range sc.none {
				require.NotContains(t, top, k, "%s: no %s button", sc.name, k)
			}
			for _, l := range walkScene(t, touchScene{name: sc.name}, user, room) {
				for _, ref := range sc.hidden {
					require.False(t, namesRef(l.line, ref) && strings.Contains(l.line, ref), "%s: %q names %s", sc.name, l.line, ref)
				}
			}
			for _, w := range deckWords(t, user, room) {
				for _, n := range sc.names {
					require.NotContains(t, w, n, "%s: a label or aria names %s", sc.name, n)
				}
			}
		})
	}
}

// addLockedSecretExit adds an unfound, locked secret exit west of room.
func addLockedSecretExit(t *testing.T, room *rooms.Room) {
	t.Helper()
	room.Exits["west"] = exit.RoomExit{RoomId: 2, Secret: true, Lock: gamelock.Lock{Difficulty: 5}}
	t.Cleanup(func() { delete(room.Exits, "west") })
}

// Guard 5, owner ruling R22: asleep, Interact's cell is empty, nothing
// opens, a level opened before sleep is refused, and the deck names no one.
func TestTouchGuard_ASleeperSeesNoInteract(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	talkative(t, 100)
	awake := buttons.Open(interactCtx(user, room), buttons.RoleId(user.UserId, buttons.RoleInteract), 1, false)
	require.False(t, awake.Reset, "premise: awake, Interact opens")
	require.NotEmpty(t, awake.Level.Items, "premise: the level has items")
	require.Contains(t, strings.Join(deckWords(t, user, room), "|"), "Skeleton", "premise: awake, the deck names the Skeleton")
	awake = buttons.Open(interactCtx(user, room), buttons.RoleId(user.UserId, buttons.RoleInteract), 1, false)
	require.False(t, awake.Reset, "premise: reopened after the walk")

	putAsleep(t, user)
	ctx := interactCtx(user, room)
	top := buttons.BuildTop(ctx).Top
	require.NotEmpty(t, top, "premise: asleep, the deck still draws")
	for _, b := range top {
		require.NotEqual(t, "Interact", b.Aria, "no Interact button asleep")
	}
	require.False(t, buttons.Press(ctx, awake.Level.Items[0].Id, false).OK, "a level opened awake is refused asleep")
	require.True(t, buttons.Open(ctx, buttons.RoleId(user.UserId, buttons.RoleInteract), 2, false).Reset, "nothing opens asleep")
	for _, w := range deckWords(t, user, room) {
		require.NotContains(t, w, "Skeleton", "asleep, the deck names no one")
		require.NotContains(t, w, "Bobrick", "asleep, the deck names no one")
	}
}

// P28: a corpse below full sight still has Corpse (Assess at a shape), and
// its label is the hidden name.
func TestTouchGuard_ACorpseBelowFullSightKeepsAssess(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	orig := room.Corpses
	t.Cleanup(func() { room.Corpses = orig })
	room.AddCorpse(rooms.Corpse{MobId: 1, Character: characters.Character{Name: "Skeleton"}})
	setLamp(t, user, room, 30, messaging.SightShapes)
	acts := interactItems(t, user, room, "corpse")
	require.Contains(t, acts, "assess")
}

// Guard 5, decision B40: at shapes Consider lists every figure, a player
// and a creature alike, as "Figure #N" in VisibleLabels' one numbering
// (aimFigures' order, the order typed "2.figure" counts), so the list does
// not tell which figure is the player.
func TestTouchGuard_ConsiderAtShapesDoesNotTellAPlayerFromACreature(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	setLamp(t, user, room, 30, messaging.SightShapes)
	require.True(t, interactItems(t, user, room)["consider"].Opens, "premise: Bobrick and the Skeleton are two figures")
	pick := interactItems(t, user, room, "consider")
	require.Len(t, pick, 2, "the player is listed with the creature")
	words := []string{}
	for _, it := range pick {
		words = append(words, it.Label, it.Aria)
		require.Equal(t, messaging.SightShapes, it.Need, "one need for a player and a creature")
		require.False(t, it.Dim, "neither is marked")
	}
	require.ElementsMatch(t, []string{"Figure #1", "Consider Figure #1", "Figure #2", "Consider Figure #2"}, words)
}

// Guard 5, decision B41 (review M1): below full sight a creature's corpse and
// a player's corpse show the same rows (Loot, Assess, Salvage), so the deck
// does not tell whose corpse it is; at clear sight the player's corpse has
// neither Loot nor Salvage (D1).
func TestTouchGuard_CorpseRowsAtShapesDoNotTellWhoseCorpse(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	orig := room.Corpses
	t.Cleanup(func() { room.Corpses = orig })
	room.AddCorpse(rooms.Corpse{MobId: 1, Character: characters.Character{Name: "Skeleton"}, Loot: rooms.Container{Gold: 5}})
	room.AddCorpse(rooms.Corpse{UserId: 2, Character: characters.Character{Name: "Bobrick"}, Loot: rooms.Container{Gold: 5}})
	mob, pc := room.Corpses[len(room.Corpses)-2].ShorthandId(), room.Corpses[len(room.Corpses)-1].ShorthandId()
	require.NotContains(t, interactItems(t, user, room, "corpse", pc), "salvage", "premise: lit, the player's corpse has no Salvage")
	setLamp(t, user, room, 30, messaging.SightShapes)
	require.ElementsMatch(t, keysOf(t, user, room, "corpse", mob), keysOf(t, user, room, "corpse", pc), "the same rows for both")
	loot := interactItems(t, user, room, "loot")
	require.Contains(t, loot, mob)
	require.Contains(t, loot, pc, "Loot lists both, as typed loot takes from either")
	for _, w := range deckWords(t, user, room) {
		require.NotContains(t, w, "Bobrick")
		require.NotContains(t, w, "Skeleton")
	}
}

// refPattern finds the id forms a line names (D17).
var refPattern = regexp.MustCompile(`[#@]\d+|corpse!\d+|![0-9]+:[0-9a-f-]+`)

// lineViolations is the Line press-time guard (3a-1's final review): every
// registered role or shortcut provider whose face presses (does not open)
// must refuse once the object its line names has left. It also returns how
// many refs it checked, so a caller can tell a pass from a walk of nothing.
func lineViolations(t *testing.T, ctx *buttons.Context, hide func(ref string)) (out []string, checked int) {
	t.Helper()
	for slot, p := range buttons.Providers() {
		face, ok := p.Face(ctx)
		if !ok || face.Opens {
			continue
		}
		line, ok := p.Line(ctx, false)
		if !ok {
			continue
		}
		for _, ref := range refPattern.FindAllString(line, -1) {
			checked++
			hide(ref)
			if again, ok := p.Line(ctx.Fresh(), false); ok && strings.Contains(again, ref) {
				out = append(out, slot+": "+again)
			}
		}
	}
	return out, checked
}

// The Line contract (provider.go): no registered provider runs a line at
// an object that has gone. 3a-2 registers none that presses (Interact only
// opens), so this walks no ref today and holds for every later provider the
// moment it registers; TheLineGuardCanFail proves the walk reaches one.
func TestTouchGuard_ProvidersCheckTheirObjectAtPressTime(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	require.NotEmpty(t, buttons.Providers(), "premise: the real Interact is registered")
	hide := func(string) { room.RemoveMob(100) }
	bad, _ := lineViolations(t, interactCtx(user, room), hide)
	require.Empty(t, bad)
}

// The Line guard can fail: a provider that attacks #100 whatever is there.
func TestTouchGuard_TheLineGuardCanFail(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(buttons.RegisterForTest(attackProbe("attack #100")))
	hide := func(string) { room.RemoveMob(100) }
	bad, checked := lineViolations(t, interactCtx(user, room), hide)
	require.Equal(t, 1, checked, "premise: the probe's one ref was checked")
	require.NotEmpty(t, bad)
}
