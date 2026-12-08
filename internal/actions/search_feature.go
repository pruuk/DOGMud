package actions

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/GoMudEngine/GoMud/internal/baubles"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// Targeted search: `search bookshelf` (owner ruling, 2026-10-26, #375 phase
// 3a; it overturns the 2026-09-26/27 ruling that a targeted search was the
// whole room search plus a feature roll).
//
// `search <feature>` searches ONLY that feature: the hidden nouns tucked
// into it (HiddenNoun.On names it) roll at SearchFeatureHiddenDifficulty,
// plus the feature's own bauble roll. It finds no secret exits, containers,
// stashes or hiders elsewhere in the room. A search_at quest trigger on
// the feature fires with no roll (usercommands/skill.search.go).
//
// Plain `search` works through the whole room: every tier, with hidden
// nouns (and quest search spots) at the worse SearchRoomHiddenDifficulty,
// and a find there is announced by a thorough line naming where it was
// tucked. A hidden noun with no On is reachable only this way.
//
// Both searches claim the shared special-move cooldown.
//
// A feature is a room noun (what `look <noun>` describes), a hidden noun
// the player has already discovered, or a container they can see. Words
// that name no feature are a plain search, as `search <anything>` always
// was.
//
// Only BAUBLES are limited per feature: each feature offers one bauble roll
// per BaubleFeatureWindowMinutes (60, real time), by anyone (or per player
// with BaubleWindowPerPlayer), apart from the room's two, and the search
// claims it whatever it turns up. When it is spent the search quietly takes
// the room's roll instead, exactly as a plain search would. Searching
// itself is never refused.
//
// A find is said to be on the feature ("on the bookshelf") when it is left
// lying in the room: see deliver in search_bauble.go.
//
// Anti-oracle: an undiscovered hidden noun or container never matches, so
// naming one is a plain search, exactly like a word that means nothing.

// FeatureKind is what sort of thing a targeted search named.
type FeatureKind string

const (
	FeatureNoun       FeatureKind = `noun`
	FeatureHiddenNoun FeatureKind = `hidden noun` // discovered by this player
	FeatureContainer  FeatureKind = `container`
)

// SearchFeature is one searchable thing in a room.
type SearchFeature struct {
	Name        string // the room's own key for it (canonical, not an alias)
	Kind        FeatureKind
	Description string // authored text; empty for a container
}

// Spot is where a find from this feature lies when it is left in the room,
// as shown after its name: "on the bookshelf", or "beside the chest" for a
// container (the find lies in the room, not inside the container). A noun is
// named by rooms.NounWithThe, the one "the" rule: "the old well" reads "on
// the old well", "Elgar's grave" reads "on Elgar's grave", "cooper's yard"
// reads "on the cooper's yard" (3n).
func (f SearchFeature) Spot() string {
	if f.Name == `` {
		return ``
	}
	if f.Kind == FeatureContainer {
		return `beside the ` + f.Name
	}
	return `on ` + f.Named()
}

// Named is the feature as a line names it after a verb: a noun or hidden
// noun by rooms.NounWithThe (owner 2026-12-08, "yes"), a container as "the "
// and its name.
func (f SearchFeature) Named() string {
	if f.Kind == FeatureContainer {
		return `the ` + f.Name
	}
	return rooms.NounWithThe(f.Name)
}

// NamedLit is Named with the name in the noun tag (rooms.NounWithTheLit).
func (f SearchFeature) NamedLit() string {
	if f.Kind == FeatureContainer {
		return `the <ansi fg="noun">` + f.Name + `</ansi>`
	}
	return rooms.NounWithTheLit(f.Name)
}

// WindowName is the feature's roll-window key: its canonical name, lower
// case, whatever kind it is, so a noun and a container that share a name
// share one window rather than offering two.
func (f SearchFeature) WindowName() string {
	return strings.ToLower(strings.TrimSpace(f.Name))
}

// searchLeadWords are dropped from the front of what the player typed, so
// `search under the table` and `search in the barrel` name the table and
// the barrel.
var searchLeadWords = map[string]bool{
	`the`: true, `a`: true, `an`: true,
	`in`: true, `inside`: true, `into`: true, `on`: true, `onto`: true,
	`under`: true, `underneath`: true, `beneath`: true, `below`: true,
	`behind`: true, `around`: true, `through`: true, `among`: true,
	`at`: true, `by`: true, `near`: true, `beside`: true, `over`: true,
}

// normalizeFeatureName lower-cases and trims what the player typed and drops
// leading prepositions and articles. It can return "".
func normalizeFeatureName(s string) string {
	words := strings.Fields(strings.ToLower(s))
	for len(words) > 0 && searchLeadWords[words[0]] {
		words = words[1:]
	}
	return strings.Join(words, ` `)
}

// FindSearchFeature resolves what a player typed after `search` to a
// feature of the room they can search. Room nouns and the hidden nouns this
// character has discovered come first, through look's own resolver
// (rooms.Room.FindLookNoun: a noun named in full, then a word of a room
// noun, aliases and plurals included, then a found hidden noun by part),
// then containers they can see. A hidden noun or container they have not
// discovered NEVER matches.
func FindSearchFeature(char *characters.Character, room *rooms.Room, typed string) (SearchFeature, bool) {
	name := normalizeFeatureName(typed)
	if name == `` || room == nil {
		return SearchFeature{}, false
	}

	if key, desc, hidden := room.FindLookNoun(char, name); key != `` {
		kind := FeatureNoun
		if hidden {
			kind = FeatureHiddenNoun
		}
		return SearchFeature{Name: key, Kind: kind, Description: desc}, true
	}

	if len(room.Containers) > 0 {
		visible := make([]string, 0, len(room.Containers))
		for key := range room.Containers {
			if !room.ContainerVisibleTo(char, key) {
				continue
			}
			visible = append(visible, key)
		}
		sort.Strings(visible)
		if key := bestMatch(name, visible); key != `` {
			return SearchFeature{Name: key, Kind: FeatureContainer}, true
		}
	}

	return SearchFeature{}, false
}

// bestMatch is util.FindMatchIn's exact match, else its close match.
func bestMatch(name string, candidates []string) string {
	if len(candidates) == 0 {
		return ``
	}
	exact, closeMatch := util.FindMatchIn(name, candidates...)
	if exact != `` {
		return exact
	}
	return closeMatch
}

// searchFeatureForBauble is a feature search's bauble roll. used is false
// when the feature's roll is spent this window (the caller takes the
// room's roll instead); a room that offers no baubles still counts as used,
// so it takes no roll at all. On a find the request names the feature and
// carries its authored description.
func searchFeatureForBauble(actor Actor, room *rooms.Room, feature SearchFeature) (found bool, used bool) {
	now := time.Now()
	if ok, _, _ := baubles.FeatureSearchable(room.RoomId, actor.GetUserId(), feature.WindowName(), now); !ok {
		return false, false
	}
	baubles.ClaimFeatureSearch(room.RoomId, actor.GetUserId(), feature.WindowName(), now)
	if !baubleRoomAllowed(room) {
		return false, true
	}
	household := householdFind(room)
	tier, found := searchBaubleRoll(baubles.FindOpts{
		Place:       BaublePlace(room),
		UserId:      actor.GetUserId(),
		SkillFactor: BaubleSkillFactor(actor.GetCharacter()),
		// sight ramp (plan 5b): the searcher needs to see what glints.
		SightPenalty: 1 - messaging.SightMult(actor.GetCharacter(), room),
		Feature:      feature.WindowName(),
		Household:    household,
	})
	if !found {
		return false, true
	}
	actor.SendText(messaging.CategorySystem,
		fmt.Sprintf(`Something glints about %s. You set about working it loose...`, feature.NamedLit()))
	startBaubleFind(actor.GetUserId(), room, tier, baubles.SourceSearch, feature, household)
	return true, true
}

// RoomSearchFeatures lists every feature of the room a targeted search could
// ever name, hidden ones included, sorted by name, for the admin `bauble
// window` view. Noun aliases (a noun whose text is ":other") are left out:
// they resolve to, and share the window of, the noun they point at.
func RoomSearchFeatures(room *rooms.Room) []SearchFeature {
	if room == nil {
		return nil
	}
	seen := map[string]bool{}
	out := []SearchFeature{}
	add := func(f SearchFeature) {
		if seen[f.WindowName()] {
			return
		}
		seen[f.WindowName()] = true
		out = append(out, f)
	}
	for noun, desc := range room.Nouns {
		if strings.HasPrefix(desc, `:`) {
			continue
		}
		add(SearchFeature{Name: noun, Kind: FeatureNoun, Description: desc})
	}
	for key, hn := range room.HiddenNouns {
		add(SearchFeature{Name: key, Kind: FeatureHiddenNoun, Description: hn.Description})
	}
	for key := range room.Containers {
		add(SearchFeature{Name: key, Kind: FeatureContainer})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
