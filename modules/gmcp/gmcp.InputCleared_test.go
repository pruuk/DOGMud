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
