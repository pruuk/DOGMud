package buttons

import (
	"slices"
	"strconv"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/rooms"
)

// tCells are the T's six cells, named by their directions.
var tCells = []string{CellUp, CellNorth, CellDown, CellWest, CellSouth, CellEast}

// BuildTop builds ctx's top level, the Char.Buttons payload (spec sections 5
// and 6), on the client's grid: the T and the other-exits button in the
// states that move, then each role and shortcut cell a provider fills.
// With no provider registered only the movement cells show (decision A1 of
// plan 3a-1). No room, no deck or a grid the layouts do not know gives an
// empty top.
func BuildTop(ctx *Context) Top {
	top := Top{State: ctx.State, Top: []Button{}}
	if ctx.Room == nil || GridOf(ctx.Deck) == GridNone {
		return top
	}
	top.Top = append(top.Top, moveButtons(ctx)...)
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
// the source of their states and of the other-exits list.
func moveButtons(ctx *Context) []Button {
	known := rooms.KnownExitsAt(ctx.Room, ctx.User.Character, ctx.Sight())
	deck, _ := rooms.ForDeck(known, ctx.User.UserId)
	ways := map[string]bool{}
	others := false
	for _, ke := range deck.Exits {
		if _, t := fixedIds[ke.Name]; t {
			ways[ke.Name] = true
		} else {
			others = true
		}
	}
	out := []Button{}
	for _, dir := range tCells {
		idx, ok := CellIndex(ctx.Deck, dir)
		if !ok || !cellShown(ctx.State, dir) {
			continue
		}
		b := Button{Id: fixedIds[dir], Cell: idx, Label: dir, Aria: `Go ` + dir, Kind: KindMove, Home: HomeFixed}
		if !known.Dark && !ways[dir] {
			b.Dim = true
			b.Aria = `No way ` + dir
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
	b := Button{Cell: idx, Label: face.Label, Aria: face.Aria, Icon: face.Icon, Kind: KindCommand, Home: HomeFixed,
		Dim: face.Dim, Long: face.Long || face.LongOpens, Opens: face.Opens, LongOpens: face.LongOpens}
	if b.Aria == `` {
		b.Aria = b.Label
	}
	if shortcut {
		b.Home = HomeShortcut
		b.Id = ShortcutId(uid, slot, face.Key)
	} else {
		b.Id = RoleId(uid, slot)
	}
	return b, true
}

// Signature is top's content as one comparable string, reset left out: the
// watcher sends Char.Buttons only when it changes. It keeps the ids, where
// the spec says content without ids (decision A3): at the top an id changes
// only with its content, so dropping them would hide new content that kept
// its label.
func Signature(top Top) string {
	var b strings.Builder
	// Every string is quoted: provider text may hold the separators, and a
	// quoted string cannot run into its neighbour.
	b.WriteString(strconv.Quote(top.State))
	flag := func(on bool) {
		if on {
			b.WriteByte('1')
		} else {
			b.WriteByte('0')
		}
	}
	for _, btn := range top.Top {
		b.WriteString("\n")
		b.WriteString(strconv.Quote(btn.Id))
		b.WriteByte('|')
		b.WriteString(strconv.Itoa(btn.Cell))
		for _, s := range []string{btn.Label, btn.Aria, btn.Icon, btn.Kind, btn.Home} {
			b.WriteByte('|')
			b.WriteString(strconv.Quote(s))
		}
		b.WriteByte('|')
		flag(btn.Dim)
		flag(btn.Long)
		flag(btn.Opens)
		flag(btn.LongOpens)
	}
	return b.String()
}
