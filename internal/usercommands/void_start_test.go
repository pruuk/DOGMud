package usercommands

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v2"
)

// Plan 3b-0b Task 3 (spec 3b section 1.3, owner 2026-12-09): The Void's one
// exit is `start`, and taking it, typed, by `go start` or by its button,
// begins the game rather than moving.

// voidFirstQuestion is the onboarding prompt's first question (start.go).
const voidFirstQuestion = "How much of Gaius do you already know?"

// voidThornwall is the room the veteran route puts a player in (start.go,
// startVeteranInThornwall).
const voidThornwall = 468

// voidScene seeds room -1 as the shipped room is (one exit, start, to -1; the
// ether biome's lamp, so the player sees its exits), Thornwall (468) as the
// veteran route's destination, and a newcomer standing in The Void.
func voidScene(t *testing.T, userId int) (*users.UserRecord, *rooms.Room) {
	t.Helper()
	t.Cleanup(seedAllRegistries())
	u := users.NewTestUser(userId, "voidling", "Voidling", 0)
	u.Character.RoomId = -1
	confirmUsers(t, u)
	forgetDeck(t, u)
	t.Cleanup(rooms.SeedRoomsForTest(map[int]*rooms.Room{
		// The shipped exit loops back to -1 (TheShippedVoidHasOneStartExit);
		// here it leads elsewhere, so a move that slipped past Go's return
		// would show as the player leaving The Void.
		-1: {RoomId: -1, Zone: "Shadow Realm", Title: "The Void", Biome: "ether",
			Exits: map[string]exit.RoomExit{"start": {RoomId: voidThornwall}}},
		voidThornwall: {RoomId: voidThornwall, Zone: "Thornwall", Title: "Thornwall Temple Interior"},
	}, map[string]*rooms.ZoneConfig{
		"Shadow Realm": {Name: "Shadow Realm", RoomId: -1, RoomIds: map[int]struct{}{-1: {}}},
		"Thornwall":    {Name: "Thornwall", RoomId: voidThornwall, RoomIds: map[int]struct{}{voidThornwall: {}}},
	}))
	t.Cleanup(rooms.SeedBiomesForTest(map[string]*rooms.BiomeInfo{
		"ether":   {BiomeId: "ether", Name: "Ether", SkyLight: rooms.SkyLightPtr(0), Lamp: rooms.LampPtr(60), MovementCost: 1.0},
		"default": {BiomeId: "default", Name: "Default", MovementCost: 1.0},
	}))
	room := rooms.LoadRoom(-1)
	require.NotNil(t, room)
	room.AddPlayer(u.UserId)
	drainSentText(u.UserId)
	return u, room
}

// voidDeckLine is the line the deck's one other exit in The Void resolves to,
// issued as Room.Info issues it (rooms.ForDeck, buttons.MovementIds).
func voidDeckLine(t *testing.T, u *users.UserRecord, room *rooms.Room) (names []string, line string) {
	t.Helper()
	known := rooms.KnownExits(room, u.Character)
	require.False(t, known.Dark, "premise: the player sees The Void's exits")
	deck, _ := rooms.ForDeck(known, u.UserId)
	ids := buttons.MovementIds(u.UserId, room, deck)
	fixed := buttons.FixedIds()
	for name := range ids {
		if _, onT := fixed[name]; !onT {
			names = append(names, name)
		}
	}
	if id, ok := ids["start"]; ok {
		resolved, ok := buttons.Resolve(u.UserId, room.RoomId, id)
		require.True(t, ok, "the start button's id resolves")
		line = resolved
	}
	return names, line
}

// The deck in The Void: the other-exits level lists one item, start, and
// its press resolves to `go start`.
func TestVoidStart_TheDeckOffersStart(t *testing.T) {
	u, room := voidScene(t, 9061)
	names, line := voidDeckLine(t, u, room)
	require.Equal(t, []string{"start"}, names, "the other-exits level lists start alone")
	require.Equal(t, "go start", line)
}

// Each way in (typed `start`, `go start`, the deck's press with a real
// press's flags) opens the onboarding prompt with its first question sent
// once, and the exit does not move the player.
func TestVoidStart_EachWayInRunsStartOnce(t *testing.T) {
	typed := events.CmdTyped | events.CmdFromClient
	for _, tc := range []struct {
		name  string
		line  func(t *testing.T, u *users.UserRecord, room *rooms.Room) string
		flags events.EventFlag
	}{
		{"typed start", func(*testing.T, *users.UserRecord, *rooms.Room) string { return "start" }, typed},
		{"go start", func(*testing.T, *users.UserRecord, *rooms.Room) string { return "go start" }, typed},
		{"the deck's press", func(t *testing.T, u *users.UserRecord, room *rooms.Room) string {
			_, line := voidDeckLine(t, u, room)
			require.NotEmpty(t, line, "the deck offers start")
			return line
		}, typed | events.CmdButton},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u, room := voidScene(t, 9062)
			cmd, rest := SplitInput(tc.line(t, u, room))
			handled, err := TryCommand(cmd, rest, u.UserId, tc.flags)
			require.NoError(t, err)
			require.True(t, handled)
			out := drainSentText(u.UserId)
			require.NotNil(t, u.GetPrompt(), "the onboarding prompt is open")
			require.Equal(t, "start", u.GetPrompt().Command)
			require.Equal(t, 1, strings.Count(out, voidFirstQuestion), "the first question is sent once:\n%s", out)
			require.Equal(t, -1, u.Character.RoomId, "the exit does not move the player")
		})
	}
}

// Every answer re-runs `start ` through TryCommand, whose exit rewrite turns
// it into `go start` (a word naming an exit becomes `go <exit>`). Answering
// every question to the end, as world.processInput routes a typed line,
// still finishes onboarding: the prompt closes and the player leaves The
// Void for the veteran route's Thornwall.
func TestVoidStart_OnboardingFinishesThroughTheExit(t *testing.T) {
	// "3" is the veteran route, "1" its confirm's yes, "2" its no, which
	// clears the prompt and re-enters Start from the top (start.go).
	for _, tc := range []struct {
		name    string
		answers []string
		asked   int
	}{
		{"veteran", []string{"3", "1"}, 1},
		{"veteran declines once, then accepts", []string{"3", "2", "3", "1"}, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u, _ := voidScene(t, 9063)
			flags := events.CmdTyped | events.CmdFromClient
			_, err := TryCommand("start", "", u.UserId, flags)
			require.NoError(t, err)
			require.NotNil(t, u.GetPrompt(), "typed start opens the onboarding prompt")

			for _, answer := range tc.answers {
				require.NotNil(t, u.GetPrompt(), "a question is open before %q", answer)
				next, had := u.RoutePromptInput(answer, true)
				require.True(t, had)
				cmd, rest := SplitInput(strings.TrimSpace(next))
				require.Equal(t, "start", cmd, "the answer re-runs start")
				_, err := TryCommand(cmd, rest, u.UserId, flags)
				require.NoError(t, err)
				u.ClearFinishedPrompt()
			}
			out := drainSentText(u.UserId)
			require.Nil(t, u.GetPrompt(), "onboarding is finished")
			require.Equal(t, voidThornwall, u.Character.RoomId, "the veteran route leaves The Void for Thornwall")
			require.Equal(t, tc.asked, strings.Count(out, voidFirstQuestion), "the route question, once per time it is reached:\n%s", out)
			require.Equal(t, 1, strings.Count(out, "One quick thing before you go."), "the arrival is announced once")
		})
	}
}

// An exit named start anywhere but The Void is an ordinary exit: `go start`
// moves and opens no prompt.
func TestVoidStart_StartExitElsewhereOnlyMoves(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	u := users.NewTestUser(9064, "walker", "Walker", 0)
	u.Character.RoomId = 9071
	confirmUsers(t, u)
	t.Cleanup(rooms.SeedRoomsForTest(map[int]*rooms.Room{
		9071: {RoomId: 9071, Zone: "TestZone", Title: "Trailhead", Lamp: rooms.LampPtr(60),
			Exits: map[string]exit.RoomExit{"start": {RoomId: 2}}},
		2: {RoomId: 2, Zone: "TestZone", Title: "Dark Cave"},
	}, map[string]*rooms.ZoneConfig{
		"TestZone": {Name: "TestZone", RoomId: 9071, RoomIds: map[int]struct{}{9071: {}, 2: {}}},
	}))
	room := rooms.LoadRoom(9071)
	require.NotNil(t, room)
	room.AddPlayer(u.UserId)

	_, err := TryCommand("go", "start", u.UserId, events.CmdTyped|events.CmdFromClient)
	require.NoError(t, err)
	require.Equal(t, 2, u.Character.RoomId, "go start moves")
	require.Nil(t, u.GetPrompt(), "no onboarding prompt outside The Void")
}

// The shipped Void has exactly one exit, start, back to itself.
func TestVoidStart_TheShippedVoidHasOneStartExit(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(helpDataRoot(t), "rooms", "shadow_realm", "-1.yaml"))
	require.NoError(t, err)
	var r rooms.Room
	require.NoError(t, yaml.Unmarshal(raw, &r))
	require.Equal(t, -1, r.RoomId)
	require.Len(t, r.Exits, 1, "The Void has one exit")
	ex, ok := r.Exits["start"]
	require.True(t, ok, "The Void's exit is start, got %v", r.Exits)
	require.Equal(t, -1, ex.RoomId)
}
