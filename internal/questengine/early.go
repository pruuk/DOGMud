package questengine

import (
	"slices"

	"github.com/GoMudEngine/GoMud/internal/quests"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// Actions done early (spec docs/superpowers/specs/2026-12-09-quest-early-
// actions-design.md). A trigger with counts_early is remembered when its
// action happens before its step opens, and fires the moment the step
// opens. Everything about it lives in this file: fire calls rememberEarly
// when the trigger's conditions fail and forgetEarly once its grant has
// landed, and atStepStart (stepstart.go) calls queueEarly at every step
// start and drainEarly at the outermost one.

// EarlyRecorder is implemented by player states that can remember a step
// token across events (GameBridge, on the saved character). A state without
// it remembers nothing, and nothing fires early.
type EarlyRecorder interface {
	RememberEarly(token string)
	RemembersEarly(token string) bool
	ForgetEarly(token string)
	// RememberedEarlyAt is the game turn (util.GetTurnCount) token was
	// remembered in, 0 when unknown.
	RememberedEarlyAt(token string) uint64
}

// earlyPass is one evaluation's early loop. running is set by the outermost
// step start (atStepStart) for as long as it runs, so every step start
// nested inside it, whether a held, explore or remembered grant opened it,
// only queues its quest; queue holds the quests whose steps opened and still
// need a pass.
type earlyPass struct {
	running bool
	queue   []int
}

// begin marks the outermost step start and reports whether this is it.
func (p *earlyPass) begin() bool {
	if p.running {
		return false
	}
	p.running = true
	return true
}

// end clears the mark the outermost step start set.
func (p *earlyPass) end(outer bool) {
	if outer {
		p.running = false
	}
}

// rememberEarly records t's step when the player did t's action before its
// step opened: t counts early, the player holds the quest, does not hold the
// step, and no missing condition blocks it. fire calls it, and only for the
// trigger's own event (not a held, explore or early replay).
func (e *Engine) rememberEarly(t *indexedTrigger, player PlayerState) {
	if t.earlyToken == "" {
		return
	}
	rec, ok := player.(EarlyRecorder)
	if !ok {
		return
	}
	q := e.quests[t.questId]
	if q == nil || len(q.Steps) == 0 {
		return
	}
	if !player.HasQuest(quests.PartsToToken(t.questId, q.Steps[0].Id)) ||
		player.HasQuest(quests.PartsToToken(t.questId, "end")) {
		return
	}
	if player.HasQuest(t.earlyToken) || !EvalConditions(Conditions{Missing: t.def.Conditions.Missing}, player) {
		return
	}
	rec.RememberEarly(t.earlyToken)
}

// forgetEarly drops every remembered step t's grants have now given the
// player, however t fired and whether or not t counts early: a step reached
// by another trigger is done too.
func forgetEarly(t *indexedTrigger, player PlayerState) {
	rec, ok := player.(EarlyRecorder)
	if !ok {
		return
	}
	for _, a := range t.def.Actions {
		if a.Grant != "" && rec.RemembersEarly(a.Grant) && player.HasQuest(a.Grant) {
			rec.ForgetEarly(a.Grant)
		}
	}
}

// queueEarly notes that the quest whose step just opened needs an early
// pass. atStepStart calls it at every step start.
func (e *Engine) queueEarly(d EventDetails, guard *EvalGuard) {
	questId, _ := quests.TokenToParts(d.QuestToken)
	if len(e.earlyByQuest[questId]) == 0 || slices.Contains(guard.early.queue, questId) {
		return
	}
	guard.early.queue = append(guard.early.queue, questId)
}

// drainEarly fires the remembered triggers of every queued quest. Only the
// outermost step start of an evaluation calls it; a step start nested
// inside (opened by a held, explore or remembered grant) has only queued its
// quest, so every remembered step fires one level below the outermost step
// start however many there are, and a depth limit cannot strand the rest of
// a burst (spec, "No nesting, so depth stays flat").
func (e *Engine) drainEarly(d EventDetails, player PlayerState, ctx ActionContext, guard *EvalGuard) NotifyResult {
	rec, ok := player.(EarlyRecorder)
	if !ok {
		guard.early.queue = nil
		return NotifyResult{}
	}
	result := NotifyResult{}
	for len(guard.early.queue) > 0 {
		qid := guard.early.queue[0]
		guard.early.queue = guard.early.queue[1:]
		for e.fireOneEarly(qid, d, rec, player, ctx, guard, &result) {
		}
	}
	return result
}

// fireOneEarly fires the first remembered trigger of questId, in file order,
// that can fire now, and reports whether one granted its step. A remembered step the
// player already holds is forgotten on the way.
//
// A look or search remembered in this same game turn counts within the
// command the player typed it in, which has just printed what they looked
// at, so the trigger's actor line is left out (owner ruling 2026-12-09,
// "3 is fine"); its npc_say, grant and early_line still play, and one
// remembered in an earlier turn plays its actor line as usual.
func (e *Engine) fireOneEarly(questId int, d EventDetails, rec EarlyRecorder, player PlayerState, ctx ActionContext, guard *EvalGuard, result *NotifyResult) bool {
	for _, t := range e.earlyByQuest[questId] {
		if !rec.RemembersEarly(t.earlyToken) {
			continue
		}
		if player.HasQuest(t.earlyToken) {
			rec.ForgetEarly(t.earlyToken)
			continue
		}
		if !e.triggerOpen(t, player) {
			continue
		}
		if lookedThisTurn(t, rec) {
			guard.skipActorOf = t.trigId
		}
		r := e.fire("early", t, d, player, ctx, guard, func() {
			if t.def.EarlyLine != "" {
				sayActor(ctx, t.def.EarlyLine)
			}
		})
		guard.skipActorOf = ""
		result.merge(r)
		// Only a landed grant restarts the scan: fire has then forgotten
		// the token, so every restart drops one and the loop ends here,
		// whatever fire's visit mark does. A fire that did not grant (a
		// refused grant) moves on to the next trigger.
		if player.HasQuest(t.earlyToken) {
			return true
		}
	}
	return false
}

// lookedThisTurn reports whether t is a look or search trigger whose action
// was remembered in the current game turn: both quest events of one typed
// look (look_at, then command_issued) are raised inside one command, so they
// share a turn, and an action remembered in an earlier command is at least
// one turn older.
func lookedThisTurn(t *indexedTrigger, rec EarlyRecorder) bool {
	if t.def.Event != quests.EventLookAt && t.def.Event != quests.EventSearchAt {
		return false
	}
	return rec.RememberedEarlyAt(t.earlyToken) == util.GetTurnCount()
}

// earlyToken is the step a counts_early trigger grants: its one grant (the
// loader refuses any other shape), or "" for a trigger that does not count
// early.
func earlyToken(t *TriggerDef) string {
	if !t.CountsEarly {
		return ""
	}
	for _, a := range t.Actions {
		if a.Grant != "" {
			return a.Grant
		}
	}
	return ""
}
