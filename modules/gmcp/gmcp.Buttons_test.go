package gmcp

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/messaging"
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

func startDeckFight(t *testing.T, u *users.UserRecord) {
	t.Helper()
	require.NoError(t, u.Character.CombatPhase.TransitionToEngaging(
		combatphase.EngagingData{Target: state.ActorRef{MobInstanceId: 721}}, state.TransitionReason{}))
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
	// Interact is registered at init (plan 3a-2), so a new face is shown
	// with Target, which no provider fills yet.
	t.Cleanup(buttons.RegisterForTest(buttons.FuncProvider{SlotName: buttons.RoleTarget,
		FaceFunc: func(*buttons.Context) (buttons.Face, bool) { return buttons.Face{Label: "Target", Opens: true}, true }}))
	watchRounds(1)
	require.Len(t, drainFrames(viewer.UserId)[`Char.Buttons`], 1, "Target appearing is a change")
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
// move is not the player's.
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
	buttonsRoomChangeHandler(events.RoomChange{MobInstanceId: 721, FromRoomId: 9720, ToRoomId: 9721})
	require.Equal(t, 0, runQueuedButtonUpdates())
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

// A player who leaves is forgotten: the next login is sent the top again.
func TestButtonsDespawn_ForgetsWhatWasSent(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	watchRounds(1)
	drainFrames(viewer.UserId)
	buttonsDespawnHandler(events.PlayerDespawn{UserId: viewer.UserId, RoomId: 9720})
	watchRounds(1)
	require.Len(t, drainFrames(viewer.UserId)[`Char.Buttons`], 1)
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
	for _, k := range []string{"id", "cell", "label", "aria", "icon", "kind", "home", "dim", "long", "opens", "longOpens"} {
		require.Contains(t, keysOf(buttons.Button{}), k)
	}
	for _, k := range []string{"seq", "parent", "back", "items", "more", "stay", "state", "room"} {
		require.Contains(t, keysOf(buttons.Level{}), k)
	}
}
