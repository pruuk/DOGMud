package questengine_test

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/questengine"
	"github.com/GoMudEngine/GoMud/internal/quests"
	"github.com/stretchr/testify/require"
)

func bridgeEarlyQuest() *questengine.QuestDef {
	return &questengine.QuestDef{
		QuestId: 702, Name: "Ring",
		Steps: []questengine.QuestStep{{Id: "start"}, {Id: "spike"}, {Id: "tripped"}, {Id: "fled"}, {Id: "end"}},
		Triggers: []questengine.TriggerDef{
			{Event: "command", Command: "accept",
				Actions: []questengine.ActionDef{{Grant: "702-start"}}},
			{Event: "command", Command: "spike",
				Conditions: questengine.Conditions{Has: []string{"702-start"}, Missing: []string{"702-spike"}},
				Actions:    []questengine.ActionDef{{Grant: "702-spike"}}},
			{Event: "command", Command: "trip", CountsEarly: true,
				Conditions: questengine.Conditions{Has: []string{"702-spike"}, Missing: []string{"702-tripped"}},
				Actions:    []questengine.ActionDef{{Grant: "702-tripped"}}},
			{Event: "command", Command: "flee", CountsEarly: true,
				Conditions: questengine.Conditions{Has: []string{"702-tripped"}, Missing: []string{"702-fled"}},
				Actions:    []questengine.ActionDef{{Grant: "702-fled"}}},
		},
	}
}

func seedBridgeEarly(t *testing.T) *questengine.Engine {
	t.Helper()
	mudlog.SetupLogger(nil, "", "", false)
	t.Cleanup(quests.SeedQuestsForTest(&quests.Quest{QuestId: 702, Name: "Ring",
		Steps: []quests.QuestStep{{Id: "start"}, {Id: "spike"}, {Id: "tripped"}, {Id: "fled"}, {Id: "end"}}}))
	e := questengine.NewEngine()
	e.RegisterQuest(bridgeEarlyQuest())
	return e
}

func command(e *questengine.Engine, b *questengine.GameBridge, cmd string) {
	e.Notify("command", questengine.EventDetails{UserId: 1, Command: cmd, TargetKind: "none"}, b, b)
}

func TestEarly_ThroughTheBridgeTheCharacterRemembers(t *testing.T) {
	e := seedBridgeEarly(t)
	u := newBridgeUser(1)
	u.Character.QuestProgress = map[int]string{702: "start"}
	b := questengine.NewGameBridge(u, 1)

	command(e, b, "trip")
	require.Equal(t, []string{"702-tripped"}, u.Character.QuestEarly, "saved on the character")
	command(e, b, "spike")
	require.Equal(t, "tripped", u.Character.QuestProgress[702])
	require.Nil(t, u.Character.QuestEarly)
}

// An action done while the quest is set aside is not remembered: the player
// does not hold the quest then.
func TestEarly_ThroughTheBridgeNotRememberedWhileShelved(t *testing.T) {
	e := seedBridgeEarly(t)
	u := newBridgeUser(1)
	u.Character.QuestProgress = map[int]string{702: "start"}
	b := questengine.NewGameBridge(u, 1)

	require.True(t, u.Character.ShelveQuest(702))
	command(e, b, "trip")
	require.Nil(t, u.Character.QuestEarly, "a trip while shelved is not remembered")
	require.Equal(t, "start", u.Character.ShelvedQuests[702], "premise: still on the shelf")
}

// The memory is kept across a shelve and a resume, and counts at the next
// step start after the resume.
func TestEarly_ThroughTheBridgeKeptAcrossAShelve(t *testing.T) {
	e := seedBridgeEarly(t)
	u := newBridgeUser(1)
	u.Character.QuestProgress = map[int]string{702: "spike"}
	b := questengine.NewGameBridge(u, 1)

	command(e, b, "flee")
	require.Equal(t, []string{"702-fled"}, u.Character.QuestEarly)
	require.True(t, u.Character.ShelveQuest(702))
	command(e, b, "accept")
	require.Equal(t, "spike", u.Character.QuestProgress[702], "premise: the accept resumed the quest where it was")
	require.Equal(t, []string{"702-fled"}, u.Character.QuestEarly, "the resume kept the memory")

	command(e, b, "trip")
	require.Equal(t, "fled", u.Character.QuestProgress[702], "the remembered flee counted when its step opened")
}
