package usercommands

import (
	"strings"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// Interact's floor rows (spec 7.1, D1, P13): Get, Loot, Corpse, Container.

// floorThings are the items on the floor the player sees.
func (s *interactScan) floorThings() []actions.VisibleThing {
	return s.things(actions.VisibleItem, messaging.SightFull)
}

// getItem: one item is taken at once, several pick (7.1).
func getItem(s *interactScan) (buttons.Item, bool) {
	return s.oneOrPick(`get`, `Get`, `Take`, s.floorThings(), messaging.SightFull, lineFor(`get`))
}

// getLevel picks what to take and stays open for the next (7.1), with All.
func getLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	lf, ok := s.pickLevel(rest, s.floorThings(), messaging.SightFull, `Take`, lineFor(`get`))
	if !ok {
		return lf, false
	}
	lf.Stay = true
	lf.Items = append(lf.Items, buttons.Item{Key: `all`, Label: `All`, Aria: `Take everything here`, Line: `get all`})
	return lf, true
}

// corpseOf is the corpse ref ("corpse!<serial>") names in the room, nil when
// it is gone. It resolves the ref through Room.FindCorpseIndex, which reads
// the id form first (rooms.go:1736-1743, parseCorpseRef; a pruned corpse or
// serial 0 names none, corpseIndexBySerial at rooms.go:1820-1830), the same
// lookup the commands' lines resolve by (review M8). Anything that is not a
// corpse ref names nothing here, never a name match.
func (s *interactScan) corpseOf(ref string) *rooms.Corpse {
	if !strings.HasPrefix(ref, rooms.CorpseRefPrefix) {
		return nil
	}
	if i := s.room.FindCorpseIndex(ref, nil); i >= 0 {
		return &s.room.Corpses[i]
	}
	return nil
}

// corpseThings are the corpses the player makes out, at a shape too.
func (s *interactScan) corpseThings() []actions.VisibleThing {
	return s.things(actions.VisibleCorpse, messaging.SightShapes)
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
	return c.MobId > 0 || s.seen.Sight != messaging.SightFull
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

// lootThings are the corpses Loot would take from.
func (s *interactScan) lootThings() []actions.VisibleThing {
	out := []actions.VisibleThing{}
	for _, th := range s.corpseThings() {
		if s.lootable(s.corpseOf(th.Ref)) {
			out = append(out, th)
		}
	}
	return out
}

// lootItem: one corpse loots at once, several pick (D1).
func lootItem(s *interactScan) (buttons.Item, bool) {
	return s.oneOrPick(`loot`, `Loot`, `Loot`, s.lootThings(), messaging.SightShapes, lineFor(`loot`))
}

// lootLevel picks which corpse to loot.
func lootLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	return s.pickLevel(rest, s.lootThings(), messaging.SightShapes, `Loot`, lineFor(`loot`))
}

// corpseItem opens Assess and Salvage, picking the corpse first when there
// are several (D1). Its long press, the corpse trigger, arrives with plan 3g.
func corpseItem(s *interactScan) (buttons.Item, bool) {
	if len(s.corpseThings()) == 0 {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: `Corpse`, Opens: true, Sub: `corpse`}, true
}

// corpseLevel is one corpse's actions, or the pick of corpses.
func corpseLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	things := s.corpseThings()
	switch {
	case len(rest) == 0 && len(things) == 1:
		return s.corpseActions(things[0].Ref)
	case len(rest) == 0:
		lf := buttons.LevelFace{}
		for _, th := range things {
			l := s.label(th.Ref)
			lf.Items = append(lf.Items, buttons.Item{Key: s.cellKey(th), Label: l, Aria: `The ` + l, Ref: th.Ref,
				Need: messaging.SightShapes, Opens: true, Sub: th.Ref})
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
	if c == nil || !s.seen.Sees(ref, messaging.SightShapes) {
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

// openContainers are the containers the player sees that no lock keeps shut
// (a locked one is Open's, Task 8).
func (s *interactScan) openContainers() []actions.VisibleThing {
	out := []actions.VisibleThing{}
	for _, th := range s.things(actions.VisibleContainer, messaging.SightFull) {
		if c, ok := s.room.Containers[th.Ref]; ok && !c.Lock.IsLocked() {
			out = append(out, th)
		}
	}
	return out
}

// containerItem is P13's row, named for the one container or "Containers".
func containerItem(s *interactScan) (buttons.Item, bool) {
	cs := s.openContainers()
	switch len(cs) {
	case 0:
		return buttons.Item{}, false
	case 1:
		name := cs[0].Ref
		return buttons.Item{Label: messaging.CapitalizeStart(name), Aria: `Look in or take from the ` + name,
			Ref: name, Need: messaging.SightFull, Opens: true, Sub: `container`}, true
	}
	return buttons.Item{Label: `Containers`, Opens: true, Sub: `container`}, true
}

// containerLevel is one container's Look in and contents, or the pick.
func containerLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	cs := s.openContainers()
	switch {
	case len(rest) == 0 && len(cs) == 1:
		return s.containerContents(cs[0].Ref)
	case len(rest) == 0:
		lf := buttons.LevelFace{}
		for _, th := range cs {
			// The same case as the one-container row (review M6), by the
			// game's own sentence capitalizer (messaging/normalize.go:190).
			lf.Items = append(lf.Items, buttons.Item{Key: th.Ref, Label: messaging.CapitalizeStart(th.Ref), Aria: `The ` + th.Ref, Ref: th.Ref,
				Need: messaging.SightFull, Opens: true, Sub: th.Ref})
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
// stale (review M9).
func (s *interactScan) containerContents(name string) (buttons.LevelFace, bool) {
	c, ok := s.room.Containers[name]
	if !ok || c.Lock.IsLocked() || !s.seen.Sees(name, messaging.SightFull) {
		return buttons.LevelFace{}, false
	}
	lf := buttons.LevelFace{Stay: true, Items: []buttons.Item{{Key: `look in`, Label: `Look in`, Aria: `Look in the ` + name,
		Ref: name, Need: messaging.SightFull, Line: `look in ` + name}}}
	for i := range c.Items {
		// Typed `look in` skips an item with no spec (and clears it,
		// look.go); a build only skips, since it never changes the room.
		if !c.Items[i].IsValid() {
			continue
		}
		ref := c.Items[i].ShorthandId()
		itemName := c.Items[i].DisplayNameFor(s.user.UserId)
		lf.Items = append(lf.Items, buttons.Item{Key: ref, Label: itemName, Aria: `Take ` + itemName + ` from the ` + name,
			Ref: name, Need: messaging.SightFull, Holds: inContainer(name, ref), Line: `get ` + ref + ` from ` + name})
	}
	return lf, true
}

// inContainer is the press-time check for a container's content (B31): the
// container is still here, unlocked, and still holds the item ref names.
func inContainer(name, ref string) func(*buttons.Context) bool {
	return func(ctx *buttons.Context) bool {
		c, ok := ctx.Room.Containers[name]
		if !ok || c.Lock.IsLocked() {
			return false
		}
		for i := range c.Items {
			if c.Items[i].ShorthandId() == ref {
				return true
			}
		}
		return false
	}
}
