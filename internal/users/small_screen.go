package users

import (
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/messaging"
)

// MaybeSendSmallScreenNotice sends a one-time, under-80-col system notice on
// u's connection when u is on a small screen and at least one of brief room
// mode or combat verbosity is active via auto (#777). Must be called on
// MainWorker for a logged-in user (never pre-login).
func (u *UserRecord) MaybeSendSmallScreenNotice() bool {
	if u == nil || u.UserId == 0 || !u.IsSmallScreen() {
		return false
	}
	briefAuto := u.IsBriefAuto() && u.IsBriefMode()
	combatAuto := u.IsCombatVerbosityAuto()
	if !briefAuto && !combatAuto {
		return false
	}
	if !connections.ClaimSmallScreenNotice(u.ConnectionId()) {
		return false
	}
	switch {
	case briefAuto && combatAuto:
		u.SendText(messaging.CategorySystem, `Small screen: brief room descriptions and light combat text are active.`)
		u.SendText(messaging.CategorySystem, `Type look for full rooms, or set brief / set combatverbosity to change.`)
	case briefAuto:
		u.SendText(messaging.CategorySystem, `Small screen: brief room descriptions are active when walking.`)
		u.SendText(messaging.CategorySystem, `Type look for full rooms, or set brief off to always show full rooms.`)
	case combatAuto:
		u.SendText(messaging.CategorySystem, `Small screen: light combat text is active.`)
		u.SendText(messaging.CategorySystem, `Type set combatverbosity full to see every blow.`)
	}
	return true
}
