# GoMud Connections System Context

## Overview

The GoMud connections system provides comprehensive network connection management with support for both traditional telnet and WebSocket connections. It features connection lifecycle management, input handling with history, heartbeat monitoring for WebSocket connections, client settings management, and thread-safe connection operations with graceful shutdown support.

## Architecture

The connections system is built around several key components:

### Core Components

**Connection Management:**
- Thread-safe connection tracking with unique IDs
- Dual protocol support (telnet and WebSocket)
- Connection state management (Login, LoggedIn, Zombie)
- Automatic connection cleanup and resource management

**Input Processing:**
- Chainable input handler system with state management
- Command history with navigation (up/down arrows)
- Special key handling (Enter, Backspace, Tab)
- Input buffering and clipboard support

**Client Settings:**
- Screen dimension tracking and defaults (`DefaultScreenWidth`, `DefaultScreenHeight`, `SmallScreenMaxWidth`)
- Small-screen detection (`DeckReport.IsPhoneGrid`, `ClientSettings.IsSmallScreen`) and atomic one-time notice claiming (`ClaimSmallScreenNotice`, `ClientSettings.SmallScreenNoticed`)
- MSP (MUD Sound Protocol) support detection
- Telnet protocol option management
- Display preference configuration

**Heartbeat System:**
- WebSocket connection monitoring with ping/pong
- Configurable timeout and interval settings
- Automatic connection cleanup on timeout
- Thread-safe heartbeat management

## Key Features

### 1. **Dual Protocol Support**
- **Telnet Connections**: Traditional MUD protocol with full terminal control
- **WebSocket Connections**: Modern web-based connections with heartbeat monitoring
- **Unix Socket Support**: Local connections for development and administration
- **Protocol Detection**: Automatic handling based connection type

### 2. **Advanced Input Management**
- **Handler Chaining**: Multiple input processors with configurable order
- **Command History**: 10-command history with navigation
- **Special Key Support**: Enter, Backspace, Tab handling
- **Input Buffering**: Real-time input processing with buffer management

### 3. **Connection State Management**
- **Login State**: Initial connection before authentication
- **LoggedIn State**: Authenticated and active connections
- **Zombie State**: Disconnected but not yet cleaned up
- **Thread-Safe Operations**: All connection operations are mutex-protected

### 4. **Robust Heartbeat System**
- **WebSocket Monitoring**: Automatic ping/pong for connection health
- **Configurable Timeouts**: Customizable ping intervals and pong wait times
- **Graceful Degradation**: Automatic cleanup on connection failure
- **Resource Management**: Proper goroutine cleanup on disconnection

## Connection Structure

### Connection Details Structure
```go
type ConnectionDetails struct {
    connectionId      ConnectionId    // Unique connection identifier
    state             ConnectState    // Current connection state
    lastInputTime     time.Time       // Last input received timestamp
    conn              net.Conn        // Raw network connection
    wsConn            *websocket.Conn // WebSocket connection (if applicable)
    wsLock            sync.Mutex      // WebSocket write synchronization
    handlerMutex      sync.Mutex      // Input handler synchronization
    inputHandlerNames []string        // Handler names for management
    inputHandlers     []InputHandler  // Handler function chain
    inputDisabled     bool            // Input processing toggle
    clientSettings    ClientSettings  // Client configuration
    heartbeat         *heartbeatManager // WebSocket heartbeat manager
    out               *sendQueue      // outbound queue + writer (sendqueue.go)
    outOnce           sync.Once       // starts the writer on first use
    closeMu           sync.Mutex      // orders Close's read deadline vs pongs
    readClosed        bool            // Close has unblocked the reader
}
```

`ClosedByServer()` reports `readClosed`. The websocket read loop in
`main.go` logs a failed read as INFO ("connection closed by the server")
when it is true, since a refused login or a kick closes the connection and
the pending read then fails with an i/o timeout that is no fault; any other
failed read is still a WARN (owner 2026-11-07).

### Client Input Structure
```go
type ClientInput struct {
    ConnectionId  ConnectionId // Connection identifier
    DataIn        []byte       // Raw input data
    Buffer        []byte       // Current input buffer
    Clipboard     []byte       // Clipboard content for paste operations
    LastSubmitted []byte       // Previous command for reference
    EnterPressed  bool         // Enter key detection
    BSPressed     bool         // Backspace key detection
    TabPressed    bool         // Tab key detection
    History       InputHistory // Command history management
}
```

### Client Settings Structure
```go
type ClientSettings struct {
    Display           DisplaySettings // Screen dimensions and display options
    MSPEnabled        bool           // MUD Sound Protocol support
    SendTelnetGoAhead bool           // Telnet IAC GA after prompts
    AsciiMode         bool           // Convert UTF-8 decorative chars to ASCII equivalents
    ScreenReader      bool           // The client said its player uses a screen reader
    MTTSReported      bool           // A telnet client answered MTTS
    TermTypeReplies   int            // Count of terminal type replies so far
    TermTypeLast      string         // Latest terminal type reply; a repeat ends the MTTS cycle
    NAWSReported      bool           // A telnet client sent its window size by NAWS
    Deck              DeckReport     // The touch deck a web client reported (#779)
}

type DisplaySettings struct {
    ScreenWidth  uint32 // Terminal width (default: 80)
    ScreenHeight uint32 // Terminal height (default: 24)
}

// DeckReport is Client.Display's deck; DeckReport.Equal compares two.
type DeckReport struct {
    Reported  bool  // a deck was reported on this connection
    Rows      int   // grid rows
    Cols      int   // grid columns
    Reserved  []int // cells the client keeps (row-major, 0-based), sorted
    Touch     bool  // the touch controls are showing
    CellChars int   // characters on one cell line; 0 when not said
}
```

## Connection Management

### Connection Lifecycle
```go
// Add new connection to management system
func Add(conn net.Conn, wsConn *websocket.Conn) *ConnectionDetails {
    lock.Lock()
    defer lock.Unlock()
    
    connectCounter++
    
    connDetails := NewConnectionDetails(
        connectCounter,
        conn,
        wsConn,
        nil, // Default heartbeat config
    )
    
    netConnections[connDetails.ConnectionId()] = connDetails
    
    return connDetails
}

// Remove connection and cleanup resources
func Remove(id ConnectionId) error {
    lock.Lock()
    defer lock.Unlock()
    
    if cd, ok := netConnections[id]; ok {
        cd.Close()                    // Drain queued output, then close (never blocks)
        disconnectCounter++           // Track disconnection
        delete(netConnections, id)    // Remove from tracking
        return nil
    }
    
    return errors.New("connection not found")
}

// Forcibly disconnect with reason
func Kick(id ConnectionId, reason string) error {
    lock.Lock()
    defer lock.Unlock()
    
    if cd, ok := netConnections[id]; ok {
        cd.Close()
        disconnectCounter++
        mudlog.Info("connection kicked", 
            "connectionId", id, 
            "remoteAddr", cd.RemoteAddr().String(), 
            "reason", reason)
        return nil
    }
    
    return errors.New("connection not found")
}
```

### Connection Discovery
```go
// Get connection by ID
func Get(id ConnectionId) *ConnectionDetails {
    lock.Lock()
    defer lock.Unlock()
    return netConnections[id]
}

// Check if connection is WebSocket
func IsWebsocket(id ConnectionId) bool {
    lock.Lock()
    defer lock.Unlock()
    
    if cd, ok := netConnections[id]; ok {
        return cd.IsWebSocket()
    }
    return false
}

// Get all active connection IDs
func GetAllConnectionIds() []ConnectionId {
    lock.Lock()
    defer lock.Unlock()
    
    ids := make([]ConnectionId, len(netConnections))
    for id := range netConnections {
        ids = append(ids, id)
    }
    return ids
}

// Get connection statistics
func Stats() (connections uint64, disconnections uint64) {
    lock.RLock()
    defer lock.RUnlock()
    return connectCounter, disconnectCounter
}
```

## Input Handling System

### `Read` returns at most one input line

`ConnectionDetails.Read` is not a plain passthrough to the socket. When one read
carries several complete lines, everything after the first is queued and handed
back on later calls, so the caller's one-read-is-one-command loop stays correct.

This matters because `CleanserInputHandler` strips every non-printing rune from
the buffer, interior CR and LF included, and infers "enter was pressed" from the
last byte alone. Without the split, a client that batched commands into one TCP
segment had them merged into a single nonsense command: `east`, `west`, `east`
arrived as `eastwesteast`. Hand-typing cannot produce that, but speedwalks,
aliases, triggers and pasted blocks do, so it hit TinTin++, MUSHclient and the
zMUD family hardest.

Telnet IAC negotiations are isolated as their own segments before printable
lines are split. Bytes inside a negotiation are never treated as delimiters,
because binary payloads may contain a literal `0x0A` or `0x0D` (NAWS encodes
window dimensions as raw bytes). Printable input coalesced after a completed
negotiation, including an AI client's username after its GMCP handshake, is
therefore preserved as a separate line. See `input_lines.go`.

A subnegotiation whose `IAC SE` terminator does not arrive in the same socket
read sets `ConnectionDetails.midSubnegotiation` (guarded by `readQueueMu`), and
the next read resumes inside it. Without that carry the continuation chunk does
not begin with `IAC`, so it would be scanned as typed text and cut in half on an
embedded `0x0A`. GMCP JSON payloads are long enough to cross a read boundary,
so this is reachable in normal play, not just in theory.

### Input Handler Chain
```go
type InputHandler func(ci *ClientInput, handlerState map[string]any) (doNextHandler bool)

// Add input handler to chain
func (cd *ConnectionDetails) AddInputHandler(name string, newInputHandler InputHandler, after ...string) {
    cd.handlerMutex.Lock()
    defer cd.handlerMutex.Unlock()
    
    // Insert after specific handler if specified
    if len(after) > 0 {
        for i, handlerName := range cd.inputHandlerNames {
            if handlerName == after[0] {
                cd.inputHandlerNames = append(cd.inputHandlerNames[:i+1], 
                    append([]string{name}, cd.inputHandlerNames[i+1:]...)...)
                cd.inputHandlers = append(cd.inputHandlers[:i+1], 
                    append([]InputHandler{newInputHandler}, cd.inputHandlers[i+1:]...)...)
                return
            }
        }
    }
    
    // Append to end of chain
    cd.inputHandlerNames = append(cd.inputHandlerNames, name)
    cd.inputHandlers = append(cd.inputHandlers, newInputHandler)
}

// Remove input handler from chain
func (cd *ConnectionDetails) RemoveInputHandler(name string) {
    cd.handlerMutex.Lock()
    defer cd.handlerMutex.Unlock()
    
    for i := len(cd.inputHandlerNames) - 1; i >= 0; i-- {
        if cd.inputHandlerNames[i] == name {
            cd.inputHandlerNames = append(cd.inputHandlerNames[:i], cd.inputHandlerNames[i+1:]...)
            cd.inputHandlers = append(cd.inputHandlers[:i], cd.inputHandlers[i+1:]...)
        }
    }
}
```

### Input Processing
```go
// Process input through handler chain
func (cd *ConnectionDetails) HandleInput(ci *ClientInput, handlerState map[string]any) (doNextHandler bool, lastHandler string, err error) {
    cd.handlerMutex.Lock()
    defer cd.handlerMutex.Unlock()
    
    cd.lastInputTime = time.Now()
    
    if len(cd.inputHandlers) < 1 {
        return false, lastHandler, errors.New("no input handlers")
    }
    
    // Execute handler chain
    for i, inputHandler := range cd.inputHandlers {
        lastHandler = cd.inputHandlerNames[i]
        if runNextHandler := inputHandler(ci, handlerState); !runNextHandler {
            return false, lastHandler, nil
        }
    }
    
    return true, lastHandler, nil
}

// Reset input state after processing
func (ci *ClientInput) Reset() {
    ci.DataIn = ci.DataIn[:0]
    ci.Buffer = ci.Buffer[:0]
    ci.EnterPressed = false
}
```

## Command History System

### History Management
```go
type InputHistory struct {
    inhistory bool     // Currently navigating history
    position  int      // Current position in history
    history   [][]byte // Command history buffer (max 10)
}

// Add command to history
func (ih *InputHistory) Add(input []byte) {
    // Maintain maximum history size
    if len(ih.history) >= MaxHistory {
        ih.history = ih.history[1:]
    }
    
    // Add new command
    ih.history = append(ih.history, make([]byte, len(input)))
    ih.position = len(ih.history) - 1
    copy(ih.history[ih.position], input)
    ih.inhistory = false
}

// Navigate to previous command
func (ih *InputHistory) Previous() {
    if !ih.inhistory {
        ih.inhistory = true
        return
    }
    if ih.position <= 0 {
        return
    }
    ih.position--
}

// Navigate to next command
func (ih *InputHistory) Next() {
    if !ih.inhistory {
        ih.inhistory = true
        return
    }
    if ih.position >= len(ih.history)-1 {
        return
    }
    ih.position++
}

// Get current history command
func (ih *InputHistory) Get() []byte {
    if len(ih.history) < 1 {
        return nil
    }
    return ih.history[ih.position]
}
```

## Communication System

### Broadcasting and Messaging

```go
func Broadcast(colorizedText []byte, skipConnectionIds ...ConnectionId) []ConnectionId
func SendTo(b []byte, ids ...ConnectionId)
```

Both follow the same three-phase shape:

1. **Snapshot under `lock.RLock()`**: resolve ids to `*ConnectionDetails` into
   a local `[]writeTarget`. `Broadcast` additionally skips connections in
   `Login` state and any id in `skipConnectionIds`.
2. **Release the lock, then queue.** `cd.Write()` only queues; see below.
3. **Reap failures**: ids whose `Write` returned an error are passed to
   `Remove()` after the loop.

`Broadcast` returns every id it attempted, including ones whose write failed
(matching the pre-existing contract).

**Consequence of the snapshot:** a connection can be removed between snapshot
and queueing. `Write()` returns an error (never panics) for a socketless or
closing connection; the failure path logs via the nil-safe
`cd.remoteAddrString()` rather than `cd.RemoteAddr().String()`, which would
panic on a detached connection.

### Outbound send queue (`sendqueue.go`)

**No game code writes to a socket.** `ConnectionDetails.Write` (and so
`SendTo`, `Broadcast` and the copyover reconnect-token sends) converts the
bytes (CRLF, ANSI strip for AI, ASCII mode), appends them to the connection's
`sendQueue`, and returns at once. One writer goroutine per connection
(`sendQueue.run`, started lazily by `cd.sendQueue()`) performs every data
write, in queue order, through `cd.writeNow`, each bounded by `writeTimeout`
(5 s). Order per connection is the order of `Write` calls, telnet and
websocket alike; one websocket frame per `Write`.

Why (2026-10-24, production lag): `Write` used to write on the game loop.
Every room change then sent a web client a full `Zone.Map` (about 271 KB for
a well-explored character), so one client whose socket stopped draining froze
the **whole game** for up to 5 s, then got dropped anyway (`SendTo() ... i/o
timeout` in the log, nothing else for 5 s). Now only that client's writer
waits. Since #650 a web client gets the full map only on login, a zone change
or a floor change and otherwise only what changed; a telnet GMCP client still
gets the full map on every update.

Slow-consumer policy:

- **Cap:** `maxQueuedBytes` = 4 MiB (about 15 full zone maps; worst case
  about 120 MB at 30 stalled clients on the 961 MB droplet; owner decision
  2026-10-24, lowered from 8 MiB), counting queued
  plus in-flight bytes. A `Write` that would pass it closes the socket at
  once, drops the queue, logs `WARN SendQueueOverCap` (connectionId,
  remoteAddr, queuedBytes, messageBytes, capBytes) and returns
  `ErrSendQueueFull`; `SendTo`/`Broadcast` then `Remove()` it, the same path a
  failed write always took, so the player goes linkdead as before. A single
  message larger than the cap is still sent to an otherwise idle connection.
- **Write failure or timeout** in the writer: socket closed, queue dropped,
  `WARN SendTo()` with the error, then `Remove(id)` from the writer goroutine.

`Close()` (called by `Remove`/`Kick` under the registry lock) never waits on
the network:

- Output queued **before** Close is still delivered (a goodbye line, a login
  refusal), telnet and websocket alike, with one shared deadline
  `writeTimeout` after Close; the writer then closes the socket and exits.
- **Websocket:** `web.go`'s `/ws` handler has its own `defer conn.Close()`,
  which runs as soon as `HandleWebSocketConnection` (main.go) returns, and
  that is right after Close unblocks the reader. So that function's deferred
  exit path calls `cd.WaitWriter(WriterDrainTimeout)` after its `Remove`:
  the HTTP handler goroutine waits (never the game loop) until the writer has
  drained and closed the socket, and only then does the backstop close run.
  Without the wait a goodbye behind a large frame was cut off silently.
  `WaitWriter(timeout)` returns whether the writer exited; called before
  Close it just waits out the timeout. `WriterDrainTimeout` is
  `writeTimeout + 1 s`.
- The reader is unblocked at once by moving the read deadline to now
  (`unblockReader`; for websocket on `NetConn()`, which is safe from any
  goroutine). The pong handler goes through `extendReadDeadline`, which is a
  no-op after Close, so a late pong cannot re-block a closed reader.
- The heartbeat is told to stop (`signalStop`, non-blocking); the writer
  goroutine waits for the ping loop (`wait`) as it exits. `Close` used to wait
  for it under the registry lock, and a ping can sit in a write for
  `WriteWait` (10 s).

Shutdown: `Cleanup()` removes every connection, then waits up to
`WriterDrainTimeout` (`writeTimeout + 1 s`) in total for every writer to finish, so queued output is
delivered and no writer goroutine outlives it.

Copyover (`fd_unix.go`): execve discards this process's goroutines, so
`CopyoverSave` queues the websocket `RELOGTKN` lines and then flushes every
connection (`flushAllForCopyover`, `writeTimeout` in total) before handing
over the telnet fds. A client too slow to drain in time loses its tail and
`WARN CopyoverFlush ... error="output still queued at handoff"` is logged for
it; a connection already idle is skipped without a WARN even when the budget
ran out on an earlier one. The flush runs under the registry lock; that cannot
deadlock because a failing writer marks its queue idle before it calls
`Remove`. `flushAllForCopyover(conns, budget)` lives in `copyover.go` (not the
Unix-only file) so its logic is tested on every platform.

**Output freeze (`outputFrozen`, sendqueue.go).** Reader goroutines keep
running during `CopyoverSave` and can queue a prompt redraw after the flush;
the writer could then be mid-write at execve and leave half an ANSI, IAC or
GMCP sequence on a telnet socket the new process inherits. So `CopyoverSave`
calls `freezeOutput()` after the `RELOGTKN` lines are queued and immediately
before `flushAllForCopyover`. From then on `enqueue` drops everything, and
`Write` returns `(0, nil)` (not an error, so `SendTo`/`Broadcast` do not
`Remove` a connection that is about to be handed over). What was queued
before the freeze, the reconnect tokens included, is still written by the
flush. A successful copyover replaces the process, so the freeze lasts its
lifetime; if `copyover.Execute` fails, `triggerCopyover` (root `copyover.go`)
calls `ThawOutputAfterFailedCopyover()` so the still-running server gets its
output back. Windows `CopyoverSave` never freezes (copyover is refused there).

`sendQueue.flush(timeout)` is the general "wait until everything queued so far
is written" primitive.

### Prompt record (`prompt.go`, #922)

A prompt that wraps fills several screen rows, and the text that replaces it
must clear all of them. Only the connection knows what it last wrote, so it
keeps a record of the prompt on screen (the lines before its last, its last
line's visible columns, and the reported width when drawn), set and read under
`promptMu`, the lock every write takes:

- `SendPrompt(id, b, cols)` clears the recorded prompt, writes `b` and records
  it: only when the client reported a width, the bytes were written (a frozen
  queue during copyover writes nothing), and the connection is not in ASCII
  mode (its substitutions change the width after it was measured). `b` may be
  several lines (the game wraps prompts with `messaging.WrapPrompt`); the
  connection counts its line breaks, and `cols` is its last line's columns.
- `SendReplacingPrompt(id, b)` clears the recorded prompt and writes `b`; the
  prompt is gone afterwards.
- `SendEcho(id, b)` writes a typed echo. Written printable text extends the
  record; anything else (Enter, a backspace, a control byte, a dropped write)
  ends it.
- `Write` (every other send, `SendTo` included) ends the record unless the
  bytes are out of band (`outOfBand`: telnet IAC on any connection; on a
  websocket only, `!!GMCP(` and other `!!` payloads and an eight-capital web
  client command such as `TEXTMASK:`, which a telnet client shows as text).
- Widths are measured with `MinCols(text)`: escape sequences take nothing and
  every other visible character one column, even one a terminal draws two
  wide (emoji and ambiguous-width bars differ between terminals). Too few
  rows leave a stray row; too many would erase game text.

The clear (`eraseFor`) is column 1 and erase line, then up and erase line per
extra row. A prompt of several lines clears one row for each line above its
last (a lower bound: such a line fills at least one row), then its last line's
rows. Those lines are the game's own line breaks, so they are cleared even
when no width was ever reported (telnet without NAWS) and in ASCII mode. The
last line's rows fall back to one on any doubt: an unknown width, ASCII mode,
or a width that changed since (the smaller of the row counts at the two
widths, so a reflowed or unreflowed prompt is never over-cleared). With no
record the clear is one row. A stray row left behind is harmless; climbing
too far erases game text.
`ReportedScreenWidth(id) (int, bool)` is the single rule for whether a client
reported its width (websocket, NAWS, or a cursor-position report other than
the default 80); `internal/users` uses it for the pager and the wrap width.
The web client cuts the server's next climbing clear back to one row after
any write of its own (it wraps `term.write` and `term.writeln`; server text
goes through `term.writeFromServer`) and after a change of width, which may
reflow a wrapped prompt before its report reaches the server
(`webclient-pure.html`). Known gap: a telnet client that widens and reflows
before its NAWS report arrives could lose one line of text in that moment;
the server cannot see the resize until the report comes.

### Protocol-Specific I/O
```go
// Queue p; never waits on the socket. Errors: ErrNoConnection (socketless),
// ErrConnectionClosing (after Close), ErrSendQueueFull (over cap; closed).
func (cd *ConnectionDetails) Write(p []byte) (n int, err error)

// Caller-side conversion: CRLF, ANSI strip, ASCII mode, and the refusal to
// send a telnet IAC frame to a websocket.
func (cd *ConnectionDetails) prepareOutput(p []byte) ([]byte, bool)

// The only socket write for data. Writer goroutine only. Websocket writes
// hold wsLock so they serialise with heartbeat pings.
func (cd *ConnectionDetails) writeNow(p []byte, deadline time.Time) error

// Read data with protocol handling
func (cd *ConnectionDetails) Read(p []byte) (n int, err error) {
    if cd.wsConn != nil {
        _, message, err := cd.wsConn.ReadMessage()
        if err != nil {
            return 0, err
        }
        copy(p, message)
        return len(message), nil
    }
    
    return cd.conn.Read(p)
}
```

## Heartbeat System

### WebSocket Heartbeat Management
```go
type HeartbeatConfig struct {
    PongWait   time.Duration // Maximum time to wait for pong
    PingPeriod time.Duration // Ping interval (90% of PongWait)
    WriteWait  time.Duration // Write timeout for control messages
}

var DefaultHeartbeatConfig = HeartbeatConfig{
    PongWait:   60 * time.Second,
    PingPeriod: (60 * time.Second * 9) / 10, // 54 seconds
    WriteWait:  10 * time.Second,
}

// Start heartbeat monitoring for WebSocket
func (cd *ConnectionDetails) StartHeartbeat(config HeartbeatConfig) error {
    if cd.wsConn == nil {
        return ErrNotWebsocket
    }
    
    hm := newHeartbeatManager(cd, config)
    
    // Set up pong handler
    cd.wsConn.SetReadDeadline(time.Now().Add(hm.config.PongWait))
    cd.wsConn.SetPongHandler(func(string) error {
        mudlog.Debug("Heartbeat::Pong", "connectionId", hm.cd.connectionId)
        cd.wsConn.SetReadDeadline(time.Now().Add(hm.config.PongWait))
        return nil
    })
    
    // Start ping loop
    hm.wg.Add(1)
    go hm.runPingLoop()
    
    return nil
}

// Ping loop for connection monitoring
func (hm *heartbeatManager) runPingLoop() {
    defer hm.wg.Done()
    ticker := time.NewTicker(hm.config.PingPeriod)
    defer ticker.Stop()
    
    for {
        select {
        case <-hm.stopChan:
            return
        case <-ticker.C:
            if err := hm.writePing(); err != nil {
                mudlog.Warn("Heartbeat::Error", "connectionId", hm.cd.connectionId, "error", err)
                return
            }
        }
    }
}
```

## Client Settings Management

### Settings Configuration
```go
// Get client settings for connection
func GetClientSettings(id ConnectionId) ClientSettings {
    lock.Lock()
    defer lock.Unlock()
    
    if cd, ok := netConnections[id]; ok {
        return cd.clientSettings
    }
    
    return ClientSettings{} // Return defaults
}

// Change client settings: the change runs under the connections lock, so
// two goroutines changing different fields never lose each other's write.
// change must not call back into this package (the lock is held).
func UpdateClientSettings(id ConnectionId, change func(*ClientSettings)) {
    lock.Lock()
    defer lock.Unlock()

    if cd, ok := netConnections[id]; ok {
        change(&cd.clientSettings)
    }
}

// Replace the whole settings: TEST SETUP ONLY.
func OverwriteClientSettings(id ConnectionId, cs ClientSettings)

// Display settings with defaults
func (c DisplaySettings) GetScreenWidth() int {
    if c.ScreenWidth == 0 {
        return DefaultScreenWidth // 80
    }
    return int(c.ScreenWidth)
}

func (c DisplaySettings) GetScreenHeight() int {
    if c.ScreenHeight == 0 {
        return DefaultScreenHeight // 24
    }
    return int(c.ScreenHeight)
}
```

`Display.ScreenWidth` comes from NAWS on telnet and, on the web, from the GMCP
`Client.Display` report (`modules/gmcp/gmcp.ClientDisplay.go`), clamped to 30
to 80 before it is stored. `RegisterTestWebsocketConnection` is the websocket
twin of `RegisterTestConnection`; its socket was never dialled, so a test must
not write to it or close it.

## Connection State Management

### State Transitions
```go
type ConnectState uint32

const (
    Login    ConnectState = iota // Initial connection state
    LoggedIn                     // Authenticated and active
    Zombie                       // Disconnected but not cleaned up
)

// Thread-safe state management
func (cd *ConnectionDetails) State() ConnectState {
    return ConnectState(atomic.LoadUint32((*uint32)(&cd.state)))
}

func (cd *ConnectionDetails) SetState(state ConnectState) {
    atomic.StoreUint32((*uint32)(&cd.state), uint32(state))
}

// Input control
func (cd *ConnectionDetails) InputDisabled(setTo ...bool) bool {
    if len(setTo) > 0 {
        cd.inputDisabled = setTo[0]
    }
    return cd.inputDisabled
}
```

### Connection Properties — addresses

```go
func (cd *ConnectionDetails) RemoteAddr() net.Addr  // the socket peer
func (cd *ConnectionDetails) SetClientIP(ip string) // websocket upgrade path only
func (cd *ConnectionDetails) ClientIP() string      // who this connection really is
func (cd *ConnectionDetails) IsLocal() bool         // ClientIP() is loopback
```

**Gotcha — use `ClientIP()`, not `RemoteAddr()`, for any policy decision**
(bans, abuse logging, rate limits). `RemoteAddr()` is the TCP peer. For a
websocket that is the peer of the *HTTP upgrade*, which behind a reverse proxy
is the proxy. Production fronts the web client with Caddy, so every
`/webclient` connection reported `127.0.0.1`, `IsLocal()` returned true, and
the IP-ban check in `FinalizeLoginOrCreate` was skipped for every web-client
player — a banned player only had to stop using telnet. Worse, the address
staff saw logged was loopback, which is exempt for everyone, so banning it
looked like it worked and did nothing.

`ClientIP()` returns, in order: the value passed to `SetClientIP` if set;
`127.0.0.1` for a unix socket; otherwise the host part of `RemoteAddr()`.
`RemoteAddr()` is deliberately left reporting the true socket peer — that is
what you want in logs when diagnosing the proxy itself.

`SetClientIP` is called only from `HandleWebSocketConnection` in `main.go`,
with the value from `web.ResolveClientIP`. **Telnet never sets it**, so telnet
behaviour is unchanged: no proxy sits in front of it and `X-Forwarded-For` has
no meaning there.

See `internal/web/clientip.go` for the resolution rules — in short,
`X-Forwarded-For` is believed only when the socket peer is listed in
`Network.TrustedProxies` (loopback by default), and only its rightmost
non-proxy hop is used.

### AI port command budget

```go
func (cd *ConnectionDetails) AIRateLimited() bool // spend one command; true = drop it
func AIRateLimitLine(maxPerRound int) string       // the line a dropped command sends
```

A connection accepted on the AI port (`ConnType() == ConnAI`) may queue at
most `Network.AICommandsPerRound` commands per round. `AIRateLimited` is the
one check: it counts the command against the round (the count resets when
`util.GetRoundCount()` moves on), and when the budget is spent it sends
`AIRateLimitLine` and returns true so the caller drops the command. Any other
connection type returns false and spends nothing. Every path that queues a
command for a connection calls it: both typed-line loops in `main.go`
(`handleTelnetConnection` and `resumeRestoredConnection`) and GMCP
`Char.Action.Try` and `Char.Button.Press` (`modules/gmcp`, `gmcp.CharOp.go`),
and macro expansion in
`world.go` `processInput`, where the line naming the macro pays for its first
command and every later command spends one more (expansion stops at the first
refusal). Those run on different goroutines (connection reader and
MainWorker), so the count, and the round it is read against, are guarded by
`aiCommandMu`. A new path that turns client input into a queued command must
call `AIRateLimited` too, not keep a count of its own.

Copyover keeps the connection's type and ANSI stripping (`connectionRecord`
`ConnType` / `StripAnsi`), so an AI-port connection is still one after a hot
restart. A record without them (an older binary) or with a type value this
binary does not know restores as `ConnHuman` (`restoredConnType`).

## Shutdown and Cleanup

### Graceful Shutdown
```go
// Set shutdown signal channel
func SetShutdownChan(osSignalChan chan os.Signal) {
    lock.Lock()
    defer lock.Unlock()
    
    if shutdownChannel != nil {
        panic("Can't set shutdown channel a second time!")
    }
    shutdownChannel = osSignalChan
}

// Signal shutdown to all systems
func SignalShutdown(s os.Signal) {
    if shutdownChannel != nil {
        shutdownChannel <- s
    }
}

// Remove every connection, then wait (writeTimeout + 1 s in total) for each
// writer to deliver its queued output and exit. See "Outbound send queue".
func Cleanup()
```

## Usage Examples

### Basic Connection Management
```go
// Accept new connection
conn, err := listener.Accept()
if err != nil {
    return err
}

// Add to connection management
connDetails := connections.Add(conn, nil) // nil for telnet
fmt.Printf("New connection: %d\n", connDetails.ConnectionId())

// Set up input handlers
connDetails.AddInputHandler("auth", authHandler)
connDetails.AddInputHandler("game", gameHandler, "auth")

// Set connection state
connDetails.SetState(connections.LoggedIn)
```

### WebSocket Connection Setup
```go
// Upgrade HTTP to WebSocket
wsConn, err := upgrader.Upgrade(w, r, nil)
if err != nil {
    return err
}

// Add WebSocket connection
connDetails := connections.Add(nil, wsConn)

// Heartbeat is automatically started for WebSocket connections
// Custom heartbeat config can be provided during NewConnectionDetails
```

### Input Handler Implementation
```go
// Example input handler
func gameInputHandler(ci *connections.ClientInput, handlerState map[string]any) bool {
    if ci.EnterPressed {
        command := string(ci.Buffer)
        
        // Add to history
        ci.History.Add(ci.Buffer)
        
        // Process game command
        processGameCommand(ci.ConnectionId, command)
        
        // Reset input
        ci.Reset()
        
        return false // Stop handler chain
    }
    
    return true // Continue to next handler
}

// Add handler to connection
connDetails.AddInputHandler("game", gameInputHandler)
```

### Broadcasting Messages
```go
// Broadcast to all logged-in users
message := []byte("Server announcement: Maintenance in 5 minutes!")
sentTo := connections.Broadcast(message)
fmt.Printf("Message sent to %d connections\n", len(sentTo))

// Send to specific users (excluding sender)
userMessage := []byte("You have a new message!")
connections.SendTo(userMessage, userId1, userId2)

// Broadcast excluding specific user
announcement := []byte("Player John has joined the game!")
connections.Broadcast(announcement, johnConnectionId)
```

## Dependencies

- `net` - Network connection handling and address management
- `sync` - Thread synchronization and atomic operations
- `github.com/gorilla/websocket` - WebSocket protocol implementation
- `internal/configs` - `Network.AICommandsPerRound` for the AI port command budget
- `internal/mudlog` - Logging system for connection events and debugging
- `internal/term` - Terminal control codes and telnet protocol handling

This comprehensive connections system provides robust network connection management with support for multiple protocols, advanced input processing, heartbeat monitoring, and thread-safe operations for reliable MUD server networking.
## Files

| File | Purpose |
|------|---------|
| `connections.go` | The connection registry and lifecycle |
| `connectiondetails.go` | Per-connection state; `Write` (queue), `writeNow` (socket), `Close` |
| `sendqueue.go` | Per-connection outbound queue, its writer goroutine, the 4 MiB cap |
| `input_lines.go` | Isolates telnet negotiations and splits one socket read into individual input lines |
| `clientsettings.go` | Negotiated client capabilities |
| `heartbeat.go` | Keepalive / zombie detection |
| `copyover.go` | Handing sockets across a hot restart |
| `fd_unix.go` / `fd_windows.go` | Platform file-descriptor handling |

The `fd_*` split is what makes copyover possible: a hot restart passes live
file descriptors to the new process so telnet sessions survive it.
