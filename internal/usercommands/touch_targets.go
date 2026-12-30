package usercommands

// Targets on the touch deck: the one home (#779 plan 3d; spec
// docs/superpowers/specs/completed/2026-12-06-touch-target-selector-design.md).
//
// Every touch button that acts on something reads its target here. A
// targetRule says what kind of thing the button takes (targetKind), the
// sight a room object must be seen at, which candidates the game would
// accept (legal: the command's own check, never a copy of it), and the
// default target (defaultRule). selectFor returns the selection: the
// default, if any, and every legal target. A button turns it into items
// with selTapItem, selPickItems and selPickLevel, so every button behaves
// as Conviction Spike does (owner, 2026-12-06):
//
//   - a tap acts on the default;
//   - with no default, a tap opens the list;
//   - a long press opens the list when it holds a choice the tap does not make;
//   - with nothing legal the caller greys or hides the button, as it did before.
//
// Cost: candidates are scanned once per build per (kind, need, param) and
// selections memoised per rule; labels are made only when items are built
// (selPickItems, selTapItem), never by selectFor, so a round's top build
// makes none (VisibleLabels, guard 9).
//
// To add a button that acts on something: declare its rule below (or a
// constructor for a family, as spellRule, moveRule and enchantRule are),
// call selectFor, and build its items with the helpers. Never read what is
// here, what the player carries or wears, in another file:
// TestTouchTargets_OneHome fails.
//
// Typed commands keep their own defaults for now (owner, 2026-12-06:
// "Buttons only for now"); #1004 extends this to them.

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/combatvocab"
	"github.com/GoMudEngine/GoMud/internal/conversation"
	"github.com/GoMudEngine/GoMud/internal/crafting"
	"github.com/GoMudEngine/GoMud/internal/gamelock"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/spells"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/GoMudEngine/GoMud/internal/uuid"
)

// targetKind is what a rule's candidates are.
type targetKind int

const (
	tkFoe              targetKind = iota // Attack's list (B40): every shape; at full sight creatures CheckPlayerHarm allows, hostile first; never a player at full sight
	tkAlly                               // the player ("You"), then every shape, every player seen, creatures HelpSingleMobAllowed allows (M12)
	tkCreature                           // creatures seen at the rule's need
	tkPerson                             // creatures, then players, seen clearly (give, invite); then, for a need that takes shapes, every figure (follow)
	tkConsider                           // creatures at any sight, players only as shapes (B40)
	tkLookable                           // figures by name, corpses at a shape, floor items, containers; each with its own need; then the room's nouns in reading order and found hidden nouns (3n), none when look refuses
	tkCorpse                             // corpses made out at least as shapes, as Corpse and Loot list them today (a serial-0 corpse included: only the raise rule refuses an empty ref, U19)
	tkFloorItem                          // floor items seen clearly
	tkContainer                          // containers seen clearly; label CapitalizeStart(name), key and aria the name
	tkContainerContent                   // the items in container param, Ref the container, Holds inContainer
	tkLock                               // the locks on containers and known exits
	tkCarried                            // the backpack (itemReach)
	tkDealable                           // what a merchant can be shown: sold or appraised (itemReach; plan 3b-2b)
	tkThrowable                          // actions.CarriedThrowables
	tkIdentifiable                       // identify's pools
	tkWornSlot                           // buildSlotCandidates(param), each "<slot>#N", key the item's UUID, no Ref (plan 3d Task 9)
	tkStorable                           // what storage add stores (storageTakes): the backpack, then the component bag, each with its place (touch 3b-0a Task 8)
	tkStored                             // storage's slots, each named by its stored item's handle "@<uuid>", key that UUID, count the slot's (touch 3b-0a Task 8)
	tkFood                               // what eat and drink take (actions.FindFood, actions.EatTakes): the backpack, then the bandolier, each with its place (plan 3b-1b)
	tkPotion                             // what quaff takes (actions.FindPotion, actions.QuaffTakes): the bandolier, then the backpack, each with its place (plan 3b-1b)
	tkHeld                               // Items' carried list (plan 3b-2c): the bandolier, the component bag, the backpack (itemReach), stacked across them as pilesOf stacks; also where look reaches a carried thing
	tkWorn                               // Items' worn list and Remove's reach (plan 3b-2c): every worn item, one button each
	tkTakeOut                            // Take out's reach (plan 3b-2c): the places get takes an item out of by name ("get <ref> from bandolier"), each place's itemPlace.from
)

// The places an item list's aria names (pileItem).
const (
	placePack      = `in your pack`
	placeBag       = `in your component bag`
	placeStorage   = `in storage`
	placeBandolier = `in your bandolier`
	placeWorn      = `worn`
)

// itemPlace is one place a character holds items: its name, as an aria says
// it, and what is there. Items (plan 3b-2c) reads the rest: source is what
// Character.FindItem says of an item there (salvageableSourceFor reads it), ""
// for the worn slots, which it names slot by slot; from is the word get
// takes the item out of it by (get.go), "" where get takes nothing out;
// find is the character's own finder for the place, which reads an item
// handle or a pile ref as the commands that act there do.
type itemPlace struct {
	name   string
	held   func(c *characters.Character) []items.Item
	source string
	from   string
	find   func(c *characters.Character, ref string) (items.Item, bool)
}

// The places a character holds items (spec 3b section 3.2).
var (
	inPack = itemPlace{name: placePack, held: func(c *characters.Character) []items.Item { return c.Items },
		source: characters.InBackpack, find: (*characters.Character).FindInBackpack}
	inBandolier = itemPlace{name: placeBandolier, held: func(c *characters.Character) []items.Item { return c.PotionItems },
		source: characters.InBandolier, from: `bandolier`, find: (*characters.Character).FindInPotions}
	inBag = itemPlace{name: placeBag, held: func(c *characters.Character) []items.Item { return c.GetComponentBagContents() },
		source: characters.InComponentBag, from: `bag`, find: (*characters.Character).FindInComponents}
	onBody = itemPlace{name: placeWorn, held: func(c *characters.Character) []items.Item { return c.GetAllWornItems() },
		find: (*characters.Character).FindOnBody}
)

// itemReach is the one statement of where each item list looks (spec 3b
// section 3.2, "one reach per verb"), in the order its commands read the
// places: a stack in two places is one pile, named by the first, which is
// where the line takes from. (Identify's buttons name one item each, never a
// pile, so its order is only the order they are listed in.)
// TestItemReach_IsWhatEachCommandReaches runs every list's real commands in
// every place, and identify's finder, so a place missing here, or one a
// command does not reach, fails. Two lists say it themselves: Throw's is
// actions.CarriedThrowables, and holdsAnItem reads identify's places with no
// list built, since a face asks it each round (the same test holds it to
// this table).
var itemReach = map[targetKind][]itemPlace{
	tkCarried:      {inPack},
	tkDealable:     {inPack, inBandolier, inBag},
	tkIdentifiable: {inPack, onBody, inBandolier, inBag},
	tkStorable:     {inPack, inBag},
	tkFood:         {inPack, inBandolier},
	tkPotion:       {inBandolier, inPack},
	// Items (plan 3b-2c), in the order spec 3b section 3.1 shows the places:
	// the worn items, then the carried ones, a stack in several of them one
	// button where its first copies are (owner 2026-12-21, "One button").
	// Each of Items' actions reads its reach from a row here
	// (touch_held.go's heldActions): Remove the worn row, Take out its own,
	// Look at the worn and the carried rows together.
	tkWorn:    {onBody},
	tkHeld:    {inBandolier, inBag, inPack},
	tkTakeOut: {inBandolier, inBag},
}

// candKey is one candidate scan: a build scans each once.
type candKey struct {
	kind  targetKind
	need  messaging.SightDecision
	param string
}

// defaultRule is how a rule picks its default target.
type defaultRule int

const (
	dfNone              defaultRule = iota // never acts from one tap (Steal, Give, Plant, Identify, the shop lists)
	dfOnlyOne                              // the only candidate (Talk, Consider, Get, Loot, Corpse, Container, a raise)
	dfOneHostile                           // the one hostile creature (Attack out of a fight, D20)
	dfFoeElseOneHostile                    // bare in a fight (the game aims), one hostile out of one (harmful spells, Taunt; 3e E6)
	dfGameAims                             // bare in a fight, none out of one (a melee move)
	dfCombatTargetNamed                    // names the combat target in a fight, whatever it is (fire, U5); none out of one
	dfSelf                                 // bare, landing on the player (a helpful spell; Look's room)
	dfBareIfOnly                           // bare with exactly one candidate, which the command picks itself (an enchant)
)

// targetRule is how one button verb finds what it acts on.
type targetRule struct {
	name  string // the memo key: unique per rule (a constructor adds its id)
	verb  string // the aria's start: "Talk to", "Conviction Spike at"
	kind  targetKind
	param string                  // tkContainerContent: the container; tkWornSlot: the target type
	need  messaging.SightDecision // tkFoe, tkAlly, tkCreature, tkPerson, tkConsider: candidates seen at need or better; other kinds fix their own
	legal func(s *interactScan, c candidate) bool
	deflt defaultRule
	line  func(ref string) string // the typed line; ref "" is the bare line; nil when the caller builds lines (Give, Plant, the shop) or the pick opens a level instead (Corpse, Container, Lock, Recipient)
}

// candidate is one thing a rule may act on. Kept small: the round build
// has little room (U24, Rules). Its label is made lazily (s.targetLabel),
// never by selectFor.
type candidate struct {
	ref      string                  // what the line names
	thing    *actions.VisibleThing   // a room object's entry in s.seen().Things (label and cell key come from it); nil otherwise
	item     *items.Item             // an item candidate's item, named lazily (targetLabel); nil otherwise
	name     string                  // a fixed label ("You", a container's capitalized name); "" names it from thing or item
	ariaName string                  // the name the aria uses when it differs from the label ("yourself"; a container's plain name)
	key      string                  // the cell key; "" means cellKey(thing) for a room object, else ref
	param    string                  // its scan's param, which its press check names: the container holding the item (tkContainerContent), the enchant's target type (tkWornSlot)
	room     bool                    // bound by ref and need (fire's named combat target is a room object with no thing)
	need     messaging.SightDecision // room objects only
	check    holdsCheck              // the press check it is bound by too (U16), built only when an item is made (holds)
	idx      int                     // its place in its scan's source: s.locks (tkLock), buildSlotCandidates (tkWornSlot), storage's slots (tkStored)
	place    string                  // where an item candidate is held, as an aria names it (tkStorable, tkStored, tkFood, tkPotion); "" the pack
	count    int                     // tkStored: how many the slot holds
	hostile  bool                    // tkFoe: a creature hostile to the player
	self     bool                    // tkAlly's "You"
	noun     bool                    // a room noun or found hidden noun (3n): ref is its key, name its button text, ariaName its key named by rooms.NounWithThe; its cell key "noun:" + ref is made only when an item is (targetItem)
}

// holdsCheck names the press-time check a candidate is bound by besides its
// ref, so a pass over the candidates builds no closure: holds builds it,
// only when an item is made.
type holdsCheck uint8

const (
	holdsNone        holdsCheck = iota // no check beyond the ref
	holdsCarries                       // carries(ref): still in the backpack
	holdsAnywhere                      // carriedAnywhere(ref): still in the backpack or the bandolier
	holdsFinds                         // findsItem(ref): identify still finds it
	holdsInContainer                   // inContainer(param, ref): still in that container, unlocked
	holdsWorn                          // wornHolds(param, idx, UUID): still the idx-th worn item of that target type
	holdsNoun                          // hasNoun(ref): the room still has the noun, or the found hidden noun
	holdsStorable                      // storesPile(key) on its pile: storage add still stores a copy of it (carriedPile.holds)
	holdsStored                        // inStorage(ref): storage still holds a slot with that handle
	holdsFood                          // eatsPile(key) on its pile: eat still finds an edible copy not gone bad (carriedPile.holds)
	holdsPotion                        // quaffsPile(key) on its pile: quaff still finds a drinkable copy not already sustained (carriedPile.holds)
	holdsDealable                      // dealsPile(key) on its pile: sell still finds a copy (carriedPile.holds)
)

// holds is c's press-time check, built from its tag by the check's own
// builder (so the golden record's holds names are the builders'), nil for
// none.
func (c candidate) holds() func(*buttons.Context) bool {
	switch c.check {
	case holdsCarries:
		return carries(c.ref)
	case holdsAnywhere:
		return carriedAnywhere(c.ref)
	case holdsFinds:
		return findsItem(c.ref)
	case holdsInContainer:
		return inContainer(c.param, c.ref)
	case holdsWorn:
		return wornHolds(c.param, c.idx, c.item.UUID)
	case holdsNoun:
		return hasNoun(c.ref)
	case holdsStored:
		return inStorage(c.ref)
	}
	// holdsStorable, holdsFood, holdsPotion and holdsDealable bind a pile, never one copy:
	// carriedPile.holds builds them from the pile's key.
	return nil
}

// selection is a rule's candidates now. list is the scan's own slice when
// no rule filters it: callers read it and never change it.
type selection struct {
	rule    *targetRule
	list    []candidate
	def     *candidate // nil: no default
	bare    bool       // the tap sends the bare line
	bareRef string     // the ref the bare line reaches (the combat target; "" the player; the one slot), so the list entry the tap covers is not "another choice"
}

// candEntry is one scan in the build's cache (interactScan.cands).
type candEntry struct {
	key  candKey
	list []candidate
}

// selEntry is one selection in the build's memo (interactScan.sels), by
// its rule's name.
type selEntry struct {
	name string
	sel  selection
}

// foeClass is a thing's place in tkFoe's list, read once per build
// (interactScan.foeMemo), so a face read and a level of one build ask
// CheckPlayerHarm and HostileTo of each creature once.
type foeClass uint8

const (
	foeUnread  foeClass = iota // not yet read this build
	foeOut                     // not listed: a player at full sight, a protected creature, an object
	foeRest                    // listed after the hostile ones: a shape, a creature CheckPlayerHarm allows
	foeHostile                 // listed first: a creature at full sight hostile to the player
)

// ruleBackpack is the backpack: Give, Plant and Offer list it (plan 3d Task
// 4). ruleDealable is what Sell and Appraise list: the backpack, the
// bandolier and the component bag (plan 3b-2b).
var (
	ruleBackpack = &targetRule{name: `backpack`, kind: tkCarried}
	ruleDealable = &targetRule{name: `dealable`, kind: tkDealable}
)

// ruleStorable and ruleStored are Storage's Put in and Take out (touch
// 3b-0a Task 8): what storage add stores, and storage's slots.
var (
	ruleStorable = &targetRule{name: `storable`, kind: tkStorable}
	ruleStored   = &targetRule{name: `stored`, kind: tkStored}
)

// ruleWorn and ruleHeld are Items' list (plan 3b-2c): what is worn
// (tkWorn), then what is carried (tkHeld). Its buttons are built by
// touch_held.go through heldPiles.
var (
	ruleWorn = &targetRule{name: `worn`, kind: tkWorn}
	ruleHeld = &targetRule{name: `held`, kind: tkHeld}
)

// ruleFood and rulePotion are Recover's Eat or drink and Quaff (plan 3b-1b).
var (
	ruleFood   = &targetRule{name: `food`, kind: tkFood}
	rulePotion = &targetRule{name: `potion`, kind: tkPotion}
)

// containerContentRule is the contents of the container name: the
// container's row lists them (containerContents), building each item itself
// (P2: its "Take X from the Y" aria).
func containerContentRule(name string) *targetRule {
	return &targetRule{name: `contents:` + name, kind: tkContainerContent, param: name}
}

// Interact's rows (plan 3d Task 4). Give, Plant and Offer read ruleBackpack,
// Sell and Appraise ruleDealable, and Give and Plant ruleRecipient or ruleMark and build their own items
// (P2: two picks, the caller's own aria).
var (
	// ruleTalk is whom Talk reaches: one talks at once, several pick (7.1).
	ruleTalk = &targetRule{name: `talk`, verb: `Talk to`, kind: tkCreature, need: messaging.SightFull, legal: talkable, deflt: dfOnlyOne, line: lineFor(`talk`)}
	// ruleConsider is what Consider sizes up (B40).
	ruleConsider = &targetRule{name: `consider`, verb: `Consider`, kind: tkConsider, need: messaging.SightShapes, deflt: dfOnlyOne, line: lineFor(`consider`)}
	// ruleLook is Look: the room from a tap, what is here from the long press.
	ruleLook = &targetRule{name: `look`, verb: `Look at`, kind: tkLookable, deflt: dfSelf, line: func(ref string) string { return strings.TrimSpace(`look ` + ref) }}
	// ruleGet is what Get takes from the floor.
	ruleGet = &targetRule{name: `get`, verb: `Take`, kind: tkFloorItem, deflt: dfOnlyOne, line: lineFor(`get`)}
	// ruleLoot is the corpses Loot would take from (D1).
	ruleLoot = &targetRule{name: `loot`, verb: `Loot`, kind: tkCorpse, legal: lootableTarget, deflt: dfOnlyOne, line: lineFor(`loot`)}
	// ruleCorpse is the corpses Corpse opens Assess and Salvage on (D1).
	ruleCorpse = &targetRule{name: `corpse`, verb: `The`, kind: tkCorpse, deflt: dfOnlyOne}
	// ruleContainer is the containers no lock keeps shut (P13; a locked one
	// is Open's).
	ruleContainer = &targetRule{name: `container`, verb: `The`, kind: tkContainer, legal: unlockedContainer, deflt: dfOnlyOne}
	// ruleLock is the locks the player can do something with (B14).
	ruleLock = &targetRule{name: `lock`, verb: `The`, kind: tkLock, legal: actionableLock, deflt: dfNone}
	// ruleRecipient is whom Give hands an item to.
	ruleRecipient = &targetRule{name: `give-to`, kind: tkPerson, deflt: dfNone}
	// ruleMark is whom a thief may steal from or plant on: a theft never
	// runs from one tap.
	ruleMark = &targetRule{name: `mark`, verb: `Steal from`, kind: tkCreature, need: messaging.SightFull, deflt: dfNone, line: lineFor(`steal`)}
	// ruleShadow is whom a skulker may shadow (plan 3b-1a): any creature
	// seen, at a shape too, since Shadow aims by sight and admits an id
	// there (AimBySight); never a default, a shadow is chosen.
	ruleShadow = &targetRule{name: `shadow`, verb: `Shadow`, kind: tkCreature, need: messaging.SightShapes, deflt: dfNone, line: lineFor(`shadow`)}
	// ruleFollow is whom Follow may follow (plan 3b-1c-2; owner 2026-12-12,
	// "Players and creatures"): everyone made out, at a shape too, since
	// follow aims by sight and admits an id there (AimBySight).
	ruleFollow = &targetRule{name: `follow`, verb: `Follow`, kind: tkPerson, need: messaging.SightShapes, deflt: dfNone, line: lineFor(`follow`)}
	// ruleInvite is whom Invite may ask: players seen clearly, since a shape
	// does not say who is a player.
	ruleInvite = &targetRule{name: `invite`, verb: `Invite`, kind: tkPerson, legal: canInvite, deflt: dfNone, line: lineFor(`party invite`)}
	// ruleDisenchant is the carried items holding an enchantment disenchant
	// strips (P12).
	ruleDisenchant = &targetRule{name: `disenchant`, verb: `Strip the enchantment from`, kind: tkCarried, legal: enchantedTarget, deflt: dfNone, line: lineFor(`disenchant`)}
)

// enchantRule is the slot pick of the enchant r (spec 4.3, plan 3d Task 9):
// the worn items of r's target type, each line naming its slot as typing
// does ("craft Test Bond ring#2"). It is built and selected only where the
// pick opens (slotLevel, behind slotPickOpens; P3): with one slot or none,
// the recipe item's bare line is recipeItems' own Line, never this rule's.
// dfBareIfOnly is kept so a selection of one candidate stays bare, as typed
// craft picks the only one itself. The recipe item counts the slots with
// countOf (P4).
func enchantRule(r *crafting.RecipeSpec) *targetRule {
	return &targetRule{name: `enchant:` + r.RecipeId, verb: r.Name + ` on your`, kind: tkWornSlot, param: r.TargetType, deflt: dfBareIfOnly,
		line: func(ref string) string { return strings.TrimSpace(`craft ` + r.Name + ` ` + ref) }}
}

// Attack's rows (plan 3d Task 5).
var (
	// ruleAttack is whom Attack's pick attacks out of a fight (K15): every
	// shape, and at full sight each creature CheckPlayerHarm allows, hostile
	// ones first; its tap acts on the one hostile creature (K13, D20).
	ruleAttack = &targetRule{name: `attack`, verb: `Attack`, kind: tkFoe, need: messaging.SightShapes, deflt: dfOneHostile, line: lineFor(`attack`)}
	// ruleSwitch is Attack's pick in a fight with several foes: the same list,
	// each line switching the combat target (S16).
	ruleSwitch = &targetRule{name: `target-switch`, verb: `Target`, kind: tkFoe, need: messaging.SightShapes, deflt: dfNone, line: lineFor(`target`)}
	// ruleTaunt is whom Taunt names out of a fight (M15): Attack's list, aimed
	// by taunt; its item acts on the one hostile creature, and in a fight
	// Taunt runs bare and reads no list (rhetoricItem, U7).
	ruleTaunt = &targetRule{name: `taunt`, verb: `Taunt`, kind: tkFoe, need: messaging.SightShapes, deflt: dfFoeElseOneHostile, line: lineFor(verbTaunt)}
)

// moveRules are the special moves' rules by verb, built once at package
// init from actions.PlayerMoves, a fixed list (P3), so a round's build
// makes none. A move that aims at nothing has none (moveRule).
var moveRules = buildMoveRules()

// buildMoveRules is one rule per move that aims at something (U23): throw
// lists the throwables; fire names the combat target in a fight
// (dfCombatTargetNamed); a melee move runs bare in a fight, where the game
// keeps the target (dfGameAims). Out of a fight each lists Attack's list at
// the move's own sight (aimNeed). Every aria starts with the move's word.
func buildMoveRules() map[string]*targetRule {
	out := make(map[string]*targetRule, len(actions.PlayerMoves))
	for _, m := range actions.PlayerMoves {
		r := &targetRule{name: `move:` + m.Verb, verb: m.Label, kind: tkFoe, need: aimNeed(m), deflt: dfGameAims, line: lineFor(m.Verb)}
		switch m.Aim {
		case actions.MoveAimNone:
			continue
		case actions.MoveAimItem:
			r.kind, r.need, r.deflt = tkThrowable, 0, dfNone
		case actions.MoveAimNamed:
			r.deflt = dfCombatTargetNamed
		}
		out[m.Verb] = r
	}
	return out
}

// moveRule is m's rule, nil for a move that aims at nothing (venom-coat,
// cocoon), which always runs bare (U23).
func moveRule(m actions.PlayerMove) *targetRule { return moveRules[m.Verb] }

// Spell targeting on the touch deck (#779, plan 3e task 11; owner
// 2026-12-05 E5 to E7, decision M12; plan 3d Task 6). A spell's tap casts
// at once: a harmful one at the foe in a fight and, out of one, by Attack's
// tap rule (the one hostile creature here, else the target list opens; dim
// with nothing here to cast at); a helpful one at the player. Its long
// press lists the targets it may legally be cast at, and never one it may
// not. Each list asks the gate cast itself runs: Attack's list, built on
// mobs.CheckPlayerHarm (the policy rejectHarmTarget applies), for a harmful
// spell; actions.HelpSingleMobAllowed for a creature a helpful spell would
// land on; actions.FindRaiseCorpse, the raise's own corpse gate, for a
// raise (raiseTakes); Character.FindItemOrBagRef's pools for identify.
// Below full sight every shape is listed, as Attack's pick lists them (E7,
// B40): telling which shape is a legal target would tell which is which,
// so the game refuses an illegal one as typed. A harmful area spell has no
// list; it is dim while actions.AreaHarmTargets, the list the cast itself
// refuses by, is empty (owner ruling 2026-12-05). spellRule is a spell's
// rule, built only where a level or an item needs its selection; Cast's
// face reads the iterator alone (castScan.spellTap, legalTarget, P4).

// spellAim is how a spell takes a target on the deck.
type spellAim int

const (
	// aimsNone casts with no target and has no target list: a helpful area
	// spell, a self spell, a helpful multi spell (a player's lands on them and
	// their party whatever is named, InitiateCast), a corpse-free summon
	// (resolveCompanionSummon reads no target, so summon-hive-swarm and
	// summon-steppe-spirit, though `single`, aim at no one) and the fold
	// pair (castCasterOnly).
	aimsNone spellAim = iota
	// aimsFoe is a harmful single or multi spell.
	aimsFoe
	// aimsAlly is a helpful single spell.
	aimsAlly
	// aimsCorpse raises a corpse (SummonRequiresCorpse).
	aimsCorpse
	// aimsItem reads a carried item (effect identify).
	aimsItem
	// aimsArea is a harmful area spell: it casts bare and has no target
	// list, and is dim while actions.AreaHarmTargets, the list the cast
	// refuses by, holds no one (owner ruling 2026-12-05).
	aimsArea
)

// castCasterOnly are the helpful `single` spells whose effect lands on the
// caster whoever is named: fold-anchor and fold-recall run Go hooks that act
// on the caster alone (hooks/spell_resolution.go, the "fold-anchor" and
// "fold-recall" arms of resolveSpell's hook switch), so another target would
// be a list the spell does not honour (E5).
var castCasterOnly = map[string]bool{`fold-anchor`: true, `fold-recall`: true}

// spellAimOf is sp's kind.
func spellAimOf(sp *spells.SpellData) spellAim {
	switch {
	case sp.SummonRequiresCorpse:
		return aimsCorpse
	case sp.EffectType == `identify`:
		return aimsItem
	case sp.Targeting == combatvocab.TargetArea && sp.IsHarm():
		return aimsArea
	case sp.Targeting == combatvocab.TargetArea, sp.Targeting == combatvocab.TargetSelf,
		sp.SummonMobId > 0, castCasterOnly[sp.SpellId]:
		return aimsNone
	case sp.IsHarm():
		return aimsFoe
	case sp.Targeting == combatvocab.TargetSingle:
		return aimsAlly
	}
	return aimsNone
}

// spellRule is sp's target rule, nil for a spell that takes no target
// (aimsNone, aimsArea: it casts bare; every caller checks for nil). Each
// kind asks the gate the cast itself runs (plan 3e M12): Attack's list for
// a harmful spell, HelpSingleMobAllowed for a helpful one, FindRaiseCorpse
// for a raise (raiseTakes), FindItemOrBagRef's pools for identify. It is
// built only where a level or an item needs the selection, never on the
// face path (P3, P4); a second call for one spell in one build is a memo
// hit by its name.
func spellRule(sp *spells.SpellData) *targetRule {
	name := `spell:` + sp.SpellId
	line := func(ref string) string { return castLine(sp, ref) }
	switch spellAimOf(sp) {
	case aimsFoe:
		return &targetRule{name: name, verb: sp.Name + ` at`, kind: tkFoe, need: messaging.SightShapes, deflt: dfFoeElseOneHostile, line: line}
	case aimsAlly:
		return &targetRule{name: name, verb: sp.Name + ` on`, kind: tkAlly, need: messaging.SightShapes, deflt: dfSelf, line: line}
	case aimsCorpse:
		return &targetRule{name: name, verb: sp.Name + ` on`, kind: tkCorpse, deflt: dfOnlyOne, line: line,
			legal: func(s *interactScan, c candidate) bool { return raiseTakes(s, sp, c.ref) }}
	case aimsItem:
		return &targetRule{name: name, verb: sp.Name, kind: tkIdentifiable, deflt: dfNone, line: line}
	}
	return nil
}

// raiseTakes is the raise rule's legal check (P15): sp would raise the
// corpse ref names, by FindRaiseCorpse, the gate the cast runs. An empty
// ref (a serial-0 corpse) is refused, since FindRaiseCorpse would fall
// through to a bare selection that may take another corpse (U19).
func raiseTakes(s *interactScan, sp *spells.SpellData, ref string) bool {
	if ref == `` {
		return false
	}
	idx, _, _ := actions.FindRaiseCorpse(s.room, s.user.Character, sp, ref)
	return idx >= 0
}

// talkable is talk's rule: a creature awake (talk refuses a sleeper,
// actions.RefuseMobIfAsleep) with topics to offer by the rule the talk
// marker and talk read (conversation.TopicsFor: a dialogue file, not
// charmed; review I2).
func talkable(_ *interactScan, c candidate) bool {
	m := mobOf(c.ref)
	if m != nil && actions.TargetAsleep(&m.Character) {
		return false
	}
	return conversation.TopicsFor(m) != nil
}

// lootableTarget is loot's rule (lootable, D1) for the corpse c names.
func lootableTarget(s *interactScan, c candidate) bool { return s.lootable(s.corpseOf(c.ref)) }

// unlockedContainer is a container no lock keeps shut.
func unlockedContainer(s *interactScan, c candidate) bool {
	ct, ok := s.room.Containers[c.ref]
	return ok && !ct.Lock.IsLocked()
}

// actionableLock is a lock the player can do something with (lockActions).
func actionableLock(s *interactScan, c candidate) bool {
	return len(s.lockActions(s.locks[c.idx])) > 0
}

// enchantedTarget is a carried item holding an enchantment disenchant strips.
func enchantedTarget(_ *interactScan, c candidate) bool { return c.item.HasChrysalisEnchantment() }

// interactScanMemo is the build memo key of the one scan.
const interactScanMemo = `interact-scan`

// interactScanOf is ctx's scan, built once per context, so Interact, Attack
// (attackScanOf embeds it) and Cast (castScan.scan) share one scan, one
// candidate cache and one label map per build. It reads nothing when built:
// the room's things are read on first use (seen), so a face or a press
// check that reads no target scans nothing (U24).
func interactScanOf(ctx *buttons.Context) *interactScan {
	return ctx.Memo(interactScanMemo, func() any { return newInteractScan(ctx) }).(*interactScan)
}

// seen is what the player sees here, read through ctx's memo (D18).
func (s *interactScan) seen() actions.Visible { return s.ctx.Visible() }

// scan is the build's one interactScan (interactScanOf), reached only where
// a Cast target is read.
func (s *castScan) scan() *interactScan { return interactScanOf(s.ctx) }

// selectFor is r's selection now: its candidates (candidatesOf), filtered by
// r.legal, with r's default. It is memoised by r's name for the build; a
// memo hit whose rule has that name but another kind, param, need or
// default is a clash (clashOf).
func (s *interactScan) selectFor(r *targetRule) selection {
	for _, e := range s.sels {
		if e.name != r.name {
			continue
		}
		if e.sel.rule == r || !clashOf(e.sel.rule, r) {
			return e.sel
		}
		ruleClash(e.sel.rule, r)
		return s.selectNow(r)
	}
	sel := s.selectNow(r)
	s.sels = append(s.sels, selEntry{name: r.name, sel: sel})
	return sel
}

// clashOf reports whether two rules of one name differ in what they select.
func clashOf(a, b *targetRule) bool {
	return a.kind != b.kind || a.param != b.param || a.need != b.need || a.deflt != b.deflt
}

// ruleClashLogged holds the rule names whose clash has been logged, so each
// is logged once (P5: a clash in the game logs one line, never one a round).
// It is the selector's one package-level state, kept outside any build
// because a build lasts one round; a sync.Map, so it is safe for concurrent
// use should builds ever run off the main loop.
var ruleClashLogged sync.Map

// ruleClash reports two rules sharing a name (P5): a panic in a test
// binary, where TestTargets_RuleNamesAreUnique and the deck tests find it;
// in the game one log line per name, since a panic would freeze that
// player's deck every round.
func ruleClash(had, r *targetRule) {
	msg := fmt.Sprintf(`touch target rule %q names two rules (kind %d and %d)`, r.name, had.kind, r.kind)
	if testing.Testing() {
		panic(msg)
	}
	if _, logged := ruleClashLogged.LoadOrStore(r.name, true); !logged {
		mudlog.Error(`TouchTargets`, `error`, msg)
	}
}

// selectNow builds r's selection without the memo.
func (s *interactScan) selectNow(r *targetRule) selection {
	sel := selection{rule: r, list: s.candidatesOf(r)}
	if r.legal != nil {
		list := make([]candidate, 0, len(sel.list))
		for _, c := range sel.list {
			if r.legal(s, c) {
				list = append(list, c)
			}
		}
		sel.list = list
	}
	switch r.deflt {
	case dfOnlyOne:
		if len(sel.list) == 1 {
			sel.def = &sel.list[0]
		}
	case dfOneHostile:
		sel.def = oneHostileIn(sel.list)
	case dfFoeElseOneHostile:
		if s.combat {
			sel.bare = true
			sel.bareRef, _ = combatTargetRef(s.user.Character.CurrentCombatTarget())
		} else {
			sel.def = oneHostileIn(sel.list)
		}
	case dfGameAims:
		if s.combat {
			sel.bare = true
			sel.bareRef, _ = combatTargetRef(s.user.Character.CurrentCombatTarget())
		}
	case dfCombatTargetNamed:
		if !s.combat {
			break
		}
		if ref, ok := combatTargetRef(s.user.Character.CurrentCombatTarget()); ok {
			def := candidate{ref: ref, room: true, need: messaging.SightFull}
			for i := range sel.list {
				if sel.list[i].ref == ref {
					def.thing = sel.list[i].thing
					break
				}
			}
			sel.def = &def
		}
	case dfSelf:
		sel.bare = true
	case dfBareIfOnly:
		if len(sel.list) == 1 {
			sel.bare, sel.bareRef = true, sel.list[0].ref
		}
	}
	return sel
}

// oneHostileIn is the one hostile candidate of list (hostile ones lead it),
// nil unless there is exactly one.
func oneHostileIn(list []candidate) *candidate {
	if len(list) == 0 || !list[0].hostile || (len(list) > 1 && list[1].hostile) {
		return nil
	}
	return &list[0]
}

// candidatesOf is r's candidates before its legal check, from the build's
// cache.
func (s *interactScan) candidatesOf(r *targetRule) []candidate {
	return s.candidatesFor(r.key())
}

// key is the candidate scan r reads: a face counts it (countOf) without
// building r's selection (P4).
func (r *targetRule) key() candKey { return candKey{kind: r.kind, need: r.need, param: r.param} }

// candidatesFor is k's candidates as a list, collected once per build from
// eachCandidate and kept. Levels and items read it; a face never does (P4).
func (s *interactScan) candidatesFor(k candKey) []candidate {
	for _, e := range s.cands {
		if e.key == k {
			return e.list
		}
	}
	var list []candidate
	s.eachCandidate(k, func(c candidate) bool {
		list = append(list, c)
		return true
	})
	// Full to its capacity, so a caller's append copies instead of writing
	// into the array every caller of this build shares.
	list = list[:len(list):len(list)]
	s.cands = append(s.cands, candEntry{key: k, list: list})
	return list
}

// foeKey is Attack's list: every figure at shapes or better.
var foeKey = candKey{kind: tkFoe, need: messaging.SightShapes}

// countOf is how many candidates k has now, counted without a list (P4).
// The worn slots are the exception: they are counted from the build's
// candidate cache (candidatesFor), so a Craft level with several enchants
// of one target type reads that type's slots once, and the slot pick
// reuses the list. No face counts them (only Craft's levels do).
func (s *interactScan) countOf(k candKey) int {
	if k.kind == tkWornSlot {
		return len(s.candidatesFor(k))
	}
	n := 0
	s.eachCandidate(k, func(candidate) bool {
		n++
		return true
	})
	return n
}

// listed reports whether ref is one of k's candidates now, without a list
// (P4).
func (s *interactScan) listed(k candKey, ref string) bool {
	found := false
	s.eachCandidate(k, func(c candidate) bool {
		found = c.ref == ref
		return !found
	})
	return found
}

// oneHostileRef is Attack's tap rule out of a fight (K13, D20): the creature
// the tap acts on when exactly one creature here, seen clearly, is hostile
// to the player; ok false otherwise. It reads the list without building it
// (P4), so a face may ask it every round.
func (s *interactScan) oneHostileRef() (actions.VisibleThing, bool) {
	var one actions.VisibleThing
	n := 0
	s.eachCandidate(foeKey, func(c candidate) bool {
		if !c.hostile {
			return false
		}
		n++
		one = *c.thing
		return n < 2
	})
	return one, n == 1
}

// oneRaisable is a raise's tap rule (spellTap): how many corpses here sp
// would raise (raiseTakes), counted to two, and the ref of the first. It
// reads the corpse list without building it or the raise's rule (P4), so a
// face may ask it every round.
func (s *interactScan) oneRaisable(sp *spells.SpellData) (ref string, n int) {
	s.eachCandidate(candKey{kind: tkCorpse}, func(c candidate) bool {
		if !raiseTakes(s, sp, c.ref) {
			return true
		}
		if n++; n == 1 {
			ref = c.ref
		}
		return n < 2
	})
	return ref, n
}

// roomCandidate is th as a candidate bound by its ref at need. Container
// labels are capitalized uniformly across Look, Open/locks, Get, and Put
// (#1025) while keeping key and ariaName lowercase.
func roomCandidate(th *actions.VisibleThing, need messaging.SightDecision) candidate {
	c := candidate{ref: th.Ref, thing: th, room: true, need: need}
	if th.Kind == actions.VisibleContainer {
		c.name, c.key, c.ariaName = messaging.CapitalizeStart(th.Ref), th.Ref, th.Ref
	}
	return c
}

// eachCandidate yields k's candidates in order, building no list: every
// kind's logic, once (plan 3d Task 3). yield returns false to stop. Each
// call counts as one scan (scans), the number the top build's guard pins.
func (s *interactScan) eachCandidate(k candKey, yield func(candidate) bool) {
	s.scans++
	things := s.seen().Things
	switch k.kind {
	case tkFoe:
		// A figure made out only as a shape is listed whatever it is (B40):
		// players and creatures look alike as shapes, so leaving out a
		// player, a companion or a creature players may not attack would
		// tell the player which figure is which; its line names the ref
		// typing would ("@N" for a player) and the game allows or refuses it
		// as typed. A shape is never hostile, so never the tap's target. At
		// full sight only a creature mobs.CheckPlayerHarm allows is listed,
		// never a player (PvP stays typed), and a hostile one
		// (actions.HostileTo) leads the list.
		for _, class := range [...]foeClass{foeHostile, foeRest} {
			for i := range things {
				if s.foeClassOf(i) != class || things[i].Sight > k.need {
					continue
				}
				c := roomCandidate(&things[i], k.need)
				c.hostile = class == foeHostile
				if !yield(c) {
					return
				}
			}
		}
	case tkAlly:
		// The player first, then what a helpful single spell may land on
		// (M12): every shape below full sight (E7), each player seen, and
		// each creature seen that HelpSingleMobAllowed puts on the player's
		// side, the gate InitiateCast runs for a named creature.
		if !yield(candidate{self: true, key: `self`, name: `You`, ariaName: `yourself`}) {
			return
		}
		var actor actions.Actor
		for i := range things {
			th := &things[i]
			if th.Sight > k.need {
				continue
			}
			switch {
			case th.Shape(), th.Kind == actions.VisiblePlayer:
			case th.Kind == actions.VisibleCreature:
				if actor == nil {
					actor = actions.NewUserActorInRoom(s.user, s.room)
				}
				if m := mobOf(th.Ref); m == nil || !actions.HelpSingleMobAllowed(actor, m) {
					continue
				}
			default:
				continue
			}
			if !yield(roomCandidate(th, k.need)) {
				return
			}
		}
	case tkCreature, tkFloorItem, tkCorpse, tkContainer:
		// One kind of thing at a sight: creatures at the rule's need, floor
		// items and containers named, corpses at a shape too.
		kind, need := actions.VisibleCreature, k.need
		switch k.kind {
		case tkFloorItem:
			kind, need = actions.VisibleItem, messaging.SightFull
		case tkCorpse:
			kind, need = actions.VisibleCorpse, messaging.SightShapes
		case tkContainer:
			kind, need = actions.VisibleContainer, messaging.SightFull
		}
		for i := range things {
			th := &things[i]
			if th.Kind != kind || th.Sight > need {
				continue
			}
			if !yield(roomCandidate(th, need)) {
				return
			}
		}
	case tkPerson:
		// The creatures and players the player can name: creatures first.
		for _, kind := range [...]actions.VisibleKind{actions.VisibleCreature, actions.VisiblePlayer} {
			for i := range things {
				if things[i].Kind != kind || things[i].Sight > messaging.SightFull {
					continue
				}
				if !yield(roomCandidate(&things[i], k.need)) {
					return
				}
			}
		}
		// Then, for a rule that takes shapes (Follow), every figure in
		// VisibleHere's order, the one Consider and a typed "2.figure" count
		// by, so "Figure #2" is the same figure everywhere (B40).
		for i := range things {
			th := &things[i]
			if !th.Shape() || th.Sight > k.need || (th.Kind != actions.VisibleCreature && th.Kind != actions.VisiblePlayer) {
				continue
			}
			if !yield(roomCandidate(th, k.need)) {
				return
			}
		}
	case tkConsider:
		// Consider aims by sight (F42): at clear sight the creatures, as
		// spec 7.1 says; below it every figure, players included, in
		// VisibleHere's order, so the labels are VisibleLabels' one
		// "Figure #N" numbering. A player and a creature look alike as
		// shapes, so leaving players out there would tell the player which
		// figure is a creature; typed consider accepts a player too
		// (internal/usercommands/consider.go:37-38, ResolveTargetActor; and
		// aimIdForm takes "@N" at shapes, internal/actions/sight_aim.go:147-153).
		// Decision B40.
		for i := range things {
			th := &things[i]
			switch {
			case th.Kind == actions.VisibleCreature && th.Sight <= k.need:
			case th.Kind == actions.VisiblePlayer && th.Sight == messaging.SightShapes:
			default:
				continue
			}
			if !yield(roomCandidate(th, k.need)) {
				return
			}
		}
	case tkLookable:
		// Creatures and players by name (look #N resolves nothing at
		// shapes, F40), corpses at a shape, floor items and containers.
		for i := range things {
			need := messaging.SightFull
			if things[i].Kind == actions.VisibleCorpse {
				need = messaging.SightShapes
			}
			if things[i].Sight > need {
				continue
			}
			if !yield(roomCandidate(&things[i], need)) {
				return
			}
		}
		// Then the room's nouns in reading order and the hidden nouns this
		// player has found (3n), as typed look reaches them (FindLookNoun):
		// none when look refuses (blind, pitch dark), and none Look's list
		// leaves out (Room.NounLeftOffDeck, the one rule). The label is the
		// button text, first letter capitalised as containers' are.
		if s.seen().Sight == messaging.SightNone {
			return
		}
		figures := s.namedFigures()
		for _, key := range s.room.NounReadingOrder() {
			if s.room.NounLeftOffDeck(s.user.Character, key, figures) {
				continue
			}
			if !yield(nounCandidate(s.room, key)) {
				return
			}
		}
		for _, key := range s.room.HiddenNounKeys() {
			if !s.room.HiddenNounKnownTo(s.user.Character, key) || s.room.NounLeftOffDeck(s.user.Character, key, figures) {
				continue
			}
			if !yield(nounCandidate(s.room, key)) {
				return
			}
		}
	case tkContainerContent:
		// A container's contents, each bound to the container (the caller's
		// Ref, seen clearly) and to itself (inContainer). Typed `look in`
		// skips an item with no spec (and clears it, look.go); a build only
		// skips, since it never changes the room. This lists what the
		// container holds and nothing more: the caller (containerContents)
		// checks that the container is unlocked and seen clearly.
		ct, ok := s.room.Containers[k.param]
		if !ok {
			return
		}
		for i := range ct.Items {
			if !ct.Items[i].IsValid() {
				continue
			}
			if !yield(candidate{ref: ct.Items[i].ShorthandId(), item: &ct.Items[i], param: k.param, check: holdsInContainer}) {
				return
			}
		}
	case tkLock:
		// Every lock the player can see: a visible container's, then a
		// known exit's, read once a build into s.locks.
		if s.locks == nil {
			s.locks = []lockTarget{}
			for i := range things {
				th := things[i]
				if th.Kind != actions.VisibleContainer || th.Sight > messaging.SightFull {
					continue
				}
				if c := s.room.Containers[th.Ref]; c.HasLock() {
					s.locks = append(s.locks, lockTarget{name: th.Ref, ref: th.Ref, lock: c.Lock, lockId: fmt.Sprintf(`%d-%s`, s.room.RoomId, th.Ref)})
				}
			}
			for _, ke := range rooms.KnownExitsAt(s.room, s.user.Character, s.seen().Sight).Exits {
				if ke.Exit.HasLock() {
					s.locks = append(s.locks, lockTarget{name: ke.Name, lock: ke.Exit.Lock, lockId: fmt.Sprintf(`%d-%s`, s.room.RoomId, ke.Name)})
				}
			}
		}
		for i, lt := range s.locks {
			if !yield(candidate{ref: lt.ref, name: messaging.CapitalizeStart(lt.name), key: lt.name, ariaName: lt.name, room: lt.ref != ``, need: messaging.SightFull, idx: i}) {
				return
			}
		}
	case tkCarried, tkDealable, tkIdentifiable, tkStorable, tkFood, tkPotion, tkHeld, tkWorn, tkTakeOut:
		// What the player holds, in the places the kind's commands look
		// (itemReach), of what they take (takesHeld). An item with no spec is
		// skipped: it has no name to show. The commands' own finders cannot
		// share this list (some interleave the places per filter), so the
		// tests run the real commands both ways:
		// TestItemReach_IsWhatEachCommandReaches and
		// TestRecover_EachButtonTakesWhatItNames.
		c := s.user.Character
		now, clock := util.GetRoundCount(), storageNow()
		for _, place := range itemReach[k.kind] {
			held := place.held(c)
			for i := range held {
				it := &held[i]
				if !it.IsValid() || !s.takesHeld(k.kind, it, now, clock) {
					continue
				}
				if !yield(candidate{ref: it.ShorthandId(), item: it, place: place.name, check: heldCheck(k.kind)}) {
					return
				}
			}
		}
	case tkThrowable:
		// What throw can throw, where throw looks: the backpack, then the
		// potion bandolier (actions.CarriedThrowables, the one statement of
		// the throwable test and its order).
		throwables := actions.CarriedThrowables(s.user.Character)
		for i := range throwables {
			if !yield(candidate{ref: throwables[i].ShorthandId(), item: &throwables[i], check: holdsAnywhere}) {
				return
			}
		}
	case tkWornSlot:
		// The worn items an enchant of target type param may take, in the
		// order typed craft numbers them (buildSlotCandidates, the list
		// resolveEnchantSlot reads): each ref is "<slot>#N" as typing names
		// it, its key the item's UUID, so a press after the items moved
		// never lands on another one (U20), and its press check wornHolds.
		// No Ref: a worn item is no room object (itemSeen would filter it).
		s.slotReads++
		spec := slotSpecName(k.param)
		cs := buildSlotCandidates(&s.user.Character.Equipment, k.param)
		for i := range cs {
			it := &cs[i].Item
			if !yield(candidate{ref: spec + `#` + strconv.Itoa(i+1), item: it, key: it.UUID.String(), param: k.param, idx: i, check: holdsWorn}) {
				return
			}
		}
	case tkStored:
		// Storage's slots in order, each named by its stored item's handle
		// (Storage.FindItem reads it): a slot keeps the item it was first
		// given while its count drops, so two presses on one slot take two,
		// and once it empties its button is stale (inStorage). A slot with
		// no handle (no UUID) is left to typing, and so is a later slot
		// sharing an earlier one's handle, which the handle never reaches.
		slots := s.user.ItemStorage.GetSlots()
		for i := range slots {
			it := &slots[i].Item
			if !it.IsValid() || it.UUID.IsNil() ||
				slices.ContainsFunc(slots[:i], func(o users.StorageSlot) bool { return o.Item.UUID == it.UUID }) {
				continue
			}
			id := it.UUID.String()
			if !yield(candidate{ref: items.ItemHandleSigil + id, item: it, key: id, place: placeStorage,
				count: slots[i].Count, idx: i, check: holdsStored}) {
				return
			}
		}
	}
}

// takesHeld reports whether the commands behind kind take it, a held item:
// storage add by storageTakes (a hot stolen bauble, refused, and a quest's
// copy, which would fade, #940, are left out), eat, drink and quaff by
// recoverTakes; the rest take anything. now is the round and clock storage's
// time (storageNow), read once a scan.
func (s *interactScan) takesHeld(kind targetKind, it *items.Item, now uint64, clock time.Time) bool {
	switch kind {
	case tkStorable:
		return storageTakes(*it, s.room.Zone, clock)
	case tkFood, tkPotion:
		return recoverTakes(s.user.Character, *it, kind, now)
	}
	return true
}

// heldCheck is the press check a kind's held items are bound by.
func heldCheck(kind targetKind) holdsCheck {
	switch kind {
	case tkDealable:
		return holdsDealable
	case tkIdentifiable:
		return holdsFinds
	case tkStorable:
		return holdsStorable
	case tkFood:
		return holdsFood
	case tkPotion:
		return holdsPotion
	case tkHeld, tkWorn, tkTakeOut:
		// Items binds each button to the finders of the places its action
		// reaches (heldIn and the commands' own checks, touch_held.go).
		return holdsNone
	}
	return holdsCarries
}

// foeClassOf is the i-th thing's place in tkFoe's list (foeClass), read
// once per build.
func (s *interactScan) foeClassOf(i int) foeClass {
	things := s.seen().Things
	if s.foeMemo == nil {
		s.foeMemo = make([]foeClass, len(things))
	}
	if c := s.foeMemo[i]; c != foeUnread {
		return c
	}
	s.foeReads++
	th := things[i]
	c := foeOut
	switch {
	case th.Shape():
		c = foeRest
	case th.Kind == actions.VisibleCreature:
		m := mobOf(th.Ref)
		switch {
		case m == nil || mobs.CheckPlayerHarm(m).Blocked():
		case actions.HostileTo(m, s.user):
			c = foeHostile
		default:
			c = foeRest
		}
	}
	s.foeMemo[i] = c
	return c
}

// targetLabel is how the deck names t (D19): its fixed name when it has one,
// VisibleLabels' name for a room object, an item's name as the player sees
// it (DisplayNameFor: the player's own items, on buttons sent to them
// alone). It is the only place a label is made, so a pass over the
// candidates (countOf, listed, a face) names nothing.
func (s *interactScan) targetLabel(t candidate) string {
	switch {
	case t.name != ``:
		return t.name
	case t.item != nil:
		s.names++
		return t.item.DisplayNameFor(s.user.UserId)
	case t.room:
		return s.label(t.ref)
	}
	return ``
}

// targetItem is t as an item of r: its label, an aria of aria and its name,
// its line, bound by ref and need when it is a room object and by holds
// whenever it has one (both, as container contents and Give's people are).
func (s *interactScan) targetItem(r *targetRule, t candidate, aria string) buttons.Item {
	label := s.targetLabel(t)
	name := label
	if t.ariaName != `` {
		name = t.ariaName
	}
	key := t.key
	switch {
	case key != ``:
	case t.thing != nil:
		key = s.cellKey(*t.thing)
	case t.noun:
		key = `noun:` + t.ref
	default:
		key = t.ref
	}
	it := buttons.Item{Key: key, Label: label, Aria: aria + ` ` + name, Holds: t.holds()}
	if r.line != nil {
		it.Line = r.line(t.ref)
		if t.self {
			it.Line = strings.TrimSpace(r.line(``))
		}
	}
	if t.room {
		it.Ref, it.Need = t.ref, t.need
	}
	return it
}

// selPickItems is one item per target of sel.
func (s *interactScan) selPickItems(sel selection, aria string) []buttons.Item {
	out := make([]buttons.Item, 0, len(sel.list))
	for _, t := range sel.list {
		out = append(out, s.targetItem(sel.rule, t, aria))
	}
	return out
}

// offersMore reports whether sel's list holds a choice the tap does not
// make: the long press then opens it.
func (sel selection) offersMore() bool {
	for _, t := range sel.list {
		switch {
		case sel.def != nil && t.ref == sel.def.ref:
		case sel.bare && (t.self || t.ref == sel.bareRef):
		default:
			return true
		}
	}
	return false
}

// selTapItem is a row acting on sel's default (a default first: fire names
// a combat target the list never holds), sending the bare line when the
// game aims, opening the list (Sub key) with neither; ok false when there
// is nothing to act on. With another choice listed it carries the long
// press (LongSub key).
func (s *interactScan) selTapItem(sel selection, key, label, aria string) (buttons.Item, bool) {
	switch {
	case sel.def != nil:
		it := s.targetItem(sel.rule, *sel.def, aria)
		it.Key, it.Label = key, label
		if sel.offersMore() {
			it.LongSub = key
		}
		return it, true
	case sel.bare:
		it := buttons.Item{Key: key, Label: label, Aria: aria}
		if sel.rule.line != nil { // a rule that can be bare has a line (TestTargets_BareRulesHaveALine)
			it.Line = strings.TrimSpace(sel.rule.line(``))
		}
		if sel.offersMore() {
			it.LongSub = key
		}
		return it, true
	case len(sel.list) == 0:
		return buttons.Item{}, false
	}
	return buttons.Item{Key: key, Label: label, Opens: true, Sub: key}, true
}

// selPickLevel is sel's list as a level (rest must be empty).
func (s *interactScan) selPickLevel(rest []string, sel selection, aria string) (buttons.LevelFace, bool) {
	if len(rest) != 0 || len(sel.list) == 0 {
		return buttons.LevelFace{}, false
	}
	return buttons.LevelFace{Items: s.selPickItems(sel, aria)}, true
}

// wornHolds is a slot item's press-time check: the idx-th worn item of
// targetType (buildSlotCandidates, typed craft's numbering) is still the
// item with id, so a ring swapped for another, or two rings trading places,
// after the pick opened leaves its item stale. An item with no UUID never
// presses: two such would share a key (shipped worn items always carry one).
func wornHolds(targetType string, idx int, id uuid.UUID) func(*buttons.Context) bool {
	return func(ctx *buttons.Context) bool {
		cs := buildSlotCandidates(&ctx.User.Character.Equipment, targetType)
		return !id.IsNil() && idx < len(cs) && cs[idx].Item.UUID == id
	}
}

// hasNoun is a noun item's press-time check: the player's room still has
// the noun, or the hidden noun and the player has found it
// (Room.HiddenNounKnownTo), so a press after a room change or a noun's
// removal is stale.
func hasNoun(key string) func(*buttons.Context) bool {
	return func(ctx *buttons.Context) bool {
		if _, ok := ctx.Room.Nouns[key]; ok {
			return true
		}
		return ctx.Room.HiddenNounKnownTo(ctx.User.Character, key)
	}
}

// nounCandidate is room's noun key as a Look candidate (3n).
func nounCandidate(room *rooms.Room, key string) candidate {
	// What a screen reader hears after "Look at" (owner 2026-12-08, "seems
	// good"): rooms.NounWithThe, the one "the" rule look's and search's lines
	// use (owner 2026-12-08, "yes"; Task 3b). "the loose stone", "a cache",
	// "Elgar's grave", "the market cross".
	return candidate{ref: key, name: messaging.CapitalizeStart(room.NounButtonText(key)), ariaName: rooms.NounWithThe(key), noun: true, check: holdsNoun}
}

// namedFigures is the name of each creature and player this player sees here
// in full, for Room.NounLeftOffDeck: a name typed exactly still wins (owner
// 2026-12-07), and the list already shows that figure (a wandering
// creature, or a player whose name is a noun). A shape is left out: it reads
// "a figure" (messaging.UnseenNoun), which would match a noun "figure".
func (s *interactScan) namedFigures() []string {
	var out []string
	for _, th := range s.seen().Things {
		if (th.Kind == actions.VisibleCreature || th.Kind == actions.VisiblePlayer) && th.Sight == messaging.SightFull {
			out = append(out, th.Name)
		}
	}
	return out
}

// bothHold is a press-time check requiring a and b: the other one unchanged
// when either is nil (Task 9's slot item binds its worn item and its
// recipe).
func bothHold(a, b func(*buttons.Context) bool) func(*buttons.Context) bool {
	switch {
	case a == nil:
		return b
	case b == nil:
		return a
	}
	return func(ctx *buttons.Context) bool { return a(ctx) && b(ctx) }
}

// label is how the deck names the thing ref names (D19).
func (s *interactScan) label(ref string) string {
	s.names++
	if s.labels == nil {
		s.labels = actions.VisibleLabels(s.user, s.room, s.seen())
	}
	if l, ok := s.labels[ref]; ok {
		return l
	}
	return ref
}

// cellKey is the key that keeps th's item in its cell across rebuilds
// (buttons' cell memo): its ref, so a named thing stays put as others come
// and go (guard 4), but for a figure made out only as a shape its label.
// Shapes are numbered players first (aimFigures' order), so a cell kept per
// ref would relabel when a player arrived and not when a creature did,
// telling which newcomer is a player; keyed by label, the cell holding
// "Figure #N" always holds it, whatever arrives. The item's Ref, Need and
// Line still bind the press to the figure typing "@N" or "#N" reaches
// (decision B40).
func (s *interactScan) cellKey(th actions.VisibleThing) string {
	if th.Shape() {
		return s.label(th.Ref)
	}
	return th.Ref
}

// mobOf is the mob a "#<id>" ref names, nil for anything else. It reads the
// ref with actions.FigureRef, the one parse of a figure's ref (review M8).
func mobOf(ref string) *mobs.Mob {
	id, player, ok := actions.FigureRef(ref)
	if !ok || player {
		return nil
	}
	return mobs.GetInstance(id)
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

// carries is the press-time check for a carried item (B31): the item ref
// names is still in the presser's backpack. Disenchant binds its item
// buttons to it, so a press after the item left the pack is refused as
// stale; a stack's button is bound by its pile instead (carriedPile.holds).
func carries(ref string) func(*buttons.Context) bool {
	return func(ctx *buttons.Context) bool {
		return poolHolds(ctx.User.Character.Items, ref)
	}
}

// carriesPile is the press-time check for a stack's button (B31): a copy of
// the pile with stack key key is still in the presser's backpack, found as
// the line will find it (FindInBackpack reads the pile ref,
// items.PileRef), so the match is the finder's own. Offer, Give and Plant
// bind their stack buttons to it (pilesOf ruleBackpack, carriedPile.holds).
func carriesPile(key string) func(*buttons.Context) bool {
	ref := items.PileRef(key)
	return func(ctx *buttons.Context) bool {
		_, ok := ctx.User.Character.FindInBackpack(ref)
		return ok
	}
}

// dealsPile is the press-time check for a Sell or Appraise button (B31): a
// copy of the pile with stack key key is still in the pack, the bandolier or
// the component bag, found as sell finds it (actions.FindToSell).
func dealsPile(key string) func(*buttons.Context) bool {
	ref := items.PileRef(key)
	return func(ctx *buttons.Context) bool {
		_, ok := actions.FindToSell(ctx.User.Character, ref)
		return ok
	}
}

// storesPile is the press-time check for a Put in button (B31): storage add
// still stores a copy of the pile with stack key key, found as the line will
// find it (storageFindAddable reads the pile ref in the pack, then the
// bag) and taken as tkStorable lists (storageTakes).
func storesPile(key string) func(*buttons.Context) bool {
	ref := items.PileRef(key)
	return func(ctx *buttons.Context) bool {
		itm, found, _ := storageFindAddable(ctx.User, ref, ctx.Room)
		return found && storageTakes(itm, ctx.Room.Zone, storageNow())
	}
}

// recoverTakes reports whether the command behind kind takes it, by the
// command's own rule: eat and drink actions.EatTakes, quaff
// actions.QuaffTakes.
func recoverTakes(c *characters.Character, it items.Item, kind targetKind, now uint64) bool {
	if kind == tkPotion {
		return actions.QuaffTakes(c, it)
	}
	return actions.EatTakes(it, now)
}

// eatsPile is an Eat or drink button's press check (B31): eat still finds
// a copy of the pile with stack key key and takes it, as the line will
// (actions.FindFood reads the pile ref in the pack, then the bandolier).
func eatsPile(key string) func(*buttons.Context) bool {
	ref := items.PileRef(key)
	return func(ctx *buttons.Context) bool {
		c := ctx.User.Character
		it, _, ok := actions.FindFood(c, ref)
		return ok && recoverTakes(c, it, tkFood, util.GetRoundCount())
	}
}

// quaffsPile is a Quaff button's press check (B31): quaff still finds a
// copy of the pile with stack key key and takes it, as the line will
// (actions.FindPotion reads the pile ref in the bandolier, then the pack).
func quaffsPile(key string) func(*buttons.Context) bool {
	ref := items.PileRef(key)
	return func(ctx *buttons.Context) bool {
		c := ctx.User.Character
		it, _, ok := actions.FindPotion(c, ref)
		return ok && recoverTakes(c, it, tkPotion, 0)
	}
}

// inStorage is the press-time check for a Take out button (B31): storage
// still holds a slot whose stored item has the handle ref, found as the line
// will find it (Storage.FindItem).
func inStorage(ref string) func(*buttons.Context) bool {
	return func(ctx *buttons.Context) bool {
		_, ok := ctx.User.ItemStorage.FindItem(ref)
		return ok
	}
}

// poolHolds reports whether an item in pool has the short id ref: the one
// scan behind every press-time item check (carries, carriedAnywhere,
// inContainer).
func poolHolds(pool []items.Item, ref string) bool {
	for i := range pool {
		if pool[i].ShorthandId() == ref {
			return true
		}
	}
	return false
}

// carriedAnywhere is the press-time check (B31) for an item quaff or throw
// finds in either pool the player carries one in: the backpack or the potion
// bandolier (drink.go:221-233, throw.go findThrowItem). carries checks the
// backpack only, where give, plant and offer look.
func carriedAnywhere(ref string) func(*buttons.Context) bool {
	return func(ctx *buttons.Context) bool {
		c := ctx.User.Character
		return poolHolds(c.Items, ref) || poolHolds(c.PotionItems, ref)
	}
}

// findsItem is an identify item's press-time check: the item is still one
// Character.FindItemOrBagRef finds by its ref, as identify will look it up
// (a component-bag item included, owner ruling 2026-12-05).
func findsItem(ref string) func(*buttons.Context) bool {
	return func(ctx *buttons.Context) bool {
		_, _, ok := ctx.User.Character.FindItemOrBagRef(ref)
		return ok
	}
}

// heldIn is an Items action's press check (B31, plan 3b-2c) for an action
// whose command looks in places (its reach, itemReach): one place's own
// finder (itemPlace.find, the one the command reads there) still finds ref,
// a worn item's handle or a pile ref. A copy in a place the action does not
// reach does not keep it lit.
func heldIn(places []itemPlace, ref string) func(*buttons.Context) bool {
	return func(ctx *buttons.Context) bool {
		for _, p := range places {
			if _, ok := p.find(ctx.User.Character, ref); ok {
				return true
			}
		}
		return false
	}
}

// salvagesPile is Items' Salvage press check: salvage's own finder
// (findSalvageItem) still finds ref in a place salvage takes from
// (salvageableSourceFor).
func salvagesPile(ref string) func(*buttons.Context) bool {
	return func(ctx *buttons.Context) bool {
		itm, source, ok := findSalvageItem(ctx.User.Character, ref)
		return ok && salvageableSourceFor(source, itm)
	}
}

// throwsPile is Items' Throw press check: throw's own finder
// (findThrowItem: the backpack, then the bandolier) still finds a throwable
// copy of ref.
func throwsPile(ref string) func(*buttons.Context) bool {
	return func(ctx *buttons.Context) bool {
		it, _, ok := findThrowItem(ctx.User.Character, ref)
		return ok && it.GetSpec().IsThrowable()
	}
}

// heldPile is one button of Items' list (plan 3b-2c): a worn item, one
// button each, or a stack of carried items, the copies in every carried
// place together (pilesOf; owner 2026-12-21, "One button"). in is the
// places holding its copies, in itemReach's order; ids its carried copies'
// UUIDs (nil for worn items, so carried UUID fallback never crosses into
// worn gear).
type heldPile struct {
	carriedPile
	in  []itemPlace
	ids []string
}

// worn reports whether h is a worn item.
func (h heldPile) worn() bool { return h.first.place == placeWorn }

// sitsIn reports whether a copy of h is in one of places.
func (h heldPile) sitsIn(places []itemPlace) bool {
	return slices.ContainsFunc(h.in, func(p itemPlace) bool {
		return slices.ContainsFunc(places, func(q itemPlace) bool { return q.name == p.name })
	})
}

// ref is what the pile's lines name: a worn item's handle (remove and look
// read it, FindOnBody and FindItem), else the pile ref (carriedPile.ref).
func (h heldPile) ref() string {
	if h.worn() {
		return items.ItemHandleSigil + h.carriedPile.key
	}
	return h.carriedPile.ref()
}

// step is the path step of h's actions level: a worn item's UUID, else the
// stack key and its first copy's UUID, so the level still finds the copy a
// press acted on once its stack key changed (a use spent, heldAt).
func (h heldPile) step() string {
	if h.worn() {
		return h.carriedPile.key
	}
	return h.carriedPile.key + `,` + h.ids[0]
}

// heldAt is the pile step names in piles: the one with its key, else the
// carried pile now holding the copy it named (a two-use potion quaffed once
// has a new stack key, and the level stays on it). The UUID fallback skips
// worn piles so wearing/wielding the last carried copy returns false and
// steps back to the Items list instead of morphing into Remove/Look at.
func heldAt(piles []heldPile, step string) (heldPile, bool) {
	key, id, _ := strings.Cut(step, `,`)
	if i := slices.IndexFunc(piles, func(h heldPile) bool { return h.carriedPile.key == key }); i >= 0 {
		return piles[i], true
	}
	if id == `` {
		return heldPile{}, false
	}
	i := slices.IndexFunc(piles, func(h heldPile) bool { return !h.worn() && slices.Contains(h.ids, id) })
	if i < 0 {
		return heldPile{}, false
	}
	return piles[i], true
}

// heldPiles is Items' list: the worn items, one each (spec 3b decisions:
// worn twins never stack; the level numbers them), then the carried stacks
// as pilesOf stacks ruleHeld, each where its first copies are, in
// itemReach[tkHeld]'s order. A worn item with no UUID is left out (no
// handle names it). Only Items' level calls it, never a face (guard 9).
func heldPiles(s *interactScan) []heldPile {
	var out []heldPile
	for _, c := range s.selectFor(ruleWorn).list {
		if c.item.UUID.IsNil() {
			continue
		}
		id := c.item.UUID.String()
		out = append(out, heldPile{carriedPile: carriedPile{st: items.Stack{Item: *c.item, Count: 1, Members: []int{0}},
			key: id, first: c}, in: []itemPlace{onBody}})
	}
	cands := s.selectFor(ruleHeld).list
	for _, p := range pilesOf(s, ruleHeld) {
		h := heldPile{carriedPile: p}
		for _, m := range p.st.Members {
			h.ids = append(h.ids, cands[m].item.UUID.String())
		}
		for _, place := range itemReach[tkHeld] {
			if slices.ContainsFunc(p.st.Members, func(m int) bool { return cands[m].place == place.name }) {
				h.in = append(h.in, place)
			}
		}
		out = append(out, h)
	}
	return out
}

// throwsHeld reports whether throw reaches a copy of h: one of its copies is
// one of actions.CarriedThrowables, the one statement of what throw can
// throw and where it looks (Items' Throw, plan 3b-2c).
func (s *interactScan) throwsHeld(h heldPile) bool {
	return slices.ContainsFunc(actions.CarriedThrowables(s.user.Character), func(t items.Item) bool {
		return slices.Contains(h.ids, t.UUID.String())
	})
}

// inContainer is the press-time check for a container's content (B31): the
// container is still here, unlocked, and still holds the item ref names.
func inContainer(name, ref string) func(*buttons.Context) bool {
	return func(ctx *buttons.Context) bool {
		c, ok := ctx.Room.Containers[name]
		if !ok || c.Lock.IsLocked() {
			return false
		}
		return poolHolds(c.Items, ref)
	}
}

// holdsAnItem reports whether c holds anything identify could read, with no
// list built for the pools a player most often holds in (the face asks it
// each round while identify is the last cast).
func holdsAnItem(c *characters.Character) bool {
	for _, pool := range [][]items.Item{c.Items, c.PotionItems, c.ComponentItems} {
		for i := range pool {
			if pool[i].IsValid() {
				return true
			}
		}
	}
	worn := false
	c.Equipment.WalkItems(func(it *items.Item) { worn = worn || it.IsValid() })
	return worn
}

// holdsHeldItem reports whether Items has anything to list for c: any valid
// carried item or any valid worn item with a UUID (matching eachCandidate and
// heldPiles), with zero allocations (guard 9: called by heldProvider.Face and
// Line on every top build).
func holdsHeldItem(c *characters.Character) bool {
	if c == nil {
		return false
	}
	for _, pool := range [][]items.Item{c.Items, c.PotionItems, c.ComponentItems} {
		for i := range pool {
			if pool[i].IsValid() {
				return true
			}
		}
	}
	worn := false
	c.Equipment.WalkItems(func(it *items.Item) { worn = worn || (it.IsValid() && !it.UUID.IsNil()) })
	return worn
}

// hasEquippableInBackpack reports whether c's backpack holds at least one valid
// item that equip accepts (ItemSpec.IsEquippable), with zero allocations.
func hasEquippableInBackpack(c *characters.Character) bool {
	if c == nil {
		return false
	}
	for i := range c.Items {
		if c.Items[i].IsValid() && c.Items[i].GetSpec().IsEquippable() {
			return true
		}
	}
	return false
}

// holdsBackpackEquippable is the press-time check for Items > Equip all (B31):
// true while out of combat and at least one backpack item is equippable.
func holdsBackpackEquippable(ctx *buttons.Context) bool {
	return ctx != nil && ctx.User != nil && ctx.User.Character != nil &&
		!ctx.User.Character.IsInCombat() && hasEquippableInBackpack(ctx.User.Character)
}

// raisableHere counts, in place, the corpses sp would raise that the player
// makes out (spellRule's raise list holds the same ones: VisibleHere lists
// a corpse that is Listed, numbered, at any sight but none), and reports
// whether the one ref names is among them. It reads the room's corpses
// directly, with SelectRaiseCorpse on each alone as FindRaiseCorpse does
// for a ref, so the face asks it each round without the room scan
// (guard 9).
func (s *castScan) raisableHere(sp *spells.SpellData, ref string) (n int, named bool) {
	room := s.ctx.Room
	if len(room.Corpses) == 0 || s.ctx.Sight() == messaging.SightNone {
		return 0, false
	}
	var serial uint64
	if rest, ok := strings.CutPrefix(ref, rooms.CorpseRefPrefix); ok {
		serial, _ = strconv.ParseUint(rest, 10, 64)
	}
	for i := range room.Corpses {
		c := &room.Corpses[i]
		if !c.Listed() || c.Serial == 0 {
			continue
		}
		if idx, _, _ := actions.SelectRaiseCorpse(room.Corpses[i:i+1], ``, 1, sp.SummonMinCorpsePool); idx < 0 {
			continue
		}
		n++
		named = named || (serial != 0 && c.Serial == serial)
	}
	return n, named
}

// lockTarget is one lock the player can see: a visible container's or a
// known exit's.
type lockTarget struct {
	name   string // what unlock, lock, picklock and defuse read
	ref    string // the container's name, bound at press; "" for an exit
	lock   gamelock.Lock
	lockId string // the key's id, "<roomId>-<name>", as unlock builds it
}

// holdsKey is unlock's and lock's own key test (keyFor, review I7): a key
// on the key ring, or one in the backpack.
func holdsKey(user *users.UserRecord, t lockTarget) bool {
	onRing, _, inBackpack := keyFor(user.Character, t.lockId, t.lock)
	return onRing || inBackpack
}
