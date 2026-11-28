package buttons

import (
	"regexp"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/menu"
	"github.com/GoMudEngine/GoMud/internal/prompt"
	"github.com/stretchr/testify/require"
)

var issuedIdShape = regexp.MustCompile(`^b[0-9a-f]{8}$`)

// Section 6: a fixed button's role id stays for the session, is opaque, and
// is the player's own.
func TestRoleId_StableOpaqueAndPerPlayer(t *testing.T) {
	t.Cleanup(func() { Forget(1); Forget(2) })
	a := RoleId(1, RoleInteract)
	require.Regexp(t, issuedIdShape, a)
	require.Equal(t, a, RoleId(1, RoleInteract), "a role keeps its id")
	require.NotEqual(t, a, RoleId(1, RoleAttack), "each role has its own id")
	require.NotEqual(t, a, RoleId(2, RoleInteract), "each player has their own ids")
	require.True(t, IsButtonId(a))
	for _, notOurs := range []string{"m1", "x0123abcd", "b0123abc", "bxyz12345", "", "b0123abcde"} {
		require.False(t, IsButtonId(notOurs), notOurs)
	}
}

// Section 6 (BAR round 4 C1): a shortcut cell's id names its content. The
// same content keeps it; new content gets a new id, and the old one is
// stale, never run as the new content; an emptied cell's id is stale.
func TestShortcutId_ChangesWithItsContent(t *testing.T) {
	t.Cleanup(func() { Forget(1) })
	potion := ShortcutId(1, CellShortcut1, "quaff !30001:aaa")
	require.Equal(t, potion, ShortcutId(1, CellShortcut1, "quaff !30001:aaa"))
	taunt := ShortcutId(1, CellShortcut1, "taunt")
	require.NotEqual(t, potion, taunt)
	require.Equal(t, entryNone, lookup(1, potion).kind, "the old content's id is stale")
	require.Equal(t, entryShortcut, lookup(1, taunt).kind)
	dropShortcut(1, CellShortcut1)
	require.Equal(t, entryNone, lookup(1, taunt).kind, "an emptied cell's id is stale")
}

// Guard 1, the dialogue and prompt half (section 6, P29): ids are bound to
// the question's menu object. AskMenu reuses the question for the same
// heading and builds a new menu each time, so a question-1 press is refused
// at question 2 even though the answer's text is the same.
func TestMenuIds_BoundToTheMenuObject(t *testing.T) {
	t.Cleanup(func() { Forget(1) })
	p := &prompt.Prompt{}
	q1 := p.AskMenu(menu.Confirm("Sell the sword?", "Yes", "No"))
	m1 := q1.Menu
	ids1 := IssueMenu(1, m1, []string{"1", "2"})
	require.Len(t, ids1, 2)
	owner, answer, ok := ResolveMenu(1, ids1[0])
	require.True(t, ok)
	require.Same(t, m1, owner.(*menu.Menu))
	require.Equal(t, "1", answer)

	q2 := p.AskMenu(menu.Confirm("Sell the sword?", "Yes", "No"))
	require.Same(t, q1, q2, "premise: the same heading reuses the question")
	require.NotSame(t, m1, q2.Menu, "premise: and builds a new menu")
	ids2 := IssueMenu(1, q2.Menu, []string{"1", "2"})
	require.NotEqual(t, ids1[0], ids2[0], "the same answer text gets a new id")
	_, _, ok = ResolveMenu(1, ids1[0])
	require.False(t, ok, "a question-1 press is refused at question 2")
	owner, answer, ok = ResolveMenu(1, ids2[0])
	require.True(t, ok)
	require.Same(t, q2.Menu, owner.(*menu.Menu))
	require.Equal(t, "1", answer)
	t.Cleanup(func() { Forget(2) })
	theirs := IssueMenu(2, q2.Menu, []string{"1", "2"})
	_, _, ok = ResolveMenu(2, ids2[0])
	require.False(t, ok, "another player's ids are not this player's, even with a menu of their own")
	_, _, ok = ResolveMenu(2, theirs[0])
	require.True(t, ok, "premise: player 2's own ids resolve for player 2")
	_, _, ok = ResolveMenu(1, theirs[0])
	require.False(t, ok, "and not for player 1")
}

// An empty content key names nothing: it is a wiring mistake, so it panics
// like Register, and issues no id.
func TestShortcutId_RefusesAnEmptyKey(t *testing.T) {
	t.Cleanup(func() { Forget(1) })
	require.Panics(t, func() { ShortcutId(1, CellShortcut1, ``) })
	require.NotPanics(t, func() { ShortcutId(1, CellShortcut1, `hint`) })
}

func TestForget_DropsEveryKindOfId(t *testing.T) {
	role := RoleId(1, RoleCast)
	short := ShortcutId(1, CellShortcut2, "hint")
	asked := IssueMenu(1, &menu.Menu{}, []string{"1"})
	Forget(1)
	for _, id := range []string{role, short, asked[0]} {
		require.Equal(t, entryNone, lookup(1, id).kind, id)
	}
}

// Review (#779): a level item's id and Back's are new on every build
// (decision A7), but Site names the same button the same way across
// rebuilds, so a record kept per button (gmcp's failure record) stays one
// record. Different buttons have different sites; an id not held has none.
func TestSite_OutlivesTheIdsOfARebuiltLevel(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(castProbe(false)))
	ctx := ctxFor(viewer, room, upright)
	uid := viewer.UserId
	cast := RoleId(uid, RoleCast)
	require.Equal(t, `role `+RoleCast, Site(uid, cast))
	openSecond := func(seq int) (item, back string) {
		l1 := Open(ctx, cast, seq, true)
		l2 := Open(ctx, l1.Level.Items[0].Id, seq+1, false)
		require.NotNil(t, l2.Level.Back, "premise: the second level has Back")
		return l2.Level.Items[0].Id, l2.Level.Back.Id
	}
	item1, back1 := openSecond(1)
	itemSite, backSite := Site(uid, item1), Site(uid, back1)
	require.NotEmpty(t, itemSite)
	require.NotEqual(t, itemSite, backSite, "each button has its own site")
	item2, back2 := openSecond(3)
	require.NotEqual(t, item1, item2, "premise: the rebuild issued new ids")
	require.NotEqual(t, back1, back2, "premise: the rebuild issued new ids")
	require.Equal(t, itemSite, Site(uid, item2), "an item keeps its site across rebuilds")
	require.Equal(t, backSite, Site(uid, back2), "Back keeps its site across rebuilds")
	require.Empty(t, Site(uid, item1), "a stale id has no site")
	require.Empty(t, Site(uid, "b00000000"), "an id never issued has no site")

	// The same item key in two levels is two buttons: the site names the
	// level as well as the key.
	t.Cleanup(RegisterForTest(FuncProvider{
		SlotName: RoleMore,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: "More", Opens: true}, true },
		LevelFunc: func(_ *Context, d Descriptor) (LevelFace, bool) {
			return LevelFace{Items: []Item{{Key: "same", Label: "Same", Opens: true, Sub: "next"}}}, len(d.Path) < 2
		},
	}))
	top := Open(ctx, RoleId(uid, RoleMore), 5, false)
	topSite := Site(uid, top.Level.Items[0].Id)
	deeper := Open(ctx, top.Level.Items[0].Id, 6, false)
	require.NotEmpty(t, deeper.Level.Items, "premise: the deeper level has its item")
	require.NotEqual(t, topSite, Site(uid, deeper.Level.Items[0].Id), "one item key in two levels has two sites")
}
