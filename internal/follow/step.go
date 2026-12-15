package follow

import (
	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// steppedKinds are the kinds the engine moves on a walk (spec 1.2, "Which
// kinds each plan steps"). F2b adds companion, F3 shadow, F4 npc-party.
var steppedKinds = map[Kind]bool{KindFollow: true, KindParty: true, KindCharmed: true}

// OnRoomChange is the step rule (spec 1.3). Followers step only after a walk.
// A flee steps the mover's companions alone (spec 1.6, answers 10 and 11);
// any other move steps no one. No move ends a link (owner 2026-12-15).
func OnRoomChange(e events.Event) events.ListenerReturn {
	evt, ok := e.(events.RoomChange)
	if !ok {
		return events.Continue
	}
	mover := Who{UserId: evt.UserId, MobInstanceId: evt.MobInstanceId}
	// The mover's own step, if it had one, has landed.
	delete(pending, mover)
	// Any move, by any cause, drops the mover's catch-up and every catch-up
	// after them (spec 1.5a "Dropped"); a flee or teleport starts none.
	dropCatchUps(mover)

	if evt.Cause != events.CauseWalk && evt.Cause != events.CauseFlee {
		return events.Continue
	}
	fromRoom := rooms.LoadRoom(evt.FromRoomId)
	moverChar := mover.Character()
	if fromRoom == nil || moverChar == nil {
		return events.Continue
	}
	exitName := actions.FollowExitTo(fromRoom, moverChar, evt.ToRoomId)
	if exitName == `` {
		return events.Continue
	}
	var followers []Follower
	switch evt.Cause {
	case events.CauseWalk:
		for _, f := range FollowersOf(mover, fromRoom) {
			if steppedKinds[f.Kind] {
				followers = append(followers, f)
			}
		}
	case events.CauseFlee:
		followers = fleeFollowers(mover, fromRoom) // spec 1.6, answers 10 and 11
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
	return events.Continue
}

// stepFollower is the one step function for every kind the engine moves: a
// party member, a `follow` follower and a charmed helper (answer 5, "use the
// same code"). A follower who cannot go stays where they are and keeps the
// link.
func stepFollower(f Follower, leader Who, leaderChar *characters.Character, fromRoom *rooms.Room, s step) {
	exitName := s.exit
	if u := f.Who.User(); u != nil {
		// Owner ruling 2026-10-17: a player follower steps only after a leader
		// they saw go, the leader's own light counting (spec 1.3 step 5). The
		// same test Go's party loop and the follow module made.
		if fromRoom.DepartureSight(u.Character, leaderChar) == messaging.SightNone {
			sendLostLine(u, f.Kind, leaderChar, leader.MobInstanceId > 0)
			return
		}
		actions.BreakOffMenuToFollow(u, leaderChar, leader.UserId, fromRoom)
		actions.LearnSecretExitFollowing(u.Character, fromRoom, exitName)
		dispatchStep(f, s, false)
		return
	}
	if m := f.Who.Mob(); m != nil {
		// Answer 5: a charmed helper is stepped as a party member is, and a
		// fighting party member stays. Mob go has no combat refusal (V37), so
		// the rule is asked here; it waits for the one-room catch-up (1.5a).
		if f.Kind == KindCharmed && m.Character.IsInCombat() {
			keepCatchUp(f.Who, s)
			return
		}
		if !actions.NPCMayFollowThrough(&m.Character, fromRoom, exitName, leader.UserId) {
			return // stays; the link is kept (spec 1.3 step 7)
		}
		if f.Kind == KindFollow {
			m.WanderCount++ // a follow counts as wandering, so a freed mob heads home (P4)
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
		m.Command(exitName)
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
