package usercommands

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/gametime"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// File: look_floor_stack_test.go
//
// The room look's "On the Ground" line groups by the one stacking rule
// (items.Stacks), as inventory and the web panel do, with inventory's marks
// (owner 2026-12-10). It used to group by ItemId, enchantment and bauble
// alone, so a quest copy merged into a plain one and copies with different
// uses left showed as one "(x2)".

const (
	floorStackBellId  = 999955
	floorStackFlaskId = 999956
	floorStackStoneId = 999957
)

func TestLookFloorListGroupsByTheOneStackingRule(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	cfg := configs.GetConfig()
	cfg.Timing.RoundsPerDay = 20
	configs.SetConfigForTest(t, cfg)
	gametime.ClearDateCacheForTest()
	t.Cleanup(gametime.ClearDateCacheForTest)
	util.SetRoundCountForTest(uint64(3430))
	t.Cleanup(util.ResetRoundCountForTest)
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		floorStackBellId: {ItemId: floorStackBellId, Name: "Brass Bell", NameSimple: "bell", Type: items.Object,
			Weight: 0.1, Value: 1},
		floorStackFlaskId: {ItemId: floorStackFlaskId, Name: "Tin Flask", NameSimple: "flask", Type: items.Object,
			Subtype: items.Usable, Uses: 3, Weight: 0.1, Value: 1},
		floorStackStoneId: {ItemId: floorStackStoneId, Name: "Smooth Stone", NameSimple: "stone", Type: items.Object,
			Weight: 0.1, Value: 1},
	}))
	useDogmudTemplates(t)
	user, room := getTestUserAndRoom(t)

	plainBell := items.New(floorStackBellId)
	questBell := items.New(floorStackBellId)
	questBell.QuestGiven = true
	fullFlask := items.New(floorStackFlaskId)
	usedFlask := items.New(floorStackFlaskId)
	usedFlask.Uses = 1
	stoneA, stoneB := items.New(floorStackStoneId), items.New(floorStackStoneId)

	origItems := room.Items
	room.Items = nil
	t.Cleanup(func() { room.Items = origItems })
	for _, it := range []items.Item{plainBell, questBell, fullFlask, usedFlask, stoneA, stoneB} {
		room.AddItem(it, false)
	}
	require.Len(t, room.Items, 6, "precondition: all six copies on the floor")
	events.DrainQueuedMessagesForTest(user.UserId)

	handled, err := Look(``, user, room, 0)
	require.True(t, handled)
	require.NoError(t, err)

	ground := ""
	for _, line := range craftPlainLines(user.UserId) {
		if strings.Contains(line, "On the Ground") {
			ground = line
		}
	}
	require.NotEmpty(t, ground, "precondition: the look shows an On the Ground line")
	t.Logf("ground line: %q", ground)

	assert.Equal(t, 2, strings.Count(ground, "Brass Bell"), "the plain and the quest bell are two lines: %q", ground)
	assert.Equal(t, 1, strings.Count(ground, "Brass Bell ("+items.QuestGearListTag+")"),
		"one bell carries the quest mark: %q", ground)
	assert.NotContains(t, ground, "Brass Bell (x2)", "the bells must not merge: %q", ground)
	assert.Equal(t, 2, strings.Count(ground, "Tin Flask"), "flasks with different uses left are two lines: %q", ground)
	assert.NotContains(t, ground, "Tin Flask (x2)", "the flasks must not merge: %q", ground)
	assert.Equal(t, 1, strings.Count(ground, "Smooth Stone"), "exact twins are one line: %q", ground)
	assert.Contains(t, ground, "Smooth Stone (x2)", "exact twins show their count: %q", ground)
}

const floorStackBrewId = 999958

// A potion on the floor that has turned shows the turned mark, as the same
// potion in a pack does (spec section 3): the floor list passes the viewer's
// spoiled test to items.Stacks.
func TestLookFloorListShowsTurnedMark(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	util.SetRoundCountForTest(uint64(50000))
	t.Cleanup(util.ResetRoundCountForTest)
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		floorStackBrewId: {ItemId: floorStackBrewId, Name: "Murky Brew", NameSimple: "brew", Type: items.Potion,
			Subtype: items.Drinkable, ConditionIds: []int{54}, Weight: 0.1, Value: 1,
			Aging: items.AgingThresholds{FermentRounds: 100, PeakRounds: 500, DecayRounds: 1500, SpoilRounds: 2500}},
	}))
	useDogmudTemplates(t)
	user, room := getTestUserAndRoom(t)
	user.Character.SetSkill("alchemy", 6)

	brew := items.New(floorStackBrewId)
	brew.CraftedRound = 1
	require.True(t, user.Character.ShowsSpoiled(brew, util.GetRoundCount()), "precondition: the brew has turned")

	origItems := room.Items
	room.Items = nil
	t.Cleanup(func() { room.Items = origItems })
	room.AddItem(brew, false)
	events.DrainQueuedMessagesForTest(user.UserId)

	handled, err := Look(``, user, room, 0)
	require.True(t, handled)
	require.NoError(t, err)

	ground := ""
	for _, line := range craftPlainLines(user.UserId) {
		if strings.Contains(line, "On the Ground") {
			ground = line
		}
	}
	require.NotEmpty(t, ground, "precondition: the look shows an On the Ground line")
	assert.Contains(t, ground, "Murky Brew ("+items.SpoiledListTag+")", "the turned brew carries its mark: %q", ground)
}
