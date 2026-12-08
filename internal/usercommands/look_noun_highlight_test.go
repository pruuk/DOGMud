package usercommands

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/pets"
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

// Room 4140's "Elgar's grave" is named with no "the", as the button's
// screen-reader text names it, in look's header and the room's line; a bare
// key still takes "the" (owner 2026-12-08, "yes"; rooms.NounWithThe), and so
// does a possessive common noun (owner 2026-12-08, "yes, drop that rule for
// the possessive"): "You look at the jeweler's bench:" (room 6466).
func TestLook_ANounIsNamedByTheButtonsTheRule(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	setLamp(t, user, room, 90, messaging.SightFull)
	old := room.Nouns
	room.Nouns = map[string]string{
		"Elgar's grave":   "Set apart near the eastern wall, a grave.",
		"loose stone":     "A stone.",
		"jeweler's bench": "A bench.",
	}
	t.Cleanup(func() { room.Nouns = old })
	watcher := users.GetByUserId(2)
	require.Equal(t, room.RoomId, watcher.Character.RoomId, "premise: the watcher stands in the room")

	events.DrainQueuedMessagesForTest(watcher.UserId)
	out := lookOutput(t, user, room, "Elgar's grave")
	heard := strings.Join(events.DrainQueuedMessagesForTest(watcher.UserId), "\n")
	require.Contains(t, out, `You look at <ansi fg="noun">Elgar's grave</ansi>:`)
	require.Contains(t, heard, `is examining <ansi fg="noun">Elgar's grave</ansi>.`)

	out = lookOutput(t, user, room, "loose stone")
	heard = strings.Join(events.DrainQueuedMessagesForTest(watcher.UserId), "\n")
	require.Contains(t, out, `You look at the <ansi fg="noun">loose stone</ansi>:`)
	require.Contains(t, heard, `is examining the <ansi fg="noun">loose stone</ansi>.`)

	out = lookOutput(t, user, room, "jeweler's bench")
	heard = strings.Join(events.DrainQueuedMessagesForTest(watcher.UserId), "\n")
	require.Contains(t, out, `You look at the <ansi fg="noun">jeweler's bench</ansi>:`)
	require.Contains(t, heard, `is examining the <ansi fg="noun">jeweler's bench</ansi>.`)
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

// A room noun named in full beats a pet matched by part of its name, and the
// pet's own name still reaches it (owner 2026-12-07, "Same rule as items").
// Both look commands read the pet only at their own pet step, after the room
// nouns, so this held before 3n Task 4 (a regression pin, Step 1a).
func TestLook_ANounNamedInFullBeatsAPetMatchedInPart(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	setLamp(t, user, room, 90, messaging.SightFull)
	oldPet := user.Character.Pet
	t.Cleanup(func() { user.Character.Pet = oldPet })
	user.Character.Pet = pets.Pet{Name: "Barnaby", Type: "dog", Capacity: 2}
	oldNouns := room.Nouns
	t.Cleanup(func() { room.Nouns = oldNouns })
	room.Nouns = map[string]string{"barn": "Something of the room alone."}

	out := lookOutput(t, user, room, "barn")
	require.Contains(t, out, "Something of the room alone.")
	require.Contains(t, out, `You look at the <ansi fg="noun">barn</ansi>:`)

	out = lookOutput(t, user, room, "barnaby")
	require.Contains(t, out, "You look at "+user.Character.Pet.DisplayName())
	require.NotContains(t, out, "Something of the room alone.")
}

// A room noun named in full beats a carried item matched by part of its
// name or by its short name; an item named by its full name still wins (3n:
// owner 2026-12-07, "Noun in full wins"; after BAR round 8, "Noun wins").
func TestLook_ANounNamedInFullBeatsAnItemNotNamedInFull(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	// SeedItemsForTest replaces the whole catalogue, so the seeded sword and
	// mail are carried over beside the shipped lantern's name and short name
	// (20097-hooded_lantern.yaml:2-3).
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		10001:  items.GetItemSpec(10001),
		20001:  items.GetItemSpec(20001),
		999951: {ItemId: 999951, Name: "Hooded Lantern", NameSimple: "lantern", Type: items.Light, Subtype: items.Wearable, Description: "A lantern."},
	}))
	for _, c := range []struct {
		itemId     int
		name, word string
	}{
		{20001, "Chain Mail", "mail"},         // a word of the name (no NameSimple)
		{10001, "Iron Sword", "sword"},        // the short name "Sword"
		{999951, "Hooded Lantern", "lantern"}, // the shipped lantern's short name
	} {
		user, room := getTestUserAndRoom(t)
		setLamp(t, user, room, 90, messaging.SightFull)
		carry(t, user, items.New(c.itemId))
		old := room.Nouns
		t.Cleanup(func() { room.Nouns = old })
		room.Nouns = map[string]string{c.word: "Something of the room alone."}
		require.Contains(t, lookOutput(t, user, room, c.word), "Something of the room alone.", c.name)
		out := lookOutput(t, user, room, c.name)
		require.Contains(t, strings.ToLower(out), strings.ToLower(c.name), c.name)
		require.NotContains(t, out, "Something of the room alone.", c.name)
	}
}

// A carried item named by its full name still wins over a room noun of the
// same name: `look iron sword` shows the sword, not the noun "iron sword".
func TestLook_AnItemNamedExactlyBeatsANounOfItsName(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	setLamp(t, user, room, 90, messaging.SightFull)
	carry(t, user, items.New(10001)) // the seeded Iron Sword
	old := room.Nouns
	t.Cleanup(func() { room.Nouns = old })
	room.Nouns = map[string]string{"iron sword": "A sword-shaped scorch on the wall."}

	out := lookOutput(t, user, room, "iron sword")
	require.Contains(t, out, `You look at the <ansi fg="item">`)
	require.NotContains(t, out, "A sword-shaped scorch on the wall.")
}

// Both spellings reach a noun with an apostrophe (owner 2026-12-08: "As long
// as both reach the name (both with and without the apostrophe)").
func TestLook_ANounWithAnApostropheIsReachedWithOrWithoutIt(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	setLamp(t, user, room, 90, messaging.SightFull)
	old := room.Nouns
	t.Cleanup(func() { room.Nouns = old })
	// The sibling "wheel" makes the test mean something: a matcher that loses
	// the whole name falls back to the word and reaches the cart wheel.
	room.Nouns = map[string]string{"the potter's wheel": "A wheel.", "wheel": "A cart wheel."}
	for _, typed := range []string{"potter's wheel", "potters wheel"} {
		require.Contains(t, lookOutput(t, user, room, typed), `You look at the <ansi fg="noun">potter's wheel</ansi>:`, typed)
	}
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
