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
// button tap does, dim when that tap is (plan Q3). With no cast started this
// session, or a spell no longer castable, the tap opens the schools. The long press opens the schools: each school in which
// the player knows a castable spell (M1), in the order elemental,
// enhancement, manifestation, mental, vital, each a short word over its
// glyph (M2, E2); a school opens its spells, and a spell's tap casts (E5,
// E6; the kinds and their targets are in touch_targets.go). Rhetoric
// closes the schools level while a Rhetoric move is available (E1, M1, M15:
// Taunt, Rally, Warcry, each a word over its glyph). While the player's position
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

// rhetoricSchool is the schools level's last item, Rhetoric (E1, M2): its
// key and path step, its word and its full name.
var rhetoricSchool = castSchool{`rhetoric`, `Rhetor`, `Rhetoric`}

// rhetoricMove is one Rhetoric move under Cast (E1, M4): its command, which
// is also its key, its icon's name and its line, and its word.
type rhetoricMove struct{ verb, label string }

// The Rhetoric moves' commands.
const (
	verbTaunt  = `taunt`
	verbRally  = `rally`
	verbWarcry = `warcry`
)

// rhetoricMoves are the Rhetoric moves in the level's order.
var rhetoricMoves = [...]rhetoricMove{{verbTaunt, `Taunt`}, {verbRally, `Rally`}, {verbWarcry, `Warcry`}}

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
// spell is castable and ready and about the last cast's spell (spellsReady,
// find), so a round build reads one or two spells while nothing cools; the
// full list, school by school then by name, is built only when a level asks
// for it (all).
type castScan struct {
	ctx    *buttons.Context
	combat bool
	actor  actions.Actor // made at the first readiness read
	built  bool          // spells holds the full list
	spells []knownSpell
	// The last find, kept: the face's repeat and its target test ask for
	// the same spell, and each ask reads CastReadiness (guard 9).
	foundId string
	found   knownSpell
	foundOk bool
}

// newCastScan reads nothing yet: each question reads what it needs.
func newCastScan(ctx *buttons.Context) *castScan {
	return &castScan{ctx: ctx, combat: ctx.State == buttons.StateCombat}
}

// actorOf is the player as an actions.Actor, made at the first read.
func (s *castScan) actorOf() actions.Actor {
	if s.actor == nil {
		s.actor = actions.NewUserActorInRoom(s.ctx.User, s.ctx.Room)
	}
	return s.actor
}

// rhetoricShows reports whether the Rhetoric move verb is listed, by the
// gates the game holds it to apart from the special-move cooldown and a
// shout already on, which only dim it (rhetoricItem, shoutOn), and busy,
// which the press refuses and nothing dims (P19): Rally and Warcry always
// (owner ruling 2026-12-05, "Grey while active": they stay visible, greyed
// while their effect is on, and a press gets the game's refusal); Taunt
// while the player can taunt at all (MoveAvailable: not silenced), in a
// fight (CommandIsReady's taunt case; a bare taunt keeps the foe) or, out
// of one, with a figure in Attack's pick, since a taunt there names its
// target and opens a fight (M15).
func (s *castScan) rhetoricShows(verb string) bool {
	switch verb {
	case verbRally, verbWarcry:
		return true
	case verbTaunt:
		if !actions.MoveAvailable(s.actorOf(), verbTaunt) {
			return false
		}
		return s.combat || s.scan().countOf(foeKey) > 0
	}
	return false
}

// anyRhetoric reports whether a Rhetoric move is listed: since Rally and
// Warcry always are (owner ruling 2026-12-05), the Rhetoric school always
// shows, and this asks no more than that.
func (s *castScan) anyRhetoric() bool {
	return s.rhetoricShows(verbRally) || s.rhetoricShows(verbWarcry) || s.rhetoricShows(verbTaunt)
}

// shoutOn reports whether verb is a shout whose effect is already on the
// player (RallyActive, WarcryActive: the gates ExecuteRally, ExecuteWarcry
// and CommandIsReady share), which greys its item; a press gets the game's
// refusal (P6).
func (s *castScan) shoutOn(verb string) bool {
	c := s.ctx.User.Character
	switch verb {
	case verbRally:
		return actions.RallyActive(c)
	case verbWarcry:
		return actions.WarcryActive(c)
	}
	return false
}

// anyRhetoricLit reports whether a listed Rhetoric move is not greyed by
// its own state (the special-move cooldown is the caller's): a shout not
// already on, else Taunt listed. Rally and Warcry are asked first, a
// condition read each, so a round's face reaches Taunt, and out of a fight
// Attack's scan, only while both shouts are on (guard 9).
func (s *castScan) anyRhetoricLit() bool {
	return !s.shoutOn(verbRally) || !s.shoutOn(verbWarcry) || s.rhetoricShows(verbTaunt)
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
	r := actions.CastReadiness(s.actorOf(), sp)
	if r.Status == actions.ActionRejected {
		return knownSpell{}, false
	}
	return knownSpell{spell: sp, school: school, dim: r.Status == actions.ActionDeferred}, true
}

// spellsReady reports whether the player knows a castable spell (castable)
// and whether one of them is ready (ready): its item would be lit
// (spellLit), stopping at the first: while nothing cools a round reads one
// spell, as before (guard 9).
func (s *castScan) spellsReady() (castable, ready bool) {
	if s.built {
		return len(s.spells) > 0, slices.ContainsFunc(s.spells, s.spellLit)
	}
	for id := range s.ctx.User.Character.SpellBook {
		if cs, ok := s.castableSpell(id); ok {
			if s.spellLit(cs) {
				return true, true
			}
			castable = true
		}
	}
	return castable, false
}

// spellDim is a spell item's dim (spellItem): CastReadiness defers it, or
// its tap (spellTap) has nothing to act on. The face and the item ask this
// one rule.
func spellDim(cs knownSpell, tap castTap) bool { return cs.dim || tap.dim }

// spellLit reports whether cs's item would be lit, reading its tap only for
// a spell CastReadiness does not defer (a cooling round reads no room).
func (s *castScan) spellLit(cs knownSpell) bool {
	return !cs.dim && !spellDim(cs, s.spellTap(cs))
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
// cast it now (forgotten, or rejected). The answer for the last id asked is
// kept for the build.
func (s *castScan) find(id string) (knownSpell, bool) {
	if id != `` && id == s.foundId {
		return s.found, s.foundOk
	}
	cs, ok := knownSpell{}, false
	if s.ctx.User.Character.HasSpell(id) {
		cs, ok = s.castableSpell(id)
	}
	s.foundId, s.found, s.foundOk = id, cs, ok
	return cs, ok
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

// spellTap is what cs's button tap does (E5, E6, M12): a bare spell casts;
// a harmful one casts at the foe in a fight (the game aims it, V24) and out
// of one follows Attack's tap rule (oneHostileRef), opening the list when the
// rule names no one and dim when nothing here is listed; a helpful one
// casts at the player; a raise takes the one raisable corpse here
// (oneRaisable), opens the list of several, and is dim with none; identify
// opens the carried items, dim when there are none; a harmful area spell
// casts bare, dim while actions.AreaHarmHasTarget finds no one it would
// strike, and out of a fight in pitch dark (a press still casts, and the
// game refuses it or, with a creature there, casts, P6). The face asks it,
// so it reads the iterator alone and builds no rule or selection (P4).
func (s *castScan) spellTap(cs knownSpell) castTap {
	sp := cs.spell
	tap := castTap{cs: cs, line: castLine(sp, ``)}
	switch spellAimOf(sp) {
	case aimsFoe:
		if s.combat {
			return tap
		}
		sc := s.scan()
		if foe, ok := sc.oneHostileRef(); ok {
			tap.line, tap.ref = castLine(sp, foe.Ref), foe.Ref
			return tap
		}
		if sc.countOf(foeKey) == 0 {
			tap.dim = true
			return tap
		}
		tap.line, tap.opens = ``, true
	case aimsCorpse:
		switch ref, n := s.scan().oneRaisable(sp); n {
		case 0:
			tap.dim = true
		case 1:
			tap.line, tap.ref = castLine(sp, ref), ref
		default:
			tap.line, tap.opens = ``, true
		}
	case aimsItem:
		if !holdsAnItem(s.ctx.User.Character) {
			tap.dim = true
		} else {
			tap.line, tap.opens = ``, true
		}
	case aimsArea:
		// In pitch dark out of a fight it is dim whatever is here, as a
		// harmful single spell is there (its list is empty): owner ruling
		// 2026-12-05, "Grey like Spike". The game's cast is unchanged.
		tap.dim = (!s.combat && s.ctx.Sight() == messaging.SightNone) ||
			!actions.AreaHarmHasTarget(s.actorOf(), s.ctx.Room)
	}
	return tap
}

// targets is sp's selection (spellRule): the figures, corpses or items it
// may be cast at, a helpful spell's "You" first; ok false for a spell that
// takes no target. Levels and items read it, never the face (P4).
func (s *castScan) targets(sp *spells.SpellData) (selection, bool) {
	r := spellRule(sp)
	if r == nil {
		return selection{}, false
	}
	return s.scan().selectFor(r), true
}

// legalTarget reports whether ref is one of the targets sp's list holds
// now: the test Cast's repeat makes of the last cast's target (M6), used by
// the face and the press alike. It counts through the iterator without a
// list (P4), since the face asks it each round while a harmful spell is the
// last cast out of a fight. Identify's targets are carried items, so a
// recorded identify target never repeats; a spell with no list has none.
func (s *castScan) legalTarget(sp *spells.SpellData, ref string) bool {
	if ref == `` {
		return false
	}
	switch spellAimOf(sp) {
	case aimsFoe:
		return s.scan().listed(foeKey, ref)
	case aimsAlly:
		return s.scan().listed(candKey{kind: tkAlly, need: messaging.SightShapes}, ref)
	case aimsCorpse:
		sc := s.scan()
		return sc.listed(candKey{kind: tkCorpse}, ref) && raiseTakes(sc, sp, ref)
	}
	return false
}

// hasTargetLevel reports whether cs's long press lists a target besides
// what its tap does (offersMore): identify's tap already opens its list, a
// helpful spell listing only the player would repeat its tap, and a list
// holding only the one target the tap already acts on (the one raisable
// corpse, the one hostile creature, in a fight the foe the game aims at)
// would too.
func (s *castScan) hasTargetLevel(cs knownSpell) bool {
	if spellAimOf(cs.spell) == aimsItem {
		return false
	}
	sel, ok := s.targets(cs.spell)
	return ok && sel.offersMore()
}

// targetLevel is cs's target list (E5), its selection as items
// (selPickItems): for a helpful spell the player first, then what it may
// land on; for a harmful one Attack's list; for a raise the raisable
// corpses; for identify the carried items, each bound to the item
// (findsItem). Every figure and corpse item is bound to its ref, so the
// level drops one no longer seen; none carries castable (U16).
func (s *castScan) targetLevel(cs knownSpell) (buttons.LevelFace, bool) {
	sel, ok := s.targets(cs.spell)
	if !ok {
		return buttons.LevelFace{}, false
	}
	return s.scan().selPickLevel(nil, sel, sel.rule.verb)
}

// repeat is Cast's tap (M6): the last started cast's spell at its target
// while the spell is castable and the target is still here, seen and
// legal (legalTarget, the one test the target lists use); else that
// spell's own tap, dim tap included (plan Q3: a stale repeat does what the
// spell's own tap does; a dim one sends the bare cast and the game refuses
// it, P6). When the recorded figure or corpse is gone and the spell's own
// tap would open its target list, the repeat sends the bare cast instead,
// for the game to aim or refuse, so the face never changes shape (owner
// ruling 2026-12-05, "A is the right move"). ok false with no record or a
// spell no longer castable: the face's tap then opens the schools.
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
	if aim := spellAimOf(cs.spell); rec.Target != `` && tap.opens && (aim == aimsFoe || aim == aimsCorpse) {
		tap.line, tap.opens = castLine(cs.spell, ``), false
	}
	return tap, true
}

// repeatOpens is what the face needs of the repeat: whether there is one
// and whether it opens a list, answered without the room scan where the
// answer does not need it (guard 9). A bare or helpful spell's repeat
// always casts (its own tap casts at the player), as does a harmful one's
// in a fight (the game aims it at the foe). A raise counts the raisable
// corpses in place (raisableHere), identify the items the player holds
// (holdsAnItem). Only a harmful spell out of a fight reads Attack's scan,
// which Attack's own face has built for the same build, and a harmful area
// spell asks actions.AreaHarmHasTarget, only while it is the last cast.
// Line reads the full repeat at the press. dim is the repeat's item's dim
// (spellDim): the spell's readiness (knownSpell.dim, from the one
// CastReadiness read find keeps for the build) or a repeat tap with nothing
// to act on (no corpse to raise, nothing to identify, no one to strike),
// which still repeats (plan Q3).
func (s *castScan) repeatOpens() (opens, ok, dim bool) {
	rec, ok := buttons.LastCastOf(s.ctx.User.UserId)
	if !ok {
		return false, false, false
	}
	cs, ok := s.find(rec.SpellId)
	if !ok {
		return false, false, false
	}
	switch aim := spellAimOf(cs.spell); {
	case aim == aimsNone, aim == aimsAlly, aim == aimsFoe && s.combat:
		return false, true, cs.dim
	case aim == aimsCorpse:
		// A recorded corpse that is gone repeats bare (repeat), so only a
		// record with no corpse opens the list.
		n, recorded := s.raisableHere(cs.spell, rec.Target)
		return rec.Target == `` && n > 1, true, cs.dim || (!recorded && n == 0)
	case aim == aimsItem:
		held := holdsAnItem(s.ctx.User.Character)
		return held, true, cs.dim || !held
	}
	rep, ok := s.repeat()
	return rep.opens, ok, spellDim(cs, rep)
}

// underCast reports whether anything is listed under Cast (shows: a
// castable spell or a Rhetoric move) and whether any of it is lit (lit: a
// spell whose item is lit, spellLit, or a Rhetoric move not greyed while the
// special-move timer is free). It stops at the first lit spell, so while
// nothing cools a round reads one spell (guard 9).
func (s *castScan) underCast() (shows, lit bool) {
	castable, ready := s.spellsReady()
	if ready {
		return true, true
	}
	rhetoric := s.anyRhetoric()
	return castable || rhetoric, rhetoric && actions.SpecialMoveReady(s.ctx.User.Character) && s.anyRhetoricLit()
}

// tapRepeat is the repeat the face's tap sends or opens: the repeat while
// its own item is lit, or while it is dim and nothing else under Cast is
// lit (the face is then dim, and the game refuses the repeat, P6). ok false
// when there is no repeat, or when the repeat is dim and something else is
// lit: the tap then opens the schools (owner ruling 2026-12-08).
func (s *castScan) tapRepeat() (castTap, bool) {
	rep, ok := s.repeat()
	if !ok || !spellDim(rep.cs, rep) {
		return rep, ok
	}
	if _, lit := s.underCast(); lit {
		return castTap{}, false
	}
	return rep, true
}

// Face: dim with no castable spell and no Rhetoric move (M1; its long press
// opens nothing). Otherwise a tap that repeats the last cast (or opens that
// spell's target list, when its own tap would and no target was recorded:
// identify's items, a raise with none named) with the long press opening the
// schools; with nothing to repeat the tap opens the schools and the face has
// no corner mark, since the long press would open the same level. The
// hazard edge while a cast is at risk (E8). A screen reader (M14): no corner
// mark, the tap opens the schools, the repeat first among them.
//
// Owner ruling 2026-12-08: "'Cast should grey out if you can't use it'
// applies to casting, not repeating the last cast you did. ... If you can
// cast at all (i.e. have cp, can act, cooldown is up, there are valid
// targets for one of your spells, etc) you should have a lit up cast
// button." So the face is dim only while nothing under Cast is lit (every
// castable spell's item dim, deferred or with nothing to act on, spellLit;
// and no Rhetoric move lit while the special-move timer is free), whatever
// the repeat's state. While the repeat's own item is dim (its spell
// deferred, or nothing to act on) and something else is lit, the tap opens
// the schools instead of sending the refused repeat (tapRepeat); the long
// press still opens them. A dim Cast still presses (P6): the repeat runs and
// the game refuses it with its own line, or the schools open with their dim
// items.
func (castProvider) Face(ctx *buttons.Context) (buttons.Face, bool) {
	if ctx == nil || ctx.User == nil || ctx.Room == nil {
		return buttons.Face{}, false
	}
	s := castScanOf(ctx)
	// The repeat is asked first: a lit repeat lights the face, so the spells
	// are asked only when there is none or it is dim (one readiness read a
	// round while nothing cools and the repeat can go, guard 9).
	opens, repeats, dim := false, false, false
	if !ctx.ScreenReader {
		opens, repeats, dim = s.repeatOpens()
	}
	if !repeats || dim {
		shows, lit := s.underCast()
		if !shows {
			return buttons.Face{Label: `Cast`, Dim: true}, true
		}
		if repeats && lit {
			opens = true // the dim repeat gives way: the tap opens the schools
		}
		dim = !lit
	}
	f := buttons.Face{Label: `Cast`, Opens: true, Dim: dim, Warn: warnIfAtRisk(ctx.User.Character)}
	if repeats {
		f.Opens = opens
		f.Long, f.LongOpens = true, true
	}
	return f, true
}

// Line is the face's tap, read again at the press (tapRepeat): a tap that
// opens runs nothing, and a long press always opens.
func (castProvider) Line(ctx *buttons.Context, long bool) (string, bool) {
	if long || ctx == nil || ctx.User == nil || ctx.Room == nil || ctx.ScreenReader {
		return ``, false
	}
	rep, ok := newCastScan(ctx.Fresh()).tapRepeat()
	if !ok || rep.opens {
		return ``, false
	}
	return rep.line, true
}

// Level builds the tap's level (the repeat's target list, or the schools),
// the long press's (the schools), a school's spells or the Rhetoric moves,
// or a spell's or Taunt's targets: at most three levels (MaxDepth).
func (castProvider) Level(ctx *buttons.Context, d buttons.Descriptor) (buttons.LevelFace, bool) {
	if ctx == nil || ctx.User == nil || ctx.Room == nil {
		return buttons.LevelFace{}, false
	}
	s := castScanOf(ctx)
	if len(s.all()) == 0 && !s.anyRhetoric() {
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
	switch {
	case len(path) > 0 && path[0] == rhetoricSchool.id:
		return s.rhetoricLevel(path[1:])
	case len(path) == 0:
		return s.schoolsLevel()
	case len(path) == 1:
		return s.spellsLevel(path[0])
	case len(path) == 2:
		for _, cs := range s.all() {
			if cs.spell.SpellId == path[1] && castSchools[cs.school].id == path[0] {
				return s.targetLevel(cs)
			}
		}
	}
	return buttons.LevelFace{}, false
}

// tapLevel is the face's tap level: on a screen reader the schools with the
// repeat first (M14), dim or not; otherwise the last spell's target list
// when the face's tap repeats (tapRepeat) and the repeat opens it, else the
// schools.
func (s *castScan) tapLevel() (buttons.LevelFace, bool) {
	if s.ctx.ScreenReader {
		rep, ok := s.repeat()
		lf, _ := s.schoolsLevel()
		if ok {
			lf.Items = append([]buttons.Item{s.repeatItem(rep)}, lf.Items...)
		}
		return lf, len(lf.Items) > 0
	}
	if rep, ok := s.tapRepeat(); ok && rep.opens {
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
	it := buttons.Item{Key: castRepeatStep, Label: words, Aria: words, Icon: spellArtIcon(rep.cs.spell), Dim: spellDim(rep.cs, rep),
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
// order (M1), each opening its spells, then Rhetoric while a Rhetoric move
// is listed (E1), opening the moves.
func (s *castScan) schoolsLevel() (buttons.LevelFace, bool) {
	lf := buttons.LevelFace{}
	last := -1
	for _, cs := range s.all() {
		if cs.school == last {
			continue
		}
		last = cs.school
		lf.Items = append(lf.Items, schoolItem(castSchools[cs.school]))
	}
	if s.anyRhetoric() {
		lf.Items = append(lf.Items, schoolItem(rhetoricSchool))
	}
	return lf, len(lf.Items) > 0
}

// schoolItem is sc's item on the schools level: its word over its glyph,
// its full name for a screen reader, opening its level. A school only sorts
// the casts, so it is a group (#1044): a school of one spell shows the
// spell, and with no spell to cast the schools level opens Rhetoric's.
func schoolItem(sc castSchool) buttons.Item {
	return buttons.Item{Key: sc.id, Label: sc.word, Aria: sc.name, Icon: `art:schools/` + sc.id, Opens: true, Sub: sc.id, Group: true}
}

// rhetoricLevel is the Rhetoric moves (an empty rest, M15) or Taunt's
// target list (rest naming taunt): Attack's pick, aimed by taunt, out of a
// fight only.
func (s *castScan) rhetoricLevel(rest []string) (buttons.LevelFace, bool) {
	switch {
	case len(rest) == 0:
		lf := buttons.LevelFace{}
		for _, m := range rhetoricMoves {
			if s.rhetoricShows(m.verb) {
				lf.Items = append(lf.Items, s.rhetoricItem(m))
			}
		}
		return lf, len(lf.Items) > 0
	case len(rest) == 1 && rest[0] == verbTaunt && !s.combat && s.rhetoricShows(verbTaunt):
		sc := s.scan()
		return sc.selPickLevel(nil, sc.selectFor(ruleTaunt), ruleTaunt.verb)
	}
	return buttons.LevelFace{}, false
}

// rhetoricItem is one Rhetoric move (E1, M4, M15): its word over its glyph,
// dim while the special-move cooldown runs (the moves' own rule, K7) and a
// shout while its effect is on (shoutOn, owner ruling 2026-12-05). Rally
// and Warcry run bare. Taunt in a fight runs bare and keeps the foe, with
// no long press, and reads no list (U7); out of one it follows its
// selection (ruleTaunt, Attack's tap rule): it taunts the one hostile
// creature, its long press opening Attack's pick when that lists anyone
// else (offersMore), or else its tap opens the pick. The item is built
// here (P2: aria "Taunt", bound by rhetoricHolds too).
func (s *castScan) rhetoricItem(m rhetoricMove) buttons.Item {
	it := buttons.Item{Key: m.verb, Label: m.label, Aria: m.label, Icon: `art:rhetoric/` + m.verb, Line: m.verb,
		Dim: !actions.SpecialMoveReady(s.ctx.User.Character) || s.shoutOn(m.verb), Holds: rhetoricHolds(m.verb)}
	if m.verb != verbTaunt || s.combat {
		return it
	}
	sel := s.scan().selectFor(ruleTaunt)
	if sel.def == nil {
		it.Line, it.Opens, it.Sub = ``, true, verbTaunt
		return it
	}
	it.Line, it.Ref, it.Need = ruleTaunt.line(sel.def.ref), sel.def.ref, sel.def.need
	if sel.offersMore() {
		it.LongSub = verbTaunt
	}
	return it
}

// rhetoricHolds is a Rhetoric item's press-time check: the move is still
// listed (rhetoricShows, on the fresh context).
func rhetoricHolds(verb string) func(*buttons.Context) bool {
	return func(ctx *buttons.Context) bool { return newCastScan(ctx).rhetoricShows(verb) }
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
	it.Dim = spellDim(cs, tap)
	if tap.opens {
		it.Opens, it.Sub = true, sp.SpellId
		return it
	}
	it.Line = tap.line
	if tap.ref != `` {
		it.Ref, it.Need = tap.ref, messaging.SightShapes
	}
	if s.hasTargetLevel(cs) {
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
