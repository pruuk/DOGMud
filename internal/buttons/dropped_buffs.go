package buttons

import (
	"sort"

	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/spells"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// DroppedBuff records one recently ended buff offered as a quick-renew
// shortcut on the touch deck (touch plan 3g-2, spec D6/D40/P21).
type DroppedBuff struct {
	ConditionId int
	Name        string // condition spec display name
	SpellId     string // non-empty for spell buffs; "" for Rhetoric
	Source      string // "rally", "warcry", or spell source
	Line        string // renew line: "cast <SpellId>" or "rally" / "warcry"
	Round       uint64 // server round when it dropped (stamped by RecordDroppedBuff)
}

// QualifiesDroppedBuff reports whether an ended condition qualifies as a
// renewable dropped buff for u and returns its DroppedBuff descriptor.
//
// Spell buffs require a known, non-harmful spell (sp.IsHarm() == false) and
// format the bare self-cast line "cast <SpellId>" (which defaults to self
// across all four non-harm targeting modes). Rhetoric buffs ("rally", "warcry")
// are open to every player (P21) and renew with the bare verb. Unknown or
// secret conditions, harmful spells, and unlearned spells never qualify.
func QualifiesDroppedBuff(u *users.UserRecord, ended events.EndedCondition) (DroppedBuff, bool) {
	if u == nil || u.Character == nil || ended.ConditionId <= 0 {
		return DroppedBuff{}, false
	}
	spec := conditions.GetConditionSpec(ended.ConditionId)
	if spec == nil || spec.Secret {
		return DroppedBuff{}, false
	}

	if ended.SpellId != "" {
		sp := spells.GetSpell(ended.SpellId)
		if sp == nil || sp.IsHarm() || !u.Character.HasSpell(sp.SpellId) {
			return DroppedBuff{}, false
		}
		return DroppedBuff{
			ConditionId: ended.ConditionId,
			Name:        spec.Name,
			SpellId:     sp.SpellId,
			Source:      ended.Source,
			Line:        "cast " + sp.SpellId,
		}, true
	}

	if ended.Source == "rally" || ended.Source == "warcry" {
		return DroppedBuff{
			ConditionId: ended.ConditionId,
			Name:        spec.Name,
			Source:      ended.Source,
			Line:        ended.Source,
		}, true
	}

	return DroppedBuff{}, false
}

func renewOfferWindow() uint64 {
	if n := configs.GetTouchConfig().RenewOfferRounds; n > 0 {
		return uint64(n)
	}
	return 15
}

func pruneDroppedBuffsLocked(userId int, h *held, currentRound uint64) {
	if h == nil || len(h.droppedBuffs) == 0 {
		return
	}
	window := renewOfferWindow()
	u := users.GetByUserId(userId)
	for id, b := range h.droppedBuffs {
		if currentRound > b.Round && currentRound-b.Round >= window {
			delete(h.droppedBuffs, id)
			continue
		}
		// Any buff that is currently active on the character (including
		// synchronous renewals like rally/warcry that bypass ApplyConditions)
		// is no longer dropped.
		if u != nil && u.Character != nil && u.Character.HasCondition(id) {
			delete(h.droppedBuffs, id)
		}
	}
}

// RecordDroppedBuff stores b for userId stamped at currentRound, overwriting
// any prior entry for the same ConditionId and pruning expired entries on
// write so non-touch sessions never accumulate stale entries.
func RecordDroppedBuff(userId int, b DroppedBuff, currentRound uint64) {
	if userId <= 0 || b.ConditionId <= 0 {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	h := heldFor(userId)
	if h.droppedBuffs == nil {
		h.droppedBuffs = map[int]DroppedBuff{}
	}
	pruneDroppedBuffsLocked(userId, h, currentRound)
	b.Round = currentRound
	h.droppedBuffs[b.ConditionId] = b
}

// ClearDroppedBuff removes conditionId from userId's active dropped-buff
// offers (called when that condition is re-applied, spec D6).
func ClearDroppedBuff(userId, conditionId int) {
	if userId <= 0 || conditionId <= 0 {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	h := heldBy[userId]
	if h == nil || len(h.droppedBuffs) == 0 {
		return
	}
	delete(h.droppedBuffs, conditionId)
}

// ClearDroppedBuffs drops all held dropped-buff offers for userId (called on
// death and login/reconnect, spec D6/D40).
func ClearDroppedBuffs(userId int) {
	if userId <= 0 {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	h := heldBy[userId]
	if h == nil {
		return
	}
	h.droppedBuffs = nil
}

// DroppedBuffs prunes expired offers for userId at currentRound and returns
// the active offers sorted newest-first (Round descending, ConditionId
// ascending tie-break).
func DroppedBuffs(userId int, currentRound uint64) []DroppedBuff {
	if userId <= 0 {
		return nil
	}
	mu.Lock()
	defer mu.Unlock()
	h := heldBy[userId]
	if h == nil || len(h.droppedBuffs) == 0 {
		return nil
	}
	pruneDroppedBuffsLocked(userId, h, currentRound)
	if len(h.droppedBuffs) == 0 {
		return nil
	}
	out := make([]DroppedBuff, 0, len(h.droppedBuffs))
	for _, b := range h.droppedBuffs {
		out = append(out, b)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Round != out[j].Round {
			return out[i].Round > out[j].Round
		}
		return out[i].ConditionId < out[j].ConditionId
	})
	return out
}
