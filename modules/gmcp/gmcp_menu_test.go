package gmcp

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/keywords"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/spells"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// menuTestUser seeds one user. When gmcpOn is set the user has negotiated GMCP.
func menuTestUser(t *testing.T, userId int, connId uint64, gmcpOn bool) *users.UserRecord {
	t.Helper()
	u := users.NewTestUser(userId, "menuuser", "Menuuser", connId)
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{userId: u}))
	if gmcpOn {
		gmcpModule.cache.Add(connId, GMCPSettings{GMCPAccepted: true, HelloReceived: true})
		t.Cleanup(func() { gmcpModule.cache.Remove(connId) })
	}
	events.DrainQueuedByTypeForTest(`GMCPOut`)
	events.DrainQueuedByTypeForTest(`MenuChanged`)
	events.DrainQueuedByTypeForTest(`Input`)
	t.Cleanup(func() {
		events.DrainQueuedByTypeForTest(`GMCPOut`)
		events.DrainQueuedByTypeForTest(`MenuChanged`)
		events.DrainQueuedByTypeForTest(`Input`)
	})
	return u
}

func drainGMCPOut(t *testing.T) []GMCPOut {
	t.Helper()
	var out []GMCPOut
	for _, e := range events.DrainQueuedByTypeForTest(`GMCPOut`) {
		out = append(out, e.(GMCPOut))
	}
	return out
}

func TestMenuChanged_PushesCharMenuToAGMCPClient(t *testing.T) {
	u := menuTestUser(t, 9821, 98821, true)

	for _, open := range []bool{true, false} {
		menuChangedHandler(events.MenuChanged{UserId: u.UserId, Open: open})
		sent := drainGMCPOut(t)
		require.Len(t, sent, 1)
		require.Equal(t, u.UserId, sent[0].UserId)
		require.Equal(t, `Char.Menu`, sent[0].Module)
		require.Equal(t, map[string]bool{"open": open}, sent[0].Payload)
	}
}

// internal/users queues MenuChanged and then the menu text. The Char.Menu frame
// the handler queues must pop before that text, or a client trigger matching
// the text fires before it knows a menu is open (#375).
func TestMenuChanged_FrameIsDispatchedBeforeTheMenuText(t *testing.T) {
	u := menuTestUser(t, 9825, 98825, true)
	events.DrainQueuedByTypeForTest(`Message`)
	t.Cleanup(func() { events.DrainQueuedByTypeForTest(`Message`) })

	events.AddToQueue(events.MenuChanged{UserId: u.UserId, Open: true})
	events.AddToQueue(events.Message{UserId: u.UserId, Text: "1. First\n2. Second"})

	// Run the first pop the way ProcessEvents would: MenuChanged is handled
	// before the Message, and the handler queues the frame.
	// Other tests may leave unrelated events queued; look only at ours.
	ours := func() []string {
		var order []string
		for _, ty := range events.QueuedTypesInOrderForTest() {
			if ty == `MenuChanged` || ty == `Message` || ty == `GMCPOut` {
				order = append(order, ty)
			}
		}
		return order
	}
	require.Equal(t, []string{`MenuChanged`, `Message`}, ours())
	for _, e := range events.DrainQueuedByTypeForTest(`MenuChanged`) {
		menuChangedHandler(e)
	}

	require.Equal(t, []string{`GMCPOut`, `Message`}, ours(),
		"Char.Menu open must pop ahead of the menu text")
}

// Every Char.Menu frame shares one priority, so a spawn re-push and a later
// close keep their queue order and the client cannot be left stale-open. A
// Message queued before the spawn push is the marker: both frames must pop
// ahead of it (a priority-0 spawn frame would pop after it).
func TestPlayerSpawn_FrameSharesTheMenuChangedPriority(t *testing.T) {
	u := menuTestUser(t, 9826, 98826, true)
	events.DrainQueuedByTypeForTest(`Message`)
	t.Cleanup(func() {
		events.DrainQueuedByTypeForTest(`Message`)
		menuSpawnPendingMu.Lock()
		menuSpawnPending = map[int]struct{}{}
		menuSpawnPendingMu.Unlock()
	})
	u.StartPrompt(`test`, ``)
	events.DrainQueuedByTypeForTest(`GMCPOut`)
	events.DrainQueuedByTypeForTest(`MenuChanged`)

	events.AddToQueue(events.Message{UserId: u.UserId, Text: "marker"})
	menuPlayerSpawnHandler(events.PlayerSpawn{UserId: u.UserId})
	menuChangedHandler(events.MenuChanged{UserId: u.UserId, Open: false})

	var order []string
	for _, ty := range events.QueuedTypesInOrderForTest() {
		if ty == `Message` || ty == `GMCPOut` {
			order = append(order, ty)
		}
	}
	require.Equal(t, []string{`GMCPOut`, `GMCPOut`, `Message`}, order)
}

func TestMenuChanged_SendsNothingWithoutGMCPOrUser(t *testing.T) {
	u := menuTestUser(t, 9822, 98822, false)

	menuChangedHandler(events.MenuChanged{UserId: u.UserId, Open: true})
	require.Empty(t, drainGMCPOut(t), "a client without GMCP is never pushed")

	menuChangedHandler(events.MenuChanged{UserId: 0, Open: true})
	require.Empty(t, drainGMCPOut(t), "UserId 0 is ignored")

	menuChangedHandler(events.MenuChanged{UserId: 9899, Open: true})
	require.Empty(t, drainGMCPOut(t), "an unknown user is ignored")
}

// While a prompt is open a queued Char.Action.Try is answered "deferred" and
// the command is not run; with nothing open the same call is not deferred.
func TestActionTry_DefersWhileAPromptIsOpen(t *testing.T) {
	u := menuTestUser(t, 9823, 98823, true)
	try := func() {
		(&GMCPModule{}).handleCharOp(GMCPCharOp{
			ConnectionId: 98823,
			Command:      `Char.Action.Try`,
			Payload:      []byte(`{"id":7,"cmd":"look"}`),
		})
	}

	u.StartPrompt(`test`, ``)
	require.True(t, u.MenuOrPromptOpen())
	events.DrainQueuedByTypeForTest(`GMCPOut`)
	events.DrainQueuedByTypeForTest(`Input`)

	try()
	var result *GMCPAction_Result
	for _, o := range drainGMCPOut(t) {
		if o.Module == `Char.Action.Result` {
			r := o.Payload.(GMCPAction_Result)
			result = &r
		}
	}
	require.NotNil(t, result, "the Try must be answered")
	require.Equal(t, 7, result.Id)
	require.Equal(t, "deferred", result.Status)
	require.Equal(t, "menu open", result.Reason)
	require.Empty(t, events.DrainQueuedByTypeForTest(`Input`), "the command must not run")

	// With nothing open the same call reaches ActionReadiness and gets a real
	// reply that is not the menu deferral. That needs a room and keyword aliases.
	t.Cleanup(keywords.SeedKeywordsForTest())
	const roomId = 9823
	t.Cleanup(rooms.SeedRoomsForTest(
		map[int]*rooms.Room{roomId: {RoomId: roomId}},
		map[string]*rooms.ZoneConfig{}))
	u.Character.RoomId = roomId
	u.ClearPrompt()
	require.False(t, u.MenuOrPromptOpen())
	events.DrainQueuedByTypeForTest(`GMCPOut`)
	events.DrainQueuedByTypeForTest(`Input`)

	try()
	result = nil
	for _, o := range drainGMCPOut(t) {
		if o.Module == `Char.Action.Result` {
			r := o.Payload.(GMCPAction_Result)
			result = &r
		}
	}
	require.NotNil(t, result, "a Try with no menu open must still be answered")
	require.Equal(t, 7, result.Id)
	require.NotEqual(t, "deferred", result.Status)
	require.NotEqual(t, "menu open", result.Reason)
}

// A reconnect reuses the user record, so an open prompt survives it. The fresh
// client starts unpaused and must be told: once at spawn, once next round for a
// web client whose GMCP hello raced the login burst.
func TestPlayerSpawn_ResendsAnOpenMenuToAReturningClient(t *testing.T) {
	u := menuTestUser(t, 9824, 98824, true)
	t.Cleanup(func() { menuSpawnPending = map[int]struct{}{} })

	menuPlayerSpawnHandler(events.PlayerSpawn{UserId: u.UserId})
	require.Empty(t, drainGMCPOut(t), "nothing open, nothing to resend")
	menuNewRoundHandler(events.NewRound{})
	require.Empty(t, drainGMCPOut(t))

	u.StartPrompt(`test`, ``)
	events.DrainQueuedByTypeForTest(`GMCPOut`)

	menuPlayerSpawnHandler(events.PlayerSpawn{UserId: u.UserId})
	sent := drainGMCPOut(t)
	require.Len(t, sent, 1)
	require.Equal(t, `Char.Menu`, sent[0].Module)
	require.Equal(t, map[string]bool{"open": true}, sent[0].Payload)

	menuNewRoundHandler(events.NewRound{})
	require.Len(t, drainGMCPOut(t), 1, "one re-push next round")
	menuNewRoundHandler(events.NewRound{})
	require.Empty(t, drainGMCPOut(t), "the re-push happens once")
}

// Plan 3g-1: Char.Action.Try echoes seq, sets PauseStaleness on menu/asleep/queue-full,
// and sets Spell on fired casts (including through user aliases).
func TestActionTry_SeqPauseStalenessAndSpell(t *testing.T) {
	u := menuTestUser(t, 9824, 98824, true)
	t.Cleanup(keywords.SeedKeywordsForTest())
	const roomId = 9824
	t.Cleanup(rooms.SeedRoomsForTest(
		map[int]*rooms.Room{roomId: {RoomId: roomId}},
		map[string]*rooms.ZoneConfig{}))
	u.Character.RoomId = roomId

	try := func(payload string) *GMCPAction_Result {
		events.DrainQueuedByTypeForTest(`GMCPOut`)
		events.DrainQueuedByTypeForTest(`Input`)
		(&GMCPModule{}).handleCharOp(GMCPCharOp{
			ConnectionId: 98824,
			Command:      `Char.Action.Try`,
			Payload:      []byte(payload),
		})
		for _, o := range drainGMCPOut(t) {
			if o.Module == `Char.Action.Result` {
				r := o.Payload.(GMCPAction_Result)
				return &r
			}
		}
		return nil
	}

	// Menu open -> deferred, PauseStaleness true, seq echoed.
	u.StartPrompt(`test`, ``)
	r := try(`{"id":7,"seq":42,"cmd":"look"}`)
	require.NotNil(t, r)
	require.Equal(t, 42, r.Seq)
	require.Equal(t, "deferred", r.Status)
	require.True(t, r.PauseStaleness)
	u.ClearPrompt()

	// Free -> fired, seq echoed.
	r = try(`{"id":7,"seq":43,"cmd":"look"}`)
	require.NotNil(t, r)
	require.Equal(t, 43, r.Seq)
	require.Equal(t, "fired", r.Status)
	require.False(t, r.PauseStaleness)

	// Direct and aliased cast -> fired with resolved Spell on wire (BAR A-010).
	t.Cleanup(spells.SeedSpellsForTest(map[string]*spells.SpellData{
		"ward": {SpellId: "ward", Name: "Ward", Schools: []string{spells.SchoolEnhancement}},
	}))
	u.Character.SetSkill(string(skills.Spellcasting), 1)
	u.Character.LearnSpell("ward")
	u.Aliases = map[string]string{"w": "cast ward self"}

	r = try(`{"id":7,"seq":44,"cmd":"cast ward self"}`)
	require.NotNil(t, r)
	require.Equal(t, "fired", r.Status)
	require.Equal(t, "ward", r.Spell)

	r = try(`{"id":7,"seq":45,"cmd":"w"}`)
	require.NotNil(t, r)
	require.Equal(t, "fired", r.Status)
	require.Equal(t, "ward", r.Spell)

	// Asleep -> deferred with PauseStaleness true (BAR A-010).
	t.Cleanup(conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		15: {ConditionId: 15, Name: "Sleeping", TriggerCount: 1000000, Flags: []conditions.Flag{conditions.Sleeping}},
	}))
	require.NoError(t, u.Character.AddCondition(15, false))
	r = try(`{"id":7,"seq":46,"cmd":"look"}`)
	require.NotNil(t, r)
	require.Equal(t, 46, r.Seq)
	require.Equal(t, "deferred", r.Status)
	require.Equal(t, "asleep", r.Reason)
	require.True(t, r.PauseStaleness)
}
