# GMCP Module Context

## Overview

The `modules/gmcp` package implements the GMCP (Generic Mud Communication
Protocol) sub-negotiation layer that pushes structured JSON payloads from
the server to GMCP-aware clients (web client, Mudlet, etc.). Each
`gmcp.<Name>.go` file is a self-contained module: it registers event
listeners in its `init()` function and emits `GMCPOut` events to deliver
payloads to connected clients. All modules follow the same
listener/payload pattern; this document covers the `Char.Automation`
module (Phase 1–4) and the `Char.Vitals` additions from Phase 3.

## Char.Automation Module (`gmcp.Automation.go`)

### Purpose

Keeps the web-client automation panel in sync with the player's
server-side macro and alias data. On any change the module pushes a
fresh `Char.Automation` payload over GMCP so the panel reflects the
current state without a full page reload.

### Outbound Payload

Module name (as sent over GMCP): **`Char.Automation`**

```json
{
  "macros":    [{ "key": "=1", "commands": "wave;say hi" }, ...],
  "aliases":   [{ "name": "ms", "command": "cast mind-spike" }, ...],
  "ticks":     [{ "id": "abc123", "name": "My Timer", "commands": "forage;rest",
                  "intervalSec": 30, "enabled": true }, ...],
  "triggers":  [{ "id": "def456", "name": "Auto-heal", "pattern": "* hits you*",
                  "commands": "cast heal", "enabled": true,
                  "queueMode": "back",
                  "condition": {
                    "sourceKind": "pool_pct",
                    "sourceKey":  "hp",
                    "op":         "below",
                    "values":     ["40"]
                  },
                  "thenCommands": "cast heal",
                  "elseCommands": "" }, ...]
}
```

All arrays are sorted by key/name/id for stable ordering. Fields:

| Field                       | Type     | Description                                        |
|-----------------------------|----------|----------------------------------------------------|
| `macros[].key`              | string   | Macro slot identifier (e.g. `"=1"`)               |
| `macros[].commands`         | string   | Semicolon-delimited command string                 |
| `aliases[].name`            | string   | Alias name (e.g. `"ms"`)                          |
| `aliases[].command`         | string   | Expanded command string                            |
| `ticks[].id`                | string   | Unique identifier for the tick                     |
| `ticks[].name`              | string   | Human-readable label shown in the panel            |
| `ticks[].commands`          | string   | Semicolon-delimited command string                 |
| `ticks[].intervalSec`       | int      | Fire interval in seconds (minimum 1)               |
| `ticks[].enabled`           | bool     | Whether the tick is currently active               |
| `triggers[].id`             | string   | Unique identifier for the trigger                  |
| `triggers[].name`           | string   | Human-readable label shown in the panel            |
| `triggers[].pattern`        | string   | Wildcard pattern; `*` captures into `$1`, `$2`, … |
| `triggers[].commands`       | string   | Commands run when pattern matches (no condition)   |
| `triggers[].enabled`        | bool     | Whether the trigger is currently active            |
| `triggers[].condition`      | object?  | Optional condition; `null` when not set            |
| `triggers[].thenCommands`   | string   | Commands run when condition is true (may be empty) |
| `triggers[].elseCommands`   | string   | Commands run when condition is false (may be empty)|
| `triggers[].queueMode`      | string   | `""` (fire immediately, default), `"back"` (add to end of action queue), or `"front"` (add to front — priority) |

**`triggers[].condition` shape** (when present):

| Field        | Type     | Values / notes                                          |
|--------------|----------|---------------------------------------------------------|
| `sourceKind` | string   | `"pool_pct"` / `"conditions"` / `"capture"` / `"target"` / `"cooldown"` |
| `sourceKey`  | string   | Disambiguator: pool name (`"hp"`, `"sp"`, `"cp"`), capture index (`"$1"`), ability name, or empty for others |
| `op`         | string   | Operator string (see table below)                       |
| `values`     | []string | Operand(s); single-element for most sources, multi for target list |

Operators by `sourceKind`:

Read off `evalTriggerCondition` in `webclient-pure.html`, which is the only
thing that interprets these; `users.TriggerCondition`'s docstring is looser
than the code.

| `sourceKind`  | `op` values                          | `values` element(s)             |
|---------------|--------------------------------------|---------------------------------|
| `pool`        | `below`, `above`, anything else means equals | `["40"]` (percent, 0 to 100); `sourceKey` is `hp`, `sp` or `cp` |
| `status`      | `exclude`, anything else means include | `["poisoned"]`, matched case-insensitively against each `Char.Conditions` map KEY with any `#n` suffix stripped (not the entry's `name`, which can carry a stack count) |
| `capture`     | `contains`, anything else means equals | `["some text"]`; `sourceKey` is `$1`, `$2`, ... |
| `target`      | `notoneof`, anything else means oneof | `["troll","orc","goblin"]`, matched against the engaged enemy's name |
| `cooldown`    | `notready`, anything else means ready | ignored; the check is the one shared `special-move` tag |

When a condition is present, `commands` is ignored; `thenCommands` and
`elseCommands` drive behaviour. An empty string for either branch means
"do nothing" for that outcome.

**Available-pool-% note:** pool percentages for the `pool_pct` source
are computed against the player's usable (unreserved) pool, not the
raw total. The client derives this from `Char.Vitals` fields:
`hp_reserved`, `stamina_reserved`, `conviction_reserved` (see
`Char.Vitals` section below).

### Push Triggers

The module registers two event listeners in `init()`:

| Event                        | When it fires                                         |
|------------------------------|-------------------------------------------------------|
| `events.PlayerSpawn{}`       | Player logs in — sends the full current state         |
| `events.AutomationChanged{}` | Any macro, alias, tick, or trigger is changed/removed |

Both listeners call `sendAutomation(userId)`, which:
1. Looks up the `UserRecord` for the given `UserId`.
2. Skips silently if GMCP is not enabled for that connection
   (`isGMCPEnabled(connectionId)`).
3. Calls `buildAutomationPayload(...)` to assemble a sorted, stable
   payload including macros, aliases, ticks, and triggers.
4. Enqueues a `GMCPOut{UserId, Module: "Char.Automation", Payload: ...}`
   event for delivery.

### Event Emitters

`events.AutomationChanged{UserId}` is emitted by:

- `internal/usercommands/set.go` — `cmdSetMacro`: after any `set =#`
  or `set =# command` that adds, updates, or clears a macro slot.
- `internal/usercommands/alias.go` — `Alias`: after any
  `alias name=value` or `alias name=` that creates, updates, or
  removes a custom alias.

### Inbound GMCP

Ticks and triggers are managed exclusively through the web panel via
inbound GMCP messages — there is no typed command for either. The web
client sends binary GMCP frames to `gmcp.go`'s `HandleIAC` switch:

| Inbound message          | `kind` gate  | Action                                          |
|--------------------------|--------------|-------------------------------------------------|
| `Char.Automation.Set`    | `"tick"`     | Create or update a tick on the `UserRecord`     |
| `Char.Automation.Remove` | `"tick"`     | Delete a tick by `id` from the `UserRecord`     |
| `Char.Automation.Set`    | `"trigger"`  | Create or update a trigger on the `UserRecord`  |
| `Char.Automation.Remove` | `"trigger"`  | Delete a trigger by `id` from the `UserRecord`  |

`Char.Automation.Set` payload shape for a **tick**:
```json
{ "kind": "tick", "id": "abc123", "name": "My Timer",
  "commands": "forage;rest", "intervalSec": 30, "enabled": true }
```

`Char.Automation.Set` payload shape for a **trigger**:
```json
{ "kind": "trigger", "id": "def456", "name": "Auto-heal",
  "pattern": "* hits you*", "commands": "cast heal", "enabled": true,
  "queueMode": "front",
  "condition": { "sourceKind": "pool_pct", "sourceKey": "hp",
                 "op": "below", "values": ["40"] },
  "thenCommands": "cast heal", "elseCommands": "" }
```

`Char.Automation.Remove` payload shape (same for tick and trigger):
```json
{ "kind": "trigger", "id": "def456" }
```

After processing, either handler emits `events.AutomationChanged{UserId}`
to re-push the full `Char.Automation` payload to the client. Unknown
`kind` values are silently ignored.

`users.SetTick` / `SetTrigger` refuse past the caps in `config.yaml`
(`Network.MaxAutomationTicks` 50, `MaxAutomationTriggers` 100,
`MaxAutomationFieldLength` 1000 characters in any text field, condition values
included, `MaxAutomationConditionValues` 50) with `users.ErrAutomationFull` or
`ErrAutomationTooLong`, storing nothing. Changing a tick or trigger already
kept is never refused for the count. A tick's commands, or a trigger's then
or else commands, may hold at most `users.MaxCommandChain()` commands
(`Network.MaxPendingInputs`), `ErrAutomationTooManyCommands` past it, except a
chain left unchanged from its save. `refuseAutomation` sends the player
`refusal.AutomationLimit`, `refusal.CommandChainTooLong` or
`refusal.AutomationTooLong` and re-pushes nothing.

The `Char.Automation` payload carries `maxCommands` (that same limit). It is
pushed on login, so the client has it before an editor can open; the macro,
tick and trigger editors (`attachChainCount` in `webclient-pure.html`, rules in
`static/js/commandchain.js`) show a live "3 of 10 commands" count under each
commands field, the warning in words past it, and keep the editor open on
Save (an `onSave` returning false). Each field compares with the chain it
holds as saved (the trigger's then commands for both the simple and the
if/else Then field, its else commands for Else), so an unchanged old long
chain still saves in either layout, as on the server. The macro editor has
no saved chain: `set =N` checks every macro it stores. Without `maxCommands` they use 10, the
shipped value; the server enforces the limit either way.

See `docs/superpowers/specs/completed/2026-06-07-web-client-automation-panel-design.md`
for the full Phase 2–3 design.

## Char.Automation — Action Queue (Phase 4)

### Purpose

Phase 4 added a client-side FIFO action queue so that multiple triggers
firing at once (e.g. several conditions expiring simultaneously) do not stomp
each other. Instead of sending all commands immediately, each trigger with
a non-empty `queueMode` pushes its resolved command onto the queue, which
drains one entry per shared ability cooldown.

### `queueMode` field

The `queueMode` field is included on every trigger in both the outbound
`Char.Automation` payload and the inbound `Char.Automation.Set` message.

| Value      | Behaviour                                                         |
|------------|-------------------------------------------------------------------|
| `""`       | Fire immediately (default, backward-compatible)                   |
| `"back"`   | Append to the end of the action queue                             |
| `"front"`  | Prepend to the front of the queue (priority); multiple concurrent |
|            | `"front"` entries preserve their arrival order (priority FIFO)   |

### Client-side queue behaviour

The queue is implemented entirely in the web client (not on the server).
Key rules:

- **Shared cooldown gate.** Kick, trip, bash, grapple, taunt, rally,
  warcry, and every spell share one cooldown tracked as
  `Commands.State.cooldowns["special-move"]`. The queue drains one entry
  only when that cooldown is free.
- **Dedup.** A trigger whose resolved command is already present in the
  queue will not add a second entry.
- **Cap.** The queue holds at most 10 entries.
- **Ephemeral.** The queue is cleared on: the Clear button in the panel,
  `Commands.State.mode == "downed"` (death), and any page reload or
  reconnect. It is never persisted to the server.
- **No auto-retry.** If a queued command fails (e.g. concentration lost),
  the queue does not re-add it. Authors should write a companion trigger
  that matches the failure message and re-queues the command.

### Panel UI

Triggers that are currently in the queue are highlighted and floated to
the top of the Triggers tab. A badge on each shows its position (1 =
next to fire).

## Char.Vitals — Reserved-Pool Fields (Phase 3)

### Purpose

The `Char.Vitals` payload was extended in Phase 3 to expose the
**reserved** portion of each resource pool. The web client uses these
values to compute a player's _usable_ pool for trigger condition
evaluation: pool-percent conditions compare against the unreserved
fraction, not the raw total.

### Additional Fields

These three fields were appended to the existing `Char.Vitals` payload
(`gmcp.Char.go`) in Phase 3:

| Field               | Type | Description                                        |
|---------------------|------|----------------------------------------------------|
| `hp_reserved`       | int  | HP currently set aside and unavailable for use     |
| `stamina_reserved`  | int  | Stamina currently set aside and unavailable         |
| `conviction_reserved` | int | Conviction currently set aside and unavailable    |

### No field in Char.Vitals carries `omitempty`

`Char.Vitals` is a full-state **snapshot**, republished whenever a pool moves,
and every field is always sent. This is load-bearing, not tidiness.

Under `omitempty` a value of exactly zero dropped the key from the JSON
entirely, and a client that merges each payload over the previous one (the
normal Mudlet idiom) then kept rendering the last non-zero reading. A U7
playtest caught it live: the payload arrived as
`{"hp":118,"hp_max":437,"stamina_max":429,...}` with no `stamina` key at all
while stamina was genuinely exhausted, so the client's stamina bar stayed put
at the exact moment the number mattered most.

The three `*_reserved` fields follow the same rule even though a zero there
means "no reservation" rather than "an empty pool": a reservation that **ends**
must be observable, and omitting the key transmits that transition as silence,
leaving a stale reserved band drawn on the bar.

`TestCharVitals_ZeroPoolsAreSentAsZero` (`gmcp.Vitals_test.go`) asserts key
PRESENCE, not value, and fails if `omitempty` is reintroduced on any field.
Do not add it back.

### When Char.Vitals is sent: on change, checked each round

Most pool changes queue no `events.CharacterVitalsChanged`: combat damage, a
spell's stamina or conviction cost, a reservation starting or ending, and
stamina and conviction regen (the round regen hook compares health only). So
`gmcp.CharVitalsWatch.go` checks once a round (`vitalsWatchHandler` on
`NewRound`): for every GMCP client it builds the payload
(`buildVitalsPayload`, which `GetCharNode` also uses) and, when it differs
from the last `Char.Vitals` actually sent to that user, queues
`CharacterVitalsChanged`. That one event already fans out to `Char.Vitals`
with `Char.Conditions`, `Party.Vitals` and `Commands.State`. The baseline is
recorded in `buildAndSendGMCPPayload` whenever a `Char.Vitals` or full `Char`
payload goes out (`recordSentVitals`), so an event-driven push is not echoed
the next round, and a round with no change sends nothing. Playtest
2026-10-17: the web client's Vitals window froze until the player moved.
`gmcp.CharVitalsWatch_test.go` covers it. Before adding a new emitter of
`CharacterVitalsChanged` for a pool change, know that the watcher already
delivers it within a round; an emitter is only worth it where a round's delay
matters.

### Client Usage

The client trigger engine reads these fields from each incoming
`Char.Vitals` event and caches them alongside the raw pool values.
When evaluating a `pool_pct` condition the available (usable) value is:

```
usable     = current - reserved
usable_max = max - reserved
usable_pct = usable / usable_max   (clamped 0–1)
```

For example, if `hp = 120`, `hp_max = 200`, and `hp_reserved = 100`,
then `usable = 20`, `usable_max = 100`, and `usable_pct = 20%`. A
condition of "HP below 30%" would therefore be true in this state, even
though raw HP (60%) is well above 30%.

## Char.Conditions: the one timed-state list (conditions unification, 2026-09-12)

`Char.Conditions` (`gmcp.Char.go`) is a map keyed by each held record's plain
spec name, one entry per listed record, built by `buildConditionsPayload(ch)`. There used to be TWO payloads that
overlapped: `Char.Affects`, built from the conditions collection, and an older `Char.Conditions`
list built from the combat condition slice. Those condition records ARE the conditions
now, so there is one payload, carrying the whole `Char.Affects` shape plus the
qualitative `duration` word the old list contributed.

`GMCPCondition`, one entry:

| JSON key | Go field | What it carries |
|---|---|---|
| `name` | `Name` | `conditions.DisplayName`: the spec name, plus the live stack count above one ("Bleeding (3)") |
| `description` | `Description` | its description |
| `duration_max` | `DurationMax` | total duration in SECONDS (`RoundsToSeconds`), or -1 for a permanent condition |
| `duration_cur` | `DurationLeft` | remaining duration in seconds, or -1 for a permanent condition |
| `duration` | `Duration` | the qualitative word: `sustained`, `briefly`, `for a while`, `extended` |
| `type` | `Type` | the INSTANCE's `Condition.Source` (the applier's own string: "spell", "heal spell", "prone recovery", ...), falling back to `unknown` |
| `affects` | `Mods` | the spec's `StatMods`, name to int |

Things worth knowing before touching it:

- **`type` is the source, not a category.** It is whatever the applier passed
  as `source`, so it is stable per producer and not an enum. This is what
  `Char.Affects` always put there; the retired `Char.Conditions` list put
  `ConditionType.DisplayName()` there instead, so a client that switched on
  `type` to identify a condition must stop.
- **`duration_cur` is read off the INSTANCE; `duration_max` is not.**
  `conditions.GetDurations` derives the remaining rounds from the held record's
  `TriggersLeft`, not the spec's authored `triggercount`. Reading the spec
  default is what made a 50-round Enchant Withdrawal on a 10-trigger record
  report a negative duration. The total it returns alongside is still the
  spec's `triggercount × round interval`, floored at the instance's remaining
  rounds (`max(totalRounds, roundsLeft)`) so that same 50-round withdrawal
  reports a total of 50 rather than 10.
- **A repeated name gets a `#n` suffix**, because the map is keyed by name and
  two records can present the same spec name. `nameIncrement` is ONE
  counter for the whole payload, not per name: the first collision anywhere
  takes `#1`, the next `#2`, whatever names they were.
- **Hidden and secret records are left out**, by `ConditionSpec.Listed`, the same
  predicate the `conditions` command uses (owner ruling 2026-09-14): being
  told you are hidden is a tell you should not get, and a secret record is
  bookkeeping the player is not meant to see. The map is built by
  `buildConditionsPayload(ch)`. The key is the plain spec name.
- **Client triggers match the KEY, not `name`.** A stacking record's `name`
  carries its live count ("Bleeding (2)"), so `evalTriggerCondition` in
  `webclient-pure.html` strips any `#n` suffix from each map key and compares
  that, case-insensitively. `tools/webclient-tests/trigger-status-key-match.js`
  pins it.
- **Push triggers.** It ships with `Char.Vitals` on `CharacterVitalsChanged`
  (`vitalsChangedHandler`), so any pool move republishes it, and on its own
  from `conditionTriggeredHandler` on `events.ConditionsTriggered`.
- **`Char.Affects` is retired.** There is no builder for it. A client that
  requests it falls through to the bottom of `GetCharNode`
  (`gmcp.Char.go`) and the server logs `Bad module requested`, exactly as for
  any unknown module. Two places in the web client read `Char.Conditions`:
  `updateStatusPanel` renders the chips, and `evalTriggerCondition` reads the
  same map to gate a `status`-kind trigger by condition name.

## Char.Inventory: stack keys and marks (touch 3b-0a, 2026-12-10)

`Char.Inventory`'s pack, bandolier and bag items are built by `stackItems`
(`gmcp.Char.go`; `buildBackpackItems`, `buildBandolierContainer`,
`buildComponentBagContainer`), which runs `items.Stacks` over the list (the
character's `SpoiledNow` for the pack and bandolier, nil for the bag). Each
item's `stack` is the handle of its stack's first member, and `mark` is that
stack's `items.Stack.Marks` joined by ", " ("turned", "quest gear"), the same
words `inventory` prints. `name` stays the plain name (the web client picks
the icon by name). Worn slots carry no `stack`. The web panel draws one tile
per `stack` (`invStackItems` in `webclient-pure.html`). Tested by
`gmcp.Char_inventory_stack_test.go` and `tools/jstest/inv-stack.test.js`.

## Char.Enemies: sight-gated (M4d PR 2, 2026-09-20)

`Char.Enemies` (`gmcp.Char.go`) lists every mob fighting in the viewer's
room (`roomInfo.GetMobs(rooms.FindFighting)`), one `GMCPCharModule_Enemy`
per mob:

| JSON key | Go field | What it carries |
|---|---|---|
| `id` | `Id` | `mob.ShorthandId()` |
| `name` | `Name` | the mob's name, or `a figure` / `something` (see below) |
| `hp` | `Hp` | current HP, or `0` when unseen |
| `hp_max` | `MaxHp` | max HP, or `0` when unseen |
| `engaged` | `Engaged` | true for the viewer's current combat target |

**Owner ruling 4 (2026-09-20): this payload rides the same sight gate as
the fight prompt's `{target}` token** —
`messaging.ReaderSight(user.Character, roomInfo)`, the same decision
`userrecord.prompt.go`'s `promptTargetSight` reads. Before this ruling,
GMCP undid the whole darkness effort: room text read "Something slashes
you!" while a modern client's enemy panel showed the mob by exact name with
a live HP bar. `canSee` is computed ONCE per call (it depends only on the
viewer and room, not on which mob), not once per mob in the loop.

When `canSee` is false, the ROW STAYS (a scripted client still needs to
know the fight is ongoing) but identity and current numbers are stripped,
matching what the prompt withholds:

- `Name` becomes `messaging.UnseenNoun(sight)`: `a figure` at shapes,
  `something` with no sight, the words the combat lines use (#455).
- `Hp` and `MaxHp` are both set to **`0`**, not omitted.

**Zeroed, not omitted, is deliberate.** `TestCharVitals_ZeroPoolsAreSentAsZero`
(`gmcp.Vitals_test.go`) documents the real incident this pattern exists to
avoid: a client that merges each payload over the last one kept rendering a
stale prior HP reading when a field simply dropped out of the JSON.
Omitting `Hp`/`MaxHp` here would reopen that same hole from the enemy
panel — a caching client would keep showing the last SIGHTED reading
straight through a blind stretch, which is a worse leak than a uniform
`0`.

**This is a binary gate, not a three-verdict one.** Unlike combat's
narration, which reads the three-verdict `SightDecision` and treats
`SightShapes` as its own tier (`internal/combat/context.md`),
`Char.Enemies` has no "a figure" middle ground: it matches the prompt's
existing binary behaviour (`CanSeeClearly`).

**A hidden mob the viewer does not perceive has no row at all**
(`Character.Perceives`, messaging M6 slice 4). Unlike darkness, hiding is
not a reader's sight problem: the room lines name a hidden mob to nobody,
and a hidden caster is in combat for its whole fold (owner ruling R6), so
any row would leak it. A see-hidden viewer gets the full row.
`TestCharEnemies_HiddenMobListedOnlyToAPerceiver` pins both halves.

## Item names are per-viewer (finder-only baubles, owner ruling 2026-09-29)

Item names in the backpack, the bandolier, the component bag and
`Room.Info.Contents.Items` are the recipient's own view
(`items.Item.NameFor(user.UserId)`), so a finder reads their own
finder-only bauble; every other payload uses the viewer-agnostic name.

## Char.Sight: the player's light band (lighting plan 5d, 2026-09-30)

`Char.Sight` is one field, `{"band": "dark" | "shapes" | "faces" |
"dazzled"}` (`GMCPCharModule_Payload_Sight`), built in `GetCharNode` from
`messaging.LightBand` for the player in their current room (`sightBand`; an
unloaded room reads faces, passed as an untyped nil) and carried in the full
`Char` payload. The web client tints the Game window's border by it
(`webclient-pure.html`, `"Char.Sight"` handler; `dashboard.css`
`#panel-feed.sight-*`; `tools/webclient-tests/sight-border.js`).

- **Push trigger.** `sightBandChangedHandler` answers
  `events.SightBandChanged`, which `internal/lightnotice.Check` queues only
  when the band changes: the 3d notice cadence (every command, combat round,
  move, login, and the light commands). Not on `Char.Vitals`, which rides
  every pool change and would recompute the room's light on each.
- **No room contents.** The band is the player's own, and the text already
  tells them how well they see.

## Room.Info and Comm say follow sight (sight gates close-out, #252, 2026-10-08)

`GetRoomNode` (`gmcp.Room.go`) reads `messaging.ParticipantSight(user.Character, room)` once per
call, for every lane including the sub-module requests:

- **SightNone:** `name` and `description` are empty; `exits` and `exitsv2` are empty maps;
  `Contents.Items`, `Containers`, `Players` and `Npcs` are empty lists. Empty, not omitted, the
  Char.Enemies rule, so a merging client drops the last sighted reading. The room id, `area`,
  `environment`, `symbol` and `coords` stay: they place the player on a map they hold.
- **SightShapes:** the room reads, but every occupant is `unseenOccupant`: name `a figure`
  (`messaging.UnseenNoun`), empty `id` and `adjectives`, `aggro` kept.
- **NPC talk marker (#375 R9):** each entry in `Contents.Npcs` carries `marker`, a string
  (`[!]`, `[?]`, `[*]` or empty) from `rooms.NpcMarker`, asked only at `SightFull`. It replaced
  the NPC `quest_flag` boolean; the item payload's `quest_flag` is unchanged.
  `npcMarkersChangedHandler` answers `events.NpcMarkersChanged` (queued by
  `conversation.RefreshMarkers`, e.g. when a quest token lands) with a
  `Room.Info.Contents.Npcs` update.
- **Rosters and containers follow the text lane:** players and NPCs are listed only when
  `Character.Perceives` them (the `rooms.GetDetails` rule), and a hidden container the viewer has
  not discovered (`HasDiscovery`) is not listed, as in `look`.
- **Re-push on light:** `sightBandChangedHandler` (`gmcp.Room.go`) answers
  `events.SightBandChanged` with Room.Info, and, only when that sight newly puts the room on the
  map (`actions.MarkRoomMappedIfSeen` returns true), a `GMCPZoneUpdate`. A room already mapped
  re-sends no Zone.Map: it would be identical, and an explored map is about 271 KB
  (2026-10-24). `gmcp.Char.go` answers the same event
  with Char.Sight; both listeners run.
- **Map (owner ruling R5):** `go.go` maps a room only through `actions.MarkRoomMappedIfSeen`, so
  a room walked in the dark stays off `Zone.Map` until seen; rooms already mapped stay.

`Room.Info` exits come from `rooms.KnownExits` through `buildRoomExitsInfo`
(#781): only exits the viewer knows (a secret exit once found), room,
mutator and temporary exits. Each `exitsv2` entry has `kind` (`compass`,
`vertical`, `diagonal`, `named`, `temporary`), `id` (the movement button id,
`internal/buttons`), `label` (only when the button text is not the exit's name:
an instance portal's zone, from `rooms.ForDeck`; a portal the viewer may not
enter keeps no `id`) and `details` (`secret`; `locked` means locked now;
`player_has_key`, `player_has_pick_combo` on any lock; `own_portal`, the
viewer's own instance portal, `rooms.IsOwnPortal`, which the deck lists first
among portals to one zone; the combination counts
only at the lock's current rotation, `characters.HasKey`). Top level: `dark`
(the viewer sees nothing; the exit maps are then empty), `moves` (the six T
directions to their fixed ids, always sent) and `darkmarks` (T direction to
`wall` or `locked`). The builder reads `rooms.KnownExitsAt` with the sight
`GetRoomNode` already holds, so one `Room.Info` asks `ParticipantSight` once.
Building `Room.Info` issues the player's per-room ids and replaces the set
they held (`buttons.MovementIds`); the same exits in the same room keep the
held set. Building it also clears the player's dark marks once the room is
not dark to them (`buttons.DarkMarks`). A temporary exit that shares a
permanent exit's name is listed once, as the permanent exit, since that name
reaches the permanent one (`Room.FindExitByName`).

`Room.Info` is kept current by `gmcp.RoomExitsWatch.go` (#781, spec "Kept
current"), the `Char.Vitals` watcher's pattern: once a round
(`roomExitsWatchHandler` on `events.NewRound`) each GMCP user's exit half
(`buildRoomExitsInfo`, with one `ParticipantSight` read) is turned into a
string by `roomExitsSignature` (room, dark flag, each `exitsv2` entry's name,
kind, id, destination and details, the dark marks) and compared with the last
one sent (`lastSentRoomExits`, recorded in `buildAndSendGMCPPayload` for every
full `Room.Info`). `Room.Info` is re-sent only on a change: a door unlocked or
relocking on its timer, a temporary exit coming or going, a secret exit found,
the light changing, a key or combination gained. A round with no change sends
nothing. `events.RoomExitsChanged` (a dark mark, a stale button press, or a
secret exit newly found) sends `Room.Info` at once (`roomExitsChangedHandler`). On a find
(`SecretExitFound`) it also queues `GMCPZoneUpdate`, so `Zone.Map` goes out
through its one sender (`GMCPZoneModule.buildAndSend`): the web client gets a
partial map (the #650 diff), normally the changed room alone, or the full map
when it is the first map or follows a resync; a telnet GMCP client gets the
whole map as on every update. A dark mark sends no `Zone.Map`. Tests in
`gmcp.SecretExitFound_test.go`, which also checks that the exits line,
`Room.Info` and `Zone.Map` agree on one find. `roomChangeHandler` clears the mover's dark marks
(`buttons.ClearDarkMarks`, ruling 4); `despawnHandler` forgets the player's
ids and marks (`buttons.Forget`) and the record (`forgetSentRoomExits`).
Measured 2026-11-25 (scratch benchmark, 100 GMCP players in lit rooms of seven
exits, Ryzen desktop): about 0.75 to 0.95 ms for the whole pass, 47
allocations per player, once every 4-second round.

`Comm.Channel` say goes through `sayDeliveries` (`gmcp.Comm.go`), one payload per listener,
matching the text lane (`actions.sendSpoken`): `sender` is the name at clear sight, `A figure`
at shapes, `Someone` at none or when `events.Communication.SpeakerHidden`; a player speaker's
words skip deafened listeners, an NPC's do not (ruling 6); a say with `TargetUserId` reaches
only that player; a listener in `events.Communication.ExcludeUserIds` (an ambient say they
were over budget for, #317) gets no payload, as they got no room line. Both find the
speaker's room through `commSpeakerRoom`.

`Comm.Channel` shout goes through `shoutDeliveries` (owner 2026-11-07): the speaker's room
exactly as say, then every room from `Room.ForEachAdjacentRoom` with `sender`
`Someone (<exit>)`, the listener's exit back toward the shouter, as the game text's "from the
<exit> direction"; through a secret exit that listener has not found it is `Someone (nearby)`
(`Room.HeardThroughExit` on the `ExitTo` `ForEachAdjacentRoom` passes, asked once per room, #781 owner ruling 16). A player's shout skips deafened listeners next door; an NPC's reaches them.
The web client files `shout` into the Chat window as "<sender> shouts: <words>". Other
channels are unchanged.

`Comm.Channel` whisper goes through `whisperDeliveries`: the target reads the sender's name,
and a player sender also gets a copy with `sender` "You (to <target>)" so their Whisper tab
shows both sides. A mob's whisper reaches only its target.

An admin `broadcast` announcement rides the broadcast lane as one targeted `Communication`
per online player (`TargetUserId` set), deafened players included, as the tips do.

## Module index

Every `gmcp.<Name>.go` file follows the same shape: register in `init()`, emit
via `GMCPOut`. `gmcp.go` holds the shared plumbing. Read the file for its exact
payload schema and push triggers — this table is the map, not the schema.

| File | Package | What it carries |
|------|---------|-----------------|
| `gmcp.go` | — | Module registration, `GMCPOut`, shared helpers |
| `gmcp.Char.go` | `Char` | Vitals, stats, status — the core player feed. `Char.Info` carries `account`, `name`, `class`, `race` and `screenreader` (the account's screen reader setting, always sent, false included, so the web client on every device follows it). `userSettingChangedHandler` re-pushes `Char.Info` on `UserSettingChanged{Name: "screenreader"}` |
| `gmcp.Automation.go` | `Char.Automation` | Triggers, macros, aliases, the action queue |
| `gmcp.Room.go` | `Room` | Current room: description, exits, occupants |
| `gmcp.ClientDisplay.go` | `Client.Display` (inbound) | A web client's `{"cols": n}`. Websocket only, whole numbers only, clamped to `users.MinWrapWidth`..`users.MaxAutoWrapWidth`, written to `Display.ScreenWidth` only when it changes, through `users.StoreReportedCols` (shared with the `/ws?cols=` value read on connect). The web client sends it (`static/js/displayreport.js`) on connect, again on a reconnect, and after a column or row change has held for 250ms. The payload also carries `rows` (whole number), stored for websocket connections through `users.StoreReportedRows` (clamped to `pager.MinScreenRows`..`pager.MaxSize` since touch plan 3f, so a sideways phone's 9 rows are stored as 9; written to `Display.ScreenHeight` only when it differs); a payload without `rows` keeps the stored height. The payload may also carry `screenreader` (bool), stored on `ClientSettings.ScreenReader` for websockets only through `users.StoreReportedScreenReader`; it is kept as it was when absent or not a bool. The client (`static/js/screenreader.js`) sends it with every width report, and alone when the player types the phrase. It may also carry `deck {rows, cols, reserved, touch, cellChars}` (#779), stored per connection through `users.StoreReportedDeck` (cleaned and clamped, written only on a change); a change expires any open level and sends `Char.Buttons` with reset for the new grid (`buttonsDeckChanged`). When `deck` or `cols` is reported for a logged-in user, `clientDisplayHandler` calls `u.MaybeSendSmallScreenNotice()` (#777) |
| `gmcp.Zone.go` | `Zone` | The `Zone.Map` snapshot the web mapper draws, plus `party` and `full`; sent as a diff (see "Zone.Map is sent as a diff") |
| `gmcp.ZoneDiff.go` | (none) | `zoneDiff`, the pure decision of what `Zone.Map` to send, and `roomFingerprint` |
| `gmcp.CharVitalsWatch.go` | `Char.Vitals` | The once-a-round on-change check that keeps `Char.Vitals` current (see "When Char.Vitals is sent") |
| `gmcp.RoomExitsWatch.go` | `Room.Info` | The once-a-round on-change check that keeps `Room.Info`'s exits, locks, dark flag and dark marks current for the touch buttons (#781) |
| `gmcp.Party.go` | `Party` | Party roster and member vitals. The full `Party` package goes out on `PartyUpdated` and also to a member on `PlayerSpawn` (and once more the next round): a reconnect inside the zombie window keeps the party, and without the push the fresh client had `Party.Vitals` but no `Members`, so the web client's Vitals window showed the viewer twice (playtest 2026-10-17) |
| `gmcp.Comm.go` | `Comm` | Channel messages |
| `gmcp.Item.go` / `gmcp.Item_refs.go` | `Char.Items` | Inventory and equipment, plus item reference data |
| `gmcp.Quest.go` / `gmcp.Quest_refs.go` | `Quest` | Quest tracker state and quest reference data |
| `gmcp.Mob.go` | `Mob` | Mob presence and vitals for the room panel |
| `gmcp.Mutation.go` | `Mutation` | Mutation roster and reveal events (`Char.Mutation`; a `Silent` gain pushes no card, #680) |
| `gmcp.Action.go` | `Action` | Clickable action affordances |
| `gmcp.Menu.go` | `Char.Menu` | Whether a game menu or prompt is open (`{open}`); see "Char.Menu" above |
| `gmcp.InputDone.go` | `Char.Input.Done` | A typed web client line is done: its number and whether a menu or prompt is open (`{seq, menu}`); see "Char.Input.Done" below |
| `gmcp.InputQueue.go` | `Char.Input.Queue` | The player's pending client commands filled or freed (`{depth, full}`); see "Char.Input.Queue" below |
| `gmcp.Commands.go` | `Commands` | Command state, modes, cooldowns |
| `gmcp.Behavior.go` | `Behavior` | Behaviour-tree state (admin/builder tooling) |
| `gmcp.Build.go` | `Build` | The admin web building tools' data feed. The whole builder is off (owner 2026-10-28, #375 phase 6 postponed until more big arcs land): `refuseWebBuilder` refuses every `Build.*` message in `handleBuildOp` before dispatch. The handlers stay for its return; the two doors in `buildQuestUpdate` are dormant until then: the loop door (`questDeps.loopWorld`, `loopVerdict`) and the destination check boot runs (`questDeps.destinations`, `destinationVerdict`; each refuses only the findings the save adds and warns about the quest's own standing ones) |
| `gmcp.Delete_refs.go` | `Build` | The boot doors' checks for `Build.Room.Delete`, `Build.Item.Delete` and `Build.Mob.Delete`: `questRefsWithoutRoom` / `questRefsWithoutItem` / `questRefsWithoutMob` run the quest loop with the id gone and `dialogueRefsWithoutItem` the dialogue door, each returning only what the delete adds. `roomQuestRefs` backs `buildDeps.questRefs` (the room delete refuses, naming each quest and where); `itemQuestRefs` backs `refIterators.questRefs` in the item reference scan, which no longer walks quest rewards itself; `mobQuestRefs` backs `mobRefIterators.questRefs` in the mob scan, which no longer walks quest triggers itself (and covers a step `destination:` block's `mob`) |
| `gmcp.CharOp.go` | `Char.Input.Cleared` (inbound) | `GMCPCharOp` + `handleCharOp`: inbound state-touching `Char.*` ops, deferred to MainWorker; see "Char.Input.Cleared" below |
| `gmcp.ButtonPress.go` | `Char.Button.Press`, `Char.Button.Open` (inbound) | `pressButton` / `pressButtonAs`: a touch button id (and long flag) run as typed input; `openButton`: a level; see "Char.Button.Press" and "Char.Buttons" |
| `gmcp.Buttons.go` | `Char.Buttons`, `Char.Button.Level` | The touch deck's top level, sent on change to deck connections, and levels; see "Char.Buttons" |
| `gmcp.Relay.go` | `Companion.Relay.*` | The companion key relay: installs `companionai.SetRelaySender`, forwards inbound relay messages to `companionai.RelayInbound` |
| `gmcp.Game.go` | `Game` | Game-level metadata |
| `gmcp.World.go` | `World` | World-level state (weather, time) |
| `gmcp.Mudlet.go` | `Client.GUI` | Mudlet-specific package download support |

The `_refs` files exist because reference data (item and quest definitions) is
large and static: it is pushed once rather than on every update, and the live
payloads carry ids that index into it.

## Char.Menu: is a menu or prompt open (`gmcp.Menu.go`, #375 phase 0)

Payload: `{"open": true|false}`. The web client queues ticks and triggers
while it is `true`; telnet clients with GMCP can read the same signal.

- Pushed on `events.MenuChanged` (queued by `internal/users` when a player's
  first game menu or prompt opens or the last one closes).
- Queued at priority `-1` (lower pops first). `internal/users` queues
  `MenuChanged` and then the menu text, so a default-priority frame would land
  after the text and a client trigger matching the text could fire before it
  knows a menu is open. Every `Char.Menu` frame shares that one priority, so a
  close cannot overtake a re-push.
- A reconnect reuses the user record, so an open menu survives it but the fresh
  client starts unpaused. The module re-sends `{"open": true}` on `PlayerSpawn`
  and again on the next `NewRound`, only when a menu or prompt is open. A fresh
  client already assumes closed, so `false` is never re-sent.
- `Char.Action.Try` (`gmcp.CharOp.go`, plan 3g-1): gates every trigger and
  tick through `actions.AutomationReadiness(actor, req.Cmd)` (deferring with
  `PauseStaleness: true` while `MenuOrPromptOpen()`, asleep, or at the input
  queue cap `actionQueueFullReason`), echoes `Seq`, and returns resolved
  `Spell` on fired casts so `static/js/actionqueue.js` can match
  `Char.Action.Interrupted` even through user aliases. Every exit from that
  handler must reply, or the client parks its action queue. On an AI-port
  connection each Try first spends one command from the same per-round budget
  typed lines use (`connections.ConnectionDetails.AIRateLimited`); a Try over
  the budget is not run, the connection gets the typed path's drop line, and
  the reply is status `rejected`, reason `rate limit`. Other ports have no
  budget.
- `Char.Automation` (`gmcp.Automation.go`): `GMCPAutomation_Payload` includes
  `TriggerWindowRounds` (`configs.GetTouchConfig().TriggerWindowRounds`) and
  `GMCPAutomation_Trigger` includes server-owned `Source` and `Key` (cleared
  unconditionally on `Char.Automation.Set` ingress).
- `Commands.State` (`gmcp.Commands.go`): `GMCPCommandsState` includes
  `Round` (`util.GetRoundCount()`) and `Asleep` so the client's action queue
  counts real rounds rather than mid-round vitals/combat pushes.

## Char.Input.Queue: the pending command queue filled or freed (`gmcp.InputQueue.go`)

Payload: `{"depth": n, "full": true|false}`. Owner rulings 2026-11-25: each
player's client may have `Network.MaxPendingInputs` (10) commands waiting
(`internal/events` `pending_inputs.go`).

- Sent on `events.InputQueueChanged` without `Refused`, to any GMCP client,
  only when the queue fills (`full: true`) or frees (`full: false`), never once
  per command.
- On `Refused` (the first command refused in a full spell) every client, the
  web client too, gets `refusal.InputQueueFull` as one plain line: a refusal
  always prints, and a line typed into the web client's command box would
  otherwise vanish with only the controls greyed. A refused typed line is
  reported again at most once a second within the spell (`internal/events`).
- `full: false` comes when the queue drops two below the cap
  (`events.freeAt`), not one, so steady input at the cap does not flicker the
  greying.
- The web client (`webclient-pure.html` `setInputQueueFull`) puts
  `input-queue-full` on `body` while full: `dashboard.css` greys the touch deck,
  the trigger and tick rows and the macro and alias chips, and the automation
  list's click handler sends nothing from a row or chip (the on/off switches
  still work). A closed socket clears it. Held by
  `tools/jstest/webclient-input-queue.test.js`.

## Char.Button.Press: a touch button (`gmcp.ButtonPress.go`, #781)

Inbound `Char.Button.Press {"id": "..."}` is deferred to MainWorker through
`GMCPCharOp` like the other `Char.*` ops; a payload that is not a string `id`
does nothing. `pressButton` resolves the id with `buttons.Resolve` (a fixed id
`m1`..`m6` is its bare direction in any room; a per-room id is `go <exit>`
only in the room it was issued for, to the player it was issued to) and queues
the line as typed input
(`CommandFlagged(line, events.CmdTyped|events.CmdFromClient|events.CmdButton)`,
plus `events.CmdButtonStay` for a stay level's item since 3a-1,
the current turn) through the same per-user input queue as typing, so it obeys
everything typing does: combat, conditions, quest gates, dark marks, and a
menu or page stop treats it as typing. It is a command from the client, as a
Try is: it counts against the player's pending inputs and runs at the client
pace. Refused at the cap, nothing is queued and the player gets
`refusal.InputQueueFull` through `Char.Input.Queue`'s `Refused` path (the
press carries `CmdTyped`, so it is reported as a refused typed line is); a
press has no result frame and is never retried, since the player may have
moved by then. On an AI-port connection a press spends one command from the
same per-round budget as typed lines and Try (`AIRateLimited`, checked in
`handleCharOp` before `pressButton`, so a stale or prompt-time press spends
too); over the budget it is dropped with the typed path's line. Tests in
`gmcp.ButtonPress_queue_test.go`. A stale id (never issued, another
player's, another room's, empty or overlong) answers `refusal.StaleButton`,
one line that never repeats the id, and queues `events.RoomExitsChanged`,
which re-sends `Room.Info`. That event merges per player while queued, and a
stale press that finds one waiting (`events.IsQueued`) adds no second line, so
a run of stale presses reads one line and builds `Room.Info` once. A choice
(an answer of a talk, a prompt question or a page stop; touch plan 3f) is
resolved first, with `buttons.ResolveMenu`, before the prompt gate
(`pressChoice`): refused at once as stale (`stalePress`) when its owner is
no longer `users.UserRecord.AnswerOwner()`, else queued with its owner
through `CommandAnswer(line, CmdTyped|CmdFromClient|CmdButton, owner)`, so
it answers the question it was issued for (C9). `world.processInput` checks
the owner again when the line runs, before the pager, and a press whose
owner has gone queues `events.ButtonStale` (C8). Every other press keeps
the prompt gate (D13, narrowed by R5): `pressButtonAs` does nothing for a
T, role or shortcut press while a prompt is open, and `world.processInput`
drops a `CmdButton` line with no owner silently if a prompt opened after
the press was queued (its `InputDone` still fires, and its pending input
slot was already freed as the queue popped it; tests in
`world_button_press_test.go`). Under a prompt, a press whose id names
nothing (`buttons.Resolve` fails and `buttons.Site` is "", which includes an
item of a level the prompt's opening expired) is refused as stale with one
line, never dropped silently (C88). A game menu needs no such drop: `RouteMenuInput`
has no free-text case, so an `AcceptText` menu takes free text only as a
prompt question. Guard 1 (round trip) for movement ids, destination included,
is `internal/usercommands/button_roundtrip_test.go`.

Since touch plan 3a-1 (#779) the payload may carry `long`, and an id that is
not a movement id resolves through `buttons.Press` (`pressButtonAs`): a
role through its provider, a shortcut only while it shows the content its id
was issued for, a level item only while its level is open in the same room
and state and its object is still seen. A press in a level that stays open
is noted (`buttons.NoteStay`) and its line carries `events.CmdButtonStay`,
the only flag that makes `world.processInput` queue `events.ButtonLineDone`.
A stale id of any kind resets the deck (`stalePress`, `answerReset`): the
open level expires at once and a deck connection gets `Char.Buttons` with
reset through the merged `GMCPButtonsUpdate`.

## Char.Buttons and Char.Button.Level (`gmcp.Buttons.go`, `gmcp.ButtonPress.go`, #779)

The touch deck's protocol, server side (touch arc spec 3, section 6). Only a
deck connection gets these (`deckConnection`): a web client whose
`Client.Display` deck shows in a shape `buttons.GridOf` knows. Telnet,
Mudlet and the AI port get nothing new.

- `Char.Buttons {state, top, side, reset, note}` is `buttons.BuildTop` (`note`
  and `side` omitted when empty; `side` is the special attack buttons for the
  Health tab out of a fight, plan 3c). A button also carries `plain` (a
  special attack drawn without the dotted edge), `health` (its slot on the
  Health tab grid) and `flee` (the fight's Flee), each omitted when empty.
  `sendButtons` ends a player's fight record out of a fight even with no deck
  built. A once-a-round
  check (`buttonsWatchHandler`) sends it only when `buttons.Signature`
  differs from the last one sent (`lastSentButtons`), so idle rounds send
  nothing. It goes out with `reset` when an open level expires: a state
  change (the round check, at once), and through the queued
  `GMCPButtonsUpdate{UserId, Reset}` a room change
  (`buttonsRoomChangeHandler`), a new deck (`buttonsDeckChanged`), a stale
  press or an Open answered reset (`answerReset`). A reset keys apart from a
  plain update and merges per player while queued, so a run of stale presses
  or Opens in one pass builds the top once and sends one frame;
  `buttonsUpdateHandler` expires the open level again as a reset goes out.
  The round watcher and the update share `refreshButtons(u, reset)`, which
  expires a level built in a state the player has left and sends with
  reset, so a state change seen by an update goes out once (plan 3f C36).
- Since touch plan 3f (C11) the top is also checked, through the merged
  `GMCPButtonsUpdate` (signature-compared, deck connections only,
  `queueButtonsUpdate`), after every `InputDone` (`buttonsInputDoneHandler`,
  registered `events.Last`, for every line, a press's included) and on every
  `events.MenuChanged` (`buttonsMenuChangedHandler`). A talk list giving way
  to a card, a new question, a page stop, or a fight closing a talk reaches
  the deck at once, not at the next round. `buttonStaleHandler` answers
  `events.ButtonStale` (a choice press refused in `world.processInput`) as a
  stale press: `refusal.StaleButton` and the deck reset.
- A change into or out of a fight (`events.CombatStateChanged`, queued by
  `internal/characters`' combat observer only when CombatPhase crosses Idle)
  checks the top too (`buttonsCombatStateChangedHandler`) and pushes
  `Commands.State` (`GMCPCommandsModule.combatStateChangedHandler`). The
  round watcher is registered at this module's init, before `main.go`
  registers `hooks.DoCombat`, so it samples before the round's combat: a
  player whose fight ended between rounds and who is committed again by the
  mob's next swing would otherwise see the free deck, with no Flee, for up
  to a round. `Commands.State` had no such lag (`newRoundHandler` only
  queues `GMCPCommandsUpdate`, built after `DoCombat` in the same pass); its
  push here serves a change outside a round. (The typed `break` these lines
  once named was removed 2026-12-04, plan 3c O16.)
  Signature dedupe keeps a fight's sends within guard 9's bound.
- A screen reader change resets the deck like a deck change, because the
  fold (`internal/buttons/fold.go`, D30) changes every level: by the
  connection's report (`Client.Display` in `gmcp.ClientDisplay.go`, when
  `users.StoreReportedScreenReader` says it changed) or by the account
  setting (`buttonsSettingChangedHandler`, on `UserSettingChanged` named
  `screenreader`). Interact registers through the `internal/usercommands`
  import.
- `Char.Button.Open {id, seq, long}` is on the MainWorker list
  (`GMCPCharOp`); `openButton` answers every one, with a
  `Char.Button.Level {seq, parent, back, items, more, stay, state, room}`
  echoing `seq` or with `Char.Buttons` reset (`sendLevel`, `answerReset`; a
  reset carries no `seq`, it sends the client to the top whatever Open it
  waited on). It spends nothing from the AI port's budget and has no budget
  of its own: a current Open asks one provider for one level and replaces
  the level held before; only the merged reset builds the whole top.
- A `stay` level is rebuilt, with its first `seq`, when
  `events.ButtonLineDone` says a noted press's line has run
  (`buttonLineDoneHandler`, P1); only a `CmdButtonStay` line queues it.
  One the press left unbuilt answers the level above it with the same
  `seq` and `parent` (`buttons.RefreshStay`, owner 2026-12-21), sent as an
  ordinary `Char.Button.Level`, or reset when that does not build either.
- `buttonsPlayerSpawnHandler` drops the open level and the last-sent record
  on a login or reclaimed session and queues an immediate `GMCPButtonsUpdate`
  (`queueButtonsUpdate`) so the deck opens as soon as the player enters the
  world (including The Void, #988); `buttonsDespawnHandler` sends an empty
  reset `Char.Buttons` frame to deck connections so the client hides the deck
  and clears stale buttons immediately on logout/quit, then calls
  `forgetSentButtons` and `buttonsFailureForget`.
- **Provider failures are contained per player and per site.** Every call
  into a provider runs inside `containButtons(userId, site, f)`, which
  recovers a panic (a provider's, or `buttons.ShortcutId`'s deliberate one
  for a face with no `Key`, or `checkItem`'s for a bad level item), logs it
  with the user id, the site and a stack, and skips that player this time.
  `lastButtonsFailure` holds the failure last logged for each user and site,
  keyed by `buttonsFailureKey` (the panic value's type and its text with
  each run of digits made `#`, so a panic naming a round or an id is one
  failure) (`buttonsFailureNew` says whether a failure is new,
  `buttonsFailureOK` clears one site after a good run there,
  `buttonsFailureForget` clears the player), so a button that fails every
  round or every tap logs once. The sites: `top` (the round watcher and a
  queued update, including the reset an Open falls back to after a panic),
  `stay refresh`, and `open <button>` and `press <button>` (named by
  `buttons.Site`, so a level item or Back, whose id is new on every build,
  keeps one site; an id not held shares `stale`).
- **Guard 9 (cost), `gmcp.ButtonsCost_test.go`, owner ruling 2026-11-28:** at
  most three `Char.Buttons` sends in ten fixture fight rounds (a dim that
  follows per-round busy state fails it; a can-fail case plants one);
  the per-round build allocates at most twice the `Room.Info` check's
  allocations and bytes (runs everywhere, `-race` included); and takes at
  most four times its time, best of three. Its growth from one creature to
  four is pinned exactly in allocations and closely in bytes
  (`TestButtonsWatch_TheRoundBuildGrowsNoFasterPerCreature`, #779 plan 3d,
  measured with `bytesPerRun`). The time test and the slope test call
  `skipMeasureUnderRace` (`timing_race_skip_test.go`), which skips under
  `-race` (the race detector moves timing ratios and adds allocations of its
  own), so CI runs them in the "Buttons cost timing" step of
  `.github/actions/codegen-and-test/action.yml`, without `-race`; a test that
  calls the helper must be named in that step's pattern.
- What each state carries (`buttons.cellShown`): free and asleep the T, the
  roles and the shortcut cells (the other-exits cell free only, Interact
  hidden asleep), combat the roles, Flee, the special attack and contextual
  cells and `shortcut-2`, and
  prompt, pages and dialogue their choices (`buttons.choiceTop`, with
  `Top.Note` "Type your answer" for a free-text question, whose empty top
  the client draws as the deck before the question, greyed, plan 3f C103,
  and "Page N of M" at a page stop). Interact is the production provider (registered through
  the `internal/usercommands` import). Guard 9 also bounds the choice
  states' idle rounds (`TestButtonsWatch_AChoiceStateSendsOnceThenNothingWhileIdle`,
  `TestButtonsWatch_ATalkListsIdleBuildReusesItsHeldTop`), and
  `TestButtons_AFightClosesTheTalkAndTheDeckShowsTheFight` holds owner
  ruling 3 on the wire.

## Char.Input.Done: a typed line is finished (`gmcp.InputDone.go`, web client plan 6)

Payload: `{"seq": n, "menu": true|false}`. `seq` is the line's number (the web
client and `main.go` `countLineFrame` both count text frames from the socket's
open); `menu` is `user.MenuOrPromptOpen()` after the line.

- Web client only: sent when `isWebClientConnection` and `isGMCPEnabled` hold.
  Telnet GMCP clients get nothing new.
- `world.go` `queueInputDone` queues `events.InputDone` at
  `events.InputDonePriority` (99): after every event that writes a command's
  text or opens a menu (highest today 50), before the prompt redraw at 100.
  The handler queues the frame at default priority, so it follows those
  frames. `TestInputDonePriority_NothingElseQueuesAtOrAbove` holds the line.
- Never carries the line's text (spec 2026-11-14, R7), so a password typed at a
  prompt is not echoed back.
- The phone keyboard waits on it: `hotinput.js` `createSendWait` holds a
  non-chat line until its `seq` arrives, then keeps the keyboard up if `menu`
  is true and closes it otherwise. Chat lines keep it up without waiting.

## Char.Input.Cleared: the web client's box is empty (`gmcp.CharOp.go`, plan 3c O9)

Inbound, empty payload (the web client sends `{}`; it is not read). It is on
the `GMCPCharOp` list in `HandleIAC`, because it touches the user record, and
`handleCharOp` calls `users.(*UserRecord).EndSecretLineAside`: a pending
set-aside (K31, a fight dropped a masked question) ends and the input
unmasks, so the client's ticks and triggers run again. With none pending it
does nothing and nothing is replied. While the player has client commands
queued (`events.PendingInputs(uid) > 0`) it returns `events.CancelAndRequeue`
and runs after them: a line sent before the box emptied (Enter on the
password, held a tick by `world.go` `clientInputWaits`) takes the set-aside
and never runs as a command. Deferred, never dropped, so a queued button
press cannot leave the hold stuck.

- The server tells the web client a set-aside began or ended with the raw
  commands `SETASIDE:true` / `SETASIDE:false` (`users.SyncTextMask`, on a
  change, websockets only, after `TEXTMASK`). The client
  (`webclient-pure.html` `reportBoxClearedIfEmpty`) sends `Char.Input.Cleared`
  once when `SETASIDE:true` arrives with an empty box, or when the player
  empties the box by hand (an `input` event) while one holds. After sending
  it, or after any line `SendData` sends while one holds (`setAsideLineSent`,
  O12: that line takes the set-aside, so no report follows), Enter in the
  still-masked box sends nothing until the unmask (`setAsideHoldsEnter`,
  O11).
- O13: a line of the client's still unanswered by `Char.Input.Done` when
  `SETASIDE:true` arrives may be the line the server sets aside, so Enter is
  held and no report goes (`inferSpendFromLineInFlight`). That line's Done,
  with no `SETASIDE:false` before it, releases the hold, and so does
  hotinput.js `MENU_WAIT_CEILING_MS` (2 seconds) when no Done comes (a line
  refused at the queue cap gets none); then an empty box reports. This relies
  on `SETASIDE:false` reaching the client before the Done of a line that took
  the set-aside: `SyncTextMask` writes it to the socket's one ordered queue
  while the line is handled, and the Done is an event written later in the
  pass. An O12 hold is never released this way. If hotinput.js does not
  load there is no ceiling, so nothing is inferred and O13 is off.
- What this leaves open: a server more than 2 seconds behind (the ceiling
  passes before the line is handled), and a third-party client's trigger
  taking the set-aside (K31). Lines the client sends itself (`quit`,
  `set screenreader`, macro and alias saves) take a pending set-aside and
  are set aside, as since K31. The report's deferral also waits for commands
  queued after it, so rapid presses prolong the hold until they stop.
- Held by `tools/jstest/webclient-automation-pause.test.js` (K5 to K21) and
  `gmcp.InputCleared_test.go`.

## Char.Quests: destination fields (`gmcp.Char.go`, #375 phase 4)

`GMCPCharModule_Payload_Quest` carries the focused quest's destination, from
`questengine.ResolveDestination` (other quests leave these empty). Five fields
are new, beside the older `target_room`, `next_room` and `next_dir`:

| Field | Meaning |
|---|---|
| `target_kind` | `anywhere`, `room`, `mob`, `area`, `zone` or `unknown` (`questengine.DestKind`) |
| `target_label` | the area or zone name, else the NPC's name |
| `target_rooms` | the destination's template rooms in the player's zone, for the map wash |
| `inside` | the player stands in the destination |
| `guide` | `questengine.GuideLine`, the same line the `quest` command prints |

`target_room` is now the nearest destination room on the player's map (0 when
it lies in another zone, where only `next_dir` guides). `roomChangeHandler`
re-sends Char.Quests on every move, since all of these depend on the player's
current room.

The web client reads them in `gmcp.js` (slice 2): the quest handler passes
`{targetRoom, nextRoom, nextDir, kind, targetRooms}` to
`RoomGridSVG.setQuestMarker`, which draws a brass wash with a dashed outline
over `target_rooms` that are on the map (`_drawQuestWash`) and a brass pin on
`target_room`. The wash carries no words: the Map's Location / Destination bar
(`static/js/mapwhere.js`) names the place (plan 7, owner P1). The quest panel
shows `guide`. `tools/webclient-tests/quest-destination-map.js` runs it, and
`quest-destination-demo.html` draws it in a browser.

## Char.Quests: status `done` (`gmcp.Char.go`; web client base plan 7)

A `Char.Quests` row's `status` is `ready` or `waiting` for a finished
repeatable (`finishedRepeatQuests`), and `done` for a quest finished for good
(`completedQuestRows`, from `usercommands.CompletedQuestIds`; constants
`questStatusReady`, `questStatusWaiting`, `questStatusDone`). The web client's
Quests panel (`static/js/questtabs.js`) splits the rows into Active, Repeat and
Completed tabs; `done` rows are the Completed tab and carry a name only.

## Char.Quests: abandon (`gmcp.CharOp.go`, `gmcp.Char.go`; #375 phase 5)

- `GMCPCharModule_Payload_Quest.Abandonable` (`abandonable`, omitted when
  false) is `usercommands.Abandonable`: active, unfinished, not secret, and
  some NPC offers it through a topic that can show again while it is shelved. The web panel greys its Abandon item when it is false.
- Inbound `Char.Quests.Abandon {id}` is routed in `gmcp.go` `HandleIAC` with
  `Char.Quests.Focus` into `GMCPCharOp`, and handled in `handleCharOp`: it calls
  `usercommands.AbandonQuest` and sends the reply with
  `usercommands.SendQuestLogLine`. `AbandonQuest` queues the `MarkerOnly`
  quest event that re-sends `Char.Quests`, so the handler queues no
  `GMCPCharUpdate`. `Char.Quests.Focus` now calls `usercommands.FocusQuest`.

## Gotchas

- **The web client is the primary consumer of every one of these.** A payload
  change is a client change; check `_datafiles/html/public/static/js/gmcp.js`
  before altering a field name.
- **`Zone.Map` is fog-of-war filtered** by `Character.VisitedRooms` before it is
  sent; see `internal/mapper`'s `Snapshot`. A room joins `VisitedRooms` only
  when the player makes something out there (`actions.MarkRoomMappedIfSeen`,
  #252 R5). `gmcp.Room.go`'s `sightBandChangedHandler` answers
  `events.SightBandChanged` too: it maps the room if now seen, re-sends the
  map, and re-sends `Room.Info`, so lighting a torch in place refreshes both.
  `zoneMapVisited` (`gmcp.Zone.go`) builds the snapshot's room set and adds
  the current room only when the player's `ParticipantSight` is not
  `SightNone`, so a login in the dark does not name the room (#382 playtest).
- **`Zone.Map` draws explored rooms of other zones** (owner, 2026-07-30).
  A zone's map stops at its border (#375 phase 4), so `buildAndSend` draws
  `mapper.WebMap`, the zone's map plus the map of every zone its border
  exits reach, and bounds the visited set by its `HasRoom`. On shipped data
  it gives master's payload for every room (1,305 rooms, a fully and a half
  explored character, compared 2026-10-28 against 8534cf6a1);
  `TestZoneMap_ExploredRoomsOfAJoinedZoneMatchMaster` pins a two-zone fixture
  to master's payload. The builder's `sendZoneMapFull` takes its rooms from
  the same view (`WebMap.RoomIds`): the zone's own rooms, then same-plane
  rooms of other zones within 2 cells of the zone's box as `foreign`. On
  shipped data every zone's builder payload matches 8534cf6a1 (48 of 48);
  `TestSendZoneMapFull_ForeignRoomsMatchMaster` pins a fixture.
- **`Zone.Map` is sent as a diff (#650), to the web client only.** A telnet
  GMCP client (Mudlet scripts, other tools) was written against a map that is
  every room and may not merge a partial, so `buildAndSend` sends it the whole
  map with `full: true` on every update and keeps no state for it.
  `isWebClientConnection` (`gmcp.go`) tells them apart by the `WebClient` name
  `onNetConnect` gives every websocket, the same test `dispatchGMCP` frames on.
  For the web client, `GMCPZoneModule.zoneSent` holds,
  per user id, what was last sent (`zoneSentState`: connection id, zone, floor
  `cz`, sorted party, a fingerprint per room), guarded by `zoneMu` and cleared
  by `zoneDespawnHandler` on `events.PlayerDespawn`. `buildAndSend` still
  builds the snapshot each time and asks `zoneDiff` what to send: the whole map
  with `full: true` for a new connection id, a zone change or a floor change;
  otherwise `full: false` with only the rooms whose fingerprint is new or
  different; and nothing at all when no room and not the party changed (the
  usual step into a known room). A room the mapper has no position for
  (`GetCoordinates` errors) gets `cz` = `noMapCoordinate` (999999999999999999),
  the z `Room.Info` reports for it, so stepping into or out of it is a floor
  change on both sides and brings a full map. `party` is on every `Zone.Map` (`[]` when
  none), and a party change alone sends a partial with no rooms. Rooms are
  never removed, because the visited set only grows. `roomFingerprint` hashes
  each exit in a sorted order, because `mapper.Snapshot` builds exits from a
  Go map. Anything that changes what a room looks like must reach the
  snapshot, or the client never hears of it. The builder's `sendZoneMapFull`
  (`gmcp.Build.go`) always sets `full: true`; `build.html` ignores a
  `full: false` play map, which would otherwise shrink the editor canvas. The
  web client (`setZoneSnapshot` in `static/js/gmcp.js`) resets on `full` and
  merges otherwise, and no longer relies on a full map after every step: it
  rebuilds party markers that moved, `centerOnRoom` re-fogs tokens whose
  distance band changed, and the `Room` handler leaves a room a snapshot drew
  as it is (`fromSnapshot`). Every rebuild of a placed token goes through
  `_rebuildTokenGroup`, which redraws the room's stair ticks: they live in the
  token's group and `drawnVerticalTicks` would otherwise stop them being
  drawn again. `tools/webclient-tests/zone-map-diff.js` runs it.
- **`Zone.Map.Resync` keeps the two in step (#650).** If the web client's map
  is wiped by anything other than a `full: true` map, the server, which only
  sends what changed, would never redraw it. Two client paths do that: the
  `Room` handler resets when `Room.Info`'s zone or floor differs from the last
  one, and `setZoneSnapshot` resets on a partial whose zone or floor differs
  from what is drawn. Both call `RoomGridSVG.requestResync`, which sends GMCP
  `Zone.Map.Resync` (payload `{}`) through the page's `onResync` option. The
  server keys zone and floor exactly as `Room.Info` does (a room with no map
  coordinates included), so its full map follows every `Room` handler reset;
  the handler's wait, `RoomGridSVG.RESYNC_GRACE_MS` (15 s), is a fallback and
  not the normal path. It must outlast a full map of about 273 KB on a slow
  link: the 2 s grace it replaced made such a link fetch the map twice. A
  full map cancels the wait and never asks, so a full map that itself resets
  cannot loop, and a second wipe inside the wait does not ask twice. A
  resetting partial asks at once. On the server `HandleIAC` queues
  `GMCPZoneResync{ConnectionId}` (it runs on the connection goroutine), and
  `zoneResyncHandler` on MainWorker resolves the user, deletes its `zoneSent`
  entry and queues `GMCPZoneUpdate`, so the next map is full. A connection
  with no logged-in user is ignored. Repeated requests collapse (owner ruling
  2026-11-25): `GMCPZoneUpdate` is unique per user and `GMCPZoneResync` per
  connection, and `zoneResyncHandler` answers a player at most once per tick
  (`resyncTurn`, cleared on despawn); a request in a tick already answered
  waits for the next (`CancelAndRequeue`) rather than being dropped.
- **`GMCPZoneUpdate` is unique per user** (`UniqueID` is
  `GMCPZoneUpdate-<userId>`), so requests queued for one player in one tick
  merge into one snapshot build and one send (a secret exit found while
  following, plus the move). Keeping only the first loses nothing: every
  producer (`roomChangeHandler`, `sightBandChangedHandler`,
  `zoneResyncHandler`, `roomExitsChangedHandler`) carries only the user id,
  and `buildAndSend` reads the player's room, visited rooms, found exits and
  party when it runs. A resync that merges into a request already queued
  still gets a full map, because that request runs after the resync deleted
  `zoneSent`. The builder's `sendZoneMapFull` sends its own `GMCPOut` and
  never goes through `GMCPZoneUpdate`.
- **Emit only on change where you can.** These push on room change and round
  boundaries; adding an unconditional per-round emit to a large payload is a
  bandwidth regression that will not show up in a local test.
- **`HandleIAC` runs on the per-connection goroutine, not MainWorker.** Any
  inbound handler that reads or writes shared game state (`rooms.*`, `mobs.*`,
  `u.Character`, the room manager) races the world tick and can trigger Go's
  uncatchable `fatal error: concurrent map read and map write`. Do not do that
  work inline: queue an event and handle it on MainWorker, as `GMCPBuildOp` /
  `handleBuildOp` (`gmcp.Build.go`), `GMCPCharOp` / `handleCharOp`
  (`gmcp.CharOp.go`) and `GMCPZoneResync` / `zoneResyncHandler`
  (`gmcp.Zone.go`, no payload) and `GMCPClientDisplay` / `clientDisplayHandler`
  (`gmcp.ClientDisplay.go`) all do. **Copy the payload** when you queue it — it
  aliases the IAC read buffer, which is reused once `HandleIAC` returns.
- **`Companion.Relay.*` is the one inbound family handled inline.**
  `Companion.Relay.Response`, `.Ready` and `.Gone` touch no game state, so
  `relayInbound` (`gmcp.Relay.go`) resolves the connection's user and hands a
  COPY of the payload to `companionai.RelayInbound` on the connection
  goroutine; the aicompanion module's pending-request table has its own lock.
  Outbound, `relaySend` returns false for a user with no connection or one
  that has not finished GMCP negotiation, because `dispatchGMCP` would drop
  the message silently. Web socket clients are negotiated on connect
  (`onNetConnect`), and `Core.Supports.Set` gates nothing: `EnabledModules`
  is recorded but never read by `dispatchGMCP`.
- **An inbound web socket frame is capped at 64 KiB** (`wsMaxMessageBytes`
  in `internal/web/web.go`); a bigger one closes the player's connection.
  Anything a client sends back, such as a relay reply, must stay under it.

## Room.Info.Contents.Items leaves out fixtures (lighting 5e)

The GMCP twin of "On the Ground" skips fixtures (`items.Item.IsFixture`,
owner ruling R9): a fixture is part of the room, shown in its look.

## Char.Event (`gmcp.Event.go`, touch plan 3g-2)

Read-only GMCP transport presenter emitting `Char.Event {kind, name, ref}` to
every websocket+GMCP client (with or without a touch deck):
- `events.ConditionsEnded`: checks `spec == nil || !spec.Listed()` upfront
  before emitting for `ec.Renewable` or matching stored `(Source, Key)` triggers.
- `events.CorpseCreated`: emits `corpse!<serial>` to fighting players still in
  the room, applying `messaging.ParticipantSight` (`SightNone` suppressed,
  `SightShapes` `"a corpse"`, `SightFull` ANSI-stripped corpse name).
- `gmcp.ButtonPress.go` (`createSourcedTriggerFromPress`): handles
  `PressResult.Trigger` via `EnsureSourcedTrigger`, refusing at cap with
  `refuseAutomation` and emitting `AutomationChanged` on creation.
- `gmcp.Buttons.go` (`buttonsConditionsEndedHandler`): queues
  `GMCPButtonsUpdate` for deck connections when a renewable condition ends.
- `gmcp.Char.go`: serializes `Hoodable`/`Hooded` on the worn `light` slot via
  `Character.HoodedLanternState()` and refreshes `Char.Inventory` on
  `EquipmentChange{StateOnly: true}`.
- **Stage 4d Conditions panel (`gmcp.Char.go`, `gmcp.CharOp.go`, `gmcp.go`):**
  `GMCPCondition` adds `id`, `renewable`, and `renew_cmd` via
  `buttons.QualifiesActiveRenewOffer` (accepting `buildConditionsPayload(ch, user)`
  with `ch == nil` / `user == nil` guards). Sibling `Char.RecentConditions`
  (`*[]GMCPRecentCondition` on `GMCPCharModule_Payload`, non-nil `[]` from
  `buildRecentConditionsPayload`) carries `buttons.RecentRenewOffers` on
  `ConditionsTriggered`, `ConditionsEnded`, and full `Char` snapshots. Inbound
  `Char.Conditions.RenewTrigger` (`{condition_id}`) runs on `MainWorker` via
  `qualifyConditionRenewForUser` (active scan + `RecentRenewOffers` fallback)
  and `createSourcedTriggerFromPress(u, *buttons.RenewTriggerSpec(ro))`.
- **Stage 4a Comms reply (`gmcp.Comm.go`):** `GMCPCommModule_Payload` adds
  `Reply` (`json:"reply,omitempty"`), computed per recipient via
  `whisperReplyPrefix`, `publicReplyPrefix`, and `publicDeliveries` across
  `say`, `shout`, `whisper`, `party`, and global channels (`chat`, `newbie`,
  `trade`) while preserving sight secrecy, mute rules, and non-replyable
  broadcasts/mobs.
- **Stage 4b Inventory & Equipment actions (`gmcp.Char.go`, `gmcp.CharOp.go`, `gmcp.go`):**
  `GMCPCharModule_Payload_Inventory_Backpack` adds `HasEquippable`
  (`json:"hasEquippable"`, explicit false, via `hasEquippableItem` calling
  `ItemSpec.IsEquippable()`). Inbound `Char.Inventory.Actions`
  (`{seq, handle, collection}`) validates collection via
  `usercommands.ParsePanelCollection`, calls `usercommands.PanelItemActions`,
  maps `PanelActionCategory` via `panelActionGroup`, and replies with sibling
  `Char.InventoryActions` (`GMCPInventoryActionsPayload` /
  `GMCPInventoryAction`, always emitting non-nil `actions: []` on stale handle
  or nil room). Inbound `Char.Inventory.DropWorn` (`{handle}`) executes
  `usercommands.DropWornItem` atomically on `MainWorker`.
