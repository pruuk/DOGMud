package quests

import (
	"encoding/json"
	"strings"
	"testing"
)

// earlyQuest is quest 900: start, spike, tripped, end. Its one trigger is a
// trip that counts early; mut changes it for a case.
func earlyQuest(mut func(t *TriggerDef)) *Quest {
	t := TriggerDef{
		Event: "command", Command: "trip", CountsEarly: true,
		Conditions: Conditions{Has: []string{"900-spike"}, Missing: []string{"900-tripped"}},
		Actions:    []ActionDef{{Grant: "900-tripped"}, {SendText: "Down it goes."}},
	}
	if mut != nil {
		mut(&t)
	}
	return &Quest{
		QuestId: 900, Name: "Early",
		Steps:    []QuestStep{{Id: "start"}, {Id: "spike"}, {Id: "tripped"}, {Id: "end"}},
		Triggers: []TriggerDef{t},
	}
}

func TestValidateEarly_AllowedShapes(t *testing.T) {
	for _, tc := range []struct {
		name string
		mut  func(t *TriggerDef)
	}{
		{"command with actor", nil},
		{"command_issued", func(t *TriggerDef) { t.Event = "command_issued" }},
		{"look_at", func(t *TriggerDef) { t.Event, t.Command, t.Room, t.Noun = EventLookAt, "", 5, "guide" }},
		{"search_at", func(t *TriggerDef) { t.Event, t.Command, t.Room, t.Noun = EventSearchAt, "", 5, "stone" }},
		{"mob_death", func(t *TriggerDef) { t.Event, t.Command, t.Mob = "mob_death", "", 9110 }},
		{"npc_say and early_line", func(t *TriggerDef) {
			t.EarlyLine = "You already took it down."
			t.Actions = append(t.Actions, ActionDef{NpcSay: &NpcSayDef{Mob: 9491, Lines: []SayLineDef{{Text: "Good."}}}})
		}},
	} {
		if err := earlyQuest(tc.mut).Validate(); err != nil {
			t.Errorf("%s refused: %v", tc.name, err)
		}
	}
}

func TestValidateEarly_Refusals(t *testing.T) {
	for _, tc := range []struct {
		name string
		mut  func(t *TriggerDef)
		want string
	}{
		{"early_line alone", func(t *TriggerDef) { t.CountsEarly, t.EarlyLine = false, "x" },
			"early_line needs counts_early"},
		{"room_enter", func(t *TriggerDef) { t.Event, t.Command, t.Room = "room_enter", "", 5 },
			"counts_early on a room_enter trigger"},
		{"topic_heard", func(t *TriggerDef) { t.Event, t.Command, t.Mob, t.Topic = "topic_heard", "", 9491, "asked_28" },
			"counts_early on a topic_heard trigger"},
		{"count", func(t *TriggerDef) { t.Count = 2 },
			"counts_early with count"},
		{"in_room", func(t *TriggerDef) { t.Conditions.InRoom = 5 },
			"counts_early allows only has and missing"},
		{"has_flag", func(t *TriggerDef) { t.Conditions.HasFlag = map[string]string{"900-x": "y"} },
			"counts_early allows only has and missing"},
		{"has_item", func(t *TriggerDef) { t.Conditions.HasItem = 7 },
			"counts_early allows only has and missing"},
		{"has on another quest", func(t *TriggerDef) { t.Conditions.Has = []string{"31-end", "900-spike"} },
			`has "31-end" is not a step of quest 900`},
		{"has on an unknown step", func(t *TriggerDef) { t.Conditions.Has = []string{"900-nope"} },
			`has "900-nope" is not a step of quest 900`},
		{"no grant", func(t *TriggerDef) { t.Actions = []ActionDef{{SendText: "x"}} },
			"grants no step"},
		{"two grants", func(t *TriggerDef) { t.Actions = append(t.Actions, ActionDef{Grant: "900-end"}) },
			"must grant exactly one step"},
		{"another quest's grant", func(t *TriggerDef) { t.Actions = []ActionDef{{Grant: "31-start"}} },
			`grant "31-start" is not a step of quest 900`},
		{"observer", func(t *TriggerDef) { t.Actions = append(t.Actions, ActionDef{RoomText: "{actor} trips it."}) },
			"does more than grant, actor and npc_say"},
		{"give_item", func(t *TriggerDef) { t.Actions = append(t.Actions, ActionDef{GiveItem: 7}) },
			"does more than grant, actor and npc_say"},
		{"set_flag", func(t *TriggerDef) {
			t.Actions = append(t.Actions, ActionDef{SetFlag: &QuestFlagAction{Key: "x", Value: "y"}})
		}, "does more than grant, actor and npc_say"},
	} {
		err := earlyQuest(tc.mut).Validate()
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: got %v, want %q", tc.name, err, tc.want)
		}
	}
}

// A trigger that needs only the quest's first step (or no step) is open
// whenever it could be remembered, which needs that first step held, so
// counts_early would do nothing there (skeptics A-003; quest 28's hint).
func TestValidateEarly_RefusesATriggerThatCanNeverBeEarly(t *testing.T) {
	for _, tc := range []struct {
		name string
		has  []string
	}{
		{"has only the first step", []string{"900-start"}},
		{"no has", nil},
	} {
		err := earlyQuest(func(t *TriggerDef) { t.Conditions.Has = tc.has }).Validate()
		if err == nil || !strings.Contains(err.Error(), "counts_early does nothing here") {
			t.Errorf("%s: got %v, want it refused", tc.name, err)
		}
	}
	for _, has := range [][]string{{"900-spike"}, {"900-start", "900-spike"}} {
		if err := earlyQuest(func(t *TriggerDef) { t.Conditions.Has = has }).Validate(); err != nil {
			t.Errorf("control: has %v names a later step and is fine: %v", has, err)
		}
	}
}

// A remembered action must never choose a branch for the player.
func TestValidateEarly_RefusesABranchedStep(t *testing.T) {
	q := &Quest{
		QuestId: 901, Name: "Fork",
		Steps: []QuestStep{{Id: "start"}, {Id: "left", Branch: "left"}, {Id: "right", Branch: "right"}, {Id: "end"}},
		Flags: []QuestFlagDef{{Key: "side", Values: []string{"left", "right"}}},
		Triggers: []TriggerDef{{
			Event: "command", Command: "go", CountsEarly: true,
			Conditions: Conditions{Has: []string{"901-start"}, Missing: []string{"901-left"}},
			Actions:    []ActionDef{{Grant: "901-left"}},
		}},
	}
	err := q.Validate()
	if err == nil || !strings.Contains(err.Error(), `step "left" is on branch "left"`) {
		t.Fatalf("got %v, want the branched step refused", err)
	}
	q.Triggers[0].CountsEarly = false
	if err := q.Validate(); err != nil {
		t.Fatalf("control: the same quest without counts_early is valid: %v", err)
	}
}

// Memory is keyed by step, so two opted-in triggers for one step would
// replay whichever comes first in the file, not the one the player did.
func TestValidateEarly_OneOptedInTriggerPerStep(t *testing.T) {
	q := earlyQuest(nil)
	kick := q.Triggers[0]
	kick.Command = "kick"
	q.Triggers = append(q.Triggers, kick)
	err := q.Validate()
	if err == nil || !strings.Contains(err.Error(), `triggers 0 and 1 both count early for step "900-tripped"`) {
		t.Fatalf("got %v, want two opted-in triggers for one step refused", err)
	}
	q.Triggers[1].CountsEarly = false
	if err := q.Validate(); err != nil {
		t.Fatalf("control: one opted-in alternative is fine: %v", err)
	}
}

// The memory is cleared at end and not remembered after it.
func TestValidateEarly_NeedsAnEndStep(t *testing.T) {
	q := earlyQuest(nil)
	q.Steps = q.Steps[:3]
	err := q.Validate()
	if err == nil || !strings.Contains(err.Error(), "counts_early needs the quest to have an end step") {
		t.Fatalf("got %v, want a quest without end refused", err)
	}
}

// The quest editor saves through JSON (quests.SaveQuest); the fields must
// survive it.
func TestEarlyFields_SurviveJSON(t *testing.T) {
	in := TriggerDef{Event: "command", CountsEarly: true, EarlyLine: "Already done."}
	b, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"counts_early":true`) || !strings.Contains(string(b), `"early_line":"Already done."`) {
		t.Fatalf("json is %s", b)
	}
	var out TriggerDef
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	if !out.CountsEarly || out.EarlyLine != "Already done." {
		t.Fatalf("round trip lost the fields: %+v", out)
	}
}
