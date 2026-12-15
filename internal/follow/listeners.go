package follow

import (
	"github.com/GoMudEngine/GoMud/internal/events"
)

// RegisterListeners registers the engine's listeners. hooks.RegisterListeners
// calls it beside the shadow hook; the package registers nothing in init
// (spec 1.1).
func RegisterListeners() {
	events.RegisterListener(events.RoomChange{}, OnRoomChange)
	events.RegisterListener(events.PlayerDespawn{}, onPlayerDespawn)
	events.RegisterListener(events.MobDeath{}, onMobDeath)
	events.RegisterListener(events.MobIdle{}, onMobIdle, events.First)
	events.RegisterListener(events.NewRound{}, onNewRound)
}

// onPlayerDespawn: the leaver leaves the game, so their followers' links and
// their own end (spec 1.4: leaving the game is the one end that is not a
// choice).
func onPlayerDespawn(e events.Event) events.ListenerReturn {
	if evt, ok := e.(events.PlayerDespawn); ok {
		w := Who{UserId: evt.UserId}
		loseFollowers(w)
		stopFollowing(w)
		delete(pending, w)
	}
	return events.Continue
}

// onMobDeath: a dead mob leaves the game. Keyed by InstanceId (MobId is the
// template id, P6).
func onMobDeath(e events.Event) events.ListenerReturn {
	if evt, ok := e.(events.MobDeath); ok {
		w := Who{MobInstanceId: evt.InstanceId}
		loseFollowers(w)
		stopFollowing(w)
		delete(pending, w)
	}
	return events.Continue
}

// onMobIdle: a mob that follows someone does not idle.
func onMobIdle(e events.Event) events.ListenerReturn {
	if evt, ok := e.(events.MobIdle); ok && isFollowing(Who{MobInstanceId: evt.MobInstanceId}) {
		return events.Cancel
	}
	return events.Continue
}

// onNewRound ends expired follows and clears steps that never ran.
func onNewRound(e events.Event) events.ListenerReturn {
	if evt, ok := e.(events.NewRound); ok {
		expireFollows(evt.RoundNumber)
		clearStalePending(evt.RoundNumber)
	}
	return events.Continue
}
