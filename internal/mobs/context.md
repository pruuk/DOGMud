# DOGMud NPC Management System Context

## Overview

The DOGMud mobs system provides comprehensive NPC (Non-Player Character) management with support for AI behaviors, behavior trees, conversation systems, pathfinding, shop management, and complex social dynamics. It features a dual-layer architecture with immutable mob specifications and mutable mob instances, supporting dynamic spawning, behavioral patterns, and sophisticated interaction systems.

**DOGMud Differences from upstream GoMud:**
- Mobs no longer use Level for stat initialization — stats and skills defined directly in YAML
- No `AutoTrain()` or `StatPoints = Level` in mob creation
- Mana removed — mobs use the same three resource pools as players (Health, Stamina, Conviction)
- Species system replaces races for NPC types
- Mobs and players are mechanically identical (same stat/skill resolution)

## Architecture

The mobs system is built around several key components:

### Core Components

**Mob Specifications:**
- Immutable blueprint definitions for all NPC types
- YAML-based storage with automatic loading and validation
- Zone-based organization with hierarchical file structure
- Character integration for stats, equipment, and abilities

**Mob Instances:**
- Runtime instances with unique IDs and state management
- Dynamic spawning and despawning with memory management
- Behavioral state tracking and command scheduling
- Temporary data storage for scripting and AI systems

**AI Behavior System:**
- Activity-based idle command execution
- Combat command selection and execution
- Conversation system integration with multi-mob interactions
- Pathfinding and movement planning

**Social Dynamics:**
- Group-based allegiances and hostilities
- Race-based hatred and alliance systems
- Player relationship tracking and memory
- Alignment-based conflict resolution

## Key Features

### 1. **Dynamic Instance Management**
- Unique instance IDs for each spawned mob
- Automatic stat calculation and equipment validation
- Stats come from species base stats, the template's authored `base:` overrides, and the mob YAML `statpool` bonus (no zone-level autoscaling)
- Stats and skills defined directly in YAML (no level-based scaling)
- Memory management with automatic cleanup

### 2. **Behavioral AI System**
- Activity level-based command frequency
- Idle, angry, and combat command sets
- Boredom tracking and player interaction memory
- Conversation participation with other NPCs
- Behavior tree combat decisions (see `internal/behaviortree/context.md`)

### 2b. **Mob Behavior (chunk 2.6 update)**

Mob behavior is driven entirely by the behavior tree (btree) system —
see `internal/behaviortree/context.md`. The legacy `internal/mobai/`
tactics engine was removed in chunk 2.6; the Mob struct no longer
carries `Tactics`, `TacticPreset`, `ReactionDelay`, or
`TacticalDiscipline` fields. Mob YAMLs no longer support
`tactic_preset:`, `tactics:`, `reaction_delay:`, or
`tactical_discipline:` keys (they're silently ignored if present).

Note: the `CombatMemory` substrate (grudge tracking across flee /
re-engage cycles) was preserved from the deleted engine and now lives
at `internal/mobs/combat_memory.go`. Mob struct still carries the
`CombatMemory *CombatMemory` field and the SetCombatMemory /
CombatMemoryExpired helpers.

Design: `docs/superpowers/specs/completed/2026-05-12-mob-aliveness-2.6-sunset-tactics-engine-design.md`

### 2c. **Mob Lifecycle — Presence Machine (chunk 5)**

`BoredomCounter uint8` and `PreventIdle bool` are **deleted** in chunk 5
(T12). Their roles are taken over by the Presence state machine on
`Character.Presence *presence.Machine` and a new per-mob field
`Character.LastTargetFoundRound uint64`.

**BoredomCounter → Presence:** The boredom semantics now live in
`NewRound_PresenceTick.go`. Each round, the hook computes
`roundNow - mob.Character.LastTargetFoundRound` and fires
`Active→Dormant` when the delta exceeds `PresenceMobDormantAfterRounds`
(default 30 rounds). `Dormant→Despawning` fires after an additional
`PresenceMobDespawnAfterRounds` (default 60 rounds). Both transitions
are vetoed for essential mobs (`IsEssential() || IsCharmed()`).

**PreventIdle → Active veto:** The one-tick suppression that
`PreventIdle` provided (blocking idle command dispatch for a single
round) is subsumed by the Active state itself. A mob in Active state is
always eligible for idle commands; the veto that `PreventIdle` guarded
(skipping an idle tick after a state change) is no longer needed because
the Presence machine's transition itself provides the state boundary.

**Essential-mob veto (T5):** `hooks.Presence_MobVetoes.go` registers
`Active→Dormant` and `Active→Despawning` vetoes that return `ErrVetoed`
when `mob.IsEssential() || mob.Character.IsCharmed()`. Shopkeepers,
foragers, caravan crew, and charmed companions never leave Active.

**Spawning state:** `NewMobPresence()` starts in `Spawning`. On the
next `NewRound_PresenceTick`, the mob advances `Spawning→Active`. This
gives one-round initialization budget before the mob begins receiving
idle ticks and combat-eligible checks.

See `internal/state/presence/context.md` for the full Presence state
list, transition tables, and config knobs.

### 3. **Social and Combat Dynamics**
- Group-based allegiance system
- Race and alignment-based hostility
- Player attack tracking and memory
- Shop ownership and trading behavior

### 4. **Pathfinding and Movement**
- Pre-calculated path following system
- Waypoint-based navigation
- Wandering behavior with distance limits
- Room-based movement constraints

## Mob Structure

### Core Mob Properties
Abbreviated; `mobs.go` holds the full struct.

```go
type Mob struct {
    MobId           MobId                    // Unique mob type identifier
    Zone            string                   // Zone this mob belongs to
    InstanceId      int                      // Unique runtime instance ID
    HomeRoomId      int                      // Starting/home room
    Character       characters.Character     // Character stats and properties
    
    // Behavior Properties
    ActivityLevel   int                      // 1-100% activity frequency
    AutoAggro       bool                     // Attack players on sight (`auto_aggro:`)
    LegacyHostile   bool                     // Old `hostile:` key, copied to AutoAggro in Validate()
    MaxWander       int                      // Maximum rooms from home
    WanderCount     int                      // Current wander distance
    
    // AI Command Sets
    IdleCommands    []string                 // Commands executed when idle
    AngryCommands   []string                 // Commands when entering combat
    CombatCommands  []string                 // Commands during combat
    
    // Social Properties
    Groups          []string                 // Group allegiances
    Hates           []string                 // Groups/races this mob hates
    
    // Economy
    ItemDropChance  *int                     // Worn-item drop chance; nil = default, 0 = never (#585)
    ConditionIds         []int                    // Permanent conditions on spawn
    
    // Scripting
    ScriptTag       string                   // Custom script identifier
    
    // Runtime State
    LastIdleCommand uint8                    // Track last idle command used
    tempDataStore   map[string]any           // Temporary data storage for AI
    Path            PathQueue                // Movement pathfinding queue
    lastCommandTurn uint64                   // Command scheduling tracking
    playersAttacked map[int]struct{}         // Players this mob has attacked
}
```

### Equipped-item drop chance (`itemdropchance`, #585)

- `Mob.ItemDropChance` (yaml `itemdropchance`) is a `*int`, like
  `WanderMultiplier`: an absent key is nil and an authored 0 is a set 0.
  Owner ruling 2026-11-06: 0 means the mob's worn items never drop; an
  absent key keeps the default, `DefaultItemDropChance` (100, every worn
  item drops). A template save (`SaveMobSpec`) keeps the difference
  because the tag is `omitempty` on a pointer.
- Read it only through `EquippedDropChance()`. It resolves nil to
  `DefaultItemDropChance`. Companions get no exception (owner ruling
  2026-11-06): gear lent to a companion that dies is lost by design, and
  `help companion` says so.
- `ValidateMobSpec` range-checks the resolved value (0 to 100).
- Carried items and gold are not gated by it; an item's own `dropchance`
  and `never_drops` still win (`items.Item.ShouldDrop`,
  `hooks.dropMobLootAndSetCorpse`).
- Instance saves (`MobInstanceData`) never carried this field, so there is
  nothing to migrate. The web builder (`modules/gmcp` `mobUpdateReq`) sends
  it as `null` when absent; `mobs.js` posts a blank field back as `null`.
- Guards: `item_drop_chance_test.go` (literal YAML, save round trip, and
  every shipped `itemdropchance: 0` file loading as a set 0).

### Mob Creation and Spawning
```go
// Create new mob instance from specification
// NOTE: In DOGMud, mobs no longer use Level for stat initialization.
// Stats come from species base stats + the mob's statpool bonus.
// The forceStatPool parameter overrides the mob YAML statpool if > 0.
// Zone-level autoscaling was removed in Phase 21.
func NewMobById(mobId MobId, homeRoomId int, forceStatPool int) *Mob {
    if spec, ok := mobs[int(mobId)]; ok {
        instanceCounter++

        // Create copy of mob specification
        mob := *spec
        mob.HomeRoomId = homeRoomId
        mob.Character.RoomId = homeRoomId
        mob.InstanceId = instanceCounter
        mob.Character.PlayerDamage = make(map[int]int)

        // Initialize resource pools from stats
        mob.Character.Health = mob.Character.HealthMax.Value
        mob.Character.Stamina = mob.Character.StaminaMax.Value
        mob.Character.Conviction = mob.Character.ConvictionMax.Value

        // Apply permanent conditions
        mob.Character.SetPermanentConditions(mob.ConditionIds)

        // Validate all equipment
        mob.validateEquipment()

        // Store instance
        mobInstances[mob.InstanceId] = &mob
        return &mob
    }
    return nil
}
```

## AI Behavior System

### Command Execution and Scheduling
```go
// Schedule commands with timing
func (m *Mob) Command(inputTxt string, waitSeconds ...float64) {
    readyTurn := util.GetTurnCount()
    turnDelay := uint64(0)
    
    // Ensure sequential command execution
    if readyTurn > m.lastCommandTurn {
        m.lastCommandTurn = readyTurn
    } else {
        readyTurn = m.lastCommandTurn
    }
    
    if len(waitSeconds) > 0 {
        turnDelay = uint64(float64(configs.GetTimingConfig().SecondsToTurns(1)) * waitSeconds[0])
    }
    
    // Handle multiple commands separated by semicolons
    for i, cmd := range strings.Split(inputTxt, ";") {
        m.lastCommandTurn = readyTurn + turnDelay + uint64(i)
        
        events.AddToQueue(events.Input{
            MobInstanceId: m.InstanceId,
            InputText:     cmd,
            ReadyTurn:     m.lastCommandTurn,
        })
    }
}

// Sleep functionality
func (m *Mob) Sleep(seconds int) {
    m.Command("noop", float64(seconds))
}
```

### Behavioral Command Selection
```go
// Idle roll (#317, idle_roll.go): two independent rolls, each weighted by
// its class's share of the pool (blanks count in the size).
func (m *Mob) RollIdle(in IdleRollInput, randN func(int) int) (chatter, movement string)

// Get angry command when entering combat
func (m *Mob) GetAngryCommand() string {
    // Check mob-specific angry commands
    if len(m.AngryCommands) > 0 {
        return m.AngryCommands[util.Rand(len(m.AngryCommands))]
    }
    
    // Fall back to race-based commands
    if r := races.GetRace(m.Character.RaceId); r != nil {
        if len(r.AngryCommands) > 0 {
            return r.AngryCommands[util.Rand(len(r.AngryCommands))]
        }
    }
    
    return ""
}
```

## Social Dynamics System

### Group Allegiances and Hostilities

`IsGuardMob(groups []string) bool` (package func) reports whether a group list
includes the law-enforcement `"guard"` marker (lifted from `internal/hooks` 2026-06-05
so `internal/seeders` can share it). NB: distinct from a guard *faction* id and from
the combat-stance `Character.IsGuard()` predicate.

```go
// Check if two mobs are allies (mobs.go). Corrected 2026-10-10: an earlier
// snippet here showed a group-membership rule the code never had.
func (r *Mob) ConsidersAnAlly(m *Mob) bool {
    if m.MobId == r.MobId {
        return true // same mob type
    }
    if r.hatesAnyGroup(m.Groups) || m.hatesAnyGroup(r.Groups) {
        return false // group hatred beats a shared species
    }
    return r.Character.SpeciesId > 0 &&
        r.Character.SpeciesId == m.Character.SpeciesId // same species
}

// AreaHarmSpares (#480): whether this mob's area harm spell spares m. A wild
// (uncharmed) caster spares every uncharmed creature it ConsidersAnAlly.
// The one rule for the cast-time list (actions.InitiateCast), the foe the
// cast commits to (mobcommands.castFoeMob) and who it lands on
// (hooks.mobAreaHarmTargets).
func (r *Mob) AreaHarmSpares(m *Mob) bool
```

Hatred is `HatesSpecies(raceName string) bool` (the lowercased name is in the
`Hates` list) and `HatesMob(m *Mob) bool`, which checks the `Hates` list
against the target's groups first (group hatred overrides a shared species),
then treats the same species as an ally. There is no alignment-based hatred
method; the old `HatesRace` and `HatesAlignment` are gone.

### Player Relationship Tracking
```go
// Track player attacks for memory system
func (m *Mob) PlayerAttacked(userId int) {
    if m.playersAttacked == nil {
        m.playersAttacked = map[int]struct{}{}
    }
    m.playersAttacked[userId] = struct{}{}
}

func (m *Mob) HasAttackedPlayer(userId int) bool {
    if m.playersAttacked == nil {
        return false
    }
    _, ok := m.playersAttacked[userId]
    return ok
}
```

The old package-level group hostility map (`MakeHostile`, `IsHostile`,
`ReduceHostility`) is gone.

### Pack followers and movement parity (`pack_roaming.go`, movement parity 4b)

`PackmateMayStep(mob *Mob, canStep func(*Mob) bool) bool` decides whether a
packmate steps after its wandering alpha. No at `MaxWander` 0, over its wander
budget, or when `canStep` (its price check, `actions.QuoteMobStep`, passed by
`mobcommands.Wander`) refuses; one refused stays behind and leaves the pack
(`PackAlphaId` 0). The movement itself is `follow.StepPack` (follow
unification F4), which also keeps a fighting packmate where it is and teaches
a follower the secret exit its alpha took.

### `GoCommand` (`go_command.go`)

`GoCommand(exitName string) string` is the command that walks a mob through an
exit, `go <exit>`. Never send a mob the bare exit name: a mob command with
that name wins, and Thornwall has an exit named `portal`.

### `PathtoFoundOnly` (`pathto.go`, #781)

`PathtoFoundOnly` (`found`) is the word `mobcommands.Pathto` reads as "take
only the secret exits this mob has found". `behaviortree.RunGoalPlanner` adds
it to a planner's `pathto`, and `internal/follow` to a follower's way back to
its leader; every other `pathto` (schedules, patrols, trees,
idle commands, home returns, admin) is a scripted route and takes every
secret exit (owner ruling 13). `PathtoCommand(foundOnly bool, targets
...string) string` builds the line (the one builder beside the one reader,
`mobcommands.pathtoTargets`); `RunGoalPlanner` and the path walker's re-path
use it.

## Conversation System Integration

Mob to mob conversations live in `internal/conversations`, not on `Mob`: the
idle mob hook (`internal/hooks/NewRound_IdleMobs.go`) drives them with
`conversations.TickConversation`, through an adapter
(`internal/conversationadapter`). The old `InConversation`, `SetConversation`
and `Converse` methods are gone.

Player to NPC conversation (`talk`, quest arc #375 phase 1) lives in
`internal/dialogue` (the mob's dialogue file, keyed by `MobId` and `Zone`) and
`internal/conversation` (the talk flow), not on `Mob` either. `Mob` carries no
quest field: the upstream `QuestFlags` list (and `SpawnInfo.QuestFlags` in
`internal/rooms`) is deleted. The `[!]`, `[?]` or `[*]` before an NPC's name is
worked out per viewer from the dialogue file (`conversation.Marker`, installed
as `rooms.NpcMarker`).

## Pathfinding and Movement

### Path Queue System
```go
type PathQueue struct {
    roomQueue   []PathRoom
    currentRoom PathRoom
    foundOnly   bool // set by `pathto found` (#781)
}

// Path management. foundOnly marks a planner's errand route (`pathto found`,
// PathtoFoundOnly): FoundOnly() reports it, Clear() resets it, and the path
// walker's re-path (hooks.advanceMobPath) asks for `pathto found` again.
func (p *PathQueue) SetPath(path []PathRoom, foundOnly bool) {
    p.roomQueue = path
    p.currentRoom = nil
    p.foundOnly = foundOnly
}

func (p *PathQueue) Next() PathRoom {
    if len(p.roomQueue) == 0 {
        return nil
    }
    p.currentRoom = p.roomQueue[0]
    p.roomQueue = p.roomQueue[1:]
    return p.currentRoom
}

// Peek (movement parity 4b) returns the next step WITHOUT advancing the
// queue, or nil when empty. The path walker (internal/hooks) quotes a step
// with actions.QuoteMove before taking it; a step it cannot afford yet must
// stay queued rather than being consumed by a look-ahead.
func (p PathQueue) Peek() PathRoom {
    if len(p.roomQueue) == 0 {
        return nil
    }
    return p.roomQueue[0]
}

// Get remaining waypoints
func (p *PathQueue) Waypoints() []int {
    wpList := []int{}
    if p.currentRoom != nil && p.currentRoom.Waypoint() {
        wpList = append(wpList, p.currentRoom.RoomId())
    }
    
    for _, r := range p.roomQueue {
        if r.Waypoint() {
            wpList = append(wpList, r.RoomId())
        }
    }
    
    return wpList
}
```

## Shop and Trading System

### Restock ticks (non-crafter vendors)

`TickMobShopRestock(mob)` runs the full per-tier supply-cart restock for
non-crafter vendors in **non-caravan-served** zones (cadence-gated per rarity tier
via `shopInv.LastRestockByTier` + `shops.RestockCadenceHours`). In
**caravan-served** zones (Stillwater, Thornwall City) the idle handler instead
calls `TickMobShopBaselineRestock(mob)` (2026-06-05) — a cadence-gated (tier-50
key) call to `shopInv.RestockBaselineTiers()` that tops up only common tier-50/40
`RestockQty>0` items, so general-store basics replenish while rare goods (tier
30/20/10) still arrive via the caravan. Both no-op for crafters (they use
`TickMobCraft`) and for mobs without a shop. (Caravan-served vendors previously
*skipped* restock entirely — the general-store-depletion bug.) Wired in
`hooks/MobIdle_HandleIdleMobs.go`. NB: `TickMobShopBaselineRestock` has a
`cadence == 0` guard (skip rather than restock-every-tick) for degenerate
`RoundsPerDay < 24` configs; in the live config (RoundsPerDay 900) the tier-50
cadence is ~37 rounds.

### NPC Merchant Behavior
```go
// Check if mob has shop
func (m *Mob) HasShop() bool {
    return len(m.Character.Shop) > 0
}

// A fence: one of its groups is in Balance.BaubleFenceGroups. Satisfies
// shops.ShopBearingMob; a fence's shop may omit craft_support, and then
// buys no ordinary loot (actions.IsFence delegates here).
func (m *Mob) IsFence() bool

// Calculate sell price for items
func (m *Mob) GetSellPrice(item items.Item) int {
    if item.IsSpecial() {
        return 0 // Don't buy special items
    }
    
    itemType := item.GetSpec().Type
    itemSubtype := item.GetSpec().Subtype
    value := 0
    likesType := false
    likesSubtype := false
    newAddition := true
    priceScale := 0.0
    
    currentSaleItems := m.Character.Shop.GetInstock()
    
    // Check existing inventory for pricing
    for _, stockItm := range currentSaleItems {
        if stockItm.ItemId == item.ItemId {
            newAddition = false
            likesType = true
            likesSubtype = true
            value = stockItm.Price
            // Reduce price based on current stock
            priceScale = 1.0 - (float64(stockItm.Quantity) / 20)
            break
        }
        
        // Check for type/subtype preferences
        tmpItm := items.New(stockItm.ItemId)
        if tmpItm.GetSpec().Type == itemType {
            likesType = true
            priceScale += 0.5
        }
        if tmpItm.GetSpec().Subtype == itemSubtype {
            likesSubtype = true
            priceScale += 0.5
        }
    }
    
    // Limit inventory variety
    if newAddition && len(currentSaleItems) >= 20 {
        return 0
    }
    
    if value == 0 {
        value = item.GetSpec().Value
    }
    
    // Apply price scaling (max 25% of item value)
    priceScale = math.Max(0, math.Min(priceScale * 0.25, 1.0))
    return int(math.Ceil(float64(value) * priceScale))
}
```

## Temporary Data Storage

```go
// Runtime data storage for AI systems
func (m *Mob) SetTempData(key string, value any) {
    if m.tempDataStore == nil {
        m.tempDataStore = make(map[string]any)
    }
    
    if value == nil {
        delete(m.tempDataStore, key)
        return
    }
    m.tempDataStore[key] = value
}

func (m *Mob) GetTempData(key string) any {
    if m.tempDataStore == nil {
        m.tempDataStore = make(map[string]any)
    }
    
    if value, ok := m.tempDataStore[key]; ok {
        return value
    }
    return nil
}
```

## Crafter Mob System

Mobs with `crafter: true` autonomously craft items into their shop inventory.
Crafting fires once per material restock cycle (every `CrafterMaterialRestockRate`
rounds, default 200 ≈ 13 minutes real time). On each restock tick, materials arrive
and the mob immediately attempts one craft.

### Crafter Mob Fields
```go
// YAML-configured fields on Mob struct
Crafter                 bool     `yaml:"crafter,omitempty"`
CrafterSkill            string   `yaml:"crafterskill,omitempty"`
CrafterRecipeIds        []string `yaml:"crafterrecipeids,omitempty"`
CrafterRestockMaterials []int    `yaml:"crafterrestockmaterials,omitempty"`

// Transient runtime fields (not persisted)
crafterLastRestockRound uint64   `yaml:"-"`
```

### Crafting Algorithm (`crafter.go`)
```go
func TickMobCraft(mob *Mob, room messaging.RoomVisibility) *CraftResult
```
`room` is the crafter's room, threaded to `executeCraft` and
`executeCraftLegacy`, which multiply `craftScore` by
`messaging.SightMult(&mob.Character, room)` (lighting plan 5b: the crafter
needs to see). `mobs` cannot import `rooms` or `combat`, so the caller
(`hooks/MobIdle_HandleIdleMobs.go`) converts with `combat.SightRoom`; pass
nil for unity, never a typed-nil `*rooms.Room`.

1. Guard: skip if `!Crafter`, `!CrafterEnabled` config, or mob is in combat
2. Wait for restock tick: `roundCount - lastRestock >= CrafterMaterialRestockRate`
3. Restock materials: add items from `CrafterRestockMaterials` to mob's backpack
4. Pick eligible recipe: filter `CrafterRecipeIds` by skill match, skill minimum,
   and available ingredients; pick one at random
5. Resolve and atomically deduct ingredients via `shops.ResolveRecipeIngredients`
   and `shops.ConsumeShopIngredients` (`executeCraftWithReserve` with
   `shops.ReservePercent` on production ticks, passing `mob.Character.Name` for
   `RequireOwnComponents` and consuming `MaterialCategory` `Stock` and live
   `AffixedStock` components with `CraftedData` intact); roll success via
   `crafting.RunCraftContest` and resolve via `crafting.CompleteCraft` (CE-1
   Stage 5, CE-6b Stage 4).
6. Ingredients are consumed regardless of outcome (`Stock` deductions increment
   `ConsumedByCrafterCount`; `AffixedStock` components are removed by `ItemUuid`).
7. On success: legacy recipes (`Stage == ""`) stock template `ItemId` via
   `AddStockAtRound` (or `Shop.StockItem` on legacy backpack path); staged
   recipes (`Stage != ""`) stock produced per-instance items in
   `ShopInventory.AffixedStock` (priced at `EffectiveValue()`, capped by
   `ShopAffixedStockCap`). On staged failure, `res.Salvaged` returns plain
   materials to template stock (`AddStockAtRound`) and salvaged components
   (`CraftedData != nil || Affixed`) to `AffixedStock`.
8. Return `CraftResult` struct for the caller (hook) to emit room messages and
   world events

### CraftResult Struct
```go
type CraftResult struct {
    Success      bool
    RecipeName   string
    RecipeId     string // set by executeCraft / executeCraftLegacy; empty for salvage and restock-only
    OutputItemId int
    SkillMinimum int
    MobName      string
    Zone         string
    Salvaged     bool
    Restocked    bool
}
```

The caller (`MobIdle_HandleIdleMobs.go`, `narrateShopCraft`) sends a craft's
room lines through `actions.NarrateCraftPhase` (success or failure, no start;
the hook resolves the spec with `crafting.GetRecipe(RecipeId)`), keeps the old
lines for salvage and restock-only results, and emits
`MobCraftedRare` world events when `SkillMinimum >= CrafterRareThreshold`.

### Config (in `config.balance.go`)
- `CrafterEnabled` (default true) — master toggle
- `CrafterMaterialRestockRate` (default 200 rounds) — restock/craft interval
- `CrafterRareThreshold` (default 3) — skill minimum for rare craft events

### Example Crafter Mob YAML
```yaml
crafter: true
crafterskill: blacksmithing
crafterrecipeids:
  - iron-dagger
  - iron-short-sword
  - iron-buckler
crafterrestockmaterials:
  - 40001  # iron ingot
  - 40002  # leather strip
  - 40003  # wooden plank
character:
  skills:
    blacksmithing: 10
  shop:
    - itemid: 40001
      quantity: 0
      quantitymax: 0
      price: 1
```

Active crafter mobs: Blacksmith Kerra (97), Apothecary Voss (98), Jeweler Tess (108),
Weaver Maren (110) — all in Thornwall City.

---

## Pack Scaling System

Mobs sharing a group tag gain Training bonuses when they survive consecutive
rounds together. Death of any member resets the counter.

### Pack Scaling Fields
```go
// On Mob struct (transient, not persisted in YAML)
PackBonusTotal int `yaml:"-"`
```

### Algorithm (`pack_scaling.go`)
```go
func TickPackSurvival() []PackBonus
```
1. Build `map[groupTag][]instanceId` for all live mobs with groups
2. Only count groups with >= 2 members
3. If member count dropped since last tick → reset survival counter
4. Else increment counter; if >= `PackSurvivalRounds` (default 10):
   - Reset counter
   - Add `PackBonusTrainingPts` (default 1) to a stat based on archetype
   - Cap at `PackMaxBonus` (default 5) total
   - Return `PackBonus` struct for caller to emit room message + world event

### PackBonus Struct
```go
type PackBonus struct {
    GroupTag  string
    MemberIds []int
    ReachedMax bool
}
```

### Stat Selection by Archetype
- `"fighting"` archetype → strength Training
- `"casting"` archetype → willpower Training
- Default → vitality Training

### Config (in `config.balance.go`)
- `PackScalingEnabled` (default true)
- `PackSurvivalRounds` (default 10) — rounds together before bonus
- `PackBonusTrainingPts` (default 1) — Training points per bonus
- `PackMaxBonus` (default 5) — max total bonus per mob

Called from `NewRound_MobRoundTick.go` before the per-mob loop. The hook handles
room messaging and world event emission (avoids import cycle with `rooms` package).

---

## Mob Mutation Acquisition

Mobs accumulate `MutationProgress` during combat, using the same threshold system
as players but at a reduced rate (`MobMutationRate`, default 0.3 = 30% of player rate).

### How It Works
- Processed in `NewRound_MobRoundTick.go` inside the per-mob loop (after condition
  triggers, before `Validate()`)
- Guard: `MobMutationEnabled` config + mob must be in combat (`Aggro != nil`)
- Progress: `+= MutationProgressGainPerRound * MobMutationRate`
- Threshold: same `MutationBaseProgress * MutationProgressScale^load` formula
- On acquire: uses `mutations.GetWeightedPool()` and `RollAcquisition()`
- On deepen: uses `mutations.RollDeepening()`
- Room flavor text emitted for mutation events
- World events emitted with significance based on mutation rarity:
  - Rarity >= 8 → Global
  - Rarity >= 5 → Regional
  - Rarity < 5 → Local
  - Deepening to level 3 → bump one tier

### Config (in `config.balance.go`)
- `MobMutationEnabled` (default false — opt-in)
- `MobMutationRate` (default 0.3)

Persistence handled automatically — `MobInstanceData` saves `Mutations` and
`MutationProgress` fields.

---

## Special Mob Types and Behaviors

### Tameable Mobs
```go
// Check if mob can be tamed by players
func (m *Mob) IsTameable() bool {
    if m.HasShop() {
        return false // Merchants can't be tamed
    }
    if len(m.ScriptTag) > 0 {
        return false // Tagged mobs can't be tamed
    }
    if r := races.GetRace(m.Character.RaceId); r != nil {
        if !r.Tameable {
            return false // Race doesn't allow taming
        }
    }
    return true
}
```

### Persistent vs Temporary Mobs
```go
// Check if mob should despawn when room unloads
func (m *Mob) Despawns() bool {
    if m.HasShop() {
        return false // Merchants are persistent
    }
    return true // Most mobs despawn with room
}
```

## Memory and Performance Management

### Instance Tracking
```go
// Memory usage reporting
func GetMemoryUsage() map[string]util.MemoryResult {
    ret := map[string]util.MemoryResult{}
    
    ret["mobs"] = util.MemoryResult{util.MemoryUsage(mobs), len(mobs)}
    ret["allMobNames"] = util.MemoryResult{util.MemoryUsage(allMobNames), len(allMobNames)}
    ret["mobInstances"] = util.MemoryResult{util.MemoryUsage(mobInstances), len(mobInstances)}
    ret["mobsHatePlayers"] = util.MemoryResult{util.MemoryUsage(mobsHatePlayers), len(mobsHatePlayers)}
    
    return ret
}

// Recent death tracking
func TrackRecentDeath(instanceId int) {
    recentlyDied[instanceId] = int(util.GetRoundCount())
}

func RecentlyDied(instanceId int) bool {
    // Automatic cleanup of old entries
    if len(recentlyDied) > 30 {
        roundNow := int(util.GetRoundCount())
        for k, v := range recentlyDied {
            if roundNow-v > 15 {
                delete(recentlyDied, k)
            }
        }
    }
    
    _, ok := recentlyDied[instanceId]
    return ok
}
```

## Authored Stats Live in `base:`, Not `training:`

A mob template's stat values are authored under `character.stats.<stat>.base`.
`training` is reserved for what progression adds *after* the mob spawns, and
must be zero in any template.

This was the opposite convention until 2026-08-22, when 599 of the 641 templates
authored `training:` directly (values from -188 to 100000). U10b-0 makes the
progression curve read `Training` as its difficulty rank, so a template carrying
its values there starts partway down the decay curve and can be frozen outright
by the gain cap at spawn. `tools/fold_mob_training_to_base.py` performed the
move as `base_new = species_base + training`; it is a line-based transform
precisely so the 21 explanatory comments inside those stat blocks survive.

Two things enforce and explain the convention:

- `template_training_test.go` — `TestNoMobTemplateCarriesAuthoredTraining` walks
  the configured mob data root and fails with the file and line of every
  offender. It matches both YAML shapes: block (`      training: 12`) and flow
  (`    strength:    {training: 35}` — six templates use the latter, and an
  anchored pattern silently passes all 36 of their entries).
- `docs/schemas/mob.md` section 4 — the authoring guidance a builder reads.

Omitting a stat entirely is still the right default: `characters.Validate` fills
an absent `base:` from the species record, so that stat keeps tracking future
species rebalances. Author `base:` only where the mob should differ from its
species. Note that an explicit `base: 0` is honoured rather than hydrated, via
`stats.StatInfo.BaseAuthored` — two mobs depend on it.

Phase C of U10b-0 **has shipped**: the runtime `statpool` distribution lands in
`.Base++`, not `.Training++`, so **`Training` means gains-since-spawn for mobs
exactly as it does for players.** Nothing but progression writes it.

The caps follow from that. `MobStatTrainingCap` and `MobSkillTrainingCap` cap
**gains**, not value, so a mob authored at base 250 is no harder to train than
one at 180 — which the older value cap got wrong. They are enforced inside
`characters.ProgressionChanceForStat` / `ProgressionChanceForSkill`, not in the
`Check*` functions. The legacy `MobStatCap` / `MobSkillCap` knobs still exist in
the balance config and are still validated, but they are superseded and enforce
nothing; a reference to them reads plausible and is wrong.

### Instance saves carry a schema version, and the gate is load-bearing

`MobInstanceData.SchemaVersion` (`instance_save.go`) is `InstanceSchemaVersion`
(currently **1**) on anything written since Phase C. **Absent, i.e. zero, means
the file predates Phase C**, when a saved `Training` value was three things
fused together:

```
saved = authored + spawnPool + gains
```

`LegacyTrainingToGains(mobId, saved)` (`migration_legacy_training.go`) separates
them on load, recovering `authored` as `template.Base - species.Base` (exact,
because Phase A folded authored `training:` into `base:`) and `spawnPool` as
`template.StatPool` (exact in total). Two deliberate refusals:

- **It will not guess the per-stat split of the pool evenly.** That split was
  random and never recorded. An even split would be badly wrong for
  archetype-weighted mobs, so the subtraction is distributed proportionally to
  each stat's own saved value, preserving the shape.
- **It will not migrate at all when the template or species record is missing.**
  It returns the input unchanged, because refusing beats corrupting a value with
  a guessed baseline.

**Do not weaken the `SchemaVersion` gate.** Measured over the 266 real legacy
saves on 2026-08-24, re-running the arithmetic on already-migrated values
changes **19** of them — exactly the 19 that retain any gains. The gate, not the
arithmetic, is what makes the load path idempotent; without it every reload
subtracts the pool again. The same gate exists for companions at
`internal/hooks/PlayerSpawn_HandleJoin.go`, which matters more because
companions respawn through `NewMobByIdFresh` and therefore get a *fresh* pool
rolled into `Base` that the saved value would otherwise stack on top of.

Two known limits, neither a defect:

- **Gold-scaled instance mobs over-attribute.** Instance mobs scale their pool by
  gold paid (`rooms/instances.go`), but the save records only the outcome, so the
  migration subtracts the *template's* `StatPool`. The difference is credited as
  gains. Total stat values still come out right; the split between `Base` and
  `Training` does not. Instance-zone saves are ephemeral and are not deployed, so
  this has no production reach.
- **Legacy companions arrive above the cap.** Real migrated pets landed at 12 to
  161 trained points per stat against a `MobStatTrainingCap` of 50, so their
  larger stats are frozen on arrival. This is the cap working on pre-arc
  accumulation reinterpreted as gains. Unlike instance saves, **user saves with
  companions do reach production.**

## File Organization and Persistence

### Zone-Based File Structure
```go
// Automatic file organization by zone
func (m *Mob) Filepath() string {
    zone := ZoneNameSanitize(m.Zone)
    return util.FilePath(zone, "/", m.Filename())
}

func (m *Mob) Filename() string {
    if name, ok := mobNameCache[m.MobId]; ok {
        return fmt.Sprintf("%d-%s.yaml", m.Id(), util.ConvertForFilename(name))
    }
    // Fallback to character name
    filename := util.ConvertForFilename(m.Character.Name)
    return fmt.Sprintf("%d-%s.yaml", m.Id(), filename)
}

// Zone name sanitization
func ZoneNameSanitize(zone string) string {
    if zone == "" {
        return ""
    }
    zone = strings.ReplaceAll(zone, " ", "_")
    return strings.ToLower(zone)
}
```

### Data Loading and Validation
```go
// Load all mob specifications from files
func LoadDataFiles() {
    start := time.Now()
    
    tmpMobs, err := fileloader.LoadAllFlatFiles[int, *Mob](
        configs.GetFilePathsConfig().DataFiles.String() + "/mobs"
    )
    if err != nil {
        panic(err)
    }
    
    mobs = tmpMobs
    clear(mobNameCache)
    
    // Build name cache and validation
    for _, mob := range mobs {
        mob.Character.CacheDescription()
        allMobNames = append(allMobNames, mob.Character.Name)
        mobNameCache[mob.MobId] = mob.Character.Name
    }
    
    mudlog.Info("mobs.LoadDataFiles()", 
        "loadedCount", len(mobs), 
        "Time Taken", time.Since(start))
}
```

## Integration Patterns

### Event System Integration
```go
// Condition application through events
func (m *Mob) AddCondition(conditionId int, source string) {
    events.AddToQueue(events.Condition{
        MobInstanceId: m.InstanceId,
        ConditionId:   conditionId,
        Source:        source,
    })
}

// AddConditionMagnitude (lighting plan 5a) is the mob twin of
// UserRecord.AddConditionMagnitude: it queues the same events.Condition with
// Triggers, Magnitude and the mob's LifeEpoch, so a light spell cast on a mob
// lands at the caster's scaled strength (internal/hooks/light_spell.go).
func (m *Mob) AddConditionMagnitude(conditionId int, triggers int, magnitude float64, source string)

// AddConditionScaled (drink path unification) is the mob twin of
// UserRecord.AddConditionScaled: it queues events.Condition with
// DurationMult and the mob's LifeEpoch. A non-positive multiplier means the
// authored duration. actions.Quaff reaches it through MobActor.
func (m *Mob) AddConditionScaled(conditionId int, durationMult float64, source string)

// AddConditionTickScaled (tick amount at apply, 2026-09-28) is the mob twin
// of UserRecord.AddConditionTickScaled: it queues events.Condition with
// TickScale and the mob's LifeEpoch. hooks.applySpellCondition reaches it
// for a spell condition whose spec has a TickPool, passing the caster's
// spellTickScale; Condition_ApplyConditions computes the per-round amount
// from it where the record lands (hooks.setTickAmountAtApply), so a mob
// caster's heal- or damage-over-time scales with skill and gear exactly
// like a player caster's, on the first cast, not only on a recast.
func (m *Mob) AddConditionTickScaled(conditionId int, scale float64, source string)

// QueueCondition (messaging M6 slice 1) is the mob twin of
// UserRecord.QueueCondition: it queues a condition the producer filled in,
// stamping the mob as the holder and its life epoch. A spell's caster rides
// through it (Caster, CasterCrit, CastStart); the four add doors above are
// this door with their own fields set.
func (m *Mob) QueueCondition(evt events.Condition)

// Command execution through Input events
// All mob commands go through the same event system as player commands
```

### Character System Integration
```go
// Mobs use the same character system as players
type Mob struct {
    Character characters.Character  // Full character integration
}

// Stats and skills defined directly in YAML — no level-based scaling
// Equipment bonuses and stat modifications
// Same skill/stat resolution as players (no special cases)
```

## Usage Examples

### Creating and Managing Mob Instances
```go
// Spawn mob in specific room (stats come from species + statpool)
// forceStatPool=0 means use the mob YAML's statpool value
mob := mobs.NewMobById(mobs.MobId(123), roomId, 0)
if mob != nil {
    // Mob spawned successfully
    room.AddMob(mob.InstanceId)
}

// Schedule mob commands
mob.Command("say Hello there!")
mob.Command("emote waves", 2.0) // Wait 2 seconds
mob.Command("look; smile", 1.0) // Multiple commands
```

### AI Behavior Implementation
```go
// Idle behavior processing (hooks.HandleIdleMobs)
chatterCmd, moveCmd := mob.RollIdle(in, util.Rand)

// Combat initiation
if mob.Hostile && playerInRoom {
    angryCmd := mob.GetAngryCommand()
    if angryCmd != "" {
        mob.Command(angryCmd)
    }
    // Start combat...
}
```

### Social Dynamics

Before a mob fights another mob, check `ConsidersAnAlly` first (an ally is
never a target), then `HatesMob`.

## Dependencies

- `internal/characters` - Character system integration for stats and equipment
- `internal/events` - Event system for command scheduling and condition application
- `internal/conversations` - Multi-mob conversation system
- `internal/items` - Item system for equipment and inventory management
- `internal/species` - Species system for default behaviors and restrictions
- `internal/conditions` - Status effect system for permanent and temporary effects
- `internal/configs` - Configuration management for file paths and timing
- `internal/crafting` - Recipe lookup and ingredient management for crafter mobs
- `internal/skills` - Skill tag types for crafter recipe filtering
- `internal/util` - Utility functions for randomization, file operations, and validation
- `internal/fileloader` - YAML file loading and validation system

## Mob Creation and File Management

### New Mob Creation System

`CreateNewMobFile(zone string) (MobId, error)` (`save.go`) seeds a boot-safe
stub mob in the given zone (or with no zone, for a summon-only template) at
the next free mob id, which is the template cache's highest id plus one, and
persists it through `SaveMobSpec`.

### File System Integration
- **Automatic ID Assignment**: the next id is the cache maximum plus one
- **Cache Synchronization**: every builder save keeps the template cache in step with the files

This comprehensive mob system provides sophisticated NPC management with AI behaviors, social dynamics, file management capabilities, and seamless integration with all other game systems.

---

## Shop Persistence & Living Economy

### Shop State Files
Shop economic state (stock levels, NPC gold, restock timers) persists
separately from mob instance data:

- **Path:** `_datafiles/world/dogmud/shops/{zone}/{mobid}-room{roomid}.yaml`
- **NOT** the same as `mobs.instances/` — do not include in instance save
  cleanup SOP
- Deleting a shop file resets that merchant to template defaults (500g
  starting gold, base stock levels from mob YAML)

### Initialization
`RegisterMobShop(mob *Mob)` is called at mob spawn time. It loads the
persisted `ShopInventory` if the file exists; otherwise it initializes
from the mob's `Character.Shop` seed data (the legacy `[]ShopItem` slice).

### Non-Combatant Flag
Mobs with `non_combatant: true` in their YAML are protected from attack,
theft, and harmful spell targeting. Intended for shop NPCs and other
peaceful characters the player should never be able to kill outright.

### Dynamic Pricing
Prices range from 0.75x (overstocked) to 1.5x (out of stock), driven by
the `ShopAbundanceThreshold` config knob and normalized per item by restock
quantity.

Config knobs (in `config.balance.go`):
- `ShopBuyRatio` — fraction of item value paid when buying player items
- `ShopPriceFloor` / `ShopPriceCeiling` — dynamic price multiplier bounds
- `ShopAbundanceThreshold` — stock level that triggers floor pricing
- `ShopMaterialReserve` — units of each material the NPC holds back
- `ShopGoldReserveRatio` — fraction of StartingGold the NPC won't spend
- `BarterMaxDiscount` / `BarterMaxBonus` — barter skill effect bounds

### NPC Craft Decision Priority
When a crafter mob evaluates what to do on a restock tick, it ranks
candidates in this order:

1. **Self-gear upgrade** — craft equipment that is strictly better than
   what the mob currently wears (`IsUpgrade()` comparison)
2. **Profitable stock** — craft items where product value > material cost
3. **Profitable salvage** — break down overstock into scarce materials

The `ShopMaterialReserve` limit prevents NPCs from consuming all materials
on self-gear. The `ShopGoldReserveRatio × StartingGold` floor prevents
NPCs from spending themselves into poverty on gear upgrades.

---

## Schedules (chunk 3.2)

Mobs with `schedule_id:` set follow daily routines authored in
`_datafiles/world/dogmud/schedules/<zone>/<id>.yaml`. See
`docs/schemas/schedule.md` for the full schema.

- `schedule.go`: `Schedule`, `ScheduleSegment`, `GetSchedule`,
  `CurrentSegment`, `applyScheduleSpawnOverride`, test helpers
  (`RegisterScheduleForTest`, `UnregisterScheduleForTest`), and
  `(*Mob).OffShift()` / `(*Mob).OffShiftLine()` (owner ruling 2026-10-17:
  an awake scheduled mob away from its home room, or in a segment whose
  `target_room` is another room, is off shift and does not trade;
  `rooms.FindMerchant` leaves it out and `actions.RefuseIfShopClosed`
  answers with the segment's `offshift_line`).
- `schedule_loader.go`: `LoadSchedules`, `validateScheduleStandalone`,
  `validateScheduleAgainstWorld`, `SetScheduleWorldValidator` (DI
  injection used in main.go to break the `mobs ← rooms` import cycle).
  Called from `LoadDataFiles` after mob templates load.
- Spawn override: `newMobByIdInternal` calls
  `applyScheduleSpawnOverride` to place scheduled mobs at the
  current segment's target room.
- Crafter activity gate: `TickMobCraft` returns nil when a
  scheduled mob's current segment activity != "craft".

---

## Sleeping (chunk 3.3)

- `sleeper.go`: `OnSleeperWoken(c *characters.Character)`, the central
  wake-event hook, called after the wake's own lines. For a scheduled mob
  it stamps `schedule_wake_round` MiscData so the schedule executor's grace
  cooldown can suppress re-sleep; for any mob it then calls
  `StandWokenSitter`. No-op for players: only `wake` and `stand` get a
  player up.
- `StandWokenSitter(m *Mob)`: a seated mob that is alive and whose death is
  not queued (`DeathQueued`) gets up, free, narrated once by the stander
  registered with `SetWokenSitterStander`; it stamps nothing. Package
  `actions` registers its `standWokenMob` (which wraps
  `actions.StandFromSitting` in the mob's room) from `sit.go`'s `init`,
  since `actions` imports `mobs` and cannot be called from it. A mob on the
  floor stays down (owner 2026-12-14, plan 3b-1b Task 10 addendum B).
- Schedule executor (`internal/hooks/NewRound_IdleMobs_schedule.go`)
  recognizes `activity: sleeping` segments. On entry: `mob.Command("sleep")`
  once at target (a standing mob sits first, `actions.Sleep`). On exit:
  `CancelConditionsWithFlag(conditions.Sleeping)`, then `StandWokenSitter`
  for a mob that was asleep (not the hook: the morning wake stamps no
  grace). The prune pass (`hooks.wokenSeated`) calls `StandWokenSitter` too,
  for a sleep that ran out on its own or any cancel that skipped the hook.
- Grace cooldown: after a forced wake the executor reads
  `schedule_wake_round` from MiscData and suppresses re-sleep for
  `ScheduleWakeGraceRounds` rounds (config, default 50).

---

## Patrols (chunk 3.4)

Mobs with `patrol_id:` set follow waypoint patrols authored in
`_datafiles/world/dogmud/patrols/<zone>/<id>.yaml`. See
`docs/schemas/patrol.md` for the full schema.

- `patrol.go`: `Patrol`, `PatrolWaypoint`, `GetPatrol`,
  `NextWaypoint`, test helpers.
- `patrol_loader.go`: `LoadPatrols`, `validatePatrolStandalone`,
  `validatePatrolAgainstWorld`, `SetPatrolWorldValidator` (DI
  injection used in main.go to break the mobs ← rooms import
  cycle). Called from `LoadDataFiles` before `LoadSchedules`
  (schedule loader cross-checks segment patrol_ids).
- Spawn override: `applyScheduleSpawnOverride` falls back to
  the patrol's first waypoint when a patrol segment has no
  `target_room`.
## Files

| File | Purpose |
|------|---------|
| `mobs.go` | The `Mob` type, spawn, registry |
| `save.go` / `instance_save.go` | Template and instance persistence |
| `memory.go` | Memory reporting |
| `mobs_path.go` | Pathing state (`pathto`) |
| `pathto.go` | `PathtoFoundOnly`, the `pathto found` word for a planner's errand, and `PathtoCommand`, the line builder (#781) |
| `schedule.go` / `schedule_loader.go` | Daily NPC schedules |
| `patrol.go` / `patrol_loader.go` | Patrol routes |
| `sleeper.go` | Sleep state for scheduled NPCs |
| `packmates.go` / `pack_roaming.go` / `pack_scaling.go` | Pack behaviour |
| `combat_memory.go` | What a mob remembers about a fight |
| `attack_rejection.go` | Non-combatant and attack-refusal rules |
| `crafter.go` | `TickMobCraft` and mob crafting |
| `test_helpers.go` | Test fixtures |

**Spawning shallow-copies the template** (`mob := *m`), so pointer, map and
slice fields are shared with it. Deep-copy anything a mob instance must own.

`newMobByIdInternal` currently copies: `Character.Skills`, `Character.SpellBook`,
`Character.Mutations`, `Character.Shop`, `Mob.Groups`, `Character.Items` /
`ComponentItems` / `PotionItems`, plus fresh `PlayerDamage` / `Conditions` / state
machines. Everything else on the template is either read-only at runtime or
lazily allocated only when nil (e.g. `MiscData`, `Cooldowns`, `Settings`,
`SkillUseCount`, `StatUseCount`, `ClusterAffinity`, `VisitedZones`,
`tempDataStore`, `playersAttacked`) — a nil template field means the first
per-instance write allocates on the instance, which is safe. Before adding a
new per-instance write to a template-sourced field, check which of those two
categories it is in. `internal/mobs/spawn_template_isolation_test.go` guards
the copies.

- `Character.Discoveries` is deep-copied at spawn (#781), so a mob's search
  find or a secret exit learned behind its leader stays with that instance.
  Discoveries are not saved in `MobInstanceData`; a fresh spawn has found
  nothing.

## WalkItems (walk_items.go)

`(*Mob).WalkItems` walks the mob's character (`Character.WalkItems`). A
mob's pack exists only in memory (instance files keep equipment only), so
the bauble sweep sees it through this live walk alone.

## The item tick (lighting 5e)

A spawned mob holding an item with a behaviour tree (a keeper's Oil Lantern,
from the template or the saved instance) joins `items`' holder index at the
end of `newMobByIdInternal` (`Character.IndexTreedItems`), so the item tick
reaches it. `Mob.AdoptCharacter` does the same for a character swapped in
afterwards.

## Idle roll (#317)

`idle_roll.go`: `IdleClass` (`IdleChatter`, `IdleMovement`), the verb
table `idleVerbClass` (chatter: emote, say, consume, cast, wear, alchemy;
movement: wander, sneak, portal; an unknown verb rolls as chatter and
`internal/guards/idle_verb_class_guard_test.go` fails on one in shipped
content), `IdleVerb`, `ClassifyIdleVerb`, `IdlePool`, `SplitIdlePool`,
`IdleRollInput`, `IdleChances`, `RollIdle`, `WanderScale`,
`CommandNoSplit`.

- chatter chance = AL x `MobIdleChatterScale` x zone `ambientmultiplier`
  x chatter entries / pool size; movement chance = AL x
  `MobIdleMovementScale` x mob `wandermultiplier` x zone
  `wandermultiplier` x movement entries / pool size. At every multiplier
  1.0 the rates equal the old single roll's divided by 0.99 (the 1% forced
  blank is gone).
- `ActivityLevel` is never written by the roll; combat AI reads it.
- `Mob.WanderMultiplier` (yaml `wandermultiplier`): a pointer, nil = 1.0,
  0 = never, negative refuses boot (`Validate`). Spawned instances share
  the template's pointer, so nothing may write through it.
- `CommandNoSplit` queues one input whole; `Command` still splits on `;`
  (the loot goblin's multi-command entries rely on it).
- `sneak` rides the movement roll but is not a move: it hides in place
  and telemetry never counts it.
