# Hooks System Context

> **Read this first.** Every fenced `go` block below is **illustrative
> pseudo-code**, not a transcript of the source. Several use helper names that
> do not exist in the codebase (`Character.GetCurrentQuestToken`,
> `Character.ClearAggro`, `users.RemoveUser`, `Room.GetMobIds`); they are there
> to show the *shape* of a handler, not its exact calls. Verify any symbol
> against the source — or `codegraph_search` — before coding against it.
>
> The authoritative list of what this package listens to is
> **`RegisterListeners()` in `hooks.go`**. The listener count below is also
> historical: the package currently has 124 non-test files.

## Overview

The hooks system provides event-driven game logic through a collection of
specialized event listeners handling everything from combat rounds to quest
progression. It is the primary integration layer between the event system and
game mechanics — combat resolution, mob AI, player lifecycle, and system
maintenance.

## Architecture

The hooks system is built around several key categories:

### Core Components

**Event Registration System:**
- Centralized listener registration in `RegisterListeners()`
- Type-safe event handling with proper casting
- Ordered execution with priority support (events.Last)
- Comprehensive coverage of all game events

**Game Loop Hooks:**
- **NewRound Events**: Combat, healing, mob AI, player ticks
- **NewTurn Events**: Autosave, cleanup, condition management
- **Player Lifecycle**: Spawn, despawn, character changes
- **System Maintenance**: VM pruning, zombie cleanup, respawns

**Gameplay Integration:**
- **Combat System**: Full combat round processing with multi-target support
- **Quest System**: Progress tracking and reward distribution
- **Condition System**: Application, expiration, and effect processing
- **Audio System**: MSP sound effects and location-based music

## Key Features

### 1. **Comprehensive Game Loop Management**
- **Round Processing**: 15 different NewRound event handlers
- **Turn Processing**: 4 NewTurn event handlers for maintenance
- **Combat Integration**: Complete combat round resolution
- **Mob AI Processing**: Idle behavior and action execution

### 2. **Player Lifecycle Management**
- **Join/Leave Handling**: Player spawn and despawn processing
- **Character Updates**: Broadcasting character changes
- **Skill Progression**: Skill-use notifications and guide spawning (Level-up disabled in DOGMud)
- **Connection Management**: Zombie cleanup and inactive player handling

### 3. **Quest and Progression Systems**
- **Quest Processing**: Multi-step quest advancement and rewards
- **Item Integration**: Quest item requirements and rewards
- **Skill Advancement**: Skill-based quest completion
- **Progression Distribution**: Skill progression rewards and notifications.
  `ProgressionNotifyCallback(userId, render func(width int) string)` is the
  callback `characters` sends its progression lines through: it renders at the
  user's `WrapWidth()` and sends on `CategorySkillProgress`, so the SKILL
  ADVANCEMENT and STATISTIC INCREASED banners draw their rule to the reader's
  width (plan 3b-3)

### 4. **System Maintenance and Optimization**
- **Automatic Cleanup**: Zombie connections, expired conditions, ephemeral rooms
- **Resource Management**: VM pruning, memory optimization
- **Data Persistence**: Automatic user saves and data integrity
- **Performance Monitoring**: Event processing and system health

## Event Listener Categories

### NewRound Event Handlers (14 handlers)
```go
// Core game loop processing every round
events.RegisterListener(events.NewRound{}, InactivePlayers)       // Handle AFK players
events.RegisterListener(events.NewRound{}, UpdateZoneMutators)    // Update zone effects
events.RegisterListener(events.NewRound{}, CheckNewDay)           // Day/night cycle
events.RegisterListener(events.NewRound{}, SpawnLootGoblin)       // Special mob spawning
events.RegisterListener(events.NewRound{}, UserRoundTick)         // Player round processing
events.RegisterListener(events.NewRound{}, MobRoundTick)          // NPC round processing
events.RegisterListener(events.NewRound{}, HandleRespawns)        // Mob respawning
events.RegisterListener(events.NewRound{}, DoCombat)              // Combat resolution
events.RegisterListener(events.NewRound{}, AutoHeal)              // Natural healing
events.RegisterListener(events.NewRound{}, IdleMobs)              // Mob idle behavior
events.RegisterListener(events.NewRound{}, FlushWorkInterruptNarration, events.Last) // Damage-ended craft/salvage lines (#514)
```

### NewTurn Event Handlers (4 handlers)
```go
// System maintenance every turn (multiple rounds)
events.RegisterListener(events.NewTurn{}, CleanupZombies)         // Remove disconnected users
events.RegisterListener(events.NewTurn{}, AutoSave)               // Automatic data saves
events.RegisterListener(events.NewTurn{}, PruneConditions)             // Remove expired conditions
```

### Player Lifecycle Handlers
```go
// Player connection and character management
events.RegisterListener(events.PlayerSpawn{}, HandleJoin)         // Player login processing
events.RegisterListener(events.PlayerDespawn{}, HandleLeave, events.Last) // Player logout (final)
events.RegisterListener(events.PlayerDrop{}, HandlePlayerDrop)    // Unexpected disconnection
events.RegisterListener(events.CharacterCreated{}, BroadcastNewChar) // New character announcements
events.RegisterListener(events.CharacterChanged{}, BroadcastNewChar) // Character update announcements
events.RegisterListener(events.ScreenReaderReported{}, TurnOnReportedScreenReader) // Reconnect reported a screen reader (ScreenReaderReported_TurnOn.go)
events.RegisterListener(events.ScreenSizeChanged{}, ScreenSizeChangedNotice) // Telnet NAWS / ANSI resize small-screen notice (ScreenSizeChanged_Notice.go, #777)
```

### Game Mechanics Handlers
```go
// Core gameplay systems
events.RegisterListener(events.Quest{}, HandleQuestUpdate)        // Quest progression
events.RegisterListener(events.Condition{}, ApplyConditions)               // Condition application
events.RegisterListener(events.LevelUp{}, SendLevelNotifications) // Level-up messages
events.RegisterListener(events.LevelUp{}, CheckGuide)             // Guide NPC spawning
events.RegisterListener(events.ItemOwnership{}, CheckItemQuests)  // Item-based quests
events.RegisterListener(events.MobIdle{}, HandleIdleMobs)         // Mob AI behavior
events.RegisterListener(mutations.Gained{}, MutationGained_Reveal) // Mutation reveal
```

Gear a closed slot pushed off a player (#481) is told by
`DisplacedGear_Notify` (in `MutationGained_Reveal.go`), not by the reveal:
the Bloom Wafer and the Phial of Second Birth narrate their own grant and
queue a `Silent` `mutations.Gained` that neither the reveal nor the gmcp
`Char.Mutation` card answers (#680), and a scour queues nothing. The round tick's closing `endOfRoundValidate`
validates each player and, when `Character.HasDisplacedGear()`, queues a
`displacedGearNotice` at priority 50. That runs after every priority-0
event, including the `splash.Splash` the reveal queues, so the line follows
the reveal on the splash path too. The listener drains
`TakeDisplacedGear()` and sends one line per item naming the cause, such as
"Your new tail leaves no room for Iron Greaves, so you take it off." The
item is already in the pack (`ReturnToPack`, never the ground).

## Combat System Integration

**Names in the dark.** Crit effect lines (`sendCritEffectTrio`), the
return-damage recoil lines (`emitReturnDamageText`), counter lines
(`actions.SendCounterTrio`) and spell lines between two parties
(`spellAudience` in `spell_audience.go`, used by the appliers in
`spell_effects.go` and `spell_help_effects.go`,
`sendSpellChannelDefenceMessages` and
`resolvePurgeAffliction`, which takes a `purgeTarget`: a player, a mob such as a
charmed companion, or the caster) all go through `messaging.SendTrio`, so a reader who
cannot see the other party reads "something", or "a figure" with infrared.
A self-cast (the caster is its own target, `spellEffectCtx.selfCast`) has no
second party to pair against: the helpful appliers send the caster's own
line and a room line naming the caster once, through `SendTrio` with
`selfCastAudience` (`Actee` is `messaging.NoLine`), so a shapes-only
observer reads "a figure". **M4d PR 3** first moved the player self-cast
room lines off `sendVisualRoomText`, which never calls `messaging.HideNames`;
parity slice 3b made the same pair serve a mob casting on itself.
The retarget notice ("You turn your attention to X!") is built once, by
`actions.RetargetNotice` (`internal/actions/retarget_notice.go`), for
`DoCombat`'s validate-aggro pass, `emitRetargetMessage`, and the mob-departure
retarget in `actions.ClearRoomAggroOnDeparture` (moved from `mobcommands` by
flee parity slice 4a, so `RelocateMob` and a walking `Go` share it); it hides X by the
reader's sight and is not suppressed in the dark, because each caller picks
the new target from whoever is already attacking the reader. The ordinary
melee swing lines used to be rewritten here too, by `replaceDarknessMessages`
(`NewRound_DoCombat_helpers.go`); **M4d PR 2 deleted that function.** Identity
hiding for a swing's personal lines now happens upstream, inside
`internal/combat`, before this package ever sees the `AttackResult` — see
`hideIdentitiesInPersonalLines` in `internal/combat/context.md`. This
package's own job is unchanged for everything ELSE it renders (the trio
lines above, the wait-round personal lines below). The wait-round
participant (personal) lines (`handleCombatWaitRound` in
`NewRound_DoCombat_resolution.go`, drained from `combat.GetWaitMessages`'s
authored `{actor}`/`{actee}` text) have no swing events for identity hiding to
act on, so they judge sight directly with the swing path's own predicate
(`messaging.CanSeeSightImpairedOnly`) and, for a participant without clear
sight, send one fixed dark line instead of the authored one, the swing
path's convention, because the authored wait lines name the weapon as well
as the foe. Infrared readers get the same dark line as full darkness here,
as they do on the swing path; only clear sight reads the authored text.
**M4d PR 3** moved the wait-round's ROOM lines out of this package entirely:
`combat.GetWaitMessages` now delivers them itself through `messaging.SendTrio`
(see `internal/combat/context.md`'s "Wait-round room-line identity hiding"),
so `handleCombatWaitRound` no longer drains
`roundResult.MessagesToSourceRoom`/`MessagesToTargetRoom` — that drain was
removed as dead code rather than kept as a no-op, because `GetWaitMessages`
never populates those fields on any branch any more. Since #541
`MessagesToTargetRoom` no longer exists: round combat releases a target in
another room (`resolveCombatTarget`) before any line is drawn, so
`dispatchCritAndMessaging` and `handleCombatWaitRound` drain and sound only
the attacker's room.

### Combat Round Processing
```go
func DoCombat(e events.Event) events.ListenerReturn {
    evt := e.(events.NewRound)
    
    // Process all active combat encounters
    for _, user := range users.GetAllActiveUsers() {
        if user.Character.IsAggro() {
            // Handle player combat
            processCombatRound(user)
        }
    }
    
    // Process mob vs mob combat
    for _, mobInstanceId := range mobs.GetAllMobInstanceIds() {
        mob := mobs.GetInstance(mobInstanceId)
        if mob != nil && mob.Character.IsAggro() {
            processMobCombat(mob)
        }
    }
    
    return events.Continue
}

// Combat processing includes:
// - Multi-target combat resolution
// - Weapon durability and breakage
// - Death handling and consequences
// - Experience and loot distribution
// - Combat state management
```

### Archer Re-engagement Exemption (`archerReengageable`)

Normally a mob with no active Aggro is skipped in the combat loop (no btree
eval). An exception fires for kiting archer mobs: `archerReengageable(mob,
room, round)` returns true when ALL of the following hold:

1. The mob has an equipped ranged weapon (main or offhand).
2. `mob.CombatMemory` is non-nil.
3. The memory has not expired per `CombatMemoryDuration` (Balance config,
   default 300 rounds) — prevents stale memories triggering indefinitely.
4. The remembered target's last-seen room is the mob's own room **or**
   exactly one exit away (the bounded spatial engagement window).

When true, the mob proceeds to its behavior tree even without Aggro, allowing
a kiting archer that just retreated (clearing its Aggro) to `try_fire` on the
remembered target in the same round rather than standing inert for a full tick.
Non-archer mobs are unaffected; the unconditional nil-aggro skip applies to them.

## Quest System Integration

### Quest Progress Handling
```go
func HandleQuestUpdate(e events.Event) events.ListenerReturn {
    evt := e.(events.Quest)
    
    user := users.GetByUserId(evt.UserId)
    if user == nil {
        return events.Cancel
    }
    
    // Validate quest progression
    if !quests.IsTokenAfterOnPath(user.Character.GetCurrentQuestToken(), evt.QuestToken, user.Character.GetQuestFlag) {
        return events.Cancel
    }
    
    // Update quest progress
    user.Character.SetQuestFlag(evt.QuestToken)
    
    // Check for quest completion
    quest := quests.GetQuest(evt.QuestToken)
    if quest != nil && isQuestComplete(quest, evt.QuestToken) {
        distributeQuestRewards(user, quest)
    }
    
    return events.Continue
}

// Quest processing includes:
// - Multi-step quest validation
// - Item requirement checking
// - Skill-based quest completion
// - Reward distribution (gold, items, experience, skills)
// - Chained quest activation
```

### The ambush quest event (`NewRound_DoCombat_unified.go`, #375 phase 7)

`applyCombatProgression` raises `command ambush` (`notifyAmbushQuest`) when
a player's round carries `AttackResult.WasSurpriseAttack`, aimed at the
defender, landed or not. It is the only place the fact survives to the
progression phase (see `surpriseCandidate`). A shot from cover raises the
same event from `usercommands/shoot.go` (`ambushQuestTargets`). Quest 100
(From the Dark) listens for it. The same phase raises the mob event
`ambush_foiled` when the opener threw a swing and won none (see
`internal/behaviortree/context.md`).

### Resumed quests (`Quest_HandleQuestUpdate.go`, #375 phase 5)

`HandleQuestUpdate` asks `Character.TakeResumed(questId)` for a `start` token,
once, after `GiveQuestToken` has run (a grant of `N-start` to a shelved quest
resumes it there). On a resume it:

- marks the `GameBridge` with `SetResumed(true)` before the `quest_granted`
  chain, so the chain's `give_item` and `give_gold` hand over nothing of value
  (quest 50's pouch of shot does not come twice); state-gated chains still run;
- prints "You take up <quest> again." and logs "Took up a quest again" in place
  of the "given a new quest" banner.

An engine grant (`GameBridge.GrantQuest`) queues only a `MarkerOnly` event for
a start step, which this hook returns on before the read, so `GrantQuest`
reads the mark itself and prints the one banner.

## Player Lifecycle Management

### Player Join Processing
```go
func HandleJoin(e events.Event) events.PlayerSpawn {
    evt := e.(events.PlayerSpawn)
    
    user := users.GetByUserId(evt.UserId)
    if user == nil {
        return events.Cancel
    }
    
    // Handle first-time login
    if user.Character.Level == 1 && user.Character.Experience == 0 {
        handleNewPlayerSetup(user)
    }
    
    // Broadcast join message
    broadcastPlayerJoin(user)
    
    return events.Continue
}
```

### Player Leave Processing
```go
func HandleLeave(e events.Event) events.ListenerReturn {
    evt := e.(events.PlayerDespawn)
    
    user := users.GetByUserId(evt.UserId)
    if user == nil {
        return events.Cancel
    }
    
    // Save user data
    if err := user.Save(); err != nil {
        mudlog.Error("HandleLeave", "userId", evt.UserId, "error", err)
    }
    
    // Clean up combat state
    user.Character.ClearAggro()
    
    // Broadcast leave message
    broadcastPlayerLeave(user)
    
    return events.Continue
}
```

## System Maintenance Hooks

### Automatic Cleanup
```go
// Zombie connection cleanup
func CleanupZombies(e events.Event) events.ListenerReturn {
    evt := e.(events.NewTurn)
    
    expirationTurn := evt.TurnNumber - configs.GetNetworkConfig().LogoutRounds
    expiredZombies := users.GetExpiredZombies(expirationTurn)
    
    for _, userId := range expiredZombies {
        user := users.GetByUserId(userId)
        if user != nil {
            user.Save()
            users.RemoveUser(userId)
        }
    }
    
    return events.Continue
}

// Condition expiration management (abridged; see NewTurn_PruneConditions.go).
// The holder's line comes from the spec's end narration, which reads
// ConditionSpec.EndUserNotice (authored end_actee, else the generic
// "<Name> has expired.", nothing for a secret condition); ApplyConditions
// reads StartUserNotice the same way. Slice C, 2026-09-12.
func PruneConditions(e events.Event) events.ListenerReturn {
    // Prune player conditions, room by room
    for _, roomId := range rooms.GetRoomsWithPlayers() {
        room := rooms.LoadRoom(roomId)
        for _, uId := range room.GetPlayers(rooms.FindWithConditions) {
            user := users.GetByUserId(uId)
            for _, conditionInfo := range user.Character.Conditions.Prune() {
                // send the end narration to the holder and the room
            }
        }
    }
    
    // Prune mob conditions
    for _, mobInstanceId := range mobs.GetAllMobInstanceIds() {
        mob := mobs.GetInstance(mobInstanceId)
        if mob != nil {
            mob.Character.Conditions.Prune()
        }
    }
    
    return events.Continue
}
```

### Automatic Saves
```go
func AutoSave(e events.Event) events.ListenerReturn {
    evt := e.(events.NewTurn)
    
    // Save all active users periodically
    if evt.TurnNumber%configs.GetGamePlayConfig().AutoSaveFrequency == 0 {
        for _, user := range users.GetAllActiveUsers() {
            if err := user.Save(); err != nil {
                mudlog.Error("AutoSave", "userId", user.UserId, "error", err)
            }
        }
    }
    
    return events.Continue
}
```

## Audio and Visual Effects

### MSP Sound System
```go
func PlaySound(e events.Event) events.ListenerReturn {
    evt := e.(events.MSP)
    
    user := users.GetByUserId(evt.UserId)
    if user == nil || !user.ClientSettings().IsMsp() {
        return events.Continue
    }
    
    // Send MSP sound command
    soundCommand := fmt.Sprintf("!!SOUND(%s)", evt.SoundFile)
    user.SendText(soundCommand)
    
    return events.Continue
}

// Location-based music changes
func LocationMusicChange(e events.Event) events.ListenerReturn {
    evt := e.(events.RoomChange)
    
    user := users.GetByUserId(evt.UserId)
    if user == nil {
        return events.Continue
    }
    
    room := rooms.LoadRoom(evt.RoomId)
    if room != nil && room.MusicFile != "" {
        if user.LastMusic != room.MusicFile {
            user.PlayMusic(room.MusicFile)
            user.LastMusic = room.MusicFile
        }
    }
    
    return events.Continue
}
```

## Mob Round Tick (`NewRound_MobRoundTick.go`)

The MobRoundTick handler runs every round and processes per-mob updates including
condition triggers, stat/skill progression, pack scaling, and mutation acquisition.

### Pack Scaling (before per-mob loop)
```go
// TickPackSurvival returns []PackBonus — data structs to avoid import cycle
// with the rooms package. The hook handles room messaging and world events.
if b.PackScalingEnabled {
    for _, bonus := range mobs.TickPackSurvival() {
        // Emit room message: "The <group> pack moves with renewed coordination."
        // Emit WorldEvent{Type: PackStrengthened}
        // Significance: first bonus → Local, reaching max → Regional
    }
}
```

### Body reserve release (`mutation_reserve_release.go`, #680)
Titan Growth, Colossus Form and Extra Arms hold part of a player's Conviction
in reserve, so a grown body can leave less room than the companions it already
has. `releaseCompanionsOverCeiling(ch)` releases companions only to cover the
body's GROWTH since it was last acknowledged (ruling 6, D4). The mark is the
saved `Character.MutationReserveHeld`. If `mutations.OwnedReserveUnits` has
not risen past it (a login re-price, a zero-unit gain, a scour), nothing is
released and the mark follows the units down. If it has, the growth's points
are `Character.MutationReservePoints(units) - MutationReservePoints(held)`;
the overage beyond that increase stays grandfathered, and companion records
are removed newest first (bonded ones never) until the Conviction overage is
back at the grandfathered figure. The mark is then set to the units. A save
from before the rule holds 0, so its first login treats the whole body share
as growth. `releaseCompanionsForUser(user)`
recalculates stats, runs it, dismisses the live mobs (charmed creatures run
their charm's expired command, which may leave them in the room; summoned ones
dissolve), tells the player and republishes the pool. The room line comes from
`releaseRoomLine`: "{name} slips its bond." for a charmed creature, "{name}
slips its bond and leaves." for one that despawns. Two callers: `MutationGained_ReleaseCompanions`, registered on
`mutations.Gained` (every player rank gain, silent Bloom and Phial grants
included), and `PlayerSpawn_HandleJoin`, which runs it before companions are
spawned so only records are dropped.

### Mob Mutation Acquisition (inside per-mob loop)
Progress resets only when a mutation is granted: a tick where `CanGain` leaves
nothing that fits keeps its progress for the next tick (#680).
After condition triggers and before `Validate()`:
```go
// Guard: MobMutationEnabled && mob.Character.Aggro != nil
// Progress: += MutationProgressGainPerRound * MobMutationRate
// Threshold: MutationBaseProgress * MutationProgressScale^mutationLoad
// On acquire/deepen:
//   - Room flavor text
//   - EmitWorldEvent(MobMutationGained/Advanced)
//   - Significance based on mutation rarity (>=8 Global, >=5 Regional, else Local)
//   - Deepening to level 3 bumps significance one tier
```

### Per-Mob Loop Order
1. Condition trigger checks
2. Stat/skill progression (`MobProgressionEnabled`)
3. **Mutation acquisition** (`MobMutationEnabled`)
4. `Character.Validate()`

## The damaging condition tick (both round ticks, conditions unification 2026-09-12)

Since the ten combat conditions became records, every dot in the game ticks in
ONE place. The eleven records that carry a `tick_pool` and a NEGATIVE tick are
39 Venom, 40 Spore Toxin, 78 Toxic Cloud, 89 Throttled (the one STAMINA dot),
94 Cold Discharge, 96 Hull Discharge, 97 Arc Trap, 106 Searing Backlash, 115
Rending Bleed, and 121 Poisoned / 122 Bleeding, whose sign rides on the
magnitude their producer passes (`tick_from_magnitude`) rather than on an
authored `tick_percent`. The same branch runs the seven healing tick records
(5, 6, 7, 32, 33, 47, 50), so read it as "every tick record", not "every dot".
List them with `grep -l tick_pool _datafiles/world/dogmud/conditions/*.yaml` rather
than trusting this enumeration.

That one place is the `tick_pool` branch of the condition trigger loop
in `NewRound_UserRoundTick.go` and its mirror `tickMobConditions` in
`NewRound_MobRoundTick.go`. There is no longer a separate condition tick
(`TickConditions`, deleted) and no separate poison and bleed block in
`NewRound_AutoHeal.go` (deleted). This moves poison and bleed harm EARLIER in
the round: the round ticks run before `DoCombat`, AutoHeal ran after it.

**Both ticks fill a zero tick amount through `fillZeroTickAmount`**
(`condition_tick_amount.go`, drink path unification 2026-09-28; narrowed by
tick amount at apply, 2026-09-28). Before this only the player tick filled
it, so every event-applied heal-over-time and damage-over-time on a MOB was
inert; the mob round tick now heals and damages over time like the player
tick.

A `tick_pool` condition applied through the event queue (spells, potions,
area and mutator conditions, hazard-room dots) no longer arrives at the tick
with `TickAmount` 0: `Condition_ApplyConditions` computes it immediately
after the record lands, via `setTickAmountAtApply(targetChar, conditionInfo,
evt.ConditionId, evt.TickScale)` — `tickPoolMax(c, pool)` (the holder's max
for `"health"`/`"stamina"`/`"conviction"`, extracted so both functions share
it) times the spec's `TickPercent`/`TickVariance`/`TickMin`, at the
applier's `TickScale` (0 means 1.0; a spell passes `spellTickScale(caster)`,
everything else passes none). A refresh recomputes it too, so a recast
rescales an existing record rather than leaving its first cast's amount
stuck. `fillZeroTickAmount` is now the fallback for a `tick_pool` condition
added SYNCHRONOUSLY, bypassing `Condition_ApplyConditions` entirely — e.g.
`Character.AddConditionMagnitude` for a former combat condition — where
`TickAmount` genuinely can still be 0 at tick time; it computes the amount
from the holder's pool at scaling 1.0, caches it with `SetTickAmount`, and
returns it; read the RETURNED value, not `condition.TickAmount`.

Three things the tick path does at the moment health harm lands, all of which
the old poison hook did and the condition tick path did NOT:

- `cancelDamageConditions(char)` (`combat_shared_helpers.go`), so a damaging
  tick now wakes a sleeper and cancels a `cancel-on-damage` record. (The
  craft/salvage interrupt is in `Character.ApplyHarm` itself, #514.)
- `tickCauseFor(spec)` (`tick_cause.go`) returns "poison" for a `poison`-flagged
  record and "bleeding out" for a `bleeding`-flagged one, and the tick stamps
  it on `Character.LastTickCause` with `LastTickCauseRound`. `deathCauseFor`
  (`Death_PlayerAnnouncement.go`) reads the held 121 or 122 record by id first
  and falls back to the stamp within one round, which is how a kill by the last
  tick of a record survives both the already-expired instance and `PruneConditions`.
- The per-trigger flavour line is skipped when the trigger also expires the
  record (`PruneConditions` narrates the end instead), but the harm itself is NOT:
  the player path used to gate the whole body on `!condition.Expired()` and silently
  dropped the only tick of a one-trigger record.

A stacking record (122 Bleeding) reaches this branch once per round with
`TickAmount` already set to the sum of its live stacks, so every item above
happens once however many stacks are live; see "Stacking records" in
`internal/conditions/context.md`.

**Prone recovery runs after the condition tick on both sides.** `tickMobConditions` runs
before `tickMobProneRecovery`, and since slice 1b (owner ruling 2026-09-14)
`UserRoundTick` calls `AttemptRecovery` after `Conditions.Trigger` too. A failed or
gated attempt adds the one-tick 118 Recovering record, which must still be live
when `DoCombat` reads `attacks_cap`; before slice 1b the player's own tick
expired it first. The player attempt is skipped when
`Character.Health <= 0` or `Character.DeathQueued`, because a lethal bleed or
poison tick just above may have queued the death, and a dying player must not
scramble to their feet.

`NewRound_AutoHeal.go` keeps only the REGEN half, and it reads the same
vocabulary rather than an enum. **The whole hook is behind
`if evt.RoundNumber%3 != 0 { return }`, so regen lands every THIRD round**, not
every round, and that gate is also why the poison and bleed harm that used to
live here landed every third round while the duration it counted down ran every
round. Both records tick every round since slice 1b. Four branches read `regen_mult`, and the two kinds do NOT read it the
same way:

- **Out of combat** (player and mob) there is base regen regardless, and the
  record is a multiplier ON it: the branch computes `healthRegen` /`hpRegen`
  first, already scaled by toxicity, the mutation regen multipliers and the
  room mutator multiplier, then applies
  `if regenMult := Conditions.Effect(conditions.EffectRegenMult); regenMult > 1.0`. The
  `> 1.0` test is what stands in for "is a record held", because `Effect` is a
  product with identity 1.0.
- **In combat** (player and mob) there is no base regen at all, so the whole
  branch is gated on `Conditions.HasEffect(conditions.EffectRegenMult)` and the heal is
  `HealthPerRound()` times the multiplier.

The player's "Your wounds knit closed." line is gated on `HasEffect` in BOTH
player branches, so an out-of-combat player regenerating without a record heals
silently. Record 120 Regenerating is what a heal spell or a corpse feed
applies, and its end is narrated by `PruneConditions` like any other record's.

---

## Mob AI and Behavior

### Idle Mob Processing
```go
func IdleMobs(e events.Event) events.ListenerReturn {
    evt := e.(events.NewRound)

    for _, mobInstanceId := range mobs.GetAllMobInstanceIds() {
        mob := mobs.GetInstance(mobInstanceId)
        if mob == nil || mob.Character.IsAggro() {
            continue
        }

        // Every idle mob gets one MobIdle a round; the ActivityLevel
        // rolls live in HandleIdleMobs (mobs.Mob.RollIdle, #317).
        events.AddToQueue(events.MobIdle{
            MobInstanceId: mobInstanceId,
        })
    }

    return events.Continue
}
```

**Stranded folds (#242).** A mob's fold step (`handleMobFoldCasting`) runs
in the combat round. In combat it steps every fold; out of combat it steps
a help fold only (`mobHoldsHelpFold`: a non-harm spell, or one no longer
defined), ahead of the non-combatant skip, as a player's fold steps
whether or not they fight. So an idle buff (Seren's `cast
conviction-ward`, Rhett's `conviction-armor`) weaves, resolves and clears
the cast. A HARMFUL fold held out of combat is stale (its target left or
the caster was released), and `IdleMobs` ends it through `endStrandedFold`
/ `fizzleMobFold` ("<caster>'s spell fizzles." by sight, the sputter by
sound): before the release when a player target walked out (a help fold
such as a self-heal is kept through that release and resolves at its out
of combat fold step), and for any
mob out of combat still holding one, every round, which covers a mob
target that walked or fled out (`actions.ClearRoomAggroOnDeparture`
releases the caster) and every other release. Between them every stale
fold ends: a help fold whose target died or left fizzles at its own fold
step (`TargetGone`, or no target found at completion). A harmful cast a
mob begins out of combat commits it to its target, a mob target as well as
a player (`mobcommands.Cast`, `castFoeMob`), so its fold steps in combat
and resolves rather than being swept.

```go
func HandleIdleMobs(e events.Event) events.ListenerReturn {
    evt := e.(events.MobIdle)

    mob := mobs.GetInstance(evt.MobInstanceId)
    if mob == nil {
        return events.Continue
    }

    // --- Crafter tick (fires on restock cycle, not every idle tick) ---
    // TickMobCraft returns a CraftResult only when a craft is attempted.
    // The hook handles room messaging and world event emission to avoid
    // import cycles in the mobs package.
    craftRoom := rooms.LoadRoom(mob.Character.RoomId) // loaded once
    if result := mobs.TickMobCraft(mob, combat.SightRoom(craftRoom)); result != nil {
        // narrateShopCraft: craft success/failure via actions.NarrateCraftPhase
        // (no start line); salvage and restock-only keep their own lines
        // Emit MobCraftedRare world event if SkillMinimum >= CrafterRareThreshold
    }

    // Idle roll (#317): chatter and movement roll apart, each weighted by
    // its share of the pool (mobs.Mob.RollIdle). An emote or say goes out
    // whole as `ambient mob_chatter <cmd>` (issueIdleChatter); a round with
    // neither looks for trouble.
    chatterCmd, moveCmd := mob.RollIdle(idleRollInput(mob, idleRoom), util.Rand)

    return events.Continue
}
```

### Schedule executor (chunk 3.2)

- `NewRound_IdleMobs_schedule.go`: schedule executor branch inserted
  between the conversation guard and path-walker in `HandleIdleMobs`.
  On every tick: resolves the current segment via `mobs.CurrentSegment`,
  swaps `mob.IdleCommands` on segment transition, queues a `pathto`
  toward the segment `target_room`, falls back to `pathto home` after
  `ScheduleMaxPathRetries` consecutive failed path attempts. Leaving a
  sleeping segment (`WantsWake`) cancels Sleeping and, for a mob that was
  asleep and sitting, stands it free (`mobs.StandWokenSitter`, owner
  2026-12-14); a mob on the floor stays down. It does not go through
  `mobs.OnSleeperWoken`, which would also stamp the re-sleep grace.
- `NewTurn_PruneConditions.go`: `wokenSeated` gets up a mob whose Sleeping
  record this prune dropped when it is still seated and out of a fight,
  through `mobs.StandWokenSitter` (no grace stamp; a dying mob stays
  seated). It catches a sleep that ran out on its own and any cancel that
  skipped `mobs.OnSleeperWoken` (plan 3b-1b Task 10 addendum B).
- `shopHasCustomer(mob)` (owner 2026-11-07): a shopkeeper in their own shop
  (`mob.HasShop()` and in `HomeRoomId`) does not doze off while a player who
  is not hidden is in the room; once the room has none and the wake grace has
  run, the schedule puts them back to sleep. `ScheduleWakeGraceRounds` (50)
  is now shipped in `_datafiles/config.yaml`.
- `BroadcastTips` (`NewRound_BroadcastTips.go`) reaches deafened players too
  (owner 2026-11-07); gates scrollback on `TipsInScrollback()` and Comms on
  `TipsInComms()` (`#782`, compact small-screen web `auto` skips duplicate
  scrollback while keeping Comms).
- `HandleJoin` (`PlayerSpawn_HandleJoin.go`) filters `Server.OnLoginCommands`
  through `filterLoginCommands` (`#782`) for `IsCompactSmallScreenWeb()`
  sessions (skipping `online`, zero-unread `inbox check`, and orphaned `print`
  spacers).
- `MobIdle_HandleIdleMobs`: `TickMobCraft` now respects the schedule
  `activity:` gate — it returns nil immediately when the mob's current
  segment `activity` is not `"craft"`.

### Patrol executor (chunk 3.4)

- `NewRound_IdleMobs_patrol.go`: `patrolTickPlan` (pure decision)
  + `applyPatrolPlan` (side effects). Runs in IdleMobs AFTER the
  schedule branch, so a schedule-stamped `active_patrol_id`
  (from an `activity: patrol` segment) is visible. Reads-and-
  clears the stamp; falls back to `mob.PatrolId` for standalone
  patrols.
- `NewRound_IdleMobs_schedule.go`: stamps `active_patrol_id`
  MiscData in `applySchedulePlan` when the current segment has
  `activity: patrol`.

### Movement parity 4b: a tired mob waits on its path

`advanceMobPath(mob) bool` (`NewRound_IdleMobs.go`) is the path walker,
extracted out of `IdleMobs`'s per-mob loop body; it returns true when the mob
is busy with its path this round (a step issued, a re-path queued, or a
tired wait) so the caller does not also queue an idle command. Before this
slice a mob's step was free and unconditional; now `quoteMobPathStep(mob)
(mobs.PathRoom, actions.MoveCharge, bool)` peeks the mob's next step
(`mob.Path.Peek()`, which does NOT advance the queue) and quotes it with
`actions.QuoteMobStep` before `advanceMobPath` issues it. Three outcomes:

- **Affordable** (`quote.OK()`): `mob.Path.Next()` advances the queue and the
  step is issued exactly as before.
- **Not affordable now, but could be once rested** (`!quote.OK() &&
  !quote.Never`): the mob WAITS. The path is left untouched (nothing is
  dequeued) and `advanceMobPath` re-quotes the same step next round. This
  replaced the old "not standing in `Current().RoomId()` re-paths through
  remaining waypoints" behaviour for this case (fact V21 predates 4b): a
  mob that simply cannot pay is not off its path, so it must not re-path.
- **Never affordable, even rested** (`quote.Never`, `MoveCharge.Never`):
  `mob.Path.Clear()` and, if home, `WanderCount` resets. A cleared path
  hands the mob back to the idle command, schedule and patrol fallbacks
  instead of parking it on an impossible step forever.

A mob standing off its path (moved by something else) re-paths through its
remaining waypoints. A path set by `pathto found` (a planner's errand,
`mob.Path.FoundOnly()`) re-paths as `pathto found <waypoints>`
(`mobs.PathtoCommand`), so it still
takes only the secret exits the mob found (#781, owner ruling 13); a
scripted path re-paths as plain `pathto`.

`mobPathStepWaiting(mob) bool` re-runs `quoteMobPathStep` and reports the
middle case above (a step the walker would take that is affordable-later,
not-affordable-now). The patrol executor's `applyPatrolPlan` (`WantsPath`
branch, `NewRound_IdleMobs_patrol.go`) calls it before incrementing
`patrol_path_fail_count`: a mob resting mid-path has not failed to path, and
counting the rest would trip the `MaxPathRetries` home fallback on any
sufficiently long rest. The schedule executor's own path-progress counting
(`NewRound_IdleMobs_schedule.go`) is unaffected — only a *new* `pathto` issue
counts there (fact V22), which a waiting mob never triggers.

### Conversation executor (chunk 3.6)

- `NewRound_IdleMobs_conversations.go`: conversation branch runs in
  the idle-mob per-tick handler AFTER schedule and patrol branches.
  Calls `conversations.TryStart(mob, roomMobIds)` to attempt starting
  a new conversation; if successful, skips idle command dispatch for
  this round. Per-round during an active conversation, calls
  `conversations.TickConversation(mob, partnerId)` to advance one line,
  returning control when the exchange finishes. Gating: both NPCs must
  be fully idle (no combat, no sleep, no existing conversation, off
  cooldown) and have an active relationship edge.
- Player-arrival boost: `internal/usercommands/go.go` calls
  `conversations.TryStart(character, room.GetMobIds())` when a player
  enters a room, applying `ConversationPlayerArrivalBoostPct` chance to
  trigger a conversation between cohabiting NPCs. This adds ambient life
  to busy rooms without burdening the continuous idle tick.

## Integration Patterns

### Event System Integration
```go
// All hooks integrate with the event system
- events.RegisterListener()        // Register event handlers
- events.AddToQueue()             // Queue new events from handlers
- events.Continue/Cancel          // Control event processing flow
```

### Cross-System Communication
```go
// Hooks coordinate between systems
- users.GetByUserId()             // User management integration
- rooms.LoadRoom()                // Room system integration
- mobs.GetInstance()              // Mob system integration
- combat.AttackPlayerVsMob()      // Combat system integration
```

## Usage Examples

> **These examples are illustrative, not compilable.** They use placeholder
> event and helper names to show the *shape* of a listener. For a real
> registration, read `RegisterListeners()` in `hooks.go` — that is the single
> function where every listener in this package is wired up, and it is the
> authoritative list of what the engine actually listens to.

### Listener registration

Listeners are not registered individually from scattered files. `hooks.go`
exposes exactly one entry point:

```go
func RegisterListeners()
```

`main.go` calls it once at start-up. Adding a hook means adding a listener
registration inside that function and a handler file alongside it — there is no
`RegisterCustomHook`, and modules register their own listeners through the
plugin API instead (see `internal/plugins`).

The handler shape is:

```text
func <HandlerName>(e events.Event) events.ListenerReturn {
    evt, ok := e.(events.<EventType>)
    if !ok {
        return events.Continue
    }
    // ... work ...
    return events.Continue
}
```

(Illustrative shape, not a real symbol. Real handlers in this package follow
it: see `wireCombatPhaseVetoes`, `wireInboundAggroCleanup`.)

**Returning the wrong `ListenerReturn` swallows the event** for every listener
behind you. `events.Continue` is almost always what you want.

### Event Processing Flow
```go
// Example of event flow through hooks
// 1. Player attacks mob
events.AddToQueue(events.Combat{
    AttackerId: userId,
    TargetId:   mobInstanceId,
})

// 2. Combat hook processes attack
func DoCombat(e events.Event) events.ListenerReturn {
    // Resolve combat
    result := combat.AttackPlayerVsMob(user, mob)
    
    // Check for death
    if mob.Character.Health <= 0 {
        events.AddToQueue(events.MobDeath{
            MobInstanceId: mobInstanceId,
            KillerId:      userId,
        })
    }
    
    return events.Continue
}
```

## Combat State Machine Integration (chunk 0)

Four files in the hooks package wire the Combat Phase machine into the
engine without creating import cycles (the characters package cannot
import hooks; hooks import characters and register via `OnCharacterCreated`).

### CombatPhase_Vetoes.go

Registers the seven veto callbacks on every new `Character` via
`characters.OnCharacterCreated(wireCombatPhaseVetoes)`.

Each veto reads the current character field for its concern. Future
chunks replace each closure body as the corresponding machine lands
(e.g., `RegisterLifeCheck` will read `c.LifeMachine.State() == Alive`
once the Life machine ships in chunk 2).

| Veto registration | Reads |
|-------------------|-------|
| `RegisterCombatantVeto` | `c.IsCombatant()` |
| `RegisterActivityCheck` | `c.IsActing()` (negated) — queries Activity machine |
| `RegisterLifeCheck` | `c.Health > 0` |
| `RegisterPositionCheck` | `c.IsStanding()` (Position FSM, chunk 4b R5) |
| `RegisterTargetCombatantCheck` | target's `IsCombatant()` via users/mobs lookup |
| `RegisterTargetLifeCheck` | target's `Health > 0` via users/mobs lookup |
| `RegisterTargetPresenceCheck` | player grace condition (`NoAggroTarget`) check |

### CombatPhase_BtreeEvents.go

Registers an `AfterTransition` cascade that fires btree transition events
whenever a mob's Combat Phase state changes. Player characters also have
`CombatPhase` but the btree system only fires for mob instances.

Events fired (once per state transition, not per round):
- `mob_engaging` — `Idle → Engaging`
- `mob_engaged` — `Engaging → Engaged` (after `RoundsUntil` countdown)
- `mob_disengaging` — `Engaged → Disengaging` (flee initiated). Before flee
  parity slice 4a a mob's flee never went through `CombatPhase` at all (it
  resolved instantly in the old `mobcommands.Flee`), so this event never
  actually fired for a mob; `actions.BeginFlee` now drives every mob flee
  through the same `TransitionToDisengaging` a player uses, so it fires for
  real.
- `mob_combat_ended` — any → `Idle` (target died, flee succeeded, etc.)

Tick events (`mob_combat_round`, `mob_idle`) fire from the round driver
via `DispatchTickEvent`, not from this file.

Mob ownership is resolved via `findMobOwningCharacter`, an O(N) scan
over all mob instances that compares `Character` pointer identity. This
is acceptable because transition events fire at most once per state
change (not per round).

### CombatPhase_FleeCancellation.go

Registers an `AfterTransition` callback (`wireFleeCancellationMessage`, hook
label `flee_terminal_cancellation`) on every character, player or mob. When an
admitted flee moves from `Disengaging` to `Idle` for a terminal reason other
than flee success or the character's own death, the callback retracts the
one-use flee admission via `Character.CancelFleeAdmission`. It then looks up a
player by the character (`users.GetByUserId` and a pointer-identity check) and
sends the terminal line only when one is found, so a mob's cancellation is
silent. This covers target-death and combat-cleanup paths that remove the
character from the next combat round before `handlePlayerFlee` /
`handleMobFlee` can resolve the attempt. Before slice 4a this only ever
touched players (the label was `player_flee_terminal_cancellation`); a mob's
flee did not use the admission handoff at all.

### CombatPhase_CompanionAssist.go

Registers `SubscribeAttackersChange` on every character. When a charmed
companion's inbound attacker list grows (new attacker recorded), the
handler reactively directs the companion's owner and sibling companions
to join the fight — without waiting for the next round tick.

Behavioral parity with the old polling path in `NewRound_DoCombat`:
- Same `AutoAssist` flag check on the companion entry
- Same `NoAggroTarget` grace-period guard on the owner
- Sibling companions in the same room are also assisted

An owner who sees nothing in their room is not sent to `attack @<id>` /
`attack #<id>` (#454): the sight gate would refuse the id form and tell them
"You can't find them here." every round. This path and
`handleCompanionOwnerAssist` (`NewRound_DoCombat_helpers.go`) both skip such
an owner through `memberSeesSomething`, the check party auto-assist uses.

The polling `CompanionAutoTarget` in `combat_retarget.go` remains as a
fallback. Duplicate attack commands are benign (second attempt is vetoed
by the already-fighting state).

### combat_retarget.go

Contains three functions moved from the deleted `aggro_helpers.go` in
chunk 0's sunset pass. Still consumed by `NewRound_DoCombat`.

- **`ValidateAggro(char)`** — checks if the character's `Aggro` target
  still exists and is alive in the same room; calls `EndAggro()` and
  returns false if stale.
- **`RetargetOrEnd(char, room, userId, mobInstanceId)`** — clears current
  aggro and scans the room for a new target already attacking the
  character (or the character's companions). Returns true if a new target
  was found and `SetAggro` was called.
- **`CompanionAutoTarget(mob, room)`** — polling fallback for companion
  auto-assist. Runs once per round in `NewRound_DoCombat`. Directs idle
  companions to join the owner's fight or intercept mobs attacking the
  owner.

The "You turn your attention to X!" builder used to live here as
`retargetNotice`; it moved to `actions.RetargetNotice`
(`internal/actions/retarget_notice.go`) so `mobcommands.go`'s mob-departure
retarget could share it too, since nothing imports `hooks` but both `hooks`
and `mobcommands` import `actions`.

### Round driver dispatch (NewRound_DoCombat.go)

The round driver reads Combat Phase state instead of legacy `Aggro`:

- `c.IsInCombat()` replaces `c.Aggro != nil` in the "who is fighting?"
  loop.
- `c.CombatPhase.OnRoundTick()` advances `Engaging` → `Engaged` when
  `RoundsUntil` hits zero.
- `c.CombatPhase.DispatchTickEvent()` fires `mob_combat_round` or
  `mob_idle` btree events per character per round.
- **`handleMobFlee(mob *mobs.Mob, room *rooms.Room) bool`**
  (`NewRound_DoCombat_helpers.go`, flee parity slice 4a) is the mob twin of
  `handlePlayerFlee`: both call the shared `actions.ResolveFlee` and only
  render their own room lines. It runs in the mob in-combat block, after
  `handleMobFoldCasting` and the aggro-validate/retarget pass, at the same
  point `handlePlayerFlee` runs in the player pass; returning true skips
  combat for the mob this round. On an escape it calls the uncharged
  `actions.RelocateMob` (a player's flee pays no movement cost either) and
  fires the `mob_flee` behaviour event. Before this slice a mob's `Flee`
  resolved instantly in `mobcommands.Flee` with no round-later step at all.
  A mob still casting never reaches it, but `mobcommands.Flee` drops the
  cast when it begins the flee, as the player's command does. The player's
  "X flees to the <exit> exit!" line is followed by
  `actions.LearnSecretExitWatchingNow` (#781 ruling 14), so an onlooker who read
  it learns a secret exit it names; the mob's lines are `RelocateMob`'s.
- **A mob attacked from the next room** (`NewRound_DoCombat_unified.go`,
  not yet in combat) walks to its attacker through
  `Room.FindKnownExitTo(defChar, atkChar.RoomId)`: a secret exit only once the
  mob found it (#781, owner ruling 13). With no known exit it does not walk
  and only queues its `attack`.
- **`PackFlee`** (`MobDeath_PackFlee.go`) queues `flee` only on packmates for
  which `actions.FleeGate` returns `FleeOK`, and counts only those toward the
  scatter line. That covers the owner ruling that idle packmates stay put
  (`FleeRefuseNotInCombat`) and also skips a fighting packmate that cannot
  begin a flee (knocked down, grappled, rooted, frenzied), which would
  otherwise be announced scattering while it stayed.

### Verbosity gating (combat_verbosity.go)

Implements the player-configurable combat-text verbosity system (full /
medium / light). Touch-points live in `dispatchCritAndMessaging`
(`NewRound_DoCombat_unified.go`) and two round-end flushes called from
`NewRound_DoCombat.go`:

- **`dispatchCritAndMessaging`** — drains participant lines via
  `drainParticipantLines` (viewer's own level) and room lines via
  `drainSpectatorLines` (one step lower per spectator,
  `user.GetCombatVerbosity().OneStepLower()`). Medium suppresses
  dodge/parry/block lines; Light suppresses all individual hit lines.
  The floor rule (incoming hit-category lines always pass to the
  defender regardless of setting) is enforced here, and a
  `combat.TaggedMessage` marked `AlwaysShow` (the melee defence-shortage
  note, which rides a suppressible defence category) passes at every
  level in both drains. Sight-gating is NOT
  uniform: participant tally recording (below) gates on
  `messaging.CanSeeSightImpairedOnly` (no sleep gate), while
  `recordSpectatorTallies` gates on `messaging.CanSeeClearly` (sleep-
  gated). Read the source at the call site before assuming either one;
  they answer different questions on purpose (see that function's
  comments).
- **`recordTallyFor` / `recordSpectatorTallies`** — when a viewer's
  effective verbosity is Light, the AttackResult's swing data is
  recorded into a per-viewer `combatTally` accumulator instead of
  being sent immediately.
- **`flushCombatTallies`** — called once at the end of `DoCombat` after
  all AttackResults for the round are processed. Renders and emits one
  compact summary line per fight pair per viewer.
- **`markBlindCombatant` / `flushBlindCombatNotices`** (M4d PR 2, Task
  4): a second, independent per-round accumulator
  (`roundBlindCombatants`, a `map[int]bool`) tracking players who
  fought this round (as attacker or defender, via
  `dispatchCritAndMessaging`) while their sight verdict was not
  `SightFull`, using the same `CanSeeSightImpairedOnly`-derived
  booleans (`srcCanSee`/`tgtCanSee`) that section already computes.
  Shapes-only viewers are included, not just fully blind ones: the
  notice keys on the sight VERDICT, while the score rides the sight ramp
  (lighting plan 5b, `internal/combat/context.md`), and only when the
  player's `messaging.SightMult` in the room is below 1.0 (lighting plan
  5c). A dazzled combatant with full sight gets no blind notice, by
  design: the glare notice below is theirs. Membership in this set is
  the "fought this round" signal; `roundTallies` cannot serve that role
  because it only contains Light-verbosity viewers who could ALSO see
  clearly (recording is skipped for a blind participant precisely to
  avoid leaking a named summary, see the `srcCanSee`/`tgtCanSee` gate
  comments). `flushBlindCombatNotices`, called once at the end of
  `DoCombat` beside `flushCombatTallies`, sends
  `messaging.CategoryCombatBlindWarning` once per blind combatant and
  clears the set. Not floor-protected: it goes through the viewer's
  ordinary `Verbosity.Suppresses` gate, and the category is in
  `suppressibleAtLight` only (`internal/messaging/verbosity.go`, owner
  ruling): it passes at Full and Medium and is suppressed at Light.
- **`markGlareCombatant` / `flushGlareCombatNotices`** (#319): the blind
  notice's twin for glare. A dazzled fighter is `SightFull`, so the blind
  notice never speaks for them, yet glare lowers their `SightMult` all the
  same. `markGlareCombatant`, called beside `markBlindCombatant` in
  `dispatchCritAndMessaging` with the same verdicts, records a player who
  sees clearly while `messaging.ComfortDistance`'s bright fraction is above
  0 and `SightMult` is below 1.0 (`roundGlareCombatants`).
  `flushGlareCombatNotices`, called right after `flushBlindCombatNotices` at
  the end of `DoCombat`, sends `glareCombatNoticeText` ("The glare is too
  bright, so your attacks and defense are weaker.") on the same category and
  verbosity gate, but ONCE PER FIGHT: `glareToldThisFight` remembers who was
  told, and the flush forgets every player no longer
  `Character.IsInCombat()`, so a later fight tells them again. A notice
  suppressed at Light is not counted as told.

### Attacker progression firing (U10b-1 Task 10)

`processAttackerProgression` (`NewRound_DoCombat_helpers.go`) fires the round's
ordinary attacker awards: ONE per weapon that SWUNG, routed through
`Character.AwardResolved` with a single `CandidateFor` candidate. Full weight on
a clean hit, `Balance.ProgressionFailureFraction` otherwise. It replaced an
`if !wh.CleanHit { continue }` gate, so a weapon whose swings were all deflected
or missed used to train nothing at all.

Two consequences worth knowing before touching it:

- **Awards per weapon per round went from `P(clean hit)` (measured 0.3856) to
  1.0**, roughly 2.6x. Any retune of `skills.SkillProgressionMultipliers` has to
  be fitted against 1.0, not against a hit rate.
- **The count of awards is the count of hand slots that swung.**
  `collectAttackWeapons` contributes a fist per empty hand slot, so bare hands
  take two unarmed-combat awards, a one-handed wielder takes one weapon-combat
  plus one unarmed-combat from the empty offhand, and a two-handed wielder takes
  one. `AttackResult.WeaponHits` is therefore never empty in production and no
  round-level fallback belongs beside the loop.

### Surprise-attack skullduggery progression (U10d)

`NewRound_DoCombat_unified.go`'s per-round progression pass awards a SECOND,
separate `progression.Outcome` (skill `skullduggery`, stat left empty) when
`res.WasSurpriseAttack && res.CleanHit` — outside the per-weapon `WeaponHits`
loop, on purpose, so a multi-swing ambush round pays the ambush bonus once,
not once per landed swing. It keys on `AttackResult.WasSurpriseAttack`
(`internal/combat/attackresult.go`), not on `Aggro.Type`: `calculateCombat`
demotes `SurpriseAttack` to `DefaultAttack` the moment it arms the opening
strike (see `internal/combat/context.md` "U10d — the opening strike"), so by
the time this progression pass runs, `Aggro.Type` always reads
`DefaultAttack` and a condition written against it would never fire.

## Awareness State Machine Integration (chunk 1)

Four files in the hooks package wire the Awareness machine into the
engine without creating import cycles (the characters package cannot
import hooks; hooks import characters and register via `OnCharacterCreated`).

### Awareness_Vetoes.go

Registers the activity check and detection-roll veto callbacks on every new
`Character` via `characters.OnCharacterCreated(wireAwarenessVetoes)`.

Each veto reads the current character field for its concern.

| Veto registration | Reads |
|-------------------|-------|
| `RegisterActivityCheck` | `c.IsActing()` (negated) — queries Activity machine |
| `RegisterDetectionCheck` | validates sneak attempt is proceeding (scaffold) |

### Awareness_Cascades.go

Registers an `AfterTransition` callback on the Awareness machine. When
the machine transitions away from or into the `Hidden` state, the hook
applies or removes condition #9 to keep the visible effect synchronized with
the invisible state.

A shroud hide (#444) is the exception: when the hide's data says
`awareness.HideShroud` (stored by `ResolveConcealmentAs` before the
transition), the Hidden cascade adds no record 9, so the hide is Hidden plus
record 31 and its end is told once, by 31's end line. `light_spell.go`'s
`shroudSpellApplication` stamps the caster's `characters.ShroudScore` on
record 31 as its magnitude, and `ApplyConditions` tells no start room line
for a hidden-flag record landing on a holder already hidden. Every other
condition line about a hidden holder reaches only the players who perceive
them (#458, see `conditionLineUnseenBy`). `conditionLineUnseenBy`,
`playersNotPerceiving`, `mobDisplayName`, `mobSeenName` and `mobHiddenFrom`
are thin wrappers over `actions.UnseenBy`, `actions.PlayersNotPerceiving`,
`actions.MobDisplayName`, `actions.MobSeenName` and `actions.MobHiddenFrom`.

Also registers an `AfterTransition` callback on the Combat Phase machine
that reveals a hidden character on `Idle → Engaging`. A surprise attack is
**not** exempt: stealth breaks the instant the ambusher engages. The
ambusher keeps their opening strike anyway, because that bonus reads
`Character.Aggro.Type` (in `combat.calculateCombat`, well after this
cascade has run), not `IsHidden()`.
`internal/hooks/surprise_reveal_test.go` pins both halves — the reveal
fires, and it does not clear `Aggro.Type`.

One exemption (owner ruling R6, messaging M6 slice 4): a transition under
`combatphase.TriggerCastFold` does not reveal. That is a mob's harmful cast
committing it at cast start only so its fold steps (`targeting.ReasonCastFold`,
#242). Starting a cast never breaks hiding; a harmful spell breaks its
caster's hiding when it lands, for every caster, through
`revealForHarmfulSpell` (hiding only, via the Awareness machine, not
`RevealForCombat`): in `commitHarmfulSpellAggro`, and in
`resolveMobDrainArea` once the drain has drawn from anyone. The mob combat
round skips its cancel-on-combat strip while the mob is folding, so the strip
does not reveal it either; a cast that ends without landing leaves the strip
to reveal it on its next round. The exemption is keyed on the trigger, not on
`IsCasting`, so a hidden caster mid-fold that commits to combat any other way
is still revealed by the cascade. Being struck reveals it whatever its combat
state: melee, special moves and taunt through `RevealForCombat`, a harmful
spell through `revealForHarmfulSpell` on the target in
`commitHarmfulSpellAggro` (the area drain still reveals none of its
targets). GMCP `Char.Enemies` lists no row for a hidden mob the viewer does
not perceive. `spell_hiding_test.go` pins the hiding rule;
`modules/gmcp/gmcp.CharEnemies_test.go` pins the enemies panel.

`SetAggro` writes `c.Aggro` *before* it dual-writes the Combat Phase
transition. That order matters for anything observing `Idle → Engaging`
— notably the `mob_engaging` btree event in
`CombatPhase_BtreeEvents.go`, whose actions can read `Aggro`. It is
**not** currently covered by a test, and reversing it would not break
the opening strike, which reads `Aggro.Type` later in the round.

Events and cascades (per state transition, not per round):
- Awareness `Visible → Hidden`: apply condition #9 (not for a shroud hide) + room text "sneaks away"
- Awareness `Hidden → Visible`: remove condition #9 + room text "emerges from hiding"; clear the `sneaking` misc key (every exit from Hidden, #444), so `usercommands.Go` does not move a visible player as a sneaker
- Combat Phase `Idle → Engaging`: trigger Awareness reveal cascade (not under `TriggerCastFold`)

### Awareness_LightChange.go

Scaffolding for future light-source re-roll mechanics. Registers a
`OnCharacterCreated` callback to set up the listener registration hooks
for light-state-change events. Today a no-op pending full light-system
design; the file exists to document the integration point for future
chapters. Since lighting plan 5a the room-change listener asks
`Character.EmitsLight()` (any light term right now, so a hooded or
trimmed-off source does not count) instead of the deleted `lightsource`
flag.

### Vision-scaled spells (`light_spell.go`, lighting plan 5a; generalised lighting plan 5c)

A spell condition whose spec declares one of `conditions.ScaledKinds`
(`light_strength`, `nightvision_strength`, `infra_reach`, and since lighting
plan 5d `darkness_strength`) as `magnitude` (via
`ConditionSpec.ScaledKind`) is applied at a value and duration scaled from the
CASTER's primary stat and Spellcasting skill:
`magnitudeSpellApplication(spellData, caster, conditionId) (magnitude float64,
triggers int, ok bool)` — renamed from `lightSpellApplication` in lighting
plan 5c, when it stopped being light-only. Its magnitude comes from
`conditions.SpellScaledMagnitude(kind, stat, skill)`, shared with the admin
`setcondition` command, which picks the scaled kind's own
base/stat-divisor/skill-divisor trio (`SpellStrength*` for light,
`NightVisionSpell*` for nightvision, `InfraSpell*` for infra reach,
`DarknessSpellStrength*` for darkness, all on `configs.Lighting`), caps an
infra-reach result at `Lighting.InfraReachCap` and a nightvision result at
`configs.LightWindowShiftCap` (`conditions.CapScaledMagnitude`). Its duration
comes from `conditions.SpellScaledTriggers(kind, stat, skill)` (lighting plan
5d): darkness reads its own `DarknessSpellDuration*` trio, the other three
kinds share `SpellDuration*` (triggers floored at 1).
`ok` is false for any other condition, which keeps its authored application.
`applySpellCondition(target, spellData, caster, conditionId, casterRef,
castStart, crit)` is the one door the one spell-condition applier,
`applySpellConditionEffect` (`spell_help_effects.go`, every pairing since
parity slice 3b), calls. It fills one `events.Condition` (source "spell",
the caster ref, `CastStart` and the crit marker, messaging M6 slice 1): a
magnitude-scaled light or sight sets `Magnitude` and `Triggers`; a
`tick_pool` condition (a heal- or damage-over-time) sets `TickScale` to
`spellTickScale(caster)` (`spell_tick_scale.go`, tick amount at apply,
2026-09-28); anything else keeps its authored values. It queues the event
through the `spellConditionTarget` interface's one method,
`QueueCondition`, which a `*users.UserRecord` and a `*mobs.Mob` both
satisfy. The record then trims to its HOLDER's eyes, who may not be the
caster.

`spellTickScale(caster)` is the one caster formula for a spell tick's scale:
the caster's `Spellcasting` `combat.SkillMultiplier` times an equipped
weapon's `SpellDamageMultiplier`, adjusted for
`mutations.GearEffectivenessMultiplier`. It replaced three copies of the same
arithmetic that used to run AFTER `applySpellCondition` queued the event, one
per player/mob-caster/mob-self-cast site in `spell_resolution.go`, and poke
`Conditions.SetTickAmount` directly on a record that, on a first application,
did not exist yet — the "Compute tick snapshot" blocks, all now deleted
(`actions/drink.go` dropped its own matching snapshot the same way, at a flat
1.0 rather than `spellTickScale`, since a potion has no caster). The amount
is computed once `TickScale` reaches `hooks.setTickAmountAtApply` in
`Condition_ApplyConditions`, where the record is guaranteed to exist; see
"The damaging condition tick" below.

`sendConditionEndRoomText(r, snap, msg, names, skip...)`
(`NewTurn_PruneConditions.go`, #220) judges a light's or a darkness's end
line against the room as it was just before the record ended. The record
expires inside `Conditions.Trigger` on the round tick (or a player cancels
it), and its light stops counting at once, but the line goes out at the next
turn's prune; judged by the room then, a light's line met a room already
dark and a darkness's a room already lit. So both round ticks call
`keepEndLineSnapshots(c, room)` (`condition_end_snapshot.go`) just before
`Trigger`: for every held light or darkness record whose
`ExpiresOnNextTrigger(spec)` is true it keeps the room's snapshot for this
round (`Room.EndLineRoundSnapshot()`, one per room per round, taken before
any light or darkness there has run out, so two lights going out together
are judged against the same moment) with `rooms.KeepEndLineSnapshot`, keyed
by the record's pointer; `usercommands`
cancel keeps one with `rooms.KeepEndLineSnapshotsBeforeRemoval` before it
removes the record. The store lives in package `rooms` so both can reach
it. The prune takes it with `rooms.TakeEndLineSnapshot(rec, roomId)` and
sends with `Room.SendTextVisualToSnapshot`; with none kept (a record removed
by a path the store's doc comment lists), or when the holder has moved rooms
between the snapshot and the prune (the snapshot belongs to the room the
record ended in), the line is judged by the room as it is. The prune calls
`rooms.ClearEndLineSnapshots()` for whatever it did not take, so no entry
outlives the turn after it was kept.

`sendConditionStartRoomText` (`Condition_ApplyConditions.go`, lighting plan
5d, ruling D6 as amended by the owner on 2026-10-05) is its counterpart for
start lines: a darkness source's start line ("A pall of dark spores gathers
around X.") is judged against a snapshot of the room taken BEFORE the
condition is added (`darknessStartSnapshot`, a `rooms.VisualSnapshot` taken
only when `spec.IsDarknessSource()` and not a refresh) and sent with
`Room.SendTextVisualToSnapshot`. The record is already held when the line
goes out, so the observers it has just blinded still see it, and one who was
already blind in a dark room learns nothing. Every other start line is judged
by the room as it is. A darkness's end line needs nothing: the room is
lighter by then. `EquipBestFloorItem` (`mob_equip_best_floor_item.go`) takes
the same snapshot before every floor pickup it equips (#447), not only a
darkness.

Every condition room line goes only to the players who perceive its holder
(#458), by the rule the quit line uses: `conditionLineUnseenBy(r, holder)`
(`Condition_ApplyConditions.go`) returns `playersNotPerceiving(r, holder)`
for a hidden holder and nil otherwise, and the send skips those ids. The
start line takes the list BEFORE the condition lands (`startUnseenBy`), so a
hide landing on a visible holder reaches everyone who watched them vanish;
a hide landing on a holder already hidden is still silent (`hideOnHidden`).
Both round ticks (`NewRound_UserRoundTick.go`, `tickMobConditions`) skip
the list for a trigger line, and `PruneConditions` for an end line through
`conditionEndLineUnseenBy`, which exempts a hidden-flagged condition's end
line: "emerges from the shadows" and "shimmers back into view" announce the
holder coming back into view and must reach the watchers who could not see
them. A shroud that runs out tells that line before the prune's Validate
reveals the holder, so the exemption reads the flag, not Awareness. For
the same reason a reveal carries the holder's other end lines that turn:
`revealFirst` orders a holder's pruned records hidden-flag first and reports
whether there was one, and in such a turn `pruneEndLineUnseenBy` skips no
one, so a watcher reads "shimmers back into view" and then "stops
meditating", in that order. A
see-hidden reader perceives the holder and reads every line. The holder's
own lines are untouched. A mob holder's names come from
`conditionMobNames`, which names a hidden mob (through `mobSeenName`, the
`mobDisplayName` body without its hidden check): no reader of a condition
line is one the name would give it away to.

The same rule covers a hidden mob's own acts, by owner ruling R3 (#274: "a
hidden actor does not emote. Silence, not an anonymous line."): the
stat-gain emote (`emitMobStatGains`), the prone-recovery emote
(`tickMobProneRecovery`), the focus shift (`sendMobShiftsFocus`) and the
drain-area landing line (`resolveMobDrainArea`) name the mob through
`mobSeenName` and skip `mobActUnseenBy(room, mob)`
(`NewRound_DoCombat_helpers.go`, a wrapper on `conditionLineUnseenBy`), so a
see-hidden reader reads the name and the rest read nothing (#458; they read
"Something ..." since #382). The fold-round weave is no longer one of these
sites: it goes through `actions.NarrateSpellPhase`, which names the mob
through `actions.MobSeenName` and skips `actions.UnseenBy(room, caster)`
under the same rule. A spell
disruption is the exception: a break, fizzle or falter is heard (owner
ruling R4, #242), so `sendMobConcentrationBroke`, `sendMobSpellFailed` and
the drain that finds no one to drain still read "Something's ..." to the
room through `mobSubjectName` and `sendVisualElseAudible`.

### corpse_line.go

`announceCorpse(room, identity, excludeUserIds...)` sends "<identity>'s
remains lie where they fell." to full-sight readers and "Some remains lie
where they fell." to shapes readers (nothing at no sight), judged per player
by `messaging.ReaderSight`. "Remains", not "body", so the line fits
wreckage, elementals, orbs and slimes. The noun is `rooms.RemainsWord`,
which `Room.FindCorpseIndex` takes as "corpse", so `look remains` reaches
the corpse the line announced. An empty identity sends the anonymous
line to full sight too; `dropMobLootAndSetCorpse` passes one for a mob with
an authored `corpse_name`. Called only where a corpse is created
(`dropMobLootAndSetCorpse` inside `CorpsesEnabled`, `wirePlayerCorpse`), after
the "has died." line; the dead player is excluded.

### Logout_AwarenessCleanup.go

Registers an `OnPlayerDespawn` listener that calls `character.Awareness.ForceVisible()`
to ensure the awareness machine is reset on logout. Prevents stale awareness
state or leaks if a character is reused or respawned.

Before it forces the quitter visible, `onPlayerDespawnForAwareness` stores
under the user temp-data key `despawnUnseenByKey` the players in the room
who could not make them out (`playersNotPerceiving`, by
`Character.Perceives`). `HandleLeave` runs after it (`events.Last`) and its
`removeAndAnnounceDespawn` takes `Room.VisualSnapshot()` before
`RemovePlayer`, then sends the `player-despawn` line with
`SendTextVisualToSnapshot`, excluding those players (#456): the quitter is
seen going by their own light, and a hidden quitter is not named to a room
that never saw them.

The same rule holds for every other departure line in this package: take
`VisualSnapshot()` of the room being left before the mover goes, then send
with `SendTextVisualToSnapshot`. `resolveFoldRecall` ("folds through the
Veil and vanishes!", visual only: no sound exists for a fold),
`follow.carryCompanions` ("X follows Y.") and `PushCompanionsToRoom` ("X is
swept out of the room!", whose name is now identity-tagged and hidden at
shapes) all do. Arrival lines stay judged after the move.

F2a: `clearAggroIfTargetAbsent` moved to `actions.ClearAggroIfTargetAbsent`;
`PushCompanionsToRoom` moves each companion with `actions.RelocateMobTo`. That
adds an aggro clear the sweep did not make before: foes left in the old room
stop targeting the swept companion (`ClearRoomAggroOnDeparture`, which may
turn a player onto another foe and send the retarget notice), and the
companion stops targeting a foe it left behind. The sweep sends its "swept
out of the room" line before the move, judged by a snapshot taken then, so
that line still comes before any retarget notice. And
`handlePlayerFlee` no longer has a loop that carried charmed mobs along (the
engine steps the fleer's companions that remain in the old room; a charmed
helper that is not a companion stays). The fork guard lists
`PushCompanionsToRoom` (F2c) as the one loop left outside `internal/follow`
(F2b moved the companions' follow into the engine).

A companion following its owner (`follow.carryCompanions`) moves of its own
will, as a player follower's re-issued `go` does, so it calls
`actions.InterruptWorkOnMove` in the old room to stop a craft or salvage
(#512). It keeps a cast (owner ruling B, 2026-10-13: movement never
interrupts casting); a harmful fold at a foe left behind loses its fight and
is fizzled by IdleMobs' stranded-fold sweep, and a help fold steps on
(`companion_follow_test.go` pins both). `PushCompanionsToRoom` is a forced
sweep and does not interrupt work, matching a player moved by
`rooms.MoveToRoom`, which keeps their work (forced moves are #528). It keeps
a cast too (ruling B, applied to the sweep 2026-10-13): a harmful fold at
the foe left behind loses its fight and is fizzled by the stranded-fold
sweep, and a help fold at the owner, who stays in the fight room, steps on
and fizzles at landing in `resolveMobSpell` because its target is not in
the holding room. No move in this file ends a cast any more.

## Attributed death routing (U5c)

`CharacterDied_RouteDeath.go` is the **single place a harm-driven death is
resolved**. `ApplyHarm` queues an `events.CharacterDied` at the harm site;
`RouteAttributedDeath` (registered in `hooks.go`) resolves it, outside the
damaging call stack so no mob instance despawns mid-loop.

It owns the prechecks `Die`'s doc used to delegate to callers:

- **`ReviveOnDeath`** — heal above zero, cancel the condition, no death, clear
  `DeathQueued`. Before U5c only the two suicide commands checked this, so the
  condition was inert on every combat and DoT death.
- **Already resolved** — clear `DeathQueued` and return, so a character is never
  left permanently unkillable.

Note this file is a **listener**, not a Life-machine observer. The `Death_*.go`
family wires through `characters.OnCharacterCreated` +
`c.Life.Inner().AfterTransition(...)`; this one is an ordinary event listener and
follows the `<Event>_<Action>.go` naming used by `Condition_ApplyConditions.go`.

### The five backstops, and the rule they all follow

Five inline death checks remain — `handleAffected` (players and mobs, the only
check covering players hit in combat), the mob sweep at the top of
`NewRound_DoCombat`, `NewRound_MobRoundTick`, `NewRound_AutoHeal`, and
`Condition_ApplyConditions`. All are **backstops** for paths that never call `ApplyHarm`,
and all gate on `shouldSweepReap`.

**They skip on `DeathQueued`, never on health.** A character reaped by a backstop
is dying but not queued. Skipping on health would skip the entire population
they exist for. Reaping a queued victim instead would, for a mob, lose the
killer; for a **player** it would run the whole death cascade twice, because
`Die` cascades back to `Alive` and its own guard cannot catch the second call.

Each logs when it fires. That log going quiet is the evidence every harm path
now routes through `ApplyHarm`; if it is noisy, it names the path that does not.

`NewRound_AutoHeal`'s early `continue` matters as much as its death call: a dying
player must skip regen either way, or they heal back above zero before the queued
death resolves and the kill is silently cancelled.

## Life Machine Cascade + Death/Respawn Observers (chunk 2)

Fourteen files in the hooks package wire the Life machine into the
engine without creating import cycles. Each file registers its
observer via `characters.OnCharacterCreated(wireXxx)` at `init()`
time. Player-only observers gate on `c.GetUserId() != 0`; mob-only
observers gate on `c.MobInstanceId != 0`.

### Life_Cascades.go

Cross-machine cleanup that fires on two Life transitions:

**Alive → Dead:**
- Forces Combat Phase to `Idle` (`ForceIdle`)
- Forces Awareness to `Visible` (`ForceVisible`)
- Transitions Activity machine to `Free` (via separate `activity_life_dead`
  observer in `Activity_Cascades.go` — see Activity Machine section below)
- (The legacy `CombatPosition` reset and `GrappleControllerId` clear
  that previously lived here were deleted in chunk 4b R4. The
  `position_life_dead` observer in `Position_Cascades.go` owns the
  Position FSM death cascade.)
- Cancels EVERY active condition, permanent ones included:
  `CancelConditionsWithFlag(conditions.All)` reaches `Conditions.ExpireConditionsWithFlag(All)`, which
  skips only records already `Expired()` and never consults `Permanent`. (The
  separate `c.Conditions = nil` clear that sat beside it was deleted with the
  combat condition enum on 2026-09-12; the former conditions are ordinary
  records and the condition cancel covers them.)
- Bumps `Character.LifeEpoch`, beside the condition cancel. That cancel only
  reaches HELD conditions. A condition still queued on `events.Condition` is stamped with the
  epoch it was aimed at, and `ApplyConditions` refuses one whose epoch no longer
  matches (or whose holder is not alive), with no add and no notice. The epoch
  is the test rather than `IsAlive` or `DeathQueued` because of flush order:
  the killing swing queues its `CharacterDied` before its on-hit condition, and
  `RouteAttributedDeath` cascades a player back to Alive with `DeathQueued`
  cleared before the condition flushes. A ReviveOnDeath save ends no life, so the
  blow's condition still lands on the revived character. Pinned by
  `condition_after_death_test.go` (playtest 7d0dad99c4709fc0: a Rending Bleed from
  the killing blow killed the respawned player a second time).

**Dead → Respawning:**
- First removes, silently, every record still expired-but-held, which is
  every record the death strip expired plus any that expired earlier that
  turn and was not pruned yet. The strip only expires records; left for the next `NewTurn_PruneConditions` pass, each one's
  end line reached the respawned player and their new room ("Your wounds stop
  bleeding." in the Mending Hut, playtest 7d0dad99c4709fc0). It waits for
  this transition rather than pruning beside the strip because
  `deathCauseFor` in the death announcement reads the held Bleeding and
  Poisoned records by id, and an Alive → Dead observer registered after this
  cascade would otherwise find them gone. It queues `ConditionsTriggered` so the
  client's conditions panel refreshes. A record that ran out or was
  cancelled and pruned before the death still narrates; anything still
  expired-but-held at respawn is removed silently. Pinned by
  `death_strip_end_lines_test.go`.
- Refills all resource pools to `GamePlay.Death.RespawnPoolFraction` of max
  (ships at 0.05). Pinned by `TestDie_RespawnPoolsFollowRespawnPoolFraction`.
- Applies `NoAggroTarget` grace condition (#81)
- Clears live `PlayerDamage` map (snapshot already in `DeadData`)
- Queues `CharacterVitalsChanged` event

### Death observers

| File | Purpose |
|------|---------|
| `Death_PlayerCleanup.go` | Stat decay + skill rust penalties, KD tracking (death count), party death notifications |
| `Death_PlayerAnnouncement.go` | Room broadcast, global broadcast, `events.PlayerDeath` queue, worldevents PvE emit, weakened/darkness text, instance ejection |
| `Death_PlayerCorpse.go` | Player corpse creation in the death room |
| `Death_InboundAggroCleanup.go` | Clears mobs and companions that were targeting the dying actor; fires for both player and mob deaths |
| `Death_MobLoot.go` | Carried and equipped item drop, gold drop, dark-room sound cue, mob corpse creation. Worn items roll against `mob.EquippedDropChance()`: absent `itemdropchance` drops all, an authored 0 drops none (#585), companions included (lent gear is lost by design); carried items always roll at 100; `never_drops` skips both |
| `Death_AlivenessSubstrate.go` | Fires `events.MobDeath`; downstream subscribers handle faction rep, opinion update, crime recording, knowledge propagation, bounty resolution |
| `Death_MobInstanceCleanup.go` | `creditMobKill`, then `DeleteMobInstance`, `DestroyInstance`, `CleanupMobSpawns`, `RemoveMob` |
| `Death_MobBroadcast.go` | Room "X has died" broadcast, Guide tempdata, worldevents `MobKilledByPlayer` |
| `Death_MobBehaviorTree.go` | Fires `mob_die` btree event with primary killer's `UserId` |
| `Death_MobKillCredit.go` | `creditMobKill`: releases killers still targeting the mob, `KD.AddMobKill` for `killCreditUserIds` (every damager, plus each party member of theirs in the mob's room, each once; owner ruling 2026-10-17, which `MobDeathQuestNotify` shares for quest `mob_death`; bounty, faction rep, loot and progression do not read it). Not an observer of its own: `scheduleMobDespawnFromLife` calls it before the instance is destroyed, because an observer registered after `Death_MobInstanceCleanup.go` found the instance gone and credited nobody (#468) |
| `Death_MobCharmCleanup.go` | `TrackRecentDeath`, `RemoveCharm`, reverse-track player `TrackCharmed` |
| `MobDeath_TrackingCleanup.go` | Clears `tracking-mob` / `tracking-display-count` + condition 86, and drops any shadow on the dying mob through `actions.ClearShadow` (found with `actions.ShadowTargetOf`; no cooldown, no line), on every player and mob (chunk 2.8; parity slice 6) |

### Respawn observers

| File | Purpose |
|------|---------|
| `Respawn_PlayerTeleport.go` | `rooms.MoveToRoom` to `respawnRoom(c)`: the player's own tutorial copy's Proving for the tutorial home while they are in that copy (O23, `rooms.CopyOfIn`), else `c.ResolveRespawnRoom()`; belt-and-suspenders `EndAggro` |
| `Respawn_PlayerAutoLook.go` | Fires `u.Command("look")` for room-render UX after respawn teleport |
| `PlayerDespawn_TrackingCleanup.go` | Clears `tracking-user` / `tracking-display-count` + condition 86, and drops any shadow on the departing user through `actions.ClearShadow` (no cooldown, no line), on every other player and every mob (chunk 2.8; parity slice 6) |

### Wiring pattern

All fourteen files follow the same registration pattern:

```go
func init() {
    characters.OnCharacterCreated(wireXxx)
}

func wireXxx(c *characters.Character) {
    c.Life.Inner().AfterTransition(func(from, to life.State,
        r state.TransitionReason) {
        if from != life.Alive || to != life.Dead {
            return
        }
        // ... observer logic, gated by c.GetUserId() != 0
        // or c.MobInstanceId != 0 as appropriate
    })
}
```

The `AfterTransition` callbacks on the `state.Machine[State]` inner
framework call all registered observers synchronously before
returning control to the caller. This means by the time
`c.Life.TransitionToDead(...)` returns, all death-cascade side
effects have already fired.

## Activity Machine Cascade + Observers (chunk 3)

Two files in the hooks package wire the Activity machine into the engine
without creating import cycles (same pattern as chunks 0-2).

### Activity_Cascades.go

Registers one `AfterTransition` observer via
`characters.OnCharacterCreated(wireActivityCrossMachineCascades)`.

**`activity_life_dead` handler — Life `Alive → Dead` → Activity `→ Free`:**

When the Life machine transitions `Alive → Dead`, the handler calls
`c.Activity.TransitionToFree(TriggerDeath)` if any activity is in
flight. This repoints the chunk-2 pre-wire in `Life_Cascades.go` (which
niled `CastingState` and `CraftingState` directly) onto a proper
Activity-side observer. All three active states (Casting, Crafting,
Salvaging) transition to Free; there is no casting exemption for the
death cascade.

**Combat-entry cancellation — implemented via veto, not cascade:**

Crafting and Salvaging block the character from entering combat
(`Idle → Engaging`). This is implemented in `CombatPhase_Vetoes.go` —
`RegisterActivityCheck` returns `!c.IsCrafting() && !c.IsSalvaging()`,
so the veto fires only when one of those two activities is active.
Casting is exempt (cast IS a combat action — the character continues
casting through combat entry, with damage handled separately via the
concentration-break path). A separate `AfterTransition` cascade for
combat-entry was evaluated and removed as unreachable (the veto fires
before the transition succeeds for craft/salvage; nothing to cascade
for casting).

### Activity_CraftEnded.go

`characters.OnCharacterCreated(wireCraftEndedNarration)` registers an
`Activity.OnCraftEnded` handler. When a craft ends without finishing (cancel,
movement or damage interrupt) it calls `actions.NarrateCraftPhase` with
`crafting.PhaseCancel`, so the room sees the work set aside. Completion
(`TriggerCraftComplete`) and `TriggerDeath` are skipped: the round tick
narrates its own outcome, and death has its own narration. On
`TriggerDamageInterrupt` it sends nothing itself: it queues a pending
interruption (see `work_interrupt_narration.go`), and the flush then tells a
living player crafter "The pain interrupts your crafting." and sends the
room's stop line (#514; the old hand-placed `cancelCraftOrSalvageOnDamage`
helper is gone, the interrupt lives in `Character.ApplyHarm`). Every other
exit narrates at once. The line goes to the crafter's room at the moment the
craft ends (`c.RoomId`), which is why `actions.InterruptWorkOnMove` runs
before every move's room change: a mob that walks away is heard stopping in
the room it left (#512). A mob crafter gets no line of its own;
`NarrateCraftPhase` sends only to players in the room. The crafter's own
lines here and in the round tick (progress, recipe success and failure, the
pain interrupt, and the salvage siblings) ride `messaging.CategoryCraft`,
which the pipeline wraps at the reader's width; recipe prose often runs past
80 columns (#515).

### Activity_SalvageEnded.go

`characters.OnCharacterCreated(wireSalvageEndedNarration)` registers an
`Activity.OnSalvageEnded` handler. On `TriggerDamageInterrupt` only, for a
living player salvager, it queues a pending interruption; the flush sends
"The pain interrupts your salvaging." Nothing for any other trigger (movement
tells a player salvager in `usercommands/go.go`; a mob salvager stopped by
its own move, through `actions.InterruptWorkOnMove`, is told nothing) and
nothing to the room, since salvage has no room lines.

### work_progress.go

The per-round line a crafter or salvager reads while the work runs
(`UserRoundTick`, on `messaging.CategoryCraft`). `workProgressPhrase(done,
total)` turns the round count into words with no numbers (#513).
`craftProgressLine(ch, cd)` names the recipe ("You keep working on the
Healing Salve"), with no second article when the name already starts with
one (`startsWithArticle`: "You keep working on The Blackrazor"). An
enchanting, whose `CraftingData.TargetSlot` is set, names the item in that
slot instead ("You keep enchanting <item>"), matching its start line; an
item gone from the slot drops the name. `salvageProgressLine(ch, sd)` names
the item being salvaged, with no extra "the" before a name that starts with
an article ("You keep salvaging A Beeswax Votive Candle"), or "the corpse".

### work_interrupt_narration.go

Deferred narration for work ended by damage (owner ruling 2026-10-13, option
A). Damage lands before the hit line that reports it is sent, so the craft or
salvage ends at once in `Character.ApplyHarm` but its lines wait. The two
ended hooks call `queueWorkInterrupt` with a `pendingWorkInterrupt` (user id
or mob instance id, room id, recipe id or `salvage`, phase) into a
mutex-guarded package slice; the dying skip is decided there, at record time.
`FlushWorkInterruptNarration`, registered in `hooks.go` as a `NewRound`
listener with `events.Last`, calls `flushWorkInterrupts`, which drains the
queue (`takeWorkInterrupts`) and sends the same lines the hooks used to: the
player's own line, then `actions.NarrateCraftPhase` resolved against the
recorded room. Dropped: an unresolvable crafter, a crafter who has started
dying since, and a crafter whose Activity is no longer Free (out-of-round
damage waited for the flush and they began new work). An unresolvable room
drops only the room line. A Last listener runs after every non-Last listener
regardless of registration time, so the flush follows `UserRoundTick`,
`MobRoundTick`, `DoCombat` (with spell resolution) and every module listener
(`init()` or load time); `TestNewRound_FlushRunsAfterEveryOtherListener`
drives the real `RegisterListeners` chain to pin it. Messages
are FIFO `events.Message` events at one priority, so the lines read after the
round's hit lines. A `NewRound` listener that returned `Cancel` would skip
the flush; none does. Damage outside round processing waits for the next
round. Tests call `flushWorkInterrupts` directly and clear the queue with
`takeWorkInterrupts`.

### Call-site wirings (not AfterTransition)

Movement and damage interrupts do not fit the machine-to-machine
`AfterTransition` pattern; they are wired directly at their call sites:

| Interrupt | Location | Trigger fired |
|-----------|----------|---------------|
| Movement (Crafting/Salvaging) | `actions.InterruptWorkOnMove`, called by `usercommands/go.go` and every mob own move (#512) | `TriggerMovementInterrupt` |
| Damage taken (Crafting/Salvaging) | `Character.ApplyHarm` (`interruptWork`, #514) | `TriggerDamageInterrupt` |
| Damage taken (Casting) | `clearCastingActivity` in `combat_shared_helpers.go` | `TriggerConcentrationBreak` on roll failure |

Completion triggers are fired by per-tick consumers after a successful
`Advance*` call:

| Completion | Location | Trigger fired |
|------------|----------|---------------|
| Cast completes | `processFoldRound` in `NewRound_UserRoundTick.go` | `TriggerCastComplete` |
| Craft completes (player) | inline craft-tick block in `NewRound_UserRoundTick.go` | `TriggerCraftComplete` |
| Craft completes (mob) | inline craft-tick block in `NewRound_MobRoundTick.go` | `TriggerCraftComplete` |
| Salvage completes (player) | inline salvage-tick block in `NewRound_UserRoundTick.go` | `TriggerSalvageComplete` |
| Salvage completes (mob) | inline salvage-tick block in `NewRound_MobRoundTick.go` | `TriggerSalvageComplete` |

## Position Cascade + Observers (chunks 4a + 4b)

Four files in the hooks package wire the Position machine into the
engine (same import-cycle-free pattern as chunks 0-3). One file
scaffolded the cascade in 4a; three more landed in 4b with the
control-axis cutover.

### Position_Cascades.go (chunk 4a)

Registers one `AfterTransition` observer on the Life machine via
`characters.OnCharacterCreated(wirePositionCrossMachineCascades)`.

**`position_life_dead` handler — Life `Alive → Dead` → Position → Standing:**

When the Life machine transitions `Alive → Dead`, the handler calls
`c.Position.TransitionToStanding(TriggerDeath)` if the Position machine
is non-nil and not already `Standing`. This ensures that a character
who dies while grappled or knocked down returns to the `Standing` default.

This observer is now the sole Position reset on death. Chunk 4b R4
deleted the chunk-2 `Life_Cascades.go` pre-wire that previously reset
`c.CombatPosition = PositionStanding` and `c.GrappleControllerId = 0`
directly. Those legacy fields no longer exist (T21 sunset).

**Integration tests** in `Position_Cascades_test.go` cover four scenarios:
- PO-037: Standing at death → remains Standing (no-op observer path)
- PO-038: Mount at death → cascades to Standing
- PO-039: Guard at death → cascades to Standing
- PO-040: BackGround at death → cascades to Standing

### Position_SitRise.go (#637)

Keeps `position.Sitting` out of combat, wired through
`characters.OnCharacterCreated(wireSitRise)`, players and mobs alike:

- `sit_rise_on_combat` on the CombatPhase machine: Idle to Engaging calls
  `Character.RiseForCombat()`, so a sitter who starts or joins a fight stands.
  Being attacked first is covered by `RevealForCombat`, which calls the same
  method.
- `sit_rise_narration` on the Position machine: Sitting to Standing under
  `position.TriggerCombatRise` resolves the character to an `actions.Actor`
  in its current room and calls `actions.NarrateCombatRise`. The stand
  command and walking off use `TriggerStandCommand` and narrate themselves.

Tests: `sit_rise_test.go`.

### Position_GrappleTick.go (chunk 4b / 4b-fixup-2)

Per-round grapple observer registered via `events.RegisterListener`
(`processGrappleTick`) in the file's `init()`. Fires once per round.
Iterates all active players and mobs; for each grappling character,
resolves the partner and processes the pair exactly once per round
(deduplication via a `seen map[state.ActorRef]bool`).

**Chunk 4b-fixup-2 T8** replaced the old `IsController()`-filtered
single-side iteration with pair-aware deduplication. This fixed the
symmetric-position regression (Clinch / HalfGuard / Turtle) where
both sides returned `IsController() == false` and the drift roll
never fired.

For each pair, `processGrapplePairFromIteration` calls
`determineDriftAttacker` to pick the controller arg, then delegates
to `processGrapplePair`:

**`determineDriftAttacker`** picks the drift-roll attacker-arg. Priority:
1. Whoever has the more controller-leaning `Control` state
   (`control.Controlling` < `Neutral` < `Controlled`).
2. Tiebreaker: whoever has `GrappleData.IsAggressor == true`.
3. Final fallback: iteration-order (lhs).

### Score formula (2026-05-19 rework)

Each side's per-round score is computed by
`grappleScore(c, isAggressor, cfg, includeSkill)`:

```
score = (0.7·Str + 0.3·Dex + skill_coef·UnarmedCombat)
        × stamina_multiplier × encumbrance_multiplier
```

`processGrapplePairWithContest` then multiplies each side's score by that
side's own `messaging.SightMult` in the pair's room (lighting plan 5b), after
`grappleScore` and before the contest runner, so the injected runner in tests
sees the post-ramp scores.

where `skill_coef = 2.2` for the aggressor (the side that initiated
the grapple via `grapple` command or btree `grapple` primitive) and
`2.0` for the defender. Symmetric in shape — no role-based unilateral
stat bonus. Position bias is already captured by `ControlLevel` state
initialization (chunk 4b-fixup-2); the formula doesn't double-encode it.

The aggressor flag (`GrappleData.IsAggressor`) is set once by
`ApplyGrappleResult.markAggressor` at grapple entry and persists for
the grapple's lifetime, regardless of any later reversals.

Body-armor `EscapeModifier` is NOT read by the formula. The field
remains on `ItemSpec` for backward compatibility and possible future
re-purposing (sub eligibility, armor resistance, etc.). The legacy
`escapeModifierFromBody` helper was deleted in the 2026-05-19 rework.

The grapple-skill is `UnarmedCombat` per its own definition
(`internal/skills/skills.go:29`: "Fist/body attacks & defense,
grappling"). Earlier versions of this formula read `WeaponCombat`
by mistake; that bug auto-escaped every grapple for any unarmed-
trained player.

`includeSkill` is the maintenance-admission gate. A participant who cannot
fully pay that round keeps the Strength/Dexterity base plus the existing
stamina-depletion and grapple-encumbrance effectiveness multipliers, but loses
only the Unarmed Combat term. The other participant's skill term is independent.

See `docs/superpowers/specs/completed/2026-05-19-grapple-drift-formula-rework-design.md`
for the design rationale and sample z-score table.

For each pair inside `processGrapplePair`:

1. **Per-round maintenance admission** — Each participant independently
   multiplies `GrappleStaminaCostPerRound` by the controller or controlled role
   multiplier, then quotes `costs.ActionGrappleMaintain` against Stamina and
   commits with `characters.CostPartial`. This composes the shared physical
   encumbrance and inverse-Unarmed cost multipliers, preserves fractional carry,
   and floors the pool at zero. Both commits happen before the contest, including
   on the round that resolves an escape. A short player receives one private
   grapple-flow line; the partner, observers, and NPC participants do not.
   Before either quote, `processGrapplePairWithContest` rejects pointer-aliased
   participants. A corrupted self-linked symmetric grapple is force-broken
   through the existing solo consistency path, with no pool, carry, warning, or
   drift-contest mutation.

   This is intentionally not a flat upkeep subtraction: role adjusts the base
   before the shared physical load and inverse-Unarmed calculation, and each
   participant owns a separate quote and fractional carry update.

2. **Opposed control roll** — Score values computed for both sides via
   the formula above, with `grappleStaminaMultiplier` and the encumbrance
   multiplier already baked in and each participant's own admission deciding
   whether Unarmed Combat is included. Produces a signed ZScore representing
   the controller's margin.

   The roll itself is not made here. Since U3 this package makes no
   contest of its own: it calls `combat.RunContest` for the grapple
   drift, the spell sites, and riposte-trip and auto-bash via
   `combat.ExecuteSkillMove`. Charm no longer appears in that list:
   U10c deleted its per-tick re-roll ladder outright and moved the
   cast onto the (spell, social) contest the seam already ran. It imports
   `internal/contest` for the `Entry` type only and must never call that
   package's `Run`, `AgainstDifficulty` or `RunWithFloors`. The private
   floor accessors this package used to keep, `maneuverHitFloor` /
   `maneuverResistFloor` / `spellHitFloor` / `spellResistFloor`, were
   deleted in U3 because they were a second copy of the same config keys
   and were invisible to a grep for the exported accessors. Do not
   reintroduce them; U6 reduced all eight of those knobs to a single
   `Balance.ContestFloor`, read only in
   `internal/combat/run_contest.go`.

   The signed z here is `res.Margin / (res.AttackRoll.StdDev * math.Sqrt2)`.
   U6b Task 14 landed the sqrt(2) correction the U3 no-op deliberately
   deferred: the pre-fix code divided by `StdDev` alone, inflating every
   drift z by about 41%. Floor-forced rounds keep the ±1 sentinel margin,
   which normalises to ~0 and lands in the Hold band by design — the long
   comment at the site in `Position_GrappleTick.go` explains why that is
   kept and must not be "fixed".

3. **Outcome resolution via `position.ResolveOutcome`** — Passes the
   controller, signed ZScore, and defender's posture to the resolver,
   which returns an `Outcome` struct describing the kind
   (Advance / Degrade / Reversal / Escape / Hold) and target position
   if applicable.

4. **Transition application** — Dispatches the outcome:
   - `OutcomeAdvance` / `OutcomeDegrade`: calls `applyAdvanceOrEscape`
     to transition to the target position.
   - `OutcomeReversal`: calls `applyReversal` to swap controller and
     controlled roles and transition to the reversed position.
   - `OutcomeEscape`: calls `applyAdvanceOrEscape(newTarget=Standing)`
     to break the grapple.
   - `OutcomeHold`: no transition; advances the round in-place.
   - Resets per-grapple cooldown maps on escape (when breaking to
     Standing).

5. **ControlLevel shift (`applyControlShift`)** — After the position
   outcome is applied, `applyControlShift(controller, controlled, z)`
   updates both sides' `Character.Control` FSM state based on the
   z-score magnitude:
   - `|z| < 0.5`: no shift
   - `0.5 ≤ |z| < 1.5`: 1 stable-state step
   - `|z| ≥ 1.5`: 2 stable-state steps
   Winner shifts toward Controlling; loser shifts toward Controlled.
   Each step fires the boundary-cross callback when crossing
   LosingControl or BecomingControlled.

6. **Outcome messaging** — Calls `emitOutcomeMessages` to dispatch
   outcome-specific template messages (Advance / Degrade / Reversal /
   Escape) and `emitHoldFlavor` + `emitStrikingApexFlavor` on Hold
   rounds.

**Boundary-cross callback (chunk 4b-fixup-2 T13):**

Registered at `init()` via `control.RegisterBoundaryCrossCallback`.
When `applyControlShift` drives a side's ControlLevel through a
boundary (LosingControl or BecomingControlled), the callback fires
`emitGradientMessage(self, transient, from, to)`. This:
- Resolves the gradient key from the transient state + direction
  (`gradientKeyForCrossing`).
- Looks up the `GradientTriad` in `grappleOutcomesLib.Gradients`.
- Dispatches Self / Partner / Observers messages with name
  substitution and per-grapple cooldown (preventing repeated messages
  for the same gradient within one fight).

**Grapple Messaging Library (`LoadGrappleMessaging`, `loadGrappleLib`):**
`main.go` calls the exported `LoadGrappleMessaging` at boot. It reads
`<configured world>/messaging/grapple_outcomes.yaml` through
`grapplemessaging.LoadFromDataFiles`, runs `ValidateCompleteness`, and PANICS on
either failing: grapple is event narration, and the two-tier loader policy in
`internal/narration/context.md` puts event stores in the fail-the-boot tier.
It does not consult `grappleLibOnce`, it spends it, so the check runs at boot
even when a test in this package reached the store first. `loadGrappleLib` is
the lazy `sync.Once` path that remains for exactly that case, and it keeps its
log-and-degrade behaviour because it can run before a logger exists.
Organizes templates into six maps by outcome kind:
`Advancements`, `Degradations`, `Reversals`, `Escapes`, `Holds`, and
`StrikingApex`. Per-grapple cooldown tracking via
`Character.PerGrappleMessageCooldowns` (map of `bool` for per-outcome
deduplication) and `Character.PerGrappleMessageCooldownsLastRound`
(map of `uint64` for sparse hold-flavor every ~4 rounds).

**Outcome-driven messaging (`emitOutcomeMessages`):**
Selects template triad (Controller / Controlled / Observers variants)
by outcome kind and position name. Each speaker variant picks from a
pool via `grapplemessaging.PickTemplate` with per-grapple cooldown
to ensure variety. On Hold, defers to `emitHoldFlavor` and
`emitStrikingApexFlavor` for special handling.

**Hold-round flavor (`emitHoldFlavor`):**
Fires sparse flavor text every ~4 rounds (configurable via
`holdEmitEveryRounds`). Uses a "hold_last_round" key in the
last-round map to track emission timing per position state.

**Mount-strike flavor (`emitStrikingApexFlavor`):**
Fires only on Hold rounds at Mount position. Adds a single-speaker
message visible to the controller; observers see the combat damage
text from the combat system.

### Position_Messaging.go (chunk 4b)

Per-round support observer subscribed to the NewRound walker via
`processGrappleTick`. After grapple control drift and transitions are
resolved, fires supplementary messaging:

- **`fireStaminaWarningIfLow`** — One-shot "you're getting gassed" beat
  when stamina drops below `GrappleStaminaLowThreshold` (config,
  default 0.25). `IsLowGrappleStamina()` is the predicate. Reuses the
  per-grapple cooldown map for deduplication.

- **Submission messaging callbacks** — `fireSubmissionOpeningMessage` and
  `fireSubmissionResolutionMessage` are registered as hooks with the
  combat package to fire outcome-specific templates when submissions are
  attempted or resolved. Templates loaded from
  `<configured world>/messaging/position_control.yaml`, which M4b-1 moved under
  the world tree from `_datafiles/messages/`. `main.go` calls the exported
  `LoadPositionMessages` at boot, which reads and parses the file and PANICS on
  either failing (event tier); `loadPositionMessages` is the lazy `sync.Once`
  path kept for tests, and the boot loader spends that Once rather than
  consulting it. Opening messages vary by submission type (armlock,
  choke, etc.); resolution messages vary by outcome (Mercy / Subdue /
  Cripple / Lethal).

- **Role keys**: every audience in `position_control.yaml` is keyed `actor`,
  `actee` or `observer` as of messaging M4b-1, which collapsed the store's
  three authored key vocabularies: `attacker`/`target`/`room` on
  `submissionMsgTriple`, `self`/`room` on `positionMessageTemplates`'s
  `StaminaWarning`, and `controller`/`controlled` on the gradient and
  transition side keys. The Go field names keep the old spellings; only the
  yaml tags moved. Two things to know before editing the file: the mirror of
  `submissionMsgTriple` in `internal/guards/shipped_narration_data_guard_test.go`
  decodes with `KnownFields(true)` and must be renamed in lockstep, and the
  gradient state named `controlled` is authored data rather than a role, so it
  kept its spelling while the side key beside it did not.

- **Tokens** — `position_control.yaml` is on the canonical vocabulary as of
  messaging M4a: `{actor}` and `{actee}` for the two grapplers, plus the
  store's own `{position}`, `{old_position}` and `{new_position}`. Rendering
  goes through `narration.Substitute`; the local `substitute` this file used
  to carry is gone, and `token_engine_guard_test.go` (internal/guards) fails the
  build if a replacement grows back. `substitutionsForCharacter` puts the
  controller in the
  actor slot; `staminaWarningSubstitutions` overrides that with the character
  the warning fires for, because the stamina room line is about the reader
  rather than about the controller. The store's golden is
  `internal/narration/testdata/stores/position_control.golden`.

**Names in the dark (M4d PR 3).** `sendCharacterMsg` (self + room dispatch
for `fireStaminaWarningIfLow`) and `sendSubmissionTriple` (attempter +
recipient + room dispatch for the submission opening/resolution messages)
both now go through `messaging.SendTrio` instead of `UserRecord.SendText` +
`Room.SendTextVisual`. Before this, the stamina warning's room line named
the warned character with a bare `Character.Name` — no ansi identity tag —
so a shapes-only room observer read the real name straight through; only a
tag-wrapped name is caught by `messaging.Anonymize`. `sendCharacterMsg`
keeps `c` (the character the warning is ABOUT, per
`staminaWarningSubstitutions`'s asymmetric mapping above, not necessarily the
controller) as `ActorName`, unchanged.

`sendSubmissionTriple` was a deeper leak: `position_control.yaml`'s
submission templates name the OTHER grappler inside the actor and actee
lines too, not only the observer line (e.g. `submission.opening.armbar`'s
actor line reads "You isolate {actee}'s arm..."). Those personal lines rode
`UserRecord.SendText` — the audio channel, which has no sight gate and no
anonymize stage at all — so a grappler in the dark read the other
grappler's real name in every submission line, not just the room echo. Both
personal lines now go through `SendTrio`'s `Actor`/`Actee` roles, which each
hide the OTHER party's name from that line's own reader by that reader's own
sight; the room line hides both names from each observer the same way the
gradient room broadcasts already did. `attempter` is `Actor`, `recipient` is
`Actee`, matching the `{actor}`/`{actee}` substitution both submission
callers already build.

Cooldowns reset when the grapple ends (any `TransitionToStanding` via
escape, break, or death).

### Position_SubmissionTick.go (chunk 4d)

Per-round submission-attempt observer registered via
`events.RegisterListener(events.NewRound{}, processSubmissionTick)`
in its own `init()`. Runs AFTER `Position_GrappleTick.go` because the
two files sort alphabetically — `SubmissionTick` > `GrappleTick` — so
registration order within the package guarantees the drift snapshot is
fresh when this observer reads it.

**Per-round flow for each active character:**

1. Skip non-controllers (pair is processed once from the controller side).
2. Resolve the grapple partner via `resolvePartner(c)`.
3. Call `EvaluateSubAttempt(controller, controlled)`, which reads
   `c.LastDriftRoll` (the `DriftRollSnapshot` written by
   `Position_GrappleTick` this same round):
   - Top window: `MarginAttacker > SubmissionAttemptAlpha` AND
     `IsTopSubEligible(posState, controlLevel)`.
   - Bottom window: `(-MarginAttacker) > SubmissionAttemptAlpha` OR
     `DefenderZScore >= SubmissionAttemptCritZ`, AND
     `IsBottomSubEligible`.
   - Returns the eligible `Role` (RoleTop / RoleBottom) and a bool.
4. If eligible, pick a sub type via `pickSubmissionRoundRobin` (advances
   `c.LastSubmissionAttempted` index, cycling through the position's
   pool).
5. Call `combat.RollSubmissionAttempt(attempter, recipient, subType,
   combat.SightRoom(rooms.LoadRoom(attempter.RoomId)))` (the room feeds both
   sides' sight ramp, lighting plan 5b).
6. Call `combat.ResolveSubmissionOutcome(attempter, recipient, result, role)`,
   then hand the `combat.SubmissionOutcomeEffects` it returns to
   `narrateSubmissionEffects` (in `Position_Messaging.go`): the hook narrates
   Stunned (condition 84) and Broken Limb (condition 83) to a player victim right after
   the outcome, because the combat package sends no player text and both conditions
   are applied synchronously and flagged `silent-start`.

The `LastDriftRoll.Round` field is compared against the current round
counter to reject stale snapshots (e.g., character just logged in).

**Cross-references:**
- `Character.LastDriftRoll` — see `internal/characters/context.md`
  "Chunk-4d submission fields".
- Roll formula and tier table — see `internal/combat/context.md`
  "Submission System".
- Position eligibility predicates — see `internal/state/position/context.md`
  "Submissions".

**Death_PlayerAnnouncement gate (T8):** When a death is triggered via
`life.TriggerSubmission`, `Death_PlayerAnnouncement.go` skips the
standard "you have been slain" global broadcast and instead emits a
submission-specific room message. The gate reads `d.NoDeprogression`
from `DeadData` to distinguish subdue/cripple (quiet, local) from
lethal (global announce). Source: `internal/hooks/Death_PlayerAnnouncement.go`.

### Chunk 4e sub-interrupt hook

**Position_SubmissionTick.go** reads `Character.SubInterruptDamageThisRound`
(accumulated by combat's `chunk4eAccumulateSubInterruptDamage` hook) before
resolving sub outcomes. If > 0, forces the tier to `SubTierBad` regardless
of the roll result. Both submitter and partner accumulators are reset to 0
at the end of each per-pair tick via defer.

### A mob's held windup: `min_cast_rounds` (#480)

`processFoldRound` keeps a MOB's cast open (`StillCasting`) until
`CastingData.RoundsStepped` reaches the spell's `MinCastRounds`, even when
the folds are already full. The rule is keyed on `char.GetUserId() == 0`,
so a player's cast never meets it. A held step adds no folds, and
`calcFoldConvictionCost` charges 0 for a step with no fold gain. On a held
round `handleMobFoldCasting` calls `actions.NarrateSpellPhase`, which sends
the spell's `wait_observer` line (caster named by `MobSeenName`, sight only)
in place of the generic weave; a spell without that line keeps the generic
pool line. Disruptors need no change: the mob is
casting for the whole windup, so `InterruptTargetCast` lands in any round.
`mob_min_cast_rounds_test.go` pins all of it.

A windup takes no fold step in the round its cast began
(`CastingData.StartedRound`, set by `mobcommands.Cast`): a btree `cast` is
a delayed action that `MobRoundTick` drains at the start of a round, before
`DoCombat` steps folds, so stepping it then put the cast line and the first
warning in one round and left one round to interrupt. Cast line in round N,
warning in N+1, blast in N+2.

A mob's AREA harm cast skips the fold step's target-gone check
(`castTargetGone`): its cast-time list is the whole room and goes stale
during a windup, so one killed add or one downed or departed player used to
fizzle the cast with no disruptor. `resolveMobSpell` re-reads the room at
landing and skips downed players for harm, fizzling only when no one is
left. Single-target casts and players' casts keep the check.

### Chunk 4f (U10: opposed contest, not chance-based)

**`processFoldRound`** in `combat_shared_helpers.go` replaced the earlier
deterministic 100% break gates (Prone/Supine/Grapple from chunks 4a-4e), then
U10 replaced the chunk-4f chance-based curve with an opposed contest:

1. Reads `position.PositionDisruptionDmgEquiv(posState, ctrlState)` from
   `internal/state/position/disruption.go`. Returns 0 for `Standing`
   (check skipped entirely).
2. Multiplies the damage%-equivalent by 10 and runs
   `combat.RunConcentrationContest(hold, dmgPctEquiv*10)`
   (`internal/combat/run_concentration_contest.go`): the caster's hold,
   `concentrationScore(char)` (`Wil + spellcasting×SkillWeight`) times the
   caster's `messaging.SightMult` in their room (lighting plan 5b; applied at
   both concentration call sites, not inside `concentrationScore`), against
   that difficulty, floored only by
   `Balance.ConcentrationFloor` (0.02).
3. On a WON contest, one success-only `ApplyProgression` spellcasting event
   fires and fold accumulation continues normally.
4. On a lost contest, calls `clearCastingActivity(TriggerConcentrationBreak)`
   and returns `ProneBroke` (prone or supine), `GrappleBroke` (any grapple
   state), `SitBroke` (sitting, plan 3e ruling E9) or, for a position none of
   those name, the neutral `PositionBroke` (caller routes messages; each has
   its own player line, and `FoldRoundResult.positionBroke` reports any of
   the four for the `CastInterrupted` re-arm).

**Layered disruption:** The damage-path `checkConcentrationBreak` and the
throttle-path (`ExecuteThrottle`, `internal/actions/combat_throttle.go`) can
each independently break the same cast in the same round — all three routes
share the one `RunConcentrationContest` entry point. The Activity machine
does not have a concept of "already broke this round" — two breaks in one
round simply fire `TransitionToFree` twice; the second call is a no-op from
the `Free` state.

**Target gone, mob caster (#242):** `fizzleMobFold(mob, room, cs)`
(`NewRound_DoCombat_helpers.go`) is the one ending for a mob fold whose target
is gone: it clears the cast, records the concentration failure and calls
`sendMobSpellFailed(mob, room, "fizzles")` (seen, or heard as
`messaging.SoundSpellSputtersOut`). Three paths reach it: the fold step's
`TargetGone` (a dead or logged-out target), `IdleMobs` releasing a mob whose
target walked out mid-fold (the fold ends before the release; outside combat
no fold step would run again), the `IdleMobs` sweep of any harmful fold a mob
out of combat still holds (a mob target that walked or fled out releases the
caster through `actions.ClearRoomAggroOnDeparture`), and `resolveMobSpell`
completing with no target left in the room. `resolveMobSpell` reports that
last case as `fizzled`, and `handleMobFoldCasting` then pays no progression
award and rolls no spell discovery, as for `TargetGone`.

Cross-references:
- `internal/state/position/disruption.go` — per-position dmg%-equivalent table
- `internal/state/position/context.md` — chunk 4f status + Guard inversion note
- `combat.RunConcentrationContest` — the shared contest entry point
  (`internal/combat/run_concentration_contest.go`)

### Reach pipeline integration (chunk 4c)

No new hook files for 4c. The reach penalty is applied inline within
the existing per-swing helpers in `NewRound_DoCombat_helpers.go`:

- **Reach-adjusted damage:** `buildWeaponSetup` calls
  `combat.CalcReachAdjustedItemMult(weapon, attacker)` instead of
  reading `weaponSpec.DamageMultiplier` directly. Long weapons take a
  multiplicative penalty in grapple positions.
- **Bludgeon narration:** `buildAttackMessages` calls
  `combat.ShouldBludgeon(reach, radius)` before `items.GetAttackMessage`.
  When true, bladed weapon subtypes (Slashing, Cleaving, Stabbing,
  Shooting) swap to `Bludgeoning` vocabulary so fiction tracks math.
  Natural-blunt and caster subtypes are exempt.

### Position_ConsistencyCheck.go (chunk 4b)

Periodic invariant checker registered via
`wirePositionConsistencyCheck`. Walks character pairs and calls
`position.ValidateGrapplePair(a, b)` to verify:

- If `a.IsGrappling()` and references `b` via `GrappleData.Partner`,
  then `b.IsGrappling()` and references `a` symmetrically.
- Pair role relationship is consistent (one controller, one controlled,
  or mutual neutral).
- No orphan grapples (character in a grapple state with no Partner
  except Turtle).

Logs WARN on any invariant violation. Cheap to run (small pair
universe in any one room); intended as a safety net during 4b's
parallel-write window.

## Presence Machine Observers (chunk 5)

Four files wire the Presence machine into the engine (same
import-cycle-free `OnCharacterCreated` pattern as chunks 0-4).

### NewRound_PresenceTick.go

Registered as a `NewRound` listener. Fires timeout-driven Presence
transitions for every active player and mob each round.

- **Players:** reads `roundNow - lastInputRound`; fires `Active→Idle`,
  `Idle→AFK`, or `AFK→Disconnected` when the round delta exceeds the
  corresponding config threshold.
- **Mobs:** reads `roundNow - lastTargetFoundRound`; fires
  `Active→Dormant` (gated by essential-mob veto) or
  `Dormant→Despawning` (same veto) when thresholds are exceeded.
- **Spawning mobs:** transitions `Spawning→Active` on the first tick
  after creation.

**Ordering:**
- Runs AFTER `NewRound_DoCombat`: attacks that landed this round
  transition `Dormant→Active` (T7 wake-on-attack) before PresenceTick
  evaluates timeouts, so the now-Active mob is not immediately bounced
  back to Dormant.
- Runs BEFORE `NewRound_AutoHeal`: ensures freshly-woken Active mobs
  are eligible for heal-tick logic in the same round.
- Runs BEFORE `NewRound_IdleMobs`: mobs that PresenceTick transitions to
  `Despawning` get their terminal-tick removal in the same round without
  needing an extra tick.

### Essential-mob vetoes (in `internal/mobs/mobs.go` `Validate()`)

NOT a hook file — registered inline in mob `Validate()` immediately
after `NewMobPresence()`. Three vetoes (Active→Dormant, Active→Despawning,
Dormant→Despawning) all share one policy closure:

- Returns `VetoError` when `!mob.Despawns() || mob.IsEssential() ||
  mob.Character.IsCharmed()`. Shopkeepers, foragers and caravan crew are
  permanently Active. A charmed creature is Active only WHILE charmed --
  since U10c bonds expire, so the veto lapses with the bond and the
  ex-companion becomes eligible again like any other mob.

### RoomChange_ResetTutorialHome.go

`ResetTutorialHomeOnLeave`, a `RoomChange` listener (plan 3c O23). When a
player whose `home` is `characters.TutorialHomeKey` leaves a copy of a
`TutorialRooms` room for a room outside that copy (Dewey's send-off, The
Landing's rescue, the tutorial command), it clears `home` back to the
default, the Mending Hut. A home the player chose with `sethome` is kept.
Registered in `hooks.go` BEFORE `CleanupEphemeralRooms`, which forgets a
freed copy's rooms (`rooms.GetOriginalRoom` then answers 0). Tested by
`TestSmoke_DeathInTheTutorialWakesInTheProving` in the root package, which
also runs `RegisterListeners` to pin the order.

`death_needs_no_command_test.go` (`TestDeath_AtZeroHealthNeedsNoCommand`)
pins that death at zero health, by the combat sweep or a queued
`CharacterDied`, needs no command: the player command `suicide` was removed
(O23).

### RoomChange_PresencePlayerEntry.go

Registered as a `RoomChange` event listener. Fires only on player
entries (`evt.UserId != 0`). When a player enters a room, any mob in
that room whose Presence is `Dormant` is transitioned `Dormant→Active`
with `TriggerPlayerEntry` (also resets `LastDormantEntryRound = 0`).
This is the T11 room-entry wake path; T7 (auto-wake on attack) is wired
inline in `internal/combat/combat.go`'s `AttackPlayerVsMob` /
`AttackMobVsMob`.

### RoomChange_StolenBaubleRecognition.go

Registered as a `RoomChange` event listener (docs/baubles Phase 6c). On
any move into a room it routes to `actions.RecognizeStolenBaubles`: a
player's move (`evt.UserId`) looks only at that player's baubles, a mob's
move (`evt.MobInstanceId`) lets only that mob look. An NPC robbed of a
bauble that is still hot may recognise it on whoever carries it (a
contest; a catch through `thiefCaught`), once per theft. The call goes
through the `recognizeStolenBaubles` variable so tests can see the
routing; `TestStolenBaubleRecognitionIsRegistered` reads `hooks.go` to
guard the registration.

### The follow engine (`internal/follow`)

`RegisterListeners()` in `hooks.go` calls `follow.RegisterListeners()`. That
registers the follow engine's `RoomChange`,
`PlayerDespawn`, `MobDeath`, `MobIdle` and `NewRound` listeners; the package
registers nothing in `init`. See `internal/follow/context.md`.

### Shadowing (moved to the follow engine)

`RoomChange_ShadowFollow.go` is gone (follow plan F3a). Shadowing is kind
shadow on the follow engine: the step, the lost-sight end, the quiet drop at a
secret exit, the stale clear and the arrival check live in
`internal/follow/shadow.go` and `internal/follow/step.go` (see
`internal/follow/context.md`, section Shadow). This package keeps the tests:
`follow_shadow_test.go`, `follow_shadow_secret_test.go` and
`follow_engine_shadow_test.go` (the handoff test).
`internal/guards/shadow_follow_guard_test.go` keeps the engine's `shadow.go`
the only follow site.

### Scheduler observer (in `validate.go` + `mobs.go`)

NOT a hook file — registered inline at each Presence-machine
construction site. The observer captures `*Character` by closure and
fires `c.CancelAllScheduled()` when `to == Disconnected` (player) or
`to == Despawning` (mob), wiping pending scheduled transitions across
every machine on this character.

### CombatPhase veto integration

`wireCombatPhaseVetoes` in `CombatPhase_Vetoes.go` populates
`RegisterTargetPresenceCheck` (the seventh veto) with a closure that
reads the target's `Presence.State()` and blocks for `Disconnected` and
`Despawning`. Idle/AFK/Dormant targets are explicitly NOT blocked.
See `internal/state/combatphase/context.md` for the full veto chain.

## Companion reservation and the U7b ceiling (2026-08-15)

Every path in this package that can raise a character's pool reservation now
consults `characters.WouldBreachReservationCap` first and refuses rather than
writing past the ceiling. There are five, and two of them never had any
affordability check at all before U7b.

### Login recompute (`companion_reserve_backfill.go`, `PlayerSpawn_HandleJoin.go`)

```go
func companionBaseReserveFor(mobId int) int
func refreshCompanionReserves(ch *characters.Character) bool
func refreshCompanionReservesOnLogin(user *users.UserRecord)
func companionRebaseNotice(ch *characters.Character) string
```

`refreshCompanionReserves` **replaced** `backfillCompanionReserves`, which only
stamped records that loaded as 0. It now recomputes **every** companion's
`ConvictionReserve` from what that mob id would be charged today, and returns
true if any moved. `ConvictionReserve` is deliberately frozen at summon time so
it cannot drift mid-life, which makes login the only place a rebase can reach a
returning veteran.

`refreshCompanionReservesOnLogin` wraps it and **tells the player** when the
recompute left them further past the ceiling than they were. That disclosure is
not politeness: companion reserve is priced partly off manifestation,
`GetSkillLevel` counts equipment stat mods, and `skill_manifestation` is in the
gold-scaled loot affix pool, so selling a `+manifestation` item makes every
companion dearer at the next login with nothing happening in between.

It **never dismisses a companion**, whatever the total comes to. Reservation is
refused on addition only.

### Auto-spawn gates

`spawnBroodFloor` (`manifester_companions.go`) and `spawnHomunculus`
(`chrysifier_homunculus.go`) both gate on the ceiling **before** creating the
mob. Neither had any check before: they wrote a reservation into a pool that
might have had no room for it, every round, forever. Both return nil on
refusal, which their callers already handle by backing off ten rounds. The
homunculus refusal is **spoken**, because that path is the one most likely to
bite a crafter and a silent failure would read as the apex being broken.
`HomunculusConvictionReserve` dropped from 1000 to **300** for the same reason.

### Cast gates

`resolveCompanionSummon` (`companion_summon.go`) and `applyMobEffect_charm`
(`charm_spell.go`) replaced the deleted `CanAffordCompanion` with two separate
refusals: the companion **count** cap and the reservation **ceiling**, reported
separately so a player at their companion limit is not wrongly told they lack
conviction. Summon reserve is derived from the spell's
`SummonPetMultiplier` through `characters.CompanionReserveBase`; charm passes 0,
meaning unscaled, so charm's price did not move.

For a raise, `resolveCompanionSummon` runs the corpse gate
(`actions.FindRaiseCorpse`) FIRST, before the count cap, the ceiling and the
component (#282): selection spends nothing, so a raise with no usable corpse
names the corpse and keeps its component. The corpse itself is removed only
after every gate passes. `usercommands.Cast` runs the same gate at cast start.

U10c renamed the charm arm from `resolveCharmSpell` to `applyMobEffect_charm`
and moved it into the effect dispatcher (now `applySpellEffect`), because the old function ran a
second private `RunContest` on top of the one the cast had already run and
discarded -- one cast resolved twice and the player saw both narrations. The
flat reserve is deliberate (spec 3.8): a sewer rat and an Elemental King tie up
the same conviction, because charm's price is the DANGER, not the invoice.

### Enchant tier-up and craft completion (`NewRound_UserRoundTick.go`)

```go
const enchantTierUpBlockedCooldown = `enchant-tierup-blocked`

func enchantTierUpWouldBreach(ch *characters.Character, itm *items.Item) bool
func enchantApplyWouldBreach(ch *characters.Character, itm *items.Item, enchantType string) (characters.Pool, bool)
func tickChrysalisEnchantments(ch *characters.Character, randN func(int) int) []string
```

Tier-up is a **passive** breach with no action to refuse: it rolls every combat
round on every Chrysalis-enchanted equipped item and doubles the reserved
fraction at low tiers, so a character sitting just under the ceiling can cross
it mid-fight having done nothing. `tickChrysalisEnchantments` skips the advance
and says why, throttled by a cooldown because the roll retries every round. It
deliberately does **not** reset `EnchantUses`, so the item stays ready to
advance the moment its wearer makes room.

`tickChrysalisEnchantments` was extracted from an inline loop in
`UserRoundTick` and takes its roll source as a parameter (production passes
`util.Rand`) so the ceiling behaviour can be driven deterministically from a
test rather than waiting on a 2%-per-round die. It returns lines to send;
they all belong to `messaging.CategorySkillProgress`.

`enchantApplyWouldBreach` guards the enchanting **craft completion**.
`usercommands/craft.go` refuses before the work starts, but the rounds in
between are not free of change: a worn enchantment can tier up mid-craft and a
lapsing condition can shrink the pool the ceiling is measured against. Refusing here
still returns the materials. Subtracting what the target already reserves is
what makes re-enchanting work, since the old enchantment is replaced rather
than stacked.

**Unified Craft Completion (CE-1 Stage 5 & CE-6b):** Both timed craft completion hooks
(`tickUserCrafting` in `NewRound_UserRoundTick.go` for non-enchanting recipes,
and `tickMobCrafting` in `NewRound_MobRoundTick.go`) route through
`crafting.CompleteCraft` (verified by `craft_complete_integration_test.go`).
`tickUserCrafting` converts `CraftingData.SelectedMaterials` via
`actions.ChoicesFromSelectedMaterials`, calls
`crafting.SelectIngredientsWithChoices` (aborting cleanly with no silent
substitution if any chosen material vanished mid-craft) and
`crafting.ConsumeIngredientsWithChoices` on every consumption branch (enchanting
success/failure, normal success when `!CraftMaterialsSaved()`, and normal
failure). It delivers `Outputs` / `Salvaged` via
`acquire.AcquireItemOrDrop`, preserves `BottleMultiplier` on legacy & staged
alchemy, and emits a single combined failure + salvage narration line via
`crafting.FormatCraftFailureWithSalvage` on staged failure; `rollUserRecipeDiscovery`
is shared by enchanting and normal completion paths. `tickMobCrafting` stamps
`CraftSkill`/`MakerName`/`CraftedRound` consistently and stores `Outputs` /
`Salvaged` on `mob.Character` (falling back to `room.AddItem` if full).

## Mob Area Harm Targets

`resolveMobSpell` takes the targets of a mob's area harm spell from
`mobAreaHarmTargets` (`mob_area_harm.go`), read when the spell resolves:
every creature but the caster and non-combatants, every person, and for a
charmed caster not its owner or its owner's other companions. A caster
that `companionai.IsBondedCompanion` says is bonded also spares whatever its
owner (`GetCharmedUserId`) could not harm: a creature `mobs.CheckPlayerHarm`
blocks, and a person `(*rooms.Room).CanPvp` refuses to the owner or who is
in the owner's party. With the aicompanion module off nothing is bonded and
nothing changes.

A wild (uncharmed) caster also spares every uncharmed creature it
`Mob.ConsidersAnAlly`: its own kind, or its species unless either hates the
other's groups, the rule `callforhelp` uses (#480 playtest: Core Discharge
was striking the Guardian's own adds). The rule is `Mob.AreaHarmSpares`,
shared with `actions.InitiateCast`'s cast-time list and
`mobcommands.castFoeMob`, so an area harm with only allies in the room is
refused rather than begun against them.

## Spell Duration System

`calcSpellDuration` lives here, in `spell_resolution.go`, not in
`internal/spells/`; an earlier draft of this doc got that wrong.

```go
func calcSpellDuration(baseFolds int, spellcastingSkill int, willpower int) int
```

Formula: `baseFolds × (10 + willpower/20 + spellcastingSkill/2)`, rounded
(`math.Round`) and floored at 10. `baseFolds < 1` is treated as unset and
defaults to 4 before the multiply, so a spell YAML that omits `base_folds`
still gets a sane duration rather than a zero one.

There are three call sites, one per effect, since parity slice 3, and each
reads the caster through `spellCasterStatAndSkill` (the spell's primarystat
through `CasterStatValue`, and the school's cast skill):

- **Shield: full duration, no divisor.** `applySpellShield`
  (`spell_help_effects.go`) queues the spell's own ward
  (`spellWardConditionId`) with `calcSpellDuration(...)` unmodified as the
  trigger count (every ward ticks once a round, so triggers and rounds
  coincide).
- **Heal: the heal's own duration, scaled by the caster.** `applySpellHeal`
  (`spell_help_effects.go`) queues the spell's own heal
  (`spellHealConditionId`) for `healTriggers(conditionId, willpower,
  skill)` rounds: the heal's authored `triggercount` (its duration for an
  untrained caster of willpower 100) times `spellDurationTerm(skill,
  willpower) / spellDurationTerm(0, 100)`, at least one. `spellDurationTerm`
  is `calcSpellDuration`'s caster term, `10 + willpower/20 + skill/2`
  (messaging M6 slice 1, owner ruling R9).
- **DoT: `/3`, floored at 3.** `applySpellDot` (`spell_effects.go`) computes
  `calcSpellDuration(...) / 3`, then clamps `dotDuration < 3` up to 3, and
  passes that rounds figure straight to
  `AddConditionMagnitudeBy(spellDotConditionId(spell), dotDuration, ..., c.casterRef())`:
  the spell's one `condition_ids` entry (Blood Boil's 143 Boiling Blood) or
  121 Poisoned (Neural Toxin) ticks every round (slice 1b; it was every
  third round before). See
  `internal/conditions/context.md` under "Cadence".

**Crit never touches a duration, and never touches a help spell.** A
harmful spell's crit shows in its damage and its `[CRIT!]` tag. Heal and
shield used to carry a player-only crit bump (x2 above 1x regen, x1.5
shield) that no cast could reach, because a help spell never enters the
contest, the only source of a crit; parity slice 3b deleted both (owner
ruling, 2026-09-28).

## Spell effects (`spell_effects.go`, `spell_help_effects.go`, parity slices 3a and 3b)

Every spell effect on one target goes through one `spellEffectCtx` and one
dispatcher, `applySpellEffect`, whoever casts it and whoever it hits: player
on mob, player on player, mob on itself, mob on mob, mob on player. The four
contested resolvers in `spell_resolution.go` (`resolveAgainstMob`,
`resolveAgainstPlayer`, `resolveMobSpellAgainstMob`,
`resolveMobSpellAgainstPlayer`) keep their names and their one
`runSpellChannelAttack` call each, then build a context per target: the
caster's `*characters.Character`, caster and target as `actions.Actor`
(`*actions.UserActor` or `*actions.MobActor`; only tests pass a nil caster),
the room, the spell, the magnitude and the contest result. Refs come from the
actor (`casterRef`, `targetRef`), not the character.

The harmful effects have one applier each: `applySpellDamage`,
`applySpellDot`, `applySpellKnockdown`. Each starts the fight through
`commitHarmfulSpellAggro`: the target turns on the caster if it was not
already fighting, the caster on the target likewise, and a player caster on a
mob calls `actions.SeedAggression` with freshness judged per target, as
`throw` does, which records the assault crime on a fresh engagement (owner
ruling, 2026-09-28). Damage and knockdown on a mob call `creditSpellDamage`
before the harm, as melee does with `TrackPlayerDamage`; the dot's record
carries its caster, so each tick credits them (`creditMobHarm`, #240). A dot
whose record tells its own start (Blood Boil's 143) narrates through
`narrateConditionStart`, with everything read before the record lands and
the lines sent before the fight is committed; a silent-start record (121)
keeps the spell's "afflicts" trio (#249). A dot's duration reads the
spell's primarystat and the school's cast skill through
`spellCasterStatAndSkill`, not `actions.GetSpellStatAndSkill`, which is the
fold stat.

The helpful effects have one applier each in `spell_help_effects.go`:
`applySpellConditionEffect` (every named condition through
`applySpellCondition`'s event door), `applySpellHeal` (the spell's own heal
condition), `applySpellShield` (the spell's own ward) and `applySpellPurge`
(`purgeAfflictions`, shared with Purge Affliction: every poison and every
record a dot spell lands, never a combat bleed, #249).
`applySpellDefaultEffect` serves an effect with no
applier of its own, and charm binds a mob through `applyMobEffect_charm`.
A defended status narrates the defence triad and applies nothing
(`spellStatusDefended`); a harmful condition or default spell still starts
the fight through `commitHarmfulSpellAggro`. When the caster is its own
target (`selfCast`), the caster reads its own line and the room reads the
caster named once (`selfCastAudience`). Heal and shield read the caster
through `spellCasterStatAndSkill` and never crit: a help spell never enters
the contest, the only source of a crit (owner ruling, 2026-09-28). A player
healing a mob queues `events.Healed` for the AI companion. Every applier
narrates through `messaging.SendTrio` (players in the username tag, mobs
through `mobDisplayName`), so a mob's spell on a mob reaches the room and a
reader in the dark reads "something". `mobDisplayName` and the player branch
of `spellDefenceIdentity` are narration names (#453, #454 review): the
identity tag with its duplicate index and suffix colour, never an adjective
span, quest star or " and <pet>", so a recoil, spell or defence line never
reads "Skeleton (charmed)" or "Aliceia and Fang".

Every resolver takes a help spell (`attack_type: none`) through
`resolveHelpSpell` with `uncontestedSpellResult()`: no contest, no fumble,
no counter, one landed record. `resolveMobSpell`'s self branch (a mob on
itself) takes the same step and never applies a harmful spell to the
caster. A contested cast shares three steps: `applySpellBackfire` (every
caster kind is hurt, told, seen and recorded), `interruptSpellTarget` (a
configured boss-interrupt spell cancels any casting target through
`maybeInterruptSpellOnTarget`) and `recordSpellResolution`. `recordSpell`
is the analytics seam over `combat.RecordSpell`, swapped by tests the way
`runSpellChannelAttack` is.

`spellHelpAreaTargets` fills an area help spell's targets for both caster
kinds, replacing what the cast's initiation step put there. A player, or a
mob charmed by one, helps every player in the room and every mob charmed by
that player or by a member of that player's party (`actions.HelpCharmAlly`,
the rule single-target help in `actions.InitiateCast` also calls), so the
party's companions, the bonded AI
companion included, are healed and a stranger's pet is not. An uncharmed
mob helps itself and its `mobs.FindPackmatesInRoom` packmates, the rule its
behaviour tree's `cast_best_in_category` uses to pick whom to heal, and no
player.

`resolveMobDrainArea` keeps its own `actions.ExecuteDrainArea` contest; only
its lines use the context. `channel_defence_routing_test.go` parses
`spell_resolution.go`, `spell_effects.go` and `spell_help_effects.go` and
allows the contest seam only in the four resolvers.

### `spell_landed` quest event (#375 phase 3b slice 3)

`resolveSpell` (player casters) collects the creatures its spell landed on
and raises `questengine.NotifySpellLanded` once, in a defer, through the
`notifySpellLanded` package var (the seam same-package tests swap for a
recorder). A mob or player target counts when its resolver's `landed` verdict
is true; a self-cast reads as `TargetSelf`. A cast that landed on nothing
raises nothing. Details by spell kind:

- A Go-hook spell (`spellNarratedByGoHook`: fold-anchor, fold-recall,
  purge-affliction) adds its own target in the hook switch, only on its own
  success: fold-recall counts only when `resolveFoldRecall` reports the
  actor arrived, purge counts the target it purged.
- Charm counts only if the mob is charmed after (`IsCharmed`): a won contest
  can still bind nothing.
- Identify counts only when `resolveIdentify` reports an item was identified.
  It finds its item with `Character.FindItemOrBagRef`: by name what
  `FindItem` finds, by the touch deck's `!<id>:<uuid>` ref the component bag
  too (owner ruling 2026-12-05).
  A summon counts when `resolveCompanionSummon` reports it. Both pass
  `NoTarget()`.
- Mob casters (`resolveMobSpell*`) raise nothing: a mob has no quests.

## Counter tier wiring (U6b Task 10)

`counter_tier.go` hosts `fireSpellCounterTier`, called at all FOUR spell
quadrants in `spell_resolution.go` (`resolveAgainstMob`,
`resolveAgainstPlayer`, `resolveMobSpellAgainstMob`,
`resolveMobSpellAgainstPlayer`): a defensive crit against a cast fires
`combat.ExecuteCounter`, a free seam-routed counter-swing at the caster,
narrated from the pool of the defence that won (`items.CounterPoolFor`),
except a defy win (charm, the one social spell), which fires
`actions.FireCounterTaunt` instead of a swing, narrated from the counter-defy
pool. Both answers refuse a cast whose authored targeting is not single:
`combat.ExecuteCounter` and `actions.FireCounterTaunt` each carry the gate,
so an area cast earns no counter from either. Both directions are wired on
purpose; covering only the player-attacker direction would hand mobs a
counter immunity nobody decided. Spells are same-room by construction, so
the reach gate always passes here. Dispatching from these exits is
ordering-correct because the cast's own outcome has already been narrated
when they fire. `resolveMobDrainArea` dispatches no counters: a room-wide
drain is an area attack and earns none (counters slice, 2026-09-18).

A non-harm cast at a mob (`AttackType == combatvocab.AttackNone`: a heal on a
companion, an ally-mob buff) takes the uncontested shortcut at the top of
`resolveAgainstMob`/`resolveMobSpellAgainstMob` and returns before the seam
ever runs, so it can never reach the counter tier — a companion cannot
counter-swing the ally who just healed it (M4b-2).

Related, in `combat_shared_helpers.go`: melee riposte's damage fraction reads
`CounterDamagePercent` (shipped 0.5 — the old literal, behaviour unchanged),
and the block is skipped entirely at 0 because `CalcRawDamage` treats
`itemMult <= 0` as "unset" 0.30. Riposte stays UNCONTESTED (its historical
maths); only the cross-channel tier's swing runs through the seam. The
auto-trip/auto-bash `ExecuteSkillMove` calls carry `IsCounter`, which the
tier's wiring refuses — counters never recurse.

Also in `combat_shared_helpers.go`: `rollSpellDamage` is
`calcSpellDamageForCharacter` with its inputs kept (`spellDamageRoll`), and
the damage appliers (`applySpellDamage`, `applySpellKnockdown`) write a
`SpellDamage` debug line through `logSpellDamage` AFTER the target's
defence (#480), the spell twin of melee's `DistDamage` / `CritDamage`:
spell id, caster, target, `rawDmg`, `channel` ("legacy" for the magnitude
path), `rawMitig` (the uncapped sum), `effMitig` (after the channel's
curve), `isCrit`, `rolled` (before defence), `defended`, `evaded` (a
defensive crit) and `dmg`, the damage actually applied. It was first written
inside the roll, so dodged hits logged full damage.
`spell_damage_debug_log_test.go` pins the line, including an evaded hit.

## Gotcha: prone auto-recovery became contested on 2026-08-30. It never was before.

`recoveryContest` (`recovery_contest.go`) builds the opposed prone-recovery roll
for `AttemptRecovery` by iterating `ch.Attackers()`, picking the strongest
same-room living holder, and returning a closure over `combat.RunContest`. It
returns `nil` -- documented in the function itself as *a free stand* -- when
nobody qualifies.

**For its whole life before U11, nobody ever qualified.** `Character.Attackers()`
reads the Combat Phase inbound-attacker list; that list is populated only
through `lookupMachine(d.Target)` in `TransitionToEngaging`, and `lookupMachine`
read a `machineRegistry` map that **no production code ever wrote to**. So the
loop body never executed, `best` stayed nil, and prone recovery was uncontested
for every character, always -- whatever U10 intended. Two consequences that
outlived the cause:

- The failure emotes (`NewRound_MobRoundTick.go:203`,
  `NewRound_UserRoundTick.go:255`, *"attempts to stand, but slips and falls in
  the chaos of battle"*) were unreachable strings.
- `AwardResolved` sits INSIDE the `if contestWin != nil` guard
  (`characters/skills.go`), so auto-recovery also never awarded unarmed-combat
  progression.

**Both are live now.** Do write code against `Character.Attackers()`.

### How it was fixed, and why not the obvious way

The registry map was **not** repaired -- it was deleted. A hand-maintained
`ActorRef -> Machine` map is a cache of a mapping `internal/users` and
`internal/mobs` already own, and adversarial review found five cache-coherence
bugs in a single afternoon: a throwaway record loaded for a password check
(`LoadUser`) evicting a live player's entry, `character new` leaving the retired
character bound forever, `character view`/`hire` replacing a registered mob's
Character wholesale, copyover restoring nobody, and an unsynchronised
read-modify-write between the connection goroutine and the round loop.

`combatphase.lookupMachine` now resolves on demand through an injected function
(`combatphase.SetMachineResolver`, wired in `machine_resolver.go` in THIS
package) that asks `users.GetByUserId` / `mobs.GetInstance`. There is no second
copy to drift, nothing to leak, and no teardown to forget. **If you add a new
way for an actor to enter the world, you need do nothing** -- provided it ends
up in `userManager` or `mobInstances`, which is what "in the world" means.

A second, independent break was fixed with it: `SetAggro` passed
`Actor: state.ActorRef{UserId: c.userId}` and nothing calls `SetUserId` on a
mob, so a mob's ref was the zero value and `RecordInboundAttacker` early-returned
on `ActorRef.IsZero()`. It now uses `c.ActorRef()`, which carries both id
fields. **Build actor refs with that method, never by hand.**

`actions/combat_fire.go`'s `shooterIsUnengaged` still uses a live room scan.
That is now deliberate rather than a workaround: it answers "is anything in this
room targeting the shooter", a wider question than "who has engaged me".

## Speech, emotes and the Deafened filter (sight gates 5b)

`Message_SendMessages.go` is the one place a queued `events.Message` becomes
delivered text. Player chatter on its `RoomId` branch arrives unrendered, so
`roomMessageTextFor` wraps it there for each reader. Both of its branches gate on
`message.HiddenFromDeafened(user.Deafened)` (`internal/events`'s one
statement of the rule) before sending, rather than re-deriving it. The
`RoomId` branch reads the players in the room at delivery and keeps those
`message.AddressedTo(userId)` allows (`ExcludeUserIds`, and the
`OnlyUserIds` allow-list of #781 D43, so a walk-in never reads a line
addressed to others). Every
speech and emote room line now reaches this package through
`internal/actions`'s shared bodies (`Say`, `Shout`, `SendHeard`, `SendSeen`),
so nothing in `hooks` hides a speaker's name itself.

- `Message_SendMessage` holds a `Message` with `Reply` set (#842) on the
  user (`HoldReply`) instead of sending it; any other message first sends the
  pages still waiting if the player is in combat (`FlushPagesInCombat`). A
  reply message is held with its units and whether it is a card,
  `HoldReply(textOut, message.Units, message.Card)` (plan 3f option A), so
  the pager never splits a game menu's entry and its stop line names what q
  skips to. `AnsiParse` and `StripCharsForScreenReaders` keep every line
  break, so the units still count the lines held
  (`TestPager_AMenusUnitsReachThePager`,
  `TestPager_ACardsFlagReachesThePager`, `pager_reply_test.go`).
- `Pager_ReplyEnd` (`InputDone`): sends `UserRecord.EndReply()`: the whole
  reply, or its first page with the stop line as the next prompt. It does
  not close the reply window; `events.ProcessEvents` closed it as it popped
  the `InputDone`, and a second close would undo another line's open.

`justice_wiring.go`'s `init()` wires `justice.SetGuardSay` to a closure that
only calls `actions.Say(&actions.MobActor{...}, line)`: a guard's spoken
line goes through the same reveal, deafen split and name-hiding every other
NPC speaker gets, rather than a hand-rolled room broadcast.

`hooks.go` registers `justice.LapseArrestStampOnMove` on `RoomChange`: a
player who walks out of the room a guard declared their arrest in drops
that declaration, so the next sighting declares afresh (#241). The listener
lives in `internal/justice`; `TestArrestStampLapseIsRegistered` reads
`hooks.go` to guard the registration.

## Dependencies

- `internal/events` - Event system for listener registration and event processing
- `internal/users` - User management for player-related hooks
- `internal/mobs` - NPC management for mob-related hooks
- `internal/combat` - Combat system for battle resolution
- `internal/quests` - Quest system for progression tracking
- `internal/rooms` - Room management for location-based events
- `internal/conditions` - Status effects for condition management
- `internal/configs` - Configuration management for system settings
- `internal/mutations` - Mutation system for mob mutation acquisition
- `internal/worldevents` - World event recording for emergent behavior milestones
- `internal/mudlog` - Logging system for debugging and monitoring
- `internal/state/combatphase` - Combat Phase state machine (chunk 0)
- `internal/state/awareness` - Awareness state machine (chunk 1)
- `internal/state/life` - Life state machine (chunk 2)
- `internal/state/position` - Position state machine (chunks 4a + 4b)
- `internal/state/control` - ControlLevel state machine (chunk 4b-fixup-2)
- `internal/state/presence` - Presence state machine (chunk 5)
## Files: one handler per file

139 non-test files (recounted for parity slice 6, which replaced
`MobRoomChange_ShadowFollow.go` with `RoomChange_ShadowFollow.go`, since
deleted by follow plan F3a; the count was not redone). The
filename **is** the index. Each is named for the event it handles and the job
it does, so `NewRound_IdleMobs.go` is the idle-mob step of the new-round
event.

The prefix IS the event name, so there is no short list of them: 100 of the 139
files carry one and they spell 42 distinct events. The big ones are
`NewRound_*` (21 files), `Death_*` (11), `MobDeath_*` (7), `NewTurn_*`,
`Position_*` and `RoomChange_*` (5 each), `CombatPhase_*` (4), and
`Awareness_*` and `PlayerDespawn_*` (3 each); the other 33
prefixes carry one or two files apiece. Enumerate them with
`ls internal/hooks/*.go | sed 's/_.*//' | sort -u` rather than trusting a list
here. There is no `Input_*` or `Combat_*` prefix.

The remaining 39 files are shared helpers rather than handlers and carry no
prefix at all; they are the lowercase-named ones, for example
`combat_shared_helpers.go`, `spell_resolution.go`, `item_proc_dispatch.go`,
`machine_resolver.go`, `tick_cause.go` (the death-cause tag a damaging
health tick stamps; see "The damaging condition tick" above), and
`light_spell.go` (see "Vision-scaled spells" below). `hooks.go` is in that
set and is the odd one out: it is not a helper but the registration table.

Do not go looking for a registration in these files. **`hooks.go` holds
`RegisterListeners()`, and that one function wires every listener in the
package** — it is the authoritative list of what the engine reacts to.

Conventions:

- Combat logic belongs in `handleCombatRound`, not scattered across handlers.
- Behaviour-tree combat events fire **before** the legacy AI.
- A handler returns `events.Continue` unless it genuinely means to stop the
  event reaching later listeners.

## The item tick (`NewRound_ItemRoundTick.go`, lighting 5e)

`ItemRoundTick`, a `NewRound` listener, fires `item_idle` through
`behaviortree.TryItemBehavior` once a round for every item with a behaviour
tree that it reaches: every online player's worn slots then backpack; the
indexed mobs' worn slots then backpack (`items.MobHolders`); the indexed
rooms' floors (`items.RoomHolders`). Never a world walk. A visited holder
with nothing treed left drops out of the index; a room no longer loaded loses
its fixture outputs. Container contents are not visited. Last,
`behaviortree.EvictUnseenItemBTreeStates` drops the state of every item not
visited this round. `RegisterListeners` also sets `items.OnRoomHolderIndexed
= EvaluateRoomFixtures`, so a room's fixtures are lit the moment the room
joins the index (a fixture spawned, or a room loaded holding one).
`HandleJoin`'s companion gear restore re-indexes the companion
(`IndexTreedItems`). `EquipBestFloorItem` skips fixtures.

**Item voices (item behaviour slice 2).** The tick's `item_idle` speaks a
sentient item's ambient lines; the Pinnacle tick no longer has a voice
sub-tick (`tickVoices`, `pickVoiceEvent`, `tryEmitVoice`, `emitVoiceLine`,
`applyTauntPull` are deleted). Event lines fire from three sites, each
spelling its `EventType` literal so `behaviortree`'s vocabulary test sees
it: `ItemEquipEvents` (`EquipmentChange_ItemEvents.go`, an
`events.EquipmentChange` listener) fires `on_equip` into every treed item put
on, found in its slot by UUID, and `on_unequip` into every one taken off,
players and mobs alike; `MobDeathItemProcs` fires `on_kill` into every worn
treed item of each player with damage on the kill (`fireWornItemEvent`);
`tickHunger` fires `on_hunger_feeding` into the weapon's tree when
`HungerFeedingLineCooldownRounds` allows a line (MiscData
`pinnacle_hunger_msg_next_round`) and sends the plain "The blade feeds on
you" fallback when no tree handles it. `pinnacle_voice_next_round` is inert
in old saves. `testdata/item_voice_parity.golden` is the Pinnacle voice
path's 200-round record, frozen before the move; `TestItemVoiceParity`
holds the tree path to it.

**Item procs (item behaviour slice 3).** `item_procs.go` is deleted
(`dispatchItemProcs`, `procGateOpen`, `markProcCooldown`,
`procBearingItems`, `readMiscRound`; the four effects moved to
`behaviortree/actions_item_proc.go`). `fireItemProc(event, owner, other,
room, damage)` (`item_proc_dispatch.go`) reads `ItemProcsEnabled` first,
picks the one item the event reaches (`on_hit` and `on_spell_hit` the
weapon, `on_block` the offhand, `on_grapple` the body) and runs its tree
with `EventContext.Proc`. Its six call sites spell their `EventType`
literal: `NewRound_DoCombat_unified.go` (on_hit, on_block),
`Position_GrappleTick.go` (on_grapple, both sides),
`spell_effects.go` (on_spell_hit, two). `MobDeathItemProcs` no longer
dispatches a separate on_kill proc: its one `on_kill` event carries kill
lines and procs to every worn treed item (ruling S4). The Pinnacle tick
reads MiscData rounds through `characters.MiscRound`. The proc cooldown
key `pinnacle_proc_cd_*` is inert in old saves.
`testdata/item_proc_parity.golden` is the retired path's record (four
items, five events, hits, misses, cooldown windows and a probe draw each
round); `TestItemProcParity` holds the tree path to it.

**Vitalis Bandolier (`pinnacle_tick.go`, #794, owner ruling 2026-11-06).**
The rules live in `internal/characters/bandolier.go` and
`docs/schemas/pinnacle-items.md` section 3. Here:

- `tickPreserveContents(user, now)` runs `Character.PreserveBandolier` every
  round and once at login (`HandleJoin`, replacing the old
  `reconcilePreservedPotionRounds`, which reset a held potion to fresh). It
  tells the wearer about anything the belt lets go of, with its reason
  (`characters.BandolierReleaseLine`, the same wording `sort` uses, and
  "still sound": it never sat in the hold). Nothing touches
  `CraftedRound`; the old 1:1 advance is gone.
- `desiredAmbientConditions(c, now)` maps each held condition to the
  magnitude it is held at: peak (`Character.PotionAging` potency through
  `items.PotionDurationMult` and `items.PotionMagnitudeApplication`), so a
  Pitsense Tincture gives its peak infravision reach. It skips any kind
  `ItemSpec.AmbientBeneficial` rejects (a throwable, a detox), as a backstop
  to the refusal at `StoreItem`.
- `holdAmbient(c, id, magnitude)` keeps a permanent record at that
  magnitude; the contents-change branch now holds kept conditions too, so a
  timed record a drink of the same condition left does not show a
  countdown for that round. `releaseAmbient` removes only the bandolier's
  permanent record: a drink's own timed record runs its course.
- `NewRound_AutoHeal` asks `Character.PotionAging`, so a preserving
  bandolier never ejects its potions as spoiled.
- `displacedGearText` reads `characters.DisplacedPotionSoured` (a species
  that closed the belt slot spilled the bandolier) as the soured line.

Tests: `pinnacle_ambient_harmful_test.go`, `pinnacle_ambient_peak_test.go`,
and `TestPreservedPotionReadsPeakAfterAnOfflineGap`.

## Casters, start lines and DoT credit (messaging M6 slice 1)

`ApplyConditions` stamps every landed record with the event's `Source` and
`Caster` (`conditions.Conditions.Stamp`). Before the add it reads the
record's family rivals (`familyRivalNames`); after it, the holder and the
room read `narrateFamilyReplacement`'s line ("Your Conviction Ward fades as
Conviction Bulwark takes hold.") in place of the replaced record's end line.
That line is silent when the new condition's start is silent (secret, quiet,
silent-start: `StartUserNotice` empty), and `familyRivalNames` leaves out a
rival whose own end is silent.

`narrateConditionStart` (`condition_cast_lines.go`) tells one start line per
audience: `start_actor` to a caster who is someone else and online,
`start_actee` to a player holder, `start_observer` to the room, which
excludes both and skips `startUnseenBy` (#458; the replacement line skips it
too). `conditionPartyOf` resolves the holder and the caster, a mob through
`conditionMobNames`; `conditionParty.namesFor(viewer)` hides a hidden mob
from a participant who does not perceive it and names it to one who does,
as a spell's own lines do. Each private line
hides the other party's name at that reader's sight
(`conditionReaderSight`: the pre-landing snapshot for a darkness, else
`ParticipantSight`). The crit marker rides the caster's line, which on a
self-cast is the holder's.

The start lines are told on a fresh landing, and on a refresh only when the
event carries `CastStart`: the spell dropped its own lines for these, and
two casts in one round both judge the holder unaffected before either event
lands, so the second must still be told. Any other refresh stays silent.

`applySpellConditionEffect`, `applySpellShield` and `applySpellHeal` drop
their generic lines when the start is narrated: a fresh landing of a condition
whose own start lines tell every audience (`ConditionSpec.NarratesCastStart`).
`applySpellConditionEffect` asks `spellConditionsNarrateStart`, which holds only
when every condition the spell lands qualifies; `applySpellShield` and
`applySpellHeal` land one condition and ask the singular
`spellConditionNarratesStart`. They pass that verdict to
`applySpellCondition` (or the event) as `castStart`. A silent condition, or a
re-cast of one already held, keeps the generic lines (owner ruling R11).

The round ticks harm in the record's caster's name:
`ApplyHarm(pool, amount, condition.Caster)` for health, stamina and
conviction, player and mob. A mob's health tick also credits the caster in
its damage map through `creditMobHarm`, `creditSpellDamage`'s rule by ref (a
player, or a mob charmed by one). The player need not be online: the damage
map and the killer ref are keyed by id. The zero-health backstops stay
anonymous: a tick routes through `ApplyHarm`, which queues an attributed
death and sets `DeathQueued`, so no tick reaches them.

## Ambient lines (#317)

- `MobIdle_idle_roll.go`: `idleRollInput` (global scales, the room's zone
  multipliers, the mob's `wandermultiplier`) and `issueIdleChatter`.
  Gossip goes out as `ambient gossip say <line>`; `GossipIntervalRounds` 0
  turns it off. A fact tagged `hint` (`facts.HintTag`) has its own timer,
  `GossipHintIntervalRounds` (`dueGossipHint`): spoken only with a player in the
  room, in place of that tick's gossip, and still through the ambient gate.
  A fact tagged `common` (`facts.CommonTag`) is common talk: `gossipFactPick`
  offers it to every gossiper's ordinary gossip as one slot among the mob's
  own known facts (so a mob that knows k facts tells it 1/(k+1) of its fact
  gossip), with no `knows_facts` entry, and never on the hint timer.
  `gossip_common_test.go` pins it.
- `NewRound_RoomIdle.go`: `roomIdleChancePer10k` (`RoomIdleChancePct`,
  room -1 four times, zone `ambientmultiplier`) and `sendRoomIdleLine`
  (budget, and a one-line room shows its line once per visit). The line is
  lit with the showing room's nouns by `Room.HighlightText` (3n; the ambient
  key stays the authored text) and rides `messaging.CategoryRoomIdle`, so the
  pipeline wraps it for each reader with `messaging.WrapAnsi`.
- `UserRoundTick` calls `ambient.RoundTick` each round.
- `BroadcastTips` reads `TipIntervalRounds` (0 off).
- `conversationStartRoll` (`ConversationBaseChancePct`, 0 never); a
  conversation starts only if `ambient.AllHaveBudget(room)`.
- Telemetry: `advanceMobPath` counts path steps (`move_path`). The idle
  roll in `HandleIdleMobs` counts nothing; the move is counted when
  `mobcommands.Wander` commits its step.

## ConditionsEnded, CorpseCreated & renew-offer lifecycle (touch plan 3g-2)

- All four spell condition doors (`light_spell.go`, `spell_help_effects.go`
  heal/shield, `spell_effects.go` dot) stamp `SpellId` onto the condition record.
- `NewTurn_PruneConditions.go` gates on `spec.Listed()`, skips superseded
  exclusive-family conditions, evaluates `buttons.QualifiesRenewOffer`,
  synchronously calls `buttons.RecordRenewOffer`, and emits
  `events.ConditionsEnded` for player conditions pruned with `!NoRenew` (while
  clearing stale renew offers on `NoRenew` prune).
- `Condition_ApplyConditions.go` calls `buttons.ClearRenewOffer` on renew;
  `Life_Cascades.go` (player death) and `PlayerSpawn_HandleJoin.go`
  (login/zombie reconnect/copyover reconnect) call `buttons.ClearRenewOffers`.
- `Death_MobLoot.go` emits `events.CorpseCreated` with the serial returned by
  `Room.AddCorpse` for creature corpses.
