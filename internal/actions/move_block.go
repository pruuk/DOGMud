package actions

import (
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// MoveBlock says why a player cannot move right now, for reasons that belong
// to the mover, not the exit. Go prints the refusal for it; the follow engine
// asks it silently before a catch-up step (follow unification spec 1.5a).
type MoveBlock int

const (
	// MoveFree means nothing about the mover stops the step.
	MoveFree MoveBlock = iota
	// MoveBlockedFighting means the mover is in a fight.
	MoveBlockedFighting
	// MoveBlockedQuestLock means a quest sequence holds the mover in place;
	// PlayerMoveBlockText is its message.
	MoveBlockedQuestLock
	// MoveBlockedNoMovement means a condition with the NoMovement flag.
	MoveBlockedNoMovement
	// MoveBlockedDead means the mover is dead (IsDisabled), with an exit found.
	MoveBlockedDead
	// MoveBlockedExhausted means the mover cannot pay the step's stamina.
	MoveBlockedExhausted
)

// PlayerMoveBlock is the one test of whether user could take a step into
// dest, in the order Go has always refused. dest may be nil (no exit found):
// the dead refusal and the exhaustion quote need a destination, so both are
// skipped. Exhaustion is a quote (QuoteMove), the same price ChargeMove later
// charges, so asking costs nothing.
func PlayerMoveBlock(user *users.UserRecord, dest *rooms.Room) MoveBlock {
	c := user.Character
	switch {
	case c.IsInCombat():
		return MoveBlockedFighting
	case PlayerMoveBlockText(user) != ``:
		return MoveBlockedQuestLock
	case c.HasConditionFlag(conditions.NoMovement):
		return MoveBlockedNoMovement
	case dest != nil && c.IsDisabled():
		return MoveBlockedDead
	case dest != nil && !QuoteMove(NewUserActor(user), dest).OK():
		return MoveBlockedExhausted
	}
	return MoveFree
}

// MobMoveBlock is mob go's own test of whether mob could take a step into
// dest, asked silently (the follow engine's catch-up, spec 1.5a). Fighting is
// not a refusal for a mob (V37): a companion walks out of a fight. dest may be
// nil (no exit found): the price is then not quoted. QuoteMove reads only the
// actor's character, so the actor carries no room.
func MobMoveBlock(mob *mobs.Mob, dest *rooms.Room) MoveBlock {
	switch {
	case mob.Character.HasConditionFlag(conditions.NoMovement):
		return MoveBlockedNoMovement
	case dest != nil && !QuoteMove(NewMobActor(mob), dest).OK():
		return MoveBlockedExhausted
	}
	return MoveFree
}

// PlayerMoveBlockText is the quest-sequence lock's own message, or empty.
// The quest engine writes the lock (questengine/bridge.go); only movement
// reads it.
func PlayerMoveBlockText(user *users.UserRecord) string {
	if lockMsg, ok := user.GetTempData(`questSequenceLock`).(string); ok {
		return lockMsg
	}
	return ``
}
