package questengine

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/quests"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Owner ruling 2026-12-09 ("3 is fine"): a remembered look that counts within
// the same command it was typed in leaves out its actor line, since the
// player just read it; its npc_say and grant still play. The tests compare
// turns, never an absolute turn number, since the counter is global.

// earlyQuest701: a bare look opens looked; look hands (counts early) opens
// examined, with an actor paragraph and a line from Dewey.
func earlyQuest701() *QuestDef {
	return &QuestDef{
		QuestId: 701, Name: "Looking",
		Steps: []QuestStep{{Id: "start"}, {Id: "looked"}, {Id: "examined"}, {Id: "end"}},
		Triggers: []TriggerDef{
			{Event: "command_issued", Command: "look",
				Conditions: Conditions{Has: []string{"701-start"}, Missing: []string{"701-looked"}},
				Actions:    []ActionDef{{Grant: "701-looked"}}},
			{Event: quests.EventLookAt, Noun: "hands", CountsEarly: true,
				Conditions: Conditions{Has: []string{"701-looked"}, Missing: []string{"701-examined"}},
				Actions: []ActionDef{{Grant: "701-examined"}, {SendText: "You turn your hands over."},
					{NpcSay: &NpcSayDef{Mob: 9, Lines: []SayLineDef{{Text: "Try the stone."}}}}}},
		},
	}
}

func newLookPlayer() *earlyPlayer {
	p := &earlyPlayer{fullMockPlayer: newFullMockPlayer(100), earlyMemo: &earlyMemo{}}
	p.quests["701-start"] = true
	return p
}

func lookHands(e *Engine, p PlayerState, ctx ActionContext) {
	e.Notify(quests.EventLookAt, EventDetails{UserId: 1, Noun: "hands"}, p, ctx)
}

func bareLook(e *Engine, p PlayerState, ctx ActionContext) {
	e.Notify("command_issued", EventDetails{UserId: 1, Command: "look"}, p, ctx)
}

// (a) Remembered and drained in one turn: no actor line, but the grant and
// Dewey's line.
func TestEarly_ALookCountedInItsOwnTurnLeavesOutItsActorLine(t *testing.T) {
	e := earlyEngine(earlyQuest701())
	p := newLookPlayer()
	ctx := newFullMockActionContext(1, p.fullMockPlayer)

	util.IncrementTurnCount() // never turn 0, where "not stamped" also reads 0
	turn := util.GetTurnCount()
	lookHands(e, p, ctx)
	require.Equal(t, []string{"701-examined"}, p.tokens, "remembered")
	bareLook(e, p, ctx)
	require.Equal(t, turn, util.GetTurnCount(), "premise: one turn")

	assert.True(t, p.HasQuest("701-examined"), "it still counts")
	assert.Empty(t, p.tokens)
	assert.NotContains(t, ctx.sentTexts, "You turn your hands over.", "the player just read it")
	require.Len(t, ctx.npcSays, 1, "Dewey still speaks")
	assert.Equal(t, "Try the stone.", ctx.npcSays[0].Lines[0].Text)
}

// An action that carries the actor line with a grant loses only the line:
// the grant still lands and the step opens (the loader accepts the shape).
func TestEarly_ALookCountedInItsOwnTurnKeepsAGrantBesideItsActorLine(t *testing.T) {
	q := earlyQuest701()
	q.Triggers[1].Actions = []ActionDef{{Grant: "701-examined", SendText: "You turn your hands over."}}
	e := earlyEngine(q)
	p := newLookPlayer()
	ctx := newFullMockActionContext(1, p.fullMockPlayer)

	util.IncrementTurnCount()
	turn := util.GetTurnCount()
	lookHands(e, p, ctx)
	bareLook(e, p, ctx)
	require.Equal(t, turn, util.GetTurnCount(), "premise: one turn")

	assert.True(t, p.HasQuest("701-examined"), "the grant still lands")
	assert.Empty(t, p.tokens)
	assert.Empty(t, ctx.sentTexts, "the player just read it")
}

// A search counted early in its own turn leaves out its actor line too.
func TestEarly_ASearchCountedInItsOwnTurnLeavesOutItsActorLine(t *testing.T) {
	q := earlyQuest701()
	q.Triggers[1].Event = quests.EventSearchAt
	e := earlyEngine(q)
	p := newLookPlayer()
	ctx := newFullMockActionContext(1, p.fullMockPlayer)

	util.IncrementTurnCount()
	turn := util.GetTurnCount()
	e.Notify(quests.EventSearchAt, EventDetails{UserId: 1, Noun: "hands"}, p, ctx)
	require.Equal(t, []string{"701-examined"}, p.tokens, "remembered")
	bareLook(e, p, ctx)
	require.Equal(t, turn, util.GetTurnCount(), "premise: one turn")

	assert.True(t, p.HasQuest("701-examined"))
	assert.Empty(t, ctx.sentTexts, "the player just read it")
	assert.Len(t, ctx.npcSays, 1, "Dewey still speaks")
}

// (b) Drained in a later turn: the actor line plays as usual.
func TestEarly_ALookCountedInALaterTurnSaysItsActorLine(t *testing.T) {
	e := earlyEngine(earlyQuest701())
	p := newLookPlayer()
	ctx := newFullMockActionContext(1, p.fullMockPlayer)

	lookHands(e, p, ctx)
	util.IncrementTurnCount()
	bareLook(e, p, ctx)

	assert.True(t, p.HasQuest("701-examined"))
	assert.Equal(t, []string{"You turn your hands over."}, ctx.sentTexts)
	assert.Len(t, ctx.npcSays, 1)
}

// (c) The rule is look-type only: a command lesson drained in the turn it
// was remembered in still says its actor line.
func TestEarly_ACommandCountedInItsOwnTurnSaysItsActorLine(t *testing.T) {
	e := earlyEngine(earlyQuest700(nil))
	p := newEarlyPlayer()
	ctx := newFullMockActionContext(1, p.fullMockPlayer)

	util.IncrementTurnCount()
	turn := util.GetTurnCount()
	doCommand(e, p, ctx, "trip")
	doCommand(e, p, ctx, "spike")
	require.Equal(t, turn, util.GetTurnCount(), "premise: one turn")

	assert.True(t, p.HasQuest("700-tripped"))
	assert.Equal(t, []string{"Spike lands.", "Down it goes."}, ctx.sentTexts)
}
