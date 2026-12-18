package follow

import (
	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// catchUps are the one-room catch-up records (spec 1.5a): a follower who saw
// a player leader walk out, could not walk after them, and goes after them as
// soon as they can if the leader is still next door. One per follower; memory
// only. A dropped record never ends the link.
var catchUps = map[Who]step{}

// mayCatchUp: followers of a player leader, of kinds follow and party
// (players), charmed (a helper, answer 5), and shadow (player or mob) while
// its quarry has not sensed it.
func mayCatchUp(w Who, s step) bool {
	if s.leader.UserId == 0 {
		return false
	}
	switch s.kind {
	case KindFollow, KindParty:
		return w.UserId > 0
	case KindCharmed:
		return w.MobInstanceId > 0
	case KindShadow:
		return !sensedBy(s.leader, w)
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
		return !staysToFight(s.kind, m) && actions.MobMoveBlock(m, dest) == actions.MoveFree
	}
	return false
}

// staysToFight is the fight rule for mobs (spec 1.3 step 6): a fighting
// helper stays, as a fighting party member does (answer 5), and so does a
// fighting NPC party member and a fighting packmate. Mob go has no combat
// refusal (V37), so stepFollower and canWalk both ask it here. A companion
// steps out of a fight, and a mob's `follow` has no fight rule.
func staysToFight(k Kind, m *mobs.Mob) bool {
	switch k {
	case KindCharmed, KindNPCParty, KindPack:
		return m.Character.IsInCombat()
	}
	return false
}

// keepCatchUp turns a step that did not land into a catch-up record when the
// follower cannot walk now. A follower who can walk was refused by the exit
// (a door): no record, so that refusal prints once (decisions table). A
// companion's step that did not land starts the companions' own catch-up at
// this round, route queued, so a stationary owner still sees the rejoin
// (spec 1.5 "A step that does not land").
func keepCatchUp(w Who, s step) {
	if s.kind == KindCompanion {
		if m := w.Mob(); m != nil {
			startTrack(s.leader, m, util.GetRoundCount())
		}
		return
	}
	if s.kind != KindShadow && followersOff(s.leader) {
		return // Followers off keeps no one-room record but an unsensed shadower's (spec 1.5a)
	}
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
	s.kind = k // the link as it stands now
	// Followers off holds every kind but an unsensed shadower, and a record
	// can change kind while it waits: a revealed shadower may be a party
	// member.
	if !linked || !mayCatchUp(w, s) || (k != KindShadow && followersOff(s.leader)) {
		delete(catchUps, w)
		return
	}
	if !canWalk(w, s) {
		return
	}
	delete(catchUps, w)
	// Ruling 13 at dispatch time, as stepFollower asks it: a helper that
	// waited out a fight learns the secret exit it now takes. Asked only
	// here, so a record later dropped teaches nothing. A refusal drops the
	// record; the link is kept.
	if m := w.Mob(); m != nil {
		from := rooms.LoadRoom(s.fromRoom)
		if from == nil || !actions.NPCMayFollowThrough(&m.Character, from, s.exit, s.leader.UserId) {
			return
		}
	}
	// A charmed helper's catch-up has no line of its own: it walks with mob
	// go's leave and arrive lines (spec 1.5a). A shadower goes silently, as
	// every shadow step does.
	if u := w.User(); u != nil && s.kind != KindShadow {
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
	dropCatchUpsLedBy(mover)
}

// dropCatchUpsLedBy removes every record whose leader is leader (a move, or
// leaving the game: spec 1.5a "Dropped").
func dropCatchUpsLedBy(leader Who) {
	for w, s := range catchUps {
		if s.leader == leader {
			delete(catchUps, w)
		}
	}
}

// dropHeldCatchUps removes the records Followers off holds: every one leader
// leads but a shadower's. Run after the sensed shadowers are shaken off, so
// any shadower left is unsensed (spec 1.5a "Dropped").
func dropHeldCatchUps(leader Who) {
	for w, s := range catchUps {
		if s.leader != leader {
			continue
		}
		if k, ok := kindOf(w, leader); !ok || k != KindShadow {
			delete(catchUps, w)
		}
	}
}
