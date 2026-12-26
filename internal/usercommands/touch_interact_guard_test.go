package usercommands

import (
	"maps"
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
	"github.com/GoMudEngine/GoMud/internal/follow"
	"github.com/GoMudEngine/GoMud/internal/gamelock"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mutations"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/spells"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/activity"
	"github.com/GoMudEngine/GoMud/internal/state/awareness"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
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
	// Both Skeletons fight the player (plan 3c): Attack's tap opens the
	// target pick (K13), its long press the moves; Flee holds the T's first
	// cell.
	{name: "a fight with two foes", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
		addSkeleton(t, r, 101)
		fight(t, u)
		engageFoe(t, u, 100)
		engageFoe(t, u, 101)
	}, offers: []string{"flee", "target #101"}, succeed: []string{"consider #101", "look #101"}},
	// The combat cells' objects (plan 3c): fire names the fight's target
	// (K8), the potion slot a carried healing potion (K10), Cancel comes
	// forward while casting (K9). cancel runs first, so the potion is drunk
	// by a player no longer busy.
	{name: "a fight with a bow, a potion and a cast", setup: func(t *testing.T, u *users.UserRecord, _ *rooms.Room) {
		fightKit(t, u)
		castSpell(t, u)
	}, offers: []string{"flee", "fire #100", "cancel"}, succeed: []string{"cancel", "quaff !"}},
	// Nothing to attack (plan 3c, P6): out of a fight with no creature here,
	// Attack is dim and its tap runs a bare attack, which requireResolves
	// holds to come only from a dim Attack.
	{name: "an empty room", setup: func(t *testing.T, _ *users.UserRecord, r *rooms.Room) {
		r.RemoveMob(100)
		t.Cleanup(func() { r.AddMob(100) })
	}, offers: []string{"attack"}},
	{name: "a forge", setup: forgeScene, succeed: []string{"craft Test Bar"}},
	// Plan 3e B17, M7: with a craft recorded at the forge, Craft's own tap
	// repeats it through the craft parser.
	{name: "a forge, last craft recorded", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
		forgeScene(t, u, r)
		buttons.SetLastCraft(u.UserId, "forge", "t-bar")
	}, offers: []string{"craft Test Bar"}},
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
	}, offers: []string{"sell @pile:", "appraise @pile:", "offer @pile:"}, succeed: []string{"list", "buy "}},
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
		// A locked exit too, so a lock with no Ref (an exit's) is resolved.
		r.Exits["east"] = exit.RoomExit{RoomId: 2, Lock: gamelock.Lock{Difficulty: 5}}
		t.Cleanup(func() { delete(r.Exits, "east") })
		// Two swords in two piles (a bought one and a quest's copy, #940), so
		// Give and Plant each pick between two stacks and a line naming the
		// wrong one is caught.
		quest := items.New(10001)
		quest.QuestGiven = true
		carry(t, u, items.New(10001))
		carry(t, u, quest)
		// Pick lock and Defuse show only with the tools their commands need (M3).
		carry(t, u, items.Item{ItemId: 90001, Spec: &items.ItemSpec{ItemId: 90001, Name: "lockpicks", Type: items.Lockpicks}})
		carry(t, u, items.Item{ItemId: 90002, Spec: &items.ItemSpec{ItemId: 90002, Name: "Basic Disarm Kit", Type: items.Object}})
	}, offers: []string{`picklock "iron chest"`, "defuse iron chest", "picklock east", "defuse east", "steal #100", "plant @pile:", "give @pile:"}},
	// A key holder: a locked chest and an opened exit, each with its key on
	// the ring, so Open offers Unlock on one and Lock on the other.
	{name: "a key holder", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
		orig := r.Containers
		t.Cleanup(func() { r.Containers = orig })
		r.Containers = map[string]rooms.Container{"iron chest": {Lock: gamelock.Lock{Difficulty: 5}}}
		// Opened in a round still ahead: gametime is not seeded in unit
		// tests, so a lock opened at the current round reads relocked at
		// once (get_container_test.go's note).
		opened := gamelock.Lock{Difficulty: 5, UnlockedRound: util.GetRoundCount() + 1000}
		require.False(t, opened.IsLocked(), "premise: the exit's lock reads open")
		r.Exits["east"] = exit.RoomExit{RoomId: 2, Lock: opened}
		t.Cleanup(func() { delete(r.Exits, "east") })
		for _, k := range []string{"key-1-iron chest", "key-1-east"} {
			u.Character.SetKey(k, "1")
		}
		t.Cleanup(func() { u.Character.SetKey("key-1-iron chest", ""); u.Character.SetKey("key-1-east", "") })
	}, offers: []string{`unlock "iron chest"`, "lock east"}},
	// An enchanting circle with an enchanted item carried: Craft offers
	// Disenchant (P12).
	{name: "an enchanting circle", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
		r.Station = enchantingCircle
		t.Cleanup(func() { r.Station = "" })
		sword := items.New(10001)
		sword.EnchantType = "fire"
		carry(t, u, sword)
	}, offers: []string{"disenchant !"}},
	{name: "a forage biome", setup: func(t *testing.T, _ *users.UserRecord, r *rooms.Room) {
		t.Cleanup(rooms.SeedBiomesForTest(map[string]*rooms.BiomeInfo{"forest": {BiomeId: "forest"}}))
		orig := r.Biome
		t.Cleanup(func() { r.Biome = orig })
		r.Biome = "forest"
	}, succeed: []string{"forage"}},
	// Touch 3b-0a Task 8: a carried sword for Put in and a stored Chain
	// Mail for Take out, each line run.
	{name: "a storage room", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
		r.IsStorage = true
		t.Cleanup(func() { r.IsStorage = false })
		was := u.ItemStorage
		t.Cleanup(func() { u.ItemStorage = was })
		u.ItemStorage = users.Storage{}
		require.True(t, u.ItemStorage.AddItem(items.New(20001)))
		carry(t, u, items.New(10001))
	}, offers: []string{"stow", "storage add @pile:", "storage remove @"},
		succeed: []string{"storage", "storage add @pile:", "storage remove @"}},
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
	// Attack has no long press either (plan 3c T13): its tap opens the pick,
	// whose last item, "Special attacks" (O7), opens them; with a bow,
	// fire picks its target there.
	{name: "a screen reader in the NPC room", sr: true, setup: func(t *testing.T, u *users.UserRecord, _ *rooms.Room) {
		holdLoadedBow(t, u)
	}, offers: []string{"look #100", "attack #100", "fire #100"}, succeed: []string{"look"}},
	// Plan 3e, Cast: a caster knowing a spell of every way a spell takes a
	// target (foe, none, ally, corpse, a summon, item), one hostile
	// Skeleton, a raisable corpse and a looted one, a carried sword, and a
	// recorded cast at the Skeleton, so Cast's tap, every spell, every
	// target list and the Rhetoric moves send their lines through the cast,
	// taunt, rally and warcry parsers.
	{name: "a caster", setup: casterScene, offers: []string{"cast conviction-spike #100", "cast conviction-spike #101", "cast sparks",
		"cast raise-skeleton corpse!", "cast identify !", "cast heal", "taunt #100", "rally", "warcry"},
		succeed: []string{"cast heal"}},
	// A seated caster (E8, E9): Stand comes forward in its own cell and the
	// spells still send their lines.
	{name: "a seated caster", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
		casterScene(t, u, r)
		sitDown(t, u)
	}, offers: []string{"stand", "cast conviction-spike #100", "cast heal"}},
	// A screen reader's caster (M14): Cast's tap opens the schools with the
	// repeat first, and nothing has a long press.
	{name: "a screen reader's caster", sr: true, setup: casterScene,
		offers: []string{"cast conviction-spike #100", "cast heal", "cast raise-skeleton corpse!"}},
	// Plan 3d Task 1: the scenes the golden record needs before any target
	// list moves (sight, players, containers, a companion, fights against a
	// player, two foes and a foe gone, two rings).
	//
	// At shapes (B40): Attack, Consider and the ally list name figures by
	// "Figure #N", Look reaches the corpse as a shape, and Talk and Give,
	// which need full sight, are gone.
	{name: "a dim room with a creature and two players", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
		talkative(t, 100)
		addPlayer(t, r)
		orig := r.Corpses
		t.Cleanup(func() { r.Corpses = orig })
		r.AddCorpse(rooms.Corpse{MobId: 1, Character: characters.Character{Name: "Skeleton"}, Loot: rooms.Container{Gold: 3}})
		knowsShippedSpells(t, u, "heal")
		setLamp(t, u, r, 30, messaging.SightShapes)
	}, offers: []string{"consider @2", "consider @3", "cast heal @3", "look corpse!"}},
	// Two creatures with something to say: Talk opens its pick (talkLevel),
	// which no other scene reaches.
	{name: "two creatures to talk to", setup: func(t *testing.T, _ *users.UserRecord, r *rooms.Room) {
		addSkeleton(t, r, 101)
		talkative(t, 100, 101)
	}, offers: []string{"talk #100", "talk #101"}},
	// Give's people in the lit room: creatures, then players. The sword's
	// line names its pile, whose ref is fixed (plainSwordPile), so an offer
	// can name Give's second level's line to Cordelia (@3), the players half
	// of the list.
	{name: "a lit room with two players", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
		addPlayer(t, r)
		carry(t, u, items.New(10001))
	}, offers: []string{"give " + plainSwordPile + " @2", "give " + plainSwordPile + " @3"}},
	// In the dark every list is empty and Attack is dim.
	{name: "a pitch-dark room", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
		setLamp(t, u, r, 0, messaging.SightNone)
	}, offers: []string{"attack"}},
	// An open container's contents: each Take is bound to the container (Ref)
	// and to its item (inContainer).
	{name: "an open chest with two items", setup: func(t *testing.T, _ *users.UserRecord, r *rooms.Room) {
		orig := r.Containers
		t.Cleanup(func() { r.Containers = orig })
		r.Containers = map[string]rooms.Container{"wooden chest": {Items: []items.Item{items.New(10001), items.New(10001)}}}
	}, succeed: []string{"look in wooden chest", "get !"}},
	// A companion is on the ally list and never on Attack's.
	{name: "a companion", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
		addSkeleton(t, r, 101)
		pet := mobOf("#101")
		pet.Character.Charm(u.UserId, 10, "")
		t.Cleanup(func() { pet.Character.Charmed = nil })
		knowsShippedSpells(t, u, "heal")
	}, offers: []string{"cast heal #101"}},
	// Fire names the combat target whatever it is, a player too (U5).
	{name: "a fight against a player with a bow", setup: func(t *testing.T, u *users.UserRecord, _ *rooms.Room) {
		holdLoadedBow(t, u)
		fightPlayer(t, u, 2)
	}, offers: []string{"fire @2"}},
	// In a fight: the spell taps and their long press, fire's long press,
	// and Taunt bare with no long press (U7).
	{name: "a caster with a bow in a fight with two foes", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
		casterScene(t, u, r)
		fightKit(t, u)
		addSkeleton(t, r, 102)
		makeHostile(t, 102, true)
		engageFoe(t, u, 102)
	}, offers: []string{"fire #", "cast conviction-spike", "taunt"}},
	// Fire with its combat target gone: no fire line, and the move cell
	// refuses (foeLeftScene asserts both); Flee and a bare Taunt remain.
	{name: "a foe who left", setup: foeLeftScene, offers: []string{"flee", "taunt"}},
	{name: "an enchanter with two rings", setup: twoRingScene, offers: []string{"craft Test Bond ring#1", "craft Test Bond ring#2"}},
	// Plan 3d Task 6: Cast's tap repeats a raise at the corpse it named, a
	// repeat no other scene records. With one raisable corpse the spell's own
	// tap names it too, so TestCast_RaiseTakesTheOneRaisableCorpse, not this
	// scene, tells legalTarget's raise half from that tap.
	{name: "a raiser whose last cast was a raise at a corpse", setup: raiserScene,
		offers: []string{"cast raise-skeleton corpse!"}},
	// 3n: a room of nouns and a found hidden noun; Look's long press lists
	// them and each noun's line runs as typed. The user's finds are put
	// back when t ends (keepDiscoveries).
	{name: "a room of nouns", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
		setNouns(t, r)
		keepDiscoveries(t, u.Character)
		u.Character.AddDiscovery(r.RoomId, "loose stone")
	}, succeed: []string{"look the market cross", "look the stalls", "look loose stone"}, offers: []string{"look the market cross", "look loose stone"}},
	// Plan 3b-1b: More > Recover's lists and More > Companions, with a
	// companion that has no live mob ("List all": it is listed anywhere).
	// A guard that runs dismiss's line opens its question and dismisses
	// nothing; the question is closed when t ends. No offers: guard 1
	// (walkScene) walks no More level (isWalkedRoot), so the stale guard's
	// companion and pile bindings and the golden record hold these lines.
	{name: "a companion and a meal", setup: func(t *testing.T, u *users.UserRecord, _ *rooms.Room) {
		t.Cleanup(u.ClearPrompt)
		registerRation()
		registerTonic()
		carry(t, u, items.New(testRationId))
		wasB := u.Character.PotionItems
		t.Cleanup(func() { u.Character.PotionItems = wasB })
		u.Character.PotionItems = append(slices.Clone(wasB), items.New(testTonicId))
		withCompanions(t, u, characters.CompanionInfo{MobId: 9902, Name: "Gravelfist", SourceType: characters.CompanionConjured})
	}},
	// Plans 3b-1c-2 and 3b-1c-3: Party and People for a party's leader with
	// gold in the pool who follows someone,
	// and for a player with an invitation waiting.
	{name: "a party leader who follows a creature", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
		addPlayer(t, r)
		p := partyOf(t, u.UserId, 2)
		p.AddGold(7)
		t.Cleanup(func() { p.Disband() })
		t.Cleanup(follow.ResetForTest())
		follow.StartFollowForTest(follow.Who{MobInstanceId: 100}, follow.Who{UserId: u.UserId})
	}},
	{name: "a party invitation", setup: func(t *testing.T, u *users.UserRecord, _ *rooms.Room) {
		p := parties.New(2)
		require.NotNil(t, p)
		t.Cleanup(func() { p.Disband() })
		require.True(t, p.InvitePlayer(u.UserId))
	}},
}

// raiserScene is the caster scene with the last cast Raise Skeleton at the
// room's one raisable corpse, by its ref (buttons.SetLastCast).
func raiserScene(t *testing.T, u *users.UserRecord, r *rooms.Room) {
	t.Helper()
	casterScene(t, u, r)
	sp := spells.GetSpell(`raise-skeleton`)
	require.NotNil(t, sp, "premise: raise-skeleton ships")
	idx, _, refusal := actions.FindRaiseCorpse(r, u.Character, sp, ``)
	require.GreaterOrEqual(t, idx, 0, "premise: a raisable corpse: %s", refusal)
	ref := r.Corpses[idx].ShorthandId()
	require.NotEmpty(t, ref, "premise: the corpse has a ref")
	buttons.SetLastCast(u.UserId, buttons.LastCast{SpellId: `raise-skeleton`, Target: ref})
}

// plainSwordPile is the pile ref of a plain Iron Sword in the pack (no
// spoiled test reads a sword), so the lit two-player scene's offers can name
// Give's second level's lines.
var plainSwordPile = items.PileRef(items.StackKey(items.Item{ItemId: 10001}, false))

// fightPlayer puts user in a fight with player userId (fightWith).
func fightPlayer(t *testing.T, user *users.UserRecord, userId int) {
	t.Helper()
	fightWith(t, user, state.ActorRef{UserId: userId})
}

// foeLeftScene is a fight whose foe, the Skeleton, has left the room, with
// the bow (without it a fixture player has no moves). It asserts what the
// scene's offers cannot: no button runs fire, and the move cell's press is
// refused. The walk it makes is forgotten, so the scene's own walk starts
// clean.
func foeLeftScene(t *testing.T, u *users.UserRecord, r *rooms.Room) {
	t.Helper()
	fight(t, u)
	engageFoe(t, u, 100)
	holdLoadedBow(t, u)
	r.RemoveMob(100)
	t.Cleanup(func() { r.AddMob(100) })
	ctx := &buttons.Context{User: u, Room: r, State: buttons.StateOf(u), Deck: uprightDeck}
	cells := 0
	buttons.Walk(ctx, func(v buttons.Visit) {
		if v.Item == nil && combatCellKinds[v.Root] == `combat-move` {
			cells++
			require.False(t, v.Press(false).OK, "a move cell refuses once its foe has left")
		}
		if v.Item != nil {
			require.False(t, strings.HasPrefix(v.Item.Line, `fire`), "no fire line with the foe gone: %q", v.Item.Line)
		} else if res := v.Press(false); res.OK {
			require.False(t, strings.HasPrefix(res.Line, `fire`), "no fire line with the foe gone: %q", res.Line)
		}
	})
	require.Positive(t, cells, "premise: the bow gives a move cell")
	buttons.Forget(u.UserId)
}

// twoRingScene is an enchanter at an enchanting circle wearing two rings,
// with a timed ring enchant known and its material carried: the recipe
// plan 3d Task 9 gives a slot pick.
func twoRingScene(t *testing.T, u *users.UserRecord, r *rooms.Room) {
	t.Helper()
	c := u.Character
	c.SetSkill(string(skills.Enchanting), 1)
	t.Cleanup(func() { c.SetSkill(string(skills.Enchanting), 0) })
	crafting.RegisterRecipeForTest(&crafting.RecipeSpec{RecipeId: "t-bond", Name: "Test Bond", Skill: string(skills.Enchanting), SkillMinimum: 1,
		Station: enchantingCircle, EnchantType: "fire", TargetType: "ring", TimeRounds: 2, SuccessMessage: "You finish your work.",
		Ingredients: []crafting.RecipeIngredient{{ItemTag: "dust", Quantity: 1}}})
	t.Cleanup(func() { crafting.UnregisterRecipeForTest("t-bond") })
	recipes := c.KnownRecipes
	t.Cleanup(func() { c.KnownRecipes = recipes })
	c.KnownRecipes = map[string]int{"t-bond": 1}
	carry(t, u, items.Item{ItemId: 90004, Spec: &items.ItemSpec{ItemId: 90004, Name: "arcane dust", Type: items.Object, ComponentTag: "dust"}})
	r.Station = enchantingCircle
	t.Cleanup(func() { r.Station = "" })
	act := c.Activity
	t.Cleanup(func() { c.Activity = act })
	c.Activity = activity.NewMachine()
	ring, ring2 := c.Equipment.Ring, c.Equipment.Ring2
	t.Cleanup(func() { c.Equipment.Ring, c.Equipment.Ring2 = ring, ring2 })
	c.Equipment.Ring = items.Item{ItemId: 96031, UUID: items.NewItemUUID(), Spec: &items.ItemSpec{ItemId: 96031, Name: "copper ring", Type: items.Ring}}
	c.Equipment.Ring2 = items.Item{ItemId: 96032, UUID: items.NewItemUUID(), Spec: &items.ItemSpec{ItemId: 96032, Name: "silver ring", Type: items.Ring}}
}

// forgeScene is the forge scenes' setup: the forge recipe known, its
// materials carried, so the recipe is live and craft runs (review M10).
func forgeScene(t *testing.T, u *users.UserRecord, r *rooms.Room) {
	t.Helper()
	forgeRecipe(t, u)
	carry(t, u, items.Item{ItemId: 90003, Spec: &items.ItemSpec{ItemId: 90003, Name: "iron ore", Type: items.Object, ComponentTag: "ore"}})
	r.Station = "forge"
	t.Cleanup(func() { r.Station = "" })
}

// casterSpellIds are the shipped spells the caster scenes know: Spike
// (harmful single), Sparks (area), Mend Flesh (heal, helpful single),
// Raise Skeleton (a corpse), Conjure Fire (a corpse-free summon), Identify
// (a carried item) and Iron Will, so all five schools and Rhetoric share
// the schools level and guard 7's label half sees every school word there.
var casterSpellIds = []string{`conviction-spike`, `sparks`, `heal`, `raise-skeleton`, `conjure-fire`, `identify`, `iron-will`}

// casterScene is the caster scenes' setup: casterSpellIds known, the room's
// Skeleton (100) hostile and a second (101) calm, a raisable corpse and one still holding loot, a
// carried sword, and the last cast Spike at the Skeleton.
func casterScene(t *testing.T, u *users.UserRecord, r *rooms.Room) {
	t.Helper()
	knowsShippedSpells(t, u, casterSpellIds...)
	makeHostile(t, 100, true)
	// A second, calm Skeleton, so Spike's and Taunt's taps still take the
	// one hostile creature while their long press lists both.
	addSkeleton(t, r, 101)
	calmMob(t, u, 101)
	orig := r.Corpses
	t.Cleanup(func() { r.Corpses = orig })
	for _, gold := range []int{0, 5} {
		c := rooms.Corpse{MobId: 1, Character: characters.Character{Name: "Skeleton"}, Loot: rooms.Container{Gold: gold}}
		c.Character.Stats.Strength.Training = 1000
		r.AddCorpse(c)
	}
	carry(t, u, items.New(10001))
	buttons.SetLastCast(u.UserId, buttons.LastCast{SpellId: `conviction-spike`, Target: `#100`})
	// An activity machine, as a logged-in player has, so a cast the scene
	// runs can begin (castSpell's fixture); the old one is put back.
	act := u.Character.Activity
	t.Cleanup(func() { u.Character.Activity = act })
	u.Character.Activity = activity.NewMachine()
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

// pressedLine is one pressable button Walk found and what its press gave:
// the object it is bound to (ref), its key (a carried item's, a recipe's or
// a Buy row's request, where the line's object is not a room ref) and aria.
type pressedLine struct {
	ref, key, aria, line string
	path                 []string // the steps to its level (Visit.Path)
	dim                  bool
	depth                int
}

// walkScene walks sc's deck and presses every button under Interact,
// Attack and the combat cells (plan 3c): each level item, and each
// top-level button that runs a line, returning the lines. The deck reports
// six characters a cell line, as the web client does (B24), so every label
// is shortened as a phone shows it. It holds guard 4's shape on every root:
// three levels at most, nothing at the third opening a fourth, Back from
// the second level shown and never on the first.
func walkScene(t *testing.T, sc touchScene, user *users.UserRecord, room *rooms.Room) []pressedLine {
	t.Helper()
	deck := uprightDeck
	deck.CellChars = buttons.NarrowestCellChars
	ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: deck, ScreenReader: sc.sr}
	var out []pressedLine
	buttons.Walk(ctx, func(v buttons.Visit) {
		maxAllowed := buttons.MaxDepth
		if v.LeafOnly {
			maxAllowed = buttons.MaxLongDepth
		}
		require.LessOrEqual(t, v.Depth, maxAllowed, "%s: guard 4, within allowed depth", sc.name)
		require.LessOrEqual(t, v.Shown, v.Depth, "%s: guard 4, Shown <= Depth", sc.name)
		if v.LeafOnly {
			require.False(t, v.Button.Opens || v.Button.LongOpens, "%s: guard 4, leaf-only picker opens nothing further", sc.name)
		}
		if v.Shown >= 2 {
			require.NotNil(t, v.Level.Back, "%s: guard 4, Back from the second level shown", sc.name)
		}
		if v.Level != nil {
			// Guard 7, labels (B5): no two items of one built level read alike.
			seen := map[string]bool{}
			for _, b := range v.Level.Items {
				require.False(t, seen[b.Label], "%s: guard 7, two items of one level both read %q", sc.name, b.Label)
				seen[b.Label] = true
			}
		}
		if v.Depth == buttons.MaxDepth && v.Level != nil && !(sc.sr && v.Item != nil && strings.HasPrefix(v.Item.Sub, `fold:`)) {
			require.False(t, v.Button.Opens, "%s: guard 4, nothing at the third level opens a fourth", sc.name)
		}
		if v.Shown == 1 {
			require.Nil(t, v.Level.Back, "%s: guard 4, a first level's Back is the client's (P4)", sc.name)
		}
		if sc.sr {
			require.False(t, v.Button.Long, "%s: D30, no long press for a screen reader", sc.name)
		}
		if !isWalkedRoot(v.Root) {
			return
		}
		if v.Item == nil {
			// A top-level button that runs a line (Attack's tap, a combat
			// cell; plan 3c), pressed as the deck presses it. One that opens
			// is walked through its levels. A face whose line refuses (its
			// object gone or unseen) is skipped here; a scene that needs the
			// button lists its line in offers.
			if v.Button.Opens {
				return
			}
			if res := v.Press(false); res.OK {
				ref, key := topObject(t, user, room, res.Line)
				out = append(out, pressedLine{ref: ref, key: key, aria: v.Button.Aria, line: res.Line, dim: v.Button.Dim})
			}
			return
		}
		if v.Item.Opens {
			if v.Item.Line != `` {
				out = append(out, pressedLine{ref: v.Item.Ref, key: v.Item.Key, aria: v.Item.Aria, line: v.Item.Line, path: v.Path, dim: v.Item.Dim, depth: v.Depth})
			}
			return
		}
		res := v.Press(false)
		require.True(t, res.OK, "%s: %q must press", sc.name, v.Item.Line)
		if res.Trigger != nil {
			require.NotEmpty(t, res.Trigger.Source, "%s: trigger-creating item must set Source", sc.name)
			require.NotEmpty(t, res.Trigger.ThenCmds, "%s: trigger-creating item must set ThenCmds", sc.name)
			return
		}
		out = append(out, pressedLine{ref: v.Item.Ref, key: v.Item.Key, aria: v.Item.Aria, line: res.Line, path: v.Path, dim: v.Item.Dim, depth: v.Depth})
	})
	return out
}

// namesRef reports whether line names ref as a whole word after the verb (a
// quoted two-word name counts as named), so "#10" does not match "#100".
func namesRef(line, ref string) bool {
	if ref == `` {
		return true
	}
	return regexp.MustCompile(` (` + regexp.QuoteMeta(ref) + `|"` + regexp.QuoteMeta(ref) + `")( |$)`).MatchString(line)
}

// buysFromTheOneMerchant is decision B11's one line that does not name the
// object its button is bound to: a Buy row is bound to the dealer (so it is
// stale once the dealer is not seen clearly) and runs "buy <row>", which
// deals with the room's merchant as typing does (owner ruling R23). It holds
// only for a buy line whose request is the row the button showed (its key),
// bound to the room's only merchant, a mob: the deck's own list
// (merchantsHere), so with a second merchant or a merchant player here it
// does not hold.
func buysFromTheOneMerchant(user *users.UserRecord, room *rooms.Room, l pressedLine) bool {
	verb, rest := SplitInput(l.line)
	ms := merchantsHere(room, user.UserId)
	if verb != `buy` || len(ms) != 1 || ms[0].mob == nil || ms[0].ref != l.ref {
		return false
	}
	choices := actions.BuyChoices(&actions.UserActor{User: user, Room: room}, ms[0].mob, nil)
	choiceByKey := func(k string) (actions.BuyChoice, bool) {
		for _, c := range choices {
			if c.Key == k {
				return c, true
			}
		}
		return actions.BuyChoice{}, false
	}
	if len(l.path) > 0 && strings.HasPrefix(l.path[len(l.path)-1], `qty:`) {
		c, ok := choiceByKey(strings.TrimPrefix(l.path[len(l.path)-1], `qty:`))
		if !ok {
			return false
		}
		if rest == c.Request {
			return l.key == `x1` || strings.HasPrefix(l.key, `fold:`)
		}
		qtyStr, itemReq := SplitInput(rest)
		qty, err := strconv.Atoi(qtyStr)
		return err == nil && qty > 1 && itemReq == c.Request
	}
	c, ok := choiceByKey(l.key)
	return ok && rest == c.Request
}

// resolveHere is the canonical ref of what word finds in room as the
// commands' own lookups find it (D17): a player "@N" or creature "#N"
// (FindByNameSeenBy), a corpse (FindCorpseIndex), a floor item
// (FindOnFloor), else a container by name (FindVisibleContainerByName),
// else a known exit by name (FindKnownExitByName). "" when it finds nothing
// or both a player and a creature.
func resolveHere(user *users.UserRecord, room *rooms.Room, word string) string {
	switch {
	case strings.HasPrefix(word, `@`) || strings.HasPrefix(word, `#`):
		pid, mid := room.FindByNameSeenBy(user.Character, word)
		switch {
		case pid > 0 && mid == 0:
			return `@` + strconv.Itoa(pid)
		case mid > 0 && pid == 0:
			return `#` + strconv.Itoa(mid)
		}
		return ``
	case strings.HasPrefix(word, rooms.CorpseRefPrefix):
		if idx := room.FindCorpseIndex(word, user.Character); idx >= 0 {
			return room.Corpses[idx].ShorthandId()
		}
		return ``
	case strings.HasPrefix(word, `!`):
		if itm, ok := room.FindOnFloor(word, false); ok {
			return itm.ShorthandId()
		}
		return ``
	}
	if c := room.FindVisibleContainerByName(user.Character, word); c != `` {
		return c
	}
	name, _ := room.FindKnownExitByName(user.Character, word)
	return name
}

// carriedRef is the carried item word finds (FindItem, the finder give,
// plant, sell, appraise, offer and disenchant use) as its button keys it:
// for a pile ref ("@pile:<key>") the stack key of the copy it found
// (items.StackKey with the holder's spoiled test), so a copy of another pile
// does not match; for any other word the item's ShorthandId. "" when it
// finds nothing.
func carriedRef(user *users.UserRecord, word string) string {
	itm, _, ok := user.Character.FindItem(word)
	if !ok {
		return ``
	}
	if _, pile := pileKeyOf(word); pile {
		return items.StackKey(itm, user.Character.SpoiledNow()(itm))
	}
	return itm.ShorthandId()
}

// pileKeyOf is the stack key a pile ref names, and whether word is one; any
// other word is itself.
func pileKeyOf(word string) (string, bool) {
	return strings.CutPrefix(word, items.PileRef(``))
}

// requireResolves is guard 1's D17 half: the object of a pressed line, found
// by the commands' own lookups, is exactly the one the button showed. A
// verb this does not know fails, so a new action cannot pass unchecked.
func requireResolves(t *testing.T, user *users.UserRecord, room *rooms.Room, l pressedLine) {
	t.Helper()
	verb, rest := SplitInput(l.line)
	words := util.SplitButRespectQuotes(rest)
	switch verb {
	// Lines with no object: the room itself, the player's own bank, storage
	// and pack, the room's forage and search, the merchant's whole list, and
	// every floor item at once; plan 3b-1a: Hint (the player's quest focus),
	// Scan and Track (the room and the ground). Nothing to resolve.
	case `search`, `forage`, `bank`, `stow`, `list`, `hint`, `scan`, `track`:
		require.Empty(t, rest, "%q: a no-object line carries no object", l.line)
	case `storage`:
		// List names nothing; Put in names its pile, found as storage add
		// finds it (storageFindAddable); Take out names its slot's stored
		// item by handle, found as storage remove finds it
		// (Storage.FindItem). Touch 3b-0a Task 8.
		switch {
		case rest == ``:
		case strings.HasPrefix(rest, `add `):
			ref := strings.TrimPrefix(rest, `add `)
			shown, pile := pileKeyOf(ref)
			require.True(t, pile, "%q: Put in names a pile", l.line)
			itm, found, _ := storageFindAddable(user, ref, room)
			require.True(t, found, "%q: storage add finds a copy", l.line)
			require.Equal(t, shown, items.StackKey(itm, user.Character.SpoiledNow()(itm)), "%q must store the pile it names", l.line)
			require.Equal(t, l.key, shown, "%q must store the pile its button showed", l.line)
		case strings.HasPrefix(rest, `remove `):
			itm, ok := user.ItemStorage.FindItem(strings.TrimPrefix(rest, `remove `))
			require.True(t, ok, "%q: storage holds the slot it names", l.line)
			require.Equal(t, l.key, itm.UUID.String(), "%q must take out the slot its button showed", l.line)
		default:
			t.Fatalf("%q: guard 1 does not know this storage line", l.line)
		}
	case `look`, `get`:
		if (verb == `look` && rest == ``) || (verb == `get` && rest == `all`) {
			return
		}
		// An open container's level (plan 3d Task 1's open chest): "look in
		// <container>", and "get <item> from <container>", whose item is the
		// one its button showed (its key), found in that container as get
		// finds it (Container.FindItem).
		if name, ok := strings.CutPrefix(rest, `in `); ok && verb == `look` {
			require.Equal(t, l.ref, resolveHere(user, room, name), "%q must find the container its button showed", l.line)
			return
		}
		if i := strings.LastIndex(rest, ` from `); i >= 0 && verb == `get` {
			item, name := rest[:i], rest[i+len(` from `):]
			require.Equal(t, l.ref, resolveHere(user, room, name), "%q must find the container its button showed", l.line)
			c := room.Containers[name]
			found, ok := c.FindItem(item)
			require.True(t, ok, "%q: the container holds the item", l.line)
			require.Equal(t, item, found.ShorthandId(), "%q must find the item it names", l.line)
			require.Equal(t, l.key, item, "%q must take the item its button showed", l.line)
			return
		}
		// A room noun or found hidden noun (3n) has no Ref, so the check
		// below alone would pass whatever the line reached: look's own noun
		// resolver must find the key the button showed, and nothing look
		// checks first may take the line (its header names the noun, by
		// rooms.NounWithTheLit as look prints it). The check below then
		// holds that no figure, container or exit takes it either.
		if want, ok := strings.CutPrefix(l.key, `noun:`); ok && verb == `look` {
			key, _, _ := room.FindLookNoun(user.Character, rooms.TrimLookFiller(rest))
			require.Equal(t, want, key, "%q must find the noun its button showed", l.line)
			events.DrainQueuedMessagesForTest(user.UserId)
			handled, err := Look(rest, user, room, 0)
			require.NoError(t, err, l.line)
			require.True(t, handled, l.line)
			out := strings.Join(events.DrainQueuedMessagesForTest(user.UserId), "\n")
			require.Contains(t, out, `You look at `+rooms.NounWithTheLit(want)+`:`, "%q must look at the noun its button showed", l.line)
		}
		require.Equal(t, l.ref, resolveHere(user, room, rest), "%q must find what its button showed", l.line)
	case `talk`, `consider`, `steal`, `loot`, `assess`, `salvage`:
		require.Equal(t, l.ref, resolveHere(user, room, rest), "%q must find what its button showed", l.line)
	case `unlock`, `lock`, `picklock`, `defuse`:
		// One word (quoted when it holds a space) for the first three, the
		// whole phrase for defuse (B15). An exit lock has no Ref; its aria
		// names it.
		name := rest
		if verb != `defuse` {
			require.Len(t, words, 1, "%q: one lock name", l.line)
			name = words[0]
		}
		require.Equal(t, name, resolveHere(user, room, name), "%q must find its lock", l.line)
		if l.ref != `` {
			require.Equal(t, l.ref, name, "%q must find what its button showed", l.line)
		}
		require.Contains(t, l.aria, `the `+name, "%q: its aria must name the lock", l.line)
	case `give`, `plant`:
		require.Len(t, words, 2, "%q: an item and a person", l.line)
		shown, _ := pileKeyOf(words[0])
		require.Equal(t, shown, carriedRef(user, words[0]), "%q must find the carried item it names", l.line)
		require.Equal(t, l.ref, resolveHere(user, room, words[1]), "%q must find whom its button showed", l.line)
		if verb == `plant` {
			require.Equal(t, l.key, shown, "%q must plant the item its button showed", l.line)
		} else {
			// Give's stack is chosen on the level above: the path is
			// ["give", <stack key>] (giveLevel's Sub is the stack's key).
			require.Equal(t, []string{`give`, shown}, l.path, "%q must give the item its button was chosen under", l.line)
		}
	case `sell`, `appraise`, `offer`, `disenchant`:
		require.Equal(t, l.key, carriedRef(user, rest), "%q must find the carried item its button showed", l.line)
	case `craft`:
		// Typed craft's own reading of the line (parseCraftInput): the
		// recipe, and the enchant slot named after it.
		r, specifier := parseCraftInput(rest)
		require.NotNil(t, r, "%q must find a recipe", l.line)
		if specifier != `` {
			// An enchant's slot item (plan 3d Task 9): chosen under its
			// recipe (the path's last step), keyed by the worn item's UUID,
			// which the slot it names must hold as craft resolves it.
			require.NotEmpty(t, l.path, "%q: a slot item sits under its recipe", l.line)
			require.Equal(t, r.RecipeId, l.path[len(l.path)-1], "%q must craft the recipe its pick was opened under", l.line)
			_, worn, errMsg := resolveEnchantSlot(&user.Character.Equipment, r.TargetType, specifier)
			require.Empty(t, errMsg, "%q must name a slot craft resolves", l.line)
			require.NotNil(t, worn, "%q must name a worn item", l.line)
			require.Equal(t, l.key, worn.UUID.String(), "%q must enchant the item its button showed", l.line)
			return
		}
		shown := l.key
		if shown == `craft` {
			// Craft's own item (its key is the row's, never a recipe id)
			// repeats the last craft at this station (B17, M7): the recipe
			// it shows is the record's.
			id, ok := buttons.LastCraftOf(user.UserId, room.Station)
			require.True(t, ok, "%q: Craft's tap runs a line only to repeat a craft", l.line)
			shown = id
		}
		require.Equal(t, shown, r.RecipeId, "%q must find the recipe its button showed", l.line)
	case `buy`:
		require.True(t, buysFromTheOneMerchant(user, room, l), "%q must buy the row its button showed from the room's one merchant", l.line)
	// Plan 3c: Attack's and the combat cells' lines. A bare attack is
	// Attack's dim tap with nothing to attack (P6): no object.
	case `attack`, `target`:
		if verb == `attack` && rest == `` {
			require.Empty(t, l.ref, "%q: a bare attack names nothing", l.line)
			require.True(t, l.dim, "%q: a bare attack comes only from a dim Attack", l.line)
			return
		}
		require.Len(t, words, 1, "%q: one creature", l.line)
		require.NotEmpty(t, l.ref, "%q: its button names a creature", l.line)
		require.Equal(t, l.ref, resolveHere(user, room, rest), "%q must find what its button showed", l.line)
	case `quaff`:
		require.Equal(t, l.key, carriedRef(user, rest), "%q must find the potion its button showed", l.line)
		itm, _, ok := user.Character.FindItem(rest)
		require.True(t, ok && actions.IsHealingPotion(itm), "%q: the potion slot offers a healing potion (K10)", l.line)
	case `flee`, `cancel`, `rally`, `warcry`, `stand`:
		// Plan 3e: Rally and Warcry under Cast > Rhetoric, Stand in its cell
		// (or Flee's while down in a fight) take no argument.
		require.Empty(t, rest, "%q: no object", l.line)
	case `cast`:
		requireCastResolves(t, user, room, l)
	case `taunt`, `assist`:
		// Bare (the foe you fight; the leader), or one creature or player here.
		if rest != `` {
			require.Equal(t, l.ref, resolveHere(user, room, rest), "%q must find what its button showed", l.line)
		}
	default:
		mv, ok := actions.PlayerMoveFor(verb)
		if !ok {
			t.Fatalf("%q: guard 1 does not know how %s finds its object; teach requireResolves", l.line, verb)
		}
		switch mv.Aim {
		case actions.MoveAimFoe:
			// Bare in a fight (the game keeps the target, S6); out of one the
			// pick's creature (D21).
			if rest != `` {
				require.Equal(t, l.ref, resolveHere(user, room, rest), "%q must find what its button showed", l.line)
			}
		case actions.MoveAimNamed:
			require.NotEmpty(t, l.ref, "%q: a named move names its target (K8)", l.line)
			require.Equal(t, l.ref, resolveHere(user, room, rest), "%q must find what its button showed", l.line)
		case actions.MoveAimItem:
			require.Equal(t, l.key, carriedRef(user, rest), "%q must find the carried item its button showed", l.line)
		case actions.MoveAimNone:
			require.Empty(t, rest, "%q: no object", l.line)
		}
	}
}

// requireCastResolves is requireResolves for a cast line (plan 3e): the
// spell resolves through spells.ResolveSpellGreedy, the cast command's own
// resolver, to the spell the button showed (a spell item's key, a target
// item's spell step, or for Cast's own tap and a screen reader's Repeat
// the last cast started), and the target through the lookup the cast's
// path uses for its kind: a figure by FindByNameSeenBy (resolveHere), a
// corpse by actions.FindRaiseCorpse (the raise's own gate, P15), a carried
// item by Character.FindItem (identify's). A bare cast names nothing.
func requireCastResolves(t *testing.T, user *users.UserRecord, room *rooms.Room, l pressedLine) {
	t.Helper()
	_, rest := SplitInput(l.line)
	sp, target := spells.ResolveSpellGreedy(rest)
	require.NotNil(t, sp, "%q: the spell must resolve", l.line)
	var shown string
	switch len(l.path) {
	case 2:
		// A target item, under [school, spell]; for a screen reader the
		// spell's folded level, under [school, "fold:" + spell]
		// (buttons.foldStep, D30).
		shown = strings.TrimPrefix(l.path[1], `fold:`)
	case 1:
		shown = l.key // a spell item, under [school]
	default:
		if spells.GetSpell(l.key) != nil {
			shown = l.key // a spell item in the place of a school of one spell (#1044)
			break
		}
		rec, ok := buttons.LastCastOf(user.UserId)
		require.True(t, ok, "%q: a cast that is no spell's own item repeats the last cast", l.line)
		shown = rec.SpellId
	}
	require.Equal(t, shown, sp.SpellId, "%q must cast the spell its button showed", l.line)
	switch {
	case target == ``:
		require.Empty(t, l.ref, "%q: a bare cast names nothing", l.line)
	case strings.HasPrefix(target, rooms.CorpseRefPrefix):
		idx, _, refusal := actions.FindRaiseCorpse(room, user.Character, sp, target)
		require.GreaterOrEqual(t, idx, 0, "%q: the raise must take its corpse: %s", l.line, refusal)
		require.Equal(t, l.ref, room.Corpses[idx].ShorthandId(), "%q must raise the corpse its button showed", l.line)
	case strings.HasPrefix(target, `!`):
		require.Equal(t, l.key, carriedRef(user, target), "%q must read the carried item its button showed", l.line)
	default:
		require.Equal(t, l.ref, resolveHere(user, room, target), "%q must find what its button showed", l.line)
	}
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
			for _, l := range lines {
				require.True(t, isKnownButtonLine(user, room, l.line), "%q must be a line the parser accepts", l.line)
				requireResolves(t, user, room, l)
				if verb, _ := SplitInput(l.line); verb != `buy` {
					require.True(t, namesRef(l.line, l.ref), "%q must name %q", l.line, l.ref)
				}
			}
			for _, want := range append(append([]string{}, sc.offers...), sc.succeed...) {
				require.True(t, slices.ContainsFunc(lines, func(l pressedLine) bool { return strings.HasPrefix(l.line, want) }),
					"%s: premise: a button runs %q", sc.name, want)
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

// pickCellsAcrossAnArrival sets the room up, opens Interact and then the
// pick named label at shapes, lets arrive add something to the room, opens
// both again (the cell memo survives reopening in the same room), and
// returns every (cell, label, aria) the client received, in order.
func pickCellsAcrossAnArrival(t *testing.T, label string, setup, arrive func(t *testing.T, room *rooms.Room)) []string {
	t.Helper()
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	if setup != nil {
		setup(t, room)
	}
	setLamp(t, user, room, 30, messaging.SightShapes)
	ctx := interactCtx(user, room)
	got := []string{}
	open := func(seq int) {
		top := buttons.Open(ctx.Fresh(), buttons.RoleId(user.UserId, buttons.RoleInteract), seq, false).Level
		var id string
		for _, b := range top.Items {
			if b.Label == label {
				id = b.Id
			}
		}
		require.NotEmpty(t, id, "premise: %s opens a pick", label)
		for _, b := range buttons.Open(ctx.Fresh(), id, seq+1, false).Level.Items {
			got = append(got, strconv.Itoa(b.Cell)+" "+b.Label+" / "+b.Aria)
		}
		got = append(got, "--")
	}
	open(1)
	arrive(t, room)
	open(3)
	return got
}

// addPlayer seats a third player, Cordelia (user 3), in room.
func addPlayer(t *testing.T, room *rooms.Room) {
	t.Helper()
	u3 := users.NewTestUser(3, "cora", "Cordelia", 1003)
	u3.Character.RoomId = room.RoomId
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{1: users.GetByUserId(1), 2: users.GetByUserId(2), 3: u3}))
	room.AddPlayer(3)
	t.Cleanup(func() { room.RemovePlayer(3) })
}

// Guard 5, decision B40, across rebuilds: at shapes Consider lists Bobrick
// and the Skeleton; then a creature arrives in one case and a player in the
// other. aimFigures lists players before creatures, so a cell kept per ref
// would relabel when a player arrives ("Figure #2" becoming "#3") and not
// when a creature does, telling which newcomer is a player. Every cell the
// client sees must read the same in both cases.
func TestTouchGuard_ConsiderAtShapesKeepsNoCellPerFigure(t *testing.T) {
	var creature, player []string
	t.Run("a creature arrives", func(t *testing.T) {
		creature = pickCellsAcrossAnArrival(t, "Cons", nil, func(t *testing.T, room *rooms.Room) { addSkeleton(t, room, 101) })
	})
	t.Run("a player arrives", func(t *testing.T) {
		player = pickCellsAcrossAnArrival(t, "Cons", nil, addPlayer)
	})
	require.Len(t, creature, 2+1+3+1, "premise: two figures, then three")
	require.Equal(t, creature, player, "the cells do not tell a player from a creature")
}

// layCorpse returns a hook laying c in the room, put back afterwards.
func layCorpse(c rooms.Corpse) func(t *testing.T, room *rooms.Room) {
	return func(t *testing.T, room *rooms.Room) {
		orig := room.Corpses
		t.Cleanup(func() { room.Corpses = orig })
		room.AddCorpse(c)
	}
}

// Guard 5, decision B41, across rebuilds: at shapes Loot lists a player's
// corpse and a creature's; then a creature's corpse is laid in one case and
// a player's in the other. Corpses keep their cells per ref, which is safe
// because both kinds are listed in the order they were laid (Room.AddCorpse
// appends) and named alike (Corpse.NameAt); this holds it so.
func TestTouchGuard_LootAtShapesKeepsNoCellThatTellsWhoseCorpse(t *testing.T) {
	two := func(t *testing.T, room *rooms.Room) {
		layCorpse(rooms.Corpse{UserId: 2, Character: characters.Character{Name: "Bobrick"}, Loot: rooms.Container{Gold: 5}})(t, room)
		layCorpse(rooms.Corpse{MobId: 1, Character: characters.Character{Name: "Skeleton"}, Loot: rooms.Container{Gold: 5}})(t, room)
	}
	var creature, player []string
	t.Run("a creature's corpse is laid", func(t *testing.T) {
		creature = pickCellsAcrossAnArrival(t, "Loot", two,
			layCorpse(rooms.Corpse{MobId: 1, Character: characters.Character{Name: "Rat"}, Loot: rooms.Container{Gold: 5}}))
	})
	t.Run("a player's corpse is laid", func(t *testing.T) {
		player = pickCellsAcrossAnArrival(t, "Loot", two,
			layCorpse(rooms.Corpse{UserId: 2, Character: characters.Character{Name: "Bobrick"}, Loot: rooms.Container{Gold: 5}}))
	})
	require.Len(t, creature, 2+1+3+1, "premise: two corpses, then three")
	require.Equal(t, creature, player, "the cells do not tell whose corpse arrived")
}

// At shapes a corpse's name (Corpse.NameAt) carries the combat-anon colour
// tag; its buttons reach the client as plain text.
func TestTouchGuard_ACorpseAtShapesIsLabelledInPlainText(t *testing.T) {
	got := pickCellsAcrossAnArrival(t, "Loot", func(t *testing.T, room *rooms.Room) {
		layCorpse(rooms.Corpse{UserId: 2, Character: characters.Character{Name: "Bobrick"}, Loot: rooms.Container{Gold: 5}})(t, room)
		layCorpse(rooms.Corpse{MobId: 1, Character: characters.Character{Name: "Skeleton"}, Loot: rooms.Container{Gold: 5}})(t, room)
	}, func(*testing.T, *rooms.Room) {})
	require.Equal(t, []string{
		"0 corpse of a figure #1 / Loot corpse of a figure #1",
		"1 corpse of a figure #2 / Loot corpse of a figure #2",
		"--",
		"0 corpse of a figure #1 / Loot corpse of a figure #1",
		"1 corpse of a figure #2 / Loot corpse of a figure #2",
		"--",
	}, got)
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
// an object that has gone. Out of a fight Attack's tap is the one that
// presses: with the Skeleton the one hostile creature, it attacks #100.
// TheLineGuardCanFail proves the walk reaches a probe; the fight's half is
// TestTouchGuard_ProvidersCheckTheirObjectAtPressTimeInAFight.
func TestTouchGuard_ProvidersCheckTheirObjectAtPressTime(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	require.NotEmpty(t, buttons.Providers(), "premise: the real Interact and Attack are registered")
	bad, checked := lineViolations(t, interactCtx(user, room), hideRef(t, room))
	require.Equal(t, 1, checked, "premise: Attack's tap names the Skeleton")
	require.Empty(t, bad)
}

// hideRef removes from room the object a ref names, by the ref: a creature,
// a player, a corpse, a floor item, or a container by its name (plan 3d's
// stale guard; the room's map is replaced, never changed, so a scene's saved
// map stays whole). A ref of any other form fails the test, so a new form
// cannot be hidden by removing the wrong thing.
func hideRef(t *testing.T, room *rooms.Room) func(ref string) {
	return func(ref string) {
		t.Helper()
		switch {
		case strings.HasPrefix(ref, `#`):
			id, err := strconv.Atoi(ref[1:])
			require.NoError(t, err, ref)
			room.RemoveMob(id)
		case strings.HasPrefix(ref, `@`):
			id, err := strconv.Atoi(ref[1:])
			require.NoError(t, err, ref)
			room.RemovePlayer(id)
		case strings.HasPrefix(ref, rooms.CorpseRefPrefix):
			removeCorpseByIndex(room, ref)
		case strings.HasPrefix(ref, `!`):
			itm, ok := room.FindOnFloor(ref, false)
			require.True(t, ok, ref)
			room.RemoveItem(itm, false)
		default:
			if _, ok := room.Containers[ref]; ok {
				room.Containers = maps.Clone(room.Containers)
				delete(room.Containers, ref)
				return
			}
			t.Fatalf("hideRef: no way to hide %q", ref)
		}
	}
}

// The Line guard can fail: a provider that attacks #100 whatever is there.
func TestTouchGuard_TheLineGuardCanFail(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(buttons.RegisterForTest(attackProbe("attack #100")))
	bad, checked := lineViolations(t, interactCtx(user, room), hideRef(t, room))
	require.Equal(t, 1, checked, "premise: the probe's one ref was checked")
	require.Empty(t, room.GetMobs(), "premise: the Skeleton the probe named is gone")
	require.NotEmpty(t, bad)
}

// namesRef matches whole words only: "#10" is not named by "#100".
func TestTouchGuard_NamesRefMatchesWholeWords(t *testing.T) {
	require.True(t, namesRef(`look #10`, `#10`))
	require.False(t, namesRef(`look #100`, `#10`))
	require.True(t, namesRef(`give !1:a #10`, `#10`))
	require.False(t, namesRef(`give !1:a #100`, `#10`))
	require.True(t, namesRef(`picklock "iron chest"`, `iron chest`))
	require.True(t, namesRef(`defuse iron chest`, `iron chest`))
	require.False(t, namesRef(`defuse iron chestnut`, `iron chest`))
}

// The Buy exemption can fail: it holds for the shop scene's Buy row, and not
// for a line carrying another row's request, a second merchant mob, or a
// merchant player here.
func TestTouchGuard_TheBuyExemptionCanFail(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	sc := sceneNamed(t, "a shop")
	sc.setup(t, user, room)
	var buy pressedLine
	for _, l := range walkScene(t, sc, user, room) {
		if strings.HasPrefix(l.line, `buy `) {
			buy = l
		}
	}
	require.NotEmpty(t, buy.line, "premise: the shop has a Buy row")
	require.True(t, buysFromTheOneMerchant(user, room, buy), "premise: the row holds")

	other := buy
	other.line = `buy Something Else`
	require.False(t, buysFromTheOneMerchant(user, room, other), "a line carrying another row's request")

	shopkeeper(t, room, 103, "Bea")
	require.False(t, buysFromTheOneMerchant(user, room, buy), "two merchant mobs")
	room.RemoveMob(103)
	require.True(t, buysFromTheOneMerchant(user, room, buy), "premise: one merchant again")

	bob := users.GetByUserId(2)
	bob.Character.Shop = characters.Shop{{ItemId: 10001, Quantity: 1}}
	t.Cleanup(func() { bob.Character.Shop = nil })
	require.False(t, buysFromTheOneMerchant(user, room, buy), "a merchant player here")
}
