package usercommands

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func craftSource(t *testing.T) string {
	t.Helper()
	_, thisFile, _, _ := runtime.Caller(0)
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(thisFile), "craft.go"))
	require.NoError(t, err)
	return string(raw)
}

// funcBody returns the source of the named func, bounded so a later function
// cannot leak into the match.
func funcBody(t *testing.T, src, decl string) string {
	t.Helper()
	start := strings.Index(src, decl)
	require.NotEqual(t, -1, start, "%s not found; this guard has gone stale", decl)
	rest := src[start+len(decl):]
	end := strings.Index(rest, "\nfunc ")
	if end == -1 {
		return src[start:]
	}
	return src[start : start+len(decl)+end]
}

// ⚠️ THE GENERAL INVARIANT, not just the enchanting case.
//
// Craft() resolves a recipe, runs pre-prompt validation / interactive material
// selection, pulls chosen materials from storage, and then dispatches down
// either craftEnchanting or actions.InitiateCraftWithChoices. Neither dispatch
// may sit above the storage pull, and a failed storage pull (e.g. encumbrance
// or mid-prompt material loss) must abort before any dispatch runs.
func TestCraft_NothingDispatchesBeforeTheStoragePull(t *testing.T) {
	body := funcBody(t, craftSource(t), "func Craft(")

	resolve := strings.Index(body, "resolveCraftInputForMenu(")
	pull := strings.Index(body, "ensureComponentsFromStorageWithChoices(")
	require.NotEqual(t, -1, resolve, "recipe resolution vanished from Craft()")
	require.NotEqual(t, -1, pull, "the storage pull vanished from Craft()")
	require.Less(t, resolve, pull, "the pull must come after recipe resolution")

	beforePull := body[:pull]
	for _, dispatch := range []string{
		"craftEnchanting(",
		"actions.InitiateCraft(",
		"actions.InitiateCraftWithChoices(",
	} {
		assert.NotContains(t, beforePull, dispatch,
			"%s must never appear before ensureComponentsFromStorageWithChoices", dispatch)
	}
}

// The pull must stay ahead of every known ingredient-checking dispatch, and
// a false return from the storage pull must abort before dispatching.
func TestCraft_StoragePullPrecedesEveryDispatch(t *testing.T) {
	body := funcBody(t, craftSource(t), "func Craft(")
	pull := strings.Index(body, "if !ensureComponentsFromStorageWithChoices(")
	require.NotEqual(t, -1, pull, "Craft() must check the bool return of ensureComponentsFromStorageWithChoices and abort on failure")

	for _, dispatch := range []string{
		"craftEnchanting(",                  // runs its own HasIngredientsWithChoices
		"actions.InitiateCraftWithChoices(", // runs its own HasIngredientsWithChoices
	} {
		at := strings.Index(body, dispatch)
		require.NotEqual(t, -1, at, "dispatch %s not found; guard is stale", dispatch)
		assert.Less(t, pull, at, "%s must dispatch AFTER the storage pull", dispatch)
	}
}

// The exclusion that made the recipe list agree with the old broken behaviour.
// With the pull reordered, claiming an enchant is impossible would be a lie.
func TestStorageCompletable_NoLongerExcludesEnchanting(t *testing.T) {
	body := funcBody(t, craftSource(t), "func storageCompletable(")
	assert.NotContains(t, body, "IsEnchantingRecipe",
		"storageCompletable must not exclude enchanting recipes any more; "+
			"they pull from storage like everything else")
}
