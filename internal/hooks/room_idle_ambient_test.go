package hooks

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/ambient"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/stretchr/testify/require"
)

// roomIdleFixture: the hooks fixture with room 1 lit and given idle lines,
// RoomIdleChancePct and the budget pinned, a fresh budget, a seeded die.
func roomIdleFixture(t *testing.T, lines []string, pct, budget int) {
	t.Helper()
	t.Cleanup(seedAllRegistries())
	cfg := configs.GetConfig()
	cfg.Balance.RoomIdleChancePct = configs.ConfigInt(pct)
	cfg.Balance.AmbientListenerBudgetRounds = configs.ConfigInt(budget)
	configs.SetConfigForTest(t, cfg)
	t.Cleanup(ambient.ResetForTest())
	t.Cleanup(util.SetRandForTest(317))
	t.Cleanup(util.ResetRoundCountForTest)
	room := rooms.LoadRoom(1)
	room.Lamp = rooms.LampPtr(90)
	room.IdleMessages = lines
	for _, id := range []int{1, 2} {
		require.NoError(t, users.GetByUserId(id).Character.Validate())
	}
	drainPlain(1)
	drainPlain(2)
}

func tickRounds(from, to uint64) {
	for r := from; r <= to; r++ {
		util.SetRoundCountForTest(r)
		UserRoundTick(events.NewRound{RoundNumber: r})
	}
}

func TestRoomIdle_SingleLineOncePerVisit(t *testing.T) {
	roomIdleFixture(t, []string{"A cart rattles past."}, 100, 0)
	tickRounds(1000, 1005)
	require.Equal(t, 1, countContaining(drainPlain(2), "cart rattles past"), "a one-line room shows its line once per visit")

	// User 2 walks out and back in: a new visit.
	u2 := users.GetByUserId(2)
	rooms.LoadRoom(1).RemovePlayer(2)
	u2.Character.RoomId = 2
	rooms.LoadRoom(2).AddPlayer(2)
	tickRounds(1006, 1006)
	rooms.LoadRoom(2).RemovePlayer(2)
	u2.Character.RoomId = 1
	rooms.LoadRoom(1).AddPlayer(2)
	tickRounds(1007, 1010)
	require.Equal(t, 1, countContaining(drainPlain(2), "cart rattles past"), "back in, user 2 sees the line once more")
	require.Equal(t, 1, countContaining(drainPlain(1), "cart rattles past"), "user 1 never left and saw it once in all")
}

func TestRoomIdle_ZeroChanceIsOff(t *testing.T) {
	roomIdleFixture(t, []string{"A cart rattles past.", "A dog barks.", "Bells ring."}, 0, 0)
	tickRounds(1000, 1050)
	got := drainPlain(2)
	require.Zero(t, countContaining(got, "cart rattles")+countContaining(got, "dog barks")+countContaining(got, "bells ring"),
		"RoomIdleChancePct 0 must show no idle line: %v", got)
}

func TestRoomIdle_BudgetCapsALongStay(t *testing.T) {
	lines := []string{"A cart rattles past.", "A dog barks.", "Bells ring."}
	count := func(budget int) int {
		roomIdleFixture(t, lines, 100, budget)
		tickRounds(1000, 1009)
		got := drainPlain(2)
		return countContaining(got, "cart rattles") + countContaining(got, "dog barks") + countContaining(got, "bells ring")
	}
	free := count(0)
	capped := count(5)
	require.GreaterOrEqual(t, free, 3, "without a budget ten rounds at 100%% show several lines")
	require.LessOrEqual(t, capped, 2, "a 5-round budget allows at most two lines in ten rounds")
	require.GreaterOrEqual(t, capped, 1)
}

// The repeat limit: with no budget, the same idle line twice reaches each
// listener once; a different line still reaches them.
func TestRoomIdle_RepeatReachesEachListenerOnce(t *testing.T) {
	roomIdleFixture(t, []string{"A cart rattles past.", "A dog barks."}, 0, 0)
	cfg := configs.GetConfig()
	cfg.Balance.AmbientRepeatLimit = 1
	cfg.Balance.AmbientRepeatWindowRounds = 900
	configs.SetConfigForTest(t, cfg)
	util.SetRoundCountForTest(1000)
	room := rooms.LoadRoom(1)
	sendRoomIdleLine(room, "A cart rattles past.", false)
	sendRoomIdleLine(room, "A cart rattles past.", false)
	sendRoomIdleLine(room, "A dog barks.", false)
	for _, uid := range []int{1, 2} {
		got := drainPlain(uid)
		require.Equal(t, 1, countContaining(got, "cart rattles past"), "user %d: the repeated line reaches once: %v", uid, got)
		require.Equal(t, 1, countContaining(got, "dog barks"), "user %d: a different line still reaches: %v", uid, got)
	}
}

// A room idle line reaches everyone in the room, so it wraps for each of them,
// and it keeps the look of the room description it rode before.
func TestRoomIdle_WrapsForEachReader(t *testing.T) {
	roomIdleFixture(t, []string{"unused"}, 0, 0)
	users.GetByUserId(1).LineWidth = 40
	long := "A cart rattles past on the far side of the square, its load shifting and groaning under a stained canvas cover."

	sendRoomIdleLine(rooms.LoadRoom(1), long, false)

	narrow := events.DrainQueuedMessagesForTest(1)
	wide := events.DrainQueuedMessagesForTest(2)
	require.Len(t, narrow, 1)
	require.Len(t, wide, 1)
	require.Contains(t, narrow[0], `fg="`+messaging.CategoryRoomIdle.String()+`"`)
	for line := range strings.SplitSeq(strings.TrimRight(plainText(narrow[0]), "\n"), "\n") {
		require.LessOrEqual(t, len([]rune(line)), 40, "%q", line)
	}
	require.Equal(t, 1, strings.Count(strings.TrimRight(plainText(wide[0]), "\n"), "\n"), "two lines at 80: %q", wide[0])
}

// An idle line is room text: the room's nouns are lit in it by the one
// finder (3n), while the ambient budget keys on the authored text.
func TestRoomIdle_LightsTheRoomsNouns(t *testing.T) {
	roomIdleFixture(t, []string{"unused"}, 0, 0)
	room := rooms.LoadRoom(1)
	old := room.Nouns
	t.Cleanup(func() { room.Nouns = old })
	room.Nouns = map[string]string{"the notice board": "x"}
	cfg := configs.GetConfig()
	cfg.Balance.AmbientRepeatLimit = 1
	cfg.Balance.AmbientRepeatWindowRounds = 900
	configs.SetConfigForTest(t, cfg)
	util.SetRoundCountForTest(2000)

	const msg = "Wind rattles the notice-board."
	sendRoomIdleLine(room, msg, false)
	got := events.DrainQueuedMessagesForTest(2)
	require.Len(t, got, 1)
	require.Contains(t, got[0], `<ansi fg="noun">notice-board</ansi>`)

	// The ambient key is the authored line: a line keyed on msg now counts
	// as a repeat for the reader, which a key on the lit text would not.
	plan := ambient.Plan(ambient.Line{Room: room, Source: ambient.SourceRoomIdle, Key: ambient.LineKey(`room`, room.RoomId, msg)})
	require.Contains(t, plan.Exclude, 2, "the repeat limit keys on the authored line")
}

// An idle line wraps through messaging.WrapAnsi (the pipeline's wrap stage),
// which closes and reopens a tag at a fold: a lit noun before a contraction
// keeps the contraction on its own line (the hazard util.SplitString had,
// Task 2 review).
func TestRoomIdle_ALitNounKeepsItsContractionAtAFold(t *testing.T) {
	roomIdleFixture(t, []string{"unused"}, 0, 0)
	room := rooms.LoadRoom(1)
	old := room.Nouns
	t.Cleanup(func() { room.Nouns = old })
	room.Nouns = map[string]string{"the well": "x"}
	users.GetByUserId(2).LineWidth = 40
	t.Cleanup(func() { users.GetByUserId(2).LineWidth = 0 })
	// "at the well'" ends exactly at the fold, as in Task 2's room test.
	const head = "at the well'"
	sendRoomIdleLine(room, strings.Repeat("x ", (40-len(head))/2)+head+"s rim drips.", false)
	got := events.DrainQueuedMessagesForTest(2)
	require.Len(t, got, 1)
	require.Contains(t, got[0], `<ansi fg="noun">well</ansi>'s`)
	for line := range strings.SplitSeq(strings.TrimRight(plainText(got[0]), "\n"), "\n") {
		require.LessOrEqual(t, len([]rune(line)), 40, "%q", line)
		require.False(t, strings.HasPrefix(strings.TrimSpace(line), "s rim"), "a contraction split at the fold: %q", got[0])
	}
	require.Contains(t, plainText(got[0]), "well's rim drips.")
}

func TestRoomIdleChancePer10k(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	cfg := configs.GetConfig()
	cfg.Balance.RoomIdleChancePct = 3
	configs.SetConfigForTest(t, cfg)
	room := rooms.LoadRoom(1)
	require.Equal(t, 300, roomIdleChancePer10k(room))
	rooms.GetZoneConfig("TestZone").AmbientMultiplier = rooms.MultiplierPtr(2)
	require.Equal(t, 600, roomIdleChancePer10k(room), "zone ambientmultiplier 2.0 doubles the chance")
	rooms.GetZoneConfig("TestZone").AmbientMultiplier = rooms.MultiplierPtr(0)
	require.Equal(t, 0, roomIdleChancePer10k(room), "zone ambientmultiplier 0 hushes room idle lines")
	rooms.GetZoneConfig("TestZone").AmbientMultiplier = nil
	limbo := &rooms.Room{RoomId: -1, Zone: "TestZone"}
	require.Equal(t, 1200, roomIdleChancePer10k(limbo), "room -1 keeps four times the chance")
}
