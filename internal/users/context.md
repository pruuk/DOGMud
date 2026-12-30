# GoMud Users System Context

## Overview

The GoMud users system provides comprehensive user account management with support for authentication, character association, connection tracking, item storage, messaging, and configuration management. It features a sophisticated indexing system for user lookups, zombie connection handling, role-based permissions, and persistent user data storage with YAML serialization.

## Architecture

The users system is built around several key components:

### Core Components

**User Management:**
- Active user tracking with connection mapping
- Role-based permission system (guest, user, admin)
- Zombie connection handling for graceful disconnections
- Thread-safe user operations with proper cleanup

**User Index System:**
- Fixed-width record index for user lookups
- Username-to-UserID mapping with collision handling
- Automatic index rebuilding and maintenance

**User Storage:**
- YAML-based persistent user data storage
- Item storage system for player belongings
- Inbox messaging system with attachments
- Configuration options and customization settings

**Connection Integration:**
- Connection ID to User ID mapping
- Real-time connection state tracking
- Input handling and prompt system integration
- Client settings and display preferences

## Key Features

### 1. **Comprehensive User Management**
- **Authentication**: Password hashing and validation
- **Role System**: Guest, user, and admin roles with permissions
- **Role keys**: a custom role (the `Roles` config) grants dotted keys.
  `RoleKeyCovers(granted, wanted)` is the one match rule: a granted key
  covers itself and every key below it on a dot boundary (`room` covers
  `room.info`), never a parent, a sibling or a longer spelling (`room.info`
  covers neither `room`, `room.edit` nor `room.infox`).
  `HasRolePermission(key, quiet...)` applies it (admins pass, plain users
  fail; the optional argument only skips the audit log line).
  `HasRolePermissionBelow(key)` reports a granted key strictly below `key`,
  for a command entry point that checks each sub-key itself
- **Connection Tracking**: Real-time user connection mapping
- **Zombie Handling**: Graceful disconnection and cleanup

### 2. **Fixed-Width Index System**
- **Fixed Records**: 89-byte fixed-width records seeked by offset (`MetaDataSize + i*RecordSize`); lookups are a linear scan, not a binary search
- **Automatic Maintenance**: Index rebuilding and corruption recovery (`Rebuild()`/`rebuildFromDir` in `index_rebuild.go`)
- **Version Management**: Versioned index format via `IndexMetaData`

### 3. **Rich User Data Model**
- **Character Integration**: Full character system association
- **Item Storage**: Personal item storage separate from inventory
- **Messaging System**: Inbox with item and gold attachments
- **Customization**: Macros, aliases, and configuration options

### 4. **Advanced Features**
- **Screen Reader Support**: Accessibility features for visually impaired users
- **Audio Integration**: Music and sound effect tracking
- **Tip System**: Tutorial completion tracking
- **Temporary Data**: Session-based data storage for scripting

## User Structure

### User Record Structure
```go
type UserRecord struct {
    UserId          int                   // Unique user identifier
    Role            string                // Permission role (guest/user/admin)
    Username        string                // Login username
    Password        string                // Hashed password
    Joined          time.Time             // Account creation date
    LastRenameAt    time.Time             // Last time the rename command was used (cooldown gate)
    Macros          map[string]string     // Up to 10 user-defined command macros
    Aliases         map[string]string     // Command aliases and shortcuts
    Ticks           []UserTick            // Client-run interval timers (web automation panel); capped, see below
    Triggers        []UserTrigger         // Client-run text-pattern automation (web automation panel); capped, see below
    Character       *characters.Character // Associated character data
    ItemStorage     Storage               // Personal item storage (bank)
    ConfigOptions   map[string]any        // User configuration preferences
    Inbox           Inbox                 // Message inbox with attachments
    Muted           bool                  // Cannot SEND custom communications to anyone but admin/mods
    Deafened        bool                  // Cannot HEAR custom communications from anyone but admin/mods
    IsAI            bool                  // Flagged as an AI account (playtest harness)
    ScreenReader    bool                  // Accessibility mode
    AsciiMode       bool                  // Convert UTF-8 decorative chars to ASCII for legacy clients
    LineWidth       int                   // Column width for line wrapping; 0 = default 80
    BriefMode       string                // Room brief mode (#777, #782): "" (auto: on for small screens), "on", "off"
    CombatVerbosity string                // Combat text level: "" (auto: light on small screens, full on desktop), "full", "medium", "light"
    // Small-screen helpers (#782): IsCompactSmallScreenWeb(), IsTipsAuto(), TipsInScrollback(), TipsInComms(), TipsLabel(); narrow non-SR prompts render single-glyph colored pips via renderVitalPip/vitalPoolState/vitalTier.
    EmailAddress    string                // Contact email (optional)
    TipsComplete    map[string]bool       // Tutorial completion tracking

    // Runtime fields (not persisted, yaml:"-")
    EventLog        UserLog               // Session event logging
    LastMusic       string                // Audio state tracking
    LastWhisperFrom int                   // UserId of last person who whispered to us

    // Unexported (not marshalled)
    connectionId   uint64                // Current connection ID
    sessionMu      sync.Mutex            // Guards unsentText, suggestText, tempDataStore and
                                          // activePrompt: the only UserRecord state written from
                                          // both the per-connection goroutine and the tick loop.
                                          // tempDataStore is a map, so a concurrent read+write is
                                          // a hard runtime panic, not a benign race.
    unsentText     string                // Buffered output
    suggestText    string                // Input suggestions
    connectionTime time.Time             // Connection timestamp
    lastInputRound uint64                // Last input round number
    tempDataStore  map[string]any        // Temporary session data
    activePrompt   *prompt.Prompt        // Current prompt state
    isZombie       bool                  // Zombie connection flag
    inputBlocked   bool                  // Input processing control
}
```

`UserTick` (`Id, Name, Commands, IntervalSec, Enabled`) and `UserTrigger`
(`Id, Name, Pattern, Condition, ThenCmds, ElseCmds, Enabled, QueueMode, Source, Key`)
are both defined in `userrecord.go` alongside `UserRecord`; they back the
web client's automation panel. They come from the client (GMCP
`Char.Automation.Set`) and live in the save, so `SetTick` and `SetTrigger`
return `(stored, error)` and refuse past the caps in `config.yaml`
(`automation_limits.go`): `ErrAutomationFull` for a new one past
`Network.MaxAutomationTicks` / `MaxAutomationTriggers` (changing one already
kept is never refused for this), `ErrAutomationTooLong` for any text field
longer than `MaxAutomationFieldLength` characters (including `Source` and
`Key`) or a condition with more than `MaxAutomationConditionValues` values.
A refusal stores nothing. `Source` and `Key` are server-owned (plan 3g-1,
spec §10.3): `SetTrigger` clears them on create (`at < 0`) and preserves
them on update (`at >= 0`), clearing `Pattern` whenever `Source != ""` (P22).
`EnsureSourcedTrigger` is the sole constructor for sourced triggers,
deduplicating on `(Source, Key)`. Tests: `trigger_source_test.go`.

One limit holds every command chain (owner follow-up 2026-11-25):
`MaxCommandChain()` is `Network.MaxPendingInputs`, since a longer chain sent
at once loses its last commands at the pending-input cap. `CommandChainLength`
counts a `;` chain as every sender splits it (blank pieces are not commands).
`SetTick` and `SetTrigger` return `ErrAutomationTooManyCommands` for a tick's
commands, or a trigger's then or else commands, over it; `set =N` refuses a
macro over it (`usercommands/set.go`). A chain saved before the limit is kept
and still fires; switching it on or off or renaming it works, and only an
edit that changes its commands must bring it within the limit (`chainFits`).
Its commands past the limit are refused at the queue when it fires.

`Command` and `CommandFlagged` queue a command as the player. A wait of zero
or less means now (`commandReadyTurn`): gearup and wimpy's flee pass -1, which
used to wrap to a turn about 2^64 away on a fresh boot.
`CommandFlagged` returns whether it was queued: one carrying
`events.CmdFromClient` (a GMCP `Char.Action.Try` or `Char.Button.Press`) is
refused while the
player's pending client commands are at `Network.MaxPendingInputs`
(`events.TryAddToQueue`).

### Active Users Management
```go
type ActiveUsers struct {
    mu                sync.RWMutex                        // guards all five maps below
    Users             map[int]*UserRecord                 // userId -> UserRecord
    Usernames         map[string]int                      // username -> userId
    Connections       map[connections.ConnectionId]int    // connectionId -> userId
    UserConnections   map[int]connections.ConnectionId    // userId -> connectionId
    ZombieConnections map[connections.ConnectionId]uint64 // connectionId -> zombie turn
}
```

There is a single package-level instance, `userManager`, created by
`newUserManager()`. Every exported function in `users.go` (`GetByUserId`,
`GetAllActiveUsers`, `LoginUser`, etc.) takes `userManager.mu`, an
`RLock` for read-only functions and a full `Lock` for anything that
mutates one of the five maps, before touching them. This locking is
per-call only: it makes each individual function call atomic, not a
sequence of calls. A caller that reads with one call and then writes
based on that read with a second call gets no atomicity guarantee across
the gap between the two: another goroutine can change state in between.

## User Index System

### Index Structure
```go
type IndexMetaData struct {
    MetaDataSize uint64 // Header size in bytes (100)
    IndexVersion uint64 // Index format version (1)
    RecordCount  uint64 // Number of user records
    RecordSize   uint64 // Fixed record size (89 bytes)
}

type IndexUserRecord struct {
    UserID   int64     // 8 bytes - User identifier
    Username [80]byte  // 80 bytes - Fixed-width username
}
```
On disk each record is username bytes, then the little-endian `UserID`,
then a single line-terminator byte (`IndexLineTerminatorV1`) written
separately by the read/write code. The terminator is not a struct field.

### Index Operations
```go
// Create new index from scratch
func (idx *UserIndex) Create() error {
    idx.Delete() // Remove existing index

    f, err := os.Create(idx.Filename)
    if err != nil {
        return err
    }
    defer f.Close()

    // Reset metadata / write header
    idx.metaData = IndexMetaData{
        MetaDataSize: FixedHeaderTotalLength,
        IndexVersion: IndexVersion,
        RecordCount:  0,
        RecordSize:   IndexRecordSizeV1,
    }

    headerBytes, err := idx.metaData.Format()
    if err != nil {
        return err
    }
    if _, err := f.Write(headerBytes); err != nil {
        return err
    }
    return nil
}

// Username lookup: a full sequential scan of the fixed-width records (not
// a binary search despite the earlier upstream naming). Each record is an
// exact, case-insensitive match, not a prefix match: the first
// len(username) bytes are compared byte-for-byte, then the record's next
// byte must be a zero (the padding after the stored username), so a query
// for "bob" does NOT match a stored "bobby": only equal-length,
// equal-content usernames match. Case-insensitivity comes from both sides being
// lowercased (the query here, the stored value in AddUser).
func (idx *UserIndex) FindByUsername(username string) (int64, bool) {
    if len(username) > 80 {
        return 0, false
    }

    f, err := os.Open(idx.Filename)
    if err != nil {
        return 0, false
    }
    defer f.Close()

    username = strings.ToLower(username)

    for i := uint64(0); i < idx.metaData.RecordCount; i++ {
        offset := int64(idx.metaData.MetaDataSize) + int64(i*idx.metaData.RecordSize)
        f.Seek(offset, io.SeekStart)

        var recUsername [80]byte
        io.ReadFull(f, recUsername[:])

        var userId int64
        binary.Read(f, binary.LittleEndian, &userId)

        // ... reads and validates the terminator byte, then applies the
        // exact-match check described above ...

        // returns (userId, true) on match
    }
    return 0, false
}
```
`FindByUserId(userId int64) (string, bool)` does the mirror-image scan
(compare `UserID`, return the stored username). Neither method returns an
error; both use a `(value, found bool)` shape.

## User Management Operations

### User Creation and Authentication
```go
// Create new user record
func NewUserRecord(userId int, connectionId uint64) *UserRecord {
    u := &UserRecord{
        connectionId:   connectionId,
        UserId:         userId,
        Role:           RoleUser,
        Username:       "",
        Password:       "",
        Macros:         make(map[string]string),
        Character:      characters.New(),
        ConfigOptions:  map[string]any{},
        Joined:         time.Now(),
        connectionTime: time.Now(),
        tempDataStore:  make(map[string]any),
        EventLog:       UserLog{},
    }

    return u
}

// PasswordMatches refuses an empty input and an empty stored password
// outright, then tries three formats in order:
//   1. bcrypt (current format): compared via bcrypt.CompareHashAndPassword
//   2. legacy unsalted SHA256 (util.Hash): on match, re-hashes with bcrypt
//      on the record IN MEMORY ONLY. A caller that checked the password on a
//      copy (both logins do) saves it with SavePasswordUpgrade(checked,
//      storedBefore), which writes the hash to the live user if the account
//      is in the world, else to a validated load of the file, under the
//      world lock, and never over a password changed in the meantime
//   3. plaintext fallback: only allowed when HasPlaintextPassword() is true
//      (stored value is neither bcrypt nor a 64-char hex SHA256 digest),
//      compared with subtle.ConstantTimeCompare. Only the game login uses
//      it: the /admin login (internal/web/auth.go doBasicAuth) refuses an
//      account with HasPlaintextPassword() before checking, because it
//      cannot force the change
//
// The plaintext branch does NOT migrate the password. u.Password is left
// as plaintext on disk and PasswordMatches will keep accepting it on every
// future login until something else changes it. The "forced" part of
// "authenticate once, then change it" is enforced outside this function:
// HasPlaintextPassword() gates the command dispatcher
// (internal/usercommands/usercommands.go) and the post-login hook
// (internal/hooks/PlayerSpawn_HandleJoin.go) so every command except
// `password` is refused until the player runs `password` and the stored
// value becomes a bcrypt hash.
func (u *UserRecord) PasswordMatches(input string) bool {
    // see internal/users/userrecord.go for the real three-step logic
}
```

### Connection Management
```go
// Get connection ID for user. Takes userManager.mu.RLock like every
// other exported function in this file.
func GetConnectionId(userId int) connections.ConnectionId {
    userManager.mu.RLock()
    defer userManager.mu.RUnlock()

    if user, ok := userManager.Users[userId]; ok {
        return user.connectionId
    }
    return 0
}

// Get multiple connection IDs. Takes userManager.mu.RLock for the loop.
func GetConnectionIds(userIds []int) []connections.ConnectionId {
    userManager.mu.RLock()
    defer userManager.mu.RUnlock()

    connectionIds := make([]connections.ConnectionId, 0, len(userIds))
    for _, userId := range userIds {
        if user, ok := userManager.Users[userId]; ok {
            connectionIds = append(connectionIds, user.connectionId)
        }
    }
    return connectionIds
}

// Get all active users. Zombies are excluded: a zombie is still in
// userManager.Users (it hasn't been logged out yet) but isZombie is
// true, so it's filtered out of this list. Takes userManager.mu.RLock.
func GetAllActiveUsers() []*UserRecord {
    userManager.mu.RLock()
    defer userManager.mu.RUnlock()

    ret := make([]*UserRecord, 0, len(userManager.Users))
    for _, userPtr := range userManager.Users {
        if !userPtr.isZombie {
            ret = append(ret, userPtr)
        }
    }
    return ret
}
```

### Zombie Connection Handling
```go
// Clear a user's zombie status (they've reconnected or been cleaned up).
// The function to MARK a user as a zombie is SetZombieUser, not this one.
// Takes userManager.mu for the map access, then calls into characters
// (a different package) outside the lock.
func RemoveZombieUser(userId int) {
    userManager.mu.Lock()
    u := userManager.Users[userId]
    if connId, ok := userManager.UserConnections[userId]; ok {
        delete(userManager.ZombieConnections, connId)
    }
    userManager.mu.Unlock()

    if u != nil {
        u.Character.SetAdjective("zombie", false)
    }
}

// Check if connection is zombie. Takes userManager.mu.RLock.
func IsZombieConnection(connectionId connections.ConnectionId) bool {
    userManager.mu.RLock()
    defer userManager.mu.RUnlock()

    _, ok := userManager.ZombieConnections[connectionId]
    return ok
}

// Get expired zombie connections for cleanup. Takes userManager.mu.RLock
// for the whole scan.
func GetExpiredZombies(expirationTurn uint64) []int {
    userManager.mu.RLock()
    defer userManager.mu.RUnlock()

    expiredUsers := make([]int, 0)
    
    for connectionId, zombieTurn := range userManager.ZombieConnections {
        if zombieTurn < expirationTurn {
            expiredUsers = append(expiredUsers, userManager.Connections[connectionId])
        }
    }
    
    return expiredUsers
}
```

## Storage Systems

### Item Storage
Storage is the per-player bank inventory. It is slot-based, not a flat
item list: stackable item types (components, food, potions, etc.)
accumulate a `Count` on one `StorageSlot` so, e.g., 50 iron ore occupies a
single slot. Non-stackable types always have `Count == 1`.
```go
type StorageSlot struct {
    Item  items.Item // one representative item for the stack
    Count int        // >= 1
}

type Storage struct {
    Slots []StorageSlot // canonical field

    // Legacy field, kept with omitempty for one release so old save
    // files still deserialize; MigrateStorageSlots folds it into Slots
    // on first load and clears it.
    Items []items.Item
}

func (s *Storage) SlotCount() int             // number of occupied slots (stacks)
func (s *Storage) GetItems() []items.Item     // one Item value per logical unit (a Count-3 slot yields 3 values)
func (s *Storage) GetSlots() []StorageSlot    // copy of the slot list; use when reasoning about stacks
func (s *Storage) AllItemPtrs() []*items.Item // in-place pointers to Slots + legacy Items; ONE pointer per stack. For one-time item migrations only -- every other accessor returns copies.
func (s *Storage) FindItem(itemName string) (items.Item, bool) // an "@<uuid>" handle first (items.FindHandleIn: the slot whose stored item has it, never a name match; a pile ref "@pile:<key>" finds nothing here), else fuzzy match via items.FindMatchIn. A slot keeps its first item while its count drops, so its handle holds until it empties (the touch deck's Take out line, storage remove @<uuid>)
func (s *Storage) AddItem(i items.Item) bool  // increments an existing stack (an exact twin, items.TwinOf / items.SameStack) or appends a new slot
func (s *Storage) TakeOne(i items.Item) (unit items.Item, undo func(), ok bool) // removes one unit (a stackable item's first twin slot, any other item's slot by UUID) and returns the copy to hand out: while the slot holds more it keeps its own item (so its handle) and hands out a twin with its own id (items.Item.SplitCopy); its last unit is the slot's own item. undo puts storage back exactly as it was. The one way a unit leaves storage for a player; there is no RemoveItem
func (s *Storage) RemoveSlot(idx int) StorageSlot // removes and returns the whole slot at idx; panics if out of range
func (s *Storage) MigrateStorageSlots() bool  // storage_migrate.go: folds legacy Items into Slots
func (s *Storage) MigrateDetunedRangedWeapons() bool // storage_migrate.go: U10d ranged rescale over banked items; unmarked and idempotent, runs every load
func (s *Storage) MigrateLegacyMaterials() bool      // storage_migrate.go: CE-3 stale Spec cleanup over banked materials; unmarked and idempotent, runs via migrateLoadedUserMaterials on LoadUser, SwapToAlt, and copyover reload
```

### Inbox Messaging System
```go
type Inbox []Message

type Message struct {
    FromUserId int         // Sender user ID
    FromName   string      // Sender display name
    Message    string      // Message content
    Item       *items.Item // Attached item (optional)
    Gold       int         // Attached gold amount
    Read       bool        // Read status
    DateSent   time.Time   // Timestamp
}

// Add message to inbox (newest first)
func (i *Inbox) Add(msg Message) {
    msg.DateSent = time.Now()
    
    newInbox := &Inbox{msg}
    
    if i == nil {
        (*i) = *newInbox
        return
    }
    
    // Prepend new message
    (*i) = append(*newInbox, (*i)...)
}

// Count read/unread messages
func (i *Inbox) CountRead() int {
    ct := 0
    for _, msg := range *i {
        if msg.Read {
            ct++
        }
    }
    return ct
}

func (i *Inbox) CountUnread() int {
    ct := 0
    for _, msg := range *i {
        if !msg.Read {
            ct++
        }
    }
    return ct
}

// Empty clears the inbox entirely.
func (i *Inbox) Empty() {
    (*i) = Inbox{}
}

// DateString formats msg.DateSent using the configured TextFormats.Time layout.
func (m Message) DateString() string {
    return m.DateSent.Format(string(configs.GetConfig().TextFormats.Time))
}

// DateUnits is DateString cut after its first ", ": the day and the
// date-time, which a narrow mail form keeps whole (plan 3b-3).
func (m Message) DateUnits() []string
```

## User Data Management

### Temporary Data Storage
```go
// Set temporary session data
func (u *UserRecord) SetTempData(key string, value any) {
    u.sessionMu.Lock()
    defer u.sessionMu.Unlock()

    if u.tempDataStore == nil {
        u.tempDataStore = make(map[string]any)
    }
    
    if value == nil {
        delete(u.tempDataStore, key)
        return
    }
    
    u.tempDataStore[key] = value
}

// Get temporary session data. Takes a full Lock rather than an RLock
// because this "getter" lazily allocates tempDataStore on first use.
func (u *UserRecord) GetTempData(key string) any {
    u.sessionMu.Lock()
    defer u.sessionMu.Unlock()

    if u.tempDataStore == nil {
        u.tempDataStore = make(map[string]any)
    }
    
    if value, ok := u.tempDataStore[key]; ok {
        return value
    }
    
    return nil
}

// Atomically returns and deletes one transient value. Use this for single-use
// asynchronous handoffs; composing GetTempData with SetTempData(key, nil) is
// not atomic under concurrent or reentrant consumption.
func (u *UserRecord) TakeTempData(key string) any
```

### Configuration Management
```go
// Get client display settings
func (u *UserRecord) ClientSettings() connections.ClientSettings {
    return connections.GetClientSettings(u.connectionId)
}

// Configuration options stored in ConfigOptions map (any type per key).
// Real keys in use include:
// - "wimpy": int             // health% threshold for auto-flee
// - "prompt" / "fprompt": string // prompt template overrides
// - "tinymap": bool          // compact map display (defaults true if unset)
// - "shortadjectives": bool
// - "auction": bool          // opt out of auction house broadcast messages
// - "fprompt-tog-<name>": bool // fight prompt toggles (bars, pos, target,
//                              // targethealth, targetpos, tank)
// - "fprompt-default-compiled": string // written by `set fprompt tog`; only
//                              // its presence is read (#591, see below)
```

### Fight prompt tokens (`userrecord.prompt.go`)

`ProcessPromptString` renders `{token}`s through one switch. Every token in a
shipped prompt (config.yaml `TextFormats`, the Go defaults in
`configs.TextFormats.Validate`, and `BuildFightPromptTemplate`) must have a
case there; `TestShippedPromptTokensAllRender` reads the switch from source
and fails on a token with none.

The tank block `{tank}{tankpos}{tankbar}` (#591) shows who the player's
target mob is attacking, when that is someone other than the player
(`promptTank`: a player, or a mob such as a companion). `{tank}` renders
` T:Name`, `{tankpos}` the tank's position (empty when standing, same
colours and abbreviations as `{pos}`), `{tankbar}` ` Thp:` and a health bar.
Each carries its own leading space and label because each renders nothing
when nobody else is tanking or the player can't see the fight.

For a screen reader account `{hpbar}`, `{stbar}`, `{cvbar}` and `{tankbar}`
draw a word instead of the bar glyphs: `vitalWord` picks one of the four
words in `vitalWords` (`userrecord.prompt.go`) at 75, 50 and 25 percent of
the reachable pool. Any other player gets the same words when the bars would
not fit (see Drawing the prompt). `ProcessPromptString(s)` renders with bars,
or words for a screen reader account; both go through
`processPromptString(s, words bool)`, whose switch holds every token case.

A player with any toggle set has `fprompt-default-compiled` saved, but the
prompt renders from `BuildFightPromptTemplate()` (memoized compile) rather
than the saved string, so a save compiled by an older template cannot pin
stale tokens.

### Pager (#842, `userrecord.pager.go`)

A reply is held with `HoldReply`, then `EndReply` returns the text to write now: the whole reply, or page one with the rest kept (`PagesWaiting`). `RoutePagerInput` handles Enter and `q` at a stop; `FlushPagesInCombat` sends waiting pages whole when a fight starts. Two rules: combat and an open prompt question both send a reply whole; an open question shows instead of the stop line (`CommandPromptBody`) and takes the typed line, while the pages keep waiting. A reply that fits one page after blank page-edge lines are dropped is sent whole.

A talk's list is never split (plan 3f option A, owner ruling 2026-11-30). `HoldReply(text, units, card)` keeps each message as a `heldText` with its units (`events.Message.Units`, nil for every message that is not a game menu) and whether it is a card (`events.Message.Card`, which makes the skip `pager.SkipChoices`, said "q Choose", C71, C99, C101). `EndReply` turns the held messages into parts (`replyParts`: each run of free text joined and split into lines as before, each menu a `pager.Part` of its own; a menu whose units do not add up to its lines is paged as free text and logged once per reply, C45), cuts them with `pager.Pages`, and keeps `pagerState.list` (the page showing the first entry of the reply's last menu, -1 for none, C86) and `.skip` (`pager.SkipTo`: what q skips to). `skipToLocked() string` is that skip word while page `list` is still ahead, "" otherwise (the caller holds `sessionMu`); the stop line (`pagerStopLine`, its "q Topics" or "q Choose" form) and the deck's page stop read it. In `RoutePagerInput`, `q` (`pagerStopWord`) while `skipToLocked()` is not "" shows page `list` and is consumed (clearing the pages when that was the last; a card's Accept, Topics and Leave arrive there together, C98). `q` inside the menu's own pages drops the rest as before (C42) and sets `pagerState.listCut`; the next Enter at the open menu shows the menu again once (C87: `RouteMenuInput`'s `menu.Empty` case calls `takeListCut()`). A new reply or a new `OpenMenu` clears `listCut`. Enter and every other line otherwise behave as before. `clearPagesLocked` is the one place pages are dropped.

Each page shown gets a new `*PageStop` (`Page`, `Of`, `SkipTo`: "", `pager.SkipTopics` or `pager.SkipChoices`) from `restopLocked`, called wherever pages are shown or cleared, so a stale Next press never pages a later page or a later reply (#976, plan 3f C6, C57). See "Answer owners" below.

Pages are counted in screen rows (owner ruling 6, `pager.Pages`) at `PagerWidth() int`: the width the client reported (`reportedScreenWidth`, which is `connections.ReportedScreenWidth`: a websocket's columns from `Display.GetScreenWidth`, a telnet client's `NAWSReported` width, or a `Display.ScreenWidth` other than the 80 a connection starts at, as the cursor-position report sets), else `WrapWidth`. The stop line's own rows are reserved as it is drawn: word wrapped at `WrapWidth` (as `CommandPromptBody` wraps it), each line counted at `PagerWidth`. `PageRows() int` is the page size in rows the pager uses now (0 when paging is off), which `set pagesize` reports: the page of a reply without a menu, measured with the plain "q Stop" line (`pager.Size`, 32 columns at page 1 of 1). A reply with a menu reserves the longer skip line ("q Topics" or "q Choose", 34 columns), a row more only under 34 columns (plan 3f C73, C101).

### Answer owners (`userrecord.answers.go`, plan 3f)

What the player's next typed line would answer, for the touch deck's choice states (`internal/buttons/choices.go`). `answerSource` reads it in `world.processInput`'s routing order: a prompt question (`GetNextQuestion`) first, then a page stop, then the open game menu.

- `ChoiceKind`: `ChoiceNone`, `ChoicePromptMenu`, `ChoicePromptText`, `ChoicePages`, `ChoiceDialogue`. `AnswerKind()` returns it without building choices (the per-round deck build reads it).
- `AnswerOwner() any`: the object a choice press is bound to: the current question's `*menu.Menu` for a menu question (P29: `AskMenu` makes a new one on every handler run), the `*prompt.Question` itself for free text, the `*PageStop` showing, or the open game menu's record (a new one on every `OpenMenu`, so a re-shown talk list is a new owner); nil when nothing waits. Compared by identity.
- `ChoiceView() ChoiceView`: the kind, the owner and the `Choice`s in the deck's order. A menu's numbered entries (`menu.Menu.Numbered`, Leave last), each answered by its number and labelled with the text's words (plan 3f C100: `Choice` has no deck-only word). A page stop's choices are Next (id `next`, line "") and then, by `SkipTo`, Topics (id `topics`), Choose (id `choices`, C99) or Stop (id `stop`), the second always with line `q`; their labels come from the pager's one table, `pager.StopWords`, so they are the stop line's words (`pageChoices`, C101; `TestPageChoices_WordsAreTheStopLinesWords`). A free-text question has none. `Choice.Line` is exactly what typing would send (C7).
- `PageStop{Page, Of, SkipTo}` and `PageStopView() *PageStop` (nil while a question is open, since the question takes the typed line).
- `CommandAnswer(line, flags, owner) bool` (`userrecord.go`): queues a choice press's line as `CommandFlagged` does (both go through `queueFlagged`), with `events.Input.Owner` set; `world.processInput` refuses it when the owner is no longer `AnswerOwner()`. Reports whether it queued.

Pinned by `userrecord.answers_test.go` (`TestAnswerOwner_FollowsProcessInputsOrder`, `TestPageStop_ANewOwnerForEveryPageShown` and the rest).

## Online User Information

### Online Status Tracking
```go
type OnlineInfo struct {
    Username      string // Login username
    CharacterName string // Character display name
    Title         string // Skill/mutation-derived title (skills.GetTitle), NOT a level or class name
    OnlineTime    int64  // Seconds online
    OnlineTimeStr string // Formatted time string
    IsAFK         bool   // Away from keyboard status
    IsAI          bool   // True if the connection is an AI-flagged playtest session
    Role          string // User role (guest/user/admin)
}
```
There is no `Level`, `Alignment`, or `Profession` field. DOGMud has no
character levels or classes; `Title` is derived from the character's
mutations, skill ranks, and stats via `skills.GetTitle(...)`, called from
`(*UserRecord).GetOnlineInfo()`.

## Integration Patterns

### Character System Integration
```go
// Users have associated characters
- user.Character                    // Full character data
- user.Character.Name               // Character name
- user.Character.RoomId             // Current location
```
`Character` has no `Level` field. DOGMud has no character levels;
progression is use-based (see CLAUDE.md and `internal/characters/context.md`
if present).

### Connection System Integration
```go
// Users map to network connections
- user.connectionId                // Current connection
- connections.GetClientSettings()  // Display preferences
- connections.SendTo()             // Send messages to user
```

### Wrap width (`wrapwidth.go`)

`func (u *UserRecord) WrapWidth() int` is the only source of a wrap width.
A websocket session wraps at the smallest of `Display.GetScreenWidth()`,
`MaxAutoWrapWidth` (80) and `LineWidth` when set, never below `MinWrapWidth`
(30). Every other session gets `GetLineWidth()`, narrowed to the width its
client reported when that is narrower (#922, owner 2026-11-19: all server
wrapped text, menus included, never only menus), and never below
`MinWrapWidth` for a report; a wider report never widens it. A nil receiver
gets `GetLineWidth()`. So `set linewidth` above 80 still works on telnet and
can only narrow a web session. "Reported" is
`connections.ReportedScreenWidth` (via `reportedScreenWidth`,
`userrecord.pager.go`), the one rule `PagerWidth` and the prompt record also
use: a websocket's columns, a telnet NAWS width, or a cursor-position report.
`TestOnlyWrapWidthReadsTheSavedLineWidth` in `internal/guards` keeps it the
only reader of `GetLineWidth` that wraps.

### Drawing the prompt (#922, `userrecord.prompt.go`)

`CommandPromptBody() string` is the prompt to draw (an open question, else
the pager's stop line, else the player's prompt, word wrapped to
`WrapWidth()` by `messaging.WrapPrompt`, then what they typed and a telnet
go-ahead). A prompt that fits is unchanged byte for byte; a longer one breaks
between words, never mid-bar. It clears nothing.

Words when the bars will not fit (owner, 2026-11-26, from Malia's Galaxy
S21 check): the player's prompt is rendered with its bars first, and when
its widest line (`util.WidestLine`, the measure `templates.WidestLine` also
is) is wider than `WrapWidth()` and `WrapWidth()` is below
`MaxAutoWrapWidth` (80), it is rendered again with the word form a
screen reader account hears (`processPromptString(s, true)`: `{hpbar}`,
`{stbar}`, `{cvbar}` and `{tankbar}` become `vitalWord`s), then wrapped as
any prompt is. Any client, telnet included. A go-ahead client and an AI
port connection, which get the prompt whole, keep the bars at any width; a
screen reader account has words at any width. The question and the stop
line have no bars and are not affected. An 80 column (desktop) screen keeps
the bars always: the shipped fight prompt with its tank block is wider than
80 and wraps there with its bars (owner, 2026-11-26). Every sender draws it with
`SendCommandPrompt(connId, prompt, sent)`, which hands it to
`connections.SendPrompt` with its last line's width from `PromptCols(prompt)`
(tags, escapes and the go-ahead take no columns, every other character one:
`connections.MinCols`, a lower bound; the connection counts the lines above
from the line breaks it writes); the connection clears every row of
the prompt on screen and records the new one (`internal/connections`
`prompt.go`). Text that replaces the prompt goes through
`connections.SendReplacingPrompt`. There is no `GetCommandPrompt`: a sender
that clears a row itself would leave the record wrong.

The narrow forms of the Go-built screens (plan 3b-3) pick their width from a
wrap width with two pure functions here, so `internal/usercommands` and the
scan screen in `internal/actions` share them: `NarrowFormWidth(width)` (42,
or 30 below that, or the width itself if narrower) and
`RedrawnFormWidth(width)` (80 at 80 and wider, else `NarrowFormWidth`), for a
screen whose 80-column layout was itself redrawn. Both are bands that measure
nothing: a 40 or 41 column reader gets 30 where `templates.Process` may pick
a template's 42 form.

A web client reports its columns twice: on its websocket address
(`/ws?cols=57`, read in `main.HandleWebSocketConnection` so the connect
splash fits) and by `Client.Display` (`modules/gmcp`). Both go through
`StoreReportedCols(id, cols) int`, which clamps to `MinWrapWidth`..
`MaxAutoWrapWidth`, writes `Display.ScreenWidth` only when it differs, and
returns the width. `ParseReportedCols(s)` reads the address's text value:
whole numbers only, unclamped. `StoreAddressCols(id, raw) int` is the
address path in one call: parse, store, and return the width to draw the
splash at (80 when the value is missing or bad).

`StoreReportedRows(id, rows) int` (#842) does the same for the web
client's row count: clamped to `pager.MinScreenRows`..`pager.MaxSize` (it
was `pager.MinSize` before plan 3f C44, which made every page on a
sideways phone taller than its 9-row screen), stored in
`Display.ScreenHeight` only when it differs. Telnet heights come from NAWS,
stored as sent; `pager.Size` reads one under `MinScreenRows` as
`MinScreenRows`.

`StoreReportedDeck(id, deck) bool` (`deck.go`, #779) stores a web client's
touch deck (`connections.DeckReport`) on its connection: rows clamped to
1..`MaxDeckRows`, columns to 1..`MaxDeckCols`, characters per cell line to
0..`MaxCellChars`, reserved cells kept once when on the grid, sorted. It
writes and reports true only when the deck changed.

Before login there is no user, so `LoginWrapWidth(id) int` gives the width
from the connection: a websocket's stored `Display.ScreenWidth`, clamped to
30..80 again, or 80 when it stored none; every other connection 80, whatever
its terminal reports. `internal/inputhandlers` lays the login prompts and
their errors out to it for a web client, and sends telnet's unchanged.
`ConnectionWrapWidth(id) int` is for text sent to a connection that may or
may not have a user (the goodbye as it leaves): the logged-in user's
`WrapWidth` when there is one, else `LoginWrapWidth`.

### Screen reader setting (`screenreader.go`)

- `TurnOnScreenReader` is the only way the setting turns on. It also saves
  light combat text and reports whether combat text changed.
- `TurnOnReportedScreenReader` is its form for a connection's report. It
  returns the lines to send: `ScreenReaderOnNotices`, then
  `ScreenReaderCombatLines` when combat text changed. It returns nothing when
  the setting is already on. The caller must own the
  record (before login publishes it, or on MainWorker).
- `StoreAddressScreenReader` records the websocket address's `sr=1` on the
  connection; `StoreReportedScreenReader` writes a web client's report
  (shared with `Client.Display` in `modules/gmcp`) and reports whether the
  stored value changed, so the touch deck can fold or unfold its levels
  (#779, D30).

### Game menu session (#375 phase 0)

A player has at most one open game menu (`activeMenu`, with its
`menu.Session`) besides the command prompt. Files: `userrecord.menu.go`,
`menu_gate.go`, `userrecord.promptroute.go`, `userrecord.activity.go`. The
menu itself (rendering, resolving) is `internal/menu`; see its `context.md`.

- `OpenMenu(m, s) (menu.CloseReason, bool)`: opens and sends the menu on
  `CategoryScreen`. It refuses with the gate's reason while an interrupt rule
  holds, and refuses with `menu.CloseNone` while a prompt is open. Opening
  replaces an open game menu (the old one's `OnClose` gets `CloseReplaced`).
  With `Session.ShowLast` the menu text is queued at event priority 50
  (`menuShowLastPriority`): after the pass's ordinary lines, including the
  quest banner and rewards a grant prints on a later event, and before the
  prompt redraw at 100. The text goes out with its keep-together units
  through `sendMenuText(text, units, card, priority)` (`userrecord.go`, the
  one sender for every game menu render in users: `OpenMenu` and the C87
  re-show), which sets `events.Message.Units` from `menu.RenderParts` and
  `events.Message.Card` from `isCard(m)` (`menu.Menu.IsCard`: an entry with
  `Back`, a card), so the pager keeps a list whole and names the skip (plan
  3f option A). `sendTextAt` and `sendMenuText` share `queueText`.
- `CloseMenuWithMob(mobInstanceId)`: closes the open menu whose
  `Session.MobInstanceId` is that NPC, with the `ClosePartnerLeft` line at
  priority 40 (after the NPC's exit or death line). `rooms.Room.RemoveMob`
  calls it for every player in the room, so every way an NPC leaves (a move,
  a despawn, a death) ends the talk at once.
- No question in a fight (touch plan 3c, owner ruling O1): `StartPrompt`
  refuses in a fight. It drops any prompt still open, says "You can't do that
  while fighting." and returns nil, so every caller tests for nil and returns
  (`internal/guards/prompt_nil_check_guard_test.go`). A fight's start drops
  an open question the same way, modal ones too, through
  `clearPromptForRuleLocked` and `takeMenuAndPromptForRule` (renamed from
  `clearNonModalPromptLocked` and `takeMenuAndNonModalPrompt`), with the
  "You break off as the fight begins." line (`menu.CloseCombat`'s tail).
- `StartPrompt` closes an open game menu (the prompt replaces it). A new
  prompt also forgets the last question the redraw drew
  (`PromptDrawnTempKey`), so its question is redrawn after the command's own
  lines even when it reads the same as the last one (a second stake at
  Sable, #375 R14).
- `RouteMenuInput(line, typed)`: offers a line to the open menu and reports
  whether it consumed it. Only typed lines answer. A chosen entry re-checks
  `menuGate` and `Session.StillValid` first; a line that is not an answer
  closes the menu (`CloseOtherCommand`), announced, so a talk menu says
  "You break off your talk with <name>." before the command's output (owner
  ruling 2026-10-30, #690), and returns false so the caller runs it as a
  command. Leave (`menu.Leave`, typed or a deck press) closes the menu with
  `CloseLeft`, announced, so a talk says "You end your talk with <name>."
  and a menu with no topic says nothing (plan 3f C102). Enter on a `NoEnter` menu (`menu.Empty`; every game menu is one
  since plan 3f, owner ruling 2026-11-30) is consumed and sends nothing,
  except once after `q` cut that menu's pages short (`takeListCut()`), when
  the menu is shown again through `sendMenuText` so it pages by option A
  (C87). The prompt is still redrawn after the consumed line by
  `world.processInput`'s `sendPrompt(user)`.
- `CloseMenu(reason)`: closes and speaks the interrupt line.
- `CheckMenuInterrupts()`: closes the menu when `menuGate` holds, and a
  non-modal prompt only on a NEW interrupt, except a fight, which closes any
  prompt: `StartPrompt` records the rule already holding as
  `Prompt.OpenedUnder` (never `CloseCombat`, since no prompt opens in a
  fight), and that same rule does not close it. When no rule holds the record
  is cleared, so the same rule starting again does close it. Sitting is not a rule, so mail opened
  while resting, or a player sitting down, never closes a prompt.
  Room changes and follow pulls always close a non-modal prompt. A closed
  prompt's `SetAsideLine` is spoken after the interrupt line. Pushed by the busy observers (`characters.BusyStateChanged`),
  `hooks` condition changes, and `actions.Sleep`; also called on every choice.
- `CloseMenusForRoomChange()`: any move closes the game menu, any non-modal
  prompt, and a `RoomBound` prompt ("You left the room, so the edit is
  cancelled."). Called from `hooks/RoomChange_MenuClose.go`.
- `CloseMenuForFollow()`: silent close because a leader is pulling the player
  away; returns the session's topic, its names, and whether anything was open.
  `actions.BreakOffMenuToFollow` speaks the three lines.
- `MenuOrPromptOpen()` is what `Char.Menu` reports; `HasOpenMenu()` is the game
  menu alone.
- A choice holds the `MenuChanged` signal until `OnChoose` returns, so a
  chosen entry that opens the next menu (a chained menu) never tells the client
  the menu closed in between.
- `MenuChanged` is queued inside the same `sessionMu` critical section as the
  state change, so signals cannot queue out of order. Callbacks and `SendText`
  run after `sessionMu` is released, so a callback may open another menu.

**`menuGate` rules** (first match wins, `CloseNone` when none holds): dead
(`CloseDead`), in combat, acting (casting, crafting, salvaging: `CloseBusy`),
asleep, the quit timer (`CloseQuitting`), controlled (`CloseControlled`).
Being off their feet (sitting, prone, supine, any non-standing position) is
not a gate (owner 2026-10-20: off their feet is not a gate for audio
interactions); a seized player is gated by control, not position. The quit timer is condition 0 (`quitConditionId`, "Meditating"). The gate is
built from the same sources as the shared busy check filed as #640; move it
onto that check when it lands.

**Prompt routing.** `RoutePromptInput(line, typed)` gives one input line to the
open command prompt and returns the line to run next. A queued line (typed
false) never answers. A non-modal prompt whose menu question does not recognise
a typed line closes and the line runs as a command; its `SetAsideLine`, if
set, is spoken first ("You set your unsent mail aside."). `ClearFinishedPrompt()`
clears a prompt whose questions are all answered, so `Char.Menu` reports it
closed at once.

**Activity.** A line a game menu consumed never reaches `TryCommand`, so
`NoteActivity()` stamps the last input round and calls `WakePresence()` (Idle
or AFK back to Active). `usercommands.TryCommand` calls `WakePresence` for every
command but `afk`.

### Prompt System Integration
```go
// Users can have active prompts
- user.StartPrompt(command, rest) (*prompt.Prompt, bool) // creates or reuses the active prompt; nil in a fight (O1)
- user.GetPrompt() *prompt.Prompt                        // read the active prompt
- user.ClearPrompt()                                     // clear it
- user.inputBlocked                                      // Input processing control (via BlockInput/UnblockInput)
```
`prompt.Ask()` is not a package-level function: it is a method,
`(*prompt.Prompt).Ask(question, responseOptions, defaultOption ...)`,
called on the prompt returned by `StartPrompt`/`GetPrompt`.

**Masked answers (#868, `userrecord.textmask.go`).** A prompt question
marked `MaskInput()` is a secret answer.
- `SyncTextMask()` runs on the world goroutine. It computes from the prompt
  whether the next line is a secret answer (false while a game menu is open),
  stores that under `sessionMu` for every connection type, and sends a web
  client `TEXTMASK:true` or `TEXTMASK:false` only when the state changed on
  that connection (a new connection id starts unmasked). Callers, always
  with `sessionMu` released: `processInput` (deferred, after each line),
  `enterWorld` (every login and reconnect), `ClearPrompt`, `StartPrompt`,
  `OpenMenu`, and the menu and prompt close paths.
- A dropped masked question (K31): when a fight drops a masked question
  (`clearPromptForRuleLocked`) `secretLineAside` is set, because the
  half-typed secret is still in the player's box. `DiscardSecretLine()` takes
  no argument; `processInput` calls it only for a hand-typed line, which it
  drops unsent saying `SecretLineAsideLine` ("You set that aside; nothing was
  sent."). A button press neither takes nor clears the flag. `SyncTextMask`
  keeps the input masked until that line arrives. `CommandPromptBody` draws
  the unsent text masked through `term.MaskEcho` while the input is masked
  (the one copy, shared with the keystroke echo in `inputhandlers`); the
  web client holds its ticks and triggers while masked and empties the box
  on unmask.
- The set-aside holds only while the web client's box has text (O9).
  `SyncTextMask` also sends a web client `SETASIDE:true` / `SETASIDE:false`
  when `secretLineAside` changed on that connection (`setAsideSent`, reset
  with a new connection id), after any `TEXTMASK`, through the same seams.
  The client answers an empty box with GMCP `Char.Input.Cleared`, which
  `modules/gmcp` `handleCharOp` turns into `EndSecretLineAside()` once the
  player has no client commands queued (a queued line takes it first): with a
  set-aside pending it clears the flag and syncs (the input unmasks); with
  none it does nothing. `StartPrompt`'s in-fight drop (K23) is its other
  caller.
- `InputMasked()` returns only that stored flag. It is the one call the
  connection goroutine (the echo and history handlers) may make; it never
  reads the prompt.
- Tests: `CaptureTextMaskForTest(websocket)` replaces the TEXTMASK send
  seams and returns the frames sent plus a restore func.

### Event System Integration
```go
// Users participate in game events
- events.AddToQueue()             // Queue user actions
- user.EventLog                   // Track user events
- user.lastInputRound             // Input timing
```

`UserRecord` queues a condition through `events.Condition` rather than
applying it directly (`AddCondition`, `AddConditionMagnitude`,
`AddConditionScaled`, `AddConditionTickScaled` in `userrecord.go`), so the
holder does not have the record until `hooks.ApplyConditions` runs.
`AddConditionTickScaled` (tick amount at apply, 2026-09-28) queues
`TickScale` alongside `LifeEpoch`; `hooks.setTickAmountAtApply` reads it to
compute a `tick_pool` condition's per-round amount where the record lands,
at the applier's scale (0 means 1.0). `internal/hooks/spell_tick_scale.go`'s
`spellTickScale(caster)` is the one caster formula a spell passes through
it, so a heal- or damage-over-time scales with the caster's skill and gear
from the first cast, not only on a recast. `mobs.Mob.AddConditionTickScaled`
is the mob twin, documented in `internal/mobs/context.md`.

`QueueCondition(evt events.Condition)` (messaging M6 slice 1) queues a
condition the producer filled in, stamping this user as the holder and the
current life epoch over whatever the producer wrote there. It is the door a
caster rides through (`Caster`, `CasterCrit`, `CastStart`), and the four add
doors above are now this door with their own fields set.

## Usage Examples

### User Authentication
```go
// Authenticate user login (LoadUser looks the username up in the
// UserIndex internally: there is no separate userIndex.GetByUsername step)
username := "player1"
password := "secretpass"

user, err := LoadUser(username)
if err != nil {
    return errors.New("user not found")
}

// Verify password
if !user.PasswordMatches(password) {
    return errors.New("invalid password")
}

// User authenticated successfully
fmt.Printf("Welcome back, %s!\n", user.Username)
```

### User Management
```go
// Create new user
connectionId := uint64(12345)
userId := users.GetUniqueUserId()

user := users.NewUserRecord(userId, connectionId)
user.Username = "newplayer"
user.Character.Name = "NewPlayer"
if err := user.SetPassword("password123"); err != nil {
    return err
}

// CreateUser assigns UserId/Role, saves the file, registers the user in
// the UserIndex, and adds it to the active-users maps: no manual map
// manipulation needed.
if err := users.CreateUser(user); err != nil {
    return err
}
```

### Item Storage Operations
```go
// Store item in user's bank storage (AddItem stacks stackable types
// automatically; see the slot-based Storage struct above)
sword := items.New(101) // Create sword item
if user.ItemStorage.AddItem(sword) {
    user.SendText(messaging.CategorySystem, "Item stored successfully.")
}

// Retrieve item from storage: take one unit out, hand it over through the
// acquire seam, and put storage back if the player cannot carry it
// (usercommands.storageRemoveQuiet is the real one).
storedItem, found := user.ItemStorage.FindItem("sword")
if found {
    unit, undo, ok := user.ItemStorage.TakeOne(storedItem)
    if ok && !acquire.AcquireItem(user, unit, acquire.AcquireStorage) {
        undo()
    } else if ok {
        user.SendText(messaging.CategorySystem, "Item retrieved from storage.")
    }
}
```
`Character` has no `GiveItem` method; the equivalent is `StoreItem`.
`SendText` takes a `messaging.Category`, not just a string. An empty string
sends nothing (the pipeline renders it as nothing), so a message that comes
out empty at runtime stays silent. A deliberate blank line is
`SendBlankLine(cat)` (#610), which delivers exactly one empty line and accepts
only the screen categories `messaging.BlankLineAllowed` names (System, Screen,
Admin, RoomDescription); any other category is refused and logged. The
guards in `blank_line_guard_test.go` (internal/guards) fail CI on a literal empty `SendText`
text and hold every `SendBlankLine` call to a per-file count with a reason.

### Messaging System
```go
// Send message with attachment
message := users.Message{
    FromUserId: senderUserId,
    FromName:   sender.Character.Name,
    Message:    "Here's that sword I promised you!",
    Item:       &sword,
    Gold:       100,
    Read:       false,
}

recipient.Inbox.Add(message)
recipient.SendText(messaging.CategorySystem, "You have a new message!")

// Check unread messages
unreadCount := recipient.Inbox.CountUnread()
if unreadCount > 0 {
    recipient.SendText(messaging.CategorySystem, fmt.Sprintf("You have %d unread messages.", unreadCount))
}
```

### Zombie Connection Cleanup
The real cleanup path (`internal/hooks/NewTurn_CleanupZombies.go`) does not
call `user.Save()` or a `RemoveUser` directly. It queues a `leaveworld`
system event per expired userId, which the normal disconnect flow then
handles:
```go
expTurns := uint64(et.SecondsToTurns(int(gp.ZombieSeconds)))

expZombies := users.GetExpiredZombies(evt.TurnNumber - expTurns)
for _, userId := range expZombies {
    events.AddToQueue(events.System{
        Command:     `leaveworld`,
        Data:        userId,
        Description: `Zombie Expired`,
    })
}
```
There is no `users.RemoveUser` function. Tearing down an account entirely
(deleting its save file, index entry, and disconnecting it) is
`users.RemoveUserAndDisconnect(userId int) error` (a different,
much more destructive operation than zombie cleanup).

## Presence Machine Integration (chunk 5)

The Presence machine lives on `Character`, not `UserRecord`. Only the
TCP-close side of the connection lifecycle is wired inside this package;
login-complete and input-wake are wired elsewhere:

- **`users.go`, TCP-close observer:** `LogOutUserByConnectionId` calls
  `u.Character.Presence.TransitionTo(presence.Disconnected, ...)` with
  `TriggerTCPClosed` when a connection is dropped. This fires the
  scheduler-cancel observer automatically.
- **Login-complete (NOT in this package):**
  `internal/hooks/PlayerSpawn_HandleJoin.go` fires
  `Presence.TransitionTo(presence.Active, ...)` with `TriggerEnteredRoom`
  when the character is placed in its starting room.
- **Input wake (NOT in this package):** `internal/usercommands` (both
  `afk.go` and `usercommands.go`) fires
  `Presence.TransitionTo(presence.Active, ...)` with
  `TriggerInputReceived` when a command is dispatched.
  `(*UserRecord).SetLastInputRound` in `userrecord.go` only updates the
  `lastInputRound` counter; it does not touch Presence itself (see the
  comment on that function for why the wake logic had to move to the
  per-command entry point).

### OnlineInfo.IsAFK (compat shim)

`OnlineInfo.IsAFK` continues to exist on the struct used by `online.go`
for the player list. In chunk 5 it is populated by:

```go
IsAFK: u.Character.Presence.State() == presence.AFK,
```

replacing the old ad-hoc computation
`ManualAFK || (roundNow - lastInputRound >= afkRounds)`. The `online`
command display and any `(afk)` marker in room descriptions still work
identically. The Presence machine is the only thing that changed.

The `Idle` Presence state is intentionally invisible to the UI in v1.
Only `AFK` surfaces to players via the `(afk)` tag.

## Gotcha: alts break Character-scoped save migrations

The bank is **account**-scoped and inventories are **character**-scoped, and
the two do not line up:

- `ItemStorage Storage` lives on `UserRecord` (`userrecord.go:46`). There is
  one per account.
- Alt characters persist as `<userId>.alts.yaml` (`character_index.go:78-79`).
  Each is a separate `characters.Character` with its **own** `MiscData`.

So a run-once marker stored in `Character.MiscData` does **not** protect a
`UserRecord`-scoped structure: the shared bank can be migrated once per alt.
The reverse hazard is just as real — `characters.New()` produces empty
`MiscData`, and a brand-new account plays its whole first session on an
in-memory record that never passes through `LoadUser`, so a marker can also be
absent when the data has already been touched.

**The working pattern is idempotence, not marking.** Both halves of the U10d
ranged detune go unmarked and run on every load, and rely on the operation
being a no-op the second time:

- `Storage.MigrateDetunedRangedWeapons` (`storage_migrate.go:40`) for the bank
- `Character.MigrateDetunedRangedWeapons`
  (`internal/characters/migrate_detuned_bows.go:64`) for inventory, component
  bag, bandolier, pet inventory and equipment
- `Storage.MigrateLegacyMaterials` (`storage_migrate.go`) and
  `Character.MigrateLegacyMaterials`
  (`internal/characters/migrate_legacy_materials.go`), invoked together through
  `migrateLoadedUserMaterials` unconditionally from `LoadUser`,
  `UserRecord.SwapToAlt`, and copyover `loadUserById`

Idempotence comes from `items.MigrateDetunedBow` itself (the per-item
`DetuneMigrated` flag plus a value guard), not from a caller-side flag.
`characters.MigrateEnchantments` is the older instance of the same pattern:
no guard at all, idempotent by construction because `enchantments.ApplyTier`
restores a captured baseline before re-deriving the spec. Copy that. Note
`MigrateStorageSlots` (`storage_migrate.go:13`) IS self-guarded, but on the
**data** (`len(s.Items) == 0`), not on a marker — which is the same idea.

## Dependencies

- `internal/characters` - Character system integration for user avatars
- `internal/connections` - Network connection management and client settings
- `internal/items` - Item system for storage and inventory management
- `internal/configs` - Configuration management for user settings
- `internal/prompt` - Interactive prompt system for user input
- `internal/util` - Utility functions for hashing, file operations, and validation
- `internal/mudlog` - Logging system for user events and debugging
- `internal/events` - Event queue (login/logout, web client commands)
- `internal/messaging` - `SendText` categories, combat-verbosity parsing, and
  the `SightDecision` the prompt sight check returns
- `internal/mobs` - Charm tracking cleanup on login/zombie/removal
- `internal/quests` - `LoadUser`, `UserRecord.SwapToAlt` and the copyover
  reload (`loadUserById`) run
  `Character.MigrateQuestProgress` through `logQuestMigration` (retired
  quests, renamed steps, quest 11's `sided` step, branch mismatches logged;
  #958). Quest step migration (`DoQuestStepMigration`, per user
  `migrateQuestSteps`: over `QuestProgress` and `ShelvedQuests`, a deleted
  quest is dropped and a removed step resets to `start`; the quest is looked
  up with `GetQuestById`, since `GetQuest` is nil for an unknown step; a
  deleted quest's remembered actions go too, through
  `Character.DropDeletedQuestEarly`)
- `internal/skills` - Title derivation for `OnlineInfo.Title`
- `internal/spells`, `internal/gametime`, `internal/term` - prompt token
  rendering (`userrecord.prompt.go`)
- `internal/audio` - Music/sound tracking (`PlayMusic`/`PlaySound`)
- `internal/copyover` - Copyover contributor interface (`copyover.go`)
- `internal/state`, `internal/state/presence`, `internal/state/position` -
  Presence/position state machines (chunk 5, lives on Character but
  connection lifecycle wired here)
- `internal/conditions`, `internal/state/awareness` - only pulled in by
  `test_helpers.go` (`NewTestUser`), not by any production path
- `golang.org/x/crypto/bcrypt` - Password hashing (current format)
- `gopkg.in/yaml.v2` - YAML serialization for user data persistence

## Files

| File | Purpose |
|------|---------|
| `users.go` | Registry, connect/disconnect, lookup, save file read/write (`LoadUser`, `loadUserFromPath`, `SaveUser`, `SaveAllUsers`). A validating load runs `Character.DiscardEndedStealthRecords()` before `Validate(true)`, so a stealth record the logout reveal expired is not told as "emerges from the shadows" after login (#451) |
| `userrecord.go` | The `UserRecord` type. `(*UserRecord).AchievementsExcluded()` is the one predicate for "admin or AI-flagged, kept out of achievements"; the award poll (`hooks/Achievements_Poll.go`) and the `achievements` screen both call it (#612) |
| `userrecord.textmask.go` | `InputMasked` (the stored flag, safe from the connection goroutine) and `SyncTextMask` (world goroutine: compute, store, send `TEXTMASK` and `SETASIDE` to a web client on a change) for masked in-game answers such as `password` (#868); the K31 set-aside: `DiscardSecretLine`, `EndSecretLineAside` (plan 3c O9) |
| `userrecord.prompt.go` | Prompt rendering and tokens. `SetPromptSightCheck(fn func(*characters.Character) messaging.SightDecision)` registers the reader's room sight (`messaging.ReaderSight`), wired at boot in `main.go` because `users` cannot import `rooms`; nil (boot, tests) means full sight. The fight prompt reads it to name a combat target below full sight as combat lines do, "a figure" at shapes and "something" with none, and to hide its health and position (#455) |
| `storage.go` / `storage_migrate.go` | Bank inventory (`Storage`, `StorageSlot`), its legacy `Items`-to-`Slots` shape migration, and the U10d ranged-weapon rescale over banked items |
| `index.go` / `index_rebuild.go` / `character_index.go` | Name/character indexes |
| `migration.go` | Per-user migrations |
| `validate_actor_name.go` | Name validation (`ValidateActorName`; `ValidateActorOpts.SkipMaxLength` keeps a username from before `NameSizeMax` fell to 28 in plan 3b-3, used by `start`) |
| `inbox.go` | Player mudmail |
| `onlineinfo.go` | Who-list / online presence data |
| `userlog.go` | Per-user log |
| `password.go` | `SpendPasswordCheck` (one bcrypt compare against a fixed hash, for a login with no account to check; both the game login and /admin call it) and `SavePasswordUpgrade` (persists the bcrypt hash `PasswordMatches` made from a legacy SHA-256 one). `CountSpentPasswordChecksForTest` in `test_helpers.go` counts spends |
| `autosave_prepare.go` | Two-phase save for autosave (`PrepareUserWrite`, `PrepareAllUserWrites`, `CancelPendingUserWrite`, `SetAutosaveQueue`) |
| `copyover.go` | Copyover contributor |
| `memory.go` | Memory reporting |

Saves live at `_datafiles/world/dogmud/users/<id>.yaml`. That directory has its
contents gitignored but ships a tracked `.gitkeep`. Without it a fresh clone
fails `ValidateWorldFiles` and the server dies before loading a room.
`ValidateWorldFiles` requires every folder the default world has, so the
default world's `users/` ships only a `.gitkeep` too: no account, and so no
admin credential, ships in any world. An operator makes an admin by creating
an account in game, then (server stopped) setting `role: admin` in its file.

### Saving is two-phase (chunk 3.6b-1)

`SaveUser` is now the synchronous composition of `PrepareUserWrite` (marshals
live character state; must hold the world lock) and `savequeue.Commit` (the
durable write). Autosave prepares and commits at different times; every other
caller still gets "save now, tell me if it failed" and is unchanged.

Two things follow, and the second one bites:

**A user file is expensive to write, and only became so recently.** Chunk 2.8
routed `SaveUser` through `util.Save`, which fsyncs. A realistic 48KB character
went from 0.696 ms to 3.873 ms. At 100 players that is 387 ms of world lock,
which made users the LARGER half of the autosave pause and is why they were
pulled into 3.6b-1's scope after originally being out of it. User saves were
cheap because they were not durable.

**Every synchronous save must cancel a pending one** (guard G2), which
`SaveUser` does. A queued write holds an older snapshot by definition, so
letting it commit after a synchronous save rolls the character back to whenever
autosave last looked at them. For a user that can resurrect spent gold or a
consumed item, which is worse than the stale-room case.

There is no delete phase for users: removing a user file is account deletion,
not an autosave concern.

`users` does not own the queue. `SetAutosaveQueue` points it at the one shared
with `rooms`, and that sharing is load bearing: rooms and users must land in one
pending set prepared in one lock hold, or the two halves of an item transfer can
tear.

## WalkItems and GetAllLoadedUsers (walk_items.go)

`(*UserRecord).WalkItems` walks the active character, the bank (slots and
the legacy list) and inbox attachments. Alts are not in memory; the bauble
sweep reads `<userid>.alts.yaml` from disk. `GetAllLoadedUsers` returns
every user in memory, zombies included (`GetAllActiveUsers` skips them).
