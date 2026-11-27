package main

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Touch arc spec 3, P1 (decision A11 of plan 3a-1): processInput needs a
// running world, so its wiring is held by its source. A line a touch button
// sent queues events.ButtonLineDone once it has run, so a level that stays
// open is rebuilt from what the command left. It is deferred before any
// return (a press dropped under a prompt still answers) and after the done
// marker's defer.
func TestProcessInput_QueuesButtonLineDoneAfterAPress(t *testing.T) {
	src, err := os.ReadFile("world.go")
	require.NoError(t, err)
	s := string(src)
	press := regexp.MustCompile(`if flags\.Has\(events\.CmdButton\) \{\s+(//[^\n]*\n\s*)*defer events\.AddToQueue\(events\.ButtonLineDone\{UserId: userId\}\)\s+\}`)
	loc := press.FindStringIndex(s)
	require.NotNil(t, loc, "processInput defers ButtonLineDone for a press")
	done := strings.Index(s, "defer queueInputDone(userId, seq)")
	require.Greater(t, done, 0)
	require.Greater(t, loc[0], done, "after the done marker's defer")
	pager := strings.Index(s, "user.RoutePagerInput(inputText)")
	require.Less(t, loc[0], pager, "before the first return")
}
