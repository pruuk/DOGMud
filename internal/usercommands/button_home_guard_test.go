package usercommands

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/rooms"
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

// homeRoots walks the deck and maps each command a fixed button runs to the
// top-level trees it is reached from. Shortcut cells, and shortcut items
// wherever they sit (P11), are skipped; a shortcut item only when it names a
// kind from the closed list (buildLevel already panics on one that does not;
// this keeps the guard from trusting that alone). A button that opens a
// level is still pressed: Press refuses its tap, and its long press may run
// a line.
func homeRoots(ctx *buttons.Context) map[string]map[string]bool {
	roots := map[string]map[string]bool{}
	add := func(line, root string) {
		cmd := commandOfLine(ctx.User, ctx.Room, line)
		if roots[cmd] == nil {
			roots[cmd] = map[string]bool{}
		}
		roots[cmd][root] = true
	}
	buttons.Walk(ctx, func(v buttons.Visit) {
		if v.RootHome == buttons.HomeShortcut {
			return
		}
		if v.Item != nil && v.Item.Home == buttons.HomeShortcut && buttons.ShortcutKinds[v.Item.Kind] {
			return
		}
		if res := v.Press(false); res.OK {
			add(res.Line, v.Root)
		}
		if v.Level == nil && v.Button.Long && !v.Button.LongOpens {
			if res := v.Press(true); res.OK {
				add(res.Line, v.Root)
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
// exactly one top-level fixed button's tree. The T is one tree (go).
func TestButtons_EachCommandHasOneHome(t *testing.T) {
	cleanup := seedAllRegistries()
	defer cleanup()
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	t.Cleanup(buttons.RegisterForTest(lookAtEverything()))
	t.Cleanup(buttons.RegisterForTest(attackProbe("attack #100")))
	ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck}
	roots := homeRoots(ctx)
	require.Equal(t, map[string]bool{buttons.RootT: true}, roots[`go`], "premise: the T was walked as one tree")
	require.Equal(t, map[string]bool{buttons.RoleInteract: true}, roots[`look`])
	require.Equal(t, map[string]bool{buttons.RoleAttack: true}, roots[`attack`])
	require.Empty(t, oneHomeViolations(roots))
}

// Guard 6 can fail: a command under two fixed trees is named.
func TestButtons_OneHomeGuardCanFail(t *testing.T) {
	cleanup := seedAllRegistries()
	defer cleanup()
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	t.Cleanup(buttons.RegisterForTest(lookAtEverything()))
	t.Cleanup(buttons.RegisterForTest(attackProbe("look #100")))
	ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck}
	require.Equal(t, []string{"look is reachable under attack and interact"}, oneHomeViolations(homeRoots(ctx)))
}

// Guard 6 can fail through a long press: a top-level button that opens a
// level on a tap and runs a line on a long press is counted.
func TestButtons_OneHomeGuardCountsALongPressOnAnOpeningButton(t *testing.T) {
	cleanup := seedAllRegistries()
	defer cleanup()
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	t.Cleanup(buttons.RegisterForTest(lookAtEverything()))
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
		"hint": true, "wake": true, "cancel": true}, buttons.ShortcutKinds)
}
