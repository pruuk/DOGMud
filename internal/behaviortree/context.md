# behaviortree — Package Documentation

## Overview

The `behaviortree` package implements an event-driven AI engine for mob
behavior. Behavior trees are declarative YAML files that define how a mob
responds to game events. They are evaluated before JS scripts and dialogue,
giving them first-priority on all handled events.

When an event fires for a mob (player asks a question, gives an item, idle
tick, etc.), `TryMobBehavior`:

1. Resolves the mob's per-mob tree by template mob ID (lazy file load on
   first request; a missing or unloadable file records a **negative cache**
   entry via `SetNoTree` to skip future file-system checks).
2. If a per-mob tree exists, creates an `EvalContext` and evaluates it. If
   it returns `Success`, the per-mob tree owns the event — done, `true`.
   If it returns `Running`, it also owns the event (the tree claimed it
   and is mid-progress — a delay countdown, an in-flight goal plan that
   already queued a command) — done, `false`, legacy path, no archetype.
3. Only if the per-mob tree is absent or returned `Failure` AND the mob
   declares a `behavior_archetype`, resolves the archetype tree (same lazy
   load + `SetNoArchetype` negative cache, warn-once on a missing file)
   and evaluates it with a **fresh** `EvalContext` (same shared
   per-instance `BehaviorState`). Returns `true` on `Success`.
4. Otherwise returns `false` and the caller runs the legacy path.

**Composition rule (2026-08-15): a per-mob tree SPECIALIZES its declared
archetype, it does not replace it.** A per-mob tree that returns `Success`
or `Running` owns the event; one that returns `Failure` falls through to
the declared archetype, then to the caller's legacy path. Before this
rule, the archetype was consulted only when no per-mob file existed at
all, so the file's mere presence silently disabled the mob's declared
brain — 34 production mobs (including the entire bandit camp, whose
per-mob party overlays handle only `mob_idle`) had dead combat archetypes
with no diagnostic.

Because both trees of a composed mob share one per-instance
`BehaviorState`, archetype trees compile under the root label `arch`
(per-mob and room trees use `root`) so positional cooldown/delay decorator
state keys (`<path>_cooldown` / `<path>_delay`) cannot collide across the
two trees.

---

## File Path Convention

```
_datafiles/world/dogmud/behaviors/{zone}/{mobId}-{convertedName}.yaml
```

- `zone` is the mob's zone folder name (sanitized with `ZoneNameSanitize`).
- `mobId` is the integer mob template ID.
- `convertedName` is the mob's display name passed through
  `ConvertForFilename` (lowercase, keep a-z/0-9, drop apostrophes, all
  other characters become underscores).

**Example:**
- Zone: `Startland`, Mob ID: `14`, Name: `Barmaid Dal`
- Path: `behaviors/startland/14-barmaid_dal.yaml`

Behavior trees live parallel to `mobs/`, **not inside it**. The mob loader
panics if it encounters unknown YAML keys in the mobs directory.

---

## YAML Format

Every file has a single top-level `tree:` key whose value is a node
definition. A node definition has a `type` field plus type-specific fields.
Any node may include an `event:` field to restrict evaluation to one event
type (see Event Types below).

**Node types:** `selector`, `sequence`, `condition`, `action`, `decorator`

**Condition nodes** use `check: <name>` and place parameters as siblings:

```yaml
type: condition
check: keyword_match
keywords: [quest, task, help]
```

**Action nodes** use `do: <name>` and place parameters as siblings:

```yaml
type: action
do: respond
user_text: "I could use your help."
hints: "She may know where the missing shipment went."
```

**Decorator nodes** use `mod: <name>` and require a single `child:` block:

```yaml
type: decorator
mod: cooldown
rounds: 10
child:
  type: action
  do: emote
  text: adjusts her apron.
```

### Full Example Tree

```yaml
tree:
  type: selector
  children:

    # Player chose the talk topic `to_plymouth` (behavior: true in the
    # dialogue file; the Stillwater ferry agent 9571 ships this shape)
    - type: sequence
      event: player_topic
      children:
        - type: condition
          check: topic_is
          topic: to_plymouth
        - type: action
          do: board_ferry
          destination: plymouth
          routes:
            plymouth: stillwater_np_packet

    # Player gives the quest item too late: say why and hand it back. The
    # hand-in itself is a dialogue topic, never a tree branch (#375 R7).
    - type: sequence
      event: player_give
      children:
        - type: condition
          check: item_matches
          item_id: 30001
        - type: condition
          check: player_has_quest
          quest: "10-end"
        - type: action
          do: say
          text: "You already brought me that. Keep it."
        - type: action
          do: return_item

    # Idle emote with cooldown
    - type: decorator
      event: mob_idle
      mod: cooldown
      rounds: 15
      child:
        type: action
        do: emote
        text: wipes down the counter absently.

    # Combat — flee at low health
    - type: sequence
      event: mob_hurt
      children:
        - type: condition
          check: mob_health_below
          percent: 20
        - type: action
          do: flee
```

---

## Event Types

| Event | Trigger | Notable Context |
|-------|---------|-----------------|
| `player_topic` | Player chose a `behavior: true` talk topic (`internal/conversation`, #375 R12); `ask` fires no tree event since #375 (`player_ask` is gone) | `Text` = the topic's key, read by `topic_is` |
| `player_give` | Player gives an item to the mob that no talk topic wants (an ordinary give, after the transfer); or a hand-back: a topic wants the item but none is eligible, so it never left the player (`give_handback.go`) | `ItemId` = item given; `ItemUUID` = that exact instance; `HandBack` non-nil on a hand-back |
| `mob_idle` | Mob's periodic idle tick fires | No player context |
| `mob_hurt` | Mob takes damage in combat | `UserId` = attacker |
| `caught_planting` | The mob caught someone planting an item on it (`actions.plantOnMob` through `mobs.FireCaughtPlanting`, #375 phase 7) | `UserId` = planter, 0 for a mob |
| `ambush_foiled` | An opening strike from hiding at the mob threw a swing and won none, melee (`hooks.applyCombatProgression`) or a missed same-room shot (`actions.fireAmbushFoiled`), through `mobs.FireAmbushFoiled`. Not raised if the mob died of it | `UserId` = striker, 0 for a mob |
| `mob_die` | Mob's health reaches zero | `UserId` = killing player |
| `mob_flee` | Mob successfully flees combat | No player context |
| `player_enter` | A player enters the mob's room | `UserId` = player |
| `item_idle` | Item trees only: once a round from the item tick (`hooks.ItemRoundTick`, lighting 5e) | `RoomId` = the item's room; the subject is `ctx.Item` |
| `on_equip` / `on_unequip` | Item trees only: the item was put on / taken off (`hooks.ItemEquipEvents`, item behaviour slice 2) | `ctx.Item.Slot` = its slot on equip, "" on removal |
| `on_kill` | Item trees only: the holder had a hand in a kill; every worn treed item (`hooks.MobDeathItemProcs`); kill lines and `on_kill` procs (ruling S4) | `ctx.Item.Slot` = its slot; `Proc` nil |
| `on_hit` / `on_spell_hit` | Item trees only: the holder's weapon hit, or its spell landed (`hooks.fireItemProc`, item behaviour slice 3) | `ctx.Item.Slot` = `weapon`; `Proc` = opponent, room, damage |
| `on_block` | Item trees only: the holder blocked (`hooks.fireItemProc`) | `ctx.Item.Slot` = `offhand`; `Proc` |
| `on_grapple` | Item trees only: a grapple round, each side of the hold (`hooks.fireItemProc`) | `ctx.Item.Slot` = `body`; `Proc` |
| `on_hunger_feeding` | Item trees only: a hungry weapon fed on its holder (`hooks.tickHunger`), paced by `HungerFeedingLineCooldownRounds` | `ctx.Item.Slot` = `weapon` |

Any node may include `event: <type>` to skip that branch when the event
does not match. Nodes without an `event` field evaluate on all events.

**Give hand-backs** (`give_handback.go`, #375 review M1). When a talk topic
wants an item but none is eligible, `conversation.Give` keeps the item with
the player and fires `player_give` with `EventContext.HandBack` set (a
`*GiveHandBack`). Only a branch written for that item answers: an event
branch must hold an `item_matches` condition naming it (`namesItem`) and use
only speech actions and `return_item` (`handBackActions`, `handBackSafe`);
any other branch is skipped whole before it speaks, and any other action
fails without acting, so a hand-back never credits. `return_item` then moves
nothing, says "<npc> hands back the <item>.", and sets
`GiveHandBack.Returned`; without it the caller prints its own hand-back line.
A catch-all give branch ("I have no use for this.") answers ordinary gifts
only.

### Combat Phase transition events (chunk 0)

These events fire ONCE per state transition (not per round):

- `mob_engaging` — fires when Combat Phase transitions Idle → Engaging
  (e.g., on attack command or attack btree action).
- `mob_engaged` — fires when Engaging → Engaged completes (after the
  RoundsUntil weapon-wait countdown).
- `mob_disengaging` — fires when Engaged → Disengaging (flee initiated). Before
  flee parity slice 4a a mob's flee resolved instantly outside `CombatPhase`,
  so this event never actually fired for a mob; it does now that
  `actions.BeginFlee` drives every mob flee through the same transition a
  player uses.
- `mob_combat_ended` — fires when any state transitions to Idle (combat
  ends for any reason: target died, flee succeeded, force-idle, etc.).

Tick events (`mob_combat_round`, `mob_idle`) fire per-round-while-in-state.
Transition events fire at the moment of state change.

Future chunks (1-5) will add transition events for their machines.

---

## Condition Reference

Condition nodes use `type: condition` with `check: <name>`.

### Keyword & Text Matching

| Condition | Params | Description |
|-----------|--------|-------------|
| `keyword_match` | `keywords` (list) | Matches any word in event Text. |
| `topic_is` | `topic` (string), `topics` (list), or both | A `player_topic` event carrying one of these topic keys (`topics.go`, #375 R12). `TopicIsKeys(params)` reads them for the condition, `TopicKeysInFile` (the dialogue validators) and `cmd/dialoguecheck`. Hadwen's rite answers `topics: [begin, rite_wait]`. `QuestGrantsInFile(path)` lists a tree's `grant_quest` actions as `TreeQuestGrant` (token, the branch's event, and the `topic_is` keys a sequence checks before the grant), for the quest loop rules and walkthrough (`questworld.Registry().External`). |

### Player State

| Condition | Params | Description |
|-----------|--------|-------------|
| `player_has_quest` | `quest` (string) | Player holds the quest token. |
| `player_missing_quest` | `quest` (string) | Player does not hold the token. |
| `player_has_item` | `item_id` (int) | Player has item in inventory. |
| `player_has_gold` | `amount` (int) | Player has at least N gold. |
| `player_has_flag` | `flag_key`, `flag_value` (strings) | Quest flag matches. |
| `player_has_spell` | `spell` (string) | Player knows the named spell. |
| `player_has_mutation` | `mutation` (string, optional) | Player holds the named mutation, or any mutation when `mutation` is omitted. |
| `player_has_misc_data` | `key`, `value` (strings) | Misc data key equals value. |

### Mob State

| Condition | Params | Description |
|-----------|--------|-------------|
| `mob_in_combat` | none | Mob's Aggro field is non-nil. |
| `mob_health_below` | `percent` (int) | Health < N% of max HP. |
| `mob_at_home` | none | Mob is in its home room. |
| `mob_at_target_room` | none | Success when mob is at its current schedule segment's target_room; Failure when no schedule, no current segment, or in transit. |
| `mob_has_condition` | `condition_id` (int) | Mob currently has the condition. |
| `state_equals` | `key`, `value` (strings), `per_player` (bool, optional) | BehaviorState string equals. With `per_player: true` the key is kept once per triggering player (`<key>:<user id>`, `stateKey` in `actions_state.go`); with no triggering player it fails. |
| `state_greater_than` | `key` (string), `value` (int) | BehaviorState int > value. |
| `forager_state_is_foraging` | none | True when forager state machine is in Foraging state (chunk 2.9). |

### Environment

| Condition | Params | Description |
|-----------|--------|-------------|
| `time_of_day` | `period` ("day", "night", "lamplit", or "after_dusk" with `hours` N) OR `range` ("`<start>-<end>`", 24h format, e.g., `"9-17"`; wraps midnight when start > end). When both set, `range` takes precedence. | In-game time of day. Range uses `[start, end)` semantics (inclusive start, exclusive end). Empty range (`"5-5"`) always Failure; full-day range (`"0-24"`) always Success; both log a warning once. `after_dusk` (lighting 5e) is true from the unrounded night boundary until N game hours later (`gametime.GameDate.HoursAfterDusk`); a missing or non-positive `hours` logs once and fails. `lamplit` (lighting plan 6) is `gametime.LampsLit()`, the test the biome street lamps (`rooms.BiomeInfo.StreetLamp`) read: night, or the clear-sky celestial light, attenuated by the dimmest street-lamp biome's sky fraction (`gametime.StreetLampSkyFraction`), rounding to a level below `LightDimBelow`; the arch lantern's `dusk_to_dawn` tree uses it so the lantern changes in the same round as the street lamps. An unknown `period` is not validated at load; it simply fails. Malformed ranges log an error once and return Failure. |
| `round_mod` | `n` (int) | `round % n == 0`. |
| `random_chance` | `percent` (int) | N% probability. |
| `players_in_room` | none | At least one player in the room, and the mob can make out the room (`mobCanSee`, below). |
| `player_in_room_missing_quest` | `quest` (string) | ANY player in the room lacks the token. For ambient/idle branches (`mob_idle` has no triggering player, so `player_missing_quest` can't gate them). |
| `player_in_room_has_quest` | `quest` (string), `missing` (optional string) | ANY player in the room holds the token. Mirror of the above. ANDing has/missing variants can match *different* players in a shared room, so only pair them where the room is effectively single-player (e.g. the solo ephemeral newcomer antechamber). In a shared room use `missing`: the same player must hold `quest` and lack `missing` (Cleric Hadwen's ambient lines). |
| `item_matches` | `item_id` (int) | Event ItemId matches. `player_give` only. |
| `multiple_enemies` | none | More than one player + charmed mob in room, gated on `mobCanSee` like `players_in_room`. |

**The sight gate (`sight.go`).** `mobCanSee(mob, room)` gates target
acquisition (`condPlayersInRoom`), the enemy count (`condMultipleEnemies`) and
party aggro (`engageHostilePlayerInRoom` in `actions_party.go`). Since
lighting plan 5d (ruling D8, owner 2026-09-30) it is true at `SightFull` AND
at `SightShapes` from any cause, natural dim light or infravision, read from
`messaging.ParticipantSight` directly: a mob acts on a figure it can make
out, so every mob in a dim room now engages, and a heat-sensing mob (the
Chrysalis Phantom, the condition-85 mobs) acts in darkness its reach covers.
This overturns slice F's `SightFull`-only ruling. It deliberately does NOT
call `messaging.CanSeeSightImpairedOnly` any more: that stays `SightFull`
only because combat's darkness penalty reads it. A nil mob or room reads true.

### Combat Assessment

| Condition | Params | Description |
|-----------|--------|-------------|
| `target_power_ratio_above` | `value` (float) | True when self_power / target_power > value. Target resolution: `Event.UserId` → `Aggro.MobInstanceId` → `Aggro.UserId`. Returns Failure if no target resolvable or value missing/zero. |
| `target_power_ratio_below` | `value` (float) | Mirror of `_above`: true when ratio < value. |

### Stealth & Visibility (chunk 1)

Post-chunk-1, hidden-state conditions read via the `Character.IsHidden()`
predicate, which consults the Awareness machine instead of the condition #9 flag.
Conditions now reflect the canonical awareness state, not the side-effect
condition.

| Condition | Params | Description |
|-----------|--------|-------------|
| `mob_is_hidden` | none | True when self.Awareness.IsHidden() (previously checked condition #9). |
| `mob_is_tracking` | none | True when self carries condition 86 (Track status). Used to gate track-related actions. |
| `room_has_hidden_entity` | none | True when room contains at least one hidden mob or hidden player. |
| `target_has_gold` | `min` (int) | True when the resolved PLAYER target has at least N gold. Mob targets always return Failure. |
| `target_is_hidden` | none | True when the resolved target.Awareness.IsHidden() (previously checked condition #9). |

### Position & Grapple (chunks 4a + 4b)

Registered in `conditions_position.go`. All conditions read the
Position FSM via the `Character.IsXxx()` predicate family. The legacy
`CombatPosition` enum is fully removed (T21 sunset).

**Chunk 4a — per-state and rollup predicates (10):**

| Condition | Params | Description |
|-----------|--------|-------------|
| `mob_is_standing` | none | True when `self.IsStanding()` (Position FSM Standing). |
| `mob_is_prone` | none | True when `self.IsProne()` (face-down knockdown). |
| `mob_is_grappling` | none | True when `self.IsGrappling()` (any of the 11 grapple states). |
| `mob_in_mount` | none | True when `self.IsMount()`. |
| `mob_in_guard` | none | True when `self.IsGuard()`. |
| `mob_in_clinch` | none | True when `self.IsClinch()`. |
| `mob_in_top_dominant` | none | True when `self.IsTopDominant()` (Mount / SideControl / KneeOnBelly / NorthSouth / Crucifix / BackGround). |
| `target_is_standing` | none | True when aggro target `IsStanding()`. |
| `target_is_prone` | none | True when aggro target `IsProne()`. |
| `target_is_grappled` | none | True when aggro target `IsGrappling()`. |

The chunk-4a predicates intentionally cover the commonly-queried
positions only; the full 14-state predicate API is available on
Character (`IsSupine`, `IsBackStanding`, `IsSideControl`,
`IsKneeOnBelly`, `IsNorthSouth`, `IsCrucifix`, `IsBackGround`,
`IsHalfGuard`, `IsTurtle`) for future primitives if archetype YAMLs
need finer-grained checks.

**Chunk 4b — control-axis predicates (5):**

Note: `mob_control_at_least` was deleted in chunk 4b-fixup T19. The old
`ControlLevel` gradient (a five-tier drift needle) was removed in T18
and replaced with a simpler per-round outcome model (Hold / Advance /
Degrade / Reversal / Escape) and `GrappleData.IsControllerRole` bool.
Use `mob_is_in_control` / `mob_is_being_controlled` for binary
controller checks, or `mob_low_grapple_stamina` for resource-based
gating.

| Condition | Params | Description |
|-----------|--------|-------------|
| `mob_is_in_control` | none | True when `self.IsController()` — controller side of a grapple pair. Replaced the deleted `HasCondition(ConditionGrappleController)` check (S4 shipped). |
| `mob_is_being_controlled` | none | True when `self.IsBeingControlled()` — controlled side. |
| `mob_low_grapple_stamina` | none | True when `self.IsLowGrappleStamina()` — stamina fraction below `GrappleStaminaLowThreshold` (config, default 0.25). Drives the "I'm gassed" archetype reactions. |
| `target_is_in_control` | none | True when aggro target `IsController()`. |
| `target_is_being_controlled` | none | True when aggro target `IsBeingControlled()`. |

The control-axis primitives let mob archetypes react to the per-round
drift mechanics introduced in chunk 4b — for example, a wrestler
archetype can press the advantage when `target_is_being_controlled`,
or a brawler archetype can disengage when `mob_low_grapple_stamina`
fires.

**Chunk 4d — submission primitives (3)** registered in
`conditions_submission.go`:

| Condition | Params | Description |
|-----------|--------|-------------|
| `mob_can_submit_top` | none | True when `self.IsController()` AND `position.IsTopSubEligible(state, controlLevel)` — mob is on the controller side with top-attack subs available at the current control level. |
| `mob_can_submit_bottom` | none | True when `self.IsBeingControlled()` AND `position.IsBottomSubEligible(state, controlLevel)` — mob is on the controlled side with reversal subs available. |
| `mob_submission_policy_is` | `policy` (string: "mercy"/"subdue"/"cripple"/"lethal") | True when `mob.Character.SubmissionPolicy` matches the given string. Used by archetype branches that vary tactics by policy (e.g., a boss that acts differently when set to lethal). |

These primitives are informational — the submission itself fires
automatically via `Position_SubmissionTick.go` regardless of btree
state. Use them to branch on context (e.g., taunt before a sub attempt,
or switch to a defensive posture when `mob_can_submit_bottom` is true).

---

## Action Reference

Action nodes use `type: action` with `do: <name>`. Actions marked **delayed**
are subject to perception-scaled reaction delays (see below).

### Communication — delayed

| Action | Params | Description |
|--------|--------|-------------|
| ⚠️ `try_reload` was REMOVED. Firing chambers its own next round, so an archer never needs a turn to reload. The node also made a skullduggery-capable archer `sneak` into cover first, which was the only place an archer took cover on its own; re-adding a "take cover" beat is worth more than it used to be, since hiding before a shot now earns the ambush. Left for the behaviour arc. | | |
| `respond` | `user_text` (string), `room_text` (optional), `hints` (optional) | Sends text to triggering player; `room_text` to others; `hints` shown as a hint line. |
| `say` | `text` (string), `to_actor` (bool, optional) | Mob says text to the whole room. With `to_actor: true` it is addressed to the triggering player via `sayto @<id>` ("says to you" for them, "says to <name>" for the room). |
| `emote` | `text` (string) | Mob emotes (no "says" prefix). |

### Quest & Flags — instant

| Action | Params | Description |
|--------|--------|-------------|
| `grant_quest` | `quest` (string) | Grants quest token to player. |
| `grant_quest_to_user` | `quest` (string) | Alias for `grant_quest`. |
| `set_quest_flag` | `flag_key`, `flag_value` (strings) | Sets quest flag on player. |

### Item & Gold — instant

| Action | Params | Description |
|--------|--------|-------------|
| `give_item` | `item_id` (int) | Gives one item copy to player. |
| `give_item_multiple` | `item_id` (int), `count` (int, default 1) | Gives N copies to player. |
| `stock_item` | `item_id` (int), `max` (int, default 1) | The acting mob gains one copy through the acquire seam while it carries fewer than `max`, counting every carry list. Fails with no change on a full pocket, or for a dead or charmed mob, so a line after it in a sequence is said only on a refill. |
| `return_item` | none | Returns the event's item to the player (for `player_give` rejection). Hands back the **real** item off the mob's inventory (found via `ctx.Event.ItemUUID`, else the newest `ctx.Event.ItemId` match), never a fresh copy. Fails if the mob isn't holding it. The "hands back" line hides the NPC's name at the player's sight (#454). On a give hand-back the item is still the player's: nothing moves, the line is said, and `GiveHandBack.Returned` is set. |
| `take_item` | `item_id` (int) | Removes first matching item from player. |
| `give_gold` | `amount` (int) | Adds N gold to player. |
| `take_gold` | `amount` (int) | Subtracts N gold (floor 0). |

### Movement & Combat — delayed

| Action | Params | Description |
|--------|--------|-------------|
| `move` | `direction` (string) | Mob moves in direction. Movement parity 4b: `actMove` quotes the step first (`actions.QuoteMobStep`) and returns `Failure`, issuing nothing, when the mob cannot currently pay for it. `actGoToCallerRoom` (packmate-rescue navigation, `actions_mob.go`; it heads through `Room.FindKnownExitTo`, so a secret exit only once the mob found it, #781 ruling 13) and `actMoveTowardTracked` (scout tracking, `actions_scout.go`) quote the same way and fail the same way; before this slice all three issued a step regardless of cost. |
| `attack` | none | Mob attacks the triggering player; if none, picks random player in room. |
| `flee` | none | Flee parity slice 4a: in combat, issues `flee` (the mob's `BeginFlee`/`ResolveFlee` escape, gated, costed, and blockable like a player's). Out of combat, it walks instead, issuing `go <dir>` via `pickRetreatExit` (unlocked exits the mob knows: a secret exit only once found, #781 ruling 13), because a flee out of combat now refuses; this keeps an out-of-combat authored `do: flee` (e.g. the thief's post-steal escape) working. Movement parity 4b: that walk is quoted first (`actions.QuoteMobStep`, as `move` does) and the node returns Failure, queuing nothing, when the mob cannot pay for the step. |
| `cast` | `spell` (string) | Mob casts the named spell. The action only starts the cast; while a mob is fold-casting in combat its round skips the `mob_combat_round` dispatch (`hooks.DoCombat` `continue`s after `handleMobFoldCasting`), so those branches wait until the cast ends. A spell with `min_cast_rounds` (#480) holds the cast open that many rounds and shows its `wait_observer` line each held round, so a boss telegraph is just the cast: its `cast_observer` line is the announce (see the crash-site discharges). Do not add a `send_room_text` beside it: that is plain `room.SendText`, which names the caster in the dark and prints even when the cast fails. |

### Combat Targeting — instant

| Action | Params | Description |
|--------|--------|-------------|
| `target_weakest_mob_in_room` | `ratio_below` (float, default 1.0) | Scans `room.GetMobs()`, picks the mob with the lowest power ratio relative to self that the caller's `HatesMob` returns true for, sets it as Aggro. Skips self, dead, non-combatant, same-owner companions, and mobs the caller doesn't hate. Players are NOT scanned. Returns Success on a pick, Failure otherwise. |
| `target_random_player_in_room` | none | Picks a random player in the current room and sets them as Aggro. Returns Success on a pick, Failure if no players. |

### Skullduggery — varied delays (chunk 2.7)

| Action | Params | Description |
|--------|--------|-------------|
| `try_defuse` | none | Invoke `actions.Defuse` on the first trap found in room (delayed). Scans containers then exits. |
| `try_plant` | `item_tag` (string, e.g. "copper coin") | Invoke `actions.Plant` with the named item from backpack (delayed). Failure if item not found or not in backpack. |
| `try_sneak` | none | Invoke `actions.Sneak` (delayed). Success when self enters or is already in the hidden state. |
| `try_steal` | none | Invoke `actions.Steal` against the resolved target (delayed). Target resolution uses Event.UserId or Aggro fallback. |
| `try_shadow` | none | Invoke `actions.Shadow` against the resolved target (delayed). Requires self already hidden. |

### Scout — varied delays (chunk 2.8)

| Action | Params | Description |
|--------|--------|-------------|
| `move_toward_tracked` | none | Reads condition 86 + tracking misc data; dispatches `go <direction>` toward the tracked entity (delayed). Fails silently if condition/data missing. |
| `try_scan` | none | Invoke `actions.Scan` (no delay). Sweeps adjacent rooms (nobody behind a locked exit, #427); on hostile sighting sets ctx.SoftTarget; returns Success on any sighting (Failure when HostileOnly and no hostile found). |
| `try_search` | none | Invoke `actions.Search` (no delay). Three-tier discovery (exits/stashed/hidden nouns); promotes first hidden hostile to ctx.SoftTarget; ignores Tier-1/Tier-3 non-hostiles. |
| `try_track` | `target_from` (optional string: "event" or "aggro") | Invoke `actions.Track` (no delay). Reads trail from target (trail-sniff); or activates tracking on resolved target. On adjacent-trail hit applies condition 86; seeds ctx.SoftTarget. |

### Foraging & Salvage — varied delays (chunk 2.9)

| Action | Params | Description |
|--------|--------|-------------|
| `try_forage` | none | Invoke `actions.Forage` (instant). Success on item found, Failure on miss/cooldown/wrong-biome. Requires mob to have forager profile for the current biome. |
| `try_salvage` | `item_uuid` (optional string) | Invoke `actions.Salvage` (instant). Default mode targets first eligible corpse in room (mob death items); optional `item_uuid` param targets a specific item. |
| `wander_territory` | none | Delegates to territory-aware movement (delayed). Uses forager profile neighbor list to pick an adjacent room within home territory, among the exits the mob knows (`Room.PermanentExitsKnownTo`: a secret exit only once found, #781 ruling 13; the territory is authored, the pick is not). Failure without forager profile. |

### Forager Storage — multi-tick (chunk 2.10-followups)

| Action | Params | Description |
|--------|--------|-------------|
| `try_store_excess` | `chest_room` (int, required) | Forager chest-deposit workflow. Multi-tick: each tick advances one step — pathto chest room → unlock lockbox → put storable (bucketed, non-T6) items in lockbox → lock lockbox. Returns Failure if `chest_room` param is missing, satchel has no storable items (`hasStorableForagerItem`), or the chest room has no lockbox container. Engine handles chest-full gracefully: failed puts are no-ops and items remain in satchel for the next cycle. |

The forager's recall (`tickForagerRecalling` in `actions_forager.go`) moves
the mob straight to its anchor room instead of casting fold-recall. It is the
forager's own move, so it calls `actions.InterruptWorkOnMove` before leaving
and stops a craft or salvage as walking does (#512). It keeps a cast (owner
ruling B, 2026-10-13: movement never interrupts casting); the cast rules end
it (IdleMobs fizzles a harmful fold out of combat, a help fold steps on, and
a fold-recall landing on the anchor it stands on collapses in place). On
arrival at sanctuary, `dumpSatchelToLockbox` transfers bucketed T1-T5 surplus
into the lockbox and evicts unbucketed (`economy.BucketFor == ""`) or T6
Unique (`MaterialTier == items.MaterialTierUnique`) items from the satchel
without placing them into the lockbox (`isUnsellableForagerItem`), preventing
undrainable items from wedging autonomous foragers in `StateResting`.

### Archer / Ranged — varied delays (ranged-weapons feature)

| Action | Params | Description |
|--------|--------|-------------|
| `try_fire` | none | Fire the mob's loaded ranged weapon at its current Aggro target (or CombatMemory target if Aggro just cleared). Issues `shoot <targetName>` or `shoot <targetName> <direction>` for cross-room shots. The direction is `Room.FindKnownExitTo` (#781 ruling 13, plan D35): the archer chooses the shot, so it fires across a secret exit only once it found it, and a temporary exit is named by its key, the word `shoot` matches. Returns Failure if no loaded weapon, the shared special-move cooldown is running (`actions.SpecialMoveReady`, which `actions.ExecuteFire` refuses a shot on: a shot waits for that timer, players and mobs alike, owner ruling 2026-10-19), no valid target, the target is not in the mob's room or one exit away, or the mob cannot see clearly into the target's room (`messaging.CanSeeClearly`, the predicate `actions.ExecuteFire` refuses a shot on as TooDarkToAim / Blinded), so the selector falls through to melee instead of spending the round on a refused shot (#265). |
| `keep_distance` | `min_room_distance` (int, default 1) | Kiting action. If an enemy is in the mob's room, the mob is not already fleeing melee, and (flee parity slice 4a) `actions.FleeGate` does not refuse (rooted, frenzied, knocked down or grappled falls through to fighting instead), retreats toward home by issuing `flee <dir>` (a real flee, gated, costed and blockable like a player kiting archer's disengage) instead of a free `go <dir>`. `dir` still comes from `pickRetreatExit` (unlocked, a secret exit only once found, home first). Returns Success on retreat, Failure if no usable exit found or the flee gate refuses. |

**Archer re-engagement exemption (DoCombat hook):** A mob with a loaded
ranged weapon and a recent `CombatMemory` entry is allowed one extra btree
eval even when it has no active Aggro. This lets a kiting archer that just
retreated — clearing its Aggro — continue to fire on the remembered target
without standing inert for a full round.

### Mutation Actives — instant (chunk 2.10 / 2.10-followups)

| Action | Params | Description |
|--------|--------|-------------|
| `try_mutation_active` | `key` (string, optional) OR `keys` ([]string, optional). At least one required; nodes with neither are rejected with a log + Failure. | Invoke `actions.TriggerXxx` for the first available SELF/AoE mutation in the preference list. Success on triggered; Failure if no candidate fires (missing mutation, on cooldown, low stamina, not in combat). **Single-target mutations (`blinding-spit`, `toxic-bite`) are NOT dispatchable here** — they require a resolved target actor; without one the preamble consumes stamina and the special-move cooldown before Failure, leaking both resources. A future `try_mutation_active_at_target` primitive will add target resolution before dispatch. |
| `try_any_active_mutation` | none | Enumerates the mob's current self/AoE mutations at tick time, sorted by rarity descending (alphabetical key tiebreak), and fires the first one that successfully triggers. Single-target mutations (`blinding-spit`, `toxic-bite`) are excluded — they need a target-resolving primitive. Coexists with `try_mutation_active`: use `try_mutation_active` for curated explicit-keys archetypes; use this action for autonomous "use whatever I have" archetypes where mobs should pick up newly evolved mutations at runtime without manual YAML edits. |

### Boss & Companion Control — delayed

| Action | Params | Description |
|--------|--------|-------------|
| `add_condition` | `condition_id` (int) | Applies condition to the acting mob. |
| `command_mob` | `mob_id` (int), `cmd` (string) | Issues a command to the first matching mob in room. |

### Spawning & Environment — instant

| Action | Params | Description |
|--------|--------|-------------|
| `spawn_mob` | `mob_id` (int), `room_id` (int, optional) | Spawns a mob. Defaults to current room. |
| `summon_companion` | `mob_id` (int), `count` (int, default 1), `base_pool` (int, default 50) | Spawns mob(s) as charmed companions of the acting mob, scaled by charisma + manifestation skill. |
| `spawn_item_in_room` | `item_id` (int), `room_id` (int, optional), `chance` (int 1-100, default 100) | Places an item on the floor of a room. |
| `add_temp_exit` | `exit_name` (string, required, at most `exit.MaxNameLetters` letters), `room_id` (int), `title` (string), `expires` (string) | Adds a temporary exit to the current room. A missing or too long `exit_name` fails the tree's load. |

### State Management — instant

| Action | Params | Description |
|--------|--------|-------------|
| `set_state` | `key` (string), `value` (any), `per_player` (bool, optional) | Sets a BehaviorState key; `per_player: true` keys it by the triggering player, as `state_equals` reads it. |
| `increment_state` | `key` (string), `amount` (int, default 1) | Adds N to a numeric BehaviorState key. |
| `decrement_state` | `key` (string), `amount` (int, default 1) | Subtracts N from a numeric BehaviorState key. |
| `set_misc_data` | `key` (string), `value` (string) | Sets misc data on the triggering player. |
| `command` | `cmd` (string) | Issues an arbitrary command to the mob. Escape hatch. |
| `set_room_locked` | `direction` (string), `locked` ("true"/"false", default "true") | Locks or unlocks a named exit in the current room. |

---

## Decorator Reference

Decorator nodes use `type: decorator` with `mod: <name>` and a single
`child:` node.

| Decorator | Params | Description |
|-----------|--------|-------------|
| `cooldown` | `rounds` (int) | Skips child if it last fired within N rounds. Uses BehaviorState for tracking. |
| `repeat` | `times` (int) | Runs child N times. Stops early on Failure. |
| `invert` | none | Flips Success/Failure. Running passes through. |
| `random` | `percent` (int) | Runs child with N% probability. |
| `delay` | `rounds` (int) | Waits N rounds before executing child. Returns Running until elapsed. |

---

## Reaction Delay System

Actions marked **delayed** (see Action Reference) do not fire immediately —
they are scheduled after a perception-scaled delay. This makes high-Perception
mobs feel quicker and more dangerous.

### Formula

```
delay = MobBTreeReactionBase - (Perception / MobBTreeReactionPerceptionScale)
delay = clamp(delay, MobReactionDelayMin, MobReactionDelayMax)
```

### Config Knobs (Balance section of config.yaml)

| Key | Default | Description |
|-----|---------|-------------|
| `MobBTreeReactionBase` | 3.0 s | Base delay before Perception adjustment. |
| `MobBTreeReactionPerceptionScale` | 100 | Divides Perception value to get reduction. |
| `MobReactionDelayMin` | 0.25 s | Minimum possible delay. |
| `MobReactionDelayMax` | 4.0 s | Maximum possible delay. |

### Example Values

At default config, a mob with Perception 100 has:
`3.0 - (100 / 100) = 2.0 seconds`

A mob with Perception 200 has:
`3.0 - (200 / 100) = 1.0 second`

A mob with Perception 50 has:
`3.0 - (50 / 100) = 2.5 seconds`

### Instant vs. Delayed Action Table

| Action | Delayed? |
|--------|----------|
| `respond` | Yes |
| `say` | Yes |
| `emote` | Yes |
| `attack` | Yes |
| `flee` | Yes |
| `cast` | Yes |
| `move` | Yes |
| `add_condition` | Yes |
| `command_mob` | Yes |
| `grant_quest` | No |
| `grant_quest_to_user` | No |
| `set_quest_flag` | No |
| `give_item` | No |
| `give_item_multiple` | No |
| `stock_item` | No |
| `return_item` | No |
| `take_item` | No |
| `give_gold` | No |
| `take_gold` | No |
| `spawn_mob` | No |
| `summon_companion` | No |
| `spawn_item_in_room` | No |
| `add_temp_exit` | No |
| `set_state` | No |
| `increment_state` | No |
| `decrement_state` | No |
| `set_misc_data` | No |
| `set_room_locked` | No |
| `command` | No |
| `target_weakest_mob_in_room` | No |
| `target_random_player_in_room` | No |
| `try_sneak` | Yes |
| `try_steal` | Yes |
| `try_plant` | Yes |
| `try_shadow` | Yes |
| `try_defuse` | Yes |
| `try_scan` | No |
| `try_search` | No |
| `try_track` | No |
| `move_toward_tracked` | Yes |
| `try_forage` | No |
| `try_salvage` | No |
| `wander_territory` | Yes |
| `try_store_excess` | No |
| `try_mutation_active` | No |
| `try_any_active_mutation` | No |

---

## BehaviorState Patterns

`BehaviorState` is a per-mob-instance key/value store. It persists for the
mob's lifetime and is reset on respawn. Keys are strings; values may be
strings or integers.

Use `set_state` / `state_equals` / `state_greater_than` for string or
numeric flags. Use `increment_state` / `decrement_state` for counters.

The `cooldown` and `delay` decorators automatically write internal state
keys derived from the node's YAML path. You do not need to manage these.

### Counter: phase tracking

```yaml
# On mob_hurt, advance to phase 2 after taking 3 hits
- type: sequence
  event: mob_hurt
  children:
    - type: condition
      check: state_greater_than
      key: hit_count
      value: 2
    - type: action
      do: say
      text: "Enough! Now you face my true power!"
    - type: action
      do: add_condition
      condition_id: 5
    - type: action
      do: set_state
      key: phase
      value: "two"
- type: sequence
  event: mob_hurt
  children:
    - type: condition
      check: state_equals
      key: phase
      value: ""          # empty = default state
    - type: action
      do: increment_state
      key: hit_count
```

### Flag: one-shot dialogue

```yaml
- type: sequence
  event: player_enter
  children:
    - type: condition
      check: state_equals
      key: greeted
      value: ""
    - type: action
      do: say
      text: "Welcome, adventurer. I've been expecting you."
    - type: action
      do: set_state
      key: greeted
      value: "true"
```

### Timer: use `cooldown` decorator

```yaml
- type: decorator
  event: mob_idle
  mod: cooldown
  rounds: 20
  child:
    type: action
    do: cast
    spell: fireball
```

---

## Negative Caching

On the first event for any mob, the engine checks whether a behavior tree
file exists on disk. If no file is found, the mob's ID is recorded in the
`noTree` map. Subsequent events for that mob skip the `os.Stat` call
entirely — this prevents filesystem overhead on every event for mobs that
have no behavior tree.

The negative cache is cleared when `LoadTree` successfully loads a tree for
the same mob ID, so adding a behavior file at runtime is picked up after the
first successful load without a full engine restart.

---

## Structural Node Types

| Type | Description |
|------|-------------|
| `selector` | Tries children in order. Returns Success on first child success (OR gate). Returns Failure only if all children fail. |
| `sequence` | Runs children in order. Returns Failure on first child failure (AND gate). Returns Success only if all children succeed. |
| `condition` | Checks a condition. Returns Success or Failure. Uses `check:` field. |
| `action` | Performs a side effect. Returns Success or Failure. Uses `do:` field. |
| `decorator` | Wraps one `child:` node with modifying behavior. Uses `mod:` field. |

The `event:` field may be placed on any node type. It wraps the compiled
node in an `EventFilterNode` that returns Failure immediately when the
current event type does not match, short-circuiting the entire subtree.

---

## Entry Points

- `TryMobBehavior(instanceId int, event EventContext) bool` — main entry
  point. Evaluates the per-mob tree first; on Failure only, falls through
  to the declared archetype (see Composition rule in the Overview; Running
  owns the event and returns false without consulting the archetype).
  Returns true when either evaluation returned Success.
- `TryItemBehavior(event EventContext, subject ItemSubject) bool`: the item
  entry point (lighting 5e); see "Item behaviour trees" below.
- `TryRoomBehavior(roomId int, event EventContext) bool` — room entry point.
  For `room_command` events returns `ctx.Intercepted`; for all others returns
  `true` on Success.
- `GetEngine().EvaluateEvent(...)` — lower-level call used by hooks.
- `GetEngine().DrainQueue()` — called once per round tick to execute
  pending delayed actions.

---

## Room Behavior Tree System

Rooms can have their own behavior trees evaluated on room-level events. Room
trees share all the same node types, conditions, and actions as mob trees, but
they run in a room context rather than a mob context.

### File Path

```
_datafiles/world/dogmud/behaviors/rooms/{zone}/{roomId}.yaml
```

- `zone` is the room's zone folder name (sanitized with `ZoneNameSanitize`).
- `roomId` is the integer room ID (no name suffix needed — room IDs are unique).

**Example:**
- Zone: `sanctum_basin`, Room ID: `113`
- Path: `behaviors/rooms/sanctum_basin/113.yaml`

### Room Events

| Event | Trigger | Notable Context |
|-------|---------|-----------------|
| `room_enter` | A player enters the room | `UserId` = entering player |
| `room_exit` | A player leaves the room | `UserId` = leaving player |
| `room_command` | A player types a command in the room | `Command` = command name, `Rest` = arguments |
| `room_idle` | Room's idle tick fires (every server round) | No player context |
| `room_load` | Room first loads from disk | No player context |

### Command Interception

Room behavior trees can intercept commands typed by players in the room,
preventing the default handler from processing them. Use the `intercept` action
to suppress the normal command handling after the behavior tree responds.

`ctx.Intercepted` is set to `true` by the `intercept` action. `TryRoomBehavior`
returns `ctx.Intercepted` for `room_command` events so the command dispatcher
knows whether to proceed.

### RoomBehaviorState

Each room has its own `BehaviorState` (stored in `EnsureRoomBTreeState`). It
persists for the lifetime of the process — rooms do not respawn, so the state
survives indefinitely. This enables persistent room-level state like ceremony
phases, NPC dialogue counters, and flag tracking.

The state is passed into `EvalContext.MobState` so all existing `set_state`,
`state_equals`, `state_greater_than`, etc. conditions and actions work
identically in room trees.

### Negative Caching (rooms)

Room trees use the same negative-cache pattern as mob trees. If no file is
found on first lookup, the room ID is recorded in `noRoomTree`. Subsequent
events skip `os.Stat`. Adding a behavior file at runtime is picked up after
the next successful load.

---

## Static Delay on Action Nodes

Any action node may carry a `delay: <seconds>` field (float64). When present,
the action is scheduled for execution that many seconds in the future rather
than firing immediately. All pending delayed actions are drained once per round
by `GetEngine().DrainQueue()`.

This is distinct from the perception-scaled reaction delay system: static
delays let content authors script precise timing for scripted NPC sequences
(e.g., the Awakening Rite ceremony). Perception-scaled delays apply only to
the communication and combat actions when triggered by mob behavior trees.

```yaml
- type: action
  do: mob_say
  mob_id: 50
  text: Step forward. This will not hurt.
  delay: 2.5        # fires 2.5 seconds from now
```

---

## New Conditions

These conditions were added alongside the room behavior tree system:

| Condition | Params | Description |
|-----------|--------|-------------|
| `command_matches` | `commands` (list of strings) | Matches the `Command` field of a `room_command` event. Case-insensitive. |
| `command_rest_contains` | `keywords` (list of strings) | Matches any keyword against the `Rest` field of a `room_command` event. Case-insensitive. |
| `command_rest_words` | `min` (int) | `Rest` of a `room_command` event holds at least `min` words (quotes respected), so a bare verb the command refuses is not intercepted. |
| `command_names_mob` | `mob_id` (int) | The first argument (after an optional `to`) names a mob of that template in the room, resolved for the typing player as `talk` and `ask` resolve it (`actions.AimBySight`, then `actions.ResolveTargetActor`). |
| `mob_in_room` | `mob_id` (int) | At least one mob with the given template ID is present in the room. |

---

## New Actions

These actions were added alongside the room behavior tree system:

### NPC Targeting (room context)

| Action | Params | Description |
|--------|--------|-------------|
| `mob_say` | `mob_id` (int), `text` (string) | Finds the first mob in the room with the given template ID and makes it say text. |
| `mob_emote` | `mob_id` (int), `text` (string) | Same as `mob_say` but uses `emote` instead of `say`. |

### Player Effects

| Action | Params | Description |
|--------|--------|-------------|
| `grant_mutation` | none | Rolls and grants a random mutation to the triggering player from the weighted acquisition pool. |
| `send_user_text` | `text` (string) | Sends raw text to the triggering player (no mob prefix). |
| `send_room_text` | `text` (string) | Sends raw text to all players in the room. |
| `remove_condition` | `condition_id` (int) | Removes the specified condition from the triggering player. |
| `move_player` | `room_id` (int) | Teleports the triggering player to the target room, only while they are still with the mob (mob tree) or in the room (room tree). A player who has left, or any other failure, drops the evaluation's not-yet-fired delayed actions (`EvalContext.run`, `dropDelayedRun`), so grants queued behind a delayed transit never fire. |

### Command Control

| Action | Params | Description |
|--------|--------|-------------|
| `intercept` | none | Marks the event as intercepted, preventing the default command handler from processing it. Only meaningful on `room_command` events. |

### Instance Portals

| Action | Params | Description |
|--------|--------|-------------|
| `create_instance` | `zone_name` (string), `gold_amount` (int), `state_key` (string, default `"instance_entry_room_id"`) | Clones an instanced zone and stores the entry room ID in BehaviorState. Use `add_temp_exit` with no `room_id` param to consume it. |
| `open_instance_portal` | `zones` (map), `zone` (string, required: a key of `zones`), `min_gold` (int, default 100), `exit_expires` (string, default `"30 real minutes"`), `guidance` (string, optional) | Portal-vendor flow for the zone a talk topic names (#375 R14): shows the guidance and opens the private amount prompt below; the answer charges, clones the instance and adds the temp exit. The event text is never read. A node whose `zone` is missing or not a key of `zones` fails the tree's load (`checkOpenInstancePortalParams`). |
| `board_ferry` | `routes` (map: destination key to route id), `destination` (string, required: a key of `routes`) | Boards the route `destination` names, one talk topic per destination (#375 R14); `ferry.Board` does schedule, fare and move. The event text is never read. Returns Failure when the agent is not at port. A node whose `destination` is missing or not a key of `routes` fails the tree's load (`checkBoardFerryParams`). |

**Amount prompt** (`portal_stake.go`, #375 R14). With `zone` set,
`open_instance_portal` sends the `guidance` text to the player alone and
opens a non-modal free-text prompt, "How much gold will you stake?", through
`users.StartPrompt(PortalStakeCommand, "")` (`startStakePrompt` returns when
that gives nil, which it does in a fight, owner ruling O1; the talk that
opens it cannot be open in a fight anyway). The input loop gives the next
typed line to it and re-runs the hidden user command `portalstake`
(`usercommands/portalstake.go`, registered in its `init`), which calls
`AnswerStake`. A whole number (commas and a trailing `gold` or `g`
allowed) opens the portal through
`openInstancePortal` (minimum and
purse checks, charge, clone scaled by the stake, exit, lines), once the mob is
still in the room the prompt opened in with the player. Anything else closes
the prompt with one line; if `TryCommand` would run it
(`usercommands.isKnownCommandLine`, which shares `SplitInput` and
`fallbackRoute` with the dispatcher: a registered command, an emote, a known
spell, the say shortcut, an exit or a compass direction) the command then runs, so free-text #641 does not bite
here. Only the mob's presence is re-checked at answer time, not the tree's
other gates. Tests swap `createZoneInstance` and `boardFerry`.

The `zones` param is a YAML mapping of short names to template zone names:
```yaml
zones:
  arena: "Instance Arena"
  oasis: "Instance Planar Oasis"
```

### Updated: `add_temp_exit`

When `room_id` is 0 or absent, `add_temp_exit` reads the entry room ID from
`BehaviorState` using the `state_key` param (default `"instance_entry_room_id"`).
This allows `create_instance` and `add_temp_exit` to work as a two-step pair:

```yaml
- type: action
  do: create_instance
  zone_name: "Instance Arena"
  gold_amount: 200
- type: action
  do: add_temp_exit
  exit_name: arena-portal
  title: arena-portal rift
  expires: "30 real minutes"
  # room_id omitted — read from "instance_entry_room_id" state key
```

---

## Ceremony Room Example (Room 113 — Academy Hall)

Room 113 (`behaviors/rooms/sanctum_basin/113.yaml`) is the reference example
for the room behavior tree system. It demonstrates:

1. **Exit locking via `set_room_locked`** — all four cardinal exits are locked
   when a new player enters and the Awakening Rite begins.
2. **Timed NPC dialogue via static delays** — the Chrysalis Priest (mob 50)
   delivers a 32-second monologue using `mob_say` with `delay:` fields.
3. **Multi-player collision handling via room state** — a `ceremony_active`
   flag prevents re-triggering if a second player enters mid-ceremony; they
   receive the mutation silently without restarting the sequence.
4. **Idle tick counter for timed unlock** — `room_idle` increments
   `ceremony_ticks`; after 5 ticks the exits unlock and state resets.
5. **Command interception** — `room_command` with `command_matches` intercepts
   movement commands during the ceremony and blocks item pickup of the mosaic.
6. **Inline text display** — `look mosaic` is handled by a sequence of
   `send_user_text` actions rendering an ASCII art world map.

Key takeaway: room state (`ceremony_active`, `ceremony_ticks`) coordinates
between the `room_enter` (which starts the ceremony) and `room_idle` (which
ends it), demonstrating how to build timed multi-phase room events without any
JavaScript.

---

## EvalContext.SoftTarget (chunk 2.7 fix)

`SoftTarget state.ActorRef` is a non-combat target slot on `EvalContext`.
It exists to solve the chunk-2.7 class of bugs where thief-archetype
behavior trees used `target_random_player_in_room` to pick a target and
then the steal/plant/shadow primitives read the wrong actor because there
was no safe place to stash "player I want to pickpocket" that is separate
from "player I am currently fighting."

### Design contract

- `target_random_player_in_room` stashes its pick in `ctx.SoftTarget`
  and does **not** call `SetAggro` or `TransitionToEngaging`. The mob's
  Combat Phase stays `Idle`; only the evaluation-local `SoftTarget` is set.
- Skullduggery conditions and actions (`target_is_hidden`, `target_has_gold`,
  `try_steal`, `try_plant`, `try_shadow`) read `resolveSkullduggeryTarget`,
  whose priority chain is:
  1. `ctx.SoftTarget` — non-combat pick from this evaluation round
  2. `ctx.Event.UserId` — player who triggered the btree event
  3. `CombatPhase` current target — attacker in combat

`SoftTarget` always wins if set, so `target_random_player_in_room → try_steal`
sequences work correctly even when the mob is simultaneously in combat with
a different player.

### What it prevents

Before this fix, `target_random_player_in_room` called `SetAggro`, which
set `CombatPhase` to `Engaging` for the picked player. This caused:
1. A non-combat thief mob unexpectedly entering combat with a bystander.
2. The steal action targeting the combat target (potentially a different
   player) instead of the intended pickpocket target.

The `SoftTarget` slot severs the non-combat targeting path from the
combat state machine entirely.

---

## Panic-Flee Pattern (chunk 2.6)

A shared `mob_hurt + mob_health_below:N → flee` branch is the FIRST
child of the top-level selector in five core archetypes:
`generic_fighter`, `predator`, `leader`, `lookout`, `tank_taunter`.
Threshold defaults to 25% HP. Emergency flee outranks any combat
action because it's the first matching branch in the selector
evaluation order.

Mobs that need a different threshold (e.g., Chrysalis Phantom at
20%, Edrin's heal-at-50% sequence) author a per-boss archetype that
overrides the default.

---

## New Archetypes (chunk 2.6)

Added in the legacy tactics-engine sunset migration:

- **`defensive_caster`** — Caster pattern with self-preservation:
  panic-flee at HP<30, panic-shield (chrysalis-cocoon when
  Chrysalis Shell condition 52 is missing), AoE on multiple targets
  (conviction-barrage), single-target spike (conviction-spike).
  Used by goblin_shaman (219), tunnel_shaman (74),
  bandit_caster (285), elemental_queen (321). Absorbed the
  legacy `defensive_caster` and `caster_backline` tactic presets.
- **`boss_edrin`** — Old Edrin's fragile-caster rotation with
  fold-recall at HP<30, panic-flee at HP<25, heal at HP<50,
  opening conviction-ward (shield spell — no condition gate),
  mind-spike on casters, hemorrhagic-burst on multi,
  pyretic-surge single-target.
- **`boss_sylara`** — Windwarden Sylara's heal-at-30 + panic
  chrysalis-cocoon (condition 52) + conviction-ward opener
  (shield spell — no condition gate) + bash interrupt.
- **`boss_rhett`** — Geomancer Rhett's defense-only opener
  (conviction-armor when condition 38 missing) + panic-flee.
- **`boss_soren`** — Soren's leader-archetype combat plus a
  call_for_help at HP<30 branch.
- **`boss_chrysalis_phantom`** — Tight panic-flee (HP<20) +
  target_casting → trip interrupt.

Spec: `docs/superpowers/specs/completed/2026-05-12-mob-aliveness-2.6-sunset-tactics-engine-design.md`

## Goal planners and secret exits (`actions_goal.go`, #781)

`RunGoalPlanner` (the `try_goal_planner` action and the idle handler's
fallback) runs every planner command, so it is the one place a planner's
route is marked as the mob's own errand: `unscriptedRoute` sends a planner's
`pathto <ids>` as `pathto found <ids>` (`mobs.PathtoCommand`), and that
route takes only the secret exits the mob found (owner ruling 13). A tree's
own `pathto`/`move` never comes here and stays scripted.

## Files

| Group | Files |
|-------|-------|
| Core | `engine.go`, `types.go`, `state.go`, `structural.go`, `decorators.go`, `helpers.go`, `params.go`, `references.go` |
| Loading & validation | `loader.go`, `validate.go`, `save.go`, `test_export.go` |
| Events | `events.go`, `topics.go` (`topic_is`, `TopicKeysInFile`, `QuestGrantsInFile`), `give_handback.go` (`GiveHandBack`, the hand-back branch rules) |
| Actions — generic | `actions.go`, `actions_mob.go`, `actions_state.go`, `actions_room.go`, `actions_party.go`, `actions_goal.go` |
| Actions — combat | `actions_combat.go`, `action_cast_best_in_category.go`, `actions_archer.go` |
| Actions — economy | `actions_forager.go`, `actions_forager_verbs.go`, `actions_forager_storage.go`, `actions_wagon.go`, `actions_ferry.go`, `portal_stake.go`, `caravan_reset.go` |
| Actions — other | `actions_dialogue.go`, `actions_quest.go`, `actions_progression.go`, `actions_mutation.go`, `actions_scout.go`, `actions_skullduggery.go` |
| Conditions | `conditions.go`, `conditions_combat.go`, `conditions_mob.go`, `conditions_player.go`, `conditions_party.go`, `conditions_position.go`, `conditions_room.go`, `conditions_state.go`, `conditions_scout.go`, `conditions_forager.go`, `conditions_skullduggery.go`, `conditions_submission.go` |
| Misc | `archetype_shift.go`, `room_state.go` |
| Items (lighting 5e) | `item_engine.go`, `item_state.go`, `conditions_item.go`, `actions_item_light.go`, `item_voice.go`, `actions_item_voice.go`, `actions_item_proc.go` |

The `actions_*` / `conditions_*` split is the whole architecture: a tree is
authored data, and extending the engine means adding a named action or
condition to one of these files, not writing tree logic.

**Load-time param checks.** `compileAction` runs `actionParamChecks`
(`loader.go`), a map from action name to a params check, so a node that
could never act fails its whole tree's load, and the editor's save, with its
path. Today it holds `board_ferry` (`destination` must be a key of `routes`)
and `open_instance_portal` (`zone` must be a key of `zones`): since #375
retired `player_ask`, no live event carries the player's own words, so these
actions have no text to fall back on. It also holds `add_temp_exit`
(`checkAddTempExitParams`): `exit_name` must be set and at most
`exit.MaxNameLetters` letters, because a player taps it on a deck button
(owner ruling 18, 2026-11-26). The instance portal key `<zone>-<userId>`
that `open_instance_portal` opens is exempt by the same ruling: its button is
wired to that player's exit and its label leaves the number off. The key comes
from `exit.InstancePortalKey`. Trees load lazily, so
`TestShippedBehaviorTrees_AllCompile` (`roundtrip_test.go`) compiles every
shipped behavior file through its subject's loader to turn a refused tree
into a CI failure rather than a runtime log line.

**Behaviour-tree combat events fire before the legacy AI**, and `mob_die`
handlers must use instant actions (`send_room_text`, not `respond`) because the
mob is already gone by the time a queued action would run.

## Item behaviour trees (lighting 5e, item behaviour slice 1)

Items are the third subject of the engine, beside mobs and rooms (spec
`docs/superpowers/specs/completed/2026-10-05-item-behaviour-foundation-design.md`).

- **Files.** Named trees `behaviors/items/<name>.yaml` (`GetItemTreePath`),
  the archetype pattern: several items share one tree. An item names its tree
  with `behavior:` (`items.ItemSpec.Behavior`); the tree belongs to the
  TEMPLATE, never an instance's override spec. `ListTreeFiles` lists them as
  kind `item` and never reads `behaviors/items` as a mob zone.
- **Boot.** `ValidateItemBehaviors()` (main.go, after items load) loads and
  compiles every named tree and returns one error naming every item whose
  tree is missing, does not compile (a malformed voice included), or writes
  light on an adjustable worn condition; main.go panics on it (X12, the
  precedent the retired `voice_id` check set).
- **Compile.** Item trees compile under root label `item`
  (`LoadItemTreeFromFile` / `LoadItemTreeFromBytes`), so their decorator keys
  never meet a mob's (`root`) or archetype's (`arch`). An item tree may name
  only the item-safe allowlist (`itemSafeConditions`, `itemSafeActions` in
  `loader.go`): `time_of_day`, `round_mod`, `random_chance`, `state_equals`,
  `state_greater_than`, `holder_asleep`, `worn`, `in_combat`, `chatter_ready`,
  `hunger_overdue`; `set_state`, `increment_state`, `decrement_state`,
  `set_light`, `pulse_light`, `speak`, `taunt_pull`, `proc`; every
  decorator and composite. Anything else refuses with its path. The item-only
  nodes (`itemOnlyNodes`) refuse in a mob or room tree.
- **Subject.** `EvalContext.Item *ItemSubject{UUID, ItemId, UserId,
  MobInstanceId, RoomId, Slot, OnFloor}`; `Slot` is the `characters.Worn`
  `AllSlots` key, empty in a backpack or on a floor. For an item, `MobState`
  is the item's own state and `MobId` / `InstanceId` are 0.
- **`TryItemBehavior(event, subject)`** resolves the tree, then the holder
  (player, mob, or a loaded room for a floor item; gone: false, the round is
  skipped), evaluates, and returns true on Success. A panic in a node is
  recovered and logged once per tree and node (`EvalContext.node`); the item
  does nothing that round.
- **State** (`item_state.go`): `map[uuid.UUID]` behind an RWMutex,
  `EnsureItemBTreeState` (marks the visit round), `EvictItemBTreeState`,
  `EvictUnseenItemBTreeStates(round)` (the tick evicts what it did not reach
  this round). Not persisted; a UUID is re-minted on every load, so state
  resets on restart, login and mob instance restore.
- **Nodes.** `holder_asleep` reads the Sleeping flag through
  `actions.TargetAsleep`, the shop sleep gate's predicate (owner ruling R2).
  `set_light` takes `level: full | off | <n>` (an unquoted `off` reads as
  YAML false and still means off). `pulse_light` takes `min`, `max`,
  `period_rounds` (at least 2): `PulseLightValue`, a triangle wave from the
  round count. Both write a WORN item's light and darkness records through
  their existing trimmed-output state (`SetLightOutput`, `LightOff`,
  `LightFull`; one mechanism with the trim, owner ruling R3), skip adjustable
  records (the trim owns those), and write only on a change; a FIXTURE's
  output goes to `internal/itemlight` (`full` fails there: a fixture names a
  number); anything else fails and changes nothing. `TreeWritesLight` reports
  a tree that names either.
- **Tests.** `LoadItemTreeForTest` (installs the tree and its voice),
  `ItemBTreeStateForTest`, `ResetItemBTreeStatesForTest` and
  `ResetItemListenerCapsForTest` let other packages drive the engine.

## Item voices (item behaviour slice 2)

A sentient item's voice lives in its tree file (`item_voice.go`,
`actions_item_voice.go`); `internal/itemvoices`, `voice_id`, `taunt_pull` and
the `SentientChatter*` knobs are retired.

- **Data.** `TreeDef.Speech map[pool][]string` and `TreeDef.Chatter`
  (`quiet`, `normal` default, `chatty`). `loadItemTreeDef` turns them into an
  `ItemVoice` and refuses an unknown level, a level with no speech, an empty
  pool, a blank line, a `speak` naming a pool the tree lacks, a `speak`
  `to:` other than `all` / `holder`, or a `paced` that is not a YAML bool.
  `refuseItemVoice` stops a mob, room or archetype tree carrying either. The
  engine keeps the voice beside the tree (`GetItemVoice(name)`); `speak` finds
  it through the item's template, so `EvalContext` needs no new field.
- **Pacing (Rule 17).** `chatter_ready` gates an AMBIENT line: it fails first
  for an item with no holder (a floor item has nothing to speak through),
  then needs Pinnacle on, the item's cooldown open (item state
  `speak_next_round`), at least one player in the room and every one past
  their listener cap (`listenerCapNext`, in memory, across every item), then
  the level's chance, drawn LAST so a closed round draws nothing. `speak`
  re-checks and arms the item's cooldown (`ItemChatter<Level>CooldownRounds`)
  and, for an `item_idle` line, starts every listener's cap
  (`ItemChatterListenerCapRounds`). An event branch (`on_equip`,
  `on_unequip`, `on_kill`) speaks without `chatter_ready`: no cap, no chance,
  cooldown still. `paced: false` skips the cooldown entirely (the feeding
  line, owner ruling S1).
- **`speak(pool, to, paced)`** picks through `narration.Render` with the
  default picker (a seeded `util.SetRandForTest` replays it), sends a player
  holder `<Item> says, "..."`, and with `to: all` (default) the room
  `<Name>'s <Item> mutters, "..."` through `SendTextHidingNames` /
  `HideSpeakerNames`: heard by everyone, the holder's name hidden at each
  listener's sight, never deafen-filtered (spec X17, ruling 6). A mob holder
  gets the room line only (ruling R6); a mob holder with `to: holder` has no
  audience, so `speak` fails and arms nothing; a floor item has no voice. The
  listener caps start only when the room line was actually sent. Both lines
  ride `CategoryNPCDialogue` (#371), which skips the normalizer's capitalize
  stage, so `speak` capitalises the opening name itself
  (`messaging.CapitalizeStart`): a mob holder "ogre" reads "Ogre's ...".
- **`taunt_pull`** (ruling R5) makes a player holder's foe, a mob fighting
  someone else, fight the holder through `targeting.CommitTaunt`. It always
  returns Success, so a taunt branch never falls through to another line.
- **`hunger_overdue(fraction)`** is the Pinnacle tick's old warning state:
  the holder's `pinnacle_hunger_anchor` more than `fraction` of the item's
  `HungerRounds` behind.
- **Events** fired into item trees: `item_idle` (the item tick), `on_equip` /
  `on_unequip` (`hooks.ItemEquipEvents`, players and mobs), `on_kill`
  (`hooks.MobDeathItemProcs`, every worn treed item, ruling S3),
  `on_hunger_feeding` (`hooks.tickHunger`, the weapon, paced by
  `HungerFeedingLineCooldownRounds`).
- **Shipped trees.** `blackrazor.yaml` and `aegis.yaml`: worn, then
  `chatter_ready`, then taunt in combat (the Aegis pulls), a hunger warning
  past 0.75 (the Blackrazor), else idle; the event branches beside it.

## Item procs (item behaviour slice 3)

A combat proc is an item tree branch (`actions_item_proc.go`); the
Pinnacle proc path (`hooks/item_procs.go`, `items.ItemProc`, `procs:`,
`ProcsFor`, the builder's proc editor) is retired.

- **`proc(effect, ...)`** runs `procLifesteal`, `procStealPool`,
  `procAoeStun` or `procApplyCondition` (moved from hooks; it takes the
  owner and opens its bleed in the owner's name through `procOwnerRef`, so
  a bleed kill credits the owner, messaging M6 slice 1) for
  `itemHolder(ctx)` against `ctx.Event.Proc` (`ProcEvent{Other, Room,
  Damage}`; nil on a kill, read as zero). The other params are the
  effect's numbers. It returns Success only when the effect did something
  and refuses while `ItemProcsOn()` (`GamePlay.ItemProcsEnabled`) is off.
- **Compile.** `checkProcNodes` refuses a `proc` whose nearest `event:` is
  not `on_hit`, `on_kill`, `on_block`, `on_grapple` or `on_spell_hit`, an
  unknown effect, a param its effect does not read (`procEffectParams`) or
  that is not a number, a missing required param (`procEffectRequired`),
  an effect that can never fire under its event (`procEffectDeadEvents`:
  `lifesteal`, `steal_pool` or `apply_condition` under `on_kill`, which has
  no opponent and no damage; `lifesteal` under `on_grapple`, which deals
  none), and a `random` over a proc outside 1 to 99 (X19:
  at 100 the branch omits it, so nothing is drawn). It also refuses a
  `cooldown` or `random` whose subtree names `proc` unless its child is the
  `proc` action or a chain of only `cooldown` and `random` decorators
  ending in it (`wrapsProcAlone`; an `invert`, `repeat` or `delay` between
  them would arm the cooldown on a no-op).
  `checkProcSiblings` refuses a selector in which a branch naming `proc`
  shares its event (its own `event:`, else the enclosing one) with a
  sibling carrying that `event:`: a selector runs only the first child
  that succeeds, so one proc branch per event per item tree, never beside
  a line or any other branch on that event.
  In an item tree,
  `compileDecorator` turns a `cooldown` whose subtree names `proc` into a
  `ProcCooldownDecorator` and such a `random` into a `ProcRandomDecorator`.
- **`ProcCooldownDecorator`** (Rule 22, ruling R1) keeps the round the
  branch may fire again in the HOLDER's MiscData,
  `item_proc_cd_<itemId>_<compile path>` (`procCooldownKey`), read through
  `characters.MiscRound`: per template, shared by two copies, kept across a
  relog. It arms only on Success. Every other item cooldown stays in tree
  state.
- **`ProcRandomDecorator`** draws only while procs are on: a kill reaches a
  proc branch through `fireWornItemEvent`, without the dispatcher's gate.
- **Events.** `hooks.fireItemProc` fires `on_hit`, `on_spell_hit` (weapon),
  `on_block` (offhand) and `on_grapple` (body, both sides) into the one
  item the event reaches, after reading `ItemProcsOn()`; `on_kill` procs
  ride `MobDeathItemProcs`' event into every worn treed item (ruling S4).
- **Shipped trees.** `blackrazor.yaml` (on_hit lifesteal 0.25),
  `aegis.yaml` (on_block aoe_stun, 10%, cooldown 20),
  `thornwall_harness.yaml` (on_grapple bleed, 50%, cooldown 5),
  `hollow_choir.yaml` (on_spell_hit conviction steal 0.08, cooldown 3).
  `hooks/testdata/item_proc_parity.golden` is the retired path's record;
  `TestItemProcParity` holds the trees to it.

## Wards and heals already up (messaging M6 slice 1)

`cast_best_in_category` skips a candidate whose effect is already on the
caster (`spellEffectAlreadyActive`, `action_cast_best_in_category.go`): a
shield spell while any ward is up, a heal spell while any heal is
(`Conditions.HasFamily` with `conditions.FamilyWard` or `FamilyHeal`), and
any other spell while one of its `ConditionIds` is held. Each shield and
heal spell lands its own condition, and a new one only replaces the old, so
casting a second ward or heal would swap one for another.

Of the candidates left, `chooseCategoryCandidate` picks by
`base_folds × cost`. In an attack category (`harmCategories`: `harm_single`,
`harm_multi`) the pick is random, weighted by that score (#369,
2026-11-16): a stronger spell is cast more often, and every candidate is cast
sometimes. It used to take the top score every time, so casters only ever
cast Mind Fog. Every other category (heals, shields, buffs) still takes the
top score, ties to the lower spell id, so a healer never reaches for its
weaker heal when a packmate is dying. The draw goes through `util.Rand`, so
`util.SetRandForTest` replays it.

## Ambient budget (#317)

An `item_idle` line from `speak` goes through `ambient.Plan` (source
`item_chatter`): a player over the ambient listener budget, the holder
included, skips it. A holder-only line (`to: holder`) charges only the
holder. Event lines are never budgeted. The item listener cap
(`listenerCapNext`) is unchanged and still gates `chatter_ready`.
`move_toward_tracked` counts a `move_track` for ambient telemetry.
