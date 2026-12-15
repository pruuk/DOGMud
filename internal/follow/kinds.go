package follow

import (
	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// Kind is why a follower moves with a leader. A follower is listed once, under
// the first kind it matches, in this order (spec 1.2, "One listing").
type Kind int

const (
	KindShadow    Kind = iota // a hidden character whose live shadow names the leader
	KindParty                 // a member of the player party the leader leads
	KindCompanion             // isCompanionOf(leader, mob)
	KindCharmed               // a mob charmed to the player leader that is not a companion
	KindFollow                // `follow <name>`, player or mob follower
	KindNPCParty              // a mob member of the NPC party the mob leader leads
	KindPack                  // a mob whose PackAlphaId is the leader
)

// Follower is one character who would move with a leader.
type Follower struct {
	Who  Who
	Kind Kind
}

// FollowersOf is everyone in room who would move with leader, each listed
// once under its first kind.
func FollowersOf(leader Who, room *rooms.Room) []Follower {
	if room == nil {
		return nil
	}
	var out []Follower
	for _, uid := range room.GetPlayers(rooms.FindAll) {
		w := Who{UserId: uid}
		if w == leader {
			continue
		}
		if k, ok := kindOf(w, leader); ok {
			out = append(out, Follower{Who: w, Kind: k})
		}
	}
	for _, mid := range room.GetMobs(rooms.FindAll) {
		w := Who{MobInstanceId: mid}
		if w == leader {
			continue
		}
		if k, ok := kindOf(w, leader); ok {
			out = append(out, Follower{Who: w, Kind: k})
		}
	}
	return out
}

// fleeFollowers is who flees with mover out of room: every mob there that is
// mover's companion, by isCompanionOf and not by the listed kind, so a
// companion listed under an earlier kind still flees with its owner (spec
// 1.6). Each is stepped as kind companion: in a fight too (the fight rule is
// kind charmed's alone) and held or not (HoldPosition holds only on a walk,
// spec 1.3 step 6). Until F2b the transport has already carried every
// companion the hold did not keep, so the ones left here are the held ones.
func fleeFollowers(mover Who, room *rooms.Room) []Follower {
	if room == nil || mover.UserId == 0 {
		return nil
	}
	var out []Follower
	for _, mid := range room.GetMobs(rooms.FindAll) {
		if m := mobs.GetInstance(mid); m != nil && isCompanionOf(mover, m) {
			out = append(out, Follower{Who: Who{MobInstanceId: mid}, Kind: KindCompanion})
		}
	}
	return out
}

// kindOf is the first kind by which w follows leader.
func kindOf(w, leader Who) (Kind, bool) {
	c := w.Character()
	if c == nil {
		return 0, false
	}
	if shadowsLive(c, leader) {
		return KindShadow, true
	}
	if w.UserId > 0 && leader.UserId > 0 {
		if p := parties.Get(leader.UserId); p != nil && p.IsLeader(leader.UserId) && p.IsMember(w.UserId) {
			return KindParty, true
		}
	}
	if m := w.Mob(); m != nil && leader.UserId > 0 {
		if isCompanionOf(leader, m) {
			return KindCompanion, true
		}
		if m.Character.IsCharmed(leader.UserId) {
			return KindCharmed, true
		}
	}
	if l, ok := followLeader(w); ok && l == leader {
		return KindFollow, true
	}
	if m := w.Mob(); m != nil && leader.MobInstanceId > 0 {
		if leadsNPCPartyOf(leader.MobInstanceId, m.InstanceId) {
			return KindNPCParty, true
		}
		if m.PackAlphaId == leader.MobInstanceId {
			return KindPack, true
		}
	}
	return 0, false
}

// shadowsLive: c holds a live shadow (condition 87) on leader and is hidden,
// the shadowers the shadow hook steps (P21). A revealed shadower falls through
// to its other kinds (spec 1.1).
func shadowsLive(c *characters.Character, leader Who) bool {
	uid, mid := actions.ShadowTargetOf(c)
	names := (leader.UserId > 0 && uid == leader.UserId) || (leader.MobInstanceId > 0 && mid == leader.MobInstanceId)
	return names && c.HasCondition(actions.ShadowingConditionId) && c.IsHidden()
}

// isCompanionOf is the only test for "is a companion" in the engine (spec
// 1.2): a player owner, the mob in the owner's Companions, and charmed to them.
func isCompanionOf(owner Who, m *mobs.Mob) bool {
	if owner.UserId == 0 || m == nil || !m.Character.IsCharmed(owner.UserId) {
		return false
	}
	u := users.GetByUserId(owner.UserId)
	if u == nil {
		return false
	}
	for _, ci := range u.Character.Companions {
		if ci.InstanceId == m.InstanceId {
			return true
		}
	}
	return false
}

// leadsNPCPartyOf reports whether leaderInst leads the NPC party memberInst
// is in.
func leadsNPCPartyOf(leaderInst, memberInst int) bool {
	p := parties.GetByMobInstanceId(leaderInst)
	if p == nil || p.Leader == nil || p.Leader.GetMobInstanceId() != leaderInst {
		return false
	}
	for _, m := range p.Members {
		if m.GetMobInstanceId() == memberInst {
			return true
		}
	}
	return false
}

// LeaderOf is who w follows and why, in the order of kindOf.
func LeaderOf(w Who) (Who, Kind, bool) {
	c := w.Character()
	if c == nil {
		return Who{}, 0, false
	}
	if uid, mid := actions.ShadowTargetOf(c); (uid > 0 || mid > 0) && shadowsLive(c, Who{UserId: uid, MobInstanceId: mid}) {
		return Who{UserId: uid, MobInstanceId: mid}, KindShadow, true
	}
	if w.UserId > 0 {
		if p := parties.Get(w.UserId); p != nil && p.LeaderUserId > 0 && p.LeaderUserId != w.UserId && p.IsMember(w.UserId) {
			return Who{UserId: p.LeaderUserId}, KindParty, true
		}
	}
	if m := w.Mob(); m != nil && m.Character.Charmed != nil && m.Character.Charmed.UserId > 0 {
		owner := Who{UserId: m.Character.Charmed.UserId}
		if isCompanionOf(owner, m) {
			return owner, KindCompanion, true
		}
		return owner, KindCharmed, true
	}
	if l, ok := followLeader(w); ok {
		return l, KindFollow, true
	}
	if m := w.Mob(); m != nil {
		if p := parties.GetByMobInstanceId(m.InstanceId); p != nil && p.Leader != nil {
			if li := p.Leader.GetMobInstanceId(); li > 0 && li != m.InstanceId {
				return Who{MobInstanceId: li}, KindNPCParty, true
			}
		}
		if m.PackAlphaId > 0 {
			return Who{MobInstanceId: m.PackAlphaId}, KindPack, true
		}
	}
	return Who{}, 0, false
}
