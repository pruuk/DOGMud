package gmcp

import (
	"math"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/stretchr/testify/require"
)

// fightSends counts the Char.Buttons frames over ten fight rounds while dimAt
// says whether Attack is dimmed in each round.
func fightSends(t *testing.T, dimAt func(round int) bool) int {
	t.Helper()
	viewer, _ := deckViewer(t, 60)
	round := 0
	t.Cleanup(buttons.RegisterForTest(buttons.FuncProvider{SlotName: buttons.RoleAttack,
		FaceFunc: func(*buttons.Context) (buttons.Face, bool) {
			return buttons.Face{Label: "Attack", Dim: dimAt(round)}, true
		}}))
	startDeckFight(t, viewer)
	sends := 0
	for round = 1; round <= 10; round++ {
		buttonsWatchHandler(events.NewRound{RoundNumber: uint64(round)})
		sends += len(drainFrames(viewer.UserId)[`Char.Buttons`])
	}
	return sends
}

// Guard 9 and P19: in a fixture fight at most three sends per ten rounds:
// the first round, the shared cooldown starting, the cooldown ending.
func TestButtonsWatch_AFightSendsAtMostThreeTimesInTenRounds(t *testing.T) {
	cooling := func(round int) bool { return round >= 3 && round < 7 }
	sends := fightSends(t, cooling)
	require.LessOrEqual(t, sends, 3)
	require.Equal(t, 3, sends, "premise: each change of dim is one send")
}

// Guard 9 can fail: a dim that follows per-round busy state (what P19 leaves
// out) sends nearly every round.
func TestButtonsWatch_TheSendBoundCanFail(t *testing.T) {
	busy := func(round int) bool { return round%2 == 0 }
	require.Greater(t, fightSends(t, busy), 3)
}

// costSides sets up guard 9's fixture: the real Interact and a provider that
// reads VisibleHere as Attack's dim will (D20). It returns the
// Room.Info watcher's check and the per-round Char.Buttons build as one-op
// closures. roomExitsDue only reads the last sent record, so each call of
// the check is the same work.
func costSides(t *testing.T) (check, build func()) {
	t.Helper()
	viewer, room := deckViewer(t, 60)
	t.Cleanup(buttons.RegisterForTest(buttons.FuncProvider{SlotName: buttons.RoleAttack,
		FaceFunc: func(ctx *buttons.Context) (buttons.Face, bool) {
			return buttons.Face{Label: "Attack", Dim: len(ctx.Visible().Things) == 0}, true
		}}))
	// The real Interact (registered at init, plan 3a-2) on a deck that
	// reports six characters a cell line, so every face label is shortened
	// each round as the client's would be (owner 2026-11-28: allocations at
	// 2x, time at 4x).
	connections.UpdateClientSettings(viewer.ConnectionId(), func(cs *connections.ClientSettings) { cs.Deck.CellChars = 6 })
	check = func() { roomExitsDue(viewer) }
	build = func() {
		_ = buttons.Signature(buttons.BuildTop(buttons.NewContext(viewer, room)))
	}
	return check, build
}

// benchOp runs op under testing.Benchmark with allocations reported.
func benchOp(op func()) testing.BenchmarkResult {
	return testing.Benchmark(func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			op()
		}
	})
}

// Guard 9 (section 6 "Cost", decision A21): the per-round build allocates
// at most twice what the Room.Info watcher's check does, in count and in
// bytes. Owner ruling 2026-11-28: the cost guard fails at the spec's 2x
// bound on allocations because they are deterministic; time on a shared
// runner is not, so time has its own wider check below.
func TestButtonsWatch_TheRoundBuildAllocatesAtMostTwiceTheRoomInfoCheck(t *testing.T) {
	check, build := costSides(t)
	checkAllocs := testing.AllocsPerRun(100, check)
	buildAllocs := testing.AllocsPerRun(100, build)
	checkBytes := benchOp(check).AllocedBytesPerOp()
	buildBytes := benchOp(build).AllocedBytesPerOp()
	t.Logf("allocs/op: check %.0f, build %.0f, ratio %.2f", checkAllocs, buildAllocs,
		buildAllocs/math.Max(checkAllocs, 1))
	t.Logf("bytes/op: check %d, build %d, ratio %.2f", checkBytes, buildBytes,
		float64(buildBytes)/float64(max(checkBytes, 1)))
	require.LessOrEqual(t, buildAllocs, 2*math.Max(checkAllocs, 1), "allocations per op")
	require.LessOrEqual(t, buildBytes, 2*max(checkBytes, 1), "bytes per op")
}

// Guard 9 (section 6 "Cost", decision A26): the per-round build takes at
// most four times the Room.Info watcher's check, best of three runs. Owner
// ruling 2026-11-28: allocations carry the spec's 2x bound (above) because
// they are deterministic; time on a shared runner is not (five samples on
// one loaded box ran 1.47 to 3.15), so time fails only at 4x, which still
// catches a gross slowdown. A -race build skips it (skipTimingUnderRace); CI
// runs it without, in the "Buttons cost timing" step.
func TestButtonsWatch_TheRoundBuildTakesAtMostFourTimesTheRoomInfoCheck(t *testing.T) {
	skipTimingUnderRace(t)
	check, build := costSides(t)
	best := math.Inf(1)
	for range 3 {
		c, b := benchOp(check), benchOp(build)
		ratio := float64(b.NsPerOp()) / float64(max(c.NsPerOp(), 1))
		t.Logf("check %d ns/op, build %d ns/op, ratio %.2f", c.NsPerOp(), b.NsPerOp(), ratio)
		best = math.Min(best, ratio)
	}
	t.Logf("Char.Buttons build / Room.Info check: %.2f", best)
	require.LessOrEqual(t, best, 4.0)
}
