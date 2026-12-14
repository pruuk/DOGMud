package mobs

import (
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// wokenSitterStander gets a woken, seated mob up, narrated. Registered by
// package actions (actions.StandFromSitting), which imports this package and
// so cannot be called from it. nil (a binary without actions) stands no one.
var wokenSitterStander func(m *Mob)

// SetWokenSitterStander registers the stand OnSleeperWoken runs for a seated
// mob. actions registers actions.StandFromSitting from its init, so every
// binary that can wake a mob has it. Repeated registrations overwrite; nil
// disables it.
func SetWokenSitterStander(fn func(m *Mob)) {
	wokenSitterStander = fn
}

// OnSleeperWoken is the central wake-event hook. Called by every code
// path that cancels the Sleeping condition on a character outside of natural
// segment-end (damage, failed steal, shout, light-on-entry, a customer
// walking in, wake, stand), after the wake's own lines, so the stand line
// reads after them.
//
// For a mob it does two things:
//   - A seated mob gets up, free, narrated once by the registered stander
//     (actions.StandFromSitting; owner 2026-12-14, plan 3b-1b Task 10
//     addendum B). A mob asleep on the floor stays down.
//   - A scheduled mob gets "schedule_wake_round" stamped in MiscData so the
//     schedule executor's grace cooldown (ScheduleWakeGraceRounds) can
//     suppress re-sleep for N rounds after the wake event.
//
// For a player it is a no-op: only wake and stand get a player up.
func OnSleeperWoken(c *characters.Character) {
	if c == nil || !c.IsMob {
		return
	}
	mob := GetInstance(c.MobInstanceId)
	if mob == nil {
		return
	}
	if mob.ScheduleId != "" {
		c.SetMiscData("schedule_wake_round", util.GetRoundCount())
	}
	if wokenSitterStander != nil && c.IsSitting() {
		wokenSitterStander(mob)
	}
}
