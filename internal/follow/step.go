package follow

import (
	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/companionai"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// steppedKinds are the kinds the engine moves after a leader's walk (spec
// 1.2). KindPack is the one kind left out: packmates move only when their
// alpha wanders (StepPack), or a pack would chase its alpha through hunts and
// flights.
var steppedKinds = map[Kind]bool{KindShadow: true, KindFollow: true, KindParty: true, KindCompanion: true, KindCharmed: true, KindNPCParty: true}

// OnRoomChange is the engine's RoomChange listener: the step rule (spec 1.3),
// then the mover's own shadow check on arrival, on every move (spec 1.7, V28).
func OnRoomChange(e events.Event) events.ListenerReturn {
	evt, ok := e.(events.RoomChange)
	if !ok {
		return events.Continue
	}
	stepAfter(evt)
	shadowArrival(evt)
	return events.Continue
}

// stepAfter is the step rule (spec 1.3). Followers step only after a walk.
// A flee steps the mover's companions alone (spec 1.6, answers 10 and 11). A
// player's move with no exit carries their companions (spec 1.6, the one
// carry); any other move steps no one. No move ends a link (owner
// 2026-12-15), except a shadow: it ends when a player shadower cannot see its
// quarry leave, a mob shadower refused a secret exit drops it (see
// stepFollower), and a walk under Followers off shakes off a sensed one.
func stepAfter(evt events.RoomChange) {
	mover := Who{UserId: evt.UserId, MobInstanceId: evt.MobInstanceId}
	// The mover's own step, if it had one, has landed.
	s, had := pending[mover]
	delete(pending, mover)
	// Any move, by any cause, drops the mover's catch-up and every catch-up
	// after them (spec 1.5a "Dropped"); a flee or teleport starts none.
	dropCatchUps(mover)

	walked := evt.Cause == events.CauseWalk || evt.Cause == events.CauseFlee
	if mover.UserId > 0 && !walked {
		// A move with no walk (recall, respawn, arrest, a quest move,
		// boarding): the companions come at once (spec 1.6, answer 2). A
		// move into the same room carries nothing, as the transport did.
		if evt.FromRoomId != evt.ToRoomId {
			carryCompanions(mover, evt.ToRoomId)
		}
		return
	}
	if !walked {
		return
	}
	// A companion's own step landed (not a carry or a rejoin, which are
	// cause other). Asked before the exit lookup, so a landed step is
	// settled whatever the mob's own followers do. A companion that walked
	// with no step pending (a stale queued route or exit, after a carry or a
	// rejoin) and no record, away from its owner, starts a catch-up.
	if had && s.kind == KindCompanion {
		companionLanded(mover, s, evt.ToRoomId)
	} else if !had && evt.Cause == events.CauseWalk && mover.MobInstanceId > 0 {
		companionWalkedOff(mover, evt.ToRoomId)
	}
	moverChar := mover.Character()
	if moverChar == nil {
		return
	}
	fromRoom := rooms.LoadRoom(evt.FromRoomId)
	exitName := ``
	if fromRoom != nil {
		exitName = actions.FollowExitTo(fromRoom, moverChar, evt.ToRoomId)
	}
	if exitName == `` {
		// No exit leads there: a player's walk is a carry (spec 1.6); a
		// flee carries no one, and the companions it could not step start
		// a catch-up (spec 1.6: "The 1.6 carry branch never runs for a
		// flee").
		if mover.UserId > 0 {
			if evt.Cause == events.CauseWalk {
				carryCompanions(mover, evt.ToRoomId)
			} else {
				trackAwayCompanions(mover, evt.ToRoomId, 0)
			}
		}
		return
	}
	// A stale shadow on the mover (condition gone) is cleared when its quarry
	// walks or flees out by an exit (other moves return earlier).
	clearStaleShadows(mover, fromRoom)
	var followers []Follower
	switch evt.Cause {
	case events.CauseWalk:
		off := followersOff(mover)
		if off {
			// A sensed shadower that was out of the game at off still holds
			// its shadow. End it before listing, so it is listed by its next
			// kind, if any.
			actions.ShakeOffSensedShadowers(mover.User())
		}
		for _, f := range FollowersOf(mover, fromRoom) {
			if !steppedKinds[f.Kind] {
				continue
			}
			// Followers off holds party members, `follow` followers and
			// charmed helpers (spec section 2). Never a companion (owner,
			// 2026-12-16: "B"), and not a hidden shadower: a sensed one was
			// shaken off above, and an unsensed one carries on unnoticed.
			if off && f.Kind != KindCompanion && f.Kind != KindShadow {
				continue
			}
			// A held companion gets no step and no record (spec 1.3 step
			// 6, 1.5). Asked once per companion per walk; the companions
			// asked here stand in the old room, which the catch-up start
			// below never reaches.
			if f.Kind == KindCompanion && companionai.HoldPosition(mover.UserId, f.Who.MobInstanceId) {
				continue
			}
			followers = append(followers, f)
		}
	case events.CauseFlee:
		followers = fleeFollowers(mover, fromRoom) // spec 1.6, answers 10 and 11; no hold
	}
	for _, f := range followers {
		if _, busy := pending[f.Who]; busy {
			continue // one pending step per follower (spec 1.2)
		}
		stepFollower(f, mover, moverChar, fromRoom, step{
			round:    util.GetRoundCount(),
			leader:   mover,
			kind:     f.Kind,
			exit:     exitName,
			fromRoom: evt.FromRoomId,
			toRoom:   evt.ToRoomId,
		})
	}
	// A player's walk or flee starts a catch-up for each companion in
	// neither room, and ends one for each already with them (spec 1.5
	// "When it starts").
	if mover.UserId > 0 {
		trackAwayCompanions(mover, evt.ToRoomId, evt.FromRoomId)
	}
}

// stepFollower is the one step function for every kind the engine moves: a
// hidden shadower, a party member, a `follow` follower, a companion, a
// charmed helper (answer 5, "use the same code"), an NPC party member and a
// packmate (StepPack). A follower who cannot go stays where they are and
// keeps the link; a shadower's shadow ends instead (a player that lost sight,
// a mob refused a secret exit).
func stepFollower(f Follower, leader Who, leaderChar *characters.Character, fromRoom *rooms.Room, s step) {
	exitName := s.exit
	if u := f.Who.User(); u != nil {
		// Owner ruling 2026-10-17: a player follower steps only after a leader
		// they saw go, the leader's own light counting (spec 1.3 step 5). The
		// same test Go's party loop and the follow module made.
		if fromRoom.DepartureSight(u.Character, leaderChar) == messaging.SightNone {
			if f.Kind == KindShadow {
				loseShadowToSight(u, fromRoom) // answer 3: a shadow ends on lost sight
				return
			}
			sendLostLine(u, f.Kind, leaderChar, leader.MobInstanceId > 0)
			return
		}
		// Never for a shadower: the break-off lines would name a hidden
		// shadower to its quarry and the room (spec 1.3 step 6).
		if f.Kind != KindShadow {
			actions.BreakOffMenuToFollow(u, leaderChar, leader.UserId, fromRoom)
		}
		actions.LearnSecretExitFollowing(u.Character, fromRoom, exitName)
		dispatchStep(f, s, false)
		return
	}
	if m := f.Who.Mob(); m != nil {
		// Answer 5: a charmed helper is stepped as a party member is. A
		// fighting one waits for the one-room catch-up (1.5a).
		if staysToFight(f.Kind, m) {
			keepCatchUp(f.Who, s)
			return
		}
		if !actions.NPCMayFollowThrough(&m.Character, fromRoom, exitName, leader.UserId) {
			if f.Kind == KindShadow {
				dropShadowAtExit(&m.Character) // a shadow drops quietly (spec 1.3 step 7)
			}
			return // stays; any other link is kept (spec 1.3 step 7)
		}
		if f.Kind == KindFollow || f.Kind == KindPack {
			m.WanderCount++ // a follow or a pack step counts as wandering, so the mob heads home in time (P4)
		}
		// A tracking companion stepped with its owner drops its route, or
		// the path walker would turn it back toward the owner's old room;
		// it keeps the record, which its landing ends (decisions table).
		if _, tracking := tracks[f.Who]; tracking {
			m.Path.Clear()
		}
		// An NPC party member's route back to its leader (RouteToLeader,
		// found-only) goes the same way. So does a goal planner's errand,
		// which is found-only too and is planned again. Plain `pathto` routes
		// stay: a patrol, a help call, the flee home.
		if f.Kind == KindNPCParty && m.Path.FoundOnly() {
			m.Path.Clear()
		}
		dispatchStep(f, s, false)
	}
}

// dispatchStep is the one place the engine issues a step (spec 1.3 step 8;
// the fork guard pins it). It records the pending step first, stamped with
// the round it is issued in: a catch-up step reuses the leader's walk, and
// the backstop must count from now, not from that walk. A catch-up step
// carries no party flag.
func dispatchStep(f Follower, s step, catchUp bool) {
	exitName := s.exit
	s.round = util.GetRoundCount()
	pending[f.Who] = s
	if u := f.Who.User(); u != nil {
		flags := events.CmdFollowStep
		if f.Kind == KindParty && !catchUp {
			flags |= events.CmdPartyStep
		}
		if !u.CommandFlagged(exitName, flags) {
			delete(pending, f.Who) // refused by the input queue: nothing will run
		}
		return
	}
	if m := f.Who.Mob(); m != nil {
		m.Command(mobs.GoCommand(exitName))
		return
	}
	delete(pending, f.Who)
}

// StepRefused clears w's pending step: player and mob Go call it when a step
// ends without moving (spec 1.2). A step that did not land may become a
// catch-up (spec 1.5a).
func StepRefused(w Who) {
	if s, ok := pending[w]; ok {
		delete(pending, w)
		keepCatchUp(w, s)
	}
}

// clearStalePending is the backstop: a step still pending at the second
// NewRound after it was queued never ran (a logout, a despawn). A cleared
// step may become a catch-up (spec 1.5a).
func clearStalePending(round uint64) {
	for w, s := range pending {
		if round >= s.round+2 {
			delete(pending, w)
			keepCatchUp(w, s)
		}
	}
}
