package usercommands

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/gamelock"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/rooms"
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

// lookAtEverything is a stand-in Interact for the guard 6 can-fail test; the
// real provider (touch_interact.go) is what guards 1, 4, 5 and 6 walk. Its
// level lists "look <ref>" for every thing the player can see, bound to it
// at shapes (look reads a shape).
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

// attackProbe stands in for Attack in the can-fail tests only (its tap runs
// line whatever is here); the passing guards walk the real Attack (plan 3c).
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
