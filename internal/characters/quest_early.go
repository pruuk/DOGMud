package characters

import (
	"slices"
	"strconv"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/quests"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// QuestEarly holds the step tokens of actions a player did before their step
// opened, for triggers that count early (questengine/early.go). The quest
// engine remembers and forgets through these methods; the quest paths below
// clear a quest's tokens when its run ends. questEarlyAt, unsaved, holds the
// game turn each token was remembered in, so the engine can tell an action
// counted in the same command it was typed in (RememberedEarlyAt); every path
// that drops or renames a token drops or moves its turn too.

// RememberEarly records token, once, and the turn it was remembered in.
func (c *Character) RememberEarly(token string) {
	if !slices.Contains(c.QuestEarly, token) {
		c.QuestEarly = append(c.QuestEarly, token)
	}
	if c.questEarlyAt == nil {
		c.questEarlyAt = map[string]uint64{}
	}
	c.questEarlyAt[token] = util.GetTurnCount()
}

// RemembersEarly reports whether token is remembered.
func (c *Character) RemembersEarly(token string) bool {
	return slices.Contains(c.QuestEarly, token)
}

// RememberedEarlyAt is the game turn token was remembered in, or 0 when it is
// not remembered or was remembered before the character was loaded (the turn
// is not saved).
func (c *Character) RememberedEarlyAt(token string) uint64 {
	return c.questEarlyAt[token]
}

// ForgetEarly drops token.
func (c *Character) ForgetEarly(token string) {
	c.dropQuestEarly(func(t string) bool { return t == token })
}

// clearQuestEarly drops every token of questId: the run they belong to is
// over (end reached, or the quest removed). A shelve keeps them.
func (c *Character) clearQuestEarly(questId int) {
	prefix := strconv.Itoa(questId) + "-"
	c.dropQuestEarly(func(t string) bool { return strings.HasPrefix(t, prefix) })
}

// DropDeletedQuestEarly drops the remembered tokens of quests that no longer
// exist, as the step migration (users.migrateQuestSteps) drops their
// progress and shelf entries, and reports whether it dropped any. It reads
// quests.GetQuestById, not GetQuest, for the same reason that migration does:
// a live quest's token is never dropped here.
func (c *Character) DropDeletedQuestEarly() bool {
	before := len(c.QuestEarly)
	c.dropQuestEarly(func(t string) bool {
		qid, _ := quests.TokenToParts(t)
		return quests.GetQuestById(qid) == nil
	})
	return len(c.QuestEarly) != before
}

// dropQuestEarly drops every remembered token drop reports, with its turn.
func (c *Character) dropQuestEarly(drop func(token string) bool) {
	c.QuestEarly = slices.DeleteFunc(c.QuestEarly, drop)
	for t := range c.questEarlyAt {
		if drop(t) {
			delete(c.questEarlyAt, t)
		}
	}
	if len(c.QuestEarly) == 0 {
		c.QuestEarly = nil
	}
}

// renameQuestEarly moves remembered tokens through the step-id manifest's
// renames, as RenameQuestSteps moves progress and the shelf. Two old tokens
// renamed to one new token leave it once, at the later turn.
func (c *Character) renameQuestEarly(renames map[string]string) {
	if len(renames) == 0 || len(c.QuestEarly) == 0 {
		return
	}
	seen := map[string]bool{}
	renamed := c.QuestEarly[:0]
	var at map[string]uint64
	for _, tok := range c.QuestEarly {
		n := renamedToken(tok, renames)
		if turn, ok := c.questEarlyAt[tok]; ok {
			if at == nil {
				at = map[string]uint64{}
			}
			at[n] = max(at[n], turn)
		}
		if !seen[n] {
			seen[n] = true
			renamed = append(renamed, n)
		}
	}
	c.QuestEarly = renamed
	c.questEarlyAt = at
}
