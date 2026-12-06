package usercommands

import (
	"fmt"
	"maps"
	"os"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// The golden record of the touch deck (#779 plan 3d, Task 1): every
// touchScenes scene, upright and sideways, walked to MaxDepth, every
// button written as one line with its bindings. Plan 3d moves every target
// list into touch_targets.go and promises players see no change; this
// record, taken before any code moved, is the referee. Regenerate with
//
//	UPDATE_TOUCH_GOLDEN=1 go test ./internal/usercommands/ -run TestTouchDeck_Golden
//
// and read the diff line by line before committing it.

// touchGoldenPath is the record, relative to the package.
const touchGoldenPath = `testdata/touch_deck_golden.txt`

// goldenDeckKind is one deck report the record walks each scene on.
type goldenDeckKind struct {
	name string
	deck connections.DeckReport
}

// goldenDecks are the upright phone (guard 1's) and the sideways one, both
// reporting six characters a cell line as the web client does (B24).
var goldenDecks = func() []goldenDeckKind {
	up, side := uprightDeck, sidewaysTestDeck
	up.CellChars, side.CellChars = 6, 6
	return []goldenDeckKind{{`upright`, up}, {`sideways`, side}}
}()

// goldenNames maps each object a scene holds to a name that means the same
// on every run: a figure or corpse by its kind and its place in what the
// player sees (Visible's order), a carried, bandolier, worn or container
// item by its pool and index. Ordinals in labels ("Skeleton #2") and slot
// specifiers ("ring#2") are left alone: they are what the player reads. So
// is a container's ref, its name ("wooden chest"): it is the same on every
// run and the player reads it in arias.
func goldenNames(u *users.UserRecord, r *rooms.Room, v actions.Visible) map[string]string {
	out := map[string]string{}
	for i, th := range v.Things {
		if th.Ref != `` && th.Kind != actions.VisibleContainer {
			out[th.Ref] = fmt.Sprintf(`<%s:%d>`, th.Kind, i)
		}
	}
	pool := func(name string, its []items.Item) {
		for i := range its {
			// An empty slot (ItemId < 1) has ShorthandId "", and an inline
			// test item a nil UUID ("0"): mapping either would rewrite every
			// line (items.go:586-589, uuid.go:91-95).
			if its[i].ItemId < 1 {
				continue
			}
			n := fmt.Sprintf(`<%s:%d>`, name, i)
			out[its[i].ShorthandId()] = n
			if !its[i].UUID.IsNil() {
				out[its[i].UUID.String()] = n // a slot item's key (Task 9)
			}
		}
	}
	c := u.Character
	pool(`pack`, c.Items)
	pool(`bandolier`, c.PotionItems)
	pool(`bag`, c.GetComponentBagContents())
	pool(`worn`, c.GetAllWornItems())
	for name, ct := range r.Containers {
		pool(`in:`+name, ct.Items)
	}
	return out
}

// canonical replaces each id in s by its name, longest id first, so an id
// inside another (a uuid inside its ShorthandId, corpse!9 inside corpse!91)
// never wins by map order.
func canonical(s string, names map[string]string) string {
	ids := slices.Collect(maps.Keys(names))
	slices.SortFunc(ids, func(a, b string) int {
		if len(a) != len(b) {
			return len(b) - len(a)
		}
		return strings.Compare(a, b)
	})
	for _, id := range ids {
		if id != `` {
			s = strings.ReplaceAll(s, id, names[id])
		}
	}
	return s
}

// funcSuffix matches a closure's place in its builder (".func3", ".func3.1").
var funcSuffix = regexp.MustCompile(`\.func\d+(\.\d+)*$`)

// holdsName names a Holds func by its builder alone ("carries"): FuncForPC
// prefixes the chain the builder was inlined into, which changes when a call
// site moves or the flags change (U26), so only the segment before .funcN is
// kept. "-" for none. What the check does is recorded beside it (holdsNow).
func holdsName(h func(*buttons.Context) bool) string {
	if h == nil {
		return `-`
	}
	full := funcSuffix.ReplaceAllString(runtime.FuncForPC(reflect.ValueOf(h).Pointer()).Name(), ``)
	return full[strings.LastIndex(full, `.`)+1:]
}

// requireCleanUser holds the premise the shared user 1 needs before a scene
// is built (plan 3d Task 1 step 2): nothing carried, the special-move timer
// free, forage ready. Leftover deck state outside the user record (the cell
// memo, a settled fight, the last cast and craft, U25) is dropped by
// buttons.Forget before this runs.
func requireCleanUser(t *testing.T, u *users.UserRecord) {
	t.Helper()
	c := u.Character
	require.Empty(t, c.Items, "premise: an empty backpack")
	require.Empty(t, c.PotionItems, "premise: an empty bandolier")
	require.True(t, actions.SpecialMoveReady(c), "premise: the special-move timer is free")
	require.True(t, c.CooldownReady(`forage`), "premise: forage is ready")
	_, fought := buttons.FightOf(u.UserId)
	require.False(t, fought, "premise: no settled fight")
	_, cast := buttons.LastCastOf(u.UserId)
	require.False(t, cast, "premise: no last cast")
}

// goldenDeck builds sc as guard 1 does (U8), on deck, and returns its
// record: one line per button the walk visits, ids replaced by goldenNames
// taken once from the scene's Visible. With fresh, every level is built on
// its own fresh context (buttons.WalkFresh), as production builds each Open.
func goldenDeck(t *testing.T, sc touchScene, deckName string, deck connections.DeckReport, fresh bool) string {
	t.Helper()
	var out string
	t.Run(fmt.Sprintf(`%s/%s/fresh=%v`, sc.name, deckName, fresh), func(t *testing.T) {
		t.Cleanup(seedAllRegistries())
		user, room := getTestUserAndRoom(t)
		buttons.Forget(user.UserId)
		t.Cleanup(func() { buttons.Forget(user.UserId) })
		requireCleanUser(t, user)
		if sc.setup != nil {
			sc.setup(t, user, room)
		}
		out = recordDeck(user, room, sc, deckName, deck, fresh)
	})
	return out
}

// goldenHeader opens one scene's section of the record on one deck.
func goldenHeader(scene, deckName string) string {
	return fmt.Sprintf("== %s / %s\n", scene, deckName)
}

// recordDeck walks user's deck in room and writes the record lines.
func recordDeck(user *users.UserRecord, room *rooms.Room, sc touchScene, deckName string, deck connections.DeckReport, fresh bool) string {
	ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: deck, ScreenReader: sc.sr}
	names := goldenNames(user, room, ctx.Visible())
	q := func(s string) string { return fmt.Sprintf(`%q`, canonical(s, names)) }
	var b strings.Builder
	b.WriteString(goldenHeader(sc.name, deckName))
	var lastLevel *buttons.Level
	visit := func(v buttons.Visit) {
		bt := v.Button
		path := make([]string, len(v.Path))
		for i, p := range v.Path {
			path[i] = q(p)
		}
		if v.Level != nil && v.Level != lastLevel {
			lastLevel = v.Level
			back := `-`
			if v.Level.Back != nil {
				back = q(v.Level.Back.Label) + `/` + q(v.Level.Back.Aria)
			}
			fmt.Fprintf(&b, "  L root=%s depth=%d path=[%s] back=%s more=%v stay=%v items=%d\n",
				q(v.Root), v.Depth, strings.Join(path, ` `), back, v.Level.More, v.Level.Stay, len(v.Level.Items))
		}
		fmt.Fprintf(&b, "  %s root=%s home=%s depth=%d path=[%s] cell=%d label=%s aria=%s icon=%s kind=%s bhome=%s dim=%v warn=%s long=%v opens=%v longOpens=%v plain=%v pin=%v health=%d flee=%v",
			map[bool]string{true: `I`, false: `T`}[v.Item != nil], q(v.Root), q(v.RootHome), v.Depth, strings.Join(path, ` `),
			bt.Cell, q(bt.Label), q(bt.Aria), q(bt.Icon), q(bt.Kind), q(bt.Home), bt.Dim, q(bt.Warn), bt.Long, bt.Opens, bt.LongOpens,
			bt.Plain, bt.Pin, bt.Health, bt.Flee)
		if it := v.Item; it != nil {
			holdsNow := `-`
			if it.Holds != nil {
				holdsNow = fmt.Sprint(it.Holds(ctx.Fresh()))
			}
			fmt.Fprintf(&b, " | key=%s ref=%s need=%d holds=%s holdsNow=%s line=%s sub=%s longSub=%s itemHome=%s itemKind=%s stay=%v",
				q(it.Key), q(it.Ref), it.Need, holdsName(it.Holds), holdsNow, q(it.Line), q(it.Sub), q(it.LongSub),
				q(it.Home), q(it.Kind), v.Level.Stay)
		} else if !bt.Opens {
			// A top-level button that runs a line, pressed as the deck presses
			// it; with a long press of its own, that press too.
			res := v.Press(false)
			fmt.Fprintf(&b, " | press=%s ok=%v stay=%v", q(res.Line), res.OK, res.Stay)
			if bt.Long && !bt.LongOpens {
				res = v.Press(true)
				fmt.Fprintf(&b, " longPress=%s ok=%v stay=%v", q(res.Line), res.OK, res.Stay)
			}
		}
		b.WriteString("\n")
	}
	if fresh {
		buttons.WalkFresh(ctx, visit)
	} else {
		buttons.Walk(ctx, visit)
	}
	return b.String()
}

// requireSameRecord fails with the first lines where got leaves want.
func requireSameRecord(t *testing.T, want, got, what string) {
	t.Helper()
	if want == got {
		return
	}
	w, g := strings.Split(want, "\n"), strings.Split(got, "\n")
	for i := range max(len(w), len(g)) {
		var wl, gl string
		if i < len(w) {
			wl = w[i]
		}
		if i < len(g) {
			gl = g[i]
		}
		if wl != gl {
			section := ``
			for j := min(i, len(g)-1); j >= 0; j-- {
				if strings.HasPrefix(g[j], `== `) {
					section = g[j]
					break
				}
			}
			t.Fatalf("%s differs first at line %d (%s):\nwant: %s\ngot:  %s\n(want %d lines, got %d)",
				what, i+1, section, wl, gl, len(w), len(g))
		}
	}
}

// readGoldenRecord is the committed record, line endings made LF.
func readGoldenRecord(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(touchGoldenPath)
	require.NoError(t, err, "the record exists; regenerate it with UPDATE_TOUCH_GOLDEN=1")
	return strings.ReplaceAll(string(raw), "\r\n", "\n")
}

// recordSection is one scene's section of record on one deck.
func recordSection(t *testing.T, record, scene, deckName string) string {
	t.Helper()
	head := goldenHeader(scene, deckName)
	i := strings.Index(record, head)
	require.GreaterOrEqual(t, i, 0, "the record holds %q", head)
	rest := record[i+len(head):]
	if j := strings.Index(rest, "\n== "); j >= 0 {
		rest = rest[:j+1]
	}
	return head + rest
}

// TestTouchDeck_Golden walks every scene on both decks, twice: the shared
// walk (one context, as the guards walk) is the record; the fresh walk
// (each level on its own context, as production builds) must equal it, so a
// level that leans on what the top's face left in the memo fails here.
func TestTouchDeck_Golden(t *testing.T) {
	var b strings.Builder
	for _, sc := range touchScenes {
		for _, d := range goldenDecks {
			shared := goldenDeck(t, sc, d.name, d.deck, false)
			fresh := goldenDeck(t, sc, d.name, d.deck, true)
			require.NotEmpty(t, shared, "%s / %s: the walk ran", sc.name, d.name)
			requireSameRecord(t, shared, fresh, sc.name+` / `+d.name+`: the fresh walk`)
			b.WriteString(shared)
		}
	}
	got := b.String()
	if os.Getenv(`UPDATE_TOUCH_GOLDEN`) == `1` {
		require.NoError(t, os.MkdirAll(`testdata`, 0o755))
		require.NoError(t, os.WriteFile(touchGoldenPath, []byte(got), 0o644))
		t.Logf("wrote %s", touchGoldenPath)
		return
	}
	requireSameRecord(t, readGoldenRecord(t), got, `the touch deck`)
}

// TestTouchDeck_GoldenIgnoresLeftovers: deck state another test left for
// user 1 outside the user record (a level's cell memo, a settled fight)
// does not reach the record; each golden scene starts with buttons.Forget.
func TestTouchDeck_GoldenIgnoresLeftovers(t *testing.T) {
	t.Cleanup(func() { buttons.Forget(1) })
	t.Run(`leave state behind`, func(t *testing.T) {
		t.Cleanup(seedAllRegistries())
		user, room := getTestUserAndRoom(t)
		sceneNamed(t, `a fight with two foes`).setup(t, user, room)
		ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: goldenDecks[0].deck}
		buttons.BuildTop(ctx)
		lv := buttons.Open(ctx, buttons.RoleId(user.UserId, buttons.RoleInteract), 1, false)
		require.False(t, lv.Reset, "premise: Interact opens, leaving its cell memo")
	})
	// After the scene's cleanup, which ends its own fight (fight's EndFight).
	buttons.SetFight(1, buttons.Fight{Moves: []string{`bash`, `fire`}, Context: []string{``, ``, ``}})
	_, fought := buttons.FightOf(1)
	require.True(t, fought, "premise: a settled fight is left behind")
	sc := sceneNamed(t, `a fight with a bow, a potion and a cast`)
	d := goldenDecks[0]
	got := goldenDeck(t, sc, d.name, d.deck, false)
	requireSameRecord(t, recordSection(t, readGoldenRecord(t), sc.name, d.name), got, `the record after leftovers`)
}

// TestTouchDeck_CanonicalIsStable: canonical replaces every id whatever the
// map's order, an id inside a longer one never first, and leaves a nil
// UUID's "0" alone.
func TestTouchDeck_CanonicalIsStable(t *testing.T) {
	u := users.NewTestUser(1, `alice`, `Aliceia`, 1001)
	sword := items.Item{ItemId: 10001, UUID: items.NewItemUUID()}
	bare := items.Item{ItemId: 90001} // a nil UUID: ShorthandId "!90001:0"
	u.Character.Items = []items.Item{sword, bare}
	r := &rooms.Room{}
	v := actions.Visible{Things: []actions.VisibleThing{
		{Kind: actions.VisibleCorpse, Ref: `corpse!9`},
		{Kind: actions.VisibleCorpse, Ref: `corpse!91`},
	}}
	names := goldenNames(u, r, v)
	line := fmt.Sprintf(`give %s @2 | key=%s | loot corpse!9 corpse!91 | %s | 0 of 10`, sword.ShorthandId(), sword.UUID.String(), bare.ShorthandId())
	want := `give <pack:0> @2 | key=<pack:0> | loot <corpse:0> <corpse:1> | <pack:1> | 0 of 10`
	for range 20 {
		require.Equal(t, want, canonical(line, names))
	}
}

// TestTouchDeck_HoldsNameIsTheBuilder: a Holds func is named by its builder,
// called directly or from inside another closure.
func TestTouchDeck_HoldsNameIsTheBuilder(t *testing.T) {
	require.Equal(t, `carries`, holdsName(carries(`x`)))
	wrapped := func() func(*buttons.Context) bool { return carries(`x`) }
	require.Equal(t, `carries`, holdsName(wrapped()))
	require.Equal(t, `inContainer`, holdsName(inContainer(`chest`, `x`)))
	require.Equal(t, `-`, holdsName(nil))
}
