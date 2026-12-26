package users

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/stretchr/testify/require"
)

func TestUserRecord_IsBriefMode_Matrix(t *testing.T) {
	const deskConn, phoneConn, deckConn uint64 = 98801, 98802, 98803
	connections.RegisterTestWebsocketConnection(deskConn)
	connections.RegisterTestWebsocketConnection(phoneConn)
	connections.RegisterTestWebsocketConnection(deckConn)
	t.Cleanup(func() {
		connections.UnregisterTestConnection(deskConn)
		connections.UnregisterTestConnection(phoneConn)
		connections.UnregisterTestConnection(deckConn)
	})
	connections.UpdateClientSettings(deskConn, func(cs *connections.ClientSettings) {
		cs.Display.ScreenWidth = 80
	})
	connections.UpdateClientSettings(phoneConn, func(cs *connections.ClientSettings) {
		cs.Display.ScreenWidth = 38
	})
	connections.UpdateClientSettings(deckConn, func(cs *connections.ClientSettings) {
		cs.Display.ScreenWidth = 64
		cs.Deck = connections.DeckReport{Reported: true, Touch: true, Rows: 5, Cols: 3}
	})

	var nilUser *UserRecord
	require.False(t, nilUser.IsSmallScreen())
	require.False(t, nilUser.IsBriefMode())
	require.False(t, nilUser.IsBriefAuto())
	require.Equal(t, `off`, nilUser.BriefModeLabel())

	u := &UserRecord{UserId: 101, connectionId: deskConn}
	require.False(t, u.IsSmallScreen())
	require.True(t, u.IsBriefAuto())
	require.False(t, u.IsBriefMode())
	require.Equal(t, `off (auto)`, u.BriefModeLabel())

	u.BriefMode = `on`
	require.False(t, u.IsBriefAuto())
	require.True(t, u.IsBriefMode())
	require.Equal(t, `on`, u.BriefModeLabel())

	u.connectionId = phoneConn
	u.BriefMode = ``
	require.True(t, u.IsSmallScreen())
	require.True(t, u.IsBriefMode())
	require.Equal(t, `on (auto)`, u.BriefModeLabel())

	u.BriefMode = `off`
	require.False(t, u.IsBriefMode())
	require.Equal(t, `off`, u.BriefModeLabel())

	u.connectionId = deckConn
	u.BriefMode = ``
	require.True(t, u.IsSmallScreen())
	require.True(t, u.IsBriefMode())
}

func TestUserRecord_GetCombatVerbosity_Matrix(t *testing.T) {
	const deskConn, phoneConn uint64 = 98804, 98805
	connections.RegisterTestWebsocketConnection(deskConn)
	connections.RegisterTestWebsocketConnection(phoneConn)
	t.Cleanup(func() {
		connections.UnregisterTestConnection(deskConn)
		connections.UnregisterTestConnection(phoneConn)
	})
	connections.UpdateClientSettings(deskConn, func(cs *connections.ClientSettings) {
		cs.Display.ScreenWidth = 80
	})
	connections.UpdateClientSettings(phoneConn, func(cs *connections.ClientSettings) {
		cs.Display.ScreenWidth = 38
	})

	u := &UserRecord{UserId: 102, connectionId: deskConn}
	require.Equal(t, messaging.VerbosityFull, u.GetCombatVerbosity())
	require.Equal(t, `full (auto)`, u.CombatVerbosityLabel())

	u.connectionId = phoneConn
	require.Equal(t, messaging.VerbosityLight, u.GetCombatVerbosity())
	require.Equal(t, `light (auto)`, u.CombatVerbosityLabel())

	u.CombatVerbosity = `full`
	require.Equal(t, messaging.VerbosityFull, u.GetCombatVerbosity())
	require.Equal(t, `full`, u.CombatVerbosityLabel())

	u.CombatVerbosity = `medium`
	require.Equal(t, messaging.VerbosityMedium, u.GetCombatVerbosity())
	require.Equal(t, `medium`, u.CombatVerbosityLabel())
}

func TestTurnOnScreenReader_OnPhoneStillPersistsLight(t *testing.T) {
	cleanSettingQueue(t)
	const phoneConn uint64 = 98806
	connections.RegisterTestWebsocketConnection(phoneConn)
	t.Cleanup(func() { connections.UnregisterTestConnection(phoneConn) })
	connections.UpdateClientSettings(phoneConn, func(cs *connections.ClientSettings) {
		cs.Display.ScreenWidth = 38
	})

	u := &UserRecord{UserId: 103, connectionId: phoneConn}
	require.Equal(t, messaging.VerbosityLight, u.GetCombatVerbosity(), "premise: phone auto defaults to light")
	require.Empty(t, u.CombatVerbosity, "premise: account field is still auto")

	require.True(t, u.TurnOnScreenReader(), "turning on screen reader on a phone must still persist light")
	require.Equal(t, `light`, u.CombatVerbosity)
	require.ElementsMatch(t, []string{`screenreader`, `combatverbosity`}, drainSettingChanges(t))
}

func TestMaybeSendSmallScreenNotice(t *testing.T) {
	// Desktop -> does not send and does not claim, so later resize to small screen still notifies once.
	const conn1 uint64 = 98830
	connections.RegisterTestWebsocketConnection(conn1)
	t.Cleanup(func() { connections.UnregisterTestConnection(conn1) })
	connections.UpdateClientSettings(conn1, func(cs *connections.ClientSettings) {
		cs.Display.ScreenWidth = 80
	})
	u1 := &UserRecord{UserId: 98830, connectionId: conn1}
	events.DrainQueuedMessagesForTest(u1.UserId)
	require.False(t, u1.MaybeSendSmallScreenNotice())
	require.Empty(t, events.DrainQueuedMessagesForTest(u1.UserId))

	connections.UpdateClientSettings(conn1, func(cs *connections.ClientSettings) {
		cs.Display.ScreenWidth = 38
	})
	require.True(t, u1.MaybeSendSmallScreenNotice())
	msgs := events.DrainQueuedMessagesForTest(u1.UserId)
	require.Len(t, msgs, 2)
	for _, m := range msgs {
		for line := range strings.SplitSeq(strings.TrimSpace(m), "\n") {
			require.LessOrEqual(t, util.VisibleWidth(line), 38, "notice line must wrap cleanly to 38 cols: %q", line)
		}
	}
	joined := strings.Join(msgs, "\n")
	require.Contains(t, joined, `brief room descriptions`)
	require.Contains(t, joined, `light combat text`)
	require.False(t, u1.MaybeSendSmallScreenNotice(), "second call sends nothing")

	// Both explicitly overridden -> sends nothing and does not claim.
	const conn2 uint64 = 98831
	connections.RegisterTestWebsocketConnection(conn2)
	t.Cleanup(func() { connections.UnregisterTestConnection(conn2) })
	connections.UpdateClientSettings(conn2, func(cs *connections.ClientSettings) {
		cs.Display.ScreenWidth = 38
	})
	u2 := &UserRecord{UserId: 98831, connectionId: conn2, BriefMode: `off`, CombatVerbosity: `full`}
	events.DrainQueuedMessagesForTest(u2.UserId)
	require.False(t, u2.MaybeSendSmallScreenNotice())
	require.Empty(t, events.DrainQueuedMessagesForTest(u2.UserId))
	require.False(t, connections.GetClientSettings(conn2).SmallScreenNoticed, "must not claim when nothing sent")
}
