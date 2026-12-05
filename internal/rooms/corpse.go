package rooms

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/gametime"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// RemainsWord is the word the corpse lines show a corpse by ("Some remains
// lie where they fell.", hooks.announceCorpse). FindCorpseIndex takes it as
// the word "corpse", so the word a player reads is a word that reaches the
// corpse (2026-10-17 pre-deploy playtest).
const RemainsWord = `remains`

// CorpseRefPrefix starts a corpse's id form, "corpse!<serial>" (touch arc
// spec 3, D16 and D17): the line a touch button sends names one corpse by its
// serial, never by a name that sight hides or a slice index that shifts when
// another corpse is removed.
const CorpseRefPrefix = `corpse!`

// corpseSerials numbers corpses for the id form. Corpses are never saved
// (Room.Corpses is yaml "-"), so a counter for the life of the process is
// enough: a serial never repeats while a corpse holding it can exist.
var corpseSerials atomic.Uint64

// ShorthandId is the corpse's id form, "corpse!<serial>", as an item's is
// "!<ItemId>:<uuid>". An unnumbered corpse (Serial 0) has none.
// ShorthandId, DisplayName, ObservedName and Listed take a pointer, as
// NameAt does: a Corpse holds a whole Character (about 10 KB), and
// VisibleHere asks each corpse for three of them on every deck build (guard 9).
func (c *Corpse) ShorthandId() string {
	if c.Serial == 0 {
		return ``
	}
	return CorpseRefPrefix + strconv.FormatUint(c.Serial, 10)
}

// parseCorpseRef reads the id form. isRef is true for any text that starts
// with CorpseRefPrefix, so a bad or zero serial names no corpse instead of
// falling through to a name match.
func parseCorpseRef(searchName string) (serial uint64, isRef bool) {
	s := strings.ToLower(strings.TrimSpace(searchName))
	if !strings.HasPrefix(s, CorpseRefPrefix) {
		return 0, false
	}
	n, err := strconv.ParseUint(s[len(CorpseRefPrefix):], 10, 64)
	if err != nil {
		return 0, true
	}
	return n, true
}

// corpseSearchName rewrites each whole word RemainsWord in searchName to
// "corpse", keeping a count (`2.remains`, `remains#2`, `all.remains`). Any
// other name comes back unchanged.
func corpseSearchName(searchName string) string {
	name, n := util.GetMatchNumber(searchName)
	words := strings.Fields(name)
	changed := false
	for i, w := range words {
		if w == RemainsWord {
			words[i] = `corpse`
			changed = true
		}
	}
	if !changed {
		return searchName
	}
	if n < 0 {
		return `all.` + strings.Join(words, ` `)
	}
	return fmt.Sprintf(`%d.%s`, n, strings.Join(words, ` `))
}

type Corpse struct {
	UserId       int
	MobId        int
	Character    characters.Character
	RoundCreated uint64
	Prunable     bool // Whether it can be removed
	WasCharmed   bool // True if the mob was a charmed companion when it died

	// Stage 3.4: optional overrides for special-mob corpses (wagons,
	// statues, etc.). Stamped from the dying mob's YAML overrides at
	// corpse creation time.
	CorpseName        string
	CorpseDescription string

	// Corpse-loot redesign (2026-07-07): mob loot lives here, not on the floor.
	Loot            Container // items + gold looted from the dead mob
	OwnerUserIds    []int     // who may loot before RoundOwnedUntil (empty = anyone)
	LootMode        string    // "ffa" | "roundrobin" | "leaderhold" ("" = solo/ffa)
	RoundOwnedUntil uint64    // round at which ownership opens to free-for-all

	// RRAssignee gates individual loot items by loot mode. Keyed by the item's
	// stable per-instance UID (items.Item.UUID.String()) -> the userId that item
	// is reserved for. Empty/nil for ffa (any owner may take any item). For
	// round-robin the items are dealt across members; for leader-hold every item
	// maps to the leader. Layered on top of ownership (LootAllowed) via
	// CanTakeItem.
	RRAssignee map[string]int

	// AssessedBy lists the players who have already assessed these remains
	// (#617). Assess trains Manifestation, so a corpse that could be read
	// again every cooldown was a progression farm. Same shape as
	// OwnerUserIds: a short per-corpse list of user ids.
	AssessedBy []int

	// Serial numbers this corpse for the touch buttons' id form (D16):
	// AddCorpse sets it from corpseSerials, so it never repeats while the
	// server runs and a corpse removed by slice index never shifts another's.
	// Never saved, as Room.Corpses is not. 0 means unnumbered (a corpse a
	// test built without AddCorpse), which no id form names.
	Serial uint64
}

// WasAssessedBy reports whether userId has already assessed this corpse.
func (c *Corpse) WasAssessedBy(userId int) bool {
	return slices.Contains(c.AssessedBy, userId)
}

// MarkAssessedBy records that userId has assessed this corpse.
func (c *Corpse) MarkAssessedBy(userId int) {
	if !c.WasAssessedBy(userId) {
		c.AssessedBy = append(c.AssessedBy, userId)
	}
}

// CanTakeItem reports whether userId may take this item now, layering loot-mode
// assignment on top of ownership. Ownership must already be checked by the
// caller (LootAllowed); this only adds the mode gate.
func (c *Corpse) CanTakeItem(itemUID string, userId int, now uint64) bool {
	if now >= c.RoundOwnedUntil || len(c.RRAssignee) == 0 {
		return true
	}
	owner, ok := c.RRAssignee[itemUID]
	return !ok || owner == userId
}

// LootAllowed reports whether userId may loot this corpse at round `now`.
// Free-for-all once now >= RoundOwnedUntil, or when there is no owner set
// (mob/environment kill). Otherwise only listed owners may loot.
func (c *Corpse) LootAllowed(userId int, now uint64) bool {
	if now >= c.RoundOwnedUntil || len(c.OwnerUserIds) == 0 {
		return true
	}
	return slices.Contains(c.OwnerUserIds, userId)
}

// HasLoot reports whether the corpse still holds any items or gold.
func (c *Corpse) HasLoot() bool {
	return len(c.Loot.Items) > 0 || c.Loot.Gold > 0
}

// DisplayName returns the rendered corpse name. If CorpseName is set
// (Stage 3.4 special mobs), returns it directly. Otherwise returns
// the standard "<Name> corpse" form, the name's own article dropped (#572):
// every line puts "the" or a count before a corpse, and "the A Culvert Slime
// corpse" doubled the article.
func (c *Corpse) DisplayName() string {
	if c.CorpseName != "" {
		return c.CorpseName
	}
	return corpseStem(c.Character.Name)
}

// corpseStem is "<name> corpse" with the name's own leading article dropped,
// the one spelling the corpse listing, DisplayName and FindCorpseIndex share.
func corpseStem(name string) string {
	return items.NameWithoutArticle(name) + ` corpse`
}

// ObservedName is the corpse's name for a line that a name hider rewrites per
// reader (SendTextVisualHidingNames, SendTrio) with Character.Name among the
// hidden names. A corpse without a CorpseName reads "corpse of <name>", so the
// hidden form reads "corpse of a figure" and not "a figure corpse". The name's
// own article reads lowercase there ("corpse of a Culvert Slime", #572); the
// name hiders match that spelling too (messaging.longestFirst).
func (c *Corpse) ObservedName() string {
	if c.CorpseName != "" {
		return c.CorpseName
	}
	return `corpse of ` + items.MidSentenceName(c.Character.Name)
}

// Listed reports whether look's ground listing (and anything built on it,
// such as actions.VisibleHere) shows this corpse at all: it is not prunable
// and it is a mob's or a player's.
func (c *Corpse) Listed() bool {
	return !c.Prunable && (c.MobId > 0 || c.UserId > 0)
}

// NameAt is what a reader at sight d calls this corpse in a line written for
// that reader alone (their own look, loot or get line). Clear sight reads
// DisplayName. Below it every corpse, mob or player, special or not, reads
// the ground listing's hidden form: "corpse of a figure" at shapes (#428).
// A pointer receiver: a Corpse holds a whole Character, and VisibleHere asks
// for each corpse on every deck build (guard 9).
func (c *Corpse) NameAt(d messaging.SightDecision) string {
	if d == messaging.SightFull {
		return c.DisplayName()
	}
	return messaging.HideNames(`corpse of `+c.Character.Name, []string{c.Character.Name}, d)
}

func (c *Corpse) Update(roundNow uint64, decayRate string) {

	if c.Prunable {
		return
	}

	if decayRate == `` {
		decayRate = `1 week`
	}

	gd := gametime.GetDate(c.RoundCreated)
	decayRound := gd.AddPeriod(decayRate)

	// Has enough time passed to do the respawn?
	if roundNow >= decayRound {
		c.Prunable = true
	}

}
