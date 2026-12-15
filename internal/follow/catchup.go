package follow

import (
	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/rooms"
)

// catchUps are the one-room catch-up records (spec 1.5a): a follower who saw
// a player leader walk out, could not walk after them, and goes after them as
// soon as they can if the leader is still next door. One per follower; memory
// only. A dropped record never ends the link.
var catchUps = map[Who]step{}

// mayCatchUp: followers of a player leader, of kinds follow and party
// (players) and charmed (a helper, answer 5); F3 adds unsensed shadowers.
func mayCatchUp(w Who, s step) bool {
	if s.leader.UserId == 0 {
		return false
	}
	switch s.kind {
	case KindFollow, KindParty:
		return w.UserId > 0
	case KindCharmed:
		return w.MobInstanceId > 0
	}
	return false
}

// canWalk is the mover's own refusal test, asked silently: Go's for a player;
// for a charmed helper, mob go's plus the kind's fight rule (answer 5).
func canWalk(w Who, s step) bool {
	dest := rooms.LoadRoom(s.toRoom)
	if u := w.User(); u != nil {
		return actions.PlayerMoveBlock(u, dest) == actions.MoveFree
	}
	if m := w.Mob(); m != nil {
		return !m.Character.IsInCombat() && actions.MobMoveBlock(m, dest) == actions.MoveFree
	}
	return false
}

// keepCatchUp turns a step that did not land into a catch-up record when the
// follower cannot walk now. A follower who can walk was refused by the exit
// (a door): no record, so that refusal prints once (decisions table).
func keepCatchUp(w Who, s step) {
	if mayCatchUp(w, s) && !canWalk(w, s) {
		catchUps[w] = s
	}
}

// tryCatchUp steps w after their leader if the record still holds and w can
// walk; otherwise it keeps or drops the record.
func tryCatchUp(w Who) {
	s, ok := catchUps[w]
	if !ok {
		return
	}
	if _, busy := pending[w]; busy {
		return // one pending step per follower (spec 1.2); the record waits
	}
	c, leader := w.Character(), s.leader.User()
	if c == nil || leader == nil || c.RoomId != s.fromRoom || leader.Character.RoomId != s.toRoom {
		delete(catchUps, w)
		return
	}
	// The link still stands: kindOf, the test FollowersOf stepped w by,
	// asked of this leader. LeaderOf would not do: it answers w's first
	// leader, so a `follow` follower of the leader who sits in someone
	// else's party would lose a record whose link never ended.
	k, linked := kindOf(w, s.leader)
	if !linked || (k != KindFollow && k != KindParty && k != KindCharmed) {
		delete(catchUps, w)
		return
	}
	s.kind = k // the link as it stands now
	if !canWalk(w, s) {
		return
	}
	delete(catchUps, w)
	// A charmed helper's catch-up has no line of its own: it walks with mob
	// go's leave and arrive lines (spec 1.5a).
	if u := w.User(); u != nil {
		sendGoAfterLine(u, leader.Character)
	}
	dispatchStep(Follower{Who: w, Kind: s.kind}, s, true)
}

// sweepCatchUps is the round backstop for states that raise no event
// (standing, stamina, a quest lock lifting). It reads only the records.
func sweepCatchUps() {
	for w := range catchUps {
		tryCatchUp(w)
	}
}

// dropCatchUps removes the record of a mover who moved and every record whose
// leader moved (spec 1.5a "Dropped").
func dropCatchUps(mover Who) {
	delete(catchUps, mover)
	for w, s := range catchUps {
		if s.leader == mover {
			delete(catchUps, w)
		}
	}
}
