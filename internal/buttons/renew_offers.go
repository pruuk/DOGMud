package buttons

import (
	"slices"
	"sort"
	"strconv"

	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/spells"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// RecentRenewOfferCap is the maximum number of recently ended renewable
// effects retained per session for the Conditions panel's Recent tab (plan 4d, R4).
const RecentRenewOfferCap = 8

// RenewOffer records one recently ended effect offered as a quick-renew
// shortcut on the touch deck (touch plan 3g-2, spec D6/D40/P21).
type RenewOffer struct {
	ConditionId int
	Name        string // condition spec display name
	SpellId     string // non-empty for spell effects; "" for Rhetoric
	Source      string // "rally", "warcry", or spell source
	Line        string // renew line: "cast <SpellId>" or "rally" / "warcry"
	Round       uint64 // server round when it ended (stamped by RecordRenewOffer)
}

// QualifiesRenewOffer reports whether an ended condition qualifies as a
// renewable offer for u and returns its RenewOffer descriptor.
//
// Spell effects require a known, non-harmful spell (sp.IsHarm() == false) and
// format the bare self-cast line "cast <SpellId>" (which defaults to self
// across all four non-harm targeting modes). Rhetoric effects ("rally",
// "warcry") are open to every player (P21) and renew with the bare verb.
// Unknown, secret, or Hidden-flagged (!spec.Listed()) conditions, harmful
// spells, and unlearned spells never qualify.
func QualifiesRenewOffer(u *users.UserRecord, ended events.EndedCondition) (RenewOffer, bool) {
	if u == nil || u.Character == nil || ended.ConditionId <= 0 {
		return RenewOffer{}, false
	}
	spec := conditions.GetConditionSpec(ended.ConditionId)
	if spec == nil || !spec.Listed() {
		return RenewOffer{}, false
	}

	if ended.SpellId != "" {
		sp := spells.GetSpell(ended.SpellId)
		if sp == nil || sp.IsHarm() || !u.Character.HasSpell(sp.SpellId) {
			return RenewOffer{}, false
		}
		return RenewOffer{
			ConditionId: ended.ConditionId,
			Name:        spec.Name,
			SpellId:     sp.SpellId,
			Source:      ended.Source,
			Line:        "cast " + sp.SpellId,
		}, true
	}

	// Pre-3g-2 saved spell conditions carry Source "spell"/"heal spell" with an
	// empty SpellId. Resolve against the player's known non-harmful spells so
	// existing characters' active effects qualify seamlessly after deploy.
	if ended.Source == "spell" || ended.Source == "heal spell" {
		if sp := knownNonHarmSpellForCondition(u, ended.ConditionId); sp != nil {
			return RenewOffer{
				ConditionId: ended.ConditionId,
				Name:        spec.Name,
				SpellId:     sp.SpellId,
				Source:      ended.Source,
				Line:        "cast " + sp.SpellId,
			}, true
		}
	}

	if ended.Source == "rally" || ended.Source == "warcry" {
		return RenewOffer{
			ConditionId: ended.ConditionId,
			Name:        spec.Name,
			Source:      ended.Source,
			Line:        ended.Source,
		}, true
	}

	return RenewOffer{}, false
}

// knownNonHarmSpellForCondition returns the deterministically lowest-SpellId
// non-harmful spell known by u whose ConditionIds contains condId, or nil.
func knownNonHarmSpellForCondition(u *users.UserRecord, condId int) *spells.SpellData {
	var best *spells.SpellData
	for spellId, rank := range u.Character.SpellBook {
		if rank <= 0 {
			continue
		}
		sp := spells.GetSpell(spellId)
		if sp == nil || sp.IsHarm() || !slices.Contains(sp.ConditionIds, condId) {
			continue
		}
		if best == nil || sp.SpellId < best.SpellId {
			best = sp
		}
	}
	return best
}

// QualifiesActiveRenewOffer reports whether an active condition on u qualifies
// as renewable (plan 4d). Permanent conditions (worn gear, Vitalis Bandolier)
// never expire naturally and are rejected before delegating to QualifiesRenewOffer.
func QualifiesActiveRenewOffer(u *users.UserRecord, condId int, spellId, source string, permanent bool) (RenewOffer, bool) {
	if permanent {
		return RenewOffer{}, false
	}
	return QualifiesRenewOffer(u, events.EndedCondition{
		ConditionId: condId,
		SpellId:     spellId,
		Source:      source,
	})
}

// RenewTriggerSpec builds the server-owned condition-ended trigger for ro
// (shared by touch deck shortcuts and the Conditions panel, plan 3g-3 / 4d R6).
func RenewTriggerSpec(ro RenewOffer) *users.UserTrigger {
	return &users.UserTrigger{
		Source:    `condition-ended`,
		Key:       strconv.Itoa(ro.ConditionId),
		Name:      `Renew ` + ro.Name,
		ThenCmds:  ro.Line,
		QueueMode: `back`,
		Enabled:   true,
	}
}

// renewOfferWindow returns the configured RenewOfferRounds window.
// Callers must invoke this BEFORE acquiring mu so mu stays a leaf lock.
func renewOfferWindow() uint64 {
	if n := configs.GetTouchConfig().RenewOfferRounds; n > 0 {
		return uint64(n)
	}
	return uint64(configs.DefaultRenewOfferRounds)
}

// pruneExpiredRenewOffersLocked drops entries older than window from h.
// Caller must hold mu; acquires no external locks.
func pruneExpiredRenewOffersLocked(h *held, currentRound, window uint64) {
	if h == nil || len(h.renewOffers) == 0 {
		return
	}
	for id, b := range h.renewOffers {
		if currentRound > b.Round && currentRound-b.Round >= window {
			delete(h.renewOffers, id)
		}
	}
}

// evictOldestRecentRenewOfferLocked trims h.recentRenewOffers down to
// RecentRenewOfferCap by deleting the oldest entry (Round asc, ConditionId desc
// tie-break). Caller must hold mu.
func evictOldestRecentRenewOfferLocked(h *held) {
	for len(h.recentRenewOffers) > RecentRenewOfferCap {
		var oldestId int
		var oldestRound uint64
		first := true
		for id, b := range h.recentRenewOffers {
			if first || b.Round < oldestRound || (b.Round == oldestRound && id > oldestId) {
				oldestId = id
				oldestRound = b.Round
				first = false
			}
		}
		delete(h.recentRenewOffers, oldestId)
	}
}

// RecordRenewOffer stores b for userId stamped at currentRound in both the
// touch deck's timed renewOffers map and the session-scoped recentRenewOffers
// map, overwriting any prior entry for the same ConditionId and pruning
// expired deck entries on write.
// MainWorker only (like FightOf / SetFight).
func RecordRenewOffer(userId int, b RenewOffer, currentRound uint64) {
	if userId <= 0 || b.ConditionId <= 0 {
		return
	}
	window := renewOfferWindow()
	mu.Lock()
	defer mu.Unlock()
	h := heldFor(userId)
	if h.renewOffers == nil {
		h.renewOffers = map[int]RenewOffer{}
	}
	if h.recentRenewOffers == nil {
		h.recentRenewOffers = map[int]RenewOffer{}
	}
	pruneExpiredRenewOffersLocked(h, currentRound, window)
	b.Round = currentRound
	h.renewOffers[b.ConditionId] = b
	h.recentRenewOffers[b.ConditionId] = b
	evictOldestRecentRenewOfferLocked(h)
}

// ClearRenewOffer removes conditionId — and any held renew offer sharing its
// non-empty exclusive condition family (FamilyWard, FamilyHeal) — from both
// userId's touch-deck renew offers and session-scoped recent offers (D6, 4d R4).
func ClearRenewOffer(userId, conditionId int) {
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
	if h == nil || (len(h.renewOffers) == 0 && len(h.recentRenewOffers) == 0) {
		return
	}
	clearRenewMapLocked(h.renewOffers, conditionId, family)
	clearRenewMapLocked(h.recentRenewOffers, conditionId, family)
}

// clearRenewMapLocked deletes conditionId and any entry sharing its non-empty
// exclusive condition family from m. Caller must hold mu.
func clearRenewMapLocked(m map[int]RenewOffer, conditionId int, family string) {
	if len(m) == 0 {
		return
	}
	delete(m, conditionId)
	if family != "" {
		for id := range m {
			if sp := conditions.GetConditionSpec(id); sp != nil && sp.Family == family {
				delete(m, id)
			}
		}
	}
}

// ClearRenewOffers drops all held touch-deck and session-recent renew offers
// for userId (called on death and login/reconnect, spec D6/D40, 4d R4).
func ClearRenewOffers(userId int) {
	if userId <= 0 {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	h := heldBy[userId]
	if h == nil {
		return
	}
	h.renewOffers = nil
	h.recentRenewOffers = nil
}

// filterValidRenewOffers filters out any candidate that is currently active,
// superseded by an exclusive-family rival, or no longer passes live
// QualifiesRenewOffer on userId's live UserRecord, prunes discovered stale IDs
// from both h.renewOffers and h.recentRenewOffers (BAR A-002/A-003), and sorts
// surviving offers newest-first (Round descending, ConditionId ascending).
// Runs character reads OUTSIDE mu so mu stays a strict leaf lock.
func filterValidRenewOffers(userId int, candidates []RenewOffer) []RenewOffer {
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
			if _, ok := QualifiesRenewOffer(u, events.EndedCondition{
				ConditionId: b.ConditionId,
				SpellId:     b.SpellId,
				Source:      b.Source,
			}); !ok {
				staleIds = append(staleIds, b.ConditionId)
				continue
			}
		}
		out = append(out, b)
	}
	if len(staleIds) > 0 {
		mu.Lock()
		if h := heldBy[userId]; h != nil {
			for _, id := range staleIds {
				delete(h.renewOffers, id)
				delete(h.recentRenewOffers, id)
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

// RenewOffers prunes expired or already-active offers for userId at
// currentRound and returns the active offers sorted newest-first (Round
// descending, ConditionId ascending tie-break).
// MainWorker only: reads user Character condition state outside mu so mu
// remains a strict leaf lock.
func RenewOffers(userId int, currentRound uint64) []RenewOffer {
	if userId <= 0 {
		return nil
	}
	window := renewOfferWindow()

	mu.Lock()
	h := heldBy[userId]
	if h == nil || len(h.renewOffers) == 0 {
		mu.Unlock()
		return nil
	}
	pruneExpiredRenewOffersLocked(h, currentRound, window)
	if len(h.renewOffers) == 0 {
		mu.Unlock()
		return nil
	}
	candidates := make([]RenewOffer, 0, len(h.renewOffers))
	for _, b := range h.renewOffers {
		candidates = append(candidates, b)
	}
	mu.Unlock()

	return filterValidRenewOffers(userId, candidates)
}

// RecentRenewOffers returns the session-scoped list of up to
// RecentRenewOfferCap recently ended renewable effects for userId (not expired
// by RenewOfferRounds), filtered against active conditions, exclusive-family
// rivals, and live QualifiesRenewOffer, sorted newest-first (plan 4d, R4/R5).
// MainWorker only.
func RecentRenewOffers(userId int) []RenewOffer {
	if userId <= 0 {
		return nil
	}
	mu.Lock()
	h := heldBy[userId]
	if h == nil || len(h.recentRenewOffers) == 0 {
		mu.Unlock()
		return nil
	}
	candidates := make([]RenewOffer, 0, len(h.recentRenewOffers))
	for _, b := range h.recentRenewOffers {
		candidates = append(candidates, b)
	}
	mu.Unlock()

	return filterValidRenewOffers(userId, candidates)
}
