package gmcp

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/stretchr/testify/require"
)

func attackProbe() buttons.FuncProvider {
	return buttons.FuncProvider{SlotName: buttons.RoleAttack,
		FaceFunc: func(*buttons.Context) (buttons.Face, bool) { return buttons.Face{Label: "Attack", Long: true}, true },
		LineFunc: func(_ *buttons.Context, long bool) (string, bool) {
			if long {
				return "kick #721", true
			}
			return "attack #721", true
		}}
}

// Section 6: an Open is answered by a Char.Button.Level echoing its seq,
// carrying the state and room (P2).
func TestOpenButton_SendsALevelEchoingItsSeq(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	t.Cleanup(buttons.RegisterForTest(interactOpens(false)))
	interact := buttons.RoleId(viewer.UserId, buttons.RoleInteract)
	openButton(viewer, interact, 42, false)
	frames := drainFrames(viewer.UserId)
	require.Len(t, frames[`Char.Button.Level`], 1)
	lv := frames[`Char.Button.Level`][0].(buttons.Level)
	require.Equal(t, 42, lv.Seq)
	require.Equal(t, interact, lv.Parent)
	require.Equal(t, buttons.StateFree, lv.State)
	require.Equal(t, 9720, lv.Room)
	require.NotEmpty(t, lv.Items)
}

// P3 and P4: an Open the server cannot answer with a level answers reset.
func TestOpenButton_AStaleIdResets(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	openButton(viewer, "b00000000", 1, false)
	require.Equal(t, 1, runQueuedButtonUpdates(), "the reset goes through the merged update")
	frames := drainFrames(viewer.UserId)
	require.Empty(t, frames[`Char.Button.Level`])
	require.Len(t, frames[`Char.Buttons`], 1)
	require.True(t, frames[`Char.Buttons`][0].(buttons.Top).Reset)
}

// A connection with no deck is not answered (decision A24).
func TestOpenButton_OnlyADeckConnectionIsAnswered(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	t.Cleanup(buttons.RegisterForTest(interactOpens(false)))
	connections.UpdateClientSettings(viewer.ConnectionId(), func(cs *connections.ClientSettings) { cs.Deck = connections.DeckReport{} })
	openButton(viewer, buttons.RoleId(viewer.UserId, buttons.RoleInteract), 1, false)
	require.Empty(t, drainFrames(viewer.UserId))
}

// A provider that panics while an Open or a press runs cannot take the
// MainWorker down: the Open resets, the press is stale.
func TestOpenAndPress_AProviderPanicIsContained(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	t.Cleanup(func() { buttonsFailureForget(viewer.UserId) })
	boom := false
	t.Cleanup(buttons.RegisterForTest(buttons.FuncProvider{SlotName: buttons.RoleInteract,
		FaceFunc: func(*buttons.Context) (buttons.Face, bool) { return buttons.Face{Label: "Interact", Opens: true}, true },
		LevelFunc: func(*buttons.Context, buttons.Descriptor) (buttons.LevelFace, bool) {
			if boom {
				panic("level provider")
			}
			return buttons.LevelFace{}, true
		}}))
	t.Cleanup(buttons.RegisterForTest(buttons.FuncProvider{SlotName: buttons.RoleAttack,
		FaceFunc: func(*buttons.Context) (buttons.Face, bool) { return buttons.Face{Label: "Attack"}, true },
		LineFunc: func(*buttons.Context, bool) (string, bool) {
			if boom {
				panic("line provider")
			}
			return "attack #721", true
		}}))
	interact := buttons.RoleId(viewer.UserId, buttons.RoleInteract)
	attack := buttons.RoleId(viewer.UserId, buttons.RoleAttack)
	boom = true
	require.NotPanics(t, func() { openButton(viewer, interact, 1, false) })
	require.Equal(t, 1, runQueuedButtonUpdates())
	frames := drainFrames(viewer.UserId)
	require.Empty(t, frames[`Char.Button.Level`])
	require.Len(t, frames[`Char.Buttons`], 1, "a contained panic still answers")
	require.True(t, frames[`Char.Buttons`][0].(buttons.Top).Reset)
	events.DrainQueuedMessagesForTest(viewer.UserId)
	require.NotPanics(t, func() { require.False(t, pressButton(viewer, attack)) })
	require.Empty(t, queuedInputs(viewer.UserId))
	msgs := events.DrainQueuedMessagesForTest(viewer.UserId)
	require.Len(t, msgs, 1)
	require.Contains(t, msgs[0], refusal.StaleButtonLine)
	require.Equal(t, 1, runQueuedButtonUpdates())
}

// Review (#779): a broken level provider is logged once, not once per tap.
// Its record survives the reset the Open falls back to, a round of the
// watcher, another button's good Open, and the next tap on it.
func TestOpenButton_APanicStaysLoggedAcrossOtherSuccesses(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	t.Cleanup(func() { buttonsFailureForget(viewer.UserId) })
	t.Cleanup(buttons.RegisterForTest(buttons.FuncProvider{SlotName: buttons.RoleInteract,
		FaceFunc: func(*buttons.Context) (buttons.Face, bool) { return buttons.Face{Label: "Interact", Opens: true}, true },
		LevelFunc: func(*buttons.Context, buttons.Descriptor) (buttons.LevelFace, bool) {
			panic("level provider")
		}}))
	t.Cleanup(buttons.RegisterForTest(buttons.FuncProvider{SlotName: buttons.RoleAttack,
		FaceFunc: func(*buttons.Context) (buttons.Face, bool) { return buttons.Face{Label: "Attack", Opens: true}, true },
		LevelFunc: func(*buttons.Context, buttons.Descriptor) (buttons.LevelFace, bool) {
			return buttons.LevelFace{}, true
		}}))
	interact := buttons.RoleId(viewer.UserId, buttons.RoleInteract)
	site := buttonsSiteOpen(viewer.UserId, interact)
	openButton(viewer, interact, 1, false)
	runQueuedButtonUpdates()
	require.Len(t, drainFrames(viewer.UserId)[`Char.Buttons`], 1, "premise: the Open panicked and answered reset")
	require.False(t, buttonsFailureNew(viewer.UserId, site, "level provider"), "the reset does not clear the Open's record")
	watchRounds(1)
	require.False(t, buttonsFailureNew(viewer.UserId, site, "level provider"), "nor does a round of the watcher")
	openButton(viewer, buttons.RoleId(viewer.UserId, buttons.RoleAttack), 2, false)
	require.Len(t, drainFrames(viewer.UserId)[`Char.Button.Level`], 1, "premise: the other button opened")
	require.False(t, buttonsFailureNew(viewer.UserId, site, "level provider"), "nor does another button's good Open")
}

// Review (#779): when the reset an Open falls back to panics too (a broken
// top), that panic is contained and recorded at the top site, where the
// merged reset update builds it, not swallowed; the Open's own record stands.
func TestOpenButton_APanicInTheFallbackResetIsRecorded(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	t.Cleanup(func() { buttonsFailureForget(viewer.UserId) })
	connections.UpdateClientSettings(viewer.ConnectionId(), func(cs *connections.ClientSettings) { cs.Deck = sidewaysDeck })
	t.Cleanup(buttons.RegisterForTest(buttons.FuncProvider{SlotName: buttons.RoleInteract,
		FaceFunc: func(*buttons.Context) (buttons.Face, bool) { return buttons.Face{Label: "Interact", Opens: true}, true },
		LevelFunc: func(*buttons.Context, buttons.Descriptor) (buttons.LevelFace, bool) {
			panic("level provider")
		}}))
	interact := buttons.RoleId(viewer.UserId, buttons.RoleInteract)
	t.Cleanup(buttons.RegisterForTest(buttons.FuncProvider{SlotName: buttons.CellShortcut1, KindName: `contextual`,
		FaceFunc: func(*buttons.Context) (buttons.Face, bool) { return buttons.Face{Label: "Bad"}, true }})) // no Key
	require.NotPanics(t, func() { openButton(viewer, interact, 1, false) })
	require.NotPanics(t, func() { require.Equal(t, 1, runQueuedButtonUpdates()) })
	require.Empty(t, drainFrames(viewer.UserId), "premise: the top build panicked too, so nothing went out")
	lastButtonsFailureMu.Lock()
	got := lastButtonsFailure[viewer.UserId][buttonsSiteTop]
	lastButtonsFailureMu.Unlock()
	require.Contains(t, got, "empty content key", "the fallback's panic is recorded at the top site")
	require.False(t, buttonsFailureNew(viewer.UserId, buttonsSiteOpen(viewer.UserId, interact), "level provider"),
		"and the Open's own record stands")
}

// Review (#779): a level item's id is new on every build (decision A7), so a
// broken level reached through an item (Interact > Open) is logged once and
// leaves one record however often the player reopens Interact and taps Open
// again: its Open site is named by buttons.Site, not by the id.
func TestOpenButton_ABrokenLevelUnderAnItemIsLoggedOnceAcrossRebuilds(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	t.Cleanup(func() { buttonsFailureForget(viewer.UserId) })
	t.Cleanup(buttons.RegisterForTest(buttons.FuncProvider{SlotName: buttons.RoleInteract,
		FaceFunc: func(*buttons.Context) (buttons.Face, bool) { return buttons.Face{Label: "Interact", Opens: true}, true },
		LevelFunc: func(_ *buttons.Context, d buttons.Descriptor) (buttons.LevelFace, bool) {
			if len(d.Path) > 0 {
				panic("level provider")
			}
			return buttons.LevelFace{Items: []buttons.Item{{Label: "Open", Opens: true, Sub: "open"}}}, true
		}}))
	interact := buttons.RoleId(viewer.UserId, buttons.RoleInteract)
	tapOpen := func(seq int) (id, site string) {
		openButton(viewer, interact, seq, false)
		levels := drainFrames(viewer.UserId)[`Char.Button.Level`]
		require.Len(t, levels, 1, "premise: Interact opened")
		id = levels[0].(buttons.Level).Items[0].Id
		site = buttonsSiteOpen(viewer.UserId, id)
		openButton(viewer, id, seq+1, false)
		runQueuedButtonUpdates()
		require.Len(t, drainFrames(viewer.UserId)[`Char.Buttons`], 1, "premise: the Open panicked and answered reset")
		return id, site
	}
	firstId, firstSite := tapOpen(1)
	secondId, secondSite := tapOpen(3)
	require.NotEqual(t, firstId, secondId, "premise: reopening Interact issued the item a new id")
	require.Equal(t, firstSite, secondSite, "the item keeps its Open site across rebuilds")
	require.False(t, buttonsFailureNew(viewer.UserId, secondSite, "level provider"), "the second panic was not new")
	lastButtonsFailureMu.Lock()
	n := len(lastButtonsFailure[viewer.UserId])
	lastButtonsFailureMu.Unlock()
	require.Equal(t, 1, n, "one record, not one per tap")
}

// Review (#779): a broken line provider is logged once, not once per tap. A
// stale press queues a reset update; running it succeeds and must not clear
// the press's record.
func TestPressButton_APanicStaysLoggedAcrossTheResetUpdate(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	t.Cleanup(func() { buttonsFailureForget(viewer.UserId) })
	t.Cleanup(buttons.RegisterForTest(buttons.FuncProvider{SlotName: buttons.RoleAttack,
		FaceFunc: func(*buttons.Context) (buttons.Face, bool) { return buttons.Face{Label: "Attack"}, true },
		LineFunc: func(*buttons.Context, bool) (string, bool) { panic("line provider") }}))
	attack := buttons.RoleId(viewer.UserId, buttons.RoleAttack)
	require.False(t, pressButton(viewer, attack))
	require.Equal(t, 1, runQueuedButtonUpdates(), "premise: the stale press queued a reset update")
	require.Len(t, drainFrames(viewer.UserId)[`Char.Buttons`], 1, "premise: the update ran and sent")
	require.False(t, buttonsFailureNew(viewer.UserId, buttonsSitePress(viewer.UserId, attack), "line provider"),
		"the reset update does not clear the press's record")
}

// Section 6: a role's press runs its provider's line as typed input marked
// a button; a long press runs the long line; a level item runs its line; an
// id from another player is stale, with one line and a reset.
func TestPressButton_RolesLongPressesAndLevelItemsQueueTheirLines(t *testing.T) {
	if util.GetTurnCount() == 0 {
		util.IncrementTurnCount()
	}
	viewer, room := deckViewer(t, 60)
	t.Cleanup(buttons.RegisterForTest(attackProbe()))
	t.Cleanup(buttons.RegisterForTest(interactOpens(false)))
	attack := buttons.RoleId(viewer.UserId, buttons.RoleAttack)
	require.True(t, pressButton(viewer, attack))
	require.True(t, pressButtonAs(viewer, attack, true))
	openButton(viewer, buttons.RoleId(viewer.UserId, buttons.RoleInteract), 1, false)
	lv := drainFrames(viewer.UserId)[`Char.Button.Level`][0].(buttons.Level)
	var lookWight string
	for _, b := range lv.Items {
		if res := buttons.Press(buttons.NewContext(viewer, room), b.Id, false); res.Line == "look #721" {
			lookWight = b.Id
		}
	}
	require.NotEmpty(t, lookWight)
	require.True(t, pressButton(viewer, lookWight))
	got := queuedInputs(viewer.UserId)
	require.Len(t, got, 3)
	require.Equal(t, []string{"attack #721", "kick #721", "look #721"}, []string{got[0].InputText, got[1].InputText, got[2].InputText})
	for _, in := range got {
		require.True(t, in.Flags.Has(events.CmdButton))
		require.True(t, in.Flags.Has(events.CmdTyped))
		require.True(t, in.Flags.Has(events.CmdFromClient))
	}

	kesh := buttons.RoleId(9723, buttons.RoleAttack)
	t.Cleanup(func() { buttons.Forget(9723) })
	require.False(t, pressButton(viewer, kesh))
	require.Empty(t, queuedInputs(viewer.UserId))
	msgs := events.DrainQueuedMessagesForTest(viewer.UserId)
	require.Len(t, msgs, 1)
	require.Contains(t, msgs[0], refusal.StaleButtonLine)
	require.Equal(t, 1, runQueuedButtonUpdates(), "a stale press resets a deck")
}

// Section 6 (BAR round 4 C1): a press on a shortcut whose content changed is
// stale and never runs as the new content.
func TestPressButton_AShortcutWhoseContentChangedIsStale(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	connections.UpdateClientSettings(viewer.ConnectionId(), func(cs *connections.ClientSettings) {
		cs.Deck = connections.DeckReport{Reported: true, Rows: 5, Cols: 3, Reserved: []int{14}, Touch: true}
	})
	key := "hint"
	t.Cleanup(buttons.RegisterForTest(buttons.FuncProvider{SlotName: buttons.CellShortcut1, KindName: "hint",
		FaceFunc: func(*buttons.Context) (buttons.Face, bool) { return buttons.Face{Label: "Hint", Key: key}, true },
		LineFunc: func(*buttons.Context, bool) (string, bool) { return key, true }}))
	watchRounds(1)
	top := drainFrames(viewer.UserId)[`Char.Buttons`][0].(buttons.Top)
	var hint string
	for _, b := range top.Top {
		if b.Cell == 12 {
			hint = b.Id
		}
	}
	require.NotEmpty(t, hint)
	key = "hint now"
	require.False(t, pressButton(viewer, hint))
	require.Empty(t, queuedInputs(viewer.UserId))
}

// P1: a press in a stay level is answered, after its line has run
// (ButtonLineDone), by the level rebuilt with the Open's seq; one answer per
// press.
func TestButtonLineDone_RebuildsAStayLevelWithItsSeq(t *testing.T) {
	viewer, room := deckViewer(t, 60)
	t.Cleanup(buttons.RegisterForTest(interactOpens(true)))
	openButton(viewer, buttons.RoleId(viewer.UserId, buttons.RoleInteract), 5, false)
	lv := drainFrames(viewer.UserId)[`Char.Button.Level`][0].(buttons.Level)
	pebble := room.Items[0]
	var take string
	for _, b := range lv.Items {
		if res := buttons.Press(buttons.NewContext(viewer, room), b.Id, false); res.Line == "look "+pebble.ShorthandId() {
			take = b.Id
		}
	}
	require.True(t, pressButton(viewer, take))
	queuedInputs(viewer.UserId)
	room.RemoveItem(pebble, false) // the line ran
	buttonLineDoneHandler(events.ButtonLineDone{UserId: viewer.UserId})
	frames := drainFrames(viewer.UserId)[`Char.Button.Level`]
	require.Len(t, frames, 1)
	again := frames[0].(buttons.Level)
	require.Equal(t, 5, again.Seq)
	require.Len(t, again.Items, len(lv.Items)-1)
	buttonLineDoneHandler(events.ButtonLineDone{UserId: viewer.UserId})
	require.Empty(t, drainFrames(viewer.UserId)[`Char.Button.Level`], "one answer per press")
}

// Review (#779, P1): only a stay level's own press is marked to refresh it
// (events.CmdButtonStay), so world.processInput queues ButtonLineDone after
// that press's line and never after a movement or role press queued ahead of
// it, which would rebuild the level before the item's line had run.
func TestPressButton_OnlyAStayPressIsMarkedToRefresh(t *testing.T) {
	if util.GetTurnCount() == 0 {
		util.IncrementTurnCount()
	}
	viewer, room := deckViewer(t, 60)
	t.Cleanup(buttons.RegisterForTest(interactOpens(true)))
	t.Cleanup(buttons.RegisterForTest(attackProbe()))
	moves := buttons.MovementIds(viewer.UserId, room, rooms.KnownExits(room, viewer.Character))
	require.NotEmpty(t, moves, "premise: the fixture room has an exit")
	openButton(viewer, buttons.RoleId(viewer.UserId, buttons.RoleInteract), 5, false)
	lv := drainFrames(viewer.UserId)[`Char.Button.Level`][0].(buttons.Level)
	var move string
	for _, id := range moves {
		move = id
		break
	}
	require.True(t, pressButton(viewer, move), "premise: the movement press queued")
	require.True(t, pressButton(viewer, buttons.RoleId(viewer.UserId, buttons.RoleAttack)), "premise: the role press queued")
	require.True(t, pressButton(viewer, lv.Items[0].Id), "premise: the stay item press queued")
	got := queuedInputs(viewer.UserId)
	require.Len(t, got, 3)
	// The drain returns heap order, not delivery order: match by line. The
	// stay item's line is "look <ref>" (interactOpens); the others are not.
	stay := 0
	for _, in := range got {
		if strings.HasPrefix(in.InputText, "look ") {
			stay++
			require.True(t, in.Flags.Has(events.CmdButtonStay), "the stay press does: %q", in.InputText)
			require.True(t, in.Flags.Has(events.CmdButton))
			continue
		}
		require.False(t, in.Flags.Has(events.CmdButtonStay), "a movement or role press does not refresh the level: %q", in.InputText)
	}
	require.Equal(t, 1, stay, "exactly one press is the stay item's")
}

// HandleIAC runs on the connection goroutine: Char.Button.Open is queued for
// MainWorker as a GMCPCharOp with a copied payload.
func TestHandleIAC_ButtonOpenIsQueuedForMainWorker(t *testing.T) {
	events.DrainQueuedByTypeForTest(`GMCPCharOp`)
	t.Cleanup(func() { events.DrainQueuedByTypeForTest(`GMCPCharOp`) })
	frame := gmcpFrame(`Char.Button.Open {"id":"b0123abcd","seq":3,"long":true}`)
	require.True(t, gmcpModule.HandleIAC(97203, frame))
	for i := range frame {
		frame[i] = 'x'
	}
	queued := events.DrainQueuedByTypeForTest(`GMCPCharOp`)
	require.Len(t, queued, 1)
	op := queued[0].(GMCPCharOp)
	require.Equal(t, `Char.Button.Open`, op.Command)
	require.Equal(t, `{"id":"b0123abcd","seq":3,"long":true}`, string(op.Payload))
}

// handleCharOp decodes Char.Button.Press's long flag and Char.Button.Open's
// seq.
func TestHandleCharOp_PressCarriesLongAndOpenCarriesSeq(t *testing.T) {
	if util.GetTurnCount() == 0 {
		util.IncrementTurnCount()
	}
	viewer, _ := deckViewer(t, 60)
	t.Cleanup(buttons.RegisterForTest(attackProbe()))
	t.Cleanup(buttons.RegisterForTest(interactOpens(false)))
	attack := buttons.RoleId(viewer.UserId, buttons.RoleAttack)
	gmcpModule.handleCharOp(GMCPCharOp{ConnectionId: viewer.ConnectionId(), Command: `Char.Button.Press`,
		Payload: []byte(`{"id":"` + attack + `","long":true}`)})
	got := queuedInputs(viewer.UserId)
	require.Len(t, got, 1)
	require.Equal(t, "kick #721", got[0].InputText)
	gmcpModule.handleCharOp(GMCPCharOp{ConnectionId: viewer.ConnectionId(), Command: `Char.Button.Open`,
		Payload: []byte(`{"id":"` + buttons.RoleId(viewer.UserId, buttons.RoleInteract) + `","seq":8}`)})
	frames := drainFrames(viewer.UserId)[`Char.Button.Level`]
	require.Len(t, frames, 1)
	require.Equal(t, 8, frames[0].(buttons.Level).Seq)
}

// Char.Button.Open's long flag reaches buttons.Open: a long press opens the
// level of a button that opens on a long press, and a tap on it is a reset.
func TestHandleCharOp_OpenCarriesLong(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	t.Cleanup(buttons.RegisterForTest(buttons.FuncProvider{SlotName: buttons.RoleAttack,
		FaceFunc: func(*buttons.Context) (buttons.Face, bool) {
			return buttons.Face{Label: "Attack", LongOpens: true}, true
		},
		LineFunc: func(*buttons.Context, bool) (string, bool) { return "attack #721", true },
		LevelFunc: func(*buttons.Context, buttons.Descriptor) (buttons.LevelFace, bool) {
			return buttons.LevelFace{}, true
		}}))
	attack := buttons.RoleId(viewer.UserId, buttons.RoleAttack)
	gmcpModule.handleCharOp(GMCPCharOp{ConnectionId: viewer.ConnectionId(), Command: `Char.Button.Open`,
		Payload: []byte(`{"id":"` + attack + `","seq":9,"long":true}`)})
	frames := drainFrames(viewer.UserId)
	require.Len(t, frames[`Char.Button.Level`], 1)
	require.Equal(t, 9, frames[`Char.Button.Level`][0].(buttons.Level).Seq)
	gmcpModule.handleCharOp(GMCPCharOp{ConnectionId: viewer.ConnectionId(), Command: `Char.Button.Open`,
		Payload: []byte(`{"id":"` + attack + `","seq":10}`)})
	runQueuedButtonUpdates()
	frames = drainFrames(viewer.UserId)
	require.Empty(t, frames[`Char.Button.Level`])
	require.Len(t, frames[`Char.Buttons`], 1)
}

// Review (#779): an Open whose id is not current is answered through the
// merged reset update, so a burst of them in one pass builds the top once and
// sends one Char.Buttons, which answers every one of them (P3).
func TestOpenButton_ABurstOfStaleOpensBuildsTheTopOnce(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	builds := 0
	t.Cleanup(buttons.RegisterForTest(buttons.FuncProvider{SlotName: buttons.RoleAttack,
		FaceFunc: func(*buttons.Context) (buttons.Face, bool) {
			builds++
			return buttons.Face{Label: "Attack"}, true
		},
		LineFunc: func(*buttons.Context, bool) (string, bool) { return "attack #721", true }}))
	sendButtons(viewer, true)
	perBuild := builds
	require.Positive(t, perBuild, "premise: a top build asks the Attack provider")
	drainFrames(viewer.UserId)
	builds = 0
	for seq := 1; seq <= 5; seq++ {
		openButton(viewer, "b0000000"+string(rune('0'+seq)), seq, false)
	}
	require.Equal(t, 1, runQueuedButtonUpdates(), "the resets merged into one update")
	require.Equal(t, perBuild, builds, "the top was built once for the burst")
	frames := drainFrames(viewer.UserId)
	require.Empty(t, frames[`Char.Button.Level`])
	require.Len(t, frames[`Char.Buttons`], 1, "one frame answers the burst")
	require.True(t, frames[`Char.Buttons`][0].(buttons.Top).Reset)
}

// Review (#779): a reset update expires the open level as it goes out, so a
// level opened after the reset was queued, in the same pass, is not left held
// behind a client the reset sent to the top.
func TestButtonsUpdate_AResetExpiresALevelOpenedWhileItWaited(t *testing.T) {
	viewer, room := deckViewer(t, 60)
	t.Cleanup(buttons.RegisterForTest(interactOpens(false)))
	openButton(viewer, "b00000000", 1, false)
	openButton(viewer, buttons.RoleId(viewer.UserId, buttons.RoleInteract), 2, false)
	lv := drainFrames(viewer.UserId)[`Char.Button.Level`]
	require.Len(t, lv, 1, "premise: the second Open built a level")
	item := lv[0].(buttons.Level).Items[0].Id
	require.True(t, buttons.Press(buttons.NewContext(viewer, room), item, false).OK, "premise: its item is current")
	require.Equal(t, 1, runQueuedButtonUpdates())
	require.True(t, drainFrames(viewer.UserId)[`Char.Buttons`][0].(buttons.Top).Reset)
	require.False(t, buttons.Press(buttons.NewContext(viewer, room), item, false).OK, "the reset expired it")
}

// Review (#779): a reset sends the client to the top, so the server's open
// level goes with it. After a stale press or an Open answered reset, the old
// level's item presses stale and a stay refresh still waiting sends no Level.
func TestReset_ExpiresTheOpenLevel(t *testing.T) {
	for name, reset := range map[string]func(*users.UserRecord){
		"a stale press": func(u *users.UserRecord) { require.False(t, pressButton(u, "b00000000")) },
		"a stale Open":  func(u *users.UserRecord) { openButton(u, "b00000000", 9, false) },
	} {
		t.Run(name, func(t *testing.T) {
			if util.GetTurnCount() == 0 {
				util.IncrementTurnCount()
			}
			viewer, room := deckViewer(t, 60)
			t.Cleanup(buttons.RegisterForTest(interactOpens(true)))
			openButton(viewer, buttons.RoleId(viewer.UserId, buttons.RoleInteract), 5, false)
			lv := drainFrames(viewer.UserId)[`Char.Button.Level`][0].(buttons.Level)
			require.NotEmpty(t, lv.Items)
			item := lv.Items[0].Id
			require.True(t, pressButton(viewer, item), "premise: the stay item pressed and was noted")
			queuedInputs(viewer.UserId)

			reset(viewer)
			require.False(t, buttons.Press(buttons.NewContext(viewer, room), item, false).OK,
				"the old level's item is stale at once")
			buttonLineDoneHandler(events.ButtonLineDone{UserId: viewer.UserId})
			require.Empty(t, drainFrames(viewer.UserId)[`Char.Button.Level`], "no Level for an expired level")
			events.DrainQueuedMessagesForTest(viewer.UserId)
		})
	}
}

// #1102: an opening item that also carries a Line (e.g. Shop > List opening
// Shop > Buy while running "list") sends Char.Button.Level and queues the
// command on open.
func TestOpenButton_QueuesLineAlongsideLevel(t *testing.T) {
	if util.GetTurnCount() == 0 {
		util.IncrementTurnCount()
	}
	viewer, _ := deckViewer(t, 60)
	t.Cleanup(buttons.RegisterForTest(buttons.FuncProvider{
		SlotName: buttons.RoleInteract,
		FaceFunc: func(*buttons.Context) (buttons.Face, bool) {
			return buttons.Face{Label: "Interact", Opens: true}, true
		},
		LevelFunc: func(_ *buttons.Context, d buttons.Descriptor) (buttons.LevelFace, bool) {
			if len(d.Path) == 0 {
				return buttons.LevelFace{Items: []buttons.Item{
					{Key: "list", Label: "List", Opens: true, Sub: "buy", Line: "list"},
				}}, true
			}
			if len(d.Path) == 1 && d.Path[0] == "buy" {
				return buttons.LevelFace{Stay: true, Title: "Buy", Items: []buttons.Item{
					{Key: "item:1", Label: "Sword", Line: "buy sword"},
				}}, true
			}
			return buttons.LevelFace{}, false
		},
	}))

	openButton(viewer, buttons.RoleId(viewer.UserId, buttons.RoleInteract), 1, false)
	lvl1 := drainFrames(viewer.UserId)[`Char.Button.Level`][0].(buttons.Level)
	require.Len(t, lvl1.Items, 1)
	require.Empty(t, queuedInputs(viewer.UserId), "plain Open queues no command")

	openButton(viewer, lvl1.Items[0].Id, 2, false)
	frames := drainFrames(viewer.UserId)[`Char.Button.Level`]
	require.Len(t, frames, 1, "opened Buy level was sent")
	require.True(t, frames[0].(buttons.Level).Stay)
	got := queuedInputs(viewer.UserId)
	require.Len(t, got, 1, "List's Line was queued alongside opening Buy")
	require.Equal(t, "list", got[0].InputText)
}
