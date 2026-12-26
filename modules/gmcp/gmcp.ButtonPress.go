package gmcp

import (
	"fmt"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/messaging"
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
// has opened by the time it runs, and TryCommand skips the player's aliases
// for it. A choice press (pressChoice) also carries the object it answers
// (events.Input.Owner): processInput refuses it as stale when that object
// is no longer what the player is answering, and otherwise lets it answer
// an open prompt's question, as the typed line would (plan 3f decision C8).
// A press in a level that stays open also carries events.CmdButtonStay
// and is noted (buttons.NoteStay); processInput queues
// events.ButtonLineDone once that line has run, so the level is rebuilt
// after its own press (P1), never after a movement or role press's line.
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
// A choice (an answer of a talk, a prompt question or a page stop, which
// buttons.ResolveMenu knows) is resolved first and queued with the object it
// answers (pressChoice, plan 3f decision C9). While a prompt is open any
// other press does nothing: a prompt takes a typed line or its own choice as
// its answer, never a T, role or shortcut press (D13, R5), which does
// nothing. An id the player holds as nothing at all under a prompt (no
// movement, role, shortcut, level item or answer) is refused as stale, as a
// stale talk choice is, so the player sees the line and the deck comes back
// (plan 3f decision C88): an answer of an earlier question, whose ids the
// next question's replaced. An item of a level still held when the prompt
// opened does nothing, as a T press does, until the deck update that follows
// the opening (after the line, or on events.MenuChanged) expires the level
// and resets the deck; after that its id reads as stale
// (buttons.ExpiredItem). Out of a prompt, an item of a level a state change
// expired runs as the item is now (buttons.Press, owner ruling 2026-12-05).
//
// It reports whether the press was queued.
func pressButtonAs(u *users.UserRecord, id string, long bool) bool {
	if owner, line, ok := buttons.ResolveMenu(u.UserId, id); ok {
		return pressChoice(u, owner, line)
	}
	if u.GetPrompt() != nil {
		if _, moves := buttons.Resolve(u.UserId, u.Character.RoomId, id); !moves && (buttons.Site(u.UserId, id) == `` || buttons.ExpiredItem(u.UserId, id)) {
			stalePress(u)
		}
		return false
	}
	line, ok := buttons.Resolve(u.UserId, u.Character.RoomId, id)
	stay := false
	var trigger *users.UserTrigger
	if !ok {
		if room := rooms.LoadRoom(u.Character.RoomId); room != nil {
			// A role's or a shortcut's press runs a provider, and their ids
			// are stable; so does a press on an item of a level a state
			// change expired, which rebuilds that level (owner ruling
			// 2026-12-05). The site is named by buttons.Site, as an Open's is.
			containButtons(u.UserId, buttonsSitePress(u.UserId, id), func() {
				res := buttons.Press(buttons.NewContext(u, room), id, long)
				line, trigger, ok, stay = res.Line, res.Trigger, res.OK, res.Stay
			})
		}
	}
	if !ok {
		stalePress(u)
		return false
	}
	if trigger != nil {
		createSourcedTriggerFromPress(u, *trigger)
		return true
	}
	flags := events.CmdTyped | events.CmdFromClient | events.CmdButton
	if stay {
		flags |= events.CmdButtonStay
	}
	queued := u.CommandFlagged(line, flags)
	if queued && stay {
		buttons.NoteStay(u.UserId)
	}
	return queued
}

// createSourcedTriggerFromPress persists a server-owned sourced trigger
// created by a touch button press (plan 3g-3, spec §10.3): deduplicated on
// (Source, Key) via EnsureSourcedTrigger, refusing at the cap via
// refuseAutomation, and emitting AutomationChanged on creation.
func createSourcedTriggerFromPress(u *users.UserRecord, tr users.UserTrigger) {
	_, alreadyExisted, err := u.EnsureSourcedTrigger(tr)
	if err != nil {
		refuseAutomation(u, err, `trigger`, `triggers`)
		return
	}
	if alreadyExisted {
		u.SendText(messaging.CategorySystem, `That is already set.`)
		return
	}
	events.AddToQueue(events.AutomationChanged{UserId: u.UserId})
	u.SendText(messaging.CategorySystem, fmt.Sprintf(`Trigger set: %s.`, tr.Name))
}

// pressChoice queues line, the answer a choice the deck showed was issued
// with, bound to owner, the object it answers (plan 3f decisions C7 to C9).
// A choice whose owner is no longer what the player is answering is refused
// at once as any stale press is; world.processInput checks the owner again
// when the line runs, since a line queued ahead of it may change what is
// open. A long press on a choice is a tap (A20). The line passes the prompt
// gates because a choice answers the question it was issued for (R5).
func pressChoice(u *users.UserRecord, owner any, line string) bool {
	if owner != u.AnswerOwner() {
		stalePress(u)
		return false
	}
	return u.CommandAnswer(line, events.CmdTyped|events.CmdFromClient|events.CmdButton, owner)
}

// stalePress answers a press whose id is not current. The refusal queues
// events.RoomExitsChanged so Room.Info goes out again and the next movement
// press is current; that event merges per player while queued, and a stale
// press that finds one already waiting adds no second line, so a run of
// stale presses reads one line and builds Room.Info once. The deck is reset
// (answerReset).
func stalePress(u *users.UserRecord) {
	refresh := events.RoomExitsChanged{UserId: u.UserId}
	if !events.IsQueued(refresh) {
		refusal.StaleButton(u)
	}
	events.AddToQueue(refresh)
	answerReset(u)
}

// answerReset sends u's client back to the top level (section 6: a stale
// press, an Open the server cannot answer with a level). The open level
// expires now, so its ids are stale and a stay refresh still waiting finds
// no level (buttons.RefreshStay). A deck connection gets Char.Buttons with
// reset through GMCPButtonsUpdate, which merges per player while queued: a
// run of stale presses or Opens in one pass builds the top once and sends
// one frame, and that frame answers each of them.
func answerReset(u *users.UserRecord) {
	buttons.ExpireLevel(u.UserId)
	if deckConnection(u.ConnectionId()) {
		events.AddToQueue(GMCPButtonsUpdate{UserId: u.UserId, Reset: true})
	}
}

// openButton answers Char.Button.Open {id, seq, long} (#779, section 6) with a
// Char.Button.Level echoing seq, or Char.Buttons with reset when the level
// asked for no longer applies, so every Open is answered (P3, P4). The reset
// goes through answerReset's merged update and carries no seq, as it never
// did: reset sends the client to the top level whatever Open it was waiting
// on. Only a deck connection is answered (decision A24). A provider that
// panics while the level builds is contained (containButtons) and answers
// reset.
//
// An Open has no per-round budget. A current one asks one provider for one
// level, whose items are bounded by what the room holds, and replaces the
// level held before, so the ids a player holds do not grow; that is the work
// of the other unbudgeted Char.* ops. The top build, which asks every
// provider, runs from an Open only through the merged reset update (the
// round watcher builds it every round too).
func openButton(u *users.UserRecord, id string, seq int, long bool) {
	if !deckConnection(u.ConnectionId()) {
		return
	}
	room := rooms.LoadRoom(u.Character.RoomId)
	if room == nil {
		return
	}
	// The build runs at this button's Open site, and only a success there
	// clears its record: a broken button tapped again and again logs once,
	// whatever succeeds in between (the round watcher, a queued update,
	// another button). The reset after a panic is the merged update, so the
	// top it builds runs at the top site (buttonsUpdateHandler).
	answered := false
	containButtons(u.UserId, buttonsSiteOpen(u.UserId, id), func() {
		res := buttons.Open(buttons.NewContext(u, room), id, seq, long)
		sendLevel(u, res)
		if !res.Reset && res.Line != `` && u.GetPrompt() == nil {
			if cd := connections.Get(u.ConnectionId()); cd == nil || !cd.AIRateLimited() {
				u.CommandFlagged(res.Line, events.CmdTyped|events.CmdFromClient|events.CmdButton)
			}
		}
		answered = true
	})
	if !answered {
		answerReset(u)
	}
}
