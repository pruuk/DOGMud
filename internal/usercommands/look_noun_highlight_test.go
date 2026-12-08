package usercommands

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/stretchr/testify/require"
)

// File: look_noun_highlight_test.go
//
// Touch slice 3n Task 3: a noun's text, an item's text and the room's lines
// about a look light nouns through the one finder, and name a noun key once
// with its article ("the the" goes).

func lookOutput(t *testing.T, user *users.UserRecord, room *rooms.Room, rest string) string {
	t.Helper()
	events.DrainQueuedMessagesForTest(user.UserId)
	handled, err := Look(rest, user, room, 0)
	require.True(t, handled)
	require.NoError(t, err)
	return strings.Join(events.DrainQueuedMessagesForTest(user.UserId), "\n")
}

// marketCrossRoom gives the seeded room a market cross whose text names the
// well trough with a hyphen, lit so look is not refused.
func marketCrossRoom(t *testing.T) (*users.UserRecord, *rooms.Room) {
	t.Helper()
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	setLamp(t, user, room, 90, messaging.SightFull)
	old := room.Nouns
	room.Nouns = map[string]string{"the market cross": "Water runs from the well-trough at its foot.", "the well trough": "A trough."}
	t.Cleanup(func() { room.Nouns = old })
	return user, room
}

// Looking at a room noun lights the room's other nouns in its text by the
// finder's rules, and names the noun once with its article (3n).
func TestLook_ANounsTextLightsOtherNounsAndNamesItOnce(t *testing.T) {
	user, room := marketCrossRoom(t)
	out := lookOutput(t, user, room, "the market cross")
	require.Contains(t, out, `<ansi fg="noun">well-trough</ansi>`)
	require.Contains(t, out, `You look at the <ansi fg="noun">market cross</ansi>:`)
	require.NotContains(t, out, `the the`)
}

// A looker who is hidden reads the noun's text lit as well: the light no
// longer sits inside the "if !isSneaking" block (3n).
func TestLook_ASneakingLookerSeesTheNounsLit(t *testing.T) {
	user, room := marketCrossRoom(t)
	oldAw := user.Character.Awareness
	t.Cleanup(func() { user.Character.Awareness = oldAw })
	hideForAmbushTest(t, user.Character)
	out := lookOutput(t, user, room, "market cross")
	require.Contains(t, out, `<ansi fg="noun">well-trough</ansi>`)
}

// The room hears "is examining the market cross." with one article, though
// the noun key carries its own "the".
func TestLook_TheRoomHearsOneArticle(t *testing.T) {
	user, room := marketCrossRoom(t)
	watcher := users.GetByUserId(2)
	require.Equal(t, room.RoomId, watcher.Character.RoomId, "premise: the watcher stands in the room")
	events.DrainQueuedMessagesForTest(watcher.UserId)
	lookOutput(t, user, room, "market cross")
	heard := strings.Join(events.DrainQueuedMessagesForTest(watcher.UserId), "\n")
	require.Contains(t, heard, `is examining the <ansi fg="noun">market cross</ansi>.`)
	require.NotContains(t, heard, `the the`)
}

// An item's text lights its nouns only where the text is the key as
// written, case ignored: Character.FindItemNoun matches the typed word
// exactly, so "hoods" is not lit for the noun "hood".
func TestLook_AnItemsTextLightsItsNounsAsWritten(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	setLamp(t, user, room, 90, messaging.SightFull)
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		999951: {ItemId: 999951, Name: "test cowled lamp", Type: items.Light, Subtype: items.Wearable,
			Description: "Hood up, the lamp is dark.", Nouns: map[string]string{"hood": "A hood."}},
		999952: {ItemId: 999952, Name: "test hoodstand", Type: items.Light, Subtype: items.Wearable,
			Description: "A stand for hoods.", Nouns: map[string]string{"hood": "A hood."}},
	}))
	origLight := user.Character.Equipment.Light
	t.Cleanup(func() { user.Character.Equipment.Light = origLight })

	user.Character.Equipment.Light = items.New(999951)
	out := lookOutput(t, user, room, "cowled lamp")
	require.Contains(t, out, `<ansi fg="noun">Hood</ansi> up`)

	user.Character.Equipment.Light = items.New(999952)
	out = lookOutput(t, user, room, "hoodstand")
	require.Contains(t, out, "A stand for hoods.")
	require.NotContains(t, out, `fg="noun">hood`)
}

// A lit noun followed by a contraction stays whole at a fold: the noun's
// text wraps with util.SplitString, which broke "cross</ansi>'s" into
// "cross'" and "s" (Task 2 review); HoldNounContractions holds it together.
func TestLook_ALitNounKeepsItsContractionAtAFold(t *testing.T) {
	user, room := marketCrossRoom(t)
	oldWidth := user.LineWidth
	t.Cleanup(func() { user.LineWidth = oldWidth })
	user.LineWidth = 40
	// "at the well'" ends exactly at the fold, as in Task 2's room test.
	const head = "at the well'"
	text := strings.Repeat("x ", (40-len(head))/2) + head + "s rim is green."
	room.Nouns = map[string]string{"the market cross": text, "the well": "A well."}
	out := lookOutput(t, user, room, "market cross")
	require.Contains(t, out, `<ansi fg="noun">well</ansi>'s`)
	plain := craftHidingTagPattern.ReplaceAllString(out, "")
	require.Contains(t, plain, strings.Join(util.SplitString(text, 40), "\r\n"),
		"the lit text must wrap as the unlit text does: %q", out)
	require.NotContains(t, plain, "\r\ns rim", "a contraction split at the fold: %q", out)
}

// An item's text wraps the same way: a lit item noun before 's stays whole.
func TestLook_AnItemsLitNounKeepsItsContractionAtAFold(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	setLamp(t, user, room, 90, messaging.SightFull)
	oldWidth := user.LineWidth
	t.Cleanup(func() { user.LineWidth = oldWidth })
	user.LineWidth = 40
	const head = "at the hood'"
	text := strings.Repeat("x ", (40-len(head))/2) + head + "s clasp is bent."
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		999953: {ItemId: 999953, Name: "test cowled lamp", Type: items.Light, Subtype: items.Wearable,
			Description: text, Nouns: map[string]string{"hood": "A hood."}},
	}))
	origLight := user.Character.Equipment.Light
	t.Cleanup(func() { user.Character.Equipment.Light = origLight })
	user.Character.Equipment.Light = items.New(999953)

	out := lookOutput(t, user, room, "cowled lamp")
	require.Contains(t, out, `<ansi fg="noun">hood</ansi>'s`)
	require.NotContains(t, craftHidingTagPattern.ReplaceAllString(out, ""), "\r\ns clasp", "a contraction split at the fold: %q", out)
}
