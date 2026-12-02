package main

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/combatphase"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// Plan 3c K31: a password half typed as a fight drops its question is set
// aside unsent. ".secret" is the say alias with the secret behind it
// (keywords.yaml:324): it must never reach a command. The line after it
// runs as any line does.
func TestProcessInput_ALineTypedUnderADroppedPasswordIsSetAside(t *testing.T) {
	u := pressUser(t, 984321)
	p, ok := u.StartPrompt("password", "")
	require.True(t, ok)
	p.Ask("What is your current password?", []string{}).MaskInput()
	u.SyncTextMask()
	require.NoError(t, u.Character.CombatPhase.TransitionToEngaging(
		combatphase.EngagingData{Target: state.ActorRef{MobInstanceId: 7}}, state.TransitionReason{}))
	u.CheckMenuInterrupts()
	require.Nil(t, u.GetPrompt(), "premise: the fight dropped the question")
	events.DrainQueuedMessagesForTest(u.UserId)
	events.DrainQueuedByTypeForTest(`InputDone`)

	require.False(t, runInputNoWorld(u.UserId, ".secret", events.CmdTyped|events.CmdFromClient),
		"the secret never reached a command")
	msgs := events.DrainQueuedMessagesForTest(u.UserId)
	require.Len(t, msgs, 1, "one line, the set-aside")
	require.Contains(t, msgs[0], users.SecretLineAsideLine)
	require.NotContains(t, msgs[0], "secret", "the line is never echoed back")
	require.Len(t, events.DrainQueuedByTypeForTest(`InputDone`), 1, "the line is still marked done")

	require.True(t, runInputNoWorld(u.UserId, "look", events.CmdTyped|events.CmdFromClient),
		"the next line runs as a command")
}

// Plan 3c K31: a button press after the drop is never set aside, and it
// does not end the set-aside: the password half typed in the box is still
// there, so the next line typed by hand is still set aside, and the input
// stays masked until it arrives.
func TestProcessInput_AButtonPressAfterADroppedPasswordRunsAndKeepsTheSetAside(t *testing.T) {
	u := pressUser(t, 984322)
	p, ok := u.StartPrompt("password", "")
	require.True(t, ok)
	p.Ask("What is your current password?", []string{}).MaskInput()
	u.SyncTextMask()
	require.NoError(t, u.Character.CombatPhase.TransitionToEngaging(
		combatphase.EngagingData{Target: state.ActorRef{MobInstanceId: 7}}, state.TransitionReason{}))
	u.CheckMenuInterrupts()
	require.True(t, runInputNoWorld(u.UserId, "flee", events.CmdTyped|events.CmdFromClient|events.CmdButton),
		"the press runs")
	require.True(t, u.InputMasked(), "the input stays masked after a press")
	events.DrainQueuedMessagesForTest(u.UserId)

	require.False(t, runInputNoWorld(u.UserId, ".secret", events.CmdTyped|events.CmdFromClient),
		"the line typed by hand after a press is still set aside")
	msgs := events.DrainQueuedMessagesForTest(u.UserId)
	require.Len(t, msgs, 1, "one line, the set-aside")
	require.Contains(t, msgs[0], users.SecretLineAsideLine)
}
