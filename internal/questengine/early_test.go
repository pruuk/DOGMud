package questengine

import (
	"slices"
	"testing"
	"time"

	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// earlyMemo is a mock EarlyRecorder; at is the turn each token was
// remembered in, as the character keeps it.
type earlyMemo struct {
	tokens []string
	at     map[string]uint64
}

func (m *earlyMemo) RememberEarly(tok string) {
	if !slices.Contains(m.tokens, tok) {
		m.tokens = append(m.tokens, tok)
	}
	if m.at == nil {
		m.at = map[string]uint64{}
	}
	m.at[tok] = util.GetTurnCount()
}
func (m *earlyMemo) RemembersEarly(tok string) bool { return slices.Contains(m.tokens, tok) }
func (m *earlyMemo) ForgetEarly(tok string) {
	m.tokens = slices.DeleteFunc(m.tokens, func(s string) bool { return s == tok })
	delete(m.at, tok)
}
func (m *earlyMemo) RememberedEarlyAt(tok string) uint64 { return m.at[tok] }

// earlyPlayer is the full mock player with a memory.
type earlyPlayer struct {
	*fullMockPlayer
	*earlyMemo
}

// newEarlyPlayer holds quest 700 at start.
func newEarlyPlayer() *earlyPlayer {
	p := &earlyPlayer{fullMockPlayer: newFullMockPlayer(100), earlyMemo: &earlyMemo{}}
	p.quests["700-start"] = true
	return p
}

// earlyQuest700: spike opens trip; trip opens flee; flee opens finish. Trip
// and flee count early; spike does not. mut changes the quest for a case.
func earlyQuest700(mut func(q *QuestDef)) *QuestDef {
	q := &QuestDef{
		QuestId: 700, Name: "Proving",
		Steps: []QuestStep{{Id: "start"}, {Id: "spike"}, {Id: "tripped"}, {Id: "fled"}, {Id: "end"}},
		Triggers: []TriggerDef{
			{Event: "command", Command: "spike",
				Conditions: Conditions{Has: []string{"700-start"}, Missing: []string{"700-spike"}},
				Actions:    []ActionDef{{Grant: "700-spike"}, {SendText: "Spike lands."}}},
			{Event: "command", Command: "trip", CountsEarly: true,
				Conditions: Conditions{Has: []string{"700-spike"}, Missing: []string{"700-tripped"}},
				Actions:    []ActionDef{{Grant: "700-tripped"}, {SendText: "Down it goes."}}},
			{Event: "command", Command: "flee", CountsEarly: true,
				Conditions: Conditions{Has: []string{"700-tripped"}, Missing: []string{"700-fled"}},
				Actions:    []ActionDef{{Grant: "700-fled"}, {SendText: "You break away."}}},
			{Event: "command", Command: "finish",
				Conditions: Conditions{Has: []string{"700-fled"}, Missing: []string{"700-end"}},
				Actions:    []ActionDef{{Grant: "700-end"}}},
		},
	}
	if mut != nil {
		mut(q)
	}
	return q
}

func earlyEngine(q *QuestDef) *Engine {
	e := NewEngine()
	e.RegisterQuest(q)
	return e
}

func doCommand(e *Engine, p PlayerState, ctx ActionContext, cmd string) {
	e.Notify("command", EventDetails{UserId: 1, Command: cmd, TargetKind: "none"}, p, ctx)
}

// Malia's case: the trip done while the spike was asked for counts the moment
// the trip step opens, and its own line plays after the spike's.
func TestEarly_RememberedThenFiredWhenTheStepOpens(t *testing.T) {
	e := earlyEngine(earlyQuest700(nil))
	p := newEarlyPlayer()
	ctx := newFullMockActionContext(1, p.fullMockPlayer)

	doCommand(e, p, ctx, "trip")
	require.False(t, p.HasQuest("700-tripped"), "the trip does not count yet")
	require.Equal(t, []string{"700-tripped"}, p.tokens, "it is remembered")

	doCommand(e, p, ctx, "spike")
	assert.True(t, p.HasQuest("700-tripped"), "it counts when its step opens")
	assert.Empty(t, p.tokens, "and is forgotten once it counted")
	assert.Equal(t, []string{"Spike lands.", "Down it goes."}, ctx.sentTexts)
}

// A burst: every remembered step fires in step order.
func TestEarly_ABurstFiresInStepOrder(t *testing.T) {
	e := earlyEngine(earlyQuest700(nil))
	p := newEarlyPlayer()
	ctx := newFullMockActionContext(1, p.fullMockPlayer)

	doCommand(e, p, ctx, "flee")
	doCommand(e, p, ctx, "trip")
	require.ElementsMatch(t, []string{"700-fled", "700-tripped"}, p.tokens)

	doCommand(e, p, ctx, "spike")
	assert.True(t, p.HasQuest("700-fled"))
	assert.Empty(t, p.tokens)
	assert.Equal(t, []string{"Spike lands.", "Down it goes.", "You break away."}, ctx.sentTexts)
}

func TestEarly_NotRemembered(t *testing.T) {
	t.Run("not opted in", func(t *testing.T) {
		e := earlyEngine(earlyQuest700(func(q *QuestDef) { q.Triggers[1].CountsEarly = false }))
		p := newEarlyPlayer()
		ctx := newFullMockActionContext(1, p.fullMockPlayer)
		doCommand(e, p, ctx, "trip")
		doCommand(e, p, ctx, "spike")
		assert.Empty(t, p.tokens)
		assert.False(t, p.HasQuest("700-tripped"), "an ordinary trigger still waits for its step")
	})
	t.Run("quest not held", func(t *testing.T) {
		e := earlyEngine(earlyQuest700(nil))
		p := newEarlyPlayer()
		delete(p.quests, "700-start")
		doCommand(e, p, newFullMockActionContext(1, p.fullMockPlayer), "trip")
		assert.Empty(t, p.tokens)
	})
	t.Run("quest finished", func(t *testing.T) {
		e := earlyEngine(earlyQuest700(nil))
		p := newEarlyPlayer()
		p.quests["700-end"] = true
		doCommand(e, p, newFullMockActionContext(1, p.fullMockPlayer), "trip")
		assert.Empty(t, p.tokens)
	})
	t.Run("token already held", func(t *testing.T) {
		e := earlyEngine(earlyQuest700(func(q *QuestDef) { q.Triggers[1].Conditions.Missing = nil }))
		p := newEarlyPlayer()
		p.quests["700-tripped"] = true
		doCommand(e, p, newFullMockActionContext(1, p.fullMockPlayer), "trip")
		assert.Empty(t, p.tokens)
	})
	t.Run("a missing condition blocks it", func(t *testing.T) {
		e := earlyEngine(earlyQuest700(func(q *QuestDef) {
			q.Triggers[1].Conditions.Missing = []string{"700-tripped", "700-fled"}
		}))
		p := newEarlyPlayer()
		p.quests["700-fled"] = true
		doCommand(e, p, newFullMockActionContext(1, p.fullMockPlayer), "trip")
		assert.Empty(t, p.tokens)
	})
	t.Run("a state without a memory", func(t *testing.T) {
		e := earlyEngine(earlyQuest700(nil))
		p := newFullMockPlayer(100)
		p.quests["700-start"] = true
		ctx := newFullMockActionContext(1, p)
		doCommand(e, p, ctx, "trip")
		doCommand(e, p, ctx, "spike")
		assert.False(t, p.HasQuest("700-tripped"), "nothing to remember with, nothing fires")
	})
}

// sameChain runs commands one after another under one guard, as one event's
// chain: no fresh evaluation between them.
func sameChain(e *Engine, p PlayerState, ctx ActionContext, guard *EvalGuard, cmds ...string) {
	for _, c := range cmds {
		e.evaluate("command", EventDetails{UserId: 1, Command: c, TargetKind: "none"}, p, ctx, guard)
	}
}

// A remembered trigger that fires normally later in the same chain is
// forgotten by fire itself: with every step start cut off by the depth limit,
// no early loop runs to sweep it.
func TestEarly_ForgottenWhenItFiresNormallyInTheSameChain(t *testing.T) {
	e := earlyEngine(earlyQuest700(nil))
	p := newEarlyPlayer()
	ctx := newFullMockActionContext(1, p.fullMockPlayer)
	doCommand(e, p, ctx, "trip")
	require.Equal(t, []string{"700-tripped"}, p.tokens)

	guard := NewEvalGuard(1)
	sameChain(e, p, ctx, guard, "spike", "trip")
	require.True(t, guard.DepthExceeded(), "premise: no step start ran")
	assert.True(t, p.HasQuest("700-tripped"))
	assert.Empty(t, p.tokens, "fire forgot it")
}

// A step reached through a trigger that does not count early is forgotten
// too: forgetting goes by the steps a firing trigger grants.
func TestEarly_ForgottenWhenAnotherTriggerGrantsTheStep(t *testing.T) {
	e := earlyEngine(earlyQuest700(func(q *QuestDef) {
		q.Triggers = append(q.Triggers, TriggerDef{Event: "command", Command: "kick",
			Conditions: Conditions{Has: []string{"700-spike"}, Missing: []string{"700-tripped"}},
			Actions:    []ActionDef{{Grant: "700-tripped"}}})
	}))
	p := newEarlyPlayer()
	ctx := newFullMockActionContext(1, p.fullMockPlayer)
	doCommand(e, p, ctx, "trip")

	guard := NewEvalGuard(1)
	sameChain(e, p, ctx, guard, "spike", "kick")
	require.True(t, guard.DepthExceeded(), "premise: no step start ran")
	assert.True(t, p.HasQuest("700-tripped"), "the kick granted the step")
	assert.Empty(t, p.tokens, "and the remembered trip is forgotten with it")
}

// early_line is said instead of the trigger's own actor line (ruling 3);
// the trigger's grant still lands.
func TestEarly_EarlyLineIsSaidInsteadOfTheActorLine(t *testing.T) {
	e := earlyEngine(earlyQuest700(func(q *QuestDef) { q.Triggers[1].EarlyLine = "You already tripped it." }))
	p := newEarlyPlayer()
	ctx := newFullMockActionContext(1, p.fullMockPlayer)
	doCommand(e, p, ctx, "trip")
	doCommand(e, p, ctx, "spike")
	assert.Equal(t, []string{"Spike lands.", "You already tripped it."}, ctx.sentTexts)
	assert.True(t, p.HasQuest("700-tripped"))
}

// The burst is flat: every remembered step fires one level below the step
// start that runs the loop. A nested burst of two would need 4 levels
// (spike, its step start, trip's, flee's); the flat one needs 3.
func TestEarly_ABurstStaysOneLevelDeep(t *testing.T) {
	e := earlyEngine(earlyQuest700(nil))
	p := newEarlyPlayer()
	ctx := newFullMockActionContext(1, p.fullMockPlayer)
	doCommand(e, p, ctx, "flee")
	doCommand(e, p, ctx, "trip")

	guard := NewEvalGuard(3)
	e.evaluate("command", EventDetails{UserId: 1, Command: "spike", TargetKind: "none"}, p, ctx, guard)
	assert.True(t, p.HasQuest("700-fled"))
	assert.False(t, guard.DepthExceeded(), "the burst fits in 3 levels")
}

// When the depth limit stops the step start, nothing fires and nothing is
// lost: the memory stays, and a later normal fire forgets it.
func TestEarly_ADepthStopKeepsTheMemory(t *testing.T) {
	e := earlyEngine(earlyQuest700(nil))
	p := newEarlyPlayer()
	ctx := newFullMockActionContext(1, p.fullMockPlayer)
	doCommand(e, p, ctx, "trip")

	guard := NewEvalGuard(1)
	e.evaluate("command", EventDetails{UserId: 1, Command: "spike", TargetKind: "none"}, p, ctx, guard)
	require.True(t, p.HasQuest("700-spike"))
	require.True(t, guard.DepthExceeded(), "premise: the step start was cut off")
	assert.False(t, p.HasQuest("700-tripped"))
	assert.Equal(t, []string{"700-tripped"}, p.tokens, "the memory stays")

	doCommand(e, p, ctx, "trip")
	assert.True(t, p.HasQuest("700-tripped"), "the trip now fires normally")
	assert.Empty(t, p.tokens, "and its normal fire forgets the memory")
}

// A held item at the outer step start opens a step before the burst. That
// nested step start must only queue, not run a loop of its own a level
// deeper: the burst still fits in 3 levels.
func TestEarly_AHeldGrantAtTheOuterStepStartDoesNotDeepenTheBurst(t *testing.T) {
	q := &QuestDef{
		QuestId: 703, Name: "Pack",
		Steps: []QuestStep{{Id: "start"}, {Id: "spike"}, {Id: "got"}, {Id: "tripped"}, {Id: "fled"}, {Id: "end"}},
		Triggers: []TriggerDef{
			{Event: "command", Command: "spike",
				Conditions: Conditions{Has: []string{"703-start"}, Missing: []string{"703-spike"}},
				Actions:    []ActionDef{{Grant: "703-spike"}}},
			{Event: "item_gain", Item: 55,
				Conditions: Conditions{Has: []string{"703-spike"}, Missing: []string{"703-got"}},
				Actions:    []ActionDef{{Grant: "703-got"}}},
			{Event: "command", Command: "trip", CountsEarly: true,
				Conditions: Conditions{Has: []string{"703-got"}, Missing: []string{"703-tripped"}},
				Actions:    []ActionDef{{Grant: "703-tripped"}}},
			{Event: "command", Command: "flee", CountsEarly: true,
				Conditions: Conditions{Has: []string{"703-tripped"}, Missing: []string{"703-fled"}},
				Actions:    []ActionDef{{Grant: "703-fled"}}},
		},
	}
	e := earlyEngine(q)
	p := &earlyPlayer{fullMockPlayer: newFullMockPlayer(100), earlyMemo: &earlyMemo{}}
	p.quests["703-start"] = true
	p.items[55] = true
	ctx := newFullMockActionContext(1, p.fullMockPlayer)
	doCommand(e, p, ctx, "flee")
	doCommand(e, p, ctx, "trip")

	guard := NewEvalGuard(3)
	sameChain(e, p, ctx, guard, "spike")
	assert.True(t, p.HasQuest("703-fled"))
	assert.False(t, guard.DepthExceeded(), "the burst ran at the outer step start, not under the held grant")
}

// Each step a burst opens still gets its own step-start checks: here the
// step after the trip is an item the player already holds.
func TestEarly_ABurstStillRunsHeldAtEachStep(t *testing.T) {
	e := earlyEngine(earlyQuest700(func(q *QuestDef) {
		q.Triggers[2] = TriggerDef{Event: "item_gain", Item: 55,
			Conditions: Conditions{Has: []string{"700-tripped"}, Missing: []string{"700-fled"}},
			Actions:    []ActionDef{{Grant: "700-fled"}}}
	}))
	p := newEarlyPlayer()
	p.items[55] = true
	ctx := newFullMockActionContext(1, p.fullMockPlayer)
	doCommand(e, p, ctx, "trip")
	doCommand(e, p, ctx, "spike")
	assert.True(t, p.HasQuest("700-fled"), "the held item counted at the step the burst opened")
}

// A step another quest opens inside a burst still gets its early pass.
func TestEarly_AnotherQuestOpenedInsideABurst(t *testing.T) {
	e := earlyEngine(earlyQuest700(nil))
	e.RegisterQuest(&QuestDef{
		QuestId: 701, Name: "Echo",
		Steps: []QuestStep{{Id: "start"}, {Id: "heard"}, {Id: "end"}},
		Triggers: []TriggerDef{
			{Event: "quest_granted", QuestToken: "700-tripped",
				Conditions: Conditions{Has: []string{"701-start"}, Missing: []string{"701-heard"}},
				Actions:    []ActionDef{{Grant: "701-heard"}}},
			{Event: "command", Command: "listen", CountsEarly: true,
				Conditions: Conditions{Has: []string{"701-heard"}, Missing: []string{"701-end"}},
				Actions:    []ActionDef{{Grant: "701-end"}}},
		},
	})
	p := newEarlyPlayer()
	p.quests["701-start"] = true
	ctx := newFullMockActionContext(1, p.fullMockPlayer)
	doCommand(e, p, ctx, "listen")
	doCommand(e, p, ctx, "trip")
	require.ElementsMatch(t, []string{"701-end", "700-tripped"}, p.tokens)

	doCommand(e, p, ctx, "spike")
	assert.True(t, p.HasQuest("700-tripped"))
	assert.True(t, p.HasQuest("701-heard"), "premise: the burst's grant opened 701's step")
	assert.True(t, p.HasQuest("701-end"), "701's remembered listen fired")
	assert.Empty(t, p.tokens)
}

// grantRefusingCtx is the full mock context whose GrantQuest refuses one token:
// the player does not come to hold it, as when GiveQuestToken returns false.
type grantRefusingCtx struct {
	*fullMockActionContext
	refuse string
}

func (c *grantRefusingCtx) GrantQuest(token string) {
	if token == c.refuse {
		return
	}
	c.fullMockActionContext.GrantQuest(token)
}

// A remembered step whose grant is refused inside a burst ends the loop
// (fireOneEarly restarts its scan only when the grant landed), keeps
// the token remembered, and does not fire the trigger after it in step order,
// whose step needs the refused one.
func TestEarly_ARefusedGrantInsideABurstEndsTheLoopAndStaysRemembered(t *testing.T) {
	e := earlyEngine(earlyQuest700(nil))
	p := newEarlyPlayer()
	ctx := &grantRefusingCtx{fullMockActionContext: newFullMockActionContext(1, p.fullMockPlayer), refuse: "700-tripped"}
	doCommand(e, p, ctx, "flee")
	doCommand(e, p, ctx, "trip")
	require.ElementsMatch(t, []string{"700-fled", "700-tripped"}, p.tokens)

	// In a goroutine with a timeout on purpose: if the loop stops ending, a
	// plain call would hang the whole suite instead of failing this test.
	done := make(chan struct{})
	go func() {
		defer close(done)
		doCommand(e, p, ctx, "spike")
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the early loop did not end after a refused grant")
	}

	require.True(t, p.HasQuest("700-spike"), "premise: the step start ran")
	assert.False(t, p.HasQuest("700-tripped"), "premise: the grant was refused")
	assert.True(t, p.RemembersEarly("700-tripped"), "the refused token stays remembered")
	assert.False(t, p.HasQuest("700-fled"), "the trigger after it in step order did not fire")
	assert.True(t, p.RemembersEarly("700-fled"), "and its token stays remembered")
	assert.NotContains(t, ctx.sentTexts, "You break away.")
}
