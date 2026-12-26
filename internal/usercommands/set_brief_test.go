package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

func TestSetBriefAndCombatVerbosityAuto(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	_, room := getTestUserAndRoom(t)

	const phoneConn uint64 = 98810
	connections.RegisterTestWebsocketConnection(phoneConn)
	t.Cleanup(func() { connections.UnregisterTestConnection(phoneConn) })
	connections.UpdateClientSettings(phoneConn, func(cs *connections.ClientSettings) {
		cs.Display.ScreenWidth = 38
	})
	user := users.NewTestUser(98810, "phoneuser", "Phoneuser", phoneConn)
	user.Character.RoomId = room.RoomId

	// Auto defaults on phone.
	require.True(t, user.IsBriefMode())
	require.Equal(t, `on (auto)`, user.BriefModeLabel())
	require.Equal(t, messaging.VerbosityLight, user.GetCombatVerbosity())
	require.Equal(t, `light (auto)`, user.CombatVerbosityLabel())

	// Explicit override: set brief off, set combatverbosity full.
	events.DrainQueuedByTypeForTest(`UserSettingChanged`)
	handled, err := Set(`brief off`, user, room, 0)
	require.NoError(t, err)
	require.True(t, handled)
	require.Equal(t, `off`, user.BriefMode)
	require.False(t, user.IsBriefMode())

	handled, err = Set(`combatverbosity full`, user, room, 0)
	require.NoError(t, err)
	require.True(t, handled)
	require.Equal(t, `full`, user.CombatVerbosity, "explicit full persists rather than clearing to auto")
	require.Equal(t, messaging.VerbosityFull, user.GetCombatVerbosity())

	// Restore device-aware auto.
	handled, err = Set(`brief auto`, user, room, 0)
	require.NoError(t, err)
	require.True(t, handled)
	require.Empty(t, user.BriefMode)
	require.True(t, user.IsBriefMode())

	handled, err = Set(`combatverbosity auto`, user, room, 0)
	require.NoError(t, err)
	require.True(t, handled)
	require.Empty(t, user.CombatVerbosity)
	require.Equal(t, messaging.VerbosityLight, user.GetCombatVerbosity())

	// Invalid arguments do not mutate state.
	handled, err = Set(`brief loud`, user, room, 0)
	require.NoError(t, err)
	require.True(t, handled)
	require.Empty(t, user.BriefMode)

	handled, err = Set(`combatverbosity loud`, user, room, 0)
	require.NoError(t, err)
	require.True(t, handled)
	require.Empty(t, user.CombatVerbosity)

	// Device-aware set tips (#782): starts as comms only (auto) on phone web.
	require.Equal(t, `comms only (auto)`, user.TipsLabel())

	// Bare `set tips` toggles based on !TipsInScrollback() -> explicit ON on phone.
	handled, err = Set(`tips`, user, room, 0)
	require.NoError(t, err)
	require.True(t, handled)
	require.Equal(t, `on`, user.TipsLabel())
	require.True(t, user.TipsInScrollback())

	// Bare `set tips` again toggles to explicit OFF.
	handled, err = Set(`tips`, user, room, 0)
	require.NoError(t, err)
	require.True(t, handled)
	require.Equal(t, `off`, user.TipsLabel())
	require.False(t, user.TipsInComms())

	// `set tips auto` restores device-aware auto.
	handled, err = Set(`tips auto`, user, room, 0)
	require.NoError(t, err)
	require.True(t, handled)
	require.True(t, user.IsTipsAuto())
	require.Equal(t, `comms only (auto)`, user.TipsLabel())

	// Invalid arg does not mutate.
	handled, err = Set(`tips banana`, user, room, 0)
	require.NoError(t, err)
	require.True(t, handled)
	require.True(t, user.IsTipsAuto())

	// Bare `set` status output displays TipsLabel().
	events.DrainQueuedMessagesForTest(user.UserId)
	handled, err = Set(``, user, room, 0)
	require.NoError(t, err)
	require.True(t, handled)
	require.Contains(t, drainedText(user), `comms only (auto)`)

	// On desktop (80 cols), bare `set tips` from `on (auto)` toggles to explicit `off`.
	connections.UpdateClientSettings(phoneConn, func(cs *connections.ClientSettings) {
		cs.Display.ScreenWidth = 80
	})
	require.Equal(t, `on (auto)`, user.TipsLabel())
	handled, err = Set(`tips`, user, room, 0)
	require.NoError(t, err)
	require.True(t, handled)
	require.Equal(t, `off`, user.TipsLabel())
}
