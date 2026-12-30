package usercommands

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/crafting"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/spells"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/ansitags"
	"github.com/stretchr/testify/require"
)

// The target guards of #779 plan 3d (Task 2), written on the code as it
// stood before any target list moved, so every later move is held by them:
// every level item goes stale once an object it is bound to goes, every
// pick keyed by its object names that object, and the per-round top build
// makes no labels and scans the room no more than it did.

// guardDeck is the deck the target guards walk: guard 1's upright phone,
// reporting six characters a cell line. A binding is a provider's, never
// the deck's, so one deck is enough; the golden record walks both.
var guardDeck = goldenDecks[0].deck

// knownHoldsBuilders are the Holds builders the stale guard knows, by
// holdsName, with what each checks. A Holds from any other builder fails
// the guard: its object has no remover here, so a new builder is taught to
// the guard before it ships. wornHolds and bothHold are plan 3d Task 9's
// (the enchant slot pick), named now so the list is closed once.
var knownHoldsBuilders = map[string]string{
	`carries`:         `a carried item is still in the backpack`,
	`carriesPile`:     `a copy of a carried pile is still in the backpack (one button per stack)`,
	`carriedAnywhere`: `a carried item is still in the backpack or the bandolier`,
	`findsItem`:       `identify still finds the item (the component bag too)`,
	`inContainer`:     `a container is here, unlocked, and still holds the item`,
	`recipeHolds`:     `the recipe is still known and not locked here`,
	`wornHolds`:       `the worn item is still in its slot (Task 9)`,
	`bothHold`:        `two checks at once (Task 9's slot item)`,
	`castable`:        `the spell is still one the deck lists`,
	`rhetoricHolds`:   `the Rhetoric move is still listed`,
	`hasNoun`:         `the room still has the noun, or the found hidden noun (3n)`,
	`storesPile`:      `storage add still stores a copy of the pile, from the pack or the bag (Put in)`,
	`dealsPile`:       `sell still finds a copy of the pile, from the pack, the bandolier or the bag (Sell, Appraise)`,
	`inStorage`:       `storage still holds the slot the handle names (Take out)`,
	// Plan 3b-1b: More > Recover and More > Companions.
	`holdsPosture`:   `out of a fight, the position still offers the posture`,
	`eatsPile`:       `eat still finds a copy of the pile it takes, pack then bandolier`,
	`quaffsPile`:     `quaff still finds a copy of the pile it takes, bandolier then pack`,
	`holdsCompanion`: `the companion list is as built, so the ref finds the same record`,
	`assistIs`:       `the companion list is as built, and auto-assist is unchanged`,
	// Plan 3b-1c-2: More > People.
	`stillOffers`: `what showed the button still holds: the same party, the same member and foe (Assist), or still some follow or switch to turn`,
	// Plan 3b-2c: Items.
	`heldIn`:                  `a place the action reaches still holds a copy, found by that place's own finder (the worn handle or the pile ref)`,
	`salvagesPile`:            `salvage still finds a copy where it takes from (findSalvageItem and salvageableSourceFor: pack, bandolier, or crafted component in bag)`,
	`throwsPile`:              `throw still finds a throwable copy, pack then bandolier (findThrowItem)`,
	`holdsBackpackEquippable`: `out of combat and the backpack still holds an equippable item (Items > Equip all)`,
}

// unboundItems are the pressable level items that name no object a test
// can take away, each with why: by their whole line, or as "<verb> *" for
// every line of that verb. An item is skipped only when it has no expected
// binding and its line is here; any other item with no binding fails, so a
// new unbound item is named here with its reason. unboundReason holds the
// starred verbs to their shape.
var unboundItems = map[string]string{
	// The room itself, the player's own bank, storage and pack, the
	// merchant's whole list, every floor item at once, the player's own
	// action: none names an object.
	`look`:      `looks at the room`,
	`search`:    `searches the room`,
	`forage`:    `forages the room`,
	`get all`:   `takes every floor item at once`,
	`equip all`: `equips every equippable item in the backpack at once: holdsBackpackEquippable checks one is still there out of combat`,
	`list`:      `the merchant's whole list (the merchant is the Buy rows' binding)`,
	`bank`:      `the player's own bank`,
	`storage`:   `the player's own storage`,
	`stow`:      `the player's own pack into storage`,
	`cancel`:    `cancels the player's own action`,
	// Plan 3b-1a, More: the player's own commands, none names an object.
	`hint`:  `reads the player's own quest focus`,
	`scan`:  `scans the room's ways out`,
	`track`: `reads the tracks on the ground`,
	`help`:  `the help index`,
	`sneak`: `the player's own action`,
	// Plan 3b-1b, More > Recover: the player's own posture.
	`rest`:  `the player's own posture: holdsPosture checks the position still offers it`,
	`sleep`: `the player's own posture: holdsPosture checks the position still offers it`,
	`stand`: `the player's own posture: holdsPosture checks the position still offers it`,
	`wake`:  `the player's own posture: holdsPosture checks the position still offers it`,
	// Plans 3b-1c-2 and 3b-1c-3, More > Party and People: the player's own
	// party, follow and switches (stillOffers checks each; TestPeople_* and
	// TestParty_* take each away).
	`party`:                 `the player's own party`,
	`party accept`:          `the player's own invitation`,
	`party decline`:         `the player's own invitation`,
	`party leave`:           `the player's own party`,
	`party autoattack off`:  `the player's own switch`,
	`party disband`:         `the player's own party`,
	`party gold split`:      `the player's own party`,
	`party loot ffa`:        `the player's own party`,
	`party loot leaderhold`: `the player's own party`,
	`party loot roundrobin`: `the player's own party`,
	// A member may stand in any room, so no object here decides it:
	// TestParty_AnOldPressIsRefused takes the member, the lead and the party.
	`party kick Bobrick`:    `a member of the player's own party, wherever they are`,
	`party promote Bobrick`: `a member of the player's own party, wherever they are`,
	`follow stop`:           `the player's own follow`,
	`online`:                `everyone online`,
	`set followers off`:     `the player's own switch`,
	// Plan 3b-2a, More > Character: the player's own screens, offered always;
	// the leaderboard only while its module runs.
	`status`:      `the player's own screen`,
	`skills`:      `the player's own screen`,
	`cooldowns`:   `the player's own screen`,
	`mutations`:   `the player's own screen`,
	`killstats`:   `the player's own screen`,
	`bounty list`: `every open bounty, in any room`,
	`leaderboard`: `every player's ranks`,
	// U16: Rally and Warcry check the move (rhetoricHolds), no object.
	`rally`:  `a Rhetoric shout names no object: rhetoricHolds checks the move is still listed`,
	`warcry`: `a Rhetoric shout names no object: rhetoricHolds checks the move is still listed`,
	// U16, U7: a bare Taunt acts on the foe the player fights.
	`taunt`: `a bare taunt acts on the foe the player fights: rhetoricHolds checks the move`,
	// U16: a bare cast's check is castable (the spell), never an object.
	`cast *`: `a bare cast names no object: castable checks the spell is still listed`,
	// U16: an exit's lock has Ref "" and no Holds; an exit never leaves a room.
	`picklock *`: `an exit's lock: an exit never leaves a room`,
	`defuse *`:   `an exit's lock: an exit never leaves a room`,
	`unlock *`:   `an exit's lock: an exit never leaves a room`,
	`lock *`:     `an exit's lock: an exit never leaves a room`,
}

// unboundReason is why an item with no expected binding is skipped, and
// whether unboundItems names it. A starred lock verb holds only for an
// exit's name, a starred cast only for a bare cast.
func unboundReason(t *testing.T, room *rooms.Room, line string) (string, bool) {
	t.Helper()
	if why, ok := unboundItems[line]; ok {
		return why, true
	}
	verb, rest := SplitInput(line)
	why, ok := unboundItems[verb+` *`]
	if !ok {
		return ``, false
	}
	switch verb {
	case `cast`:
		_, target := spells.ResolveSpellGreedy(rest)
		require.Empty(t, target, "%q: only a bare cast is unbound", line)
	default:
		_, exit := room.Exits[strings.Trim(rest, `"`)]
		require.True(t, exit, "%q: only an exit's lock is unbound", line)
	}
	return why, true
}

// itemBinding is one object a level item's press depends on, read from the
// item's text: a room object ("ref"), an item of one of goldenNames' pools
// ("pool"), a pack or bandolier stack named by its pile ref or key
// ("pile"), a recipe
// ("recipe"), a room noun or found hidden noun by its key ("noun", 3n), or
// a companion record by the ref its line names it with ("companion", 3b-1b).
// id names the object by meaning
// (goldenNames: "<creature:2>", "<corpse:3>", "<pack:0>"; a container or a
// recipe as it is), so a fresh build of the scene, whose corpses and items
// carry new ids, finds the same object.
type itemBinding struct {
	kind, id string
}

// rawId is the id name stands for in a build's names: a pool item's
// ShorthandId (never its bare UUID), a figure's or corpse's ref; name
// itself when goldenNames names nothing so (a container's name).
func rawId(t *testing.T, names map[string]string, name string) string {
	t.Helper()
	var ids []string
	for id, n := range names {
		if n == name && (!isPoolName(name) || strings.HasPrefix(id, `!`)) {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		require.False(t, strings.HasPrefix(name, `<`), "premise: this build names %s", name)
		return name
	}
	require.Len(t, ids, 1, "premise: %s names one id", name)
	return ids[0]
}

// poolPrefixes are goldenNames' pool names: the backpack, the bandolier,
// the component bag, the worn slots, storage's slots, and a container's
// contents.
var poolPrefixes = []string{`<pack:`, `<bandolier:`, `<bag:`, `<worn:`, `<stored:`, `<in:`}

// isPoolName reports whether a goldenNames name is a pool item's.
func isPoolName(name string) bool {
	return slices.ContainsFunc(poolPrefixes, func(p string) bool { return strings.HasPrefix(name, p) })
}

// pressable reports whether a visit is a level item a tap presses.
func pressable(v buttons.Visit) bool {
	return v.Item != nil && !v.Item.Opens && v.Item.Line != ``
}

// expectedBindings are the objects a level item's press must depend on,
// worked out from its text, never from its Holds (a dropped Holds must leave
// its binding behind, so the press goes through and the guard fails): its Ref;
// every thing seen here that its Line names as a whole word (namesRef: a
// dropped Ref leaves its binding behind too); every pool item (goldenNames)
// whose id is in its Line or Key; for a craft line, its recipe; and for an
// item keyed "noun:<key>", that room noun or found hidden noun (3n).
func expectedBindings(t *testing.T, it buttons.Item, path []string, seen actions.Visible, names map[string]string) []itemBinding {
	t.Helper()
	var out []itemBinding
	add := func(b itemBinding) {
		if !slices.Contains(out, b) {
			out = append(out, b)
		}
	}
	byMeaning := func(ref string) string {
		if n, ok := names[ref]; ok {
			return n
		}
		return ref
	}
	if it.Ref != `` {
		add(itemBinding{`ref`, byMeaning(it.Ref)})
	}
	for _, th := range seen.Things {
		if th.Ref != `` && namesRef(it.Line, th.Ref) {
			add(itemBinding{`ref`, byMeaning(th.Ref)})
		}
	}
	for _, id := range slices.Sorted(maps.Keys(names)) {
		if n := names[id]; id != `` && isPoolName(n) && (strings.Contains(it.Line, id) || strings.Contains(it.Key, id)) {
			add(itemBinding{`pool`, n})
		}
	}
	// A pack or bandolier stack (goldenNames' "<pile:N>" or "<pile:bN>") its
	// line's pile ref or its key
	// names, read from the canonical text, so a key that starts another
	// (a Spec override's longer key) never counts for it.
	named := canonical(it.Line+` `+it.Key, names)
	for _, n := range slices.Sorted(maps.Values(names)) {
		if strings.HasPrefix(n, `<pile:`) && strings.Contains(named, n) {
			add(itemBinding{`pile`, n})
		}
	}
	switch verb, rest := SplitInput(it.Line); verb {
	case `craft`:
		add(itemBinding{`recipe`, recipeOf(t, it, path, rest)})
	case `companion`, `dismiss`:
		// Plan 3b-1b: a companion line names its record by ref (companionRef),
		// an Assist line with its " assist on"/" assist off" after it.
		ref := strings.TrimSuffix(strings.TrimSuffix(rest, ` assist on`), ` assist off`)
		add(itemBinding{`companion`, ref})
	}
	// A room noun or found hidden noun (3n) is keyed "noun:" + its key.
	if k, ok := strings.CutPrefix(it.Key, `noun:`); ok {
		add(itemBinding{`noun`, k})
	}
	return out
}

// recipeOf is the recipe a craft item crafts: its key when that is a recipe
// (a recipe row), else a recipe step on its path (the slot pick of Task 9),
// else the recipe its line names (Craft's own one-recipe tap).
func recipeOf(t *testing.T, it buttons.Item, path []string, rest string) string {
	t.Helper()
	if crafting.GetRecipe(it.Key) != nil {
		return it.Key
	}
	for _, step := range path {
		if crafting.GetRecipe(step) != nil {
			return step
		}
	}
	r := crafting.FindRecipeByName(rest)
	require.NotNil(t, r, "%q: a craft item names a recipe; teach recipeOf where this one is", it.Line)
	return r.RecipeId
}

// guardCtx is a context on guardDeck for sc's user in room.
func guardCtx(sc touchScene, user *users.UserRecord, room *rooms.Room) *buttons.Context {
	return &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: guardDeck, ScreenReader: sc.sr}
}

// itemIdent is how a level item is known again in another build of its
// scene: its path, key and line with every id named by meaning.
func itemIdent(v buttons.Visit, names map[string]string) string {
	return canonical(fmt.Sprintf(`%q %q %q`, v.Path, v.Item.Key, v.Item.Line), names)
}

// atVisit builds sc afresh in a subtest of t named name, walks its deck,
// and runs at on the n-th visit while that visit's level is the player's
// open one (Walk visits a level's items before it opens any deeper level).
// It fails when the walk is shorter than n.
func atVisit(t *testing.T, sc touchScene, name string, n int,
	at func(t *testing.T, user *users.UserRecord, room *rooms.Room, ctx *buttons.Context, v buttons.Visit, names map[string]string)) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		user, room := startScene(t, sc)
		ctx := guardCtx(sc, user, room)
		names := goldenNames(user, room, ctx.Visible())
		i, done := 0, false
		buttons.Walk(ctx, func(v buttons.Visit) {
			if i == n {
				at(t, user, room, ctx, v, names)
				done = true
			}
			i++
		})
		require.True(t, done, "%s: the walk reached visit %d", sc.name, n)
	})
}

// keepRoom puts back, when t ends, what a binding's removal took from room:
// its creatures, players, floor items, corpses and containers. It runs
// before the scene's own cleanups, which remove what the scene added.
func keepRoom(t *testing.T, room *rooms.Room) {
	mobs, players := room.GetMobs(), room.GetPlayers()
	floor, corpses, conts := slices.Clone(room.Items), slices.Clone(room.Corpses), room.Containers
	t.Cleanup(func() {
		for _, id := range mobs {
			if !slices.Contains(room.GetMobs(), id) {
				room.AddMob(id)
			}
		}
		for _, id := range players {
			if !slices.Contains(room.GetPlayers(), id) {
				room.AddPlayer(id)
			}
		}
		room.Items, room.Corpses, room.Containers = floor, corpses, conts
	})
}

// removeBinding takes b's object away: a room object by hideRef, a pool
// item from its pool by its id, every copy of a stack from the pack and
// the bandolier, a companion record its ref finds (3b-1b), a
// recipe from what the character knows
// (HasRecipe then fails at a station and with Walking Chrysalis alike,
// actions/craft.go:115-123), a noun from the room or a hidden noun's find
// from the character (3n). Each is put back when t ends.
func removeBinding(t *testing.T, user *users.UserRecord, room *rooms.Room, b itemBinding, names map[string]string) {
	t.Helper()
	c := user.Character
	switch b.kind {
	case `ref`:
		keepRoom(t, room)
		hideRef(t, room)(rawId(t, names, b.id))
	case `recipe`:
		known := c.KnownRecipes
		t.Cleanup(func() { c.KnownRecipes = known })
		c.KnownRecipes = maps.Clone(known)
		delete(c.KnownRecipes, b.id)
		require.False(t, c.HasRecipe(b.id), "premise: %s forgotten", b.id)
	case `pool`:
		removePooled(t, user, room, b.id, rawId(t, names, b.id))
	case `pile`:
		// Every copy of the stack goes, from the pack, the bandolier and the
		// component bag (its stack key, items.StackKey with the holder's
		// spoiled test, as the pile ref reads it; Quaff's piles live in the
		// bandolier, 3b-1b; an Items pile is one button across all three,
		// 3b-2c, and its Look at finds a copy in the bag).
		key, spoiled := rawId(t, names, b.id), c.SpoiledNow()
		gone := func(it items.Item) bool { return items.StackKey(it, spoiled(it)) == key }
		was, wasB, wasG := c.Items, c.PotionItems, c.ComponentItems
		t.Cleanup(func() { c.Items, c.PotionItems, c.ComponentItems = was, wasB, wasG })
		c.Items = slices.DeleteFunc(slices.Clone(was), gone)
		c.PotionItems = slices.DeleteFunc(slices.Clone(wasB), gone)
		c.ComponentItems = slices.DeleteFunc(slices.Clone(wasG), gone)
		require.Less(t, len(c.Items)+len(c.PotionItems)+len(c.ComponentItems), len(was)+len(wasB)+len(wasG),
			"premise: the pack, the bandolier or the bag holds the pile %s", b.id)
	case `companion`:
		// The record the ref finds goes (plan 3b-1b). Removing any record
		// changes the list, which holdsCompanion and assistIs refuse.
		was := c.Companions
		t.Cleanup(func() { c.Companions = was })
		ci := c.GetCompanion(b.id)
		require.NotNil(t, ci, "premise: %q finds a companion", b.id)
		i := -1
		for j := range was {
			if &was[j] == ci {
				i = j
			}
		}
		require.GreaterOrEqual(t, i, 0, "premise: %q finds a record of the list", b.id)
		c.Companions = slices.Delete(slices.Clone(was), i, i+1)
		require.Less(t, len(c.Companions), len(was), "premise: a companion was removed for %q", b.id)
	case `noun`:
		// A room noun leaves the room; a found hidden noun's find is
		// forgotten (Character.Discoveries).
		if _, ok := room.Nouns[b.id]; ok {
			nouns := room.Nouns
			t.Cleanup(func() { room.Nouns = nouns })
			room.Nouns = maps.Clone(nouns)
			delete(room.Nouns, b.id)
			return
		}
		require.True(t, room.HiddenNounKnownTo(c, b.id), "premise: %q is a room noun or a found hidden noun", b.id)
		found := c.Discoveries
		t.Cleanup(func() { c.Discoveries = found })
		c.Discoveries = maps.Clone(found)
		c.Discoveries[room.RoomId] = slices.DeleteFunc(slices.Clone(found[room.RoomId]), func(k string) bool { return k == b.id })
		require.False(t, room.HiddenNounKnownTo(c, b.id), "premise: %q forgotten", b.id)
	default:
		t.Fatalf("no remover for a %q binding", b.kind)
	}
}

// removePooled takes the item with ShorthandId ref out of the pool name
// (goldenNames' "<pool:index>") and puts the pool back when t ends.
func removePooled(t *testing.T, user *users.UserRecord, room *rooms.Room, name, ref string) {
	t.Helper()
	c := user.Character
	pool := strings.TrimPrefix(name[:strings.LastIndex(name, `:`)], `<`)
	drop := func(its []items.Item) []items.Item {
		i := slices.IndexFunc(its, func(it items.Item) bool { return it.ShorthandId() == ref })
		require.GreaterOrEqual(t, i, 0, "premise: %s holds %s", name, ref)
		return slices.Delete(slices.Clone(its), i, i+1)
	}
	switch {
	case pool == `pack`:
		was := c.Items
		t.Cleanup(func() { c.Items = was })
		c.Items = drop(was)
	case pool == `bandolier`:
		was := c.PotionItems
		t.Cleanup(func() { c.PotionItems = was })
		c.PotionItems = drop(was)
	case pool == `bag`:
		was := c.ComponentItems
		t.Cleanup(func() { c.ComponentItems = was })
		c.ComponentItems = drop(was)
	case pool == `worn`:
		slots := c.Equipment.AllSlots()
		for _, s := range slots {
			if s.Item.ItemId > 0 && s.Item.ShorthandId() == ref {
				was, slot := *s.Item, s.Item
				t.Cleanup(func() { *slot = was })
				*slot = items.Item{}
				return
			}
		}
		t.Fatalf("premise: a worn slot holds %s", ref)
	case pool == `stored`:
		// The whole slot goes, as storage remove takes a slot's last item.
		was := user.ItemStorage
		t.Cleanup(func() { user.ItemStorage = was })
		slots := was.GetSlots()
		i := slices.IndexFunc(slots, func(s users.StorageSlot) bool { return s.Item.ShorthandId() == ref })
		require.GreaterOrEqual(t, i, 0, "premise: storage holds %s", ref)
		user.ItemStorage = users.Storage{Slots: slices.Delete(slots, i, i+1)}
	case strings.HasPrefix(pool, `in:`):
		cname := strings.TrimPrefix(pool, `in:`)
		conts := room.Containers
		t.Cleanup(func() { room.Containers = conts })
		ct, ok := conts[cname]
		require.True(t, ok, "premise: the container %q is here", cname)
		room.Containers = maps.Clone(conts)
		ct.Items = drop(ct.Items)
		room.Containers[cname] = ct
	default:
		t.Fatalf("no remover for pool %q", pool)
	}
}

// staleProbe is one pressable level item of a scene's walk: its visit's
// place in the walk, how it is known again, and what it is bound to.
type staleProbe struct {
	n        int
	ident    string
	line     string
	bindings []itemBinding
}

// staleProbes walks sc once and returns its pressable level items with
// their expected bindings. An item's Holds must come from a known builder;
// an item with no binding must be one unboundVerbs names (counted in
// skipped by verb).
func staleProbes(t *testing.T, sc touchScene, skipped map[string]int) []staleProbe {
	t.Helper()
	var out []staleProbe
	t.Run(sc.name+`/walk`, func(t *testing.T) {
		user, room := startScene(t, sc)
		ctx := guardCtx(sc, user, room)
		seen := ctx.Visible()
		names := goldenNames(user, room, seen)
		i := 0
		buttons.Walk(ctx, func(v buttons.Visit) {
			defer func() { i++ }()
			// Every walked item's Holds, an opening one's too, comes from a
			// known builder.
			if v.Item != nil && v.Item.Holds != nil {
				h := holdsName(v.Item.Holds)
				_, known := knownHoldsBuilders[h]
				require.True(t, known, "%s: %q (key %q) carries a Holds from %q, a builder the stale guard does not know; teach knownHoldsBuilders and removeBinding",
					sc.name, v.Item.Line, v.Item.Key, h)
			}
			if !pressable(v) {
				return
			}
			it := *v.Item
			bs := expectedBindings(t, it, v.Path, seen, names)
			if len(bs) == 0 {
				_, named := unboundReason(t, room, it.Line)
				require.True(t, named, "%s: %q names no object a test can take away; name it in unboundItems with the reason", sc.name, it.Line)
				verb, _ := SplitInput(it.Line)
				skipped[verb]++
				return
			}
			out = append(out, staleProbe{n: i, ident: itemIdent(v, names), line: it.Line, bindings: bs})
		})
	})
	return out
}

// Every binding goes stale once its object goes (#779 plan 3d, Task 2): for
// each scene, each pressable level item, once per binding read from its
// text (expectedBindings), in a fresh build of the scene: with its level
// open, the item presses; the binding's object is taken away; the press is
// refused. A Holds from a builder the guard does not know fails.
func TestTouchGuard_EveryLevelItemGoesStale(t *testing.T) {
	skipped := map[string]int{}
	checked := map[string]int{}
	for _, sc := range touchScenes {
		for _, p := range staleProbes(t, sc, skipped) {
			for _, b := range p.bindings {
				atVisit(t, sc, fmt.Sprintf(`%s/%d %s %s`, sc.name, p.n, b.kind, b.id), p.n,
					func(t *testing.T, user *users.UserRecord, room *rooms.Room, ctx *buttons.Context, v buttons.Visit, names map[string]string) {
						require.NotNil(t, v.Item, "premise: visit %d is a level item", p.n)
						require.Equal(t, p.ident, itemIdent(v, names), "premise: the walk reaches the same item")
						require.True(t, buttons.Press(ctx.Fresh(), v.Button.Id, false).OK, "premise: %q presses", p.line)
						removeBinding(t, user, room, b, names)
						require.False(t, buttons.Press(ctx.Fresh(), v.Button.Id, false).OK,
							"%s: %q still presses with its %s %s gone", sc.name, p.line, b.kind, b.id)
					})
				checked[b.kind]++
			}
		}
	}
	t.Logf("bindings checked: %v; unbound items skipped by verb: %v", checked, skipped)
	for _, kind := range []string{`ref`, `pool`, `recipe`, `noun`, `companion`} {
		require.Positive(t, checked[kind], "premise: some item has a %s binding", kind)
	}
}

// Every pick names its own object (#779 plan 3d, Task 2): a level item keyed
// by its object (a figure or corpse Ref whose Key is that Ref, or, for a
// figure seen as a shape, whose Key is its VisibleLabels name, B40) is
// labelled as VisibleLabels names that object, in the plain text the deck
// sends (buttons strips markup from every label). The item's own Label is read,
// never the button's, which is cut to six characters. Items keyed otherwise
// (action rows, Buy rows, the spell tap, Taunt, Repeat, fire) are out of
// scope by that rule.
func TestTouchGuard_FigureLabelsMatchTheirRef(t *testing.T) {
	checked, shapes := 0, 0
	for _, sc := range touchScenes {
		t.Run(sc.name, func(t *testing.T) {
			user, room := startScene(t, sc)
			ctx := guardCtx(sc, user, room)
			seen := ctx.Visible()
			labels := actions.VisibleLabels(user, room, seen)
			buttons.Walk(ctx, func(v buttons.Visit) {
				if v.Item == nil || v.Item.Ref == `` {
					return
				}
				th, ok := seen.Find(v.Item.Ref)
				if !ok || (th.Kind != actions.VisibleCreature && th.Kind != actions.VisiblePlayer && th.Kind != actions.VisibleCorpse) {
					return
				}
				// As the deck sends it: buttons strips a label's markup (a
				// corpse at shapes reads "corpse of a figure" in plain text).
				want := ansitags.Parse(labels[th.Ref], ansitags.StripTags)
				byShape := th.Shape() && v.Item.Key == want
				if v.Item.Key != th.Ref && !byShape {
					return
				}
				checked++
				if byShape {
					shapes++
				}
				require.Equal(t, want, v.Item.Label, "%s: the item keyed %q, bound to %s, names it", sc.name, v.Item.Key, th.Ref)
			})
		})
	}
	t.Logf("picks checked: %d, %d of them keyed by a shape's label", checked, shapes)
	require.Positive(t, checked, "premise: some pick is keyed by its object")
	require.Positive(t, shapes, "premise: some pick is keyed by a shape's label (the dim scene)")
}

// topBuildDelta is how far one buttons.BuildTop for sc on deck moves
// counter.
func topBuildDelta(t *testing.T, sc touchScene, deck goldenDeckKind, counter interface{ Load() int64 }) int64 {
	t.Helper()
	var d int64
	t.Run(sc.name+`/`+deck.name, func(t *testing.T) {
		user, room := startScene(t, sc)
		ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: deck.deck, ScreenReader: sc.sr}
		before := counter.Load()
		buttons.BuildTop(ctx)
		d = counter.Load() - before
	})
	return d
}

// The per-round top build makes no labels (#779 plan 3d, Task 2; guard 9):
// on every scene and deck, one BuildTop leaves VisibleLabelsCalls where it
// was. Labels are made only when a level is built. The dim scene is where
// a shape's cell key is its label (cellKey).
func TestTouchGuard_TheTopBuildMakesNoLabels(t *testing.T) {
	for _, sc := range touchScenes {
		for _, d := range goldenDecks {
			require.Zero(t, topBuildDelta(t, sc, d, &actions.VisibleLabelsCalls),
				"%s / %s: the top build made labels", sc.name, d.name)
		}
	}
	// The counter can move: a level that lists figures makes labels.
	t.Run(`premise`, func(t *testing.T) {
		user, room := startScene(t, sceneNamed(t, `a dim room with a creature and two players`))
		ctx := guardCtx(touchScene{}, user, room)
		before := actions.VisibleLabelsCalls.Load()
		buttons.Walk(ctx, func(buttons.Visit) {})
		require.Greater(t, actions.VisibleLabelsCalls.Load(), before, "premise: a level build makes labels")
	})
}

// topBuildScans is how far one BuildTop raises VisibleHereCalls on every
// scene and deck, pinned 2026-12-06 on the code before plan 3d moved any
// target list: once out of a fight, read through ctx.Visible()'s memo
// (topBuildScansExcept lists the others). A later task may lower a number,
// never raise one. The test requires the count exactly, so a lower count
// fails too: that task re-pins it here (or in topBuildScansExcept) with the
// date, and its commit records the lowering.
const topBuildScans = 1

// topBuildScansExcept are the scenes whose top build scans the room other
// than topBuildScans times, by "scene / deck", pinned 2026-12-06: in a
// fight the top reads no room list (Attack's tap and the combat cells read
// the fight's target, a harmful repeat reads nothing, U24).
var topBuildScansExcept = map[string]int64{
	"a fight with two foes / upright":                         0,
	"a fight with two foes / sideways":                        0,
	"a fight with a bow, a potion and a cast / upright":       0,
	"a fight with a bow, a potion and a cast / sideways":      0,
	"a fight against a player with a bow / upright":           0,
	"a fight against a player with a bow / sideways":          0,
	"a caster with a bow in a fight with two foes / upright":  0,
	"a caster with a bow in a fight with two foes / sideways": 0,
	"a foe who left / upright":                                0,
	"a foe who left / sideways":                               0,
}

// topCost is what one BuildTop spends past the room scan, the work
// VisibleHere's memo hides: foe classes read (interactScan.foeReads, each a
// CheckPlayerHarm and HostileTo run), HostileTo calls anywhere
// (actions.HostileToCalls, so one outside the selector counts too), and
// labels and item names made (interactScan.names).
type topCost struct{ foeReads, hostileTo, names int64 }

// topBuildCosts is topCost for every scene and deck, by "scene / deck",
// pinned 2026-12-06 in plan 3d Task 3 before any provider moved onto the
// selector. The face reads (P4) may pass over the candidates as often as
// they like, since foeMemo reads each class once a build; what is pinned is
// what costs. Out of a fight every thing seen is classed once (Attack's
// face); in a fight and in the dark nothing is; no top build makes a name.
// A later task may lower a number, never raise one; the test requires it
// exactly, so a lowering re-pins it here with the date.
var topBuildCosts = map[string]topCost{
	"an NPC room / upright":                                       {2, 1, 0},
	"an NPC room / sideways":                                      {2, 1, 0},
	"a fight with two foes / upright":                             {0, 0, 0},
	"a fight with two foes / sideways":                            {0, 0, 0},
	"a fight with a bow, a potion and a cast / upright":           {0, 0, 0},
	"a fight with a bow, a potion and a cast / sideways":          {0, 0, 0},
	"an empty room / upright":                                     {1, 0, 0},
	"an empty room / sideways":                                    {1, 0, 0},
	"a forge / upright":                                           {2, 1, 0},
	"a forge / sideways":                                          {2, 1, 0},
	"a forge, last craft recorded / upright":                      {2, 1, 0},
	"a forge, last craft recorded / sideways":                     {2, 1, 0},
	"a Walking Chrysalis enchanter / upright":                     {2, 1, 0},
	"a Walking Chrysalis enchanter / sideways":                    {2, 1, 0},
	"a shop / upright":                                            {3, 2, 0},
	"a shop / sideways":                                           {3, 2, 0},
	"a bank / upright":                                            {2, 1, 0},
	"a bank / sideways":                                           {2, 1, 0},
	"two same-stem corpses, one removed / upright":                {4, 1, 0},
	"two same-stem corpses, one removed / sideways":               {4, 1, 0},
	"a player corpse / upright":                                   {3, 1, 0},
	"a player corpse / sideways":                                  {3, 1, 0},
	"a thief / upright":                                           {3, 1, 0},
	"a thief / sideways":                                          {3, 1, 0},
	"a key holder / upright":                                      {3, 1, 0},
	"a key holder / sideways":                                     {3, 1, 0},
	"an enchanting circle / upright":                              {2, 1, 0},
	"an enchanting circle / sideways":                             {2, 1, 0},
	"a forage biome / upright":                                    {2, 1, 0},
	"a forage biome / sideways":                                   {2, 1, 0},
	"a storage room / upright":                                    {2, 1, 0},
	"a storage room / sideways":                                   {2, 1, 0},
	"two swords on the floor / upright":                           {4, 1, 0},
	"two swords on the floor / sideways":                          {4, 1, 0},
	"a screen reader in the NPC room / upright":                   {2, 1, 0},
	"a screen reader in the NPC room / sideways":                  {2, 1, 0},
	"a caster / upright":                                          {5, 2, 0},
	"a caster / sideways":                                         {5, 2, 0},
	"a seated caster / upright":                                   {5, 2, 0},
	"a seated caster / sideways":                                  {5, 2, 0},
	"a screen reader's caster / upright":                          {5, 2, 0},
	"a screen reader's caster / sideways":                         {5, 2, 0},
	"a dim room with a creature and two players / upright":        {4, 0, 0},
	"a dim room with a creature and two players / sideways":       {4, 0, 0},
	"two creatures to talk to / upright":                          {3, 2, 0},
	"two creatures to talk to / sideways":                         {3, 2, 0},
	"a lit room with two players / upright":                       {3, 1, 0},
	"a lit room with two players / sideways":                      {3, 1, 0},
	"a pitch-dark room / upright":                                 {0, 0, 0},
	"a pitch-dark room / sideways":                                {0, 0, 0},
	"an open chest with two items / upright":                      {3, 1, 0},
	"an open chest with two items / sideways":                     {3, 1, 0},
	"a companion / upright":                                       {3, 1, 0},
	"a companion / sideways":                                      {3, 1, 0},
	"a fight against a player with a bow / upright":               {0, 0, 0},
	"a fight against a player with a bow / sideways":              {0, 0, 0},
	"a caster with a bow in a fight with two foes / upright":      {0, 0, 0},
	"a caster with a bow in a fight with two foes / sideways":     {0, 0, 0},
	"a foe who left / upright":                                    {0, 0, 0},
	"a foe who left / sideways":                                   {0, 0, 0},
	"an enchanter with two rings / upright":                       {2, 1, 0},
	"an enchanter with two rings / sideways":                      {2, 1, 0},
	"a raiser whose last cast was a raise at a corpse / upright":  {5, 2, 0},
	"a raiser whose last cast was a raise at a corpse / sideways": {5, 2, 0},
	// 3n Task 7, measured 2026-12-08: the nouns cost the top build nothing
	// (Interact's face reads no Look list).
	"a room of nouns / upright":  {2, 1, 0},
	"a room of nouns / sideways": {2, 1, 0},
	// Plan 3b-1b Task 8, measured 2026-12-14: the room's own Skeleton, as
	// the nouns room; the food, potion and companion cost the top build
	// nothing (More's face reads none of them).
	"a companion and a meal / upright":  {2, 1, 0},
	"a companion and a meal / sideways": {2, 1, 0},
	// Plan 3b-1c-2: People is read only when More opens, so a party adds
	// nothing; the third player here is the third scan.
	"a party leader who follows a creature / upright":  {3, 1, 0},
	"a party leader who follows a creature / sideways": {3, 1, 0},
	"a party invitation / upright":                     {2, 1, 0},
	"a party invitation / sideways":                    {2, 1, 0},
}

// topBuildCostOf is topCost for one BuildTop of sc on deck.
func topBuildCostOf(t *testing.T, sc touchScene, deck goldenDeckKind) topCost {
	t.Helper()
	var c topCost
	t.Run(sc.name+`/`+deck.name+`/cost`, func(t *testing.T) {
		user, room := startScene(t, sc)
		ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: deck.deck, ScreenReader: sc.sr}
		before := actions.HostileToCalls.Load()
		buttons.BuildTop(ctx)
		c.hostileTo = actions.HostileToCalls.Load() - before
		s := interactScanOf(ctx)
		c.foeReads, c.names = int64(s.foeReads), int64(s.names)
	})
	return c
}

// The per-round top build scans the room no more (#779 plan 3d, Task 2):
// one BuildTop raises VisibleHereCalls by its pinned number on every scene
// and deck. From Task 3 what a face spends past the scan is pinned too
// (topBuildCosts), since VisibleHere's memo hides it. Every
// topBuildScansExcept key must name a scene and deck walked here, and
// topBuildCosts must name every one: a dead key (a scene renamed or gone)
// would let its scene fall back to the default unnoticed.
func TestTouchGuard_TheTopBuildScansNoMore(t *testing.T) {
	used, usedCost := map[string]bool{}, map[string]bool{}
	for _, sc := range touchScenes {
		for _, d := range goldenDecks {
			key := sc.name + ` / ` + d.name
			want, ok := topBuildScansExcept[key]
			if ok {
				used[key] = true
			} else {
				want = topBuildScans
			}
			require.Equal(t, want, topBuildDelta(t, sc, d, &actions.VisibleHereCalls), "%s: VisibleHere calls in one top build", key)
			got := topBuildCostOf(t, sc, d)
			t.Logf("%q: {%d, %d, %d},", key, got.foeReads, got.hostileTo, got.names)
			wantCost, ok := topBuildCosts[key]
			require.True(t, ok, "%s: topBuildCosts pins no cost for it", key)
			usedCost[key] = true
			require.Equal(t, wantCost, got, "%s: foe reads, HostileTo calls and names in one top build", key)
		}
	}
	for _, key := range slices.Sorted(maps.Keys(topBuildScansExcept)) {
		require.True(t, used[key], "topBuildScansExcept names %q, which is no scene and deck walked here", key)
	}
	for _, key := range slices.Sorted(maps.Keys(topBuildCosts)) {
		require.True(t, usedCost[key], "topBuildCosts names %q, which is no scene and deck walked here", key)
	}
}

// targetSources are the reads that build a target list (plan 3d U4): what
// is here, what the player carries or wears. Each names the receiver it
// must have, matched on the chain's last name ("" any receiver), so a
// LevelFace's Items never counts (U4). A range over a room's Containers
// is one too (targetReads); an index of one named container is not.
var targetSources = []struct{ sel, recv string }{
	{`Things`, ``}, {`Corpses`, ``}, {`PotionItems`, ``}, {`ComponentItems`, ``},
	{`GetAllWornItems`, ``}, {`GetComponentBagContents`, ``}, {`CarriedThrowables`, ``},
	{`GetAllBackpackItems`, ``}, {`GetAllCarriedItems`, ``}, {`GetAllFloorItems`, ``},
	{`KnownExitsAt`, ``}, {`Exits`, ``}, {`VisibleHere`, ``}, {`VisibleLabels`, ``}, {`WalkItems`, ``},
	{`GetMobs`, ``}, {`GetPlayers`, ``}, {`Equipment`, ``},
	{`Items`, `Character`}, {`Items`, `Loot`}, {`Items`, `Containers`}, {`Items`, `room`}, {`Items`, `Room`},
	// Storage's slots (touch 3b-0a Task 8: Take out lists them, tkStored).
	{`GetSlots`, `ItemStorage`}, {`GetItems`, `ItemStorage`},
}

// targetSourceCall is the one bare call that builds a target list: the
// enchant slot candidates (enchant_slot.go), read through touch_targets.go
// alone.
const targetSourceCall = `buildSlotCandidates`

// targetHomeAllowed are the reads outside touch_targets.go that decide
// whether a cell exists or how it reads, never which targets it lists,
// keyed "file|function|selector" (function as targetFuncName names it),
// each with why. A stale entry fails TestTouchTargets_EverySourceIsReal.
var targetHomeAllowed = map[string]string{
	`touch_interact_floor.go|interactScan.lootable|Items`: `whether one corpse holds an item the player may take now (D1); ` +
		`a yes or no that touch_targets.go's lootableTarget calls as the corpse pick's legal check, listing nothing`,
	`touch_interact_floor.go|interactScan.corpseActions|Items`: `whether Salvage is dimmed: the corpse still holds loot (B20); ` +
		`it lists nothing`,
	`touch_interact_trade.go|merchantsHere|GetPlayers`: `who the dealer is (dealer, R23: one merchant a room); ` +
		`the Shop cell exists only with one seen clearly, and no line names a merchant`,
	`touch_interact_trade.go|merchantsHere|GetMobs`: `who the dealer is (dealer, R23: one merchant a room); ` +
		`the Shop cell exists only with one seen clearly, and no line names a merchant`,
	`touch_interact_trade.go|shopLevel|GetMobs`: `whether Offer shows: a merchant mob is here, offer's own gate ` +
		`(offer.go, room.GetMobs(rooms.FindMerchant)); it lists nothing`,
}

// targetRead is one read of a target source: its line, the function it
// sits in, and the selector (or bare call) read.
type targetRead struct {
	line    int
	fn, sel string
}

// targetFuncName names a function as the finder-view guard does:
// "Recv.Name" for a method, "Name" for a function.
func targetFuncName(fd *ast.FuncDecl) string {
	if fd.Recv == nil || len(fd.Recv.List) == 0 {
		return fd.Name.Name
	}
	t := fd.Recv.List[0].Type
	if st, ok := t.(*ast.StarExpr); ok {
		t = st.X
	}
	if id, ok := t.(*ast.Ident); ok {
		return id.Name + `.` + fd.Name.Name
	}
	return fd.Name.Name
}

// targetContainerMap is the kind of a room's whole Containers map, kept
// apart from Containers (one container) so an index of the map is one
// container and never the list. It holds a space, so no identifier's own
// name can be it.
const targetContainerMap = `Containers map`

// targetCallEnds are the calls whose result a chain ends in, by callee
// name: a character, a room.
var targetCallEnds = map[string]string{
	`GetCharacter`: `Character`, `LoadRoom`: `Room`, `LoadRoomInstance`: `Room`,
}

// targetChainEnds are the names a receiver chain ends in: Character for
// u.Character or actor.GetCharacter(), Room for rooms.LoadRoom(id),
// Containers and targetContainerMap for r.Containers, Containers alone
// for an index of that map, the identifier itself and every kind it is an
// alias of for an identifier; none for another call or anything else. A
// name ending "room" or "Room" ends in both, so a local room and ctx.Room
// read alike.
func targetChainEnds(e ast.Expr, aliases map[string]map[string]bool) map[string]bool {
	ends := map[string]bool{}
	switch x := e.(type) {
	case *ast.Ident:
		ends[x.Name] = true
		for k := range aliases[x.Name] {
			ends[k] = true
		}
	case *ast.SelectorExpr:
		ends[x.Sel.Name] = true
		if x.Sel.Name == `Containers` {
			ends[targetContainerMap] = true
		}
	case *ast.CallExpr:
		name := ``
		switch f := x.Fun.(type) {
		case *ast.SelectorExpr:
			name = f.Sel.Name
		case *ast.Ident:
			name = f.Name
		}
		if k, ok := targetCallEnds[name]; ok {
			ends[k] = true
		}
	case *ast.IndexExpr:
		if targetChainEnds(x.X, aliases)[targetContainerMap] {
			ends[`Containers`] = true
		}
	case *ast.ParenExpr:
		return targetChainEnds(x.X, aliases)
	case *ast.StarExpr:
		return targetChainEnds(x.X, aliases)
	case *ast.UnaryExpr:
		return targetChainEnds(x.X, aliases)
	}
	if ends[`room`] || ends[`Room`] {
		ends[`room`], ends[`Room`] = true, true
	}
	return ends
}

// targetAliasKinds are the chain ends an identifier can stand for: a
// character, a corpse's loot, a room's container, a room's whole
// Containers map, a room.
var targetAliasKinds = map[string]bool{`Character`: true, `Loot`: true, `Containers`: true,
	targetContainerMap: true, `Room`: true}

// targetTypeKind is the alias kind a declared type gives: Character for
// characters.Character, Containers for rooms.Container, Room for
// rooms.Room, or a pointer to one; "" otherwise.
func targetTypeKind(e ast.Expr) string {
	if st, ok := e.(*ast.StarExpr); ok {
		e = st.X
	}
	sel, ok := e.(*ast.SelectorExpr)
	if !ok {
		return ``
	}
	pkg, ok := sel.X.(*ast.Ident)
	switch {
	case !ok:
		return ``
	case pkg.Name == `characters` && sel.Sel.Name == `Character`:
		return `Character`
	case pkg.Name == `rooms` && sel.Sel.Name == `Container`:
		return `Containers`
	case pkg.Name == `rooms` && sel.Sel.Name == `Room`:
		return `Room`
	}
	return ``
}

// targetAliases maps each identifier in decl that stands for a character,
// a loot, a container or a room to the set of those kinds: parameters and
// vars of such a type, identifiers assigned from a chain ending in one,
// range values over Containers. A name only ever gains kinds, never loses
// one, so the pass repeats until a pass adds none and always ends (each
// name has at most len(targetAliasKinds) kinds); an alias of an alias
// counts. Names are not scoped: a name reused for two kinds counts as
// both wherever it is read.
func targetAliases(decl ast.Node) map[string]map[string]bool {
	aliases := map[string]map[string]bool{}
	add := func(e ast.Expr, kind string) bool {
		id, ok := e.(*ast.Ident)
		if !ok || id.Name == `_` || !targetAliasKinds[kind] || aliases[id.Name][kind] {
			return false
		}
		if aliases[id.Name] == nil {
			aliases[id.Name] = map[string]bool{}
		}
		aliases[id.Name][kind] = true
		return true
	}
	addEnds := func(e ast.Expr, rhs ast.Expr) bool {
		added := false
		for k := range targetChainEnds(rhs, aliases) {
			added = add(e, k) || added
		}
		return added
	}
	for changed := true; changed; {
		changed = false
		ast.Inspect(decl, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.Field:
				for _, name := range x.Names {
					changed = add(name, targetTypeKind(x.Type)) || changed
				}
			case *ast.ValueSpec:
				for i, name := range x.Names {
					if x.Type != nil {
						changed = add(name, targetTypeKind(x.Type)) || changed
					} else if len(x.Values) == len(x.Names) {
						changed = addEnds(name, x.Values[i]) || changed
					}
				}
			case *ast.AssignStmt:
				if len(x.Lhs) == len(x.Rhs) {
					for i, lhs := range x.Lhs {
						changed = addEnds(lhs, x.Rhs[i]) || changed
					}
				} else if len(x.Lhs) == 2 && len(x.Rhs) == 1 {
					// c, ok := r.Containers[name]: the comma-ok index.
					changed = addEnds(x.Lhs[0], x.Rhs[0]) || changed
				}
			case *ast.RangeStmt:
				if x.Value != nil && targetChainEnds(x.X, aliases)[targetContainerMap] {
					changed = add(x.Value, `Containers`) || changed
				}
			}
			return true
		})
	}
	return aliases
}

// targetIsSource reports whether a selector reads a target source: its
// name is in targetSources and its receiver chain ends where that source
// says.
func targetIsSource(x *ast.SelectorExpr, aliases map[string]map[string]bool) bool {
	for _, src := range targetSources {
		if x.Sel.Name == src.sel && (src.recv == `` || targetChainEnds(x.X, aliases)[src.recv]) {
			return true
		}
	}
	return false
}

// targetReads parses one file's source and returns every read of a target
// source in it, by syntax alone (no go/types: golang.org/x/tools is not in
// go.mod). Comments and strings are never read.
func targetReads(name, src string) ([]targetRead, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, name, src, 0)
	if err != nil {
		return nil, err
	}
	var out []targetRead
	for _, decl := range f.Decls {
		fn := `(package)`
		if fd, ok := decl.(*ast.FuncDecl); ok {
			fn = targetFuncName(fd)
		}
		aliases := targetAliases(decl)
		ast.Inspect(decl, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.SelectorExpr:
				if targetIsSource(x, aliases) {
					out = append(out, targetRead{fset.Position(x.Sel.Pos()).Line, fn, x.Sel.Name})
				}
			case *ast.CallExpr:
				if id, ok := x.Fun.(*ast.Ident); ok && id.Name == targetSourceCall {
					out = append(out, targetRead{fset.Position(id.Pos()).Line, fn, id.Name})
				}
				// The whole Containers map handed to a call (maps.Keys,
				// len) is the list too; one container by index is not.
				for _, arg := range x.Args {
					if targetChainEnds(arg, aliases)[targetContainerMap] {
						out = append(out, targetRead{fset.Position(arg.Pos()).Line, fn, `Containers`})
					}
				}
			case *ast.RangeStmt:
				// Every container here, by key or by value; an index of
				// one named container is not a list.
				if targetChainEnds(x.X, aliases)[targetContainerMap] {
					out = append(out, targetRead{fset.Position(x.X.Pos()).Line, fn, `Containers`})
				}
			}
			return true
		})
	}
	return out, nil
}

// targetHomeViolations names each read of a target source in one file's
// source that targetHomeAllowed does not list, as "file:line function
// selector". A file that does not parse is one violation.
func targetHomeViolations(name, src string) []string {
	reads, err := targetReads(name, src)
	if err != nil {
		return []string{fmt.Sprintf("%s: does not parse: %v", name, err)}
	}
	var out []string
	for _, r := range reads {
		if _, ok := targetHomeAllowed[name+`|`+r.fn+`|`+r.sel]; !ok {
			out = append(out, fmt.Sprintf("%s:%d %s %s", name, r.line, r.fn, r.sel))
		}
	}
	return out
}

// touchSourceFiles are the non-test touch_*.go files of this package but
// touch_targets.go, the one home, by name with their source.
func touchSourceFiles(t *testing.T) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(`.`)
	require.NoError(t, err)
	files := map[string]string{}
	for _, e := range entries {
		n := e.Name()
		if !strings.HasPrefix(n, `touch_`) || !strings.HasSuffix(n, `.go`) ||
			strings.HasSuffix(n, `_test.go`) || n == `touch_targets.go` {
			continue
		}
		b, err := os.ReadFile(n)
		require.NoError(t, err)
		files[n] = string(b)
	}
	require.Contains(t, files, `touch_interact.go`, "premise: the scan reads this package's touch files")
	return files
}

// Every target list lives in touch_targets.go (#779 plan 3d, Task 8): no
// other touch file reads what is here, what the player carries or wears,
// except where targetHomeAllowed says why.
func TestTouchTargets_OneHome(t *testing.T) {
	files := touchSourceFiles(t)
	var out []string
	for _, n := range slices.Sorted(maps.Keys(files)) {
		out = append(out, targetHomeViolations(n, files[n])...)
	}
	require.Empty(t, out, "target lists read outside touch_targets.go:\n%s", strings.Join(out, "\n"))
}

// The one-home guard's premises: every source it looks for is a real
// selector (or, for the bare call, a real function) in this package,
// internal/actions, internal/buttons, internal/characters or
// internal/rooms (GetAllCarriedItems and GetAllFloorItems are read only
// there and further out), so a typo cannot pass silently; every receiver
// it requires is a real selector too; every allowlist entry still matches
// a read.
func TestTouchTargets_EverySourceIsReal(t *testing.T) {
	names, funcs := map[string]bool{}, map[string]bool{}
	for _, dir := range []string{`.`, `../actions`, `../buttons`, `../characters`, `../rooms`} {
		entries, err := os.ReadDir(dir)
		require.NoError(t, err)
		for _, e := range entries {
			if !strings.HasSuffix(e.Name(), `.go`) || strings.HasSuffix(e.Name(), `_test.go`) {
				continue
			}
			f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, e.Name()), nil, 0)
			require.NoError(t, err)
			ast.Inspect(f, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.SelectorExpr:
					names[x.Sel.Name] = true
				case *ast.FuncDecl:
					funcs[x.Name.Name] = true
				}
				return true
			})
		}
	}
	for _, src := range targetSources {
		require.True(t, names[src.sel], "%s is read as a selector nowhere", src.sel)
		if src.recv != `` {
			require.True(t, names[src.recv], "%s (the receiver of %s) is read as a selector nowhere", src.recv, src.sel)
		}
	}
	require.True(t, funcs[targetSourceCall], "%s is declared nowhere", targetSourceCall)
	for _, call := range slices.Sorted(maps.Keys(targetCallEnds)) {
		require.True(t, funcs[call], "%s (a call a chain ends in) is declared nowhere", call)
	}
	seen := map[string]bool{}
	for n, src := range touchSourceFiles(t) {
		reads, err := targetReads(n, src)
		require.NoError(t, err)
		for _, r := range reads {
			seen[n+`|`+r.fn+`|`+r.sel] = true
		}
	}
	for _, key := range slices.Sorted(maps.Keys(targetHomeAllowed)) {
		require.True(t, seen[key], "targetHomeAllowed names %q, which matches no read", key)
	}
}

// The one-home guard can fail: each read a target list is built from is
// named, through a call, a field chain, an alias, a parameter's or var's
// type and a container index; a LevelFace's Items, a comment and a string
// are not.
func TestTouchTargets_TheOneHomeGuardCanFail(t *testing.T) {
	file := func(body string) string {
		return "package p\n\nfunc f() {\n" + body + "\n}\n"
	}
	for _, c := range []struct {
		name, src string
		want      []string
	}{
		{`a range over Things`, file(`for _, th := range s.seen().Things {}`), []string{`probe.go:4 f Things`}},
		{`a character's items`, file(`_ = u.Character.Items`), []string{`probe.go:4 f Items`}},
		{`a level face's items`, file(`_ = lf.Items`), nil},
		{`an alias of a character`, file("c := s.user.Character\n_ = c.Items"), []string{`probe.go:5 f Items`}},
		{`an alias of an alias`, file("c := s.user.Character\nd := c\n_ = d.Items"), []string{`probe.go:6 f Items`}},
		{`a parameter typed as a character`, "package p\n\nfunc f(c *characters.Character) { _ = c.Items }\n", []string{`probe.go:3 f Items`}},
		{`a var typed as a container`, file("var ct rooms.Container\n_ = ct.Items"), []string{`probe.go:5 f Items`}},
		{`a container by index`, file(`_ = r.Containers[n].Items`), []string{`probe.go:4 f Items`}},
		{`a container by comma-ok index`, file("ct, ok := r.Containers[n]\n_ = ok\n_ = ct.Items"), []string{`probe.go:6 f Items`}},
		{`a range value over containers`, file(`for _, ct := range r.Containers { _ = ct.Items }`),
			[]string{`probe.go:4 f Containers`, `probe.go:4 f Items`}},
		{`a key-only range over containers`, file(`for name := range room.Containers { _ = name }`), []string{`probe.go:4 f Containers`}},
		{`a key-value range over containers`, file(`for name, ct := range s.room.Containers { _, _ = name, ct.Lock }`),
			[]string{`probe.go:4 f Containers`}},
		{`one named container's lock`, file("ct, ok := s.room.Containers[name]\n_ = ok\n_ = ct.Lock"), nil},
		{`the containers map handed to a call`, file(`for _, n := range slices.Sorted(maps.Keys(s.room.Containers)) { _ = n }`),
			[]string{`probe.go:4 f Containers`}},
		{`an alias of the containers map handed to a call`, file("cs := s.room.Containers\n_ = maps.Keys(cs)"),
			[]string{`probe.go:5 f Containers`}},
		{`a range over an alias of the containers map`, file("cs := r.Containers\nfor n := range cs { _ = n }"),
			[]string{`probe.go:5 f Containers`}},
		{`one named container handed to a call`, file(`_ = lockOf(s.room.Containers[name])`), nil},
		{`a loaded room's items`, file(`_ = rooms.LoadRoom(id).Items`), []string{`probe.go:4 f Items`}},
		{`a room instance's items`, file(`_ = rooms.LoadRoomInstance(id).Items`), []string{`probe.go:4 f Items`}},
		{`an alias of a loaded room`, file("r := rooms.LoadRoom(id)\n_ = r.Items"), []string{`probe.go:5 f Items`}},
		{`the backpack`, file(`_ = u.Character.GetAllBackpackItems()`), []string{`probe.go:4 f GetAllBackpackItems`}},
		{`everything carried`, file(`_ = c.GetAllCarriedItems()`), []string{`probe.go:4 f GetAllCarriedItems`}},
		{`the floor`, file(`_ = room.GetAllFloorItems(false)`), []string{`probe.go:4 f GetAllFloorItems`}},
		{`the exits`, file(`_ = s.room.Exits`), []string{`probe.go:4 f Exits`}},
		{`the scan's room's items`, file(`_ = s.room.Items`), []string{`probe.go:4 f Items`}},
		{`the context's room's items`, file(`_ = ctx.Room.Items`), []string{`probe.go:4 f Items`}},
		{`a local room's items`, file(`_ = room.Items`), []string{`probe.go:4 f Items`}},
		{`a parameter typed as a room`, "package p\n\nfunc f(r *rooms.Room) { _ = r.Items }\n", []string{`probe.go:3 f Items`}},
		{`an alias of a room`, file("r := s.room\n_ = r.Items"), []string{`probe.go:5 f Items`}},
		{`a character through GetCharacter`, file(`_ = actor.GetCharacter().Items`), []string{`probe.go:4 f Items`}},
		{`a call that is not GetCharacter`, file(`_ = actor.GetFace().Items`), nil},
		{`one name, a character then a container`,
			"package p\n\nfunc f(c *characters.Character) {\n_ = c.Name\nfor _, c := range r.Containers {\n_ = c.Items\n}\n}\n",
			[]string{`probe.go:5 f Containers`, `probe.go:6 f Items`}},
		{`one name, a character then a loot`, file("c := u.Character\n_ = c.Name\n{\nc := corpse.Loot\n_ = c.Items\n}"),
			[]string{`probe.go:8 f Items`}},
		{`a corpse's loot`, file(`_ = c.Loot.Items`), []string{`probe.go:4 f Items`}},
		{`a method`, "package p\n\nfunc (s *interactScan) f() { _ = s.seen().Things }\n", []string{`probe.go:3 interactScan.f Things`}},
		{`storage's slots`, file(`_ = s.user.ItemStorage.GetSlots()`), []string{`probe.go:4 f GetSlots`}},
		{`storage's items`, file(`_ = u.ItemStorage.GetItems()`), []string{`probe.go:4 f GetItems`}},
		{`a level face's slots`, file(`_ = lf.GetSlots()`), nil},
		{`the enchant slots`, file(`_ = buildSlotCandidates(eq, kind)`), []string{`probe.go:4 f buildSlotCandidates`}},
		{`in a comment`, file("// s.seen().Things and u.Character.Items\n/* c := s.user.Character; _ = c.Items */"), nil},
		{`in a string`, file("_ = `s.seen().Things u.Character.Items`\n_ = \"c := s.user.Character; _ = c.Items\""), nil},
	} {
		require.Equal(t, c.want, targetHomeViolations(`probe.go`, c.src), c.name)
	}
}
