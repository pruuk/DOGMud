# User Commands Package Context

## Overview
The `internal/usercommands` package implements the complete command system for player interactions in GoMud. It defines all player-executable commands, from basic movement and communication to complex skills, combat actions, and administrative functions.

## Key Components

### Command Architecture (`usercommands.go`)
- **UserCommand function signature**: Standardized interface for all commands
  ```go
  type UserCommand func(rest string, user *users.UserRecord, room *rooms.Room, flags events.EventFlag) (bool, error)
  ```
- **CommandAccess structure**: Defines command permissions and restrictions
- **Command registry**: Central mapping of command names to implementations
- **Permission system**: Admin-only commands and downed-state restrictions

### Command Categories

#### **Basic Interaction Commands**
- **Movement**: `go`, `flee` - Navigation and escape mechanics. A sitter
  who moves is stood silently by `rooms.MoveToRoom` (#637), not here.
- **Posture** (#637): `sit` (`sit.go`; `rest` is its alias in
  `keywords.yaml` command-aliases) wraps `actions.Sit`; `stand` gets a sitter
  up for free through `actions.StandFromSitting` before its paid knockdown
  path. `sit` is refused in combat by its registry flag (`AllowedInCombat`
  false); `stand` is allowed. The asleep and busy refusals live in
  `actions.Sit`, shared with mobs; this wrapper adds nothing. `sit` is the
  one command in `keepsSleep` (`usercommands.go`): the dispatcher's
  cancel-on-action wake skips it, so a sleeping player who types sit or rest
  stays asleep and is told to type `wake` (owner ruling 2026-10-19).
- **Communication**: `say`, `shout`, `whisper`, `emote`, `broadcast` - Player communication.
  `broadcast` is admin-only (owner 2026-11-07): an announcement to every online
  player, deafened included, queued as an `events.Broadcast` plus one targeted
  `events.Communication` per player for the web client's Broadcasts tab. The
  `` ` `` shortcut belongs to `chat`, not `broadcast`.
- **Wake** (`wake.go`): `wake <name>` wakes a sleeping NPC or player in the
  room. The name aims by sight through `actions.AimBySight` (a name at clear
  sight, `figure` or `2.figure` at shapes), every line names each party by its
  reader's sight, and a hidden waker is revealed (`wakeIsNoisy`). Waking a
  keeper in their own shop also relights their lantern (`relightLantern`).
  The woken one gets up when sitting, free, after the wake lines: a player
  through `actions.StandFromSitting` here, a mob through
  `mobs.OnSleeperWoken` (which stands a seated mob however it woke,
  `wakeKeeper` included); on the floor they stay down (owner 2026-12-14). Bare `wake` runs `Stand`
  (owner 2026-12-14): the dispatcher has woken the player already, and
  `Stand` stands a sitter free or a body on the floor for stamina. Awake and
  standing, bare `wake` says nothing.
- **Observation**: `look`, `inspect`, `consider`, `online` (`who` is its alias in `keywords.yaml`, #421) - Information gathering.
  The admin `online` table swaps Title for UserId, Zone and RoomId (#449).
  Nothing is trimmed: a list wider than the reader, at 80 columns too,
  takes the table's plain-column or two-line form, led by the Name (plan
  3b-3, ruling 7; `fitOnlineEntries`, which cut the zone and then the name
  to "...", is gone). Login runs `online` (OnLoginCommands), so the same
  holds there.
  `Exits` (`exits.go`) renders the exits line from `rooms.GetDetails`, which
  reads `rooms.KnownExits`; it is not in the command map (upstream dropped
  `exits` in #291), so no player can type it, and `look` shows the exits line
  instead. The exits line lists nothing at no sight (#781), so `GetDetails`
  sets `ExitsDark`: then `Exits` answers with look's no-sight line
  (`actions.NoSightLine`), and `lookRoom` leaves the exits line out when
  peering into a pitch-dark room, as the roster is, instead of "Exits: None".
  Every verb that names an exit (`go` and the bare exit word in `TryCommand`
  and `fallbackRoute`, `look`, `lock`, `unlock`, `picklock`, `shoot`)
  resolves it with `Room.FindKnownExitByName(characterOf(user), ...)` or
  `actions.FindKnownExit`: an unfound secret exit answers "You're bumping
  into walls." for a compass word and "not recognized" otherwise, exactly as
  no exit (#781, owner ruling 1). `keyring` keeps `FindExitByName`, registered
  in `internal/guards/exit_lookup_guard_test.go`.
- **Inventory**: `inventory`, `get`, `drop`, `give`, `put` - Item management
- **Quaff** (`quaff.go`, drink path unification 2026-09-28, renamed in #375
  phase 7): `Quaff` is a wrapper over `actions.Quaff`, which holds every potion
  rule (toxicity, aging, crafter scaling, the special potions) for players and
  mobs alike. Do not add a rule here:
  `internal/guards/drink_wrapper_guard_test.go` fails if this file or
  `internal/mobcommands/quaff.go` applies potion rules itself.
- **Potion age readers** (#794): `inventory`, `look`, `throw` read a carried
  potion's age through `Character.PotionAging` (a preserving bandolier's
  potion reads at peak); `salvage` and `shops.isPotionDeclining` read
  `items.Item.AgingAt`, since the potion leaves the bandolier (a preserved
  one has rotted). `sort` names each potion the Vitalis Bandolier refuses
  and why (`characters.BandolierRefusalLine`); `equip` names what a belt
  swap made it let go of (`characters.BandolierReleaseLine`, still sound);
  `get ... from bandolier`, `remove`, `equip`, `salvage` and `give` (every
  hand-in path, checked after the give) name each potion that sours as it
  leaves one (`bandolierRotLine` in `sort.go`).
- **Eat and drink** (`eat.go`, `drink.go`, #375 phase 7): one food command, two
  words. Both are wrappers over `actions.ConsumeFood`, which holds the lookup
  order and every food rule for players and mobs alike; the same guard fails if
  these files or their `internal/mobcommands` twins grow one.
- **Usage lines** write raw angle brackets (`talk <name>`); ansitags decodes
  no HTML entity (`internal/guards/html_entity_guard_test.go`, #690).
- **Carried light (lighting plan 5a)**:
  - `hood` / `unhood` (`hood.go`: `Hood`, `Unhood`, helpers `lanternHood`
    and `hoodedLight`; `lanternHood(c)` reads the worn light's hood and
    returns its refusal text without sending it, and the touch deck's Hood
    button reads it too)
    shut or open the hood of the `adjustable` light in the `Light` slot. A
    hooded record stays held and lit but sheds nothing (`Condition.Hooded`).
    `hoodedLight` sends its own refusal and tells an empty slot apart from a
    light with no hood. `Hood` takes `room.VisualSnapshot()` before setting
    `Hooded` and sends the room line with `SendTextVisualToSnapshot`, so it
    is judged by what each watcher could see just before the light went
    (#220): it reaches those who saw by the lantern and nobody who could not.
    `Unhood` takes the same snapshot before `ResetLight` and splits the room
    line by it (owner ruling 2026-10-06): a watcher who could see before
    (not `SightNone`) reads "throws back the hood", one who could not reads
    "A light flares to life, revealing <name> standing there, holding a
    lantern." Both are judged after the light is back (`SendTextVisual`,
    `SendTextVisualHidingNames`), so a watcher who still sees nothing gets
    neither and shapes read "a figure".
  - `cancel <spell>` (`cancel.go`: `Cancel`, `cancelCondition`,
    `cancelNameMatches`): an activity in progress ALWAYS wins, whatever the
    argument; only a free user reaches `cancelCondition`, which ends the first
    HELD record (held order, so deterministic) whose spec carries
    `conditions.Cancellable` and whose condition name, or a granting spell's
    id, alias or name, matches exactly or by a prefix of at least
    `cancelMinPrefix` (3) characters. A spell whose condition is not held can
    never be reached. Before a light or darkness record is removed,
    `rooms.KeepEndLineSnapshotsBeforeRemoval` keeps the room's snapshot, so
    its end line at the prune is judged by what each watcher could see just
    before it went out (#220).
  - `look` (`look.go`) tries `Character.FindItemNoun` (exact noun on a worn or
    carried item) BEFORE item matching, so `look hood` reaches the lantern's
    hood; looking at an item highlights its `ItemSpec.Nouns` before wrapping
    (`rooms.HighlightItemNouns`: only where the text is the key as written),
    and a room noun's text is lit for every looker, sneaking or not, by
    `Room.HighlightText` (3n). Both wrap directly with `messaging.WrapAnsi`
    (`#1012`), which balances open noun tags across folds and keeps
    contractions on their word. Look's header
    ("You look at ...:", for a room noun and a worn item's noun), its room
    line ("is examining ...") and `get`'s refusal name the noun by
    `rooms.NounWithTheLit`: "You look at Elgar's grave:", "You look at the
    loose stone:" (owner 2026-12-08). Each such line carries one article:
    `messaging.DropDoubledItemArticles` also drops a noun key's own article
    after "the", as a net.
    Look's order among things named alike (3n): a carried or worn item wins
    only when `Item.Name()` is named in full (`rooms.NamedExactly`); an item
    matched by a word or its short name gives way to a room noun named in
    full (`Room.NounNamedInFull`; owner 2026-12-07, "Noun in full wins", and
    "Noun wins" for a short name such as the Hooded Lantern's "lantern"), so
    a player types more of the item's name (`look hooded lantern`) to see
    their own. A floor item named in full in more than one word
    (`floorItemNamedInFull`) outranks a noun one of its words matches. The
    room nouns themselves resolve through `Room.FindLookNoun`, the resolver
    search shares. The unknown-verb nudge's `featureNamedBy` takes
    `Room.NounNamedInFull` first and then the strict `NounNamedBy`, so it
    names what look names and a sentence names nothing.
    `rooms.TrimLookFiller` (the one look trim, moved from this package in
    3n and shared with the mob look)
    drops a leading `at`, `in` or `inside` and then `the` from what a look
    names, so `look in strongbox` reads as `look strongbox`
    (a room container is tried before a room noun) and the dispatcher raises
    `look_at` on the same trimmed words (#761).

#### **Combat Commands**
- **Direct combat**: `attack`, `fire`, `throw` - Offensive actions
  (`fire` shoots a ranged weapon AND chambers the next round in the same
  action, consuming one round from a matching bundle; `shoot` is an alias.
  The player-facing `reload` is GONE -- `reload` is now admin-only, in
  `admin.reload.go`, and re-reads server data files)
- **Combat skills**: `disarm`, `tackle`, `backstab`, `recover` - Specialized combat techniques
- **Defensive**: `flee`, `aid` - Escape and assistance mechanics
- **Beast special moves (Phase 3)**: `rake`, `maul`, `pounce`, `gore`,
  `drain`, `throttle` — registered as player commands for full
  player↔mob parity, but gated at the action entry by the species'
  `beast_moves` list (`combat.SpeciesHasBeastMove`).
  Baseline humanoid players cannot use them; they are intended for beast
  mobs and future beast-mutated players. The action returns a
  `Not<Identity>` result for ineligible callers. See
  `internal/combat/context.md` "Beast Moveset (Phase 3)" for full
  gate and mechanic details.
- **Defended partial (#631)**: a special move a defence blunted but did
  not stop (it still dealt damage) narrates through `sendPartialMove`
  (`skill_move_defence.go`): every role reads the store's partial event,
  and only the defender's shortage note comes from `moveDefenceLines`. The
  defence triad narrates only a defence that stopped the move outright.
  The firebomb (`throw.go`, event `partial_hit`) follows it too. Partial
  lines name no defence: they must read true for dodge, block, parry,
  quell or defy alike (`defenceWordInPartial` in mobcommands'
  `partial_rule_test.go`). The mobcommands twin applies the same rule;
  `TestPartialMovesNarrateThroughTheRule` (mobcommands) holds every call
  site in both packages to it.

#### **Naming a creature in the dark (#454)**
Every command that names a creature in the room runs the typed name through
`actions.AimBySight` before it resolves: `attack` (a `*` wildcard needs some
sight), `target`, the melee specials (through `actions.StageMeleeTarget`),
`give` (the giver's own pet, named `pet` or by its own name, is exempt and
resolves before any room lookup; the item and recipient split admits only a
recipient `AimBySight` admits, and below full sight falls to the first split
whose item alone resolves, so a refusal never tells who is there), `show`, `consider`, `steal` and `plant`
(a refused noun may still be a container), `shadow`, `talk`, `ask`,
`party invite` and `rep`, and outside this package `follow`
(`internal/follow`, through the `follow` shell in this package) and `companion-ask` (`modules/aicompanion`). Knowingly
ungated: `look <creature>` (names one only at full sight; at shapes
`look figure` / `look 2.shape` finds a figure and reads "You can make out no
more than its shape.", `actions.LookFigure`), `sell` to a
named merchant and `buy <x> from <merc>`. A pet is named, never a shape: `ownPetNamed`
(`pet.go`) admits the player's own pet (`pet` or its name) at any sight, and
`petOwnerInSight` finds another player's pet only at full sight of a
perceived owner, so `pet <name>` (`refusal.NotHereCreatureLine` below full sight),
`get x from <pet>` and `give x <pet>` never confirm a pet in the dark.
`fire` refuses below full sight of the room it is
aimed into (`actions.ShotSight`) before any name resolves. Lines that follow
a shape name no one: `give`, `show`, `party invite` and `rep` hide each name
at its reader's sight with `messaging.HideNames` (an invitation or a report
to its recipient with `messaging.HideSpeakerNames`), and `consider`,
`steal`, `plant` and `shadow` hand their action `actions.UserActorAtSight`.
Party auto-assist skips a member who sees nothing. `share` pays the party
members in the room directly through give's gold path (`giveGoldToUser`,
which hides each name at its reader's sight), never by typing `give N gold
to @uid`, which the sight gate would refuse in the dark; membership is
already known, so no presence leaks.

#### **Skill-Based Commands**
- **Magic system**: `cast`, `enchant`, `unenchant`, `prepare` - Spellcasting mechanics
- **Stealth**: `sneak`, `picklock`, `pickpocket`, `peep` - Stealth and thievery
- **Utility skills**: `map`, `track`, `search`, `portal` - Exploration and navigation
- **Crafting**: Various skill-based creation and modification commands

#### **Economic Commands**
- **Trading**: `buy`, `sell`, `list`, `offer`, `appraise` - Commerce mechanics.
  `list` shows a living shop's secondhand shelf as a second table,
  "Secondhand goods" (`renderShelfListing` over `buildShelfRows`: the
  listed entries in shelf order, each in the lister's own view, a
  finder-view site in the guard in `internal/guards`), trims the listed cap lazily and
  saves; "nothing to sell" fires only when both tables are empty.
- **Banking**: `bank` - Financial management
- **Services**: `train` - Character development

#### **Town Justice Commands** (5.1c)
- **`fine`** (`jail.go`): Shows a jailed player their current decaying fine
  and how to pay it. Uses `justice.JailInfo` + round math to compute the
  remaining gold owed.
- **`payfine`** (`jail.go`): Deducts the current fine from the player's
  on-person gold (bank as fallback) and calls `justice.ResolveDetention`
  to immediately release them. Blocks if the player cannot cover the fine.

#### **Social and Party Commands**
- **Party system**: `party` - Group management and coordination
- **Pets**: `pet`, `tame` - Animal companion system. `pets` (`Pets`,
  `companion.go`) answers for whatever follows the player: the companion
  list (with its `dismiss` footer), else the familiar, else the
  no-companion line (#755).
- **Companions**: `companion` (`Companion`, `companion.go`; `companions` is
  its own registry key running the same function) lists, shows one, toggles
  `assist on`/`assist off`, or renames. `companionKey(c, i)` is a record's
  one identity (its index and an FNV-32a digest of the whole list's names,
  templates, kinds and live instances; auto-assist left out), with
  `companionAt` (the index a key names, ok false once the list changed) and
  `companionIndex` (the index of the record `GetCompanion` returned). The
  `dismiss` question and the deck's Companions group both use them (plan
  3b-1b).
- **Party and fights** (`party.go`, owner 2026-12-18 and 2026-12-19): a kill
  shares its loot and gold by the party as it stands then, so `party kick`,
  `promote`, `disband` and a change of `loot` are refused while `partyFights`
  (any member, in any room), and `party leave` while `fightsNow` (the member,
  or a creature charmed to them, whose damage counts as theirs). A shot that
  hurts a creature in another room starts no fight, so `noteDistantFoe` puts it
  in `Character.DistantFoes`, and the shooter counts as fighting while the
  creature lives and remembers them (`Character.RemembersDamageFrom`).
  `refuseInFight` says whose fight it is. The deck reads the same two.
  `confirmPartyDisband` asks Yes or No first, as `confirmDismiss` does, in one
  constant wording (a prompt knows a question by its text). `lootModeOf` reads
  the loot mode, `ffa` until one is set.
- **Dismiss**: `dismiss <name>` (`Dismiss`, `dismiss.go`) asks first, typed
  or on the buttons (owner 2026-12-12): `confirmDismiss` opens a
  `prompt.AskConfirm` yes/no with `dismissQuestion`'s words (what happens to
  the companion's gear, by kind and whether the creature is beside you),
  stores the `companionKey` when asked and refuses a Yes once the list
  changed; No or Enter keeps the companion. It is refused in a fight (the
  registry's fight flag is off; no question opens in a fight). It removes
  the record its name found (`Character.RemoveCompanionRecord`), so
  `dismiss 2.<name>` with twins that have no live creature removes the
  second. `dismissRefused` (a bonded companion the AI module drives) is the
  one refusal rule the command and the deck's Dismiss button share.
- **Character management**: `character`, `set`, `alias` - Character customization.
  The `set` command supports a `set arrest <surrender|resist>` subcommand
  (`cmdSetArrest` in `set.go`) that stores `characters.ArrestPolicy` on the
  character. Default is `surrender`. The `resist` policy causes guards to
  attack immediately rather than wait through the arrest grace window.
  The `set brief <on|off|auto>` subcommand (`cmdSetBrief` in `set.go`, `#777`, `#782`)
  sets `UserRecord.BriefMode` (`""` = `auto`: brief on small screens, full on
  desktop). When brief mode is active, walking into any room (`go.go` calling
  `lookWithBrief(..., user.IsBriefMode())`) omits `You head <dir>.` and `[Zone]`
  and shows the first sentence of prose via `rooms.GetDetailsBrief` plus fixtures,
  signs, roster, floor items, and exits; explicit `look` always shows full prose
  and `[Zone]`.
  The `set tips <on|off|auto>` subcommand (`cmdSetTips` in `set.go`, `#782`;
  bare `set tips` toggles `!user.TipsInScrollback()`) controls periodic tips
  (`auto` routes tips to Comms/Broadcasts only on compact small-screen web
  clients without repeating them in scrollback).
  The `set combatverbosity <full|medium|light|auto>` subcommand sets
  `UserRecord.CombatVerbosity` (persisted in the user YAML; `""`/`auto`
  defaults to `light` on small screens and `full` on desktop, `#777`). `full`
  persists explicitly so phone players can override the small-screen default;
  `medium` shows landed hits only (dodge/parry/block lines suppressed); `light`
  replaces per-swing lines with one compact summary per round. The viewer's
  floor rules (deaths, position-changing moves, and blows directed at the
  viewer) always pass regardless of setting; spectated fights render one step
  quieter than the viewer's own setting.

#### **Administrative Commands** (Admin-only)
- **World building**: `room`, `build`, `zone` - Environment creation and modification
- **Entity management**: `mob`, `item`, `spawn` - Game object manipulation
- **Server management**: `server`, `reload`, `teleport` - System administration
- **Player management**: `grant`, `modify`, `mute`, `deafen` - Player administration
- **Combat analytics**: `combatstats` - Combat analytics dashboard — view, filter, reset, export combat event data

### Command Processing Features

#### **Input Parsing and Validation**
- **Argument parsing**: Sophisticated parsing with quote respect for complex arguments
- **Target resolution**: Finding players, mobs, and objects by name or partial match
- **State validation**: Checking combat status, conditions, and other restrictions

#### **Permission and Security**
- **Role-based access**: Admin commands restricted by user permissions.
  `mayRunAdminCommand` is the one gate: `TryCommand`, `isKnownCommandLine`,
  the help index and admin help all ask it. A role reaches an admin command
  through the command's own key or a parent (`users.RoleKeyCovers`), or
  through a key below it only for a command in `subKeyGatedCommands`
  (`item`, `mob`, `modify`, `room`, `spell`, `teleport`), whose handlers
  check a sub-key on every path that acts. Add a command there only after
  checking that of its handler.
- **Rank rules**: `teleport <player> ...` needs `teleport.other` to move
  anyone but the caller (no shipped role holds it); `modify role` goes
  through `roleChangeRefusal` (only an admin grants admin, an admin's role
  is never changed there, nobody changes their own role except down to
  user); `command` refuses an admin target unless the issuer is an admin.
- **State restrictions**: Commands blocked when downed, in combat, or affected by conditions
- **Cooldown management**: Time-based restrictions on command usage

#### **Event Integration**
- **Event flags**: Commands can be executed secretly or with special modifiers
- **Event emission**: Commands trigger events for logging and system integration
- **Combat integration**: Commands interact with combat state and aggro systems

### Skill Integration

#### **Skill-Based Commands** (`skill.*.go` files)
- **Cast system**: Magic spell casting with proficiency scaling
- **Brawling skills**: Physical combat techniques (disarm, tackle, throw)
- **Utility skills**: Map creation, portal magic, inspection abilities
- **Protection skills**: Aid and defensive capabilities
- **Search skill**: Discovery of hidden objects, containers, exits, and creatures

#### **Skill Validation**
- **Level requirements**: Commands check character skill levels
- **Proficiency effects**: Higher skill levels improve command effectiveness
- **Training integration**: Skills can be improved through use and training

### Administrative System

#### **World Management**
- **Room editing**: Comprehensive room modification capabilities
- **Zone management**: Creating and managing game world zones (note: `zone set autoscale` was removed in Phase 21; mob difficulty is now per-mob via `statpool`)
- **Spawn control**: Managing mob and item spawning. `room set spawninfo
  clear` and `room copy spawninfo` (`admin.room.dispatcher.go`) first ask
  `refusesSpawnChange`, which refuses a change that would leave a quest step
  with no destination (`questengine.SpawnChangeFindings`); boot refuses such
  a step, so the saved change would stop the next restart.

#### **Player Administration**
- **Character modification**: Changing player stats, levels, and properties
- **Punishment system**: Muting, deafening, and other disciplinary actions
- **Server monitoring**: System status and performance monitoring

#### **Mutation earn** (`admin.earnmutation.go`, #680)
- `EarnMutation` handles `earnmutation [player]`: it spends one earned mutation
  event through `actions.EarnMutation`, the same function the combat round
  tick calls, without waiting for progress to fill. With no player it acts on
  the admin. It then calls `Character.Validate` (the round tick's end-of-round
  validate does not run for an admin command) and reports the mutation and
  rank gained, or that nothing fit and progress was kept. The command is not
  called `mutate`: that is a player help alias for the mutations page, and
  player topics win over admin help pages. `help earnmutation` shows the
  `admincommands/help/command.earnmutation` page.

#### **Bauble catalog** (`admin.bauble.go`, docs/baubles)
- `bauble status | stats | list | show | prompt | spawn | edit | regen |
  retire | restore | window`. Every subcommand that takes a record accepts a
  catalog id or the name of a bauble in the admin's pack or on the floor,
  matched as a player's `get` would match it (`resolveBaubleArg`).
- `edit` splits target from text at the first field word, so
  `bauble edit small doll name Rag Doll` works.
- Edits, retire and restore reach every copy of the bauble in the world at
  once, because items read their text from the catalog.
- `regen` and `spawn` run in the background through `internal/actions`
  (`RegenerateBauble`, `StartBaubleFind`); the admin is told when they finish.
- `bauble status` ends with a `Sweep:` line (`baubleSweepLine`) from
  `baubles.LastSweep()`: not run yet, failed with its error (nothing
  pruned), catalog empty, or records, still held, pruned, files read and
  parsed, disk time, mud-lock hold time, and the interval
  (`Balance.BaubleSweepHours`); a shard write that failed adds how many and
  that shard's records are unpruned (`SweepStatus.ShardErrors`).

#### **Looking at the floor** (`look.go`)
- `look <item>` falls back to items on the floor as its LAST branch, after
  exits, nouns, creatures and corpses, so it never shadows them. A bauble
  left lying (a household's, or its finder could not carry it) is looked at
  this way: "on the bookshelf" instead of "on the ground", and a household's
  adds "It belongs to this household. Taking it would be theft."
- The ground listing appends `BaubleSpotSuffix()`: "a Small Doll (on the
  bookshelf)". The floor list groups by `items.Stacks` (the one stacking rule
  the pack and the panel use) and shows its marks through `markedListName`,
  so a quest copy or a differently made batch is listed apart.
- A finder-only bauble (unmoderated player-key text) reads as "Trinket" to
  everyone but its finder. `inventory`, `look` (a carried or floor item,
  and the room's floor and stash listing) and the bauble `appraise` ask for
  the reader's own view (`DisplayNameFor`, `NameFor`, `LongDescriptionFor`,
  `GetSpecFor`, `baubles.Record.MaterialFor`); every room line and every
  other command keeps the viewer-agnostic name. `bauble show` prints
  `player key`, `moderated` and `finder only`; `bauble list [n]
  [playerkey|unmoderated|finderonly]` filters.

#### **Household baubles** (`get.go`, `skill.skullduggery.steal.go`)
- `get` never takes a bauble that belongs to this room's household
  (`Item.BaubleBelongsTo`), so no pickup can start a crime by accident. An
  explicit `get <name>` is refused by the shared floor pickup
  (`actions.GetItemFromFloor` returns `actions.ErrHouseholdBauble` for every
  taker, mobs included), and `get` words it: "The X belongs to this household.
  To take it anyway, steal <word>.", before anything that would end the player's
  hiding; `get all`, `get all <name>` and `get all.<name>` skip
  it with "You leave the X: it belongs to this household. To take it anyway,
  steal <word>." (`leaveHouseholdBauble`), once each, and go on to take
  everything else the name matches (`takeableOnFloor`: the floor without
  this room's household baubles), so one protected trinket never stops the
  sweep. `stealWord` is the bauble's keyword, or `trinket`.
- Taking one is `steal <name>`: `parseStealArgs` falls back to
  `householdBaubleNamed` (a household bauble on this room's floor) when no
  creature or container matches and the thief can see the floor
  (`actions.TooDarkToGet` false, as for fixtures; in the dark a bauble that
  is there answers as a name that is not, #553), and hands it to `actions.Steal` as
  `StealOptions.HouseholdItem` (the steal checks; see
  `internal/actions/context.md`).

#### **Screen reader and newcomer combat text**

`cmdSetScreenReader` (`set.go`) takes `on`, `off` or nothing (toggle); turning
on goes through `(*users.UserRecord).TurnOnScreenReader`. `newcomerCombatVerbosity` in
`start.go` picks the combat text level the newcomer route starts at: medium,
except light for a screen reader user.

`parseOnOff(args, current)` (`set.go`) is the one reader of a setting's on/off
word: none toggles, `on` and `off` set, any other word is refused. It is shared
by `cmdSetScreenReader` and `cmdSetFollowers`.

#### **The Followers setting** (`set.go`, follow plan F3b)

`set followers on|off` (a bare `set followers` toggles) is `cmdSetFollowers`,
the only writer of `characters.Character.FollowersOff`. The same state prints
"Followers are already ON." or "OFF." and changes nothing; a change prints
"Followers toggled ON." or "OFF.", queues `events.UserSettingChanged` and calls
`follow.FollowersSet(user)`, which sends the lines to the player's party and
followers. The `set` screen shows a `followers` row (after `tips`) read
through `FollowersAreOff`. The party join and leader change sites in
`party.go` (`cmdPartyAccept`, `cmdPartyLeave`, `cmdPartyKick`,
`cmdPartyPromote`) call `follow.PartyJoined` or `follow.PartyLeaderChanged`;
a fork guard keeps it so. Tests: `follow_setting_test.go`. See
`internal/follow/context.md`, "Followers".

### Special Features

#### **Command Suggestions**
- **Fuzzy matching**: Suggesting similar commands for typos
- **Context-aware help**: Relevant command suggestions based on situation
- **Admin filtering**: Different suggestions for admin vs regular users

#### **Completed quests** (`quests_completed.go`; web client base plan 7)
- `CompletedQuestIds(c, lookup)` returns the quest ids `c` has finished for
  good, sorted, for the web client's Completed tab: a quest whose progress is
  at `end`, plus a repeatable at its repeat cap with no run in progress. A
  shelved quest and a secret quest are left out, as `quests all` leaves them
  out; a repeatable that can be taken again belongs to the Repeat tab
  (`finishedRepeatQuests` in `modules/gmcp`). `modules/gmcp` turns the ids into
  `done` rows (`completedQuestRows`).
- `quests all` was not rewritten onto the helper. `TestCompletedQuestIds_MatchesQuestsAll`
  holds the two together: it reads `quests all`'s own row builders
  (`activeQuestRecord`, `finishedRepeatRows`) and fails if the helper's set
  differs.

#### **NPC conversation** (`talk.go`, `ask.go`, `give.go`; #375 phase 1)
- **talk**: `Talk` parses `talk [to] <npc>`, aims the name by sight
  (`actions.AimBySight`), refuses a player target and a sleeping NPC, then
  hands the rest to `conversation.Talk`: the opener as speech and the
  private topic menu. `conversation.Talk` refuses an NPC the player cannot
  see by name (a figure aimed at in the dark) before anyone speaks.
- **ask**: chat with the player's own charmed follower or a bonded AI
  companion only (R13): `companionai.RouteAsk` with the `to`/`about` words
  stripped, else a blank stare for the player's own unbonded follower. Every
  other NPC, including another player's bonded companion the module does not
  claim, gets one private redirect to `talk` (`redirectToTalk`, which repeats
  the name as typed). No LLM call and no topic handling (R4).
- **give** to an NPC: `conversation.Give` runs first, before the quest
  engine and before any transfer (R8). A topic wanting the item plays as if
  chosen from the menu and takes the named instance; a wanted item with no
  eligible topic is handed back (the mob's tree may say why, crediting
  nothing). Only an item no topic wants takes the ordinary give path
  (quest engine notify, transfer, `player_give`). The item is looked up in the
  backpack, an NPC being asked first so a shared word reaches the item it wants
  wherever another lies in the pack (`backpackItemForGive`, the name alone when
  it fits nothing wanted), and in the bandolier only when a topic on the named NPC wants it
  (`bandolierItemForTopic`, the oldest wanted match) or when the target refuses
  first, by sight or by not being there, so a held potion reads the refusal a
  backpack item reads (`bandolierItemForGive`). An ordinary give to a player, a
  pet or an NPC wanting nothing stays backpack only.
- **Quest gear** (#940, owner ruling 2026-11-22): a quest-given copy
  (`items.Item.IsQuestGiven`) fades through `actions.VanishQuestGiven` on
  every way out here: drop, give to another player, put, stash, `storage
  add`, `stow`, mail (the mail goes without it), guild donate, and a take
  from a pet that cannot hold it back. Every way out finds its item with
  the let-go lookups (`characters.FindInBackpackToLetGo`), so an ordinary
  copy of the same item goes first. Given to an NPC that is not the giver's
  own companion (any NPC, or another player's charmed mob),
  `giveQuestGearToNPC` sets it in the NPC's hands for a `player_give` tree
  handler, which behaves as for any gift; otherwise the NPC considers it and
  hands it back ("X hands back the Y." to the giver, "X hands the Y back." to
  the room), and no ownership, gain or gift event is raised. Another
  player's pet, or the giver's own pet with no room, hands it back the same
  way. Only the giver's own charmed mob or own pet keeps it. `look` adds
  `actions.QuestGearLookLine` under it and `inventory` lists it on its own
  row marked "(quest gear)" (`questGearListName`). `salvage` and `appraise`,
  which name their item through `FindItem`, take a bought copy first
  (`boughtCopyFirst`); salvaging a quest copy destroys it at once with
  nothing recovered, and appraising one is refused before the fee with
  `actions.SellTellQuestGiven`. A tree that hands quest gear back with
  `return_item` raises no gift (`carriesCopy`).
- **PlayerState**: `conversation.PlayerState(user)` builds the
  `dialogue.PlayerState` callbacks (`HasQuest`, `HasItem`, `RemoveItem`,
  `GiveQuest`, `GiveItem`, ...). `GiveItem` returns whether the item
  actually reached the player (false when `StoreItem` refuses over carry
  capacity, or on an invalid item id), and the dialogue engine then
  withholds the topic's other effects, including `grantsQuest` (2026-08-03
  soft-lock fix). `grantsQuest` fires `events.Quest`; the quest event
  handler processes rewards.

#### **Scripting Integration**
- **JavaScript exposure**: Commands can be called from game scripts
- **Function export**: Command functions available to scripting system
- **Event-driven execution**: Commands can be triggered by game events

#### **Alias System**
- **Custom shortcuts**: Players can create command aliases
- **Macro support**: Complex command sequences through aliases
- **Personal customization**: Per-character alias storage
- **Web panel sync**: `cmdSetMacro` (`set.go`) and `Alias` (`alias.go`)
  emit `events.AutomationChanged{UserId}` after every macro or alias
  change so the `gmcp.Automation` module immediately re-pushes
  `Char.Automation` and the web automation panel stays in sync.
- **Touch presses skip player aliases** (#779): `commandAliasFor(user,
  flags)` is the alias lookup `TryCommand` expands with; a line carrying
  `events.CmdButton` gets none, so a player's alias named like a button's
  verb never runs from a tap (system aliases still apply).
  `isKnownButtonLine` is the guards' twin of `isKnownCommandLine`; both call
  `knownLine`. Guards 1 and 6 of the touch arc live in
  `button_roundtrip_test.go` and `button_home_guard_test.go`.
- **Module commands in the help-file completeness scan:** a module that
  registers its player commands from a table (the AI companion) is read
  through `ModulePlayerCommandNames`, which
  `helpfile_completeness_ext_test.go` fills from
  `aicompanion.PlayerCommandNames` (an external test package, since the
  module imports `usercommands`); `moduleComputedNameCall` spots a
  registration whose name is not a string literal and demands such an entry.

#### **Interaction verbs: look and search (`usercommands.go`, `skill.search.go`; #375 phase 3a)**
Look and search are the only two verbs that work on a room feature (owner
ruling). Each has its own quest event since the #375 closing step. The
dispatcher raises `quests.EventLookAt` (`look_at`) for look, with its aliases
l, examine and exam expanded to it, through `notifyRoomFeature` (matched on
the template room, so an instance room fires); `read` raises it itself when
nothing carried matches. `skill.search.go` raises `quests.EventSearchAt`
(`search_at`) after the search ran: once for a resolved `search <feature>`, and once per
quest search spot a plain search turned up (`questSearchSpots`, which asks the
engine's `SearchFeatures` and `WouldFire`, so a spot of a quest the player is
not on is never rolled). A search needs sight (owner ruling 2026-11-02):
when `messaging.ParticipantSight(user.Character, room)` is `SightNone` (the
decision `look` refuses on, so night vision and infravision count) `Search`
rolls no quest spot, raises neither `search_at` nor the `search` command
event, and, only when `questSearchStep` or a spot would have fired (the engine's
dry run) and the search turned up nothing else, prints `searchTooDarkLine`
("It is too dark to make anything out.") with no "You find nothing of
interest." beside it. The dry run is true whenever a search here would have
moved a step or found a spot, which includes a quest that a search itself starts
(quest 18 at room 4050 has `missing` and no `has`; quest 76's `stone` spot needs
only `missing_item`), so such a player is told too. A blinded searcher in a lit
room reads look's "You can't see anything!" instead, since a light would not
help (`actions.ResolveLook` and `noSightRefusal`, #364). A player for whom
nothing would have fired reads the ordinary search output. The existing search
rolls are untouched.
`guards/quest_search_light_guard_test.go` holds that every shipped quest search
room is seen by a bare torch bearer at every sampled hour. Any other word typed at a feature
("pry floorboard") falls through the registry, emote, spell and go attempts
to `featureNamedBy`, which sends `InteractNudgeText(noun)` ("Try look X or
search X.") on `CategoryUsage` instead of "not recognized". Say, whisper,
help and get raise nothing.

#### **Movement (`go.go`, movement parity 4b)**

`Go` is now a thin wrapper: it keeps the lock gate (pick, key ring, backpack
key; the quick pick needs lockpicks and the combination at the exit lock's
current rotation, `characters.HasKey`), the quest gate (`actions.QuestGateRefuses`: the quest engine's `room_gate`
triggers, right after the lock gate, so a refused step prints no departure
line, costs nothing and never arrives; #558), the narration, and the
exit-message requeue, but the step's price and
the hidden-detection contests moved to `internal/actions/move.go` (see that
package's "Movement" section for the mechanism). The charge
(`actions.ChargeMove`) now runs AFTER the lock gate and after the
exit-message requeue, not before — before this slice it ran first, so
walking into a locked door or triggering an exit message cost a step;
**a locked door now costs nothing.** Detection (a sneaking mover spotted, or
the mover spotting a hidden occupant) runs through `actions.EntryDetection`
instead of `go.go`'s own inline rolls; the rare Search-training call
(`actions.TrainSearchOnMove`) still fires from here, inside the
`rooms.MoveToRoom` success branch. `move_wrapper_guard_test.go` (internal/guards)
fails if this file prices or detects a step itself again. The departure line
("X leaves to the north.") is judged by the room before the move: `Go` takes
`room.VisualSnapshot()` just before `rooms.MoveToRoom` and sends with
`SendTextVisualWithAudioToSnapshot`, so a mover is seen leaving by the light
they carry out (#456, owner ruling 2026-10-09). Arrival lines are judged
after the move: `Go` takes `destRoom.VisualSnapshot()` once (`arriveSnap`)
and sends them with `SendTextVisualWithAudioToSnapshot`. Beside each line
`actions.LearnSecretExitWatching` teaches the players who read it the secret
exit it names, judging players by the snapshot that line was sent against
(`departSnap`, `arriveSnap`). NPC onlookers are judged by a
`MobVisualSnapshot` of the same room, taken only when the exit is secret
(`Room.IsSecretExit`) and the line is sent (no sneak): beside `departSnap`
for the leave line, right after the send for the arrive line (#781 ruling
14).

Owner ruling 15 (seen use teaches) hooks `actions.LearnSecretExitWatchingNow`
beside the other room lines that name a secret exit because someone used it:
`unlockExit` (go's three unlock paths), `unlock`, `lock` and `picklock` (both
"picks the <exit> lock" lines and "tries to pick"), the two `look` peer lines
and `lookRoom`'s "is looking into the room from the <exit>" in the far room
(the one peering is not in that room and learns nothing), and `shoot`'s
`fire_depart` and `arrival_known_*` lines (the target, left out of the
arrival line, is skipped). An onlooker learns the exit only: the lock's
sequence stays on the picker's keyring. Tests:
`seen_use_secret_exit_test.go`.

Dark marks (#781 owner ruling 4): in the dark (`messaging.ParticipantSight`
is `SightNone`), a T direction that answers "You're bumping into walls." or
the locked line is recorded as a dark mark, `buttons.MarkWall` or
`buttons.MarkLocked`, through `noteDarkTry` and `buttons.RecordDarkMark`.
Typed and tapped tries both run `Go`, so both mark. A new mark queues
`events.RoomExitsChanged` so `Room.Info` goes out at once. A guess at a
secret exit the player has not found never reaches the locked line
(`actions.FindKnownExit` hides it), so it marks a wall exactly as no exit
does, locked or not. Tests: `TestGo_DarkTriesLeaveMarks` and
`TestGo_ADarkGuessAtAnUnfoundSecretExitMarksAWall` in
`go_secret_exit_test.go`.

The Void (room -1) has one exit, `start` (`voidStartExit`, plan 3b-0b). Once
`Go` has found it there, it returns `Start` instead of moving, so typed
`start` (which `TryCommand`'s exit rewrite turns into `go start`), `go start`
and the deck's Other exits button all begin the game, and every onboarding
answer, re-run as `start <answer>`, comes back through the same path. A
`start` exit in any other room is an ordinary move. Tests: `void_start_test.go`.

`Go` expands a direction alias (`keywords.TryDirectionAlias`, `w` to `west`)
before anything else, so `go w` answers as typing `w` does (`TryCommand`
expands it through `actions.ExpandAliases`): the bump line, `Room.WrongDir`
and the dark mark. Any other word, a named exit (`go gate`) or a temporary
one (`go portal`), comes back unchanged. Tests:
`TestTryCommand_ATypedDirectionAliasInTheDarkMarksAWall`,
`TestGo_ADirectionAliasBumpsAndMarksAsTypingItDoes`,
`TestGo_NamedAndTemporaryExitsAreUnchangedByAliasExpansion`.

### Quest log actions (`questlog.go`, `quests.go`; #375 phase 5)

`questlog.go` holds the shared bodies for the `quests` command and the web
panel (GMCP `Char.Quests.Abandon` and `Char.Quests.Focus`). Both call these
functions; do not reimplement them.

- `AbandonQuest(user, questId) (ok bool, line string)`: refuses a quest not
  active, finished or secret ("You have no quest called that.") and one that
  is not `Abandonable` ("Nobody would take this back from you. It has to be
  finished.");
  otherwise `Character.ShelveQuest`, and queues a `MarkerOnly` `events.Quest`
  whose listeners re-send `Char.Quests` and refresh NPC markers.
- `FocusQuest(user, questId) bool`: active and not secret, sets `LastQuestId`.
  The caller re-sends `Char.Quests`.
- `Abandonable(c, questId) bool`: active, unfinished, not secret and
  `dialogue.Resumable` (some offer can show again while it is shelved; an
  offer hidden by another quest's token, like quest 88's, cannot), and its
  `-start` is not granted automatically (owner ruling 6: a quest trigger or
  behaviour tree that grants it would take it back up without the player
  choosing to; quest 30 was the instance until #375 phase 7 removed its automatic starts).
  The GMCP `abandonable` field calls it.
- `SetAutoStarted(questIds)` replaces that automatic set; the offer index
  door in `main_quests.go` sets it at boot (and on a reload) from
  `questloop.AutoStarts`. It lives here, not in the dialogue offer index,
  because it is abandon policy, not a fact about offers: `dialogue.Resumable`
  keeps meaning "an offer can show again". `SetAutoStartedForTest` returns a
  restore func.
- `QuestGiver(questId) string`: every resuming NPC's name (else every
  offering NPC's), deduplicated, in mob id order, joined with `util.JoinOr`
  ("A or B", "A, B or C"); "the one who gave it to you" when none has a name.
- `SendQuestLogLine(user, ok, line)`: sends the reply, wrapped to the reader's
  width with `messaging.WrapAnsi` because `CategorySystem` is never wrapped.

`quests.go`: `quests abandon <name>` and `quests focus <name>` (`questsSubcommand`
splits them from the list's own `all` / `all+`); `findActiveQuest(user, name)
(id int, ambiguous bool)` matches the name with `util.FindMatchIn` over the
sorted names of active, unfinished, non-secret quests: a full match wins, a
partial match wins only when it is the one name that fits; several partial
fits report ambiguous and `Quests` replies "More than one quest matches that.
Type more of its name." (a numbered search such as `2.the` is taken as typed).
`quests all` lists set-aside quests after the active ones (`shelvedRows`) with
"Set aside. Talk to <giver> to take it up again." and no bar; plain `quests`
does not show them.

### Narrow forms of the character screens (web client base plan 3b)

`character/quests` gets a `questsScreen`. A `questRecord`'s percentage and
bar are set only by `withProgress(done)`, which keeps the completion too, so
the 30-column form draws the same bar 20 cells wide (`BarFullAt`,
`BarEmptyAt`; a set-aside row has no bar at any width) and it never
disagrees with the percentage. `TestQuestProgressHasOneSource` fails any
other code in the package that sets those fields. `character/title` gets a `titleScreen` of `statBar`s. `companion.go`
lays out its own narrow forms (`companionList`, `companionDetail`): the
80-column screen goes to any reader it fits (`screenFormWidth` measures
it), else the form drawn to 42 columns from 42 up or to 30 below 42, picked
by band without measuring the form (`narrow_layout.go`, shared with the plan
3b-3 Go screens below; `templates.Process`, which measures each form, may
give a 40 or 41 column reader the 42 form instead) and laid out by
`messaging.PackUnits`. Every heading in a companion form sits on a rule the
full form width (`companionRule`); a heading too long for that goes on its
own line or lines with a full-width rule under it. `narrow_forms_test.go` renders conditions, quests, title
and companion at 30, 42 and 80 and pins their 80-column output to goldens
recorded from master (`testdata/narrow_forms_80/`, `-update-narrow-forms`).
The other character screens are held in `internal/guards`
(`character_screens_test.go`), as are the looking-at-things screens of plan
3b-2 (`looking_screens_test.go`). `room_view_forms_test.go` runs `lookRoom`
for a telnet reader at 30, 42 and 80 columns: the minimap goes above the
prose at 42 and below, each alert sits between two rules the full screen
width, and the 80-column view is pinned (`room_view.golden`, recorded on the
branch because the owner ruled the alerts' change at 80).

### Tables (plan 3b-3, ruling 6)

The tables go through `tables/generic` (`tables/shoplist` for `list`), whose
narrow forms are a plain-column one and a two-line one. Each command names
the column that leads an item of the two-line form with
`templates.TemplateTable.WithLead`: `history` the Log, `spells` the Name,
`keyring` Where (the exit or container the lock is on), `online` the Name
(second in the admin view), and `renderShopTable` what is for sale when the
section's first column is Qty. `party` already leads with its Name, and
`killstats`, `alias`, the alt list and the admin tables keep their first
column. `table_leads_test.go` runs each through its real command at 30, 42
and 80 with data as wide as play makes it, and pins the bordered and
plain-column forms, and killstats and a lead-less table at every width, to
goldens recorded from master (`testdata/narrow_forms_80/tables_*.golden`).

### Narrow forms of the Go-built screens (plan 3b-3)

`narrow_layout.go` holds `screenFormWidth` (0 when the 80-column lines fit
the reader, else `users.NarrowFormWidth`; it measures the 80-column lines,
so only for a screen a player asks for) and `measuredFormLines` (the 42 form
where all its lines fit the reader, else the `NarrowFormWidth` one, as
`templates.Process` picks; the guild roster uses it). The fixed form widths live in `internal/users`
(`wrapwidth.go`) so the scan screen in `internal/actions` shares them:
`users.NarrowFormWidth` (42, or 30 below that) and `users.RedrawnFormWidth`
(80 at 80 and wider, else `NarrowFormWidth`, for a screen whose 80-column
layout was itself redrawn). They lay out with
`messaging.PackUnits` (moved there from `narrow_layout.go` so the two-line
table form shares it), which breaks lines only between whole units and
splits a unit too wide for its indent at a space, keeping the indent
(ruling 3). A spaceless piece wider than the whole line (a 40-letter guild
name, a link in a macro) breaks at the edge; a character name, which the
caller lists in `PackUnits`' `names` (guild roster and list, scan), never
does: a legacy one runs past on its own line at its indent (ruling 8).

- **Craft** (`craft_rows.go`): `craft list` and the bare `craft` view build a
  `craftRow` per recipe (`newCraftRow`) and lay it out with `craftRowLines` at
  `users.RedrawnFormWidth`. At 80 the row is the status, the name padded to 26 and
  the ingredients, then a line under the name with the reason and
  `[station], speed` (the drawn 80 redesign, so 80 is not master's); at 42
  `[X] Name:` and the ingredients and station on lines under the name; at 30
  those lines sit 2 in from the row (ruling 9). `craftFooterLines` keeps the
  closing "Overall recipe knowledge:" line whole where it fits.
  `craft_screens_test.go` holds the rows to the drawings and fits every
  shipped recipe (read from the YAML, with its longest reason) at 30, 42, 60
  and 80.
- **Guild** (`guild.go`): the roster (`guildInfo`) keeps each 80-column line
  where it fits the reader (so 80 is master's, `guild_roster.golden`); a
  heading that does not fit puts the name on a line of its own and the tag
  and count under it, and a member line that does not fit puts the rank title
  after the unpadded name or under it. Both narrow forms are picked by
  `measuredFormLines` (`narrow_layout.go`), which measures as
  `templates.Process` does: the 42 form where it fits the reader, so a 40
  or 41 column reader keeps a 40-letter guild name whole. `guild list` packs each guild into
  units (tag, `Name:`, count, `led by`, leader) at `users.RedrawnFormWidth`, the
  rest indented 4, which at 80 is master's line wherever that fit. A 28-letter
  name at the indent of 4 on a 30 screen has no space to split at, so
  `messaging.PackUnits` pulls it left to end at the edge. `go_screens_test.go` holds
  both to the drawings and fits them at 30, 42, 60 and 80.
- **MOTD** (`motd.go`): `motdBox` draws the double-line box at 80 columns and
  wider, exactly as master did (`motd.golden`). Below 80, or when a word is
  wider than the box, it draws `motdRuled`: `═` rules the form's width, the
  title (spaced where it fits, `.:  MESSAGE OF THE DAY` below), the text at
  indent 2 (1 at 30), and no corners or side bars (ruling 1). The form is
  42 wide from 42 to 79 columns and 30 below, as a template's forms are
  picked. `motdrestyle.js` matches only the box, so the web client shows the
  ruled form as sent. Tested with the shipped MOTD read
  from `_datafiles/config.yaml`. `motdFor` picks what a reader gets: the box
  for most, and for a screen reader account plain words ("Message of the
  day." and the text), since the box sides and spaced title read badly aloud.
- **Achievements** (`achievements.go`): `achievementsScreen` builds the list
  from `achievementEntry` rows at `users.RedrawnFormWidth`; a line that fits
  is master's (`achievements.golden`), a row that does not
  (`achievementRowLines`) packs `[x] Name (points):` whole and the
  description's words at 2, continuing at 4. A locked row is grey on every
  line, its progress hint two spaces after the text or on a line of its own.
- **Macros** (`macros.go`): a command that does not fit the form
  (`users.RedrawnFormWidth`; the 80 layout is a redesign) breaks between
  words, continuing 2 past its letter: key at 2 and commands at 6 at 80 and
  42, at 1 and 3 at 30. A line that fits is master's (`macros.golden`).
- **Channels** (`channel.go`): a heading wider than the reader breaks
  between words at `users.NarrowFormWidth`, continuing 2 in.
- **`skills extra`** (`skills.go`): the cooldowns being tracked, sorted, each
  by its display name (`cooldownsForDisplay`) with its time in words
  (`templates.DurationQuality`), never a round count; the time drops under
  the name, 3 in, when the row is wider than the reader.
- **Container recipes in `look`** (`look.go`): `containerRecipeLines` lays out
  each recipe (`containerRecipeInput` per input, in the recipe's order;
  recipes by output id) at `users.RedrawnFormWidth`: lead at 4 and inputs at
  8 at 80, 2 and 4 at 42, 1 and 2 at 30, each line continuing 2 past its
  start. The output reads `To receive a Fair Copy...`
  (`items.ArticlePrefix`, `MidSentenceName`).

`list_screens_test.go` holds these five to the approved drawings
(`testdata/drawings_3b3/`) and to their goldens.

### The map and lockpicking fit the reader (web client base plan 5)

The web game window cannot scroll sideways, so no screen is exempt from
fitting (owner ruling 2026-11-12).

- **`map`** (`skill.map.go`). `mapSizeForReader(skillLevel, wide, screenWidth,
  screenHeight, wrap)` returns the map's width, height and whether the
  reader is narrow. Under 80 columns (`wrap < users.MaxAutoWrapWidth`) the map
  is the reader's whole width, at least `users.MinWrapWidth`, and
  `standardMapHeight` rows; `map wide` cannot be wider than the screen there.
  At 80 and over it is `mapSizeFor` as before (standard 65 by 21, `map wide`
  at `wideMapLevel` filling the screen less `mapBorderWidth`). `Map` reads
  `user.WrapWidth()` once, and a narrow reader's map renders through
  `templates.ProcessForWidth("maps/map", ...)` at `users.RedrawnFormWidth(wrap)`,
  which picks `maps/map.w42.template` or `maps/map.w30.template`: a title, a
  rule, the map lines, a rule and the legend, with no rope frame. Anyone else
  gets the framed base, even a telnet `map wide` wider than 80.
  `skill.map_narrow_test.go` holds the sizes (`TestMapSizeForReader`) and the
  renders at every width (`TestMapRendersFitEveryWidth`).
- **Lockpicking** (`picklock.go`). `GetLockRender(sequence, entered,
  viewingUserId)` reads the viewer's `WrapWidth()` and screen-reader setting
  and calls `lockRenderAt(sequence, entered, width, screenReader)`, which draws
  the lock as one table of as many steps as fit, then the next. A row holds
  `lockStepsPerRow(width)` = `(width-3)/8` steps (the template's 2-space
  indent, 8 columns a step and the closing rule): 9 at 80, 4 at 42, 3 at 30.
  A lock of 10 steps used to be 83 columns wide on a desktop. A lock in more
  than one row titles each row "Lock steps A to B:" ("Lock step N:" for a
  row of one); an empty lock keeps one titled, empty table. `picklock_render_test.go` holds every lock of 2 to 32
  steps to every width and checks no step is lost.

`start` gives a character still carrying its placeholder name its username,
checked by `users.ValidateActorName` with the user's own id excluded (an
online user's username is in the username list) and `SkipMaxLength`: a
username longer than today's `NameSizeMax` (28 since plan 3b-3, was 32) is
kept when the length is its only fault. A username failing any other check
(banned, a mob's name, another player's) is not set, and the placeholder
stays.

## Follow and party walking (follow unification F1a)

`follow.go` is a shell: `Follow` calls `follow.FollowUser`. Go's own party
follow loop is gone. When a party leader or a followed player walks,
`internal/follow`'s `OnRoomChange` queues each follower's step through
`dispatchStep`, with `events.CmdFollowStep`, plus `events.CmdPartyStep` for a
party member. `Go` reads `CmdPartyStep` to print "You follow the party
leader." only once the step has passed every check, and calls
`follow.StepRefused` when a step ends without moving. F2a: `Go`'s charmed
loop is gone; a hired helper (kind charmed) walks on the same step as a party
member. Admin teleport's loop that carried a member's charmed helpers is gone
too (a teleport steps no one). The test pump for the whole chain is
`pump` in `follow_engine_test.go`.

F1b: `Go` asks `actions.PlayerMoveBlock` once for every mover refusal (fight,
quest lock, NoMovement, dead, exhausted) and prints the refusal; it no longer
tests them itself. A move refused for one of those mover states no longer
interrupts crafting or salvaging; an exit-side refusal (a locked door, a
quest gate, the charge's own exhausted refusal) still does. The follow engine asks the same predicate silently for its catch-up
(`internal/follow/catchup.go`).

## Message categories (messaging M7 slice 4, #371)

`CategorySystem` keeps reports, tables, help and confirmations of the acting
player's own action. Everything else has its own category:

- Staff output of an admin-only command (`admin.*.go`, `ban.go`, `boot.go`,
  `unban.go`, `petitions.go`) rides `messaging.CategoryAdmin`, its refusals
  included. The exceptions are the lines a non-staff player can reach in
  `admin.bounty.go` and `admin.reload.go`, which are player commands: those
  ride `CategoryRefusal`, and the bounty player reports stay on System.
- Usage lines and `*Usage(user)` blocks ride `CategoryUsage`.
- Party and guild membership notices to other members ride `CategoryGroup`;
  party chat, guild chat and `report` ride `CategoryBroadcast`.
- A notice to the target of a staff action rides `CategoryWarning`.
  `admin.skillset.go` picks it with the `skillNoticeCat` variable: it starts
  as `CategoryAdmin` and becomes `CategoryWarning` under the condition shown
  in the file (the target is someone else).
- Guards in `internal/guards`: `admin_category_guard_test.go`, `usage_category_guard_test.go`,
  `system_recipient_guard_test.go`, `system_subject_guard_test.go`
  (see `internal/refusal/context.md`). `special_move_categories_test.go`
  requires taunt, throw, rally and warcry to send nothing on `CategorySystem`.

## Dependencies
- `internal/users`: User management and character data
- `internal/rooms`: Room system for location-based commands
- `internal/events`: Event system for command effects and logging
- `internal/mobs`: NPC interaction and combat
- `internal/items`: Item manipulation and inventory management
- `internal/skills`: Skill system integration
- `internal/spells`: Magic system integration
- `internal/conditions`: Status effect checking and application
- `internal/scripting`: JavaScript runtime integration
- `internal/combat`: contest resolution. The movement contests (a sneaking
  mover against each occupant, and the mover spotting hidden players and
  mobs on arrival) moved out of `go.go` in movement parity 4b — they resolve
  in `actions.EntryDetection`, shared with mobs. The shadow contest moved to
  `actions.ShadowSenseRoll` in parity slice 6. The one in `throw.go` is
  still here and resolves through
  `combat.RunContest(attackScore, []contest.Entry{{Score: defenseScore}})`.
  U4 routed them to per-channel wrappers; U6 collapsed those into this single
  entry point. This package imports `internal/contest` for the `Entry` type
  only and must not call that package's roll functions directly.
- `shadow` (`skill.skullduggery.shadow.go`) only resolves the target and calls
  `actions.Shadow`; `shadow stop` reads `actions.ShadowTargetOf` and calls
  `actions.EndShadow`. Following, the spotted end and the sense roll live in
  the follow engine (`internal/follow/shadow.go`), not in `go.go`.

## Usage Patterns
- Commands follow consistent signature and return conventions
- State validation occurs before command execution
- Events are emitted for logging and system integration
- Permission checks prevent unauthorized access
- Error handling provides user feedback and system logging

## Testing
The package includes comprehensive testing for:
- Command parsing and argument handling
- Permission and access control
- State validation and restrictions
- Integration with other game systems
- Administrative functionality

## Architecture Benefits
- **Modular design**: Each command is self-contained and focused
- **Consistent interface**: All commands follow the same signature pattern
- **Extensible system**: New commands can be easily added to the registry
- **Permission control**: Granular access control for different user types
- **Event integration**: Commands seamlessly integrate with the game's event system

## Search Skill System

### Overview
The `search` command discovers hidden objects in rooms, including hidden containers, hidden nouns, secret exits, and hidden mobs. Uses Perception-based rolls with per-discovery granularity.

### Search Roll Formula
```
searchScore = dice.RollStat(Perception + SkillMultiplier(searchRank) * 25.0)
```

- **Perception**: Character's current Perception stat (~100 baseline)
- **SkillMultiplier**: Sqrt curve from current search rank to soft cap (rank 50)
- **dice.RollStat**: Applies global `RollSpread` factor for variance
- **searchScore**: Single roll covers all discoveries in one `search` command

### Tier Difficulty Targets
| Target | Hidden Type | Examples |
|--------|------------|----------|
| 125 | Secret exits, hidden containers | Doors behind tapestries, false walls |
| 135 | Stashed items, hidden creatures | Boxes under beds, camouflaged mobs |
| 175 | Hidden nouns | Faint carvings, ancient runes |

A player's search also takes a bauble roll after these tiers: no contest, a
chance set by the room's biome and raised by search skill. A find counts as a
won search; a roll that finds nothing awards nothing. See the Baubles section
of `internal/actions/context.md`.

`search <feature>` (`skill.search.go` passes `rest` as
`actions.SearchOptions.Feature`) searches one noun, discovered hidden noun or
visible container in the room: one bauble roll against that feature's own
window, never the room's, and no contested tier. The quest `command`
notification fires for every form of `search` (#375 phase 7: quests 49 and 58
in the Reliquary, 76 in Maren's Cottage). When such a `command: search`
trigger would fire, `questSearchStep` sets `SearchOptions.QuestStep` and the
search skips "You find nothing of interest." so the quest's own line is not
contradicted. See "Targeted search" in
`internal/actions/context.md`.

### Per-Discovery Rolls
- Each hidden object in the room gets compared against `searchScore` individually
- Players with `searchScore ≥ target` discover that specific object
- Multiple discoveries possible in one `search` if roll is high enough
- Each discovery shows unique flavor text and adds to discovery tracking

### Anti-Botting Protection
- **Progression guard**: Search skill only gains progression if at least one undiscovered object was rolled against
- If all objects in the room are already discovered, skill use doesn't trigger progression
- Prevents skill grinding on discovered-only rooms

### Related Commands
- **`track`**: Uses search skill formula to find hidden tracks
- **`forage`**: Uses search skill formula to gather hidden resources
- All three commands use the same unified search score calculation

This package serves as the primary interface between players and the game world, providing a rich and comprehensive command system that supports all aspects of gameplay from basic interaction to advanced administrative functions.
## Help rendering (web client base plan 4)

`GetHelpContents(input string, width int) (string, error)` (`help.go`) renders a
help page laid out for a screen `width` columns wide. In game the caller passes
`user.WrapWidth()`; `modules/webhelp` passes `templates.FullWidth`. The bare
`help` index (`help/help`), `help bounty` (`admin.bounty.go`) and `help rename`
(`renameself.go`) render through `templates.ProcessHelp` at the reader's
`WrapWidth()`. The index's data is `helpIndexFor(user)` (a `helpIndex` of
`helpTopic` lists by heading and category), which the deck's More > Help
reads too (`helpCategories`, `touch_more.go`). Admin help is unchanged (spec ruling 25). The markup the pages
use and the layout pass are described in `internal/templates/context.md`.

## Files: one command per file

186 non-test files (recounted for lighting plan 5a, which added `hood.go`), and enumerating them would be noise — the filename **is**
the index. `command.go` implements `command`; `admin.<name>.go` is an admin
command; `skill.<name>.go` is a skill-gated one.

What matters is the shape, not the list:

- **Registration** is centralised. A command is not discovered from its
  filename; it is registered with its handler, its downed-allowed flag, and its
  admin-only flag. Modules register their own through
  `plugins.AddUserCommand` instead.
- **Handler signature:**
  ```text
  func <CommandName>(rest string, user *users.UserRecord, room *rooms.Room, flags events.EventFlag) (bool, error)
  ```
  `rest` is everything after the verb — parse it, do not re-split the whole
  line.
- **User/mob parity.** Most commands have a `internal/mobcommands` twin. The
  boot-time `CommandParity` check warns when a user command has no mob
  equivalent and is not on the user-only allowlist. Adding one usually means
  adding both, or explicitly allowlisting.
- **Shared logic belongs in `internal/actions`**, behind `actions.Actor`, so
  the user and mob paths cannot drift. A command file should be argument
  parsing plus a call into `actions`.
- **Voluntary-action admission** is mechanical shared-action work. A user
  wrapper will render a private, pool-aware refusal only when its returned
  `CostCommitResult` has `Status == characters.CostRefused`; it must not
  re-quote, re-commit, or charge a pool directly.
- **Flee is a thin wrapper (slice 4a).** `Flee` (`flee.go`) calls
  `actions.BeginFlee` and renders the returned `actions.FleeBegin`: a
  `fleeRefusalText[begin.Refusal]` line on refusal, the shortage line when
  `Short`, else "You attempt to flee...". The gates, the admission handoff,
  the `Disengaging` transition and the partial stamina cost all moved into
  `actions.BeginFlee`, shared with `mobcommands.Flee`. `TakeFleeAdmission` and
  `CancelFleeAdmission` no longer exist in this package — the handoff lives on
  `characters.Character` (`internal/characters/flee_admission.go`) and the
  round resolves through `actions.ResolveFlee`, called from
  `hooks.handlePlayerFlee`. A rejected transition or an out-of-combat command
  spends nothing and publishes no admission.
- **Casting interception preserves terminal semantics.** The generic command
  dispatcher (`usercommands.go`, unchanged by slice 4a) cancels a pending
  fold-cast only when `cmd == "flee"` and the character is actually in
  combat, before `Flee` itself runs; an out-of-combat rejection leaves the
  cast intact. The cancellation line never exposes the raw conviction already
  invested in the cast.
- **Player shortage lines are private and singular.** Autoattack, winning
  defence, flee, and grapple maintenance explain the skill-less resolution once
  at their owning round/action boundary. Losing defence candidates never emit a
  line. NPC wrappers use the same mechanics without private output.
- **Target resolution** uses the existing fuzzy matchers, which already handle
  multi-word input. Reach for `internal/parser` only when a command must
  *split* input into multiple slots (item vs. container, mob vs. player).

## Adding a command — the wiring checklist

Enumerate every step; a partially-wired admin command is the classic failure:
handler file, registration entry, help file, mob twin (or allowlist entry),
and — if it is player-facing — an entry in the relevant help category.

**If the command attacks a mob, it must seed aggression.** Admission-gated
melee specials and taunt route through `actions.StageMeleeTarget`; their shared
`Execute*` action commits engagement only after payment and cooldown. Anything
with its own targeting — `attack`,
`shoot`, `throw` — calls `actions.SeedAggression` itself. Skip it and the
attack is invisible to the revenge, opinion and justice systems: no assault
crime, no rep hit, no bounty, no witness memory. That was the real state of all
twelve special-move paths until 2026-08-14. See `internal/actions/context.md`
for the fresh-aggro contract, which is easy to get backwards.

When a taunt is defended, the coordinated Defy message is the complete result
for each audience. Do not also emit the ordinary taunt-hit narration; that
would describe the same resolution twice and can contradict the defence.

**`fire` narrates several FireResult flags, and one of them is an ordering
trap.** `FireResult.Revealed` and `AimedWhileEngaged` are set by
`actions.ExecuteFire`; `sendShootMessages` is the only thing that speaks them.
(`SurpriseOnCooldown` is GONE: the ambush is no longer refusable, so nothing
can set it.)

⚠️ **`FireResult.Chambered` must be narrated too, and its silent case is the
one that bites.** Chambering admits its own small cost and re-checks the weapon
and bundle by identity, so it can return with neither `Loaded` nor `NoAmmo`
set -- too spent, or the weapon changed underneath the shot. Saying nothing
there leaves the weapon empty and the NEXT shot reporting a cause it cannot
know, so the switch has a `default` arm on purpose. Do not "simplify" it away.

- `surpriseShotShooterLine(hit, triad, targetColored, tier, dealtDamage)` picks
  the shot-from-cover line. **The triad arm must stay ABOVE any damage-carrying
  arm.** `combat.SkillMoveResult.Hit` is `!Defended`, so a defended shot that
  still drew blood is `!hit && dealtDamage` — and the ORDINARY shot arms test
  that combination first, deliberately, to keep their damage-carrying line.
  Copying that order onto the ambush path shadowed the defence triad on every
  defended-partial ambush, so the shooter was never told what stopped it.
- The engaged-aim cue is latched once per engagement on
  `Character.RangedEngagedCueSpoken`. `shouldSpeakEngagedCue` returns both the
  speak decision and the value to store; storing `AimedWhileEngaged` verbatim is
  what re-arms the cue when the shooter gets clear, and it is also what heals
  the one case `EndAggro` cannot reach (a cross-room shooter who never held
  `Aggro` of their own).
- The ambush lines route through `messaging.CategorySurpriseAttack`, which no
  verbosity level suppresses. The engaged-aim cue does NOT: it fires on ordinary
  shots and is a mechanical explanation to the shooter, so it uses
  `CategorySystem`. The defence shortage note beside it reaches the defender
  and rides the shot's `CategoryHitRanged` (M7 slice 4, #371).

None of these lines carries the melee `*[SURPRISE ATTACK]*` banner. A
20-column marker plus a target name plus a damage band does not fit in 80
columns, and these lines name the shot from cover in prose instead.
`shoot_narration_test.go` measures every composition at the p90 authored
mob-name length with the widest damage band.

**`attack` speaks the melee half of the same refusal, and the call ordering is
load-bearing.** `actions.EngageAggroType` returns `(aggroType,
surpriseOnCooldown)`; the second value is the melee twin of
`FireResult.SurpriseOnCooldown` and exists because `DefaultAttack` comes back
for two different reasons ("never hidden" and "hidden, but the shared
special-move timer refused the opener") and only the second may be spoken.
`sendMeleeAmbushDenial` is the only thing that speaks it, from both engagement
sites (player to mob, player to player), on `CategorySurpriseAttack` like the
ranged refusal.

- **Call it AFTER `SetAggro`.** The refusal is followed by a second line saying
  the attacker's cover is gone, and that line is gated on
  `Character.IsHidden()` read *after* the fact — the cascade that spends the
  cover (`internal/hooks/Awareness_Cascades.go`, on Idle to Engaging) runs
  inside `SetAggro`. Checking before it, or assuming the reveal happened, would
  lie on the `SetAggro` paths that return before the Combat Phase transition
  (the grace-period and taunt-hold guards) or have it vetoed.
- Losing cover for nothing is the real cost of a refused ambush, which is why
  there are two lines rather than one. Before this, the melee ambusher lost
  their cover, got an ordinary swing, and was told neither thing.
- The mob and behaviour-tree engagement paths discard the signal deliberately:
  it is feedback for the attacker, and their attacker is not a player.

**`throw` is the grenade verb and is untargeted by design** — it takes an item,
never a target, and resolves as a room AoE. Aimed thrown weapons (darts,
javelins) belong under `ranged-combat` and `ExecuteFire` instead. Settled
2026-08-14; the reasoning is in `internal/actions/context.md`.

### Sight and gates parity (slice 5a): shared bodies, this package only words them

`get`, `look`, `remove` and `craft` each open on a shared-body verdict from
`internal/actions` and translate it into player text; none of them re-implements
a gate.

- **`Equip`** (`equip.go`): the arm-suffix branch (`equip X armN`, or the
  legacy `armN` spelling) goes through `actions.EquipItemInArm(actor, rest,
  targetArmSlot)` instead of calling `Character.Wear` directly; the plain
  path still calls `actions.EquipItem`. Both return the same
  `actions.EquipItemResult`, so the two paths render identically
  (`result.ArmLabel` is empty for the plain path, set for the arm path, and
  picks the "You wield"/"You equip ... in your %s" wording). Routing the arm
  path through the shared body means it now meets `Wear`'s `MinStrength` and
  reservation gates like any other equip, and an item it knocks off a full
  pack lands on the floor instead of being lost, matching the plain path.
  Every equip room line (displaced items, the arm-slot "equips", "puts on",
  "wields") and the single `remove` line is judged against a
  `rooms.VisualSnapshot` taken before the change
  (`room.SendTextVisualToSnapshot`, #447): a light or darkness put on, taken
  off or displaced announces itself with the room as it was before (owner
  rule, 2026-10-05), so an observer blind before a torch was lit learns
  nothing and one the torch's removal leaves in the dark still sees it come
  off. For an item that touches no light the snapshot reads what the room
  reads after. One call per line keeps the viewpoint walk in
  `internal/guards/messaging_surface_guard_test.go` seeing each line's observer. `remove all`
  sends no room line. `hood` refuses a darkness in the light
  slot with its existing "has no hood." line (`hoodedLight` reads light
  sources only).
- **`refusal.WhileBusy(user, verb)`** (`internal/refusal`) is the one busy
  line behind both `refuseWhileBusy` (`busy_refuse.go`, the pre-dispatch gate
  most commands use) and a wrapper that renders `Busy` from a shared body's
  own result (`Remove`, below): the wording must not fork between "refused
  before the call" and "refused inside the call".
- **`Go` is the one interrupter** (`go.go`): it stops a craft or salvage
  through `actions.InterruptWorkOnMove`, the helper every mob own move shares
  (#512), and tells the player "Your movement interrupts your crafting." or
  "...salvaging." from the state it returns, on `messaging.CategoryCraft`
  so it wraps as the other crafter's-own lines do (#515). Casting walks on.
  A word that is neither an exit nor a compass word
  (`actions.IsCompassDirection`, shared with the mob's go) is not a move and
  falls through to "not recognized"; every other attempt interrupts, even one
  a wall, lock or root then stops.
- **`Get`** (`get.go`): refuses up front on `actions.TooDarkToGet`
  ("You can't see anything to pick up!"), asked before the container, corpse
  and bag branches so all of them stay refused in the dark too.
- **`Look`** (`look.go`): every sight rule (no-sight refusal, a creature named
  only at clear sight and only if perceived, an exit's through-sight and
  lock, the pet at clear sight) lives in `actions.ResolveLook`, shared with
  the mob look; this function switches on `res.Kind` (`actions.LookBlind`,
  `LookTooDark`, `LookRoom`, `LookCreature`, ...) and only words the answer.
  `noSightRefusal` words the two no-sight kinds for `look`: a
  blinded looker reads "You can't see anything!", one in a room too dark
  is told light or other eyes would help (#364).
- **`Remove`** (`remove.go`): the `all` branch calls
  `actions.RemoveAllEquipment(actor)`, which owns the busy gate, the curse
  gate per item and one `EquipmentChange` event per removal; the wrapper
  renders `res.Busy` through `refusal.WhileBusy`, a line per `res.Cursed` item,
  then the reservation-return disclosure. The single-item path calls
  `actions.RemoveEquipment(actor, rest)` and switches on `result.Busy`,
  `!result.Found`, `result.Cursed` and `result.CursedOverridden`, so a
  cursed item stays on unless the remover's enchant skill is high enough to
  lift it.
- **`Craft`** (`craft.go`): refuses up front on `actions.TooDarkToCraft`
  ("You can't see well enough to work on anything here."), before recipe
  lookup and the storage pull; `result.CannotSee` in the later
  `actions.InitiateCraft` switch is unreachable from this wrapper today (the
  early refusal always fires first) but is kept because the result's
  contract is shared with the mob and companion callers.

### Speech and emotes parity (slice 5b): shared bodies, this package only words them

`say` (`say.go`), `shout` (`shout.go`), `rally` (`rally.go`), `warcry`
(`warcry.go`) and `emote` (`emote.go`) are thin wrappers over
`actions.Say`/`Shout`/`ExecuteRally`+`SendHeard`/`ExecuteWarcry`+
`SendHeard`/`Emote`+`SendSeen`: the reveal, the room line with the speaker's
or actor's name hidden by each listener's sight, and the deafen split all
live in the shared body. Each wrapper keeps only its own concerns: mute,
drunk text (`say`, `shout`), uppercase (`shout`), escaping and the speaker's
own line. `speech_wrapper_guard_test.go` (internal/guards) fails if any of these
five, or their `internal/mobcommands` twins, re-forks that logic, and pins
each wrapper's call count on its shared body (one per room line it sends).

`Emote`'s free-form line (and its `@` form) is player chatter and stays
deafen-filtered (`actions.SendSeen(..., chatter: true)`, routed through
`Room.SendVisualCommunicationHidingNames`); the empty line and an alias line
are pre-written and reach everyone who can see regardless of Deafened
(`chatter: false`, `Room.SendTextVisualHidingNames`), and both bypass the
mute check too, since they carry no free text.

`internal/usercommands/offer.go`'s package-local `merchantSay` (shared by
`Offer` and `Appraise`, `appraise.go`) only calls
`actions.Say(&actions.MobActor{...}, line)`; it hand-rolls no room line of
its own, matching the canonical `merchantSay` in `internal/actions/sell.go`.
`Offer` asks `actions.SaleMerchant` and `actions.QuoteSale`, the merchant and
price `sell` uses, and `appraise` prices a bauble with `QuoteSale` too, so
neither quotes a price sell then refuses. All five shop verbs (list, buy,
sell, offer, appraise) refuse a closed shop through one gate,
`actions.RefuseIfShopClosed`: every keeper asleep, or the only keeper here
off shift (`mobs.Mob.OffShift`, owner ruling 2026-10-17), after the
no-merchant check and before the dim-light check. The verbs reach that gate
through `shopOpenFor` (`shop_wake.go`), which first wakes a keeper asleep in
their own shop (`wakeKeeper`, hidden customer or not), then applies
`actions.RefuseIfShopClosed`. So the asleep refusal is left for a keeper
asleep outside their own shop.

**`shop_wake.go`** (owner 2026-11-07): `keeperInOwnShop` (a shopkeeper in the
home room their shop belongs to), `sleepingKeepers(room)`, `wakeKeeper`
(wakes, relights with `relightLantern`, tells the room), `wakeKeepersOnEntry`
(a player who is not hidden walks in) and `shopOpenFor`. `go.go` calls
`wakeKeepersOnEntry` on arrival, but not when the mover is sneaking.

### Crafting: instant-complete narration (`craft.go`)

Two `messaging.SendTrio` helpers deliver crafting's text, and they are not
interchangeable:

- **`craftDeliver(user, cat, text)`** — the command's ordinary self-only
  responses (recipe refusal, station/skill gate, "you begin" notice). No
  second party, no room broadcast: `Actee` and `Observer` are always
  `messaging.NoLine` and `Room` is left unset. `SendTrio` only hides a name
  when it has a `Room` to judge sight by, so a self-only line with no `Room`
  passes through unchanged.
- **`craftDeliverInstant(user, room, roles)`** — the two instant-complete
  sites: `case result.ImmediateComplete` in `Craft()`, and `completeCraft`
  (the enchanting instant path). Both pair the crafter's own success line
  with a room observer line built from `recipe.Narrate`'s `{actor}`
  substitution, so it needs a real `Audience` with `Room` set. `craftDeliver`
  is deliberately NOT reused here for that reason.

Before **M4d PR 3**, both instant-complete sites sent the observer line on
`room.SendTextVisual` with no names, which never calls `messaging.HideNames`
— only tag-based `messaging.Anonymize` runs on that path. `{actor}` resolves
to `GetCharacterName(true)`, which wraps the name in an `<ansi fg="username">`
tag, so shipped content was incidentally safe (a `SightShapes` reader's tag
gets stripped regardless of delivery call); a future untagged name, or a
copy-paste that dropped the tag, would not have been. Both sites now go
through `craftDeliverInstant`, so a shapes-only room observer reads "a
figure" instead of the crafter's name on an instant complete, the same as
every other `SendTrio` room line in the codebase.

### Storage refuses hot stolen baubles (`storage.go`)

Every `storage add` path (one, several, all of a name, everything) asks
`storageCool` (through `storageRefusesStolen`, or, for a named add,
`storageFindAddable`, which passes over a hot match to a cool one of the
same name, checks an explicit `@handle` pick too, and searches the pack
then the bag, each reading a handle or pile ref first) first: a bauble
stolen within
`BaubleStolenHeatHours`, in this room's heat area, and not returned since
(`baubles.ItemIsHotIn(itm, room.Zone, now)`, read through the `storageNow`
clock) stays with the player and they are told
why (`storageSayStolen`); `add all` stores everything else. The Thornwall
Bank's item vault is storage, so this is "the bank will not take it". The
`add N` loop counts only deposits that happened. `give` hands a bauble
given to a mob to `actions.StolenBaubleGiven`, which treats one given back
to its owner as a return (docs/baubles Phase 6c), and marks any other
bauble given to a mob as a gift (`baubles.MarkGiven`).

`storageTakes` is `storageCool` and not a quest's copy (which storage add
fades, #940): the touch deck's Put in lists only such items (`tkStorable`)
and its press checks the same (`storesPile`). Typed add still finds a
quest's copy and fades it. `storage remove @<uuid>` takes one from the slot
whose stored item has that handle (`Storage.FindItem`), the Take out line.
What a success line calls the moved items is chosen in one place,
`storageWord` (over a `storageMoved` tally), and printed by
`storageSayPlaced` and `storageSayRetrieved`: the item's name when the
argument was a handle or a pile ref (a ref never shows, review A-016), and
for storage add when every moved item shares one name; otherwise the typed
word, so typed `storage remove` lines read as they always did (review
A-003). `storageRemoveQuiet` takes one unit with `Storage.TakeOne`, acquires it
(`acquire.AcquireItem`) and calls TakeOne's `undo` when the pack refuses, so a
refusal leaves storage as it was; the player gets a copy with its own id. A
single remove (`storageRemoveOne`) names the item, as it always
did.

### Crafting: storage is part of the answer (`craft.go`, `craft_menu.go`)

`user.ItemStorage` is known here and nowhere below. `actions.InitiateCraft`
and `actions.InitiateCraftWithChoices` are shared with mobs, which have no
storage, so anything storage-aware is the command layer's job.

- **Interactive material selection (`craft_menu.go`, CE-6b #1152):**
  - `resolveCraftInputForMenu` resolves the recipe while preserving known-recipe
    preference and multi-match ambiguity detection.
  - `preValidateCraftBeforeMenu` runs `actions.ValidateCraftPreconditions`,
    `crafting.HasIngredientsWithStorage`, `crafting.CheckOwnComponentsWithStorage`,
    and (for enchanting) `validateEnchantTarget` (target slot + reservation cap)
    before opening any menu or pulling reagents from storage.
  - `resolveCraftMaterialChoices` takes a zero-prompt fast path for pure
    `ItemTag`-only recipes with a single valid option per unit slot. For
    `MaterialCategory` or multi-option recipes, it opens a non-modal prompt
    (`NonModal = true`, `SetAsideLine`) using `AskMenu` (with `Leave: "Cancel"`
    so the touch deck pins `Cancel` in `StatePrompt`) and a final `AskConfirm`
    summary listing every chosen item and its `[carried]` / `[storage]` source.
    Previously chosen slots are stored in `cmdPrompt.Recall` and prefix-validated
    on every re-entry via `crafting.HasIngredientsWithStorageAndChoices`.
- **`ensureComponentsFromStorageWithChoices(user, room, recipe, choices)`**
  (and the nil-choices wrapper **`ensureComponentsFromStorage`**) pulls missing
  chosen components out of the bank and returns `bool` (`false` aborts `Craft()`
  before dispatch on encumbrance or mid-prompt material loss). ⚠️ **Must run
  before every dispatch in `Craft()`** (`craftEnchanting`,
  `actions.InitiateCraftWithChoices`); `craft_storage_order_test.go` guards
  both ordering and failure-abort.
- **`completeCraftWithChoices`** (and the nil-choices wrapper **`completeCraft`**)
  resolves instant enchanting crafts using `crafting.SelectIngredientsWithChoices`
  and `crafting.ConsumeIngredientsWithChoices`; multi-round enchanting stores
  `actions.SelectedMaterialsFromChoices(choices)` on `activity.CraftingData`.
- **`storageCompletable(user, r)`** asks whether the bank could complete
  this recipe right now. Used by `classifyRecipe` to bucket a row as ready.
- **`storageAwareMissingTag(user, r, fallback)`** gives the tag a refusal is
  allowed to print, from `crafting.HasIngredientsWithStorage`. 🐛 Prod
  defect 2026-09-21: the storage pull is all-or-nothing, so a shortfall the
  bank cannot fully cover moves nothing, and every refusal below was written
  from the carried-only `HasIngredients` answer. `craft setting` told a
  player "You are missing: copper-wire." with 39 in the bank, because
  copper-wire is the recipe's first ingredient; the real blocker was
  chrysalis-shard. Both refusal sites (the `InitiateCraftWithChoices` result
  switch and `craftEnchanting`) now print through this helper, and
  `recipeStatus` asks `crafting.HasIngredientsWithStorage` directly for the
  `craft list` row.

Read that with the ordering rule above: running before the dispatch is
necessary and not sufficient. A path below the pull still has to ask a
storage-aware question, because all-or-nothing legitimately leaves a
shortfall in place.

## Fixtures (lighting 5e, ruling R9)

A fixture is part of the room. `look` leaves it out of "On the Ground" and
renders `descriptions/fixtures` right after the room description: one line
each, "The <Name> is lit." or "is unlit." from `itemlight.Lit`, coloured by
the description's own day/dark rule (`fixtureLines`). A darkness fixture
reads "The <Name> swallows the light." while it darkens and "The <Name> is
still." while it does not. `look <name>` still finds it ("You look at the
<Name> here:"). `get <fixture>` and `steal <fixture>` answer "The <Name> is
fixed in place." (`fixedInPlace`); `get all` passes fixtures without a word,
and `get all <name>` that only matches a fixture says it is fixed in place.

### Arrival conversations and the ambient budget (#317)

`go.go`'s player-arrival conversation boost starts a conversation only if
`ambient.AllHaveBudget(destRoom)`: every player present can hear it out.

## Targets: start here (`touch_targets.go`, #779 plan 3d)

Every touch button that acts on something (Attack and its special moves,
Throw, Cast and each spell, Taunt, Identify, every Interact row, the shop's
Sell, Appraise and Offer lists, Craft) reads its target from
`touch_targets.go` and nowhere else. Buy lists the dealer's stock
(`actions.BuyChoices`), and its dealer comes from `merchantsHere`, one of
the one-home guard's allowed reads. Spec: `docs/superpowers/specs/completed/2026-12-06-touch-target-selector-design.md`.

**The model** (owner, 2026-12-06, as Conviction Spike already behaved): a
tap acts on the button's default target; with no default, a tap opens the
list; a long press opens the list when it holds a choice the tap does not
make (`selection.offersMore`); with nothing legal the caller greys or hides
the button as before. Typed commands keep their own defaults ("Buttons only
for now"); #1004 extends the selector to them.

**A rule** (`targetRule`) is one button verb's target: `name` (the memo key,
unique per rule; a constructor adds its id), `verb` (the aria's start),
`kind` (`targetKind`), `param` (the container for `tkContainerContent`, the
target type for `tkWornSlot`), `need` (the sight a figure must be seen at),
`legal` (the command's own check, called, never copied), `deflt`
(`defaultRule`) and `line` (the typed line for a ref, `""` for the bare
line; nil where the caller builds lines or the pick opens a level).
`interactScan.selectFor(r)` returns the `selection`: `list` (the legal
candidates), `def` (the default, or nil) and `bare` (the tap sends the bare
line). Rules are package vars (`ruleTalk`, `ruleConsider`, `ruleLook`,
`ruleGet`, `ruleLoot`, `ruleCorpse`, `ruleContainer`, `ruleLock`,
`ruleRecipient`, `ruleMark`, `ruleFollow`, `ruleInvite`, `ruleDisenchant`, `ruleBackpack`,
`ruleDealable`, `ruleAttack`,
`ruleSwitch`, `ruleTaunt`) or built by a constructor for a family
(`spellRule`, `moveRule` over `moveRules`, `enchantRule`,
`containerContentRule`).

**Kinds** (`eachCandidate` holds every kind's list logic, once):

- `tkFoe`: Attack's list. Every shape; at full sight the creatures
  `mobs.CheckPlayerHarm` allows, hostile ones first; never a player at full
  sight (B40).
- `tkAlly`: "You", then every shape, every player seen, and the creatures
  `actions.HelpSingleMobAllowed` allows.
- `tkCreature`: creatures seen at the rule's `need`.
- `tkPerson`: creatures, then players, seen clearly (Give, Invite); for a rule
  whose `need` takes shapes, then every figure in Consider's order (Follow).
- `tkConsider`: creatures at the rule's `need`, players only as shapes.
- `tkLookable`: figures by name, corpses at a shape, floor items, containers;
  then (3n) the room's nouns in `Room.NounReadingOrder` and the hidden
  nouns this player has found (`Room.HiddenNounKeys`,
  `Room.HiddenNounKnownTo`), none when look refuses (blind, pitch dark).
  A noun `Room.NounLeftOffDeck` names is left out: one shadowed by the
  room's own crate, container or exit, or one named exactly like a creature
  or player seen here in full (`namedFigures`; a shape reads "a figure" and
  is never listed there). `nounCandidate` builds each: its label is
  `Room.NounButtonText` with a capital, its aria names the noun by
  `rooms.NounWithThe` (the one "the" rule, owner 2026-12-08), its cell key
  is `noun:` plus the key, and its press-time check is `holdsNoun`
  (`hasNoun`: the room still has the noun, or the found hidden noun). The
  rules for what a noun may be are in
  `docs/worldbuilding/noun-label-rulings.md`.
- `tkCorpse`: corpses made out at least as shapes.
- `tkFloorItem`: floor items seen clearly.
- `tkContainer`: containers seen clearly, labelled with a capital.
- `tkContainerContent`: the items in the container `param`.
- `tkLock`: the locks on visible containers and known exits (`lockTarget`).
- `tkCarried`: the backpack.
- `tkDealable`: what a merchant can be shown, sold or appraised: the pack, the
  bandolier, then the component bag (`ruleDealable`, plan 3b-2b).
- `tkThrowable`: `actions.CarriedThrowables`.
- `tkIdentifiable`: what identify reads, in every place. Where `tkCarried`,
  `tkDealable`, `tkIdentifiable`, `tkStorable`, `tkFood`, `tkPotion`,
  `tkWorn`, `tkHeld` and `tkTakeOut` look is stated once, in `itemReach` (an
  `itemPlace` is a name and what is held there, with the `source` FindItem
  names, the `from` word get takes it out by, and `find`, the character's own
  finder for the place); `takesHeld` is what each takes and `heldCheck` its
  press check. To add an item list, add its row there and its commands to
  `reachCommands` (`touch_reach_test.go`), which runs them in every place.
- `tkWorn`, `tkHeld`, `tkTakeOut`: Items (plan 3b-2c). `tkWorn` is the worn
  slots (Remove; listed by `ruleWorn`), `tkHeld` the bandolier, the component
  bag and the pack (`ruleHeld`; Look at reads it with `tkWorn`), `tkTakeOut`
  the places `get <ref> from <place>` names. `heldPiles` lists worn items one
  each (keyed by UUID, `ids` nil), then `pilesOf(s, ruleHeld)`, so the same
  item in two places is one `heldPile` (owner 2026-12-21, "One button"), with
  `in` the places its copies sit in, in list order, and `ids` their carried
  UUIDs. A level's path step is `heldPile.step()`, the key and its first
  copy's UUID, and `heldAt` finds it by key, else by that UUID among carried
  piles only (`!h.worn()`), so a use spent (Uses is part of the stack key)
  keeps the level while Wear/Wield of the last carried copy returns false and
  steps back to the Items list. `heldIn(places, ref)` is the press check of an
  action read from its reach rows (and `heldListed` for Look at); `salvagesPile`
  and `throwsPile` are salvage's and throw's own finders; `throwsHeld` asks
  `actions.CarriedThrowables` whether throw reaches any copy. `holdsHeldItem`
  is the zero-allocation presence check for `heldProvider.Face` and `Line`,
  matching `eachCandidate` and `heldPiles`.
- `tkWornSlot`: the worn items an enchant of target type `param` may take
  (`buildSlotCandidates`).
- `tkStorable`: what storage add stores (`storageTakes`), the pack then the
  component bag, each candidate with its `place` (Put in, `ruleStorable`).
- `tkStored`: storage's slots, each named by its stored item's handle
  `@<uuid>`, keyed by that UUID, with the slot's `count` (Take out,
  `ruleStored`).

**Defaults:**

- `dfNone`: never acts from one tap (Steal, Give, Plant, Identify). Open's
  locks (`ruleLock`) have no default either, but one lock's only action takes
  Open's place (below).
- `dfOnlyOne`: the only candidate (Talk, Consider, Get, Loot, Corpse,
  Container, a raise).
- `dfOneHostile`: the one hostile creature (Attack out of a fight).
- `dfFoeElseOneHostile`: bare in a fight, the one hostile creature out of
  one (harmful spells, Taunt).
- `dfGameAims`: bare in a fight, none out of one (a melee move).
- `dfCombatTargetNamed`: names the combat target in a fight (fire).
- `dfSelf`: bare, landing on the player (a helpful spell; Look's room).
- `dfBareIfOnly`: bare with exactly one candidate (an enchant's slot).

**Cost rules.** A candidate list is built once per build per `candKey`
(kind, need, param) into `interactScan.cands` (`candidatesFor`); the face
reads below walk the iterator again on each call and keep no list (only
`tkWornSlot` counts from the cache). Selections are
memoised by rule name in `interactScan.sels`; a second rule of one name that
selects differently is a clash (`clashOf`, `ruleClash`: a panic under test,
one log line in the game). Labels and item names are made only when items
are built (`targetLabel`, `label`), never by `selectFor`, so the per-round
top build makes none. A face counts through the iterator (`countOf`,
`listed`, `oneHostileRef`, `oneRaisable`) and builds no list (P4).
`attackScan.moveItem` selects a fire move's rule in a fight to name the
combat target, and only Attack's moves level calls it there (the long
press, the tap with one foe or none, or a screen reader's "Special
attacks" item): a move cell's face reads it only out of a fight, and its
in-fight line is `foeLine` (`touch_combat.go`). A candidate carries a
`holdsCheck` tag, and `candidate.holds` builds the press-time check
(`carries`, `carriedAnywhere`, `findsItem`, `inContainer`, `wornHolds`) only
when an item is made.

**To add a button that acts on something:** declare its rule in
`touch_targets.go` (or a constructor for a family), call `selectFor`, and
build its items with `selTapItem` (the tap: default, bare line or opening
the list, with `LongSub` when `offersMore`), `selPickItems` or
`selPickLevel`. A new kind is a `tk` constant and a case in
`eachCandidate`, and its list logic lives nowhere else. Add the rule to
`declaredRules` in `touch_targets_test.go` so
`TestTargets_RuleNamesAreUnique` and `TestTargets_BareRulesHaveALine` see
it. A new press check is a `holdsCheck` tag, a case in `candidate.holds`
and an entry in `knownHoldsBuilders`. Items' buttons (`touch_held.go`)
take none of these tags (`heldCheck` gives `tkWorn`, `tkHeld` and
`tkTakeOut` `holdsNone`): each action is bound by its own builder, `heldIn`
over the places its reach rows name, or the command's own check
(`quaffsPile`, `eatsPile`, `storesPile` by the pile's key; `salvagesPile`,
`throwsPile` by its ref), each named in
`knownHoldsBuilders`; a new Items action states its reach in `itemReach`
or its own builder there. An item that names no object goes in
`unboundItems` with its reason. A face that reads a foe or makes a name
changes `topBuildCosts`, which may go down and never up. Then record the
golden diff below.

**Guards** (`touch_targets_guard_test.go`):

- One home: `TestTouchTargets_OneHome` parses every other non-test
  `touch_*.go` file and fails on any read of what is here, what the player
  carries or wears. `targetHomeAllowed` lists the five reads that decide
  whether a cell exists or how it reads and list nothing, each with its
  reason; `TestTouchTargets_EverySourceIsReal` fails on a stale entry or a
  source no package defines, and `TestTouchTargets_TheOneHomeGuardCanFail`
  proves each pattern.
- Stale items: `TestTouchGuard_EveryLevelItemGoesStale` presses every level
  item once per binding, takes the object away and requires the press to be
  refused (`knownHoldsBuilders` is the closed list of `Holds` builders,
  `unboundItems` the items with none and why).
- Labels name their object: `TestTouchGuard_FigureLabelsMatchTheirRef`.
- A label-free top build: `TestTouchGuard_TheTopBuildMakesNoLabels`, and
  `TestTouchGuard_TheTopBuildScansNoMore` pins the scans and costs per
  scene (`topBuildScansExcept`, `topBuildCosts`).
- Each default rule has a `TestTargets_` test in
  `touch_targets_test.go`; `TestTargets_OneScanPerKind` pins the cache.

**The golden record.** `TestTouchDeck_Golden` (`touch_deck_golden_test.go`)
records every `touchScenes` scene, upright and sideways, each button with
its bindings, in `testdata/touch_deck_golden.txt`, and requires the
`buttons.WalkFresh` walk to equal the shared `buttons.Walk`. A refactor
leaves it unchanged. A change a player should see is recorded with
`UPDATE_TOUCH_GOLDEN=1 go test ./internal/usercommands/ -run TestTouchDeck_Golden -count=1`,
and the diff is read line by line: a changed line outside the scene you
meant to change is a regression: fix the code and keep the record.

**The enchant slot pick** (plan 3d Task 9, spec 4.3). Craft's enchant
recipe item opens a "which ring" level when more than one worn item of its
target type may take it (`slotPickOpens`, asked by both `recipeItems` and
`slotLevel`); with one or none it sends the bare `craft <Name>` and typed
craft picks the one or refuses. `slotLevel` selects `enchantRule(r)`
(`tkWornSlot`): each item's line names its slot as typing does
(`craft Test Bond ring#2`, the numbering of `buildSlotCandidates`, which
`resolveEnchantSlot` reads), its key is the worn item's UUID, it has no
`Ref`, and it is bound by `bothHold(wornHolds(...), recipeHolds(id))`, so a
ring swapped or moved after the level opened is stale. With materials
missing each item is dim with the recipe's ` (you lack the materials)`
suffix (`lacksMaterials`) carried in `Item.AriaNote` so `#N` clash numbers
precede it (#1007). `parseCraftInput` in `craft.go` is the one
reading of craft's input (recipe and slot specifier), shared by `Craft`
(which hands the specifier to `craftEnchanting`) and guard 1's craft case
in `touch_interact_guard_test.go`.

## The touch deck's combat state (`touch_combat*.go`, `touch_attack.go`, #779 plan 3c)

These register providers beside their commands, as Interact does.

- `touch_combat.go`: `fleeProvider` (the `buttons.CellFlee` cell, line
  `flee`; its face follows `actions.FleePosition`, O15 and O21: knocked down
  it is Stand, aria "Stand up", line `stand`; grappled it stays Flee, dim,
  aria "Flee (you are grappled)", and a tap runs `flee`, which says the
  grapple line; the face `Key` is `flee` or `stand`), `moveProvider` (the four special attack cells, kind `combat-move`;
  `settleMoves` picks them once per fight from `configs.Touch.CombatMoveOrder`
  and `actions.MoveAvailable`, keeps them in the `buttons.Fight` record, and
  reads them fresh out of a fight)
  and `combatTargetRef`, which wraps `state.ActorRef.Ref`, the one formatter
  of `#N` and `@N` (the form `actions.FigureRef` reads). Out of a fight the
  move cells fill `Top.Side` and open, dim and press as Attack's long level's
  item for the same move does (`attackScan.moveItem`, the one decision): an
  aimed move (a `moveRule` other than Throw's) with nothing listed here at
  its sight (`countOf` zero, so pitch dark too) is dim and presses bare,
  refused as typed (owner report 2026-12-07 under the 12-05 ruling, P6). A
  move with no rule (venom-coat, cocoon) never dims for it. Throw dims with
  nobody to hit or while the special-move timer runs (`throwLit`, read by
  Attack's Throw and Items' Throw alike, plan 3b-2c; `throwCanLand`, plan
  3b-2b): out of a fight nobody the
  player makes out (`tkFoe`'s list, so a lit Throw never gives away a hidden
  creature), in one no creature the blast would strike (`throwHits`,
  `throw.go`) that fights them, or that they see clearly. Every
  move cell and moves level item also dims while the special-move timer runs
  (K7); in a fight only the timer dims them, and Throw with nobody to hit.
- `touch_combat_context.go`: `contextProvider` (the three contextual cells,
  kind `contextual`): `planContext` ranks Cancel, Taunt, Assist and a healing
  potion (`actions.FirstHealingPotion`), and `actingProvider` is Cancel's
  `buttons.CellActing` out of a fight. `assist` and the Assist slot share
  `assistMemberNamed`. The press-time check for quaff and throw is
  `carriedAnywhere` in `touch_targets.go` (backpack or bandolier, through
  `poolHolds`); Throw's list is `tkThrowable` (Targets, above).
- `touch_attack.go`: `attackProvider` for `buttons.RoleAttack`. Its tap acts
  on the one hostile creature (`actions.HostileTo`) or opens a pick; a long
  press opens the special attacks level; a screen reader's pick ends with a
  "Special attacks" item. Out of a fight with no one to attack, the face is
  lit and its tap opens the moves level while a move there is lit
  (`movesTap`, `anyMoveLit`: the special-move timer free and a move the
  character has, `actions.MoveAvailable`, whose `moveItem` is not dim, such
  as Venom coat or Cocoon for their mutation's owner); else it is dim and
  its tap runs a bare attack (owner ruling 2026-12-08, "yes, same fix for
  Attack. Obviously only moves the character actually has"). In a fight the face opens always and scans nothing
  (guard 9). `attackScanOf` is the per-build scan, shared through
  `Context.Memo`; it holds no list of its own (plan 3d Task 5). Its picks
  read the selector in `touch_targets.go`: `ruleAttack` out of a fight,
  `ruleSwitch` in one, each special move's `moveRule` (none for a move that
  aims at nothing). Its faces and a move cell's face count instead
  (`countOf`, `oneHostileRef`, P4). `oneHostileRef` is its tap rule out of
  a fight, which a harmful spell's tap and Taunt read too (plan 3e E6).
- `touch_cast.go` (#779 plan 3e): `castProvider` for `buttons.RoleCast`.
  `castScanOf` (memo `cast-scan`) answers by `castableSpell`: known, not
  mob-only, its components held (`actions.CastComponentsPresent`, read
  first), not rejected by `actions.CastReadiness`, dim while it defers it.
  The face asks the repeat first (`repeatOpens`; a repeat means its spell is
  castable, and it returns that spell's dim) and `underCast` only without
  one or while it is dim (`spellsReady`, stopping at the first lit spell,
  then the Rhetoric moves), and `find` keeps its last answer for the build,
  so a round's face reads `CastReadiness` once while nothing cools and the
  repeat can go (guard 9). Owner ruling 2026-12-08: "If you can cast at all
  (i.e. have cp, can act, cooldown is up, there are valid targets for one of
  your spells, etc) you should have a lit up cast button." The face is dim
  only while nothing under Cast is lit (`underCast`: every castable spell's
  item dim, `spellDim`: deferred, or its tap has nothing to act on;
  `spellLit` reads the tap only for a spell not deferred; and no Rhetoric
  move lit with the special-move timer free), whatever the repeat's state.
  The face's tap is `tapRepeat`: the repeat while its item is lit, or while
  it is dim and nothing else is (then the face is dim and the tap sends the
  stale repeat's own spell tap, plan Q3, refused by the game; when the
  recorded figure or corpse is gone and the spell's own tap would open its
  list, the repeat sends the bare cast instead: owner ruling 2026-12-05, "A
  is the right move"); a dim repeat with something else lit gives way, and
  the tap opens the schools (`Line` and `tapLevel` read `tapRepeat`, so the
  press agrees with the face). A dim Cast still presses (P6) and its long
  press still opens the schools; `all`, built for levels only, lists them in `castSchools` order (words
  Elem, Enhan, Manif, Mental, Vital) then by name. The tap repeats
  `buttons.LastCastOf` (`repeat`; `repeatOpens` is the face's cheap form: no
  room scan in a fight, a raise counted in place by `raisableHere`, identify
  by `holdsAnItem`), the long press
  opens the schools, a school its spells (word `SpellData.Button`, icon
  `art:spells/<id>`, schools `art:schools/<school>`), and a spell its
  targets. `warnIfAtRisk` is the hazard edge (`actions.CastAtRisk`). A
  screen reader's tap opens the schools with "Repeat <spell>" first.
  Rhetoric (E1, M15) is the schools level's last item (`rhetoricSchool`,
  word Rhetor) while `anyRhetoric`: `rhetoricLevel` lists `rhetoricMoves`
  (Taunt, Rally, Warcry, icons `art:rhetoric/<verb>`) each while
  `rhetoricShows` (Rally and Warcry always; Taunt while
  `actions.MoveAvailable` and, out of a fight, Attack's pick lists someone),
  dim while the special-move cooldown runs, and Rally or Warcry while
  `actions.RallyActive` / `actions.WarcryActive` holds (`shoutOn`; owner
  ruling 2026-12-05, "Grey while active": a press runs the command for the
  game's refusal). With no spell ready the face is dim unless
  `anyRhetoricLit` (a shout not on, or Taunt listed). Taunt's item out of a
  fight reads `selectFor(ruleTaunt)`: its tap taunts the selection's
  default (the one hostile creature), or opens the list with none, and its
  long press opens the list while `offersMore`; in a fight, and Rally and
  Warcry always, the tap runs the bare command and Taunt reads no list.
- `touch_stand.go` (plan 3e M9, Q1; plan 3b-0b): `standProvider` fills
  `buttons.CellStand` (kind `stand`) out of a fight with `forwardPosture`,
  the getting-up entry of `postureRow`. `postureRow` is the one posture
  rule (spec 3b 1.2, plan 3b-1b): the moves the position offers, in More >
  Recover's order (asleep Wake; sitting Sleep, Stand; prone or supine
  Stand; standing Rest, Sleep; a grapple none). `forwardPosture` takes its Wake
  (key and line `wake`, no edge) or Stand (key and line `stand`, hazard
  edge from `warnIfAtRisk`), so the cell and Recover never disagree. In a
  fight Stand is Flee's cell (3c O15), which wears the same edge; a sleeper in a fight is in the
  combat state, so no Wake shows there.
- Craft's repeat (`touch_interact_trade.go`, B17, M7): `craftItem`'s tap
  runs the recipe `lastCraftHere` finds (`buttons.LastCraftOf` at the
  room's station, still listed by `recipeItems`, never an enchant), with
  that recipe's dim rule and press-time check, and its long press opens the
  recipes; with no such record the tap opens them. `craft.go` writes the
  record when a craft starts.
- Spell targets (plan 3d Task 6). In `touch_targets.go`: `spellAimOf` sorts
  a spell into none, foe, ally, corpse, item or area (a harmful area spell:
  bare, no list, dim while `actions.AreaHarmHasTarget` finds no one, the
  cast's own refusal list, and out of a fight in pitch dark whatever is
  here, as Spike is: owner ruling 2026-12-05, "Grey like Spike"; the game's
  cast is unchanged), and `spellRule` is a spell's target rule (nil for
  none and area): Attack's list for a harmful spell, `tkAlly`
  (`actions.HelpSingleMobAllowed`) for a helpful one, the corpses
  `raiseTakes` accepts (`actions.FindRaiseCorpse` by `corpse!<serial>`) for
  a raise, every pool identify reads by ref (`Character.FindItemOrBagRef`,
  the component bag included, owner ruling 2026-12-05: `itemReach`) for
  identify. In `touch_cast.go`: `spellTap` is a spell button's tap and reads
  the iterator only (`oneHostileRef`, `countOf`, `oneRaisable`,
  `holdsAnItem`), since the face asks it; `targets` (the spell's
  selection), `hasTargetLevel` (`offersMore`) and `targetLevel`
  (`selPickLevel`) serve items and levels. `legalTarget` is the one test the
  face and the press share for the repeat, counted with `listed`; identify's
  is always false, so a recorded identify target never repeats.
  `castCasterOnly` is tied to the hook switch in
  `hooks/spell_resolution.go` by a test that parses it.
  `holdsAnItem` is also `Cast`'s identify gate (`skill.cast.go` step 6a',
  owner ruling 2026-12-05): with nothing identify could read, `cast identify`
  is refused with `refusal.NothingToIdentify` before the cast starts, so the
  dim Identify item and the typed command agree.
- `throw` and the spoiled-grenade check read `items.ItemSpec.IsThrowable`.
- Every `StartPrompt` caller returns when it gets nil (a fight refuses the
  question, owner ruling O1; see `internal/guards`).

## The touch deck's Interact (`touch_interact*.go`, #779)

`interactProvider` fills the `buttons.RoleInteract` role and is the deck's
first production provider; `init` registers it. Its face is always "Interact"
and opens the action level. It lives beside the commands its lines run, so it
reads their own rules (`canLootCorpse`, `sleepingKeepers`, `classifyRecipe`)
and keeps no copy (plan 3a-2 B1). Every line names its object by id (D17) and
every item that names a room object is bound to it (`Item.Ref`), so
`buttons.Press` checks it against the room at the press.

`interactActions` lists the rows in spec order: look, talk, consider, search,
get, loot, corpse, container, open, give, shop, bank, storage, craft, forage,
steal, plant. Each row's `item` says whether its button shows (one thing to
act on acts at once, several open a pick level) and its `level` builds the
level below. A fight shows only the rows with `combat` true (D24). One
`interactScan` per build holds the player, the room, what they see and the
labels (`actions.VisibleLabels`).

| File | Rows and helpers |
|---|---|
| `touch_interact.go` | the provider, `interactActions`, `interactScan` (the build's scan, its selector caches and memos), `lineFor`; look (`ruleLook`: Look's long level, shown only when something is listed), talk (`ruleTalk`, via `conversation.TopicsFor`), consider (`ruleConsider`: every figure below clear sight, B40), search |
| `touch_interact_floor.go` | get, loot, corpse and container (`ruleGet`, `ruleLoot`, `ruleCorpse`, `ruleContainer`): `creatureCorpse` (below clear sight every corpse reads alike and gets a creature corpse's rows, B41), `lootable`, `corpseActions`, `containerContents` |
| `touch_interact_locks.go` | open, give, steal and plant (`ruleLock`, `ruleBackpack`, `ruleRecipient`, `ruleMark`): `lockActions` (Unlock, Pick lock with `findLockpicks`, Lock, Defuse with `actions.DefuseMinRank` and `actions.FindDisarmKit`; Open lists the lock first, then its verbs), `quoteName`, `thief` |
| `touch_items.go` | the carried stacks (touch 3b-0a): `itemFace` (the one place a deck item face is built: the panel icon's name, type and subtype, the count, `Stack.Mark`), `pilesOf(s, rule)` (a rule's candidates by `items.Stacks` with `SpoiledNow`, or for storage's slots, `tkStored`, one pile a slot with its count; called only where a level's items are made, so the top build stacks nothing), `carriedPile` (its key is `items.Stack.Key`, the panel tile's key too, or a slot's stored UUID; `ref` is `items.PileRef`; `place` the first copy's place, "in your pack" by default; `holds` is `carriesPile`, `dealsPile` for Sell and Appraise, `storesPile` for Put in, `inStorage` for Take out, `eatsPile` for Eat or drink, `quaffsPile` for Quaff), `pileLabel` (`targetLabel` plus inventory's marks by `markedListName`: "Iron Sword (quest gear)") and `pileItem` (key, label, face, an aria with the count and the place, `carriedPile.holds`). Storage's Put in and Take out (touch 3b-0a Task 8) list piles the same way. Sell, Appraise and Offer list one button per stack, Sell and Appraise from the pack, the bandolier and the component bag (`ruleDealable`), Offer from the pack; Give's stack pick opens by the stack key; Plant lists the stacks under a mark. Every level whose press runs a pile's line stays open after a press (Sell, Appraise, Offer, Give's people under a pile, Plant's stacks under a mark), so pressing again acts on another copy. Every such line names the pile ("sell @pile:<key>"), so a copy is chosen when the line runs and two quick taps act on two copies, as typing twice would (owner ruling 2026-12-10). Disenchant stays one button per item (`ruleDisenchant`, `carries`). Items' carried list is `pilesOf(s, ruleHeld)` too: a stack's `Members` index `s.selectFor(r).list`, which `heldPiles` reads for each copy's place |
| `touch_held.go` | the Items button (plan 3b-2c, spec 3b sections 3.1 to 3.3): `heldProvider` fills `buttons.RoleItems`; when wearing and carrying no listable item (`holdsHeldItem`, zero allocations so Guard 9 holds), its face reads "Inv" (`Opens: false`) and `Line` runs `inventory` (owner 2026-12-21); otherwise its face reads "Items" (`Opens: true`) and opens `heldPiles` (worn items one each, then one button per stack across the bandolier, the component bag and the pack, placed where its first copies are), each opening its actions (`heldActions`, `heldActionItems`, setting `LevelFace.Step` so multi-copy multi-use stay refreshes keep tracking remaining copies). An action shows when a place its reach states holds a copy (`heldAction.reach`, read from `itemReach`) and its own `takes` holds: Remove (`tkWorn`); Wear or Wield (`tkCarried`, `equipWears`, `ItemSpec.IsEquippable`); Use (`tkCarried`, `ItemSpec.IsUsable`); Read (`tkCarried`, the `Readable` type with `readText`); Quaff (`tkPotion`, `recoverTakes`); Eat or Drink (`tkFood`, `actions.EatWord`, `recoverTakes`); Throw (`throwsHeld`, dim by `throwLit`, hidden asleep); Salvage (a copy where `salvageableSourceFor` accepts the place and item — pack, bandolier, or component bag ONLY for staged crafted items passing `crafting.IsSalvageableCraftedItem` — and `salvageYields`); Look at (`tkWorn` and `tkHeld`, every listed item, bound by `heldListed`); Take out (`tkTakeOut`, `get <ref> from <place>`, the first place in list order holding a copy, `takeOutFrom`); Drop and Stash (`tkCarried`); Store (`tkStorable`, `storage add <ref>`, Put in's line, in a storage room when awake per R22 on an item `storageTakes` takes; owner 2026-12-21). An item's button always opens its level, even with one action: it is not marked `Group` (owner 2026-12-21). Quest gear gets no Drop, Stash, Salvage or Store (owner 2026-12-19); a fight hides what `fightAllows` refuses. Lines name a worn item's handle or the pile ref. Each press is checked by its command's own finder: `heldIn` over the action's places (Take out's one place, Look at's `heldListed`), else `quaffsPile`, `eatsPile`, `storesPile` (by key) or `salvagesPile`, `throwsPile` (by ref). When a press leaves the level unbuilt the deck goes back one step (`buttons.RefreshStay`). Tested by `touch_held_test.go` |
| `touch_interact_trade.go` | shop, bank, storage, craft and forage: `shopShown` (sends nothing, unlike `actions.RefuseIfShopClosed`), `merchantsHere`, `dealer` (the room's one merchant mob, owner ruling R23; none when any merchant here is not clearly seen), `recipeItems`, `recipeHolds`, `lastCraftHere`, `craftLevel` (Disenchant's items by `ruleDisenchant`; an enchant's slot pick, `slotPickOpens` and `slotLevel` over `enchantRule`), `storageLevel` (List, Stow, Put in over `ruleStorable` with lines "storage add @pile:<key>", Take out over `ruleStored` with lines "storage remove @<uuid>"; both stay open), `actions.ForageableBiome` |
| `touch_targets.go` | the target selector (plan 3d; see "Targets: start here" above): the rules, `selectFor`, `eachCandidate` and the face reads (`countOf`, `listed`, `oneHostileRef`, `oneRaisable`), the item helpers (`selTapItem`, `selPickItems`, `selPickLevel`, `offersMore`), `cellKey` (an item keeps its cell by ref, but a figure seen only as a shape by its `Figure #N` label, so a cell never relabels in a way that tells a player from a creature, B40), the press-time checks `carries`, `carriedAnywhere`, `findsItem` and `inContainer` over `poolHolds`, `carriesPile` (a stack button's: a copy of its pile is still in the pack, found by `FindInBackpack` reading the pile ref), `dealsPile` (Sell's and Appraise's: `actions.FindToSell` still finds a copy), `storesPile` (Put in's: storage add still stores a copy of its pile, through `storageFindAddable` and `storageTakes`), `inStorage` (Take out's: `Storage.FindItem` still finds its slot's handle), Recover's food and potions (plan 3b-1b: kinds `tkFood` and `tkPotion`, rules `ruleFood` and `rulePotion`, listed with a place each, `placePack` or `placeBandolier`, in the finder's own order: the pack then the bandolier for food, the bandolier then the pack for potions; `recoverTakes` is what the command takes, `actions.EatTakes` or `actions.QuaffTakes`; the press checks `eatsPile` and `quaffsPile` find the pile as the line will, through `actions.FindFood` and `actions.FindPotion`), and `wornHolds` and `bothHold` for the enchant slot pick, `lockTarget` and `holdsKey` (over `keyFor`, the test unlock and lock use), and the spell targets; the room nouns in Look's list (3n: `nounCandidate`, `namedFigures`, `hasNoun`) |
| `panel_item_actions.go` | Stage 4b Inventory & Equipment panel actions (`#780`, `#1088`): `PanelCollection`, `ParsePanelCollection`, `PanelActionCategory`, `PanelItemAction`, `PanelItemActions` (reusing `heldActions`, `lanternHood`, `shopShown`/`dealer`, `HasSpell("identify")`, and shared `canDropWornItem` in canonical `Inspect` → `Use` → `Room` → `Dispose` bucket order), and atomic `DropWornItem` (verifying `canDropWornItem` before `Remove` and backpack presence before `Drop`). Tested by `panel_item_actions_test.go` |

### Menus of one option (#1044)

A menu that only groups actions is marked `buttons.Item.Group`; holding one,
it gives way to that action, and as the only choice it is skipped
(`internal/buttons/rollup.go`). A menu that asks who or what is never marked,
even with one choice (owner 2026-12-18, on Steal: "Each is a real decision").
Marked: More's Recover and Stealth (`entryItem`), each companion
(`companionsLevel`), Cast's schools and Rhetoric (`schoolItem`), Scout
(`lookLevel`), a screen reader's Special attacks (`tapLevel`), Corpse with one
corpse (`corpseItem`), Open with one lock (`openItem`) and Craft with no
recipe (`craftItem`, so Disenchant takes its place). A lone Defuse keeps Open
in front of it: it rolls once and can spring the trap, where Pick lock opens
its own mini-game first. `groupRules` in `touch_rollup_test.go` names every
menu that may be marked, with its reason; a new mark goes there first.

### More and Hint (`touch_more.go`, `touch_hint.go`, plan 3b-1a; `touch_recover.go`, `touch_companions.go`, plan 3b-1b; `touch_people.go`, `touch_party.go`, plans 3b-1c-2 and 3b-1c-3; `touch_character.go`, plan 3b-2a; wide decks, plan 3b-3)

On wide decks (`buttons.GridWide`), `buttons` promotes `More`'s groups and
`Hint` into columns 6+ and places `buttons.CellContext3` in the first spare
extra cell during combat (`touch_combat_context.go`'s `contextSlots` checks
`buttons.HasContext3(ctx)` so all three contextual slots are planned when a
spare cell exists). Tested end-to-end by `touch_wide_test.go`.

`moreProvider` fills the `buttons.RoleMore` role; its face always opens
More's level and reads nothing. `moreTop` is More's level in deck order
(plan 3b-1a amendment M2): `moreEntry` rows with their `verbs`, button and
level, where an entry with `group` set is a group (its `label`, opening a
level of its own entries, shown while one of them is). Built here:
Character (`touch_character.go`: one `personAct` per screen of the player's
own, always shown; `leaderboard` only while its module registered the
command, `leaderboardRuns`, and never in a fight, as typed),
Companions (`touch_companions.go`: `companionsItem` while the player has a
companion; `companionsLevel` lists one button per companion in list order,
twins numbered " #N", each line naming it by `companionRef` (the name or
`N.<name>`, as `GetCompanion` finds it), its path and every press check
carrying `companionKey` (`holdsCompanion`); under one, `companionActions`:
Look, Assist keyed by what the press does (`assist on` or `assist off`,
labelled "Assist: off" or "Assist: on", press check `assistIs`), and
Dismiss unless `dismissRefused` or a fight (its line opens `dismiss`'s own
question); `actionWords` names the level's actions for the list button's
aria), then Recover (`touch_recover.go`: one posture entry per move,
`postureItem` and its press check `holdsPosture`, both reading
`postureOffered`, out of a fight `postureRow` offers it; then Eat or drink,
`eatItem` and `eatLevel`, and Quaff, `quaffItem` and `quaffLevel`, one
button per pile with a line `eat`, `drink` or `quaff @pile:<key>`, levels
that stay open; the last one taken goes back one step to Recover,
`buttons.RefreshStay`, tested in `touch_stay_back_test.go`), then Party (`touch_party.go`: `onePartyItem` is Accept,
Decline, Leave, Disband or Split gold, bound to its one party; `inviteLevel`
by `ruleInvite`; `memberVerb` is Kick or Promote, listing the members the
command finds, in any room; `lootRules` are the three loot modes' words, and
Loot's label says the mode now; `mayLead` and `mayLeave` hide the leader's
tools and Leave during a fight, as the commands refuse them. `inParty` tells a
member from someone only invited, which `parties.Get` does not), then People
(`touch_people.go`: `personAct` rows, each a typed command shown while its
`when` holds and pressed through `stillOffers`; a switch is two rows keyed by
what the press does; `followLevel` by `ruleFollow`; `assistItem` while
`assistNow` finds the member a bare assist helps, by `assistDefault`, against
a foe the player can make out; `spokenSwitches` says a shortened switch whole
in its group's aria), then
Stealth
(Sneak, Shadow with a pick of who by `ruleShadow`, Hood or Unhood by
`lanternHood`), then Hint (`hintMoreItem`, runs `hint`), then Help
(`helpMoreItem`: a tap runs `help`, a long press, `LongSub`, opens
`helpLevel`). `openEntry` walks a path down the table. In a fight an entry
shows only if `fightAllows(verb)` says so for the verb it runs (its line's
verb, or the entry's first verb for an item that opens), read from the
command registry's `AllowedInCombat` (never copied). Asleep,
`buttons.moreGroupShown` drops the groups that read the room. The `tutorial`
and `discord` player commands were removed (owner 2026-12-12); Dewey's
tutorial and the tutorial rooms stay.

Help's long level (M3) is `helpCategories(user)`: one button per category
typed `help` lists, read from `helpIndexFor` (`help.go`, the one index the
`help` command renders too), in its order (the template ranges a map, so
sorted), then one Skills button (`helpSkillsKey`). A category whose own name
has a help page (`helpPageExists`, the check the index's `Missing` uses) taps
to `help <category>` and long-presses (`LongSub`) to its topics, minus its own
name; one with no page opens on a tap. A topic runs `help <topic>`. Admin topics, topics with no help page and
commands under no heading are left out. Topics sit at depth 3, the owner's
exception to the nesting rule.

`hintPlace(ctx)` is the one rule for where Hint is brought forward: row 5's
first cell on a sideways phone awake (`buttons.CellShortcut1`), Interact's
place on every grid asleep (`buttons.CellHint`, as Wake takes the
other-exits place), or nowhere (awake upright or wide, in a fight, in The
Void, or past a first quest with none active). `hintProvider{slot}` is
registered once per cell, kind `hint`. It uses `Character.HasActiveQuest`,
the same rule `Hint` uses. Interact lists no Hint; Hint stays in More always.

Asleep, Interact's cell is empty (owner ruling R22). The guards that run the
real provider are in `touch_interact_guard_test.go`: guard 1 (every button's
line resolves its object and runs), guard 4 (depth and Back), guard 5 (what
cannot be seen yields no button) and the label half of guard 7 (no two items
of one level read alike).

## Touch renew shortcut, Corpse trigger & Hood refresh (plan 3g-3)

- `touch_renew.go`: registers `CellShortcut2` (`Kind: "dropped-condition"`,
  guarded to `StateFree`) and exports shared `renewOfferFace`, `renewTriggerSpec`,
  `renewLevelFace`, and `renewOfferByKey` reused by `touch_combat_context.go`
  (D9 combat contextual top rank in chronological drop order).
- `touch_interact_floor.go`: attaches `LongTrigger` (`corpseTriggerSpec`) to
  `Interact > Corpse` and appends the D30 labelled trigger item in `corpseLevel`
  on screen-reader connections.
- `hood.go`: reuses `Character.AdjustableLightRecords()` and emits
  `events.EquipmentChange{UserId, StateOnly: true}` on both `Hood` and `Unhood`.

## Refining (`refine.go`, CE-3)

- `Refine` (`usercommands.go`: `refine`, disallowed in combat and when downed)
  wraps `actions.ListRefinableMaterials` for bare `refine` (listing carried raw
  materials grouped by item and quality grade with counts and target refined
  names) and `actions.Refine` for `refine [poor|fine] <material>` (delivering
  player-facing success, failure, and refusal copy plus sight-gated room
  emotes via `SendTextVisualHidingNames`).

## Gear Power-Level Color Bands in Inventory (`inventory.go`, CE-5)

- `Inventory` (`inventory.go`): on the `Carrying:` line, resolves the viewer's
  spec via `item.GetSpecFor(user.UserId)` and renders the styled base name via
  `item.BaseDisplayNameFrom(iSpec)` (honoring authored `DisplayName` /
  `:colorpattern`, `casing.Title`, `WithMaterialQuality`, and gear power-level
  color bands without revealing hidden enchant adjectives), wrapping in
  `<ansi fg="itemname">` only when `styledName` emits no `<ansi fg=` tag.
