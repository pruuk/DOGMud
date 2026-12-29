package crimes

import (
	"slices"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/factions"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// Test-only seam — overrides util.GetRoundCount(). Production
// never sets this.
var roundForTest func() uint64

// staleAfterForTest overrides Balance.CrimeStaleAfterRounds for
// tests. Production never sets this — production reads from the
// config knob.
var staleAfterForTest func() uint64

func currentRound() uint64 {
	if roundForTest != nil {
		return roundForTest()
	}
	return util.GetRoundCount()
}

func currentStaleAfter() uint64 {
	if staleAfterForTest != nil {
		return staleAfterForTest()
	}
	return uint64(configs.GetBalanceConfig().CrimeStaleAfterRounds)
}

// loadOrLazyInit returns the cached *FactionCrimes for factionId,
// loading from disk on first access. If neither cache nor disk
// has data, an empty FactionCrimes is created and cached.
func loadOrLazyInit(factionId string) *FactionCrimes {
	crimeCacheMu.RLock()
	if fc, ok := crimeCache[factionId]; ok {
		crimeCacheMu.RUnlock()
		return fc
	}
	crimeCacheMu.RUnlock()

	if fc := loadCrimesFromDisk(factionId); fc != nil {
		crimeCacheMu.Lock()
		// Recheck after acquiring write lock; another goroutine may
		// have loaded concurrently.
		if cached, ok := crimeCache[factionId]; ok {
			crimeCacheMu.Unlock()
			return cached
		}
		crimeCache[factionId] = fc
		crimeCacheMu.Unlock()
		return fc
	}

	fc := &FactionCrimes{
		FactionId: factionId,
		Crimes:    []*Crime{},
		nextId:    1,
	}
	crimeCacheMu.Lock()
	// Recheck after acquiring write lock; another goroutine may have
	// created and cached a new entry.
	if cached, ok := crimeCache[factionId]; ok {
		crimeCacheMu.Unlock()
		return cached
	}
	crimeCache[factionId] = fc
	crimeCacheMu.Unlock()
	return fc
}

// Record creates a new crime row on each affected faction's log.
// Returns the new crime IDs (parallel to factionIds order).
// Persists synchronously per-faction.
//
// hadExternalWitness should be true when, at the time of recording,
// at least one non-victim faction-aligned mob was present in the room.
// For murder-only paths (no prior assault) and non-assault crimes pass
// false; the field is only meaningful on assault rows that may later be
// upgraded to murder.
func Record(
	factionIds []string,
	kind Kind,
	perp Perpetrator,
	victim *mobs.Mob,
	instanceId int,
	roomId int,
	zone string,
	hadExternalWitness bool,
) []int {
	if victim == nil || len(factionIds) == 0 {
		return nil
	}
	now := currentRound()
	out := make([]int, 0, len(factionIds))

	for _, fid := range factionIds {
		fc := loadOrLazyInit(fid)

		crimeCacheMu.Lock()
		c := &Crime{
			Id:                 fc.nextId,
			Kind:               kind,
			Zone:               zone,
			RoomId:             roomId,
			Round:              now,
			VictimMobId:        int(victim.MobId),
			VictimInstanceId:   instanceId,
			Perpetrator:        perp,
			HadExternalWitness: hadExternalWitness,
		}
		fc.nextId++
		fc.Crimes = append(fc.Crimes, c)
		crimeCacheMu.Unlock()

		if err := saveCrimesToDisk(fid); err != nil {
			mudlog.Warn("crimes.Record: saveCrimesToDisk", "factionId", fid, "error", err)
		}
		out = append(out, c.Id)
	}
	return out
}

// Resolve marks a specific crime as resolved. Idempotent — re-
// resolving is a no-op (preserves original resolved_round and
// resolved_by).
func Resolve(factionId string, crimeId int, resolvedBy string) {
	fc := loadOrLazyInit(factionId)
	now := currentRound()

	crimeCacheMu.Lock()
	mutated := false
	for _, c := range fc.Crimes {
		if c.Id == crimeId && c.ResolvedRound == 0 {
			c.ResolvedRound = now
			c.ResolvedBy = resolvedBy
			mutated = true
			break
		}
	}
	crimeCacheMu.Unlock()

	if mutated {
		if err := saveCrimesToDisk(factionId); err != nil {
			mudlog.Warn("crimes.Resolve: saveCrimesToDisk", "factionId", factionId, "crimeId", crimeId, "error", err)
		}
	}
}

// AllForFaction returns crimes against the given faction. Pass
// includeResolved=false to skip cleared records.
func AllForFaction(factionId string, includeResolved bool) []*Crime {
	fc := loadOrLazyInit(factionId)
	crimeCacheMu.RLock()
	defer crimeCacheMu.RUnlock()
	out := make([]*Crime, 0, len(fc.Crimes))
	for _, c := range fc.Crimes {
		if !includeResolved && c.ResolvedRound != 0 {
			continue
		}
		out = append(out, c)
	}
	return out
}

// AllForPlayer returns crimes naming this userId as the identified
// perpetrator, across all factions. Walks the cache; does not
// load from disk for factions that haven't been touched. (Admin
// command may want a separate disk-walking helper later if it
// matters.)
func AllForPlayer(userId int, includeResolved bool) []*Crime {
	crimeCacheMu.RLock()
	defer crimeCacheMu.RUnlock()
	out := make([]*Crime, 0)
	for _, fc := range crimeCache {
		for _, c := range fc.Crimes {
			if c.Perpetrator.Type != PerpPlayer || c.Perpetrator.Id != userId {
				continue
			}
			if !includeResolved && c.ResolvedRound != 0 {
				continue
			}
			out = append(out, c)
		}
	}
	return out
}

// ResolveForPlayer resolves every unresolved crime committed by userId across
// all cached factions (#1082, used when a character is permanently deleted so
// crimes cannot carry over if the userId is reused). Returns the count resolved.
func ResolveForPlayer(userId int, resolvedBy string) int {
	if userId <= 0 {
		return 0
	}
	type target struct {
		factionId string
		crimeId   int
	}
	var targets []target
	crimeCacheMu.RLock()
	for factionId, fc := range crimeCache {
		for _, c := range fc.Crimes {
			if c.Perpetrator.Type == PerpPlayer && c.Perpetrator.Id == userId && c.ResolvedRound == 0 {
				targets = append(targets, target{factionId: factionId, crimeId: c.Id})
			}
		}
	}
	crimeCacheMu.RUnlock()
	for _, tgt := range targets {
		Resolve(tgt.factionId, tgt.crimeId, resolvedBy)
	}
	return len(targets)
}

// Witnesses splits a room's witnesses to a crime by what they could
// actually see, because a flat list forced one answer to two different
// questions: "did anybody notice?" and "can anybody name the
// perpetrator?" Those questions have different answers whenever sight is
// anything less than perfect, which unlit rooms and imperfect vision make
// common.
//
// Witnesses carries two plain fields and NO helper methods, on purpose:
// every production consumer reads Identifying, ShapesOnly is read in
// exactly one place, and shipping unused exported methods would be dead
// API on day one.
type Witnesses struct {
	// Identifying witnesses saw the room clearly and can name the perp.
	Identifying []int
	// ShapesOnly witnesses made out movement but no faces. They record that
	// a crime happened; they never attribute it.
	ShapesOnly []int
}

// WitnessesInRoom returns the mob instance IDs in the given room whose
// mob template's Groups overlap any of factionIds, split by what each
// mob could see. Pass excludeInstanceId = victim's instance for murder
// (victim is dead, not a self-witness); pass 0 for assault and theft
// (victim is alive and a self-witness).
//
// Sight is checked with the composed predicates messaging.CanSeeClearly
// and messaging.CanSeeShapes, never the raw messaging.ParticipantSight.
// ParticipantSight is optics only and deliberately excludes sleep; the
// composed pair folds in attention (awake()) the way ParticipantSight's
// own docstring says a non-party observer should be checked. A crime
// witness is exactly that kind of observer, so routing through the
// composed pair is what gets the sleep gate for free, with no separate
// check written here. Order matters: CanSeeShapes is also true for full
// sight, so CanSeeClearly must be tested first or every identifying
// witness would be misclassified as shapes-only.
func WitnessesInRoom(factionIds []string, room *rooms.Room, excludeInstanceId int) Witnesses {
	if room == nil || len(factionIds) == 0 {
		return Witnesses{}
	}
	wantSet := make(map[string]struct{}, len(factionIds))
	for _, fid := range factionIds {
		wantSet[fid] = struct{}{}
	}

	var out Witnesses
	for _, instId := range room.GetMobs() {
		if instId == excludeInstanceId {
			continue
		}
		mob := mobs.GetInstance(instId)
		if mob == nil {
			continue
		}
		// FactionsForMob would re-walk the registry; we just need
		// "does mob.Groups overlap factionIds" — cheap to do inline.
		for _, g := range mob.Groups {
			if _, hit := wantSet[g]; hit {
				if factions.GetDefinition(g) != nil {
					switch {
					case messaging.CanSeeClearly(&mob.Character, room):
						out.Identifying = append(out.Identifying, instId)
					case messaging.CanSeeShapes(&mob.Character, room):
						out.ShapesOnly = append(out.ShapesOnly, instId)
					}
					break
				}
			}
		}
	}
	return out
}

// IdentifiedPerp returns PerpPlayer if any witness could identify the
// perpetrator, otherwise PerpUnknown. A shapes-only room, one where a
// crime was noticed but nobody saw a face, records PerpUnknown just the
// same as an empty room.
func IdentifiedPerp(userId int, w Witnesses) Perpetrator {
	if len(w.Identifying) == 0 {
		return Perpetrator{Type: PerpUnknown}
	}
	return Perpetrator{Type: PerpPlayer, Id: userId}
}

// FindRecentAssault returns the most recent unresolved assault
// crime committed by `userId` against `factionId`, on the victim mob
// template + instance given, within `lookbackRounds`. Used by the
// combat-death hookup to upgrade in place when a fight escalates from
// assault to murder.
//
// The victim is matched the same way FindRecentUnknownAssault matches it,
// so a player who assaulted guard X and then kills guard Y never turns X's
// assault row into Y's murder: Y's death finds no row of its own and
// records a fresh murder, and X's row stays an assault.
//
// Returns nil if no match. Murder rows and resolved rows are
// ignored. Searches in reverse order so the most recent matching
// assault wins.
func FindRecentAssault(factionId string, userId int, victimMobId int, victimInstanceId int, lookbackRounds uint64) *Crime {
	fc := loadOrLazyInit(factionId)
	now := currentRound()
	if now < lookbackRounds {
		// avoid uint underflow
		lookbackRounds = now
	}
	cutoff := now - lookbackRounds

	crimeCacheMu.RLock()
	defer crimeCacheMu.RUnlock()
	for _, c := range slices.Backward(fc.Crimes) {
		if c.Kind != KindAssault {
			continue
		}
		if c.ResolvedRound != 0 {
			continue
		}
		if c.Perpetrator.Type != PerpPlayer || c.Perpetrator.Id != userId {
			continue
		}
		if c.VictimMobId != victimMobId || c.VictimInstanceId != victimInstanceId {
			continue
		}
		if c.Round < cutoff {
			break // log is append-order, anything older is older
		}
		return c
	}
	return nil
}

// FindRecentUnknownAssault returns the most recent unresolved assault
// against factionId whose perpetrator was recorded as unknown and whose
// victim is the given mob template + instance, within lookbackRounds.
//
// An unknown-perpetrator row stores no player id (that is what keeps the
// identity out of the log), so FindRecentAssault can never match it and the
// kill used to write a second, separate murder row (#431). This matches on
// the victim instead. It cannot attach a kill to an assault on a different
// mob: the instance id names one living mob, and the template id plus the
// short window cover an instance id reused after a restart. It can match an
// unknown assault on the same victim by a different player, but such a row
// carries no identity and charged nobody rep, so upgrading it in place
// records the same fact (an unknown hand assaulted, then killed, this mob)
// and the row count still matches the number of killers.
//
// The room is deliberately not matched: a victim that flees after the first
// blow dies somewhere else, and UpgradeAssaultToMurder refreshes the room.
func FindRecentUnknownAssault(factionId string, victimMobId int, victimInstanceId int, lookbackRounds uint64) *Crime {
	fc := loadOrLazyInit(factionId)
	now := currentRound()
	if now < lookbackRounds {
		lookbackRounds = now
	}
	cutoff := now - lookbackRounds

	crimeCacheMu.RLock()
	defer crimeCacheMu.RUnlock()
	for _, c := range slices.Backward(fc.Crimes) {
		if c.Round < cutoff {
			break // log is append-order, anything older is older
		}
		if c.Kind != KindAssault || c.ResolvedRound != 0 {
			continue
		}
		if c.Perpetrator.Type != PerpUnknown {
			continue
		}
		if c.VictimMobId != victimMobId || c.VictimInstanceId != victimInstanceId {
			continue
		}
		return c
	}
	return nil
}

// UpgradeAssaultToMurder mutates an existing assault crime row to
// kind=murder, refreshing room + round to the death event. Idempotent
// — a no-op if the crime is already not an assault. Persists
// synchronously.
//
// preserveExistingPerp controls perpetrator handling:
//   - false: overwrite the perp field with the supplied perp value.
//   - true:  keep the perpetrator that was recorded at assault time
//     (used when the assault was externally witnessed but the kill
//     itself had no witnesses — the identity persists but no new
//     witness confirmed the killing blow).
//
// Used by MobDeath_FactionRep when a fight that opened with an
// assault record ends in death; preferred over inserting a second
// row so each fight produces ONE crime per faction.
func UpgradeAssaultToMurder(
	factionId string,
	crimeId int,
	perp Perpetrator,
	instanceId int,
	roomId int,
	zone string,
	preserveExistingPerp bool,
) {
	fc := loadOrLazyInit(factionId)
	now := currentRound()

	crimeCacheMu.Lock()
	mutated := false
	for _, c := range fc.Crimes {
		if c.Id != crimeId {
			continue
		}
		if c.Kind != KindAssault {
			break // already murder or something else; no-op
		}
		c.Kind = KindMurder
		if !preserveExistingPerp {
			c.Perpetrator = perp
		}
		c.RoomId = roomId
		c.Round = now
		c.VictimInstanceId = instanceId
		c.Zone = zone
		mutated = true
		break
	}
	crimeCacheMu.Unlock()

	if mutated {
		if err := saveCrimesToDisk(factionId); err != nil {
			mudlog.Warn("crimes.UpgradeAssaultToMurder: saveCrimesToDisk", "factionId", factionId, "crimeId", crimeId, "error", err)
		}
	}
}

// PruneStale resolves all unresolved crimes older than
// Balance.CrimeStaleAfterRounds with reason "stale". Returns the
// number of rows resolved. Persists once per call (not once per
// row) by mutating in-cache then calling saveCrimesToDisk after
// the loop.
//
// Safety net for indefinite-storage growth — primary expiry is
// consumer-driven (town justice fines, redemption quests).
func PruneStale(factionId string) int {
	fc := loadOrLazyInit(factionId)
	now := currentRound()
	threshold := currentStaleAfter()
	if threshold == 0 || now < threshold {
		return 0
	}
	cutoff := now - threshold

	crimeCacheMu.Lock()
	count := 0
	for _, c := range fc.Crimes {
		if c.ResolvedRound != 0 {
			continue
		}
		if c.Round >= cutoff {
			continue
		}
		c.ResolvedRound = now
		c.ResolvedBy = "stale"
		count++
	}
	crimeCacheMu.Unlock()

	if count > 0 {
		if err := saveCrimesToDisk(factionId); err != nil {
			mudlog.Warn("crimes.PruneStale: saveCrimesToDisk", "factionId", factionId, "error", err)
		}
	}
	return count
}
