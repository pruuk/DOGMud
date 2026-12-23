package buttons

import (
	"fmt"
	"regexp"
	"strconv"

	"github.com/GoMudEngine/GoMud/internal/util"
)

// held is what one player holds beyond movement (touch arc spec 3, section
// 6): the fixed buttons' role ids for the session, each shortcut cell's
// content id, the one level the client may show with the cells its levels'
// items keep, the ids of the open menu or prompt question, and the stay
// presses waiting to run. Guarded by mu (buttons.go).
type held struct {
	roles     map[string]string
	shortcuts map[string]shortcutIssue
	// wideTop holds session ids for More items promoted onto a wide deck's
	// extra columns, keyed by wideItemKey (plan 3b-3). Nil on phone sessions
	// and cleared when BuildTop runs on a non-wide grid.
	wideTop map[string]string
	level   *openLevel
	// expired is the level ExpireLevel last dropped, until another Open: a
	// press on one of its items after a state change runs that item as
	// the level would build it now (lookup, Press; owner ruling 2026-12-05).
	expired  *openLevel
	cellMemo map[string]map[string]int
	menu     *menuIssue
	// stays counts the presses noted in stayLevel, the stay level they were
	// made in; a count never carries to another level.
	stays     int
	stayLevel *openLevel
	// fight is the fight the deck settled its combat cells for (plan 3c
	// K19), nil out of a fight; BuildTop ends it.
	fight *Fight
	// lastCast is the cast the player last started and lastCraft the recipe
	// last started per station (lastaction.go, plan 3e D22). Neither ends
	// with a fight; Forget drops them.
	lastCast  *LastCast
	lastCraft map[string]string
	// renewOffers holds recently expired/dispelled effects offered for quick
	// renewal on the touch deck (renew_offers.go, plan 3g-2 D6/D40), keyed by
	// ConditionId. Cleared on renew, death, login/reconnect, and Forget.
	renewOffers map[int]RenewOffer
	// recentRenewOffers holds the session-scoped Recent tab list of up to
	// RecentRenewOfferCap recently ended renewable effects (plan 4d, R4/R5),
	// not subject to RenewOfferRounds expiry.
	recentRenewOffers map[int]RenewOffer
}

// shortcutIssue is the id a shortcut cell's content was given.
type shortcutIssue struct {
	id  string
	key string
}

// menuIssue is the ids of one menu or prompt question, bound to its object,
// and the choice top they were drawn into (choices.go), kept so an idle
// round in a choice state rebuilds nothing (plan 3f decision C10). choice is
// nil for ids IssueMenu gave out alone.
type menuIssue struct {
	owner  any
	byId   map[string]string
	choice *choiceBuilt
}

// openLevel is the one level a player's client may show: the room and state
// it was built in, its descriptor, the seq and id it was opened with, its
// Back id and its items by id. It expires as a whole on a room change, a
// state change or another Open (section 6), and also on a deck change
// (buttonsDeckChanged) and on any reset answer (answerReset), after which
// the client shows the top. It is immutable once stored:
// never change one in place, store a new one (see lookup).
type openLevel struct {
	roomId int
	state  string
	desc   Descriptor
	seq    int
	parent string
	stay   bool
	backId string
	items  map[string]Item
}

// heldBy is each player's held ids, by user id. Guarded by mu.
var heldBy = map[int]*held{}

// heldFor returns userId's record, making it. The caller holds mu.
func heldFor(userId int) *held {
	h := heldBy[userId]
	if h == nil {
		h = &held{roles: map[string]string{}, shortcuts: map[string]shortcutIssue{}, cellMemo: map[string]map[string]int{}}
		heldBy[userId] = h
	}
	return h
}

// holds reports whether id is one of h's ids. The caller holds mu.
func (h *held) holds(id string) bool {
	for _, v := range h.roles {
		if v == id {
			return true
		}
	}
	for _, s := range h.shortcuts {
		if s.id == id {
			return true
		}
	}
	for _, v := range h.wideTop {
		if v == id {
			return true
		}
	}
	if h.level != nil {
		if h.level.backId == id {
			return true
		}
		if _, ok := h.level.items[id]; ok {
			return true
		}
	}
	if h.menu != nil {
		if _, ok := h.menu.byId[id]; ok {
			return true
		}
	}
	return false
}

// buttonIdPattern is the shape of every id but movement's: "b" and eight hex
// digits.
var buttonIdPattern = regexp.MustCompile(`^b[0-9a-f]{8}$`)

// IsButtonId reports whether id has the shape of a button id.
func IsButtonId(id string) bool { return buttonIdPattern.MatchString(id) }

// newButtonId is a fresh opaque id for h: "b" and eight random hex digits
// from crypto/rand, none of h's other ids. It encodes nothing. The caller
// holds mu.
func newButtonId(h *held) string {
	for {
		id := `b` + util.RandomHex(4)
		if !h.holds(id) {
			return id
		}
	}
}

// RoleId returns the session id of a fixed button (one of Roles or
// CellOtherExits) for userId, issuing it the first time. A role id resolves
// its line at press time, through its provider (section 6). CellFlee is
// fixed too, but its id is keyed by its face through ShortcutId (plan 3c
// O15: it shows Stand while the player is knocked down).
func RoleId(userId int, role string) string {
	mu.Lock()
	defer mu.Unlock()
	h := heldFor(userId)
	if id, ok := h.roles[role]; ok {
		return id
	}
	id := newButtonId(h)
	h.roles[role] = id
	return id
}

// ShortcutId returns the id of the content key a shortcut cell shows. The
// same key keeps its id; new content gets a new id and the old one is stale,
// so a press on it is never run as the new content (BAR round 4 C1). The new
// id is drawn while the old record is still held, so it can never equal the
// id it replaces. An empty key names no content and panics, as Register does
// for a wiring mistake: a cell with nothing to show calls dropShortcut.
func ShortcutId(userId int, cell, key string) string {
	if key == `` {
		panic(fmt.Sprintf("buttons: shortcut cell %q given an empty content key", cell))
	}
	mu.Lock()
	defer mu.Unlock()
	h := heldFor(userId)
	if s, ok := h.shortcuts[cell]; ok && s.key == key {
		return s.id
	}
	id := newButtonId(h)
	h.shortcuts[cell] = shortcutIssue{id: id, key: key}
	return id
}

// dropShortcut forgets the id of a shortcut cell that shows nothing now.
func dropShortcut(userId int, cell string) {
	mu.Lock()
	defer mu.Unlock()
	if h := heldBy[userId]; h != nil {
		delete(h.shortcuts, cell)
	}
}

// syncWideTop reconciles userId's wide-deck promoted item ids with promoted:
// keys still promoted keep their session id, new keys get fresh ids (never
// colliding with replaced ids), and keys no longer promoted are dropped.
func syncWideTop(userId int, promoted []widePromoted) []string {
	mu.Lock()
	defer mu.Unlock()
	h := heldFor(userId)
	if len(promoted) == 0 {
		h.wideTop = nil
		return nil
	}
	next := make(map[string]string, len(promoted))
	ids := make([]string, len(promoted))
	for i, p := range promoted {
		if id, ok := h.wideTop[p.key]; ok {
			next[p.key] = id
			ids[i] = id
			continue
		}
		id := newButtonId(h)
		for {
			dup := false
			for _, v := range next {
				if v == id {
					dup = true
					break
				}
			}
			if !dup {
				break
			}
			id = newButtonId(h)
		}
		next[p.key] = id
		ids[i] = id
	}
	h.wideTop = next
	return ids
}

// clearWideTop drops userId's wide-deck promoted item ids when switching off
// a wide grid. O(1) and zero-allocation on phone-only sessions.
func clearWideTop(userId int) {
	mu.Lock()
	defer mu.Unlock()
	if h := heldBy[userId]; h != nil && len(h.wideTop) > 0 {
		h.wideTop = nil
	}
}

// IssueMenu gives each answer of one menu or prompt question an id bound to
// owner, the menu object it answers (compared by identity: pass a pointer,
// such as prompt.Question.Menu, P29). It replaces the ids issued for the
// menu before, so a late press on an earlier menu or question is stale even
// when its answer's text is the same (section 6; decision A9). choiceTop
// issues them (choiceIds), and world.processInput checks the owner of a
// pressed one before routing its line (plan 3f decisions C8, C10).
func IssueMenu(userId int, owner any, answers []string) []string {
	mu.Lock()
	defer mu.Unlock()
	h := heldFor(userId)
	next := &menuIssue{owner: owner, byId: map[string]string{}}
	ids := make([]string, len(answers))
	for i, answer := range answers {
		// h still holds the menu being replaced, so no new id equals an old one.
		id := newButtonId(h)
		for {
			if _, twin := next.byId[id]; !twin {
				break
			}
			id = newButtonId(h)
		}
		next.byId[id] = answer
		ids[i] = id
	}
	h.menu = next
	return ids
}

// ResolveMenu returns the menu object and the answer id was issued for, and
// whether userId holds it.
func ResolveMenu(userId int, id string) (owner any, answer string, ok bool) {
	mu.Lock()
	defer mu.Unlock()
	h := heldBy[userId]
	if h == nil || h.menu == nil {
		return nil, ``, false
	}
	answer, ok = h.menu.byId[id]
	if !ok {
		return nil, ``, false
	}
	return h.menu.owner, answer, true
}

// entryKind is what an id was issued as.
type entryKind int

const (
	// entryNone is an id never issued to this player or no longer held.
	entryNone entryKind = iota
	// entryRole is a fixed button's session id.
	entryRole
	// entryShortcut is a shortcut cell's content id.
	entryShortcut
	// entryItem is an item of the open level.
	entryItem
	// entryBack is the open level's Back button.
	entryBack
	// entryMenu is an answer of the open menu or prompt question.
	entryMenu
	// entryWide is a More item promoted onto a wide deck's extra columns.
	entryWide
)

// entry is what lookup found.
type entry struct {
	kind  entryKind
	slot  string     // entryRole, entryShortcut: the cell it fills
	key   string     // entryShortcut: the content it was issued for
	level *openLevel // entryItem, entryBack: the level it belongs to
	item  Item       // entryItem
	// expired marks an item of the level ExpireLevel last dropped
	// (held.expired).
	expired bool
}

// ExpiredItem reports whether id is, to userId, an item of a level that has
// expired (held.expired): Press runs it after a state change, as the item
// is now; under a prompt, which takes no item press, it reads as stale, as
// it did before the ruling (plan 3f decision C88).
func ExpiredItem(userId int, id string) bool {
	return lookup(userId, id).expired
}

// Site names the button id is to userId in a form that outlives the id, for
// a caller that keeps a record per button (gmcp's provider failure record).
// A role is named by its slot and a shortcut by its cell and content, as
// their ids are; a level item by the descriptor of the level it was made in
// (cameFrom: two items rolled up into one level may share a key) and its
// item key, and Back by its level's descriptor, because their ids are new on every
// build (decision A7 keeps an item's cell, not its id). An answer of the
// open menu is "menu". An id userId does not hold has no site, "": nothing
// it names can run a provider.
func Site(userId int, id string) string {
	e := lookup(userId, id)
	switch e.kind {
	case entryRole:
		return `role ` + e.slot
	case entryShortcut:
		return `shortcut ` + e.slot + ` ` + e.key
	case entryItem:
		return `item ` + cameFrom(e.level.desc, e.item).key() + ` > ` + strconv.Quote(itemKey(e.item))
	case entryBack:
		return `back ` + e.level.desc.key()
	case entryMenu:
		return `menu`
	case entryWide:
		return `wide ` + e.key
	}
	return ``
}

// lookup finds what id was issued to userId as; entryNone for an id never
// issued to this player or no longer held. Its entry holds the open level by
// pointer and is read after mu is released. That is safe because of one
// invariant: an openLevel is never mutated once stored in held.level (a
// rebuild stores a new one), and its maps are only read.
func lookup(userId int, id string) entry {
	mu.Lock()
	defer mu.Unlock()
	h := heldBy[userId]
	if h == nil || id == `` {
		return entry{}
	}
	for role, v := range h.roles {
		if v == id {
			return entry{kind: entryRole, slot: role}
		}
	}
	for cell, s := range h.shortcuts {
		if s.id == id {
			return entry{kind: entryShortcut, slot: cell, key: s.key}
		}
	}
	for k, v := range h.wideTop {
		if v == id {
			return entry{kind: entryWide, slot: RoleMore, key: k}
		}
	}
	if lv := h.level; lv != nil {
		if lv.backId == id {
			return entry{kind: entryBack, level: lv}
		}
		if it, ok := lv.items[id]; ok {
			return entry{kind: entryItem, level: lv, item: it}
		}
	}
	if lv := h.expired; lv != nil {
		if it, ok := lv.items[id]; ok {
			return entry{kind: entryItem, level: lv, item: it, expired: true}
		}
	}
	if h.menu != nil {
		if _, ok := h.menu.byId[id]; ok {
			return entry{kind: entryMenu}
		}
	}
	return entry{}
}
