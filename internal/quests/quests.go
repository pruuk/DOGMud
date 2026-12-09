package quests

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/GoMudEngine/GoMud/internal/fileloader"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/util"
)

const (
	QuestTokenSeparator = `-`
)

var (
	quests       map[int]*Quest = map[int]*Quest{}
	flagRegistry                = map[string][]string{}
)

type QuestFlagDef struct {
	Key         string   `yaml:"key" json:"key"`
	Values      []string `yaml:"values" json:"values"`
	Description string   `yaml:"description,omitempty" json:"description,omitempty"`
}

// QuestReward — every key is EXPLICITLY tagged with the key that has always
// bound it. The no-underscore keys are historical yaml.v2 tag-less binding
// (lowercased field name, no underscore handling), now pinned by tag; the
// snake_case five were tagged all along. This vocabulary is canonical — the
// 5c editor writer marshals exactly this. Keys are proven stable by the
// equivalence harness in unification_equivalence_test.go.
type QuestReward struct {
	QuestId     string `yaml:"questid,omitempty" json:"questid,omitempty"`         // new questId to give ( {id}-{step} format )
	Gold        int    `yaml:"gold,omitempty" json:"gold,omitempty"`               // zero or more gold to give
	ItemId      int    `yaml:"itemid,omitempty" json:"itemid,omitempty"`           // itemId to give
	ConditionId int    `yaml:"conditionid,omitempty" json:"conditionid,omitempty"` // conditionId to apply
	SkillInfo   string `yaml:"skillinfo,omitempty" json:"skillinfo,omitempty"`     // skill(s) to give, "skill:level[,skill:level]"
	StatInfo    string `yaml:"stat_info,omitempty" json:"stat_info,omitempty"`     // stat(s) to increase, "stat:amount[,...]"
	RecipeInfo  string `yaml:"recipe_info,omitempty" json:"recipe_info,omitempty"` // recipe(s) to grant, comma-separated recipe IDs
	ItemInfo    string `yaml:"item_info,omitempty" json:"item_info,omitempty"`     // item stockpile to grant, "itemid[:qty][,itemid[:qty]]"
	SpellId     string `yaml:"spellid,omitempty" json:"spellid,omitempty"`         // spell to teach on completion
	// The reward's two narrated lines carry the canonical role keys since
	// M4b-1: the completing player is the actor, the room watching them is the
	// observer. The json tag moves with the yaml one on purpose, so the quest
	// editor's wire, the file on disk and the engine all say the same word.
	PlayerMessage string `yaml:"actor,omitempty" json:"actor,omitempty"`
	RoomMessage   string `yaml:"observer,omitempty" json:"observer,omitempty"`
	RoomId        int    `yaml:"roomid,omitempty" json:"roomid,omitempty"` // roomId to move player to
	RepFaction    string `yaml:"rep_faction,omitempty" json:"rep_faction,omitempty"`
	RepAmount     int    `yaml:"rep_amount,omitempty" json:"rep_amount,omitempty"`
	// Summary replaces the generated reward line on the offer card
	// (RewardSummary). The loop validator's reward rule requires it to name
	// every item, recipe and spell paid unless Surprise is set (#375 P2).
	Summary  string `yaml:"summary,omitempty" json:"summary,omitempty"`
	Surprise bool   `yaml:"surprise,omitempty" json:"surprise,omitempty"`
}

// Quest is THE quest definition — the single parse of quest YAML (5c-pre
// unification). internal/questengine consumes these via GetAllQuests();
// nothing else parses the files.
type Quest struct {
	QuestId        int            `yaml:"questid" json:"questid"`
	Name           string         `yaml:"name" json:"name"`
	Description    string         `yaml:"description,omitempty" json:"description,omitempty"`
	Secret         bool           `yaml:"secret,omitempty" json:"secret,omitempty"` // marks progress without making it known to the player
	Steps          []QuestStep    `yaml:"steps" json:"steps"`
	Rewards        QuestReward    `yaml:"rewards,omitempty" json:"rewards,omitempty"`
	Triggers       []TriggerDef   `yaml:"triggers,omitempty" json:"triggers,omitempty"`
	Flags          []QuestFlagDef `yaml:"flags,omitempty" json:"flags,omitempty"`
	Repeatable     bool           `yaml:"repeatable,omitempty" json:"repeatable,omitempty"`           // completing clears progress so it can be re-taken (after CooldownRounds)
	CooldownRounds int            `yaml:"cooldown_rounds,omitempty" json:"cooldown_rounds,omitempty"` // rounds after completion before a repeatable quest can be re-taken
	RepeatLimit    int            `yaml:"repeat_limit,omitempty" json:"repeat_limit,omitempty"`       // lifetime completions of a repeatable; 0 = no cap (#375 P3)

	// branch is worked out by Validate (branches.go), never saved. Any edit
	// to Steps or Flags after Validate must be followed by Validate again,
	// or the path readers may use the old fork (see branchCache).
	branch branchCache
}

type QuestStep struct {
	Id          string `yaml:"id" json:"id"` // identifies this step, e.g. "start"
	Description string `yaml:"description,omitempty" json:"description,omitempty"`
	Hint        string `yaml:"hint,omitempty" json:"hint,omitempty"`
	// Destination is where the minimap and the quest log point during this
	// step (#375 phase 4); see StepDestination.
	Destination StepDestination `yaml:"destination,omitempty" json:"destination,omitempty"`
	// Branch names the side this step belongs to (#958): a value of one of the
	// quest's flags. Blank means every side takes the step. See branches.go.
	Branch string `yaml:"branch,omitempty" json:"branch,omitempty"`
}

func (r *Quest) Id() int {
	return r.QuestId
}

// countSwallowsCommand are the events whose callers read a handled result as
// "the quest took this command" (room_gate, look_at, search_at, item_give),
// so they take no count.
var countSwallowsCommand = map[string]bool{"room_gate": true, EventLookAt: true, EventSearchAt: true, "item_give": true}

// retiredInteractEvent is the event look_at and search_at replaced at the
// #375 closing step; the loader names them when it refuses it.
const retiredInteractEvent = "room_interact"

// CountAllowed reports whether a trigger on event may take count (and so a
// label): every event but those in countSwallowsCommand. The quest builder's
// field lists follow it.
func CountAllowed(event string) bool { return !countSwallowsCommand[event] }

// MaxLabelLength caps a count or distinct label: "<label>: N of M" with the
// quest log's indent stays inside 80 columns.
const MaxLabelLength = 40

// validateGateActions keeps a room_gate to text. A look through an exit fires
// the gate that would refuse the step, so that its own line explains the door,
// and a look must change nothing: a gate that granted or paid would do so for
// looking at it.
func validateGateActions(t TriggerDef) error {
	if t.Event != "room_gate" {
		return nil
	}
	for i, a := range t.Actions {
		a.SendText, a.RoomText = "", ""
		if a != (ActionDef{}) {
			return fmt.Errorf("room_gate action %d does more than speak: a look through the exit runs a gate's actions too, so a gate takes only actor and observer text", i)
		}
	}
	return nil
}

// validateAreaCount checks the #375 phase 3b slice 4 fields: area or zone
// (any event, not both), count (2 or more), distinct (room_enter with an
// area, all or a whole number, never with count), label (with count or
// distinct) and explored_line (with distinct). Area and zone names are
// checked against the world by ValidateQuestRefs.
func validateAreaCount(t TriggerDef) error {
	if t.Area != "" && t.Zone != "" {
		return fmt.Errorf("sets area %q and zone %q; set area or zone, not both", t.Area, t.Zone)
	}
	if t.Count != 0 && t.Count < 2 {
		return fmt.Errorf("count %d: count must be 2 or more (leave it out to fire on the first match)", t.Count)
	}
	// A match that has not reached its count is still a handled event, and
	// on these events a handled event means the quest took the command: a
	// gate refuses the move, look and read print nothing, give skips
	// consuming the item. A partial count there would swallow the command.
	if t.Count != 0 && countSwallowsCommand[t.Event] {
		return fmt.Errorf("count on a %s trigger: a match short of the count would swallow the player's command (count is refused on room_gate, look_at, search_at and item_give)", t.Event)
	}
	if len(t.Label) > MaxLabelLength {
		return fmt.Errorf("label %q is %d characters; a label must be %d characters or fewer so its progress line fits the screen", t.Label, len(t.Label), MaxLabelLength)
	}
	if t.Distinct != "" {
		if t.Count != 0 {
			return fmt.Errorf("sets count and distinct; set count or distinct, not both")
		}
		if _, ok := DistinctNeed(t.Distinct, 0); !ok {
			return fmt.Errorf("distinct %q must be all or a whole number of 1 or more", t.Distinct)
		}
		if t.Event != "room_enter" {
			return fmt.Errorf("distinct on a %s trigger: distinct needs a room_enter trigger", t.Event)
		}
		if t.Area == "" {
			return fmt.Errorf("distinct needs an area (the rooms to explore)")
		}
	}
	if t.Label != "" && t.Count == 0 && t.Distinct == "" {
		return fmt.Errorf("label %q: label needs count or distinct (it names their progress line)", t.Label)
	}
	if t.ExploredLine != "" && t.Distinct == "" {
		return fmt.Errorf("explored_line needs distinct (it is said when the area is already explored)")
	}
	if t.HeldLine != "" && !t.PlainItemGain() {
		return fmt.Errorf("held_line needs a plain item_gain (it is said when the step starts with the item already held; a reason, room, area, zone or count cannot be answered by a held item)")
	}
	return nil
}

// validateCountStep keeps a count trigger's progress on its own step: the
// trigger must hold a step of its own quest (CountStep, which keys the count)
// and must wait for a token its actions grant, so it stops counting once it
// has fired. Without these a count could bump on a quest the player does not
// hold, or on whatever step the player has moved on to.
func (r *Quest) validateCountStep(t TriggerDef) error {
	if t.Count == 0 {
		return nil
	}
	if r.CountStep(t) == "" {
		return fmt.Errorf("count needs a has naming a step of quest %d (the step it counts on)", r.QuestId)
	}
	var grants []string
	for _, a := range t.Actions {
		if a.Grant != "" {
			grants = append(grants, a.Grant)
		}
	}
	if len(grants) == 0 {
		return fmt.Errorf("count needs an action that grants a step (the step it leads to)")
	}
	for _, g := range grants {
		if slices.Contains(t.Conditions.Missing, g) {
			return nil
		}
	}
	return fmt.Errorf("count needs a missing naming the token its actions grant (%q), so it stops counting once it fires", grants[0])
}

// Validate implements fileloader.Loadable — it runs on EVERY parse, so a
// broken quest file fails the boot (and, later, an editor save) instead of
// loading half-formed. Body moved from questengine's old validateQuestDef in
// the 5c-pre unification; the checks are unchanged.
func (r *Quest) Validate() error {
	if r.QuestId < 1 {
		return fmt.Errorf("quest id must be > 0")
	}
	if r.Name == "" {
		return fmt.Errorf("quest %d: name cannot be empty", r.QuestId)
	}
	if len(r.Steps) == 0 {
		return fmt.Errorf("quest %d (%s): must have at least one step", r.QuestId, r.Name)
	}

	validEvents := map[string]bool{
		"room_enter": true, "room_gate": true, "item_give": true, "skill_use": true,
		"mob_death": true, "command": true, "item_gain": true,
		"quest_granted": true, EventLookAt: true, EventSearchAt: true,
		"command_issued": true, "spell_landed": true,
		"topic_heard": true,
	}

	for i, t := range r.Triggers {
		if t.Event == "" {
			return fmt.Errorf("quest %d (%s): trigger %d has no event", r.QuestId, r.Name, i)
		}
		if t.Event == retiredInteractEvent {
			return fmt.Errorf("quest %d (%s): trigger %d uses event %s, which is retired: use %s (look, examine, read) or %s (search)", r.QuestId, r.Name, i, retiredInteractEvent, EventLookAt, EventSearchAt)
		}
		if !validEvents[t.Event] {
			return fmt.Errorf("quest %d (%s): trigger %d has invalid event %q", r.QuestId, r.Name, i, t.Event)
		}
		if len(t.Actions) == 0 {
			return fmt.Errorf("quest %d (%s): trigger %d has no actions", r.QuestId, r.Name, i)
		}
		// The event names the verb family since the #375 closing step.
		if t.RetiredVerb != "" {
			return fmt.Errorf("quest %d (%s): trigger %d sets verb %q; verb is retired: use event %s for look and %s for search", r.QuestId, r.Name, i, t.RetiredVerb, EventLookAt, EventSearchAt)
		}
		// Only a command or a landed spell names a target (#375 phase 3b).
		if t.Target != "" {
			if t.Event != "command" && t.Event != "spell_landed" {
				return fmt.Errorf("quest %d (%s): trigger %d sets target %q on a %s trigger; only command and spell_landed have a target", r.QuestId, r.Name, i, t.Target, t.Event)
			}
			if !slices.Contains(TriggerTargetKinds, t.Target) {
				return fmt.Errorf("quest %d (%s): trigger %d has invalid target %q (use one of %s)", r.QuestId, r.Name, i, t.Target, strings.Join(TriggerTargetKinds, ", "))
			}
		}
		// Only an item gain has a reason (#375 phase 7): how the item arrived.
		if t.Reason != "" {
			if t.Event != "item_gain" {
				return fmt.Errorf("quest %d (%s): trigger %d sets reason %q on a %s trigger; only item_gain has a reason", r.QuestId, r.Name, i, t.Reason, t.Event)
			}
			if !slices.Contains(TriggerGainReasons, t.Reason) {
				return fmt.Errorf("quest %d (%s): trigger %d has invalid reason %q (use one of %s)", r.QuestId, r.Name, i, t.Reason, strings.Join(TriggerGainReasons, ", "))
			}
		}
		// Only a landed spell has an effect; the name is checked against the
		// loaded spells by ValidateQuestRefs.
		if t.Effect != "" && t.Event != "spell_landed" {
			return fmt.Errorf("quest %d (%s): trigger %d sets effect %q on a %s trigger; only spell_landed has an effect", r.QuestId, r.Name, i, t.Effect, t.Event)
		}
		// A topic_heard trigger names one NPC's topic; the topic must exist on
		// that NPC (ValidateQuestRefs checks it against the dialogue files).
		if t.Event == "topic_heard" {
			if t.Mob <= 0 {
				return fmt.Errorf("quest %d (%s): trigger %d: topic_heard needs a mob (the NPC whose topic it is)", r.QuestId, r.Name, i)
			}
			if t.Topic == "" {
				return fmt.Errorf("quest %d (%s): trigger %d: topic_heard needs a topic (the topic key)", r.QuestId, r.Name, i)
			}
		} else if t.Topic != "" {
			return fmt.Errorf("quest %d (%s): trigger %d sets topic %q on a %s trigger; only topic_heard has a topic", r.QuestId, r.Name, i, t.Topic, t.Event)
		}
		if err := validateAreaCount(t); err != nil {
			return fmt.Errorf("quest %d (%s): trigger %d: %w", r.QuestId, r.Name, i, err)
		}
		if err := validateGateActions(t); err != nil {
			return fmt.Errorf("quest %d (%s): trigger %d: %w", r.QuestId, r.Name, i, err)
		}
		if err := r.validateCountStep(t); err != nil {
			return fmt.Errorf("quest %d (%s): trigger %d: %w", r.QuestId, r.Name, i, err)
		}
	}

	// Check for duplicate step IDs
	seen := make(map[string]bool)
	for _, s := range r.Steps {
		if s.Id == "" {
			return fmt.Errorf("quest %d (%s): step has empty id", r.QuestId, r.Name)
		}
		if seen[s.Id] {
			return fmt.Errorf("quest %d (%s): duplicate step id %q", r.QuestId, r.Name, s.Id)
		}
		seen[s.Id] = true
		if err := s.Destination.Validate(); err != nil {
			return fmt.Errorf("quest %d (%s): step %q destination: %w", r.QuestId, r.Name, s.Id, err)
		}
	}

	// Validate flag declarations
	flagKeys := make(map[string]bool)
	for _, f := range r.Flags {
		if f.Key == "" {
			return fmt.Errorf("quest %d (%s): flag has empty key", r.QuestId, r.Name)
		}
		if len(f.Values) == 0 {
			return fmt.Errorf("quest %d (%s): flag %q has no allowed values", r.QuestId, r.Name, f.Key)
		}
		fullKey := fmt.Sprintf("%d-%s", r.QuestId, f.Key)
		if flagKeys[fullKey] {
			return fmt.Errorf("quest %d (%s): duplicate flag key %q", r.QuestId, r.Name, f.Key)
		}
		flagKeys[fullKey] = true
	}

	// Branched steps; see branches.go.
	if err := r.validateBranches(); err != nil {
		return fmt.Errorf("quest %d (%s): %w", r.QuestId, r.Name, err)
	}
	r.prepareBranches()

	// Validate grant tokens reference valid steps (only for this quest's own tokens)
	for i, t := range r.Triggers {
		for _, a := range t.Actions {
			if a.Grant != "" {
				parts := strings.SplitN(a.Grant, "-", 2)
				if len(parts) == 2 {
					// Only validate if the grant is for THIS quest
					questIdStr := fmt.Sprintf("%d", r.QuestId)
					if parts[0] == questIdStr {
						stepId := parts[1]
						if !seen[stepId] {
							return fmt.Errorf("quest %d (%s): trigger %d grants unknown step %q",
								r.QuestId, r.Name, i, a.Grant)
						}
					}
				}
			}
		}
	}

	// Actions done early; see early.go.
	if err := r.validateEarlyQuest(); err != nil {
		return err
	}

	// Room text must name who acted; see roomtext.go.
	if err := r.validateRoomText(); err != nil {
		return err
	}

	// One line per text action, and no whitespace-only line; see narration.go.
	if err := r.validateNarration(); err != nil {
		return err
	}

	// No trigger may enable a later one in the same command; see samecommand.go.
	if err := r.validateSameCommandChains(); err != nil {
		return err
	}

	return nil
}

func (r *Quest) Filename() string {
	filename := util.ConvertForFilename(r.Name)
	return fmt.Sprintf("%d-%s.yaml", r.Id(), filename)
}

func (r *Quest) Filepath() string {
	return r.Filename()
}

func GetQuestCt(includeSecret bool) int {
	ret := 0
	for _, q := range quests {
		if includeSecret || !q.Secret {
			ret++
		}
	}
	return ret
}

// IsTokenAfterOnPath reports whether nextToken comes after currentToken on
// the path of a player standing at currentToken (a grant must move forward).
// flag reads the player's quest flags by registered key ("<questId>-<key>");
// nil reads every flag as unset. See branches.go for the path.
func IsTokenAfterOnPath(currentToken string, nextToken string, flag func(string) string) bool {
	return tokenAfter(currentToken, nextToken, false, flag)
}

// IsTokenPassedOnPath reports whether a player standing at currentToken has
// passed questToken on their path: a later step counts as holding the earlier
// ones on the same path, and never a step of another side.
func IsTokenPassedOnPath(questToken string, currentToken string, flag func(string) string) bool {
	return tokenAfter(questToken, currentToken, true, flag)
}

// tokenAfter reports whether nextToken comes after currentToken on one
// player's path. atNext says which of the two is the player's own position,
// whose step decides the side.
func tokenAfter(currentToken string, nextToken string, atNext bool, flag func(string) string) bool {

	currentId, currentStep := TokenToParts(currentToken)
	nextId, nextStep := TokenToParts(nextToken)

	// If they don't have any progress yet, then they can only "start" a quest
	// (even one not loaded), or end a one-step quest (IsStepAfterOnPath).
	if currentStep == `` {
		if nextStep == `start` {
			return true
		}
		questInfo := GetQuest(nextToken)
		return questInfo != nil && questInfo.IsStepAfterOnPath(``, nextStep, flag)
	}

	if currentId != nextId {
		return false
	}

	// If quest doesn't even exist, then no
	questInfo := GetQuest(currentToken)
	if questInfo == nil {
		return false
	}

	if atNext {
		return questInfo.IsStepPassedOnPath(currentStep, nextStep, flag)
	}
	return questInfo.IsStepAfterOnPath(currentStep, nextStep, flag)
}

func PartsToToken(questId int, questStep string) string {
	return fmt.Sprintf(`%d%s%s`, questId, QuestTokenSeparator, questStep)
}

func TokenToParts(questToken string) (questId int, questStep string) {
	parts := strings.Split(questToken, QuestTokenSeparator)
	var err error
	questId, err = strconv.Atoi(parts[0])
	if err != nil {
		mudlog.Warn("TokenToParts", "token", questToken, "error", err)
	}
	if len(parts) > 1 {
		questStep = parts[1]
	} else {
		questStep = `start`
	}

	return questId, questStep
}

// GetQuestById returns the quest definition for a bare numeric id (no token
// parsing, no step check). The editor's load path — GetQuest requires a
// valid step suffix, which not every quest's tokens share.
func GetQuestById(questId int) *Quest {
	return quests[questId]
}

func GetQuest(questToken string) *Quest {

	questId, questStep := TokenToParts(questToken)

	quest := quests[questId]
	if quest == nil {
		return nil
	}

	if questStep == `all+` {
		return quest
	}

	stepIsValid := true
	if len(questStep) > 0 {
		stepIsValid = false
		for _, step := range quest.Steps {
			if step.Id == questStep {
				stepIsValid = true
				break
			}
		}
	}

	if stepIsValid {
		return quest
	}

	return nil
}

func GetAllQuests() []Quest {
	ret := []Quest{}
	for _, q := range quests {
		ret = append(ret, *q)
	}
	return ret
}

func RegisterFlags(questId int, flags []QuestFlagDef) {
	for _, f := range flags {
		key := fmt.Sprintf("%d-%s", questId, f.Key)
		flagRegistry[key] = f.Values
	}
}

func ValidateFlag(key, value string) error {
	allowed, ok := flagRegistry[key]
	if !ok {
		return fmt.Errorf("undeclared quest flag %q (not defined in any quest's flags section)", key)
	}
	if value == "" {
		return nil
	}
	if slices.Contains(allowed, value) {
		return nil
	}
	return fmt.Errorf("quest flag %q has invalid value %q (allowed: %v)", key, value, allowed)
}

func GetFlagRegistry() map[string][]string {
	out := make(map[string][]string, len(flagRegistry))
	maps.Copy(out, flagRegistry)
	return out
}

// file self loads due to init()
func LoadDataFiles() {

	start := time.Now()

	dataPath := questsDataRoot()
	tmpQuests, err := fileloader.LoadAllFlatFiles[int, *Quest](dataPath)
	if err != nil {
		panic(fmt.Errorf("filepath: %s: %w", dataPath, err))
	}

	quests = tmpQuests

	flagRegistry = map[string][]string{}
	for _, q := range quests {
		RegisterFlags(q.QuestId, q.Flags)
	}

	mudlog.Info("quests.LoadDataFiles()", "loadedCount", len(quests), "Time Taken", time.Since(start))

}
