package characters

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// renameQuestSteps follows rename chains and ignores a rename that changes
// the quest. Pinned before the helper was shared with QuestEarly.
func TestRenameQuestSteps_Chains(t *testing.T) {
	renames := map[string]string{
		"28-a": "28-b", "28-b": "28-c", // two hops
		"28-x": "28-y", "28-y": "28-x", // a cycle
		"31-old": "32-new",               // into another quest
		"33-p":   "34-q", "34-q": "33-r", // out and back
	}
	progress := map[int]string{28: "a", 31: "old", 33: "p"}
	renameQuestSteps(progress, renames)
	require.Equal(t, map[int]string{28: "c", 31: "old", 33: "r"}, progress)

	cyc := map[int]string{28: "x"}
	renameQuestSteps(cyc, renames)
	// A cycle stops after len(renames) hops: seven renames, so x takes seven
	// hops (x>y>x>y>x>y>x>y) and ends on y.
	require.Len(t, renames, 7, "premise: the hop count below")
	require.Equal(t, "y", cyc[28], "a cycle stops after len(renames) hops")
}
