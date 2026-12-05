package buttons

import "slices"

// Fight is what one player's deck settled for the fight under way (plan 3c
// K6, K9, K19): the four special moves, chosen the first time the deck was
// built in the fight and kept until it ends, and what each contextual slot
// shows. It lives in the player's held record under mu, so Forget drops it,
// and BuildTop ends it at the first build out of a fight (no event marks a
// fight's end for the deck, S12, and the deck builds every round).
//
// FightOf and SetFight are a read and a write, never one update under the
// lock: a caller reads the record, changes it and stores it back. That is
// safe because every deck build and press runs on the main loop (gmcp
// queues Char.Button.Press and Char.Button.Open to MainWorker, and the
// watcher builds on NewRound). A caller off the main loop needs an update
// function under mu instead.
type Fight struct {
	// Moves are the settled moves' verbs, in cell order (CellMove1 on).
	Moves []string
	// Context is what each contextual slot shows, in cell order
	// (CellContext1 on), "" for an empty slot.
	Context []string
	// Swapped records that a higher-ranked candidate has taken CellContext2
	// once this fight (P27).
	Swapped bool
}

// clone is f with its own slices.
func (f Fight) clone() Fight {
	return Fight{Moves: slices.Clone(f.Moves), Context: slices.Clone(f.Context), Swapped: f.Swapped}
}

// FightOf is userId's fight record, a copy, and whether there is one.
func FightOf(userId int) (Fight, bool) {
	mu.Lock()
	defer mu.Unlock()
	h := heldBy[userId]
	if h == nil || h.fight == nil {
		return Fight{}, false
	}
	return h.fight.clone(), true
}

// SetFight stores a copy of f as userId's fight record.
func SetFight(userId int, f Fight) {
	mu.Lock()
	defer mu.Unlock()
	c := f.clone()
	heldFor(userId).fight = &c
}

// EndFight drops userId's fight record. It makes no held record for a
// player who has none, and allocates nothing (guard 9: BuildTop calls it
// for every player out of a fight, every round).
func EndFight(userId int) {
	mu.Lock()
	defer mu.Unlock()
	if h := heldBy[userId]; h != nil {
		h.fight = nil
	}
}
