package usercommands

import (
	"slices"
	"strconv"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/items"
)

// itemFace is the deck face of a stack: what the inventory panel's icon
// reads (Char.Inventory's name, type, subtype), its count and its marks
// (spec 3b section 1.1a). The one place a deck item face is built.
func itemFace(viewerId int, st items.Stack) *buttons.ItemFace {
	spec := st.Item.GetSpec()
	return &buttons.ItemFace{Name: st.Item.NameFor(viewerId), Type: string(spec.Type),
		Subtype: string(spec.Subtype), Count: st.Count, Mark: st.Mark()}
}

// carriedPile is one stack of a rule's items as a level lists it (spec 3b
// section 1.1: one button per stack): the stack, its stable key and its
// first copy's candidate, which targetLabel names and whose place and press
// check the pile's button takes. A carried pile's key is items.Stack.Key
// (the key Char.Inventory's tile carries too); a storage slot is already
// one pile, keyed by its stored item's UUID (tkStored).
type carriedPile struct {
	st    items.Stack
	key   string
	first candidate
	split bool // copies in more than one place; first is the one a line takes
}

// ref is the pile ref the pile's lines name (items.PileRef): a copy of
// the pile is chosen when the line runs, so two quick taps act on two
// copies, as typing the line twice would (owner ruling 2026-12-10). A
// storage slot's lines name its handle (first.ref) instead.
func (p carriedPile) ref() string {
	return items.PileRef(p.key)
}

// place is where the pile is held, as its aria names it: its first copy's
// (a pile of the pack and the bag together is named by the pack, where the
// line looks first).
func (p carriedPile) place() string {
	if p.first.place == `` {
		return placePack
	}
	return p.first.place
}

// holds is the pile's press check (B31): Put in's storesPile, Take out's
// inStorage on the slot's handle, Eat or drink's eatsPile, Quaff's
// quaffsPile, Sell's and Appraise's dealsPile, else carriesPile (a copy is
// still in the pack).
func (p carriedPile) holds() func(*buttons.Context) bool {
	switch p.first.check {
	case holdsStorable:
		return storesPile(p.key)
	case holdsStored:
		return inStorage(p.first.ref)
	case holdsFood:
		return eatsPile(p.key)
	case holdsPotion:
		return quaffsPile(p.key)
	case holdsDealable:
		return dealsPile(p.key)
	}
	return carriesPile(p.key)
}

// pilesOf is r's candidates as the piles a level lists: stacked by
// items.Stacks with the player's spoiled test, the one stacking rule
// inventory and the panel use, or for storage's slots (tkStored) one pile a
// slot with the slot's count. Only a level's items call it (Sell and Appraise
// on ruleDealable; Offer, Give, Plant on ruleBackpack; Put in, Take out;
// Items' carried list on ruleHeld, heldPiles): the top build counts its
// rules through the iterator and stacks nothing (the cost rule). A stack's
// Members index s.selectFor(r).list.
func pilesOf(s *interactScan, r *targetRule) []carriedPile {
	cands := s.selectFor(r).list
	var out []carriedPile
	if r.kind == tkStored {
		for _, c := range cands {
			out = append(out, carriedPile{st: items.Stack{Item: *c.item, Count: c.count, Members: []int{c.idx}}, key: c.key, first: c})
		}
		return out
	}
	list := make([]items.Item, len(cands))
	for i, c := range cands {
		list[i] = *c.item
	}
	for _, st := range items.Stacks(list, s.user.Character.SpoiledNow()) {
		p := carriedPile{st: st, key: st.Key(), first: cands[st.Members[0]]}
		p.split = slices.ContainsFunc(st.Members, func(i int) bool { return cands[i].place != p.first.place })
		out = append(out, p)
	}
	return out
}

// pileLabel is p's button text: the first copy's name (targetLabel) with
// inventory's marks in brackets (markedListName), so split stacks read as
// inventory reads them: "Firebomb (quest gear)", "Healing Salve (turned)"
// (owner ruling 2026-12-09).
func (s *interactScan) pileLabel(p carriedPile) string {
	name := s.targetLabel(p.first)
	label, _ := markedListName(p.st.Marks(), name, name, name, name)
	return label
}

// pileItem is the button for p with no line yet: its key, its label
// (pileLabel), its face, an aria of action with the count and the place
// ("Sell Trail Ration, 3 of them, in your pack"; "3 of them, the first in
// your pack" when they are not all there), and its press check
// (carriedPile.holds).
func (s *interactScan) pileItem(p carriedPile, action func(label string) string) buttons.Item {
	label := s.pileLabel(p)
	aria := action(label) + `, ` + p.place()
	if p.st.Count > 1 {
		where := p.place()
		if p.split {
			where = `the first ` + where
		}
		aria = action(label) + `, ` + strconv.Itoa(p.st.Count) + ` of them, ` + where
	}
	return buttons.Item{Key: p.key, Label: label, Aria: aria, Holds: p.holds(), Item: itemFace(s.user.UserId, p.st)}
}
