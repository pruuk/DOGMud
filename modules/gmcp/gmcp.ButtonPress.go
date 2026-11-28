package gmcp

import (
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// pressButton is a tap on a touch button: pressButtonAs with long false
// (decision A25 of touch plan 3a-1).
func pressButton(u *users.UserRecord, id string) bool {
	return pressButtonAs(u, id, false)
}

// pressButtonAs runs a touch button the player pressed (#781 for movement,
// owner rulings 7 and 8; #779 for every other kind, touch arc spec 3 section
// 6). The client sends only the id and whether it was a long press
// (Char.Button.Press {"id": ..., "long": ...}). A movement id resolves
// through buttons.Resolve; any other through buttons.Press, which checks it
// against what the deck shows now: a role's provider, a shortcut's content,
// a level item's level, room and object. The line it gives is queued as
// typed input at the current turn, through the same per-user input queue as
// typing: the same parser, and a menu or a page stop treats it as typing. It
// also carries events.CmdButton, so world.processInput drops it if a prompt
// has opened by the time it runs, TryCommand skips the player's aliases for
// it, and processInput queues events.ButtonLineDone once it has run; a
// press in a level that stays open is noted (buttons.NoteStay), so that
// level is rebuilt then (P1).
//
// A press is a command from the player's client (events.CmdFromClient), as a
// typed line and a Char.Action.Try are: it counts against the player's
// pending inputs (Network.MaxPendingInputs) and runs at the client pace, one
// per tick. At the cap it is not queued, and events.TryAddToQueue reports the
// refusal (refusal.InputQueueFull, sent by inputQueueHandler); the press
// carries CmdTyped, so it is reported as a refused typed line is. A refused
// press is never retried: the player may have moved by then, and the web
// client greys the deck while the queue is full (Char.Input.Queue).
//
// An id that is not current is refused as stale (stalePress), with one line
// that never repeats the id, so a crafted, foreign or old id all read the
// same. A provider that panics while the press resolves is contained
// (containButtons, at that button's press site, so it is logged once however
// often it is tapped) and the press is stale.
//
// While a prompt is open a press does nothing: a prompt takes the next typed
// line as its answer, and a button is never an answer (D13; prompt buttons
// come in plan 3f).
//
// It reports whether the press was queued.
func pressButtonAs(u *users.UserRecord, id string, long bool) bool {
	if u.GetPrompt() != nil {
		return false
	}
	line, ok := buttons.Resolve(u.UserId, u.Character.RoomId, id)
	stay := false
	if !ok {
		if room := rooms.LoadRoom(u.Character.RoomId); room != nil {
			// Only a role's or a shortcut's press runs a provider, and their
			// ids are stable; a level item's press calls none. The site is
			// still named by buttons.Site, as an Open's is.
			containButtons(u.UserId, buttonsSitePress(u.UserId, id), func() {
				res := buttons.Press(buttons.NewContext(u, room), id, long)
				line, ok, stay = res.Line, res.OK, res.Stay
			})
		}
	}
	if !ok {
		stalePress(u)
		return false
	}
	queued := u.CommandFlagged(line, events.CmdTyped|events.CmdFromClient|events.CmdButton)
	if queued && stay {
		buttons.NoteStay(u.UserId)
	}
	return queued
}

// stalePress answers a press whose id is not current. The refusal queues
// events.RoomExitsChanged so Room.Info goes out again and the next movement
// press is current; that event merges per player while queued, and a stale
// press that finds one already waiting adds no second line, so a run of
// stale presses reads one line and builds Room.Info once. A deck connection
// also gets Char.Buttons with reset (section 6); that update merges per
// player while queued.
func stalePress(u *users.UserRecord) {
	refresh := events.RoomExitsChanged{UserId: u.UserId}
	if !events.IsQueued(refresh) {
		refusal.StaleButton(u)
	}
	events.AddToQueue(refresh)
	if deckConnection(u.ConnectionId()) {
		events.AddToQueue(GMCPButtonsUpdate{UserId: u.UserId, Reset: true})
	}
}

// openButton answers Char.Button.Open {id, seq, long} (#779, section 6) with a
// Char.Button.Level echoing seq, or Char.Buttons with reset when the level
// asked for no longer applies, so every Open is answered (P3, P4). Only a
// deck connection is answered (decision A24). A provider that panics while
// the level builds is contained (containButtons) and answers reset.
func openButton(u *users.UserRecord, id string, seq int, long bool) {
	if !deckConnection(u.ConnectionId()) {
		return
	}
	room := rooms.LoadRoom(u.Character.RoomId)
	if room == nil {
		return
	}
	// The build and the send run at this button's Open site, and only a
	// success there clears its record: a broken button tapped again and again
	// logs once, whatever succeeds in between (the round watcher, a queued
	// update, another button).
	answered := false
	containButtons(u.UserId, buttonsSiteOpen(u.UserId, id), func() {
		sendLevel(u, buttons.Open(buttons.NewContext(u, room), id, seq, long))
		answered = true
	})
	if !answered {
		resetAfterPanic(u)
	}
}

// resetAfterPanic is openButton's fallback when a provider panicked: the
// client still gets Char.Buttons with reset. A panic here too (a broken top)
// is contained and logged once at its own site, buttonsSiteOpenReset; a
// success clears nothing, so the Open's record stands.
func resetAfterPanic(u *users.UserRecord) {
	defer func() {
		if r := recover(); r != nil {
			logButtonsPanic(u.UserId, buttonsSiteOpenReset, r)
		}
	}()
	sendButtons(u, true)
}
