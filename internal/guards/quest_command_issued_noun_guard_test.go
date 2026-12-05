package guards

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/quests"
	yaml "gopkg.in/yaml.v2"
)

// O14 (owner, 2026-12-04): quests advance on the character's action, never
// on the words typed. A command_issued trigger with a noun matches the exact
// words after the verb, so a touch button (which sends a ref such as look #N
// or get !2:<uuid>) never moves it, and neither does a player who names the
// thing another way. A step keys on the action instead: command (aimed at a
// mob, item or player), item_gain, or look_at for a room word.

const commandIssuedNounLine = "O14: quests key on the action; use command, item_gain or look_at"

// commandIssuedNouns returns one "<file> trigger N: command_issued <cmd> noun
// <noun>" for each command_issued trigger with a noun in the quests under
// dir, and the number of bare command_issued triggers in quest 28.
func commandIssuedNouns(t *testing.T, dir string) (found []string, bare28 int) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var q struct {
			QuestId  int                 `yaml:"questid"`
			Triggers []quests.TriggerDef `yaml:"triggers"`
		}
		if err := yaml.Unmarshal(data, &q); err != nil {
			t.Fatalf("%s: %v", filepath.Base(path), err)
		}
		for i, tr := range q.Triggers {
			if tr.Event != "command_issued" {
				continue
			}
			if tr.Noun != "" {
				found = append(found, filepath.Base(path)+" trigger "+itoa(i)+": command_issued "+tr.Command+" noun "+tr.Noun)
			} else if q.QuestId == 28 {
				bare28++
			}
		}
	}
	return found, bare28
}

func TestQuestTriggers_CommandIssuedTakesNoNoun(t *testing.T) {
	found, bare28 := commandIssuedNouns(t, filepath.Join(repoRoot(t), "_datafiles", "world", "dogmud", "quests"))
	for _, f := range found {
		t.Errorf("%s: %s", f, commandIssuedNounLine)
	}
	// Quest 28's bare command_issued triggers (hint, look, status, skills,
	// spells, inventory, help, conditions, cooldowns): an empty or misread
	// scan cannot pass.
	if bare28 != 9 {
		t.Errorf("the scan saw %d bare command_issued triggers in quest 28, want 9; it may not be reading the quests", bare28)
	}
}
