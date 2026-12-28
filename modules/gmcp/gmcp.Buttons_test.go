package gmcp

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/hooks"
	"github.com/GoMudEngine/GoMud/internal/menu"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/combatphase"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

var testDeck = connections.DeckReport{Reported: true, Rows: 2, Cols: 6, Reserved: []int{}, Touch: true}

var sidewaysDeck = connections.DeckReport{Reported: true, Rows: 5, Cols: 3, Reserved: []int{}, Touch: true}

// putOnDeck makes connId a web client connection that reported deck.
func putOnDeck(t *testing.T, connId uint64, deck connections.DeckReport) {
	t.Helper()
	connections.RegisterTestWebsocketConnection(connId)
	t.Cleanup(func() { connections.UnregisterTestConnection(connId) })
	reportDeck(t, connId, deck)
}

// reportDeck gives the registered connection connId the client settings
// and gmcp cache entry of a web client that reported deck. deckConnection
// reads only these, so any connection, a writable pipe included, becomes a
// deck connection.
func reportDeck(t *testing.T, connId uint64, deck connections.DeckReport) {
	t.Helper()
	connections.UpdateClientSettings(connId, func(cs *connections.ClientSettings) { cs.Deck = deck })
	web := GMCPSettings{GMCPAccepted: true, HelloReceived: true}
	web.Client.Name = `WebClient`
	gmcpModule.cache.Add(connId, web)
	t.Cleanup(func() { gmcpModule.cache.Remove(connId) })
}

// deckViewer is exitsFixture with the viewer on a web client connection that
// reported an upright deck, and no record of Char.Buttons sent to them.
func deckViewer(t *testing.T, lamp int) (*users.UserRecord, *rooms.Room) {
	t.Helper()
	viewer, room := exitsFixture(t, lamp)
	putOnDeck(t, viewer.ConnectionId(), testDeck)
	forgetSentButtons(viewer.UserId)
	t.Cleanup(func() { forgetSentButtons(viewer.UserId) })
	drainButtonEvents()
	t.Cleanup(drainButtonEvents)
	return viewer, room
}

func drainButtonEvents() {
	for _, kind := range []string{`GMCPOut`, `GMCPButtonsUpdate`, `GMCPRoomUpdate`, `Message`, `Input`} {
		events.DrainQueuedByTypeForTest(kind)
	}
	events.DrainQueuedRoomExitsChangedForTest(0)
}

// drainFrames drains every queued GMCPOut and returns userId's payloads by
// module.
func drainFrames(userId int) map[string][]any {
	out := map[string][]any{}
	for _, e := range events.DrainQueuedByTypeForTest(`GMCPOut`) {
		if o, ok := e.(GMCPOut); ok && o.UserId == userId {
			out[o.Module] = append(out[o.Module], o.Payload)
		}
	}
	return out
}

// runQueuedButtonUpdates runs the queued GMCPButtonsUpdate events, as the
// queue would, and counts them.
func runQueuedButtonUpdates() int {
	n := 0
	for _, e := range events.DrainQueuedByTypeForTest(`GMCPButtonsUpdate`) {
		buttonsUpdateHandler(e)
		n++
	}
	return n
}

func watchRounds(n int) {
	for r := 1; r <= n; r++ {
		buttonsWatchHandler(events.NewRound{RoundNumber: uint64(r)})
	}
}

// startDeckFight puts u in a fight with mob 721, and ends the deck's fight
// record for u when the test ends (plan 3c K19: the record lasts until a
// build out of a fight or Forget, so it must not reach the next test).
func startDeckFight(t *testing.T, u *users.UserRecord) {
	t.Helper()
	require.NoError(t, u.Character.CombatPhase.TransitionToEngaging(
		combatphase.EngagingData{Target: state.ActorRef{MobInstanceId: 721}}, state.TransitionReason{}))
	t.Cleanup(func() { buttons.EndFight(u.UserId) })
}

// interactOpens is a test Interact: its level lists "look <ref>" for each
// thing the viewer can see.
func interactOpens(stay bool) buttons.FuncProvider {
	return buttons.FuncProvider{SlotName: buttons.RoleInteract,
		FaceFunc: func(*buttons.Context) (buttons.Face, bool) { return buttons.Face{Label: "Interact", Opens: true}, true },
		LevelFunc: func(ctx *buttons.Context, _ buttons.Descriptor) (buttons.LevelFace, bool) {
			lf := buttons.LevelFace{Stay: stay}
			for _, th := range ctx.Visible().Things {
				lf.Items = append(lf.Items, buttons.Item{Label: th.Name, Ref: th.Ref, Need: messaging.SightShapes, Line: "look " + th.Ref})
			}
			return lf, true
		}}
}

// Section 6 and guard 9: the watcher sends Char.Buttons once, then only when
// it changes; idle rounds send nothing.
func TestButtonsWatch_SendsOnceThenOnlyOnChange(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	watchRounds(1)
	tops := drainFrames(viewer.UserId)[`Char.Buttons`]
	require.Len(t, tops, 1, "never sent is due")
	top := tops[0].(buttons.Top)
	require.Equal(t, buttons.StateFree, top.State)
	require.False(t, top.Reset)
	require.NotEmpty(t, top.Top, "the movement cells (decision A1)")
	watchRounds(10)
	require.Empty(t, drainFrames(viewer.UserId)[`Char.Buttons`], "no Char.Buttons across idle rounds")
	// A new face in the Items cell (plan 3b-2c) is a change: a test
	// provider takes the cell over with a label of its own.
	t.Cleanup(buttons.RegisterForTest(buttons.FuncProvider{SlotName: buttons.RoleItems,
		FaceFunc: func(*buttons.Context) (buttons.Face, bool) { return buttons.Face{Label: "Things", Opens: true}, true }}))
	watchRounds(1)
	require.Len(t, drainFrames(viewer.UserId)[`Char.Buttons`], 1, "a new face in the Items cell is a change")
}

// Section 6: only a web client connection that reported a showing deck of a
// known shape gets Char.Buttons; telnet, Mudlet and the AI port never do.
func TestButtonsWatch_OnlyDeckConnections(t *testing.T) {
	for name, change := range map[string]func(connId uint64){
		"a telnet GMCP client": func(connId uint64) {
			gmcpModule.cache.Add(connId, GMCPSettings{GMCPAccepted: true, HelloReceived: true})
		},
		"no deck reported": func(connId uint64) {
			connections.UpdateClientSettings(connId, func(cs *connections.ClientSettings) { cs.Deck = connections.DeckReport{} })
		},
		"the deck hidden": func(connId uint64) {
			connections.UpdateClientSettings(connId, func(cs *connections.ClientSettings) { cs.Deck.Touch = false })
		},
		"a shape with no layout": func(connId uint64) {
			connections.UpdateClientSettings(connId, func(cs *connections.ClientSettings) { cs.Deck.Rows = 3 })
		},
	} {
		t.Run(name, func(t *testing.T) {
			viewer, _ := deckViewer(t, 60)
			change(viewer.ConnectionId())
			watchRounds(2)
			require.Empty(t, drainFrames(viewer.UserId)[`Char.Buttons`])
		})
	}
}

// P2: a state change expires the open level and the top goes out with
// reset.
func TestButtonsWatch_AStateChangeExpiresTheLevelAndResets(t *testing.T) {
	viewer, room := deckViewer(t, 60)
	t.Cleanup(buttons.RegisterForTest(interactOpens(false)))
	watchRounds(1)
	drainFrames(viewer.UserId)
	res := buttons.Open(buttons.NewContext(viewer, room), buttons.RoleId(viewer.UserId, buttons.RoleInteract), 3, false)
	require.False(t, res.Reset, "premise: a level is open")
	startDeckFight(t, viewer)
	watchRounds(1)
	tops := drainFrames(viewer.UserId)[`Char.Buttons`]
	require.Len(t, tops, 1)
	require.True(t, tops[0].(buttons.Top).Reset)
	require.Equal(t, buttons.StateCombat, tops[0].(buttons.Top).State)
	_, open := buttons.OpenLevelState(viewer.UserId)
	require.False(t, open)
}

// P2: a room change (a move, follow, flee, summon, respawn) expires an open
// level and sends reset; with no level open it sends nothing; a creature's
// move refreshes deck viewers in the affected rooms without resetting an open
// level, and does nothing for unrelated rooms.
func TestButtonsRoomChange_ResetsAnOpenLevel(t *testing.T) {
	viewer, room := deckViewer(t, 60)
	t.Cleanup(buttons.RegisterForTest(interactOpens(false)))
	buttons.Open(buttons.NewContext(viewer, room), buttons.RoleId(viewer.UserId, buttons.RoleInteract), 1, false)
	buttonsRoomChangeHandler(events.RoomChange{UserId: viewer.UserId, FromRoomId: 9720, ToRoomId: 9721})
	require.Equal(t, 1, runQueuedButtonUpdates())
	tops := drainFrames(viewer.UserId)[`Char.Buttons`]
	require.Len(t, tops, 1)
	require.True(t, tops[0].(buttons.Top).Reset)
	buttonsRoomChangeHandler(events.RoomChange{UserId: viewer.UserId, FromRoomId: 9721, ToRoomId: 9720})
	require.Equal(t, 0, runQueuedButtonUpdates(), "no level open")

	// A mob moving out of the viewer's room refreshes top buttons without
	// resetting an open level; a mob moving between unrelated rooms queues nothing.
	buttons.Open(buttons.NewContext(viewer, room), buttons.RoleId(viewer.UserId, buttons.RoleInteract), 2, false)
	buttonsRoomChangeHandler(events.RoomChange{MobInstanceId: 721, FromRoomId: 9720, ToRoomId: 9721})
	require.Equal(t, 1, runQueuedButtonUpdates())
	_, stillOpen := buttons.OpenLevelState(viewer.UserId)
	require.True(t, stillOpen, "a creature's move must not reset the player's open level")
	buttonsRoomChangeHandler(events.RoomChange{MobInstanceId: 721, FromRoomId: 9721, ToRoomId: 9722})
	require.Equal(t, 0, runQueuedButtonUpdates(), "unrelated rooms queue nothing")
}

// P7 and D40: a new deck (a rotation, a reconnect) drops the open level and
// sends the top again, with reset, for the new grid; the same deck again
// does nothing.
func TestButtonsDeckChange_ResetsForTheNewGrid(t *testing.T) {
	viewer, room := deckViewer(t, 60)
	t.Cleanup(buttons.RegisterForTest(interactOpens(false)))
	watchRounds(1)
	drainFrames(viewer.UserId)
	buttons.Open(buttons.NewContext(viewer, room), buttons.RoleId(viewer.UserId, buttons.RoleInteract), 1, false)
	report := GMCPClientDisplay{ConnectionId: viewer.ConnectionId(),
		Payload: []byte(`{"deck":{"rows":5,"cols":3,"reserved":[14],"touch":true}}`)}
	clientDisplayHandler(report)
	require.Equal(t, 1, runQueuedButtonUpdates())
	tops := drainFrames(viewer.UserId)[`Char.Buttons`]
	require.Len(t, tops, 1)
	top := tops[0].(buttons.Top)
	require.True(t, top.Reset)
	west := false
	for _, b := range top.Top {
		if b.Id == "m4" {
			west = b.Cell == 3
		}
	}
	require.True(t, west, "west sits in the sideways T's cell 3")
	_, open := buttons.OpenLevelState(viewer.UserId)
	require.False(t, open)
	clientDisplayHandler(report)
	require.Equal(t, 0, runQueuedButtonUpdates(), "the same deck again changes nothing")
}

// A player who leaves is sent a clearing Char.Buttons frame (#988) and
// forgotten so the next login is sent the top again.
func TestButtonsDespawn_ForgetsWhatWasSent(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	watchRounds(1)
	drainFrames(viewer.UserId)
	buttonsDespawnHandler(events.PlayerDespawn{UserId: viewer.UserId, RoomId: 9720})
	cleared := drainFrames(viewer.UserId)[`Char.Buttons`]
	require.Len(t, cleared, 1, "despawn sends a clearing Char.Buttons frame")
	top := cleared[0].(buttons.Top)
	require.Empty(t, top.State)
	require.True(t, top.Reset)
	watchRounds(1)
	require.Len(t, drainFrames(viewer.UserId)[`Char.Buttons`], 1)
}

// #988: spawning into the world (including The Void) queues an immediate
// Char.Buttons update so the deck opens right away without waiting a round.
func TestButtonsPlayerSpawn_QueuesImmediateUpdate(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	events.DrainQueuedByTypeForTest(`GMCPButtonsUpdate`)
	drainFrames(viewer.UserId)
	buttonsPlayerSpawnHandler(events.PlayerSpawn{UserId: viewer.UserId})
	require.Equal(t, 1, runQueuedButtonUpdates())
	tops := drainFrames(viewer.UserId)[`Char.Buttons`]
	require.Len(t, tops, 1)
	require.NotEmpty(t, tops[0].(buttons.Top).State)
}

func TestButtons_MobRoomChangeAndMobDeathQueueUpdates(t *testing.T) {
	_, room := deckViewer(t, 60)
	events.DrainQueuedByTypeForTest(`GMCPButtonsUpdate`)

	buttonsRoomChangeHandler(events.RoomChange{MobInstanceId: 777, FromRoomId: 99999, ToRoomId: room.RoomId})
	require.Equal(t, 1, runQueuedButtonUpdates(), "mob entering viewer's room queues a Char.Buttons check")

	buttonsMobDeathHandler(events.MobDeath{InstanceId: 777, RoomId: room.RoomId})
	require.Equal(t, 1, runQueuedButtonUpdates(), "mob dying in viewer's room queues a Char.Buttons check")
}

// Review note: a shortcut provider that shows a face with no Key makes
// buttons.ShortcutId panic on purpose. One player's provider must not take
// the round down for everyone: the player is skipped, the others are sent.
func TestButtonsWatch_AProviderPanicSkipsThatPlayerOnly(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	connections.UpdateClientSettings(viewer.ConnectionId(), func(cs *connections.ClientSettings) { cs.Deck = sidewaysDeck })
	putOnDeck(t, 97723, sidewaysDeck)
	kesh := users.GetByUserId(9723)
	require.NotNil(t, kesh)
	forgetSentButtons(kesh.UserId)
	t.Cleanup(func() { forgetSentButtons(kesh.UserId) })
	t.Cleanup(buttons.RegisterForTest(buttons.FuncProvider{SlotName: buttons.CellShortcut1, KindName: `contextual`,
		FaceFunc: func(ctx *buttons.Context) (buttons.Face, bool) {
			if ctx.User.UserId == viewer.UserId {
				return buttons.Face{Label: "Bad"}, true // no Key: ShortcutId panics
			}
			return buttons.Face{Label: "Good", Key: "good"}, true
		}}))
	require.NotPanics(t, func() { watchRounds(1) })
	// One drain of the same round, both players: a recover around the whole
	// loop would also have skipped whoever came after the panic.
	byUser := map[int]int{}
	for _, e := range events.DrainQueuedByTypeForTest(`GMCPOut`) {
		if o, ok := e.(GMCPOut); ok && o.Module == `Char.Buttons` {
			byUser[o.UserId]++
		}
	}
	require.Zero(t, byUser[viewer.UserId], "the player whose provider panicked is skipped")
	require.Equal(t, 1, byUser[kesh.UserId], "the other player is sent theirs in that same round")
	drainButtonEvents()
	watchRounds(1)
	require.Empty(t, drainFrames(viewer.UserId)[`Char.Buttons`], "and again next round, still without taking anyone down")
	buttonsUpdateHandler(GMCPButtonsUpdate{UserId: viewer.UserId, Reset: true})
	require.Empty(t, drainFrames(viewer.UserId)[`Char.Buttons`], "a queued update is contained too")
	forgetSentButtons(kesh.UserId)
	watchRounds(1)
	require.Len(t, drainFrames(kesh.UserId)[`Char.Buttons`], 1, "the other player is still sent theirs")
}

// A reconnect reuses the user record and its last-sent signature, and the
// client's Client.Display came before login (user id 0), so only the spawn
// can make the fresh client be sent the top again.
func TestButtonsSpawn_ResendsTheTopToAReturningClient(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	watchRounds(1)
	require.Len(t, drainFrames(viewer.UserId)[`Char.Buttons`], 1)
	watchRounds(1)
	require.Empty(t, drainFrames(viewer.UserId)[`Char.Buttons`], "premise: unchanged, so nothing is sent")
	buttonsPlayerSpawnHandler(events.PlayerSpawn{UserId: viewer.UserId, ConnectionId: viewer.ConnectionId()})
	watchRounds(1)
	require.Len(t, drainFrames(viewer.UserId)[`Char.Buttons`], 1, "the new connection is sent the top")
}

// A spawn also drops an open level: the new client does not hold it.
func TestButtonsSpawn_ExpiresAnOpenLevel(t *testing.T) {
	viewer, room := deckViewer(t, 60)
	t.Cleanup(buttons.RegisterForTest(interactOpens(false)))
	buttons.Open(buttons.NewContext(viewer, room), buttons.RoleId(viewer.UserId, buttons.RoleInteract), 1, false)
	buttonsPlayerSpawnHandler(events.PlayerSpawn{UserId: viewer.UserId})
	_, open := buttons.OpenLevelState(viewer.UserId)
	require.False(t, open)
}

// A provider that keeps panicking is logged once for that failure, not every
// round, and again when it fails differently or has worked in between.
func TestButtonsFailure_LogsOncePerChange(t *testing.T) {
	const uid = 99001
	t.Cleanup(func() { buttonsFailureForget(uid) })
	require.True(t, buttonsFailureNew(uid, buttonsSiteTop, "boom"), "the first failure is logged")
	require.False(t, buttonsFailureNew(uid, buttonsSiteTop, "boom"), "the same failure again is not")
	require.True(t, buttonsFailureNew(uid, buttonsSiteTop, "other"), "a different one is")
	buttonsFailureOK(uid, buttonsSiteTop)
	require.True(t, buttonsFailureNew(uid, buttonsSiteTop, "other"), "after a good round it is logged again")
}

// Review (#779): a panic whose text carries a changing number (a round
// counter, an id) is the same failure each time, so the round watcher logs
// it once; a panic value of another type is a different failure.
func TestButtonsFailure_ANumberInThePanicTextIsTheSameFailure(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	t.Cleanup(func() { buttonsFailureForget(viewer.UserId) })
	round := 0
	t.Cleanup(buttons.RegisterForTest(buttons.FuncProvider{SlotName: buttons.RoleAttack,
		FaceFunc: func(*buttons.Context) (buttons.Face, bool) {
			round++
			panic(fmt.Sprintf("attack face broke in round %d", round))
		}}))
	watchRounds(2)
	require.Equal(t, 2, round, "premise: the provider panicked each round")
	require.False(t, buttonsFailureNew(viewer.UserId, buttonsSiteTop, "attack face broke in round 31"),
		"the same failure with another number is not new")
	require.True(t, buttonsFailureNew(viewer.UserId, buttonsSiteTop, errors.New("attack face broke in round 31")),
		"a panic value of another type is")
}

// A hex address in the panic text (a pointer, a nil dereference's address)
// changes every run and must not make a new failure.
func TestButtonsFailure_AChangingHexAddressIsTheSameFailure(t *testing.T) {
	const uid = 99003
	t.Cleanup(func() { buttonsFailureForget(uid) })
	require.True(t, buttonsFailureNew(uid, buttonsSiteTop, "bad pointer at 0xc000a1b2 in face"))
	require.False(t, buttonsFailureNew(uid, buttonsSiteTop, "bad pointer at 0xc000ffd0 in face"),
		"another address is the same failure")
	require.True(t, buttonsFailureNew(uid, buttonsSiteTop, "bad pointer at 0xc000a1b2 in line"),
		"other words are not")
}

// The record is kept per site: a success at one site does not re-arm another
// site's failure, and a despawn forgets every site.
func TestButtonsFailure_ASuccessClearsOnlyItsOwnSite(t *testing.T) {
	const uid = 99002
	t.Cleanup(func() { buttonsFailureForget(uid) })
	const open = `open role interact`
	require.True(t, buttonsFailureNew(uid, open, "boom"))
	require.True(t, buttonsFailureNew(uid, buttonsSiteTop, "boom"), "the same text at another site is its own failure")
	buttonsFailureOK(uid, buttonsSiteTop)
	buttonsFailureOK(uid, `open role attack`)
	require.False(t, buttonsFailureNew(uid, open, "boom"), "a success elsewhere leaves this site's record")
	buttonsDespawnHandler(events.PlayerDespawn{UserId: uid})
	require.True(t, buttonsFailureNew(uid, open, "boom"), "a despawn forgets every site")
}

// The web client reads these field names (section 6).
func TestWireFreeze_ButtonsFieldNames(t *testing.T) {
	keysOf := func(v any) map[string]any {
		b, err := json.Marshal(v)
		require.NoError(t, err)
		m := map[string]any{}
		require.NoError(t, json.Unmarshal(b, &m))
		return m
	}
	for _, k := range []string{"state", "top", "reset"} {
		require.Contains(t, keysOf(buttons.Top{}), k)
	}
	require.Contains(t, keysOf(buttons.Top{Note: "Type your answer"}), "note")
	require.NotContains(t, keysOf(buttons.Top{}), "note", "no note, no key")
	for _, k := range []string{"id", "cell", "label", "aria", "icon", "kind", "home", "dim", "long", "opens", "longOpens", "pin"} {
		require.Contains(t, keysOf(buttons.Button{}), k)
	}
	require.Contains(t, keysOf(buttons.Button{Plain: true}), "plain", "plan 3c O6, K21")
	require.NotContains(t, keysOf(buttons.Button{}), "plain", "a button drawn as before sends no key")
	require.Contains(t, keysOf(buttons.Button{Health: 1}), "health", "the Health tab's slot (plan 3c, owner UNIFY rule)")
	require.NotContains(t, keysOf(buttons.Button{}), "health", "a button not on the Health tab sends no key")
	require.Contains(t, keysOf(buttons.Button{Flee: true}), "flee", "the Map tab finds Flee by it (plan 3c K17)")
	require.NotContains(t, keysOf(buttons.Button{}), "flee", "any other button sends no key")
	require.Contains(t, keysOf(buttons.Top{Side: []buttons.Button{{Id: "x"}}}), "side", "plan 3c O3, K29")
	require.NotContains(t, keysOf(buttons.Top{}), "side", "a top with nothing beside it sends no key")
	for _, k := range []string{"seq", "parent", "back", "items", "more", "stay", "state", "room"} {
		require.Contains(t, keysOf(buttons.Level{}), k)
	}
}

// openTestTalk opens a talk list of n topics ("Topic number 1" on, ids t1
// on) with Leave on u, as dialogue builds one, and drains what opening it
// queued.
func openTestTalk(t *testing.T, u *users.UserRecord, n int) {
	t.Helper()
	m := menu.Menu{Heading: "Talking with the Grave Wight", Leave: "Leave"}
	for i := 1; i <= n; i++ {
		m.Entries = append(m.Entries, menu.Entry{Id: fmt.Sprintf("t%d", i), Label: fmt.Sprintf("Topic number %d", i)})
	}
	_, opened := u.OpenMenu(m, menu.Session{})
	require.True(t, opened, "premise: the talk opened")
	t.Cleanup(func() { u.CloseMenu(menu.CloseLeft) })
	events.DrainQueuedMenuChangedForTest(u.UserId)
	events.DrainQueuedMessagesForTest(u.UserId)
}

// deckTop is u's top built as the watcher builds it, so its ids are held.
func deckTop(t *testing.T, u *users.UserRecord) buttons.Top {
	t.Helper()
	room := rooms.LoadRoom(u.Character.RoomId)
	require.NotNil(t, room)
	return buttons.BuildTop(buttons.NewContext(u, room))
}

// choiceAt is the button top shows in cell.
func choiceAt(t *testing.T, top buttons.Top, cell int) buttons.Button {
	t.Helper()
	for _, b := range top.Top {
		if b.Cell == cell {
			return b
		}
	}
	t.Fatalf("nothing in cell %d of %+v", cell, top)
	return buttons.Button{}
}

// C9: a choice resolves before the prompt gate and queues the line typing
// would send, bound to the object it answers.
func TestPressButton_AChoiceQueuesItsLineWithItsOwner(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	openTestTalk(t, viewer, 3)
	top := deckTop(t, viewer)
	require.Equal(t, buttons.StateDialogue, top.State)
	require.True(t, pressButton(viewer, choiceAt(t, top, 2).Id))
	got := queuedInputs(viewer.UserId)
	require.Len(t, got, 1)
	require.Equal(t, "2", got[0].InputText)
	require.True(t, got[0].Owner == viewer.AnswerOwner(), "bound to the open talk")
	for _, f := range []events.EventFlag{events.CmdTyped, events.CmdFromClient, events.CmdButton} {
		require.True(t, got[0].Flags.Has(f), "flag %d", f)
	}
}

// R5: a question's choice answers it; a T press still never does (D13).
// The choice shows its number and says its words (owner ruling 1, C29).
func TestPressButton_APromptChoicePassesThePromptGate(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	p, ok := viewer.StartPrompt("guild", "")
	require.True(t, ok)
	t.Cleanup(viewer.ClearPrompt)
	q := p.AskConfirm("Leave the guild?", "Yes", "No")
	top := deckTop(t, viewer)
	require.Equal(t, buttons.StatePrompt, top.State)
	require.Equal(t, [2]string{"1", "1. Yes"}, [2]string{choiceAt(t, top, 1).Label, choiceAt(t, top, 1).Aria})
	require.True(t, pressButton(viewer, choiceAt(t, top, 1).Id))
	got := queuedInputs(viewer.UserId)
	require.Len(t, got, 1)
	require.Equal(t, "1", got[0].InputText)
	require.True(t, got[0].Owner == q.Menu, "P29: bound to the question's menu")
	require.False(t, pressButton(viewer, "m1"), "the T never answers a question")
	require.Empty(t, queuedInputs(viewer.UserId))
}

// C9: a choice of a talk shown again since (a new object, E15) is refused
// at once as stale, and the deck is reset with the new talk's ids.
func TestPressButton_AChoiceForAnOwnerNoLongerOpenIsStale(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	openTestTalk(t, viewer, 3)
	old := choiceAt(t, deckTop(t, viewer), 1).Id
	openTestTalk(t, viewer, 3)
	require.False(t, pressButton(viewer, old))
	require.Empty(t, queuedInputs(viewer.UserId), "never queued")
	msgs := events.DrainQueuedMessagesForTest(viewer.UserId)
	require.Len(t, msgs, 1)
	require.Contains(t, msgs[0], refusal.StaleButtonLine)
	require.Equal(t, 1, runQueuedButtonUpdates(), "the deck is reset")
	tops := drainFrames(viewer.UserId)[`Char.Buttons`]
	require.Len(t, tops, 1)
	require.True(t, tops[0].(buttons.Top).Reset)
	require.NotEqual(t, old, choiceAt(t, tops[0].(buttons.Top), 1).Id, "the reset carries the talk shown now")
	_, _, held := buttons.ResolveMenu(viewer.UserId, old)
	require.False(t, held)
}

// C88: under a prompt, an answer of an earlier question, whose ids the
// question asked since replaced (P29, the deck rebuilt), is refused as
// stale like a stale talk choice: one line, the deck reset, nothing queued.
// A T press under the prompt stays silent (D13): its id still moves. (A
// level item's id does not survive a prompt opening, which expires the
// open level, so under a prompt it reads as stale like the old answer.)
func TestPressButton_AStalePromptChoiceIsRefusedAsStale(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	p, ok := viewer.StartPrompt("guild", "")
	require.True(t, ok)
	t.Cleanup(viewer.ClearPrompt)
	p.AskConfirm("Leave the guild?", "Yes", "No")
	old := choiceAt(t, deckTop(t, viewer), 1).Id
	p.AskConfirm("Leave the guild?", "Yes", "No") // the handler ran again (E22)
	deckTop(t, viewer)                            // the new question's ids replace the old
	_, _, held := buttons.ResolveMenu(viewer.UserId, old)
	require.False(t, held, "premise: the old answer's id is no longer held")
	events.DrainQueuedMessagesForTest(viewer.UserId)
	drainButtonEvents()

	require.False(t, pressButton(viewer, old))
	require.Empty(t, queuedInputs(viewer.UserId), "never queued")
	msgs := events.DrainQueuedMessagesForTest(viewer.UserId)
	require.Len(t, msgs, 1, "the stale line")
	require.Contains(t, msgs[0], refusal.StaleButtonLine)
	require.Equal(t, 1, runQueuedButtonUpdates(), "the deck is reset")
	tops := drainFrames(viewer.UserId)[`Char.Buttons`]
	require.Len(t, tops, 1)
	require.True(t, tops[0].(buttons.Top).Reset)

	// stalePress prints its line only while no RoomExitsChanged is queued
	// (gmcp.ButtonPress.go, events.IsQueued), and the stale press above
	// queued one, so drain it: otherwise a T press refused as stale would be
	// silent too and the check below could not fail.
	events.DrainQueuedRoomExitsChangedForTest(viewer.UserId)
	require.False(t, pressButton(viewer, "m1"))
	require.Empty(t, events.DrainQueuedMessagesForTest(viewer.UserId), "a T press under a prompt stays silent")
	require.Zero(t, runQueuedButtonUpdates(), "and resets nothing")
}

// C8: processInput's refusal of a press whose object closed while it waited
// (events.ButtonStale) reads as any stale press: one line, the deck reset.
// The event goes through the registered listeners, as the queue delivers
// it, so the registration in init is what answers it.
func TestButtonStale_RefusesAndResetsTheDeck(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	events.DoListeners(events.ButtonStale{UserId: viewer.UserId})
	msgs := events.DrainQueuedMessagesForTest(viewer.UserId)
	require.Len(t, msgs, 1)
	require.Contains(t, msgs[0], refusal.StaleButtonLine)
	require.Equal(t, 1, runQueuedButtonUpdates())
	tops := drainFrames(viewer.UserId)[`Char.Buttons`]
	require.Len(t, tops, 1)
	require.True(t, tops[0].(buttons.Top).Reset)
}

// C11: a deck player's deck is checked after each line, a press's line
// included (no seq), so a talk that opened reaches the client at once; an
// unchanged deck sends nothing; telnet gets nothing. The first InputDone
// goes through the registered listeners (gmcp's inputDoneHandler returns at
// once for seq 0, gmcp.InputDone.go), so init's registration is what
// checks the deck.
func TestButtonsInputDone_ChecksTheDeckAfterEveryLine(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	watchRounds(1)
	drainFrames(viewer.UserId)
	openTestTalk(t, viewer, 3)
	events.DoListeners(events.InputDone{UserId: viewer.UserId})
	require.Equal(t, 1, runQueuedButtonUpdates())
	tops := drainFrames(viewer.UserId)[`Char.Buttons`]
	require.Len(t, tops, 1)
	require.Equal(t, buttons.StateDialogue, tops[0].(buttons.Top).State)
	require.False(t, tops[0].(buttons.Top).Reset)
	buttonsInputDoneHandler(events.InputDone{UserId: viewer.UserId, Seq: 4})
	require.Equal(t, 1, runQueuedButtonUpdates())
	require.Empty(t, drainFrames(viewer.UserId)[`Char.Buttons`], "unchanged: nothing sent")
	gmcpModule.cache.Add(viewer.ConnectionId(), GMCPSettings{GMCPAccepted: true, HelloReceived: true})
	buttonsInputDoneHandler(events.InputDone{UserId: viewer.UserId})
	require.Zero(t, runQueuedButtonUpdates(), "a telnet GMCP client is not a deck")
}

// C11: a menu or prompt opening or closing outside a line (a follow, a
// queued talk event) checks the deck too. The event goes through the
// registered listeners (gmcp.Menu.go's Char.Menu listener runs too and
// queues its own frame, under another module), so init's registration is
// what checks the deck.
func TestButtonsMenuChanged_ChecksTheDeck(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	watchRounds(1)
	drainFrames(viewer.UserId)
	openTestTalk(t, viewer, 3)
	events.DoListeners(events.MenuChanged{UserId: viewer.UserId, Open: true})
	require.Equal(t, 1, runQueuedButtonUpdates())
	tops := drainFrames(viewer.UserId)[`Char.Buttons`]
	require.Len(t, tops, 1)
	require.Equal(t, buttons.StateDialogue, tops[0].(buttons.Top).State)
}

// deliverCombatStateChanged runs userId's queued CombatStateChanged events
// through the registered listeners, as the queue would, and counts them.
func deliverCombatStateChanged(userId int) int {
	n := 0
	for _, e := range events.DrainQueuedByTypeForTest(`CombatStateChanged`) {
		if c, ok := e.(events.CombatStateChanged); ok && c.UserId == userId {
			events.DoListeners(c)
			n++
		}
	}
	return n
}

// runQueuedCommandsUpdates runs the queued GMCPCommandsUpdate events for
// userId, as the queue would, and counts them.
func runQueuedCommandsUpdates(userId int) int {
	n := 0
	for _, e := range events.DrainQueuedByTypeForTest(`GMCPCommandsUpdate`) {
		if c, ok := e.(GMCPCommandsUpdate); ok && c.UserId == userId {
			GMCPCommandsModule{}.buildAndSendGMCPPayload(c)
			n++
		}
	}
	return n
}

// A fight that ends between rounds leaves the player Idle while the mob
// still targets them, and its next swing commits them again. (The name
// keeps the typed `break` this was written for, removed 2026-12-04, O16.) The round's deck check runs before the
// round's combat (gmcp registers its NewRound listener at init, before
// main.go registers hooks' DoCombat), so it saw them free. The change into
// or out of combat pushes the deck and Commands.State at once
// (events.CombatStateChanged), so Flee is on the phone while the hits land.
func TestButtons_AReCommitAfterBreakPushesTheDeckAndCommandsStateAtOnce(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	viewer.Character.WireBusyObservers() // NewTestUser builds no busy wiring
	clear := func() {
		events.DrainQueuedByTypeForTest(`CombatStateChanged`)
		events.DrainQueuedByTypeForTest(`GMCPCommandsUpdate`)
	}
	clear()
	t.Cleanup(clear)

	startDeckFight(t, viewer)
	watchRounds(1)
	clear()
	require.Equal(t, buttons.StateCombat, drainFrames(viewer.UserId)[`Char.Buttons`][0].(buttons.Top).State, "premise")

	step := func(what string, wantDeck, wantMode string) {
		t.Helper()
		require.Equal(t, 1, deliverCombatStateChanged(viewer.UserId), "%s: one change", what)
		require.Equal(t, 1, runQueuedButtonUpdates(), "%s: the deck is checked at once", what)
		require.Equal(t, 1, runQueuedCommandsUpdates(viewer.UserId), "%s: Commands.State is queued at once", what)
		frames := drainFrames(viewer.UserId)
		require.Len(t, frames[`Char.Buttons`], 1, what)
		top := frames[`Char.Buttons`][0].(buttons.Top)
		require.Equal(t, wantDeck, top.State, what)
		hasFlee := false
		for _, b := range top.Top {
			hasFlee = hasFlee || b.Flee
		}
		require.Equal(t, wantDeck == buttons.StateCombat, hasFlee, "%s: Flee shows in a fight only", what)
		require.Len(t, frames[`Commands.State`], 1, what)
		require.Equal(t, wantMode, frames[`Commands.State`][0].(GMCPCommandsState).Mode, what)
	}

	viewer.Character.EndAggro() // the fight ends between rounds
	step("fight ends", buttons.StateFree, `exploration`)

	startDeckFight(t, viewer) // the mob's next swing commits them again
	step("re-commit", buttons.StateCombat, `combat`)

	// A move inside the fight is no change into or out of it.
	require.NoError(t, viewer.Character.CombatPhase.TransitionToDisengaging(state.TransitionReason{}))
	require.Zero(t, deliverCombatStateChanged(viewer.UserId), "a flee attempt stays in the fight")
}

// Owner ruling 3 (2026-11-30) on the wire: a fight that begins during a talk
// closes it (the busy push, internal/users init), the close checks the deck
// at once (C11), and the deck sent is the fight's, with no choice in it; a
// talk button still on the phone is refused as stale and never queued.
func TestButtons_AFightClosesTheTalkAndTheDeckShowsTheFight(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	openTestTalk(t, viewer, 3)
	watchRounds(1)
	talk := drainFrames(viewer.UserId)[`Char.Buttons`]
	require.Len(t, talk, 1)
	require.Equal(t, buttons.StateDialogue, talk[0].(buttons.Top).State, "premise: the deck is the talk's")
	held := choiceAt(t, talk[0].(buttons.Top), 1).Id

	viewer.Character.WireBusyObservers() // NewTestUser builds no busy wiring
	startDeckFight(t, viewer)
	require.False(t, viewer.HasOpenMenu(), "the fight closes the talk")
	for _, mc := range events.DrainQueuedMenuChangedForTest(viewer.UserId) {
		events.DoListeners(mc) // as the queue delivers it: init's registration checks the deck
	}
	require.Equal(t, 1, runQueuedButtonUpdates(), "the close checks the deck at once")
	tops := drainFrames(viewer.UserId)[`Char.Buttons`]
	require.Len(t, tops, 1)
	fight := tops[0].(buttons.Top)
	require.Equal(t, buttons.StateCombat, fight.State)
	for _, b := range fight.Top {
		_, _, isChoice := buttons.ResolveMenu(viewer.UserId, b.Id)
		require.False(t, isChoice, "cell %d carries a choice id in a fight", b.Cell)
	}

	events.DrainQueuedMessagesForTest(viewer.UserId) // the break-off line
	require.False(t, pressButton(viewer, held), "a talk button pressed after the fight began")
	require.Empty(t, queuedInputs(viewer.UserId), "never queued")
	msgs := events.DrainQueuedMessagesForTest(viewer.UserId)
	require.Len(t, msgs, 1)
	require.Contains(t, msgs[0], refusal.StaleButtonLine)
}

// Plan 3c O1 on the wire: a fight that begins under a question drops it,
// modal too (the busy push, internal/users init), the drop checks the deck
// at once, and the deck sent is the fight's, with no choice in it; a choice
// still on the phone is refused as stale and never queued.
func TestButtons_AFightDropsTheQuestionAndTheDeckShowsTheFight(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	p, ok := viewer.StartPrompt("guild", "disband") // modal: before O1 a fight left it open
	require.True(t, ok)
	t.Cleanup(viewer.ClearPrompt)
	p.AskConfirm("Disband the guild?", "Yes", "No")
	asked := deckTop(t, viewer)
	require.Equal(t, buttons.StatePrompt, asked.State, "premise: the deck is the question's")
	held := choiceAt(t, asked, 1).Id

	viewer.Character.WireBusyObservers() // NewTestUser builds no busy wiring
	events.DrainQueuedMessagesForTest(viewer.UserId)
	startDeckFight(t, viewer)
	require.Nil(t, viewer.GetPrompt(), "the fight drops the question")
	msgs := events.DrainQueuedMessagesForTest(viewer.UserId)
	require.Len(t, msgs, 1)
	require.Contains(t, msgs[0], "You break off as the fight begins.")
	for _, mc := range events.DrainQueuedMenuChangedForTest(viewer.UserId) {
		events.DoListeners(mc) // as the queue delivers it: init's registration checks the deck
	}
	require.Equal(t, 1, runQueuedButtonUpdates(), "the drop checks the deck at once")
	tops := drainFrames(viewer.UserId)[`Char.Buttons`]
	require.Len(t, tops, 1)
	fight := tops[0].(buttons.Top)
	require.Equal(t, buttons.StateCombat, fight.State)
	for _, b := range fight.Top {
		_, _, isChoice := buttons.ResolveMenu(viewer.UserId, b.Id)
		require.False(t, isChoice, "cell %d carries a choice id in a fight", b.Cell)
	}

	require.False(t, pressButton(viewer, held), "a choice pressed after the fight began")
	require.Empty(t, queuedInputs(viewer.UserId), "never queued")
	msgs = events.DrainQueuedMessagesForTest(viewer.UserId)
	require.Len(t, msgs, 1)
	require.Contains(t, msgs[0], refusal.StaleButtonLine)
}

// pipeDeckViewer is a player standing in exitsFixture's room on a writable
// pipe connection (drained by a reader, so the pager's page one has
// somewhere to go) that reported an upright deck.
func pipeDeckViewer(t *testing.T) *users.UserRecord {
	t.Helper()
	exitsFixture(t, 60)
	server, client := net.Pipe()
	cd := connections.Add(server, nil)
	connId := cd.ConnectionId()
	t.Cleanup(func() { _ = connections.Remove(connId); _ = client.Close() })
	go func() {
		chunk := make([]byte, 4096)
		for {
			if _, err := client.Read(chunk); err != nil {
				return
			}
		}
	}()
	reportDeck(t, connId, testDeck)
	u := users.NewTestUser(9731, "pager", "Pager", connId)
	u.Character.RoomId = 9720
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{9731: u}))
	t.Cleanup(func() { buttons.Forget(u.UserId) })
	forgetSentButtons(u.UserId)
	t.Cleanup(func() { forgetSentButtons(u.UserId) })
	drainButtonEvents()
	t.Cleanup(drainButtonEvents)
	return u
}

// C11, C36 and the pager (#976): the deck checked after a line sees the
// pages hooks.Pager_ReplyEnd cut in the same InputDone. The hook is
// registered here after the gmcp listener and also Last, so it runs after
// it: the update is queued by the listener and built only once every
// InputDone listener has returned, never inline. The connection is a
// writable pipe, so the real hook sends page one. The reply is free text,
// so the stop offers Stop.
func TestButtonsInputDone_SeesThePagesCutInTheSamePass(t *testing.T) {
	viewer := pipeDeckViewer(t)
	viewer.PageSize = 10
	restore := events.SwapListenersForTest()
	defer restore()
	registerButtonsInputDoneListener()
	events.RegisterListener(events.InputDone{}, hooks.Pager_ReplyEnd, events.Last)
	for i := 1; i <= 25; i++ {
		viewer.HoldReply(fmt.Sprintf("line %d\n", i), nil, false)
	}
	events.DoListeners(events.InputDone{UserId: viewer.UserId})
	require.True(t, viewer.PagesWaiting(), "premise: the pager cut the reply")
	require.Equal(t, 1, runQueuedButtonUpdates())
	tops := drainFrames(viewer.UserId)[`Char.Buttons`]
	require.Len(t, tops, 1)
	top := tops[0].(buttons.Top)
	require.Equal(t, buttons.StatePages, top.State)
	require.Equal(t, "Page 1 of 3", top.Note)
	require.Len(t, top.Top, 2)
	require.Equal(t, "Stop", choiceAt(t, top, 2).Label)
	events.DrainQueuedByTypeForTest(`RedrawPrompt`)
}

// P2 with C11: a talk opened while a level was open reaches the client once,
// with reset, and the level expires then, not a round later.
func TestButtonsUpdate_AStateChangeExpiresTheLevelAtOnce(t *testing.T) {
	viewer, room := deckViewer(t, 60)
	t.Cleanup(buttons.RegisterForTest(interactOpens(false)))
	watchRounds(1)
	drainFrames(viewer.UserId)
	res := buttons.Open(buttons.NewContext(viewer, room), buttons.RoleId(viewer.UserId, buttons.RoleInteract), 1, false)
	require.False(t, res.Reset, "premise: a level is open")
	openTestTalk(t, viewer, 3)
	buttonsInputDoneHandler(events.InputDone{UserId: viewer.UserId})
	require.Equal(t, 1, runQueuedButtonUpdates())
	tops := drainFrames(viewer.UserId)[`Char.Buttons`]
	require.Len(t, tops, 1)
	require.True(t, tops[0].(buttons.Top).Reset)
	require.Equal(t, buttons.StateDialogue, tops[0].(buttons.Top).State)
	_, open := buttons.OpenLevelState(viewer.UserId)
	require.False(t, open)
	watchRounds(1)
	require.Empty(t, drainFrames(viewer.UserId)[`Char.Buttons`], "the next round sends nothing more")
}

// Plan 3c K19: a player out of a fight loses the fight record even when no
// deck is built for them (sendButtons returns early for a connection that is
// not a deck), so the next fight does not inherit it.
func TestSendButtons_NotADeckStillEndsAnOutOfCombatFightRecord(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	connections.UpdateClientSettings(viewer.ConnectionId(), func(cs *connections.ClientSettings) { cs.Deck = connections.DeckReport{} })
	require.False(t, viewer.Character.IsInCombat())
	buttons.SetFight(viewer.UserId, buttons.Fight{Moves: []string{"bash"}})
	t.Cleanup(func() { buttons.EndFight(viewer.UserId) })
	require.False(t, sendButtons(viewer, false), "not a deck: nothing is built")
	_, has := buttons.FightOf(viewer.UserId)
	require.False(t, has, "the stale fight record ended")
}
