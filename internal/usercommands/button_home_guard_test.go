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
// top-level trees it is reached from. Shortcut items and shortcut cells are
// skipped wherever they sit (P11).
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
		if v.RootHome == buttons.HomeShortcut || v.Button.Home == buttons.HomeShortcut || v.Button.Opens {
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

// Guard 6, shortcuts: the closed list of shortcut providers (R16), and no
// registered provider outside it.
func TestButtons_ShortcutKindsAreTheClosedList(t *testing.T) {
	require.Equal(t, map[string]bool{"combat-move": true, "contextual": true, "dropped-condition": true,
		"hint": true, "wake": true, "cancel": true}, buttons.ShortcutKinds)
	for slot, p := range buttons.Providers() {
		if p.Kind() != `` {
			require.True(t, buttons.ShortcutKinds[p.Kind()], slot)
		}
	}
}
