package questengine

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// wearingPlayer is the mock player with an ItemWearer: worn holds the item
// ids on the body (in hand, in a slot).
type wearingPlayer struct {
	*fullMockPlayer
	worn map[int]bool
}

func (p *wearingPlayer) WearsItem(itemId int) bool { return p.worn[itemId] }

// wornQuest: "begin" moves 341 to wield; equipping item 77 ends it. Any
// filter the case sets goes on the equip trigger.
func wornQuest(mutate func(t *TriggerDef)) *QuestDef {
	equip := TriggerDef{
		Event: "command", Command: "equip", Item: 77,
		Conditions: Conditions{Has: []string{"341-wield"}, Missing: []string{"341-end"}},
		Actions:    []ActionDef{{Grant: "341-end"}},
	}
	if mutate != nil {
		mutate(&equip)
	}
	return &QuestDef{
		QuestId: 341, Name: "Wield",
		Steps: []QuestStep{{Id: "start"}, {Id: "wield"}, {Id: "end"}},
		Triggers: []TriggerDef{
			{Event: "command", Command: "begin",
				Conditions: Conditions{Has: []string{"341-start"}, Missing: []string{"341-wield"}},
				Actions:    []ActionDef{{Grant: "341-wield"}}},
			equip,
		},
	}
}

// runWorn notifies "begin" for p, the state the engine reads; grants land on
// p's mock player.
func runWorn(q *QuestDef, p PlayerState) *fullMockActionContext {
	e := NewEngine()
	e.RegisterQuest(q)
	base, ok := p.(*fullMockPlayer)
	if w, isWearer := p.(*wearingPlayer); isWearer {
		base, ok = w.fullMockPlayer, true
	}
	if !ok {
		panic("runWorn: unknown mock player")
	}
	ctx := newFullMockActionContext(1, base)
	e.Notify("command", EventDetails{UserId: 1, Command: "begin", TargetKind: "none"}, p, ctx)
	return ctx
}

func newWearer() *wearingPlayer {
	p := &wearingPlayer{fullMockPlayer: newFullMockPlayer(100), worn: map[int]bool{}}
	p.quests["341-start"] = true
	return p
}

// #986: an item already in hand when a wield step starts counts at once, as a
// held item does for an item_gain step. Owner, 2026-12-09: the player reads
// only the step's own line, no "already" line of its own.
func TestHeldWorn_AWornItemFiresTheEquipStepAtStart(t *testing.T) {
	p := newWearer()
	p.worn[77] = true
	ctx := runWorn(wornQuest(nil), p)
	assert.True(t, p.HasQuest("341-end"), "the item in hand satisfies the wield step as it starts")
	assert.Empty(t, ctx.sentTexts, "no line beyond the step's own actions")
}

// Carried in the pack is not in hand: the step waits for the wield.
func TestHeldWorn_InThePackDoesNotFire(t *testing.T) {
	p := newWearer()
	p.items[77] = true
	runWorn(wornQuest(nil), p)
	assert.True(t, p.HasQuest("341-wield"))
	assert.False(t, p.HasQuest("341-end"))
}

// A state that cannot say what is worn fires nothing at step start.
func TestHeldWorn_AStateWithoutItemWearerDoesNotFire(t *testing.T) {
	p := newFullMockPlayer(100)
	p.quests["341-start"] = true
	p.items[77] = true
	runWorn(wornQuest(nil), p)
	assert.False(t, p.HasQuest("341-end"))
}

// A filter asks where or how the wield happened, which an item already in
// hand cannot answer.
func TestHeldWorn_AFilteredEquipTriggerDoesNotFire(t *testing.T) {
	for name, mutate := range map[string]func(t *TriggerDef){
		"room":   func(t *TriggerDef) { t.Room = 5227 },
		"mob":    func(t *TriggerDef) { t.Mob = 9108 },
		"area":   func(t *TriggerDef) { t.Area = "yard" },
		"zone":   func(t *TriggerDef) { t.Zone = "Somewhere" },
		"noun":   func(t *TriggerDef) { t.Noun = "cudgel" },
		"target": func(t *TriggerDef) { t.Target = "item" },
		"count":  func(t *TriggerDef) { t.Count = 2 },
		"noitem": func(t *TriggerDef) { t.Item = 0 },
	} {
		p := newWearer()
		p.worn[77] = true
		runWorn(wornQuest(mutate), p)
		assert.False(t, p.HasQuest("341-end"), name)
	}
}

// Another command with the same item is not a wield.
func TestHeldWorn_OnlyTheEquipCommand(t *testing.T) {
	p := newWearer()
	p.worn[77] = true
	runWorn(wornQuest(func(t *TriggerDef) { t.Command = "remove" }), p)
	assert.False(t, p.HasQuest("341-end"))
}

// The trigger's own conditions still gate it.
func TestHeldWorn_ConditionsGate(t *testing.T) {
	p := newWearer()
	p.worn[77] = true
	runWorn(wornQuest(func(t *TriggerDef) { t.Conditions.Has = []string{"341-other"} }), p)
	assert.False(t, p.HasQuest("341-end"))
}
