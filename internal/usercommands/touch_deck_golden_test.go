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
	up.CellChars, side.CellChars = buttons.NarrowestCellChars, buttons.NarrowestCellChars
	return []goldenDeckKind{{`upright`, up}, {`sideways`, side}}
}()

// goldenNames maps each object a scene holds to a name that means the same
// on every run: a figure or corpse by its kind and its place in what the
// player sees (Visible's order), a carried, bandolier, worn or container
// item by its pool and index, a pack stack's key by its place among the
// pack's stacks ("<pile:0>"; a Spec override's key holds a pointer, which
// changes every run), a bandolier stack's by its place among the
// bandolier's ("<pile:b0>", 3b-1b). Ordinals in labels ("Skeleton #2") and slot
// specifiers ("ring#2") are left alone: they are what the player reads. So
// is a container's ref, its name ("wooden chest"): it is the same on every
// run and the player reads it in arias. An id already named otherwise
// panics: two objects must never merge into one name.
func goldenNames(u *users.UserRecord, r *rooms.Room, v actions.Visible) map[string]string {
	out := map[string]string{}
	put := func(id, n string) {
		if was, ok := out[id]; ok && was != n {
			panic(fmt.Sprintf("goldenNames: %q is both %s and %s", id, was, n))
		}
		out[id] = n
	}
	for i, th := range v.Things {
		if th.Ref != `` && th.Kind != actions.VisibleContainer {
			put(th.Ref, fmt.Sprintf(`<%s:%d>`, th.Kind, i))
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
			put(its[i].ShorthandId(), n)
			if !its[i].UUID.IsNil() {
				put(its[i].UUID.String(), n) // a slot item's key (Task 9)
			}
		}
	}
	c := u.Character
	pool(`pack`, c.Items)
	// A pack stack's key (a stack button's key, its line's pile ref) by its
	// place among the pack's stacks.
	for i, st := range items.Stacks(c.Items, c.SpoiledNow()) {
		put(st.Key(), fmt.Sprintf(`<pile:%d>`, i))
	}
	// A bandolier stack's key too (Quaff's pile ref, plan 3b-1b), unless a
	// pack stack of the same key named it already (one pile in both places).
	for i, st := range items.Stacks(c.PotionItems, c.SpoiledNow()) {
		if _, named := out[st.Key()]; !named {
			put(st.Key(), fmt.Sprintf(`<pile:b%d>`, i))
		}
	}
	pool(`bandolier`, c.PotionItems)
	pool(`bag`, c.GetComponentBagContents())
	pool(`worn`, c.GetAllWornItems())
	// Storage's slots, one stored item each (Take out's handles and keys).
	var stored []items.Item
	for _, s := range u.ItemStorage.GetSlots() {
		stored = append(stored, s.Item)
	}
	pool(`stored`, stored)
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
		user, room := startScene(t, sc)
		out = recordDeck(user, room, sc, deckName, deck, fresh)
	})
	return out
}

// startScene builds sc for t as every plan 3d guard starts a scene: the
// registries seeded, the deck state outside the user record forgotten
// before and after, the clean-user premise held, then sc's setup.
func startScene(t *testing.T, sc touchScene) (*users.UserRecord, *rooms.Room) {
	t.Helper()
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	buttons.Forget(user.UserId)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	requireCleanUser(t, user)
	if sc.setup != nil {
		sc.setup(t, user, room)
	}
	return user, room
}

// goldenHeader opens one scene's section of the record on one deck.
func goldenHeader(scene, deckName string) string {
	return fmt.Sprintf("== %s / %s\n", scene, deckName)
}

// goldenLine is one record line as recordDeck builds it, with what
// resolveChildren needs: a level header's place and path, an opening item's
// place and the path of the level it opens.
type goldenLine struct {
	text    string
	header  bool   // a level's "L" line
	item    bool   // a level item's "I" line
	shown   int    // the levels shown so far, this one included (Visit.Shown; header, item)
	path    string // a header's path; the path of the level an opening item opens (Visit.Opens)
	opens   bool   // an item that opens a level on a tap or a long press
	tooDeep bool   // an opening item whose level is past MaxDepth, which the walk leaves
}

// resolveChildren ends each opening item's line with what its level held
// when the walk opened it: "child=N" items, "child=none" when it built no
// item or reset (the walk visits nothing there), "child=unwalked" at
// MaxDepth. Walk visits a level's items, then each child level's subtree in
// the items' order, so a level's children are the headers shown next after it
// (shown, not depth: a menu rolled up or skipped on the way makes a child
// more than one level deeper) before its subtree ends, matched by path to its
// opening items in order.
func resolveChildren(lines []goldenLine) {
	for h := range lines {
		if !lines[h].header {
			continue
		}
		shown := lines[h].shown
		var openers []int
		k := h + 1
		for ; k < len(lines) && lines[k].item && lines[k].shown == shown; k++ {
			if lines[k].opens {
				openers = append(openers, k)
			}
		}
		var children []int
		for ; k < len(lines); k++ {
			if !lines[k].header && !lines[k].item {
				break // the next top-level button
			}
			if lines[k].header && lines[k].shown <= shown {
				break // the subtree ended
			}
			if lines[k].header && lines[k].shown == shown+1 {
				children = append(children, k)
			}
		}
		for _, o := range openers {
			switch {
			case lines[o].tooDeep:
				lines[o].text += ` child=unwalked`
			case len(children) > 0 && lines[children[0]].path == lines[o].path:
				lines[o].text += fmt.Sprintf(` child=%d`, lines[children[0]].items())
				children = children[1:]
			default:
				lines[o].text += ` child=none`
			}
		}
	}
}

// items is a header line's item count, read back from its text.
func (l goldenLine) items() int {
	var n int
	_, _ = fmt.Sscanf(l.text[strings.LastIndex(l.text, `items=`):], `items=%d`, &n)
	return n
}

// recordDeck walks user's deck in room and writes the record lines.
func recordDeck(user *users.UserRecord, room *rooms.Room, sc touchScene, deckName string, deck connections.DeckReport, fresh bool) string {
	ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: deck, ScreenReader: sc.sr}
	names := goldenNames(user, room, ctx.Visible())
	q := func(s string) string { return fmt.Sprintf(`%q`, canonical(s, names)) }
	qPath := func(steps []string) string {
		out := make([]string, len(steps))
		for i, p := range steps {
			out[i] = q(p)
		}
		return `[` + strings.Join(out, ` `) + `]`
	}
	var lines []goldenLine
	var lastLevel *buttons.Level
	visit := func(v buttons.Visit) {
		bt := v.Button
		path := qPath(v.Path)
		if v.Level != nil && v.Level != lastLevel {
			lastLevel = v.Level
			back := `-`
			if v.Level.Back != nil {
				back = q(v.Level.Back.Label) + `/` + q(v.Level.Back.Aria)
			}
			lines = append(lines, goldenLine{header: true, shown: v.Shown, path: path,
				text: fmt.Sprintf("  L root=%s depth=%d path=%s back=%s more=%v stay=%v items=%d",
					q(v.Root), v.Depth, path, back, v.Level.More, v.Level.Stay, len(v.Level.Items))})
		}
		kind := `T`
		if v.Item != nil {
			kind = `I`
		}
		var b strings.Builder
		fmt.Fprintf(&b, "  %s root=%s home=%s depth=%d path=%s cell=%d label=%s aria=%s icon=%s kind=%s bhome=%s dim=%v warn=%s long=%v opens=%v longOpens=%v plain=%v pin=%v health=%d flee=%v",
			kind, q(v.Root), q(v.RootHome), v.Depth, path,
			bt.Cell, q(bt.Label), q(bt.Aria), q(bt.Icon), q(bt.Kind), q(bt.Home), bt.Dim, q(bt.Warn), bt.Long, bt.Opens, bt.LongOpens,
			bt.Plain, bt.Pin, bt.Health, bt.Flee)
		gl := goldenLine{}
		if it := v.Item; it != nil {
			holdsNow := `-`
			if it.Holds != nil {
				holdsNow = fmt.Sprint(it.Holds(ctx.Fresh()))
			}
			fmt.Fprintf(&b, " | key=%s ref=%s need=%d holds=%s holdsNow=%s line=%s sub=%s longSub=%s itemHome=%s itemKind=%s stay=%v fullLabel=%s itemAria=%s",
				q(it.Key), q(it.Ref), it.Need, holdsName(it.Holds), holdsNow, q(it.Line), q(it.Sub), q(it.LongSub),
				q(it.Home), q(it.Kind), v.Level.Stay, q(it.Label), q(it.Aria))
			gl.item, gl.shown = true, v.Shown
			if v.Opens != nil {
				gl.opens, gl.path, gl.tooDeep = true, qPath(v.Opens), len(v.Opens) >= buttons.MaxDepth
			}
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
		gl.text = b.String()
		lines = append(lines, gl)
	}
	if fresh {
		buttons.WalkFresh(ctx, visit)
	} else {
		buttons.Walk(ctx, visit)
	}
	resolveChildren(lines)
	var out strings.Builder
	out.WriteString(goldenHeader(sc.name, deckName))
	for _, l := range lines {
		out.WriteString(l.text + "\n")
	}
	return out.String()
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
	var uid int
	t.Run(`leave state behind`, func(t *testing.T) {
		t.Cleanup(seedAllRegistries())
		user, room := getTestUserAndRoom(t)
		uid = user.UserId
		sceneNamed(t, `a fight with two foes`).setup(t, user, room)
		ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: goldenDecks[0].deck}
		buttons.BuildTop(ctx)
		lv := buttons.Open(ctx, buttons.RoleId(user.UserId, buttons.RoleInteract), 1, false)
		require.False(t, lv.Reset, "premise: Interact opens, leaving its cell memo")
	})
	require.NotZero(t, uid, "premise: the scene ran")
	t.Cleanup(func() { buttons.Forget(uid) })
	// After the scene's cleanup, which ends its own fight (fight's EndFight).
	buttons.SetFight(uid, buttons.Fight{Moves: []string{`bash`, `fire`}, Context: []string{``, ``, ``}})
	_, fought := buttons.FightOf(uid)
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
