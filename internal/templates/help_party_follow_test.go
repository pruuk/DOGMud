package templates

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v2"
)

var followHelpTag = regexp.MustCompile(`</?ansi[^>]*>`)

func TestHelpFollow_LinksToHelpParty(t *testing.T) {
	useU8DataFiles(t)
	rendered := processU8Help(t, "help/follow")
	assert.Contains(t, u8HelpCrossReferenceTopics(rendered), "party")
	require.NoError(t, validateU8HelpCrossReferences("help/follow", rendered))
}

func TestHelpFollow_CoversTheRulesAndWraps(t *testing.T) {
	b, err := os.ReadFile("../../_datafiles/world/dogmud/templates/help/follow.template")
	require.NoError(t, err)
	visible := followHelpTag.ReplaceAllString(string(b), "")
	for _, want := range []string{"follow stop", "follow lose", "party leader", "carry a light", "carry none", "you still follow", "as soon as you can"} {
		assert.Contains(t, visible, want)
	}
	assert.NotContains(t, visible, "ends then", "a follow no longer ends when you lose sight (owner 2026-12-15)")
	for i, line := range strings.Split(visible, "\n") {
		assert.LessOrEqual(t, len([]rune(line)), 80, "line %d is wider than 80 columns: %q", i+1, line)
	}
	assert.NotRegexp(t, `[\x{2013}\x{2014}]`, visible, "no em or en dashes in player copy")
}

func TestHelpFollow_IsInTheHelpIndex(t *testing.T) {
	b, err := os.ReadFile("../../_datafiles/world/dogmud/keywords.yaml")
	require.NoError(t, err)
	var kw struct {
		Help map[string]map[string][]string `yaml:"help"`
	}
	require.NoError(t, yaml.Unmarshal(b, &kw))
	assert.Contains(t, kw.Help["command"]["party"], "follow")
}

// Owner 2026-10-17: `help party` and `help follow` link to each other.
// The follow topic ships from the world help
// (templates/help/follow.template); TestHelpFollow_* below check it.
func TestHelpParty_LinksToHelpFollow(t *testing.T) {
	useU8DataFiles(t)
	rendered := processU8Help(t, "help/party")
	assert.Contains(t, u8HelpCrossReferenceTopics(rendered), "follow", "help party has a See also: help follow")
	require.NoError(t, validateU8HelpCrossReferences("help/party", rendered))
}
