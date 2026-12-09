package questloop

import (
	"fmt"

	"github.com/GoMudEngine/GoMud/internal/quests"
)

// ruleEarlyAfterTree: a counts_early trigger's remembered action counts at
// a step start of its quest. A behaviour tree's grant_quest sets its token
// itself and marks the event PreGranted, so no quest_granted and no step
// start follow it (HandleQuestUpdate). An opted-in trigger whose has names
// a step a tree gives would remember an action that never counts. An item
// questtoken does run a step start and is fine.
func ruleEarlyAfterTree(q *quests.Quest, g grants) []Finding {
	var out []Finding
	wheres := triggerWheres(q)
	for i := range q.Triggers {
		t := &q.Triggers[i]
		if !t.CountsEarly {
			continue
		}
		for _, h := range t.Conditions.Has {
			for _, w := range g[h] {
				if w.external == nil || w.external.ItemId != 0 {
					continue
				}
				out = append(out, Finding{Rule: "early-after-tree", QuestId: q.QuestId, Where: wheres[i],
					Msg: fmt.Sprintf("counts_early waits on %s, which %s gives with no step start; the remembered action would never count", h, w.where)})
			}
		}
	}
	return out
}
