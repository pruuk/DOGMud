package gmcp

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

type gmcpTriggerTestProvider struct {
	tr *users.UserTrigger
}

func (p gmcpTriggerTestProvider) Slot() string { return buttons.CellShortcut2 }
func (p gmcpTriggerTestProvider) Kind() string { return `dropped-condition` }
func (p gmcpTriggerTestProvider) Face(*buttons.Context) (buttons.Face, bool) {
	return buttons.Face{Key: "renew:119", Label: "Ward", Long: true, LongTrigger: true}, true
}
func (p gmcpTriggerTestProvider) Line(*buttons.Context, bool) (string, bool) {
	return "cast ward", true
}
func (p gmcpTriggerTestProvider) LongTrigger(*buttons.Context) (*users.UserTrigger, bool) {
	return p.tr, true
}
func (p gmcpTriggerTestProvider) Level(*buttons.Context, buttons.Descriptor) (buttons.LevelFace, bool) {
	return buttons.LevelFace{}, false
}

func TestPressButton_CreatesSourcedTriggerDedupsAndRefusesAtCap(t *testing.T) {
	cfg := configs.GetConfig()
	cfg.Network.MaxAutomationTriggers = 1
	configs.SetConfigForTest(t, cfg)

	viewer, room := deckViewer(t, 60)
	putOnDeck(t, viewer.ConnectionId(), sidewaysDeck)
	events.DrainQueuedMessagesForTest(viewer.UserId)
	events.DrainQueuedByTypeForTest(`AutomationChanged`)
	t.Cleanup(func() { events.DrainQueuedByTypeForTest(`AutomationChanged`) })

	tr := &users.UserTrigger{
		Source:    "condition-ended",
		Key:       "119",
		Name:      "Renew Ward",
		ThenCmds:  "cast ward",
		QueueMode: "back",
		Enabled:   true,
	}
	t.Cleanup(buttons.RegisterForTest(gmcpTriggerTestProvider{tr: tr}))

	top := buttons.BuildTop(buttons.NewContext(viewer, room))
	var id string
	for _, b := range top.Top {
		if b.Label == "Ward" {
			id = b.Id
		}
	}
	require.NotEmpty(t, id)

	// 1. First long press creates the trigger, queues AutomationChanged, and confirms.
	require.True(t, pressButtonAs(viewer, id, true))
	require.Len(t, viewer.Triggers, 1)
	require.Equal(t, "condition-ended", viewer.Triggers[0].Source)
	require.Equal(t, "119", viewer.Triggers[0].Key)
	require.Len(t, events.DrainQueuedByTypeForTest(`AutomationChanged`), 1)
	msgs := events.DrainQueuedMessagesForTest(viewer.UserId)
	require.Len(t, msgs, 1)
	require.Contains(t, msgs[0], "Trigger set: Renew Ward.")

	// 2. Second long press deduplicates and tells the player "That is already set." (§10.3).
	require.True(t, pressButtonAs(viewer, id, true))
	require.Len(t, viewer.Triggers, 1)
	require.Empty(t, events.DrainQueuedByTypeForTest(`AutomationChanged`))
	msgs = events.DrainQueuedMessagesForTest(viewer.UserId)
	require.Len(t, msgs, 1)
	require.Contains(t, msgs[0], "That is already set.")

	// 3. Another trigger at the cap (MaxAutomationTriggers == 1) sends the cap refusal.
	tr2 := &users.UserTrigger{
		Source:    "corpse",
		Name:      "Look at and assess corpses",
		ThenCmds:  "look $1;assess $1",
		QueueMode: "back",
		Enabled:   true,
	}
	t.Cleanup(buttons.RegisterForTest(gmcpTriggerTestProvider{tr: tr2}))
	require.True(t, pressButtonAs(viewer, id, true))
	require.Len(t, viewer.Triggers, 1)
	msgs = events.DrainQueuedMessagesForTest(viewer.UserId)
	require.Len(t, msgs, 1)
	require.Contains(t, msgs[0], refusal.AutomationLimitText(`triggers`, 1))
}

func TestButtonsConditionsEndedHandler_RefreshesOnlyRenewableOnDeck(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	events.DrainQueuedByTypeForTest(`GMCPButtonsUpdate`)
	t.Cleanup(func() { events.DrainQueuedByTypeForTest(`GMCPButtonsUpdate`) })

	// Non-renewable condition -> no deck update.
	buttonsConditionsEndedHandler(events.ConditionsEnded{
		UserId: viewer.UserId,
		Ended:  []events.EndedCondition{{ConditionId: 50, Renewable: false}},
	})
	require.Empty(t, events.DrainQueuedByTypeForTest(`GMCPButtonsUpdate`))

	// Renewable condition on deck connection -> queues GMCPButtonsUpdate.
	buttonsConditionsEndedHandler(events.ConditionsEnded{
		UserId: viewer.UserId,
		Ended:  []events.EndedCondition{{ConditionId: 119, Renewable: true}},
	})
	require.Len(t, events.DrainQueuedByTypeForTest(`GMCPButtonsUpdate`), 1)

	// Non-deck web user -> no deck update.
	nonDeck := users.NewTestUser(99699, "nondeck", "NonDeck", 99699)
	restoreUsers := users.SeedUsersForTest(map[int]*users.UserRecord{nonDeck.UserId: nonDeck})
	t.Cleanup(restoreUsers)
	putOnWebGMCP(t, nonDeck.ConnectionId())
	buttonsConditionsEndedHandler(events.ConditionsEnded{
		UserId: nonDeck.UserId,
		Ended:  []events.EndedCondition{{ConditionId: 119, Renewable: true}},
	})
	require.Empty(t, events.DrainQueuedByTypeForTest(`GMCPButtonsUpdate`))
}
