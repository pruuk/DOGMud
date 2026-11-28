package main

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/stretchr/testify/require"
)

// Touch arc spec 3, P1 (decision A11 of plan 3a-1): processInput needs a
// running world, so its wiring is held by its source. A line a stay press
// sent (events.CmdButtonStay) queues events.ButtonLineDone once it has run,
// so its level is rebuilt from what the command left. It is deferred before
// any return (a press dropped under a prompt still answers) and after the
// done marker's defer.
func TestProcessInput_QueuesButtonLineDoneAfterAPress(t *testing.T) {
	src, err := os.ReadFile("world.go")
	require.NoError(t, err)
	s := string(src)
	press := regexp.MustCompile(`if flags\.Has\(events\.CmdButtonStay\) \{\s+(//[^\n]*\n\s*)*defer events\.AddToQueue\(events\.ButtonLineDone\{UserId: userId\}\)\s+\}`)
	loc := press.FindStringIndex(s)
	require.NotNil(t, loc, "processInput defers ButtonLineDone for a press")
	done := strings.Index(s, "defer queueInputDone(userId, seq)")
	require.Greater(t, done, 0)
	require.Greater(t, loc[0], done, "after the done marker's defer")
	pager := strings.Index(s, "user.RoutePagerInput(inputText)")
	require.Less(t, loc[0], pager, "before the first return")
}

// Review (#779, P1): only a stay press's line (events.CmdButtonStay) queues
// ButtonLineDone. A movement or role press's line queues none, so it cannot
// spend a stay refresh noted for an item pressed after it. A prompt is open
// so the line is dropped before it runs as a command, as the defer fires on
// every return.
func TestProcessInput_OnlyAStayPressQueuesButtonLineDone(t *testing.T) {
	for name, tc := range map[string]struct {
		flags events.EventFlag
		want  int
	}{
		"a plain press": {events.CmdTyped | events.CmdButton, 0},
		"a stay press":  {events.CmdTyped | events.CmdButton | events.CmdButtonStay, 1},
	} {
		t.Run(name, func(t *testing.T) {
			u := pressUser(t, 984315)
			p, ok := u.StartPrompt("mail", "Bob")
			require.True(t, ok)
			p.Ask("Subject?", nil)
			require.False(t, runInputNoWorld(u.UserId, "north", tc.flags), "premise: dropped under the prompt")
			require.Len(t, events.DrainQueuedByTypeForTest(`ButtonLineDone`), tc.want)
		})
	}
}
