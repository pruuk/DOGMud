package mobs

import (
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// wokenSitterStander gets a woken, seated mob up, narrated. Package actions
// registers its standWokenMob (a wrapper on actions.StandFromSitting in the
// mob's room), since actions imports this package and so cannot be called
// from it. nil (a binary without actions) stands no one.
var wokenSitterStander func(m *Mob)

// SetWokenSitterStander registers the stand StandWokenSitter runs. actions
// registers standWokenMob from its init, so every binary that can wake a mob
// has it. Repeated registrations overwrite; nil disables it.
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
//   - A scheduled mob gets "schedule_wake_round" stamped in MiscData so the
//     schedule executor's grace cooldown (ScheduleWakeGraceRounds) can
//     suppress re-sleep for N rounds after the wake event.
//   - A seated mob gets up (StandWokenSitter; owner 2026-12-14, plan 3b-1b
//     Task 10 addendum B).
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
	StandWokenSitter(mob)
}

// StandWokenSitter gets a woken mob up from its seat, free, narrated once by
// the registered stander, and stamps nothing: OnSleeperWoken's stand, and
// the one the schedule's morning wake and a sleep that ran out use, since
// neither is a rousing that should start the re-sleep grace. A mob on the
// floor stays down, and a dying mob (its death queued by the hit that woke
// it) is never narrated standing.
func StandWokenSitter(m *Mob) {
	if m == nil || wokenSitterStander == nil {
		return
	}
	c := &m.Character
	if !c.IsSitting() || c.Health <= 0 || c.DeathQueued {
		return
	}
	wokenSitterStander(m)
}
