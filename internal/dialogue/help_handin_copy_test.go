package dialogue

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	yaml "gopkg.in/yaml.v2"
)

var helpTagRe = regexp.MustCompile(`<[^>]+>`)

// helpParagraphs returns the help template's paragraphs as plain text, one
// line each.
func helpParagraphs(t *testing.T, name string) []string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "_datafiles", "world", "dogmud", "templates", "help", name+".template"))
	require.NoError(t, err)
	var out []string
	for p := range strings.SplitSeq(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n\n") {
		out = append(out, strings.Join(strings.Fields(helpTagRe.ReplaceAllString(p, "")), " "))
	}
	return out
}

func paragraphsWith(paras []string, word string) string {
	var hit []string
	for _, p := range paras {
		if strings.Contains(p, word) {
			hit = append(hit, p)
		}
	}
	return strings.Join(hit, "\n")
}

// TestHelp_HandInCopyMatchesTheTopics ties `help talk` and `help quests` to
// the shipped dialogue (playtest finding, #375). Some quest steps are
// reported through a marked info line ([*]), not a [?] hand-in line: Velk's
// protection notice for quest 10 is one. And a line that moves a quest on
// drops out of the list once its step is done (its questExcluded names its
// own grant), so "a heard line stays" is not the whole story. While such
// topics ship, each help file must say both.
func TestHelp_HandInCopyMatchesTheTopics(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", "_datafiles", "world", "dogmud", "dialogue", "*", "*.yaml"))
	require.NoError(t, err)
	require.NotEmpty(t, files, "the glob found no dialogue files, so the check below could not fire")

	markedStep, selfExcluding := "", ""
	for _, f := range files {
		data, err := os.ReadFile(f)
		require.NoError(t, err)
		var df DialogueFile
		if yaml.Unmarshal(data, &df) != nil {
			continue
		}
		for _, tp := range df.Topics {
			// A [*] step moves its quest by a token, by a quest flag the
			// quest's trigger reads (quest 72's q72_side), or by topic_heard
			// (Velk's protection_report, quest 10). The newcomer teaching
			// that once pinned this rule is a flag on quest 30 now, not a step.
			if tp.Kind == KindInfo && tp.Marked && (tp.GrantsQuest != "" || tp.SetsQuestFlag != nil) && markedStep == "" {
				markedStep = f + " " + tp.Key
			}
			for _, ex := range tp.QuestExcluded {
				if tp.GrantsQuest != "" && ex == tp.GrantsQuest && selfExcluding == "" {
					selfExcluding = f + " " + tp.Key
				}
			}
		}
	}
	require.NotEmpty(t, markedStep, "no shipped [*] quest-step topic: the copy rule below has nothing to pin")
	require.NotEmpty(t, selfExcluding, "no shipped topic hides itself after its step: the copy rule below has nothing to pin")

	for _, name := range []string{"talk", "quests"} {
		paras := helpParagraphs(t, name)
		// The paragraphs that say how a quest is handed in.
		handIn := paragraphsWith(paras, "hand")
		require.NotEmpty(t, handIn, "help %s has no hand-in paragraph", name)
		require.Contains(t, handIn, "[*]",
			"help %s says a quest is finished through [?] only; %s reports a step through a [*] line", name, markedStep)
	}
	talk := helpParagraphs(t, "talk")
	heard := paragraphsWith(talk, "already heard")
	require.Contains(t, heard, "goes away",
		"help talk says every heard line stays; %s drops out once its step is done", selfExcluding)
}

// Ruling 5 (owner 2026-11-30): `help talk` must not tell a player that Enter
// ends a conversation or declines an offer, and must say that Enter alone
// does nothing there.
func TestHelp_TalkSaysEnterDoesNotLeave(t *testing.T) {
	talk := strings.Join(helpParagraphs(t, "talk"), "\n")
	require.Contains(t, talk, "Leave", "premise: the paragraphs were read")
	require.NotContains(t, talk, "Enter without typing anything, or choose")
	require.NotContains(t, talk, "Pressing Enter also means Leave")
	require.Contains(t, talk, "Pressing Enter without typing a number does nothing.")
}

// Plan 3f option A: `help talk` says what q does at each point (skip ahead
// to the list, then skip the rest of it, and with nothing waiting the
// quests alias) and that Enter brings back a list q cut short (C87).
func TestHelp_TalkSaysWhenQSkips(t *testing.T) {
	talk := strings.Join(helpParagraphs(t, "talk"), "\n")
	require.Contains(t, talk, "Once the list is on your screen, q skips the rest of the list instead.")
	require.Contains(t, talk, "When nothing is waiting, q opens your quest log")
	require.Contains(t, talk, "press Enter once to see the whole list again")
}
