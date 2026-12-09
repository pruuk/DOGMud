# GoMud Quests System Context

## Overview

The GoMud quests system provides a comprehensive quest management framework with support for multi-step quest progression, diverse reward types, secret quests, and token-based progress tracking. It features step validation, automatic quest discovery, and flexible reward distribution including items, gold, skills, stats, recipes, spells, and teleportation.

DOGMud has no experience points or character levels: progression is
use-based only (see CLAUDE.md). Quest rewards that used to grant XP were
removed; skill and stat rewards take their place.

## Architecture

The quests system is built around several key components:

### Core Components

**Quest Definition System:**
- Unique quest identification with integer IDs
- YAML-based storage with automatic loading and validation
- Multi-step progression with named quest steps
- Secret quest support for hidden progress tracking

**Quest Token System:**
- Token-based progress tracking using `{questId}-{stepId}` format
- Step validation and progression logic
- Automatic quest discovery and step verification
- Support for single-step and multi-step quests

**Reward System:**
- Multiple reward types (gold, items, skills, stats, recipes, spells, conditions, faction reputation)
- Player and room messaging for quest completion
- Teleportation rewards for quest outcomes
- Chained quest support through quest rewards

### Narration (M3 item 5b, `narration.go`)

Both the narrating trigger actions and the reward lines are authored under the
canonical role keys `actor` and `observer`, which M4b-1 renamed from
`send_text` / `room_text` on an action and `playermessage` / `roommessage` on a
reward. The json tags moved with the yaml ones, so the quest editor's wire
(`modules/gmcp/gmcp.Quest.go` `questActionVocab`,
`_datafiles/html/public/static/js/quests.js`) says the same word the file on
disk does.

`ActionDef.Narration()` (`actor` = Actor, `observer` = Observer) and
`QuestReward.Narration()` (the same two keys), each
with a `Narrate(ctx)` that renders through `textutil.Narrate`. In production
only the reward door is called directly (`hooks/Quest_HandleQuestUpdate.go`);
a quest action's `Narration()` travels `questengine.ExecuteAction` to
`GameBridge.Narrate`, which renders it there. `Validate`
refuses an action that sets both texts (one narration per action) and any
whitespace-only line, alongside the observer-line rule in `roomtext.go`. The
package holds four copies of the action-tree walker (`roomtext.go`,
`validate_refs.go` twice, `narration.go`); sharing one is filed.

## Key Features

### 1. **Flexible Quest Structure**
- Multi-step quest progression with named steps
- Optional quest descriptions and hints for each step
- Secret quest support for background progress tracking
- Single-step quest support for simple objectives

### 2. **Comprehensive Reward System**
- **Gold Rewards**: Direct gold distribution
- **Item Rewards**: A single item by ID, or a multi-item stockpile grant
- **Skill Rewards**: Floor-raise skill advancement, one or more skills at once
- **Stat Rewards**: Additive, permanent stat increases, one or more stats at once
- **Recipe Rewards**: Grants known crafting recipes
- **Spell Rewards**: Teaches a spell
- **Condition Rewards**: Temporary or permanent condition application
- **Quest Rewards**: Chain to new quests for storylines
- **Teleportation Rewards**: Move player to specific room
- **Faction Reputation Rewards**: Adjust standing with a named faction
- **Messaging Rewards**: Custom player and room messages

### 3. **Token-Based Progress Tracking**
- Standardized token format for quest progress
- Step validation and progression logic
- Support for quest branching and completion checking
- Integration with character quest flag system

## Quest Structure

### Quest Definition Structure
```go
type Quest struct {
    QuestId        int            // Unique quest identifier
    Name           string         // Quest display name
    Description    string         // Quest description
    Secret         bool           // Hidden from player quest lists
    Steps          []QuestStep    // Ordered quest progression steps
    Rewards        QuestReward    // Completion rewards
    Triggers       []TriggerDef   // Event-driven step/action rules (see triggers.go)
    Flags          []QuestFlagDef // Declared flag keys + allowed values (see Quest Flags System below)
    Repeatable     bool           // If true, completing the quest clears progress so it can be retaken
    CooldownRounds int            // Rounds after completion before a repeatable quest can be retaken
}
```

### Quest Step Structure
```go
type QuestStep struct {
    Id          string          // Step identifier (e.g., "start", "middle", "end")
    Description string          // Step description for players
    Hint        string          // Optional hint for completing step
    Destination StepDestination // Where the minimap and the quest log point (#375 phase 4)
    Branch      string          // Side this step belongs to: a value of the quest's branch flag (see Quest Branches)
}
```

### Step destination (`destination.go`, #375 phase 4)

`StepDestination` is a step's `destination:` block: where the minimap marks
and where the quest log's guide line points while the player is on that step.
It replaced the retired `map_target` and `map_target_mob` fields. Shapes:

```yaml
destination: anywhere          # no marker, no unknown-destination warning
destination: {room: 5200}             # one room
destination: {area: unquiet_grove}    # a named area (internal/areas)
destination: {zone: Pothole Coulee}   # a whole zone, by the display name rooms store
destination: {mob: 84}                # the live copies of an NPC the player perceives
destination: {mob: 84, area: unquiet_grove}  # a mob with a fallback (room, area or zone)
destination: {mob: [9316, 9300]}     # several NPCs, any one of which will do
```

- `mob` takes one id or a list (owner ruling 16). In Go it is `Mobs []int`
  (JSON key `mob`); `MarshalYAML` writes a single id when it holds one and a
  list otherwise, so a file stays a round-trip fixed point. The struct holds
  a slice, so it is not comparable: use `IsZero` or `reflect.DeepEqual`.

- `DestinationAnywhere` is the one scalar word; `UnmarshalYAML` refuses any
  other word or key, and `MarshalYAML` writes `anywhere` back as the scalar.
- `Validate` checks the shape only: at most one of room, area and zone (a mob
  may add one as its fallback), positive ids (every listed mob), no empty
  `mob: []`, `anywhere` alone. Existence of the room, every mob, the area and
  the zone is `ValidateQuestRefs`' job (label `destination mob`).
- `IsZero` means the step has no block: the destination is then inferred
  from the step's triggers. Each trigger belongs to the step `CountStep`
  names (the latest step of its own quest its `has` lists), and that step
  takes the trigger's `room`, `conditions.in_room`, `mob`, `area` and `zone`.
- A trigger's `target:` (a noun, #375 phase 3b slice 2) is a different thing
  and never feeds the destination.
- `questengine.ResolveDestination` resolves the block for one player.

### Quest Reward Structure
```go
type QuestReward struct {
    QuestId       string // New quest to give (format: "{id}-{step}")
    Gold          int    // Gold amount to award
    ItemId        int    // Single item to give by ID
    ConditionId        int    // Condition to apply by ID
    SkillInfo     string // Skill advancement, one or more: "skill:level[,skill:level]"
    StatInfo      string // Stat increase, one or more: "stat:amount[,stat:amount]"
    RecipeInfo    string // Recipe(s) to grant, comma-separated recipe IDs
    ItemInfo      string // Item stockpile grant: "itemid[:qty][,itemid[:qty]]"
    SpellId       string // Spell to teach on completion
    PlayerMessage string // Message displayed to player
    RoomMessage   string // Message displayed to room
    RoomId        int    // Room to teleport player to
    RepFaction    string // Faction whose reputation should change
    RepAmount     int    // Amount to bump RepFaction's reputation by
}
```

`QuestReward` also carries two offer-card fields (#375 phase 2, P2):

- `Summary` (`rewards.summary`): an authored sentence that replaces the
  generated reward line on the offer card. The loop validator's `reward` rule
  requires it to name every item, recipe and spell the quest pays, unless
  `Surprise` is set.
- `Surprise` (`rewards.surprise`): the reward is deliberately not spelled out;
  the card shows only the `Summary`. Setting it with no `Summary` is a finding.

`Quest.RepeatLimit` (`repeat_limit`, #375 P3) is the lifetime number of
completions of a repeatable; 0 means no cap. The loop `repeat` rule refuses it
on a non-repeatable and when negative. `characters.Character.QuestCompletions`
counts runs, and the offer is hidden at the cap.

`RewardSummary(q, names)` (`rewardsummary.go`) is the card's reward text: the
authored `Summary` when set, else the payout in words, with gold and stockpile
counts the only numbers shown. `RewardNames{Item, Recipe, Spell, Faction}` are
the injected name lookups (`internal/questworld.Names()` fills them, so this
package imports no registry). The optional `SkillMet(skill, level)` drops a
skill grant the reader already meets, since the payout only raises a skill
below its target; nil shows every grant, and only the offer card sets it.
`RewardPaidNames(q, names)` lists the item,
recipe and spell names the quest pays, in the summary's order, for the `reward`
rule.

`rewardparse.go` holds the reward-string parsers, moved here from
`internal/hooks` so the card and the completion hook read one grammar:
`ParseSkillGrants`, `ParseStatGrants`, `ParseRecipeGrants`, `ParseItemGrants`
and the types `SkillGrant`, `StatGrant`, `ItemGrant`.

`manifest.go` is the step-id manifest, mirroring `dialogue/manifest.go` over
`internal/manifest`: `ParseStepManifest`, `StepTokens(qs)` (every
`<questId>-<stepId>`) and `StepRenames()` (the shipped
`quests/step-ids.txt` renames; `users.LoadUser` hands them to
`Character.RenameQuestSteps`). The guard `internal/guards/step_manifest_test.go` holds the
file to content: a step id leaves a quest only through a `# retired` or
`# renamed` line. `RetiredQuests()` reads the quests retired whole (every step id under `# retired`, none still a key); `users.LoadUser` hands them to `Character.DropRetiredQuests`, which clears them from progress and the shelf (#375 phase 7: quest 29 Two Roads).

There is no experience/XP field. DOGMud removed character levels and XP
entirely; skill and stat rewards (`SkillInfo`, `StatInfo`) are the
progression-granting rewards. `SkillInfo` grants are floor-raises: a grant
never downgrades a player already at or above the target level, so a
veteran replaying a newbie quest keeps their rank. `StatInfo` grants are
always additive.

## Quest Token System

### Token Format and Parsing
```go
const QuestTokenSeparator = "-"

// Convert quest ID and step to token format
func PartsToToken(questId int, questStep string) string {
    return fmt.Sprintf("%d%s%s", questId, QuestTokenSeparator, questStep)
}

// Parse token into quest ID and step
func TokenToParts(questToken string) (questId int, questStep string) {
    parts := strings.Split(questToken, QuestTokenSeparator)
    questId, _ = strconv.Atoi(parts[0])
    
    if len(parts) > 1 {
        questStep = parts[1]
    } else {
        questStep = "start" // Default to start step
    }
    
    return questId, questStep
}
```

### Quest Progress Validation

Step order is file order, read through the path helpers (`branches.go`, #958),
never as a bare "later in the file" test. The token forms live in `quests.go`:

```go
// A grant must move forward on the path of a player standing at currentToken.
func IsTokenAfterOnPath(currentToken string, nextToken string, flag func(string) string) bool

// Has a player standing at currentToken passed questToken on their own path?
// (Character.HasQuest asks this of every step but the current one.)
func IsTokenPassedOnPath(questToken string, currentToken string, flag func(string) string) bool
```

`flag` reads the player's quest flags by registered key (`"{questId}-{key}"`);
nil reads every flag as unset. A player with no progress (a blank
`currentToken`) enters a quest only at `start`, or at `end` of a one-step
quest. A step on another side is neither after nor passed. A quest with no
branched steps has one path of all its steps, so these answer as a straight
line does.

### Quest Branches (`branches.go`, #958)

A step may carry `Branch` (`branch:` in YAML), a value of one of the quest's
declared flags. `Quest.Validate` (via `validateBranches`) refuses: a branch
that is not one word (letters, digits, `_`, `-`); a branch that is no
declared flag's value, or the value of two flags; branched steps on more than
one flag (one fork per quest); a value of the branch flag that no step
branches on; a branched first or last step; and a `Repeatable` quest with a
branched step.

A player's path is the unbranched steps plus the steps whose branch is the
player's side. The side is the branch of the player's current step when that
step is branched, and otherwise the value of the branch flag.

| Symbol | What it answers |
|---|---|
| `Quest.Side(stepId, flag)` | the side of a player at `stepId` (blank when unsided or unbranched) |
| `Quest.Path(stepId, flag)` | that player's steps in order (builds a slice; hot paths do not use it) |
| `Quest.Paths()` | one path per value of the branch flag, or the one path of all steps |
| `Quest.Sides()` | the side of each path `Paths` returns, same order |
| `Quest.StepProgress(stepId, flag)` | `done, total` along the player's path (quest log and GMCP) |
| `Quest.IsStepAfterOnPath`, `Quest.IsStepPassedOnPath` | the step-id forms of the two token checks, for a reader that holds the quest (the walkthrough's player) |
| `Quest.GrantOnPath(stepId, has, flag)` | would granting `stepId` keep the player on their path, seeing the player only through `has` and `flag` (the trigger engine's gate) |
| `Quest.BranchFlagKey()` | registered key of the branch flag, blank for an unbranched quest |
| `Quest.Step(id)` | the step with that id, and whether the quest has it |

`Validate` fills a small cache (the branch flag, each step's token) so the hot
readers (`HasQuest` runs on every trigger check) build no string. A quest that
never went through `Validate` works it out per call. Whoever edits `Steps` or
`Flags` of a validated quest in place calls `Validate` again to refill it.

Users of the helpers: `Character.HasQuest` and `GiveQuestToken`
(`internal/characters`), `Engine.triggerOpen` (`internal/questengine`),
`questloop`'s one-action rule, the walkthrough's player, `cmd/dialoguecheck`,
the `quests` command and the GMCP Char quest payload.

### Actions done early (`early.go`, spec 2026-12-09)

`counts_early: true` on a trigger means: an action done before its step is
remembered (on the character, `Character.QuestEarly`) and counts the moment
the step opens. `early_line: <text>` is said when it counts that way, instead
of the trigger's `actor` lines (its `npc_say` and grant still run). The engine side is `questengine/early.go`.

`validateEarly` refuses `counts_early` unless:

- the event is `command`, `command_issued`, `look_at`, `search_at` or
  `mob_death` (an action the player takes);
- the trigger grants exactly one step, of its own quest, and that step has no
  `branch` (a remembered action never chooses a side);
- it has no `count`;
- its conditions are only `has` and `missing`, and every `has` names a step
  of its own quest (other conditions would be judged when the step opens, not
  when the action happened);
- its actions are only `grant`, `actor` and `npc_say` (they run when the step
  opens, in the room where it opened);
- the quest has an `end` step (the memory is cleared there);
- its `has` names a step after the quest's first one (remembering needs the
  first step held, so a trigger that needs only that step, or no step, fires
  whenever it could be remembered and `counts_early` would do nothing).

`validateEarlyQuest` also refuses two `counts_early` triggers that grant one
step: the memory records the step, not which action happened, so a replay
would play the first trigger's lines even if the player did the other.
Opt in one of them. `validateEarly` refuses `early_line` without
`counts_early`. `TriggerDef.EarlyGrant()` is the step a `counts_early`
trigger grants ("" for any other trigger); the loader and the engine
(`questengine` builds its early index from it) both read it.

`unification_equivalence_test.go` freezes the old trigger shape
(`oldTriggerDef`); `counts_early` and `early_line` are two of its new keys.

**Only while the quest is held.** An action counts early only after the
quest is taken and before it ends. One done before the player takes the
quest, or while it is set aside, is not remembered. So a line that promises
"it will count" fits only a step the player reaches while holding the quest
(quest 33's "does not count yet" kills need `33-start`).

**When to opt in.** A step whose action can sensibly happen before it is
asked for: a kill in a kill chain, a lesson command. **When not.** A step that
means "after the one before" (a clue found only once the story points at it,
a hand-in, a step whose line would lie if it came first). Owner ruling
2026-12-09: quests 35, 38, 42, 45, 50, 51, 55, 59, 99, 100 and the story
chains (14, 19, 20, 60, 63, 65, 67 to 77) stay as they are.

**Choosing what opts in.**

- A plain equip needs no opt-in: the held check already covers it.
- A search step cannot opt in: a search done early already said it found
  nothing.
- Opt in one trigger per step: the one the hint teaches, or the one in the
  step's `destination` room.
- A hand-in's early line says "Tell <NPC>: type talk <npc>" and names no place.
- A too-soon line (the "does not count yet" line) promises the action counts
  and names no blocker it cannot be sure of.
- A step a behaviour tree grants cannot be waited on: questloop's
  `early-after-tree` rule refuses it.

Who opts in today: `TestEarlyShipped_WhoOptsIn`
(`internal/questengine/early_shipped_test.go`), the one list.

**Writing the lines.** When a remembered step fires, the player reads its
`early_line` INSTEAD of the trigger's `actor` lines when it has one (its
`npc_say` and grant still run), and its own `actor` lines when it has none, at
the moment the step opens. An `npc_say` is spoken only if that NPC is in the
room where the step opens. Give the trigger an `early_line` when its own line
would read wrong late ("You took down the scout" is fine; "Now go and find
the scout" is not). A `look_at` or `search_at` trigger that counts early in
the same command it was typed in (the same game turn) leaves out its `actor`
line, which the player has just read; its `npc_say` and `early_line` still
play, and a later command plays the `actor` line as usual (owner ruling
2026-12-09). Several remembered steps fire in step order: the loop
fires the first open one in file order, and each one's `has` names the step
before it, so only the next step can open (where two could open at once,
file order decides). The last line read should name what is live now. The lines keep their `delay`s, so
a long burst of `npc_say` lines takes as long to play as the lessons would.

## Quest Discovery and Management

### Quest Retrieval
```go
// Get a quest definition by bare numeric id: no token parsing, no step
// check. Used by the editor's load path, since not every quest's tokens
// share a common valid step.
func GetQuestById(questId int) *Quest {
    return quests[questId]
}

// Get quest by token (validates step existence)
func GetQuest(questToken string) *Quest {
    questId, questStep := TokenToParts(questToken)
    
    quest := quests[questId]
    if quest == nil {
        return nil
    }
    
    // Special case: return full quest info
    if questStep == "all+" {
        return quest
    }
    
    // Validate step exists in quest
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

// Get all available quests (returns copies)
func GetAllQuests() []Quest {
    ret := []Quest{}
    for _, q := range quests {
        ret = append(ret, *q)
    }
    return ret
}
```

### Quest Statistics
```go
// Get count of quests (optionally including secret quests)
func GetQuestCt(includeSecret bool) int {
    ret := 0
    for _, q := range quests {
        if includeSecret || !q.Secret {
            ret++
        }
    }
    return ret
}
```

## File Management and Validation

### Quest File Operations
```go
// Generate filename for quest
func (r *Quest) Filename() string {
    filename := util.ConvertForFilename(r.Name)
    return fmt.Sprintf("%d-%s.yaml", r.Id(), filename)
}

// Get file path for quest
func (r *Quest) Filepath() string {
    return r.Filename()
}

// Get unique identifier
func (r *Quest) Id() int {
    return r.QuestId
}

// Validate implements fileloader.Loadable: it runs on EVERY parse (boot
// and editor save), so a broken quest file fails to load instead of
// loading half-formed. Checks: QuestId > 0, Name non-empty, at least one
// step, every trigger has a known event and at least one action, no
// duplicate step ids, every declared flag has a non-empty key and at
// least one allowed value with no duplicate flag keys, every
// same-quest grant token in a trigger action names a real step, and every
// observer line (including actions nested in a sequence's on_complete) passes
// RoomTextProblems.
func (r *Quest) Validate() error {
    // ...
}

// RoomTextProblems (roomtext.go) returns every way a quest observer line breaks
// the convention: it must name the acting player with {actor}, and may not
// use {actee}, {actee_plain} (a quest has no actee), {actor_plain} (an
// untagged name cannot be anonymized in the dark) or an unknown token.
func RoomTextProblems(text string) []string
```

The observer-line rule lives in `Validate` rather than in a questengine boot
check on purpose. `Validate` runs both at boot and before an admin editor save
(`modules/gmcp` `buildQuestUpdate`), so a bad line is refused with a reply. A
boot-only check let the editor save a bad line, panic the reindex inside a
recovered listener, and fail the next cold boot.

### Data Loading
```go
// Load all quest files from data directory
func LoadDataFiles() {
    start := time.Now()

    dataPath := questsDataRoot() // DataFiles config path + "/quests"
    tmpQuests, err := fileloader.LoadAllFlatFiles[int, *Quest](dataPath)
    if err != nil {
        panic(errors.Wrap(err, `filepath: `+dataPath))
    }

    quests = tmpQuests

    // Rebuild the flag registry from the freshly loaded quests so
    // ValidateFlag has an up to date view of every declared flag key.
    flagRegistry = map[string][]string{}
    for _, q := range quests {
        RegisterFlags(q.QuestId, q.Flags)
    }

    mudlog.Info("quests.LoadDataFiles()",
        "loadedCount", len(quests),
        "Time Taken", time.Since(start))
}
```

## Quest Progression Patterns

### Single-Step Quests
```go
// Simple quest with immediate completion
quest := Quest{
    QuestId: 1001,
    Name:    "Deliver Message",
    Steps: []QuestStep{
        {Id: "start", Description: "Deliver the message to the guard"},
    },
    Rewards: QuestReward{
        Gold:          50,
        PlayerMessage: "The guard thanks you for the message.",
        RoomMessage:   "The guard nods appreciatively.",
    },
}

// Token progression: "" -> "1001-start". This is the quest-accepted step,
// not completion: the real engine (internal/hooks/Quest_HandleQuestUpdate.go)
// distributes Rewards only when a token's step is literally "end", so a
// genuinely single-step, complete-on-accept quest needs its one step
// named "end", not "start".
```

### Multi-Step Quests
```go
// Complex quest with multiple stages
quest := Quest{
    QuestId: 2001,
    Name:    "The Lost Artifact",
    Steps: []QuestStep{
        {Id: "start", Description: "Speak to the archaeologist"},
        {Id: "search", Description: "Search the ancient ruins"},
        {Id: "retrieve", Description: "Retrieve the artifact"},
        {Id: "return", Description: "Return to the archaeologist"},
        {Id: "end", Description: "Complete the quest"},
    },
    Rewards: QuestReward{
        ItemId:        501, // Ancient Artifact
        QuestId:       "3001-start", // Chain to next quest
        PlayerMessage: "You have uncovered an ancient mystery!",
    },
}

// Token progression: 
// "" -> "2001-start" -> "2001-search" -> "2001-retrieve" -> "2001-return" -> "2001-end"
```

### Secret Quests
```go
// Hidden progress tracking quest
quest := Quest{
    QuestId: 9001,
    Name:    "Hidden Achievement",
    Secret:  true, // Not shown in quest lists
    Steps: []QuestStep{
        {Id: "progress", Description: "Make progress toward hidden goal"},
        {Id: "complete", Description: "Achieve hidden objective"},
    },
    Rewards: QuestReward{
        ConditionId:        101, // Special achievement condition
        PlayerMessage: "You feel a sense of accomplishment!",
    },
}
```

## Reward System Integration

### Skill Rewards
```go
// Skill advancement reward format: "skill:level", comma-separated for
// several skills in one reward.
reward := QuestReward{
    SkillInfo: "weapon-combat:1,unarmed-combat:1",
}

// The real parser (internal/hooks/Quest_HandleQuestUpdate.go, not this
// package) splits on "," then ":" per entry:
for _, entry := range strings.Split(reward.SkillInfo, ",") {
    details := strings.Split(strings.TrimSpace(entry), ":")
    skillName := strings.ToLower(strings.TrimSpace(details[0]))
    level, _ := strconv.Atoi(strings.TrimSpace(details[1]))
    // grant is a floor-raise: only applied if level > character's current level
}
```

### Chained Quests
```go
// Quest completion triggers new quest
reward := QuestReward{
    QuestId: "1002-start", // Start quest 1002 at "start" step
    PlayerMessage: "A new adventure awaits!",
}

// Quest branching based on choices
reward1 := QuestReward{
    QuestId: "2001-good", // Good path
}

reward2 := QuestReward{
    QuestId: "2002-evil", // Evil path
}
```

### Teleportation Rewards
```go
// Transport player to specific location
reward := QuestReward{
    RoomId:        100, // Teleport to room 100
    PlayerMessage: "You are whisked away to a new location!",
    RoomMessage:   "A portal opens and someone steps through!",
}
```

## Integration Patterns

### Character System Integration
`internal/characters` (see `internal/characters/quests.go`) is the actual
consumer of quest tokens and flags. This package never touches
`*characters.Character` directly:
```go
- character.QuestProgress               // map[int]string: questId -> current step id
- character.HasQuest(token)             // true if progress is at or past token's step
- character.GiveQuestToken(token) bool  // advances progress if token is a valid next step
- character.ClearQuestToken(token)      // removes progress (used by repeatable quests)
- character.QuestFlags                  // map[string]string: branch/choice flags, key "{questId}-{flagName}"
- character.SetQuestFlag(key, value)    // set a flag (validated against the quest's declared values)
- character.GetQuestFlag(key) string    // read a flag; "" if unset
- character.HasQuestFlag(key) bool      // true if the flag key is set at all
- character.ClearQuestFlag(key)
- character.Gold                        // int: gold reward target
```

### Item System Integration
```go
// Single item reward
if reward.ItemId > 0 {
    item := items.New(reward.ItemId)
    character.StoreItem(item)
}

// Multi-item stockpile reward (ItemInfo): see ParseItemGrants (rewardparse.go) and
// internal/hooks/Quest_HandleQuestUpdate.go for the real grant loop.
```

### Skill System Integration
```go
// Quest rewards can advance skills (a floor-raise, never a downgrade)
if reward.SkillInfo != "" {
    // ... parse "skill:level[,skill:level]" per the Skill Rewards example above ...
    if character.GetSkillLevel(skills.SkillTag(skillName)) < level {
        character.TrainSkill(skillName, level)
    }
}
```

### Condition System Integration
```go
// Quest rewards can apply conditions
if reward.ConditionId > 0 {
    character.AddCondition(reward.ConditionId, false) // isPermanent=false
}
```

## Usage Examples

### Quest Progress Tracking
```go
// GiveQuestToken checks quests.IsTokenAfterOnPath internally, so callers don't
// need to call it themselves before advancing.
nextStep := "1001-middle"

if character.GiveQuestToken(nextStep) {
    // Progress advanced.

    // Check if quest is complete
    if nextStep == "1001-end" {
        quest := quests.GetQuest(nextStep)
        if quest != nil {
            distributeRewards(character, quest.Rewards)
        }
    }
}
```

### Quest Discovery
```go
// Find quest by token
questToken := "2001-search"
quest := quests.GetQuest(questToken)

if quest != nil {
    fmt.Printf("Quest: %s\n", quest.Name)
    fmt.Printf("Description: %s\n", quest.Description)
    
    // Find current step
    _, stepId := quests.TokenToParts(questToken)
    for _, step := range quest.Steps {
        if step.Id == stepId {
            fmt.Printf("Current Step: %s\n", step.Description)
            if step.Hint != "" {
                fmt.Printf("Hint: %s\n", step.Hint)
            }
            break
        }
    }
}
```

### Reward distribution example
The real distribution logic lives inline in `HandleQuestUpdate`
(`internal/hooks/Quest_HandleQuestUpdate.go`), not in this package (this
package only defines the data shapes). No function named `distributeRewards`
exists; this is that handler's reward block, condensed and simplified:
```go
// Distribute quest completion rewards
func distributeRewards(questUser *users.UserRecord, rewards QuestReward) {
    character := questUser.Character

    // Gold reward
    if rewards.Gold > 0 {
        character.Gold += rewards.Gold
    }

    // Item reward
    if rewards.ItemId > 0 {
        item := items.New(rewards.ItemId)
        character.StoreItem(item)
    }
    // Item-stockpile reward (rewards.ItemInfo) grants N of each listed
    // item. See ParseItemGrants.

    // Skill reward(s): floor-raise, never downgrades
    for _, grant := range quests.ParseSkillGrants(rewards.SkillInfo) {
        if character.GetSkillLevel(skills.SkillTag(grant.Skill)) < grant.Level {
            character.TrainSkill(grant.Skill, grant.Level)
        }
    }

    // Stat reward(s): always additive
    for _, grant := range quests.ParseStatGrants(rewards.StatInfo) {
        character.IncreaseStat(grant.Stat, grant.Amount)
    }

    // Recipe reward(s)
    for _, recipeId := range quests.ParseRecipeGrants(rewards.RecipeInfo) {
        character.LearnRecipe(recipeId)
    }

    // Spell reward
    if rewards.SpellId != "" {
        character.LearnSpell(rewards.SpellId)
    }

    // Condition reward
    if rewards.ConditionId > 0 {
        character.AddCondition(rewards.ConditionId, false)
    }

    // Chained quest reward
    if rewards.QuestId != "" {
        character.GiveQuestToken(rewards.QuestId)
    }

    // Teleportation reward
    if rewards.RoomId > 0 {
        rooms.MoveToRoom(questUser.UserId, rewards.RoomId)
    }

    // Faction reputation reward
    if rewards.RepFaction != "" && rewards.RepAmount != 0 {
        factions.BumpRep(rewards.RepFaction, questUser.UserId, rewards.RepAmount)
    }

    // Messages
    if rewards.PlayerMessage != "" {
        questUser.SendText(messaging.CategoryLoot, rewards.PlayerMessage)
    }
    if rewards.RoomMessage != "" {
        sendVisualRoomText(room, messaging.CategoryEmote, rewards.RoomMessage, questUser.UserId)
    }
}
```

### Quest Statistics
```go
// Get quest completion statistics
totalQuests := quests.GetQuestCt(false) // Exclude secret quests
totalWithSecret := quests.GetQuestCt(true) // Include secret quests

fmt.Printf("Public quests: %d\n", totalQuests)
fmt.Printf("Total quests: %d\n", totalWithSecret)
fmt.Printf("Secret quests: %d\n", totalWithSecret-totalQuests)

// List all available quests
allQuests := quests.GetAllQuests()
for _, quest := range allQuests {
    if !quest.Secret {
        fmt.Printf("Quest %d: %s\n", quest.QuestId, quest.Name)
    }
}
```

## Dependencies

- `internal/configs` - Configuration management for file paths
- `internal/fileloader` - YAML file loading and validation system
- `internal/util` - Utility functions for file operations and string conversion
- `internal/mudlog` - Logging system for debugging and monitoring

## Dialogue-Quest Integration

Since quest arc #375 phase 1, every NPC conversation is a `talk` menu of keyed
topics (`internal/dialogue`, served by `internal/conversation`). A topic can be
gated on quest state and can advance a quest when the player chooses it (or,
for a hand-in, gives the item it wants). The old keyword patterns and stateful
tree are gone.

### How it works: the PlayerState callback pattern

The dialogue package accepts a `PlayerState` callback struct that provides
quest and inventory checks without importing `characters` or `users` (avoids
circular deps). `conversation.PlayerState(user)` builds it from the user's
character:

```go
// internal/dialogue/types.go (abbreviated)
type PlayerState struct {
    HasQuest         func(token string) bool   // checks character.HasQuest()
    HasItem          func(itemId int) bool     // checks backpack for item
    CarriesItem      func(itemId int) bool     // anywhere on the player; backs itemExcluded and carriesItem
    RemoveItem       func(itemId int) bool     // removes item from backpack
    GiveQuest        func(token string)        // fires events.Quest to advance quest
    GiveItem         func(itemId int) bool     // returns whether the item actually reached the player (false e.g. over carry capacity)
    GetQuestFlag     func(key string) string
    SetQuestFlag     func(key, value string)
    BumpRep          func(faction string, delta int)
    GiveGold         func(amount int)
    HasOwnMasterwork func(skillMin int) bool
    HasGold          func(amount int) bool     // backs goldRequired; nil fails the gate closed
    ChargeGold       func(amount int) bool     // backs chargesGold: all or nothing; nil fails closed
    HasHeard         func(key string) bool     // backs heardRequired
    MarkHeard        func(key string)          // records a heard info topic (saved)
}
```
`GiveItem` returning false aborts the topic's OTHER effects too
(`grantsQuest`, `requiresItem` removal, flags, rep, gold) so a
`givesItem` + `grantsQuest` topic can never burn its quest token on an
item that didn't actually arrive; the topic stays available once the
player makes room.

### Dialogue YAML Fields for Quest Gating

Every topic and every opener variant takes the same gates (`dialogue.Gates`):

| Field | Type | Effect |
|-------|------|--------|
| `questRequired` | `[]string` | Player must have these quest tokens |
| `questExcluded` | `[]string` | Player must NOT have these tokens |
| `questFlagRequired` / `questFlagExcluded` | `map[string]string` | Flag gates (see Quest Flags below) |
| `requiresItem` | `int` | Item ID the player must hold (taken when the topic applies) |
| `carriesItem` | `int` | Item ID the player must carry anywhere (never taken) |
| `itemExcluded` | `int` | Hidden while the player carries this item |

A topic's effects include `grantsQuest` (the quest token granted when the
topic is chosen). An `offer` topic must grant its quest's start token and a
`handin` topic its end token; `ValidateWorld` enforces both, and refuses an
`item_give` quest trigger that grants a token (hand-ins are NPC topics).

### Opener Variants

An `opener` has an optional `variants` list. Each variant has the gates above
and alternate `text`/`hints`. `OpenerFor` returns the first variant whose gates
pass, else the opener's own text.

### Worked Example: Tolva (Mob 84), Quest 5

Abbreviated from `_datafiles/world/dogmud/dialogue/watchers_crossing/84.yaml`:

```yaml
opener:
  text: "Welcome to the Crossing Inn. ..."
  variants:
    - questRequired: [5-end]
      text: "Thanks to you, the magistrate will have that ledger ..."
    - questRequired: [5-start]
      questExcluded: [5-deliver, 5-end]
      text: "Any luck with that ledger? ..."

topics:
  - key: help_quest
    kind: offer
    quest: 5
    label: The Innkeeper's Complaint
    playerLine: Do you want help with that toll?
    text: "Harn keeps a ledger at the tollhouse. ..."
    questExcluded: [5-start, 5-end]   # gone once accepted or finished
    grantsQuest: 5-start              # accepting starts the quest

  - key: tolvahandoff
    kind: handin
    quest: 5
    label: The Innkeeper's Complaint
    playerLine: I brought you Harn's crossing ledger.
    text: "The crossing ledger. Let me see those numbers. ..."
    questRequired: [5-start]
    questExcluded: [5-end]
    requiresItem: 21                  # takes the crossing ledger
    grantsQuest: 5-end                # completing fires quest rewards
```

When `grantsQuest` fires, the `GiveQuest` callback calls
`events.AddToQueue(events.Quest{...})`, which is processed by
`Quest_HandleQuestUpdate.go`. That handler distributes all rewards (gold,
items, conditions) defined in the quest YAML. No separate reward mechanism is
needed in the dialogue system.

### LLM Quest Context

`talk` and `ask` make no LLM calls since #375 (R4), so nothing fills
`llm.ConversationContext.QuestContext` from quest state any more. A future
hook for model-voiced NPCs is #643.

This comprehensive quests system provides flexible quest management with
multi-step progression, diverse reward types, secret quest support, and
seamless integration with character progression, item distribution, and
skill advancement systems.

---

## Quest Flags System

Quest flags are a key-value metadata store attached to a player's quest
progress. They complement the token system: tokens track *where* a player
is in a quest (which step), while flags track *how* they got there (which
branch, which choice, whose side they took).

### Flags vs. Tokens: When to Use Each

| Mechanism | Use for | Storage |
|-----------|---------|---------|
| Quest token (`{id}-{step}`) | Step progress, gating future steps | `character.QuestProgress` |
| Quest flag (`{id}-{name}`) | Branching choices, cross-quest state | `character.QuestFlags` |

Use **tokens** when you want to gate an NPC interaction on whether a player
has reached a certain quest stage. Use **flags** when you need to remember
a *choice* the player made, especially when that choice affects a different
NPC or a later quest in the same chain.

Flags never expire and are never consumed. They are permanent markers on the
character until explicitly cleared by a script.

### Flag Declaration in Quest YAML

Every flag key that any dialogue file or quest condition references MUST be
declared in the quest's YAML under a top-level `flags:` list. **Referencing
an undeclared flag key causes a server panic at startup.** This is
intentional: it catches typos in dialogue files before players ever see
them in production.

```yaml
questid: 11
name: "The Schism at Veltara"
flags:
  - key: branch
    values: [sylara, rhett]
    description: "Which NPC the player sided with"
steps:
  - id: start
    description: "Speak to Sylara or Rhett about the schism."
  - id: middle
    description: "Carry out your chosen ally's request."
  - id: end
    description: "Return to your ally with proof."
```

**Key naming convention:** `"{questId}-{flagName}"`, e.g., `"11-branch"`.
Always namespace the flag with the quest ID to prevent collisions between
quests.

This split applies only within the quest YAML `flags:` block: the `key:`
field there stores just the short name (`branch`), and `RegisterFlags`
(`internal/quests/quests.go`) builds the full namespaced key at load time as
`fmt.Sprintf("%d-%s", questId, f.Key)`. Every other place a flag key is
written takes the full namespaced key directly, never the short name:
`setsQuestFlag`, `questFlagRequired`, `questFlagExcluded` in dialogue YAML,
the quest engine's `has_flag`/`missing_flag`/`set_flag` conditions and
actions, `character.SetQuestFlag`/`GetQuestFlag`/`HasQuestFlag`, and the JS
`user.GetQuestFlag`/`SetQuestFlag`/`HasQuestFlag` API. Writing the short
name in any of those contexts either never matches a `questFlagRequired`
gate or trips the undeclared-key startup panic (`quests.ValidateFlag`).

**Values list:** All legal values must be listed. The engine validates that
any `setsQuestFlag` value is in the declared list at startup.

### Dialogue Integration

Three topic fields support flag-driven gating (opener variants take the two
gates, not `setsQuestFlag`, since a variant carries no effects):

#### `setsQuestFlag`
Sets a flag when the topic is chosen. It applies with the topic's other
effects, after `grantsQuest`, so both the token and the flag are written in
one step from the player's perspective.

```yaml
- key: side_with_rhett
  kind: info
  label: "I will stand with Rhett."
  questRequired: ["11-start"]
  questExcluded: ["11-middle"]
  grantsQuest: "11-middle"
  setsQuestFlag:
    key: "11-branch"
    value: "rhett"
  text: "Then we are agreed. Bring me the seal and we are done."
```

#### `questFlagRequired`
Gates the topic on an exact flag value. Accepts a map of `key: value` pairs.
All pairs must match for the topic to be eligible.

```yaml
- key: rhett_midquest_check
  kind: info
  label: "About the seal."
  questRequired: ["11-middle"]
  questFlagRequired:
    "11-branch": "rhett"
  text: "Have you found the seal yet? Time is short."
```

#### `questFlagExcluded`
Hides the topic if ANY of the listed key/value pairs match. Useful for
keeping wrong-path players out of a branch.

```yaml
- key: sylara_reward
  kind: info
  label: "It is finished."
  questRequired: ["11-end"]
  questFlagExcluded:
    "11-branch": "rhett"
  text: "You have done well. The Circle will remember this."
```

(The examples are illustrative; the shipped quest 11 is "The Windwarden's
Dilemma" in `ironwind_steppe`.)

### Quest Engine Condition/Action Integration

Quest step conditions and actions (used in quest YAML `steps[].conditions`)
support flag checks:

```yaml
steps:
  - id: middle
    description: "Complete your ally's task."
    conditions:
      - has_flag: {"11-branch": "rhett"}
        hint: "Rhett wants you to retrieve the obsidian seal."
      - has_flag: {"11-branch": "sylara"}
        hint: "Sylara wants you to destroy the seal before Rhett can use it."
```

**Condition types:**
- `has_flag: {key: value}`: true if flag equals value
- `missing_flag: {key: value}`: true if flag does NOT equal value (or
  is unset)

**Action type (for use in reward blocks or triggered events):**
- `set_flag: {key: "11-branch", value: "rhett"}`: programmatically set a
  flag (used in JS scripts when dialogue-layer flag setting isn't sufficient)

### Events `look_at` and `search_at` (#375 phase 3a, split at the closing step)

`EventLookAt` (`look_at`) fires when look, l, examine, exam or read names a
room feature. `EventSearchAt` (`search_at`) fires when search names one (after
the search runs, no roll) or a plain search uncovers it. They replaced the one
`room_interact` event and its `verb` filter at the #375 closing step
(2026-11-06). The loader refuses `event: room_interact` (`retiredInteractEvent`)
and any `verb:` key (`TriggerDef.RetiredVerb`, read only so the loader can name
it). Two triggers differing only in event are different triggers
(`samecommand.go`).

### Trigger field: `target` (#375 phase 3b slice 2)

`TriggerDef.Target` filters a `command` trigger on what the command was aimed
at. Its values are `TriggerTargetKinds`: `self`, `mob`, `player`, `item`,
`container`. `TargetNone` ("none") exists as the value of an untargeted event
but is not a legal filter; omit `target` to accept any. The loader refuses
`target` on any event other than `command` and `spell_landed`, and any value
outside `TriggerTargetKinds`. `questloop` includes `target` in a trigger's
signature, so two triggers differing only in target are different triggers.

### Trigger event and field: `spell_landed`, `effect` (#375 phase 3b slice 3)

`spell_landed` fires when a player's spell lands on a target. `noun` is the
spell id, `effect` (`TriggerDef.Effect`) is the spell's `effect_type`
(`heal`, `damage`, `shield`, ...), and `target`, `mob`, `item`, `room` filter
as on `command`. The loader refuses `effect` on any other event.
`ValidateQuestRefs` checks a `spell_landed` trigger's `noun` with
`QuestValidators.SpellExists` and its `effect` with the new
`QuestValidators.EffectExists` (true when some loaded spell has that
`effect_type`; `questworld.Validators()` fills it), so a renamed effect is
caught at boot. `questloop` includes `effect` in a trigger's signature.

`topic_heard` fires when a player plays an NPC's topic (`mob` is the NPC's
template id, `topic` (`TriggerDef.Topic`) its topic key). `Quest.Validate`
requires both on a `topic_heard` trigger and refuses `topic` on any other
event. `ValidateQuestRefs`
refuses a topic the NPC's dialogue file lacks (`QuestValidators.TopicExists`)
and a trigger that grants, at any sequence depth, the token that topic's own
`grantsQuest` already grants (`QuestValidators.TopicGrant`): the token would
be queued twice, and for an `-end` token the second event pays the rewards
again.

### Trigger field: `reason` (#375 phase 7)

`TriggerDef.Reason` filters an `item_gain` trigger on how the item arrived, so
`reason: steal` means a theft and a purse picked up off the floor or a corpse
does not count. Its values are `TriggerGainReasons`, the words of
`acquire.AcquireReason` (`get`, `loot`, `buy`, `steal`, ...); omit it to accept
any. `acquire` reaches this package by way of `users`, so the list cannot
import its constants: `TestGainReasonsMatchTheAcquireSeam` in `internal/guards`
keeps the two equal. The loader refuses `reason` on any event other than
`item_gain`, and any value outside the list. `questloop` includes `reason` in a
trigger's signature.

### Trigger fields: `area`, `zone`, `count`, `distinct`, `label`, `explored_line` (#375 phase 3b slice 4)

- `area` (an `areas/` key) and `zone` (a zone display name such as `Pothole
  Coulee`) filter any event by the event's room. One or the other, not both.
  `ValidateQuestRefs` (`checkArea`) refuses an unknown area or zone.
- `count: N` (N >= 2; 1 is the default and refused when written) fires the
  trigger on its Nth match. `Validate` (`validateCountStep`) requires the
  trigger to hold a `has` naming a step of its own quest (`Quest.CountStep`
  picks the latest such step by order, and keys the count), a `missing` naming
  a token its actions grant (so it stops counting once it fires), and a
  grant. Progress is per trigger, saved under `CountKey(questId, step,
  triggerIndex)` = `<questId>-<step>-t<triggerIndex>`, and bumps only while the
  player is on that step.
- `count` is refused on `room_gate`, `look_at`, `search_at` and `item_give`
  (`CountAllowed`, the `countSwallowsCommand` set): a partial match is a handled
  event, and on those events handled means the quest took the command.
- A `room_gate` takes only `actor` and `observer` text (`validateGateActions`): a
  look through the exit runs the gate's actions too, so anything else would pay
  for looking at a door.
- `distinct: all|N` is `room_enter` + `area` only, never with `count`
  (`DistinctAll`, `DistinctNeed(distinct, areaSize)`). `ValidateQuestRefs` also
  refuses N larger than the area, refuses `all` on an area with a gated room
  (`QuestValidators.AreaGatedRoom`: behind a locked exit or a `room_gate`
  trigger), and warns past `ExploreAllWarnRooms` (40) rooms.
- `label` names the progress line ("<label>: 2 of 5"), needs `count` or
  `distinct`, and is at most `MaxLabelLength` (40) characters; with no label
  the line reads "Progress: N of M". `explored_line` needs `distinct`.
- `held_line` (tier 1) needs a plain `item_gain` (no reason, room, area, zone
  or count): it is said when the step starts with the item already held.
  `TriggerDef.PlainItemGain()` is that test; `questengine.heldAtStepStart` uses
  it to pick the triggers it fires on `quest_granted`, and the validator uses it
  to refuse a `held_line` anywhere else. `TriggerDef.PlainEquip()` (#986) is
  the same test for a `command: equip` trigger naming only an `item` (no room,
  mob, area, zone, noun, target or count): an item already worn counts at step
  start, with no line of its own, so `held_line` stays refused there. A
  behaviour tree's `grant_quest` sets
  its token before the step-start check, so a step a tree starts gets no
  Hook 1: start the step from a topic or trigger when a held item must count.
- `QuestValidators` gained `AreaExists`, `ZoneExists`, `AreaSize` and
  `AreaGatedRoom`; `questworld.Validators` fills them. `questloop`'s trigger
  signature includes area, zone, count and distinct.

### Trigger action: `discover`

`discover: <hidden noun key>` (`ActionDef.Discover`, #375 phase 3a) marks a
hidden noun of the player's room as found, as a successful search would, so
`look <key>` and `search <key>` work on it afterwards. The key must be a hidden
noun of the trigger's room: its `room` filter, else its `in_room` condition.
`ValidateQuestRefs` refuses a key that room does not have
(`QuestValidators.HiddenNounExists`) and a trigger that names no room. Quest
49's `search_at` floor trigger uses `discover: disc`.

### Admin and Scripting Interface

**Admin commands (via `questtoken` command):**

```
questtoken flags              # list all flags on your character
questtoken flag 11-branch     # show current value of one flag
questtoken flag 11-branch rhett  # manually set a flag (admin use only)
```

**JavaScript scripting API** (available in all mob `.js` scripts via the
`user` object):

```javascript
// Read a flag
var branch = user.GetQuestFlag("11-branch");
if (branch === "rhett") {
    user.SendText("Rhett's ally, I know your face.");
}

// Set a flag (rare: prefer setsQuestFlag in dialogue YAML)
user.SetQuestFlag("11-branch", "sylara");

// Check existence (flag is unset if empty string)
if (user.HasQuestFlag("11-branch")) {
    // branch is already chosen
}
```

Prefer `setsQuestFlag` in dialogue YAML over `SetQuestFlag` in scripts
wherever possible. Script-side flag setting is best reserved for `onGive`
handlers or combat hooks where dialogue YAML can't fire.

### Branching Quests on Topics

A two-NPC branching quest records the player's choice in a flag and gates
every later topic and opener variant on both NPCs with it. Because a menu
shows only eligible topics, a wrong-path player simply does not see the other
branch's topics; there is no matching order to get wrong. Give each NPC an
opener variant per branch during the active phase, so a wrong-path player
gets a closing line rather than the default opener, which often hints at the
quest.

### Common Pitfalls

#### 1. Missing mid-quest opener variants
Without a variant for "player is on the other path," the NPC opens with
their default line for wrong-path players, which often contains hints about
the quest. Add an opener variant with `questFlagRequired` for both branches
during the active quest phase.

#### 2. `is_component` on quest items
Items with `is_component: true` auto-route to the component bag on pickup.
Quest items must NOT have `is_component: true`. They belong in the regular
backpack where quest scripts and `requiresItem` checks can find them.

#### 3. Referencing a flag before the quest declares it
`ValidateAllFlags()` (`internal/questengine/loader.go`) runs at startup and
scans every quest engine trigger and every dialogue file (topics and opener
variants, through `dialogue.CollectFlagReferences`) for
`questFlagRequired`/`questFlagExcluded`/`setsQuestFlag`/`has_flag`/
`missing_flag`/`set_flag` references. Any key or value not registered by a
quest's `flags:` block panics the boot. Write the quest YAML `flags:` block
first, then reference the key elsewhere.

#### 4. Re-grant guard missing
A topic that grants a token must also list that token and the quest's end
token in `questExcluded`, or the offer repeats or a finished quest is
re-offered. `ValidateWorld` refuses either omission at boot and in CI.

#### 5. Cross-quest flag references
If quest 14 needs to know which branch the player took in quest 11, it reads
`"11-branch"` directly. There is no need to copy the flag into a new key.
Document the dependency in both quest YAMLs with a comment so future
maintainers know the quests are coupled.

## Files

| File | Purpose |
|------|---------|
| `quests.go` | Every quest definition type: the single owner of the quest file parse |
| `triggers.go` | Trigger and action definition shapes |
| `removed_actions.go` | `ActionDef.UnmarshalYAML`: refuses the removed `lock_exits` and `unlock_exits` keys (yaml.v2 would otherwise drop them silently) |
| `save.go` | Quest file persistence |
| `engine_flags.go` | `EngineSetFlags`: quest flag values only Go code sets, which the dialogue walker counts as set; `NewcomerFlagKey`, `NewcomerFlagValue` |
| `roomtext.go` | `RoomTextProblems` and the observer-line rule `Validate` enforces (every quest room line names `{actor}`, walking nested sequences) |
| `narration.go` | `ActionDef.Narration`/`Narrate`, `QuestReward.Narration`/`Narrate`, `validateNarration` |
| `samecommand.go` | `validateSameCommandChains`, which `Validate` runs: the engine fires every matching trigger in file order against live state, so a trigger may not grant, give, consume or set what a later trigger on the same event requires when one command can match both (#495); put the "already done" trigger first |
| `validate_refs.go` | Cross-reference validation (flags, tokens, ids); the live existence checks come from `questworld.Validators()` and the loop validators (`internal/questloop`) run it at boot, CI and editor save |
| `rewardparse.go` | `ParseSkillGrants`, `ParseStatGrants`, `ParseRecipeGrants`, `ParseItemGrants` and their grant types (moved from `internal/hooks`) |
| `rewardsummary.go` | `RewardNames`, `RewardSummary`, `RewardPaidNames`: the offer card's reward line |
| `manifest.go` | `ParseStepManifest`, `StepTokens`, `StepRenames`, `StepRetired`, `RetiredQuests`: the step-id manifest (`quests/step-ids.txt`) |
| `test_helpers.go` | `SeedQuestsForTest(qs ...*Quest) func()`: adds quests to the registry for a test (test binaries load no quest data, and `Character.HasQuest` past a quest's start step reads its step order) and returns the restore |

**This package owns the data; `internal/questengine` owns the evaluation.**
Since the 5c-pre unification, `questengine` only aliases these types. Change a
YAML field here; change what a trigger *does* there.
