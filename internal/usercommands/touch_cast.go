package usercommands

import (
	"slices"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/spells"
)

// The touch deck's Cast button (#779, touch arc spec 3 section 7.3; plan 3e
// tasks 10 and 11). Its tap repeats the last cast the player started (owner
// 2026-12-05 E3, decision M6): the same spell at the same target while that
// target is still here, seen and legal; otherwise what that spell's own
// button tap does. With no cast started this session, or when the repeat can
// do nothing (the spell is no longer castable, or its tap is dim), the tap
// opens the schools. The long press opens the schools: each school in which
// the player knows a castable spell (M1), in the order elemental,
// enhancement, manifestation, mental, vital, each a short word over its
// glyph (M2, E2); a school opens its spells, and a spell's tap casts (E5,
// E6; the kinds and their targets are in touch_cast_targets.go). Rhetoric
// joins the schools level with plan 3e task 13. While the player's position
// puts a cast at risk the face wears the hazard edge (E8). A screen reader
// has no long press (D30, M14): there the face has no corner mark, its tap
// opens the schools, and that level starts with "Repeat <spell>" while a
// last cast can be repeated. Spell knowledge and readiness are read from
// actions.CastReadiness, the probe a trigger reads, so the deck and the cast
// agree on every spell.

// init registers Cast.
func init() { buttons.Register(castProvider{}) }

// castProvider fills the Cast role.
type castProvider struct{}

// Slot is the Cast role.
func (castProvider) Slot() string { return buttons.RoleCast }

// Kind is empty: Cast is a role.
func (castProvider) Kind() string { return `` }

// castRepeatStep is the path step of the repeat's own level: the target
// list a screen reader's "Repeat" item opens when the last spell's tap
// opens one.
const castRepeatStep = `repeat`

// warnPosition is the Button.Warn reason for the hazard edge (plan 3e E8):
// the player's position puts a cast at risk.
const warnPosition = `position`

// warnIfAtRisk is the warn a button linked to the cast hazard wears (Cast,
// and Stand in plan 3e task 12): warnPosition while actions.CastAtRisk, the
// rule the casting round rolls against (M8), else none.
func warnIfAtRisk(c *characters.Character) string {
	if actions.CastAtRisk(c) {
		return warnPosition
	}
	return ``
}

// castSchool is one school of the schools level: its id (the spell data's
// school), its word on the button and its full name for a screen reader.
type castSchool struct{ id, word, name string }

// castSchools are the five schools in the deck's order (decision M1), with
// their words (M2, at most six letters, one line).
var castSchools = []castSchool{
	{spells.SchoolElemental, `Elem`, `Elemental`},
	{spells.SchoolEnhancement, `Enhan`, `Enhancement`},
	{spells.SchoolManifestation, `Manif`, `Manifestation`},
	{spells.SchoolMental, `Mental`, `Mental`},
	{spells.SchoolVital, `Vital`, `Vital`},
}

// castSchoolIndex is id's place in castSchools, -1 for no school of the deck.
func castSchoolIndex(id string) int {
	return slices.IndexFunc(castSchools, func(sc castSchool) bool { return sc.id == id })
}

// knownSpell is one castable spell the player knows.
type knownSpell struct {
	spell  *spells.SpellData
	school int  // its place in castSchools: the spell's first school
	dim    bool // actions.CastReadiness says Deferred (cooling, short of conviction, busy)
}

// castScan is one build's view for Cast. The face asks only whether any
// spell is castable and about the last cast's spell (anyCastable, find), so
// a round build reads one or two spells; the full list, school by school
// then by name, is built only when a level asks for it (all).
type castScan struct {
	ctx    *buttons.Context
	combat bool
	actor  actions.Actor // made at the first readiness read
	built  bool          // spells holds the full list
	spells []knownSpell
}

// newCastScan reads nothing yet: each question reads what it needs.
func newCastScan(ctx *buttons.Context) *castScan {
	return &castScan{ctx: ctx, combat: ctx.State == buttons.StateCombat}
}

// castableSpell is id as the deck lists it, ok false when it is not
// castable: unknown, mob-only, of no deck school, missing a component
// (actions.CastComponentsPresent, read before readiness so a summon without
// its component stays hidden whatever cooldown runs; CastReadiness checks
// components last, after the transient gates), or rejected by
// actions.CastReadiness (no skill, not known).
func (s *castScan) castableSpell(id string) (knownSpell, bool) {
	sp := spells.GetSpell(id)
	if sp == nil || sp.MobOnly || len(sp.Schools) == 0 {
		return knownSpell{}, false
	}
	school := castSchoolIndex(sp.Schools[0])
	c := s.ctx.User.Character
	if school < 0 || !actions.CastComponentsPresent(c, sp) {
		return knownSpell{}, false
	}
	if s.actor == nil {
		s.actor = actions.NewUserActorInRoom(s.ctx.User, s.ctx.Room)
	}
	r := actions.CastReadiness(s.actor, sp)
	if r.Status == actions.ActionRejected {
		return knownSpell{}, false
	}
	return knownSpell{spell: sp, school: school, dim: r.Status == actions.ActionDeferred}, true
}

// anyCastable reports whether the player knows a castable spell, stopping
// at the first.
func (s *castScan) anyCastable() bool {
	if s.built {
		return len(s.spells) > 0
	}
	for id := range s.ctx.User.Character.SpellBook {
		if _, ok := s.castableSpell(id); ok {
			return true
		}
	}
	return false
}

// all is every castable spell, school by school then by name, built once.
func (s *castScan) all() []knownSpell {
	if s.built {
		return s.spells
	}
	s.built = true
	for id := range s.ctx.User.Character.SpellBook {
		if cs, ok := s.castableSpell(id); ok {
			s.spells = append(s.spells, cs)
		}
	}
	slices.SortFunc(s.spells, func(a, b knownSpell) int {
		if a.school != b.school {
			return a.school - b.school
		}
		return strings.Compare(a.spell.Name, b.spell.Name)
	})
	return s.spells
}

// castScanMemo is the build memo key of Cast's scan.
const castScanMemo = `cast-scan`

// castScanOf is ctx's Cast scan, built once per context: the face and a
// level of one build read the same one (guard 9). A press's fresh context
// scans again.
func castScanOf(ctx *buttons.Context) *castScan {
	return ctx.Memo(castScanMemo, func() any { return newCastScan(ctx) }).(*castScan)
}

// find is the castable spell id names, ok false when the player cannot
// cast it now (forgotten, or rejected).
func (s *castScan) find(id string) (knownSpell, bool) {
	if !s.ctx.User.Character.HasSpell(id) {
		return knownSpell{}, false
	}
	return s.castableSpell(id)
}

// castTap is what a spell's button tap does: run line (bound to ref, a
// figure or corpse checked at the press, when it names one), or open the
// spell's target list. dim marks a tap with nothing to act on.
type castTap struct {
	cs    knownSpell
	line  string
	ref   string
	opens bool
	dim   bool
}

// castLine is the line casting sp at ref ("" for none). Buttons send the
// spell id, which ResolveSpellGreedy reads first (V23).
func castLine(sp *spells.SpellData, ref string) string {
	if ref == `` {
		return `cast ` + sp.SpellId
	}
	return `cast ` + sp.SpellId + ` ` + ref
}

// repeat is Cast's tap (M6): the last started cast's spell at its target
// while the spell is castable and the target is still here, seen and
// legal (legalTarget, the one test the target lists use); else that
// spell's own tap. ok false with no record, a spell no longer castable, or
// a spell tap that is dim: the face's tap then opens the schools.
func (s *castScan) repeat() (castTap, bool) {
	rec, ok := buttons.LastCastOf(s.ctx.User.UserId)
	if !ok {
		return castTap{}, false
	}
	cs, ok := s.find(rec.SpellId)
	if !ok {
		return castTap{}, false
	}
	if rec.Target != `` && s.legalTarget(cs.spell, rec.Target) {
		return castTap{cs: cs, line: castLine(cs.spell, rec.Target), ref: rec.Target}, true
	}
	tap := s.spellTap(cs)
	return tap, !tap.dim
}

// repeatOpens is what the face needs of the repeat: whether there is one
// and whether it opens a list, answered without the room scan where the
// answer does not need it (guard 9). A bare or helpful spell's repeat
// always casts (its own tap casts at the player), as does a harmful one's
// in a fight (the game aims it at the foe). A raise counts the raisable
// corpses in place (raisableHere), identify the items the player holds
// (holdsAnItem). Only a harmful spell out of a fight reads Attack's scan,
// which Attack's own face has built for the same build. Line reads the full
// repeat at the press.
func (s *castScan) repeatOpens() (opens, ok bool) {
	rec, ok := buttons.LastCastOf(s.ctx.User.UserId)
	if !ok {
		return false, false
	}
	cs, ok := s.find(rec.SpellId)
	if !ok {
		return false, false
	}
	switch aim := spellAimOf(cs.spell); {
	case aim == aimsNone, aim == aimsAlly, aim == aimsFoe && s.combat:
		return false, true
	case aim == aimsCorpse:
		n, recorded := s.raisableHere(cs.spell, rec.Target)
		return !recorded && n > 1, recorded || n > 0
	case aim == aimsItem:
		held := holdsAnItem(s.ctx.User.Character)
		return held, held
	}
	rep, ok := s.repeat()
	return rep.opens, ok
}

// Face: dim with no castable spell (M1; its long press opens nothing).
// Otherwise a tap that repeats the last cast (or opens that spell's target
// list, when its own tap would) with the long press opening the schools; with
// nothing to repeat the tap opens the schools and the face has no corner
// mark, since the long press would open the same level. The hazard edge
// while a cast is at risk (E8). A screen reader (M14): no corner mark, the
// tap opens the schools, the repeat first among them.
func (castProvider) Face(ctx *buttons.Context) (buttons.Face, bool) {
	if ctx == nil || ctx.User == nil || ctx.Room == nil {
		return buttons.Face{}, false
	}
	s := castScanOf(ctx)
	if !s.anyCastable() {
		return buttons.Face{Label: `Cast`, Dim: true}, true
	}
	f := buttons.Face{Label: `Cast`, Opens: true, Warn: warnIfAtRisk(ctx.User.Character)}
	if ctx.ScreenReader {
		return f, true
	}
	if opens, ok := s.repeatOpens(); ok {
		f.Opens = opens
		f.Long, f.LongOpens = true, true
	}
	return f, true
}

// Line is the repeat, read again at the press: a tap that opens runs
// nothing, and a long press always opens.
func (castProvider) Line(ctx *buttons.Context, long bool) (string, bool) {
	if long || ctx == nil || ctx.User == nil || ctx.Room == nil || ctx.ScreenReader {
		return ``, false
	}
	rep, ok := newCastScan(ctx.Fresh()).repeat()
	if !ok || rep.opens {
		return ``, false
	}
	return rep.line, true
}

// Level builds the tap's level (the repeat's target list, or the schools),
// the long press's (the schools), a school's spells, or a spell's targets:
// at most three levels (MaxDepth).
func (castProvider) Level(ctx *buttons.Context, d buttons.Descriptor) (buttons.LevelFace, bool) {
	if ctx == nil || ctx.User == nil || ctx.Room == nil {
		return buttons.LevelFace{}, false
	}
	s := castScanOf(ctx)
	if len(s.all()) == 0 {
		return buttons.LevelFace{}, false
	}
	path := d.Path
	if !d.Long {
		switch {
		case len(path) == 0:
			return s.tapLevel()
		case path[0] == castRepeatStep:
			return s.repeatLevel(path[1:])
		}
	}
	switch len(path) {
	case 0:
		return s.schoolsLevel()
	case 1:
		return s.spellsLevel(path[0])
	case 2:
		for _, cs := range s.all() {
			if cs.spell.SpellId == path[1] && castSchools[cs.school].id == path[0] {
				return s.targetLevel(cs)
			}
		}
	}
	return buttons.LevelFace{}, false
}

// tapLevel is the face's tap level: on a screen reader the schools with the
// repeat first (M14); otherwise the last spell's target list when the
// repeat opens it, else the schools.
func (s *castScan) tapLevel() (buttons.LevelFace, bool) {
	rep, ok := s.repeat()
	if s.ctx.ScreenReader {
		lf, _ := s.schoolsLevel()
		if ok {
			lf.Items = append([]buttons.Item{s.repeatItem(rep)}, lf.Items...)
		}
		return lf, len(lf.Items) > 0
	}
	if ok && rep.opens {
		return s.targetLevel(rep.cs)
	}
	return s.schoolsLevel()
}

// repeatLevel is the level a screen reader's "Repeat" item opens: the last
// spell's target list, while the repeat still opens one.
func (s *castScan) repeatLevel(rest []string) (buttons.LevelFace, bool) {
	rep, ok := s.repeat()
	if len(rest) != 0 || !ok || !rep.opens {
		return buttons.LevelFace{}, false
	}
	return s.targetLevel(rep.cs)
}

// repeatItem is a screen reader's "Repeat <spell>" (M14): the face's tap
// as a level item.
func (s *castScan) repeatItem(rep castTap) buttons.Item {
	words := `Repeat ` + rep.cs.spell.Name
	it := buttons.Item{Key: castRepeatStep, Label: words, Aria: words, Icon: spellArtIcon(rep.cs.spell), Dim: rep.cs.dim,
		Holds: castable(rep.cs.spell.SpellId)}
	if rep.opens {
		it.Opens, it.Sub = true, castRepeatStep
		return it
	}
	it.Line = rep.line
	if rep.ref != `` {
		it.Ref, it.Need = rep.ref, messaging.SightShapes
	}
	return it
}

// schoolsLevel lists each school with a castable spell, in castSchools'
// order (M1), each opening its spells.
func (s *castScan) schoolsLevel() (buttons.LevelFace, bool) {
	lf := buttons.LevelFace{}
	last := -1
	for _, cs := range s.all() {
		if cs.school == last {
			continue
		}
		last = cs.school
		sc := castSchools[cs.school]
		lf.Items = append(lf.Items, buttons.Item{Key: sc.id, Label: sc.word, Aria: sc.name,
			Icon: `art:schools/` + sc.id, Opens: true, Sub: sc.id})
	}
	return lf, len(lf.Items) > 0
}

// spellsLevel lists school's castable spells by name.
func (s *castScan) spellsLevel(school string) (buttons.LevelFace, bool) {
	idx := castSchoolIndex(school)
	lf := buttons.LevelFace{}
	for _, cs := range s.all() {
		if cs.school == idx {
			lf.Items = append(lf.Items, s.spellItem(cs))
		}
	}
	return lf, len(lf.Items) > 0
}

// spellArtIcon is sp's glyph (E2, M5).
func spellArtIcon(sp *spells.SpellData) string { return `art:spells/` + sp.SpellId }

// spellItem is one spell (E2, E5): its word over its glyph, its full name
// for a screen reader, dim while CastReadiness defers it or its tap has
// nothing to act on. The tap casts or opens the target list (spellTap); a
// tap that casts carries the long mark when the spell has a target list.
func (s *castScan) spellItem(cs knownSpell) buttons.Item {
	sp := cs.spell
	label := sp.Button
	if label == `` {
		label = sp.Name
	}
	it := buttons.Item{Key: sp.SpellId, Label: label, Aria: sp.Name, Icon: spellArtIcon(sp), Holds: castable(sp.SpellId)}
	tap := s.spellTap(cs)
	it.Dim = cs.dim || tap.dim
	if tap.opens {
		it.Opens, it.Sub = true, sp.SpellId
		return it
	}
	it.Line = tap.line
	if tap.ref != `` {
		it.Ref, it.Need = tap.ref, messaging.SightShapes
	}
	if s.hasTargetLevel(cs, tap) {
		it.LongSub = sp.SpellId
	}
	return it
}

// castable is a spell item's press-time check, and the repeat item's: the
// spell is still one the deck lists (find, on the fresh context).
func castable(id string) func(*buttons.Context) bool {
	return func(ctx *buttons.Context) bool {
		_, ok := newCastScan(ctx).find(id)
		return ok
	}
}
