package usercommands

import (
	"strings"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/skills"
)

// The touch deck's More button (#779, spec 3 section 7.5, spec 3b section
// 2): a level of groups, each shown only when it holds something. Plan
// 3b-1a builds Stealth and Help; 3b-1b adds Companions, Recover and People;
// 3b-2 Character. This provider builds every group in every state; asleep,
// buttons filters the room groups out of the level after the build
// (moreGroupShown).

// init registers More's provider.
func init() { buttons.Register(moreProvider{}) }

// moreProvider fills the More role.
type moreProvider struct{}

// Slot is the More role.
func (moreProvider) Slot() string { return buttons.RoleMore }

// Kind is empty: More is a role.
func (moreProvider) Kind() string { return `` }

// Face opens the group level in every state; it reads nothing (guard 9).
func (moreProvider) Face(*buttons.Context) (buttons.Face, bool) {
	return buttons.Face{Label: `More`, Opens: true}, true
}

// Line runs nothing: More only opens.
func (moreProvider) Line(*buttons.Context, bool) (string, bool) { return ``, false }

// moreEntry is one item of a group: its key (its cell, and the step of the
// level it opens), the commands it may run (verbs; TestMore_EveryVerbIsACommand),
// its button now, and the level it opens (nil for none).
type moreEntry struct {
	key   string
	verbs []string
	item  func(s *interactScan) (buttons.Item, bool)
	level func(s *interactScan, rest []string) (buttons.LevelFace, bool)
}

// moreGroup is one group of More's level.
type moreGroup struct {
	key, label string
	entries    []moreEntry
}

// moreGroups in the approved mockup's order (H26).
var moreGroups = []moreGroup{
	{key: buttons.GroupStealth, label: `Stealth`, entries: []moreEntry{
		{key: `sneak`, verbs: []string{`sneak`}, item: sneakItem},
		{key: `shadow`, verbs: []string{`shadow`}, item: shadowItem, level: shadowLevel},
		{key: `hood`, verbs: []string{`hood`, `unhood`}, item: hoodItem},
	}},
	{key: buttons.GroupHelp, label: `Help`, entries: []moreEntry{
		{key: `hint`, verbs: []string{`hint`}, item: hintHelpItem},
		{key: `help`, verbs: []string{`help`}, item: helpItem},
	}},
}

// fightAllows reports whether a fight offers the command verb: the
// registry's own flag (H14), the one source typed play reads too.
func fightAllows(verb string) bool {
	acc, ok := userCommands[verb]
	return ok && acc.AllowedInCombat
}

// entryItem is e's item now; in a fight only when the command it runs (its
// line's verb, or for an item that opens, the entry's verb) is allowed there.
func (e moreEntry) entryItem(s *interactScan) (buttons.Item, bool) {
	it, ok := e.item(s)
	if !ok {
		return buttons.Item{}, false
	}
	verb := e.verbs[0]
	if it.Line != `` {
		verb, _, _ = strings.Cut(it.Line, ` `)
	}
	if s.combat && !fightAllows(verb) {
		return buttons.Item{}, false
	}
	if it.Key == `` {
		it.Key = e.key
	}
	return it, true
}

// items is g's items now.
func (g moreGroup) items(s *interactScan) []buttons.Item {
	out := []buttons.Item{}
	for _, e := range g.entries {
		if it, ok := e.entryItem(s); ok {
			out = append(out, it)
		}
	}
	return out
}

// aria is g's button for a screen reader: "<Group>: " and the labels of the
// items shown now, lower-cased.
func (g moreGroup) aria(shown []buttons.Item) string {
	names := make([]string, 0, len(shown))
	for _, it := range shown {
		names = append(names, strings.ToLower(it.Label))
	}
	return g.label + `: ` + strings.Join(names, `, `)
}

// Level is the group level (empty path), a group's items, or an entry's own
// level (Shadow's pick).
func (moreProvider) Level(ctx *buttons.Context, d buttons.Descriptor) (buttons.LevelFace, bool) {
	if d.Long || ctx == nil || ctx.User == nil || ctx.Room == nil {
		return buttons.LevelFace{}, false
	}
	s := interactScanOf(ctx)
	if len(d.Path) == 0 {
		items := []buttons.Item{}
		for _, g := range moreGroups {
			if shown := g.items(s); len(shown) > 0 {
				items = append(items, buttons.Item{Key: g.key, Label: g.label, Aria: g.aria(shown), Opens: true, Sub: g.key})
			}
		}
		return buttons.LevelFace{Items: items}, true
	}
	for _, g := range moreGroups {
		if g.key != d.Path[0] {
			continue
		}
		if len(d.Path) == 1 {
			items := g.items(s)
			return buttons.LevelFace{Items: items}, len(items) > 0
		}
		for _, e := range g.entries {
			if e.key != d.Path[1] || e.level == nil {
				continue
			}
			if _, ok := e.entryItem(s); !ok {
				return buttons.LevelFace{}, false
			}
			return e.level(s, d.Path[2:])
		}
	}
	return buttons.LevelFace{}, false
}

// sneakItem: Skullduggery 1 (Sneak's own gate, H15).
func sneakItem(s *interactScan) (buttons.Item, bool) {
	if !s.thief() {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: `Sneak`, Aria: `Sneak into hiding`, Line: `sneak`}, true
}

// shadowItem: Skullduggery 3 and someone seen to shadow; it opens the pick.
func shadowItem(s *interactScan) (buttons.Item, bool) {
	if s.user.Character.GetSkillLevel(skills.Skullduggery) < 3 || len(s.selectFor(ruleShadow).list) == 0 {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: `Shadow`, Aria: `Shadow someone`, Opens: true, Sub: `shadow`}, true
}

// shadowLevel picks whom to shadow.
func shadowLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	return s.selPickLevel(rest, s.selectFor(ruleShadow), ruleShadow.verb)
}

// hoodItem: a worn hooded lantern (P25), Hood or Unhood by its state. Holds
// refuses a press once the state changed, so a stale Hood never unhoods.
func hoodItem(s *interactScan) (buttons.Item, bool) {
	recs, refusal := lanternHood(s.user.Character)
	if refusal != `` {
		return buttons.Item{}, false
	}
	hooded := recs[0].Hooded
	it := buttons.Item{Key: `hood`, Label: `Hood`, Aria: `Hood your lantern`, Line: `hood`}
	if hooded {
		it = buttons.Item{Key: `unhood`, Label: `Unhood`, Aria: `Unhood your lantern`, Line: `unhood`}
	}
	it.Holds = func(c *buttons.Context) bool {
		now, refusal := lanternHood(c.User.Character)
		return refusal == `` && now[0].Hooded == hooded
	}
	return it, true
}

// hintHelpItem: Hint's fixed home, always (D7).
func hintHelpItem(*interactScan) (buttons.Item, bool) {
	return hintButton(), true
}

// helpItem: the help index.
func helpItem(*interactScan) (buttons.Item, bool) {
	return buttons.Item{Label: `Help`, Aria: `Help topics`, Line: `help`}, true
}
