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

// topCap is the most buttons a top can hold: the T, the other-exits cell,
// the roles and the shortcut cells. BuildTop sizes its slice to it once.
var topCap = len(tCells) + 1 + len(Roles) + len(shortcutCells)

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
// and 6), on the client's grid. In a choice state (prompt, pages, dialogue)
// it is the player's answers (choiceTop, plan 3f); that top's Top slice is
// the one cached for the owner, shared by every build, so a caller treats it
// as read-only and clones a button before changing it. Otherwise it is the T and
// the other-exits button in the states that move, then each role and
// shortcut cell a provider fills; with no provider registered only the
// movement cells show (decision A1 of plan 3a-1). No room, no deck or a grid
// the layouts do not know gives an empty top.
func BuildTop(ctx *Context) Top {
	top := Top{State: ctx.State, Top: []Button{}}
	if ctx.Room == nil || GridOf(ctx.Deck) == GridNone {
		return top
	}
	if isChoiceState(ctx.State) {
		return choiceTop(ctx)
	}
	top.Top = moveButtons(ctx, make([]Button, 0, topCap))
	for _, slot := range slices.Concat(Roles, shortcutCells) {
		if b, ok := providerButton(ctx, slot); ok {
			top.Top = append(top.Top, b)
		}
	}
	slices.SortFunc(top.Top, func(a, b Button) int { return a.Cell - b.Cell })
	return top
}

// moveButtons are the T's cells and the other-exits cell (decision A2):
// each T cell carries its fixed id and is dim when no known deck exit goes
// that way (never in the dark, which offers every fixed id); the other-exits
// cell is dim when the room has no other known deck exit. Room.Info stays
// the source of their states and of the other-exits list. The buttons are
// appended to out, which is returned.
func moveButtons(ctx *Context, out []Button) []Button {
	known := rooms.KnownExitsAt(ctx.Room, ctx.User.Character, ctx.Sight())
	deck, _ := rooms.ForDeck(known, ctx.User.UserId)
	var ways [len(tCells)]bool // indexed as tCells
	others := false
	for _, ke := range deck.Exits {
		if i := slices.Index(tCells[:], ke.Name); i >= 0 {
			ways[i] = true
		} else {
			others = true
		}
	}
	for i, dir := range tCells {
		idx, ok := CellIndex(ctx.Deck, dir)
		if !ok || !cellShown(ctx.State, dir) {
			continue
		}
		b := Button{Id: fixedIds[dir], Cell: idx, Label: dir, Aria: goArias[dir], Kind: KindMove, Home: HomeFixed}
		if !known.Dark && !ways[i] {
			b.Dim = true
			b.Aria = noWayArias[dir]
		}
		out = append(out, b)
	}
	if idx, ok := CellIndex(ctx.Deck, CellOtherExits); ok && cellShown(ctx.State, CellOtherExits) {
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

// providerButton is the button slot's provider shows now, under the slot's
// role id or its content's shortcut id; ok false when the grid has no such
// cell, the state does not show it, no provider fills it or it shows
// nothing. An empty shortcut cell's id is dropped.
func providerButton(ctx *Context, slot string) (Button, bool) {
	uid := ctx.User.UserId
	shortcut := isShortcutCell(slot)
	idx, placed := CellIndex(ctx.Deck, slot)
	p := providerFor(slot)
	var face Face
	ok := placed && p != nil && cellShown(ctx.State, slot)
	if ok {
		face, ok = p.Face(ctx)
	}
	if !ok {
		if shortcut {
			dropShortcut(uid, slot)
		}
		return Button{}, false
	}
	b := Button{Cell: idx, Label: shortFaceLabel(slot, face.Label, ctx.Deck.CellChars), Aria: face.Aria, Icon: face.Icon,
		Kind: KindCommand, Home: HomeFixed, Dim: face.Dim, Long: face.Long || face.LongOpens, Opens: face.Opens,
		LongOpens: face.LongOpens}
	if b.Aria == `` {
		b.Aria = face.Label // the full text (P18)
	}
	if shortcut {
		b.Home = HomeShortcut
		b.Id = ShortcutId(uid, slot, face.Key)
	} else {
		b.Id = RoleId(uid, slot)
	}
	return b, true
}

// Signature is top's content as one comparable string (the note and each
// button's pin included), reset left out: the
// watcher sends Char.Buttons only when it changes. It keeps the ids, where
// the spec says content without ids (decision A3): at the top an id changes
// only with its content, so dropping them would hide new content that kept
// its label.
func Signature(top Top) string {
	// Every string is quoted: provider text may hold the separators, and a
	// quoted string cannot run into its neighbour. The quotes are appended
	// into one buffer, sized up front, because the watcher builds this for
	// every deck player each round (guard 9, cost).
	b := make([]byte, 0, 16+96*len(top.Top))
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
	for _, btn := range top.Top {
		b = append(b, '\n')
		b = strconv.AppendQuote(b, btn.Id)
		b = append(b, '|')
		b = strconv.AppendInt(b, int64(btn.Cell), 10)
		for _, s := range [...]string{btn.Label, btn.Aria, btn.Icon, btn.Kind, btn.Home} {
			b = append(b, '|')
			b = strconv.AppendQuote(b, s)
		}
		b = append(b, '|')
		flag(btn.Dim)
		flag(btn.Long)
		flag(btn.Opens)
		flag(btn.LongOpens)
		flag(btn.Pin)
	}
	return string(b)
}
