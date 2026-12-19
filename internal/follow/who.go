// Package follow is the one engine for everyone who moves because someone
// else did (follow unification spec, docs/superpowers/specs/completed/
// 2026-12-14-follow-unification-design.md). F1a steps kinds follow and
// party; the other kinds are listed but keep their old movers until F2-F4.
package follow

import (
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// Who names one character: a player by UserId or a mob by MobInstanceId.
type Who struct{ UserId, MobInstanceId int }

// User is w's player, or nil.
func (w Who) User() *users.UserRecord {
	if w.UserId > 0 {
		return users.GetByUserId(w.UserId)
	}
	return nil
}

// Mob is w's mob, or nil.
func (w Who) Mob() *mobs.Mob {
	if w.MobInstanceId > 0 {
		return mobs.GetInstance(w.MobInstanceId)
	}
	return nil
}

// Character is w's character, or nil.
func (w Who) Character() *characters.Character {
	if u := w.User(); u != nil {
		return u.Character
	}
	if m := w.Mob(); m != nil {
		return &m.Character
	}
	return nil
}

// vanished reports a mob that no longer exists: a despawn destroys a mob
// with no event (spec 1.2, "Vanished mobs"), so readers drop its links.
func (w Who) vanished() bool {
	return w.MobInstanceId > 0 && mobs.GetInstance(w.MobInstanceId) == nil
}

// The `follow` links, the only kind stored as a relationship (spec 1.2).
// Memory only (spec 1.8). Touched only from the world goroutine (commands and
// listeners), as the module's maps were.
var (
	followed     = map[Who][]Who{}  // leader -> who follows them
	followers    = map[Who]Who{}    // follower -> leader
	followLimits = map[Who]uint64{} // follower -> round the follow expires
)

// isFollowing reports whether w has a `follow` link to anyone.
func isFollowing(w Who) bool {
	_, ok := followers[w]
	return ok
}

// Following is the leader w follows by `follow`, dropping a link to a mob
// that vanished.
func Following(w Who) (Who, bool) {
	l, ok := followers[w]
	if !ok {
		return Who{}, false
	}
	if l.vanished() {
		stopFollowing(w)
		return Who{}, false
	}
	return l, true
}

// getFollowers is a copy of who follows leader by `follow`, dropping a
// follower mob that vanished as Following does for a vanished leader.
func getFollowers(leader Who) []Who {
	all := append([]Who(nil), followed[leader]...)
	out := make([]Who, 0, len(all))
	for _, w := range all {
		if w.vanished() {
			stopFollowing(w)
			continue
		}
		out = append(out, w)
	}
	return out
}

// startFollow makes follower follow leader, ending any earlier follow; a
// non-zero cutoffRound is the round the follow expires.
func startFollow(leader, follower Who, cutoffRound uint64) {
	stopFollowing(follower)
	followers[follower] = leader
	followed[leader] = append(followed[leader], follower)
	if cutoffRound > 0 {
		followLimits[follower] = cutoffRound
	}
}

// stopFollowing ends follower's `follow` and returns who they followed.
func stopFollowing(follower Who) Who {
	was := Who{}
	if leader, ok := followers[follower]; ok {
		delete(followers, follower)
		was = leader
		list := followed[leader]
		for i, w := range list {
			if w == follower {
				followed[leader] = append(list[:i], list[i+1:]...)
				break
			}
		}
		if len(followed[leader]) == 0 {
			delete(followed, leader)
		}
	}
	delete(followLimits, follower)
	return was
}

// loseFollowers ends every `follow` on leader and returns who followed.
func loseFollowers(leader Who) []Who {
	all := getFollowers(leader)
	for _, w := range all {
		stopFollowing(w)
	}
	return all
}

// step is one queued step (spec 1.2): the round it was queued, and where it
// was going, so a step that does not land can become a catch-up (1.5a).
type step struct {
	round    uint64
	leader   Who
	kind     Kind
	exit     string
	fromRoom int
	toRoom   int
}

// pending is one queued step per follower (spec 1.2). Set by dispatchStep;
// cleared by the follower's RoomChange, by StepRefused, or by the backstop at
// the second NewRound.
var pending = map[Who]step{}

// SetPendingForTest queues a bare step for w, queued at round.
//
// FOR TEST USE ONLY.
func SetPendingForTest(w Who, round uint64) { pending[w] = step{round: round} }

// HasPendingStepForTest reports whether w has a queued step.
//
// FOR TEST USE ONLY.
func HasPendingStepForTest(w Who) bool {
	_, ok := pending[w]
	return ok
}

// HasCatchUpForTest reports whether w has a catch-up record.
//
// FOR TEST USE ONLY.
func HasCatchUpForTest(w Who) bool {
	_, ok := catchUps[w]
	return ok
}

// ResetForTest empties every link, pending step and catch-up record and
// returns a func that empties them again.
//
// FOR TEST USE ONLY.
func ResetForTest() func() {
	reset := func() {
		followed = map[Who][]Who{}
		followers = map[Who]Who{}
		followLimits = map[Who]uint64{}
		pending = map[Who]step{}
		catchUps = map[Who]step{}
		tracks = map[Who]track{}
	}
	reset()
	return reset
}

// StartTrackForTest is the catch-up start (startTrack) for m toward owner,
// at the current round.
//
// FOR TEST USE ONLY.
func StartTrackForTest(owner Who, m *mobs.Mob) { startTrack(owner, m, util.GetRoundCount()) }

// HasTrackForTest reports whether w has a companion catch-up record.
//
// FOR TEST USE ONLY.
func HasTrackForTest(w Who) bool {
	_, ok := tracks[w]
	return ok
}

// TrackStartForTest is the start round of w's companion catch-up, or 0.
//
// FOR TEST USE ONLY.
func TrackStartForTest(w Who) uint64 { return tracks[w].round }

// StartFollowForTest makes follower follow leader with no expiry.
//
// FOR TEST USE ONLY.
func StartFollowForTest(leader, follower Who) { startFollow(leader, follower, 0) }
