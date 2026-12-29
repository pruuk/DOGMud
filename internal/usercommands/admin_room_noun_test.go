package usercommands

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v2"
)

func TestAdminRoomNoun_DeletePersistsRoomTemplate(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	admin, baseRoom := getTestUserAndRoom(t)
	oldRole := admin.Role
	admin.Role = users.RoleAdmin
	t.Cleanup(func() { admin.Role = oldRole })

	tmpData := t.TempDir()
	prevDataFiles := configs.GetFilePathsConfig().DataFiles.String()
	configs.AddOverlayOverrides(map[string]any{"FilePaths.DataFiles": tmpData})
	t.Cleanup(func() {
		configs.AddOverlayOverrides(map[string]any{"FilePaths.DataFiles": prevDataFiles})
	})

	room := &rooms.Room{
		RoomId:      999901,
		Zone:        baseRoom.Zone,
		Title:       "Test Hall",
		Description: "A hall with a plaque and a statue.",
		Nouns: map[string]string{
			"plaque": "A brass plaque.",
			"statue": "A stone statue.",
		},
		NounLabels: map[string]string{
			"plaque": "plaque",
		},
	}

	roomFile := filepath.Join(tmpData, "rooms", room.Filepath())
	require.NoError(t, os.MkdirAll(filepath.Dir(roomFile), 0755))
	require.NoError(t, rooms.SaveRoomTemplate(*room))
	rawBefore, err := os.ReadFile(roomFile)
	require.NoError(t, err)
	require.Contains(t, string(rawBefore), "plaque:")

	events.DrainQueuedMessagesForTest(admin.UserId)
	handled, err := adminRoom_Noun([]string{"noun", "plaque"}, admin, room)
	require.NoError(t, err)
	require.True(t, handled)

	out := strings.Join(events.DrainQueuedMessagesForTest(admin.UserId), "\n")
	assert.Contains(t, out, "Noun deleted.")
	assert.NotContains(t, room.Nouns, "plaque")
	assert.NotContains(t, room.NounLabels, "plaque")
	assert.Contains(t, room.Nouns, "statue")

	rawAfter, err := os.ReadFile(roomFile)
	require.NoError(t, err)
	var saved rooms.Room
	require.NoError(t, yaml.Unmarshal(rawAfter, &saved))
	assert.NotContains(t, saved.Nouns, "plaque", "deleted noun must not remain in saved room YAML")
	assert.NotContains(t, saved.NounLabels, "plaque", "deleted noun label must not remain in saved room YAML")
	assert.Equal(t, "A stone statue.", saved.Nouns["statue"])
}
