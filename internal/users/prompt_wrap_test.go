package users

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/pager"
	"github.com/GoMudEngine/GoMud/internal/term"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/stretchr/testify/require"
)

// requireWrappedBetweenWords checks that prompt (a CommandPromptBody) shows
// as more than one line, none wider than width, and that every word of
// unwrapped (the same prompt drawn on one line) is kept whole: the breaks
// fall only between words.
func requireWrappedBetweenWords(t *testing.T, prompt, unwrapped string, width int) {
	t.Helper()
	shown := promptVisible(prompt)
	t.Logf("at %d columns: %q", width, shown)
	lines := strings.Split(shown, "\n")
	require.Greater(t, len(lines), 1, "at %d columns the prompt wraps: %q", width, shown)
	for _, line := range lines {
		require.LessOrEqual(t, util.VisibleWidth(line), width, "line %q of %q", line, shown)
	}
	require.Equal(t, strings.Fields(promptVisible(unwrapped)), strings.Fields(shown),
		"a word was broken: %q", shown)
}

// The shipped default prompt fits 80 columns unchanged. At 30 a screen reader
// account shows words that break between words, while a sighted narrow screen
// switches to single-glyph pips that fit on one line (#782).
func TestCommandPromptBody_WrapsTheDefaultPromptBetweenWords(t *testing.T) {
	yamlPrompt, _ := shippedTextFormats(t)
	tmpl := util.ConvertColorShortTags(yamlPrompt)
	u := NewTestUser(7111, "phone", "Phonia", 0)
	u.SetConfigOption(`prompt-compiled`, tmpl)

	wide := u.CommandPromptBody()
	require.NotContains(t, wide, "\n", "at 80 columns the default prompt fits one line")
	require.Equal(t, u.ProcessPromptString(tmpl), wide,
		"a prompt that fits is unchanged byte for byte")

	u.LineWidth = 30
	require.Equal(t, 30, u.WrapWidth())
	require.NotContains(t, u.CommandPromptBody(), "\n", "at 30 columns the pip prompt fits on one line")

	u.ScreenReader = true
	requireWrappedBetweenWords(t, u.CommandPromptBody(), wordForm(u, tmpl), 30)
}

// The shipped fight prompt, with a tank, at 38 columns (Malia's S21): the
// pip form, broken between words when a tank block makes it wider than 38.
func TestCommandPromptBody_WrapsTheFightPromptBetweenWords(t *testing.T) {
	defer SetPromptSightCheck(nil)
	_, fight := shippedTextFormats(t)
	tmpl := util.ConvertColorShortTags(fight)
	fx := newTankFixture(t)
	fx.player.SetConfigOption(`fprompt-compiled`, tmpl)
	require.True(t, fx.player.Character.IsInCombat())

	unwrapped := fx.player.processPromptString(tmpl, promptVitalPips)
	require.Contains(t, promptVisible(unwrapped), "T:Tanker", "the fixture's tank block shows")

	fx.player.LineWidth = 38
	requireWrappedBetweenWords(t, fx.player.CommandPromptBody(), unwrapped, 38)
}

// PromptCols measures the last line of a wrapped prompt: the lines above it
// are counted by the connection from the line breaks it writes.
func TestPromptCols_MeasuresTheLastLine(t *testing.T) {
	require.Equal(t, 6, PromptCols(`<ansi fg="red">HP:100</ansi>`))
	require.Equal(t, 7, PromptCols("Page 1 of 3: Enter Next,\n<ansi fg=\"red\">q Stop </ansi>"))
	require.Equal(t, 2, PromptCols("first line\r\nab"+term.TelnetGoAhead.String()))
}

// The pager's stop line at 20 columns breaks between words, and keeps its
// trailing space on its last line so the cursor sits after it.
func TestCommandPromptBody_WrapsTheStopLineBetweenWords(t *testing.T) {
	u := pagerUser(t, 10)
	for _, l := range numbered(25) {
		u.HoldReply(l, nil, false)
	}
	u.EndReply()
	require.True(t, u.PagesWaiting())

	u.LineWidth = 20
	prompt := u.CommandPromptBody()
	requireWrappedBetweenWords(t, prompt, pager.StopLine(1, 3, ""), 20)
	require.True(t, strings.HasSuffix(prompt, "Stop "), "the cursor stays after the stop line: %q", prompt)
}

// A connection on the AI port (AI players and the playtest harness) has no
// screen: its prompt stays on one line, as it was before prompts wrapped, so
// an agent reading HP from the prompt line still finds the whole of it.
func TestCommandPromptBody_AnAIPortConnectionIsNotWrapped(t *testing.T) {
	const connId = 18843
	connections.RegisterTestConnection(connId)
	t.Cleanup(func() { connections.UnregisterTestConnection(connId) })
	connections.Get(connId).SetConnType(connections.ConnAI)

	u := NewTestUser(7302, "agent2", "Agentia", connId)
	u.LineWidth = 20
	u.pager.pages = [][]string{{"a"}, {"b"}, {"c"}}
	u.pager.next = 1
	require.NotContains(t, u.CommandPromptBody(), "\n")

	// The same prompt on a human connection wraps, so the test can fail.
	connections.Get(connId).SetConnType(connections.ConnHuman)
	require.Contains(t, u.CommandPromptBody(), "\n")
}

// A client that asked for the telnet go-ahead (a MUD client such as Mudlet)
// finds the prompt by that signal and wraps the line itself; its triggers
// and gauges read the prompt as one line. So its prompt is left whole, as
// before prompts wrapped (owner, 2026-11-21).
func TestCommandPromptBody_AGoAheadClientIsNotWrapped(t *testing.T) {
	const connId = 18844
	connections.RegisterTestConnection(connId)
	t.Cleanup(func() { connections.UnregisterTestConnection(connId) })
	connections.UpdateClientSettings(connId, func(cs *connections.ClientSettings) { cs.SendTelnetGoAhead = true })

	u := NewTestUser(7303, "mudlet", "Mudletta", connId)
	u.LineWidth = 20
	u.pager.pages = [][]string{{"a"}, {"b"}, {"c"}}
	u.pager.next = 1
	body := u.CommandPromptBody()
	require.NotContains(t, body, "\n")
	require.True(t, strings.HasSuffix(body, term.TelnetGoAhead.String()), "the go-ahead still ends the prompt")

	// The same prompt without the go-ahead wraps, so the test can fail.
	connections.UpdateClientSettings(connId, func(cs *connections.ClientSettings) { cs.SendTelnetGoAhead = false })
	require.Contains(t, u.CommandPromptBody(), "\n")
}

// Text written over the prompt erases every row of it, an open question
// included, so the question the redraw last drew is forgotten: the redraw
// that follows draws it again instead of skipping it as unchanged (review of
// the prompt wrap, 2026-11-21: a chat line left a deletecharacter question
// erased and never redrawn).
func TestSendReplacingPrompt_ForgetsTheDrawnQuestion(t *testing.T) {
	u := NewTestUser(7301, "asker", "Asker", 0)
	u.SetTempData(PromptDrawnTempKey, "a question body")
	u.SendReplacingPrompt([]byte("A line.\n"))
	require.Nil(t, u.GetTempData(PromptDrawnTempKey))
}
