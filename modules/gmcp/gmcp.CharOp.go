package gmcp

import (
	"encoding/json"
	"errors"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/usercommands"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// GMCPCharOp carries an inbound, state-touching Char.* request from the
// per-connection goroutine to MainWorker.
//
// HandleIAC runs on the connection goroutine, which is genuinely concurrent
// with the world tick. Char.Automation.*, Char.Action.Try and Char.Quests.Focus
// all read/write shared game state (user records, the room manager's plain maps
// via rooms.LoadRoom, quest progress). Doing that work inline races MainWorker
// and can trigger Go's uncatchable "fatal error: concurrent map read and map
// write". This mirrors GMCPBuildOp: copy the payload, queue the op, and do the
// real work in handleCharOp, which runs on MainWorker under util.LockMud().
type GMCPCharOp struct {
	ConnectionId uint64
	Command      string
	Payload      []byte
}

func (e GMCPCharOp) Type() string { return `GMCPCharOp` }

// handleCharOp processes a deferred Char.* request on the MainWorker goroutine.
// The bodies below are the former inline HandleIAC cases, unchanged apart from
// resolving the connection id from the event.
func (g *GMCPModule) handleCharOp(e events.Event) events.ListenerReturn {

	evt, ok := e.(GMCPCharOp)
	if !ok {
		return events.Cancel
	}

	switch evt.Command {

	case `Char.Automation.Set`:
		// Peek the kind, then unmarshal the payload into the matching type.
		var kindOnly struct {
			Kind string `json:"kind"`
		}
		if err := json.Unmarshal(evt.Payload, &kindOnly); err == nil {
			switch kindOnly.Kind {
			case `tick`:
				var decoded users.UserTick
				if err := json.Unmarshal(evt.Payload, &decoded); err == nil {
					if uid := userIdForConnection(evt.ConnectionId); uid > 0 {
						if u := users.GetByUserId(uid); u != nil {
							if _, err := u.SetTick(decoded); err != nil {
								refuseAutomation(u, err, `tick`, `ticks`)
								break
							}
							events.AddToQueue(events.AutomationChanged{UserId: uid})
						}
					}
				}
			case `trigger`:
				var decoded users.UserTrigger
				if err := json.Unmarshal(evt.Payload, &decoded); err == nil {
					// Source and Key are server-owned (spec §10.3, BAR A-004):
					// always clear client-supplied values on ingress. When
					// updating an existing server-created sourced trigger
					// (e.g. toggling enabled or editing commands), preserve its
					// existing server-owned Source/Key and blank Pattern.
					decoded.Source = ``
					decoded.Key = ``
					if uid := userIdForConnection(evt.ConnectionId); uid > 0 {
						if u := users.GetByUserId(uid); u != nil {
							if decoded.Id > 0 {
								for _, existing := range u.Triggers {
									if existing.Id == decoded.Id && existing.Source != `` {
										decoded.Source = existing.Source
										decoded.Key = existing.Key
										decoded.Pattern = ``
										break
									}
								}
							}
							if _, err := u.SetTrigger(decoded); err != nil {
								refuseAutomation(u, err, `trigger`, `triggers`)
								break
							}
							events.AddToQueue(events.AutomationChanged{UserId: uid})
						}
					}
				}
			}
		}

	case `Char.Automation.Remove`:
		var decoded struct {
			Kind string `json:"kind"`
			Id   int    `json:"id"`
		}
		if err := json.Unmarshal(evt.Payload, &decoded); err == nil {
			if uid := userIdForConnection(evt.ConnectionId); uid > 0 {
				if u := users.GetByUserId(uid); u != nil {
					switch decoded.Kind {
					case `tick`:
						u.RemoveTick(decoded.Id)
						events.AddToQueue(events.AutomationChanged{UserId: uid})
					case `trigger`:
						u.RemoveTrigger(decoded.Id)
						events.AddToQueue(events.AutomationChanged{UserId: uid})
					}
				}
			}
		}

	case `Char.Conditions.RenewTrigger`:
		var req struct {
			ConditionId int `json:"condition_id"`
		}
		if err := json.Unmarshal(evt.Payload, &req); err != nil || req.ConditionId <= 0 {
			break
		}
		uid := userIdForConnection(evt.ConnectionId)
		if uid <= 0 {
			break
		}
		u := users.GetByUserId(uid)
		if u == nil || u.Character == nil {
			break
		}
		ro, ok := qualifyConditionRenewForUser(u, req.ConditionId)
		if !ok {
			u.SendText(messaging.CategoryError, `That effect cannot be auto-renewed.`)
			break
		}
		tr := buttons.RenewTriggerSpec(ro)
		createSourcedTriggerFromPress(u, *tr)

	case `Char.Inventory.Actions`:
		var req struct {
			Seq        int    `json:"seq"`
			Handle     string `json:"handle"`
			Collection string `json:"collection"`
		}
		if err := json.Unmarshal(evt.Payload, &req); err != nil {
			break
		}
		col, ok := usercommands.ParsePanelCollection(req.Collection)
		if !ok {
			break
		}
		uid := userIdForConnection(evt.ConnectionId)
		if uid <= 0 {
			break
		}
		u := users.GetByUserId(uid)
		if u == nil || u.Character == nil {
			break
		}
		resp := GMCPInventoryActionsPayload{
			Seq:        req.Seq,
			Handle:     req.Handle,
			Collection: string(col),
			Actions:    []GMCPInventoryAction{},
		}
		if room := rooms.LoadRoom(u.Character.RoomId); room != nil {
			name, acts := usercommands.PanelItemActions(u, room, col, req.Handle)
			resp.Name = name
			if len(acts) > 0 {
				resp.Actions = make([]GMCPInventoryAction, 0, len(acts))
				for _, a := range acts {
					resp.Actions = append(resp.Actions, GMCPInventoryAction{
						Label:   a.Label,
						Group:   panelActionGroup(a.Category),
						Command: a.Command,
						Op:      a.Op,
						Default: a.Default,
					})
				}
			}
		}
		events.AddToQueue(GMCPOut{
			UserId:  uid,
			Module:  `Char.InventoryActions`,
			Payload: resp,
		})

	case `Char.Inventory.DropWorn`:
		var req struct {
			Handle string `json:"handle"`
		}
		if err := json.Unmarshal(evt.Payload, &req); err != nil || req.Handle == `` {
			break
		}
		if cd := connections.Get(evt.ConnectionId); cd != nil && cd.AIRateLimited() {
			break
		}
		uid := userIdForConnection(evt.ConnectionId)
		if uid <= 0 {
			break
		}
		if maxPending := int(configs.GetNetworkConfig().MaxPendingInputs); maxPending > 0 && events.PendingInputs(uid) >= maxPending {
			break
		}
		u := users.GetByUserId(uid)
		if u == nil || u.Character == nil || u.Character.IsDisabled() || u.MenuOrPromptOpen() {
			break
		}
		if room := rooms.LoadRoom(u.Character.RoomId); room != nil {
			usercommands.DropWornItem(u, room, req.Handle)
		}

	case `Char.Action.Try`:
		var req struct {
			Id  int    `json:"id"`
			Seq int    `json:"seq,omitempty"`
			Cmd string `json:"cmd"`
		}
		if err := json.Unmarshal(evt.Payload, &req); err != nil {
			break
		}
		// ⚠️ EVERY exit from here MUST reply. The web client parks the action
		// queue on `inFlight` until a Char.Action.Result arrives for this seq,
		// and a silent break leaves it parked until the in-flight timeout.
		uid := userIdForConnection(evt.ConnectionId)
		if uid <= 0 {
			break // no user to reply TO; the client timeout is the only recourse
		}
		u := users.GetByUserId(uid)
		if u == nil {
			sendActionResult(uid, GMCPAction_Result{Id: req.Id, Seq: req.Seq, Status: "rejected", Reason: "no character"})
			break
		}
		// A Try spends the AI port's per-round command budget exactly as a
		// typed line does, from the same counter; a refused Try is dropped
		// with the same line the typed path sends. Other ports are unlimited.
		if cd := connections.Get(evt.ConnectionId); cd != nil && cd.AIRateLimited() {
			sendActionResult(uid, GMCPAction_Result{Id: req.Id, Seq: req.Seq, Status: "rejected", Reason: "rate limit"})
			break
		}
		room := rooms.LoadRoom(u.Character.RoomId)
		actor := actions.NewUserActorInRoom(u, room)
		result := actions.AutomationReadiness(actor, req.Cmd)
		// A Try is a command from the player's client: it counts against
		// their pending inputs and runs at the client pace. Refused at the
		// cap, it is answered "deferred" with PauseStaleness, so the client
		// tries it again later without burning staleness rounds.
		switch result.Status {
		case actions.ActionReady:
			if !u.CommandFlagged(req.Cmd, events.CmdFromClient) {
				sendActionResult(uid, GMCPAction_Result{Id: req.Id, Seq: req.Seq, Status: "deferred", Reason: actionQueueFullReason, PauseStaleness: true})
				break
			}
			sendActionResult(uid, GMCPAction_Result{Id: req.Id, Seq: req.Seq, Status: "fired", Spell: result.Spell})
		case actions.ActionDeferred:
			sendActionResult(uid, GMCPAction_Result{Id: req.Id, Seq: req.Seq, Status: "deferred", Reason: result.Reason, PauseStaleness: result.PauseStaleness})
		case actions.ActionRejected:
			// Run normally so the player sees the real error message.
			if !u.CommandFlagged(req.Cmd, events.CmdFromClient) {
				sendActionResult(uid, GMCPAction_Result{Id: req.Id, Seq: req.Seq, Status: "deferred", Reason: actionQueueFullReason, PauseStaleness: true})
				break
			}
			sendActionResult(uid, GMCPAction_Result{Id: req.Id, Seq: req.Seq, Status: "rejected", Reason: result.Reason})
		}

	case `Char.Button.Press`:
		// A touch button (#781, #779): the id and whether it was a long
		// press, never a command. A payload that does not decode does
		// nothing.
		var req struct {
			Id   string `json:"id"`
			Long bool   `json:"long"`
		}
		if err := json.Unmarshal(evt.Payload, &req); err != nil {
			break
		}
		uid := userIdForConnection(evt.ConnectionId)
		if uid <= 0 {
			break
		}
		u := users.GetByUserId(uid)
		if u == nil {
			break
		}
		// A press spends the AI port's per-round command budget as a typed
		// line and a Char.Action.Try do, from the same counter; a refused
		// press is dropped and the connection gets the typed path's line.
		// Other ports are unlimited.
		if cd := connections.Get(evt.ConnectionId); cd != nil && cd.AIRateLimited() {
			break
		}
		pressButtonAs(u, req.Id, req.Long)

	case `Char.Button.Open`:
		// A touch level (#779): the id, the client's seq and whether it was
		// a long press. It runs no command, so it spends nothing from the
		// AI port's budget (decision A24). A payload that does not decode
		// does nothing.
		var req struct {
			Id   string `json:"id"`
			Seq  int    `json:"seq"`
			Long bool   `json:"long"`
		}
		if err := json.Unmarshal(evt.Payload, &req); err != nil {
			break
		}
		uid := userIdForConnection(evt.ConnectionId)
		if uid <= 0 {
			break
		}
		u := users.GetByUserId(uid)
		if u == nil {
			break
		}
		openButton(u, req.Id, req.Seq, req.Long)

	case `Char.Input.Cleared`:
		// The web client's command box is empty while a set-aside holds
		// (plan 3c O9): there is no half-typed secret left to protect, so
		// the set-aside ends and the box unmasks, and the client's ticks and
		// triggers run again. With none pending (a line already took it)
		// nothing changes and nothing is replied. The payload is empty.
		uid := userIdForConnection(evt.ConnectionId)
		if uid <= 0 {
			break
		}
		// A line the client sent before the box emptied may still be
		// queued (world.go's clientInputWaits holds one a tick): Enter on
		// the password itself. The report waits behind every such line, so
		// that line takes the set-aside and never runs as a command. It is
		// deferred, never dropped: a queued button press, which leaves the
		// set-aside alone, must not leave the hold stuck (O9 review).
		if events.PendingInputs(uid) > 0 {
			return events.CancelAndRequeue
		}
		if u := users.GetByUserId(uid); u != nil {
			u.EndSecretLineAside()
		}

	case `Char.Quests.Focus`:
		var req struct {
			Id int `json:"id"`
		}
		if err := json.Unmarshal(evt.Payload, &req); err != nil {
			break
		}
		uid := userIdForConnection(evt.ConnectionId)
		if uid <= 0 {
			break
		}
		u := users.GetByUserId(uid)
		if u == nil {
			break
		}
		// Only an active quest, and never a secret one (FocusQuest checks).
		if !usercommands.FocusQuest(u, req.Id) {
			break
		}
		// Re-emit Char.Quests so the panel, marker, and `hint` all follow.
		events.AddToQueue(GMCPCharUpdate{
			UserId:     uid,
			Identifier: `Char.Quests`,
		})

	case `Char.Quests.Abandon`:
		var req struct {
			Id int `json:"id"`
		}
		if err := json.Unmarshal(evt.Payload, &req); err != nil {
			break
		}
		uid := userIdForConnection(evt.ConnectionId)
		if uid <= 0 {
			break
		}
		u := users.GetByUserId(uid)
		if u == nil {
			break
		}
		// AbandonQuest queues the MarkerOnly quest event whose listener
		// re-sends Char.Quests, so no GMCPCharUpdate is queued here.
		ok, line := usercommands.AbandonQuest(u, req.Id)
		usercommands.SendQuestLogLine(u, ok, line)

	}

	return events.Continue
}

// refuseAutomation tells the player why a tick or trigger was not saved
// (users.ErrAutomationFull, users.ErrAutomationTooLong). Nothing changed, so
// no Char.Automation is re-sent. one and many name the kind ("trigger",
// "triggers").
func refuseAutomation(u *users.UserRecord, err error, one, many string) {
	if errors.Is(err, users.ErrAutomationFull) {
		most := configs.GetNetworkConfig().MaxAutomationTriggers
		if one == `tick` {
			most = configs.GetNetworkConfig().MaxAutomationTicks
		}
		refusal.AutomationLimit(u, many, int(most))
		return
	}
	if errors.Is(err, users.ErrAutomationTooManyCommands) {
		refusal.CommandChainTooLong(u, one, users.MaxCommandChain())
		return
	}
	refusal.AutomationTooLong(u, one)
}

// qualifyConditionRenewForUser resolves condId against u's active non-permanent
// conditions first (scanning all instances for stacked mixed-source parity),
// then falls back to u's session-scoped RecentRenewOffers (which already
// re-verifies live QualifiesRenewOffer inside internal/buttons, plan 4d).
func qualifyConditionRenewForUser(u *users.UserRecord, condId int) (buttons.RenewOffer, bool) {
	if u == nil || u.Character == nil || condId <= 0 {
		return buttons.RenewOffer{}, false
	}
	for _, c := range u.Character.GetConditions() {
		if c.ConditionId != condId {
			continue
		}
		if ro, ok := buttons.QualifiesActiveRenewOffer(u, c.ConditionId, c.SpellId, c.Source, c.Permanent); ok {
			return ro, true
		}
	}
	for _, ro := range buttons.RecentRenewOffers(u.UserId) {
		if ro.ConditionId == condId {
			return ro, true
		}
	}
	return buttons.RenewOffer{}, false
}

// GMCPInventoryAction is one row in the outbound Char.InventoryActions menu
// response (Stage 4b, BAR A-003).
type GMCPInventoryAction struct {
	Label   string `json:"label"`
	Group   string `json:"group"`
	Command string `json:"command,omitempty"`
	Op      string `json:"op,omitempty"`
	Default bool   `json:"default,omitempty"`
}

// GMCPInventoryActionsPayload answers an inbound Char.Inventory.Actions request
// as a 2-segment sibling Char.InventoryActions (never mutating Char.Inventory).
type GMCPInventoryActionsPayload struct {
	Seq        int                   `json:"seq"`
	Handle     string                `json:"handle"`
	Collection string                `json:"collection"`
	Name       string                `json:"name,omitempty"`
	Actions    []GMCPInventoryAction `json:"actions"`
}

// panelActionGroup maps a semantic PanelActionCategory to its wire group name.
func panelActionGroup(cat usercommands.PanelActionCategory) string {
	switch cat {
	case usercommands.PanelActionInspect:
		return `inspect`
	case usercommands.PanelActionUse:
		return `use`
	case usercommands.PanelActionRoom:
		return `room`
	case usercommands.PanelActionDispose:
		return `dispose`
	default:
		return `use`
	}
}
