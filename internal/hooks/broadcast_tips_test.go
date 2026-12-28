package hooks

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/tips"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

func TestBroadcastTips(t *testing.T) {
	drainEventQueueOnCleanup(t)
	on := users.NewTestUser(9301, "tipson", "Tipson", 19301)
	off := users.NewTestUser(9302, "tipsoff", "Tipsoff", 19302)
	off.SetConfigOption("tips", false)
	deaf := users.NewTestUser(9303, "tipsdeaf", "Tipsdeaf", 19303)
	deaf.Deafened = true
	defer users.SeedUsersForTest(map[int]*users.UserRecord{9301: on, 9302: off, 9303: deaf})()
	defer tips.SeedForTest([]string{"First tip.", "Second tip."})()
	for _, id := range []int{9301, 9302, 9303} {
		events.DrainQueuedMessagesForTest(id)
	}

	tipIntervalRounds := uint64(configs.GetBalanceConfig().TipIntervalRounds)
	BroadcastTips(events.NewRound{RoundNumber: tipIntervalRounds - 1})
	if got := events.DrainQueuedMessagesForTest(9301); len(got) != 0 {
		t.Fatalf("off-interval round sent %q", got)
	}

	BroadcastTips(events.NewRound{RoundNumber: tipIntervalRounds})
	got := events.DrainQueuedMessagesForTest(9301)
	if len(got) != 1 || !strings.Contains(got[0], "[Tip]") || !strings.Contains(got[0], "First tip.") {
		t.Fatalf("player with tips on got %q, want one [Tip] First tip. line", got)
	}
	if got := events.DrainQueuedMessagesForTest(9302); len(got) != 0 {
		t.Errorf("player with tips off got %q", got)
	}
	if got := events.DrainQueuedMessagesForTest(9303); len(got) != 1 || !strings.Contains(got[0], "First tip.") {
		t.Errorf("deafened player got %q, want the tip (owner 2026-11-07)", got)
	}

	BroadcastTips(events.NewRound{RoundNumber: 2 * tipIntervalRounds})
	if got := events.DrainQueuedMessagesForTest(9301); len(got) != 1 || !strings.Contains(got[0], "Second tip.") {
		t.Errorf("second broadcast = %q, want Second tip.", got)
	}
}

// TipIntervalRounds 0 turns tips off (#317): no round sends one.
func TestBroadcastTips_ZeroIntervalIsOff(t *testing.T) {
	drainEventQueueOnCleanup(t)
	on := users.NewTestUser(9311, "tipzero", "Tipzero", 19311)
	defer users.SeedUsersForTest(map[int]*users.UserRecord{9311: on})()
	defer tips.SeedForTest([]string{"A tip."})()
	cfg := configs.GetConfig()
	cfg.Balance.TipIntervalRounds = 0
	configs.SetConfigForTest(t, cfg)
	events.DrainQueuedMessagesForTest(9311)

	for _, round := range []uint64{0, 1, 75, 150} {
		BroadcastTips(events.NewRound{RoundNumber: round})
	}
	if got := events.DrainQueuedMessagesForTest(9311); len(got) != 0 {
		t.Fatalf("TipIntervalRounds 0 must send no tip, got %q", got)
	}
}

func TestBroadcastTips_CompactSmallScreenWebAutoCommsOnly(t *testing.T) {
	drainEventQueueOnCleanup(t)
	const phoneConn uint64 = 19320
	connections.RegisterTestWebsocketConnection(phoneConn)
	t.Cleanup(func() { connections.UnregisterTestConnection(phoneConn) })
	connections.UpdateClientSettings(phoneConn, func(cs *connections.ClientSettings) {
		cs.Display.ScreenWidth = 38
	})

	phoneAuto := users.NewTestUser(9320, "phoneauto", "Phoneauto", phoneConn)
	phoneOn := users.NewTestUser(9321, "phoneon", "Phoneon", phoneConn)
	phoneOn.SetConfigOption("tips", true)
	phoneOff := users.NewTestUser(9322, "phoneoff", "Phoneoff", phoneConn)
	phoneOff.SetConfigOption("tips", false)
	phoneSR := users.NewTestUser(9323, "phonesr", "Phonesr", phoneConn)
	phoneSR.ScreenReader = true

	defer users.SeedUsersForTest(map[int]*users.UserRecord{
		9320: phoneAuto,
		9321: phoneOn,
		9322: phoneOff,
		9323: phoneSR,
	})()
	defer tips.SeedForTest([]string{"Comms tip."})()
	for _, id := range []int{9320, 9321, 9322, 9323} {
		events.DrainQueuedMessagesForTest(id)
	}
	events.DrainQueuedByTypeForTest(events.Communication{}.Type())

	tipIntervalRounds := uint64(configs.GetBalanceConfig().TipIntervalRounds)
	BroadcastTips(events.NewRound{RoundNumber: tipIntervalRounds})

	// Scrollback: auto skips, explicit on gets it, explicit off skips, SR auto gets it.
	require.Empty(t, events.DrainQueuedMessagesForTest(9320), "compact phone auto must not duplicate tip in scrollback")
	require.Len(t, events.DrainQueuedMessagesForTest(9321), 1, "explicit set tips on gets scrollback tip")
	require.Empty(t, events.DrainQueuedMessagesForTest(9322), "explicit set tips off gets no scrollback tip")
	require.Len(t, events.DrainQueuedMessagesForTest(9323), 1, "screen-reader phone auto keeps scrollback tip")

	// Comms/Broadcasts: auto, SR, and explicit on get it; explicit off gets none.
	commTargets := map[int]bool{}
	for _, e := range events.DrainQueuedByTypeForTest(events.Communication{}.Type()) {
		if c, ok := e.(events.Communication); ok && c.CommType == "broadcast" && c.Name == "Tip" {
			commTargets[c.TargetUserId] = true
		}
	}
	require.True(t, commTargets[9320], "compact phone auto still gets tip in Comms/Broadcasts")
	require.True(t, commTargets[9321], "explicit on gets tip in Comms/Broadcasts")
	require.False(t, commTargets[9322], "explicit off gets no Comms tip")
	require.True(t, commTargets[9323], "screen-reader phone auto gets Comms tip")
}

func TestBroadcastTips_ResolvesTouchCopyInScrollbackAndComms(t *testing.T) {
	phoneConn := connections.Add(nil, nil).ConnectionId()
	desktopConn := connections.Add(nil, nil).ConnectionId()
	t.Cleanup(func() {
		connections.Remove(phoneConn)
		connections.Remove(desktopConn)
	})
	connections.OverwriteClientSettings(phoneConn, connections.ClientSettings{
		Deck: connections.DeckReport{Reported: true, Touch: true, Rows: 2, Cols: 6},
	})
	connections.OverwriteClientSettings(desktopConn, connections.ClientSettings{
		Display: connections.DisplaySettings{ScreenWidth: 100},
	})

	phone := users.NewTestUser(9330, "touchtip", "Touchtip", phoneConn)
	phone.SetConfigOption("tips", true) // verify scrollback + Comms both resolve
	desktop := users.NewTestUser(9331, "desktip", "Desktip", desktopConn)

	defer users.SeedUsersForTest(map[int]*users.UserRecord{9330: phone, 9331: desktop})()
	defer tips.SeedForTest([]string{`Stuck? <touch>Tap Hint</touch><typed>Type hint</typed>.`})()
	events.DrainQueuedMessagesForTest(9330)
	events.DrainQueuedMessagesForTest(9331)
	events.DrainQueuedByTypeForTest(events.Communication{}.Type())

	tipIntervalRounds := uint64(configs.GetBalanceConfig().TipIntervalRounds)
	BroadcastTips(events.NewRound{RoundNumber: tipIntervalRounds})

	phoneScroll := events.DrainQueuedMessagesForTest(9330)
	desktopScroll := events.DrainQueuedMessagesForTest(9331)
	require.Len(t, phoneScroll, 1)
	require.Contains(t, phoneScroll[0], "Tap Hint")
	require.NotContains(t, phoneScroll[0], "Type hint")
	require.Len(t, desktopScroll, 1)
	require.Contains(t, desktopScroll[0], "Type hint")
	require.NotContains(t, desktopScroll[0], "Tap Hint")

	comms := map[int]string{}
	for _, e := range events.DrainQueuedByTypeForTest(events.Communication{}.Type()) {
		if c, ok := e.(events.Communication); ok && c.CommType == "broadcast" && c.Name == "Tip" {
			comms[c.TargetUserId] = c.Message
		}
	}
	require.Equal(t, "Stuck? Tap Hint.", comms[9330])
	require.Equal(t, "Stuck? Type hint.", comms[9331])
}
