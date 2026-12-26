package templates

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/stretchr/testify/require"
)

func TestWrapTextAndSplitstringRemoved(t *testing.T) {
	// splitstring must no longer be registered (#1012).
	_, exists := funcMap[`splitstring`]
	require.False(t, exists, "splitstring template function must be retired in favor of wraptext")

	// wraptext works with 2 args (no prefix) and 3 args (with continuation prefix).
	out, err := ProcessText(`{{ wraptext . 11 }}`, `alpha beta gamma delta`)
	require.NoError(t, err)
	require.Equal(t, "alpha beta\ngamma delta", out)

	outPref, err := ProcessText(`{{ wraptext . 11 "  " }}`, `alpha beta gamma delta`)
	require.NoError(t, err)
	require.Equal(t, "alpha beta\n  gamma delta", outPref)

	// No shipped template may reference splitstring.
	for _, root := range []string{
		filepath.Join(`..`, `..`, `_datafiles`, `world`, `default`, `templates`),
		filepath.Join(`..`, `..`, `_datafiles`, `world`, `dogmud`, `templates`),
	} {
		if _, err := os.Stat(root); err != nil {
			continue
		}
		err := util.WalkDirTolerant(root, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || filepath.Ext(path) != `.template` {
				return err
			}
			raw, rerr := os.ReadFile(path)
			if rerr != nil {
				return rerr
			}
			require.NotContains(t, strings.ToLower(string(raw)), `splitstring`, "template %s must use wraptext instead of splitstring", path)
			return nil
		})
		require.NoError(t, err)
	}
}
