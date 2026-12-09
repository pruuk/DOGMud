package questengine

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/stretchr/testify/require"
)

// earlyOrdered is a shipped quest's ordered player with a memory.
type earlyOrdered struct {
	*orderedPlayer
	*earlyMemo
}

// newShippedEarlyWalk is newShippedWalk with a player who remembers actions
// done early.
func newShippedEarlyWalk(t *testing.T, file, savedStep string, roomId int) (*Engine, *earlyOrdered, *orderedCtx) {
	t.Helper()
	e, p, ctx := newShippedWalk(t, file, savedStep, roomId)
	return e, &earlyOrdered{orderedPlayer: p, earlyMemo: &earlyMemo{}}, ctx
}

func newQuest28EarlyWalk(t *testing.T, savedStep string, roomId int) (*Engine, *earlyOrdered, *orderedCtx) {
	t.Helper()
	return newShippedEarlyWalk(t, "28-waking_to_gaius.yaml", savedStep, roomId)
}

// lastSay is the last line Dewey will say, of every npc_say queued.
func lastSay(ctx *orderedCtx) string {
	if len(ctx.npcSays) == 0 {
		return ""
	}
	lines := ctx.npcSays[len(ctx.npcSays)-1].Lines
	return lines[len(lines)-1].Text
}

// Malia's case on the shipped quest: the trip done during the attack lesson
// waits through the attack (its step is not open yet), counts when the spike
// lands, and Dewey's last line asks for the flee.
func TestQuest28Early_TheTripDoneDuringTheAttackLesson(t *testing.T) {
	e, p, ctx := newQuest28EarlyWalk(t, "considered", 6262)
	notify := func(d EventDetails) { d.UserId, d.RoomId = 1, 6262; e.Notify("command", d, p, ctx) }

	notify(EventDetails{Command: "trip"})
	require.Equal(t, "considered", p.step())
	require.Equal(t, []string{"28-tripped"}, p.tokens)

	notify(EventDetails{Command: "attack", MobId: 9614, TargetKind: "mob"})
	require.Equal(t, "attacked", p.step(), "the attack counts; the trip's step is not open yet")
	require.Equal(t, []string{"28-tripped"}, p.tokens, "so the trip stays remembered")

	notify(EventDetails{Command: "cast", Noun: "conviction-spike"})
	require.Equal(t, "tripped", p.step())
	require.Empty(t, p.tokens)
	require.Contains(t, lastSay(ctx), "Type flee")
}

// Every Proving lesson done before its step: they count in step order, in one
// burst, and the last thing Dewey says asks for the flee.
func TestQuest28Early_EveryProvingLessonDoneEarly(t *testing.T) {
	e, p, ctx := newQuest28EarlyWalk(t, "proving_prompt", 6262)
	in := func(event string, d EventDetails) { d.UserId, d.RoomId = 1, 6262; e.Notify(event, d, p, ctx) }

	// Last lesson first, so each is early until the warcry.
	in("command", EventDetails{Command: "trip"})
	in("command", EventDetails{Command: "cast", Noun: "conviction-spike"})
	in("command", EventDetails{Command: "attack", MobId: 9614, TargetKind: "mob"})
	in("command", EventDetails{Command: "consider", MobId: 9614, TargetKind: "mob"})
	in("command_issued", EventDetails{Command: "cooldowns"})
	in("command_issued", EventDetails{Command: "conditions"})
	require.Equal(t, "proving_prompt", p.step(), "nothing counts before the warcry")
	require.Len(t, p.tokens, 6)

	in("command", EventDetails{Command: "warcry"})
	require.Equal(t, "tripped", p.step())
	require.Empty(t, p.tokens)

	// Each lesson's npc_say, warcry to trip, in step order; the last line of
	// each names the next lesson. The YAML's folded double-quoted lines read
	// as single spaces, so "Type\n    cast spike." is "Type cast spike.".
	require.Len(t, ctx.npcSays, 7, "one npc_say per lesson, warcry to trip")
	for i, want := range []string{"conditions to see yours", "what is resting", "Type consider effigy",
		"Type attack effigy", "Type cast spike", "Type trip", "Type flee"} {
		lines := ctx.npcSays[i].Lines
		last := lines[len(lines)-1].Text
		require.True(t, strings.Contains(last, want), "say %d ends %q, want it to name %q", i, last, want)
	}
	require.Contains(t, lastSay(ctx), "Type flee")
}

// A non-fight lesson: say before the speaking room counts on arrival there.
func TestQuest28Early_SayBeforeTheSpeakingRoom(t *testing.T) {
	e, p, ctx := newQuest28EarlyWalk(t, "helped", 6260)
	e.Notify("command", EventDetails{UserId: 1, RoomId: 6260, Command: "say"}, p, ctx)
	require.Equal(t, "helped", p.step())
	require.Equal(t, []string{"28-said"}, p.tokens)

	p.roomId = 6261
	e.Notify("room_enter", EventDetails{UserId: 1, RoomId: 6261}, p, ctx)
	require.Equal(t, "said", p.step(), "the say counted as the speaking lesson opened")
}

// look hands typed (or the highlighted word tapped) before a bare look: the
// look_at comes first, is not open yet and is remembered, the look itself
// then counts the look lesson, and the hands lesson counts with it. One look,
// two lessons, in the same event order the game raises them. The look has
// just printed the hands noun's text, so the hands lesson's actor paragraph
// (the same text) is left out (owner ruling 2026-12-09); Dewey's lines for
// both lessons still play.
func TestQuest28Early_LookHandsBeforeTheBareLook(t *testing.T) {
	e, p, ctx := newQuest28EarlyWalk(t, "hinted", 6258)
	hands := ""
	for _, tr := range loadQuest28(t).Triggers {
		if tr.Event == "look_at" && tr.Noun == "hands" {
			for _, a := range tr.Actions {
				if a.SendText != "" {
					hands = a.SendText
				}
			}
		}
	}
	require.NotEmpty(t, hands, "premise: the hands lesson has an actor paragraph")

	turn := util.GetTurnCount()
	lookHands := EventDetails{UserId: 1, RoomId: 6258, Noun: "hands", RoomNoun: "hands"}
	require.False(t, e.Notify("look_at", lookHands, p, ctx).Handled, "not open yet, so the look goes on")
	require.Equal(t, []string{"28-examined"}, p.tokens)

	e.Notify("command_issued", EventDetails{UserId: 1, RoomId: 6258, Command: "look", Noun: "hands", RoomNoun: "hands"}, p, ctx)
	require.Equal(t, turn, util.GetTurnCount(), "premise: one command, one turn")
	require.Equal(t, "examined", p.step(), "the look lesson and the hands lesson both counted")
	require.Empty(t, p.tokens)
	require.NotContains(t, ctx.sentTexts, hands, "the player just read the hands text")
	require.Len(t, ctx.npcSays, 2, "Dewey speaks for both lessons")
	require.Contains(t, ctx.npcSays[0].Lines[len(ctx.npcSays[0].Lines)-1].Text, "Type look hands")
	require.Contains(t, lastSay(ctx), "Type look stone", "Dewey's last line is the live lesson")
}

// The flee, the talk lesson and look dewey never count early: look hands is
// the one opted-in trigger for 28-examined. Neither does hint: it needs only
// 28-start, so it can never come early (the loader refuses it).
func TestQuest28Early_WhatDoesNotOptIn(t *testing.T) {
	q := loadQuest28(t)
	for _, tr := range q.Triggers {
		if tr.Command == "flee" || tr.Command == "hint" || tr.Event == "topic_heard" || tr.Event == "item_gain" ||
			tr.Event == "room_enter" || (tr.Command == "look" && tr.Mob == 9491) {
			require.False(t, tr.CountsEarly, "%s %s%s must not count early", tr.Event, tr.Command, tr.Noun)
		}
	}
	// Which triggers do opt in is pinned by TestEarlyShipped_WhoOptsIn.
}
