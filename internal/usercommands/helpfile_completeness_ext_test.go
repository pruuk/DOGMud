package usercommands_test

import (
	"github.com/GoMudEngine/GoMud/internal/usercommands"
	"github.com/GoMudEngine/GoMud/modules/aicompanion"
)

// The AI companion registers its player commands from one table, which
// TestHelpFileCompleteness_ModuleCommands cannot read from source. It reads
// the same table here. The module imports usercommands, so only this
// external test package can import it.
func init() {
	usercommands.ModulePlayerCommandNames[`aicompanion`] = aicompanion.PlayerCommandNames
}
