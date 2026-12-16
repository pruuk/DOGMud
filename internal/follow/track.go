package follow

import (
	"fmt"
	"strconv"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/companionai"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// tracks are the companions' catch-up records (spec 1.5): a companion away
// from its owner walks a route back and, if it has not arrived
// FollowRejoinRounds rounds after the record began, is rejoined. One per
// companion; memory only. A record never ends the companion link.
var tracks = map[Who]track{}

type track struct {
	owner Who
	round uint64 // the round the catch-up began; a re-aim never resets it
}

// bondedDriven is a bonded companion its module drives: the engine walks it
// with its owner, but its return is the module's alone (spec 1.5).
func bondedDriven(m *mobs.Mob) bool {
	return companionai.IsBondedCompanion(m.InstanceId) && companionai.DrivesBonded(int(m.MobId))
}

// hasRoute reports whether m has a route queued or under way. The mob's own
// path is the truth: a schedule or a refused search clears it (decisions
// table), so no flag is stored beside it.
func hasRoute(m *mobs.Mob) bool {
	return m.Path.Len() > 0 || m.Path.Current() != nil
}

// startTrack is the one catch-up start (spec 1.5, 4.3): it makes the record
// if there is none, with now as its start round, and aims the route at the
// owner's room. An existing record keeps its start round; only the route is
// re-aimed. A companion with a step pending gets nothing (no route on top of
// a pending step, spec 1.5), and a companion the bonded module drives gets no
// record (spec 1.5). The caller has asked HoldPosition where a hold applies.
func startTrack(owner Who, m *mobs.Mob, now uint64) {
	if m == nil || bondedDriven(m) {
		return
	}
	w := Who{MobInstanceId: m.InstanceId}
	if _, busy := pending[w]; busy {
		return
	}
	u := owner.User()
	if u == nil {
		return
	}
	if _, ok := tracks[w]; !ok {
		tracks[w] = track{owner: owner, round: now}
	}
	// The hunters' own route finder, found-only as a planner's errand is
	// (spec 1.5 "Track"); advanceMobPath walks it.
	m.Path.Clear()
	m.Command(mobs.PathtoCommand(true, strconv.Itoa(u.Character.RoomId)))
}

// endTrack drops w's record and clears any route it queued (spec 1.5, as the
// mob `follow` clears its path). A mob with no record is left alone.
func endTrack(w Who) {
	if _, ok := tracks[w]; !ok {
		return
	}
	delete(tracks, w)
	if m := w.Mob(); m != nil {
		m.Path.Clear()
	}
}

// endTracksOf ends every record whose owner is owner.
func endTracksOf(owner Who) {
	for w, tr := range tracks {
		if tr.owner == owner {
			endTrack(w)
		}
	}
}

// sweepTracks runs each NewRound, per record in this order (spec 1.5): the
// end conditions; the rejoin once FollowRejoinRounds have passed and the
// companion is not fighting; else, away with no route, queue it again. The
// sweep never asks HoldPosition (decisions table); its "held" end is the
// bonded exemption.
func sweepTracks(now uint64) {
	wait := uint64(configs.GetBalanceConfig().FollowRejoinRounds)
	for w, tr := range tracks {
		u, m := tr.owner.User(), w.Mob()
		switch {
		case u == nil: // the owner is offline
		case u.Character.IsDead(): // the owner is dead
		case m == nil: // the mob is gone (isCompanionOf answers false for it too)
		case !isCompanionOf(tr.owner, m):
		case bondedDriven(m):
		case m.Character.RoomId == u.Character.RoomId: // with its owner
		default:
			if now >= tr.round+wait && !m.Character.IsInCombat() {
				rejoinCompanion(u, m)
				continue
			}
			if !hasRoute(m) {
				startTrack(tr.owner, m, now) // a re-aim: the start round is kept
			}
			continue
		}
		endTrack(w)
	}
}

// rejoinCompanion brings m to its owner with the rejoin lines (spec 1.5,
// answer 9): mob go <roomId>'s two lines and the owner's own. A companion
// with a step pending is skipped (decisions table): its step would walk it
// away from where the rejoin put it. True when m moved.
func rejoinCompanion(owner *users.UserRecord, m *mobs.Mob) bool {
	w := Who{MobInstanceId: m.InstanceId}
	if _, busy := pending[w]; busy {
		return false
	}
	to := rooms.LoadRoom(owner.Character.RoomId)
	if to == nil || m.Character.RoomId == to.RoomId {
		return false
	}
	actions.InterruptWorkOnMove(&m.Character)
	if !actions.RunOffTo(m, to) {
		return false
	}
	endTrack(w)
	// Owner-private, as the carry's "rejoins you" line; "Your" brings the
	// article, so the name's own goes (#572).
	owner.SendText(messaging.CategorySystem,
		fmt.Sprintf("Your %s finds its way back to you.", items.NameWithoutArticle(m.Character.Name)))
	return true
}

// RejoinCompanions is the bonded module's last resort (companionai.Rejoin):
// every live companion of the owner not with them and not held rejoins now.
// False when the owner is offline (companionai.RejoinFunc).
func RejoinCompanions(userId int) bool {
	owner := Who{UserId: userId}
	u := owner.User()
	if u == nil || u.Character == nil {
		return false
	}
	for _, ci := range u.Character.Companions {
		m := mobs.GetInstance(ci.InstanceId)
		if m == nil || !isCompanionOf(owner, m) || m.Character.RoomId == u.Character.RoomId {
			continue
		}
		if companionai.HoldPosition(userId, m.InstanceId) {
			continue
		}
		rejoinCompanion(u, m)
	}
	return true
}
