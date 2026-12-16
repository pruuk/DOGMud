package usercommands

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/stretchr/testify/require"
)

func setFollowers(t *testing.T, uid int, word string) map[int]string {
	t.Helper()
	_, err := TryCommand("set", strings.TrimSpace("followers "+word), uid, events.CmdTyped)
	require.NoError(t, err)
	return pump(t)
}

func TestFollowersSetting_OffOnAndBare(t *testing.T) {
	alice, _, _ := followEngineScene(t)
	require.False(t, alice.Character.FollowersAreOff(), "the zero value is on")

	told := setFollowers(t, 1, "off")
	require.True(t, alice.Character.FollowersAreOff())
	require.Contains(t, told[1], "Followers toggled")
	require.Contains(t, told[1], "OFF")

	told = setFollowers(t, 1, "off")
	require.True(t, alice.Character.FollowersAreOff())
	require.Contains(t, told[1], "Followers are already") // question 1, answer A

	told = setFollowers(t, 1, "")
	require.False(t, alice.Character.FollowersAreOff(), "bare toggles")
	require.Contains(t, told[1], "ON")

	told = setFollowers(t, 1, "maybe")
	require.False(t, alice.Character.FollowersAreOff(), "an unknown word changes nothing")
	require.Contains(t, told[1], "set followers on")
}

func TestFollowersSetting_TheSetScreenShowsTheRow(t *testing.T) {
	alice, _, _ := followEngineScene(t)
	_, err := TryCommand("set", "", 1, events.CmdTyped)
	require.NoError(t, err)
	require.Contains(t, setScreenEscRE.ReplaceAllString(pump(t)[1], ""), "followers: ON")
	alice.Character.FollowersOff = true
	_, err = TryCommand("set", "", 1, events.CmdTyped)
	require.NoError(t, err)
	require.Contains(t, setScreenEscRE.ReplaceAllString(pump(t)[1], ""), "followers: OFF")
}
