# GoMud Web Server and Admin Interface Context

## Overview

The GoMud web system provides a comprehensive HTTP/HTTPS server with both public web client functionality and secure administrative interfaces. It supports WebSocket connections for real-time game clients, template-based HTML rendering, plugin integration, and extensive admin tools for managing game content including rooms, items, mobs, races, and mutators.

## Architecture

The web system is built around Go's standard `net/http` package with several key components:

### Core Components

**HTTP Server Management:**
- Dual HTTP/HTTPS server support with configurable ports
- TLS certificate validation and configuration
- Automatic HTTPS redirect capability
- WebSocket upgrade handling for real-time clients
- Graceful shutdown with timeout management

**Template System:**
- Go `text/template` based HTML rendering
- Automatic inclusion of `_*.html` template files
- Plugin template override capability
- Custom template functions for formatting and logic
- Dynamic navigation menu generation

**Authentication and Security:**
- HTTP Basic Authentication for admin areas
- Role-based access control (admin/user roles)
- Authentication caching (30-minute sessions)
- Game state mutex locking for concurrent access protection
- Directory traversal protection

**Plugin Integration:**
- `WebPlugin` interface for module web extensions
- Dynamic navigation link management
- Custom request handling and template data injection
- Static file serving for plugin assets

## Key Features

### 1. **Public Web Interface**
- Static file serving from configurable public HTML directory
- Template processing with game data injection
- WebSocket endpoint for real-time game clients
- Automatic `.html` extension handling
- Custom 404 error page support
- Short links (`shortlinks.go`): `shortLinks` maps a short path on the site
  (`/novel`, `/patch-notes`) to a long address the game prints, answered with
  a permanent redirect by `shortLinkHandler`. The MOTD uses them so its links
  fit a narrow screen (#844); `shortlinks_test.go` holds the MOTD to them

### 2. **Administrative Interface**
- Comprehensive admin panels for game content management
- Real-time game data editing and visualization
- Secure authentication with role verification
- Mutex-protected operations to prevent data corruption
- HTMX-powered dynamic interfaces

### 3. **WebSocket Support**
- Real-time bidirectional communication for game clients
- Automatic connection upgrade from HTTP
- Integration with game connection handling system
- Cross-origin request support for development

### 4. **Template Engine**
- Dynamic content generation with game state data
- Custom template functions for formatting and calculations
- Automatic template file discovery and inclusion
- Plugin template override and extension capability

### 5. **Security Features**
- HTTP Basic Authentication with user database integration
- Role-based access control for admin functions
- Authentication result caching to reduce database load
- Request logging and monitoring
- Game state protection through mutex locking

## Admin Interface Components

### Room Administration (`/admin/rooms/`)
- Zone-based room browsing and filtering
- Room property editing (title, description, exits)
- Container and mutator management
- Map visualization and navigation
- Bulk operations and zone management
- Note: Zone-level mob autoscaling was removed in Phase 21; mob difficulty is now per-mob via `statpool`

### Item Administration (`/admin/items/`)
- Item type and subtype filtering
- Item property editing (stats, descriptions, values)
- Condition and effect management
- Item usage and restriction configuration
- Bulk import/export capabilities

### Mob Administration (`/admin/mobs/`)
- NPC template editing and management
- AI behavior configuration
- Stat and skill assignment
- Loot table management
- Spawn location configuration

### Race Administration (`/admin/races/`)
- Player race configuration
- Racial stat bonuses and penalties
- Special ability assignment
- Appearance and description management

### Mutator Administration (`/admin/mutators/`)
- Room and zone modifier management
- Effect configuration and testing
- Conditional application rules
- Performance impact monitoring

## Template System

### Available Template Variables
```html
<!-- Standard template variables -->
{{.REQUEST}}  <!-- HTTP request object -->
{{.PATH}}     <!-- Current request path -->
{{.CONFIG}}   <!-- Game configuration -->
{{.STATS}}    <!-- Server statistics -->
{{.NAV}}      <!-- Navigation menu items -->
{{.ASSET_VERSION}}  <!-- staticAssetVersion() / ClientAssetVersion()
     (asset_version.go): a hash of every file under static/css and static/js
     plus webclient.html and webclient-pure.html, worked out once per boot. Put
     it on every stylesheet and script link as ?v={{ .ASSET_VERSION }} and as
     window.CLIENT_ASSET_VERSION in webclient-pure.html (#1001); webclient HTML
     responses also set Cache-Control: no-cache. asset_version_test.go fails on
     an untagged asset link or missing no-cache header. Images are not hashed,
     so they carry no tag: a changed image gets a new file name. PR #768's
     start-time tag was folded into this on 2026-11-03. -->
{{.COMPANION_RELAY_ORIGIN_JSON}}  <!-- relayOriginJSON(): the companion key relay origin
     as a JSON string literal ("" when none). Templates are text/template and escape
     nothing, so it is JSON-encoded in Go and used UNQUOTED inside a script. -->
{{.ITEM_ICON_BASE_JSON}}  <!-- itemIconBaseJSON(): FilePaths.WebCDNLocation plus
     /static/images/items as a JSON string literal, the same way. Both go through
     jsStringLiteral. No inline script may print a .CONFIG value raw
     (TestGamePageInlineScriptsPrintNoRawConfig). -->
<!-- A value that came from the request or from a player prints as
     {{ html .X }}, for that same reason (.PATH in _header.html, .topic and
     .error in help-details.html, the name, title and role on online.html, the
     name and title on the leaderboards module page). page_values_test.go
     renders the real templates. -->

<!-- Plugin-provided variables -->
{{.PLUGIN_DATA}}  <!-- Custom data from plugins -->
```

### Custom Template Functions
```html
<!-- String manipulation -->
{{pad 20 "text"}}           <!-- Center pad to width -->
{{lpad 20 "text"}}          <!-- Left pad to width -->
{{rpad 20 "text"}}          <!-- Right pad to width -->
{{join .Items ", "}}        <!-- Join array with separator -->
{{uc "text"}}               <!-- Title case -->
{{lc "TEXT"}}               <!-- Lower case -->
{{escapehtml .UserInput}}   <!-- HTML escape -->

<!-- Numeric operations -->
{{add .Count 1}}            <!-- Addition -->
{{sub .Total .Used}}        <!-- Subtraction -->
{{mul .Base .Multiplier}}   <!-- Multiplication -->
{{intRange 1 10}}           <!-- Generate number range -->

<!-- Comparisons -->
{{if lte .Level 5}}         <!-- Less than or equal -->
{{if gte .Health 100}}      <!-- Greater than or equal -->
{{if lt .Mana 50}}          <!-- Less than -->

<!-- Configuration access -->
{{getconfig}}               <!-- Access game configuration -->
```

### Template File Structure
```
_datafiles/html/public/
├── _header.html           # Included in all pages
├── _footer.html           # Included in all pages
├── index.html             # Homepage
├── webclient.html         # Game client interface
├── online.html            # Player list
├── viewconfig.html        # Configuration viewer
└── static/
    ├── css/
    ├── js/
    └── images/

_datafiles/html/admin/
├── _header.html           # Admin header
├── _footer.html           # Admin footer
├── index.html             # Admin dashboard
├── rooms/
│   ├── index.html         # Room listing
│   └── roomdata.html      # Room editor
├── items/
├── mobs/
├── races/
└── mutators/
```

## Plugin Integration

### WebPlugin Interface
```go
type WebPlugin interface {
    // Return navigation links for menu integration
    NavLinks() map[string]string
    
    // Handle custom web requests
    WebRequest(r *http.Request) (html string, templateData map[string]any, ok bool)
}
```

### Plugin Registration
```go
// In main.go
web.SetWebPlugin(plugins.GetPluginRegistry())

// Plugin implementation
func (p *MyPlugin) NavLinks() map[string]string {
    return map[string]string{
        "My Feature": "/myplugin/dashboard",
        "Settings":   "/myplugin/config",
    }
}

func (p *MyPlugin) WebRequest(r *http.Request) (string, map[string]any, bool) {
    if strings.HasPrefix(r.URL.Path, "/myplugin/") {
        html := "<h1>Custom Plugin Page</h1>"
        data := map[string]any{
            "PluginData": "Custom content",
        }
        return html, data, true
    }
    return "", nil, false
}
```

## Security Implementation

### Authentication Flow
0. **Before any credential work**, `doBasicAuth` sets
   `Content-Security-Policy: frame-ancestors 'none'` (`adminFramePolicy`) on
   every response, refusals and challenges included, so no page can frame an
   admin page; and `adminCrossOrigin` (`http.NewCrossOriginProtection`)
   answers `403` to a state-changing request (any method but GET, HEAD,
   OPTIONS) that a browser sent from another site. A browser re-sends cached
   Basic credentials by itself, so a valid credential alone does not show the
   request came from the admin's own page. The dashboards' POSTs are
   same-origin `fetch` calls and pass; a client that sends neither
   `Sec-Fetch-Site` nor `Origin` (curl) passes too. Every route behind
   `doBasicAuth` gets both, so a new admin route needs nothing extra. Admin
   GET handlers must therefore change nothing. Tests:
   `TestAdminRefusesCrossSiteStateChanges`, `TestAdminResponsesForbidFraming`
1. **Request Interception**: Admin routes protected by `doBasicAuth` middleware
2. **Cache Check**: Grants cached for `authCacheTTL` (30 min), keyed on a
   SHA-256 of the `Authorization` header — never the header itself, which is
   base64(user:password)
3. **Revalidation**: at most once per `authRevalidateEvery` (30 s) a cache hit
   re-reads the user record and voids the grant if the stored password hash or
   the role changed, or the account is gone
4. **Throttle**: past the cache, a locked-out source gets `429` +
   `Retry-After`, *before* any bcrypt work. A presented credential is counted
   by `adminThrottle.Attempt` in one step with that check, so parallel
   requests cannot all slip past it: after `auththrottle.MaxFailures` (5)
   failed attempts inside `auththrottle.FailureWindow` (5 min) the next is
   refused and locks the source for `auththrottle.LockoutDur` (1 min). An
   admin login clears the count. `adminThrottle` is an `auththrottle.Tracker`;
   the game login keeps its own
5. **Credential Validation**: Username/password verified against user database
   (`LoadUser` with skipValidation). An unknown username, and an account
   whose stored password is plain text or empty (`HasPlaintextPassword`), are
   refused after `users.SpendPasswordCheck`, so both cost the same bcrypt work
   as a wrong password; /admin cannot force a password change, so such an
   account changes it in game first. A legacy SHA-256 hash that matches is
   saved upgraded with `users.SavePasswordUpgrade`, so the cached grant's hash
   matches the file at revalidation
6. **Role Verification**: User must have admin or higher role
7. **Access Granted**: Request proceeds to handler with mutex protection

**Gotcha — `authCache` is guarded by `authMu` (and the failure counts by the
tracker's own lock), not by the world lock.** Most `/admin/*` routes are wrapped in `RunWithMUDLocked`,
which once serialized these maps *by accident*. `GET /build` and `GET /build-help`
deliberately are not (the build page must not hold the world lock), so an
unauthenticated flood of `/build` used to race an admin authenticating anywhere
in the admin UI and kill the process with `concurrent map read and map write`.
Do not "fix" that by wrapping `/build` in `RunWithMUDLocked`.

**Gotcha — the builder pages live in the PUBLIC html folder.** `serveTemplate`
is the catch-all `/` handler and serves any public `.html` file, resolving
`/build.html`, `/build/` and `/build` alike to `build.html`. So the password on
`GET /build` alone protected nothing: every other spelling reached the page.
`adminOnlyPages` (`build.go`) lists files `serveTemplate` refuses (as a 404)
unless the request came through `serveBuildPage`, which marks it admin-served
and is only reachable behind `doBasicAuth`. A new admin page placed in the
public folder must be added to `adminOnlyPages`, or better, live under
`AdminHtml` like the `/admin/*` pages.

**Gotcha — the failure tracker is keyed by attacker-controlled connection
data.** It is swept every write and hard-capped at `authTrackerMaxEntries`,
evicting the least-recently-failed entry at capacity. Any future per-source map
here needs the same treatment.

### Real client IP behind a proxy (`clientip.go`)

```go
func ResolveClientIP(r *http.Request) string  // bare IP, no port
```

Production fronts the web client with Caddy, so `r.RemoteAddr` and a
websocket's `RemoteAddr()` are the proxy (`127.0.0.1`) for every player. Use
`ResolveClientIP` for anything that decides *who someone is*: it is what the
`/ws` upgrade records on `ConnectionDetails.SetClientIP` (making IP bans work
for web-client players) and what `doBasicAuth` throttles on (so one attacker
does not lock out every admin sharing the proxy's address).

**Security contract — do not loosen either half:**

1. `X-Forwarded-For` is read **only** when the socket peer is in
   `Network.TrustedProxies`. That list defaults to loopback and nothing else.
   A remote attacker cannot forge their socket peer, so they cannot get their
   header read at all. Believing the header unconditionally would be *worse*
   than the original bug — anyone could send `X-Forwarded-For: 127.0.0.1` and
   become loopback, which is exempt from ban checks for everyone.
2. Within the header, the **rightmost** hop that is not itself a trusted proxy
   wins. Proxies append, so a client's pre-seeded value ends up to the left and
   is never reached. Taking the leftmost entry — the common mistake — hands the
   attacker full control of the result.

Widening `TrustedProxies` to a private range trusts every host in that range to
claim any identity. List only the addresses your own proxy connects from.
Assumes the proxy appends rather than overwrites (Caddy's `reverse_proxy`
default).

### Websocket admission control (`wsguard.go`)

```go
func wsCapacityExceeded() (exceeded bool, active int, max int)
func wsOriginAllowed(r *http.Request) bool   // wired as upgrader.CheckOrigin
```

`/ws` applies three gates, in this order:

1. **Connection cap.** Reuses `Network.MaxTelnetConnections` rather than adding
   a websocket knob, because that is what the limit already means: the telnet
   listener compares it against `connections.ActiveConnectionCount()`, which
   counts *every* registered connection, websockets included. `/ws` previously
   had no cap at all, so it both bypassed the limit and could starve telnet out
   of the shared pool. Over-cap upgrades get `503` + `Retry-After` before the
   upgrade, so the client sees a real status instead of an instantly-closed
   socket. `max <= 0` means unlimited, matching the localhost admin port.
2. **Origin check.** `CheckOrigin` used to `return true` unconditionally, so
   any third-party page could open sockets from a visitor's browser. Now: no
   `Origin` header → allow (non-browser clients omit it; browsers always send
   it on a handshake, so absence is not a cross-origin signal); Origin hostname
   == `r.Host` hostname → allow (same-origin, works behind Caddy since Host is
   preserved); hostname in `FilePaths.WebDomain` / `Server.MSSP.Hostname` /
   loopback / `Network.AllowedWebSocketOrigins` → allow; otherwise reject.
   Comparison is hostname-only — a port match adds nothing, since an attacker
   holding a port on an allowed hostname already controls that origin.
3. **`SetReadLimit(wsMaxMessageBytes)`** after the upgrade (from the earlier
   unbounded-frame fix). Leave it.

`Network.AllowedWebSocketOrigins` defaults to empty, which is the restrictive
setting. Each entry is a domain trusted to drive connections on a visitor's
behalf — only add one when the client is genuinely served from another domain.

### Game State Protection
```go
// Runs next under the world lock into a buffer; the response is written
// after the lock is released. doBasicAuth always wraps it, never the reverse.
func RunWithMUDLocked(next http.HandlerFunc) http.HandlerFunc
```

`GET /admin/api/progression/` is registered without it: `progressionAPI`
reads and parses the offline user saves first with no lock (they are private
copies), then takes `util.LockMud` itself only to merge with the live
registry (`collectPlayers`) and aggregate. Its `?days=` window goes through
`progressionWindowDays`: `progressionDefaultDays` (14) when absent or not a
positive number, never more than `progressionMaxDays` (90).

### The companion key relay (own origin) and the game page CSP

- `serveTemplate` asks `companionai.ServeRelayPage` before anything else.
  With `modules/aicompanion` on and player keys offered, the module claims
  every request whose Host is the `RelayOrigin` host and serves only
  `/companion-relay.html` and `/companion-relay.js` there (everything else
  on that host is a 404). With the module off the seam claims nothing and
  those paths 404 on every host.
- `webclient-pure.html` (and only it) gets
  `Content-Security-Policy: frame-src <RelayOrigin>; object-src 'none';
  base-uri 'self'` while `companionai.RelayOrigin()` is non-empty. There is
  no `script-src`: the game page runs inline and CDN scripts. `/webclient`
  serves `webclient.html`, an outer page that frames `webclient-pure.html`
  from our own origin, so it must NOT get a `frame-src` naming only the
  relay.
- The template value `COMPANION_RELAY_ORIGIN_JSON` (`relayOriginJSON`) is
  the relay origin as a JSON string literal, used unquoted in a script.
- The relay page's own `frame-ancestors` is `https://` plus
  `FilePaths.WebDomain` exactly: a player on any other host name for the
  game (www. against the bare domain) cannot load it.
- `wsMaxMessageBytes` (64 KiB) caps one inbound websocket frame; a relay
  reply must fit under it, which the web client glue enforces.

## Configuration and Setup

### Network Configuration
```yaml
network:
  http_port: 80              # HTTP server port (0 to disable)
  https_port: 443            # HTTPS server port (0 to disable)
  https_redirect: true       # Redirect HTTP to HTTPS

file_paths:
  public_html: "_datafiles/html/public"
  admin_html: "_datafiles/html/admin"
  https_cert_file: "cert.pem"
  https_key_file: "key.pem"
```

### Server Startup Process
1. **Configuration Validation**: Check ports and certificate files
2. **Route Registration**: Set up all HTTP handlers and middleware
3. **HTTPS Server**: Start with TLS configuration if certificates available
4. **HTTP Server**: Start with optional HTTPS redirect
5. **WebSocket Handler**: Register upgrade endpoint for game clients

## API Endpoints

### Public Endpoints
- `GET /` - Homepage and static content
- `GET /ws` - WebSocket upgrade for game clients. Inbound frames are capped at
  `wsMaxMessageBytes` (64 KiB) via `conn.SetReadLimit` right after the upgrade —
  gorilla's default is unlimited and `ReadMessage` buffers a whole frame, so
  without the cap an unauthenticated client can force an arbitrary allocation.
  The handler passed in (`main.HandleWebSocketConnection`) owns removing the
  connection from the `connections` registry on every exit path. The web
  client opens `/ws?cols=<n>`: `Listen` passes the raw `cols` value to the
  handler as its third argument (empty when absent), and the handler
  validates and stores it with `users.StoreAddressCols` so the connect
  splash is drawn to the reader's
  width before its `Client.Display` report arrives.
- `GET /favicon.ico` - Favicon redirect
- `GET /<path>` - Template-processed HTML pages

### Admin Endpoints (Authentication Required)
- `GET /admin/` - Admin dashboard
- `GET /admin/static/*` - Admin static assets
- `GET /admin/rooms/` - Room management interface
- `GET /admin/rooms/roomdata/` - Room data API
- `GET /admin/items/` - Item management interface
- `GET /admin/items/itemdata/` - Item data API
- `GET /admin/mobs/` - Mob management interface
- `GET /admin/mobs/mobdata/` - Mob data API
- `GET /admin/races/` - Race management interface
- `GET /admin/races/racedata/` - Race data API
- `GET /admin/mutators/` - Mutator management interface
- `GET /admin/mutators/mutatordata/` - Mutator data API
- `GET /admin/combat-stats/`, `GET /admin/api/combat-stats/` - Combat stats page and data
- `POST /admin/api/combat-stats/reset`, `POST /admin/api/combat-stats/export` - Clear or flush the combat analytics buffer
- `GET /admin/progression/`, `GET /admin/api/progression/?days=N` - Progression page and data (N capped, see Game State Protection)
- `GET /admin/economy/`, `GET /admin/api/economy/` - Economy health page and data
- `POST /admin/api/economy/snapshot?label=` - Write a manual economy snapshot
- `GET /build`, `GET /build-help` - The admin room builder and its guide

Every one goes through `doBasicAuth`, so each response forbids framing and
each POST is refused unless it comes from the site's own pages.

## Performance Considerations

### Template Caching
- Templates are parsed on each request for development flexibility
- Include files (`_*.html`) are automatically discovered and loaded
- Plugin templates can override default behavior

### Authentication Caching
- Successful authentications cached for 30 minutes
- Reduces database load for frequent admin operations
- Automatic cache expiration and cleanup
- A cache hit still re-reads the user record every 30 s. `/admin/static/*` runs
  the middleware once per asset, so revalidation is rate-limited rather than
  done per request — that interval is the trade-off knob if admin page loads
  start feeling slow.

### Mutex Protection
- Admin operations that read world state run under the game state mutex, for as short a span as the route allows
- Prevents concurrent modification of game data
- May cause brief delays during heavy admin usage

### Static File Serving
- Efficient static file serving for assets
- Proper MIME type detection and headers
- Directory listing protection

## Error Handling and Logging

### Request Logging
```go
// All requests logged with details
mudlog.Info("Web", 
    "ip", r.RemoteAddr,
    "ref", r.Header.Get("Referer"),
    "file path", fullPath,
    "file extension", fileExt,
    "file source", source,
    "size", fmt.Sprintf("%.2fk", float64(fSize)/1024)
)
```

### Error Responses
- Custom 404 error page with template processing
- Proper HTTP status codes for all error conditions
- Template parsing errors logged with full context
- Authentication failures logged with security details

## Integration with Game Systems

### Real-time Data Access
- Direct access to game configuration and statistics
- Live player information and server status
- Real-time room, item, and mob data

### WebSocket Game Client
- Seamless integration with game connection system
- Real-time bidirectional communication
- Support for both telnet and web-based clients

### Plugin System Integration
- Dynamic content injection from modules
- Custom navigation and routing
- Template data extension and override

## Dependencies

- `net/http` - HTTP server and routing
- `github.com/gorilla/websocket` - WebSocket upgrade and handling
- `text/template` - HTML template processing
- `crypto/tls` - HTTPS certificate management
- `internal/configs` - Configuration management
- `internal/users` - Authentication and user management
- `internal/mudlog` - Logging and monitoring
- `internal/util` - Game state mutex protection
- `internal/plugins` - Plugin system integration
- `internal/companionai` - The companion key relay seams (relay page, relay origin)

## Usage Examples

### Custom Admin Page Template
```html
{{template "_header.html" .}}

<div class="admin-content">
    <h1>{{.CONFIG.ServerName}} Administration</h1>
    
    <div class="stats-grid">
        <div class="stat-card">
            <h3>Online Players</h3>
            <span class="stat-value">{{len .STATS.OnlineUsers}}</span>
        </div>
        
        <div class="stat-card">
            <h3>Total Rooms</h3>
            <span class="stat-value">{{.ROOM_COUNT}}</span>
        </div>
    </div>
    
    <table class="data-table">
        <thead>
            <tr>
                <th>Player</th>
                <th>Level</th>
                <th>Location</th>
            </tr>
        </thead>
        <tbody>
            {{range .STATS.OnlineUsers}}
            <tr>
                <td>{{.CharacterName}}</td>
                <td>{{.Level}}</td>
                <td>{{.RoomTitle}}</td>
            </tr>
            {{end}}
        </tbody>
    </table>
</div>

{{template "_footer.html" .}}
```

### Plugin Web Integration
```go
func (p *MyPlugin) WebRequest(r *http.Request) (string, map[string]any, bool) {
    switch r.URL.Path {
    case "/myplugin/dashboard":
        return p.renderDashboard(r)
    case "/myplugin/api/data":
        return p.handleAPIRequest(r)
    }
    return "", nil, false
}

func (p *MyPlugin) renderDashboard(r *http.Request) (string, map[string]any, bool) {
    html := `
    {{template "_header.html" .}}
    <h1>{{.PLUGIN_NAME}} Dashboard</h1>
    <div class="plugin-content">
        {{range .PLUGIN_ITEMS}}
        <div class="item">{{.Name}}: {{.Value}}</div>
        {{end}}
    </div>
    {{template "_footer.html" .}}
    `
    
    data := map[string]any{
        "PLUGIN_NAME":  "My Custom Plugin",
        "PLUGIN_ITEMS": p.getPluginData(),
    }
    
    return html, data, true
}
```

This web system provides a robust foundation for both player-facing web interfaces and comprehensive administrative tools, with strong security, plugin extensibility, and real-time game integration capabilities.
## Files

| File | Purpose |
|------|---------|
| `web.go` | Server setup, routing, static files |
| `auth.go` | Admin authentication (cache, revalidation, failure throttle) |
| `clientip.go` | Trusted-proxy resolution of the real client IP |
| `wsguard.go` | Websocket admission control: connection cap + origin check |
| `template_func.go` | Template helper functions |
| `stats.go` | Public stats endpoints |
| `build.go` | The admin world-building page handler and `adminOnlyPages`, the public-folder pages only its gated route may serve |
| `admin.go` | Admin routing and shared handlers |
| `admin.rooms.go` | Room editor |
| `admin.mobs.go` | Mob editor |
| `admin.items.go` | Item editor |
| `admin.species.go` | Species editor |
| `admin.mutators.go` | Mutator editor |
| `admin.progression.go` | Progression tuning views |
| `admin.combatstats.go` | Combat statistics dashboard |
| `admin.economyhealth.go` | The economy health dashboard (`internal/economy/health`) |

Plugin-supplied pages (achievements, leaderboards, help) are **not** here —
modules register their own via `WebConfig.WebPage`, and this package serves
them through the plugin registry's `fs.ReadFileFS` implementation.

Note: filesystem-touching tests in this package chdir to the repo root and call
`configs.ReloadConfig()` — Go test binaries run with the CWD set to their own
package directory. `auth_test.go` is the precedent. **Because they share one
binary with everything else here, a test that depends on a balance knob must
pin it with `configs.SetConfigForTest` rather than read whatever is ambient.**
`admin_progression_test.go` is the precedent for that.

### `admin.progression.go` reads production, never a copy of it

Since U10b-0 Phase E the page calls
`characters.ProgressionChanceForStat` / `ProgressionChanceForSkill` at
`bonusMultiplier = 1.0`, and derives the dead-stat alarm from
`characters.ProgressionRollThreshold`. It previously hand-rolled bare
`CalculateProgressionChance`, which omitted `StatProgressionRate` and every
per-stat, per-skill, mutation and condition multiplier — that drift is why the page
could not surface the two sealed stats Phase B fixed. **Do not reintroduce a
local chance calculation here.**

`usesToReach` / `expectedRankForUses` invert the progression curve and replace
the retired `uses / UsesPerRank` division. Both **saturate** at the soft cap
once lifetime uses exceed the cost of reaching it, so Expected Rank is a triage
signal, not a measurement; the panel says so in full and the doc comments carry
the measured evidence.

`getStatBaseValue` (Base + Training) is deliberately local — there is no
`characters` equivalent — and `buildStatHealth` must keep using it rather than
`GetStatValue`. `StatInfo.Value` is `yaml:"-"` and `loadRecentUserFiles` never
calls `Recalculate()`, so `GetStatValue` reports 0 for every offline player.
