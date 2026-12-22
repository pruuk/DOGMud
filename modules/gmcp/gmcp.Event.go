package gmcp

import (
	"strconv"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/plugins"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/ansitags"
)

// GMCPEventPayload is the wire shape for Char.Event (touch plan 3g-2, D2-D4).
// Kind is "condition-ended" or "corpse"; Ref is the condition ID string for
// condition-ended and "corpse!<serial>" for corpse.
type GMCPEventPayload struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
	Ref  string `json:"ref"`
}

// init registers the Char.Event GMCP listeners on the engine event bus.
func init() {
	g := GMCPEventModule{
		plug: plugins.New(`gmcp.Event`, `1.0`),
	}
	events.RegisterListener(events.ConditionsEnded{}, g.onConditionsEnded)
	events.RegisterListener(events.CorpseCreated{}, g.onCorpseCreated)
}

// GMCPEventModule emits Char.Event pushes for condition-ended and corpse events.
type GMCPEventModule struct {
	plug *plugins.Plugin
}

// hasMatchingSourcedTrigger reports whether u holds a trigger matching (source, key).
func hasMatchingSourcedTrigger(u *users.UserRecord, source, key string) bool {
	if u == nil || source == "" || key == "" {
		return false
	}
	for _, tr := range u.Triggers {
		if tr.Source == source && tr.Key == key {
			return true
		}
	}
	return false
}

// onConditionsEnded emits Char.Event {kind: "condition-ended", name, ref} to
// web-client connections when an ended condition either qualified as a dropped
// buff (precomputed in NewTurn_PruneConditions) or matches a stored trigger's
// (Source, Key). Secret and unknown conditions are always suppressed upfront
// before either branch is checked (D4).
func (g GMCPEventModule) onConditionsEnded(e events.Event) events.ListenerReturn {
	evt, typeOk := e.(events.ConditionsEnded)
	if !typeOk {
		mudlog.Error("Event", "Expected Type", "ConditionsEnded", "Actual Type", e.Type())
		return events.Continue
	}
	if evt.UserId <= 0 || len(evt.Ended) == 0 {
		return events.Continue
	}
	u := users.GetByUserId(evt.UserId)
	if u == nil || !isWebClientConnection(u.ConnectionId()) || !isGMCPEnabled(u.ConnectionId()) {
		return events.Continue
	}

	for _, ec := range evt.Ended {
		// Upfront secrecy & existence gate (D4): secret, Hidden-flagged
		// (!spec.Listed()), and unknown conditions never leak, even if a
		// stored trigger names that ConditionId.
		spec := conditions.GetConditionSpec(ec.ConditionId)
		if spec == nil || !spec.Listed() {
			continue
		}
		ref := strconv.Itoa(ec.ConditionId)
		if !ec.DroppedBuff && !hasMatchingSourcedTrigger(u, "condition-ended", ref) {
			continue
		}
		events.AddToQueue(GMCPOut{
			UserId: u.UserId,
			Module: `Char.Event`,
			Payload: GMCPEventPayload{
				Kind: "condition-ended",
				Name: ansitags.Parse(spec.Name, ansitags.StripTags),
				Ref:  ref,
			},
		})
	}
	return events.Continue
}

// plainCorpseName strips ANSI tags from corpseName (falling back to characterName).
func plainCorpseName(corpseName, characterName string) string {
	raw := strings.TrimSpace(corpseName)
	if raw == "" {
		raw = strings.TrimSpace(characterName)
	}
	plain := strings.TrimSpace(ansitags.Parse(raw, ansitags.StripTags))
	if plain == "" {
		return "a corpse"
	}
	return plain
}

// onCorpseCreated emits Char.Event {kind: "corpse", name, ref: "corpse!<serial>"}
// to every fighting web-client player still in the room, respecting room sight
// (D2, D3, P23, P30).
func (g GMCPEventModule) onCorpseCreated(e events.Event) events.ListenerReturn {
	evt, typeOk := e.(events.CorpseCreated)
	if !typeOk {
		mudlog.Error("Event", "Expected Type", "CorpseCreated", "Actual Type", e.Type())
		return events.Continue
	}
	if evt.Serial == 0 || len(evt.KillerUserIds) == 0 {
		return events.Continue
	}
	room := rooms.LoadRoom(evt.RoomId)
	if room == nil {
		return events.Continue
	}
	ref := rooms.CorpseRefPrefix + strconv.FormatUint(evt.Serial, 10)
	fullName := plainCorpseName(evt.CorpseName, evt.CharacterName)

	for _, uid := range evt.KillerUserIds {
		u := users.GetByUserId(uid)
		if u == nil || u.Character == nil || u.Character.RoomId != evt.RoomId {
			continue
		}
		if !isWebClientConnection(u.ConnectionId()) || !isGMCPEnabled(u.ConnectionId()) {
			continue
		}
		// Sight gate (P30): blind players cannot see the corpse; dim/shapes
		// viewers see "a corpse"; full sight sees the plain corpse name.
		sight := messaging.ParticipantSight(u.Character, room)
		var name string
		switch sight {
		case messaging.SightNone:
			continue
		case messaging.SightShapes:
			name = "a corpse"
		default:
			name = fullName
		}
		events.AddToQueue(GMCPOut{
			UserId: u.UserId,
			Module: `Char.Event`,
			Payload: GMCPEventPayload{
				Kind: "corpse",
				Name: name,
				Ref:  ref,
			},
		})
	}
	return events.Continue
}
