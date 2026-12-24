package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/combatphase"
	"github.com/GoMudEngine/GoMud/internal/state/position"
	"github.com/stretchr/testify/require"
)

func actionLabels(acts []PanelItemAction) []string {
	out := make([]string, len(acts))
	for i, a := range acts {
		out[i] = a.Label
	}
	return out
}

func findAction(acts []PanelItemAction, label string) (PanelItemAction, bool) {
	for _, a := range acts {
		if a.Label == label {
			return a, true
		}
	}
	return PanelItemAction{}, false
}

func assertMonotonicCategories(t *testing.T, acts []PanelItemAction) {
	t.Helper()
	for i := 1; i < len(acts); i++ {
		require.GreaterOrEqual(t, int(acts[i].Category), int(acts[i-1].Category),
			"actions must be grouped monotonically by category (got %v before %v)", acts[i-1], acts[i])
	}
}

func enterCombatForTest(t *testing.T, c interface {
	IsInCombat() bool
}, cp **combatphase.Machine) {
	t.Helper()
	if *cp == nil {
		*cp = combatphase.NewMachine()
	}
	require.NoError(t, (*cp).TransitionToEngaging(combatphase.EngagingData{}, state.TransitionReason{}))
	require.True(t, c.IsInCombat())
}

func TestParsePanelCollection(t *testing.T) {
	for _, valid := range []string{`worn`, `backpack`, `bandolier`, `components`} {
		col, ok := ParsePanelCollection(valid)
		require.True(t, ok, "expected valid collection %q", valid)
		require.Equal(t, PanelCollection(valid), col)
	}
	for _, bad := range []string{``, `pack`, `WORN`, `floor`, `storage`} {
		_, ok := ParsePanelCollection(bad)
		require.False(t, ok, "expected invalid collection %q", bad)
	}
}

func TestPanelItemActions_ContainerScopingAndCategoryOrder(t *testing.T) {
	u, room, put := heldScene(t)
	bracer := items.New(heldBracerId)
	potion := items.New(heldDraughtId)
	scrap := items.New(heldScrapId)
	letter := items.New(heldLetterId)
	whet := items.New(heldWhetId)
	put([]items.Item{bracer}, []items.Item{potion}, []items.Item{scrap}, []items.Item{letter, whet})

	// Worn bracer: Look (default), Remove, Drop (atomic op); NO Sell/Equip/Take out/Stash/Store.
	name, acts := PanelItemActions(u, room, PanelCollectionWorn, bracer.UUID.String())
	require.NotEmpty(t, name)
	require.NotEmpty(t, acts)
	assertMonotonicCategories(t, acts)
	require.Equal(t, `Look`, acts[0].Label)
	require.True(t, acts[0].Default)
	require.Equal(t, `look @`+bracer.UUID.String(), acts[0].Command)
	rm, ok := findAction(acts, `Remove`)
	require.True(t, ok)
	require.Equal(t, `remove @`+bracer.UUID.String(), rm.Command)
	dw, ok := findAction(acts, `Drop`)
	require.True(t, ok)
	require.Equal(t, `drop_worn`, dw.Op)
	require.Empty(t, dw.Command)
	for _, forbidden := range []string{`Sell`, `Wear`, `Wield`, `Take out`, `Stash`, `Store`} {
		_, found := findAction(acts, forbidden)
		require.False(t, found, "worn item must not offer %s", forbidden)
	}

	// Backpack readable + usable: Look, Read/Use, Stash, Drop (command, not op).
	_, lActs := PanelItemActions(u, room, PanelCollectionBackpack, letter.UUID.String())
	assertMonotonicCategories(t, lActs)
	_, hasRead := findAction(lActs, `Read`)
	require.True(t, hasRead)
	dr, hasDrop := findAction(lActs, `Drop`)
	require.True(t, hasDrop)
	require.Equal(t, `drop @`+letter.UUID.String(), dr.Command)
	require.Empty(t, dr.Op)

	_, wActs := PanelItemActions(u, room, PanelCollectionBackpack, whet.UUID.String())
	assertMonotonicCategories(t, wActs)
	_, hasUse := findAction(wActs, `Use`)
	require.True(t, hasUse)

	// Bandolier potion: Look, Quaff, Take out (from bandolier); NO Drop, NO Stash, NO Equip.
	_, bActs := PanelItemActions(u, room, PanelCollectionBandolier, potion.UUID.String())
	assertMonotonicCategories(t, bActs)
	_, hasQuaff := findAction(bActs, `Quaff`)
	require.True(t, hasQuaff)
	to, hasTakeOut := findAction(bActs, `Take out`)
	require.True(t, hasTakeOut)
	require.Equal(t, `get @`+potion.UUID.String()+` from bandolier`, to.Command)
	for _, forbidden := range []string{`Drop`, `Stash`, `Wear`, `Wield`} {
		_, found := findAction(bActs, forbidden)
		require.False(t, found, "bandolier item must not offer %s", forbidden)
	}

	// Components scrap: Look, Take out (from bag), Salvage; NO Drop/Stash.
	_, cActs := PanelItemActions(u, room, PanelCollectionComponents, scrap.UUID.String())
	assertMonotonicCategories(t, cActs)
	cTo, hasCTo := findAction(cActs, `Take out`)
	require.True(t, hasCTo)
	require.Equal(t, `get @`+scrap.UUID.String()+` from bag`, cTo.Command)
	_, hasCDrop := findAction(cActs, `Drop`)
	require.False(t, hasCDrop, "component bag item must not offer Drop")

	// Cross-container handle lookup must fail cleanly (bracer is worn, not in backpack).
	nMiss, aMiss := PanelItemActions(u, room, PanelCollectionBackpack, bracer.UUID.String())
	require.Empty(t, nMiss)
	require.Nil(t, aMiss)
}

func TestPanelItemActions_IdentifyStorageAsleepCombatAndQuestGates(t *testing.T) {
	u, room, put := heldScene(t)
	bracer := items.New(heldBracerId)
	potion := items.New(heldDraughtId)
	scrap := items.New(heldScrapId)
	flask := items.New(heldFlaskId)
	put([]items.Item{bracer}, []items.Item{potion}, []items.Item{scrap}, []items.Item{flask})

	// Identify hidden when player does not know identify.
	_, actsNoSpell := PanelItemActions(u, room, PanelCollectionBackpack, flask.UUID.String())
	_, hasId := findAction(actsNoSpell, `Identify`)
	require.False(t, hasId)

	// Identify shown across all 4 collections once player learns identify.
	u.Character.LearnSpell(`identify`)
	for _, tc := range []struct {
		col PanelCollection
		h   string
	}{
		{PanelCollectionWorn, bracer.UUID.String()},
		{PanelCollectionBackpack, flask.UUID.String()},
		{PanelCollectionBandolier, potion.UUID.String()},
		{PanelCollectionComponents, scrap.UUID.String()},
	} {
		_, acts := PanelItemActions(u, room, tc.col, tc.h)
		idAct, ok := findAction(acts, `Identify`)
		require.True(t, ok, "Identify should show on %s", tc.col)
		require.Equal(t, PanelActionInspect, idAct.Category)
		require.Equal(t, `cast identify @`+tc.h, idAct.Command)
	}

	// Storage room: Store appears on backpack & components when awake, hidden when asleep.
	room.IsStorage = true
	_, stActs := PanelItemActions(u, room, PanelCollectionBackpack, flask.UUID.String())
	stAct, hasStore := findAction(stActs, `Store`)
	require.True(t, hasStore)
	require.Equal(t, PanelActionRoom, stAct.Category)
	require.Equal(t, `storage add @`+flask.UUID.String(), stAct.Command)

	// Quest gear: hides Drop, Stash, Salvage, Store; keeps Look.
	qItem := items.New(heldScrapId)
	qItem.QuestGiven = true
	put(nil, nil, nil, []items.Item{qItem})
	_, qActs := PanelItemActions(u, room, PanelCollectionBackpack, qItem.UUID.String())
	_, qLook := findAction(qActs, `Look`)
	require.True(t, qLook)
	for _, hidden := range []string{`Drop`, `Stash`, `Salvage`, `Store`, `Sell`} {
		_, found := findAction(qActs, hidden)
		require.False(t, found, "quest gear must hide %s (got %v)", hidden, actionLabels(qActs))
	}

	// Asleep hides Identify, Throw, Store, and worn Drop.
	put([]items.Item{bracer}, nil, nil, []items.Item{flask})
	putAsleep(t, u)
	_, asleepPack := PanelItemActions(u, room, PanelCollectionBackpack, flask.UUID.String())
	for _, hidden := range []string{`Identify`, `Throw`, `Store`, `Sell`} {
		_, found := findAction(asleepPack, hidden)
		require.False(t, found, "asleep must hide %s", hidden)
	}
	_, asleepWorn := PanelItemActions(u, room, PanelCollectionWorn, bracer.UUID.String())
	_, asleepDrop := findAction(asleepWorn, `Drop`)
	require.False(t, asleepDrop, "asleep must hide worn Drop")
	u.Character.Position = position.NewMachine()

	// Combat hides Identify, Remove, worn Drop.
	enterCombatForTest(t, u.Character, &u.Character.CombatPhase)
	_, combatWorn := PanelItemActions(u, room, PanelCollectionWorn, bracer.UUID.String())
	for _, hidden := range []string{`Identify`, `Remove`, `Drop`} {
		_, found := findAction(combatWorn, hidden)
		require.False(t, found, "combat must hide %s", hidden)
	}
	u.Character.CombatPhase.ForceIdle(state.TransitionReason{})

	// Nil guards never panic.
	nNil, aNil := PanelItemActions(nil, room, PanelCollectionBackpack, flask.UUID.String())
	require.Empty(t, nNil)
	require.Nil(t, aNil)
	nNilRoom, aNilRoom := PanelItemActions(u, nil, PanelCollectionBackpack, flask.UUID.String())
	require.Empty(t, nNilRoom)
	require.Nil(t, aNilRoom)
}

func TestPanelItemActions_MerchantSellAndAppraise(t *testing.T) {
	u, room := listSightRoom(t, `city`)
	registerHeldItems()
	cup := items.New(84001)
	qCup := items.New(84001)
	qCup.QuestGiven = true
	bracer := items.New(heldBracerId)
	u.Character.StoreItem(cup)
	u.Character.StoreItem(qCup)
	_, ok, why := u.Character.Wear(bracer)
	require.True(t, ok, why)

	// Worn item at merchant: Appraise allowed, Sell NOT offered.
	_, wornActs := PanelItemActions(u, room, PanelCollectionWorn, bracer.UUID.String())
	assertMonotonicCategories(t, wornActs)
	_, wornAppraise := findAction(wornActs, `Appraise`)
	_, wornSell := findAction(wornActs, `Sell`)
	require.True(t, wornAppraise)
	require.False(t, wornSell)

	// Backpack item at merchant: both Appraise and Sell offered.
	_, packActs := PanelItemActions(u, room, PanelCollectionBackpack, cup.UUID.String())
	assertMonotonicCategories(t, packActs)
	_, packAppraise := findAction(packActs, `Appraise`)
	sellAct, packSell := findAction(packActs, `Sell`)
	require.True(t, packAppraise)
	require.True(t, packSell)
	require.Equal(t, PanelActionRoom, sellAct.Category)
	require.Equal(t, `sell @`+cup.UUID.String(), sellAct.Command)

	// Quest gear at merchant: BOTH Appraise and Sell hidden (appraise.go refuses quest gear, CAR A-007).
	_, qActs := PanelItemActions(u, room, PanelCollectionBackpack, qCup.UUID.String())
	_, qAppraise := findAction(qActs, `Appraise`)
	_, qSell := findAction(qActs, `Sell`)
	require.False(t, qAppraise, "Appraise must be hidden on quest-given items")
	require.False(t, qSell)

	// Dim/dark room at merchant: Appraise and Sell both hidden (ShopSightRefusal, CAR A-008).
	du, dRoom := listSightRoom(t, `cave`)
	dCup := items.New(84001)
	du.Character.StoreItem(dCup)
	_, darkActs := PanelItemActions(du, dRoom, PanelCollectionBackpack, dCup.UUID.String())
	_, darkAppraise := findAction(darkActs, `Appraise`)
	_, darkSell := findAction(darkActs, `Sell`)
	require.False(t, darkAppraise, "Appraise must be hidden in dark room")
	require.False(t, darkSell, "Sell must be hidden in dark room")
}

func TestPanelItemActions_HoodedLanternAndDropWornItem(t *testing.T) {
	// Hooded lantern in light slot offers Hood (and Unhood once hooded).
	hu, hRoom := hoodFixture(t)
	_, ok, why := hu.Character.Wear(items.New(hoodTestLanternItem))
	require.True(t, ok, why)
	lanternHandle := hu.Character.Equipment.Light.UUID.String()
	_, hActs := PanelItemActions(hu, hRoom, PanelCollectionWorn, lanternHandle)
	hoodAct, hasHood := findAction(hActs, `Hood`)
	require.True(t, hasHood)
	require.Equal(t, `hood`, hoodAct.Command)
	require.Equal(t, PanelActionUse, hoodAct.Category)

	// Atomic DropWornItem tests.
	u, room, put := heldScene(t)
	bracer := items.New(heldBracerId)
	put([]items.Item{bracer}, nil, nil, nil)
	room.Items = nil

	DropWornItem(u, room, bracer.UUID.String())
	require.Empty(t, u.Character.GetAllWornItems())
	require.Empty(t, u.Character.Items)
	require.Len(t, room.Items, 1)
	require.Equal(t, bracer.UUID, room.Items[0].UUID)

	// Quest gear refusal: item stays worn (NEVER stranded in backpack), floor stays empty.
	qBracer := items.New(heldBracerId)
	qBracer.QuestGiven = true
	put([]items.Item{qBracer}, nil, nil, nil)
	room.Items = nil
	DropWornItem(u, room, qBracer.UUID.String())
	require.Len(t, u.Character.GetAllWornItems(), 1)
	require.Empty(t, u.Character.Items)
	require.Empty(t, room.Items)

	// Combat refusal: item stays worn, floor stays empty.
	bracer2 := items.New(heldBracerId)
	put([]items.Item{bracer2}, nil, nil, nil)
	room.Items = nil
	enterCombatForTest(t, u.Character, &u.Character.CombatPhase)
	DropWornItem(u, room, bracer2.UUID.String())
	require.Len(t, u.Character.GetAllWornItems(), 1)
	require.Empty(t, u.Character.Items)
	require.Empty(t, room.Items)
	u.Character.CombatPhase.ForceIdle(state.TransitionReason{})

	// Asleep refusal: item stays worn, floor stays empty.
	putAsleep(t, u)
	DropWornItem(u, room, bracer2.UUID.String())
	require.Len(t, u.Character.GetAllWornItems(), 1)
	require.Empty(t, u.Character.Items)
	require.Empty(t, room.Items)
}
