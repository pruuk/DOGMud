package gmcp

import (
	"math"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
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

// Guard 9 (section 6 "Cost", decision A21): the per-round build, with a
// provider that reads VisibleHere as Attack's dim will (D20), costs at most
// twice the Room.Info watcher's check. Best of three runs. roomExitsDue only
// reads the last sent record, so each iteration of the check is the same
// work. A -race build skips it (skipTimingUnderRace); CI runs it without.
func TestButtonsWatch_TheRoundBuildCostsAtMostTwiceTheRoomInfoCheck(t *testing.T) {
	skipTimingUnderRace(t)
	viewer, room := deckViewer(t, 60)
	t.Cleanup(buttons.RegisterForTest(buttons.FuncProvider{SlotName: buttons.RoleAttack,
		FaceFunc: func(ctx *buttons.Context) (buttons.Face, bool) {
			return buttons.Face{Label: "Attack", Dim: len(ctx.Visible().Things) == 0}, true
		}}))
	t.Cleanup(buttons.RegisterForTest(interactOpens(false)))
	best := math.Inf(1)
	for range 3 {
		check := testing.Benchmark(func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				roomExitsDue(viewer)
			}
		})
		build := testing.Benchmark(func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				_ = buttons.Signature(buttons.BuildTop(buttons.NewContext(viewer, room)))
			}
		})
		ratio := float64(build.NsPerOp()) / float64(max(check.NsPerOp(), 1))
		t.Logf("check %d ns/op, build %d ns/op, ratio %.2f", check.NsPerOp(), build.NsPerOp(), ratio)
		best = math.Min(best, ratio)
	}
	t.Logf("Char.Buttons build / Room.Info check: %.2f", best)
	require.LessOrEqual(t, best, 2.0)
}
