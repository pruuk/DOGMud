package usercommands

import (
	"slices"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/stretchr/testify/require"
)

// #1030: salvage takes a carried item by handle and by pile ref, as it does
// by name, and still refuses a worn one.
func TestSalvage_ByHandleAndByPile(t *testing.T) {
	user, _, hold := reachScene(t)
	const scrapId = 90032
	items.RegisterTestItemSpec(&items.ItemSpec{ItemId: scrapId, Name: "Cracked Flask", NameSimple: "flask", Type: items.Object,
		SalvageReturns: []items.SalvageReturn{{ItemTag: "glass", Quantity: 1}}})
	for _, p := range reachPlaces {
		for _, form := range []string{"name", "handle", "pile"} {
			it := items.New(scrapId)
			hold(p.place.name, it)
			_, pile := pileOf(user, it)
			ref := map[string]string{"name": "flask", "handle": items.ItemHandleSigil + it.UUID.String(), "pile": pile}[form]
			told := strings.Join(runLine(t, user, "salvage "+ref), "\n")
			carried := p.place.name == placePack || p.place.name == placeBandolier
			require.Equal(t, carried, strings.Contains(told, "You begin carefully disassembling"), "%s by %s: %q", p.place.name, form, told)
			require.Equal(t, carried, !user.Character.IsFree(), "%s by %s: the work started", p.place.name, form)
			if p.place.name == placeWorn {
				require.Contains(t, told, "You need to remove that", "by %s", form)
			}
		}
	}
}

// look says where the item is in the same words however it was named. By
// handle it used to read "You look at the Trail Ration backpack:".
func TestLook_SaysWhereByHandleAsByName(t *testing.T) {
	user, _, hold := reachScene(t)
	for place, want := range map[string]string{
		placePack: "Trail Ration in your backpack:", placeBandolier: "Trail Ration in your bandolier:",
		placeWorn: "Trail Ration worn - light:", placeBag: "Trail Ration in your component bag:",
	} {
		it := items.New(testRationId)
		hold(place, it)
		_, pile := pileOf(user, it)
		refs := []string{items.ItemHandleSigil + it.UUID.String(), pile}
		if place != placeBag { // a name does not reach the bag
			refs = append(refs, "trail ration")
		}
		for _, ref := range refs {
			told := aimTagPattern.ReplaceAllString(strings.Join(runLine(t, user, "look "+ref), "\n"), "")
			require.Contains(t, told, want, "look %s", ref)
		}
	}
}

// A handle to a quest's copy salvages that copy, which crumbles at once as it
// does by name (owner ruling 2026-11-22); a pile ref to the bought copies
// never touches it.
func TestSalvage_AHandlePicksItsOwnCopy(t *testing.T) {
	user, _, hold := reachScene(t)
	const scrapId = 90032
	items.RegisterTestItemSpec(&items.ItemSpec{ItemId: scrapId, Name: "Cracked Flask", NameSimple: "flask", Type: items.Object,
		SalvageReturns: []items.SalvageReturn{{ItemTag: "glass", Quantity: 1}}})
	quest, bought := items.New(scrapId), items.New(scrapId)
	quest.QuestGiven = true
	hold(placePack, quest, bought)
	_, pile := pileOf(user, bought)
	runLine(t, user, "salvage "+pile)
	data, ok := user.Character.Activity.SalvagingData()
	require.True(t, ok, "the work started")
	require.Equal(t, bought.UUID.String(), data.ItemUuid, "on the bought copy")

	hold(placePack, bought, quest)
	runLine(t, user, "salvage "+items.ItemHandleSigil+quest.UUID.String())
	require.Equal(t, []items.Item{bought}, user.Character.Items, "the quest copy alone is gone")
}

// Take out by handle or by pile ref moves one copy, and no other, from the
// bandolier or the bag to the pack.
func TestGet_TakesByHandleAndByPile(t *testing.T) {
	user, _, hold := reachScene(t)
	c := user.Character
	ids := func(its []items.Item) (out []string) {
		for _, it := range its {
			out = append(out, it.UUID.String())
		}
		return out
	}
	for _, p := range reachPlaces {
		from := map[string]string{placeBandolier: "bandolier", placeBag: "bag"}[p.place.name]
		if from == "" {
			continue
		}
		one, two, quest := items.New(testTonicId), items.New(testTonicId), items.New(testTonicId)
		quest.QuestGiven = true
		_, pile := pileOf(user, one)
		for ref, took := range map[string]items.Item{pile: one, items.ItemHandleSigil + two.UUID.String(): two,
			items.ItemHandleSigil + quest.UUID.String(): quest} {
			hold(p.place.name, one, two, quest)
			line := "get " + ref + " from " + from
			left := slices.DeleteFunc(ids(p.place.held(c)), func(id string) bool { return id == took.UUID.String() })
			runLine(t, user, line)
			require.Equal(t, []string{took.UUID.String()}, ids(c.Items), "%s took its copy", line)
			require.Equal(t, left, ids(p.place.held(c)), "%s left the others", line)
		}
		hold(p.place.name, quest)
		told := strings.Join(runLine(t, user, "get "+pile+" from "+from), "\n")
		require.Contains(t, told, "You aren't carrying", "no copy of that pile is left")
		require.Len(t, p.place.held(c), 1, "and the quest's copy is never taken instead")
	}
}
