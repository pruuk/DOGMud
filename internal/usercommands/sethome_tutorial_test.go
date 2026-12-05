package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/stretchr/testify/require"
)

// O23: the tutorial is never offered as a home to choose. sethome lists no
// tutorial key, and refuses one typed with the unknown-location line.
func TestSetHome_NeverOffersTheTutorial(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	orig := user.Character.GetSetting("home")
	t.Cleanup(func() { user.Character.SetSetting("home", orig) })
	require.NotEmpty(t, characters.TutorialHomeKey)

	events.DrainQueuedMessagesForTest(user.UserId)
	_, err := SetHome("", user, room, 0)
	require.NoError(t, err)
	list := sentTo(user)
	require.Contains(t, list, "sethome thornwall", "premise: the list names the homes")
	require.NotContains(t, list, "sethome "+characters.TutorialHomeKey, "the tutorial is never offered")

	_, err = SetHome(characters.TutorialHomeKey, user, room, 0)
	require.NoError(t, err)
	require.Contains(t, sentTo(user), `Unknown location "`+characters.TutorialHomeKey+`"`)
	require.NotEqual(t, characters.TutorialHomeKey, user.Character.GetSetting("home"), "sethome tutorial sets nothing")
}
