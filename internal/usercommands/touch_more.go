package usercommands

import (
	"maps"
	"slices"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// The touch deck's More button (#779, spec 3 section 7.5, spec 3b section
// 2, plan 3b-1a amendment M2 and M3): a level of groups and two buttons of
// its own, Hint and Help. A group shows only when it holds something. Plan
// 3b-1a builds Stealth, Hint and Help; 3b-1b Recover and Companions;
// 3b-1c-2 and 3b-1c-3 Party and People; 3b-2a Character. This provider builds every
// item in every state; asleep, buttons filters the room groups out of the level after the build
// (moreGroupShown).

// init registers More's provider.
func init() { buttons.Register(moreProvider{}) }

// moreProvider fills the More role.
type moreProvider struct{}

// Slot is the More role.
func (moreProvider) Slot() string { return buttons.RoleMore }

// Kind is empty: More is a role.
func (moreProvider) Kind() string { return `` }

// Face opens More's level in every state; it reads nothing (guard 9).
func (moreProvider) Face(*buttons.Context) (buttons.Face, bool) {
	return buttons.Face{Label: `More`, Opens: true}, true
}

// Line runs nothing: More only opens.
func (moreProvider) Line(*buttons.Context, bool) (string, bool) { return ``, false }

// moreEntry is one item of More's level or of a group: its key (its cell,
// and the step of the level it opens), the commands it may run (verbs;
// TestMore_EveryVerbIsACommand), its button now, and the level it opens
// (nil for none). An entry with group set is a group instead: labelled
// label, its button opens a level of those entries and shows while one of
// them does; its item and level are unused.
type moreEntry struct {
	key   string
	verbs []string
	item  func(s *interactScan) (buttons.Item, bool)
	level func(s *interactScan, rest []string) (buttons.LevelFace, bool)
	label string
	group []moreEntry
}

// moreTop is More's level in deck order (M2): the groups, then Hint and
// Help (owner 2026-12-12: "just nest it directly under more for now").
var moreTop = []moreEntry{
	{key: buttons.GroupCharacter, label: `Character`, group: []moreEntry{
		{key: `status`, verbs: []string{`status`}, item: personItem(statusAct)},
		{key: `skills`, verbs: []string{`skills`}, item: personItem(skillsAct)},
		{key: `cooldowns`, verbs: []string{`cooldowns`}, item: personItem(cooldownsAct)},
		{key: `mutations`, verbs: []string{`mutations`}, item: personItem(mutationsAct)},
		{key: `killstats`, verbs: []string{`killstats`}, item: personItem(killStatsAct)},
		{key: `bounties`, verbs: []string{`bounty`}, item: personItem(bountiesAct)},
		{key: `leaderboard`, verbs: []string{`leaderboard`}, item: personItem(leaderboardAct)},
	}},
	{key: buttons.GroupCompanions, verbs: []string{`companion`, `dismiss`}, item: companionsItem, level: companionsLevel},
	{key: buttons.GroupRecover, label: `Recover`, group: []moreEntry{
		{key: postureRest.key, verbs: []string{`rest`}, item: postureItem(postureRest)},
		{key: postureSleep.key, verbs: []string{`sleep`}, item: postureItem(postureSleep)},
		{key: postureStand.key, verbs: []string{`stand`}, item: postureItem(postureStand)},
		{key: postureWake.key, verbs: []string{`wake`}, item: postureItem(postureWake)},
		{key: `eat`, verbs: []string{`eat`, `drink`}, item: eatItem, level: eatLevel},
		{key: `quaff`, verbs: []string{`quaff`}, item: quaffItem, level: quaffLevel},
	}},
	{key: buttons.GroupParty, label: `Party`, group: []moreEntry{
		{key: `party`, verbs: []string{`party`}, item: personItem(partyListAct)},
		{key: `invite`, verbs: []string{`party`}, item: inviteItem, level: inviteLevel},
		{key: `accept`, verbs: []string{`party`}, item: onePartyItem(`accept`, `Accept`, `Accept the party invitation`, (*parties.Party).Invited)},
		{key: `decline`, verbs: []string{`party`}, item: onePartyItem(`decline`, `Decline`, `Decline the party invitation`, (*parties.Party).Invited)},
		{key: `leave`, verbs: []string{`party`}, item: onePartyItem(`leave`, `Leave party`, `Leave your party`, mayLeave)},
		{key: `auto`, verbs: []string{`party`}, item: personItem(autoAssistActs)},
		{key: `kick`, verbs: []string{`party`}, item: kickVerb.item, level: kickVerb.level},
		{key: `promote`, verbs: []string{`party`}, item: promoteVerb.item, level: promoteVerb.level},
		{key: `loot`, verbs: []string{`party`}, item: lootRuleItem, level: lootRuleLevel},
		{key: `disband`, verbs: []string{`party`}, item: onePartyItem(`disband`, `Disband`, `Disband the party`, mayLead)},
		{key: `gold`, verbs: []string{`party`}, item: onePartyItem(`gold split`, `Split gold`, `Split the party's gold between the members`, holdsGold)},
	}},
	{key: buttons.GroupPeople, label: `People`, group: []moreEntry{
		{key: `follow`, verbs: []string{`follow`}, item: followItem, level: followLevel},
		{key: `unfollow`, verbs: []string{`follow`}, item: personItem(unfollowAct)},
		{key: `assist`, verbs: []string{`assist`}, item: assistItem},
		{key: `online`, verbs: []string{`online`}, item: personItem(onlineAct)},
		{key: `followers`, verbs: []string{`set`}, item: personItem(followersAct)},
	}},
	{key: buttons.GroupStealth, label: `Stealth`, group: []moreEntry{
		{key: `sneak`, verbs: []string{`sneak`}, item: sneakItem},
		{key: `shadow`, verbs: []string{`shadow`}, item: shadowItem, level: shadowLevel},
		{key: `hood`, verbs: []string{`hood`, `unhood`}, item: hoodItem},
	}},
	{key: buttons.GroupHint, verbs: []string{`hint`}, item: hintMoreItem},
	{key: buttons.GroupHelp, verbs: []string{`help`}, item: helpMoreItem, level: helpLevel},
}

// fightAllows reports whether a fight offers the command verb: the
// registry's own flag (H14), the one source typed play reads too.
func fightAllows(verb string) bool {
	acc, ok := userCommands[verb]
	return ok && acc.AllowedInCombat
}

// entryItem is e's item now; in a fight only when the command it runs (its
// line's verb, or for an item that opens, the entry's verb) is allowed
// there. A group's item shows while one of its entries does, each already
// checked so, and gives way to that entry when it holds only the one
// (Item.Group, #1044).
func (e moreEntry) entryItem(s *interactScan) (buttons.Item, bool) {
	if e.group != nil {
		shown := e.groupItems(s)
		if len(shown) == 0 {
			return buttons.Item{}, false
		}
		return buttons.Item{Key: e.key, Label: e.label, Aria: e.groupAria(shown), Opens: true, Sub: e.key, Group: true}, true
	}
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

// entryLevel is the level e opens at rest below it: a group's items, or an
// entry's own level (Shadow's pick, Help's categories).
func (e moreEntry) entryLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	if e.group == nil {
		if e.level == nil {
			return buttons.LevelFace{}, false
		}
		return e.level(s, rest)
	}
	if len(rest) == 0 {
		items := e.groupItems(s)
		return buttons.LevelFace{Items: items}, len(items) > 0
	}
	return openEntry(s, e.group, rest)
}

// openEntry is the level path opens under the entry of entries its first
// step names, while that entry shows.
func openEntry(s *interactScan, entries []moreEntry, path []string) (buttons.LevelFace, bool) {
	for _, e := range entries {
		if e.key != path[0] {
			continue
		}
		if _, ok := e.entryItem(s); !ok {
			return buttons.LevelFace{}, false
		}
		return e.entryLevel(s, path[1:])
	}
	return buttons.LevelFace{}, false
}

// groupItems is a group's items now.
func (e moreEntry) groupItems(s *interactScan) []buttons.Item {
	out := []buttons.Item{}
	for _, g := range e.group {
		if it, ok := g.entryItem(s); ok {
			out = append(out, it)
		}
	}
	return out
}

// groupAria is a group's button for a screen reader: "<Group>: " and the
// labels of the items shown now, lower-cased.
func (e moreEntry) groupAria(shown []buttons.Item) string {
	names := make([]string, 0, len(shown))
	for _, it := range shown {
		names = append(names, spokenSwitches.Replace(strings.ToLower(it.Label)))
	}
	return e.label + `: ` + strings.Join(names, `, `)
}

// Level is More's level (empty path), or the level an entry opens.
func (moreProvider) Level(ctx *buttons.Context, d buttons.Descriptor) (buttons.LevelFace, bool) {
	if d.Long || ctx == nil || ctx.User == nil || ctx.Room == nil {
		return buttons.LevelFace{}, false
	}
	s := interactScanOf(ctx)
	if len(d.Path) == 0 {
		items := []buttons.Item{}
		for _, e := range moreTop {
			if it, ok := e.entryItem(s); ok {
				items = append(items, it)
			}
		}
		return buttons.LevelFace{Items: items}, true
	}
	return openEntry(s, moreTop, d.Path)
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

// hintMoreItem: Hint's fixed home, always (D7, M2); it reads no room.
func hintMoreItem(*interactScan) (buttons.Item, bool) {
	return hintButton(), true
}

// helpMoreItem: Help, always (M3, owner 2026-12-12). A tap runs help (the
// index); a long press opens the categories, as Look's long press opens what
// is here, so the button carries the corner mark.
func helpMoreItem(*interactScan) (buttons.Item, bool) {
	return buttons.Item{Label: `Help`, Aria: `Help topics`, Line: `help`, LongSub: buttons.GroupHelp}, true
}

// helpSkillsKey is the Skills category's step in Help's long level.
const helpSkillsKey = `skills`

// helpCategory is one button of Help's long level: its step, its label and
// the topics it opens.
//
// page is whether the category's own name has a help page (helpPageExists):
// then a tap runs help <category> and a long press opens topics, which leave
// the category's own name out (the tap shows it). With no page a tap opens.
type helpCategory struct {
	key, label string
	topics     []string
	page       bool
}

// helpCategories are the categories typed help lists for user (helpIndexFor,
// the one index both read), in its order: each command heading, sorted as
// the template ranges its map, then Skills, one button as the index has one
// Skills heading. A topic with no help page, an admin topic and a command
// under no heading (keywords.yaml's `all`) are left out; typed help still
// lists those. A category left empty is left out.
func helpCategories(user *users.UserRecord) []helpCategory {
	idx := helpIndexFor(user)
	paged := func(topics []helpTopic) []string {
		out := []string{}
		for _, t := range topics {
			if !t.Missing {
				out = append(out, t.Command)
			}
		}
		return out
	}
	// withPage builds a category, taking its own name out of its topics when
	// it has a page of its own.
	withPage := func(key, label string, topics []string) helpCategory {
		c := helpCategory{key: key, label: label, topics: topics, page: helpPageExists(key)}
		if c.page {
			c.topics = slices.DeleteFunc(slices.Clone(topics), func(t string) bool { return t == key })
		}
		return c
	}
	out := []helpCategory{}
	for _, cat := range slices.Sorted(maps.Keys(idx.Commands)) {
		if cat == `` || cat == helpSkillsKey {
			continue
		}
		if topics := paged(idx.Commands[cat]); len(topics) > 0 {
			out = append(out, withPage(cat, titleCase(cat), topics))
		}
	}
	skillTopics := []string{}
	for _, cat := range slices.Sorted(maps.Keys(idx.Skills)) {
		skillTopics = append(skillTopics, paged(idx.Skills[cat])...)
	}
	if len(skillTopics) > 0 {
		out = append(out, withPage(helpSkillsKey, `Skills`, skillTopics))
	}
	return out
}

// helpLevel is Help's long level (M3): one button per category, each opening
// its topics; a topic runs help <topic>. Shown in a fight and asleep. It is
// one level deeper than the nesting rule allows, the owner's exception ("I
// think it is ok to have this exception").
func helpLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	cats := helpCategories(s.user)
	if len(rest) == 0 {
		items := make([]buttons.Item, 0, len(cats))
		for _, c := range cats {
			it := buttons.Item{Key: c.key, Label: c.label, Aria: c.label + ` help topics`, Opens: true, Sub: c.key}
			if c.page {
				// Its own page: a tap shows it, a long press opens its topics,
				// as Help and Look do. With no other topic it is a plain tap.
				it.Opens, it.Sub, it.Line, it.Aria = false, ``, `help `+c.key, `Help on `+c.label
				if len(c.topics) > 0 {
					it.LongSub = c.key
				}
			}
			items = append(items, it)
		}
		return buttons.LevelFace{Items: items}, len(items) > 0
	}
	if len(rest) != 1 {
		return buttons.LevelFace{}, false
	}
	for _, c := range cats {
		if c.key != rest[0] {
			continue
		}
		items := make([]buttons.Item, 0, len(c.topics))
		for _, topic := range c.topics {
			items = append(items, buttons.Item{Key: topic, Label: topic, Aria: `Help on ` + topic, Line: `help ` + topic})
		}
		return buttons.LevelFace{Items: items}, true
	}
	return buttons.LevelFace{}, false
}
