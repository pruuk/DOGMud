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
// are open to every player (P21) and renew with the bare verb. Unknown,
// secret, or Hidden-flagged (!spec.Listed()) conditions, harmful spells, and
// unlearned spells never qualify.
func QualifiesDroppedBuff(u *users.UserRecord, ended events.EndedCondition) (DroppedBuff, bool) {
	if u == nil || u.Character == nil || ended.ConditionId <= 0 {
		return DroppedBuff{}, false
	}
	spec := conditions.GetConditionSpec(ended.ConditionId)
	if spec == nil || !spec.Listed() {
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

// renewOfferWindow returns the configured RenewOfferRounds window.
// Callers must invoke this BEFORE acquiring mu so mu stays a leaf lock.
func renewOfferWindow() uint64 {
	if n := configs.GetTouchConfig().RenewOfferRounds; n > 0 {
		return uint64(n)
	}
	return uint64(configs.DefaultRenewOfferRounds)
}

// pruneExpiredDroppedBuffsLocked drops entries older than window from h.
// Caller must hold mu; acquires no external locks.
func pruneExpiredDroppedBuffsLocked(h *held, currentRound, window uint64) {
	if h == nil || len(h.droppedBuffs) == 0 {
		return
	}
	for id, b := range h.droppedBuffs {
		if currentRound > b.Round && currentRound-b.Round >= window {
			delete(h.droppedBuffs, id)
		}
	}
}

// RecordDroppedBuff stores b for userId stamped at currentRound, overwriting
// any prior entry for the same ConditionId and pruning expired entries on
// write so non-touch sessions never accumulate stale entries.
// MainWorker only (like FightOf / SetFight).
func RecordDroppedBuff(userId int, b DroppedBuff, currentRound uint64) {
	if userId <= 0 || b.ConditionId <= 0 {
		return
	}
	window := renewOfferWindow()
	mu.Lock()
	defer mu.Unlock()
	h := heldFor(userId)
	if h.droppedBuffs == nil {
		h.droppedBuffs = map[int]DroppedBuff{}
	}
	pruneExpiredDroppedBuffsLocked(h, currentRound, window)
	b.Round = currentRound
	h.droppedBuffs[b.ConditionId] = b
}

// ClearDroppedBuff removes conditionId — and any held dropped buff sharing its
// non-empty exclusive condition family (FamilyWard, FamilyHeal) — from
// userId's active dropped-buff offers (called on renew and NoRenew prune, D6).
func ClearDroppedBuff(userId, conditionId int) {
	if userId <= 0 || conditionId <= 0 {
		return
	}
	family := ""
	if spec := conditions.GetConditionSpec(conditionId); spec != nil {
		family = spec.Family
	}
	mu.Lock()
	defer mu.Unlock()
	h := heldBy[userId]
	if h == nil || len(h.droppedBuffs) == 0 {
		return
	}
	delete(h.droppedBuffs, conditionId)
	if family != "" {
		for id := range h.droppedBuffs {
			if sp := conditions.GetConditionSpec(id); sp != nil && sp.Family == family {
				delete(h.droppedBuffs, id)
			}
		}
	}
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

// DroppedBuffs prunes expired or already-active offers for userId at
// currentRound and returns the active offers sorted newest-first (Round
// descending, ConditionId ascending tie-break).
// MainWorker only: reads user Character condition state outside mu so mu
// remains a strict leaf lock.
func DroppedBuffs(userId int, currentRound uint64) []DroppedBuff {
	if userId <= 0 {
		return nil
	}
	window := renewOfferWindow()

	mu.Lock()
	h := heldBy[userId]
	if h == nil || len(h.droppedBuffs) == 0 {
		mu.Unlock()
		return nil
	}
	pruneExpiredDroppedBuffsLocked(h, currentRound, window)
	if len(h.droppedBuffs) == 0 {
		mu.Unlock()
		return nil
	}
	candidates := make([]DroppedBuff, 0, len(h.droppedBuffs))
	for _, b := range h.droppedBuffs {
		candidates = append(candidates, b)
	}
	mu.Unlock()

	// Filter out any buff (or exclusive-family rival) currently active on the
	// character OUTSIDE mu so buttons.mu never nests external locks or reads
	// unsynchronized Character state under mu.
	u := users.GetByUserId(userId)
	var staleIds []int
	out := candidates[:0]
	for _, b := range candidates {
		if u != nil && u.Character != nil {
			if u.Character.HasCondition(b.ConditionId) {
				staleIds = append(staleIds, b.ConditionId)
				continue
			}
			if sp := conditions.GetConditionSpec(b.ConditionId); sp != nil && sp.Family != "" && u.Character.Conditions.HasFamily(sp.Family) {
				staleIds = append(staleIds, b.ConditionId)
				continue
			}
		}
		out = append(out, b)
	}
	if len(staleIds) > 0 {
		mu.Lock()
		if h := heldBy[userId]; h != nil && len(h.droppedBuffs) > 0 {
			for _, id := range staleIds {
				delete(h.droppedBuffs, id)
			}
		}
		mu.Unlock()
	}
	if len(out) == 0 {
		return nil
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].Round != out[j].Round {
			return out[i].Round > out[j].Round
		}
		return out[i].ConditionId < out[j].ConditionId
	})
	return out
}
