package messaging

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSelectTouchVariant_BasicAndNestedAnsi(t *testing.T) {
	in := `Need a quest? <touch>Tap Interact > Talk</touch><typed>Type <ansi fg="command">talk <name></ansi></typed> to speak with them.`
	require.Equal(t, `Need a quest? Tap Interact > Talk to speak with them.`, SelectTouchVariant(in, true))
	require.Equal(t, `Need a quest? Type <ansi fg="command">talk <name></ansi> to speak with them.`, SelectTouchVariant(in, false))

	multi := `<touch>Tap Hint</touch><typed>Type hint</typed> or <touch>open Quests</touch><typed>type quests</typed>.`
	require.Equal(t, `Tap Hint or open Quests.`, SelectTouchVariant(multi, true))
	require.Equal(t, `Type hint or type quests.`, SelectTouchVariant(multi, false))

	// Idempotent: second pass is identical.
	once := SelectTouchVariant(multi, true)
	require.Equal(t, once, SelectTouchVariant(once, true))
	require.Equal(t, once, SelectTouchVariant(once, false))
}

func TestSelectTouchVariant_FastPathZeroAllocs(t *testing.T) {
	plain := `You see a weathered stone arch with <ansi fg="command">north</ansi> beyond it.`
	allocs := testing.AllocsPerRun(100, func() {
		_ = SelectTouchVariant(plain, true)
		_ = SelectTouchVariant(plain, false)
	})
	require.Zero(t, allocs, "plain text without touch/typed tags must allocate nothing")
}

func TestValidateTouchVariantTags(t *testing.T) {
	require.NoError(t, ValidateTouchVariantTags(`plain text`))
	require.NoError(t, ValidateTouchVariantTags(`<touch>Tap</touch><typed>Type <ansi fg="command">look</ansi></typed>`))

	bad := []struct {
		name string
		in   string
	}{
		{"unclosed touch", `a <touch>b`},
		{"unclosed typed", `a <typed>b`},
		{"orphan touch close", `a </touch>b`},
		{"orphan typed close", `a </typed>b`},
		{"mismatched touch-typed", `<touch>a</typed>`},
		{"mismatched typed-touch", `<typed>a</touch>`},
		{"nested touch", `<touch>a<touch>b</touch></touch>`},
		{"nested typed in touch", `<touch>a<typed>b</typed>c</touch>`},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			require.Error(t, ValidateTouchVariantTags(tc.in))
		})
	}
}

func TestSelectTouchVariant_MalformedRuntimeSemantics(t *testing.T) {
	cases := []struct {
		name      string
		in        string
		wantTouch string
		wantTyped string
	}{
		{"unclosed touch", `pre <touch>abc`, `pre abc`, `pre `},
		{"unclosed typed", `pre <typed>abc`, `pre `, `pre abc`},
		{"orphan touch close", `foo</touch>bar`, `foobar`, `foobar`},
		{"orphan typed close", `foo</typed>bar`, `foobar`, `foobar`},
		{"nested typed inside touch", `<touch>a<typed>b</typed>c</touch>`, `abc`, ``},
		{"nested touch inside typed", `<typed>a<touch>b</touch>c</typed>`, ``, `abc`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotT := SelectTouchVariant(tc.in, true)
			gotD := SelectTouchVariant(tc.in, false)
			require.Equal(t, tc.wantTouch, gotT)
			require.Equal(t, tc.wantTyped, gotD)
			require.False(t, hasTouchCopyTag(gotT), "must never leak raw tags in touch mode")
			require.False(t, hasTouchCopyTag(gotD), "must never leak raw tags in typed mode")
		})
	}
}

func TestRenderForRecipient_PlayerChatTrustBoundary(t *testing.T) {
	spoof := `Hello <touch>spoofed</touch><typed>desktop</typed>!`
	chatCats := []Category{CategorySpeech, CategoryWhisper, CategoryShout, CategoryEmote, CategoryBroadcast}
	for _, cat := range chatCats {
		gotTouch := RenderForRecipient(RenderInput{Category: cat, Text: spoof, Channel: ChannelAudio, LineWidth: 80, TouchDeck: true})
		gotTyped := RenderForRecipient(RenderInput{Category: cat, Text: spoof, Channel: ChannelAudio, LineWidth: 80, TouchDeck: false})
		require.Contains(t, gotTouch, `<touch>spoofed</touch><typed>desktop</typed>`, "chat category %v must not parse touch tags", cat)
		require.Contains(t, gotTyped, `<touch>spoofed</touch><typed>desktop</typed>`, "chat category %v must not parse typed tags", cat)
	}

	// Non-chat system/tip categories DO resolve touch tags and wrap the chosen variant.
	tip := `<touch>Tap Hint.</touch><typed>Type the very long desktop command that would otherwise wrap across multiple lines at width 40.</typed>`
	gotTipTouch := RenderForRecipient(RenderInput{Category: CategoryTip, Text: tip, Channel: ChannelAudio, LineWidth: 40, TouchDeck: true})
	require.Contains(t, gotTipTouch, `Tap Hint.`)
	require.NotContains(t, gotTipTouch, `desktop command`)
	require.NotContains(t, gotTipTouch, "\n", "short touch variant must not wrap")

	gotTipTyped := RenderForRecipient(RenderInput{Category: CategoryTip, Text: tip, Channel: ChannelAudio, LineWidth: 40, TouchDeck: false})
	require.Contains(t, gotTipTyped, `desktop command`)
	require.NotContains(t, gotTipTyped, `Tap Hint`)
	require.Contains(t, gotTipTyped, "\n", "long typed variant wraps at 40")

	// Server-authored NPC speech sets TrustTouchTags=true so <touch>/<typed>
	// resolves on CategorySpeech without opening player chat to spoofing.
	npcLine := `Dewey says, "<touch>Tap Interact > Look</touch><typed>Type <ansi fg="command">look</ansi></typed> in any room."`
	gotNpcTouch := RenderForRecipient(RenderInput{Category: CategorySpeech, Text: npcLine, Channel: ChannelAudio, LineWidth: 80, TouchDeck: true, TrustTouchTags: true})
	require.Contains(t, gotNpcTouch, `Tap Interact > Look in any room.`)
	require.NotContains(t, gotNpcTouch, `<touch>`)
	require.NotContains(t, gotNpcTouch, `<typed>`)

	gotNpcTyped := RenderForRecipient(RenderInput{Category: CategorySpeech, Text: npcLine, Channel: ChannelAudio, LineWidth: 80, TouchDeck: false, TrustTouchTags: true})
	require.Contains(t, gotNpcTyped, `Type <ansi fg="command">look</ansi> in any room.`)
	require.NotContains(t, gotNpcTyped, `<touch>`)
	require.NotContains(t, gotNpcTyped, `<typed>`)
}
