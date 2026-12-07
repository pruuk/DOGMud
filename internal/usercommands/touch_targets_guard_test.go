package usercommands

import (
	"fmt"
	"maps"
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
	`carriedAnywhere`: `a carried item is still in the backpack or the bandolier`,
	`findsItem`:       `identify still finds the item (the component bag too)`,
	`inContainer`:     `a container is here, unlocked, and still holds the item`,
	`recipeHolds`:     `the recipe is still known and not locked here`,
	`wornHolds`:       `the worn item is still in its slot (Task 9)`,
	`bothHold`:        `two checks at once (Task 9's slot item)`,
	`castable`:        `the spell is still one the deck lists`,
	`rhetoricHolds`:   `the Rhetoric move is still listed`,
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
	`look`:    `looks at the room`,
	`search`:  `searches the room`,
	`forage`:  `forages the room`,
	`get all`: `takes every floor item at once`,
	`list`:    `the merchant's whole list (the merchant is the Buy rows' binding)`,
	`bank`:    `the player's own bank`,
	`storage`: `the player's own storage`,
	`stow`:    `the player's own pack into storage`,
	`cancel`:  `cancels the player's own action`,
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
// ("pool"), or a recipe ("recipe"). id names the object by meaning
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
// the component bag, the worn slots, and a container's contents.
var poolPrefixes = []string{`<pack:`, `<bandolier:`, `<bag:`, `<worn:`, `<in:`}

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
// whose id is in its Line or Key; and for a craft line, its recipe.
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
	if verb, rest := SplitInput(it.Line); verb == `craft` {
		add(itemBinding{`recipe`, recipeOf(t, it, path, rest)})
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
// item from its pool by its id, a recipe from what the character knows
// (HasRecipe then fails at a station and with Walking Chrysalis alike,
// actions/craft.go:115-123). Each is put back when t ends.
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
	for _, kind := range []string{`ref`, `pool`, `recipe`} {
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
