package gmcp

import (
	"slices"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/channels"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/plugins"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/ansitags"
)

// ////////////////////////////////////////////////////////////////////
// NOTE: The init function in Go is a special function that is
// automatically executed before the main function within a package.
// It is used to initialize variables, set up configurations, or
// perform any other setup tasks that need to be done before the
// program starts running.
// ////////////////////////////////////////////////////////////////////
func init() {

	//
	// We can use all functions only, but this demonstrates
	// how to use a struct
	//
	g := GMCPCommModule{
		plug: plugins.New(`gmcp.Comm`, `1.0`),
	}

	events.RegisterListener(events.Communication{}, g.onComm)

}

type GMCPCommModule struct {
	// Keep a reference to the plugin when we create it so that we can call ReadBytes() and WriteBytes() on it.
	plug *plugins.Plugin
}

func (g *GMCPCommModule) onComm(e events.Event) events.ListenerReturn {

	evt, typeOk := e.(events.Communication)
	if !typeOk {
		mudlog.Error("Event", "Expected Type", "RoomChange", "Actual Type", e.Type())
		return events.Cancel
	}

	payload := GMCPCommModule_Payload{
		Channel: evt.CommType,
		Sender:  evt.Name,
		Text:    ansitags.Parse(evt.Message, ansitags.StripTags),
	}

	if evt.SourceUserId > 0 {
		payload.Source = `player`
	} else if evt.SourceMobInstanceId > 0 {
		payload.Source = `mob`
	}

	// Sent to everyone.
	// say, shout, party, broadcast, whisper, global channels.
	var deliveries []commDelivery

	switch evt.CommType {
	case `say`:
		// Say is room speech and follows each listener, as the text lane does
		// (actions.sendSpoken): its own payload per listener.
		deliveries = sayDeliveries(evt, payload)

	case `shout`:
		// A shout is louder than say: the speaker's room and the rooms next
		// door, each listener with its own payload (owner 2026-11-07).
		deliveries = shoutDeliveries(evt, payload)

	case `party`:
		if evt.SourceUserId > 0 {
			if party := parties.Get(evt.SourceUserId); party != nil {
				deliveries = publicDeliveries(evt, payload, party.UserIds)
			}
		}

	case `broadcast`:
		for _, uid := range broadcastRecipients(evt, users.GetOnlineUserIds()) {
			deliveries = append(deliveries, commDelivery{UserId: uid, Payload: payload})
		}

	case `whisper`:
		deliveries = whisperDeliveries(evt, payload)

	default:
		if ch, ok := channels.Get(evt.CommType); ok {
			// Global chat channels: every online user who has the channel on (the
			// sender always sees their own line), mirroring the terminal fan-out.
			recipients := make([]*users.UserRecord, 0)
			for _, u := range users.GetAllActiveUsers() {
				if channels.ShouldReceive(u.UserId == evt.SourceUserId, u.Deafened, u.GetConfigOption(ch.ConfigKey)) {
					recipients = append(recipients, u)
				}
			}
			deliveries = publicDeliveriesForUsers(evt, payload, recipients)
		}
	}

	for _, d := range deliveries {
		if evt.SourceMobInstanceId > 0 && evt.SourceUserId == 0 {
			if u := users.GetByUserId(d.UserId); u != nil {
				d.Payload.Text = ansitags.Parse(messaging.SelectTouchVariant(evt.Message, u.HasTouchDeck()), ansitags.StripTags)
			}
		}
		events.AddToQueue(GMCPOut{
			UserId:  d.UserId,
			Module:  `Comm.Channel`,
			Payload: d.Payload,
		})
	}

	return events.Continue
}

// broadcastRecipients is who a broadcast Comm event reaches. A targeted
// broadcast (a tip, queued once per player who has tips on, #496) reaches only
// its target; an untargeted one reaches every online user.
func broadcastRecipients(evt events.Communication, onlineUserIds []int) []int {
	if evt.TargetUserId > 0 {
		return []int{evt.TargetUserId}
	}
	return append([]int{}, onlineUserIds...)
}

// commDelivery is one listener's copy of a Comm.Channel payload.
type commDelivery struct {
	UserId  int
	Payload GMCPCommModule_Payload
}

// sayDeliveries is who receives a say over GMCP and what each reads, matching
// the text lane (actions.sendSpoken, #252):
//
//   - A say aimed at one player (a mob's sayto, TargetUserId) reaches only
//     that player and the speaker; any other say reaches everyone in the
//     speaker's room.
//   - A listener in ExcludeUserIds (an ambient say they were over budget
//     for, #317) got no room line, so gets no payload either.
//   - A player's words are chatter: a deafened listener does not receive
//     them. An NPC's are authored and reach a deafened listener (ruling 6).
//   - The sender reads by the listener's sight of the room: the name at clear
//     sight, "A figure" at shapes, "Someone" when they see nothing, and
//     "Someone" for everyone when the speaker spoke still hidden. The speaker
//     always reads their own name.
func sayDeliveries(evt events.Communication, base GMCPCommModule_Payload) []commDelivery {

	room := commSpeakerRoom(evt)
	if room == nil {
		return nil
	}

	listenerIds := room.GetPlayers()
	if evt.TargetUserId > 0 {
		listenerIds = []int{evt.TargetUserId}
	}

	var speaker *users.UserRecord
	if evt.SourceUserId > 0 {
		speaker = users.GetByUserId(evt.SourceUserId)
	}

	deliveries := []commDelivery{}
	for _, uid := range listenerIds {
		if slices.Contains(evt.ExcludeUserIds, uid) {
			continue
		}
		u := users.GetByUserId(uid)
		if u == nil {
			continue
		}

		p := base
		if uid == evt.SourceUserId {
			if speaker != nil {
				p.Reply = publicReplyPrefix(base.Channel, u, speaker)
			}
		} else {
			if evt.SourceUserId > 0 && u.Deafened {
				continue
			}
			d := messaging.ParticipantSight(u.Character, room)
			if evt.SpeakerHidden {
				d = messaging.SightNone
			}
			if d != messaging.SightFull {
				noun := messaging.SpeakerNoun(d) // "a figure" or "someone", ASCII
				p.Sender = strings.ToUpper(noun[:1]) + noun[1:]
			} else if !evt.SpeakerHidden && speaker != nil {
				p.Reply = publicReplyPrefix(base.Channel, u, speaker)
			}
		}
		deliveries = append(deliveries, commDelivery{UserId: uid, Payload: p})
	}
	return deliveries
}

// commSpeakerRoom is the room a say or shout was spoken in, or nil. A mob
// speaker is checked first, which keeps the precedence sayDeliveries had when
// it did this lookup inline.
func commSpeakerRoom(evt events.Communication) *rooms.Room {
	if evt.SourceMobInstanceId > 0 {
		if mob := mobs.GetInstance(evt.SourceMobInstanceId); mob != nil {
			return rooms.LoadRoom(mob.Character.RoomId)
		}
	}
	if evt.SourceUserId > 0 {
		if user := users.GetByUserId(evt.SourceUserId); user != nil {
			return rooms.LoadRoom(user.Character.RoomId)
		}
	}
	return nil
}

// shoutDeliveries is who receives a shout over GMCP (spec 2026-11-07): the
// speaker's room as for say (by sight), and every adjacent room as
// "Someone (<exit>)", the words the game text uses for a shout heard next
// door ("Someone (nearby)" through a secret exit the listener has not found,
// #781 ruling 16). A player's shout skips deafened listeners next door, as the text
// lane does; an NPC's reaches them.
func shoutDeliveries(evt events.Communication, base GMCPCommModule_Payload) []commDelivery {
	room := commSpeakerRoom(evt)
	if room == nil {
		return nil
	}
	deliveries := sayDeliveries(evt, base)
	room.ForEachAdjacentRoom(func(other *rooms.Room, back rooms.ExitTo) {
		// #781 ruling 16: through a secret exit a listener who has not
		// found it reads "nearby", as the game text does. Split once per
		// room; an ordinary exit does no per-listener work.
		knowers, _, secret := other.HeardThroughExit(back)
		for _, uid := range other.GetPlayers() {
			u := users.GetByUserId(uid)
			if u == nil || (evt.SourceUserId > 0 && u.Deafened) {
				continue
			}
			p := base
			heard := back.Name
			if secret && !slices.Contains(knowers, uid) {
				heard = rooms.HeardFromNearby
			}
			p.Sender = `Someone (` + heard + `)`
			deliveries = append(deliveries, commDelivery{UserId: uid, Payload: p})
		}
	})
	return deliveries
}

// whisperDeliveries is who receives a whisper over GMCP. The target reads the
// sender's name. A player who sends one also gets a copy, so their Whisper tab
// shows both sides of the talk the way Party and the chat channels echo the
// sender; that copy reads "You (to <target>)" so it says who it went to. A
// mob's whisper has no player sender and reaches only its target.
func whisperDeliveries(evt events.Communication, base GMCPCommModule_Payload) []commDelivery {
	if evt.TargetUserId <= 0 {
		return nil
	}
	target := users.GetByUserId(evt.TargetUserId)
	var sender *users.UserRecord
	if evt.SourceUserId > 0 {
		sender = users.GetByUserId(evt.SourceUserId)
	}

	incoming := base
	if sender != nil && target != nil {
		incoming.Reply = whisperReplyPrefix(target, sender)
	}
	deliveries := []commDelivery{{UserId: evt.TargetUserId, Payload: incoming}}
	if evt.SourceUserId > 0 && evt.SourceUserId != evt.TargetUserId {
		echo := base
		echo.Sender = `You`
		if target != nil {
			echo.Sender = `You (to ` + target.Character.Name + `)`
			if sender != nil {
				echo.Reply = whisperReplyPrefix(sender, target)
			}
		}
		deliveries = append(deliveries, commDelivery{UserId: evt.SourceUserId, Payload: echo})
	}
	return deliveries
}

// whisperReplyPrefix returns the server-computed whisper reply prefix for
// recipient replying to peer, mirroring internal/usercommands/whisper.go:38-44.
func whisperReplyPrefix(recipient, peer *users.UserRecord) string {
	if recipient == nil || peer == nil || peer.Character == nil || peer.Character.Name == `` {
		return ``
	}
	if recipient.Muted && peer.Role == users.RoleUser {
		return ``
	}
	return `whisper ` + peer.Character.Name + ` `
}

// publicReplyCommand maps a replyable public channel (explicit 6-channel
// allowlist) to its command verb. Non-replyable channels return ok=false.
func publicReplyCommand(channel string) (string, bool) {
	switch channel {
	case `say`, `shout`, `chat`, `newbie`, `trade`:
		return channel, true
	case `party`:
		return `party say`, true
	default:
		return ``, false
	}
}

// publicReplyPrefix returns the server-computed reply prefix for a replyable
// public channel (explicit 6-channel allowlist), mirroring mute rules in
// internal/usercommands/{say.go:20, shout.go:22, channel.go:24, party.go:938}.
func publicReplyPrefix(channel string, recipient, speaker *users.UserRecord) string {
	cmd, ok := publicReplyCommand(channel)
	if !ok {
		return ``
	}
	if recipient == nil || speaker == nil || speaker.Character == nil || speaker.Character.Name == `` {
		return ``
	}
	if channel != `party` && recipient.Muted {
		return ``
	}
	if recipient.UserId == speaker.UserId {
		return cmd + ` `
	}
	return cmd + ` @` + speaker.Character.Name + ` `
}

// publicDeliveries builds per-recipient Comm.Channel payloads from user IDs
// (used by party), short-circuiting without per-recipient user lookups when
// the speaker is not a player or the channel is not replyable (plan 4a, CAR A-004).
func publicDeliveries(evt events.Communication, base GMCPCommModule_Payload, userIds []int) []commDelivery {
	deliveries := make([]commDelivery, 0, len(userIds))
	_, replyable := publicReplyCommand(base.Channel)
	var speaker *users.UserRecord
	if replyable && evt.SourceUserId > 0 {
		speaker = users.GetByUserId(evt.SourceUserId)
	}
	for _, uid := range userIds {
		p := base
		if speaker != nil {
			p.Reply = publicReplyPrefix(base.Channel, users.GetByUserId(uid), speaker)
		}
		deliveries = append(deliveries, commDelivery{UserId: uid, Payload: p})
	}
	return deliveries
}

// publicDeliveriesForUsers builds per-recipient Comm.Channel payloads when the
// caller already holds *users.UserRecord values (global channels), avoiding
// redundant O(N) users.GetByUserId lookups (CAR A-004).
func publicDeliveriesForUsers(evt events.Communication, base GMCPCommModule_Payload, recipients []*users.UserRecord) []commDelivery {
	deliveries := make([]commDelivery, 0, len(recipients))
	_, replyable := publicReplyCommand(base.Channel)
	var speaker *users.UserRecord
	if replyable && evt.SourceUserId > 0 {
		speaker = users.GetByUserId(evt.SourceUserId)
	}
	for _, u := range recipients {
		if u == nil {
			continue
		}
		p := base
		if speaker != nil {
			p.Reply = publicReplyPrefix(base.Channel, u, speaker)
		}
		deliveries = append(deliveries, commDelivery{UserId: u.UserId, Payload: p})
	}
	return deliveries
}

type GMCPCommModule_Payload struct {
	Channel string `json:"channel"`
	Sender  string `json:"sender"`
	Source  string `json:"source"`
	Text    string `json:"text"`
	Reply   string `json:"reply,omitempty"`
}
