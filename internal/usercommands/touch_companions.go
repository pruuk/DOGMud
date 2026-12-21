package usercommands

import (
	"strconv"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
)

// More > Companions (spec 3b section 2 and its 2026-12-12 amendment, plan
// 3b-1b): every companion the player has, wherever it is ("List all"), one
// button each, opening Look, its auto-assist toggle and Dismiss. Each line
// names the companion as Character.GetCompanion finds it (companionRef).
// Its level path and every press check carry companionKey, so a path or a
// press built before the list changed is refused, never run on another
// (holdsCompanion, assistIs). Renaming takes free text and stays typed.
// Asleep the group is hidden (moreGroupShown).

// companionsItem opens Companions while the player has a companion.
func companionsItem(s *interactScan) (buttons.Item, bool) {
	if len(s.user.Character.Companions) == 0 {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: `Companions`, Aria: `Your companions`, Opens: true, Sub: buttons.GroupCompanions}, true
}

// companionRef is the name that finds c.Companions[i] by the command's own
// lookup (GetCompanion, #865 with N. counting) and its N: the name, or
// "N.<name>" when an earlier companion answers to it first. ok false when
// no form finds it, and the deck then drops that companion's button: a
// name holding '#' would read as GetMatchNumber's "name#N" and find
// another. Shipped names cannot do that: no mob template's name holds '#',
// and a nickname is letters only.
func companionRef(c *characters.Character, i int) (ref string, n int, ok bool) {
	name := c.Companions[i].Name
	for n = 1; n <= len(c.Companions); n++ {
		ref = name
		if n > 1 {
			ref = strconv.Itoa(n) + `.` + name
		}
		if c.GetCompanion(ref) == &c.Companions[i] {
			return ref, n, true
		}
	}
	return ``, 0, false
}

// holdsCompanion is a companion button's press check (B31): the list is
// as it was built, so the line's ref (companionRef, a function of the
// list) still finds this record. A press after any companion left is
// refused, never run on another: GetCompanion falls back to a close match
// ("spirit wolf" finds a Spirit Wolfhound once the wolf is gone), and a
// twin can equal the one that left in every field.
func holdsCompanion(key string) func(*buttons.Context) bool {
	return func(ctx *buttons.Context) bool {
		_, ok := companionAt(ctx.User.Character, key)
		return ok
	}
}

// assistIs is an Assist button's press check: holdsCompanion, and the
// companion's auto-assist is still on (or off), so a late tap never flips
// it back.
func assistIs(key string, on bool) func(*buttons.Context) bool {
	return func(ctx *buttons.Context) bool {
		c := ctx.User.Character
		i, ok := companionAt(c, key)
		return ok && c.Companions[i].AutoAssist == on
	}
}

// companionsLevel is Companions' level: one button per companion in the
// player's own list order, twins numbered " #N" as look numbers them (D19);
// under one (its companionKey), companionActions. Each is a group of what
// that companion can be told, so with one companion Companions opens its
// actions at once (#1044).
func companionsLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	c := s.user.Character
	switch len(rest) {
	case 0:
		names := map[string]int{}
		for i := range c.Companions {
			names[c.Companions[i].Name]++
		}
		lf := buttons.LevelFace{}
		for i := range c.Companions {
			ref, n, ok := companionRef(c, i)
			if !ok {
				continue
			}
			ci := &c.Companions[i]
			label := ci.Name
			if names[ci.Name] > 1 {
				label += ` #` + strconv.Itoa(n)
			}
			key := companionKey(c, i)
			lf.Items = append(lf.Items, buttons.Item{Key: `companion:` + ref, Label: label,
				Aria: label + `: ` + actionWords(companionActions(ci, ref, key, s.combat)), Opens: true, Sub: key,
				Holds: holdsCompanion(key), Group: true})
		}
		return lf, len(lf.Items) > 0
	case 1:
		i, ok := companionAt(c, rest[0])
		if !ok {
			return buttons.LevelFace{}, false
		}
		ref, _, ok := companionRef(c, i)
		if !ok {
			return buttons.LevelFace{}, false
		}
		return companionActions(&c.Companions[i], ref, rest[0], s.combat), true
	}
	return buttons.LevelFace{}, false
}

// actionWords names a companion level's actions for its list button's
// aria, from the level itself ("look, assist, dismiss"), so the aria never
// names an action the level leaves out.
func actionWords(lf buttons.LevelFace) string {
	words := make([]string, 0, len(lf.Items))
	for _, it := range lf.Items {
		word, _, _ := strings.Cut(it.Label, `:`)
		words = append(words, strings.ToLower(word))
	}
	return strings.Join(words, `, `)
}

// companionActions is one companion's level: Look, Assist by its state
// (keyed by what its press does, "assist on" or "assist off", as Hood and
// Unhood are, so a press that outlived a state change finds no item of its
// key in the rebuilt level and is never run as the other), and Dismiss
// unless dismiss would refuse (dismissRefused) or the player is fighting (fightAllows: dismiss asks first, and no question opens in a
// fight), each line naming the companion by ref and each press bound to
// key. Dismiss's line opens dismiss's own yes/no question, which the deck
// shows as choice buttons. The level stays open, so Assist relabels in
// place; once a dismiss went through, the rebuild finds the list changed,
// companionAt refuses the path, and the deck goes back one step
// (buttons.RefreshStay, owner 2026-12-21): to the Companions list, or past
// it to More when one or none is left (since a list of one is skipped on
// the way in). In play Dismiss's question takes the deck first (a state
// change), so that rebuild only runs when the level outlived the question.
func companionActions(ci *characters.CompanionInfo, ref, key string, fighting bool) buttons.LevelFace {
	held := holdsCompanion(key)
	assist := buttons.Item{Key: `assist on`, Label: `Assist: off`,
		Aria: ci.Name + `'s auto-assist is off. Turn it on`, Line: `companion ` + ref + ` assist on`}
	if ci.AutoAssist {
		assist = buttons.Item{Key: `assist off`, Label: `Assist: on`,
			Aria: ci.Name + `'s auto-assist is on. Turn it off`, Line: `companion ` + ref + ` assist off`}
	}
	assist.Holds = assistIs(key, ci.AutoAssist)
	lf := buttons.LevelFace{Stay: true, Items: []buttons.Item{
		{Key: `look`, Label: `Look`, Aria: `Look at ` + ci.Name, Line: `companion ` + ref, Holds: held},
		assist,
	}}
	if !dismissRefused(ci) && (!fighting || fightAllows(`dismiss`)) {
		lf.Items = append(lf.Items, buttons.Item{Key: `dismiss`, Label: `Dismiss`, Aria: `Dismiss ` + ci.Name,
			Line: `dismiss ` + ref, Holds: held})
	}
	return lf
}
