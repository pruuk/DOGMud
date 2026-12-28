package gmcp

import (
	"fmt"
	"regexp"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// Char.Buttons and Char.Button.Level (#779, touch arc spec 3, section 6).
//
// Only a deck connection gets them: a web client that reported, in
// Client.Display, a showing deck of a shape the layouts know
// (buttons.GridOf). Telnet, Mudlet and the AI port get nothing new.
//
// Char.Buttons is the top level. As Room.Info's exits are
// (gmcp.RoomExitsWatch.go), it is checked once a round: the module builds it
// (buttons.BuildTop) and sends it only when its signature differs from the
// last one sent to that player, so idle rounds send nothing (guard 9). It is
// also sent with reset when an open level expires: a state change (seen by
// the round check, sent at once), and through the merged GMCPButtonsUpdate a
// room change, a new deck (P2, P7, D40), a stale press and an Open the server
// cannot answer with a level (answerReset, gmcp.ButtonPress.go); a reset
// update expires the open level again as it goes out. Char.Button.Level
// answers an Open (openButton) and, for a level that stays open, each of its
// presses once that press's line has run (events.ButtonLineDone, P1).
// The top is also checked after every line a deck player sends and whenever
// a menu or prompt opens or closes (plan 3f decision C11), so a talk list
// giving way to a card, a new question or a page stop reaches the client at
// once, not at the next round. So is a change into or out of a fight
// (events.CombatStateChanged): the round's check runs before the round's
// combat and can sample a player a mob's swing is about to commit.
//
// A provider is code other plans register, and a shortcut provider that
// shows a face with no Key panics in buttons.ShortcutId on purpose. Every
// per-player build here runs under containButtons, so one player's provider
// cannot take the round down for everyone, and its panic is logged once per
// change of failure at its site.

// init registers the listeners for the Char.Buttons watcher and its resets.
func init() {
	events.RegisterListener(events.NewRound{}, buttonsWatchHandler)
	events.RegisterListener(GMCPButtonsUpdate{}, buttonsUpdateHandler)
	events.RegisterListener(events.RoomChange{}, buttonsRoomChangeHandler)
	events.RegisterListener(events.MobDeath{}, buttonsMobDeathHandler)
	events.RegisterListener(events.PlayerSpawn{}, buttonsPlayerSpawnHandler)
	events.RegisterListener(events.PlayerDespawn{}, buttonsDespawnHandler)
	events.RegisterListener(events.ButtonLineDone{}, buttonLineDoneHandler)
	events.RegisterListener(events.UserSettingChanged{}, buttonsSettingChangedHandler)
	events.RegisterListener(events.MenuChanged{}, buttonsMenuChangedHandler)
	events.RegisterListener(events.CombatStateChanged{}, buttonsCombatStateChangedHandler)
	events.RegisterListener(events.ConditionsEnded{}, buttonsConditionsEndedHandler)
	events.RegisterListener(events.ButtonStale{}, buttonStaleHandler)
	registerButtonsInputDoneListener()
}

// GMCPButtonsUpdate asks for a player's Char.Buttons now; Reset sends it
// whether or not it changed, with reset set.
type GMCPButtonsUpdate struct {
	UserId int
	Reset  bool
}

// Type names the event for the listener registry.
func (g GMCPButtonsUpdate) Type() string { return `GMCPButtonsUpdate` }

// UniqueID merges the updates queued for one player; a reset keys apart, so
// a plain update queued first cannot swallow it.
func (g GMCPButtonsUpdate) UniqueID() string {
	if g.Reset {
		return `GMCPButtonsUpdate-reset-` + strconv.Itoa(g.UserId)
	}
	return `GMCPButtonsUpdate-` + strconv.Itoa(g.UserId)
}

// lastSentButtons is the buttons.Signature of the Char.Buttons last sent to
// each player, by user id. Guarded by lastSentButtonsMu.
var lastSentButtons = map[int]string{}

// lastSentButtonsMu guards lastSentButtons.
var lastSentButtonsMu sync.Mutex

// forgetSentButtons drops a player's record, so the next check sends.
func forgetSentButtons(userId int) {
	lastSentButtonsMu.Lock()
	delete(lastSentButtons, userId)
	lastSentButtonsMu.Unlock()
}

// The sites a provider runs at, for containButtons and the failure record. A
// site names one thing that can break: the top build, a stay level's rebuild,
// and one button's Open or press (buttonsSiteOpen, buttonsSitePress). A
// success clears only its own site, so a broken button stays logged once
// however often the round watcher, a queued update or another button
// succeeds.
const (
	// buttonsSiteTop is the top build: the round watcher and a queued update,
	// including the reset that answers a stale press or Open (answerReset).
	buttonsSiteTop = `top`
	// buttonsSiteStay is a stay level rebuilt after its press ran.
	buttonsSiteStay = `stay refresh`
)

// buttonsSiteOpen is the site of userId's Open of button id, named by
// buttons.Site so a level item or Back, whose id is new on every build, keeps
// one site: a broken level reached through an item is logged once, and it
// leaves one record, however often its parent is rebuilt and the item tapped.
// It is taken before the Open runs, while id is still held. An id not held
// shares one "stale" site.
func buttonsSiteOpen(userId int, id string) string { return `open ` + buttonsSiteOf(userId, id) }

// buttonsSitePress is the site of userId's press of button id, named as
// buttonsSiteOpen names an Open. Only a role's or a shortcut's press runs a
// provider (its Line); a level item's press runs its stored line and calls
// no provider (buttons.Press), so its site never records a failure.
func buttonsSitePress(userId int, id string) string { return `press ` + buttonsSiteOf(userId, id) }

// buttonsSiteOf is buttons.Site, or "stale" for an id userId does not hold.
func buttonsSiteOf(userId int, id string) string {
	if s := buttons.Site(userId, id); s != `` {
		return s
	}
	return `stale`
}

// lastButtonsFailure is the failure (buttonsFailureKey) last logged for each
// player at each site (user id, then site), so a provider that fails every
// round or every tap is logged once, not each time. Guarded by
// lastButtonsFailureMu.
var lastButtonsFailure = map[int]map[string]string{}

// lastButtonsFailureMu guards lastButtonsFailure.
var lastButtonsFailureMu sync.Mutex

// buttonsFailureHex is a hex address (0xc000a1b2) in a panic's text.
var buttonsFailureHex = regexp.MustCompile(`0x[0-9a-fA-F]+`)

// buttonsFailureDigits is a run of digits in a panic's text.
var buttonsFailureDigits = regexp.MustCompile(`[0-9]+`)

// buttonsFailureKey is what tells one failure from another: the panic
// value's type and its text with every hex address and then every run of
// digits made one "#", so a panic that names a round, a count, an id or an
// address is the same failure each time.
func buttonsFailureKey(r any) string {
	text := buttonsFailureHex.ReplaceAllString(fmt.Sprint(r), `#`)
	return fmt.Sprintf("%T: %s", r, buttonsFailureDigits.ReplaceAllString(text, `#`))
}

// buttonsFailureNew records the failure r for userId at site and reports
// whether it differs (buttonsFailureKey) from the one last recorded there, so
// the caller logs it.
func buttonsFailureNew(userId int, site string, r any) bool {
	what := buttonsFailureKey(r)
	lastButtonsFailureMu.Lock()
	defer lastButtonsFailureMu.Unlock()
	bySite := lastButtonsFailure[userId]
	if last, seen := bySite[site]; seen && last == what {
		return false
	}
	if bySite == nil {
		bySite = map[string]string{}
		lastButtonsFailure[userId] = bySite
	}
	bySite[site] = what
	return true
}

// buttonsFailureOK forgets userId's recorded failure at site after a good run
// there; the player's other sites keep theirs.
func buttonsFailureOK(userId int, site string) {
	lastButtonsFailureMu.Lock()
	defer lastButtonsFailureMu.Unlock()
	bySite := lastButtonsFailure[userId]
	if _, seen := bySite[site]; !seen {
		return
	}
	delete(bySite, site)
	if len(bySite) == 0 {
		delete(lastButtonsFailure, userId)
	}
}

// buttonsFailureForget forgets every failure recorded for userId, at every
// site (a despawn).
func buttonsFailureForget(userId int) {
	lastButtonsFailureMu.Lock()
	delete(lastButtonsFailure, userId)
	lastButtonsFailureMu.Unlock()
}

// logButtonsPanic logs a contained panic r for userId at site, with a stack,
// when it differs from the failure last recorded there (buttonsFailureNew).
func logButtonsPanic(userId int, site string, r any) {
	if buttonsFailureNew(userId, site, r) {
		mudlog.Error("gmcp.Buttons", "userId", userId, "site", site, "panic", r,
			"skipped", "this player, this time", "stack", string(debug.Stack()))
	}
}

// containButtons runs f for one player at site and contains a panic from it:
// a provider's, or the deliberate one buttons.ShortcutId raises for a face
// with no Key. The panic is logged with the user id, the site and a stack,
// once per change of failure at that site, and that player is skipped. A run
// that finishes clears that site's record only.
func containButtons(userId int, site string, f func()) {
	failed := true
	defer func() {
		r := recover()
		if r == nil {
			if !failed {
				buttonsFailureOK(userId, site)
			}
			return
		}
		logButtonsPanic(userId, site, r)
	}()
	f()
	failed = false
}

// buttonsPlayerSpawnHandler answers a login or a reclaimed session: the new
// connection holds no level and has been sent nothing, but the user record
// and its last-sent signature survive a reconnect, and the client's
// Client.Display came before login (user id 0). So the open level goes and
// the next round sends the top again.
func buttonsPlayerSpawnHandler(e events.Event) events.ListenerReturn {
	evt, ok := e.(events.PlayerSpawn)
	if !ok || evt.UserId == 0 {
		return events.Continue
	}
	buttons.ExpireLevel(evt.UserId)
	forgetSentButtons(evt.UserId)
	queueButtonsUpdate(evt.UserId)
	return events.Continue
}

// deckConnection reports whether connectionId is a web client whose deck
// shows in a shape the layouts know.
func deckConnection(connectionId uint64) bool {
	return isGMCPEnabled(connectionId) && isWebClientConnection(connectionId) &&
		buttons.GridOf(connections.GetClientSettings(connectionId).Deck) != buttons.GridNone
}

// sendButtons builds u's top level and queues Char.Buttons when it differs
// from the last one sent, or always with reset set. It reports whether it
// queued one. A player out of a fight loses the fight record here even when
// no deck is built for them (plan 3c K19), so the next fight starts fresh.
func sendButtons(u *users.UserRecord, reset bool) bool {
	if u == nil || u.Character == nil {
		return false
	}
	if !u.Character.IsInCombat() {
		buttons.EndFight(u.UserId)
	}
	if !deckConnection(u.ConnectionId()) {
		return false
	}
	room := rooms.LoadRoom(u.Character.RoomId)
	if room == nil {
		return false
	}
	top := buttons.BuildTop(buttons.NewContext(u, room))
	sig := buttons.Signature(top)
	lastSentButtonsMu.Lock()
	last, sent := lastSentButtons[u.UserId]
	if !reset && sent && last == sig {
		lastSentButtonsMu.Unlock()
		return false
	}
	lastSentButtons[u.UserId] = sig
	lastSentButtonsMu.Unlock()
	top.Reset = reset
	events.AddToQueue(GMCPOut{UserId: u.UserId, Module: `Char.Buttons`, Payload: top})
	return true
}

// sendLevel queues a Char.Button.Level, or resets the deck (answerReset) when
// the level asked for no longer applies (P3, P4).
func sendLevel(u *users.UserRecord, res buttons.OpenResult) {
	if res.Reset {
		answerReset(u)
		return
	}
	events.AddToQueue(GMCPOut{UserId: u.UserId, Module: `Char.Button.Level`, Payload: res.Level})
}

// buttonsWatchHandler runs each round: for each deck connection,
// refreshButtons.
func buttonsWatchHandler(e events.Event) events.ListenerReturn {
	if _, ok := e.(events.NewRound); !ok {
		return events.Continue
	}
	for _, u := range users.GetAllActiveUsers() {
		if u.UserId == 0 || u.Character == nil || !deckConnection(u.ConnectionId()) {
			continue
		}
		containButtons(u.UserId, buttonsSiteTop, func() { refreshButtons(u, false) })
	}
	return events.Continue
}

// buttonsUpdateHandler sends a queued update. A reset sends the client to the
// top level, so the open level expires as it goes out too: a level opened
// after the reset was queued (in the same pass) is not left held behind a
// client showing the top.
func buttonsUpdateHandler(e events.Event) events.ListenerReturn {
	evt, ok := e.(GMCPButtonsUpdate)
	if !ok {
		return events.Cancel
	}
	if evt.Reset {
		buttons.ExpireLevel(evt.UserId)
	}
	containButtons(evt.UserId, buttonsSiteTop, func() {
		if u := users.GetByUserId(evt.UserId); u != nil {
			refreshButtons(u, evt.Reset)
		}
	})
	return events.Continue
}

// refreshButtons sends u's top when it changed, or with reset when reset is
// asked or when u's open level was built in a state u has left (P2): that
// level expires now. The round watcher and every queued update share it, so
// a state change seen by an update after a line (plan 3f decision C11) goes
// out once, with reset, and the next round has nothing more to send.
func refreshButtons(u *users.UserRecord, reset bool) {
	if st, open := buttons.OpenLevelState(u.UserId); open && st != buttons.StateOf(u) {
		buttons.ExpireLevel(u.UserId)
		reset = true
	}
	sendButtons(u, reset)
}

// buttonsConditionsEndedHandler refreshes the player's touch deck immediately
// when a renewable condition ends (plan 3g-3, D6/D9).
func buttonsConditionsEndedHandler(e events.Event) events.ListenerReturn {
	evt, ok := e.(events.ConditionsEnded)
	if !ok || evt.UserId <= 0 {
		return events.Continue
	}
	for _, ec := range evt.Ended {
		if ec.Renewable {
			queueButtonsUpdate(evt.UserId)
			break
		}
	}
	return events.Continue
}

// queueButtonsUpdate asks for userId's top when they are on a deck
// connection; the update merges per player while queued.
func queueButtonsUpdate(userId int) {
	u := users.GetByUserId(userId)
	if u == nil || !deckConnection(u.ConnectionId()) {
		return
	}
	events.AddToQueue(GMCPButtonsUpdate{UserId: userId})
}

// registerButtonsInputDoneListener registers buttonsInputDoneHandler as a
// Last listener, after hooks.Pager_ReplyEnd (a plain listener, registered
// later from main.go, goes before every Last one). The update it queues runs
// after every InputDone listener has returned in any case, so the top it
// builds sees the pages that line's reply was cut into.
func registerButtonsInputDoneListener() {
	events.RegisterListener(events.InputDone{}, buttonsInputDoneHandler, events.Last)
}

// buttonsInputDoneHandler checks a deck player's top once each of their
// lines has been handled (plan 3f decision C11): typed, a macro's piece or a
// button's press. inputDoneHandler skips lines with no seq, and a press's
// line has none, so this is its own listener.
func buttonsInputDoneHandler(e events.Event) events.ListenerReturn {
	if evt, ok := e.(events.InputDone); ok && evt.UserId > 0 {
		queueButtonsUpdate(evt.UserId)
	}
	return events.Continue
}

// buttonsMenuChangedHandler checks a deck player's top when their first menu
// or prompt opens or their last one closes (C11), which a follow, a room
// change or a queued talk event can do outside any line of theirs.
func buttonsMenuChangedHandler(e events.Event) events.ListenerReturn {
	if evt, ok := e.(events.MenuChanged); ok && evt.UserId > 0 {
		queueButtonsUpdate(evt.UserId)
	}
	return events.Continue
}

// buttonsCombatStateChangedHandler checks a deck player's top when they go
// into or out of a fight. The round's check runs before the round's combat
// (this module's NewRound listener is registered before main.go registers
// hooks' DoCombat), so a mob's swing that commits a player who broke off
// would otherwise reach the deck a round late, with no Flee.
func buttonsCombatStateChangedHandler(e events.Event) events.ListenerReturn {
	if evt, ok := e.(events.CombatStateChanged); ok && evt.UserId > 0 {
		queueButtonsUpdate(evt.UserId)
	}
	return events.Continue
}

// buttonStaleHandler answers world.processInput's refusal of a choice whose
// object closed while its line waited (events.ButtonStale, plan 3f decision
// C8) as a stale press is answered at receipt: one line, and the deck reset.
func buttonStaleHandler(e events.Event) events.ListenerReturn {
	evt, ok := e.(events.ButtonStale)
	if !ok || evt.UserId == 0 {
		return events.Continue
	}
	if u := users.GetByUserId(evt.UserId); u != nil {
		stalePress(u)
	}
	return events.Continue
}

// buttonsRoomChangeHandler expires a player's open level when they change
// rooms by any road (a move, follow, flee, summon, respawn) and asks for the
// top with reset (P2). When a mob enters or leaves a room, deck players in
// either room get a coalesced top refresh so Attack/Interact buttons update
// without waiting for the next round tick.
func buttonsRoomChangeHandler(e events.Event) events.ListenerReturn {
	evt, ok := e.(events.RoomChange)
	if !ok {
		return events.Continue
	}
	if evt.MobInstanceId > 0 {
		queueButtonsUpdateForRoom(evt.FromRoomId)
		if evt.ToRoomId != evt.FromRoomId {
			queueButtonsUpdateForRoom(evt.ToRoomId)
		}
		return events.Continue
	}
	if evt.UserId < 1 {
		return events.Continue
	}
	if buttons.ExpireLevel(evt.UserId) {
		events.AddToQueue(GMCPButtonsUpdate{UserId: evt.UserId, Reset: true})
	}
	return events.Continue
}

// buttonsMobDeathHandler refreshes the touch deck for deck players in the room
// where a mob died so Corpse / Attack / Interact buttons update right away.
func buttonsMobDeathHandler(e events.Event) events.ListenerReturn {
	evt, ok := e.(events.MobDeath)
	if !ok || evt.RoomId == 0 {
		return events.Continue
	}
	queueButtonsUpdateForRoom(evt.RoomId)
	return events.Continue
}

// queueButtonsUpdateForRoom queues a coalesced Char.Buttons check for every
// deck-connected player currently in roomId.
func queueButtonsUpdateForRoom(roomId int) {
	if roomId == 0 {
		return
	}
	room := rooms.LoadRoom(roomId)
	if room == nil {
		return
	}
	for _, uid := range room.GetPlayers() {
		queueButtonsUpdate(uid)
	}
}

// buttonsDespawnHandler forgets the last Char.Buttons sent to a player who
// left, clears their failure record at every site, and sends an empty reset
// Char.Buttons frame so the web client hides the deck immediately even if the
// socket stays open across logout (#988).
func buttonsDespawnHandler(e events.Event) events.ListenerReturn {
	if evt, ok := e.(events.PlayerDespawn); ok && evt.UserId > 0 {
		if u := users.GetByUserId(evt.UserId); u != nil && deckConnection(u.ConnectionId()) {
			events.AddToQueue(GMCPOut{UserId: evt.UserId, Module: `Char.Buttons`, Payload: buttons.Top{Reset: true}})
		}
		forgetSentButtons(evt.UserId)
		buttonsFailureForget(evt.UserId)
	}
	return events.Continue
}

// buttonsDeckChanged answers a new deck report (a rotation, a reconnect,
// the controls turned on or off): the open level goes and the top is sent
// again, with reset, for the new grid (P7, D40).
func buttonsDeckChanged(connectionId uint64) {
	uid := userIdForConnection(connectionId)
	if uid <= 0 {
		return
	}
	buttons.ExpireLevel(uid)
	forgetSentButtons(uid)
	events.AddToQueue(GMCPButtonsUpdate{UserId: uid, Reset: true})
}

// buttonsSettingChangedHandler resets the deck when a player's screen reader
// setting changes (set screenreader, or turned on at login or creation): the
// fold reads the setting as well as the connection's report (D30, B4).
func buttonsSettingChangedHandler(e events.Event) events.ListenerReturn {
	evt, ok := e.(events.UserSettingChanged)
	if !ok || evt.UserId == 0 || !strings.EqualFold(evt.Name, `screenreader`) {
		return events.Continue
	}
	u := users.GetByUserId(evt.UserId)
	if u == nil || !deckConnection(u.ConnectionId()) {
		return events.Continue
	}
	buttonsDeckChanged(u.ConnectionId())
	return events.Continue
}

// buttonLineDoneHandler rebuilds a stay level once one of its presses has
// run (P1).
func buttonLineDoneHandler(e events.Event) events.ListenerReturn {
	evt, ok := e.(events.ButtonLineDone)
	if !ok {
		return events.Cancel
	}
	u := users.GetByUserId(evt.UserId)
	if u == nil || u.Character == nil || !deckConnection(u.ConnectionId()) {
		return events.Continue
	}
	room := rooms.LoadRoom(u.Character.RoomId)
	if room == nil {
		return events.Continue
	}
	containButtons(evt.UserId, buttonsSiteStay, func() {
		if res, ok := buttons.RefreshStay(buttons.NewContext(u, room)); ok {
			sendLevel(u, res)
		}
	})
	return events.Continue
}
