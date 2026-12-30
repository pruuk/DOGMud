package usercommands

import (
	"slices"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// The touch deck's Items button (#779, spec 3b sections 3.1 to 3.3, plan
// 3b-2c): the cell spec 3 kept blank as Target. A tap opens one list of
// everything worn and carried: the worn items, one each, then the carried
// stacks, a stack in several places one button where its first copies are
// (heldPiles; owner 2026-12-21, "One button"). An item opens its actions,
// each sending the typed command as it is, even when it has only one
// (owner 2026-12-21, "Always open"). An item shows each action whose command
// reaches a place one of its copies sits in (heldActions). When the player
// wears and carries nothing, the face shows "Inv" and runs "inventory" via
// the zero-allocation holdsHeldItem check (owner 2026-12-21, guard 9).

// init registers Items' provider.
func init() { buttons.Register(heldProvider{}) }

// heldProvider fills the Items role.
type heldProvider struct{}

// Slot is the Items role.
func (heldProvider) Slot() string { return buttons.RoleItems }

// Kind is empty: Items is a role.
func (heldProvider) Kind() string { return `` }

// Face opens Items' level in every state the layout shows the cell (free,
// asleep, in a fight) when the player wears or carries at least one listable
// item (holdsHeldItem, zero allocations). When empty-handed, Face reads "Inv"
// (Opens: false) and Line runs "inventory" (owner ruling 2026-12-21).
func (heldProvider) Face(ctx *buttons.Context) (buttons.Face, bool) {
	if ctx != nil && ctx.User != nil && !holdsHeldItem(ctx.User.Character) {
		return buttons.Face{Label: `Inv`, Aria: `Inventory`, Opens: false}, true
	}
	return buttons.Face{Label: `Items`, Aria: `Your items`, Opens: true}, true
}

// Line runs "inventory" when empty-handed; otherwise Items opens its level.
func (heldProvider) Line(ctx *buttons.Context, long bool) (string, bool) {
	if !long && ctx != nil && ctx.User != nil && !holdsHeldItem(ctx.User.Character) {
		return `inventory`, true
	}
	return ``, false
}

// Level is Items' list (empty path) or one item's actions (its step,
// heldPile.step). A list button is pileItem's: the item's label, its
// spoken label adding the count and the place ("Healing Salve, 3 of them,
// the first in your bandolier"; "Storm Bracer, worn"); worn twins take
// " #N" from the level (B5). No list button is a Group, so an item with one
// action still opens it (owner 2026-12-21, "Always open").
func (heldProvider) Level(ctx *buttons.Context, d buttons.Descriptor) (buttons.LevelFace, bool) {
	if d.Long || ctx == nil || ctx.User == nil || ctx.Room == nil {
		return buttons.LevelFace{}, false
	}
	s := interactScanOf(ctx)
	switch len(d.Path) {
	case 0:
		lf := buttons.LevelFace{}
		// #1088 follow-up: offer Equip all at the top of Items out of combat
		// whenever the backpack holds at least one equippable item.
		if !ctx.User.Character.IsInCombat() && hasEquippableInBackpack(ctx.User.Character) {
			lf.Items = append(lf.Items, buttons.Item{
				Key:   `equip-all`,
				Label: `Equip all`,
				Aria:  `Equip everything you can from your backpack`,
				Line:  `equip all`,
				Holds: holdsBackpackEquippable,
			})
		}
		// Every item offers at least Look at, in every state.
		for _, h := range heldPiles(s) {
			it := s.pileItem(h.carriedPile, func(label string) string { return label })
			it.Opens, it.Sub = true, h.step()
			it.Holds = heldIn(heldListed(h), h.ref())
			lf.Items = append(lf.Items, it)
		}
		return lf, len(lf.Items) > 0
	case 1:
		if h, ok := heldAt(heldPiles(s), d.Path[0]); ok {
			its := heldActionItems(s, h)
			return buttons.LevelFace{Stay: true, Step: h.step(), Items: its}, len(its) > 0
		}
	}
	return buttons.LevelFace{}, false
}

// heldListed is the places h's list button is bound to: the worn slots for
// a worn item, else every carried place (a copy moved from one to another
// is still the same button).
func heldListed(h heldPile) []itemPlace {
	if h.worn() {
		return itemReach[tkWorn]
	}
	return itemReach[tkHeld]
}

// heldAction is one action an Items item may offer (spec 3b section 3.2's
// actions by place), in the order a level lists them. reach is the
// itemReach rows naming where its command looks; it shows when one of h's
// copies sits there and takes, when set, says the command takes the item.
// An action whose command states its places itself (Throw's
// actions.CarriedThrowables, Salvage's salvageableSourceFor) has no reach and
// says it in takes. verb is the command its line runs, read by fightAllows
// and the one-home guard; label is its button text; line its typed line
// when it is more than "<verb> <ref>".
//
// The press check is the command's own finder (owner 2026-12-21): heldIn
// over the places it looks (its reach, or at when its line names one), or
// the command's own check by the pile's key (byKey) or ref (byRef). Each is
// a named builder, called through the field, so the golden record and the
// stale guard name it (holdsName).
type heldAction struct {
	key   string
	reach []targetKind
	verb  func(h heldPile) string
	takes func(s *interactScan, h heldPile) bool
	label func(h heldPile) string
	line  func(h heldPile) string
	at    func(h heldPile) []itemPlace
	byKey func(key string) func(*buttons.Context) bool
	byRef func(ref string) func(*buttons.Context) bool
	// letGo is an action that lets the item go: left off quest gear, which
	// fades when it leaves you (owner 2026-12-19, option A).
	letGo bool
	// awake is an action hidden asleep: Throw (whose lit state would tell a
	// sleeper whether anyone is here, spec 3b decisions) and Store (whose
	// presence would reveal room.IsStorage, owner ruling R22).
	awake bool
}

// fixed is a verb or label that does not depend on the item.
func fixed(word string) func(heldPile) string { return func(heldPile) string { return word } }

// reachOf is the places a's command looks, its reach rows together.
func (a heldAction) reachOf() []itemPlace {
	var out []itemPlace
	for _, k := range a.reach {
		out = append(out, itemReach[k]...)
	}
	return out
}

// takeOutFrom is the place Take out names for h: the first, in itemReach's
// order, of get's take-out places that holds a copy. With copies in the
// bandolier and the bag, the bandolier.
func takeOutFrom(h heldPile) (itemPlace, bool) {
	i := slices.IndexFunc(h.in, func(p itemPlace) bool {
		return slices.ContainsFunc(itemReach[tkTakeOut], func(q itemPlace) bool { return q.name == p.name })
	})
	if i < 0 {
		return itemPlace{}, false
	}
	return h.in[i], true
}

// heldActions are the actions in the order a level lists them, spec 3b
// section 3.2's order: Remove, Wear or Wield, Use, Read, Quaff or Eat or
// Drink, Throw, Salvage, Look at, Take out, Drop, Stash, then Store.
var heldActions = []heldAction{
	{key: `remove`, reach: []targetKind{tkWorn}, verb: fixed(`remove`), label: fixed(`Remove`)},
	{key: `equip`, reach: []targetKind{tkCarried}, verb: fixed(`equip`), label: func(h heldPile) string {
		if equipWears(h.st.Item.GetSpec()) {
			return `Wear`
		}
		return `Wield`
	}, takes: func(_ *interactScan, h heldPile) bool { return h.st.Item.GetSpec().IsEquippable() }},
	{key: `use`, reach: []targetKind{tkCarried}, verb: fixed(`use`), label: fixed(`Use`),
		takes: func(_ *interactScan, h heldPile) bool { return h.st.Item.GetSpec().IsUsable() }},
	// Read shows on the Readable type only, with text read would show
	// (readText); any other item with a description reads it too, typed,
	// as Look at shows.
	{key: `read`, reach: []targetKind{tkCarried}, verb: fixed(`read`), label: fixed(`Read`),
		takes: func(_ *interactScan, h heldPile) bool {
			return h.st.Item.GetSpec().Type == items.Readable && readText(h.st.Item) != ``
		}},
	{key: `quaff`, reach: []targetKind{tkPotion}, verb: fixed(`quaff`), label: fixed(`Quaff`),
		takes: func(s *interactScan, h heldPile) bool { return recoverTakes(s.user.Character, h.st.Item, tkPotion, 0) },
		byKey: quaffsPile},
	{key: `eat`, reach: []targetKind{tkFood}, verb: func(h heldPile) string { return actions.EatWord(h.st.Item) },
		label: func(h heldPile) string { return messaging.CapitalizeStart(actions.EatWord(h.st.Item)) },
		takes: func(s *interactScan, h heldPile) bool {
			return recoverTakes(s.user.Character, h.st.Item, tkFood, util.GetRoundCount())
		},
		byKey: eatsPile},
	{key: `throw`, verb: fixed(`throw`), label: fixed(`Throw`), awake: true,
		takes: func(s *interactScan, h heldPile) bool { return s.throwsHeld(h) },
		byRef: throwsPile},
	{key: `salvage`, verb: fixed(`salvage`), label: fixed(`Salvage`), letGo: true,
		takes: func(_ *interactScan, h heldPile) bool {
			return slices.ContainsFunc(h.in, func(p itemPlace) bool { return salvageableSourceFor(p.source, h.st.Item) }) && salvageYields(h.st.Item)
		},
		byRef: salvagesPile},
	// Every listed item has Look at (owner 2026-12-21, "Add it"): bound to
	// heldListed (worn slots for a worn item, carried places for a carried
	// stack) so worn and carried stale-press checks stay isolated (B31).
	{key: `look`, reach: []targetKind{tkWorn, tkHeld}, verb: fixed(`look`), label: fixed(`Look at`), at: heldListed},
	// Take out names one place, the first holding a copy (takeOutFrom), and
	// is bound to that place.
	{key: `get`, reach: []targetKind{tkTakeOut}, verb: fixed(`get`), label: fixed(`Take out`),
		line: func(h heldPile) string {
			from, _ := takeOutFrom(h)
			return `get ` + h.ref() + ` from ` + from.from
		},
		at: func(h heldPile) []itemPlace {
			from, _ := takeOutFrom(h)
			return []itemPlace{from}
		}},
	{key: `drop`, reach: []targetKind{tkCarried}, verb: fixed(`drop`), label: fixed(`Drop`), letGo: true},
	{key: `stash`, reach: []targetKind{tkCarried}, verb: fixed(`stash`), label: fixed(`Stash`), letGo: true},
	// Store (owner 2026-12-21: "When you are in a bank, stowing the item is
	// an option we should have"): in a storage room (awake only, per R22), on
	// what storage add stores, where it looks (tkStorable: the pack and the
	// component bag; storageTakes leaves out quest gear and a hot stolen
	// bauble). The line is Interact > Storage > Put in's, one a tap.
	{key: `store`, reach: []targetKind{tkStorable}, verb: fixed(`storage`), label: fixed(`Store`), awake: true,
		line: func(h heldPile) string { return `storage add ` + h.ref() },
		takes: func(s *interactScan, h heldPile) bool {
			return s.room.IsStorage && storageTakes(h.st.Item, s.room.Zone, storageNow())
		},
		byKey: storesPile},
}

// shows reports whether a works for h: one of h's copies sits where a's
// command looks, and the command takes the item.
func (a heldAction) shows(s *interactScan, h heldPile) bool {
	if a.reach != nil && !h.sitsIn(a.reachOf()) {
		return false
	}
	return a.takes == nil || a.takes(s, h)
}

// heldActionItems is h's level: each action that works for h, none a
// fight refuses (fightAllows, as More's entries), no Throw or Store asleep,
// and nothing that lets quest gear go. Each line names h (heldPile.ref);
// each press is bound to the action's own finder still finding a copy it
// reaches (heldAction's press check).
func heldActionItems(s *interactScan, h heldPile) []buttons.Item {
	asleep := s.ctx.State == buttons.StateAsleep
	quest := h.st.Item.IsQuestGiven()
	name := s.pileLabel(h.carriedPile)
	var out []buttons.Item
	for _, a := range heldActions {
		verb := a.verb(h)
		if (a.letGo && quest) || (a.awake && asleep) || (s.combat && !fightAllows(verb)) || !a.shows(s, h) {
			continue
		}
		label := a.label(h)
		line := verb + ` ` + h.ref()
		if a.line != nil {
			line = a.line(h)
		}
		var holds func(*buttons.Context) bool
		switch {
		case a.byKey != nil:
			holds = a.byKey(h.carriedPile.key)
		case a.byRef != nil:
			holds = a.byRef(h.ref())
		case a.at != nil:
			holds = heldIn(a.at(h), h.ref())
		default:
			holds = heldIn(a.reachOf(), h.ref())
		}
		it := buttons.Item{Key: a.key, Label: label, Aria: label + ` ` + name, Line: line, Holds: holds}
		if a.key == `throw` {
			it.Dim = !s.throwLit()
		}
		out = append(out, it)
	}
	return out
}
