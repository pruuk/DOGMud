# GoMud Event-Driven Architecture Context

## Overview

The GoMud event system provides a comprehensive event-driven architecture that enables decoupled communication between game systems through a priority-based event queue with listener registration, unique event handling, and sophisticated processing controls. It supports both synchronous and asynchronous event processing with thread-safe operations and performance optimization.

## Architecture

The event system is built around several key components:

### Core Components

**Event Queue System:**
- Priority-based event queue using heap data structure
- Unique event handling to prevent duplicate processing
- Thread-safe operations with mutex protection
- Requeue mechanism for deferred event processing

**Listener Management:**
- Dynamic listener registration and unregistration
- Priority-based listener ordering (First, Normal, Last)
- Wildcard listeners for debugging and monitoring
- Return value control for event flow management

**Event Types:**
- Strongly typed event system with interface-based design
- Built-in event types for all major game systems
- Generic events for plugin and module integration
- Unique events with automatic deduplication

**Processing Control:**
- Configurable event flags for behavior modification
- Event cancellation and requeue capabilities
- Performance monitoring and debugging support
- Automatic error handling and logging

## Key Features

### 1. **Priority-Based Event Processing**
- Events can be assigned priority levels (lower numbers = higher priority)
- FIFO ordering within same priority level
- Heap-based queue for efficient priority processing
- Automatic order preservation for fair processing

### 2. **Unique Event Handling**
- Events implementing `UniqueEvent` interface are automatically deduplicated
- Only one instance of a unique event can exist in queue at a time
- Useful for preventing redundant operations (e.g., map rebuilding, prompt redrawing)

### 3. **Flexible Listener System**
- Listeners can be registered for specific event types or all events (wildcard)
- Support for listener priorities: First, Normal, Last execution order
- Dynamic listener registration and removal during runtime
- Return value control for event processing flow

### 4. **Thread-Safe Operations**
- All event queue operations are protected by mutexes
- Safe concurrent access from multiple goroutines
- Optimized locking for high-performance event processing

### 5. **Performance Monitoring**
- Built-in performance tracking and debugging
- Event processing time measurement
- Statistics on events without listeners
- Configurable debug output for troubleshooting

## Event Types

### Core Game Events

**Player Lifecycle:**
```go
type PlayerSpawn struct {
    UserId        int
    ConnectionId  uint64
    RoomId        int
    Username      string
    CharacterName string
}

type PlayerDespawn struct {
    UserId        int
    RoomId        int
    Username      string
    CharacterName string
    TimeOnline    string
}
```

**Character Events:**
```go
type CharacterCreated struct {
    UserId        int
    CharacterName string
}

type CharacterVitalsChanged struct {
    UserId int
}

// lighting plan 5d: a player's light band changed (lightnotice.Check);
// modules/gmcp answers with Char.Sight
type SightBandChanged struct {
    UserId int
}

type CharacterStatsChanged struct {
    UserId int
}
```

There is no `LevelUp` event: level-up is disabled in DOGMud and the upstream
event type is gone.

**Combat and Death:**
```go
type PlayerDeath struct {
    UserId        int
    RoomId        int
    Username      string
    CharacterName string
    Permanent     bool
    KilledByUsers []int
}

type MobDeath struct {
    MobId         int
    InstanceId    int
    RoomId        int
    CharacterName string
    Level         int
    PlayerDamage  map[int]int
}
```

**Room and Movement:**
```go
type RoomChange struct {
    UserId        int
    MobInstanceId int
    FromRoomId    int
    ToRoomId      int
    Unseen        bool
    Cause         MoveCause // CauseOther (zero value), CauseWalk, CauseFlee
}

// MoveCause says why the mover moved. Followers step only after a CauseWalk.
// CauseOther: recall, teleport, death, arrest, script, ferry, relocation
// CauseWalk:  an exit taken by Go (player or mob)
// CauseFlee:  a successful flee through an exit

type RoomAction struct {
    RoomId       int
    SourceUserId int
    SourceMobId  int
    Action       string
    Details      any
    ReadyTurn    uint64
}
```

**Communication:**
```go
type Communication struct {
    SourceUserId        int
    SourceMobInstanceId int
    TargetUserId        int
    CommType            string // say, party, broadcast, whisper, shout
    Name                string
    Message             string
    SpeakerHidden       bool // a say spoken while still hidden (#252)
    ExcludeUserIds      []int // listeners the room line left out: an ambient say over budget (#317)
}

type Broadcast struct {
    Text             string
    TextScreenReader string
    IsCommunication  bool
    SourceIsMod      bool
    SkipLineRefresh  bool
}
```

### System Events

**Timing Events:**
```go
type NewRound struct {
    RoundNumber uint64
    TimeNow     time.Time
}

type NewTurn struct {
    TurnNumber uint64
    TimeNow    time.Time
}

type DayNightCycle struct {
    IsSunrise bool
    Day       int
    Month     int
    Year      int
    Time      string
}
```

**Input Processing:**
```go
type Input struct {
    UserId        int
    MobInstanceId int
    InputText     string
    ReadyTurn     uint64
    Flags         EventFlag
    Seq           uint64 // a web client's line number, 0 otherwise (plan 6)
    Owner         any    // what a touch choice press answers, nil otherwise (plan 3f)
}
```

### Automation Events

```go
// AutomationChanged fires when a user's macros/aliases (and, later,
// ticks/triggers) change, so the Char.Automation GMCP payload can be
// re-pushed to the web client.
type AutomationChanged struct {
    UserId int
}
```

Emitted by `internal/usercommands/set.go` (`cmdSetMacro`) and
`internal/usercommands/alias.go` (`Alias`) after any macro or alias
mutation. The `gmcp.Automation` module listens for this event and
calls `sendAutomation(userId)` to re-push `Char.Automation` over
GMCP. In Phases 2–3 the same event will be emitted by inbound
`Char.Automation.Set` / `Char.Automation.Remove` GMCP handlers when
ticks or triggers are added or removed.

### Input numbering and InputDone (plan 6)

```go
// Input.Seq numbers a web client's line (0 for telnet and engine-queued lines).
type InputDone struct {
    UserId int
    Seq    uint64
}
```

`Seq` numbers a web client's text frames from the socket's open (`main.go`
`countLineFrame`); the client counts the same frames. `processInput` queues
`InputDone` at `events.InputDonePriority` (99) for a typed line with a number,
after all its text: the priority is above every event that writes a command's
text or opens a menu (highest today 50) and below the prompt redraw at 100.
`TestInputDonePriority_NothingElseQueuesAtOrAbove` (`world_input_done_guard_test.go`)
fails if anything else queues at or above it. `modules/gmcp` pushes it as
`Char.Input.Done`. It never carries the line's text (spec 2026-11-14, R7).

`Input.Owner any` (plan 3f, C8) is the object a touch choice press answers
(the open game menu, a prompt question's menu or the question, or a page
stop), set only by `users.UserRecord.CommandAnswer`; nil for every other
line. `world.processInput` refuses the press, before the pager, when it is
no longer `users.UserRecord.AnswerOwner()`, and queues `ButtonStale` (below);
the line's `InputDone` still fires.

### Pending client commands (`pending_inputs.go`, owner rulings 2026-11-25)

A command a player's client sent is an `Input` carrying `CmdFromClient`: a
typed line (telnet or web client, `world.inputEventFor`), a GMCP
`Char.Action.Try` or `Char.Button.Press` (`modules/gmcp`, through
`UserRecord.CommandFlagged`), or a piece of a macro one of those named
(`world.processInput`). Each player may
have at most `Network.MaxPendingInputs` (ships 10) waiting; engine-queued
Inputs never count and are never refused.

- `TryAddToQueue(e, prio...) bool` is `AddToQueue` reporting whether `e` was
  queued: false for a unique event already waiting, or a counted `Input` past
  the cap. `AddToQueue` calls it and ignores the answer.
- The count (`pendingInputs`, under `qLock`) goes up as a counted Input is
  queued, down as `ProcessEvents` pops it (before its listeners run, so a
  macro's line frees its slot for its pieces), and up again on
  `CancelAndRequeue` (`addToRequeue`). At the end of every pass it is rebuilt
  from the deferred events (`settleInputQueuesLocked`), so a count that ever
  went wrong is right within one pass and no player can be shut out. A player
  who disconnects needs nothing: their commands still pop. The `Drain...ForTest`
  helpers that can remove an Input recount too.
- `InputQueueChanged{UserId, Depth, Full, Refused}` is queued only on a
  change: `Full` when the count reaches the cap, not `Full` when the pass-end
  rebuild finds it two below the cap (`freeAt`, a dead band so steady input
  at the cap does not flicker the client; refusal stays at the cap), and
  once per full spell with `Refused` on the first command refused; within the
  spell a refused `CmdTyped` line is reported again at most once a second
  (`typedRefusalEvery`), so a typed line never vanishes because an earlier
  automatic send took the report. Web client tick and trigger lines are text
  frames, so they count as typed here; a touch button press carries
  `CmdTyped` too; only `Char.Action.Try` is not.
  `modules/gmcp` turns it into `Char.Input.Queue` and, on `Refused`, one plain
  line to every client (`refusal.InputQueueFull`).
- `PendingInputs(userId)` reads the count. `QueuedEngineInputs(userId,
  prefix)` counts a player's queued engine commands by text prefix, read from
  the queue (gearup refuses a repeat while its wears wait).
- The world runs at most one counted Input per player per tick (`TurnMs`;
  `World.clientInputWaits` returns `CancelAndRequeue`), so a full queue drains
  in ten ticks.
- A deferred event keeps its place: `CancelAndRequeue` carries the event's
  original `order` (`requeue.order`) and the next pass pushes it back with it
  (`pushLocked`), for every requeued event. Without that a deferred event got
  a new place each pass, behind anything queued meanwhile, so a player's
  waiting commands ran newest first and the oldest could wait forever under
  steady input.

### Reply window (#842)

`OpenReply(userId)` and `CloseReply(userId)` keep a per-user count under
`qLock`. While it is above zero, `AddToQueue` sets `Message.Reply` on every
`Message` whose `UserId` is that user. `world.processInput` opens it for a
typed line the pager did not take (Enter or q at a page stop opens none).
`ProcessEvents` closes it as it pops the line's `InputDone`, still under
`qLock` and before any listener runs, through `closeReplyLocked`, so nothing
queued after the pop is marked. `CloseReply` stays exported for tests. A
`Message{RoomId}` is never marked. No sender sets `Reply` itself.

Two more `Message` fields travel with a reply to the pager (plan 3f option
A), both set only by `users.sendMenuText` (`OpenMenu` and the re-show of a
list `q` cut short): `Message.Units`, the keep-together units of a game
menu's text in lines (`menu.RenderParts`), nil for every other message;
and `Message.Card`, the menu is a card (an offer's or a sale's Accept,
Topics and Leave, C100), so the stop line says "q Choose" (C99, C101). `hooks.Message_SendMessage`
hands both to `users.HoldReply`.

`EnteringWorld(userId)` (owner ruling 8: the login burst is never paged):
`world.enterWorld` calls it between passes for every login and reconnect.
Until the next `ProcessEvents` pass ends, the one that runs the player's
`PlayerSpawn`, login commands and first look, `AddToQueue` marks nothing for
that user even inside an open window. `ProcessEvents` clears the set as the
pass ends; `DrainAllQueuedEventsForTest` clears it too.

### Menu Events (#375 phase 0)

```go
// MenuChanged fires when a player's first game menu or prompt opens (Open
// true) or the last one closes (Open false).
type MenuChanged struct {
    UserId int
    Open   bool
}
```

Queued by `internal/users` under the user's `sessionMu`, so signals queue in
state-change order. `modules/gmcp` listens and pushes `Char.Menu {open}`.
`CmdTyped` is set only by the world input worker (and kept on the player's own
macro expansions); engine-queued commands (follow steps, scripts,
`user.Command`) never carry it and so never answer a menu or a prompt.

### Combat state (#779, touch plan 3c)

```go
// CombatStateChanged fires when a player goes into a fight (InCombat true)
// or out of one (InCombat false): their CombatPhase crossed Idle.
type CombatStateChanged struct {
    UserId   int
    InCombat bool
}
```

Queued by the combat observer `internal/characters` registers in
`WireBusyObservers`, only when the transition crosses Idle (a retarget or a
flee attempt inside a fight does not fire it; mobs never do). `modules/gmcp`
listens and checks `Char.Buttons` at once, since the round's own deck check
runs before the round's combat. It pushes `Commands.State` too: the round's
own `Commands.State` is built after the round's combat and was already right
in a round that re-commits the player; this push serves a change outside a
round.

Test helpers (`events.go`): `DrainQueuedMenuChangedForTest(userId)` removes and
returns the queued `MenuChanged` events for one user;
`QueuedTypesInOrderForTest()` returns the `Type()` of every queued event in
queue order.

### Talk Marker Events (#375 R9)

`npcmarkers.go` holds `NpcMarkersChanged{UserId}`: the talk markers a player
sees on NPCs may have changed (a quest token landed or was removed, a topic
was heard). `internal/conversation.RefreshMarkers` queues it; `modules/gmcp`
answers a GMCP player with `Room.Info.Contents.Npcs`. It is a unique event
(`UniqueID` is `NpcMarkersChanged-<userId>`), so the two refreshes of one
hand-in (the topic, then its token landing) merge into one.

Test helper (same file): `DrainQueuedNpcMarkersChangedForTest(userId)` removes
and returns the queued events for one user (0 for all) and frees their unique
slots, as `ProcessEvents` does, so a later refresh queues again.

### Movement Buttons Event (#781)

`roomexits.go` holds `RoomExitsChanged{UserId, SecretExitFound}`: what a
player's movement buttons show may have changed outside the once-a-round
`Room.Info` check (a dark mark was recorded, `internal/buttons`; a button
press was stale, `modules/gmcp` `pressButton`; or, with
`SecretExitFound`, the player newly found a secret exit,
`characters.Character.LearnSecretExit`). `modules/gmcp` re-sends `Room.Info`,
and on a find `Zone.Map` too. It is a unique event (`UniqueID` is
`RoomExitsChanged-<userId>` for a mark, `RoomExitsChanged-found-<userId>` for
a find), so refreshes for one player merge, a find apart from a mark: the
queue keeps the first of a merged pair, and a mark must not swallow a find.
`DrainQueuedRoomExitsChangedForTest(userId)` (same file) is the test drain,
shaped like `DrainQueuedNpcMarkersChangedForTest`.

### Button Line Done Event (#779)

`buttons.go` holds `ButtonLineDone{UserId}`: `world.processInput` defers it
for every line carrying `CmdButtonStay` (a press in a level that stays open),
on every return, so it is queued once that press has been handled.
`modules/gmcp` rebuilds the level (`stay`) from what the command left (touch
arc spec 3, P1). Another button's line queues none, so it cannot spend the
refresh a stay press waits for. Default priority.

### Button Stale Event (plan 3f)

`buttons.go` also holds `ButtonStale{UserId}`: `world.processInput` queues it
when a touch choice press reaches it after what it answered has gone (its
`Input.Owner` is no longer the player's `AnswerOwner()`: a line queued ahead
of it answered, replaced or closed the menu, the question or the page stop).
`modules/gmcp` answers it as a stale press (`refusal.StaleButton` and the
deck reset). Default priority.

### Talk Next-Offer Event (#375 phase 2)

`TalkNextOffer{UserId, MobInstanceId, FinalToken}` (`eventtypes.go`) brings the
talk back after a hand-in that granted `FinalToken`. `conversation.queueRedraw`
queues it at `TalkNextOfferPriority` (45), so it runs after the token has landed
with its completion banner and reward lines (priority 0) and before a menu shown
last (priority 50). `conversation.HandleTalkNextOffer` (registered in
`internal/hooks/hooks.go`) pitches the one next offer that token opened, or
re-shows the talk menu.

`TalkMenuAgain{UserId, MobInstanceId}` (tier 1) is queued at the same priority
by `queueRedraw` after any other grant (every accepted offer since #940), so the
grant, the step start and any `quest_granted` trigger run first;
`conversation.HandleTalkMenuAgain` reopens the talk menu.

`DrainAllQueuedEventsForTest` and `DrainQueuedByTypeForTest` free each drained
unique event's slot, as `ProcessEvents` does, so a later unique event (a
player's `NpcMarkersChanged`, say) queues again instead of being dropped as a
duplicate of an event that no longer exists.

### Screen Reader Event

`ScreenReaderReported{UserId}` asks MainWorker to turn on a logged-in user's
screen reader setting because their new connection reported one. Login queues
it when it continues a link-dead session already in the world (see
`inputhandlers.loginWithScreenReader`). Its listener is
`hooks.TurnOnReportedScreenReader`.

### Unique Events

**Events with automatic deduplication:**
```go
type RebuildMap struct {
    MapRootRoomId int
    SkipIfExists  bool
}

func (r RebuildMap) UniqueID() string {
    return `RebuildMap-` + strconv.Itoa(r.MapRootRoomId) + `-` + strconv.FormatBool(r.SkipIfExists)
}

type RedrawPrompt struct {
    UserId        int
    OnlyIfChanged bool
}

func (l RedrawPrompt) UniqueID() string {
    return `RedrawPrompt-` + strconv.Itoa(l.UserId)
}
```

`IsQueued(e)` (`events.go`) reports whether a unique event with `e`'s
`UniqueID` is waiting, the same test `AddToQueue` merges on; a non-unique
event is never reported. `modules/gmcp` `pressButton` reads it so a flood of
stale presses sends one refusal line (#781).

## Event Flags

### Command Behavior Flags
```go
const (
    CmdNone                    EventFlag = 0
    CmdSkipScripts             EventFlag = 0b00000001  // Skip script processing
    CmdSecretly                EventFlag = 0b00000010  // Don't alert room to action
    CmdIsRequeue               EventFlag = 0b00000100  // Prevent infinite requeue loops
    CmdBlockInput              EventFlag = 0b00001000  // Block user input
    CmdUnBlockInput            EventFlag = 0b00010000  // Unblock user input
    CmdBlockInputUntilComplete EventFlag = CmdBlockInput | CmdUnBlockInput
    CmdFollowStep              EventFlag = 0b00100000  // A follower's step after the leader (any kind internal/follow steps): no light-notice check first (#620)
    CmdTyped                   EventFlag = 0b01000000  // A line the player typed; only a typed line may answer a menu or prompt (#375)
    CmdFromClient              EventFlag = 0b10000000  // A command the player's client sent: counts against MaxPendingInputs, one per tick (pending_inputs.go)
    CmdMacroPiece              EventFlag = 0b1_00000000 // A piece of a macro: never expands a macro itself, so no macro can call itself
    CmdButton                  EventFlag = 0b10_00000000 // A touch button press (with CmdTyped and CmdFromClient); never answers a prompt (#781, D13)
    CmdButtonStay              EventFlag = 0b100_00000000 // A touch press in a level that stays open (with CmdButton); its line queues ButtonLineDone (#779, P1)
    CmdPartyStep               EventFlag = 0b1000_00000000 // A party member's step after the leader: Go prints "You follow the party leader." only for this flag; always sent with CmdFollowStep by internal/follow's dispatchStep
)
```

`CmdButton` is set only by `modules/gmcp` `pressButton`; `world.processInput`
drops a `CmdButton` line silently while a prompt is open. `CmdButtonStay` is
set only by `modules/gmcp` `pressButtonAs` for a stay level's item; the
engine's requeue of a step (`go.go`) strips it with `CmdButton`.

### Flag Usage
```go
// Check if flag is set
if flags.Has(CmdSkipScripts) {
    // Skip script processing
}

// Add flag
flags.Add(CmdSecretly)

// Remove flag
flags.Remove(CmdBlockInput)
```

## Listener System

### Listener Registration
```go
// Register listener for specific event type
listenerId := events.RegisterListener(PlayerSpawn{}, func(e events.Event) events.ListenerReturn {
    spawn := e.(events.PlayerSpawn)
    log.Printf("Player %s spawned in room %d", spawn.CharacterName, spawn.RoomId)
    return events.Continue
})

// Register high-priority listener (executes first)
events.RegisterListener(PlayerDeath{}, handlePlayerDeath, events.First)

// Register final listener (executes last)
events.RegisterListener(MobDeath{}, logMobDeath, events.Last)

// Register wildcard listener (receives all events)
events.RegisterListener(nil, debugAllEvents)
```

### Listener Return Values
```go
const (
    Continue         ListenerReturn = 0b00000001  // Allow next listener to process
    Cancel           ListenerReturn = 0b00000010  // Stop processing this event
    CancelAndRequeue ListenerReturn = 0b00000100  // Stop and requeue for next cycle
)
```

### Listener Examples
```go
// Character death handler
func handlePlayerDeath(e events.Event) events.ListenerReturn {
    death := e.(events.PlayerDeath)
    
    // death.Permanent is always false (permadeath sunset); field kept for
    // upstream parity only. All deaths are treated as normal deaths.
    // Normal death, allow other handlers
    return events.Continue
}
```

## Event Processing

### Adding Events to Queue
```go
// Add event with default priority (0)
events.AddToQueue(events.PlayerSpawn{
    UserId:        123,
    ConnectionId:  456,
    RoomId:        1,
    Username:      "player1",
    CharacterName: "Hero",
})

// Add event with high priority (lower number = higher priority)
events.AddToQueue(events.PlayerDeath{
    UserId:        123,
    RoomId:        1,
    Username:      "player1",
    CharacterName: "Hero",
    Permanent:     false,
}, -10)

// Add unique event (automatically deduplicated)
events.AddToQueue(events.RedrawPrompt{
    UserId:        123,
    OnlyIfChanged: true,
})
```

### Event Processing Loop (example)
```go
// Process all events in queue
events.ProcessEvents()

// This is typically called from the main game loop:
func gameLoop() {
    for {
        // Handle network input
        processNetworkInput()
        
        // Process all queued events
        events.ProcessEvents()
        
        // Sleep until next tick
        time.Sleep(tickDuration)
    }
}
```

### Custom Event Creation (example)
```go
// Define custom event type
type CustomGameEvent struct {
    PlayerId int
    Action   string
    Data     map[string]any
}

func (c CustomGameEvent) Type() string {
    return "CustomGameEvent"
}

// Register listener for custom event
events.RegisterListener(CustomGameEvent{}, func(e events.Event) events.ListenerReturn {
    custom := e.(CustomGameEvent)
    // Handle custom event
    return events.Continue
})

// Fire custom event
events.AddToQueue(CustomGameEvent{
    PlayerId: 123,
    Action:   "special_action",
    Data:     map[string]any{"value": 42},
})
```

## Integration Patterns

### Hook System Integration (example)
```go
// Event hooks are registered as listeners
func init() {
    events.RegisterListener(events.NewRound{}, handleNewRound)
    events.RegisterListener(events.PlayerSpawn{}, handlePlayerJoin)
    events.RegisterListener(events.RoomChange{}, handleRoomChange)
}

// Hook implementations
func handleNewRound(e events.Event) events.ListenerReturn {
    round := e.(events.NewRound)
    
    // Process combat
    handleCombat(round)
    
    // Process mob AI
    processMobAI(round)
    
    // Auto-healing
    processAutoHeal(round)
    
    return events.Continue
}
```

### Module Integration (example)
```go
// Modules can register for events they care about
type AuctionModule struct {
    // module fields
}

func (m *AuctionModule) Initialize() {
    events.RegisterListener(events.PlayerSpawn{}, m.onPlayerJoin)
    events.RegisterListener(events.NewTurn{}, m.processAuctions)
}

func (m *AuctionModule) onPlayerJoin(e events.Event) events.ListenerReturn {
    spawn := e.(events.PlayerSpawn)
    // Send auction notifications to new player
    return events.Continue
}
```

### Scripting Integration (example)
```go
// JavaScript can raise custom events
func RaiseEvent(name string, data map[string]any) {
    events.AddToQueue(events.ScriptedEvent{
        Name: name,
        Data: data,
    })
}

// Event listener handles scripted events
func handleScriptedEvent(e events.Event) events.ListenerReturn {
    scripted := e.(events.ScriptedEvent)
    
    switch scripted.Name {
    case "custom-quest-complete":
        handleQuestComplete(scripted.Data)
    case "special-room-effect":
        handleRoomEffect(scripted.Data)
    }
    
    return events.Continue
}
```

## Performance Considerations

### Event Queue Optimization
- Heap-based priority queue provides O(log n) insertion and removal
- Unique event deduplication prevents redundant processing
- Mutex locking optimized for high-frequency operations
- Requeue mechanism prevents blocking on temporary failures

### Memory Management
```go
// Events are processed and removed from queue immediately
// No long-term event storage or memory leaks
// Automatic cleanup of unique event tracking

// Performance monitoring
func ProcessEvents() {
    start := time.Now()
    defer func() {
        if time.Since(start) > threshold {
            log.Printf("Event processing took %v", time.Since(start))
        }
    }()
    
    // Process events...
}
```

### Debug and Monitoring
```go
// Enable event debugging
events.SetDebug(true)

// Monitor events without listeners
// Automatically logs when events have no registered listeners
// Helps identify missing event handlers

// Performance tracking
// Automatic timing of event processing loops
// Configurable sampling to reduce overhead
```

## Error Handling

### Event Processing Errors
- Listener panics are recovered and logged
- Invalid events are skipped with error logging
- Missing listeners are tracked and reported
- Performance issues are automatically detected and logged

### Listener Management (example)
```go
// Safe listener removal
func cleanup() {
    // Unregister listeners when no longer needed
    events.UnregisterListener(PlayerSpawn{}, listenerId)
    
    // Clear all listeners (typically for testing)
    events.ClearListeners()
}
```

## Dependencies

- `container/heap` - Priority queue implementation
- `sync` - Thread-safe operations and mutex protection
- `internal/mudlog` - Logging and error reporting
- `internal/util` - Performance tracking and utilities
- `time` - Event timing and performance measurement

## Usage Examples

### Complete Event Lifecycle (example)
```go
// 1. Define event type
type PlayerLoginEvent struct {
    UserId   int
    Username string
    LoginTime time.Time
}

func (p PlayerLoginEvent) Type() string { return "PlayerLogin" }

// 2. Register listeners
events.RegisterListener(PlayerLoginEvent{}, func(e events.Event) events.ListenerReturn {
    login := e.(PlayerLoginEvent)
    log.Printf("Player %s logged in at %v", login.Username, login.LoginTime)
    
    // Send welcome message
    events.AddToQueue(events.Message{
        UserId: login.UserId,
        Text:   "Welcome back!",
    })
    
    return events.Continue
})

// 3. Fire event
events.AddToQueue(PlayerLoginEvent{
    UserId:    123,
    Username:  "player1",
    LoginTime: time.Now(),
})

// 4. Process events
events.ProcessEvents()
```

This event system provides the foundation for GoMud's decoupled architecture, enabling flexible and efficient communication between all game systems while maintaining performance and reliability.
## Files

| File | Purpose |
|------|---------|
| `events.go` | The `Event` interface and dispatch |
| `eventtypes.go` | Every concrete event type |
| `listeners.go` | Listener registry and `ListenerReturn` |
| `queue.go` | The heap-based priority queue |
| `eventlogger.go` | Event logging |
| `const.go` | Constants and flags |

Test-only queue drain seams in `events.go` include
`DrainQueuedPlayerAttackedMobsForTest(userId)`. Passing zero drains all queued
`PlayerAttackedMob` events; a nonzero ID drains only that player's events.
`DrainQueuedGoldGivenForTest(userId)` does the same for `GoldGiven`, which
`give` fires when a player hands gold to a mob (`GiftAccepted` is items
only); `modules/aicompanion` reads it to know who gave a companion coin.
`DrainQueuedConditionsForTest(userId)` drains queued `Condition` events for a
player, and `DrainQueuedMobConditionsForTest(mobInstanceId)` is its mob twin
(drink path unification), matching on `MobInstanceId`. Zero drains every
queued `Condition` event in either.
`DrainQueuedHealedForTest(healerUserId)` drains queued `Healed` events the
same way (spell effects slice 3b); zero drains them all.
`DrainQueuedCharacterDiedForTest()` and `DrainQueuedMobDeathsForTest()` drain
every queued `CharacterDied` and `MobDeath` event; the second lets a test
assert on the damaging-players list the `MobDeath_*` hooks read.
`DrainQueuedCommunicationsForTest()` and `DrainQueuedBroadcastEventsForTest()`
drain every queued `Communication` or `Broadcast` event and return the whole
events in queue order (`DrainQueuedBroadcastsForTest` returns only a
`Broadcast`'s text).
`DrainQueuedQuestsForTest()` drains every queued `Quest` event, so a test can
see a grant whose quest definition is not loaded (the token step fails, the
event still queues).
`DrainQueuedMessageEventsForTest(userId)` (sight gates slice 5b) is
`DrainQueuedMessagesForTest` returning the whole `Message`, not just its
text, so a test can also read `IsCommunication`. It matches on
`msg.UserId == userId`, so a nonzero id drains only that user's queued
`Message` events, but 0 also matches every room-keyed `Message` (a
`RoomId`-keyed send leaves `UserId` at its zero value), draining those too.
`DrainQueuedRoomMessagesForTest(roomId)` drains every `RoomId`-keyed
`Message` queued for `roomId` (`Room.SendTextCommunication`,
`Room.SendTextToExits`) rather than a per-user one.

`SwapListenersForTest()` (#514) empties the listener registry and returns a
restore func, so a test can run a real registration such as
`hooks.RegisterListeners` through `DoListeners` and put the previous registry
(including `init()`-registered listeners) back afterwards. Unlike
`ClearListeners`, it loses nothing for later tests.

`DrainQueuedByTypeForTest(typeName)` drains every queued event whose `Type()`
is `typeName`, for event types declared outside this package that no typed
drain can name (`modules/gmcp`'s `GMCPOut`, say). It returns them in heap
order, not delivery order.

`DrainQueuedUserInputsForTest(userId)` (parity slice 6) drains the `Input`
events `UserRecord.Command` queued for a player (`MobInstanceId` 0, matched on
`UserId`); `DrainQueuedInputsForTest` and `InspectQueuedInputForTest` match
mobs only.

`DrainQueuedSightBandChangedForTest(userId)` (lighting plan 5d) drains the
`SightBandChanged` events queued for a player (0 drains every one), the
`DrainQueuedVitalsChangedForTest` shape.

`Message.HiddenFromDeafened(deafened bool) bool` (sight gates slice 5b) is
the one statement of the Deafened moderation rule: true when `m` is player
chatter (`IsCommunication`) and the reader is deafened.
`internal/hooks/Message_SendMessages.go` applies it on both of its delivery
branches, and tests read it rather than copy the rule.

`Message.OnlyUserIds []int` (#781 D43) is the allow-list of a `RoomId`
message: when not empty, only those players may read it, and only while they
are in the room at delivery, so a player who walks in between queueing and
delivery reads nothing from it. `ExcludeUserIds` still applies; empty is the
old message. `Message.AddressedTo(userId) bool` is the one statement of the
addressing rule (exclude, then allow-list); the RoomId branch of
`hooks.Message_SendMessage` applies it, keeping the in-room, `IsQuiet` and
deafen checks. That hook is the only delivery reader of `events.Message`; the
other readers are `AddToQueue`'s reply window (UserId messages only) and the
`DrainQueued*ForTest` helpers.

`Condition` also carries `Caster state.ActorRef`, `CasterCrit bool` and
`CastStart bool` (messaging M6 slice 1): who cast it, which
`hooks.ApplyConditions` stamps on the record and names in the start lines;
whether the crit marker rides the caster's start line; and whether the spell
dropped its own generic lines because the condition's start lines tell every
audience. `CastStart` makes `ApplyConditions` tell those start lines even when
the record is already held (two casts in one round both judge the holder
unaffected before either event lands); any other refresh stays silent.
`users.UserRecord.QueueCondition` and `mobs.Mob.QueueCondition` are the doors
that carry them.

`Condition` (`eventtypes.go`) carries `TickScale float64` (tick amount at
apply, 2026-09-28) alongside `Magnitude`/`Triggers` and `DurationMult`: it
scales a `tick_pool` condition's per-round amount, computed where the
condition lands rather than snapshotted by its producer. Zero means 1.0.
`users.UserRecord.AddConditionTickScaled` and `mobs.Mob.AddConditionTickScaled`
are the only producers that set it, queuing it for `hooks.ApplyConditions`
to read; `hooks.spellTickScale(caster)` is the one caster formula a spell
passes through them, so a heal- or damage-over-time spell scales with the
caster's skill and gear on the very first cast, not only on a recast.
Potions and hazards queue `Condition` with no `TickScale`, so their tick
amount computes at the fallback scale of 1.0.

This is the synchronous engine bus. `internal/worldevents` is a separate,
passive record of notable happenings — do not confuse the two.

## Condition lifecycle & corpse events (touch plan 3g-2)

- `Condition.SpellId`: canonical spell id forwarded from the four spell doors
  to `Conditions.Stamp`.
- `ConditionsEnded` (`UserId`, `Round`, `Ended []EndedCondition`): emitted from
  `NewTurn_PruneConditions` for naturally expired or dispelled player
  conditions (`!NoRenew`), with `EndedCondition.Renewable` precomputed.
- `CorpseCreated` (`RoomId`, `Serial`, `MobId`, `CorpseName`, `CharacterName`,
  `KillerUserIds`): emitted from `Death_MobLoot` for creature corpses only.
- `EquipmentChange.StateOnly`: marks an in-place worn-item state change (such as
  hooding/unhooding a lantern) that triggers a `Char.Inventory` GMCP refresh
  without equip/unequip lifecycle side effects.
