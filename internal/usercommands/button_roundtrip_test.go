package usercommands

import (
	"strconv"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/gamelock"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// Guard 1 of the touch arc (round trip), movement slice (#781): every
// movement id the server issues, in a room holding a compass, a vertical, a
// diagonal, a named, a temporary, a locked and a found secret exit, and the
// six fixed ids the dark offers, becomes a line the real parser accepts and
// that reaches the exit it was issued for.
func TestButtons_EveryIssuedMovementIdRoundTrips(t *testing.T) {
	cleanup := seedAllRegistries()
	defer cleanup()
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	origExits, origTemp := room.Exits, room.ExitsTemp
	room.Exits = map[string]exit.RoomExit{
		"north":     {RoomId: 2},
		"up":        {RoomId: 2},
		"northeast": {RoomId: 2},
		"out":       {RoomId: 2},
		"east":      {RoomId: 2, Lock: gamelock.Lock{Difficulty: 10}},
		"west":      {RoomId: 2, Secret: true},
	}
	room.ExitsTemp = nil
	t.Cleanup(func() { room.Exits, room.ExitsTemp = origExits, origTemp })
	user.Character.LearnSecretExit(1, "west")
	require.True(t, room.AddTemporaryExit("portal", exit.TemporaryRoomExit{RoomId: 2}))

	known := rooms.KnownExits(room, user.Character)
	require.False(t, known.Dark, "premise: room 1 is lit")
	ids := buttons.MovementIds(user.UserId, room, known)
	require.Len(t, ids, 7)
	for name, id := range ids {
		line, ok := buttons.Resolve(user.UserId, room.RoomId, id)
		require.True(t, ok, "%s: id %q must resolve", name, id)
		require.True(t, isKnownCommandLine(user, room, line), "%s: %q must be a line the parser accepts", name, line)
		verb, rest := SplitInput(line)
		word := verb
		if verb == "go" {
			word = rest
		}
		got, gotRoom := room.FindKnownExitByName(user.Character, word)
		require.Equal(t, name, got, "%s: %q must reach the exit it was issued for", name, line)
		require.Equal(t, issuedFor(t, known, name).RoomId, gotRoom, "%s: %q must lead where the button says", name, line)
	}
	for dir, id := range buttons.FixedIds() {
		line, ok := buttons.Resolve(user.UserId, room.RoomId, id)
		require.True(t, ok)
		require.Equal(t, dir, line)
		require.True(t, isKnownCommandLine(user, room, line), "the dark's %s must parse", dir)
	}
}

// issuedFor is the exit a button named name stands for: the first of that
// name in known, the one buttons.MovementIds and Room.Info keep when a
// temporary exit shares a permanent exit's name.
func issuedFor(t *testing.T, known rooms.KnownExitList, name string) rooms.KnownExit {
	t.Helper()
	for _, ke := range known.Exits {
		if ke.Name == name {
			return ke
		}
	}
	t.Fatalf("no known exit %q", name)
	return rooms.KnownExit{}
}

// Guard 1, a shared name: a temporary exit keyed like a room exit gets no
// button of its own, and the one button leads where typing the name does.
// With the room exit known, that is the room exit; with it an unfound
// secret, typing reaches the temporary exit, and so does the button.
func TestButtons_ASharedNameLeadsWhereTypingDoes(t *testing.T) {
	for name, tc := range map[string]struct {
		secret   bool
		wantRoom int
	}{
		"room exit known":             {secret: false, wantRoom: 2},
		"room exit an unfound secret": {secret: true, wantRoom: 3},
	} {
		t.Run(name, func(t *testing.T) {
			cleanup := seedAllRegistries()
			defer cleanup()
			user, room := getTestUserAndRoom(t)
			t.Cleanup(func() { buttons.Forget(user.UserId) })
			origExits, origTemp := room.Exits, room.ExitsTemp
			room.Exits = map[string]exit.RoomExit{"out": {RoomId: 2, Secret: tc.secret}}
			room.ExitsTemp = nil
			t.Cleanup(func() { room.Exits, room.ExitsTemp = origExits, origTemp })
			require.True(t, room.AddTemporaryExit("out", exit.TemporaryRoomExit{RoomId: 3}))

			known := rooms.KnownExits(room, user.Character)
			ids := buttons.MovementIds(user.UserId, room, known)
			require.Len(t, ids, 1, "one button for the shared name")
			line, ok := buttons.Resolve(user.UserId, room.RoomId, ids["out"])
			require.True(t, ok)
			require.Equal(t, "go out", line)
			_, rest := SplitInput(line)
			_, typedRoom := room.FindKnownExitByName(user.Character, rest)
			require.Equal(t, tc.wantRoom, typedRoom, "premise: where typing goes")
			require.Equal(t, typedRoom, issuedFor(t, known, "out").RoomId, "the button leads where typing does")
		})
	}
}

// The round trip can fail: a line the parser does not take, and a word that
// reaches no exit, are caught by the same checks.
func TestButtons_RoundTripGuardCanFail(t *testing.T) {
	cleanup := seedAllRegistries()
	defer cleanup()
	user, room := getTestUserAndRoom(t)
	require.False(t, isKnownCommandLine(user, room, "gox north"))
	got, _ := room.FindKnownExitByName(user.Character, "southwest")
	require.NotEqual(t, "southwest", got)
}

// uprightDeck is the upright phone's report.
var uprightDeck = connections.DeckReport{Reported: true, Rows: 2, Cols: 6, Reserved: []int{}, Touch: true}

// lookAtEverything stands in for Interact in guards 1 and 6 (no production
// provider exists in plan 3a-1): its level lists "look <ref>" for every thing
// the player can see, bound to it at shapes (look reads a shape).
func lookAtEverything() buttons.FuncProvider {
	return buttons.FuncProvider{SlotName: buttons.RoleInteract,
		FaceFunc: func(*buttons.Context) (buttons.Face, bool) { return buttons.Face{Label: "Interact", Opens: true}, true },
		LevelFunc: func(ctx *buttons.Context, _ buttons.Descriptor) (buttons.LevelFace, bool) {
			lf := buttons.LevelFace{}
			for _, th := range ctx.Visible().Things {
				lf.Items = append(lf.Items, buttons.Item{Label: th.Name, Ref: th.Ref, Need: messaging.SightShapes, Line: "look " + th.Ref})
			}
			return lf, true
		}}
}

// attackProbe stands in for Attack: its tap runs line.
func attackProbe(line string) buttons.FuncProvider {
	return buttons.FuncProvider{SlotName: buttons.RoleAttack,
		FaceFunc: func(*buttons.Context) (buttons.Face, bool) { return buttons.Face{Label: "Attack"}, true },
		LineFunc: func(*buttons.Context, bool) (string, bool) { return line, true }}
}

// removeCorpseByIndex removes the corpse ref names by slice index, as
// consume and the companion summon do.
func removeCorpseByIndex(room *rooms.Room, ref string) {
	for idx, c := range room.Corpses {
		if c.ShorthandId() == ref {
			room.Corpses = append(room.Corpses[:idx], room.Corpses[idx+1:]...)
			return
		}
	}
}

// requireNames checks that line is "look <ref>" and that the parser's own
// lookups take ref to exactly the object it names (D17).
func requireNames(t *testing.T, user *users.UserRecord, room *rooms.Room, ref, line string) {
	t.Helper()
	verb, rest := SplitInput(line)
	require.Equal(t, "look", verb, line)
	require.Equal(t, ref, rest, "%q must carry the id form of what the button showed", line)
	switch {
	case strings.HasPrefix(ref, "@"):
		id, _ := strconv.Atoi(ref[1:])
		uid, _ := room.FindByNameSeenBy(user.Character, ref)
		require.Equal(t, id, uid, ref)
	case strings.HasPrefix(ref, "#"):
		id, _ := strconv.Atoi(ref[1:])
		_, mid := room.FindByNameSeenBy(user.Character, ref)
		require.Equal(t, id, mid, ref)
	case strings.HasPrefix(ref, "!"):
		itm, ok := room.FindOnFloor(ref, false)
		require.True(t, ok, ref)
		require.Equal(t, ref, itm.ShorthandId())
	case strings.HasPrefix(ref, rooms.CorpseRefPrefix):
		idx := room.FindCorpseIndex(ref, user.Character)
		require.GreaterOrEqual(t, idx, 0, ref)
		require.Equal(t, ref, room.Corpses[idx].ShorthandId())
	default:
		require.Equal(t, ref, room.FindVisibleContainerByName(user.Character, ref))
	}
}

// Guard 1, every kind (#779, spec section 11, P20). In a room holding a
// player, a creature, a floor item, two same-stem corpses (the older removed
// by index after the level was built) and a container, every item the
// Interact probe offers resolves through the real press path to a line the
// parser accepts (as a button line: no player aliases) that names exactly
// the object the button showed; the removed corpse's button is stale; and
// each line run through TryCommand finds its object.
func TestButtons_EveryInteractItemRoundTripsToTheObjectItShowed(t *testing.T) {
	cleanup := seedAllRegistries()
	defer cleanup()
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	sword := items.New(10001)
	room.AddItem(sword, false)
	origCorpses, origContainers := room.Corpses, room.Containers
	t.Cleanup(func() {
		room.RemoveItem(sword, false)
		room.Corpses, room.Containers = origCorpses, origContainers
	})
	room.AddCorpse(rooms.Corpse{MobId: 1, Character: characters.Character{Name: "Skeleton"}})
	room.AddCorpse(rooms.Corpse{MobId: 1, Character: characters.Character{Name: "Skeleton"}})
	gone := room.Corpses[len(room.Corpses)-2].ShorthandId()
	room.Containers = map[string]rooms.Container{"chest": {}}
	t.Cleanup(buttons.RegisterForTest(lookAtEverything()))

	ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck}
	type issued struct{ ref, line string }
	var lines []issued
	sawGone := false
	buttons.Walk(ctx, func(v buttons.Visit) {
		if v.Item == nil || v.Item.Opens {
			return
		}
		if v.Item.Ref == gone {
			sawGone = true
			removeCorpseByIndex(room, gone)
			require.False(t, v.Press(false).OK, "a corpse removed since the level was built is stale")
			return
		}
		res := v.Press(false)
		require.True(t, res.OK, "%s must press", v.Item.Ref)
		lines = append(lines, issued{v.Item.Ref, res.Line})
	})
	require.True(t, sawGone, "premise: the removed corpse had a button")
	require.Len(t, lines, 5, "Bobrick, the skeleton, the sword, the other corpse and the chest")
	for _, l := range lines {
		require.True(t, isKnownButtonLine(user, room, l.line), "%q must be a line the parser accepts", l.line)
		requireNames(t, user, room, l.ref, l.line)
	}
	for _, l := range lines {
		events.DrainQueuedMessagesForTest(user.UserId)
		verb, rest := SplitInput(l.line)
		handled, err := TryCommand(verb, rest, user.UserId, events.CmdTyped|events.CmdButton)
		require.NoError(t, err, l.line)
		require.True(t, handled, l.line)
		for _, msg := range events.DrainQueuedMessagesForTest(user.UserId) {
			require.NotContains(t, msg, refusal.NotHereThingLine, l.line)
			require.NotContains(t, msg, refusal.NotHereCreatureLine, l.line)
			require.False(t, isRefused(msg), "%s was refused: %q", l.line, msg)
		}
	}
}

// isRefused reports whether a queued line is a refusal: every refusal rides
// CategoryRefusal (Failed rides CategoryError), and the pipeline styles a
// line with its category's colour.
func isRefused(msg string) bool {
	for _, cat := range []messaging.Category{messaging.CategoryRefusal, messaging.CategoryError} {
		if strings.Contains(msg, `<ansi fg="`+cat.String()+`">`) {
			return true
		}
	}
	return false
}

// Guard 1 can fail: a line naming an object that is not here is caught by
// the same lookups, and a line the parser does not take by the same check.
func TestButtons_EveryKindRoundTripCanFail(t *testing.T) {
	cleanup := seedAllRegistries()
	defer cleanup()
	user, room := getTestUserAndRoom(t)
	require.False(t, isKnownButtonLine(user, room, "lok #100"))
	_, mid := room.FindByNameSeenBy(user.Character, "#999")
	require.Zero(t, mid)
	require.Equal(t, -1, room.FindCorpseIndex(rooms.CorpseRefPrefix+"999999", user.Character))
	// A floor ref naming another sword (same item id, its own uuid) finds
	// nothing beside this one. The ref must carry a uuid that parses: one
	// that does not falls back to matching the item id alone.
	sword, elsewhere := items.New(10001), items.New(10001)
	room.AddItem(sword, false)
	t.Cleanup(func() { room.RemoveItem(sword, false) })
	_, found := room.FindOnFloor(sword.ShorthandId(), false)
	require.True(t, found, "premise: the sword's own ref finds it")
	require.NotEqual(t, sword.UUID, elsewhere.UUID, "premise: another uuid")
	_, found = room.FindOnFloor(elsewhere.ShorthandId(), false)
	require.False(t, found, elsewhere.ShorthandId())
	// A refusal other than the two not-here lines is caught by the styling.
	events.DrainQueuedMessagesForTest(user.UserId)
	handled, err := TryCommand("drop", "zzyzx", user.UserId, events.CmdTyped|events.CmdButton)
	require.NoError(t, err)
	require.True(t, handled)
	msgs := events.DrainQueuedMessagesForTest(user.UserId)
	require.NotEmpty(t, msgs, "premise: drop answered")
	refused := false
	for _, msg := range msgs {
		require.NotContains(t, msg, refusal.NotHereThingLine, "premise: another refusal")
		require.NotContains(t, msg, refusal.NotHereCreatureLine, "premise: another refusal")
		refused = refused || isRefused(msg)
	}
	require.True(t, refused, "%q", msgs)
}
