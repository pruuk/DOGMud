package usercommands

import (
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// The touch deck's Interact button (#779, touch arc spec 3 section 7.1),
// action first: its level lists what this room allows, each action only
// where it applies, and an action with one thing to act on acts at once when
// acting cannot surprise the player. Every line names its object by id
// (D17), and every item that names a room object is bound to it (Item.Ref),
// so buttons.Press checks it against the room as it is at the press. It
// lives beside the commands its lines run, so it reads their own rules
// (canLootCorpse, sleepingKeepers, classifyRecipe) and keeps no copy (plan
// 3a-2 decision B1).

// init registers Interact, the deck's first production provider.
func init() { buttons.Register(interactProvider{}) }

// interactProvider fills the Interact role.
type interactProvider struct{}

// Slot is the Interact role.
func (interactProvider) Slot() string { return buttons.RoleInteract }

// Kind is empty: Interact is a role, not a shortcut.
func (interactProvider) Kind() string { return `` }

// Face is the same in every state that shows the role (free, asleep,
// combat): a button that opens the action level. It reads nothing, so the
// per-round top build costs nothing here (guard 9).
func (interactProvider) Face(*buttons.Context) (buttons.Face, bool) {
	return buttons.Face{Label: `Interact`, Opens: true}, true
}

// Line runs nothing: Interact only opens its level (buttons.Press refuses a
// press on a button that opens).
func (interactProvider) Line(*buttons.Context, bool) (string, bool) { return ``, false }

// Level builds the action level (an empty path) or the level an action opens
// (the action's key first, then its own steps).
func (interactProvider) Level(ctx *buttons.Context, d buttons.Descriptor) (buttons.LevelFace, bool) {
	if d.Long || ctx == nil || ctx.User == nil || ctx.Room == nil {
		return buttons.LevelFace{}, false
	}
	s := interactScanOf(ctx)
	if len(d.Path) == 0 {
		return buttons.LevelFace{Items: s.actionItems()}, true
	}
	for _, a := range interactActions {
		if a.key != d.Path[0] {
			continue
		}
		if !s.inState(a) || a.level == nil {
			return buttons.LevelFace{}, false
		}
		if _, ok := a.item(s); !ok {
			return buttons.LevelFace{}, false
		}
		return a.level(s, d.Path[1:])
	}
	return buttons.LevelFace{}, false
}

// interactAction is one row of spec 7.1.
type interactAction struct {
	key    string // the item's Key, and the first path step of its level
	combat bool   // offered in a fight (D24)
	// item is the action's button now; ok false when it does not apply.
	item func(s *interactScan) (buttons.Item, bool)
	// level builds the level the item opens; rest is the path below it.
	level func(s *interactScan, rest []string) (buttons.LevelFace, bool)
}

// interactActions are spec 7.1's rows in deck order. Hint is not one: it
// reads no room (plan 3b-1a amendment M1), so its home is More and its
// shortcut is touch_hint.go's. Tasks 7, 8 and 10 of plan 3a-2 add the rest.
var interactActions = []interactAction{
	{key: `look`, combat: true, item: lookItem, level: lookLevel},
	{key: `talk`, item: talkItem, level: talkLevel},
	{key: `consider`, combat: true, item: considerItem, level: considerLevel},
	{key: `search`, combat: true, item: searchItem},
	{key: `get`, combat: true, item: getItem, level: getLevel},
	{key: `loot`, combat: true, item: lootItem, level: lootLevel},
	{key: `corpse`, combat: true, item: corpseItem, level: corpseLevel},
	{key: `container`, item: containerItem, level: containerLevel},
	{key: `open`, item: openItem, level: openLevel},
	{key: `give`, item: giveRowItem, level: giveLevel},
	{key: `shop`, item: shopItem, level: shopLevel},
	{key: `bank`, item: bankItem},
	{key: `storage`, item: storageItem, level: storageLevel},
	{key: `craft`, item: craftItem, level: craftLevel},
	{key: `forage`, item: forageItem},
	{key: `steal`, item: stealItem, level: stealLevel},
	{key: `plant`, item: plantItem, level: plantLevel},
}

// interactScan is one build's view of the room (interactScanOf): the player,
// the room, whether they fight, and what the target selector keeps for the
// build (touch_targets.go): labels made once when first asked, each
// candidate scan, each selection, the locks and the foe list's classes. What
// the player sees is read on first use (seen), never when it is built.
type interactScan struct {
	ctx     *buttons.Context
	user    *users.UserRecord
	room    *rooms.Room
	combat  bool
	labels  map[string]string
	cands   []candEntry  // one per candKey scanned into a list (candidatesFor)
	sels    []selEntry   // one per rule name (selectFor)
	locks   []lockTarget // tkLock's locks, read once
	foeMemo []foeClass   // tkFoe's class of each thing seen, read once
	// Test-only counters: nothing reads them in the game. scans counts
	// eachCandidate passes (TestTargets_OneScanPerKind); foeReads counts the
	// foe classes read (each runs CheckPlayerHarm and HostileTo), and names
	// the labels and item names made (label, targetLabel), the two costs the
	// top build's guard pins (TestTouchGuard_TheTopBuildScansNoMore).
	// slotReads counts the worn-slot reads (buildSlotCandidates), one per
	// target type a build (TestEnchant_OneSlotReadPerTargetType).
	scans, foeReads, names, slotReads int
}

// newInteractScan is ctx's scan, reading nothing yet (interactScanOf
// memoises it for the build).
func newInteractScan(ctx *buttons.Context) *interactScan {
	return &interactScan{ctx: ctx, user: ctx.User, room: ctx.Room, combat: ctx.State == buttons.StateCombat}
}

// inState reports whether a is offered in this state: every action outside
// a fight, the D24 list in one (plan 3a-2 decision B9). Asleep never reaches
// here: the layout hides Interact's cell (cellShown, owner ruling R22).
func (s *interactScan) inState(a interactAction) bool { return !s.combat || a.combat }

// actionItems is the action level: each action that applies, keyed by its
// action so it keeps its cell while the player stays (decision A7).
func (s *interactScan) actionItems() []buttons.Item {
	items := []buttons.Item{}
	for _, a := range interactActions {
		if !s.inState(a) {
			continue
		}
		if it, ok := a.item(s); ok {
			it.Key = a.key
			items = append(items, it)
		}
	}
	return items
}

// lineFor is a line function running verb at a ref.
func lineFor(verb string) func(string) string {
	return func(ref string) string { return verb + ` ` + ref }
}

// lookAroundStep is Scout's key and step (D8; labelled Scout, owner
// 2026-12-12, the key stays as it is on the wire and never reaches a
// player): a hyphenated word no ref or room noun takes.
const lookAroundStep = `look-around`

// lookItem: a tap looks at the room; a long press opens what is here, first
// Scout (D8). The level is never empty, so the corner mark always
// shows; for a screen reader the tap still looks at the room, "Look at the
// room" first, and the long press opens the list (D30, owner 2026-12-07
// "accept it").
func lookItem(*interactScan) (buttons.Item, bool) {
	return buttons.Item{Label: `Look`, Aria: `Look at the room`, Line: `look`, LongSub: `look`}, true
}

// lookLevel is Look's long level: Scout, then what is here
// (ruleLook's pick, as selPickLevel builds it: each at the sight its look
// needs, then the room's nouns and found hidden nouns, 3n). Scout's
// own level is Scan and Track; with nothing here, Look opens them (#1044).
func lookLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	if len(rest) == 1 && rest[0] == lookAroundStep {
		items := []buttons.Item{}
		for _, it := range []buttons.Item{
			{Key: `scan`, Label: `Scan`, Aria: `Scan the ways out`, Line: `scan`},
			{Key: `track`, Label: `Track`, Aria: `Read the tracks here`, Line: `track`},
		} {
			// In a fight, the registry's own flag (H14), as More reads it.
			if s.combat && !fightAllows(it.Line) {
				continue
			}
			items = append(items, it)
		}
		return buttons.LevelFace{Items: items}, true
	}
	if len(rest) != 0 {
		return buttons.LevelFace{}, false
	}
	items := []buttons.Item{{Key: lookAroundStep, Label: `Scout`, Aria: `Scout: scan or track`, Opens: true, Sub: lookAroundStep, Group: true}}
	if here, ok := s.selPickLevel(nil, s.selectFor(ruleLook), ruleLook.verb); ok {
		items = append(items, here.Items...)
	}
	return buttons.LevelFace{Items: items}, true
}

// talkItem: one NPC talks at once, several pick (7.1).
func talkItem(s *interactScan) (buttons.Item, bool) {
	return s.selTapItem(s.selectFor(ruleTalk), `talk`, `Talk`, ruleTalk.verb)
}

// talkLevel picks whom to talk to.
func talkLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	return s.selPickLevel(rest, s.selectFor(ruleTalk), ruleTalk.verb)
}

// considerItem: one creature at once, several pick. The button reads "Cons"
// so it fits one line (owner 2026-11-30); a screen reader hears "Consider".
func considerItem(s *interactScan) (buttons.Item, bool) {
	it, ok := s.selTapItem(s.selectFor(ruleConsider), `consider`, `Cons`, ruleConsider.verb)
	if ok && it.Aria == `` {
		it.Aria = `Consider`
	}
	return it, ok
}

// considerLevel picks what to consider.
func considerLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	return s.selPickLevel(rest, s.selectFor(ruleConsider), ruleConsider.verb)
}

// searchItem searches the room, always.
func searchItem(*interactScan) (buttons.Item, bool) {
	return buttons.Item{Label: `Search`, Aria: `Search the room`, Line: `search`}, true
}
