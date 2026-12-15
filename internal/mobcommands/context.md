# Mob Commands Package Context

## Overview
The `internal/mobcommands` package implements the AI command system for non-player characters (NPCs/mobs) in GoMud. It provides intelligent behavior patterns, combat AI, social interactions, and autonomous decision-making capabilities that bring the game world to life through sophisticated NPC behaviors.

## Key Components

### Command Architecture (`mobcommands.go`)
- **MobCommand function signature**: Standardized interface for all mob AI commands
  ```go
  type MobCommand func(rest string, mob *mobs.Mob, room *rooms.Room) (bool, error)
  ```
- **CommandAccess structure**: Defines command availability and restrictions for mobs
- **Command registry**: Central mapping of AI command names to implementations
- **Autonomous execution**: Commands executed by AI logic rather than player input

### AI Behavior Categories

#### **Posture (#637)**
- `sit` and `rest` (both registered, `sit.go`) wrap `actions.Sit`; `stand`
  gets a sitter up for free through `actions.StandFromSitting`. Any room move
  stands a sitter silently in `rooms.Room.AddMob`. Same rules and lines as the
  player commands.

#### **Combat Intelligence**
- **Threat assessment**: `lookfortrouble` - Advanced hostility detection and target selection
- **Combat actions**: `attack`, `backstab`, `fire`, `throw` - Offensive capabilities
  (`fire` shoots a ranged weapon AND chambers the next round in the same
  action, via `actions.ExecuteFire`; `shoot` remains an alias. The mob `reload`
  command is GONE, along with the btree `try_reload` node, because there is no
  longer a reload step to take. Archer mobs use the btree `try_fire` /
  `keep_distance` actions rather than calling these commands directly.)
- **Special moves**: `bash`, `trip`, `kick`, `grapple`, `hamstring` - selected
  by `combat.ChooseSpecialMove` and dispatched here via `mob.Command(name)`.
  Each is anatomy-gated by the actor's species `body_parts` (grapple needs
  `arms`, trip/kick need `legs`, hamstring needs `legs` + a `Bite`/`Claws`
  natural attack; bash needs a shield-or-`NaturalBash` plus arms-or-`NaturalBash`).
  The dedicated `bite` command was **retired** — biting is now the basic
  attack for fanged species (see `internal/combat` Natural-Attack Subtype
  Resolution). `toxic-bite` (mutation) is unaffected.
- **Beast moves (Phase 3)**: `rake`, `maul`, `pounce` (not grappling),
  `gore`, `drain`, `throttle`, registered as both mob and user
  commands for full parity. Selected by `combat.ChooseSpecialMove` via the
  new `predator`, `ambush_predator`, and `brute` AI profiles (also weighted
  in `default`/`aggressive`). Each is gated by the species' `beast_moves`
  list, read through `combat.SpeciesHasBeastMove`, at three sync points:
  `CanUse*` in `ai.go`, `CommandIsReady`, and the action entry. Drift rows
  in `command_readiness_drift_test.go` keep all three in sync.
- **`smother`** (`smother.go`, #541 slice 2): the smoke elemental's
  mob-only special move, wrapping `actions.ExecuteSmother` on the throttle
  shape. Events `hit`, `cast_interrupt` (on `CategorySpellDisruption` with
  `SoundChantBreaksOff`), `partial` and `miss` from
  `narration/special-moves/smother.yaml`, which authors no `actor` role (a
  mob has no client); the defence label is `rolling smoke`. Listed in
  `mobOnlyCommands` (`internal/actions/divergences.go`): no user twin.
  The hit blinds the target, so its `hit` and `cast_interrupt` lines go
  through `sendMoveRolesJudgedBefore` (`move_narration.go`), which judges
  the actee's line at `SmotherResult.ActeeSightBefore` (the sight before
  the smoke; owner rule 2026-10-05) using the pre-hidden-text exception
  `acteeDefenceLine` also uses; observers are judged by their own sight now.
- **Defended partial (#631)**: a move a defence blunted but did not stop
  (it still dealt damage) narrates through `sendPartialMove`
  (`skill_move_defence.go`): every role reads the store's partial event,
  and only the defender's shortage note comes from `moveDefenceLines`. The
  defence triad narrates only a defence that stopped the move outright.
  The usercommands twin applies the same rule.
  `TestPartialMovesNarrateThroughTheRule` holds every call site in both
  packages to it; `TestSpecialMoveStoresCarryEveryTierTheRuleDraws` holds
  each store's partial event to the roles its hit event carries.
- **Taunt pools**: `Taunt` and `Howl` each run `executeTauntAction` and its refusal checks, then hand the result to `narrateMobTaunt(mob, room, result, pool, command, legacy, aggroLine)` (`taunt.go`), the one narration flow. `Taunt` reads `mob.Character.TauntPool()` (wordless for a speechless species, else rhetoric); `Howl` always reads `combat.TauntPoolHowl` (`howl.yaml`) and re-renders its damage text with `TauntResult.WithWordlessDamageText`, so a howl names no speech whatever the species. `sendMobTauntTriad` takes the pool first. `mobTauntLegacy` holds the empty-store literals per command.
- **Rhetoric**: `taunt` and its wolf-flavoured `howl` variant use the shared
  coordinated Defy renderer when defended. Its attacker, defender, and room
  lines replace the ordinary hit narration rather than following it. Every
  room line either sends, on a fumble, a hit or a miss, goes out through
  `rooms.Room.SendTextHidingNames` with `messaging.HideNames` (sight gates
  slice 5b), so a shapes-only observer reads "a figure" for the mob or its
  target rather than a name; the personal line to a player target is hidden
  the same way through `messaging.HideNames` directly. The old two-tier
  darkness helpers (`darkness.go`) that used to do this by hand are deleted.
- **Tactical support**: `callforhelp` - Coordinated group combat behaviors
- **Self-preservation**: `flee` (flee parity, slice 4a) is a wrapper over
  `actions.BeginFlee` (`flee.go`): it only begins the escape (the gates, the
  admission, the `Disengaging` transition, the stamina cost) and renders
  nothing but the grapple line, because every other refusal is silent for a
  mob. The escape itself resolves a round later, in
  `hooks.handleMobFlee` -> `actions.ResolveFlee`, the same shared body the
  player's round uses. Before 4a a mob's flee was free, instant, and ignored
  roots, standing and whether the mob was even fighting. Like the player's
  fold-casting intercept in `usercommands.go`, `Flee` first drops a fold-cast
  (`activity.TriggerCastCancel`, no refund, the room sees "breaks their
  concentration.") whenever the mob is casting and in combat, before the
  gates; otherwise `hooks.handleMobFoldCasting`, which runs ahead of
  `handleMobFlee`, would finish the spell first. An out-of-combat flee keeps
  the cast.

#### **Social and Communication AI**
- **Conversation system**: `converse` - Dynamic NPC-to-NPC dialogue
- **Player interaction**: `sayto`, `say`, `shout` - Contextual communication.
  `say` (`say.go`), `shout` (`shout.go`), `rally` (`rally.go`), `warcry`
  (`warcry.go`) and `emote` (`emote.go`) are thin wrappers over
  `actions.Say`/`Shout`/`ExecuteRally`+`SendHeard`/`ExecuteWarcry`+
  `SendHeard`/`Emote`+`SendSeen` (sight gates slice 5b): the reveal, the
  room line with the name hidden by each listener's sight, the deafen split
  (unfiltered for a mob) and, for `shout`, the adjacent-room line and waking
  sleepers, all live in the shared body. `speech_wrapper_guard_test.go`
  (internal/guards) fails if any of these five re-forks that logic.
- **Ambient lines**: `ambient <source> <emote|say> <text>` (`ambient.go`,
  #317) is mob-only and never authored in content; only the idle roll and
  the gossip tick issue it. It asks `ambient.Plan` and sends through the
  same bodies as `emote` and `say` (`emoteAs`, `sayAs`) with the
  over-budget listeners in `actions.MobActor.Skip`. An ambient say also
  sets `actions.MobActor.EchoExclude`, so its "You hear someone talking."
  echo next door is planned per neighbouring room (source `say_echo`,
  `Perceives: ambient.HearsQuiet`): those listeners are charged and an
  over-budget one is left out (owner 2026-10-30). A plain `emote` or
  `say` (a reaction, a quest or conversation line) is never budgeted. A
  bad source (`say_echo` included: only the echo path charges it), a verb
  other than emote or say, or empty text is a handled error that charges
  nobody; source and verb read case-blind.
- **Whisper**: `whisper <target> <text>` (`whisper.go`) reaches one player
  alone, framed in asterisks like a player's whisper so it stands out from
  combat text. The target is usually `@<userId>`: a quest `npc_say` line with
  `whisper: true` is sent this way to the triggering player
  (`questengine.npcCommand`). The speaker's name follows the addressee's
  sight, a hidden mob reads "Someone", and a deafened player still hears it.
- **Emotional expression**: `emote` - Rich behavioral expressions
- **Quest integration**: `givequest` - Dynamic quest assignment

#### **Autonomous Movement**
- **Wandering behavior**: `wander` - Intelligent exploration with constraints
- **Pathfinding**: `pathto` - Goal-directed navigation
- **Zone awareness**: Movement restricted by zone boundaries
- **Home behavior**: Return-to-home mechanics for territorial mobs
- **Leaving the world**: two commands remove a mob with no corpse, loot or kill
  credit, and they differ in its spawn slot (`rooms.Room.CleanupMobSpawns`).
  `despawn` resets the slot, so the mob returns at the next `Prepare` with no
  line: for a mob that was not sent away in the story (presence unload, an
  expired charm, a dismissed companion). `suicide vanish` keeps the cooldown, so
  the slot waits out its `respawnrate` and a `narraterespawn` entry speaks on
  return: for a mob the story says has gone (Sullen Garrow's yield, quest 48).

#### **Item and Resource Management**
- **Inventory control**: `get`, `drop`, `put`, `give` - Intelligent item
  handling. A mob's `get` never takes a household's bauble:
  `actions.GetItemFromFloor` refuses it (`ErrHouseholdBauble`) and the mob says
  nothing. `get` is a thin wrapper over `actions.GetItemFromFloor` and
  `actions.GetGoldFromFloor` (sight gates parity, slice 5a): the dark refusal,
  the exploding-item refusal and the pickup itself all live in `internal/
  actions/get.go`; a mob reveals itself by cancelling `conditions.Hidden` on a
  successful pickup and is silent on every refusal.
- **Equipment management**: `equip`, `remove`, `gearup` - Automated gear
  optimization. `remove` (`remove.go`) is a thin wrapper over
  `actions.RemoveEquipment` (single item) and `actions.RemoveAllEquipment`
  (`remove all`); the busy and cursed-item gates live in those shared bodies
  in `internal/actions/remove_equip.go`, and a mob is silent on every refusal
  (a cursed item simply stays on, with no line). `equip` and `remove` judge
  every room line (displaced items, "puts on", "wields", "removes") against
  a `rooms.VisualSnapshot` of the room taken before the change, sent with
  `Room.SendTextVisualToSnapshot` (lighting plan 5d ruling D6 as amended by
  the owner on 2026-10-05; #447), the siblings of the player's commands; so
  does the idle floor pickup, `hooks.EquipBestFloorItem`. The `equip`
  refusal line ("turns the ... over, then sets it aside") stays
  `Room.SendTextVisual`: nothing changed, so there is no before-state.
- **Resource consumption**: `eat`, `drink`, `quaff` - Survival behaviors.
  `Quaff` (`quaff.go`) is a wrapper over `actions.Quaff`, the same body a player
  quaffs through (drink path unification 2026-09-28), so a mob pays toxicity,
  reads potion freshness and crafter skill, and gets every special potion's
  effect. `Eat` and `Drink` (`eat.go`, `drink.go`) are one food command, both
  wrappers over `actions.ConsumeFood`, the body a player eats through (#375
  phase 7): a mob's `drink tea` takes the tea past a same-named potion, and a
  busy mob waits. The guards in `internal/guards/drink_wrapper_guard_test.go`
  fail if a wrapper grows potion or food rules again.
- **Alchemy and crafting**: `alchemy` - Automated production behaviors.
  `craft` (`craft.go`) is a thin wrapper over `actions.InitiateCraft`
  (sight gates parity, slice 5a): the dark refusal (`CraftResult.CannotSee`)
  lives in `internal/actions/craft.go`, and every refusal, including a mob
  that cannot see to work, is a silent no-op. A started timed craft is
  announced by `actions.NarrateCraftPhase` (M6 row 7), which judges each
  player by `messaging.ReaderSight`: full sight reads the output item's
  name, shapes reads "something" with the mob anonymised, no sight hears the
  skill's heard line.

#### **Support and Utility Behaviors**
- **Healing assistance**: `aid`, `lookforaid` - Medical support AI
- **Environmental interaction**: `look`, `show` - Awareness and demonstration.
  `look` (`look.go`) resolves through `actions.ResolveLook` (sight gates
  parity, slice 5a), the same body `usercommands.Look` uses, so a mob checks
  the dark, a locked exit and a hidden target by the player's own rules. It
  trims what it names with `rooms.TrimLookFiller`, the player look's own
  trim, and names a room noun in its room line by `rooms.NounWithTheLit`
  (3n). Every
  room line it sends goes through `Room.SendTextVisualHidingNames`, so an
  observer who only sees shapes reads "a figure" instead of the mob's name.
- **Magic usage**: `cast`, `portal` - Spellcasting AI with tactical considerations.
  `Cast` (`cast.go`) begins a fold through `actions.InitiateCast`. A harmful
  cast begun out of combat commits the mob to its target at once
  (`targeting.Commit`, `ReasonCastFold`, which leaves a hidden caster hidden
  until its spell lands, owner ruling R6): the first player target, else the
  first mob target `castFoeMob` lets it fight (not itself, not a
  non-combatant, not a companion of its own charmer). A harmful fold only
  steps in combat (`hooks.handleMobFoldCasting`), and `hooks.IdleMobs`
  fizzles one held out of combat, so without the commit a mob-target harm
  cast never resolved (#242). A non-combatant caster is refused by the
  combat-phase veto (`hooks/CombatPhase_Vetoes.go`) and fights nobody.
  `Portal` (`portal.go`) opens a two-round temporary exit named `rift`
  (`mobPortalExitName`) both ways; a bare `portal` walks an open one, and mob
  scripts follow with `go rift`. Every exit name fits a deck button, at most
  `exit.MaxNameLetters` letters (owner ruling 18, 2026-11-26; it was `dark
  portal`); `portal_exit_name_test.go` pins it.
- **Stealth operations**: `sneak` - Covert movement capabilities

### Advanced AI Features

#### **Hostility and Threat Management** (`lookfortrouble.go`)
- **Multi-factor threat assessment**: Race hatred, alignment conflicts, group hostilities
- **Player party awareness**: Sophisticated targeting that considers party dynamics
- **Charmed mob handling**: Different behaviors for player-controlled NPCs
- **Escalation prevention**: Boredom counters to prevent endless aggression
- **One hostility rule**: whether a mob is hostile to a player is
  `actions.HostileTo`, which `lookfortrouble` calls and the touch deck's
  Attack reads too (touch plan 3c); `lookfortrouble_players_test.go` pins
  which players it picks a fight with.

#### **Coordinated Group Behaviors** (`callforhelp.go`)
- **Range-based assistance**: Configurable help radius for tactical support
- **Selective recruitment**: Target-specific ally summoning
- **Communication integration**: Emotive calls for help with custom messages
- **Strategic positioning**: Intelligent movement for optimal combat support
- **Warnings and fights**: with `Room.IsCalm()` true in the caller's room the
  call is an early warning (the `lookout` and `scout` idle scans repeat it every
  idle round). A mob with `MaxWander == 0` ignores a warning on both paths, the
  `heard_callforhelp` event and the `go <roomId>` pair, and answers only a fight;
  otherwise its home recovery and the next warning move it back and forth. Mobs
  free to wander still muster to a warning.

#### **Intelligent Navigation** (`wander.go`)
- **Goal-oriented wandering**: Seeking loot, players, or specific objectives
- **Territorial constraints**: Respecting home zones and wander limits
- **Return-home logic**: Automatic navigation back to spawn points
- **Environmental awareness**: Zone-restricted movement patterns
- **Quote before issuing** (movement parity 4b): `Wander` calls
  `actions.QuoteMobStep(mob, exitName)` before committing to a step; an
  unaffordable step is neither taken nor counted against `WanderCount`, and
  pack followers moved through the same exit are each gated the same way
  (`mobs.MovePackFollowers`'s `canStep` argument — see
  `internal/mobs/context.md`).
- **Secret exits** (#781, owner ruling 13): wandering is the mob's own choice,
  so `wander`, `wander loot`, `wander players` (`wanderCandidates`) and the
  random fallback (`pickWanderExit`, `Room.GetRandomKnownExit`) take a secret
  exit only once the mob found it (`Room.PermanentExitsKnownTo`, the rooms
  known-exit rule, mutators resolved once per call). Packmates moved behind
  the alpha learn a secret exit it took (`packFollowerStep`, the `canStep`
  closure, calls `actions.LearnSecretExitFollowing` only when
  `Room.IsSecretExit`, asked once per alpha step).
- `pathto found` stores the flag with the path (`mob.Path.SetPath(path,
  foundOnly)`), so a displaced mob's re-path stays found-only.
- Seen use teaches (#781, owner ruling 15): `Go`'s "tries to go the <exit>
  exit, but it's locked." is sent through `actions.SendSeen` there and then
  (it used to be a queued `emote` command), so the line and
  `actions.LearnSecretExitWatchingNow` judge each onlooker at one moment. The
  same hook follows `look`'s peer line and the far room's "is looking into
  the room from the <exit>", and `shoot`'s `fire_depart` and
  `arrival_known_*` lines. The mob's own record is unchanged by it. `Fire`'s
  narration is `sendMobShootMessages(mob, room, result)`, split out so a test
  can drive it with a fixed `FireResult`, as `usercommands.sendShootMessages`
  is; `Fire` keeps the reveal, retaliation and counter.

#### **Routes (`pathto.go`)**
- `pathto <ids|home>` is a scripted route (schedules, patrols, behaviour
  trees, idle commands, home returns, admin `command`) and takes every secret
  exit (`mapper.GetPathKnown` with `mapper.AnySecretExit`, the same route as
  `mapper.GetPath`).
- `pathto found <ids>` (the word is `mobs.PathtoFoundOnly`) is a planner's
  errand, sent by `behaviortree.RunGoalPlanner`: the route takes only the
  secret exits this mob found (`mapper.SecretExitsKnownTo`). `pathtoTargets`
  reads the words first (ids, `foundOnly`, and `homeOnly`, the one-target
  `home` route `home-impossible` is about, marked or not); `mobs.PathtoCommand`
  builds them (#781, owner ruling 13).
- A found-only route that finds no way is remembered in mob temp data
  `pathto-refused` (`pathtoRefusal`: start room, targets, the mob's
  discovery count, round), beside `home-impossible`. For
  `pathtoRefusedRounds` (10, a named constant: no balance knob paces mob path
  retries) the same start and targets return `errPathtoRefusedRecently`
  without a search, since a planner resends its `pathto found` every idle tick
  and a target behind an unfound secret exit fails the uncached
  `mapper.GetPathKnown` search each time. Learning any discovery, another
  start or another target searches again at once.

#### **Movement (`go.go`, movement parity 4b)**
- Before this slice a mob's walk was entirely free (no action points, no
  stamina) and rolled no hidden-detection contest at all. `mobcommands.Go`
  now calls the same shared bodies the player path uses
  (`internal/actions/move.go`, see that package's "Movement" section): it
  pays `actions.ChargeMove` AFTER its lock gates (silently refusing and
  taking no step on a refusal — a mob has no one to tell), then
  `actions.RelocateMob`, then rolls `actions.EntryDetection` on arrival and
  the rare `actions.TrainSearchOnMove`, both ways, same as a player.

#### **Dynamic Conversations** (`converse.go`)
- **Context-aware dialogue**: Conversations based on mob types and situations
- **Multi-participant support**: Complex NPC-to-NPC interaction chains
- **State management**: Conversation tracking to prevent conflicts
- **Scripted flexibility**: Support for forced conversation scenarios

### AI Decision Making

#### **Behavioral Prioritization**
- **Combat override**: Combat takes precedence over other activities
- **State-based decisions**: Different behaviors based on health, conditions, and state
- **Environmental factors**: Room conditions influence behavior choices
- **Social awareness**: Presence of players and other mobs affects decisions

#### **Intelligent Targeting**
- **Threat assessment algorithms**: Complex scoring for target selection
- **Party dynamics**: Understanding player group relationships
- **Alignment considerations**: Moral and ethical targeting preferences
- **Race-based hostilities**: Cultural and species-based conflicts

#### **Resource Management**
- **Inventory optimization**: Automatic equipment and item management
- **Survival priorities**: Food, drink, and healing behaviors
- **Economic behaviors**: Trading and resource acquisition patterns
- **Crafting automation**: Intelligent use of alchemy and creation skills

### Integration with Game Systems

#### **Character System Integration**
- **Condition awareness**: Behaviors modified by active status effects
- **Skill utilization**: AI uses mob skills and abilities appropriately
- **Health monitoring**: Behavior changes based on health status
- **Charm handling**: Different behaviors for player-controlled mobs

#### **Combat System Integration**
- **Aggro management**: Sophisticated threat and targeting systems
- **Tactical awareness**: Understanding of combat mechanics and timing
- **Group coordination**: Multi-mob combat strategies
- **Defensive behaviors**: Retreat and evasion capabilities

#### **Quest System Integration**
- **Dynamic quest giving**: NPCs can assign quests based on conditions
- **Progress awareness**: Mobs understand player quest states
- **Reward distribution**: Intelligent quest completion handling
- **Story integration**: Behaviors that support narrative elements

### Performance and Efficiency

#### **Optimized Execution**
- **Conditional processing**: Commands only execute when relevant
- **State caching**: Efficient tracking of mob states and conditions
- **Range limitations**: Bounded search areas for performance
- **Selective activation**: Behaviors triggered only when needed

#### **Memory Management**
- **Lightweight state tracking**: Minimal memory footprint for AI state
- **Efficient pathfinding**: Optimized navigation algorithms
- **Conversation management**: Proper cleanup of dialogue states
- **Resource pooling**: Shared resources for common AI operations

## Dependencies
- `internal/mobs`: Core mob management and state
- `internal/rooms`: Room system for spatial awareness
- `internal/characters`: Character system for mob properties
- `internal/users`: Player interaction and targeting
- `internal/conditions`: Status effect awareness
- `internal/conversations`: Dynamic dialogue system
- `internal/mapper`: Pathfinding and navigation
- `internal/parties`: Player group dynamics understanding

## Usage Patterns
- Commands executed autonomously by mob AI systems
- State validation ensures appropriate behavior selection
- Environmental awareness drives decision making
- Social dynamics influence interaction patterns
- Combat priorities override other behaviors

## Architecture Benefits
- **Autonomous intelligence**: Mobs behave independently without constant scripting
- **Scalable AI**: System supports complex behaviors across many NPCs simultaneously
- **Flexible behaviors**: Easy to add new AI patterns and capabilities
- **Performance optimized**: Efficient execution suitable for large-scale deployment
- **Integrated design**: Seamless interaction with all game systems

This package transforms static NPCs into dynamic, intelligent entities that create a living, breathing game world through sophisticated AI behaviors and decision-making systems.
## Files: one command per file

76 non-test files, one per mob command; the filename is the command. This
package is the mob-side twin of `internal/usercommands`.

Handler signature:

```text
func <CommandName>(rest string, mob *mobs.Mob, room *rooms.Room) (bool, error)
```

Note it takes a `*mobs.Mob` and has no `flags` parameter — that difference is
why a command available to both players and mobs must be registered twice
(`AddUserCommand` and `AddMobCommand` take different handler types).

- **Parity is checked at boot.** `CommandParity` warns when a user command has
  no mob equivalent and is not on the user-only allowlist. Adding a player
  command usually means adding the twin here too.
- **Shared logic belongs in `internal/actions`**, behind `actions.Actor`, so
  the two paths cannot drift. A command file should be argument parsing plus a
  call into `actions`.
- **Voluntary-action admission** stays in that shared action path. Mob wrappers
  consume the returned `CostCommitResult` for control flow but never emit a
  player-private refusal line and never charge a pool independently.
- **Partial shortages are silent too.** Mob autoattack, winning defence, flee,
  and grapple maintenance use the same short-funded, skill-less mechanics as
  players without an invisible private warning.
- **`Go` relocates mobs through `actions.RelocateMob`** (`go.go`), after its
  own far-side lock check; a successful `flee` (`hooks.handleMobFlee`) ends in
  the same call, uncharged. There is no `clearRoomAggroOnDeparture` in this
  package any more — aggro cleanup on departure moved to
  `actions.ClearRoomAggroOnDeparture` alongside `RelocateMob`, so both callers
  share it. `Go` passes its `actions.MobIsSneaking(mob)` state, so a sneaking
  mob's step is not announced (parity slice 6, ruling D1).
- **`Go`'s NoMovement test is `actions.MobMoveBlock(mob, nil)`**, the same
  predicate the follow catch-up asks for a charmed helper (F2a).
- **`Go`'s forced path** (`rest` is a room id with no matching exit, used by
  `callforhelp`) moves the mob with `actions.RelocateMobTo` (a move and both
  aggro clears, no lines, no work interrupt) instead of `actions.RelocateMob`,
  so it renders its own exit and entry lines. It reads `actions.MobIsSneaking(mob)` before the
  move and sends neither line when sneaking, matching the ordinary exit
  path. Its exit line is judged by the room before the move
  (`Room.VisualSnapshot`, then `SendTextVisualWithAudioToSnapshot`, #456);
  the entry line still goes through `sendMovementMessage`, judged after it.
- **A mob's move ATTEMPT stops its craft or salvage** (#512, owner rulings
  2026-10-13), as a player's go does: `Go` calls
  `actions.InterruptWorkOnMove` first, before the root, lock, price and
  wall checks, whenever `isMoveAttempt(rest, room)` says the word is a move
  (the room-id form, an exit of the room, or a compass word from
  `actions.IsCompassDirection`). Any other word does not interrupt, because
  `Go` is also the fallback for every unrecognised mob command. The stop is
  told to the room the mob is in, which is the room it is leaving.
  `actions.RelocateMob` calls it again for a flee; on a walk that second call
  finds the mob already Free and says nothing. Casting is never interrupted.

## Fixtures (lighting 5e)

A mob's `get all` skips fixtures; a single `get` of one is refused by
`actions.TakeFloorItem` (`ErrFixture`). `hasLootItems` (`wander.go`) does not
count a fixture as loot, so a floor holding only a fixture does not draw a
scavenger.
