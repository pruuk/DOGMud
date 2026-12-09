package questloop

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/quests"
	"github.com/stretchr/testify/require"
)

// earlyWorld is goodWorld (quest 53) plus an opted-in squatter kill that
// waits on 53-firstkill, and the given external grant.
func earlyWorld(x ExternalGrant) World {
	w := goodWorld()
	q := w.Quests[0]
	q.Triggers = append(q.Triggers, quests.TriggerDef{
		Event: "mob_death", Mob: 9111, CountsEarly: true,
		Conditions: quests.Conditions{Has: []string{"53-firstkill"}},
		Actions:    []quests.ActionDef{{Grant: "53-end"}},
	})
	w.External = append(w.External, x)
	return w
}

func earlyFindings(fs []Finding) []Finding {
	var out []Finding
	for _, f := range fs {
		if f.Rule == "early-after-tree" {
			out = append(out, f)
		}
	}
	return out
}

// A tree's grant runs no step start, so a remembered kill waiting on the
// step it grants would never count. One finding, keyed by the trigger.
func TestEarlyAfterTree_ATreeGrantedStep(t *testing.T) {
	got := earlyFindings(Validate(earlyWorld(ExternalGrant{
		Where: "mob 9112 tree grant_quest 53-firstkill", Token: "53-firstkill", MobId: 9112})))
	require.Len(t, got, 1, "%v", got)
	require.Contains(t, got[0].Where, "mob_death mob=9111")
	require.Contains(t, got[0].Msg, "mob 9112 tree grant_quest 53-firstkill")
}

// An item questtoken runs a step start (QuestUpdate without PreGranted), so
// it is not a finding.
func TestEarlyAfterTree_AnItemGrantIsFine(t *testing.T) {
	require.Empty(t, earlyFindings(Validate(earlyWorld(ExternalGrant{
		Where: "item 40035 questtoken", Token: "53-firstkill", ItemId: 40035}))))
}

// A trigger that does not count early remembers nothing, so a tree grant of
// the step it waits on is not a finding.
func TestEarlyAfterTree_NotOptedInIsFine(t *testing.T) {
	w := earlyWorld(ExternalGrant{Where: "mob 9112 tree grant_quest 53-firstkill", Token: "53-firstkill", MobId: 9112})
	q := w.Quests[0]
	q.Triggers[len(q.Triggers)-1].CountsEarly = false
	require.Empty(t, earlyFindings(Validate(w)))
}

// A tree grant of a step the opted-in trigger does not wait on is not a
// finding.
func TestEarlyAfterTree_ATreeGrantOfAnotherStepIsFine(t *testing.T) {
	require.Empty(t, earlyFindings(Validate(earlyWorld(ExternalGrant{
		Where: "mob 9112 tree grant_quest 53-end", Token: "53-end", MobId: 9112}))))
}
