package characters

import (
	"slices"
	"strconv"
	"strings"
)

// QuestEarly holds the step tokens of actions a player did before their step
// opened, for triggers that count early (questengine/early.go). The quest
// engine remembers and forgets through these methods; the quest paths below
// clear a quest's tokens when its run ends.

// RememberEarly records token, once.
func (c *Character) RememberEarly(token string) {
	if !slices.Contains(c.QuestEarly, token) {
		c.QuestEarly = append(c.QuestEarly, token)
	}
}

// RemembersEarly reports whether token is remembered.
func (c *Character) RemembersEarly(token string) bool {
	return slices.Contains(c.QuestEarly, token)
}

// ForgetEarly drops token.
func (c *Character) ForgetEarly(token string) {
	c.QuestEarly = slices.DeleteFunc(c.QuestEarly, func(t string) bool { return t == token })
	if len(c.QuestEarly) == 0 {
		c.QuestEarly = nil
	}
}

// clearQuestEarly drops every token of questId: the run they belong to is
// over (end reached, or the quest removed). A shelve keeps them.
func (c *Character) clearQuestEarly(questId int) {
	prefix := strconv.Itoa(questId) + "-"
	c.QuestEarly = slices.DeleteFunc(c.QuestEarly, func(t string) bool { return strings.HasPrefix(t, prefix) })
	if len(c.QuestEarly) == 0 {
		c.QuestEarly = nil
	}
}

// renameQuestEarly moves remembered tokens through the step-id manifest's
// renames, as RenameQuestSteps moves progress and the shelf. Two old tokens
// renamed to one new token leave it once.
func (c *Character) renameQuestEarly(renames map[string]string) {
	if len(renames) == 0 || len(c.QuestEarly) == 0 {
		return
	}
	seen := map[string]bool{}
	renamed := c.QuestEarly[:0]
	for _, tok := range c.QuestEarly {
		n := renamedToken(tok, renames)
		if !seen[n] {
			seen[n] = true
			renamed = append(renamed, n)
		}
	}
	c.QuestEarly = renamed
}
