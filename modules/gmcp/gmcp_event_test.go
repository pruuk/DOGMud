package gmcp

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

func putOnWebGMCP(t *testing.T, connId uint64) {
	t.Helper()
	connections.RegisterTestWebsocketConnection(connId)
	t.Cleanup(func() { connections.UnregisterTestConnection(connId) })
	web := GMCPSettings{GMCPAccepted: true, HelloReceived: true}
	web.Client.Name = `WebClient`
	gmcpModule.cache.Add(connId, web)
	t.Cleanup(func() { gmcpModule.cache.Remove(connId) })
}

func drainCharEvents(userId int) []GMCPEventPayload {
	var out []GMCPEventPayload
	for _, e := range events.DrainQueuedByTypeForTest(`GMCPOut`) {
		o, ok := e.(GMCPOut)
		if !ok || o.UserId != userId || o.Module != `Char.Event` {
			continue
		}
		if p, ok := o.Payload.(GMCPEventPayload); ok {
			out = append(out, p)
		}
	}
	return out
}

func TestGMCPEvent_ConditionEnded_DroppedBuffTriggerAndSecrecyGate(t *testing.T) {
	const (
		condWard      = 9401
		condTriggered = 9402
		condUnrelated = 9403
		condSecret    = 9404
	)
	restoreConds := conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		condWard:      {ConditionId: condWard, Name: "Conviction Ward", TriggerCount: 5, RoundInterval: 1},
		condTriggered: {ConditionId: condTriggered, Name: "Eagle Eye", TriggerCount: 5, RoundInterval: 1},
		condUnrelated: {ConditionId: condUnrelated, Name: "Wet", TriggerCount: 5, RoundInterval: 1},
		condSecret:    {ConditionId: condSecret, Name: "Secret Mark", Secret: true, TriggerCount: 5, RoundInterval: 1},
	})
	t.Cleanup(restoreConds)

	events.DrainQueuedByTypeForTest(`GMCPOut`)
	t.Cleanup(func() { events.DrainQueuedByTypeForTest(`GMCPOut`) })

	// Desktop web client (websocket + GMCP, NO touch deck reported — D3).
	u := users.NewTestUser(99401, "evuser", "EvUser", 99401)
	u.Triggers = []users.UserTrigger{
		{Id: 1, Name: "Renew Eagle", Source: "condition-ended", Key: "9402", ThenCmds: "cast eagle", Enabled: true},
		// Even if a player somehow stored a trigger matching a secret condition ID,
		// Char.Event MUST suppress it (A-002, D4).
		{Id: 2, Name: "Probe Secret", Source: "condition-ended", Key: "9404", ThenCmds: "say leaked", Enabled: true},
	}
	// Non-websocket user (telnet/Mudlet with GMCP enabled, not websocket).
	telnet := users.NewTestUser(99402, "telnetuser", "TelnetUser", 99402)

	restoreUsers := users.SeedUsersForTest(map[int]*users.UserRecord{
		u.UserId:      u,
		telnet.UserId: telnet,
	})
	t.Cleanup(restoreUsers)

	putOnWebGMCP(t, u.ConnectionId())
	gmcpModule.cache.Add(telnet.ConnectionId(), GMCPSettings{GMCPAccepted: true, HelloReceived: true})
	t.Cleanup(func() { gmcpModule.cache.Remove(telnet.ConnectionId()) })

	mod := GMCPEventModule{}
	mod.onConditionsEnded(events.ConditionsEnded{
		UserId: u.UserId,
		Round:  100,
		Ended: []events.EndedCondition{
			{ConditionId: condWard, DroppedBuff: true},
			{ConditionId: condTriggered, DroppedBuff: false},
			{ConditionId: condUnrelated, DroppedBuff: false},
			{ConditionId: condSecret, DroppedBuff: true}, // even if DroppedBuff were set, upfront gate blocks it
			{ConditionId: 999999, DroppedBuff: true},     // unknown spec
		},
	})
	got := drainCharEvents(u.UserId)
	require.Len(t, got, 2)
	require.Equal(t, GMCPEventPayload{Kind: "condition-ended", Name: "Conviction Ward", Ref: "9401"}, got[0])
	require.Equal(t, GMCPEventPayload{Kind: "condition-ended", Name: "Eagle Eye", Ref: "9402"}, got[1])

	// Non-websocket connection receives nothing.
	mod.onConditionsEnded(events.ConditionsEnded{
		UserId: telnet.UserId,
		Round:  100,
		Ended:  []events.EndedCondition{{ConditionId: condWard, DroppedBuff: true}},
	})
	require.Empty(t, drainCharEvents(telnet.UserId))
}

func TestGMCPEvent_CorpseCreated_SightGatesAndANSIStripping(t *testing.T) {
	events.DrainQueuedByTypeForTest(`GMCPOut`)
	t.Cleanup(func() { events.DrainQueuedByTypeForTest(`GMCPOut`) })

	mod := GMCPEventModule{}

	// 1. SightFull (bright room): receives ANSI-stripped corpse name.
	fullViewer, fullRoom := exitsFixture(t, 100)
	require.Equal(t, messaging.SightFull, messaging.ParticipantSight(fullViewer.Character, fullRoom))
	putOnWebGMCP(t, fullViewer.ConnectionId())
	mod.onCorpseCreated(events.CorpseCreated{
		RoomId:        fullRoom.RoomId,
		Serial:        42,
		MobId:         7,
		CorpseName:    `<ansi fg="mobname">a goblin husk</ansi>`,
		CharacterName: "Goblin",
		KillerUserIds: []int{fullViewer.UserId},
	})
	require.Equal(t, []GMCPEventPayload{
		{Kind: "corpse", Name: "a goblin husk", Ref: "corpse!42"},
	}, drainCharEvents(fullViewer.UserId))

	// Out-of-room player receives nothing.
	fullViewer.Character.RoomId = fullRoom.RoomId + 999
	mod.onCorpseCreated(events.CorpseCreated{
		RoomId:        fullRoom.RoomId,
		Serial:        43,
		MobId:         7,
		CorpseName:    "a goblin husk",
		CharacterName: "Goblin",
		KillerUserIds: []int{fullViewer.UserId},
	})
	require.Empty(t, drainCharEvents(fullViewer.UserId), "player who left the room must not receive corpse Char.Event")

	// 2. SightShapes (dim room): receives generic "a corpse" (P30).
	shapesViewer, shapesRoom := exitsFixture(t, 30)
	require.Equal(t, messaging.SightShapes, messaging.ParticipantSight(shapesViewer.Character, shapesRoom))
	putOnWebGMCP(t, shapesViewer.ConnectionId())
	mod.onCorpseCreated(events.CorpseCreated{
		RoomId:        shapesRoom.RoomId,
		Serial:        44,
		MobId:         7,
		CorpseName:    "a goblin husk",
		CharacterName: "Goblin",
		KillerUserIds: []int{shapesViewer.UserId},
	})
	require.Equal(t, []GMCPEventPayload{
		{Kind: "corpse", Name: "a corpse", Ref: "corpse!44"},
	}, drainCharEvents(shapesViewer.UserId))

	// 3. SightNone (pitch-dark room): suppressed completely (P30).
	darkViewer, darkRoom := exitsFixture(t, 0)
	require.Equal(t, messaging.SightNone, messaging.ParticipantSight(darkViewer.Character, darkRoom))
	putOnWebGMCP(t, darkViewer.ConnectionId())
	mod.onCorpseCreated(events.CorpseCreated{
		RoomId:        darkRoom.RoomId,
		Serial:        45,
		MobId:         7,
		CorpseName:    "a goblin husk",
		CharacterName: "Goblin",
		KillerUserIds: []int{darkViewer.UserId},
	})
	require.Empty(t, drainCharEvents(darkViewer.UserId), "blind/dark player must not receive corpse Char.Event (P30)")
}
