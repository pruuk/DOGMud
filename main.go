//go:generate go run cmd/generate/module-imports.go
package main

import (
	"fmt"
	"net"
	"os"
	"os/signal"
	"path"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/GoMudEngine/GoMud/internal/dice"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/apiframework"
	"github.com/GoMudEngine/GoMud/internal/areas"
	"github.com/GoMudEngine/GoMud/internal/audio"
	"github.com/GoMudEngine/GoMud/internal/baubles"
	"github.com/GoMudEngine/GoMud/internal/behaviortree"
	"github.com/GoMudEngine/GoMud/internal/bounties"
	"github.com/GoMudEngine/GoMud/internal/caravan"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/colorpatterns"
	"github.com/GoMudEngine/GoMud/internal/combat"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/conversations"
	"github.com/GoMudEngine/GoMud/internal/copyover"
	"github.com/GoMudEngine/GoMud/internal/darkcombat"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/factions"
	"github.com/GoMudEngine/GoMud/internal/ferry"
	"github.com/GoMudEngine/GoMud/internal/flags"
	"github.com/GoMudEngine/GoMud/internal/forager"
	"github.com/GoMudEngine/GoMud/internal/gametime"
	"github.com/GoMudEngine/GoMud/internal/goals"
	_ "github.com/GoMudEngine/GoMud/internal/goals/catalog" // chunk 4.3 — fire type registrations
	"github.com/GoMudEngine/GoMud/internal/gossip"
	"github.com/GoMudEngine/GoMud/internal/hooks"
	"github.com/GoMudEngine/GoMud/internal/inputhandlers"
	"github.com/GoMudEngine/GoMud/internal/integrations/discord"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/keywords"
	"github.com/GoMudEngine/GoMud/internal/language"
	"github.com/GoMudEngine/GoMud/internal/lightnotice"
	"github.com/GoMudEngine/GoMud/internal/migration"
	"github.com/GoMudEngine/GoMud/internal/mobcommands"
	"github.com/GoMudEngine/GoMud/internal/movenarration"
	"github.com/GoMudEngine/GoMud/internal/planners" // chunk 4.4 — fire planner init()s + expose ClearPlanState
	"github.com/GoMudEngine/GoMud/internal/seeders"  // chunk 4.5 — rule init()s + Dispatch listener
	"github.com/GoMudEngine/GoMud/internal/usercommands"
	"github.com/GoMudEngine/GoMud/internal/version"
	"github.com/gorilla/websocket"

	"github.com/GoMudEngine/GoMud/internal/achievements"
	"github.com/GoMudEngine/GoMud/internal/crafting"
	"github.com/GoMudEngine/GoMud/internal/economy/health"
	"github.com/GoMudEngine/GoMud/internal/enchantments"
	"github.com/GoMudEngine/GoMud/internal/guilds"
	"github.com/GoMudEngine/GoMud/internal/mapper"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/moderation"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/mutations"
	"github.com/GoMudEngine/GoMud/internal/mutators"
	"github.com/GoMudEngine/GoMud/internal/pets"
	"github.com/GoMudEngine/GoMud/internal/playtestprofiles"
	"github.com/GoMudEngine/GoMud/internal/plugins"
	"github.com/GoMudEngine/GoMud/internal/questengine"
	"github.com/GoMudEngine/GoMud/internal/quests"
	"github.com/GoMudEngine/GoMud/internal/relationships"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/sealedcrate"
	"github.com/GoMudEngine/GoMud/internal/shops"
	"github.com/GoMudEngine/GoMud/internal/species"
	"github.com/GoMudEngine/GoMud/internal/spells"
	"github.com/GoMudEngine/GoMud/internal/suggestions"
	"github.com/GoMudEngine/GoMud/internal/templates"
	"github.com/GoMudEngine/GoMud/internal/term"
	"github.com/GoMudEngine/GoMud/internal/tips"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/GoMudEngine/GoMud/internal/warehouse"
	"github.com/GoMudEngine/GoMud/internal/web"
	_ "github.com/GoMudEngine/GoMud/modules"
	textLang "golang.org/x/text/language"
)

// Version of the binary
// Should be kept in lockstep with github releases
// When updating this version:
// 1. Expect to update the github release version
// 2. Consider whether any migration code is needed for breaking changes, particularly in datafiles (see internal/migration)
const VERSION = "0.18.0"

var (
	sigChan            = make(chan os.Signal, 1)
	workerShutdownChan = make(chan bool, 1)

	// serverAlive is false only once shutdown begins, and never goes back:
	// the telnet accept loops exit on it. Copyover does not touch it.
	serverAlive atomic.Bool
	// acceptPaused is true while a copyover runs. The telnet accept loops turn
	// connections away but keep accepting, so a failed copyover, which lifts
	// the pause, leaves every listener working (#670).
	acceptPaused atomic.Bool

	worldManager = NewWorld(sigChan)

	// Start a pool of worker goroutines
	wg sync.WaitGroup
)

// systemNPCAnchorRooms is the explicit list of rooms whose spawninfo
// must fire at boot rather than on first player visit. These rooms
// host long-running system NPCs (caravan master, foragers) whose
// state machines must run continuously regardless of player presence.
var systemNPCAnchorRooms = []int{
	465,  // Thornwall depot — Ketil 357 (caravan master) + wagon 374 + Hob 375 + Bran 376
	4198, // Reedwoven Hut, Stillwater Marsh — Tova, Marsh forager 371 (moved 4123→4198 in commit 0ef0d3fe; this anchor list missed the update until 2026-05-26)
	3040, // Ironwind Steppe sanctuary — Halix, Steppe forager 372
	4197, // Forager's Camp, Fernway South — Kessa, Fernway forager 373
	4118, // Stillwater Boat Rental Pier — ferry factors 9577 (packet) + 9578 (heron)
	6109, // Confluence Barge Dock — ferry factor 9579 (broadbeam)
}

func main() {

	serverStartTime := time.Now()
	util.SetServerStart(serverStartTime)

	// Capture panic and write msg/stack to logs
	defer func() {
		if r := recover(); r != nil {
			mudlog.Error("PANIC", "error", r)
			s := string(debug.Stack())
			for str := range strings.SplitSeq(s, "\n") {
				mudlog.Error("PANIC", "stack", str)
			}
		}
	}()

	// Phase 1: Basic stderr logging (config not loaded yet)
	mudlog.SetupLogger(
		events.GetLogger(),
		os.Getenv(`LOG_LEVEL`),
		``,
		os.Getenv(`LOG_NOCOLOR`) == ``,
	)

	flags.HandleFlags(VERSION)

	// Register copyover contributors (must happen before copyover.Restore is called).
	copyover.Register(connections.CopyoverContributor())
	copyover.Register(users.CopyoverContributor())
	copyover.Register(util.CopyoverContributor())
	copyover.Register(gametime.CopyoverContributor())
	copyover.Register(copyover.TokenContributor())

	// Wire the reconnect-token issuer so the connections contributor can mint
	// one-time relog tokens for WebSocket clients without an import cycle.
	connections.IssueWebSocketReconnectToken = func(connectionId connections.ConnectionId) (string, error) {
		u := users.GetByConnectionId(connectionId)
		if u == nil {
			return "", fmt.Errorf("no user for connection %d", connectionId)
		}
		return copyover.IssueReconnectToken(u.UserId)
	}

	// True when this process is a copyover restart (a state pipe fd was passed).
	isCopyover := flags.CopyoverFd() >= 0

	configs.ReloadConfig()
	c := configs.GetConfig()

	// Phase 2: Reconfigure logging with file output if enabled in config.
	// Env vars take precedence over config for backward compatibility.
	{
		logCfg := configs.GetLoggingConfig()
		logLevel := os.Getenv(`LOG_LEVEL`)
		if logLevel == `` {
			logLevel = string(logCfg.LogLevel)
		}
		logPath := os.Getenv(`LOG_PATH`)
		if logPath == `` && bool(logCfg.LogToFile) {
			logPath = string(logCfg.LogFilePath)
		}
		mudlog.SetupLogger(
			events.GetLogger(),
			logLevel,
			logPath,
			os.Getenv(`LOG_NOCOLOR`) == ``,
		)
	}

	// Apply the global roll-spread factor from config to the dice package.
	// This is the single knob that scales stdDev for every stat-based roll.
	// See _datafiles/config.yaml Balance.RollSpread for the full explanation.
	dice.SetRollSpread(float64(configs.GetBalanceConfig().RollSpread))

	lastKnownVersion, err := version.Parse(string(configs.GetServerConfig().CurrentVersion))
	if err != nil {
		mudlog.Error("Versioning", "error", err)
		os.Exit(1)
	}

	currentVersion, _ := version.Parse(VERSION)

	// Migrations only run on a normal boot — a copyover restart carries live
	// state and must not re-migrate anything.
	if !isCopyover {
		if err = migration.Run(lastKnownVersion, currentVersion); err != nil {
			mudlog.Error("migration.Run()", "error", err)
			os.Exit(1)
		}
	}

	// Default i18n localize folders
	if len(c.Translation.LanguagePaths) == 0 {
		c.Translation.LanguagePaths = []string{
			path.Join("_datafiles", "localize"),
			path.Join(c.FilePaths.DataFiles.String(), "localize"),
		}
	}

	mudlog.Info(`========================`)
	//
	mudlog.Info(`  _____             `)
	mudlog.Info(` / ____|            `)
	mudlog.Info(`| |  __  ___        `)
	mudlog.Info(`| | |_ |/ _ \       `)
	mudlog.Info(`| |__| | (_) |      `)
	mudlog.Info(` \_____|\___/       `)
	mudlog.Info(` __  __           _ `)
	mudlog.Info(`|  \/  |         | |`)
	mudlog.Info(`| \  / |_   _  __| |`)
	mudlog.Info(`| |\/| | | | |/ _' |`)
	mudlog.Info(`| |  | | |_| | (_| |`)
	mudlog.Info(`|_|  |_|\__,_|\__,_|`)

	//
	mudlog.Info(`========================`)
	//
	logBootConfig(c, func(name string, value any) {
		mudlog.Info("Config", "name", name, "value", value)
	})
	//
	mudlog.Info(`========================`)

	// Older versions of GoMud may not have this folder present.
	// Also deleting the folder is a quick way to reset instance state, so this corrects that if it happens.
	os.Mkdir(util.FilePath(configs.GetFilePathsConfig().DataFiles.String(), `/`, `rooms.instances`), os.ModeDir|0755)
	os.Mkdir(util.FilePath(configs.GetFilePathsConfig().DataFiles.String(), `/`, `mobs.instances`), os.ModeDir|0755)

	// Prune stale mob instance saves
	mobs.NukeSummonsInstances()
	mobs.NukeEphemeralInstances()
	mobs.PruneStaleInstances(int(configs.GetBalanceConfig().MobInstanceMaxAgeDays))

	// Register the plugin filesystem with the template system
	templates.RegisterFS(plugins.GetPluginRegistry())
	usercommands.AddFunctionExporter(plugins.GetPluginRegistry())
	actions.AddFunctionExporter(plugins.GetPluginRegistry())

	inputhandlers.AddIACHandler(plugins.GetPluginRegistry())

	//
	// System Configurations
	runtime.GOMAXPROCS(int(c.Server.MaxCPUCores))

	// Validate chosen world:
	if err := util.ValidateWorldFiles(`_datafiles/world/default`, c.FilePaths.DataFiles.String()); err != nil {
		mudlog.Error("World Validation", "error", err)
		os.Exit(1)
	}

	language.InitTranslation(language.BundleCfg{
		DefaultLanguage: textLang.Make(c.Translation.DefaultLanguage.String()),
		Language:        textLang.Make(c.Translation.Language.String()),
		LanguagePaths:   c.Translation.LanguagePaths,
	})

	hooks.RegisterListeners()

	// Wire the talk-marker callback into the room roster and GMCP (#375).
	wireConversationHooks()

	// Wire the rooms package's btree-eviction callback to behaviortree's
	// implementation. Avoids an internal/rooms → internal/behaviortree
	// import cycle (behaviortree already imports rooms).
	rooms.SetBTreeStateEvictor(behaviortree.EvictRoomBTreeState)

	// Wire the sweep_companions btree action into
	// hooks.PushCompanionsToRoom. Avoids the internal/behaviortree →
	// internal/hooks import cycle (hooks imports behaviortree).
	behaviortree.SetCompanionSweep(hooks.CompanionSweepCallback)

	// Register the grace-period untargetable-user check so SetAggro
	// can short-circuit against grace-protected respawning players
	// without characters/aggro.go needing to import users (would
	// create a cycle).
	characters.SetUserUntargetableCheck(func(userId int) bool {
		user := users.GetByUserId(userId)
		if user == nil {
			return false
		}
		return user.Character.HasConditionFlag(conditions.NoAggroTarget)
	})

	// Register progression delivery so skill and stat banners reach the
	// messaging pipeline without characters importing messaging or users
	// (messaging imports characters, so that would be a cycle).
	characters.SetProgressionNotifier(hooks.ProgressionNotifyCallback)

	// Register the prompt visibility check so the fight prompt can hide
	// the combat target's identity/health/position from blind or
	// dark-room players, matching combat-text darkness gating. Lives here
	// because users/ cannot import rooms/ (import cycle); main can import
	// both rooms/ and messaging/.
	users.SetPromptSightCheck(func(c *characters.Character) messaging.SightDecision {
		if c == nil {
			return messaging.SightFull
		}
		room := rooms.LoadRoom(c.RoomId)
		if room == nil {
			return messaging.SightFull
		}
		return messaging.ReaderSight(c, room)
	})

	// Wire the goals → behaviortree archetype-weights resolver. Avoids
	// the internal/goals → internal/behaviortree import cycle (goals
	// is a leaf; behaviortree imports rooms, characters, etc.).
	// Chunk 4.2.
	goals.SetWeightsLookup(func(mob *mobs.Mob) map[string]float64 {
		if mob == nil || mob.BehaviorArchetype == "" {
			return nil
		}
		return behaviortree.GetEngine().GetArchetypeGoalWeights(mob.BehaviorArchetype)
	})

	// Wire the goals → behaviortree archetype-defaults resolver. Mirrors
	// SetWeightsLookup (chunk 4.2) — bridges goals → behaviortree without
	// an import cycle. Chunk 4.3.
	goals.SetArchetypeDefaultsLookup(func(mob *mobs.Mob) []goals.GoalDefault {
		if mob == nil || mob.BehaviorArchetype == "" {
			return nil
		}
		btDefaults := behaviortree.GetEngine().GetArchetypeDefaultGoals(mob.BehaviorArchetype)
		if len(btDefaults) == 0 {
			return nil
		}
		out := make([]goals.GoalDefault, len(btDefaults))
		for i, d := range btDefaults {
			out[i] = goals.GoalDefault{Type: d.Type, Priority: d.Priority, Params: d.Params}
		}
		return out
	})

	// Wire the goals → planners plan-state clear callback. Fires on every
	// goal switch (inside Recompute) to wipe per-plan MiscData keys so the
	// incoming planner starts with a clean slate. Mirrors the
	// 4.2 SetWeightsLookup + 4.3 SetArchetypeDefaultsLookup patterns.
	// Chunk 4.4.
	goals.SetPlanStateClear(planners.ClearPlanState)

	// Wire seeders.Dispatch as a listener for every event type that chunk-4.5
	// rules subscribe to. Hand-maintained: add a line when a new rule
	// subscribes to a new event type. seeders.Dispatch is a no-op for any
	// event type with no registered rules. Chunk 4.5.
	events.RegisterListener(events.MobDeath{}, seeders.Dispatch)
	events.RegisterListener(events.Communication{}, seeders.Dispatch)
	events.RegisterListener(events.Quest{}, seeders.Dispatch)
	events.RegisterListener(events.PlayerAttackedMob{}, seeders.Dispatch)
	events.RegisterListener(events.GiftAccepted{}, seeders.Dispatch)
	events.RegisterListener(events.SkillUsed{}, seeders.Dispatch)
	events.RegisterListener(events.ItemOwnership{}, seeders.Dispatch) // for rule 5 (theft witness)

	// Discord integration
	if webhookUrl := string(c.Integrations.Discord.WebhookUrl); webhookUrl != "" {
		discord.Init(webhookUrl)
		mudlog.Info("Discord", "info", "integration is enabled")
	} else {
		mudlog.Warn("Discord", "info", "integration is disabled")
	}

	mudlog.Info(
		"Starting server",
		"name", string(c.Server.MudName),
	)

	mudlog.Info(`========================`)

	// Load all the data files up front.
	loadAllDataFiles(false)

	mudlog.Info(`========================`)

	mudlog.Info("Mapper", "status", "precaching")
	timeStart := time.Now()
	mapper.PreCacheMaps()
	mudlog.Info("Mapper", "status", "done", "time taken", time.Since(timeStart))

	mudlog.Info(`========================`)

	// Normal boot only: rebuild the user index and load the round count from
	// disk. A copyover restart carries the live user index + round count in the
	// state pipe, so doing this here would clobber it.
	if !isCopyover {
		// Create the user index
		idx := users.NewUserIndex()
		if !idx.Exists() {
			// Since it doesn't exist yet, that's a good indication we should do a quick format migration check
			users.DoUserMigrations()
		}
		idx.Create()
		idx.Rebuild()
		mudlog.Info("UserIndex", "info", "User index recreated.")

		// Chunk 0.3b: materialize synthetic playtest profiles when a run
		// manifest path is configured. Empty path is a no-op (production).
		if creds, err := playtestprofiles.MaterializeFromConfig(); err != nil {
			mudlog.Error("playtestprofiles.MaterializeFromConfig()", "error", err)
			os.Exit(1)
		} else if len(creds) > 0 {
			mudlog.Info("playtestprofiles", "materialized", len(creds))
		}

		// Load the round count from the file
		if util.LoadRoundCount(c.FilePaths.DataFiles.String()+`/`+util.RoundCountFilename) == util.RoundCountMinimum {
			gametime.SetToDay(-3)
		}
	}

	// Copyover restart: restore live state (connections, users, round count) from
	// the pipe. A restore failure is fatal — the old process is already gone.
	if isCopyover {
		if err := copyover.Restore(flags.CopyoverFd()); err != nil {
			mudlog.Error("copyover.Restore()", "error", err)
			os.Exit(1)
		}
		mudlog.Info("Copyover", "status", "state restored")
	}

	gametime.GetZodiac(1) // The first time this is called it randomizes all zodiacs

	mudlog.Info(`========================`)

	// Trigger the load plugins event
	plugins.Load(
		configs.GetFilePathsConfig().DataFiles.String(),
	)

	web.SetWebPlugin(plugins.GetPluginRegistry())

	// Audit command registry parity between user and mob command sets.
	// Logs warnings for any unexpected gaps (i.e. commands present on one side
	// but absent on the other that aren't in the intentional allowlists).
	actions.AuditCommandParity(
		usercommands.GetAllUserCommands(),
		mobcommands.GetAllMobCommands(),
	)

	//
	// Capture OS signals to gracefully shutdown the server
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// for testing purposes, enable event debugging
	//events.SetDebug(true)

	//
	// Spin up server listeners
	//

	// Set the server to be alive
	serverAlive.Store(true)

	// Copyover: install the SIGUSR1 handler (Unix) and let the `copyover` command
	// trigger a live restart.
	startCopyoverSignalHandler()
	usercommands.SetCopyoverFunc(triggerCopyover)

	mudlog.Info(`========================`)
	web.Listen(&wg, HandleWebSocketConnection)

	allServerListeners := make([]net.Listener, 0, len(c.Network.TelnetPort))
	for _, port := range c.Network.TelnetPort {
		if p, err := strconv.Atoi(port); err == nil {
			if s := TelnetListenOnPort(``, p, &wg, int(c.Network.MaxTelnetConnections)); s != nil {
				allServerListeners = append(allServerListeners, s)
			}
		}
	}

	// Start AI port listener if configured
	if c.Network.AIPort > 0 {
		if s := TelnetListenOnPort(``, int(c.Network.AIPort), &wg, int(c.Network.MaxTelnetConnections), connections.ConnAI); s != nil {
			allServerListeners = append(allServerListeners, s)
		}
	}

	if c.Network.LocalPort > 0 {
		TelnetListenOnPort(`127.0.0.1`, int(c.Network.LocalPort), &wg, 0)
	}

	go worldManager.InputWorker(workerShutdownChan, &wg)
	go worldManager.MainWorker(workerShutdownChan, &wg)

	// Copyover: re-drive every logged-in connection that survived the restart,
	// then announce completion. (No-op on a normal boot.)
	if isCopyover {
		for _, connId := range connections.GetAllConnectionIds() {
			cd := connections.Get(connId)
			if cd == nil || cd.State() != connections.LoggedIn {
				continue
			}
			u := users.GetByConnectionId(connId)
			if u == nil {
				continue
			}
			wg.Add(1)
			go resumeRestoredConnection(cd, u, &wg)
		}
		connections.Broadcast([]byte("\r\nCopyover complete.\r\n"))
		mudlog.Info("Copyover", "status", "complete")
	}

	// Hourly economy-health snapshot capture. Runs while the server is
	// up; uses workerShutdownChan to halt cleanly. Pruning runs once
	// per day.
	go func() {
		defer func() {
			if r := recover(); r != nil {
				mudlog.Error("PANIC", "where", "economy_snapshot_ticker", "error", r)
			}
		}()
		b := configs.GetBalanceConfig()
		hours := int(b.EconomySnapshotIntervalHours)
		if hours <= 0 {
			hours = 1
		}
		ticker := time.NewTicker(time.Duration(hours) * time.Hour)
		defer ticker.Stop()
		pruneTicker := time.NewTicker(24 * time.Hour)
		defer pruneTicker.Stop()
		for {
			select {
			case <-workerShutdownChan:
				return
			case <-ticker.C:
				snap := health.CaptureSnapshot()
				if err := health.WriteSnapshot(snap); err != nil {
					mudlog.Error("economy snapshot write", "error", err)
				}
			case <-pruneTicker.C:
				retention := int(configs.GetBalanceConfig().EconomySnapshotRetentionDays)
				if _, err := health.PruneSnapshots(retention); err != nil {
					mudlog.Error("economy snapshot prune", "error", err)
				}
			}
		}
	}()

	// Bauble catalog sweep: once now, then every Balance.BaubleSweepHours,
	// prune the records no item points at any more (internal/baubles/sweep.go).
	registerBaubleSweepSources()
	baubles.StartSweeper()

	mudlog.Info("Server Ready", "Time Taken", time.Since(serverStartTime))

	// block until a signal comes in
	<-sigChan

	// The goodbye, drawn for each player's screen (a phone gets the
	// words-only form), sent now: connections.Cleanup below closes them.
	for _, u := range users.GetAllActiveUsers() {
		tplTxt, err := templates.Process("goodbye", nil, u.UserId)
		if err != nil {
			mudlog.Error("Template Error", "error", err)
			continue
		}
		connections.SendTo([]byte(templates.AnsiParse(tplTxt)), u.ConnectionId())
	}

	serverAlive.Store(false) // immediately stop processing incoming connections

	util.SaveRoundCount(c.FilePaths.DataFiles.String() + `/` + util.RoundCountFilename)

	// some last minute stats reporting
	totalConnections, totalDisconnections := connections.Stats()
	mudlog.Info(
		"Stopping server",
		"LifetimeConnections", totalConnections,
		"LifetimeDisconnects", totalDisconnections,
		"ActiveConnections", totalConnections-totalDisconnections,
	)

	// Stop the bauble sweeper before anything below tears the world down or
	// rewrites save files: a sweep in progress finishes its writes first,
	// and none can start against a half-closed world. Not under the mud lock
	// (a sweep in progress may be waiting on it).
	baubles.StopSweeper()

	// cleanup all connections
	connections.Cleanup()

	for _, s := range allServerListeners {
		s.Close()
	}

	web.Shutdown()

	// Final plugin save before shutting down
	if err := plugins.Save(); err != nil {
		mudlog.Error("shutdown", "action", "plugins.Save", "error", err)
	}

	// Final throughput saves before shutting down
	forager.SaveAllThroughputs()
	caravan.SaveAllThroughputs()
	warehouse.SaveAll()
	baubles.SaveAll()         // retries any catalog write that failed; the rest is already on disk
	apiframework.SaveBudget() // the server key's day's spending, shared by every feature

	// Just a goroutine that spins its wheels until the program shuts down")
	go func() {
		defer func() {
			if r := recover(); r != nil {
				mudlog.Error("PANIC", "error", r)
				s := string(debug.Stack())
				for str := range strings.SplitSeq(s, "\n") {
					mudlog.Error("PANIC", "stack", str)
				}
			}
		}()
		for {
			mudlog.Warn("Waiting on workers")
			// sleep for 3 seconds
			time.Sleep(time.Duration(3) * time.Second)
		}
	}()

	// Close the channel, signalling to the worker threads to shutdown.
	close(workerShutdownChan)

	// Wait for all workers to finish their tasks.
	// Otherwise we end up getting flushed file saves incomplete.
	wg.Wait()

	// Give it a second to disaptch any final messages in the event queue
	// Example: discord server shutdown
	time.Sleep(1 * time.Second)
}

// sendPromptFromConnection draws a prompt body (CommandPromptBody, built
// under the world read lock) over the prompt on screen, clearing every row
// it fills (#922). A web client takes it with its tags; telnet parsed. Sent
// outside the world lock: the write may block on a slow client.
func sendPromptFromConnection(connId connections.ConnectionId, body string) {
	sent := body
	if !connections.IsWebsocket(connId) {
		sent = templates.AnsiParse(body)
	}
	users.SendCommandPrompt(connId, body, sent)
}

func handleTelnetConnection(connDetails *connections.ConnectionDetails, wg *sync.WaitGroup) {
	defer func() {
		// This goroutine processes untrusted network input through the whole
		// telnet/login/ANSI handler chain. Without recovery, a panic anywhere in
		// that chain (e.g. the unchecked *PromptHandlerState assertion in
		// inputhandlers/login_prompt_handler.go) killed the entire process
		// rather than the one bad connection.
		if r := recover(); r != nil {
			mudlog.Error("Telnet",
				"error", "panic in connection handler",
				"connectionID", connDetails.ConnectionId(),
				"panic", r,
				"stack", string(debug.Stack()))

			// Tear the connection down the same way the normal error path does.
			connections.Remove(connDetails.ConnectionId())
		}
		wg.Done()
	}()

	mudlog.Info("New Connection", "connectionID", connDetails.ConnectionId(), "remoteAddr", connDetails.RemoteAddr().String())

	// Setup shared state map for this connection's handlers
	// Needs to be created BEFORE the first handler call
	var sharedState map[string]any = make(map[string]any)

	// Add starting handlers

	// Special escape handlers
	connDetails.AddInputHandler("TelnetIACHandler", inputhandlers.TelnetIACHandler)
	connDetails.AddInputHandler("AnsiHandler", inputhandlers.AnsiHandler)
	// Consider a macro handler at this point?
	// Text Processing
	connDetails.AddInputHandler("CleanserInputHandler", inputhandlers.CleanserInputHandler)

	loginHandler := inputhandlers.GetLoginPromptHandler()           // Get the configured handler func
	connDetails.AddInputHandler("LoginPromptHandler", loginHandler) // Add it with a unique name

	// Turn off "line at a time", send chars as typed
	connections.SendTo(
		term.TelnetWILL(term.TELNET_OPT_SUP_GO_AHD),
		connDetails.ConnectionId(),
	)
	// Tell the client we expect chars as they are typed
	connections.SendTo(
		term.TelnetWONT(term.TELNET_OPT_LINE_MODE),
		connDetails.ConnectionId(),
	)

	// Tell the client we intend to echo back what they type
	// So they shouldn't locally echo it

	connections.SendTo(
		term.TelnetWILL(term.TELNET_OPT_ECHO),
		connDetails.ConnectionId(),
	)
	// Request that the client report window size changes as they happen
	connections.SendTo(
		term.TelnetDO(term.TELNET_OPT_NAWS),
		connDetails.ConnectionId(),
	)

	// Ask for the terminal type, so a client can declare a screen reader
	// through MTTS before login (internal/inputhandlers/term_iac.go).
	connections.SendTo(
		term.TelnetDO(term.TELNET_OPT_TERM_TYPE),
		connDetails.ConnectionId(),
	)

	// Send request to change charset
	connections.SendTo(
		term.TelnetRequestChangeCharset.BytesWithPayload(nil),
		connDetails.ConnectionId(),
	)

	// Send request to enable MSP
	connections.SendTo(
		term.MspEnable.BytesWithPayload(nil),
		connDetails.ConnectionId(),
	)

	// Offer MSSP (server status protocol) so crawlers can read our stats.
	if bool(configs.GetServerConfig().MSSP.Enabled) {
		connections.SendTo(
			term.MsspEnable.BytesWithPayload(nil),
			connDetails.ConnectionId(),
		)
	}

	connections.SendTo(
		term.TelnetSuppressGoAhead.BytesWithPayload(nil),
		connDetails.ConnectionId(),
	)

	clientSetupCommands := "" + //term.AnsiAltModeStart.String() + // alternative mode (No scrollback)
		//term.AnsiCursorHide.String() + // Hide Cursor (Because we will manually echo back)
		//term.AnsiCharSetUTF8.String() + // UTF8 mode
		//term.AnsiReportMouseClick.String() + // Request client to capture and report mouse clicks
		term.AnsiRequestResolution.String() // Request resolution
		//""

	connections.SendTo(
		[]byte(clientSetupCommands),
		connDetails.ConnectionId(),
	)

	plugins.OnNetConnect(connDetails)

	// an input buffer for reading data sent over the network
	inputBuffer := make([]byte, connections.ReadBufferSize)

	// Describes whatever the client sent us
	clientInput := &connections.ClientInput{
		ConnectionId: connDetails.ConnectionId(),
		DataIn:       []byte{},
		Buffer:       make([]byte, 0, connections.ReadBufferSize), // DataIn is appended to this buffer after processing
		EnterPressed: false,
		Clipboard:    []byte{},
		History:      connections.InputHistory{},
	}

	if audioConfig := audio.GetFile(`intro`); audioConfig.FilePath != `` {
		v := 100
		if audioConfig.Volume > 0 && audioConfig.Volume <= 100 {
			v = audioConfig.Volume
		}
		connections.SendTo(
			term.MspCommand.BytesWithPayload([]byte("!!MUSIC("+audioConfig.FilePath+" V="+strconv.Itoa(v)+" L=-1 C=1)")),
			clientInput.ConnectionId,
		)
	}

	// --- Send Initial Welcome/Splash ---
	// (This part was mostly correct before)
	// Telnet gets the art splash because its MTTS screen reader answer arrives only after the splash has gone out.
	splashTxt, _ := templates.Process("login/connect-splash", nil)
	connections.SendTo([]byte(templates.AnsiParse(splashTxt)), connDetails.ConnectionId())

	// Show AI port notice if this is an AI connection
	if connDetails.ConnType() == connections.ConnAI {
		connections.SendTo([]byte("\r\nThis port is for AI clients. Human players, please connect on port 33333.\r\n\r\n"), connDetails.ConnectionId())
	}

	// --- Trigger the Prompt Handler to initialize state and send the FIRST prompt ---
	// Create a dummy input that signifies "start the process" but has no actual user data/control codes.
	initialTriggerInput := &connections.ClientInput{
		ConnectionId: connDetails.ConnectionId(),
		// Ensure flags like EnterPressed are false
	}
	// Call the handler function directly ONCE.
	// This executes the `!ok` block inside the handler, which:
	// 1. Creates the PromptHandlerState in sharedState.
	// 2. Calls advanceAndSendPromptCustom -> sendPromptFunc for the *first* step (username).
	// 3. Returns false (which we ignore here, as we aren't in the main loop yet).
	loginHandler(initialTriggerInput, sharedState)

	var userObject *users.UserRecord
	var sug suggestions.Suggestions
	c := configs.GetConfig()

	for {

		clientInput.EnterPressed = false // Default state is always false
		clientInput.TabPressed = false   // Default state is always false
		clientInput.BSPressed = false    // Default state is always false

		n, err := connDetails.Read(inputBuffer)
		if err != nil {

			// If failed to read from the connection, switch to zombie state
			if userObject != nil {

				userObject.AddConnectionEvent(`conn`, `Disconnected`)

				if c.Network.ZombieSeconds > 0 {

					connDetails.SetState(connections.Zombie)
					worldManager.SendSetZombie(userObject.UserId, true)

				} else {

					worldManager.SendLeaveWorld(userObject.UserId)
					worldManager.SendLogoutConnectionId(connDetails.ConnectionId())

				}

			}

			mudlog.Warn("Telnet", "connectionID", connDetails.ConnectionId(), "error", err)

			connections.Remove(connDetails.ConnectionId())

			break
		}

		if connDetails.InputDisabled() {
			continue
		}

		clientInput.DataIn = inputBuffer[:n]
		// Input handler processes any special commands, transforms input, sets flags from input, etc
		okContinue, lastHandlerName, err := connDetails.HandleInput(clientInput, sharedState)
		// Was there an error? If so, we should probably just stop processing input
		if err != nil {
			mudlog.Warn("InputHandler Error", "handler", lastHandlerName, "error", err)
			// Decide if disconnect is needed based on error type
			continue
		}

		// If a handler aborted processing, just keep track of where we are so
		// far and jump back to waiting.
		if !okContinue {

			// if no user signed in, loop back
			if userObject == nil {
				continue
			}

			_, suggested := userObject.GetUnsentText()

			redrawPrompt := false

			if clientInput.TabPressed {

				if sug.Count() < 1 {
					sug.Set(worldManager.GetAutoComplete(userObject.UserId, string(clientInput.Buffer)))
				}

				if sug.Count() > 0 {
					suggested = sug.Next()
					userObject.SetUnsentText(string(clientInput.Buffer), suggested)
					redrawPrompt = true
				}

			} else if clientInput.BSPressed {
				// If a suggestion is pending, remove it
				// otherwise just do a normal backspace operation
				userObject.SetUnsentText(string(clientInput.Buffer), ``)
				if suggested != `` {
					suggested = ``
					sug.Clear()
					redrawPrompt = true
				}

			} else {

				if suggested != `` {

					// If they hit space, accept the suggestion
					if len(clientInput.Buffer) > 0 && clientInput.Buffer[len(clientInput.Buffer)-1] == term.ASCII_SPACE {
						clientInput.Buffer = append(clientInput.Buffer[0:len(clientInput.Buffer)-1], []byte(suggested)...)
						clientInput.Buffer = append(clientInput.Buffer[0:len(clientInput.Buffer)], []byte(` `)...)
						redrawPrompt = true
						userObject.SetUnsentText(string(clientInput.Buffer), ``)
						sug.Clear()
					} else {
						suggested = ``
						sug.Clear()
						// Otherwise, just keep the suggestion
						userObject.SetUnsentText(string(clientInput.Buffer), suggested)
						redrawPrompt = true
					}
				}

				userObject.SetUnsentText(string(clientInput.Buffer), suggested)
			}

			if redrawPrompt {
				// CommandPromptBody walks shared game state (prompt tokens reach
				// rooms.LoadRoom, which reads AND writes the room manager's
				// plain maps). This runs on the connection goroutine, so it must
				// be read-locked against MainWorker's tick.
				// NOTE: the lock is deliberately released before SendTo — SendTo
				// does a blocking network write, and holding a world lock across
				// it would let one stalled client freeze the game loop.
				util.RLockMud()
				pTxt := userObject.CommandPromptBody()
				util.RUnlockMud()
				sendPromptFromConnection(clientInput.ConnectionId, pTxt)
			}

			continue
		}

		// The prompt handler returns 'true' from its HandleInput func only when
		// the entire sequence is complete *and* successful (e.g., login or creation ok).
		// If it returns true, it means we should proceed to the logged-in state.
		if okContinue && lastHandlerName == "LoginPromptHandler" {

			// Prompt sequence finished successfully

			// Stop intro music if playing
			connections.SendTo(
				term.MspCommand.BytesWithPayload([]byte("!!MUSIC(Off)")),
				clientInput.ConnectionId,
			)

			// Retrieve the UserObject stored by the completion function
			if uo, exists := sharedState["UserObject"]; exists {
				var ok bool
				userObject, ok = uo.(*users.UserRecord)
				if !ok {
					mudlog.Error("UserObject type assertion failed", "connectionId", clientInput.ConnectionId)
					connections.Remove(clientInput.ConnectionId)
					break
				}
				// Remove it from shared state if no longer needed there
				delete(sharedState, "UserObject")
			} else {
				// This shouldn't happen if the completion function worked correctly
				mudlog.Error("Login process completed but UserObject not found in sharedState", "connectionId", clientInput.ConnectionId)
				connections.Remove(clientInput.ConnectionId) // Disconnect problematic connection
				break                                        // Exit the read loop for this connection
			}

			// Warn about AI/human port mismatch
			if connDetails.ConnType() == connections.ConnAI && !userObject.IsAI {
				connections.SendTo([]byte("\r\nWarning: This account is not flagged as AI but connected on the AI port.\r\n"), connDetails.ConnectionId())
			} else if connDetails.ConnType() == connections.ConnHuman && userObject.IsAI {
				connections.SendTo([]byte("\r\nWarning: This AI account is connected on the human port. Please use the AI port.\r\n"), connDetails.ConnectionId())
			}

			// Remove the prompt handler (it signaled completion by returning true)
			connDetails.RemoveInputHandler("LoginPromptHandler")
			// Replace it with a regular echo handler.
			connDetails.AddInputHandler("EchoInputHandler", inputhandlers.EchoInputHandler)
			// Add admin command handler
			connDetails.AddInputHandler("HistoryInputHandler", inputhandlers.HistoryInputHandler) // Put history tracking after login handling, since login handling aborts input until complete

			if userObject.Role == users.RoleAdmin {
				connDetails.AddInputHandler("SystemCommandInputHandler", inputhandlers.SystemCommandInputHandler)
			}

			// Add a signal handler (shortcut ctrl combos) after the AnsiHandler
			// This captures signals and replaces user input so should happen after AnsiHandler to ensure it happens before other processes.
			connDetails.AddInputHandler("SignalHandler", inputhandlers.SignalHandler, "AnsiHandler")

			connDetails.SetState(connections.LoggedIn)

			worldManager.SendEnterWorld(userObject.UserId, userObject.Character.RoomId)

			clientInput.Reset()
			continue
		}

		// If okContinue is false OR the last handler was *not* the prompt handler,
		// it means either an error occurred (handled above), a handler aborted (like IAC/ANSI),
		// or the prompt handler is still waiting for input for the current/next step.
		// The existing logic for handling Tab/Backspace suggestions AFTER the input handlers run
		// might need slight adjustment depending on exactly how you want suggestions during prompts.
		// For simplicity, you might disable suggestions during the prompt sequence.
		if !okContinue {
			if userObject == nil {
				continue
			}
		}

		// If they have pressed enter (submitted their input), and nothing else has handled/aborted
		if clientInput.EnterPressed {

			// AI rate limiting: the AI port's per-round command budget, shared
			// with GMCP Char.Action.Try (see ConnectionDetails.AIRateLimited).
			if connDetails.AIRateLimited() {
				clientInput.Reset()
				if userObject != nil {
					userObject.SetUnsentText(``, ``)
				}
				continue
			}

			// Update config after enter presses
			// No need to update it every loop
			c = configs.GetConfig()

			// Every line goes to the world, however fast it came: the world
			// runs one per player per tick and holds the rest in the
			// player's pending inputs (Network.MaxPendingInputs), which
			// refuses past its cap. Lines inside TurnMs were once dropped
			// here without a word.
			_, suggested := userObject.GetUnsentText()

			if len(suggested) > 0 {
				// solidify it in the render for UX reasons

				clientInput.Buffer = append(clientInput.Buffer, []byte(suggested)...)
				sug.Clear()
				userObject.SetUnsentText(string(clientInput.Buffer), ``)

				// Read-locked for the same reason as the redraw above; the
				// lock is released before the blocking SendTo.
				util.RLockMud()
				pTxt := userObject.CommandPromptBody()
				util.RUnlockMud()

				sendPromptFromConnection(clientInput.ConnectionId, pTxt)

			}

			wi := WorldInput{
				FromId:    userObject.UserId,
				InputText: string(clientInput.Buffer),
			}

			// Buffer should be processed as an in-game command
			worldManager.SendInput(wi)
			// Reset the buffer for future commands.
			clientInput.Reset()

			// Capturing and resetting the unsent text is purely to allow us to
			// Keep updating the prompt without losing the typed in text.
			userObject.SetUnsentText(``, ``)

			time.Sleep(time.Duration(10) * time.Millisecond)
			//	time.Sleep(time.Duration(util.TurnMs) * time.Millisecond)
		}

	}

}

// resumeRestoredConnection re-drives the I/O loop for a telnet connection that
// survived a copyover. The user is already logged in (restored from the state
// pipe), so it wires the post-login input handlers, re-enters the world, and
// runs the same read/handle/dispatch loop a normal connection uses.
func resumeRestoredConnection(connDetails *connections.ConnectionDetails, userObject *users.UserRecord, wg *sync.WaitGroup) {
	defer func() {
		// Same exposure as handleTelnetConnection: this drives the identical
		// I/O loop for connections restored across a copyover.
		if r := recover(); r != nil {
			mudlog.Error("Copyover",
				"error", "panic in resumed connection handler",
				"connectionID", connDetails.ConnectionId(),
				"userId", userObject.UserId,
				"panic", r,
				"stack", string(debug.Stack()))

			connections.Remove(connDetails.ConnectionId())
		}
		wg.Done()
	}()

	mudlog.Info("Copyover", "resuming connection", connDetails.ConnectionId(), "userId", userObject.UserId)

	var sharedState map[string]any = make(map[string]any)

	connDetails.AddInputHandler("TelnetIACHandler", inputhandlers.TelnetIACHandler)
	connDetails.AddInputHandler("AnsiHandler", inputhandlers.AnsiHandler)
	connDetails.AddInputHandler("CleanserInputHandler", inputhandlers.CleanserInputHandler)
	connDetails.AddInputHandler("EchoInputHandler", inputhandlers.EchoInputHandler)
	connDetails.AddInputHandler("HistoryInputHandler", inputhandlers.HistoryInputHandler)

	if userObject.Role == users.RoleAdmin {
		connDetails.AddInputHandler("SystemCommandInputHandler", inputhandlers.SystemCommandInputHandler)
	}

	connDetails.AddInputHandler("SignalHandler", inputhandlers.SignalHandler, "AnsiHandler")

	worldManager.SendEnterWorld(userObject.UserId, userObject.Character.RoomId)

	inputBuffer := make([]byte, connections.ReadBufferSize)
	clientInput := &connections.ClientInput{
		ConnectionId: connDetails.ConnectionId(),
		DataIn:       []byte{},
		Buffer:       make([]byte, 0, connections.ReadBufferSize),
		EnterPressed: false,
		Clipboard:    []byte{},
		History:      connections.InputHistory{},
	}

	var sug suggestions.Suggestions
	c := configs.GetConfig()

	for {
		clientInput.EnterPressed = false
		clientInput.TabPressed = false
		clientInput.BSPressed = false

		n, err := connDetails.Read(inputBuffer)
		if err != nil {
			userObject.AddConnectionEvent(`conn`, `Disconnected`)

			if c.Network.ZombieSeconds > 0 {
				connDetails.SetState(connections.Zombie)
				worldManager.SendSetZombie(userObject.UserId, true)
			} else {
				worldManager.SendLeaveWorld(userObject.UserId)
				worldManager.SendLogoutConnectionId(connDetails.ConnectionId())
			}

			mudlog.Warn("Telnet", "connectionID", connDetails.ConnectionId(), "error", err)
			connections.Remove(connDetails.ConnectionId())
			break
		}

		if connDetails.InputDisabled() {
			continue
		}

		clientInput.DataIn = inputBuffer[:n]
		okContinue, lastHandlerName, err := connDetails.HandleInput(clientInput, sharedState)
		if err != nil {
			mudlog.Warn("InputHandler Error", "handler", lastHandlerName, "error", err)
			continue
		}

		if !okContinue {
			_, suggested := userObject.GetUnsentText()

			redrawPrompt := false

			if clientInput.TabPressed {
				if sug.Count() < 1 {
					sug.Set(worldManager.GetAutoComplete(userObject.UserId, string(clientInput.Buffer)))
				}
				if sug.Count() > 0 {
					suggested = sug.Next()
					userObject.SetUnsentText(string(clientInput.Buffer), suggested)
					redrawPrompt = true
				}
			} else if clientInput.BSPressed {
				userObject.SetUnsentText(string(clientInput.Buffer), ``)
				if suggested != `` {
					suggested = ``
					sug.Clear()
					redrawPrompt = true
				}
			} else {
				if suggested != `` {
					if len(clientInput.Buffer) > 0 && clientInput.Buffer[len(clientInput.Buffer)-1] == term.ASCII_SPACE {
						clientInput.Buffer = append(clientInput.Buffer[0:len(clientInput.Buffer)-1], []byte(suggested)...)
						clientInput.Buffer = append(clientInput.Buffer[0:len(clientInput.Buffer)], []byte(` `)...)
						redrawPrompt = true
						userObject.SetUnsentText(string(clientInput.Buffer), ``)
						sug.Clear()
					} else {
						suggested = ``
						sug.Clear()
						userObject.SetUnsentText(string(clientInput.Buffer), suggested)
						redrawPrompt = true
					}
				}
				userObject.SetUnsentText(string(clientInput.Buffer), suggested)
			}

			if redrawPrompt {
				// Read-locked against the world tick; released before SendTo.
				util.RLockMud()
				pTxt := userObject.CommandPromptBody()
				util.RUnlockMud()
				sendPromptFromConnection(clientInput.ConnectionId, pTxt)
			}

			continue
		}

		if clientInput.EnterPressed {
			// The same AI per-round budget as handleTelnetConnection: a
			// connection restored across a copyover keeps its port's type.
			if connDetails.AIRateLimited() {
				clientInput.Reset()
				userObject.SetUnsentText(``, ``)
				continue
			}

			c = configs.GetConfig()

			// As handleTelnetConnection: every line goes to the world, which
			// paces and caps it (Network.MaxPendingInputs).
			_, suggested := userObject.GetUnsentText()
			if len(suggested) > 0 {
				clientInput.Buffer = append(clientInput.Buffer, []byte(suggested)...)
				sug.Clear()
				userObject.SetUnsentText(string(clientInput.Buffer), ``)
				// Read-locked against the world tick; released before SendTo.
				util.RLockMud()
				pTxt := userObject.CommandPromptBody()
				util.RUnlockMud()
				sendPromptFromConnection(clientInput.ConnectionId, pTxt)
			}

			wi := WorldInput{
				FromId:    userObject.UserId,
				InputText: string(clientInput.Buffer),
			}
			worldManager.SendInput(wi)
			clientInput.Reset()
			userObject.SetUnsentText(``, ``)

			time.Sleep(time.Duration(10) * time.Millisecond)
		}
	}
}

// countLineFrame advances a websocket connection's line count for a text
// frame. The web client counts the same frames (every string it sends: its
// lines and the copyover token), and Char.Input.Done carries the count back so
// the phone keyboard can wait for its own line without the line's text ever
// being sent back (plan 6, R7). Binary frames are the client's GMCP.
func countLineFrame(msgType int, seq uint64) uint64 {
	if msgType == websocket.TextMessage {
		return seq + 1
	}
	return seq
}

// HandleWebSocketConnection drives one upgraded websocket.
//
// clientIP is the proxy-resolved source address from web.ResolveClientIP. The
// websocket's own RemoteAddr() is the TCP peer of the HTTP upgrade, which
// behind a reverse proxy is the proxy itself — recording only that is what made
// IP bans inert for every web-client player.
//
// reportedCols is the raw cols value of the websocket address: the web
// client's column count, which draws the connect splash to the reader's
// width before its Client.Display report can arrive. A missing or bad value
// leaves the connection at the default 80.
//
// reportedSR is the raw sr value of the address (/ws?sr=1): "1" means the
// player asked for screen reader mode, so the connect splash is words only.
func HandleWebSocketConnection(conn *websocket.Conn, clientIP string, reportedCols string, reportedSR string) {

	var userObject *users.UserRecord
	connDetails := connections.Add(nil, conn)
	connDetails.SetClientIP(clientIP)

	defer func() {
		// This goroutine processes untrusted network input through the whole
		// login/handler chain; a panic here must kill the one connection, not
		// the process. Mirrors the telnet handler's recovery.
		if r := recover(); r != nil {
			mudlog.Error("PANIC",
				"where", "HandleWebSocketConnection",
				"connectionID", connDetails.ConnectionId(),
				"error", r,
				"stack", string(debug.Stack()))
		}

		// Runs on every exit path. A connection that dies during login never
		// leaves Login state, and Broadcast skips Login connections, so no
		// later write failure will ever reap it — before this defer, every
		// visitor who closed the tab mid-signup (or any bot that hit /ws and
		// hung up) permanently consumed a slot against MaxHumanConnections.
		//
		// Often a second Remove() for the same id: the logged-in paths already
		// tear down via SendLogoutConnectionId/zombie handling, and several
		// early returns below call Remove directly. Remove() is idempotent —
		// it only acts when the id is still in the registry map, and deletes
		// the entry as it does so.
		connections.Remove(connDetails.ConnectionId())

		// Output queued before the close (a quit or kick goodbye, a login
		// refusal) is still being written by the connection's writer, which
		// closes the socket itself once drained. web.go's /ws handler closes
		// the socket as soon as this function returns, so wait for the writer
		// first or that close cuts the goodbye off. Bounded, and on this
		// connection's own goroutine, never the game loop.
		if !connDetails.WaitWriter(connections.WriterDrainTimeout) {
			mudlog.Warn("WS Close", "connectionId", connDetails.ConnectionId(),
				"error", "writer still draining; closing the socket anyway",
				"waited", connections.WriterDrainTimeout)
		}
	}()

	// Setup shared state map for this connection's handlers
	// Needs to be created BEFORE the first handler call
	var sharedState map[string]any = make(map[string]any)

	// Websocket clients send GMCP as binary IAC frames (e.g. the web automation
	// panel's Char.Automation.Set/Remove). Without the IAC handler in the chain
	// those frames fall through to the command parser as text. TelnetIACHandler
	// passes non-IAC input through untouched, so normal commands are unaffected.
	// (The telnet connection path registers this handler too.)
	connDetails.AddInputHandler("TelnetIACHandler", inputhandlers.TelnetIACHandler)
	connDetails.AddInputHandler("WebsocketCleanserHandler", inputhandlers.WebsocketCleanserHandler)

	loginHandler := inputhandlers.GetLoginPromptHandler()           // Get the configured handler func
	connDetails.AddInputHandler("LoginPromptHandler", loginHandler) // Add it with a unique name

	// Describes whatever the client sent us
	clientInput := &connections.ClientInput{
		ConnectionId: connDetails.ConnectionId(),
		DataIn:       []byte{},
		Buffer:       make([]byte, 0, connections.ReadBufferSize), // DataIn is appended to this buffer after processing
		EnterPressed: false,
		Clipboard:    []byte{},
		History:      connections.InputHistory{},
	}

	connections.SendTo(
		[]byte("!!SOUND(Off U="+configs.GetConfig().FilePaths.WebCDNLocation.String()+")"),
		clientInput.ConnectionId,
	)

	plugins.OnNetConnect(connDetails)

	if audioConfig := audio.GetFile(`intro`); audioConfig.FilePath != `` {
		v := 100
		if audioConfig.Volume > 0 && audioConfig.Volume <= 100 {
			v = audioConfig.Volume
		}
		connections.SendTo(
			[]byte("!!MUSIC("+audioConfig.FilePath+" V="+strconv.Itoa(v)+" L=-1 C=1)"),
			clientInput.ConnectionId,
		)
	}

	// --- Send Initial Welcome/Splash ---
	// The splash goes out before the client's Client.Display report can
	// arrive, so the width comes from the websocket address (/ws?cols=57),
	// validated and clamped as Client.Display is. There is no user to measure
	// for yet, so it is drawn for the width: the widest form that fits.
	splashWidth := users.StoreAddressCols(connDetails.ConnectionId(), reportedCols)
	// A screen reader gets its own splash (connect-splash.screenreader.template):
	// no art, no rule of = signs, no spaced-out title, all of which a screen
	// reader reads symbol by symbol or letter by letter.
	var splashTxt string
	if users.StoreAddressScreenReader(connDetails.ConnectionId(), reportedSR) {
		splashTxt, _ = templates.ProcessForWidth("login/connect-splash", nil, true, splashWidth)
	} else {
		splashTxt, _ = templates.ProcessAtWidth("login/connect-splash", nil, splashWidth)
	}
	connections.SendTo([]byte(templates.AnsiParse(splashTxt)), connDetails.ConnectionId())

	// --- Trigger the Prompt Handler to initialize state and send the FIRST prompt ---
	// Create a dummy input that signifies "start the process" but has no actual user data/control codes.
	initialTriggerInput := &connections.ClientInput{
		ConnectionId: connDetails.ConnectionId(),
		// Ensure flags like EnterPressed are false
	}
	// Call the handler function directly ONCE.
	// This executes the `!ok` block inside the handler, which:
	// 1. Creates the PromptHandlerState in sharedState.
	// 2. Calls advanceAndSendPromptCustom -> sendPromptFunc for the *first* step (username).
	// 3. Returns false (which we ignore here, as we aren't in the main loop yet).
	loginHandler(initialTriggerInput, sharedState)

	c := configs.GetConfig()

	// The number of text frames this connection has sent (countLineFrame).
	var lineSeq uint64

	for {
		msgType, message, err := conn.ReadMessage()

		if err != nil {

			// If failed to read from the connection, switch to zombie state
			if userObject != nil {

				userObject.AddConnectionEvent(`conn`, `Disconnected`)

				if c.Network.ZombieSeconds > 0 {

					connDetails.SetState(connections.Zombie)
					worldManager.SendSetZombie(userObject.UserId, true)

				} else {

					worldManager.SendLeaveWorld(userObject.UserId)
					worldManager.SendLogoutConnectionId(connDetails.ConnectionId())

				}

			}

			// The server closing the connection itself (a refused login, a
			// kick) makes the pending read fail at once; that is not a fault.
			if connDetails.ClosedByServer() {
				mudlog.Info("WS Read", "msg", "connection closed by the server", "connectionId", connDetails.ConnectionId())
			} else {
				mudlog.Warn("WS Read", "error", err)
			}
			break
		}

		lineSeq = countLineFrame(msgType, lineSeq)

		// Copyover: a web client reconnecting after a restart sends its one-time
		// RELOGTKN as its first message. Consume it to re-attach the session and
		// skip the login prompt.
		if userObject == nil {
			if userId, ok := copyover.ConsumeReconnectToken(string(message)); ok {
				if tmpUser := users.GetByUserId(userId); tmpUser != nil {
					loggedInUser, msg, loginErr := users.CopyoverReconnectUser(tmpUser, clientInput.ConnectionId)
					if loginErr != nil {
						if len(msg) > 0 {
							connections.SendTo([]byte(msg), clientInput.ConnectionId)
						}
						connections.Remove(clientInput.ConnectionId)
						return
					}
					if len(msg) > 0 {
						connections.SendTo([]byte(msg), clientInput.ConnectionId)
					}
					userObject = loggedInUser
					connDetails.RemoveInputHandler("LoginPromptHandler")
					connDetails.AddInputHandler("EchoInputHandler", inputhandlers.EchoInputHandler)
					connDetails.AddInputHandler("HistoryInputHandler", inputhandlers.HistoryInputHandler)
					if userObject.Role == users.RoleAdmin {
						connDetails.AddInputHandler("SystemCommandInputHandler", inputhandlers.SystemCommandInputHandler)
					}
					connDetails.AddInputHandler("SignalHandler", inputhandlers.SignalHandler, "AnsiHandler")
					connDetails.SetState(connections.LoggedIn)
					worldManager.SendEnterWorld(userObject.UserId, userObject.Character.RoomId)
					mudlog.Info("WebSocket copyover reconnect", "username", userObject.Username, "connectionId", clientInput.ConnectionId)
					clientInput.Reset()
					continue
				}
				// Token valid but user not in memory; fall through to normal login.
			}
		}

		clientInput.DataIn = message
		clientInput.Buffer = message
		clientInput.EnterPressed = true

		// Input handler processes any special commands, transforms input, sets flags from input, etc
		okContinue, lastHandlerName, err := connDetails.HandleInput(clientInput, sharedState)
		// Was there an error? If so, we should probably just stop processing input
		if err != nil {
			mudlog.Warn("InputHandler Error", "handler", lastHandlerName, "error", err)
			// Decide if disconnect is needed based on error type
			continue
		}

		// If okContinue is false OR the last handler was *not* the prompt handler,
		// it means either an error occurred (handled above), a handler aborted (like IAC/ANSI),
		// or the prompt handler is still waiting for input for the current/next step.
		// The existing logic for handling Tab/Backspace suggestions AFTER the input handlers run
		// might need slight adjustment depending on exactly how you want suggestions during prompts.
		// For simplicity, you might disable suggestions during the prompt sequence.
		if !okContinue {
			continue
		}

		// The prompt handler returns 'true' from its HandleInput func only when
		// the entire sequence is complete *and* successful (e.g., login or creation ok).
		// If it returns true, it means we should proceed to the logged-in state.
		if okContinue && lastHandlerName == "LoginPromptHandler" {

			// Prompt sequence finished successfully

			// Make sure web client text masking is off

			events.AddToQueue(events.WebClientCommand{
				ConnectionId: clientInput.ConnectionId,
				Text:         `TEXTMASK:false`,
			})

			// Stop intro music if playing
			connections.SendTo(
				[]byte("!!MUSIC(Off)"),
				clientInput.ConnectionId,
			)

			// Retrieve the UserObject stored by the completion function
			if uo, exists := sharedState["UserObject"]; exists {
				var ok bool
				userObject, ok = uo.(*users.UserRecord)
				if !ok {
					mudlog.Error("UserObject type assertion failed", "connectionId", clientInput.ConnectionId)
					connections.Remove(clientInput.ConnectionId)
					break
				}
				// Remove it from shared state if no longer needed there
				delete(sharedState, "UserObject")
			} else {
				// This shouldn't happen if the completion function worked correctly
				mudlog.Error("Login process completed but UserObject not found in sharedState", "connectionId", clientInput.ConnectionId)
				connections.Remove(clientInput.ConnectionId) // Disconnect problematic connection
				break                                        // Exit the read loop for this connection
			}

			// Remove the prompt handler (it signaled completion by returning true)
			connDetails.RemoveInputHandler("LoginPromptHandler")
			// Replace it with a regular echo handler.
			connDetails.AddInputHandler("EchoInputHandler", inputhandlers.EchoInputHandler)
			// Add admin command handler
			connDetails.AddInputHandler("HistoryInputHandler", inputhandlers.HistoryInputHandler) // Put history tracking after login handling, since login handling aborts input until complete

			if userObject.Role == users.RoleAdmin {
				connDetails.AddInputHandler("SystemCommandInputHandler", inputhandlers.SystemCommandInputHandler)
			}

			// Add a signal handler (shortcut ctrl combos) after the AnsiHandler
			// This captures signals and replaces user input so should happen after AnsiHandler to ensure it happens before other processes.
			connDetails.AddInputHandler("SignalHandler", inputhandlers.SignalHandler, "AnsiHandler")

			connDetails.SetState(connections.LoggedIn)

			worldManager.SendEnterWorld(userObject.UserId, userObject.Character.RoomId)

			clientInput.Reset()
			continue
		}

		wi := WorldInput{
			FromId:    userObject.UserId,
			InputText: string(clientInput.Buffer),
			Seq:       lineSeq,
		}

		// Buffer should be processed as an in-game command
		worldManager.SendInput(wi)

		c = configs.GetConfig()
	}
}

func TelnetListenOnPort(hostname string, portNum int, wg *sync.WaitGroup, maxConnections int, connType ...connections.ConnType) net.Listener {

	cType := connections.ConnHuman
	if len(connType) > 0 {
		cType = connType[0]
	}

	server, err := net.Listen("tcp", fmt.Sprintf("%s:%d", hostname, portNum))
	if err != nil {
		mudlog.Error("Error creating server", "error", err)
		return nil
	}

	// Record the bound address for the admin `server` command. Without this,
	// util.GetServerAddress() returned its "Unknown" default forever, so the
	// admin IP/Port readout was permanently wrong. Uses the actual listener
	// address rather than a public-IP lookup — the old util.GetMyIP did that by
	// calling a third-party service, and is not worth reintroducing.
	if cType == connections.ConnHuman {
		util.SetServerAddress(server.Addr().String())
	}

	// Log the listener like SSH/HTTP do, so operators get boot-time confirmation
	// a telnet port (including the AI port) is up.
	//
	// Compares cType, NOT connType: this signature takes connType as a VARIADIC
	// and resolves it into cType just above. The original June commit was
	// written against a non-variadic signature and compared connType directly,
	// which does not compile here.
	connLabel := "human"
	if cType == connections.ConnAI {
		connLabel = "AI"
	}
	mudlog.Info("Telnet", "status", "listening", "port", portNum, "type", connLabel)

	netCfg := configs.GetNetworkConfig()

	// admit takes one accepted connection past the connection limits and hands
	// it to its own handler goroutine, so the accept loop can keep accepting.
	admit := func(conn net.Conn) {
		// Enforce overall connection limit
		if maxConnections > 0 {
			if connections.ActiveConnectionCount() >= maxConnections {
				refuseConn(conn, fmt.Sprintf("\n\n\n!!! Server is full (%d connections). Try again later. !!!\n\n\n", connections.ActiveConnectionCount()))
				return
			}
		}

		// Enforce per-type connection limits
		if cType == connections.ConnAI {
			if connections.ActiveAIConnectionCount() >= int(netCfg.MaxAIConnections) {
				refuseConn(conn, "\n\n\n!!! AI connection pool is full. Try again later. !!!\n\n\n")
				return
			}
		} else {
			if int(netCfg.MaxHumanConnections) > 0 && connections.ActiveHumanConnectionCount() >= int(netCfg.MaxHumanConnections) {
				refuseConn(conn, "\n\n\n!!! Human connection pool is full. Try again later. !!!\n\n\n")
				return
			}
		}

		connDetails := connections.Add(conn, nil, cType)

		// AI connections get ANSI stripping and are tagged
		if cType == connections.ConnAI {
			connDetails.SetStripAnsi(true)
		}

		wg.Add(1)
		// hand off the connection to a handler goroutine so that we can continue handling new connections
		go handleTelnetConnection(
			connDetails,
			wg,
		)
	}

	// Start a goroutine to accept incoming connections, so that we can use a signal to stop the server
	go telnetAcceptLoop(server, admit)

	return server
}

// pauseAccepting turns new telnet connections away while a copyover runs.
// It is temporary: resumeAccepting lifts it when the copyover fails, and a
// copyover that succeeds re-execs the process, which starts unpaused.
func pauseAccepting() { acceptPaused.Store(true) }

// resumeAccepting lifts a copyover pause. Every copyover path that returns
// to the running server calls it (#670).
func resumeAccepting() { acceptPaused.Store(false) }

// copyoverRejectMessage is what a player who connects mid-copyover sees
// before the connection closes.
const copyoverRejectMessage = "\n\n\n!!! The server is restarting. Please reconnect in a moment. !!!\n\n\n"

// acceptDecision decides what the telnet accept loop does with the
// connection it just accepted. alive is serverAlive (false only at shutdown,
// for good); paused is acceptPaused (true only during a copyover). Shutdown
// ends the loop; a pause turns the connection away and keeps accepting, so a
// copyover that fails leaves the listener working (#670).
func acceptDecision(alive, paused bool) (exit, reject bool) {
	if !alive {
		return true, false
	}
	return false, paused
}

// telnetAcceptLoop accepts connections on server until shutdown, handing
// each admitted one to admit. The per-connection decision is acceptDecision;
// this loop only carries it out.
func telnetAcceptLoop(server net.Listener, admit func(net.Conn)) {
	for {
		conn, err := server.Accept()

		exit, reject := acceptDecision(serverAlive.Load(), acceptPaused.Load())
		if exit {
			if conn != nil {
				_ = conn.Close()
			}
			mudlog.Warn("Connections disabled.")
			return
		}
		if err != nil {
			mudlog.Warn("Connection error", "error", err)
			continue
		}
		if reject {
			mudlog.Info("Connection turned away during copyover", "remote", conn.RemoteAddr().String())
			refuseConn(conn, copyoverRejectMessage)
			continue
		}
		admit(conn)
	}
}

// refuseConn sends msg to a connection the server will not take and closes
// it. Both are best effort: the peer may already be gone, and there is
// nothing more to do for a connection being refused.
func refuseConn(conn net.Conn, msg string) {
	_, _ = conn.Write([]byte(msg))
	_ = conn.Close()
}

// loadAllDataFiles loads every data file. At boot a loader's panic stops the
// server. On a reload it returns the failure instead, so the reload command
// can tell the admin rather than broadcast "Done." (#375 review M4): a
// loader that panics is recovered here, and a dialogue problem is returned
// after the remaining loaders have run.
func loadAllDataFiles(isReload bool) (reloadErr error) {

	if isReload {

		defer func() {
			if r := recover(); r != nil {
				mudlog.Error("RELOAD FAILED", "err", r)
				reloadErr = fmt.Errorf("%v", r)
			}
		}()

	}

	// Load biomes before rooms since rooms reference biomes
	rooms.LoadBiomeDataFiles()
	spells.LoadSpellFiles()
	mutations.LoadMutationFiles()
	enchantments.LoadEnchantmentFiles()
	crafting.LoadRecipeFiles()
	crafting.LoadCraftingMessages()
	rooms.LoadDataFiles()
	// Town Justice 5.1: validate faction holding_cell_room references now that
	// rooms are loaded. DI callback breaks the factions ← rooms import cycle.
	factions.ValidateHoldingCells(func(roomId int) bool {
		return rooms.LoadRoom(roomId) != nil
	})
	rooms.RebuildZonePlayerCount() // build the zone → player-count index
	// Areas (#375 phase 3b slice 4): named room sets resolved over the
	// template rooms just loaded, before the quest engine registers triggers
	// that name them. A bad area file stops the boot; on a reload the old
	// areas stay and the error is reported.
	areasErr := areas.LoadDataFiles(rooms.TemplateRoomZones())
	if areasErr != nil {
		if !isReload {
			panic(areasErr)
		}
		mudlog.Error("areas", "error", areasErr)
	}
	conditions.LoadDataFiles() // Load conditions before items for cost calculation reasons
	items.LoadDataFiles()
	// Baubles: the catalog behind item 900 (docs/baubles). Loaded after items
	// so the carrier exists; installs the resolver GetSpec reads names from.
	// A corrupt shard is logged and skipped inside Load; only an unreadable
	// directory comes back here. Boot only: the catalog is runtime state, not
	// authored data, so a data reload must not throw away records whose
	// write is still waiting on a retry.
	if !isReload {
		if err := baubles.Load(); err != nil {
			mudlog.Error("baubles.Load", "error", err)
		}
	}
	// Baubles: the fallback corpus (bauble-corpus.yaml, plus the promoted
	// overlay in baubles/). After items, because every entry is checked
	// against the authored item names, and after the catalog, whose
	// directory holds the overlay. On a data reload too, so an edit to the
	// seed takes effect. It never fails: a broken seed is logged at ERROR
	// and a corrupt overlay is quarantined.
	baubles.LoadCorpus()
	// Lighting 5e (item behaviour slice 1): every item's behavior: must name
	// a tree under behaviors/items/ that loads and compiles, or the boot fails
	// here rather than leave the item silently inert (spec X12). A sentient
	// item's voice lives in its tree since slice 2.
	if err := behaviortree.ValidateItemBehaviors(); err != nil {
		panic(err)
	}
	// CE-M1: validate every zone's gathering config against the loaded item
	// catalog (fails closed on unknown lean tags or invalid/drop_only T6 allowlist).
	if err := rooms.ValidateZoneGatheringAgainstCatalog(items.GetAllItemSpecs()); err != nil {
		panic(fmt.Sprintf("invalid zone gathering config: %v", err))
	}
	// Rooms loaded before item specs (faction holding cells, above) could
	// not tell a treed floor item; index them now.
	rooms.IndexTreedFloors()
	// Messaging M3 item 7: gossip template store (loaded here, not lazily by
	// the first gossiping NPC, so a broken file fails boot instead of silencing
	// gossip).
	gossip.Load()
	tips.Load() // Messaging M3 item 7: the periodic tip broadcast's store
	// Messaging M4b-1: the two event-tier grapple stores. Both used to load
	// lazily, on the first grapple tick, from a hardcoded path outside the
	// configured world, which is why their failures never reached a boot log an
	// operator would read. Loaded here they fail the boot instead, and the
	// sync.Once each keeps is spent by these calls rather than consulted by
	// them, so the check genuinely runs at boot.
	hooks.LoadGrappleMessaging()
	hooks.LoadPositionMessages()
	species.LoadDataFiles()
	// Chunk 3.2: inject world-aware schedule validation. Done here in main.go
	// to break the rooms ← mobs import cycle (mobs cannot directly import
	// rooms/mapper since rooms imports mobs).
	mobs.SetScheduleWorldValidator(
		func(roomId int) bool {
			return rooms.LoadRoom(roomId) != nil
		},
		func(from, to int) bool {
			_, err := mapper.GetPath(from, to)
			return err == nil
		},
	)
	// Chunk 3.4: same DI pattern for patrol world validation. Patrols
	// also need room-existence + pathfinding checks, and the same
	// rooms ← mobs import cycle applies.
	mobs.SetPatrolWorldValidator(
		func(roomId int) bool {
			return rooms.LoadRoom(roomId) != nil
		},
		func(from, to int) bool {
			_, err := mapper.GetPath(from, to)
			return err == nil
		},
		func(id int) string { // chunk 3.7: zone name for boot-log visibility
			r := rooms.LoadRoom(id)
			if r == nil {
				return ""
			}
			return r.Zone
		},
	)
	// Chunk 3.6: conversations world validator. Cross-checks that pair
	// overrides reference real mobs with real relationship edges.
	conversations.SetConversationWorldValidator(
		func(mobId int) bool {
			return mobs.GetMobSpec(mobs.MobId(mobId)) != nil
		},
		func(a, b int) bool {
			return relationships.AreRelated(a, b)
		},
	)
	mobs.LoadDataFiles()

	// Hostile mobs whose behavior tree gates engagement via a
	// player_enter branch get that gate silently preempted by the
	// entry auto-attack — warn at boot instead of during play.
	behaviortree.ValidateAutoAggroBehaviorGates()

	// Cross-reference validation: body-part tags and intrinsic
	// mutation references must be coherent.
	mutations.ValidateBodyPartTags()
	mutations.ValidateGraph()
	species.ValidateBodyPartTags(mutations.HasSpec)
	species.ValidateSpeciesConditionIds(conditions.HasSpec)

	// Slice C: a non-secret condition without authored start/end text still speaks
	// (the generic notice), but say so at boot. The root guard blocks a merge.
	conditions.WarnSilentNotices()

	// One minimal-decode scan builds the whole character-name index; the old
	// per-mob CharacterNameSearch closure re-scanned (and fully decoded) every
	// user file for EVERY mob template — O(mobs x users), ~21-47s of silent
	// boot time that also ran on every copyover.
	{
		timeStart := time.Now()
		characterNames := users.CharacterNameIndex()
		mobs.AuditMobNameCollisions(func(name string) (int, bool) {
			userId, ok := characterNames[strings.ToLower(name)]
			return userId, ok
		})
		mudlog.Info("AuditMobNameCollisions", "characterCount", len(characterNames), "Time Taken", time.Since(timeStart))
	}

	// Faction definitions: load eagerly so consumer code (combat
	// hooks, quest engine, btree) can query factions by id without
	// per-call disk lookups. Validates allies/enemies references —
	// panics on unknown reference.
	if err := factions.LoadAllDefinitions(); err != nil {
		mudlog.Error("factions.LoadAllDefinitions", "error", err)
	}

	// Seed standing player-claimable bounties on notable hostile NPCs.
	// Must come after mobs.LoadDataFiles() (statpool lookup) and
	// factions.LoadAllDefinitions() (FactionIssuer resolution). Idempotent.
	bounties.SeedStanding(configs.GetFilePathsConfig().DataFiles.String())
	if expired := bounties.PruneExpired(); expired > 0 {
		mudlog.Info("bounties.PruneExpired", "expired", expired)
	}
	if idx := users.NewUserIndex(); idx.Exists() {
		if withdrawn := bounties.WithdrawOrphanedPlayers(func(uid int) bool {
			_, ok := idx.FindByUserId(int64(uid))
			return ok
		}); withdrawn > 0 {
			mudlog.Info("bounties.WithdrawOrphanedPlayers", "withdrawn", withdrawn)
		}
	}

	allMobTemplates := mobs.AllMobTemplates()
	adapted := make([]shops.ShopBearingMob, 0, len(allMobTemplates))
	for _, m := range allMobTemplates {
		adapted = append(adapted, m)
	}
	if err := shops.ValidateShopMobTags(adapted); err != nil {
		// Cold boot: fail fast — server refuses to start with bad tags.
		// Reload (`/reload`): the deferred recover() at the top of this
		// function would swallow a panic into a generic "RELOAD FAILED"
		// log. Bypass that by handling reload explicitly so the admin
		// gets a structured error pointing at the offender, plus a
		// remediation hint. Mob templates may now be in an inconsistent
		// state — fix the listed YAMLs and reload again.
		if isReload {
			mudlog.Error("shops.ValidateShopMobTags failed on reload",
				"error", err.Error(),
				"remediation", "fix the listed mob YAMLs (add or correct craft_support:) and run /reload again; mob templates may be inconsistent until then",
			)
		} else {
			panic(fmt.Sprintf("shops.ValidateShopMobTags failed:\n%v", err))
		}
	}

	// Validate item vendor_categories tags.
	allItemSpecs := items.GetAllItemSpecsMap()
	if err := items.ValidateVendorCategories(allItemSpecs, shops.ValidVendorCategories); err != nil {
		if isReload {
			mudlog.Error("items.ValidateVendorCategories failed on reload",
				"error", err.Error(),
				"remediation", "fix the listed item YAMLs (add or correct vendor_categories:) and run /reload again; item data may be inconsistent until then",
			)
		} else {
			panic(fmt.Sprintf("items.ValidateVendorCategories failed:\n%v", err))
		}
	}

	// Validate recipe ingredients carry the recipe's discipline tag.
	if err := crafting.ValidateRecipeIngredientTags(crafting.GetAll(), allItemSpecs); err != nil {
		if isReload {
			mudlog.Error("crafting.ValidateRecipeIngredientTags failed on reload",
				"error", err.Error(),
				"remediation", "fix the listed item YAMLs (add the recipe's skill to vendor_categories) and run /reload again",
			)
		} else {
			panic(fmt.Sprintf("crafting.ValidateRecipeIngredientTags failed:\n%v", err))
		}
	}

	// Build mob-template zone lookup for shop cache pre-warming.
	mobZoneByMobId := make(map[int]string, len(allMobTemplates))
	for _, m := range allMobTemplates {
		mobZoneByMobId[int(m.MobId)] = m.Zone
	}
	if n, err := shops.PrewarmFromPersistedFiles(func(mobId int) (string, bool) {
		z, ok := mobZoneByMobId[mobId]
		return z, ok
	}); err != nil {
		mudlog.Warn("shop cache prewarm", "error", err)
	} else {
		mudlog.Info("shop cache prewarmed (persisted)", "count", n)
	}
	if n, err := forager.PrewarmThroughputFromPersistedFiles(); err != nil {
		mudlog.Error("forager.PrewarmThroughputFromPersistedFiles", "error", err)
	} else {
		mudlog.Info("forager.PrewarmThroughputFromPersistedFiles", "loaded", n)
	}
	if n, err := caravan.PrewarmThroughputFromPersistedFiles(); err != nil {
		mudlog.Error("caravan.PrewarmThroughputFromPersistedFiles", "error", err)
	} else {
		mudlog.Info("caravan.PrewarmThroughputFromPersistedFiles", "loaded", n)
	}
	// Walk every room's spawninfo and pre-register a shop entry for
	// each shop-bearing mob's spawn placement that doesn't already
	// have a persisted YAML. Without this, the dashboard only shows
	// shops in zones a player has actually visited (since mob spawn
	// triggers RegisterMobShop, and mobs spawn lazily on room
	// activation). The mob isn't actually spawned — only the cache
	// entry is seeded — so this is cheap.
	templateByMobId := make(map[int]*mobs.Mob, len(allMobTemplates))
	for _, m := range allMobTemplates {
		templateByMobId[int(m.MobId)] = m
	}
	prewarmedFromSpawn := 0
	for _, roomId := range rooms.GetAllRoomIds() {
		room := rooms.LoadRoom(roomId)
		if room == nil {
			continue
		}
		for _, si := range room.SpawnInfo {
			if si.MobId == 0 {
				continue
			}
			tmpl := templateByMobId[si.MobId]
			if tmpl == nil {
				continue
			}
			if !tmpl.HasShop() && !tmpl.IsCrafter() {
				continue
			}
			mobs.PrewarmShopForSpawnPlacement(tmpl, roomId)
			prewarmedFromSpawn++
		}
	}
	mudlog.Info("shop cache prewarmed (spawninfo)", "count", prewarmedFromSpawn)
	pets.LoadDataFiles()
	quests.LoadDataFiles()
	achievements.LoadDataFiles()
	guilds.LoadDataFiles()
	moderation.LoadDataFiles()
	ferry.LoadDataFiles()
	warehouse.LoadAll()
	questengine.LoadDataFiles()
	// At boot a dialogue problem panics; on a reload it is returned once the
	// remaining loaders below have run.
	reloadErr = dialogueDoor(validateShippedDialogue(), isReload)
	if err := questDoor(isReload); err != nil && reloadErr == nil {
		reloadErr = err
	}
	if err := destinationDoor(isReload); err != nil && reloadErr == nil {
		reloadErr = err
	}
	offerIndexDoor()
	if areasErr != nil && reloadErr == nil {
		reloadErr = areasErr
	}
	templates.LoadAliases(plugins.GetPluginRegistry())
	keywords.LoadAliases(plugins.GetPluginRegistry())
	mutators.LoadDataFiles()

	// Force-spawn long-running system NPCs at boot. The shop prewarm
	// above seeds shop cache entries from spawninfo but does NOT call
	// room.Prepare(), so the actual mob instances would otherwise only
	// be created when a player walks into the room. For caravan +
	// forager NPCs anchored in low-traffic rooms, that means their
	// state machines never start.
	// NOTE: must come after mutators.LoadDataFiles() — Prepare() calls
	// r.Mutators.Update() which dereferences mutator definitions.
	preparedAnchors := 0
	for _, roomId := range systemNPCAnchorRooms {
		room := rooms.LoadRoom(roomId)
		if room == nil {
			mudlog.Warn("system anchor room not found", "roomId", roomId)
			continue
		}
		room.Prepare(false)
		preparedAnchors++
	}
	mudlog.Info("system NPC anchor rooms prepared", "count", preparedAnchors)

	// Eager-spawn all rooms whose SpawnInfo references a shop-bearing mob.
	// Without this, shopkeeper mobs in unvisited zones are never instantiated,
	// so TickMobShopRestock, TickMobCraft, and caravan/forager deliveries all
	// no-op because there is no live mob instance in the room to receive them.
	// The existing Despawns()/IsEssential() guards keep shop mobs alive once
	// spawned. systemNPCAnchorRooms rooms were already Prepare'd above; the
	// duplicate Prepare call is safe (Prepare is idempotent for present mobs).
	mudlog.Info("BOOT", "msg", "eager-spawning shop-bearing rooms")
	shopRoomsScanned := 0
	shopRoomsPrepared := 0
	for _, roomId := range rooms.GetAllRoomIds() {
		room := rooms.LoadRoom(roomId)
		if room == nil {
			continue
		}
		shopRoomsScanned++
		for _, si := range room.SpawnInfo {
			if si.MobId <= 0 {
				continue
			}
			tmpl := mobs.GetMobSpec(mobs.MobId(si.MobId))
			if tmpl != nil && tmpl.HasShop() {
				room.Prepare(false)
				shopRoomsPrepared++
				break
			}
		}
	}
	mudlog.Info("BOOT", "msg", "eager-spawned shop-bearing rooms",
		"preparedCount", shopRoomsPrepared, "totalRoomsScanned", shopRoomsScanned)

	// Load sealed crates from disk and attach them to their rooms.
	// The crates/ directory mirrors shops/ — one YAML per crate,
	// named "<roomid>-<label>.yaml". Missing directory means no
	// crates exist yet, which is fine.
	crateDir := util.FilePath(configs.GetFilePathsConfig().DataFiles.String(), `/crates`)
	if entries, err := os.ReadDir(crateDir); err == nil {
		loadedCrates := 0
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".yaml") {
				continue
			}
			path := util.FilePath(crateDir, `/`, e.Name())
			c, err := sealedcrate.LoadFrom(path)
			if err != nil {
				mudlog.Warn("sealedcrate load", "path", path, "error", err)
				continue
			}
			room := rooms.LoadRoom(c.RoomId())
			if room == nil {
				mudlog.Warn("sealedcrate room missing", "roomId", c.RoomId(), "path", path)
				continue
			}
			room.AttachSealedCrate(c)
			loadedCrates++
		}
		mudlog.Info("sealed crates loaded", "count", loadedCrates)
	} else if !os.IsNotExist(err) {
		mudlog.Warn("sealedcrate dir scan", "dir", crateDir, "error", err)
	}

	colorpatterns.LoadColorPatterns()
	combat.LoadTauntMessageFiles()
	movenarration.LoadMoveNarrationFiles()
	lightnotice.LoadLightNoticeFiles()
	darkcombat.LoadDarkCombatFiles()
	spells.LoadCastingMessages()
	audio.LoadAudioConfig()
	characters.CompileAdjectiveSwaps() // This should come after loading color patterns.
	return reloadErr
}
