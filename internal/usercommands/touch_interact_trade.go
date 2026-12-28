package usercommands

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/crafting"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/mutations"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// Interact's trade and work rows (spec 7.1, D14, D36, P14, P16, P25): Shop,
// Bank, Storage, Craft, Forage.

// shopShown is Shop's rule (P16; plan 3a-2 decisions B11, B13): someone
// here deals, every dealer here is seen clearly (review C2: MerchantHere
// ignores light and perception, so a hidden merchant must not make Shop
// appear), the player can make out the goods, and the shop is not shut,
// where a keeper asleep in their own shop counts as open because the verb
// wakes them (shopOpenFor). It sends nothing, unlike
// actions.RefuseIfShopClosed.
func (s *interactScan) shopShown() bool {
	if !actions.MerchantHere(s.room, s.user.UserId) || actions.ShopSightRefusal(s.user.Character, s.room) {
		return false
	}
	if _, ok := s.dealer(); !ok {
		return false
	}
	return actions.ShopClosedForSleep(s.room) == nil || len(sleepingKeepers(s.room)) > 0
}

// merchant is the dealer typed shop verbs deal with: a mob ("#<id>") or a
// merchant player ("@<id>").
type merchant struct {
	ref, name string
	mob       *mobs.Mob
	user      *users.UserRecord
}

// merchantsHere lists the merchants in room other than the player selfUserId,
// in the order a typed buy tries them (actions.Buy: merchant players, then
// mobs, each in room order). The guards read it too, so the deck's rule and
// the guard's are one lookup.
func merchantsHere(room *rooms.Room, selfUserId int) []merchant {
	all := []merchant{}
	for _, id := range room.GetPlayers(rooms.FindMerchant) {
		if u := users.GetByUserId(id); u != nil && id != selfUserId {
			all = append(all, merchant{ref: fmt.Sprintf(`@%d`, id), user: u})
		}
	}
	for _, id := range room.GetMobs(rooms.FindMerchant) {
		if m := mobs.GetInstance(id); m != nil {
			all = append(all, merchant{ref: fmt.Sprintf(`#%d`, id), mob: m})
		}
	}
	return all
}

// dealer is the merchant a typed buy tries first (actions.Buy: merchant
// players, then mobs, each in room order; buy.go:366-367, 421, 441). ok is
// false when there is none, or when any merchant here is not seen clearly
// (Visible.Sees at SightFull), so the deck never shows a dealer the player
// cannot see. No room spawns two merchants (owner ruling R23, held by the
// content guard of Task 9), and no player can run a shop (nothing in
// production writes a player's Character.Shop), so this is the room's one
// merchant mob.
func (s *interactScan) dealer() (merchant, bool) {
	all := merchantsHere(s.room, s.user.UserId)
	if len(all) == 0 {
		return merchant{}, false
	}
	for _, m := range all {
		if !s.seen().Sees(m.ref, messaging.SightFull) {
			return merchant{}, false
		}
	}
	all[0].name = s.label(all[0].ref)
	return all[0], true
}

// shopItem opens the shop level.
func shopItem(s *interactScan) (buttons.Item, bool) {
	if !s.shopShown() {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: `Shop`, Opens: true, Sub: `shop`}, true
}

// shopLevel is List, Sell (top row, D36), Buy, Appraise and Offer; then the
// dealer's stock or the items to sell, appraise or offer. Every row acts on
// the room's merchant as typing does (owner ruling R23: one merchant a
// room), so no line names a merchant. Offer shows only with a merchant mob
// here, offer's own gate (offer.go:40). Sell, Appraise and Offer list one
// button per stack, each bound to its pile (carriedPile.holds, B31), and stay
// open after a press: Sell and Appraise what the merchant can be shown
// (ruleDealable: the pack, the bandolier, the component bag), Offer the pack; each Buy row is bound to the dealer
// (Ref, seen clearly).
func shopLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	d, ok := s.dealer()
	if !ok || !s.shopShown() {
		return buttons.LevelFace{}, false
	}
	offers := len(s.room.GetMobs(rooms.FindMerchant)) > 0
	if len(rest) == 0 {
		deals := s.countOf(ruleDealable.key()) > 0
		hasBuy := actions.HasBuyChoices(d.mob, d.user)
		listItem := buttons.Item{Key: `list`, Label: `List`, Aria: `List what is for sale`, Line: `list`}
		if hasBuy {
			listItem.Opens = true
			listItem.Sub = `buy`
		}
		lf := buttons.LevelFace{Items: []buttons.Item{listItem}}
		if deals {
			lf.Items = append(lf.Items, buttons.Item{Key: `sell`, Label: `Sell`, Opens: true, Sub: `sell`})
		}
		if hasBuy {
			lf.Items = append(lf.Items, buttons.Item{Key: `buy`, Label: `Buy`, Aria: `Buy from ` + d.name, Ref: d.ref,
				Need: messaging.SightFull, Opens: true, Sub: `buy`})
		}
		if deals {
			lf.Items = append(lf.Items, buttons.Item{Key: `appraise`, Label: `Appraise`, Opens: true, Sub: `appraise`})
		}
		if offers && s.countOf(ruleBackpack.key()) > 0 {
			lf.Items = append(lf.Items, buttons.Item{Key: `offer`, Label: `Offer`, Opens: true, Sub: `offer`})
		}
		return lf, true
	}
	if len(rest) == 2 && rest[0] == `buy` && strings.HasPrefix(rest[1], `qty:`) {
		// Per-item leaf-only quantity picker opened by long-pressing a
		// multi-stock item in Shop > Buy (MaxLongDepth = 4, #1097).
		itemKey := strings.TrimPrefix(rest[1], `qty:`)
		choices := actions.BuyChoices(&actions.UserActor{User: s.user, Room: s.room}, d.mob, d.user)
		var matched *actions.BuyChoice
		for i := range choices {
			if choices[i].Key == itemKey {
				matched = &choices[i]
				break
			}
		}
		if matched == nil || (matched.Stock >= 0 && matched.Stock <= 1) {
			return buttons.LevelFace{}, false
		}
		lf := buttons.LevelFace{Stay: true}
		includeSingle := s.ctx == nil || !s.ctx.ScreenReader
		for _, opt := range buyQuantityOptions(matched.Stock, includeSingle) {
			line := `buy ` + matched.Request
			if opt.qty > 1 {
				line = fmt.Sprintf(`buy %d %s`, opt.qty, matched.Request)
			}
			aria := fmt.Sprintf(`Buy %d %s from %s`, opt.qty, matched.Label, d.name)
			if opt.all {
				aria = fmt.Sprintf(`Buy all %d %s from %s`, opt.qty, matched.Label, d.name)
			}
			lf.Items = append(lf.Items, buttons.Item{
				Key:   opt.key,
				Label: opt.label,
				Aria:  aria,
				Ref:   d.ref,
				Need:  messaging.SightFull,
				Line:  line,
			})
		}
		return lf, len(lf.Items) > 0
	}
	if len(rest) != 1 {
		return buttons.LevelFace{}, false
	}
	switch step := rest[0]; {
	case step == `sell` || step == `appraise` || (step == `offer` && offers):
		// One button per stack (pilesOf), its line naming the
		// pile, and the level stays open after a press (rebuilt once the line
		// ran), so selling three rations is three taps.
		verb := map[string]string{`sell`: `Sell`, `appraise`: `Appraise`, `offer`: `Offer`}[step]
		rule := ruleDealable
		if step == `offer` {
			rule = ruleBackpack
		}
		lf := buttons.LevelFace{Stay: true}
		for _, p := range pilesOf(s, rule) {
			it := s.pileItem(p, func(label string) string { return verb + ` ` + label })
			it.Line = step + ` ` + p.ref()
			lf.Items = append(lf.Items, it)
		}
		return lf, len(lf.Items) > 0
	case step == `buy`:
		// The buyer is the deck's own viewer: BuyChoices labels a shelf
		// bauble by its finder-only name for the buyer passed in, and these
		// buttons go to that viewer alone. Stay keeps the buy list open after
		// each purchase (#1097); each button uses stable BuyChoice.Key so
		// buying out row 1 never teleports a twin row into cell 0 (CAR A-003);
		// multi-stock items offer a leaf-only long-press quantity picker at
		// MaxLongDepth (4) with Back returning to Buy (CAR A-002).
		lf := buttons.LevelFace{Stay: true, Title: `Buy`}
		for _, c := range actions.BuyChoices(&actions.UserActor{User: s.user, Room: s.room}, d.mob, d.user) {
			btn := buttons.Item{Key: c.Key, Label: c.Label, Aria: `Buy ` + c.Label + ` from ` + d.name,
				Ref: d.ref, Need: messaging.SightFull, Line: `buy ` + c.Request}
			if c.Item != nil { // a buff row has no icon; a shop row is no held stack, so no count
				btn.Item = itemFace(s.user.UserId, items.Stack{Item: *c.Item, Count: 1})
			}
			if c.Stock < 0 || c.Stock > 1 {
				btn.LongSub = `qty:` + c.Key
			}
			lf.Items = append(lf.Items, btn)
		}
		return lf, len(lf.Items) > 0
	}
	return buttons.LevelFace{}, false
}

// buyQtyOption describes one quantity button in the Shop > Buy long-press
// picker (#1097).
type buyQtyOption struct {
	key   string
	label string
	qty   int
	all   bool
}

// buyQuantityOptions returns stock-aware quantity buttons for a multi-stock
// shop item (#1097): finite stock > 1 yields buckets strictly under stock from
// [1, 5, 10, 20, 50] plus "All (<stock>)"; unlimited stock (< 0) yields
// [1, 5, 10, 20]. When includeSingle is false (screen-reader folded level,
// where foldedTap already prepends the 1x tap button), the x1 option is
// omitted. Stock == 1 (or 0) returns nil.
func buyQuantityOptions(stock int, includeSingle bool) []buyQtyOption {
	if stock == 0 || stock == 1 {
		return nil
	}
	if stock < 0 {
		buckets := []int{1, 5, 10, 20}
		if !includeSingle {
			buckets = buckets[1:]
		}
		out := make([]buyQtyOption, 0, len(buckets))
		for _, n := range buckets {
			out = append(out, buyQtyOption{key: fmt.Sprintf(`x%d`, n), label: fmt.Sprintf(`x%d`, n), qty: n})
		}
		return out
	}
	buckets := []int{1, 5, 10, 20, 50}
	if !includeSingle {
		buckets = buckets[1:]
	}
	out := make([]buyQtyOption, 0, len(buckets)+1)
	for _, n := range buckets {
		if n < stock {
			out = append(out, buyQtyOption{key: fmt.Sprintf(`x%d`, n), label: fmt.Sprintf(`x%d`, n), qty: n})
		}
	}
	out = append(out, buyQtyOption{key: `all`, label: fmt.Sprintf(`All (%d)`, stock), qty: stock, all: true})
	return out
}

// bankItem shows the balance at a bank (P25).
func bankItem(s *interactScan) (buttons.Item, bool) {
	if !s.room.IsBank {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: `Bank`, Aria: `Your bank balance`, Line: `bank`}, true
}

// storageItem opens Storage's level at a storage room (B16).
func storageItem(s *interactScan) (buttons.Item, bool) {
	if !s.room.IsStorage {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: `Storage`, Opens: true, Sub: `storage`}, true
}

// storageLevel is List, Stow, Put in (while something carried is one
// storage add stores: ruleStorable) and Take out (while storage holds a
// slot: ruleStored); then Put in's piles or Take out's slots (touch 3b-0a
// Task 8). Each button takes one item a tap, its line naming its pile
// ("storage add @pile:<key>") or its slot's stored item ("storage remove
// @<uuid>"), so a press acts as typing its line would (owner ruling
// 2026-12-10), and both levels stay open after a press.
func storageLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	switch {
	case len(rest) == 0:
		lf := buttons.LevelFace{Items: []buttons.Item{
			{Key: `list`, Label: `List`, Aria: `List your storage`, Line: `storage`},
			{Key: `stow`, Label: `Stow`, Aria: `Put your crafting materials in storage`, Line: `stow`},
		}}
		if s.countOf(ruleStorable.key()) > 0 {
			lf.Items = append(lf.Items, buttons.Item{Key: `put`, Label: `Put in`, Opens: true, Sub: `put`})
		}
		if s.countOf(ruleStored.key()) > 0 {
			lf.Items = append(lf.Items, buttons.Item{Key: `take`, Label: `Take out`, Opens: true, Sub: `take`})
		}
		return lf, true
	case len(rest) == 1 && rest[0] == `put`:
		lf := buttons.LevelFace{Stay: true}
		for _, p := range pilesOf(s, ruleStorable) {
			it := s.pileItem(p, func(label string) string { return `Put in ` + label })
			it.Line = `storage add ` + p.ref()
			lf.Items = append(lf.Items, it)
		}
		return lf, len(lf.Items) > 0
	case len(rest) == 1 && rest[0] == `take`:
		lf := buttons.LevelFace{Stay: true}
		for _, p := range pilesOf(s, ruleStored) {
			it := s.pileItem(p, func(label string) string { return `Take out ` + label })
			it.Line = `storage remove ` + p.first.ref
			lf.Items = append(lf.Items, it)
		}
		return lf, len(lf.Items) > 0
	}
	return buttons.LevelFace{}, false
}

// recipeItems are the known recipes this room lets the player make
// (classifyRecipe not "locked"), grouped by skill, dimmed when materials are
// missing. An enchant with more than one worn item it may take opens its
// slot pick (craftLevel, enchantRule; plan 3d Task 9); with one or none its
// line names no slot, and typed craft picks the one or refuses (P14).
func (s *interactScan) recipeItems() []buttons.Item {
	type recipe struct {
		r       *crafting.RecipeSpec
		missing bool
	}
	rs := []recipe{}
	for id, r := range crafting.GetAll() {
		if !s.user.Character.HasRecipe(id) {
			continue
		}
		switch classifyRecipe(s.user, s.room, r) {
		case `ready`:
			rs = append(rs, recipe{r: r})
		case `missing`:
			rs = append(rs, recipe{r: r, missing: true})
		}
	}
	slices.SortFunc(rs, func(a, b recipe) int {
		return cmp.Or(strings.Compare(a.r.Skill, b.r.Skill), strings.Compare(a.r.Name, b.r.Name))
	})
	items := make([]buttons.Item, 0, len(rs))
	for _, x := range rs {
		var note string
		if x.missing {
			note = lacksMaterials
		}
		it := buttons.Item{Key: x.r.RecipeId, Label: x.r.Name, Aria: `Craft ` + x.r.Name, AriaNote: note, Dim: x.missing,
			Holds: recipeHolds(x.r.RecipeId), Line: `craft ` + x.r.Name}
		if slotPickOpens(s, x.r) {
			it.Opens, it.Sub, it.Line = true, x.r.RecipeId, ``
		}
		items = append(items, it)
	}
	return items
}

// slotPickOpens reports whether the known recipe r opens a slot pick
// (slotLevel) rather than sending its line: r is an enchant and more than
// one worn item may take it. recipeItems and slotLevel both ask it, so the
// item that opens and the level it opens cannot disagree. The count is
// enchantRule(r)'s scan, read without building the rule or a list (P4).
func slotPickOpens(s *interactScan, r *crafting.RecipeSpec) bool {
	return crafting.IsEnchantingRecipe(r) && s.countOf(candKey{kind: tkWornSlot, param: r.TargetType}) > 1
}

// lacksMaterials ends the aria of a recipe the player lacks the materials
// for, and of its slot pick's items (U14, P6).
const lacksMaterials = ` (you lack the materials)`

// slotLevel is the slot pick of the enchant id (enchantRule): one item per
// worn item it may take, each bound to that item and to the recipe
// (bothHold of wornHolds and recipeHolds), dimmed with the recipe's aria
// suffix when the materials are missing (P6). ok false unless the recipe is
// one recipeItems lists (known, not locked here) and slotPickOpens: the
// case where its recipe item opens this level.
func slotLevel(s *interactScan, id string) (buttons.LevelFace, bool) {
	r := crafting.GetRecipe(id)
	if r == nil || !s.user.Character.HasRecipe(id) {
		return buttons.LevelFace{}, false
	}
	class := classifyRecipe(s.user, s.room, r)
	if class == `locked` || !slotPickOpens(s, r) {
		return buttons.LevelFace{}, false
	}
	rule := enchantRule(r)
	sel := s.selectFor(rule)
	lf := buttons.LevelFace{Items: s.selPickItems(sel, rule.verb)}
	for i := range lf.Items {
		it := &lf.Items[i]
		it.Holds = bothHold(it.Holds, recipeHolds(id))
		if class == `missing` {
			it.Dim = true
			it.AriaNote = lacksMaterials
		}
	}
	return lf, true
}

// recipeHolds is the press-time check for a recipe button (B31, review M9):
// the presser still knows it, can see to work (actions.TooDarkToCraft) and
// classifyRecipe does not lock it here (a station left, a skill lost).
// Missing materials still press, and craft refuses as typed (P6).
func recipeHolds(id string) func(*buttons.Context) bool {
	return func(ctx *buttons.Context) bool {
		r := crafting.GetRecipe(id)
		return r != nil && ctx.User.Character.HasRecipe(id) &&
			!actions.TooDarkToCraft(&actions.UserActor{User: ctx.User, Room: ctx.Room}) &&
			classifyRecipe(ctx.User, ctx.Room, r) != `locked`
	}
}

// craftItem opens the recipes at a station, or anywhere with Walking
// Chrysalis (D14), while the player can see to work (actions.TooDarkToCraft,
// craft's own sight gate, usercommands/craft.go:84; review M3). Its tap
// repeats the last craft started at this station (plan 3a-2 B17, plan 3e
// M7; craft.go records it under room.Station, "" for Walking Chrysalis with
// no station) while that recipe is one the recipes list here (recipeItems:
// known, not locked here), with that recipe's line, dim rule and press-time
// check, and the long press then opens the recipes. Otherwise the tap opens
// them. Recipes are a pick, so Craft keeps its name with one; with none its
// level is Disenchant alone, which takes its place (#1044).
func craftItem(s *interactScan) (buttons.Item, bool) {
	if s.room.Station == `` && !mutations.HasPortableWorkshop(s.user.Character.Mutations) {
		return buttons.Item{}, false
	}
	if actions.TooDarkToCraft(&actions.UserActor{User: s.user, Room: s.room}) {
		return buttons.Item{}, false
	}
	recipes := s.recipeItems()
	if len(recipes) == 0 && (s.room.Station != enchantingCircle || len(s.selectFor(ruleDisenchant).list) == 0) {
		return buttons.Item{}, false
	}
	it := buttons.Item{Label: `Craft`, Opens: true, Sub: `craft`, Group: len(recipes) == 0}
	if last, ok := lastCraftHere(s, recipes); ok {
		it.Opens, it.Sub, it.LongSub = false, ``, `craft`
		it.Aria, it.AriaNote, it.Dim, it.Holds, it.Line = last.Aria, last.AriaNote, last.Dim, last.Holds, last.Line
	}
	return it, true
}

// lastCraftHere is the recipe item (of recipes, recipeItems' list) for the
// last craft the player started at this room's station, ok false with no
// record, a recipe no longer listed here (forgotten, locked) or an enchant
// (never recorded, M7; checked all the same).
func lastCraftHere(s *interactScan, recipes []buttons.Item) (buttons.Item, bool) {
	id, ok := buttons.LastCraftOf(s.user.UserId, s.room.Station)
	if !ok {
		return buttons.Item{}, false
	}
	if r := crafting.GetRecipe(id); r == nil || crafting.IsEnchantingRecipe(r) {
		return buttons.Item{}, false
	}
	i := slices.IndexFunc(recipes, func(it buttons.Item) bool { return it.Key == id })
	if i < 0 {
		return buttons.Item{}, false
	}
	return recipes[i], true
}

// craftLevel is the recipes, with Disenchant first at an enchanting circle
// (P12), Disenchant's items (ruleDisenchant), and an enchant's slot pick
// (slotLevel).
func craftLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	switch {
	case len(rest) == 0:
		lf := buttons.LevelFace{}
		if s.room.Station == enchantingCircle && len(s.selectFor(ruleDisenchant).list) > 0 {
			lf.Items = append(lf.Items, buttons.Item{Key: `disenchant`, Label: `Disenchant`, Opens: true, Sub: `disenchant`})
		}
		lf.Items = append(lf.Items, s.recipeItems()...)
		return lf, true
	case len(rest) == 1 && rest[0] == `disenchant` && s.room.Station == enchantingCircle:
		lf := buttons.LevelFace{}
		if sel := s.selectFor(ruleDisenchant); len(sel.list) > 0 {
			lf.Items = s.selPickItems(sel, ruleDisenchant.verb)
		}
		return lf, true
	case len(rest) == 1:
		return slotLevel(s, rest[0])
	}
	return buttons.LevelFace{}, false
}

// forageItem forages in a foraging biome while off cooldown (7.1).
func forageItem(s *interactScan) (buttons.Item, bool) {
	if !actions.ForageableBiome(s.room) || !s.user.Character.CooldownReady(`forage`) {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: `Forage`, Aria: `Forage for something useful`, Line: `forage`}, true
}
