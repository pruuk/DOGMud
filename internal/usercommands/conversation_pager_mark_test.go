package usercommands

import (
	"fmt"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/conversation"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/pager"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// #842: everything talk sends the player (the NPC's words, the hints, the
// menu) is queued inside the reply window, so the pager holds all of it and
// nothing arrives ahead of page one.
func TestTalk_EveryLineToThePlayerIsTheReply(t *testing.T) {
	user, mob, cleanup := fixtureWith(t, crierYAML())
	defer cleanup()
	events.DrainAllQueuedEventsForTest()
	defer events.DrainAllQueuedEventsForTest()

	events.OpenReply(user.UserId)
	conversation.Talk(user, mustRoom(t, user), mob)
	events.CloseReply(user.UserId)

	msgs := events.DrainQueuedMessageEventsForTest(user.UserId)
	require.NotEmpty(t, msgs)
	var all strings.Builder
	for _, m := range msgs {
		require.True(t, m.Reply, "not marked: %q", m.Text)
		all.WriteString(m.Text)
	}
	require.Contains(t, all.String(), "Topic number 20", "the menu is among the marked lines")
	require.Contains(t, all.String(), "fresh as the morning", "the NPC's words are among the marked lines")
}

// crierYAML is a dialogue with an opener, a hint and 20 info topics: a talk
// list long enough to page at 10 rows.
func crierYAML() string {
	var b strings.Builder
	b.WriteString("mobid: 1\nzone: TestZone\nopener:\n  text: \"Crier's news, fresh as the morning.\"\n  hints: \"Choose a line below.\"\ntopics:\n")
	for i := 1; i <= 20; i++ {
		fmt.Fprintf(&b, "  - key: t%d\n    kind: info\n    label: \"Topic number %d\"\n    text: \"Answer %d.\"\n", i, i, i)
	}
	return b.String()
}

// pageTalk runs talk as one typed line's reply and hands the reply to the
// pager as Message_SendMessage does (hooks), returning the text to write
// now: the whole reply, or page one with the rest waiting. The drain walks
// the queue's heap, not its delivery order, so a caller may read whether
// pages wait and what the menu does, never which line lands on which page.
func pageTalk(t *testing.T, user *users.UserRecord, mob *mobs.Mob) string {
	t.Helper()
	events.DrainAllQueuedEventsForTest()
	events.OpenReply(user.UserId)
	conversation.Talk(user, mustRoom(t, user), mob)
	events.CloseReply(user.UserId)
	for _, m := range events.DrainQueuedMessageEventsForTest(user.UserId) {
		user.HoldReply(m.Text, m.Units, m.Card)
	}
	return user.EndReply()
}

// Ruling 5: once a long talk reply has been read to its last page, Enter
// does nothing: the talk stays open and nothing is sent. Enter still turns
// every page first, since the pager reads a typed line before the menu
// (world.go processInput).
func TestTalk_AFullyShownTalkStaysOpen(t *testing.T) {
	user, mob, cleanup := fixtureWith(t, crierYAML())
	t.Cleanup(cleanup)
	t.Cleanup(func() { events.DrainAllQueuedEventsForTest() })
	user.PageSize = 10
	t.Cleanup(func() { user.PageSize = 0 })

	pageTalk(t, user, mob)
	require.True(t, user.PagesWaiting(), "premise: the reply pages at 10 rows")
	for range 10 {
		if _, consumed := user.RoutePagerInput(""); !consumed {
			break
		}
	}
	require.False(t, user.PagesWaiting(), "every page shown")

	_, consumed := user.RoutePagerInput("")
	require.False(t, consumed, "with no pages left Enter reaches the menu")
	require.True(t, user.RouteMenuInput("", true), "and the menu consumes it")
	require.True(t, user.HasOpenMenu(), "the talk stays open")
	require.Empty(t, events.DrainQueuedMessagesForTest(user.UserId), "nothing is sent")
}

// Plan 3f option A: talk's list reaches the pager with its keep-together
// units (users.OpenMenu, menu.RenderParts): a unit per entry, Leave
// included, adding up to the list's lines, and it is no card. Every other
// line of the reply is free text.
func TestTalk_TheListCarriesItsUnits(t *testing.T) {
	user, mob, cleanup := fixtureWith(t, crierYAML())
	t.Cleanup(cleanup)
	events.DrainAllQueuedEventsForTest()
	t.Cleanup(func() { events.DrainAllQueuedEventsForTest() })

	events.OpenReply(user.UserId)
	conversation.Talk(user, mustRoom(t, user), mob)
	events.CloseReply(user.UserId)

	lists := 0
	for _, m := range events.DrainQueuedMessageEventsForTest(user.UserId) {
		if m.Units == nil {
			require.NotContains(t, m.Text, "Talking with", "only the menu carries units")
			continue
		}
		lists++
		require.Contains(t, m.Text, "Topic number 20")
		require.Len(t, m.Units, 21, "20 topics and Leave")
		require.False(t, m.Card, "a talk list is no card")
		sum := 0
		for _, n := range m.Units {
			sum += n
		}
		require.Len(t, pager.Lines(m.Text), sum)
	}
	require.Equal(t, 1, lists)
}
