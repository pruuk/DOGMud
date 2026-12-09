package rooms

import (
	"sort"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/keywords"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// NounReadingOrder is the room's noun keys, alias entries left out, in the
// order the noun finder places them in the room description (a span is
// keyed by the noun it names, an alias's included), then those it does not
// place, alphabetically by the text their buttons show (NounButtonText).
// Look's long press lists them so (3n). It is computed on each call: only a
// build of Interact's level reads it, never the per-round build.
func (r *Room) NounReadingOrder() []string {
	order := []string{}
	placed := map[string]bool{}
	for _, s := range r.TextNounSpans(r.Description) { // the spans the room text lights
		if !placed[s.Key] {
			placed[s.Key] = true
			order = append(order, s.Key)
		}
	}
	rest := []string{}
	for k, v := range r.Nouns {
		if !placed[k] && !strings.HasPrefix(v, `:`) {
			rest = append(rest, k)
		}
	}
	sort.Slice(rest, func(a, b int) bool {
		ta, tb := strings.ToLower(r.NounButtonText(rest[a])), strings.ToLower(r.NounButtonText(rest[b]))
		if ta != tb {
			return ta < tb
		}
		return rest[a] < rest[b]
	})
	return append(order, rest...)
}

// NounButtonText is the deck's text for noun key, as written: its
// noun_labels entry, else the key without a leading "the", "a", "an" or
// "some" (items.NameWithoutArticle). A label that trims to nothing is no
// label, so no button is blank (the label guard fails it too). The deck
// capitalises its first letter and shortens it to the cell
// (buttons.ShortLabel); internal/guards/noun_label_guard_test.go holds that
// every shipped room's text fits on its own breaks.
func (r *Room) NounButtonText(key string) string {
	if l, ok := r.NounLabels[key]; ok && strings.TrimSpace(l) != `` {
		return l
	}
	return items.NameWithoutArticle(key)
}

// TrimLookFiller drops the filler words that lead what a look names: a
// preposition ("at", "in", "inside") and then "the", case ignored. "look in
// strongbox" must name the strongbox, not the three words "in strongbox",
// which the noun matcher would otherwise settle for one word of and so read
// the room noun out from under a container of the same name (#761). The one
// look trim: the player look, the mob look, the look_at quest event
// (TryCommand) and the deck's line check (NounShadowed) all call it, so "look
// in x" and "look x" reach and fire the same things. It keeps "a "/"an ",
// which look never drops.
func TrimLookFiller(rest string) string {
	for _, prep := range []string{`at `, `inside `, `in `} {
		if strings.HasPrefix(strings.ToLower(rest), prep) && len(rest) > len(prep) {
			rest = rest[len(prep):]
			break
		}
	}
	if strings.HasPrefix(strings.ToLower(rest), `the `) && len(rest) > len(`the `) {
		rest = rest[len(`the `):]
	}
	return rest
}

// LookObjectKind is which of a room's own things `look <phrase>` reaches
// between the creatures and the room's nouns.
type LookObjectKind int

const (
	LookNoObject      LookObjectKind = iota // none: look goes on to items and nouns
	LookSealedCrateAt                       // the room's sealed crate (MatchesSealedCrate)
	LookContainerAt                         // a container char can see (FindVisibleContainerByName)
	LookExitAt                              // an exit char knows (FindKnownExitByName), by name or direction alias
)

// LookObject is what LookObjectBeforeNouns found.
type LookObject struct {
	Kind       LookObjectKind
	Name       string // the container's or exit's name
	ExitRoomId int    // LookExitAt
	LookAt     string // phrase, or the direction it aliased to when the exit was found that way
}

// LookObjectBeforeNouns is the one statement of look's steps between the
// creatures and the room's nouns: the sealed crate, then a container char
// can see, then an exit char knows, by name and then by its direction alias
// (keywords.TryDirectionAlias). ResolveLook (and so the player and mob
// looks), NounShadowed and the 3n world test all call it, so the deck leaves
// out exactly the nouns look would not reach (3n). A nil char sees no hidden
// container and knows no secret exit. The exit lookups call
// keywords.TryDirectionAlias, which needs the keyword table loaded.
func (r *Room) LookObjectBeforeNouns(char *characters.Character, phrase string) LookObject {
	if r.MatchesSealedCrate(strings.ToLower(phrase)) {
		return LookObject{Kind: LookSealedCrateAt, LookAt: phrase}
	}
	if name := r.FindVisibleContainerByName(char, phrase); name != `` {
		return LookObject{Kind: LookContainerAt, Name: name, LookAt: phrase}
	}
	alias := keywords.TryDirectionAlias(phrase)
	if name, id := r.FindKnownExitByName(char, phrase); name != `` {
		// FindKnownExitByName tries the direction alias itself, so "n"
		// reaches "north" here; LookAt names the direction it aliased to.
		lookAt := phrase
		if alias != phrase && alias == name {
			lookAt = alias
		}
		return LookObject{Kind: LookExitAt, Name: name, ExitRoomId: id, LookAt: lookAt}
	}
	if alias != phrase {
		if name, id := r.FindKnownExitByName(char, alias); name != `` {
			return LookObject{Kind: LookExitAt, Name: name, ExitRoomId: id, LookAt: alias}
		}
	}
	return LookObject{LookAt: phrase}
}

// NounShadowed reports whether `look <key>` reaches one of the room's own
// things (LookObjectBeforeNouns) before the noun, for char, on the string
// the deck's line hands the chain (TrimLookFiller(key)). A hidden container
// or a secret exit the player has not found never shadows a noun, so a
// missing button never hints at one. A nil char knows no secret exit and
// has found no hidden container (room data alone: the world test and the
// label guard; a sealed crate is runtime state, so room data has none).
// The key is also tried without its article (items.NameWithoutArticle, the
// finder's strip), so "a lockbox" beside the container "lockbox" is
// shadowed as "lockbox" is (spec section 2).
func (r *Room) NounShadowed(char *characters.Character, key string) bool {
	return r.LookObjectOfKey(char, key).Kind != LookNoObject
}

// LookObjectOfKey is the room's own thing `look` reaches before the noun
// key, as NounShadowed reads it: LookObjectBeforeNouns on
// TrimLookFiller(key), then on the key without its article. The Task 12
// report names it (the container or exit that takes the noun's name).
func (r *Room) LookObjectOfKey(char *characters.Character, key string) LookObject {
	phrase := TrimLookFiller(key)
	obj := r.LookObjectBeforeNouns(char, phrase)
	if obj.Kind != LookNoObject {
		return obj
	}
	if bare := items.NameWithoutArticle(phrase); bare != phrase {
		return r.LookObjectBeforeNouns(char, bare)
	}
	return obj
}

// NounLeftOffDeck reports whether Look's long press leaves the noun key out
// for char: it is shadowed (NounShadowed), or one of figures, the creatures
// and players named here, is named exactly key (NamedExactly: owner
// 2026-12-07, a name typed exactly still wins, and the list already shows
// that figure). The one rule: the deck, the world test, the label guard and
// the Task 12 report all call it, the deck with the figures it sees by name,
// the data-only checks with SpawnedMobNames (owner 2026-12-07, "Leave the
// noun out").
func (r *Room) NounLeftOffDeck(char *characters.Character, key string, figures []string) bool {
	if r.NounShadowed(char, key) {
		return true
	}
	for _, f := range figures {
		if NamedExactly(f, key) {
			return true
		}
	}
	return false
}

// NounStandsForCreature reports whether the noun key stands for the creature
// named creature: its NameForm is the creature's whole name or its last
// word, in either number (util.NounsDifferOnlyByNumber). The owner's creature
// rule (2026-12-07, "keep the rule, remove the dupes"): the world test fails
// such a noun in a room that spawns the creature, and the Task 12 report
// lists it.
func NounStandsForCreature(key, creature string) bool {
	form, whole := NameForm(key), NameForm(creature)
	words := strings.Fields(whole)
	if len(words) == 0 {
		return false
	}
	last := words[len(words)-1]
	return form == whole || form == last || util.NounsDifferOnlyByNumber(form, whole) || util.NounsDifferOnlyByNumber(form, last)
}

// SpawnedMobNames is the name of each creature the room's spawninfo places,
// in spawninfo order: the entry's Name override when set, else its spec's
// name (mobs.GetMobSpec); an entry whose spec is not loaded, or that spawns
// no creature, is skipped. The data-only checks pass it to NounLeftOffDeck
// and the creature rule.
func (r *Room) SpawnedMobNames() []string {
	var names []string
	for _, si := range r.SpawnInfo {
		if si.MobId <= 0 {
			continue
		}
		spec := mobs.GetMobSpec(mobs.MobId(si.MobId))
		if spec == nil {
			continue
		}
		if si.Name != `` {
			names = append(names, si.Name)
			continue
		}
		names = append(names, spec.Character.Name)
	}
	return names
}
