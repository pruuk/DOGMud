package gmcp

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/activity"
	"github.com/GoMudEngine/GoMud/internal/state/combatphase"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// inputCleared runs one Char.Input.Cleared through handleCharOp, as
// MainWorker does (plan 3c O9). Its payload is empty.
func inputCleared(connId uint64) {
	(&GMCPModule{}).handleCharOp(GMCPCharOp{ConnectionId: connId, Command: `Char.Input.Cleared`})
}

// maskedQuestion opens a masked password question for u and syncs the mask.
func maskedQuestion(t *testing.T, u *users.UserRecord) {
	t.Helper()
	p, _ := u.StartPrompt("password", "")
	p.Ask("What is your current password?", []string{}).MaskInput()
	u.SyncTextMask()
	require.True(t, u.InputMasked(), "premise: the question masks the input")
}

// O9: Char.Input.Cleared touches the user record, so HandleIAC queues it for
// MainWorker as a GMCPCharOp, as the web client sends it (SendGMCP with {}).
func TestHandleIAC_InputClearedIsQueuedForMainWorker(t *testing.T) {
	mudlog.SetupLogger(nil, ``, ``, false) // HandleIAC logs each command
	events.DrainQueuedByTypeForTest(`GMCPCharOp`)
	t.Cleanup(func() { events.DrainQueuedByTypeForTest(`GMCPCharOp`) })
	require.True(t, gmcpModule.HandleIAC(97204, gmcpFrame(`Char.Input.Cleared {}`)))
	queued := events.DrainQueuedByTypeForTest(`GMCPCharOp`)
	require.Len(t, queued, 1)
	require.Equal(t, `Char.Input.Cleared`, queued[0].(GMCPCharOp).Command)
}

// O9: the web client reports its box empty while a fight's drop holds a
// set-aside, so the set-aside ends and the input unmasks (the client's
// ticks and triggers run again).
func TestInputCleared_EndsAPendingSetAside(t *testing.T) {
	u := menuTestUser(t, 9861, 98861, true)
	u.Character.Activity = activity.NewMachine()
	maskedQuestion(t, u)
	require.NoError(t, u.Character.CombatPhase.TransitionToEngaging(
		combatphase.EngagingData{Target: state.ActorRef{MobInstanceId: 7}}, state.TransitionReason{}))
	u.CheckMenuInterrupts() // the fight drops the question: a set-aside is pending
	require.Nil(t, u.GetPrompt(), "premise: the fight dropped the question")
	require.True(t, u.InputMasked(), "premise: the set-aside keeps the input masked")

	inputCleared(u.ConnectionId())

	require.False(t, u.InputMasked(), "the set-aside still holds the input masked")
	require.False(t, u.DiscardSecretLine(), "the next typed line is still set aside")
}

// clearedRace sets up the race the review found: a line the player's client
// sent is queued and held a tick, as world.go's clientInputWaits holds a
// second client command, while a fight drops the masked question and the
// web client reports its box empty. It runs the real event loop with
// handleCharOp and a stand-in for the world's Input listener, which holds
// every line while *hold is true and then handles it as processInput does:
// a hand-typed line takes the set-aside, a button press leaves it. It
// returns what happened to each line, in order.
func clearedRace(t *testing.T, userId int, flags events.EventFlag) (u *users.UserRecord, hold *bool, outcome *[]string) {
	t.Helper()
	mudlog.SetupLogger(nil, ``, ``, false)
	events.DrainAllQueuedEventsForTest()
	t.Cleanup(func() { events.DrainAllQueuedEventsForTest() })
	t.Cleanup(events.SwapListenersForTest())
	u = menuTestUser(t, userId, uint64(userId)+90000, true)
	u.Character.Activity = activity.NewMachine()
	maskedQuestion(t, u)

	held, got := true, []string{}
	// Deferred events outlive DrainAllQueuedEventsForTest: let them run
	// here, before the listeners go back, so none reaches a later test.
	t.Cleanup(func() {
		held = false
		for range 3 {
			events.ProcessEvents()
		}
	})
	events.RegisterListener(GMCPCharOp{}, gmcpModule.handleCharOp)
	events.RegisterListener(events.Input{}, func(e events.Event) events.ListenerReturn {
		in := e.(events.Input)
		if held {
			return events.CancelAndRequeue
		}
		switch {
		case in.Flags.Has(events.CmdButton):
			got = append(got, "pressed")
		case u.DiscardSecretLine():
			got = append(got, "set aside")
		default:
			got = append(got, "ran") // a password run as a command
		}
		u.SyncTextMask() // processInput's deferred sync
		return events.Continue
	})

	require.True(t, events.TryAddToQueue(events.Input{UserId: userId, InputText: "hunter2", Flags: flags}))
	require.NoError(t, u.Character.CombatPhase.TransitionToEngaging(
		combatphase.EngagingData{Target: state.ActorRef{MobInstanceId: 7}}, state.TransitionReason{}))
	u.CheckMenuInterrupts() // the fight drops the question: a set-aside is pending
	events.AddToQueue(GMCPCharOp{ConnectionId: u.ConnectionId(), Command: `Char.Input.Cleared`})

	events.ProcessEvents() // the line waits a tick; the report must wait behind it
	require.Empty(t, got, "premise: the line is still held")
	require.Equal(t, 1, events.PendingInputs(userId), "premise: the line is still queued")
	return u, &held, &got
}

// O9 review: a report of an empty box that arrives while a typed line is
// still queued waits for it. The line (Enter on a password, sent before the
// box emptied) takes the set-aside and is never run as a command.
func TestInputCleared_WaitsForATypedLineStillQueued(t *testing.T) {
	u, hold, outcome := clearedRace(t, 9863, events.CmdTyped|events.CmdFromClient)
	require.True(t, u.InputMasked(), "the report ended the set-aside ahead of the queued line")
	*hold = false
	for range 3 {
		events.ProcessEvents()
	}
	require.Equal(t, []string{"set aside"}, *outcome, "the queued password ran as a command")
	require.False(t, u.InputMasked(), "the line set aside unmasks the box")
}

// O9 review: a report that waited behind a button press still ends the
// set-aside once the press has run, so the hold is never left stuck.
func TestInputCleared_DeferredBehindAPressStillEndsTheSetAside(t *testing.T) {
	u, hold, outcome := clearedRace(t, 9864, events.CmdTyped|events.CmdFromClient|events.CmdButton)
	*hold = false
	for range 3 {
		events.ProcessEvents()
	}
	require.Equal(t, []string{"pressed"}, *outcome)
	require.False(t, u.InputMasked(), "the report was dropped: the set-aside still holds")
	require.False(t, u.DiscardSecretLine(), "the next typed line is still set aside")
}

// O9: with no set-aside pending the report changes nothing: an open masked
// question stays masked, so its answer stays hidden.
func TestInputCleared_NoSetAsideChangesNothing(t *testing.T) {
	u := menuTestUser(t, 9862, 98862, true)
	u.Character.Activity = activity.NewMachine()
	maskedQuestion(t, u)

	inputCleared(u.ConnectionId())

	require.True(t, u.InputMasked(), "an open password question was unmasked")
	require.NotNil(t, u.GetPrompt(), "the open question was dropped")
}
