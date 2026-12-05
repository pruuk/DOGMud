package buttons

// LastCast is the cast a player last started (owner 2026-12-05 E3: every
// cast you start, even one that breaks): the spell and the target ref the
// cast command was given ("" for an area or self spell, else "#<mobInstanceId>",
// "@<userId>" or "corpse!<serial>").
type LastCast struct {
	SpellId string
	Target  string
}

// LastCastOf is userId's last started cast, a copy, and whether there is one.
func LastCastOf(userId int) (LastCast, bool) {
	mu.Lock()
	defer mu.Unlock()
	h := heldBy[userId]
	if h == nil || h.lastCast == nil {
		return LastCast{}, false
	}
	return *h.lastCast, true
}

// SetLastCast stores a copy of c as userId's last started cast.
func SetLastCast(userId int, c LastCast) {
	mu.Lock()
	defer mu.Unlock()
	heldFor(userId).lastCast = &c
}

// LastCraftOf is the recipe userId last started at station ("" for a
// Walking Chrysalis with no station), and whether there is one.
func LastCraftOf(userId int, station string) (string, bool) {
	mu.Lock()
	defer mu.Unlock()
	h := heldBy[userId]
	if h == nil {
		return "", false
	}
	id, ok := h.lastCraft[station]
	return id, ok
}

// SetLastCraft records recipeId as the recipe userId last started at station
// (decision M7: never an enchant, the caller filters those).
func SetLastCraft(userId int, station, recipeId string) {
	mu.Lock()
	defer mu.Unlock()
	h := heldFor(userId)
	if h.lastCraft == nil {
		h.lastCraft = map[string]string{}
	}
	h.lastCraft[station] = recipeId
}
