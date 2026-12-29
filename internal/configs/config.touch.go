package configs

import (
	"slices"
	"strings"
)

// Touch holds the web client's touch command bar settings (plan 3c; spec
// docs/superpowers/specs/completed/2026-11-27-touch-command-bar-design.md, D35).
// Telnet, Mudlet and the desktop never read them. This plan ships one key;
// the other D35 keys arrive with the plans that read them.
type Touch struct {
	// CombatMoveOrder is the order a fight fills the deck's four special-move
	// cells in: the first four the character can do (actions.MoveAvailable),
	// settled when the fight starts. Every name must be a player special move
	// (actions.PlayerMoves) other than throw, none a Rhetoric verb, and none
	// listed twice; a guard in internal/guards (plan 3c Task 10) checks the
	// shipped list, because this package cannot import internal/actions.
	CombatMoveOrder ConfigSliceString `yaml:"CombatMoveOrder"`
	// TriggerWindowRounds is how many server rounds a queued trigger waits at
	// the head of the web client's action queue before expiring (plan 3g-1,
	// spec D39; default 20). Non-expiring blocks (menu open, asleep, queue
	// full) pause this counter.
	TriggerWindowRounds ConfigInt `yaml:"TriggerWindowRounds"`
	// RenewOfferRounds is how many server rounds a dropped buff remains
	// offered on the touch deck as a renew shortcut before expiring (plan
	// 3g-2, spec D6/D35; default 15).
	RenewOfferRounds ConfigInt `yaml:"RenewOfferRounds"`
}

// defaultTriggerWindowRounds is the shipped staleness window for queued
// triggers (spec D39).
const defaultTriggerWindowRounds = 20

// DefaultRenewOfferRounds is the shipped lifetime for dropped-buff renew
// offers on the touch deck (spec D6/D35).
const DefaultRenewOfferRounds = 15

// defaultCombatMoveOrder is the shipped order (config.yaml
// Touch.CombatMoveOrder, plan 3c K6): Fire first for a bow, then the
// mockup's Bash, Trip, Kick and Grapple, then the beasts' moves, then the
// two mutations. config.touch_test.go pins it equal to the shipped list.
var defaultCombatMoveOrder = []string{
	`fire`, `bash`, `trip`, `kick`, `grapple`, `pounce`, `maul`, `rake`,
	`gore`, `throttle`, `drain`, `venom-coat`, `cocoon`,
}

// Validate trims and lowercases each name, drops blanks and repeats, and
// restores the default when nothing is left (an absent key, or an operator
// list of blanks). It does not check the names against the move table; the
// guard in internal/guards does.
func (t *Touch) Validate() {
	clean := make(ConfigSliceString, 0, len(t.CombatMoveOrder))
	seen := make(map[string]bool, len(t.CombatMoveOrder))
	for _, name := range t.CombatMoveOrder {
		name = strings.ToLower(strings.TrimSpace(name))
		if name == `` || seen[name] {
			continue
		}
		seen[name] = true
		clean = append(clean, name)
	}
	if len(clean) == 0 {
		clean = append(ConfigSliceString(nil), defaultCombatMoveOrder...)
	}
	t.CombatMoveOrder = clean
	if t.TriggerWindowRounds <= 0 {
		t.TriggerWindowRounds = defaultTriggerWindowRounds
	}
	if t.RenewOfferRounds <= 0 {
		t.RenewOfferRounds = DefaultRenewOfferRounds
	}
}

// GetTouchConfig returns the Touch section with its own copy of the list, so
// a caller that edits what it was given never edits the live config.
func GetTouchConfig() Touch {
	ensureConfigValidated()

	configDataLock.RLock()
	defer configDataLock.RUnlock()
	t := configData.Touch
	t.CombatMoveOrder = slices.Clone(t.CombatMoveOrder)
	return t
}
