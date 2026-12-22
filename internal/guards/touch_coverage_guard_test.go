package guards

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/plugins"
	"github.com/GoMudEngine/GoMud/internal/usercommands"
	"github.com/GoMudEngine/GoMud/modules/aicompanion"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v2"

	// Every module, so each plugin's commands wait in the plugin registry.
	_ "github.com/GoMudEngine/GoMud/modules"
)

const (
	touchCoveragePath = `internal/buttons/coverage.yaml`
	completedPlansDir = `docs/superpowers/plans/completed`
)

// touchCoverageRow is one row of the coverage table (spec 7.5, guard 2).
type touchCoverageRow struct {
	Verb  string `yaml:"verb"`
	Home  string `yaml:"home"`
	Plan  string `yaml:"plan"`
	Panel string `yaml:"panel"`
	Typed string `yaml:"typed"`
}

var (
	touchPlans  = map[string]bool{`3a-2`: true, `3b-0a`: true, `3b-0b`: true, `3b-1a`: true, `3b-1b`: true, `3b-1c-2`: true, `3b-1c-3`: true, `3b-2a`: true, `3b-2b`: true, `3b-2c`: true, `3b-3`: true, `3c`: true, `3d`: true, `3e`: true, `3f`: true, `3g`: true}
	touchPanels = map[string]bool{`4a`: true, `4b`: true, `4c`: true, `4d`: true, `4e`: true}
)

// touchPlayerVerbs is every player command a server with every module on
// registers, read without registering anything (decision A16): the literal
// registry, the plugins' commands that plugins.Load registers, and the AI
// companion's, which it registers only when switched on.
func touchPlayerVerbs() map[string]bool {
	verbs := map[string]bool{}
	for name, info := range usercommands.GetCommandRegistry() {
		if !info.AdminOnly {
			verbs[name] = true
		}
	}
	for name, info := range plugins.PendingUserCommands() {
		if !info.AdminOnly {
			verbs[name] = true
		}
	}
	for _, name := range aicompanion.PlayerCommandNames() {
		verbs[name] = true
	}
	return verbs
}

// loadTouchCoverage reads the coverage table, refusing an unknown key.
func loadTouchCoverage(t *testing.T) []touchCoverageRow {
	t.Helper()
	raw, err := os.ReadFile(touchCoveragePath)
	require.NoError(t, err)
	var file struct {
		Commands []touchCoverageRow `yaml:"commands"`
	}
	require.NoError(t, yaml.UnmarshalStrict(raw, &file), "a misspelt key is an error, never a silent blank")
	require.NotEmpty(t, file.Commands)
	return file.Commands
}

// completedPlans lists the file names in plans/completed.
func completedPlans(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(completedPlansDir)
	require.NoError(t, err)
	require.NotEmpty(t, entries, "the completed plans folder must be readable for the pending check to mean anything")
	names := []string{}
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

// touchPlanCompleted reports whether plan's file sits in plans/completed:
// a name holding "touch-command-bar-<plan without its dash>" then "-" or "."
// (decision A15).
func touchPlanCompleted(plan string, completed []string) bool {
	slug := `touch-command-bar-` + strings.ReplaceAll(plan, `-`, ``)
	for _, name := range completed {
		if strings.Contains(name, slug+`-`) || strings.Contains(name, slug+`.`) {
			return true
		}
	}
	return false
}

// checkTouchCoverage is guard 2: every registered player verb has one row;
// every row names a registered verb (a two-word row is a subcommand form of
// its first word); each row has exactly one of home, panel and typed; a plan
// only with a home, and only a touch plan; a panel only a step 4 plan; and a
// pending row fails once its plan is completed (P20).
func checkTouchCoverage(rows []touchCoverageRow, verbs map[string]bool, completed []string) []string {
	var problems []string
	seen := map[string]bool{}
	for _, r := range rows {
		v := strings.TrimSpace(r.Verb)
		if v == `` {
			problems = append(problems, `a row has no verb`)
			continue
		}
		if seen[v] {
			problems = append(problems, fmt.Sprintf(`%q is listed twice`, v))
		}
		seen[v] = true
		if base := strings.Fields(v)[0]; !verbs[base] {
			problems = append(problems, fmt.Sprintf(`%q: %q is not a registered player command (a stale row)`, v, base))
		}
		n := 0
		for _, s := range []string{r.Home, r.Panel, r.Typed} {
			if strings.TrimSpace(s) != `` {
				n++
			}
		}
		if n != 1 {
			problems = append(problems, fmt.Sprintf(`%q needs exactly one of home, panel or typed (has %d)`, v, n))
		}
		if r.Plan != `` && r.Home == `` {
			problems = append(problems, fmt.Sprintf(`%q: plan is only for a pending home`, v))
		}
		if r.Plan != `` && !touchPlans[r.Plan] {
			problems = append(problems, fmt.Sprintf(`%q: plan %q is not a touch plan`, v, r.Plan))
		}
		if r.Panel != `` && !touchPanels[r.Panel] {
			problems = append(problems, fmt.Sprintf(`%q: panel %q is not a step 4 panel plan`, v, r.Panel))
		}
		if r.Plan != `` && touchPlanCompleted(r.Plan, completed) {
			problems = append(problems, fmt.Sprintf(`%q is pending plan %s, which is in plans/completed: give it its built home`, v, r.Plan))
		}
	}
	for _, v := range slices.Sorted(maps.Keys(verbs)) {
		if !seen[v] {
			problems = append(problems, fmt.Sprintf(`%q is a registered player command with no row: give it a home, a panel, or a typed-only reason`, v))
		}
	}
	return problems
}

// Guard 2 (spec 7.5 and section 11, P12, P20), with every module on.
func TestTouchCoverage_EveryPlayerCommandHasOneRow(t *testing.T) {
	verbs := touchPlayerVerbs()
	for _, v := range []string{`look`, `portalstake`, `follow`, `weather`, `companion-ask`} {
		require.True(t, verbs[v], "%s must be a registered player command; the registry walk is not reaching it", v)
	}
	require.GreaterOrEqual(t, len(verbs), 160)
	require.False(t, verbs[`teleport`], "admin commands are typed only by rule and never listed")
	require.Empty(t, checkTouchCoverage(loadTouchCoverage(t), verbs, completedPlans(t)))
}

// Guard 2 can fail: a duplicate, two statuses, a stale verb and form, a plan
// on a typed row, an unknown plan and panel, a completed pending plan, and a
// verb with no row are each named.
func TestTouchCoverage_CanFail(t *testing.T) {
	verbs := map[string]bool{`look`: true, `say`: true, `quaff`: true, `sit`: true}
	rows := []touchCoverageRow{
		{Verb: `look`, Home: `Interact > Look`, Plan: `3a-2`},
		{Verb: `look`, Typed: `twice`},
		{Verb: `say`, Typed: `channels`, Panel: `4a`},
		{Verb: `zzgone`, Typed: `stale`},
		{Verb: `zzgone pass`, Typed: `stale form`},
		{Verb: `quaff`, Home: `More > Recover`, Plan: `3z`},
		{Verb: `sit`, Typed: `typed`, Plan: `3b`},
		{Verb: `look pass`, Panel: `9z`},
	}
	got := checkTouchCoverage(rows, verbs, []string{`2026-12-01-touch-command-bar-3a2-client.md`})
	for _, want := range []string{
		`"look" is listed twice`,
		`"say" needs exactly one of home, panel or typed (has 2)`,
		`"zzgone": "zzgone" is not a registered player command (a stale row)`,
		`"zzgone pass": "zzgone" is not a registered player command (a stale row)`,
		`"quaff": plan "3z" is not a touch plan`,
		`"sit": plan is only for a pending home`,
		`"look pass": panel "9z" is not a step 4 panel plan`,
		`"look" is pending plan 3a-2, which is in plans/completed: give it its built home`,
	} {
		require.Contains(t, got, want)
	}
	require.False(t, touchPlanCompleted(`3b`, []string{`x-touch-command-bar-3b2-y.md`}), "3b2 is not 3b")
	require.Equal(t, []string{`"look" is a registered player command with no row: give it a home, a panel, or a typed-only reason`},
		checkTouchCoverage(nil, map[string]bool{`look`: true}, nil))
}

// touchPlansBuilt are the touch plans whose branch built the homes their
// rows wait on: no row may still wait on one. Guard 2's pending check fires
// only once a plan's file is archived in plans/completed, which the end of
// day does after the merge; this list fails in the plan's own branch, so a
// row left pending never reaches master. Each touch plan's guard task adds
// its plan here (3c: plan 3c Task 10).
var touchPlansBuilt = []string{`3a-2`, `3f`, `3c`, `3e`, `3b-0a`, `3b-0b`, `3b-1a`, `3b-1b`, `3b-1c-2`, `3b-1c-3`, `3b-2a`, `3b-2c`, `3b-3`}

// builtPlanRows names each row still waiting on a plan in built.
func builtPlanRows(rows []touchCoverageRow, built []string) []string {
	var out []string
	for _, r := range rows {
		if r.Plan != `` && slices.Contains(built, r.Plan) {
			out = append(out, fmt.Sprintf(`%q still waits on plan %s, which built it: drop its plan`, strings.TrimSpace(r.Verb), r.Plan))
		}
	}
	return out
}

// No row waits on a plan this branch or an earlier one built.
func TestTouchCoverage_NoRowWaitsOnABuiltPlan(t *testing.T) {
	require.Empty(t, builtPlanRows(loadTouchCoverage(t), touchPlansBuilt))
}

// The built-plan check can fail: a row still on a built plan is named, one
// on a plan still to come is not.
func TestTouchCoverage_NoRowWaitsOnABuiltPlanCanFail(t *testing.T) {
	require.Equal(t, []string{`"flee" still waits on plan 3c, which built it: drop its plan`},
		builtPlanRows([]touchCoverageRow{
			{Verb: `flee`, Home: `Combat: Flee`, Plan: `3c`},
			{Verb: `assist`, Home: `More > People > Assist`, Plan: `3b`},
		}, []string{`3c`}))
}

// touchOwnerTypedOnly are the verbs the owner ruled typed only on
// 2026-11-28 (touch plan 3a-1's open question 1): their rows must stay
// typed and cite the ruling, so a later plan cannot quietly give them a
// button.
var touchOwnerTypedOnly = []string{`show`, `sethome`, `share`, `history`, `biome`, `map`, `motd`, `spells`,
	`companion-ai`, `companion-ask`, `companion-boundary`, `companion-court`, `companion-part`,
	`companion-stay`, `companion-unstick`}

// touchOwnerTypedOnly1209 are the verbs the owner ruled typed only on
// 2026-12-09 (touch spec 3b, section 1.4): gearup, keyring and trash
// ("Thos can all stay out"), ask (only for an AI companion), quit (the Leave
// Game button), and pet and pets (no player can get a pet).
var touchOwnerTypedOnly1209 = []string{`gearup`, `keyring`, `trash`, `ask`, `quit`, `pet`, `pets`}

// ownerTypedProblems names each ruled verb whose row is missing, is not
// typed, or does not cite the ruling (for example "owner 2026-11-28").
func ownerTypedProblems(rows []touchCoverageRow, verbs []string, ruling string) []string {
	byVerb := map[string]touchCoverageRow{}
	for _, r := range rows {
		byVerb[strings.TrimSpace(r.Verb)] = r
	}
	var problems []string
	for _, v := range verbs {
		r, ok := byVerb[v]
		switch {
		case !ok:
			problems = append(problems, fmt.Sprintf(`%q has no row`, v))
		case r.Typed == ``:
			problems = append(problems, fmt.Sprintf(`%q must stay typed only (%s)`, v, ruling))
		case !strings.Contains(r.Typed, ruling):
			problems = append(problems, fmt.Sprintf(`%q: its reason must cite %q`, v, ruling))
		}
	}
	return problems
}

// The owner's rulings hold: each verb stays typed and cites its ruling.
func TestTouchCoverage_OwnerTypedOnlyRowsHold(t *testing.T) {
	rows := loadTouchCoverage(t)
	require.Empty(t, ownerTypedProblems(rows, touchOwnerTypedOnly, `owner 2026-11-28`))
	require.Empty(t, ownerTypedProblems(rows, touchOwnerTypedOnly1209, `owner 2026-12-09`))
}

// The ruling check can fail: a home, a reason without the ruling and a
// missing row are each named, and a reason citing the other ruling's date
// does not pass.
func TestTouchCoverage_OwnerTypedOnlyCanFail(t *testing.T) {
	rows := []touchCoverageRow{{Verb: `show`, Home: `More > People`, Plan: `3b`}, {Verb: `map`, Typed: `the Map tab`}}
	require.Equal(t, []string{
		`"show" must stay typed only (owner 2026-11-28)`,
		`"map": its reason must cite "owner 2026-11-28"`,
		`"motd" has no row`,
	}, ownerTypedProblems(rows, []string{`show`, `map`, `motd`}, `owner 2026-11-28`))
	require.Equal(t, []string{
		`"quit": its reason must cite "owner 2026-12-09"`,
	}, ownerTypedProblems([]touchCoverageRow{{Verb: `quit`, Typed: `spec 7.5 (owner 2026-11-28)`}}, []string{`quit`}, `owner 2026-12-09`))
}
