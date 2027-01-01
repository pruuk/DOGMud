package questworld

import (
	"slices"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/dialogue"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/quests"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/stretchr/testify/require"
)

// holds is a progress check that holds exactly the given tokens.
func holds(toks ...string) func(string) bool {
	return func(tok string) bool {
		return slices.Contains(toks, tok)
	}
}

// A topic of quest 70 gated on 63-start hands out item 900. For quest 63 it
// is a source from 63-start on, not one only 63's later steps open; for 70
// it is 70's own; for any other quest it is outside.
func TestTopicOwners_GateOnAnotherQuestsStepOpensFromThatStep(t *testing.T) {
	tp := dialogue.Topic{Key: "spare", Quest: 70,
		Gates: dialogue.Gates{QuestRequired: []string{"63-start"}}, Effects: dialogue.Effects{GivesItem: 900}}
	ss := []itemSource{{where: "mob 1 topic spare", owners: topicOwners(tp)}}

	require.False(t, available(ss, 63, holds()), "before 63-start the topic is closed")
	require.True(t, available(ss, 63, holds("63-start")), "from 63-start the topic is open")
	require.False(t, available(ss, 70, holds("63-start")), "the topic is quest 70's own")
	require.True(t, available(ss, 5, holds()), "for another quest it is outside")
}

// Quest 20's vellahandoff shape: a topic gated on 20-brindle hands out the
// journal and grants 20-vella_journal in the same choice. Taking it moves
// the quest, so the item is not available at a step before vella_journal
// even though the gate is held there.
func TestTopicOwners_TopicThatGrantsAStepGatesItsItemOnThatStep(t *testing.T) {
	tp := dialogue.Topic{Key: "vellahandoff", Kind: dialogue.KindInfo,
		Gates:   dialogue.Gates{QuestRequired: []string{"20-brindle"}},
		Effects: dialogue.Effects{GrantsQuest: "20-vella_journal", GivesItem: 40061}}
	ss := []itemSource{{where: "mob 355 topic vellahandoff", owners: topicOwners(tp)}}

	require.False(t, available(ss, 20, holds("20-start", "20-brindle", "20-kingfisher")),
		"taking the topic grants vella_journal, so it is no source before that step")
	require.True(t, available(ss, 20, holds("20-start", "20-brindle", "20-kingfisher", "20-vella_journal")))
	require.True(t, available(ss, 5, holds()))
}

// Quest 20's ullahandoff after #375 phase 3b: the topic hands out an item
// and carries no grantsQuest; a topic_heard trigger on (mob 347,
// ullahandoff) grants 20-vella_journal instead. Hearing the topic still
// moves the quest, so its item waits for that step as a grantsQuest would.
func TestTopicOwners_TopicHeardGrantGatesItsItemOnThatStep(t *testing.T) {
	qs := []quests.Quest{{QuestId: 20, Triggers: []quests.TriggerDef{{
		Event: "topic_heard", Mob: 347, Topic: "ullahandoff",
		Conditions: quests.Conditions{Has: []string{"20-kingfisher_found"}},
		Actions:    []quests.ActionDef{{Grant: "20-vella_journal"}},
	}}}}
	heard := topicHeardGrants(qs)
	tp := dialogue.Topic{Key: "ullahandoff", Kind: dialogue.KindInfo,
		Gates:   dialogue.Gates{QuestRequired: []string{"20-kingfisher_found"}},
		Effects: dialogue.Effects{GivesItem: 40061}}
	ss := []itemSource{{where: "mob 347 topic ullahandoff", owners: topicOwners(tp, heard[mobTopic{347, "ullahandoff"}]...)}}

	require.False(t, available(ss, 20, holds("20-start", "20-kingfisher_found")),
		"hearing the topic grants vella_journal, so it is no source before that step")
	require.True(t, available(ss, 20, holds("20-start", "20-kingfisher_found", "20-vella_journal")))
	require.True(t, available(ss, 5, holds()))
	require.Empty(t, heard[mobTopic{347, "other"}], "another topic of the mob grants nothing")
}

// A replacement topic of quest 20 gated on its own step 20-journal is open
// from that step; an ungated topic of quest 20 is 20's own at every step.
func TestTopicOwners_OwnQuestGateOpensFromThatStep(t *testing.T) {
	lost := dialogue.Topic{Key: "lost", Quest: 20, Gates: dialogue.Gates{QuestRequired: []string{"20-journal"}}}
	plain := dialogue.Topic{Key: "plain", Quest: 20}
	gated := []itemSource{{where: "lost", owners: topicOwners(lost)}}
	own := []itemSource{{where: "plain", owners: topicOwners(plain)}}

	require.False(t, available(gated, 20, holds("20-start")))
	require.True(t, available(gated, 20, holds("20-start", "20-journal")))
	require.False(t, available(own, 20, holds("20-start", "20-journal")))
	require.True(t, available(own, 21, holds()))
}

func TestSources_ZoneGatheringConfigsAndLegacyFallback(t *testing.T) {
	const (
		oreId      = 98101
		nightId    = 98102
		stormId    = 98103
		dropOnlyId = 98104
		excludedId = 98105
	)
	cleanupItems := items.SeedItemsForTest(map[int]*items.ItemSpec{
		oreId:      {ItemId: oreId, Name: "Test Ore", ComponentTag: "test-ore", MaterialTier: 1, MaterialCategories: []string{"raw_ore"}},
		nightId:    {ItemId: nightId, Name: "Night Herb", ComponentTag: "night-herb", MaterialTier: 2, MaterialCategories: []string{"raw_herb"}, GatherCondition: "night"},
		stormId:    {ItemId: stormId, Name: "Storm Reagent", ComponentTag: "storm-reagent", MaterialTier: 2, MaterialCategories: []string{"raw_reagent"}, GatherCondition: "storm"},
		dropOnlyId: {ItemId: dropOnlyId, Name: "Boss Drop", ComponentTag: "boss-drop", MaterialTier: 1, MaterialCategories: []string{"raw_ore"}, DropOnly: true},
		excludedId: {ItemId: excludedId, Name: "Excluded Ore", ComponentTag: "excluded-ore", MaterialTier: 1, MaterialCategories: []string{"raw_ore"}},
	})
	defer cleanupItems()

	const (
		enabledZone      = "Test Gather Zone"
		disabledZone     = "Stillwater Marsh"
		unconfiguredZone = "Test Unconfigured Forest"
	)
	testRooms := map[int]*rooms.Room{
		99001: {RoomId: 99001, Zone: disabledZone, Biome: "swamp"},
		99002: {RoomId: 99002, Zone: unconfiguredZone, Biome: "forest"},
	}
	cleanupRooms := rooms.SeedRoomsForTest(testRooms, map[string]*rooms.ZoneConfig{
		enabledZone: {
			Name: enabledZone,
			Gathering: &rooms.ZoneGatheringConfig{
				Enabled:    true,
				MaxTier:    3,
				Categories: []string{"raw_ore", "raw_herb", "raw_reagent"},
				Leans:      map[string]float64{"excluded-ore": 0},
			},
		},
		disabledZone: {
			Name: disabledZone,
			Gathering: &rooms.ZoneGatheringConfig{
				Enabled: false,
			},
		},
	})
	defer cleanupRooms()

	origAllRoomIds, origLoadTemplate := allRoomIdsFn, loadRoomTemplateFn
	allRoomIdsFn = func() []int { return []int{99001, 99002} }
	loadRoomTemplateFn = func(id int) *rooms.Room { return testRooms[id] }
	defer func() {
		allRoomIdsFn = origAllRoomIds
		loadRoomTemplateFn = origLoadTemplate
	}()

	src := Sources()
	require.Contains(t, src.ItemSources(oreId), "forage "+enabledZone)
	require.Contains(t, src.ItemSources(nightId), "forage "+enabledZone)
	require.Contains(t, src.ItemSources(stormId), "forage "+enabledZone)
	require.NotContains(t, src.ItemSources(dropOnlyId), "forage "+enabledZone)
	require.NotContains(t, src.ItemSources(excludedId), "forage "+enabledZone)
	require.NotContains(t, src.ItemSources(oreId), "forage "+disabledZone)
	// Configured ZoneForageYields zone (Stillwater Marsh) must NOT emit legacy entries.
	require.NotContains(t, src.ItemSources(40059), "forage "+disabledZone)
	// Unconfigured forest room still receives legacy ForageYields["forest"] until PR 3.
	require.Contains(t, src.ItemSources(40082), "forage forest")
	// Biomes with no unconfigured rooms (e.g. swamp only in configured disabledZone) must NOT emit legacy entries.
	require.NotContains(t, src.ItemSources(40059), "forage swamp")
}
