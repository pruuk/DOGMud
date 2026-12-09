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
		"39 mob_death 9130 line",
		"39 command throw line",
		"39 command forage line",
		"41 command track line",
		"41 command forage line",
		"44 command cast line",
		"47 command help line",
		"48 command taunt line",
		"56 command forage line",
		"33 mob_death 9110 line",
		"33 mob_death 9111 line",
		"36 mob_death 9118 line",
		"36 mob_death 9119 line",
		"36 command forage line",
		"53 mob_death 9111 line",
		"61 mob_death 9178 line",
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

// earlyCase is one walked test of a lesson quest: actions done before the
// quest's step opens, then the event that opens it.
type earlyCase struct {
	file      string
	id        int
	saved     string
	room      int
	early     []earlyEvent
	tokens    []string
	opening   earlyEvent
	stepAfter string
	contains  string
}

type earlyEvent struct {
	name string
	d    EventDetails
}

func runEarlyCase(t *testing.T, c earlyCase) {
	t.Helper()
	e, p, ctx := newShippedEarlyWalk(t, c.file, c.saved, c.room)
	send := func(ev earlyEvent) {
		ev.d.UserId = 1
		if ev.d.RoomId == 0 {
			ev.d.RoomId = c.room
		}
		e.Notify(ev.name, ev.d, p, ctx)
	}
	for _, ev := range c.early {
		send(ev)
	}
	require.Equal(t, c.saved, p.step(), "nothing counts before the step opens")
	require.ElementsMatch(t, c.tokens, p.tokens)

	send(c.opening)
	require.Equal(t, c.stepAfter, p.step())
	require.Empty(t, p.tokens)
	requireCountedEarly(t, *loadShippedQuest(t, c.file, c.id), ctx, c.tokens...)
	require.Contains(t, lastSent(ctx), c.contains)
}

func cmd(command string, d EventDetails) earlyEvent {
	d.Command = command
	return earlyEvent{"command", d}
}

// Quest 33: the scout and the squatter both killed before Garve gives the
// job. Each kill says it will count, and both count when he gives it.
func TestEarlyShipped_33BothKillsBeforeGarve(t *testing.T) {
	const file = "33-hold_the_wash.yaml"
	e, p, ctx := newShippedEarlyWalk(t, file, "start", 5232)
	kill := func(mob int) { e.Notify("mob_death", EventDetails{UserId: 1, RoomId: 5232, MobId: mob}, p, ctx) }

	kill(9110)
	require.Equal(t, "Garve will count that scout once he gives you the job. Find him first: Squatter's Hollow is south of the Lower Wash. Type talk garve there.", lastSent(ctx))
	kill(9111)
	require.Equal(t, "Garve will count that squatter when his job reaches it.", lastSent(ctx))
	require.Equal(t, "start", p.step())
	require.ElementsMatch(t, []string{"33-scout", "33-squatter"}, p.tokens)

	before := len(ctx.sentTexts)
	e.Notify("topic_heard", EventDetails{UserId: 1, RoomId: 5234, MobId: 9112, Topic: "wash_arrive"}, p, ctx)
	require.Equal(t, "squatter", p.step())
	require.Empty(t, p.tokens)
	requireCountedEarly(t, *loadShippedQuest(t, file, 33), ctx, "33-scout", "33-squatter")

	// The burst reads in step order and ends on the live instruction: the
	// opener's own line, then each early line in turn.
	q := loadShippedQuest(t, file, 33)
	var scoutEarly, squatterEarly string
	for _, tr := range q.Triggers {
		if tr.CountsEarly && tr.Mob == 9110 {
			scoutEarly = tr.EarlyLine
		}
		if tr.CountsEarly && tr.Mob == 9111 {
			squatterEarly = tr.EarlyLine
		}
	}
	require.Equal(t, []string{
		"Garve has told you what the wash needs. Start with the scout. Go north to the Lower Wash and type attack scout.",
		scoutEarly,
		squatterEarly,
	}, ctx.sentTexts[before:])
	require.Contains(t, lastSent(ctx), "type talk garve")
}

// Quest 33: after the job, the squatter comes first; it counts when the
// scout falls.
func TestEarlyShipped_33SquatterBeforeTheScout(t *testing.T) {
	const file = "33-hold_the_wash.yaml"
	e, p, ctx := newShippedEarlyWalk(t, file, "met", 5235)
	e.Notify("mob_death", EventDetails{UserId: 1, RoomId: 5235, MobId: 9111}, p, ctx)
	require.Equal(t, "Garve will count that squatter when his job reaches it.", lastSent(ctx))
	require.Equal(t, "met", p.step())
	require.Equal(t, []string{"33-squatter"}, p.tokens)

	e.Notify("mob_death", EventDetails{UserId: 1, RoomId: 5232, MobId: 9110}, p, ctx)
	require.Equal(t, "squatter", p.step())
	requireCountedEarly(t, *loadShippedQuest(t, file, 33), ctx, "33-squatter")
	require.Contains(t, lastSent(ctx), "type talk garve")
}

// Quest 36: the lurker before the scavenger, both before Ovell, and the vein
// worked too. All count when Ovell gives the job.
func TestEarlyShipped_36TheSlopeClearedBeforeOvell(t *testing.T) {
	const file = "36-pick_the_vein.yaml"
	e, p, ctx := newShippedEarlyWalk(t, file, "start", 5250)
	e.Notify("mob_death", EventDetails{UserId: 1, RoomId: 5250, MobId: 9119}, p, ctx)
	e.Notify("mob_death", EventDetails{UserId: 1, RoomId: 5249, MobId: 9118}, p, ctx)
	e.Notify("command", EventDetails{UserId: 1, RoomId: 5250, Command: "forage"}, p, ctx)
	require.Equal(t, "start", p.step())
	require.ElementsMatch(t, []string{"36-scavenger", "36-lurker", "36-ore"}, p.tokens)

	e.Notify("topic_heard", EventDetails{UserId: 1, RoomId: 5251, MobId: 9117, Topic: "vein_arrive"}, p, ctx)
	require.Equal(t, "ore", p.step())
	require.Empty(t, p.tokens)
	requireCountedEarly(t, *loadShippedQuest(t, file, 36), ctx, "36-scavenger", "36-lurker", "36-ore")
	require.Contains(t, lastSent(ctx), "type talk ovell")
}

// Quest 53: the squatter killed before the scout counts when the scout falls.
func TestEarlyShipped_53SquatterBeforeTheScout(t *testing.T) {
	runEarlyCase(t, earlyCase{
		file: "53-cull_the_wash.yaml", id: 53, saved: "start", room: 5235,
		early:     []earlyEvent{{"mob_death", EventDetails{MobId: 9111}}},
		tokens:    []string{"53-culled"},
		opening:   earlyEvent{"mob_death", EventDetails{MobId: 9110}},
		stepAfter: "culled", contains: "for your pay",
	})
}

// Quest 61: the Reach-Touched killed before the hedgerow bandit says Pemberton
// will count it, and counts when the bandit falls.
func TestEarlyShipped_61ReachTouchedBeforeTheBandit(t *testing.T) {
	const file = "61-hedgerow_toll.yaml"
	e, p, ctx := newShippedEarlyWalk(t, file, "start", 5378)
	e.Notify("mob_death", EventDetails{UserId: 1, RoomId: 5378, MobId: 9178}, p, ctx)
	tooSoon := "The Reach-Touched shudders, goes still, and is just a body on the stones. Pemberton will count it once the hedgerow bandit in the reeds at the Mire Cutoff is down too."
	require.Equal(t, tooSoon, lastSent(ctx))
	require.Equal(t, "start", p.step())
	require.Equal(t, []string{"61-reach"}, p.tokens)

	e.Notify("mob_death", EventDetails{UserId: 1, RoomId: 5378, MobId: 9173}, p, ctx)
	require.Equal(t, "reach", p.step())
	require.Empty(t, p.tokens)
	requireCountedEarly(t, *loadShippedQuest(t, file, 61), ctx, "61-reach")
	require.Contains(t, lastSent(ctx), "type talk pemberton")

	// The bandit's line, true in either order, comes right before the early
	// line, so the beat ends on the live instruction.
	bandit := "The hedgerow bandit folds into the ditch he ambushed from and does not get up. One of the road's two is done. If the Reach-Touched in the Empty Reach to the north still stands, it is next."
	n := len(ctx.sentTexts)
	require.GreaterOrEqual(t, n, 2)
	require.Equal(t, bandit, ctx.sentTexts[n-2])
}

func TestEarlyShipped_LessonQuests(t *testing.T) {
	cases := map[string]earlyCase{
		"39TheMarshBeforeFalv": {
			file: "39-wade_the_marsh.yaml", id: 39, saved: "start", room: 5270,
			early: []earlyEvent{
				{"mob_death", EventDetails{MobId: 9130}},
				cmd("throw", EventDetails{MobId: 9130, TargetKind: "mob"}),
				cmd("forage", EventDetails{RoomId: 5270}),
			},
			tokens:    []string{"39-leech", "39-throw", "39-forage"},
			opening:   earlyEvent{"topic_heard", EventDetails{MobId: 9129, Topic: "marsh_arrive"}},
			stepAfter: "forage", contains: "type talk falv",
		},
		"41TrackAndForageBeforeTarn": {
			file: "41-first_sign.yaml", id: 41, saved: "start", room: 5284,
			early: []earlyEvent{
				cmd("track", EventDetails{RoomId: 5284}),
				cmd("forage", EventDetails{RoomId: 5284}),
			},
			tokens:    []string{"41-track", "41-forage"},
			opening:   earlyEvent{"topic_heard", EventDetails{MobId: 9136, Topic: "sign_arrive"}},
			stepAfter: "forage", contains: "type talk tarn",
		},
		// The second door to 41-met: the quest_granted trigger in Tarn's room,
		// where the early pass runs inside another step start. The walk stands
		// in 5283; the track's own room is 5284.
		"41TheGrantInTarnsRoomCounts": {
			file: "41-first_sign.yaml", id: 41, saved: "start", room: 5283,
			early:     []earlyEvent{cmd("track", EventDetails{RoomId: 5284})},
			tokens:    []string{"41-track"},
			opening:   earlyEvent{"quest_granted", EventDetails{QuestToken: "41-start"}},
			stepAfter: "track", contains: "type forage",
		},
		"44CastBeforeGrieve": {
			file: "44-first_casting.yaml", id: 44, saved: "start", room: 5305,
			early:     []earlyEvent{cmd("cast", EventDetails{MobId: 9146})},
			tokens:    []string{"44-cast"},
			opening:   earlyEvent{"topic_heard", EventDetails{MobId: 9144, Topic: "cast_lesson"}},
			stepAfter: "cast", contains: "type talk grieve",
		},
		"47HelpBeforeWenna": {
			file: "47-first_words.yaml", id: 47, saved: "start", room: 5324,
			early:     []earlyEvent{cmd("help", EventDetails{})},
			tokens:    []string{"47-help"},
			opening:   earlyEvent{"topic_heard", EventDetails{MobId: 9153, Topic: "words_lesson"}},
			stepAfter: "help", contains: "type talk wenna",
		},
		"48TauntBeforeHale": {
			file: "48-the_standing_stones.yaml", id: 48, saved: "start", room: 5335,
			early:     []earlyEvent{cmd("taunt", EventDetails{MobId: 9158})},
			tokens:    []string{"48-taunt"},
			opening:   earlyEvent{"topic_heard", EventDetails{MobId: 9157, Topic: "stones_meet"}},
			stepAfter: "taunt", contains: "type talk hale",
		},
		"56ForageBeforeThePronghorn": {
			file: "56-running_game.yaml", id: 56, saved: "start", room: 5284,
			early:     []earlyEvent{cmd("forage", EventDetails{RoomId: 5284})},
			tokens:    []string{"56-foraged"},
			opening:   earlyEvent{"mob_death", EventDetails{MobId: 9139}},
			stepAfter: "foraged", contains: "type talk delk",
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) { runEarlyCase(t, c) })
	}
}
