package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// nounRoom gives the test room the Market Square's nouns and one hidden
// noun, restored when t ends, and the user no finds, theirs put back when t
// ends.
func nounRoom(t *testing.T) (*users.UserRecord, *rooms.Room) {
	t.Helper()
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	setNouns(t, room)
	keepDiscoveries(t, user.Character)
	return user, room
}

// setNouns sets the Market Square's nouns, a hidden noun and one label on
// room, restored when t ends (the "a room of nouns" scene uses it too).
func setNouns(t *testing.T, room *rooms.Room) {
	t.Helper()
	desc, nouns, hidden, labels := room.Description, room.Nouns, room.HiddenNouns, room.NounLabels
	room.Description = "Stalls ring the old market cross, and a low well-trough catches water."
	room.Nouns = map[string]string{"the market cross": "A cross.", "the stalls": "Stalls.", "the well trough": "A trough.", "the feuding farmers": "Two farmers."}
	room.HiddenNouns = map[string]rooms.HiddenNoun{"loose stone": {Description: "A stone.", HiddenDescription: "You find a loose stone."}}
	room.NounLabels = map[string]string{"the feuding farmers": "farm- ers"}
	t.Cleanup(func() { room.Description, room.Nouns, room.HiddenNouns, room.NounLabels = desc, nouns, hidden, labels })
}

// keepDiscoveries clears c's finds and puts them back when t ends, so a
// test's AddDiscovery leaves the shared seeded user as it found it.
func keepDiscoveries(t *testing.T, c *characters.Character) {
	t.Helper()
	was := c.Discoveries
	c.Discoveries = nil
	t.Cleanup(func() { c.Discoveries = was })
}

func lookItems(t *testing.T, user *users.UserRecord, room *rooms.Room) []buttons.Item {
	t.Helper()
	lf, ok := interactProvider{}.Level(interactCtx(user, room), buttons.Descriptor{Slot: buttons.RoleInteract, Path: []string{`look`}})
	require.True(t, ok, "Look's level applies")
	return lf.Items
}

// lookLists reports whether Look's level lists line.
func lookLists(t *testing.T, user *users.UserRecord, room *rooms.Room, line string) bool {
	t.Helper()
	for _, it := range lookItems(t, user, room) {
		if it.Line == line {
			return true
		}
	}
	return false
}

func TestNouns_LookListsThemInReadingOrderAfterThePeople(t *testing.T) {
	user, room := nounRoom(t)
	var lines []string
	items := lookItems(t, user, room)
	require.Equal(t, lookAroundStep, items[0].Key, "Look around comes first (D8)")
	for _, it := range items[1:] {
		lines = append(lines, it.Line)
	}
	want := []string{"look @2", "look #100", "look the stalls", "look the market cross", "look the well trough", "look the feuding farmers"}
	require.Equal(t, want, lines)
}

func TestNouns_LabelsAriasAndKeys(t *testing.T) {
	user, room := nounRoom(t)
	got := map[string]buttons.Item{}
	for _, it := range lookItems(t, user, room) {
		got[it.Line] = it
	}
	farmers, cross := got["look the feuding farmers"], got["look the market cross"]
	require.Equal(t, "Farm- ers", farmers.Label)
	require.Equal(t, "Farm-\ners", buttons.ShortLabel(farmers.Label, buttons.NarrowestCellChars))
	require.Equal(t, "Look at the feuding farmers", farmers.Aria)
	require.Equal(t, "noun:the feuding farmers", farmers.Key)
	require.Equal(t, "Market cross", cross.Label)
	require.Equal(t, "Market\ncross", buttons.ShortLabel(cross.Label, buttons.NarrowestCellChars))
	require.Equal(t, "Look at the market cross", cross.Aria)
}

// Owner 2026-12-08, "seems good": "the" before a bare key, never before a
// key with its own article or a capitalised key. A possessive common noun
// takes "the" (owner 2026-12-08, "yes, drop that rule for the possessive";
// Task 5b). The aria names a noun by rooms.NounWithThe, the one "the" rule
// look's and search's lines use (owner 2026-12-08, "yes"; Task 3b).
func TestNouns_AriaAddsTheOnlyToABareKey(t *testing.T) {
	for key, want := range map[string]string{
		"loose stone":      "the loose stone",
		"a cache":          "a cache",
		"Elgar's grave":    "Elgar's grave",
		"the market cross": "the market cross",
		"Blooming":         "Blooming",
		"cooper's yard":    "the cooper's yard",
	} {
		require.Equal(t, want, rooms.NounWithThe(key), key)
	}
	user, room := nounRoom(t)
	user.Character.AddDiscovery(room.RoomId, "loose stone")
	for _, it := range lookItems(t, user, room) {
		if it.Line == "look loose stone" {
			require.Equal(t, "Look at the loose stone", it.Aria)
			return
		}
	}
	t.Fatal("the found hidden noun is not listed")
}

func TestNouns_AHiddenNounJoinsOnceFound(t *testing.T) {
	user, room := nounRoom(t)
	require.False(t, lookLists(t, user, room, "look loose stone"), "listed before it is found")
	user.Character.AddDiscovery(room.RoomId, "loose stone")
	require.True(t, lookLists(t, user, room, "look loose stone"), "listed once found")
}

// Look refuses a blind player, so no noun is listed and, with no figure
// seen either, Look's level is Look around alone (D8). The control: the same
// player sighted is offered the nouns.
func TestNouns_NoneWhenBlind(t *testing.T) {
	user, room := nounRoom(t)
	require.True(t, lookLists(t, user, room, "look the stalls"), "premise: a sighted player is offered the nouns")
	blindForSpeechTest(t, user) // speech_sight_wrapper_test.go:50, same package
	items := lookItems(t, user, room)
	require.Len(t, items, 1, "a blind player is offered Look around alone")
	require.Equal(t, lookAroundStep, items[0].Key)
}

// Look refuses in pitch dark. The control: the same room at the lamp's
// shapes still lists the nouns (look names nouns whenever it is not dark).
func TestNouns_NoneInPitchDark(t *testing.T) {
	user, room := nounRoom(t)
	setLamp(t, user, room, 30, messaging.SightShapes)
	require.True(t, lookLists(t, user, room, "look the stalls"), "premise: a dim room lists the nouns")
	setLamp(t, user, room, 0, messaging.SightNone)
	items := lookItems(t, user, room)
	require.Len(t, items, 1, "in pitch dark only Look around is offered")
	require.Equal(t, lookAroundStep, items[0].Key)
}

func TestNouns_ANounPressIsStaleOnceTheNounIsGone(t *testing.T) {
	user, room := nounRoom(t)
	var stall buttons.Item
	for _, it := range lookItems(t, user, room) {
		if it.Line == "look the stalls" {
			stall = it
		}
	}
	require.NotNil(t, stall.Holds)
	ctx := interactCtx(user, room)
	require.True(t, stall.Holds(ctx))
	delete(room.Nouns, "the stalls")
	require.False(t, stall.Holds(ctx))
}

// A found hidden noun's press is stale once the find is gone (another
// character's record, or the hidden noun removed).
func TestNouns_AHiddenNounPressIsStaleOnceTheFindIsGone(t *testing.T) {
	user, room := nounRoom(t)
	user.Character.AddDiscovery(room.RoomId, "loose stone")
	var stone buttons.Item
	for _, it := range lookItems(t, user, room) {
		if it.Line == "look loose stone" {
			stone = it
		}
	}
	require.NotNil(t, stone.Holds)
	ctx := interactCtx(user, room)
	require.True(t, stone.Holds(ctx))
	user.Character.Discoveries = nil
	require.False(t, stone.Holds(ctx))
}

// A noun whose line would reach a listed container is left out: the
// container's own button looks at it (owner 2026-12-07, "Leave the noun
// out"). The control: with no container the noun is listed.
func TestNouns_ANounNamedLikeAContainerIsLeftOut(t *testing.T) {
	user, room := nounRoom(t)
	containers := room.Containers
	t.Cleanup(func() { room.Containers = containers })
	room.Nouns["the lockbox"] = "A lockbox."
	room.Containers = map[string]rooms.Container{}
	require.True(t, lookLists(t, user, room, "look the lockbox"), "premise: with no container the noun is listed")
	room.Containers = map[string]rooms.Container{"lockbox": {}}
	require.True(t, lookLists(t, user, room, "look lockbox"), "premise: the container is listed")
	require.False(t, lookLists(t, user, room, "look the lockbox"), "the noun is left out beside the container")
}

// The same rule holds for a found hidden noun: one keyed like a listed
// container is left out, so Look's level lists "look lockbox" once (the
// container's), not twice.
func TestNouns_AFoundHiddenNounNamedLikeAContainerIsLeftOut(t *testing.T) {
	user, room := nounRoom(t)
	containers, hidden := room.Containers, room.HiddenNouns
	t.Cleanup(func() { room.Containers, room.HiddenNouns = containers, hidden })
	room.Containers = map[string]rooms.Container{"lockbox": {}}
	room.HiddenNouns = map[string]rooms.HiddenNoun{"lockbox": {Description: "A lockbox.", HiddenDescription: "You find a lockbox."}}
	user.Character.AddDiscovery(room.RoomId, "lockbox")
	require.True(t, room.HiddenNounKnownTo(user.Character, "lockbox"), "premise: the hidden noun is found")
	count := 0
	for _, it := range lookItems(t, user, room) {
		if it.Line == "look lockbox" {
			count++
		}
	}
	require.Equal(t, 1, count, "only the container's button names the lockbox")
}

// A figure seen here by a name the noun's key names exactly leaves the noun
// out (owner 2026-12-07: a name typed exactly still wins, and the list
// already shows that figure); a name that only holds the noun's word does
// not, and nor does a shape, which reads "a figure".
func TestNouns_ANounNamedLikeAFigureHereIsLeftOut(t *testing.T) {
	rename := func(t *testing.T, c *characters.Character, name string) {
		was := c.Name
		t.Cleanup(func() { c.Name = was })
		c.Name = name
	}
	for _, tc := range []struct {
		name, noun string
		setup      func(t *testing.T, user *users.UserRecord, room *rooms.Room)
		left       bool
	}{
		{"a creature named exactly", "heron", func(t *testing.T, _ *users.UserRecord, _ *rooms.Room) {
			rename(t, &mobOf("#100").Character, "Heron")
		}, true},
		{"a player named exactly", "well", func(t *testing.T, _ *users.UserRecord, _ *rooms.Room) {
			rename(t, users.GetByUserId(2).Character, "Well")
		}, true},
		{"a creature whose name holds the word", "bar", func(t *testing.T, _ *users.UserRecord, _ *rooms.Room) {
			rename(t, &mobOf("#100").Character, "Neva the barmaid")
		}, false},
		{"a shape against a noun figure", "figure", func(t *testing.T, user *users.UserRecord, room *rooms.Room) {
			setLamp(t, user, room, 30, messaging.SightShapes)
		}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			user, room := nounRoom(t)
			room.Nouns[tc.noun] = "Something."
			line := "look " + tc.noun
			require.True(t, lookLists(t, user, room, line), "premise: the noun is listed before the figure is renamed")
			tc.setup(t, user, room)
			require.Equal(t, !tc.left, lookLists(t, user, room, line), "%s: listed", line)
		})
	}
}
