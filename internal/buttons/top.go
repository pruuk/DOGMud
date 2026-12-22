package buttons

import (
	"slices"
	"strconv"
	"sync"

	"github.com/GoMudEngine/GoMud/internal/rooms"
)

// tCells are the T's six cells, named by their directions. It is an array,
// so len(tCells) is a constant that sizes moveButtons' per-cell flags.
var tCells = [...]string{CellUp, CellNorth, CellDown, CellWest, CellSouth, CellEast}

// topSlots are the provider cells BuildTop asks, in order: the roles, the
// asleep Hint cell (Interact's place, which Interact leaves asleep, plan
// 3b-1a M1), row 5's shortcut cells, then the combat cells (plan 3c K1).
// Stand's cell and Cancel's acting cell are asked apart, first
// (forwardButton), since they decide whether the other-exits button shows
// (K11, plan 3e M9).
var topSlots = slices.Concat(Roles, []string{CellHint}, shortcutCells, combatCells)

// topCap is the most buttons a top can hold: the T, the other-exits cell (or
// the acting cell in its place) and every provider cell but the asleep Hint
// cell, which shows only where Interact does not (cellShown), so the two
// never take a slot each. BuildTop sizes its slice to it once.
var topCap = len(tCells) + 1 + len(topSlots) - 1

// goArias and noWayArias are each T cell's aria when it leads somewhere and
// when it does not, built once rather than on every build.
var goArias, noWayArias = func() (map[string]string, map[string]string) {
	goA, noA := map[string]string{}, map[string]string{}
	for _, dir := range tCells {
		goA[dir], noA[dir] = `Go `+dir, `No way `+dir
	}
	return goA, noA
}()

// BuildTop builds ctx's top level, the Char.Buttons payload (spec sections 5
// and 6), on the client's grid. It first ends the player's fight record
// when they are out of a fight (plan 3c K19). In a choice state (prompt,
// pages, dialogue) it is the player's answers (choiceTop, plan 3f); that
// top's Top slice is the one cached for the owner, shared by every build, so
// a caller treats it as read-only and clones a button before changing it.
// Otherwise it is the T and the other-exits button in the states that move
// (Stand's cell, or else Cancel's acting cell, in the other-exits cell's
// place while its provider shows a face: K11, plan 3e M9), then each role, shortcut and combat cell a provider
// fills; with no provider registered only the movement cells show (decision
// A1 of plan 3a-1). No room, no deck or a grid the layouts do not know gives
// an empty top.
func BuildTop(ctx *Context) Top {
	if ctx.User != nil && (ctx.User.Character == nil || !ctx.User.Character.IsInCombat()) {
		EndFight(ctx.User.UserId)
	}
	top := Top{State: ctx.State, Top: []Button{}}
	if ctx.Room == nil || GridOf(ctx.Deck) == GridNone {
		return top
	}
	if isChoiceState(ctx.State) {
		return choiceTop(ctx)
	}
	forward, forwardShows := forwardButton(ctx)
	top.Top = moveButtons(ctx, make([]Button, 0, topCap), !forwardShows)
	if forwardShows {
		top.Top = append(top.Top, forward)
	}
	isWide := GridOf(ctx.Deck) == GridWide
	var wideBtns []Button
	showMore := true
	if isWide {
		wideBtns, showMore = wideTopButtons(ctx)
	} else {
		clearWideTop(ctx.User.UserId)
	}
	for _, slot := range topSlots {
		if sideShown(ctx.State, slot) {
			continue // sideButtons builds it: asked here, its id would be dropped every build (K29)
		}
		if isWide && (slot == CellContext3 || slot == CellShortcut2 || (slot == RoleMore && !showMore)) {
			continue
		}
		if b, ok := providerButton(ctx, slot); ok {
			top.Top = append(top.Top, b)
		}
	}
	if len(wideBtns) > 0 {
		top.Top = append(top.Top, wideBtns...)
	}
	slices.SortFunc(top.Top, func(a, b Button) int { return a.Cell - b.Cell })
	top.Side = sideButtons(ctx)
	return top
}

// forwardButton is the button brought forward into the other-exits cell's
// place, ok false when none is: the stand cell's getting-up move (Stand
// while the player sits or lies down out of a fight, plan 3e M9; Wake while
// asleep, plan 3b-0b), which outranks Cancel's acting cell (K11). While the
// stand cell shows, the acting cell is asked as not shown, so its last id
// is dropped and its provider is not read.
func forwardButton(ctx *Context) (Button, bool) {
	stand, ok := providerButton(ctx, CellStand)
	acting, actingOk := placedButton(ctx, CellActing, !ok && cellShown(ctx.State, CellActing))
	if ok {
		return stand, true
	}
	return acting, actingOk
}

// sideButtons are Top.Side (plan 3c O3, K29): in a state that sends the
// move cells beside the deck, each one's button as the grid would draw it
// in a fight. Nil in any other state, and when no move cell shows anything,
// so a top with nothing beside it allocates nothing more (guard 9); the
// first button found sizes the slice for all four, so it grows only once.
func sideButtons(ctx *Context) []Button {
	var side []Button
	for _, slot := range sideCells {
		if !sideShown(ctx.State, slot) {
			return nil
		}
		if b, ok := placedButton(ctx, slot, true); ok {
			if side == nil {
				side = make([]Button, 0, len(sideCells))
			}
			side = append(side, b)
		}
	}
	return side
}

// moveButtons are the T's cells and the other-exits cell (decision A2):
// each T cell carries its fixed id and is dim when no known deck exit goes
// that way (never in the dark, which offers every fixed id); the other-exits
// cell is dim when the room has no other known deck exit. Room.Info stays
// the source of their states and of the other-exits list (deckWays). The
// buttons are appended to out, which is returned; the other-exits button
// only when otherExits is true (false while Stand's cell or Cancel's acting
// cell holds its place, plan 3c K11, plan 3e M9).
func moveButtons(ctx *Context, out []Button, otherExits bool) []Button {
	ways, others, dark := deckWays(ctx)
	for i, dir := range tCells {
		idx, ok := CellIndex(ctx.Deck, dir)
		if !ok || !cellShown(ctx.State, dir) {
			continue
		}
		b := Button{Id: fixedIds[dir], Cell: idx, Label: dir, Aria: goArias[dir], Kind: KindMove, Home: HomeFixed}
		if !dark && !ways[i] {
			b.Dim = true
			b.Aria = noWayArias[dir]
		}
		out = append(out, b)
	}
	if idx, ok := CellIndex(ctx.Deck, CellOtherExits); ok && otherExits && cellShown(ctx.State, CellOtherExits) {
		b := Button{Id: RoleId(ctx.User.UserId, CellOtherExits), Cell: idx, Label: `Other exits`, Aria: `Other exits`,
			Kind: KindOtherExits, Home: HomeFixed}
		if !others {
			b.Dim = true
			b.Aria = `No other exits`
		}
		out = append(out, b)
	}
	return out
}

// deckWays reads the room's known deck exits once for ctx's player
// (Room.Info stays their source): which T directions they take, indexed as
// tCells; whether another known deck exit leaves (the other-exits cell's);
// and whether the room is dark to the player (the dark offers every fixed
// id).
func deckWays(ctx *Context) (ways [len(tCells)]bool, others, dark bool) {
	known := rooms.KnownExitsAt(ctx.Room, ctx.User.Character, ctx.Sight())
	deck, _ := rooms.ForDeck(known, ctx.User.UserId)
	for _, ke := range deck.Exits {
		if i := slices.Index(tCells[:], ke.Name); i >= 0 {
			ways[i] = true
		} else {
			others = true
		}
	}
	return ways, others, known.Dark
}

// HasOtherExits reports whether ctx's room has a known deck exit off the T
// for the player: what the other-exits button offers, and what Cancel's
// acting cell gives way to (plan 3c K11; usercommands' acting provider
// reads it).
func HasOtherExits(ctx *Context) bool {
	_, others, _ := deckWays(ctx)
	return others
}

// shortMemo is one slot's last label fitted to a cell: the label, the cell
// width it was fitted to, and ShortLabel's answer.
type shortMemo struct {
	label     string
	cellChars int
	short     string
}

var (
	// shortMemosMu guards shortMemos (a sibling of providersMu).
	shortMemosMu sync.Mutex
	// shortMemos is each slot's last fitted face label. A face label rarely
	// changes between rounds, and ShortLabel's regexp and word breaker would
	// otherwise run for every deck player each round (guard 9, cost).
	// Guarded by shortMemosMu.
	shortMemos = map[string]shortMemo{}
)

// shortFaceLabel is ShortLabel(label, cellChars) for slot's face, reusing the
// slot's last answer when the label and the cell width are the same.
func shortFaceLabel(slot, label string, cellChars int) string {
	shortMemosMu.Lock()
	defer shortMemosMu.Unlock()
	if m, ok := shortMemos[slot]; ok && m.label == label && m.cellChars == cellChars {
		return m.short
	}
	short := ShortLabel(label, cellChars)
	shortMemos[slot] = shortMemo{label: label, cellChars: cellChars, short: short}
	return short
}

// providerButton is the button slot's provider shows now on the grid: see
// placedButton, with the state's grid rule (cellShown).
func providerButton(ctx *Context, slot string) (Button, bool) {
	return placedButton(ctx, slot, cellShown(ctx.State, slot))
}

// placedButton is the button slot's provider shows now, under the slot's
// role id or its content's shortcut id, at the slot's grid cell; ok false
// when the grid has no such cell, shown is false, no provider fills it or it
// shows nothing. An empty shortcut cell's id is dropped. A special attack's
// cell is drawn plain (plan 3c O6, K21), and every button carries its slot
// on the Health tab's grid from healthSlots (0 when not there); Flee's slot
// marks its button Flee, for the Map tab (K17). sideButtons
// passes shown true for a move cell out of a fight (K29).
func placedButton(ctx *Context, slot string, shown bool) (Button, bool) {
	idx, placed := CellIndex(ctx.Deck, slot)
	return placedButtonAt(ctx, slot, idx, placed, shown)
}

// placedButtonAt builds slot's button at cell idx (shared by placedButton
// and wideTopButtons' dynamic CellContext3 placement).
func placedButtonAt(ctx *Context, slot string, idx int, placed, shown bool) (Button, bool) {
	uid := ctx.User.UserId
	shortcut := isShortcutCell(slot)
	p := providerFor(slot)
	var face Face
	ok := placed && p != nil && shown
	if ok {
		face, ok = p.Face(ctx)
	}
	if !ok {
		if shortcut || slot == CellFlee {
			dropShortcut(uid, slot)
		}
		return Button{}, false
	}
	b := Button{Cell: idx, Label: shortFaceLabel(slot, face.Label, ctx.Deck.CellChars), Aria: face.Aria, Icon: face.Icon,
		Kind: KindCommand, Home: HomeFixed, Dim: face.Dim, Long: !ctx.ScreenReader && (face.Long || face.LongOpens || face.LongTrigger), Opens: face.Opens,
		LongOpens: face.LongOpens, Health: healthSlots[ctx.State][slot], Flee: slot == CellFlee, Warn: face.Warn}
	if b.Aria == `` {
		b.Aria = face.Label // the full text (P18)
	}
	switch {
	case shortcut:
		b.Home = HomeShortcut
		b.Id = ShortcutId(uid, slot, face.Key)
		b.Plain = cellKinds[slot] == `combat-move`
	case slot == CellFlee:
		// O15: the Flee cell shows what unblocks a flee (Stand while knocked
		// down), so its id is keyed by its face, as a shortcut's is, and a
		// press on the old face is stale; its home stays fixed.
		b.Id = ShortcutId(uid, slot, face.Key)
	default:
		b.Id = RoleId(uid, slot)
	}
	return b, true
}

// Signature is top's content as one comparable string (the note, each
// button's pin, plain, Health slot, Flee mark and warn, and Side included), reset left out: the
// watcher sends Char.Buttons only when it changes. It keeps the ids, where
// the spec says content without ids (decision A3): at the top an id changes
// only with its content, so dropping them would hide new content that kept
// its label.
func Signature(top Top) string {
	// Every string is quoted: provider text may hold the separators, and a
	// quoted string cannot run into its neighbour. The quotes are appended
	// into one buffer, sized up front, because the watcher builds this for
	// every deck player each round (guard 9, cost).
	b := make([]byte, 0, 16+96*(len(top.Top)+len(top.Side)))
	b = strconv.AppendQuote(b, top.State)
	b = append(b, '|')
	b = strconv.AppendQuote(b, top.Note)
	flag := func(on bool) {
		if on {
			b = append(b, '1')
		} else {
			b = append(b, '0')
		}
	}
	button := func(btn Button) {
		b = append(b, '\n')
		b = strconv.AppendQuote(b, btn.Id)
		b = append(b, '|')
		b = strconv.AppendInt(b, int64(btn.Cell), 10)
		for _, s := range [...]string{btn.Label, btn.Aria, btn.Icon, btn.Kind, btn.Home, btn.Warn} {
			b = append(b, '|')
			b = strconv.AppendQuote(b, s)
		}
		b = append(b, '|')
		flag(btn.Dim)
		flag(btn.Long)
		flag(btn.Opens)
		flag(btn.LongOpens)
		flag(btn.Pin)
		flag(btn.Plain)
		b = append(b, '|')
		b = strconv.AppendInt(b, int64(btn.Health), 10)
		flag(btn.Flee)
	}
	for _, btn := range top.Top {
		button(btn)
	}
	if len(top.Side) > 0 {
		b = append(b, "\nside"...) // no button line starts with s: each starts with a quote
		for _, btn := range top.Side {
			button(btn)
		}
	}
	return string(b)
}
