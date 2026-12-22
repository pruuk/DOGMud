package usercommands

import (
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// Interact's floor rows (spec 7.1, D1, P13): Get, Loot, Corpse, Container.

// getItem: one item is taken at once, several pick (7.1).
func getItem(s *interactScan) (buttons.Item, bool) {
	return s.selTapItem(s.selectFor(ruleGet), `get`, `Get`, ruleGet.verb)
}

// getLevel picks what to take and stays open for the next (7.1), with All.
func getLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	lf, ok := s.selPickLevel(rest, s.selectFor(ruleGet), ruleGet.verb)
	if !ok {
		return lf, false
	}
	lf.Stay = true
	lf.Items = append(lf.Items, buttons.Item{Key: `all`, Label: `All`, Aria: `Take everything here`, Line: `get all`})
	return lf, true
}

// creatureCorpse reports whether the deck treats c as a creature's corpse.
// At clear sight it is one when it has a MobId (D1). Below clear sight every
// corpse reads alike, since its name is hidden (Corpse.NameAt), so every one
// gets a creature corpse's rows: a row a player's corpse lacked would tell
// whose it is (decision B41, review M1). Typed `loot` takes from any corpse
// (loot.go has no player-corpse refusal) and typed `salvage` answers a
// player's corpse with its own refusal (salvage.go:153-157), so a press on
// one reveals no more than typing does.
func (s *interactScan) creatureCorpse(c *rooms.Corpse) bool {
	return c.MobId > 0 || s.seen().Sight != messaging.SightFull
}

// lootable is D1's rule: a creature corpse (creatureCorpse) the player may
// loot (canLootCorpse) holding gold or an item they may take now.
func (s *interactScan) lootable(c *rooms.Corpse) bool {
	if c == nil || !s.creatureCorpse(c) || !canLootCorpse(s.user, c) {
		return false
	}
	if c.Loot.Gold > 0 {
		return true
	}
	now := util.GetRoundCount()
	for _, it := range c.Loot.Items {
		if c.CanTakeItem(it.UUID.String(), s.user.UserId, now) {
			return true
		}
	}
	return false
}

// lootItem: one corpse loots at once, several pick (D1).
func lootItem(s *interactScan) (buttons.Item, bool) {
	return s.selTapItem(s.selectFor(ruleLoot), `loot`, `Loot`, ruleLoot.verb)
}

// lootLevel picks which corpse to loot.
func lootLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	return s.selPickLevel(rest, s.selectFor(ruleLoot), ruleLoot.verb)
}

// corpseTriggerSpec builds the server-owned corpse trigger (plan 3g-3, §10.2,
// D2): looks at and assesses every creature corpse left by a fight.
func corpseTriggerSpec() *users.UserTrigger {
	return &users.UserTrigger{
		Source:    `corpse`,
		Name:      `Look at and assess corpses`,
		ThenCmds:  `look $1;assess $1`,
		QueueMode: `back`,
		Enabled:   true,
	}
}

// corpseTriggerItem is the D30 screen-reader labelled item for creating the
// corpse trigger inside Corpse's level (spec D30).
func corpseTriggerItem() buttons.Item {
	return buttons.Item{
		Key:     `corpse-trigger`,
		Label:   `Look at and assess every kill`,
		Aria:    `Create trigger to look at and assess every kill`,
		Trigger: corpseTriggerSpec(),
	}
}

// corpseItem opens Assess and Salvage, picking the corpse first when there
// are several (D1). Long press creates the corpse trigger (§10.2); central
// D30 handling in internal/buttons suppresses LongTrigger on screen readers
// while corpseLevel exposes corpseTriggerItem instead.
func corpseItem(s *interactScan) (buttons.Item, bool) {
	sel := s.selectFor(ruleCorpse)
	if len(sel.list) == 0 {
		return buttons.Item{}, false
	}
	return buttons.Item{
		Label:       `Corpse`,
		Opens:       true,
		Sub:         `corpse`,
		Group:       sel.def != nil,
		LongTrigger: corpseTriggerSpec(),
	}, true
}

// corpseLevel is one corpse's actions, or the pick of corpses, each opening
// its actions. On screen-reader connections (D30), appends corpseTriggerItem
// at Corpse's top level.
func corpseLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	sel := s.selectFor(ruleCorpse)
	switch {
	case len(rest) == 0 && sel.def != nil:
		lf, ok := s.corpseActions(sel.def.ref)
		if ok && s.ctx != nil && s.ctx.ScreenReader {
			lf.Items = append(lf.Items, corpseTriggerItem())
		}
		return lf, ok
	case len(rest) == 0:
		lf := buttons.LevelFace{}
		for _, c := range sel.list {
			it := s.targetItem(ruleCorpse, c, ruleCorpse.verb)
			it.Opens, it.Sub = true, c.ref
			lf.Items = append(lf.Items, it)
		}
		if s.ctx != nil && s.ctx.ScreenReader && len(lf.Items) > 0 {
			lf.Items = append(lf.Items, corpseTriggerItem())
		}
		return lf, true
	case len(rest) == 1:
		return s.corpseActions(rest[0])
	}
	return buttons.LevelFace{}, false
}

// corpseActions is Assess, dimmed once assessed (B20), and for a creature
// corpse (creatureCorpse, B41) outside a fight Salvage, dimmed while it holds
// loot (B20).
func (s *interactScan) corpseActions(ref string) (buttons.LevelFace, bool) {
	c := s.corpseOf(ref)
	if c == nil || !s.seen().Sees(ref, messaging.SightShapes) {
		return buttons.LevelFace{}, false
	}
	l := s.label(ref)
	lf := buttons.LevelFace{Items: []buttons.Item{{Key: `assess`, Label: `Assess`, Aria: `Assess the ` + l, Ref: ref,
		Need: messaging.SightShapes, Line: `assess ` + ref, Dim: c.WasAssessedBy(s.user.UserId)}}}
	if s.creatureCorpse(c) && !s.combat {
		lf.Items = append(lf.Items, buttons.Item{Key: `salvage`, Label: `Salvage`, Aria: `Salvage the ` + l, Ref: ref,
			Need: messaging.SightShapes, Line: `salvage ` + ref, Dim: c.Loot.Gold > 0 || len(c.Loot.Items) > 0})
	}
	return lf, true
}

// containerItem is P13's row (ruleContainer), named for the one container or
// "Containers".
func containerItem(s *interactScan) (buttons.Item, bool) {
	sel := s.selectFor(ruleContainer)
	switch {
	case len(sel.list) == 0:
		return buttons.Item{}, false
	case sel.def != nil:
		name := sel.def.ref
		return buttons.Item{Label: messaging.CapitalizeStart(name), Aria: `Look in or take from the ` + name,
			Ref: name, Need: messaging.SightFull, Opens: true, Sub: `container`}, true
	}
	return buttons.Item{Label: `Containers`, Opens: true, Sub: `container`}, true
}

// containerLevel is one container's Look in and contents, or the pick, each
// opening its contents (tkContainer labels a container as the one-container
// row does, review M6, and names it plainly in the aria).
func containerLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	sel := s.selectFor(ruleContainer)
	switch {
	case len(rest) == 0 && sel.def != nil:
		return s.containerContents(sel.def.ref)
	case len(rest) == 0:
		lf := buttons.LevelFace{}
		for _, c := range sel.list {
			it := s.targetItem(ruleContainer, c, ruleContainer.verb)
			it.Opens, it.Sub = true, c.ref
			lf.Items = append(lf.Items, it)
		}
		return lf, true
	case len(rest) == 1:
		return s.containerContents(rest[0])
	}
	return buttons.LevelFace{}, false
}

// containerContents is Look in and one Take per item, staying open (P13).
// Each item is bound to the container (its Ref: seen, at clear sight) and to
// itself (Holds: still in that container, which no lock has shut), so a
// press after the item was taken, or the container closed, is refused as
// stale (review M9). The lock and sight checks are this row's: the contents'
// kind lists what the container holds and checks neither.
func (s *interactScan) containerContents(name string) (buttons.LevelFace, bool) {
	c, ok := s.room.Containers[name]
	if !ok || c.Lock.IsLocked() || !s.seen().Sees(name, messaging.SightFull) {
		return buttons.LevelFace{}, false
	}
	lf := buttons.LevelFace{Stay: true, Items: []buttons.Item{{Key: `look in`, Label: `Look in`, Aria: `Look in the ` + name,
		Ref: name, Need: messaging.SightFull, Line: `look in ` + name}}}
	for _, t := range s.selectFor(containerContentRule(name)).list {
		itemName := s.targetLabel(t)
		lf.Items = append(lf.Items, buttons.Item{Key: t.ref, Label: itemName, Aria: `Take ` + itemName + ` from the ` + name,
			Ref: name, Need: messaging.SightFull, Holds: t.holds(), Line: `get ` + t.ref + ` from ` + name})
	}
	return lf, true
}
