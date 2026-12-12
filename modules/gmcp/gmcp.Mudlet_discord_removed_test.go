package gmcp

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/plugins"
	"github.com/stretchr/testify/require"
)

// Owner 2026-12-12 ("We don't actually have a discord. That is a holdover
// from GoMud."): the Mudlet module registers no discord command and ships
// no help page for it. The premise shows the same lookups find the module's
// other commands, so an empty answer means the command is gone.
func TestDiscord_PlayersCannotTypeIt(t *testing.T) {
	pending := plugins.PendingUserCommands()
	require.Contains(t, pending, "checkclient", "premise: the Mudlet module's commands are registered")
	require.NotContains(t, pending, "discord")

	_, err := files.Open("files/datafiles/templates/help/checkclient.template")
	require.NoError(t, err, "premise: the module's help pages are embedded here")
	_, err = files.Open("files/datafiles/templates/help/discord.template")
	require.Error(t, err, "no discord help page")
}
