package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/stretchr/testify/require"
)

func TestGo_FirstVisitFullRevisitBriefAndExplicitLookFull(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	useDogmudTemplates(t)
	user, start := getTestUserAndRoom(t)

	// Find a connected neighbor room from start.
	var dir, backDir string
	var dest *rooms.Room
	for d, ex := range start.Exits {
		if r := rooms.LoadRoom(ex.RoomId); r != nil {
			dir, dest = d, r
			for bd, bex := range r.Exits {
				if bex.RoomId == start.RoomId {
					backDir = bd
					break
				}
			}
			break
		}
	}
	require.NotNil(t, dest, "fixture start room must have a neighbor")
	require.NotEmpty(t, backDir, "neighbor must exit back to start")

	origDesc := dest.Description
	dest.Description = `North sentence one. North sentence two should hide in brief.`
	t.Cleanup(func() { dest.Description = origDesc })

	const phoneConn uint64 = 98820
	connections.RegisterTestWebsocketConnection(phoneConn)
	t.Cleanup(func() { connections.UnregisterTestConnection(phoneConn) })
	connections.UpdateClientSettings(phoneConn, func(cs *connections.ClientSettings) {
		cs.Display.ScreenWidth = 38
	})
	prevBrief := user.BriefMode
	t.Cleanup(func() { user.BriefMode = prevBrief })

	// Force brief mode on via account setting (testing both Go brief path and
	// explicit override; Stage 2 matrix already verifies auto -> phone).
	user.BriefMode = `on`
	delete(user.Character.VisitedRooms, dest.Zone)

	// 1. First visit to dest: brief prose, omits Zone and "You head ...", AND still marks room mapped (#782).
	events.DrainQueuedMessagesForTest(user.UserId)
	handled, err := Go(dir, user, start, 0)
	require.NoError(t, err)
	require.True(t, handled)
	out := drainedText(user)
	require.Contains(t, out, `North sentence one.`)
	require.NotContains(t, out, `North sentence two should hide in brief.`, "first visit shows brief prose when brief mode is active")
	require.NotContains(t, out, `You head `, "brief walking omits 'You head ...' chrome")
	if dest.Zone != `` {
		require.NotContains(t, out, `[`+dest.Zone+`]`, "brief walking omits [Zone] title suffix")
	}
	require.True(t, user.Character.HasVisitedRoom(dest.Zone, dest.RoomId), "first visit still marks room mapped")

	// Step back to start.
	handled, err = Go(backDir, user, dest, 0)
	require.NoError(t, err)
	require.True(t, handled)
	events.DrainQueuedMessagesForTest(user.UserId)

	// 2. Revisit to dest: brief (first sentence only), still omits "You head ...".
	handled, err = Go(dir, user, start, 0)
	require.NoError(t, err)
	require.True(t, handled)
	out = drainedText(user)
	require.Contains(t, out, `North sentence one.`)
	require.NotContains(t, out, `North sentence two should hide in brief.`, "revisit shows brief first sentence only")
	require.NotContains(t, out, `You head `, "brief revisit omits 'You head ...' chrome")

	// 3. Explicit Look always shows full prose and [Zone].
	handled, err = Look(``, user, dest, 0)
	require.NoError(t, err)
	require.True(t, handled)
	out = drainedText(user)
	require.Contains(t, out, `North sentence two should hide in brief.`, "explicit look always shows full prose")
	if dest.Zone != `` {
		require.Contains(t, out, `[`+dest.Zone+`]`, "explicit look keeps [Zone]")
	}

	// 4. Explicit `brief off` shows full prose, "You head ...", and [Zone] on walking.
	user.BriefMode = `off`
	handled, err = Go(backDir, user, dest, 0)
	require.NoError(t, err)
	require.True(t, handled)
	events.DrainQueuedMessagesForTest(user.UserId)
	handled, err = Go(dir, user, start, 0)
	require.NoError(t, err)
	require.True(t, handled)
	out = drainedText(user)
	require.Contains(t, out, `North sentence two should hide in brief.`, "brief off shows full prose on walk")
	require.Contains(t, out, `You head `, "brief off restores 'You head ...' chrome")
	if dest.Zone != `` {
		require.Contains(t, out, `[`+dest.Zone+`]`, "brief off restores [Zone]")
	}
}

func TestGo_DarkRevisitStillShowsDarkRefusal(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	useDogmudTemplates(t)
	user, start := getTestUserAndRoom(t)

	var dir string
	var dest *rooms.Room
	for d, ex := range start.Exits {
		if r := rooms.LoadRoom(ex.RoomId); r != nil {
			dir, dest = d, r
			break
		}
	}
	require.NotNil(t, dest)
	origDesc := dest.Description
	dest.Description = `Secret cellar first sentence. Secret cellar second sentence.`
	t.Cleanup(func() { dest.Description = origDesc })
	darkenRoom(t, dest)

	prevBrief := user.BriefMode
	user.BriefMode = `on`
	t.Cleanup(func() { user.BriefMode = prevBrief })
	user.Character.MarkRoomVisited(dest.Zone, dest.RoomId)

	events.DrainQueuedMessagesForTest(user.UserId)
	handled, err := Go(dir, user, start, 0)
	require.NoError(t, err)
	require.True(t, handled)
	out := drainedText(user)
	require.NotContains(t, out, `Secret cellar first sentence.`, "dark revisit must never leak brief prose")
	require.Contains(t, out, `It is too dark to see.`)
}
