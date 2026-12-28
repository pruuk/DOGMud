package buttons

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/ansitags"
)

// MaxDepth is the deepest level under a top-level button for normal tap
// navigation (R10: three levels, counted from the button pressed).
const MaxDepth = 3

// MaxLongDepth is the deepest level permitted strictly for a leaf-only
// LongSub picker opened from an item at MaxDepth (e.g. Shop > Buy > item
// quantity picker, #1097). Items inside a MaxLongDepth level may not open
// any deeper level.
const MaxLongDepth = MaxDepth + 1

// Face is what a role or shortcut cell shows now.
type Face struct {
	Label       string
	Aria        string // the screen reader's words; Label when empty
	Icon        string
	Dim         bool // never from per-round busy state (P19)
	Long        bool // the corner mark: a long press does more
	Opens       bool // a tap opens a level
	LongOpens   bool // a long press opens a level; else it runs Line(ctx, true) or LongTrigger(ctx)
	LongTrigger bool // a long press creates a server-owned trigger via LongTriggerProvider (mutually exclusive with LongOpens)
	// Key names a shortcut's content (the buff, the potion, the move); new
	// content gets a new id (ShortcutId). Ignored for a role.
	Key string
	// Warn is the Button's warn: why the client draws the hazard edge
	// ("position", plan 3e E8); empty for none.
	Warn string
}

// ItemFace names the item a button stands for, for the client's item icon
// (the inventory panel's itemIconURL / itemIconSVG) and its count badge.
// Count 1 draws no badge. Mark is inventory's words that tell a split stack
// apart ("quest gear", "turned"); empty for none.
type ItemFace struct {
	Name    string `json:"name"`
	Type    string `json:"type"`
	Subtype string `json:"subtype"`
	Count   int    `json:"count"`
	Mark    string `json:"mark,omitempty"`
}

// Item is one button of a level, bound to the one object it names.
type Item struct {
	// Key keeps the item's cell across rebuilds (Ref when empty, then Label).
	Key   string
	Label string
	Aria  string // Label when empty
	// AriaNote is trailing context (such as " (you lack the materials)")
	// appended to the built Button's Aria after any #N clash number (#1007).
	AriaNote string
	Icon     string
	Item     *ItemFace // the item the button stands for; nil for none (sent as the Button's item)
	Dim      bool
	Warn     string // the Button's warn: why the hazard edge is drawn; empty for none
	Home     string // HomeFixed when empty; HomeShortcut for a brought-forward item (P11)
	// Kind names the shortcut provider a brought-forward item stands for
	// (D7: a brought-forward Hint item is "hint"). Required when Home is
	// HomeShortcut and then from ShortcutKinds; empty on any other item. It
	// is never sent (the spec's Button object has no field for it). A level
	// breaking either rule panics as it builds (checkItem).
	Kind string
	// Ref is the object the item names (an actions.VisibleThing's Ref),
	// checked present and seen at Need when it is pressed; "" names no room
	// object (a spell, a recipe).
	Ref  string
	Need messaging.SightDecision // SightFull: named only (Talk); SightShapes: a shape will do
	Line string                  // the typed line a press runs; when paired with Opens, also queued on Open (#1102)
	// Opens makes a tap open the deeper level named by Sub.
	Opens bool
	Sub   string
	// LongSub makes a long press open the deeper level it names (spec 7.1:
	// Look's "what is here", Craft's recipes); the button then carries the
	// corner mark. An item never both opens on a tap and has a LongSub
	// (checkItem). On a screen reader connection buildLevel folds it (D30):
	// its tap opens this level, whose first item is the item's own tap.
	LongSub string
	// Trigger makes a tap create a server-owned sourced trigger directly (plan
	// 3g-3, spec §10.3/D30) instead of queueing a typed command. Mutually
	// exclusive with Opens and Line.
	Trigger *users.UserTrigger
	// LongTrigger makes a long press create a server-owned sourced trigger
	// directly (plan 3g-3, spec §10.2: Interact > Corpse). Mutually exclusive
	// with LongSub; suppressed centrally when ctx.ScreenReader is true (D30).
	LongTrigger *users.UserTrigger
	// Holds is the press-time check for an object Visible does not list (a
	// carried item, a container's content, a recipe): nil means none. Press
	// and Open refuse the item, as stale, when it reports false. It reads
	// the fresh ctx it is given, never state captured at build (B31).
	Holds func(*Context) bool
	// Group marks an item whose level only groups actions: it asks for no
	// person, item or other thing. A group holding one option is replaced by
	// it, and a level whose only item is a group opens that group instead
	// (#1044, rollup.go). Leave it unset on a menu that asks which one: that
	// is a decision of its own, even with one choice (owner, 2026-12-18).
	Group bool
	// via is the steps from the level this item is drawn in down to the
	// level it came from, when rollUp brought it up; nil otherwise.
	via []step
	// cell is the key of the group whose place a rolled-up item took, so it
	// keeps the group's cell; empty otherwise (cellKey).
	cell string
}

// LevelFace is what a provider builds for one level.
type LevelFace struct {
	Items []Item
	Stay  bool   // a press keeps the level open, rebuilt after its line ran (P1)
	Step  string // optional refreshed last path step for Stay rebuilds (cloned into Descriptor.Path)
	Title string // optional canonical title for this level's Back label (cloned into Descriptor.Titles, #1102)
}

// Descriptor names one level: the slot whose button opened the chain,
// whether that was a long press, and the item steps below it. Titles holds
// the label of each button that opened a level in the chain, so Back can
// name where it goes. Back rebuilds a parent from its descriptor with the
// data of the moment (section 6).
type Descriptor struct {
	Slot string
	// Key is the content key of the shortcut cell that opened the chain, ""
	// for a role. A rebuild is stale once the cell shows other content.
	Key    string
	Long   bool
	Path   []string
	Titles []string
	// passed has one entry per Path step: true when the level holding that
	// step was rolled up or skipped, so never shown (rollup.go; backOf reads
	// it). Nil on a descriptor written without it: none was.
	passed []bool
	// TopDepth is the Path length that acts as the first level below the top
	// deck (0 for a normal role/shortcut; len(openedPath) for a wide-deck
	// promoted More group or flattened sub-menu). backOf stops once
	// len(d.Path) <= d.TopDepth so Back is the client's own Back to Top and
	// RefreshStay resets to Top when the level empties.
	TopDepth int
	// leafOnly is true when this level was opened from a MaxDepth item via
	// LongSub (or its screen-reader foldStep equivalent, #1097). Such a level
	// may sit at MaxLongDepth (4) and may contain only leaf items.
	leafOnly bool
}

// depth is how many levels deep d is, counted from the button pressed.
func (d Descriptor) depth() int { return len(d.Path) + 1 }

// allowedDepth is the deepest level d is allowed to sit at: MaxLongDepth for
// a leaf-only LongSub picker opened from MaxDepth, else MaxDepth (R10).
func (d Descriptor) allowedDepth() int {
	if d.leafOnly {
		return MaxLongDepth
	}
	return MaxDepth
}

// child is the descriptor of the level under d that step opens, titled for
// Back; passed is whether d itself was rolled up or skipped, never shown.
func (d Descriptor) child(step, title string, passed bool) Descriptor {
	return Descriptor{Slot: d.Slot, Key: d.Key, Long: d.Long,
		Path: append(slices.Clone(d.Path), step), Titles: append(slices.Clone(d.Titles), title),
		passed: append(slices.Clone(d.passed), passed), TopDepth: d.TopDepth}
}

// parent is the descriptor of the level above d; d must have a non-empty Path.
func (d Descriptor) parent() Descriptor {
	up := Descriptor{Slot: d.Slot, Key: d.Key, Long: d.Long,
		Path: slices.Clone(d.Path[:len(d.Path)-1]), Titles: slices.Clone(d.Titles[:len(d.Titles)-1]),
		TopDepth: d.TopDepth}
	if len(d.passed) == len(d.Path) {
		up.passed = slices.Clone(d.passed[:len(d.passed)-1])
	}
	return up
}

// key names the level for the cell memory (decision A7) and for Site, so it
// is readable in a log line. Two levels share a key only when they share
// slot, shortcut content, press and path: each string is quoted, so an empty
// step or one holding the separator still counts. Titles only name Back.
func (d Descriptor) key() string {
	press := `tap`
	if d.Long {
		press = `long`
	}
	parts := []string{strconv.Quote(d.Slot), strconv.Quote(d.Key), press}
	for _, step := range d.Path {
		parts = append(parts, strconv.Quote(step))
	}
	return strings.Join(parts, ` > `)
}

// Provider fills one top-level slot: a role (Kind "") or a shortcut cell
// (Kind from ShortcutKinds). Later plans register them (Interact in 3a-2,
// Attack in 3c and so on); 3a-1 registers none.
type Provider interface {
	Slot() string
	Kind() string
	// Face is what the cell shows now; ok false leaves it blank.
	Face(ctx *Context) (Face, bool)
	// Line is the typed line a press on the cell runs (long for a long
	// press), resolved at press time; ok false refuses the press as stale.
	// Line owes the press-time object check itself (spec section 6): the
	// object its line names is still here and seen at the sight the action
	// needs (ctx.Visible().Sees), else ok false. Press checks a level item's
	// object (Item.Ref at Item.Need) but trusts a role's or a shortcut's
	// line: it has no Ref to check.
	Line(ctx *Context, long bool) (string, bool)
	// Level builds the level d names; ok false means it no longer applies.
	Level(ctx *Context, d Descriptor) (LevelFace, bool)
}

// LongTriggerProvider is an optional interface implemented by providers whose
// Face sets LongTrigger: true (plan 3g-3, spec §10.1/§10.3). buttons.Press
// calls LongTrigger(ctx) on long press with no fallthrough to Line on miss.
type LongTriggerProvider interface {
	LongTrigger(ctx *Context) (*users.UserTrigger, bool)
}

// itemHasLongTrigger reports whether it carries an active long-press trigger
// for ctx (suppressed centrally on screen-reader connections per D30).
func itemHasLongTrigger(ctx *Context, it Item) bool {
	return (ctx == nil || !ctx.ScreenReader) && it.LongTrigger != nil
}

// FuncProvider is a Provider built from functions: a nil function shows
// nothing, runs nothing or opens nothing. The guards' probes use it, and so
// may a small provider.
type FuncProvider struct {
	SlotName  string
	KindName  string
	FaceFunc  func(*Context) (Face, bool)
	LineFunc  func(*Context, bool) (string, bool)
	LevelFunc func(*Context, Descriptor) (LevelFace, bool)
}

// Slot is the slot the provider fills.
func (f FuncProvider) Slot() string { return f.SlotName }

// Kind is the shortcut kind, empty for a role.
func (f FuncProvider) Kind() string { return f.KindName }

// Face calls FaceFunc; with none it shows nothing.
func (f FuncProvider) Face(ctx *Context) (Face, bool) {
	if f.FaceFunc == nil {
		return Face{}, false
	}
	return f.FaceFunc(ctx)
}

// Line calls LineFunc; with none it refuses the press.
func (f FuncProvider) Line(ctx *Context, long bool) (string, bool) {
	if f.LineFunc == nil {
		return ``, false
	}
	return f.LineFunc(ctx, long)
}

// Level calls LevelFunc; with none it opens nothing.
func (f FuncProvider) Level(ctx *Context, d Descriptor) (LevelFace, bool) {
	if f.LevelFunc == nil {
		return LevelFace{}, false
	}
	return f.LevelFunc(ctx, d)
}

// plainLabels is how every provider is held (Register, RegisterForTest): it
// hands on the provider's faces and levels with each Label and Aria as plain
// text. A name read from the game can carry colour tags (an item's display
// name, a corpse's hidden name, Corpse.NameAt), which the client would show
// raw. Every label and aria buttons sends, and every Back title and
// ShortLabel fit made from one, starts here, so no provider can send a tag.
type plainLabels struct {
	Provider
}

// Face is the provider's face, its text plain.
func (p plainLabels) Face(ctx *Context) (Face, bool) {
	f, ok := p.Provider.Face(ctx)
	f.Label, f.Aria = plainText(f.Label), plainText(f.Aria)
	return f, ok
}

// Level is the provider's level, each item's text plain. The provider's
// slice is copied before an item changes, so data it keeps is never edited.
func (p plainLabels) Level(ctx *Context, d Descriptor) (LevelFace, bool) {
	lf, ok := p.Provider.Level(ctx, d)
	copied := false
	for i, it := range lf.Items {
		label, aria := plainText(it.Label), plainText(it.Aria)
		if label == it.Label && aria == it.Aria {
			continue
		}
		if !copied {
			lf.Items, copied = slices.Clone(lf.Items), true
		}
		lf.Items[i].Label, lf.Items[i].Aria = label, aria
	}
	return lf, ok
}

// plainText is s without its ansitags markup, through the codebase's own
// stripper (ansitags.Parse with StripTags). Text with no tag is returned as
// it is, so the per-round top build allocates nothing for it (guard 9).
func plainText(s string) string {
	if !strings.Contains(s, `<`) {
		return s
	}
	return ansitags.Parse(s, ansitags.StripTags)
}

var (
	// providersMu guards providers.
	providersMu sync.RWMutex
	// providers is the registered provider of each slot. Guarded by providersMu.
	providers = map[string]Provider{}
)

// Register adds p for its slot, at init. A role or Flee with a kind, a
// combat cell with another kind than its own (cellKinds), a row 5 shortcut
// cell with a kind not in ShortcutKinds, any other slot, or a second
// provider for one slot panics: a wiring mistake must stop the boot.
func Register(p Provider) {
	if err := checkProvider(p); err != nil {
		panic(err)
	}
	providersMu.Lock()
	defer providersMu.Unlock()
	if _, taken := providers[p.Slot()]; taken {
		panic(fmt.Sprintf("buttons: a second provider for %q", p.Slot()))
	}
	providers[p.Slot()] = plainLabels{p}
}

// RegisterForTest puts p in its slot, replacing any provider there, and
// returns the cleanup that puts back what was there. It checks p as
// Register does. FOR TEST USE ONLY.
func RegisterForTest(p Provider) func() {
	if err := checkProvider(p); err != nil {
		panic(err)
	}
	providersMu.Lock()
	prev, had := providers[p.Slot()]
	providers[p.Slot()] = plainLabels{p}
	providersMu.Unlock()
	return func() {
		providersMu.Lock()
		defer providersMu.Unlock()
		if had {
			providers[p.Slot()] = prev
		} else {
			delete(providers, p.Slot())
		}
	}
}

// Providers is a copy of the registry by slot, for the guards.
func Providers() map[string]Provider {
	providersMu.RLock()
	defer providersMu.RUnlock()
	out := make(map[string]Provider, len(providers))
	maps.Copy(out, providers)
	return out
}

// providerFor is the provider registered for slot, nil when there is none.
func providerFor(slot string) Provider {
	providersMu.RLock()
	defer providersMu.RUnlock()
	return providers[slot]
}

// checkItem is the closed-list check for one level item (R16, guard 6): a
// shortcut item names a kind from ShortcutKinds, any other item names none,
// and its home is fixed, shortcut or empty (fixed). An item breaking it is a
// provider bug, so buildLevel panics, as ShortcutId does for a face with no
// Key; gmcp's containButtons contains it per player. It also refuses an item
// that opens both ways (B2) or names a fold step, and a group that does not
// open, which has nothing to roll up (#1044).
func checkItem(slot string, it Item) error {
	if it.Group && !it.Opens {
		return fmt.Errorf("buttons: %s level item %q is a group and opens nothing", slot, it.Label)
	}
	if it.Opens && it.LongSub != `` {
		return fmt.Errorf("buttons: %s level item %q opens on a tap and on a long press; give it one", slot, it.Label)
	}
	if it.LongSub != `` && it.LongTrigger != nil {
		return fmt.Errorf("buttons: %s level item %q sets both LongSub and LongTrigger; give it one", slot, it.Label)
	}
	if it.Trigger != nil && (it.Opens || it.Line != ``) {
		return fmt.Errorf("buttons: %s level item %q sets Trigger alongside Opens or Line", slot, it.Label)
	}
	if strings.HasPrefix(it.Sub, foldStep) || strings.HasPrefix(it.LongSub, foldStep) {
		return fmt.Errorf("buttons: %s level item %q names a step starting %q, which buttons keeps for folded levels", slot, it.Label, foldStep)
	}
	switch it.Home {
	case HomeShortcut:
		if !ShortcutKinds[it.Kind] {
			return fmt.Errorf("buttons: %s level item %q is a shortcut and needs a kind from ShortcutKinds, got %q", slot, it.Label, it.Kind)
		}
	case ``, HomeFixed:
		if it.Kind != `` {
			return fmt.Errorf("buttons: %s level item %q is not a shortcut and takes no kind, got %q", slot, it.Label, it.Kind)
		}
	default:
		return fmt.Errorf("buttons: %s level item %q has home %q, not fixed or shortcut", slot, it.Label, it.Home)
	}
	return nil
}

// checkProvider is the closed-list check Register and RegisterForTest share:
// a role and Flee take no kind (plan 3c K2); a combat move, contextual or
// acting cell takes its one kind (cellKinds); row 5's cells take a kind from
// ShortcutKinds; anything else is not a slot.
func checkProvider(p Provider) error {
	slot, kind := p.Slot(), p.Kind()
	switch {
	case slices.Contains(Roles, slot) || slot == CellFlee:
		if kind != `` {
			return fmt.Errorf("buttons: the %s role takes no shortcut kind, got %q", slot, kind)
		}
	case cellKinds[slot] != ``:
		if kind != cellKinds[slot] {
			return fmt.Errorf("buttons: cell %s takes the %q kind, got %q", slot, cellKinds[slot], kind)
		}
	case isShortcutCell(slot):
		if !ShortcutKinds[kind] {
			return fmt.Errorf("buttons: shortcut cell %s needs a kind from ShortcutKinds, got %q", slot, kind)
		}
	default:
		return fmt.Errorf("buttons: %q is not a role or a shortcut cell", slot)
	}
	return nil
}
