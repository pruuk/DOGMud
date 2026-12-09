package characters

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/quests"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v2"
)

func seedEarlyQuests(t *testing.T) {
	t.Helper()
	t.Cleanup(quests.SeedQuestsForTest(
		&quests.Quest{QuestId: 28, Name: "Waking",
			Steps: []quests.QuestStep{{Id: "start"}, {Id: "cast_spike"}, {Id: "tripped"}, {Id: "end"}}},
		&quests.Quest{QuestId: 280, Name: "Other",
			Steps: []quests.QuestStep{{Id: "start"}, {Id: "tripped"}, {Id: "end"}}},
	))
}

func TestQuestEarly_RememberedOnceAndForgotten(t *testing.T) {
	c := &Character{}
	require.False(t, c.RemembersEarly("28-tripped"))
	c.RememberEarly("28-tripped")
	c.RememberEarly("28-tripped")
	require.Equal(t, []string{"28-tripped"}, c.QuestEarly, "the same action twice is held once")
	require.True(t, c.RemembersEarly("28-tripped"))
	c.ForgetEarly("28-tripped")
	require.False(t, c.RemembersEarly("28-tripped"))
	require.Nil(t, c.QuestEarly, "an emptied list is dropped")
}

func TestQuestEarly_ClearedWithItsQuestOnly(t *testing.T) {
	seedEarlyQuests(t)
	c := &Character{QuestProgress: map[int]string{28: "start", 280: "start"}}
	c.RememberEarly("28-tripped")
	c.RememberEarly("280-tripped")

	c.ClearQuestToken("28-start")
	require.Equal(t, []string{"280-tripped"}, c.QuestEarly, "ClearQuestToken drops only its quest's tokens; 280 is not 28")

	require.True(t, c.GiveQuestToken("280-tripped"))
	require.Equal(t, []string{"280-tripped"}, c.QuestEarly, "a step short of end keeps the memory")
	require.True(t, c.GiveQuestToken("280-end"))
	require.Nil(t, c.QuestEarly, "reaching end drops the quest's tokens")
}

// MarkOpened ends quest 30 straight to end, so it drops quest 30's
// remembered actions, and only those (300 shares the "30" prefix digits).
func TestQuestEarly_MarkOpenedClearsQuest30Only(t *testing.T) {
	c := &Character{}
	c.RememberEarly("30-woke")
	c.RememberEarly("300-woke")
	c.RememberEarly("28-tripped")
	c.MarkOpened()
	require.Equal(t, "end", c.QuestProgress[30])
	require.Equal(t, []string{"300-woke", "28-tripped"}, c.QuestEarly)
}

// A deleted quest's tokens are dropped, with their turns; a live quest's
// stay, even on a step it no longer has.
func TestQuestEarly_DropDeletedQuestEarly(t *testing.T) {
	seedEarlyQuests(t)
	c := &Character{}
	c.RememberEarly("28-tripped")
	c.RememberEarly("29-gone")
	c.RememberEarly("280-nostep")
	require.True(t, c.DropDeletedQuestEarly())
	require.Equal(t, []string{"28-tripped", "280-nostep"}, c.QuestEarly)
	require.Zero(t, c.RememberedEarlyAt("29-gone"))
	require.False(t, c.DropDeletedQuestEarly(), "nothing left to drop")
}

func TestQuestEarly_KeptOnTheShelf(t *testing.T) {
	seedEarlyQuests(t)
	c := &Character{QuestProgress: map[int]string{28: "cast_spike"}}
	c.RememberEarly("28-tripped")
	require.True(t, c.ShelveQuest(28))
	require.True(t, c.RemembersEarly("28-tripped"), "a shelve keeps the memory, as it keeps counts")
	require.True(t, c.GiveQuestToken("28-start"), "the accept resumes the quest")
	require.True(t, c.RemembersEarly("28-tripped"), "and the resume keeps it")
}

func TestQuestEarly_FollowsAStepRename(t *testing.T) {
	c := &Character{QuestEarly: []string{"28-trip", "28-said", "31-old"}}
	c.RenameQuestSteps(map[string]string{"28-trip": "28-tripped", "31-old": "32-new"})
	require.Equal(t, []string{"28-tripped", "28-said", "31-old"}, c.QuestEarly,
		"a rename moves the token; a rename into another quest is ignored, as for progress")

	c = &Character{QuestEarly: []string{"28-a", "28-c", "28-b"}}
	c.RenameQuestSteps(map[string]string{"28-a": "28-b", "28-b": "28-c"})
	require.Equal(t, []string{"28-c"}, c.QuestEarly, "tokens renamed to one step leave it once")
}

// The turn a token was remembered in follows the token: forgotten, cleared
// and renamed with it, and never saved.
func TestQuestEarly_TheTurnFollowsTheToken(t *testing.T) {
	seedEarlyQuests(t)
	turn := util.IncrementTurnCount()
	c := &Character{QuestProgress: map[int]string{28: "start", 280: "start"}}
	c.RememberEarly("28-trip")
	c.RememberEarly("280-tripped")
	require.Equal(t, turn, c.RememberedEarlyAt("28-trip"))
	require.Zero(t, c.RememberedEarlyAt("28-said"), "unknown is 0")

	c.RenameQuestSteps(map[string]string{"28-trip": "28-tripped"})
	require.Equal(t, turn, c.RememberedEarlyAt("28-tripped"), "a rename moves the turn")
	require.Zero(t, c.RememberedEarlyAt("28-trip"))

	c.ForgetEarly("28-tripped")
	require.Zero(t, c.RememberedEarlyAt("28-tripped"), "forgetting drops the turn")

	c.ClearQuestToken("280-start")
	require.Zero(t, c.RememberedEarlyAt("280-tripped"), "clearing the quest drops the turn")

	c.RememberEarly("28-tripped")
	out, err := yaml.Marshal(c)
	require.NoError(t, err)
	var back Character
	require.NoError(t, yaml.Unmarshal(out, &back))
	require.True(t, back.RemembersEarly("28-tripped"))
	require.Zero(t, back.RememberedEarlyAt("28-tripped"), "the turn is not saved")
}

func TestQuestEarly_SurvivesYAMLRoundTrip(t *testing.T) {
	c := &Character{Name: "Malia"}
	c.RememberEarly("28-tripped")
	out, err := yaml.Marshal(c)
	require.NoError(t, err)
	require.Contains(t, string(out), "questearly:")
	var back Character
	require.NoError(t, yaml.Unmarshal(out, &back))
	require.True(t, back.RemembersEarly("28-tripped"))

	out, err = yaml.Marshal(&Character{Name: "Malia"})
	require.NoError(t, err)
	require.NotContains(t, string(out), "questearly")
}
