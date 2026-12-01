package gmcp

import (
	"fmt"
	"math"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/menu"
	"github.com/GoMudEngine/GoMud/internal/users"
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

// choiceStates opens each choice state on a deck viewer (plan 3f): a talk
// list, a yes or no question, a question that wants typing, a page stop,
// and a talk's answer paging before its list (Next and Topics, ruling 4).
var choiceStates = map[string]func(t *testing.T, u *users.UserRecord){
	"a talk list of 14": func(t *testing.T, u *users.UserRecord) { openTestTalk(t, u, 14) },
	"a yes or no question": func(t *testing.T, u *users.UserRecord) {
		p, ok := u.StartPrompt("guild", "")
		require.True(t, ok)
		t.Cleanup(u.ClearPrompt)
		p.AskConfirm("Leave the guild?", "Yes", "No")
	},
	"a question to type": func(t *testing.T, u *users.UserRecord) {
		p, ok := u.StartPrompt("rename", "")
		require.True(t, ok)
		t.Cleanup(u.ClearPrompt)
		p.Ask("What will you call it?", nil)
	},
	"a page stop": func(t *testing.T, u *users.UserRecord) {
		u.PageSize = 10
		for i := 1; i <= 25; i++ {
			u.HoldReply(fmt.Sprintf("line %d\n", i), nil, false)
		}
		u.EndReply()
		require.True(t, u.PagesWaiting(), "premise: the reply pages")
	},
	"a talk's answer paging": func(t *testing.T, u *users.UserRecord) {
		openTestTalk(t, u, 3)
		u.PageSize = 10
		for i := 1; i <= 25; i++ {
			u.HoldReply(fmt.Sprintf("line %d\n", i), nil, false)
		}
		list := menu.Menu{Heading: "Talking with the Grave Wight", Leave: "Leave", NoEnter: true,
			Entries: []menu.Entry{{Id: "t1", Label: "Topic number 1"}}}
		text, units := menu.RenderParts(list, u.WrapWidth())
		u.HoldReply(text, units, false)
		u.EndReply()
		require.True(t, u.PagesWaiting(), "premise: the answer pages")
	},
}

// Guard 9 in the choice states (C10): the first round sends the choices,
// then idle rounds send nothing.
func TestButtonsWatch_AChoiceStateSendsOnceThenNothingWhileIdle(t *testing.T) {
	for name, open := range choiceStates {
		t.Run(name, func(t *testing.T) {
			viewer, _ := deckViewer(t, 60)
			open(t, viewer)
			watchRounds(1)
			require.Len(t, drainFrames(viewer.UserId)[`Char.Buttons`], 1, "the choices go out")
			watchRounds(10)
			require.Empty(t, drainFrames(viewer.UserId)[`Char.Buttons`], "no Char.Buttons across idle rounds")
		})
	}
}

// Guard 9 can fail in a choice state: a talk shown again every round is a
// new object with new ids (C10), so each round sends.
func TestButtonsWatch_TheChoiceIdleBoundCanFail(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	openTestTalk(t, viewer, 14)
	watchRounds(1)
	drainFrames(viewer.UserId)
	sends := 0
	for range 10 {
		openTestTalk(t, viewer, 14)
		watchRounds(1)
		sends += len(drainFrames(viewer.UserId)[`Char.Buttons`])
	}
	require.Equal(t, 10, sends)
}

// talkCostSides is guard 9's fixture in a choice state (plan 3f): a talk
// list of 14 topics on a deck reporting six characters a cell line; each
// topic shows its number (ruling 1). The check is costSides's; the build is
// the round's build in that state, which reuses the top held for the talk
// (C25).
func talkCostSides(t *testing.T) (check, build func()) {
	t.Helper()
	viewer, room := deckViewer(t, 60)
	connections.UpdateClientSettings(viewer.ConnectionId(), func(cs *connections.ClientSettings) { cs.Deck.CellChars = 6 })
	openTestTalk(t, viewer, 14)
	top := buttons.BuildTop(buttons.NewContext(viewer, room))
	require.Equal(t, buttons.StateDialogue, top.State, "premise")
	require.Len(t, top.Top, 15, "premise: 14 topics and Leave")
	check = func() { roomExitsDue(viewer) }
	build = func() {
		_ = buttons.Signature(buttons.BuildTop(buttons.NewContext(viewer, room)))
	}
	return check, build
}

// talkHeldTopAllocs is the most an idle round's build in a talk may
// allocate (guard 9, deterministic; C10, C25): the top held for the talk is
// returned as it is, so the build reads state under two locks and makes
// nothing. A rebuild (ChoiceView, 15 choices laid out, labels, ids) makes
// tens of allocations, so the bound fails at once if the held top is not
// reused.
const talkHeldTopAllocs = 4

// Guard 9 in a talk, deterministic: an idle round's build reuses the top
// held for the talk. The ratio subtests below measure the same build
// against the Room.Info check for timing; this bound is the one that fails
// when the held top is lost.
func TestButtonsWatch_ATalkListsIdleBuildReusesItsHeldTop(t *testing.T) {
	viewer, room := deckViewer(t, 60)
	connections.UpdateClientSettings(viewer.ConnectionId(), func(cs *connections.ClientSettings) { cs.Deck.CellChars = 6 })
	openTestTalk(t, viewer, 14)
	ctx := buttons.NewContext(viewer, room)
	require.Equal(t, buttons.StateDialogue, ctx.State, "premise")
	require.Len(t, buttons.BuildTop(ctx).Top, 15, "premise: the talk's top is built and held")
	allocs := testing.AllocsPerRun(100, func() { buttons.BuildTop(ctx) })
	t.Logf("a talk list's idle build: %.0f allocs/op (bound %d)", allocs, talkHeldTopAllocs)
	require.LessOrEqual(t, allocs, float64(talkHeldTopAllocs))
}

// costCases are guard 9's round builds measured against the Room.Info
// check: the free top with the real Interact, and a talk list (plan 3f).
// The two cost tests keep their names, so CI's "Buttons cost timing" step
// (its -run pattern names the timing test) runs both.
var costCases = map[string]func(t *testing.T) (check, build func()){
	"the free top":      costSides,
	"a talk list of 14": talkCostSides,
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
// runner is not, so time has its own wider check below. Run for each of
// costCases.
func TestButtonsWatch_TheRoundBuildAllocatesAtMostTwiceTheRoomInfoCheck(t *testing.T) {
	for name, sides := range costCases {
		t.Run(name, func(t *testing.T) {
			check, build := sides(t)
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
		})
	}
}

// Guard 9 (section 6 "Cost", decision A26): the per-round build takes at
// most four times the Room.Info watcher's check, best of three runs. Owner
// ruling 2026-11-28: allocations carry the spec's 2x bound (above) because
// they are deterministic; time on a shared runner is not (five samples on
// one loaded box ran 1.47 to 3.15), so time fails only at 4x, which still
// catches a gross slowdown. A -race build skips it (skipTimingUnderRace); CI
// runs it without, in the "Buttons cost timing" step. Run for each of
// costCases.
func TestButtonsWatch_TheRoundBuildTakesAtMostFourTimesTheRoomInfoCheck(t *testing.T) {
	skipTimingUnderRace(t)
	for name, sides := range costCases {
		t.Run(name, func(t *testing.T) {
			check, build := sides(t)
			best := math.Inf(1)
			for range 3 {
				c, b := benchOp(check), benchOp(build)
				ratio := float64(b.NsPerOp()) / float64(max(c.NsPerOp(), 1))
				t.Logf("check %d ns/op, build %d ns/op, ratio %.2f", c.NsPerOp(), b.NsPerOp(), ratio)
				best = math.Min(best, ratio)
			}
			t.Logf("Char.Buttons build / Room.Info check: %.2f", best)
			require.LessOrEqual(t, best, 4.0)
		})
	}
}
