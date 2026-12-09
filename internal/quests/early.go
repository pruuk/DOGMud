package quests

import (
	"fmt"
	"reflect"
)

// earlyEvents are the events whose triggers may count early: an action the
// player takes. A room entry, a gate, a talk, a gain or a grant is not
// remembered (spec 2026-12-09, "Decisions taken without asking").
var earlyEvents = map[string]bool{
	"command": true, "command_issued": true, EventLookAt: true, EventSearchAt: true, "mob_death": true,
}

// validateEarly checks counts_early and early_line. A trigger that counts
// early is remembered when its action happens before its step and fires when
// the step opens, so everything it reads or does must still be right at that
// later moment, in the room where the step opened. It runs after
// prepareBranches: it reads the granted step's branch.
func (r *Quest) validateEarly(t TriggerDef) error {
	if t.EarlyLine != "" && !t.CountsEarly {
		return fmt.Errorf("early_line needs counts_early (it is said when an action done early counts)")
	}
	if !t.CountsEarly {
		return nil
	}
	if !earlyEvents[t.Event] {
		return fmt.Errorf("counts_early on a %s trigger: only command, command_issued, look_at, search_at and mob_death can count early", t.Event)
	}
	if t.Count != 0 {
		return fmt.Errorf("counts_early with count: one remembered action cannot stand for a tally")
	}
	rest := t.Conditions
	rest.Has, rest.Missing = nil, nil
	if !reflect.ValueOf(rest).IsZero() {
		return fmt.Errorf("counts_early allows only has and missing conditions: any other is judged when the step opens, not when the action happened")
	}
	for _, tok := range t.Conditions.Has {
		if id, step := TokenToParts(tok); id != r.QuestId || r.stepIndex(step) < 0 {
			return fmt.Errorf("counts_early: has %q is not a step of quest %d; only the trigger's own quest's step starts retry it", tok, r.QuestId)
		}
	}
	grant := ""
	for i, a := range t.Actions {
		if a.Grant != "" {
			if grant != "" {
				return fmt.Errorf("counts_early: the trigger grants %q and %q; it must grant exactly one step", grant, a.Grant)
			}
			grant = a.Grant
		}
		a.Grant, a.SendText, a.NpcSay = "", "", nil
		if !reflect.ValueOf(a).IsZero() {
			return fmt.Errorf("counts_early: action %d does more than grant, actor and npc_say; a remembered trigger fires when its step opens, in that moment's room", i)
		}
	}
	if grant == "" {
		return fmt.Errorf("counts_early: the trigger grants no step")
	}
	id, step := TokenToParts(grant)
	if id != r.QuestId || r.stepIndex(step) < 0 {
		return fmt.Errorf("counts_early: grant %q is not a step of quest %d", grant, r.QuestId)
	}
	if s, _ := r.Step(step); s.Branch != "" {
		return fmt.Errorf("counts_early: step %q is on branch %q; a remembered action must never choose a branch", step, s.Branch)
	}
	if r.stepIndex("end") < 0 {
		return fmt.Errorf("counts_early needs the quest to have an end step (the memory is cleared there)")
	}
	return nil
}

// validateEarlyQuest runs validateEarly on every trigger, then refuses two
// counts_early triggers that grant one step: the memory is keyed by step, so
// a replay would fire whichever comes first in the file, not the action the
// player did.
func (r *Quest) validateEarlyQuest() error {
	byStep := map[string]int{}
	for i, t := range r.Triggers {
		if err := r.validateEarly(t); err != nil {
			return fmt.Errorf("quest %d (%s): trigger %d: %w", r.QuestId, r.Name, i, err)
		}
		if !t.CountsEarly {
			continue
		}
		for _, a := range t.Actions {
			if a.Grant == "" {
				continue
			}
			if j, ok := byStep[a.Grant]; ok {
				return fmt.Errorf("quest %d (%s): triggers %d and %d both count early for step %q; opt in one of them", r.QuestId, r.Name, j, i, a.Grant)
			}
			byStep[a.Grant] = i
		}
	}
	return nil
}
