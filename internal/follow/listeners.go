package follow

import (
	"github.com/GoMudEngine/GoMud/internal/actions"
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
	events.RegisterListener(events.CombatStateChanged{}, onCombatStateChanged)
	events.RegisterListener(events.ConditionsTriggered{}, onConditionsTriggered)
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
		dropCatchUps(w)
		endTracksOf(w) // the companions' catch-ups end with their owner (spec 1.5)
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
		dropCatchUps(w)
		endTrack(w)
		actions.ForgetSensedShadower(evt.InstanceId)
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

// onNewRound ends expired follows, clears steps that never ran, then sweeps
// the catch-up records (spec 1.5a: the round is the backstop), then the
// companions' catch-ups (spec 1.5).
func onNewRound(e events.Event) events.ListenerReturn {
	if evt, ok := e.(events.NewRound); ok {
		expireFollows(evt.RoundNumber)
		clearStalePending(evt.RoundNumber)
		sweepCatchUps()
		sweepTracks(evt.RoundNumber)
	}
	return events.Continue
}

// onCombatStateChanged tries a player's catch-up the moment their fight ends
// (spec 1.5a, the usual case).
func onCombatStateChanged(e events.Event) events.ListenerReturn {
	if evt, ok := e.(events.CombatStateChanged); ok && !evt.InCombat {
		tryCatchUp(Who{UserId: evt.UserId})
	}
	return events.Continue
}

// onConditionsTriggered tries a catch-up when the follower's conditions
// change (a root wearing off).
func onConditionsTriggered(e events.Event) events.ListenerReturn {
	if evt, ok := e.(events.ConditionsTriggered); ok {
		tryCatchUp(Who{UserId: evt.UserId, MobInstanceId: evt.MobInstanceId})
	}
	return events.Continue
}
