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
	"github.com/GoMudEngine/GoMud/internal/util"
)

// tracks are the companions' catch-up records (spec 1.5): a companion away
// from its owner walks a route back and, if it has not arrived
// FollowRejoinRounds rounds after the record began, is rejoined. One per
// companion; memory only. A record never ends the companion link.
var tracks = map[Who]track{}

// track is one companion's catch-up record: whose companion it is, and the
// round the catch-up began.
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
	aimRoute(m, u.Character.RoomId)
}

// aimRoute is the one route the engine gives a mob: the hunters' own route
// finder, found-only as a planner's errand is (spec 1.5 "Track");
// advanceMobPath walks it.
func aimRoute(m *mobs.Mob, roomId int) {
	m.Path.Clear()
	m.Command(mobs.PathtoCommand(true, strconv.Itoa(roomId)))
}

// RouteToLeader sends an NPC party member that is away from its leader toward
// leaderRoomId (behaviortree's party_follow_leader, spec 1.7). It keeps no
// record: the tree polls again whenever the member is idle. A member with a
// step pending gets no route on top of it.
func RouteToLeader(m *mobs.Mob, leaderRoomId int) {
	if m == nil {
		return
	}
	if _, busy := pending[Who{MobInstanceId: m.InstanceId}]; busy {
		return
	}
	aimRoute(m, leaderRoomId)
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

// SweptAway starts a fresh catch-up for m, which a sweep (the Hull Sweeper's
// sweep_companions, hooks.PushCompanionsToRoom) has just moved away from its
// owner: spec 1.5 "A swept companion tracks back at once", answer 13. Its
// record starts from this round, an existing one included: only a sweep
// resets the start round (spec 1.2). A mob that is no live companion of the
// owner, or that HoldPosition holds (spec 1.5: a held companion gets no
// record at any start), gets none. The sweep drops m's pending step: that
// step is for the room it was swept from, and startTrack starts nothing on
// top of one. The exit the step queued may still run; the record survives
// it and advanceMobPath re-paths the companion (decisions table).
func SweptAway(ownerUserId int, m *mobs.Mob) {
	owner := Who{UserId: ownerUserId}
	if m == nil || !isCompanionOf(owner, m) || companionai.HoldPosition(ownerUserId, m.InstanceId) {
		return
	}
	w := Who{MobInstanceId: m.InstanceId}
	delete(pending, w)
	endTrack(w)
	startTrack(owner, m, util.GetRoundCount())
}

// sweepTracks runs each NewRound, per record in this order (spec 1.5): the
// end conditions, HoldPosition holding it among them; the rejoin once
// FollowRejoinRounds have passed and the companion is not fighting; else,
// away with no route, queue it again.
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
		case companionai.HoldPosition(tr.owner.UserId, m.InstanceId): // held (spec 1.5)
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

// companionLanded settles a companion whose own walked or fled step has just
// landed: it ends its aggro on a foe it left behind (spec 1.3 step 6; a mob's
// walk ends only the foes' aggro on it), then its catch-up ends beside its
// owner or starts when the owner has already walked on (decisions table).
func companionLanded(w Who, s step, toRoomId int) {
	m := w.Mob()
	if m == nil {
		return
	}
	if to := rooms.LoadRoom(toRoomId); to != nil {
		actions.ClearAggroIfTargetAbsent(m, to)
	}
	if u := s.leader.User(); u != nil && u.Character.RoomId == toRoomId {
		endTrack(w)
		return
	}
	startTrack(s.leader, m, util.GetRoundCount())
}

// companionWalkedOff starts a catch-up for a companion that walked on its
// own, with no engine step pending and no record, into a room other than its
// owner's (spec 1.5 "When it starts": a companion away from its owner has a
// catch-up). It covers the queued inputs nothing can cancel: a route search
// startTrack queued, or an exit advanceMobPath queued, that runs after a
// carry or a rejoin put the companion beside its owner and ended its record.
// startTrack clears the stale route and aims a new one at the owner. A
// companion with a record walking its own route is left alone, so the route
// is not rebuilt at every step. HoldPosition is not asked here: the only
// companion it holds is the bonded one its module drives, which bondedDriven
// excludes, and sweepTracks ends any record the hold holds at the next round.
func companionWalkedOff(w Who, toRoomId int) {
	m := w.Mob()
	if m == nil || bondedDriven(m) {
		return
	}
	if _, tracking := tracks[w]; tracking {
		return
	}
	owner := Who{UserId: m.Character.GetCharmedUserId()}
	if !isCompanionOf(owner, m) {
		return
	}
	if u := owner.User(); u == nil || u.Character.RoomId == toRoomId {
		return
	}
	startTrack(owner, m, util.GetRoundCount())
}

// trackAwayCompanions runs after a player's walk or flee (spec 1.5 "When it
// starts"): each companion already in toRoomId is with its owner, so its
// catch-up ends; each in neither toRoomId nor fromRoomId (0 names no room:
// a flee with no exit passes it, so the companions it could not step count
// as away) starts one, unless it has a step pending or HoldPosition holds it,
// asked here once per companion.
func trackAwayCompanions(owner Who, toRoomId, fromRoomId int) {
	u := owner.User()
	if u == nil {
		return
	}
	for _, ci := range u.Character.Companions {
		m := mobs.GetInstance(ci.InstanceId)
		if m == nil || !isCompanionOf(owner, m) {
			continue
		}
		w := Who{MobInstanceId: m.InstanceId}
		switch m.Character.RoomId {
		case toRoomId:
			endTrack(w)
			continue
		case fromRoomId:
			continue // stepped, or held on the walk
		}
		if _, busy := pending[w]; busy {
			continue // its step settles it when it lands (companionLanded)
		}
		if companionai.HoldPosition(owner.UserId, m.InstanceId) {
			continue
		}
		startTrack(owner, m, util.GetRoundCount())
	}
}

// carryCompanions is the one carry (spec 1.6, answer 2): a player's move with
// no walk brings every live companion at once, from any room, with the lines
// the transport printed. A companion already there, held by HoldPosition
// (asked once), or with a step pending is skipped (decisions table: the
// queued step would walk it away from where the carry put it; it catches up
// by its record when the step lands). Any catch-up of a carried companion
// ends.
func carryCompanions(owner Who, toRoomId int) {
	u := owner.User()
	if u == nil {
		return
	}
	dest := rooms.LoadRoom(toRoomId)
	if dest == nil {
		return
	}
	for _, ci := range u.Character.Companions {
		m := mobs.GetInstance(ci.InstanceId)
		if m == nil || !isCompanionOf(owner, m) || m.Character.RoomId == toRoomId {
			continue
		}
		w := Who{MobInstanceId: m.InstanceId}
		if _, busy := pending[w]; busy {
			continue
		}
		if companionai.HoldPosition(owner.UserId, m.InstanceId) {
			continue
		}

		// #512: following is the companion's own move, as a player
		// follower's go is, so it stops a craft or salvage while still in
		// the old room. A cast is kept (owner ruling B, 2026-10-13: movement
		// never interrupts casting). The cast rules end it if it cannot
		// land: a harmful fold at a foe left behind loses its fight in the
		// move and is fizzled by IdleMobs' stranded-fold sweep; a help fold
		// steps on and fizzles at its fold step if its target is gone.
		actions.InterruptWorkOnMove(&m.Character)

		// The line goes before the move, from a snapshot taken now (#456:
		// the companion's own light still counts), so the room reads it
		// leave ahead of any retarget notice the move's aggro clear sends.
		// COMPANION-NAME-LEAK FIX (T11c): named companion mention is visual
		// content. Both names are identity-tagged and hidden per observer
		// (#414): an observer who makes out only shapes reads "A figure
		// follows a figure.", one who sees nothing reads nothing.
		if cur := rooms.LoadRoom(m.Character.RoomId); cur != nil {
			cur.SendTextVisualToSnapshot(cur.VisualSnapshot(), messaging.CategoryMobEmote,
				fmt.Sprintf(`<ansi fg="mobname">%s</ansi> follows <ansi fg="username">%s</ansi>.`,
					m.Character.Name, u.Character.Name),
				[]string{m.Character.Name, u.Character.Name},
				owner.UserId,
			)
		}
		if _, _, ok := actions.RelocateMobTo(m, dest); !ok {
			continue
		}

		// Owner-private channel: owner-knowable companion name is fine
		// over audio (no infrared or blind observer to leak to). "Your"
		// brings the article, so the name's own goes (#572).
		u.SendText(messaging.CategorySystem, fmt.Sprintf("Your %s rejoins you.", items.NameWithoutArticle(m.Character.Name)))
		endTrack(w)
	}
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
		// Pending before the hold, as the carry and trackAwayCompanions ask
		// it: the hold has no side effect, but a companion rejoinCompanion
		// would skip anyway need not be asked, and the three starts keep one
		// order.
		if _, busy := pending[Who{MobInstanceId: m.InstanceId}]; busy {
			continue
		}
		if companionai.HoldPosition(userId, m.InstanceId) {
			continue
		}
		rejoinCompanion(u, m)
	}
	return true
}
