package usercommands

import (
	"slices"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// PanelCollection identifies which Inventory panel tab / container an item
// belongs to, parsed once at the GMCP boundary (Stage 4b, BAR A-012).
type PanelCollection string

const (
	// PanelCollectionWorn identifies worn/equipped items.
	PanelCollectionWorn PanelCollection = `worn`
	// PanelCollectionBackpack identifies backpack items.
	PanelCollectionBackpack PanelCollection = `backpack`
	// PanelCollectionBandolier identifies potion bandolier items.
	PanelCollectionBandolier PanelCollection = `bandolier`
	// PanelCollectionComponents identifies component bag items.
	PanelCollectionComponents PanelCollection = `components`
)

// ParsePanelCollection validates a wire collection name against the explicit
// 4-container allowlist.
func ParsePanelCollection(s string) (PanelCollection, bool) {
	switch PanelCollection(s) {
	case PanelCollectionWorn, PanelCollectionBackpack, PanelCollectionBandolier, PanelCollectionComponents:
		return PanelCollection(s), true
	default:
		return ``, false
	}
}

// PanelActionCategory is the semantic grouping of an inventory panel action,
// mapped to presentation groups at the modules/gmcp boundary (Stage 4b, BAR A-002).
type PanelActionCategory int

const (
	// PanelActionInspect groups inspection actions (Look, Identify, Appraise).
	PanelActionInspect PanelActionCategory = iota
	// PanelActionUse groups equip, consume, use, read, throw, and take-out actions.
	PanelActionUse
	// PanelActionRoom groups room-dependent actions (Sell, Salvage, Store).
	PanelActionRoom
	// PanelActionDispose groups disposal actions (Stash, Drop).
	PanelActionDispose
)

// PanelItemAction is one authoritative action for an item in the web client's
// Inventory & Equipment panel. Standard actions set Command; atomic server
// operations (such as worn Drop) set Op instead.
type PanelItemAction struct {
	Label    string
	Command  string
	Op       string
	Default  bool
	Category PanelActionCategory
}

// placeForCollection maps a PanelCollection to its corresponding itemPlace.
func placeForCollection(col PanelCollection) (itemPlace, bool) {
	switch col {
	case PanelCollectionWorn:
		return onBody, true
	case PanelCollectionBackpack:
		return inPack, true
	case PanelCollectionBandolier:
		return inBandolier, true
	case PanelCollectionComponents:
		return inBag, true
	default:
		return itemPlace{}, false
	}
}

// findItemInCollection looks up handle strictly within col's item slice.
func findItemInCollection(c *characters.Character, col PanelCollection, handle string) (items.Item, itemPlace, bool) {
	if c == nil || handle == `` {
		return items.Item{}, itemPlace{}, false
	}
	place, ok := placeForCollection(col)
	if !ok {
		return items.Item{}, itemPlace{}, false
	}
	for _, itm := range place.held(c) {
		if itm.IsValid() && !itm.UUID.IsNil() && itm.UUID.String() == handle {
			return itm, place, true
		}
	}
	return items.Item{}, itemPlace{}, false
}

// canDropWornItem is the single eligibility predicate shared by PanelItemActions
// and DropWornItem so worn Drop never removes an item that Drop would refuse or
// bypass disabled/prompt/quest/asleep/combat/curse gates (Stage 4b, CAR A-003).
func canDropWornItem(user *users.UserRecord, room *rooms.Room, itm items.Item) bool {
	if user == nil || user.Character == nil || room == nil || !itm.IsValid() || itm.UUID.IsNil() {
		return false
	}
	if user.Character.IsDisabled() || user.MenuOrPromptOpen() {
		return false
	}
	if buttons.StateOf(user) == buttons.StateAsleep || user.Character.IsInCombat() {
		return false
	}
	if itm.IsQuestGiven() {
		return false
	}
	if holds, _ := actions.CursedHolds(user.Character, itm); holds {
		return false
	}
	return slices.ContainsFunc(user.Character.GetAllWornItems(), func(w items.Item) bool {
		return w.IsValid() && w.UUID == itm.UUID
	})
}

// PanelItemActions returns the viewer-facing item name and ordered,
// container-scoped actions for handle in col, reusing touch_held.go's
// heldActions, lanternHood, and shopShown/dealer predicates directly.
func PanelItemActions(user *users.UserRecord, room *rooms.Room, col PanelCollection, handle string) (string, []PanelItemAction) {
	if user == nil || user.Character == nil || room == nil || handle == `` {
		return ``, nil
	}
	itm, place, ok := findItemInCollection(user.Character, col, handle)
	if !ok {
		return ``, nil
	}

	ctx := &buttons.Context{
		User:  user,
		Room:  room,
		State: buttons.StateOf(user),
	}
	s := interactScanOf(ctx)
	asleep := ctx.State == buttons.StateAsleep
	quest := itm.IsQuestGiven()
	ref := `@` + handle
	itemName := itm.NameFor(user.UserId)

	// Single-container heldPile so heldActions predicates evaluate strictly
	// against the requested collection.
	hp := heldPile{
		carriedPile: carriedPile{
			st:    items.Stack{Item: itm, Count: 1, Members: []int{0}},
			key:   handle,
			first: candidate{item: &itm, place: place.name},
		},
		in:  []itemPlace{place},
		ids: []string{handle},
	}

	var inspect, useActs, roomActs, dispose []PanelItemAction

	// 1. Inspect bucket: Look (always first, default), Identify (if known), Appraise (at open visible merchant mob).
	inspect = append(inspect, PanelItemAction{
		Label:    `Look`,
		Command:  `look ` + ref,
		Default:  true,
		Category: PanelActionInspect,
	})
	// Disabled (dead) or in an active prompt/dialogue menu: offer Look only (CAR A-003).
	if user.Character.IsDisabled() || user.MenuOrPromptOpen() {
		return itemName, inspect
	}
	if !asleep && !s.combat && user.Character.HasSpell(`identify`) {
		inspect = append(inspect, PanelItemAction{
			Label:    `Identify`,
			Command:  `cast identify ` + ref,
			Category: PanelActionInspect,
		})
	}
	if !quest && !asleep && !s.combat && s.shopShown() && !actions.ShopSightRefusal(user.Character, room) {
		if d, dealerOk := s.dealer(); dealerOk && d.mob != nil {
			inspect = append(inspect, PanelItemAction{
				Label:    `Appraise`,
				Command:  `appraise ` + ref,
				Category: PanelActionInspect,
			})
		}
	}

	// 2. Use bucket: Hood/Unhood on worn hooded lantern, then heldActions use verbs.
	if col == PanelCollectionWorn && !asleep && user.Character.Equipment.Light.IsValid() && user.Character.Equipment.Light.UUID == itm.UUID {
		if recs, refusal := lanternHood(user.Character); refusal == `` && len(recs) > 0 {
			verb, label := `hood`, `Hood`
			if recs[0].Hooded {
				verb, label = `unhood`, `Unhood`
			}
			if !s.combat || fightAllows(verb) {
				useActs = append(useActs, PanelItemAction{
					Label:    label,
					Command:  verb,
					Category: PanelActionUse,
				})
			}
		}
	}

	// Evaluate heldActions directly so container reach, combat, asleep, and
	// quest-gear rules stay unified with the touch deck.
	for _, a := range heldActions {
		if a.key == `look` {
			continue // already placed first in inspect
		}
		verb := a.verb(hp)
		if (a.letGo && quest) || (a.awake && asleep) || (s.combat && !fightAllows(verb)) || !a.shows(s, hp) {
			continue
		}
		var cmd string
		switch a.key {
		case `get`:
			from, hasFrom := takeOutFrom(hp)
			if !hasFrom {
				continue
			}
			cmd = `get ` + ref + ` from ` + from.from
		case `store`:
			cmd = `storage add ` + ref
		default:
			cmd = verb + ` ` + ref
		}
		act := PanelItemAction{
			Label:   a.label(hp),
			Command: cmd,
		}
		switch a.key {
		case `salvage`, `store`:
			act.Category = PanelActionRoom
			roomActs = append(roomActs, act)
		case `stash`, `drop`:
			act.Category = PanelActionDispose
			dispose = append(dispose, act)
		default:
			act.Category = PanelActionUse
			useActs = append(useActs, act)
		}
	}

	// 3. Room bucket: Sell on dealable containers (pack/bandolier/components) at an open visible merchant.
	if col != PanelCollectionWorn && !quest && !asleep && !s.combat && s.shopShown() {
		if _, dealerOk := s.dealer(); dealerOk {
			// Insert Sell at the start of roomActs (before Salvage/Store).
			roomActs = append([]PanelItemAction{{
				Label:    `Sell`,
				Command:  `sell ` + ref,
				Category: PanelActionRoom,
			}}, roomActs...)
		}
	}

	// 4. Dispose bucket: atomic worn Drop when canDropWornItem holds.
	if col == PanelCollectionWorn && canDropWornItem(user, room, itm) {
		dispose = append(dispose, PanelItemAction{
			Label:    `Drop`,
			Op:       `drop_worn`,
			Category: PanelActionDispose,
		})
	}

	total := len(inspect) + len(useActs) + len(roomActs) + len(dispose)
	out := make([]PanelItemAction, 0, total)
	out = append(out, inspect...)
	out = append(out, useActs...)
	out = append(out, roomActs...)
	out = append(out, dispose...)
	return itemName, out
}

// DropWornItem atomically removes a worn item and drops it on the room floor,
// enforcing canDropWornItem before Remove and verifying the item reached the
// backpack before invoking Drop (Stage 4b, BAR A-001/A-004).
func DropWornItem(user *users.UserRecord, room *rooms.Room, handle string) {
	if user == nil || user.Character == nil || room == nil || handle == `` {
		return
	}
	itm, _, ok := findItemInCollection(user.Character, PanelCollectionWorn, handle)
	if !ok || !canDropWornItem(user, room, itm) {
		return
	}
	ref := `@` + handle
	_, _ = Remove(ref, user, room, 0)
	if _, _, inBackpack := findItemInCollection(user.Character, PanelCollectionBackpack, handle); !inBackpack {
		return
	}
	_, _ = Drop(ref, user, room, 0)
}
