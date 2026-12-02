package guards

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/actionspec"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v2"
)

// shippedCombatMoveOrder decodes Touch.CombatMoveOrder from config.yaml as
// shipped (a test binary runs on the Go defaults), and whether the key is
// there at all. It lives here, not in internal/configs, because the check
// reads actions, which imports configs.
func shippedCombatMoveOrder(t *testing.T) ([]string, bool) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repoRoot(t), "_datafiles", "config.yaml"))
	require.NoError(t, err)
	var cfg configs.Config
	require.NoError(t, yaml.Unmarshal(data, &cfg))
	var raw struct {
		Touch map[string]any `yaml:"Touch"`
	}
	require.NoError(t, yaml.Unmarshal(data, &raw))
	_, present := raw.Touch["CombatMoveOrder"]
	return cfg.Touch.CombatMoveOrder, present
}

// moveOrderProblems is spec guard 3's combat half (plan 3c K16): the order
// names each verb once, no Rhetoric verb (D13: Rhetoric lives in Cast), only
// verbs in actions.PlayerMoves, and no move that needs an item, which is
// never a combat slot (K8).
func moveOrderProblems(order []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, verb := range order {
		if seen[verb] {
			out = append(out, fmt.Sprintf(`%q is listed twice`, verb))
			continue
		}
		seen[verb] = true
		if actionspec.SpecFor(actionspec.Action(verb)).Skill == skills.Rhetoric {
			out = append(out, fmt.Sprintf(`%q is a Rhetoric verb: its home is Cast > Rhetoric, never a combat slot (D13)`, verb))
			continue
		}
		mv, ok := actions.PlayerMoveFor(verb)
		switch {
		case !ok:
			out = append(out, fmt.Sprintf(`%q is not in actions.PlayerMoves`, verb))
		case mv.Aim == actions.MoveAimItem:
			out = append(out, fmt.Sprintf(`%q needs an item and is never a combat slot (K8)`, verb))
		}
	}
	return out
}

// Guard 3 (spec section 11): the shipped Touch.CombatMoveOrder holds only
// player moves a combat slot can show.
func TestTouchCombatMoveOrder_HoldsOnlyPlayerMoves(t *testing.T) {
	order, present := shippedCombatMoveOrder(t)
	require.True(t, present, "Touch.CombatMoveOrder must be in config.yaml: an absent key runs on its Go default")
	require.NotEmpty(t, order)
	require.Empty(t, moveOrderProblems(order))
}

// Guard 3 can fail: a Rhetoric verb, an unknown verb, a repeat and an item
// move are each named.
func TestTouchCombatMoveOrder_CanFail(t *testing.T) {
	require.Equal(t, []string{
		`"taunt" is a Rhetoric verb: its home is Cast > Rhetoric, never a combat slot (D13)`,
		`"zzslap" is not in actions.PlayerMoves`,
		`"kick" is listed twice`,
		`"throw" needs an item and is never a combat slot (K8)`,
	}, moveOrderProblems([]string{`taunt`, `zzslap`, `kick`, `kick`, `throw`}))
}
