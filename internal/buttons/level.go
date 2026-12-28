package buttons

import (
	"slices"

	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// OpenResult answers one Char.Button.Open: a Level to send, or Reset when
// the level asked for no longer applies, so the client goes back to the top
// level (P2 to P4). Line, when non-empty on a non-Reset result, is a typed
// command to run alongside opening the level (e.g. Shop > List running "list"
// while opening Shop > Buy, #1102).
type OpenResult struct {
	Level Level
	Line  string
	Reset bool
}

// resetResult is the answer for a level that no longer applies.
func resetResult() OpenResult { return OpenResult{Reset: true} }

// Open answers Char.Button.Open {id, seq, long} for ctx (spec section 6): a
// tap on a button that opens, a long press on one that opens on a long
// press, an item that opens a deeper level, or Back. The level it builds
// replaces the player's open level ("another Open"). An id that is not
// current, a button that does not open that way, a level past MaxDepth or a
// level its provider no longer builds answers Reset.
func Open(ctx *Context, id string, seq int, long bool) OpenResult {
	if ctx == nil || ctx.User == nil || ctx.Room == nil {
		return resetResult()
	}
	e := lookup(ctx.User.UserId, id)
	var d Descriptor
	var openLine string
	switch e.kind {
	case entryRole, entryShortcut:
		face, ok := currentFace(ctx, e)
		if !ok || (long && !face.LongOpens) || (!long && !face.Opens) {
			return resetResult()
		}
		d = Descriptor{Slot: e.slot, Key: e.key, Long: long, Titles: []string{face.Label}}
	case entryItem:
		if !levelCurrent(ctx, e.level) || !itemSeen(ctx, e.item) {
			return resetResult()
		}
		var ok bool
		if d, ok = openItem(e.level.desc, e.item, long); !ok {
			return resetResult()
		}
		if (!long || e.item.LongSub == ``) && e.item.Opens && e.item.Line != `` {
			openLine = e.item.Line
		}
	case entryWide:
		root, it, ok := wideResolve(ctx, e.key)
		if !ok {
			return resetResult()
		}
		if d, ok = openItem(root, it, long); !ok {
			return resetResult()
		}
		if (!long || it.LongSub == ``) && it.Opens && it.Line != `` {
			openLine = it.Line
		}
		d.TopDepth = len(d.Path)
	case entryBack:
		if !levelCurrent(ctx, e.level) {
			return resetResult()
		}
		up, ok := backOf(ctx, e.level.desc)
		if !ok {
			return resetResult()
		}
		d = up
	default:
		return resetResult()
	}
	if d.depth() > d.allowedDepth() {
		return resetResult()
	}
	res := buildLevel(ctx, d, seq, id)
	if !res.Reset {
		res.Line = openLine
	}
	return res
}

// openItem resolves the child Descriptor that pressing it in base opens,
// shared by entryItem and entryWide. A long press on an item without LongSub
// (and without LongTrigger) falls back to a tap (A20).
func openItem(base Descriptor, it Item, long bool) (Descriptor, bool) {
	if long && it.LongTrigger != nil {
		return Descriptor{}, false
	}
	if long && it.LongSub == `` {
		long = false
	}
	switch {
	case long:
		return opened(base, it, true), true
	case it.Opens:
		return opened(base, it, false), true
	default:
		return Descriptor{}, false
	}
}

// pressItem resolves a non-opening press on it, shared by entryItem and
// entryWide. A long press on an item with LongTrigger creates its trigger
// (suppressed centrally on screen-reader connections per D30). A long press on
// an item without LongSub or LongTrigger falls back to a tap (A20); a long
// press on an item with LongSub is stale (it opens instead).
func pressItem(ctx *Context, it Item, long, stay bool) PressResult {
	if long && it.LongTrigger != nil {
		if ctx.ScreenReader || !itemSeen(ctx, it) {
			return PressResult{}
		}
		return PressResult{Trigger: it.LongTrigger, OK: true, Stay: stay}
	}
	if long && it.LongSub == `` {
		long = false
	}
	if long || it.Opens || !itemSeen(ctx, it) {
		return PressResult{}
	}
	if it.Trigger != nil {
		return PressResult{Trigger: it.Trigger, OK: true, Stay: stay}
	}
	if it.Line == `` {
		return PressResult{}
	}
	return PressResult{Line: it.Line, OK: true, Stay: stay}
}

// currentFace is what the cell e was issued for shows now. ok is false when
// the state shows the cell neither on the grid nor in Top.Side (decision
// A22, plan 3c K29), no provider fills it, it shows nothing, or (a shortcut)
// it shows other content than e was issued for.
func currentFace(ctx *Context, e entry) (Face, bool) {
	if !cellShown(ctx.State, e.slot) && !sideShown(ctx.State, e.slot) {
		return Face{}, false
	}
	if e.slot == CellContext3 && GridOf(ctx.Deck) == GridWide {
		if _, ok := wideContext3Cell(ctx); !ok {
			return Face{}, false
		}
	}
	if e.slot == CellShortcut2 && GridOf(ctx.Deck) == GridWide {
		if _, ok := wideShortcut2Cell(ctx); !ok {
			return Face{}, false
		}
	}
	p := providerFor(e.slot)
	if p == nil {
		return Face{}, false
	}
	face, ok := p.Face(ctx)
	if !ok || (e.kind == entryShortcut && face.Key != e.key) {
		return Face{}, false
	}
	return face, true
}

// levelCurrent reports whether lv is still the player's open level, ctx is in
// the room and state it was built in, and any shortcut that opened it still
// carries the same content. lv's fields are read without mu: an openLevel is
// never mutated once stored (see lookup).
func levelCurrent(ctx *Context, lv *openLevel) bool {
	if lv == nil {
		return false
	}
	mu.Lock()
	h := heldBy[ctx.User.UserId]
	same := h != nil && h.level == lv
	mu.Unlock()
	if !same || lv.roomId != ctx.Room.RoomId || lv.state != ctx.State {
		return false
	}
	if lv.desc.Key != `` {
		if _, ok := currentFace(ctx, entry{kind: entryShortcut, slot: lv.desc.Slot, key: lv.desc.Key}); !ok {
			return false
		}
	}
	return true
}

// itemSeen is the press-time object check (section 6): the item's object is
// still here and seen at the sight its action needs, and an object Visible
// does not list still holds (Item.Holds, B31).
func itemSeen(ctx *Context, it Item) bool {
	if it.Ref != `` && !ctx.Visible().Sees(it.Ref, it.Need) {
		return false
	}
	return it.Holds == nil || it.Holds(ctx)
}

// buildLevel asks d's provider for the level d opens (settle: d, or the one
// below a menu of one group) and issues its ids, replacing the player's open
// level with a new openLevel, fully built before it is stored (the invariant
// on lookup). Items keep the cells they had in this level before (decision
// A7). An item failing checkItem panics: a provider bug, contained per
// player by the caller (gmcp's containButtons).
func buildLevel(ctx *Context, d Descriptor, seq int, parent string) OpenResult {
	// Every level is read before mu is taken: providers take mu themselves
	// (LastCastOf, LastCraftOf).
	d, lf, ok := settle(ctx, d)
	if !ok {
		return resetResult()
	}
	prevKey := d.key()
	if lf.Step != `` && len(d.Path) > 0 && d.Path[len(d.Path)-1] != lf.Step {
		d.Path = slices.Clone(d.Path)
		d.Path[len(d.Path)-1] = lf.Step
	}
	if lf.Title != `` && len(d.Titles) > 0 && d.Titles[len(d.Titles)-1] != lf.Title {
		d.Titles = slices.Clone(d.Titles)
		d.Titles[len(d.Titles)-1] = lf.Title
	}
	up, hasBack := backOf(ctx, d)
	if ctx.ScreenReader {
		for i := range lf.Items {
			lf.Items[i] = foldItem(lf.Items[i])
		}
	}
	out := Level{Seq: seq, Parent: parent, Items: []Button{}, Stay: lf.Stay, State: ctx.State, Room: ctx.Room.RoomId}
	mu.Lock()
	defer mu.Unlock()
	h := heldFor(ctx.User.UserId)
	lv := &openLevel{roomId: ctx.Room.RoomId, state: ctx.State, desc: d, seq: seq, parent: parent, stay: lf.Stay, items: map[string]Item{}}
	// h still holds the level being replaced, so no new id equals an old one;
	// freshId also keeps the new ids apart from each other.
	freshId := func() string {
		for {
			id := newButtonId(h)
			if _, twin := lv.items[id]; !twin && id != lv.backId {
				return id
			}
		}
	}
	if hasBack {
		lv.backId = freshId()
		title := up.Titles[len(up.Titles)-1]
		out.Back = &Button{Id: lv.backId, Label: ShortLabel(title, ctx.Deck.CellChars), Aria: `Back to ` + title, Kind: KindBack, Home: HomeFixed}
	}
	cells := assignCells(h.cellMemo[prevKey], lf.Items)
	labels, fullLabels := distinctLabels(lf.Items, cells, ctx.Deck.CellChars)
	memo := map[string]int{}
	last := -1
	for i, it := range lf.Items {
		id := freshId()
		lv.items[id] = it
		memo[cellKey(it)] = cells[i]
		last = max(last, cells[i])
		b := Button{Id: id, Cell: cells[i], Label: labels[i], Aria: it.Aria, Icon: it.Icon, Item: it.Item,
			Kind: KindCommand, Home: it.Home, Dim: it.Dim, Warn: it.Warn, Opens: it.Opens,
			Long: it.LongSub != `` || itemHasLongTrigger(ctx, it), LongOpens: it.LongSub != ``}
		if b.Aria == `` {
			b.Aria = fullLabels[i] // the full text (P18), numbered as the label is (B5)
		} else if fullLabels[i] != it.Label {
			// An item with its own aria that clashed takes the same number
			// (B5): fullLabels[i] is Label + " #N", so its tail is the number.
			b.Aria += fullLabels[i][len(it.Label):]
		}
		if it.AriaNote != `` {
			b.Aria += it.AriaNote
		}
		if b.Home == `` {
			b.Home = HomeFixed
		}
		out.Items = append(out.Items, b)
	}
	newKey := d.key()
	if newKey != prevKey {
		delete(h.cellMemo, prevKey)
	}
	h.cellMemo[newKey] = memo
	h.level, h.expired = lv, nil  // another Open: an expired level's ids are stale
	h.stays, h.stayLevel = 0, nil // a noted press belongs to the level it was made in
	slices.SortFunc(out.Items, func(a, b Button) int { return a.Cell - b.Cell })
	out.More = last+1 > ownedCells(ctx.Deck)
	return OpenResult{Level: out}
}

// levelNow is d's level as its provider builds it now, a folded level's tap
// first, before the sight filter and any rolling up (levelItems): ok false
// when no provider fills d's slot, a shortcut's cell shows other content than
// the chain was opened on, or the provider no longer builds it. An item
// failing checkItem panics (see buildLevel).
func levelNow(ctx *Context, d Descriptor) (LevelFace, bool) {
	p := providerFor(d.Slot)
	if p == nil {
		return LevelFace{}, false
	}
	if d.Slot == RoleMore {
		if cp := cleanPath(d); len(cp.Path) > 0 && !moreGroupShown(ctx.State, cp.Path[0]) {
			return LevelFace{}, false
		}
	}
	if d.Key != `` {
		// A shortcut's levels belong to the content the cell showed when the
		// chain was opened.
		if _, ok := currentFace(ctx, entry{kind: entryShortcut, slot: d.Slot, key: d.Key}); !ok {
			return LevelFace{}, false
		}
	}
	tap, ok := foldedTap(ctx, p, d)
	if !ok {
		return LevelFace{}, false
	}
	lf, ok := p.Level(ctx, cleanPath(d))
	if !ok {
		return LevelFace{}, false
	}
	// Every item is checked, seen or not, so a bad one cannot hide behind
	// the room's contents. A leafOnly level at MaxLongDepth may contain only
	// leaf items (no further Opens or LongSub).
	for _, it := range lf.Items {
		if err := checkItem(d.Slot, it); err != nil {
			panic(err)
		}
		if d.leafOnly && (it.Opens || it.LongSub != ``) {
			panic(`buttons: ` + d.Slot + ` leaf-only level item ` + it.Label + ` may not open another level`)
		}
	}
	if d.Slot == RoleMore && len(cleanPath(d).Path) == 0 {
		lf.Items = slices.DeleteFunc(slices.Clone(lf.Items), func(it Item) bool { return !moreGroupShown(ctx.State, itemKey(it)) })
	}
	if tap != nil {
		lf.Items = append([]Item{*tap}, lf.Items...)
	}
	return lf, true
}

// itemNow is it, an item of lv, as its level would build it now: the item
// with the same key (itemKey) in the level it came from (cameFrom: lv's, or
// the menu it was rolled up out of, so it is found whether or not that menu
// rolls up now) rebuilt on ctx, folded for a screen reader as buildLevel
// folds it. ok false when lv was built in another room or in the state ctx
// is in (a level that expired in its own state, a reset or a new deck, stays
// stale), the button its chain hangs from is not on the deck now, or the
// rebuilt level has no such item. Owner ruling 2026-12-05 ("After a kill: Do
// what it does now"): a press on an item of a level a state change expired
// runs as the same item would now.
func itemNow(ctx *Context, lv *openLevel, it Item) (Item, bool) {
	if lv.roomId != ctx.Room.RoomId || lv.state == ctx.State {
		return Item{}, false
	}
	// The button the chain hangs from must be on the deck in the new state
	// (asleep there is no Interact, so none of its items exist). A
	// shortcut's content is checked by levelNow.
	if lv.desc.Key == `` {
		if _, ok := currentFace(ctx, entry{kind: entryRole, slot: lv.desc.Slot}); !ok {
			return Item{}, false
		}
	}
	lf, ok := levelNow(ctx, cameFrom(lv.desc, it))
	if !ok {
		return Item{}, false
	}
	key := itemKey(it)
	for _, now := range lf.Items {
		if itemKey(now) != key {
			continue
		}
		if ctx.ScreenReader {
			now = foldItem(now)
		}
		return now, true
	}
	return Item{}, false
}

// assignCells gives each item its cell, its place in the level's list: an
// item this level showed before keeps its cell, and the others take the
// lowest free cells in the provider's order, so one creature arriving or
// leaving moves no other item (guard 4).
func assignCells(memo map[string]int, items []Item) []int {
	cells := make([]int, len(items))
	used := map[int]bool{}
	for i, it := range items {
		cells[i] = -1
		if c, ok := memo[cellKey(it)]; ok && !used[c] {
			cells[i] = c
			used[c] = true
		}
	}
	next := 0
	for i := range items {
		if cells[i] >= 0 {
			continue
		}
		for used[next] {
			next++
		}
		cells[i] = next
		used[next] = true
	}
	return cells
}

// itemKey names an item within the level its provider built it in. Two items
// rolled up into one level may share a key, so there an item is named by its
// own level too (cameFrom), and its cell by cellKey.
func itemKey(it Item) string {
	if it.Key != `` {
		return it.Key
	}
	if it.Ref != `` {
		return it.Ref
	}
	return it.Label
}

// ownedCells is how many cells a level's items may take on d: every cell
// but the reserved ones and Back's. Every level has a Back in its first
// cell, the server's from the second level and the client's own on the
// first (P4), so the client's paging and More agree (plan 3a-2 decision B6).
func ownedCells(d connections.DeckReport) int {
	return max(d.Rows*d.Cols-len(d.Reserved)-1, 1)
}

// PressResult is a press resolved: the line to queue (or server-owned Trigger
// to create), whether the id was current, and whether its level stays open (P1).
type PressResult struct {
	Line    string
	Trigger *users.UserTrigger
	OK      bool
	Stay    bool
}

// Press resolves Char.Button.Press {id, long} for a role, shortcut or level
// item (movement ids are Resolve's). A role or shortcut resolves its line at
// press time through its provider; a shortcut whose content changed is stale
// (BAR round 4 C1); a level item is checked against its level (still the
// open one, same room and state) and its object (here, seen at its Need);
// an item of a level a state change left behind, in the same room, runs as
// the item with its key is now (itemNow, owner ruling 2026-12-05). A
// long press on a button without the long mark is a tap; a press on a button
// that opens a level is stale (decision A20). A choice's id (an answer
// IssueMenu gave out) is never Press's: modules/gmcp resolves it with
// ResolveMenu and queues its line with the object it answers (plan 3f
// decision C9), so to Press, and to Walk, it presses nothing.
func Press(ctx *Context, id string, long bool) PressResult {
	if ctx == nil || ctx.User == nil || ctx.Room == nil {
		return PressResult{}
	}
	e := lookup(ctx.User.UserId, id)
	switch e.kind {
	case entryRole, entryShortcut:
		face, ok := currentFace(ctx, e)
		if !ok {
			return PressResult{}
		}
		if ctx.ScreenReader && long && face.LongTrigger {
			return PressResult{}
		}
		if long && !face.Long && !face.LongOpens && !face.LongTrigger {
			long = false
		}
		if (!long && face.Opens) || (long && face.LongOpens) {
			return PressResult{}
		}
		p := providerFor(e.slot)
		if p == nil {
			return PressResult{}
		}
		if long && face.LongTrigger {
			if pl, ok := p.(plainLabels); ok {
				p = pl.Provider
			}
			tp, ok := p.(LongTriggerProvider)
			if !ok {
				return PressResult{}
			}
			tr, ok := tp.LongTrigger(ctx)
			if !ok || tr == nil {
				return PressResult{}
			}
			return PressResult{Trigger: tr, OK: true}
		}
		line, ok := p.Line(ctx, long)
		if !ok || line == `` {
			return PressResult{}
		}
		return PressResult{Line: line, OK: true}
	case entryItem:
		it, stay := e.item, e.level.stay
		if !levelCurrent(ctx, e.level) {
			var ok bool
			if it, ok = itemNow(ctx, e.level, it); !ok {
				return PressResult{}
			}
			stay = false // its level is gone: the client is back at the top
		}
		return pressItem(ctx, it, long, stay)
	case entryWide:
		_, it, ok := wideResolve(ctx, e.key)
		if !ok {
			return PressResult{}
		}
		return pressItem(ctx, it, long, false)
	}
	return PressResult{}
}

// ExpireLevel drops userId's open level (a room change, a state change, a
// new deck) and the cells its levels kept, and reports whether one was open,
// so the caller can send Char.Buttons {reset: true} (P2).
func ExpireLevel(userId int) bool {
	mu.Lock()
	defer mu.Unlock()
	h := heldBy[userId]
	if h == nil {
		return false
	}
	open := h.level != nil
	if open {
		h.expired = h.level // a press on it after a state change (itemNow)
	}
	h.level = nil
	h.stays, h.stayLevel = 0, nil
	clear(h.cellMemo)
	return open
}

// OpenLevelState is the state userId's open level was built in, and whether
// one is open; the watcher expires a level whose state has gone.
func OpenLevelState(userId int) (string, bool) {
	mu.Lock()
	defer mu.Unlock()
	h := heldBy[userId]
	if h == nil || h.level == nil {
		return ``, false
	}
	return h.level.state, true
}

// NoteStay records that a press in the open stay level was queued (P1).
func NoteStay(userId int) {
	mu.Lock()
	defer mu.Unlock()
	if h := heldBy[userId]; h != nil && h.level != nil && h.level.stay {
		if h.stayLevel != h.level {
			h.stayLevel, h.stays = h.level, 0
		}
		h.stays++
	}
}

// RefreshStay rebuilds the open stay level once one of its noted presses has
// run (events.ButtonLineDone, queued only for a line carrying
// events.CmdButtonStay), with the seq and parent it was opened with
// (P1). ok is false when no noted press is waiting. A level whose room or
// state has gone is expired and answers Reset.
//
// A level the press left unbuilt (Dismiss took the companion it was for, a
// Quaff the last potion) goes back one step (owner ruling 2026-12-21, "Back
// one step"): the level Back would open from it (backOf, so a level rolled
// up or skipped is passed over as Back passes it) comes back with the same
// seq and parent, which the client takes as this level's refresh. When that
// level does not build either, or there is none above, the answer is Reset,
// the top. The presses still waiting were made in the level that went, so
// none carries to the one above.
func RefreshStay(ctx *Context) (OpenResult, bool) {
	uid := ctx.User.UserId
	mu.Lock()
	h := heldBy[uid]
	if h == nil || h.level == nil || !h.level.stay || h.stayLevel != h.level || h.stays == 0 {
		if h != nil {
			h.stays, h.stayLevel = 0, nil
		}
		mu.Unlock()
		return OpenResult{}, false
	}
	h.stays--
	left := h.stays
	lv := h.level
	mu.Unlock()
	if lv.roomId != ctx.Room.RoomId || lv.state != ctx.State {
		ExpireLevel(uid)
		return resetResult(), true
	}
	res := buildLevel(ctx, lv.desc, lv.seq, lv.parent)
	if res.Reset {
		if up, ok := backOf(ctx, lv.desc); ok {
			res = buildLevel(ctx, up, lv.seq, lv.parent)
		}
		if res.Reset {
			ExpireLevel(uid)
		}
		return res, true
	}
	if left > 0 {
		// The rebuilt level is the same level for the presses still waiting.
		mu.Lock()
		if h := heldBy[uid]; h != nil && h.level != nil && h.level.stay {
			h.stayLevel, h.stays = h.level, left
		}
		mu.Unlock()
	}
	return res, true
}
