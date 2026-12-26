package users

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/stretchr/testify/require"
)

func TestVitalPoolState_PrecisionAndReservation(t *testing.T) {
	// Boundary precision: 601/1000 is >60% (green 71), 600/1000 is gold 221,
	// 301/1000 is >30% (gold 221), 300/1000 is red 203.
	_, _, pct, color := vitalPoolState(601, 1000, 0)
	require.Greater(t, pct, 60.0)
	require.Equal(t, "71", color)

	_, _, pct, color = vitalPoolState(600, 1000, 0)
	require.Equal(t, 60.0, pct)
	require.Equal(t, "221", color)

	_, _, pct, color = vitalPoolState(301, 1000, 0)
	require.Greater(t, pct, 30.0)
	require.Equal(t, "221", color)

	_, _, pct, color = vitalPoolState(300, 1000, 0)
	require.Equal(t, 30.0, pct)
	require.Equal(t, "203", color)

	// Reservation reduces effectiveMax: 50 of (100 - 50) is 100% green.
	effMax, clamped, pct, color := vitalPoolState(50, 100, 50)
	require.Equal(t, 50, effMax)
	require.Equal(t, 50, clamped)
	require.Equal(t, 100.0, pct)
	require.Equal(t, "71", color)
}

func TestRenderVitalPip_ShapesColorsReservedAndAscii(t *testing.T) {
	cases := []struct {
		name      string
		cur       int
		maxVal    int
		res       int
		wantGlyph string
		wantColor string
		wantAscii string
	}{
		{"full", 100, 100, 0, `●`, "71", "o"},
		{"75pct", 75, 100, 0, `●`, "71", "o"},
		{"65pct_green_three_quarter", 65, 100, 0, `◕`, "71", "O"},
		{"50pct_gold_three_quarter", 50, 100, 0, `◕`, "221", "O"},
		{"35pct_gold_half", 35, 100, 0, `◐`, "221", "/"},
		{"25pct_red_half", 25, 100, 0, `◐`, "203", "/"},
		{"10pct_red_quarter", 10, 100, 0, `◔`, "203", "."},
	}

	seenAscii := map[string]bool{}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := renderVitalPip(tc.cur, tc.maxVal, tc.res)
			require.Contains(t, got, `fg="`+tc.wantColor+`"`)
			vis := promptVisible(got)
			require.Equal(t, tc.wantGlyph, vis)
			require.Equal(t, 1, util.VisibleWidth(vis))

			ascii := util.ConvertToAscii(vis)
			require.Equal(t, tc.wantAscii, ascii)
			require.Equal(t, 1, len(ascii), "ASCII pip must stay 1 column")
			require.NotEqual(t, ":", ascii, "ASCII pip must not collide with reserved marker ':'")
			seenAscii[ascii] = true
		})
	}
	require.Len(t, seenAscii, 4, "4 pip tiers must downgrade to 4 distinct ASCII glyphs")

	// Reserved pool appends a 1-col dim ':' marker.
	withRes := renderVitalPip(80, 100, 20)
	require.Contains(t, withRes, `<ansi fg="black-bold">:</ansi>`)
	visRes := promptVisible(withRes)
	require.Equal(t, `●:`, visRes)
	require.Equal(t, "o:", util.ConvertToAscii(visRes))
}

func TestCommandPromptBody_PipsFitSingleLineOnPhone(t *testing.T) {
	defer SetPromptSightCheck(nil)
	yamlPrompt, fight := shippedTextFormats(t)

	// Default prompt fits 1 line at both 38 (Galaxy S21) and 30 (minimum).
	u := NewTestUser(7191, "pipphone", "Pipphona", 0)
	u.SetConfigOption(`prompt-compiled`, util.ConvertColorShortTags(yamlPrompt))
	for _, w := range []int{38, 30} {
		u.LineWidth = w
		got := u.CommandPromptBody()
		require.NotContains(t, got, "\n", "default pip prompt must fit 1 line at %d cols: %q", w, promptVisible(got))
		require.LessOrEqual(t, util.VisibleWidth(promptVisible(got)), w)
		require.Contains(t, promptVisible(got), `●`)
	}

	// Solo fight prompt fits 1 line at 38 cols.
	fx := newTankFixture(t)
	fx.player.SetConfigOption(`fprompt-compiled`, util.ConvertColorShortTags(fight))
	fx.mob.Character.SetAggro(fx.player.UserId, 0, characters.DefaultAttack)
	fx.player.LineWidth = 38
	solo := fx.player.CommandPromptBody()
	require.NotContains(t, solo, "\n", "solo fight pip prompt must fit 1 line at 38 cols: %q", promptVisible(solo))
	require.LessOrEqual(t, util.VisibleWidth(promptVisible(solo)), 38)

	// Tanked fight prompt drops verbose Thp: prefix and stays <= 2 lines at 38 cols.
	fx.mob.Character.SetAggro(fx.tank.UserId, 0, characters.DefaultAttack)
	tanked := fx.player.CommandPromptBody()
	visTanked := promptVisible(tanked)
	require.NotContains(t, visTanked, `Thp:`)
	require.LessOrEqual(t, len(strings.Split(visTanked, "\n")), 2, "tanked fight prompt should fit <= 2 lines at 38 cols: %q", visTanked)
}
