package hooks

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v2"
)

func TestFilterLoginCommands(t *testing.T) {
	shipped := []string{
		`emote @appears before you in a flash of ⚡lightning⚡!`,
		`print`,
		`motd`,
		`print`,
		`online`,
		`print`,
		`inbox check`,
		`print`,
		`mudletmap`,
		`checkclient`,
	}

	// Non-compact (desktop, telnet, SR): unchanged.
	require.Equal(t, shipped, filterLoginCommands(shipped, false, 0))

	// Compact small-screen web, 0 unread: drops online, drops inbox check, no orphaned prints.
	gotZero := filterLoginCommands(shipped, true, 0)
	require.Equal(t, []string{
		`emote @appears before you in a flash of ⚡lightning⚡!`,
		`print`,
		`motd`,
		`mudletmap`,
		`checkclient`,
	}, gotZero)

	// Compact small-screen web, 2 unread: drops online, keeps inbox check, no consecutive prints.
	gotUnread := filterLoginCommands(shipped, true, 2)
	require.Equal(t, []string{
		`emote @appears before you in a flash of ⚡lightning⚡!`,
		`print`,
		`motd`,
		`inbox check`,
		`print`,
		`mudletmap`,
		`checkclient`,
	}, gotUnread)

	// Edge cases: leading/trailing/consecutive print and irregular whitespace/casing.
	messy := []string{`print`, `  ONLINE `, `print`, `print`, `Inbox   Check`, `print`, `motd`, `print`}
	require.Equal(t, []string{`motd`}, filterLoginCommands(messy, true, 0))
	require.Equal(t, []string{`Inbox   Check`, `print`, `motd`}, filterLoginCommands(messy, true, 1))

	// Config-backed drift guard against shipped _datafiles/config.yaml.
	cfgPath := filepath.Join(`..`, `..`, `_datafiles`, `config.yaml`)
	if raw, err := os.ReadFile(cfgPath); err == nil {
		var doc struct {
			Server struct {
				OnLoginCommands []string `yaml:"OnLoginCommands"`
			} `yaml:"Server"`
		}
		require.NoError(t, yaml.Unmarshal(raw, &doc))
		if len(doc.Server.OnLoginCommands) > 0 {
			filtered := filterLoginCommands(doc.Server.OnLoginCommands, true, 0)
			for _, cmd := range filtered {
				norm := normalizeLoginCmd(cmd)
				require.NotEqual(t, `online`, norm)
				require.NotEqual(t, `inbox check`, norm)
			}
			for i := 1; i < len(filtered); i++ {
				require.False(t, normalizeLoginCmd(filtered[i-1]) == `print` && normalizeLoginCmd(filtered[i]) == `print`,
					"no consecutive print spacers in %v", filtered)
			}
			if len(filtered) > 0 {
				require.NotEqual(t, `print`, normalizeLoginCmd(filtered[0]))
				require.NotEqual(t, `print`, normalizeLoginCmd(filtered[len(filtered)-1]))
			}
		}
	}
}

func TestHandleJoin_CompactSmallScreenWebFiltersLoginCommands(t *testing.T) {
	drainEventQueueOnCleanup(t)
	cfg := configs.GetConfig()
	cfg.Server.OnLoginCommands = configs.ConfigSliceString{
		`motd`, `print`, `online`, `print`, `inbox check`, `print`, `checkclient`,
	}
	configs.SetConfigForTest(t, cfg)

	const phoneConn uint64 = 98845
	connections.RegisterTestWebsocketConnection(phoneConn)
	t.Cleanup(func() { connections.UnregisterTestConnection(phoneConn) })
	connections.UpdateClientSettings(phoneConn, func(cs *connections.ClientSettings) {
		cs.Display.ScreenWidth = 38
	})

	u := users.NewTestUser(98845, "compactlogin", "Compacta", phoneConn)
	u.Character.RoomId = 0
	defer users.SeedUsersForTest(map[int]*users.UserRecord{u.UserId: u})()

	// Drain any queued inputs before HandleJoin.
	events.DrainQueuedByTypeForTest(events.Input{}.Type())

	HandleJoin(events.PlayerSpawn{UserId: u.UserId, ConnectionId: phoneConn, RoomId: 0})

	var queued []string
	for _, e := range events.DrainQueuedByTypeForTest(events.Input{}.Type()) {
		if inp, ok := e.(events.Input); ok && inp.UserId == u.UserId {
			queued = append(queued, inp.InputText)
		}
	}
	require.Contains(t, queued, `motd`)
	require.Contains(t, queued, `checkclient`)
	require.NotContains(t, queued, `online`, "compact small-screen web login must skip online")
	require.NotContains(t, queued, `inbox check`, "compact small-screen web login with 0 unread must skip inbox check")

	// With unread mail > 0, HandleJoin keeps inbox check while still skipping online.
	u.Inbox.Add(users.Message{FromName: `Admin`, Message: `Welcome`, Read: false})
	events.DrainQueuedByTypeForTest(events.Input{}.Type())
	HandleJoin(events.PlayerSpawn{UserId: u.UserId, ConnectionId: phoneConn, RoomId: 0})
	var queuedUnread []string
	for _, e := range events.DrainQueuedByTypeForTest(events.Input{}.Type()) {
		if inp, ok := e.(events.Input); ok && inp.UserId == u.UserId {
			queuedUnread = append(queuedUnread, inp.InputText)
		}
	}
	require.Contains(t, queuedUnread, `inbox check`, "unread mail keeps inbox check on small-screen web")
	require.NotContains(t, queuedUnread, `online`)

	// Screen-reader user on same phone websocket keeps online and inbox check.
	u.ScreenReader = true
	u.Inbox.Empty()
	events.DrainQueuedByTypeForTest(events.Input{}.Type())
	HandleJoin(events.PlayerSpawn{UserId: u.UserId, ConnectionId: phoneConn, RoomId: 0})
	var queuedSR []string
	for _, e := range events.DrainQueuedByTypeForTest(events.Input{}.Type()) {
		if inp, ok := e.(events.Input); ok && inp.UserId == u.UserId {
			queuedSR = append(queuedSR, inp.InputText)
		}
	}
	require.Contains(t, queuedSR, `online`, "screen-reader login is unchanged")
	require.Contains(t, queuedSR, `inbox check`, "screen-reader login is unchanged")
}
