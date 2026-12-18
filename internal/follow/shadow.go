package follow

// shadow.go: the helpers for kind shadow on the engine (spec 1.7). The one
// ShadowTargetOf read in the engine, the stale clear, the lost-sight end
// (answer 3), the quiet drop at a refused secret exit, and the arrival check
// (spotted or the sense roll). stepFollower, the one step function, chooses
// among them for a shadower; the lines live in follow.go. Shadow state itself
// stays in internal/actions (V31); this file only calls it. It queues no
// command: a shadower's step goes through dispatchStep.

import (
	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// shadowTarget is c's quarry and whether the shadow is live (condition 87
// held). The engine's one ShadowTargetOf read (the shadow guard pins it).
func shadowTarget(c *characters.Character) (quarry Who, live bool) {
	if c == nil {
		return Who{}, false
	}
	uid, mid := actions.ShadowTargetOf(c)
	return Who{UserId: uid, MobInstanceId: mid}, c.HasCondition(actions.ShadowingConditionId)
}

// shadowsLive: c holds a live shadow on leader and is hidden, which lists c as
// kind shadow. A revealed shadower falls through to its other kinds (spec 1.1).
func shadowsLive(c *characters.Character, leader Who) bool {
	q, live := shadowTarget(c)
	return live && q != (Who{}) && q == leader && c.IsHidden()
}

// clearStaleShadows clears every shadow in room that names mover but whose
// condition is gone (actions.ClearShadow: no line, no cooldown), as the hook
// did when its quarry left by an exit.
func clearStaleShadows(mover Who, room *rooms.Room) {
	for _, w := range occupants(room) {
		if w == mover {
			continue
		}
		c := w.Character()
		if q, live := shadowTarget(c); q == mover && !live {
			actions.ClearShadow(c)
		}
	}
}

// loseShadowToSight ends a player shadower's shadow when it cannot see its
// quarry leave (answer 3): the cooldown (answer 12), then ShadowLostSightLine.
// The quarry reads nothing.
func loseShadowToSight(u *users.UserRecord, room *rooms.Room) {
	actions.EndShadow(actions.NewUserActorInRoom(u, room), ShadowLostSightLine)
}

// dropShadowAtExit ends a mob shadower's shadow at a secret exit it may not
// take: quietly, no line and no cooldown, so nothing hints at the exit (#781).
func dropShadowAtExit(c *characters.Character) {
	actions.DropShadow(c)
}

// shadowArrival is the arrival check on every move (V28): when the mover holds
// a live shadow on a quarry now in the room it entered, a mover no longer
// hidden is spotted (EndShadow, ShadowSpottedLine and the cooldown); a hidden
// one makes the quarry roll the sense (actions.ShadowSenseRoll); one sensed
// under Followers off is shaken off (actions.ShakeOffSensed). IsHidden is read
// live: entry detection has run by the time a RoomChange is dispatched, and
// evt.Unseen was stamped before it.
func shadowArrival(evt events.RoomChange) {
	dest := rooms.LoadRoom(evt.ToRoomId)
	if dest == nil {
		return
	}
	shadower := actorIn(Who{UserId: evt.UserId, MobInstanceId: evt.MobInstanceId}, dest)
	if shadower == nil {
		return
	}
	q, live := shadowTarget(shadower.GetCharacter())
	if !live {
		return
	}
	target := actorIn(q, dest)
	if target == nil || target.GetCharacter().RoomId != evt.ToRoomId {
		return
	}
	if !shadower.GetCharacter().IsHidden() {
		actions.EndShadow(shadower, ShadowSpottedLine)
		return
	}
	actions.ShadowSenseRoll(shadower, target, dest)
	actions.ShakeOffSensed(shadower, target)
}

// sensedBy: quarry has sensed shadower (actions.ShadowSensedBy). The record
// check reads no room.
func sensedBy(quarry, shadower Who) bool {
	q, s := actorIn(quarry, nil), actorIn(shadower, nil)
	return q != nil && s != nil && actions.ShadowSensedBy(q, s)
}

// actorIn is w as an actions.Actor in room, or nil.
func actorIn(w Who, room *rooms.Room) actions.Actor {
	if u := w.User(); u != nil {
		return actions.NewUserActorInRoom(u, room)
	}
	if m := w.Mob(); m != nil {
		return actions.NewMobActorInRoom(m, room)
	}
	return nil
}
