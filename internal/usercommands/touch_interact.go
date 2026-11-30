package usercommands

import (
	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/conversation"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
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
	s := newInteractScan(ctx)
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

// interactActions are spec 7.1's rows in deck order (Hint arrives with plan
// 3b). Tasks 7, 8 and 10 of plan 3a-2 add the rest.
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

// interactScan is one build's view of the room: the player, the room,
// whether they fight, what they see, and labels made once when first asked.
type interactScan struct {
	ctx    *buttons.Context
	user   *users.UserRecord
	room   *rooms.Room
	combat bool
	seen   actions.Visible
	labels map[string]string
}

// newInteractScan reads ctx once.
func newInteractScan(ctx *buttons.Context) *interactScan {
	return &interactScan{ctx: ctx, user: ctx.User, room: ctx.Room, combat: ctx.State == buttons.StateCombat, seen: ctx.Visible()}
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

// label is how the deck names the thing ref names (D19).
func (s *interactScan) label(ref string) string {
	if s.labels == nil {
		s.labels = actions.VisibleLabels(s.user, s.room, s.seen)
	}
	if l, ok := s.labels[ref]; ok {
		return l
	}
	return ref
}

// things lists what the player sees of kind, made out at need or better.
func (s *interactScan) things(kind actions.VisibleKind, need messaging.SightDecision) []actions.VisibleThing {
	out := []actions.VisibleThing{}
	for _, th := range s.seen.Things {
		if th.Kind == kind && th.Sight <= need {
			out = append(out, th)
		}
	}
	return out
}

// lineFor is a line function running verb at a ref.
func lineFor(verb string) func(string) string {
	return func(ref string) string { return verb + ` ` + ref }
}

// cellKey is the key that keeps th's item in its cell across rebuilds
// (buttons' cell memo): its ref, so a named thing stays put as others come
// and go (guard 4), but for a figure made out only as a shape its label.
// Shapes are numbered players first (aimFigures' order), so a cell kept per
// ref would relabel when a player arrived and not when a creature did,
// telling which newcomer is a player; keyed by label, the cell holding
// "Figure #N" always holds it, whatever arrives. The item's Ref, Need and
// Line still bind the press to the figure typing "@N" or "#N" reaches
// (decision B40).
func (s *interactScan) cellKey(th actions.VisibleThing) string {
	if th.Shape() {
		return s.label(th.Ref)
	}
	return th.Ref
}

// pick is one item per thing: its label, an aria of verb and label, its
// line, bound to it at need.
func (s *interactScan) pick(things []actions.VisibleThing, need messaging.SightDecision, verb string, line func(string) string) []buttons.Item {
	items := make([]buttons.Item, 0, len(things))
	for _, th := range things {
		l := s.label(th.Ref)
		items = append(items, buttons.Item{Key: s.cellKey(th), Label: l, Aria: verb + ` ` + l, Ref: th.Ref, Need: need, Line: line(th.Ref)})
	}
	return items
}

// oneOrPick is an action that acts at once on one thing and opens a pick
// level on several (spec 7.1).
func (s *interactScan) oneOrPick(key, label, verb string, things []actions.VisibleThing, need messaging.SightDecision, line func(string) string) (buttons.Item, bool) {
	switch len(things) {
	case 0:
		return buttons.Item{}, false
	case 1:
		it := s.pick(things, need, verb, line)[0]
		it.Key, it.Label = key, label
		return it, true
	}
	return buttons.Item{Key: key, Label: label, Opens: true, Sub: key}, true
}

// pickLevel is the level a oneOrPick action opens.
func (s *interactScan) pickLevel(rest []string, things []actions.VisibleThing, need messaging.SightDecision, verb string, line func(string) string) (buttons.LevelFace, bool) {
	if len(rest) != 0 || len(things) == 0 {
		return buttons.LevelFace{}, false
	}
	return buttons.LevelFace{Items: s.pick(things, need, verb, line)}, true
}

// mobOf is the mob a "#<id>" ref names, nil for anything else. It reads the
// ref with actions.FigureRef, the one parse of a figure's ref (review M8).
func mobOf(ref string) *mobs.Mob {
	id, player, ok := actions.FigureRef(ref)
	if !ok || player {
		return nil
	}
	return mobs.GetInstance(id)
}

// awake drops the creatures that are asleep: talk refuses a sleeper
// (actions.RefuseMobIfAsleep).
func awake(things []actions.VisibleThing) []actions.VisibleThing {
	out := []actions.VisibleThing{}
	for _, th := range things {
		if m := mobOf(th.Ref); m != nil && actions.TargetAsleep(&m.Character) {
			continue
		}
		out = append(out, th)
	}
	return out
}

// lookItem: a tap looks at the room; a long press opens what is here, and
// only when something is listed there, so the corner mark never promises an
// empty level (7.1; Look around, Scan and Track, arrive with plan 3b, and
// the aria avoids 3b's "Look around").
func lookItem(s *interactScan) (buttons.Item, bool) {
	it := buttons.Item{Label: `Look`, Aria: `Look at the room`, Line: `look`}
	if len(s.lookThings()) > 0 {
		it.LongSub = `look`
	}
	return it, true
}

// lookThing is one thing Look's long level lists, at the sight its look
// needs.
type lookThing struct {
	th   actions.VisibleThing
	need messaging.SightDecision
}

// lookThings is what is here: creatures and players by name (look #N
// resolves nothing at shapes, F40), corpses at a shape, floor items and
// containers. lookItem and lookLevel read it, so the mark and the level
// agree.
func (s *interactScan) lookThings() []lookThing {
	out := []lookThing{}
	for _, th := range s.seen.Things {
		need := messaging.SightFull
		if th.Kind == actions.VisibleCorpse {
			need = messaging.SightShapes
		}
		if th.Sight > need {
			continue
		}
		out = append(out, lookThing{th: th, need: need})
	}
	return out
}

// lookLevel is Look's long level, what is here; it does not apply when
// nothing is listed.
func lookLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	things := s.lookThings()
	if len(rest) != 0 || len(things) == 0 {
		return buttons.LevelFace{}, false
	}
	lf := buttons.LevelFace{}
	for _, lt := range things {
		l := s.label(lt.th.Ref)
		lf.Items = append(lf.Items, buttons.Item{Key: s.cellKey(lt.th), Label: l, Aria: `Look at ` + l, Ref: lt.th.Ref, Need: lt.need, Line: `look ` + lt.th.Ref})
	}
	return lf, true
}

// talkThings are the creatures the player can talk to: named, awake, and
// with topics to offer by the rule the talk marker and talk read
// (conversation.TopicsFor: a dialogue file, not charmed; review I2).
func (s *interactScan) talkThings() []actions.VisibleThing {
	out := []actions.VisibleThing{}
	for _, th := range awake(s.things(actions.VisibleCreature, messaging.SightFull)) {
		if conversation.TopicsFor(mobOf(th.Ref)) != nil {
			out = append(out, th)
		}
	}
	return out
}

// talkItem: one NPC talks at once, several pick (7.1).
func talkItem(s *interactScan) (buttons.Item, bool) {
	return s.oneOrPick(`talk`, `Talk`, `Talk to`, s.talkThings(), messaging.SightFull, lineFor(`talk`))
}

// talkLevel picks whom to talk to.
func talkLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	return s.pickLevel(rest, s.talkThings(), messaging.SightFull, `Talk to`, lineFor(`talk`))
}

// considerThings are what the player can consider (consider aims by sight,
// F42): at clear sight the creatures, as spec 7.1 says; below it every
// figure, players included, in VisibleHere's order, so the labels are
// VisibleLabels' one "Figure #N" numbering. A player and a creature look
// alike as shapes, so leaving players out there would tell the player which
// figure is a creature; typed consider accepts a player too
// (internal/usercommands/consider.go:37-38, ResolveTargetActor; and
// aimIdForm takes "@N" at shapes, internal/actions/sight_aim.go:147-153).
// Decision B40.
func (s *interactScan) considerThings() []actions.VisibleThing {
	out := []actions.VisibleThing{}
	for _, th := range s.seen.Things {
		switch {
		case th.Kind == actions.VisibleCreature && th.Sight <= messaging.SightShapes:
			out = append(out, th)
		case th.Kind == actions.VisiblePlayer && th.Sight == messaging.SightShapes:
			out = append(out, th)
		}
	}
	return out
}

// considerItem: one creature at once, several pick. The button reads "Cons"
// so it fits one line (owner 2026-11-30); a screen reader hears "Consider".
func considerItem(s *interactScan) (buttons.Item, bool) {
	it, ok := s.oneOrPick(`consider`, `Cons`, `Consider`, s.considerThings(), messaging.SightShapes, lineFor(`consider`))
	if ok && it.Aria == `` {
		it.Aria = `Consider`
	}
	return it, ok
}

// considerLevel picks what to consider.
func considerLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	return s.pickLevel(rest, s.considerThings(), messaging.SightShapes, `Consider`, lineFor(`consider`))
}

// searchItem searches the room, always.
func searchItem(*interactScan) (buttons.Item, bool) {
	return buttons.Item{Label: `Search`, Aria: `Search the room`, Line: `search`}, true
}
