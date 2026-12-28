package web

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"runtime/debug"
	"sort"
	"strings"
	"sync"
	"text/template"
	"time"

	"github.com/GoMudEngine/GoMud/internal/companionai"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/gorilla/websocket"
)

// wsMaxMessageBytes caps a single inbound websocket frame. gorilla defaults to
// no limit, which lets a pre-login client force an arbitrarily large allocation.
// 64 KiB is comfortably above any legitimate command or GMCP frame.
const wsMaxMessageBytes int64 = 64 * 1024

var (
	httpServer  *http.Server
	httpsServer *http.Server

	// CheckOrigin used to return true unconditionally, which let any
	// third-party page open sockets from a visitor's browser and drive them
	// against the server. See wsOriginAllowed for the rules; non-browser
	// clients that send no Origin header are unaffected.
	upgrader = websocket.Upgrader{
		CheckOrigin: wsOriginAllowed,
	}

	httpRoot = ``

	// Used to interface with plugins and request web stuff
	webPlugins WebPlugin = nil
)

type WebNav struct {
	Name   string
	Target string
}

type WebPlugin interface {
	NavLinks() map[string]string                                                    // Name=>Path pairs
	WebRequest(r *http.Request) (html string, templateData map[string]any, ok bool) // Get the first handler of a given request
}

func SetWebPlugin(wp WebPlugin) {
	webPlugins = wp
}

// serveTemplate searches for the requested file in the HTTP_ROOT,
// parses it as a template, and serves it.
func serveTemplate(w http.ResponseWriter, r *http.Request) {

	if httpRoot == "" {
		httpRoot = filepath.Clean(configs.GetFilePathsConfig().PublicHtml.String())
	}

	// Clean the path to prevent directory traversal.
	// Use path.Clean (not filepath.Clean) so URL paths stay with forward slashes on Windows.
	reqPath := path.Clean(r.URL.Path) // Example: / or /info/faq

	// Build the full file path.
	fullPath := filepath.Join(httpRoot, reqPath)

	// If the path is a directory, look for an index.html.
	info, err := os.Stat(fullPath)
	if err != nil {
		if filepath.Ext(fullPath) != ".html" {
			fullPath += ".html"
		}
	} else if info.IsDir() {
		fullPath = filepath.Join(fullPath, "index.html")
	}

	fileExt := filepath.Ext(fullPath)
	fileBase := filepath.Base(fullPath)

	// All template files to load from the filesystem
	templateFiles := []string{}

	var pageFound bool = true

	var pluginHtml string = ``
	var pluginTplData map[string]any = nil
	var ok bool = false
	var fSize int64 = 0
	var source string = `PublicHtml folder`

	// Check if the file exists, else 404
	fInfo, err := os.Stat(fullPath)
	if err != nil {
		pageFound = false
	} else {
		// The request log's size; it read 0.00k for every file before.
		fSize = fInfo.Size()
	}

	// Allow plugin to override request
	if webPlugins != nil {
		pluginHtml, pluginTplData, ok = webPlugins.WebRequest(r)
		fSize = int64(len([]byte(pluginHtml)))
		if ok {
			source = `module`
			pageFound = true
		}
	}

	// An admin-only page reached by any path but its gated route reads as
	// absent, so it does not even confirm the page exists (build.go).
	if adminOnlyPages[fileBase] && !adminServed(r) {
		pageFound = false
	}

	if !pageFound || len(fileBase) > 0 && fileBase[0] == '_' {
		mudlog.Info("Web", "ip", r.RemoteAddr, "ref", r.Header.Get("Referer"), "file path", fullPath, "file extension", fileExt, "error", "Not found")

		// A file that is not a page (a refused "_" image or sound) gets a
		// plain 404. Sending the 404 page through http.ServeFile below wrote
		// a second status after this one, which Go logged as "superfluous
		// response.WriteHeader" on every such request.
		if fileExt != ".html" {
			http.NotFound(w, r)
			return
		}

		fullPath = filepath.Join(httpRoot, `404.html`)
		fInfo, err = os.Stat(fullPath)

		if err != nil {
			http.NotFound(w, r)
			return
		}

		fSize = fInfo.Size()

		w.WriteHeader(http.StatusNotFound)
	}

	// The game page frames the companion key relay, which lives on its own
	// origin. Only the game page gets this policy: /webclient is an outer page
	// that frames webclient-pure.html from our own origin, and a frame-src
	// naming only the relay would block that frame. No script-src: the game
	// page runs inline and CDN scripts.
	if pageFound && (fileBase == `webclient.html` || fileBase == `webclient-pure.html`) {
		// #1001: always revalidate web client HTML so standalone/home-screen
		// apps and returning browsers never keep a stale client after a deploy.
		w.Header().Set(`Cache-Control`, `no-cache`)
	}
	if pageFound && fileBase == `webclient-pure.html` {
		if relay := companionai.RelayOrigin(); relay != `` {
			w.Header().Set(`Content-Security-Policy`,
				`frame-src `+relay+`; object-src 'none'; base-uri 'self'`)
		}
	}

	// Log the request
	mudlog.Info("Web", "ip", r.RemoteAddr, "ref", r.Header.Get("Referer"), "file path", fullPath, "file extension", fileExt, "file source", source, "size", fmt.Sprintf(`%.2fk`, float64(fSize)/1024))

	// For non-HTML files, serve them statically.
	if fileExt != ".html" {
		http.ServeFile(w, r, fullPath)
		return
	}

	templateData := map[string]any{
		"REQUEST": r,
		"PATH":    reqPath,
		"CONFIG":  configs.GetConfig(),
		"STATS":   GetStats(),
		// ASSET_VERSION goes on stylesheet and script links, see staticAssetVersion.
		"ASSET_VERSION": staticAssetVersion(httpRoot),
		// COMPANION_RELAY_ORIGIN_JSON is a JS string literal, see relayOriginJSON.
		"COMPANION_RELAY_ORIGIN_JSON": relayOriginJSON(),
		// ITEM_ICON_BASE_JSON is a JS string literal, see itemIconBaseJSON.
		"ITEM_ICON_BASE_JSON": itemIconBaseJSON(configs.GetFilePathsConfig().WebCDNLocation.String()),
		"NAV": []WebNav{
			{`Home`, `/`},
			{`Who's Online`, `/online`},
			{`Web Client`, `/webclient`},
			{`Architecture`, `/architecture`},
		},
	}

	// Copy any plugin navigation
	if webPlugins != nil {

		currentNav, _ := templateData[`NAV`].([]WebNav)
		coreCount := len(currentNav)

		for name, path := range webPlugins.NavLinks() {

			found := false
			for i := len(currentNav) - 1; i >= 0; i-- {

				if currentNav[i].Name == name {
					found = true
					if path == `` {
						currentNav = append(currentNav[:i], currentNav[i+1:]...)
						if i < coreCount {
							coreCount--
						}
					} else {
						currentNav[i].Target = path
					}
					break
				}

			}

			if !found {
				currentNav = append(currentNav, WebNav{name, path})
			}
		}

		// Order plugin-added items by an explicit priority so the tab order is
		// stable (Go map iteration is non-deterministic) AND sensible: Help
		// comes last. Anything not listed falls in after the known items,
		// alphabetically. (Achievements left the menu 2026-11-15, #882.)
		navOrder := map[string]int{
			`Leaderboards`: 1,
			`Help`:         2,
		}
		if len(currentNav) > coreCount {
			pluginNav := currentNav[coreCount:]
			sort.Slice(pluginNav, func(i, j int) bool {
				pi, iok := navOrder[pluginNav[i].Name]
				pj, jok := navOrder[pluginNav[j].Name]
				if iok && jok {
					return pi < pj
				}
				if iok != jok {
					return iok // known-order items come before unlisted ones
				}
				return pluginNav[i].Name < pluginNav[j].Name
			})
		}

		templateData[`NAV`] = currentNav
	}

	// Copy over any plugin data loaded.
	for name, value := range pluginTplData {
		// Don't allow overwriting defaults
		if _, ok := templateData[name]; !ok {
			templateData[name] = value
		}
	}

	// Parse special files intended to be used as template includes
	globFiles, err := filepath.Glob(filepath.Join(httpRoot, "_*.html"))
	if err == nil {
		templateFiles = append(templateFiles, globFiles...)
	}

	// Parse special files intended to be used as template includes (from the request folder)
	requestDir := filepath.Dir(fullPath)
	if httpRoot != requestDir {
		globFiles, err = filepath.Glob(filepath.Join(requestDir, "_*.html"))
		if err == nil {
			templateFiles = append(templateFiles, globFiles...)
		}
	}

	// Add the final (actual) file

	// Parse
	tmpl := template.New(filepath.Base(fullPath)).Funcs(funcMap)

	if pluginHtml == `` {
		templateFiles = append(templateFiles, fullPath)

	}

	tmpl, err = tmpl.ParseFiles(templateFiles...)
	if err != nil {
		mudlog.Error("HTML ERROR", "action", "ParseFiles", "error", err)
		http.Error(w, "Error parsing template files", http.StatusInternalServerError)
	}

	if pluginHtml != `` {
		tmpl, err = tmpl.Parse(pluginHtml)
		if err != nil {
			mudlog.Error("HTML ERROR", "action", "Parse", "error", err)
			http.Error(w, "Error parsing plugin html", http.StatusInternalServerError)
		}
	}

	// Execute the template and write it to the response.
	if err := tmpl.Execute(w, templateData); err != nil {
		mudlog.Error("HTML ERROR", "action", "Execute", "error", err)
		http.Error(w, "Error executing template", http.StatusInternalServerError)
	}
}

// Listen starts the http/https servers.
//
// webSocketHandler receives the upgraded connection plus the resolved real
// client IP. That second argument exists because the socket peer of a proxied
// websocket is the reverse proxy, not the player; see ResolveClientIP. The
// third is the address's raw cols value (/ws?cols=57, empty when absent): the
// web client's columns, so the connect splash can be drawn to them before
// its Client.Display report arrives. The handler validates it.
// The fourth is the raw sr value (/ws?sr=1): the player asked for screen reader mode.
func Listen(wg *sync.WaitGroup, webSocketHandler func(*websocket.Conn, string, string, string)) {

	networkConfig := configs.GetNetworkConfig()

	if networkConfig.HttpPort == 0 && networkConfig.HttpsPort == 0 {
		mudlog.Error(`Web`, "error", "No ports defined. No web server will be started.")
		return
	}

	// Routing. Every route below registers on http.DefaultServeMux; both
	// servers run it behind relayFirst, so a request for the companion key
	// relay's host never reaches any of them.
	// Basic homepage

	// Browsers ask for /favicon.ico on their own, so the URL stays; it serves
	// the current icon file. A changed icon gets a new file name (brand
	// standards section 7), and this line moves with it.
	http.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		r.URL.Path = `/static/images/favicon-planet.ico`
		serveTemplate(w, r)
	})

	http.HandleFunc("/", serveTemplate)

	// Short links for the long addresses the game prints (shortlinks.go).
	registerShortLinks()

	// websocket upgrade
	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {

		// Enforce the same connection cap the telnet listener does. That check
		// counts ALL connections including websockets, so leaving /ws
		// unlimited let a web-client flood both bypass the cap and starve
		// telnet out of the shared pool. Rejected before the upgrade so the
		// client gets a real HTTP status rather than an immediately-closed
		// socket.
		if full, active, max := wsCapacityExceeded(); full {
			mudlog.Warn("Web", "action", "websocket upgrade", "error", "server full", "active", active, "max", max)
			w.Header().Set("Retry-After", "30")
			http.Error(w, "Server is full. Try again later.", http.StatusServiceUnavailable)
			return
		}

		// Resolve before the upgrade — once the connection is hijacked the
		// request headers are no longer reachable.
		clientIP := ResolveClientIP(r)
		reportedCols := r.URL.Query().Get("cols")
		reportedSR := r.URL.Query().Get("sr")

		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			mudlog.Error("Web", "action", "websocket upgrade", "error", err)
			return
		}
		// A backstop for a handler that never registered the connection. On
		// the normal path the connection's writer closes the socket after
		// draining queued output, and webSocketHandler waits for that before
		// it returns, so this close comes after the goodbye, not before it.
		defer conn.Close()

		// gorilla's default read limit is unlimited, and ReadMessage buffers an
		// entire frame before returning — so an unauthenticated client could
		// make the server allocate arbitrarily just by announcing a huge frame.
		// Anything legitimate (a typed command, a GMCP frame) is orders of
		// magnitude under this; exceeding it closes the connection.
		conn.SetReadLimit(wsMaxMessageBytes)

		webSocketHandler(conn, clientIP, reportedCols, reportedSR)
	})

	// No world lock: serving a CSS or JS file has nothing to do with game
	// state, and freezing every player to deliver a stylesheet is indefensible.
	http.Handle("GET /admin/static/",
		doBasicAuth(
			handlerToHandlerFunc(
				http.StripPrefix("/admin/static/", http.FileServer(http.Dir(configs.GetFilePathsConfig().AdminHtml.String()+"/static"))),
			),
		),
	)

	// Admin tools
	http.HandleFunc("GET /admin/", doBasicAuth(adminIndex))

	// Item Admin
	http.HandleFunc("GET /admin/items/", doBasicAuth(
		RunWithMUDLocked(itemsIndex),
	))
	http.HandleFunc("GET /admin/items/itemdata/", doBasicAuth(
		RunWithMUDLocked(itemData),
	))

	// Species Admin
	http.HandleFunc("GET /admin/species/", doBasicAuth(
		RunWithMUDLocked(speciesIndex)),
	)
	http.HandleFunc("GET /admin/species/speciesdata/", doBasicAuth(
		RunWithMUDLocked(speciesData)),
	)

	// Mob Admin
	http.HandleFunc("GET /admin/mobs/", doBasicAuth(
		RunWithMUDLocked(mobsIndex),
	))
	http.HandleFunc("GET /admin/mobs/mobdata/", doBasicAuth(
		RunWithMUDLocked(mobData),
	))

	// Mutator Admin
	http.HandleFunc("GET /admin/mutators/", doBasicAuth(
		RunWithMUDLocked(mutatorsIndex),
	))
	http.HandleFunc("GET /admin/mutators/mutatordata/", doBasicAuth(
		RunWithMUDLocked(mutatorData),
	))

	// Combat Stats Admin
	http.HandleFunc("GET /admin/combat-stats/", doBasicAuth(combatStatsIndex))
	http.HandleFunc("GET /admin/api/combat-stats/", doBasicAuth(
		RunWithMUDLocked(combatStatsAPI),
	))
	http.HandleFunc("POST /admin/api/combat-stats/reset", doBasicAuth(
		RunWithMUDLocked(combatStatsResetAPI),
	))
	http.HandleFunc("POST /admin/api/combat-stats/export", doBasicAuth(
		RunWithMUDLocked(combatStatsExportAPI),
	))

	// Progression Admin
	http.HandleFunc("GET /admin/progression/", doBasicAuth(progressionIndex))
	// Not wrapped in RunWithMUDLocked: progressionAPI reads user saves from
	// disk first and takes the world lock itself only for the live part.
	http.HandleFunc("GET /admin/api/progression/", doBasicAuth(progressionAPI))

	// Economy Health Admin
	http.HandleFunc("GET /admin/economy/", doBasicAuth(economyIndex))
	http.HandleFunc("GET /admin/api/economy/", doBasicAuth(
		RunWithMUDLocked(economyAPI),
	))
	http.HandleFunc("POST /admin/api/economy/snapshot", doBasicAuth(
		RunWithMUDLocked(economySnapshotAPI),
	))

	// Room Admin
	http.HandleFunc("GET /admin/rooms/", doBasicAuth(
		RunWithMUDLocked(roomsIndex),
	))
	http.HandleFunc("GET /admin/rooms/roomdata/", doBasicAuth(
		RunWithMUDLocked(roomData),
	))

	// Admin room-builder page (admin web-building 1b). Admin-gated by
	// doBasicAuth (RoleAdmin). NOT wrapped in RunWithMUDLocked — the page
	// itself is static/template-only; all world mutations happen later over
	// the page's own Build.* GMCP session, which runs on MainWorker.
	http.HandleFunc("GET /build", doBasicAuth(serveBuildPage))
	// The consolidated admin guide for every builder tab — same gate as
	// /build; the extension-less path resolves to build-help.html via
	// serveTemplate's ".html" fallback. The old per-tool dialogue guide
	// URL redirects into its section.
	http.HandleFunc("GET /build-help", doBasicAuth(serveBuildPage))
	http.HandleFunc("GET /build-help-dialogue", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/build-help#dialogue", http.StatusMovedPermanently)
	})

	//
	// Https server start up
	//

	if networkConfig.HttpsPort > 0 {

		filePaths := configs.GetFilePathsConfig()

		if len(filePaths.HttpsCertFile) == 0 || len(filePaths.HttpsKeyFile) == 0 {

			mudlog.Info("HTTPS", "stage", "skipping", "error", "Undefined public/private key files", "Public Cert", filePaths.HttpsCertFile, "Private Key", filePaths.HttpsKeyFile)

		} else {

			if filePaths.HttpsCertFile != `` && filePaths.HttpsKeyFile != `` {

				mudlog.Info("HTTPS", "stage", "Validating public/private key pair", "Public Cert", filePaths.HttpsCertFile, "Private Key", filePaths.HttpsKeyFile)

				cert, err := tls.LoadX509KeyPair(string(filePaths.HttpsCertFile), string(filePaths.HttpsKeyFile))

				if err != nil {

					mudlog.Error("HTTPS", "error", fmt.Errorf("Error loading certificate and key: %w", err))

				} else {

					tlsConfig := &tls.Config{
						Certificates: []tls.Certificate{cert},
					}

					wg.Add(1)

					httpsServer = &http.Server{
						Addr:      fmt.Sprintf(`:%d`, networkConfig.HttpsPort),
						TLSConfig: tlsConfig,
						Handler:   relayFirst(http.DefaultServeMux),
					}
					applyServerTimeouts(httpsServer, networkConfig)

					mudlog.Info("HTTPS", "stage", "Starting https server", "port", networkConfig.HttpsPort)
					go func() {
						defer wg.Done()
						defer func() {
							if r := recover(); r != nil {
								mudlog.Error("PANIC", "error", r)
								s := string(debug.Stack())
								for str := range strings.SplitSeq(s, "\n") {
									mudlog.Error("PANIC", "stack", str)
								}
							}
						}()
						if err := httpsServer.ListenAndServeTLS("", ""); err != nil && err != http.ErrServerClosed {
							mudlog.Error("HTTPS", "error", fmt.Errorf("Error starting HTTPS web server: %w", err))
						}
					}()
				}
			}
		}
	}

	//
	// Http server start up
	//

	if networkConfig.HttpPort > 0 {

		httpServer = &http.Server{
			Addr:    fmt.Sprintf(`:%d`, networkConfig.HttpPort),
			Handler: relayFirst(http.DefaultServeMux),
		}
		applyServerTimeouts(httpServer, networkConfig)

		// With the redirect on, the relay host is redirected to https like
		// every other host and claimed there: the relay page runs only in a
		// secure context, so serving it over plain http would help nobody.
		if networkConfig.HttpsRedirect {

			if httpsServer == nil {

				mudlog.Error("HTTP", "error", "Cannot enable https redirect. There is no https server configured/running.")

			} else {

				// The destination host is NOT derived from the request. See
				// internal/web/https_redirect.go (review finding 20b).
				httpServer.Handler = newHttpsRedirectHandler(int(networkConfig.HttpsPort))

			}

		}

		// HTTP Server
		wg.Add(1)

		mudlog.Info("HTTP", "stage", "Starting http server", "port", networkConfig.HttpPort)
		go func() {
			defer wg.Done()
			defer func() {
				if r := recover(); r != nil {
					mudlog.Error("PANIC", "error", r)
					s := string(debug.Stack())
					for str := range strings.SplitSeq(s, "\n") {
						mudlog.Error("PANIC", "stack", str)
					}
				}
			}()

			if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				mudlog.Error("HTTP", "error", fmt.Errorf("Error starting web server: %w", err))
			}
		}()
	}

}

// This wraps the handler functiojn with a game lock (mutex) to keep the mud from
// Concurrently accessing the same memory
// bufferedResponse collects a handler's output in memory instead of writing it
// to the network. See RunWithMUDLocked for why that matters.
type bufferedResponse struct {
	header http.Header
	code   int
	buf    bytes.Buffer
}

func (b *bufferedResponse) Header() http.Header { return b.header }

func (b *bufferedResponse) WriteHeader(code int) {
	if b.code == 0 {
		b.code = code
	}
}

func (b *bufferedResponse) Write(p []byte) (int, error) {
	if b.code == 0 {
		b.code = http.StatusOK
	}
	return b.buf.Write(p)
}

// flushTo replays the buffered response onto the real ResponseWriter.
func (b *bufferedResponse) flushTo(w http.ResponseWriter) {
	dst := w.Header()
	maps.Copy(dst, b.header)
	if b.code == 0 {
		b.code = http.StatusOK
	}
	w.WriteHeader(b.code)
	if b.buf.Len() > 0 {
		if _, err := w.Write(b.buf.Bytes()); err != nil {
			mudlog.Error("admin response write", "error", err)
		}
	}
}

// RunWithMUDLocked runs an admin handler with the global world lock held, and
// releases it before the response reaches the network.
//
// The lock is the whole game: while it is held, no player acts and no round
// advances. Two things used to happen inside it that had no business being
// there (review finding 34):
//
//  1. AUTHENTICATION. The wrapper was the OUTER layer, so doBasicAuth ran under
//     the lock — including bcrypt, which is deliberately expensive. Anyone who
//     could reach an admin URL could freeze the game for a bcrypt round per
//     request, without credentials. Route registration now nests the other way
//     (doBasicAuth outside), so only authenticated requests reach this at all.
//     Auth is safe outside the lock: it builds its own UserRecord from disk via
//     users.LoadUser and never touches the live registry, and reads are torn-free
//     because user saves are atomic.
//
//  2. THE RESPONSE WRITE. The handler wrote straight to the network, so a slow
//     or stalled admin client held the world lock for as long as it took to
//     accept the bytes. The handler now writes into a buffer; the lock is
//     released; then the buffer goes to the client. Admin pages and JSON
//     payloads are small, and none of these routes stream, so buffering costs
//     nothing.
//
// Routes that touch no world state at all should not use this wrapper. The
// pure-template pages (admin index, combat-stats, progression, economy) and the
// static file server are registered without it. A route that does slow work
// apart from world state (the progression API's disk reads) takes the lock
// itself around only the part that needs it.
func RunWithMUDLocked(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		buffered := &bufferedResponse{header: http.Header{}}

		func() {
			util.LockMud()
			defer util.UnlockMud()

			next.ServeHTTP(buffered, r)
		}()

		buffered.flushTo(w)
	})
}

func Shutdown() {

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if httpServer != nil {
		if err := httpServer.Shutdown(ctx); err != nil {
			mudlog.Error("HTTP", "error", fmt.Errorf("HTTP server shutdown failed: %w", err))
		} else {
			mudlog.Info("HTTPS", "stage", "stopped")
		}
	}

	if httpsServer != nil {
		if err := httpsServer.Shutdown(ctx); err != nil {
			mudlog.Error("HTTPS", "error", fmt.Errorf("HTTP server shutdown failed: %w", err))
		} else {
			mudlog.Info("HTTPS", "stage", "stopped")
		}
	}
}

func sendError(w http.ResponseWriter, r *http.Request, status int) {
	w.WriteHeader(status)
	if status == http.StatusNotFound {
		fmt.Fprint(w, "custom 404")
	}
}

// relayFirst is the outermost handler of both servers. The companion key
// relay lives on its own origin, and the module claims EVERY request whose
// Host is that origin's host before any route is consulted: the websocket,
// the admin pages and the builder are the game's, and none of them may run
// on the origin that holds a player's key. With no relay installed nothing
// is claimed and next sees every request.
func relayFirst(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if companionai.ServeRelayPage(w, r) {
			return
		}
		next.ServeHTTP(w, r)
	})
}

// relayOriginJSON is the companion key relay's origin as a JSON string
// literal ("" when no relay is offered), for the game page's script. The
// page templates are text/template, which escapes nothing, so the value is
// encoded here: json.Marshal escapes quotes, backslashes and < > &, so no
// origin can end the string or the script element.
func relayOriginJSON() string {
	return jsStringLiteral(companionai.RelayOrigin())
}

// itemIconBaseJSON is the web client's item icon folder under the configured
// CDN location, as a JSON string literal for the game page's script. The CDN
// location is config, printed inside a script, so it gets the same encoding
// as relayOriginJSON.
func itemIconBaseJSON(cdnLocation string) string {
	return jsStringLiteral(cdnLocation + `/static/images/items`)
}

// jsStringLiteral encodes s as one JSON string literal that is safe to print
// unquoted inside a script element: json.Marshal escapes quotes, backslashes
// and < > &, so no value can end the string or the element.
func jsStringLiteral(s string) string {
	b, err := json.Marshal(s)
	if err != nil {
		return `""`
	}
	return string(b)
}
