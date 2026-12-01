package conversation

import (
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/dialogue"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/stretchr/testify/require"
)

// Enter never leaves a talk (owner ruling 2026-11-30), so every game menu
// sets NoEnter. Game menus are opened only through UserRecord.OpenMenu, and
// its production callers are in talk.go: the talk list and the two cards.
func TestGameMenusSetNoEnter(t *testing.T) {
	require.True(t, cardMenu("Accept").NoEnter, "the offer and hand-in cards")
	talk := (&dialogue.DialogueFile{}).Menu("Garve", &dialogue.PlayerState{})
	require.True(t, talk.NoEnter, "the talk list")
}

// A menu opened anywhere else is a new game menu: its author must decide on
// NoEnter, so this guard fails until the call is added here on purpose.
func TestOpenMenuCallersAreOnlyTalkGo(t *testing.T) {
	var found, elsewhere []string
	for _, root := range []string{"../../internal", "../../modules"} {
		err := util.WalkDirTolerant(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			src, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			for i, line := range strings.Split(string(src), "\n") {
				trim := strings.TrimSpace(line)
				if strings.HasPrefix(trim, "//") {
					continue
				}
				if !strings.Contains(line, ".OpenMenu(") {
					continue
				}
				where := filepath.ToSlash(path) + ":" + strconv.Itoa(i+1)
				if filepath.ToSlash(path) == "../../internal/conversation/talk.go" {
					found = append(found, where)
				} else {
					elsewhere = append(elsewhere, where)
				}
			}
			return nil
		})
		require.NoError(t, err)
	}
	// The grep can match: it finds the three known calls.
	require.Len(t, found, 3, "talk.go opens the talk list and two cards: %v", found)
	require.Empty(t, elsewhere, "a new game menu must set NoEnter, then be added to this guard")
}
