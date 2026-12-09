package questengine

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/textutil"
	"github.com/stretchr/testify/require"
	yaml "gopkg.in/yaml.v3"
)

// shippedQuests reads every quest file.
func shippedQuests(t *testing.T) []QuestDef {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(repoPath(t, "_datafiles", "world", "dogmud", "quests"), "*.yaml"))
	require.NoError(t, err)
	require.NotEmpty(t, files)
	var out []QuestDef
	for _, f := range files {
		b, err := os.ReadFile(f)
		require.NoError(t, err)
		var q QuestDef
		require.NoError(t, yaml.Unmarshal(b, &q), f)
		out = append(out, q)
	}
	return out
}

// TestEarlyShipped_WhoOptsIn is the one list of every counts_early trigger
// in the world, as "quest event what", ending "line" when it has an
// early_line. Adding or dropping an opt-in, or its early line, changes this
// list (plan 2; the docs point here).
func TestEarlyShipped_WhoOptsIn(t *testing.T) {
	var got []string
	for _, q := range shippedQuests(t) {
		for _, tr := range q.Triggers {
			if !tr.CountsEarly {
				continue
			}
			parts := []string{strconv.Itoa(q.QuestId), tr.Event}
			if tr.Event == "mob_death" {
				parts = append(parts, strconv.Itoa(tr.Mob))
			} else if tr.Command != "" {
				parts = append(parts, tr.Command)
			}
			if tr.Noun != "" {
				parts = append(parts, tr.Noun)
			}
			entry := strings.Join(parts, " ")
			if tr.EarlyLine != "" {
				entry += " line"
			}
			got = append(got, entry)
		}
	}
	sort.Strings(got)
	want := []string{
		"28 command attack",
		"28 command cast chrysalis-glow",
		"28 command cast conviction-spike",
		"28 command consider",
		"28 command say",
		"28 command trip",
		"28 command warcry",
		"28 command_issued conditions",
		"28 command_issued cooldowns",
		"28 command_issued help",
		"28 command_issued inventory",
		"28 command_issued look",
		"28 command_issued skills",
		"28 command_issued spells",
		"28 command_issued status",
		"28 look_at hands",
		"31 command list line",
		"32 command consider",
		"32 mob_death 9109 line",
		"32 command kick line",
		"32 command combatverbosity",
	}
	sort.Strings(want)
	require.Equal(t, want, got)
}

// optedGranting is q's counts_early trigger that grants tok.
func optedGranting(t *testing.T, q QuestDef, tok string) TriggerDef {
	t.Helper()
	for _, tr := range q.Triggers {
		if !tr.CountsEarly {
			continue
		}
		for _, a := range tr.Actions {
			if a.Grant == tok {
				return tr
			}
		}
	}
	t.Fatalf("quest %d: no counts_early trigger grants %s", q.QuestId, tok)
	return TriggerDef{}
}

// requireCountedEarly checks what the player read for each step that just
// counted early: its early_line said and its own actor lines left out, or,
// with no early_line, its actor lines said. The lines are built the way the
// engine narrates them: an action's actor text through ActionDef.Narration
// (ExecuteAction), the early line through textutil.Pool (sayActor).
func requireCountedEarly(t *testing.T, q QuestDef, ctx *orderedCtx, tokens ...string) {
	t.Helper()
	for _, tok := range tokens {
		tr := optedGranting(t, q, tok)
		var actor []string
		for _, a := range tr.Actions {
			if a.SendText != "" {
				actor = append(actor, a.Narration().Actor...)
			}
		}
		if tr.EarlyLine == "" {
			for _, s := range actor {
				require.Contains(t, ctx.sentTexts, s, "%s: its own line", tok)
			}
			continue
		}
		for _, s := range textutil.Pool(tr.EarlyLine) {
			require.Contains(t, ctx.sentTexts, s, "%s: its early line", tok)
		}
		for _, s := range actor {
			require.NotContains(t, ctx.sentTexts, s, "%s: the early line replaces this", tok)
		}
	}
}

// lastSent is the last actor line the player read.
func lastSent(ctx *orderedCtx) string {
	if len(ctx.sentTexts) == 0 {
		return ""
	}
	return ctx.sentTexts[len(ctx.sentTexts)-1]
}

// Quest 31: Onna's list looked over before the school counts on reaching it.
func TestEarlyShipped_31ListBeforeTheSchool(t *testing.T) {
	const file = "31-find_your_footing.yaml"
	e, p, ctx := newShippedEarlyWalk(t, file, "start", 5207)
	e.Notify("command", EventDetails{UserId: 1, RoomId: 5207, Command: "list"}, p, ctx)
	require.Equal(t, "start", p.step())
	require.Equal(t, []string{"31-list"}, p.tokens)

	e.Notify("room_enter", EventDetails{UserId: 1, RoomId: 5213}, p, ctx)
	require.Equal(t, "list", p.step())
	require.Empty(t, p.tokens)
	requireCountedEarly(t, *loadShippedQuest(t, file, 31), ctx, "31-list")
	require.Contains(t, lastSent(ctx), "type buy cotton shirt")
}

// Quest 32, Malia's pattern in the Drill Yard: the dummy fought, kicked and
// the detail set before the consider. The consider counts them all, in
// step order.
func TestEarlyShipped_32TheFightBeforeTheConsider(t *testing.T) {
	const file = "32-first_blood.yaml"
	e, p, ctx := newShippedEarlyWalk(t, file, "wield", 5227)
	in := func(event string, d EventDetails) { d.UserId, d.RoomId = 1, 5227; e.Notify(event, d, p, ctx) }

	in("command", EventDetails{Command: "kick", MobId: 9109, TargetKind: "mob"})
	in("mob_death", EventDetails{MobId: 9109})
	in("command", EventDetails{Command: "combatverbosity"})
	require.Equal(t, "wield", p.step())
	require.ElementsMatch(t, []string{"32-strike", "32-special", "32-verbosity"}, p.tokens)

	in("command", EventDetails{Command: "consider", MobId: 9109, TargetKind: "mob"})
	require.Equal(t, "verbosity", p.step())
	require.Empty(t, p.tokens)
	requireCountedEarly(t, *loadShippedQuest(t, file, 32), ctx, "32-strike", "32-special", "32-verbosity")
	require.Contains(t, lastSent(ctx), "type talk vorn")
}
