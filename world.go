package main

import (
	"fmt"
	"os"
	"runtime/debug"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/badinputtracker"
	"github.com/GoMudEngine/GoMud/internal/combat"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/hooks"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/keywords"
	"github.com/GoMudEngine/GoMud/internal/knowledge"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobcommands"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/templates"
	"github.com/GoMudEngine/GoMud/internal/term"
	"github.com/GoMudEngine/GoMud/internal/usercommands"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/GoMudEngine/GoMud/internal/web"
	"github.com/GoMudEngine/GoMud/internal/worldevents"
)

type WorldInput struct {
	FromId    int
	InputText string
	ReadyTurn uint64
	// Seq is the web client line number (main.go countLineFrame); 0 for telnet.
	Seq uint64
}

func (wi WorldInput) Id() int {
	return wi.FromId
}

type World struct {
	worldInput         chan WorldInput
	ignoreInput        map[int]uint64 // userid->turn set to ignore
	enterWorldUserId   chan [2]int
	leaveWorldUserId   chan int
	logoutConnectionId chan connections.ConnectionId
	zombieFlag         chan [2]int
	//
	eventRequeue          []events.Event
	userInputEventTracker map[int]struct{}
	mobInputEventTracker  map[int]struct{}
	// clientInputTurn is the turn in which each player last ran a command
	// their client sent (events.CmdFromClient): one per tick (TurnMs), the
	// pace telnet always had, for every client. userInputEventTracker is
	// cleared every event pass (1 ms), so it cannot hold this. Cleared each
	// turn, when every entry has gone stale; nil until first used.
	clientInputTurn map[int]uint64
}

func NewWorld(osSignalChan chan os.Signal) *World {

	w := &World{
		worldInput:         make(chan WorldInput),
		ignoreInput:        make(map[int]uint64),
		enterWorldUserId:   make(chan [2]int),
		leaveWorldUserId:   make(chan int),
		logoutConnectionId: make(chan connections.ConnectionId),
		zombieFlag:         make(chan [2]int),
		//
		eventRequeue:          []events.Event{},
		userInputEventTracker: map[int]struct{}{},
		mobInputEventTracker:  map[int]struct{}{},
	}

	// System commands
	events.RegisterListener(events.System{}, w.HandleSystemEvents)
	events.RegisterListener(events.Input{}, w.HandleInputEvents)

	connections.SetShutdownChan(osSignalChan)

	return w
}

func (w *World) HandleInputEvents(e events.Event) events.ListenerReturn {

	input, typeOk := e.(events.Input)
	if !typeOk {
		mudlog.Error("Event", "Expected Type", "Input", "Actual Type", e.Type())
		return events.Continue
	}

	var turnCt uint64 = util.GetTurnCount()

	//mudlog.Debug(`Event`, `type`, input.Type(), `UserId`, input.UserId, `MobInstanceId`, input.MobInstanceId, `WaitTurns`, input.WaitTurns, `InputText`, input.InputText)

	// If it's a mob
	if input.MobInstanceId > 0 {

		// If an event was already processed for this user this turn, skip
		// We put this first, so that any delayed command for a mob will block
		// the command pipeline for the mob until executed.
		if _, ok := w.mobInputEventTracker[input.MobInstanceId]; ok {
			return events.CancelAndRequeue
		}

		// 0 and below, process immediately and don't count towards limit
		if input.ReadyTurn <= 0 {
			w.processMobInput(input.MobInstanceId, input.InputText)
			return events.Continue
		}

		// This will cause any pending command to block all further pending commands
		// This is important, otherwise we issue a command with a delay, but other commands
		// Get executed while we wait.
		w.mobInputEventTracker[input.MobInstanceId] = struct{}{}

		if input.ReadyTurn > turnCt {
			return events.CancelAndRequeue
		}

		w.processMobInput(input.MobInstanceId, input.InputText)

		return events.Continue
	}

	// A command the player's client sent waits for the next tick if one
	// already ran this tick; it stays in the player's pending inputs.
	if w.clientInputWaits(input, turnCt) {
		return events.CancelAndRequeue
	}

	// 0 and below, process immediately and don't count towards limit
	if input.ReadyTurn <= 0 {

		// If this command was potentially blocking input, unblock it now.
		if input.Flags.Has(events.CmdUnBlockInput) {

			if _, ok := w.ignoreInput[input.UserId]; ok {
				delete(w.ignoreInput, input.UserId)
				if user := users.GetByUserId(input.UserId); user != nil {
					user.UnblockInput()
				}
			}

		}

		w.noteClientInputRan(input, turnCt)
		w.processInput(input.UserId, input.InputText, input.Flags, input.Seq, input.Owner)

		return events.Continue
	}

	// If an event was already processed for this user this turn, skip
	if _, ok := w.userInputEventTracker[input.UserId]; ok {
		return events.CancelAndRequeue
	}

	// 0 means process immediately
	// however, process no further events from this user until next turn
	if input.ReadyTurn > turnCt {

		// If this is a multi-turn wait, block further input if flagged to do so
		if input.Flags.Has(events.CmdBlockInput) {

			if _, ok := w.ignoreInput[input.UserId]; !ok {
				w.ignoreInput[input.UserId] = turnCt
			}

			input.Flags.Remove(events.CmdBlockInput)
		}

		return events.CancelAndRequeue
	}

	//
	// Event ready to be processed
	//

	// If this command was potentially blocking input, unblock it now.
	if input.Flags.Has(events.CmdUnBlockInput) {

		if _, ok := w.ignoreInput[input.UserId]; ok {
			delete(w.ignoreInput, input.UserId)
			if user := users.GetByUserId(input.UserId); user != nil {
				user.UnblockInput()
			}
		}

	}

	w.noteClientInputRan(input, turnCt)
	w.processInput(input.UserId, input.InputText, input.Flags, input.Seq, input.Owner)

	w.userInputEventTracker[input.UserId] = struct{}{}

	return events.Continue
}

// clientInputWaits reports whether input, a command the player's client sent
// (events.CmdFromClient), must wait for the next tick because that player
// already ran one this tick. Engine-queued commands never wait here.
func (w *World) clientInputWaits(input events.Input, turnCt uint64) bool {
	if !input.Flags.Has(events.CmdFromClient) {
		return false
	}
	last, ok := w.clientInputTurn[input.UserId]
	return ok && last == turnCt
}

// noteClientInputRan records that the player ran a command their client sent
// this tick (clientInputWaits).
func (w *World) noteClientInputRan(input events.Input, turnCt uint64) {
	if !input.Flags.Has(events.CmdFromClient) {
		return
	}
	if w.clientInputTurn == nil {
		w.clientInputTurn = map[int]uint64{}
	}
	w.clientInputTurn[input.UserId] = turnCt
}

// Checks whether their level is too high for a guide
func (w *World) HandleSystemEvents(e events.Event) events.ListenerReturn {

	sys, typeOk := e.(events.System)
	if !typeOk {
		mudlog.Error("Event", "Expected Type", "System", "Actual Type", e.Type())
		return events.Continue
	}

	if sys.Command == `reload` {

		events.AddToQueue(events.Broadcast{
			Text: `Reloading flat files...`,
		})

		events.AddToQueue(events.Broadcast{
			Text:            reloadResultText(loadAllDataFiles(true)) + term.CRLFStr,
			SkipLineRefresh: true,
		})

	} else if sys.Command == `kick` {
		w.Kick(sys.Data.(int), sys.Description)
	} else if sys.Command == `leaveworld` {

		if userInfo := users.GetByUserId(sys.Data.(int)); userInfo != nil {
			events.AddToQueue(events.PlayerDespawn{
				UserId:        userInfo.UserId,
				RoomId:        userInfo.Character.RoomId,
				Username:      userInfo.Username,
				CharacterName: userInfo.Character.Name,
				TimeOnline:    userInfo.GetOnlineInfo().OnlineTimeStr,
			})
		}

	} else if sys.Command == `logoff` {

		if user := users.GetByUserId(sys.Data.(int)); user != nil {

			user.EventLog.Add(`conn`, `Logged off`)

			events.AddToQueue(events.PlayerDespawn{
				UserId:        user.UserId,
				RoomId:        user.Character.RoomId,
				Username:      user.Username,
				CharacterName: user.Character.Name,
				TimeOnline:    user.GetOnlineInfo().OnlineTimeStr,
			})

		}

	}

	return events.Continue
}

// Send input to the world.
// Just sends via a channel. Will block until read.
func (w *World) SendInput(i WorldInput) {
	w.worldInput <- i
}

func (w *World) SendEnterWorld(userId int, roomId int) {
	w.enterWorldUserId <- [2]int{userId, roomId}
}

func (w *World) SendLeaveWorld(userId int) {
	w.leaveWorldUserId <- userId
}

func (w *World) SendLogoutConnectionId(connId connections.ConnectionId) {
	w.logoutConnectionId <- connId
}

func (w *World) SendSetZombie(userId int, on bool) {
	if on {
		w.zombieFlag <- [2]int{userId, 1}
	} else {
		w.zombieFlag <- [2]int{userId, 0}
	}
}

func (w *World) logOutUserByConnectionId(connectionId connections.ConnectionId) {

	if err := users.LogOutUserByConnectionId(connectionId); err != nil {
		mudlog.Error("Log Out Error", "connectionId", connectionId, "error", err)
	}
}

func (w *World) enterWorld(userId int, roomId int) {

	// The login burst (the login commands with the message of the day, and
	// the first look) runs in the next event pass and is never paged (#842,
	// owner ruling 8), even if a typed line handled in that pass ahead of it
	// has its reply window open.
	events.EnteringWorld(userId)

	if userInfo := users.GetByUserId(userId); userInfo != nil {
		// Every login, reconnect and copyover reconnect comes through here on
		// the world goroutine. A reclaimed session keeps its prompt, and the
		// new connection starts unmasked, so tell it again now (#868).
		userInfo.SyncTextMask()

		events.AddToQueue(events.PlayerSpawn{
			UserId:        userInfo.UserId,
			ConnectionId:  userInfo.ConnectionId(),
			RoomId:        userInfo.Character.RoomId,
			Username:      userInfo.Username,
			CharacterName: userInfo.Character.Name,
		})
	}

	w.UpdateStats()

	// Put htme in the room
	rooms.MoveToRoom(userId, roomId, true)
}

/*
users can be:
Disconnected	+ OutWorld (no presence)	No record in connections.netConnections or users.ZombieConnections	| user object in room
Connected		+ OutWorld (logging in) 	Has record in connections.netConnections 							| user object in room
Connected		+ InWorld  (non-zombie) 	No record in users.ZombieConnections								| no zombie flag		| user object in room
Disconnected	+ InWorld  (zombie)			Has record in users.ZombieConnections 								| has zombie flag		| user object in room
*/

// GetAutoComplete builds tab-completion suggestions for a user's partial input.
//
// It runs on the per-connection goroutine (main.go, on every Tab keypress), not
// on the tick loop, and walks a large amount of shared world state —
// room.Exits, room.Containers, room.GetMobs(), mob and character fields, the
// user's spellbook. None of those structs carry internal synchronisation, so
// without a lock this raced against MainWorker mutating the same objects: e.g.
// ranging over room.Exits while ephemeral-room cleanup writes to it is a
// "concurrent map iteration and map write" fatal error.
//
// The lock is taken here rather than at the two call sites so no future caller
// can forget it. It is a READ lock: this function only reads. That also makes
// util.RLockMud live code — it was previously defined but never called
// anywhere, leaving the RWMutex functioning as a plain Mutex.
func (w *World) GetAutoComplete(userId int, inputText string) []string {

	util.RLockMud()
	defer util.RUnlockMud()

	suggestions := []string{}

	user := users.GetByUserId(userId)
	if user == nil {
		return suggestions
	}

	// If engaged in a prompt just try and match an option
	if promptInfo := user.GetPrompt(); promptInfo != nil {
		if qInfo := promptInfo.GetNextQuestion(); qInfo != nil {

			if len(qInfo.Options) > 0 {

				for _, opt := range qInfo.Options {

					if inputText == `` {
						suggestions = append(suggestions, opt)
						continue
					}

					s1 := strings.ToLower(opt)
					s2 := strings.ToLower(inputText)
					if s1 != s2 && strings.HasPrefix(s1, s2) {
						suggestions = append(suggestions, s1[len(s2):])
					}
				}

				return suggestions
			}
		}
	}

	if inputText == `` {
		return suggestions
	}

	isAdmin := user.Role == users.RoleAdmin
	parts := strings.Split(inputText, ` `)

	// If only one part, probably a command
	if len(parts) < 2 {

		suggestions = append(suggestions, usercommands.GetCmdSuggestions(parts[0], isAdmin)...)

		if room := rooms.LoadRoom(user.Character.RoomId); room != nil {
			for exitName, exitInfo := range room.Exits {
				if exitInfo.Secret {
					continue
				}
				if strings.HasPrefix(strings.ToLower(exitName), strings.ToLower(parts[0])) {
					suggestions = append(suggestions, exitName[len(parts[0]):])
				}
			}
		}
	} else {

		cmd := keywords.TryCommandAlias(parts[0])
		targetName := strings.ToLower(strings.Join(parts[1:], ` `))
		targetNameLen := len(targetName)

		itemList := []items.Item{}
		itemTypeSearch := []items.ItemType{}
		itemSubtypeSearch := []items.ItemSubType{}

		if cmd == `help` {

			suggestions = append(suggestions, usercommands.GetHelpSuggestions(targetName, isAdmin)...)

		} else if cmd == `look` {

			itemList = user.Character.GetAllBackpackItems()

			if room := rooms.LoadRoom(user.Character.RoomId); room != nil {
				for exitName, exitInfo := range room.Exits {
					if exitInfo.Secret {
						continue
					}
					if strings.HasPrefix(strings.ToLower(exitName), targetName) {
						suggestions = append(suggestions, exitName[targetNameLen:])
					}
				}

				for containerName := range room.Containers {
					if strings.HasPrefix(strings.ToLower(containerName), targetName) {
						suggestions = append(suggestions, containerName[targetNameLen:])
					}
				}
			}

		} else if cmd == `drop` || cmd == `trash` || cmd == `sell` || cmd == `store` || cmd == `inspect` || cmd == `enchant` || cmd == `appraise` || cmd == `give` {

			itemList = user.Character.GetAllBackpackItems()

			if room := rooms.LoadRoom(user.Character.RoomId); room != nil {
				for exitName, exitInfo := range room.Exits {
					if exitInfo.Secret {
						continue
					}
					if strings.HasPrefix(strings.ToLower(exitName), targetName) {
						suggestions = append(suggestions, exitName[targetNameLen:])
					}
				}

				for containerName := range room.Containers {
					if strings.HasPrefix(strings.ToLower(containerName), targetName) {
						suggestions = append(suggestions, containerName[targetNameLen:])
					}
				}
			}

		} else if cmd == `equip` {

			itemList = user.Character.GetAllBackpackItems()
			itemSubtypeSearch = append(itemSubtypeSearch, items.Wearable)
			itemTypeSearch = append(itemTypeSearch, items.Weapon)

		} else if cmd == `remove` {

			itemList = user.Character.GetAllWornItems()

		} else if cmd == `get` {

			// all items on the floor, but a fixture, which cannot be taken
			// (lighting 5e)
			if room := rooms.LoadRoom(user.Character.RoomId); room != nil {
				for _, itm := range room.GetAllFloorItems(false) {
					if !itm.IsFixture() {
						itemList = append(itemList, itm)
					}
				}
			}

			// Matches for things in containers
			if room := rooms.LoadRoom(user.Character.RoomId); room != nil {
				if room.Gold > 0 {
					goldName := `gold`
					if strings.HasPrefix(goldName, targetName) {
						suggestions = append(suggestions, goldName[targetNameLen:])
					}
				}
				for containerName, containerInfo := range room.Containers {
					if containerInfo.Lock.IsLocked() {
						continue
					}

					for _, item := range containerInfo.Items {
						iSpec := item.GetSpec()
						if strings.HasPrefix(strings.ToLower(iSpec.Name), targetName) {
							suggestions = append(suggestions, iSpec.Name[targetNameLen:]+` from `+containerName)
						}
					}

					if containerInfo.Gold > 0 {
						goldName := `gold from ` + containerName
						if strings.HasPrefix(goldName, targetName) {
							suggestions = append(suggestions, goldName[targetNameLen:])
						}
					}

				}
			}

		} else if cmd == `eat` || cmd == `drink` {

			itemList = user.Character.GetAllBackpackItems()
			itemSubtypeSearch = append(itemSubtypeSearch, items.Edible)

		} else if cmd == `quaff` {

			itemList = user.Character.GetAllBackpackItems()
			itemSubtypeSearch = append(itemSubtypeSearch, items.Drinkable)

		} else if cmd == `use` {

			itemList = user.Character.GetAllBackpackItems()
			itemSubtypeSearch = append(itemSubtypeSearch, items.Usable)

		} else if cmd == `throw` {

			itemList = user.Character.GetAllBackpackItems()
			itemSubtypeSearch = append(itemSubtypeSearch, items.Throwable)

		} else if cmd == `picklock` || cmd == `unlock` || cmd == `lock` {

			if room := rooms.LoadRoom(user.Character.RoomId); room != nil {
				for exitName, exitInfo := range room.Exits {
					if exitInfo.Secret || !exitInfo.HasLock() {
						continue
					}
					if strings.HasPrefix(strings.ToLower(exitName), targetName) {
						suggestions = append(suggestions, exitName[targetNameLen:])
					}
				}

				for containerName, containerInfo := range room.Containers {
					if containerInfo.HasLock() {
						if strings.HasPrefix(strings.ToLower(containerName), targetName) {
							suggestions = append(suggestions, containerName[targetNameLen:])
						}
					}
				}
			}

		} else if cmd == `attack` || cmd == `consider` {

			// Get all mobs in the room who are not charmed
			if room := rooms.LoadRoom(user.Character.RoomId); room != nil {

				mobNameTracker := map[string]int{}

				for _, mobInstId := range room.GetMobs() {
					if mob := mobs.GetInstance(mobInstId); mob != nil {

						if mob.Character.IsCharmed() && mob.Character.CurrentCombatTarget().UserId != userId {
							continue
						}

						if targetName == `` {
							suggestions = append(suggestions, mob.Character.Name)
							continue
						}

						if strings.HasPrefix(strings.ToLower(mob.Character.Name), targetName) {
							name := mob.Character.Name[targetNameLen:]

							mobNameTracker[name] = mobNameTracker[name] + 1

							if mobNameTracker[name] > 1 {
								name += `#` + strconv.Itoa(mobNameTracker[name])
							}
							suggestions = append(suggestions, name)

						}
					}
				}

			}
		} else if cmd == `buy` {

			if room := rooms.LoadRoom(user.Character.RoomId); room != nil {
				for _, mobInstId := range room.GetMobs(rooms.FindMerchant) {

					mob := mobs.GetInstance(mobInstId)
					if mob == nil {
						continue
					}

					for _, stockInfo := range mob.Character.Shop.GetInstock() {
						item := items.New(stockInfo.ItemId)
						if item.ItemId > 0 {
							itemList = append(itemList, item)
						}
					}
				}
			}

		} else if cmd == `set` {

			options := []string{
				`description`,
				`prompt`,
				`fprompt`,
				`tinymap`,
			}

			for _, opt := range options {
				if strings.HasPrefix(opt, targetName) {
					suggestions = append(suggestions, opt[len(targetName):])
				}
			}

		} else if cmd == `spawn` {

			if len(inputText) >= len(`spawn item `) && inputText[0:len(`spawn item `)] == `spawn item ` {
				targetName := inputText[len(`spawn item `):]
				for _, itemName := range items.GetAllItemNames() {
					for _, testName := range util.BreakIntoParts(itemName) {
						if strings.HasPrefix(testName, targetName) {
							suggestions = append(suggestions, testName[len(targetName):])
						}
					}
				}
			} else if len(inputText) >= len(`spawn mob `) && inputText[0:len(`spawn mob `)] == `spawn mob ` {
				targetName := inputText[len(`spawn mob `):]
				for _, mobName := range mobs.GetAllMobNames() {
					for _, testName := range util.BreakIntoParts(mobName) {
						if strings.HasPrefix(testName, targetName) {
							suggestions = append(suggestions, testName[len(targetName):])
						}
					}
				}
			} else if len(inputText) >= len(`spawn gold `) && inputText[0:len(`spawn gold `)] == `spawn gold ` {
				suggestions = append(suggestions, "50", "100", "500", "1000", "5000")
			} else {
				options := []string{
					`mob`,
					`gold`,
					`item`,
				}

				for _, opt := range options {
					if strings.HasPrefix(opt, targetName) {
						suggestions = append(suggestions, opt[len(targetName):])
					}
				}
			}

		} else if cmd == `locate` {

			ids := users.GetOnlineUserIds()
			for _, id := range ids {
				if id == user.UserId {
					continue
				}
				if user := users.GetByUserId(id); user != nil {
					if strings.HasPrefix(strings.ToLower(user.Character.Name), targetName) {
						suggestions = append(suggestions, user.Character.Name[targetNameLen:])
					}
				}
			}

		} else if cmd == `cast` {
			for spellName, casts := range user.Character.GetSpells() {
				if casts < 0 {
					continue
				}
				if strings.HasPrefix(spellName, targetName) {
					suggestions = append(suggestions, spellName[len(targetName):])
				}
			}
		}

		itmCt := len(itemList)
		if itmCt > 0 {

			// Keep track of how many times this name occurs to ennumerate the names in suggestions
			// Example: dagger, dagger#2, dagger#3 etc
			bpItemTracker := map[string]int{}

			typeSearchCt := len(itemTypeSearch)
			subtypeSearchCt := len(itemSubtypeSearch)

			for _, item := range itemList {
				iSpec := item.GetSpec()

				skip := false
				if typeSearchCt > 0 || subtypeSearchCt > 0 {
					skip = true

					for i := range typeSearchCt {
						if iSpec.Type == itemTypeSearch[i] {
							skip = false
						}
					}

					for i := range subtypeSearchCt {
						if iSpec.Subtype == itemSubtypeSearch[i] {
							skip = false
						}
					}

					if skip {
						continue
					}
				}

				if targetName == `` {

					name := iSpec.Name

					bpItemTracker[name] = bpItemTracker[name] + 1

					if bpItemTracker[name] > 1 {
						name += `#` + strconv.Itoa(bpItemTracker[name])
					}
					suggestions = append(suggestions, name)

					continue
				}

				for _, testName := range util.BreakIntoParts(iSpec.Name) {
					if strings.HasPrefix(strings.ToLower(testName), targetName) {
						name := testName[targetNameLen:]

						bpItemTracker[name] = bpItemTracker[name] + 1

						if bpItemTracker[name] > 1 {
							name += `#` + strconv.Itoa(bpItemTracker[name])
						}
						suggestions = append(suggestions, name)
					}
				}
			}

		}

	}
	// Sort by shortest matches first
	sort.Slice(suggestions, func(i, j int) bool {
		return len(suggestions[i]) < len(suggestions[j])
	})

	return suggestions
}

const (
	// Used in GameTickWorker()
	// Used in MaintenanceWorker()
	roomMaintenancePeriod = time.Second * 3  // Every 3 seconds run room maintenance.
	serverStatsLogPeriod  = time.Second * 60 // Every 60 seconds log server stats.
	ansiAliasReloadPeriod = time.Second * 4  // Every 4 seconds reload ansi aliases.
)

func (w *World) MainWorker(shutdown chan bool, wg *sync.WaitGroup) {

	wg.Add(1)

	mudlog.Info("MainWorker", "state", "Started")
	defer func() {
		// Deliberately does NOT swallow the panic.
		//
		// Per-listener recovery in events.DoListeners covers the bulk of the
		// gameplay surface, so what reaches here is a panic in the tick loop
		// itself (room maintenance, saves, stats). If that is recovered and the
		// loop exits, the process stays alive with a frozen world — players
		// connected, nothing ticking — which is strictly worse than crashing,
		// because a crash gets restarted by the supervisor.
		//
		// So: log the panic with a full stack for diagnosis, then re-panic so
		// the process dies loudly instead of becoming a zombie.
		if r := recover(); r != nil {
			mudlog.Error("MainWorker",
				"error", "panic in world tick loop — crashing rather than running a frozen world",
				"panic", r,
				"stack", string(debug.Stack()))
			mudlog.Warn("MainWorker", "state", "Stopped")
			wg.Done()
			panic(r)
		}

		mudlog.Warn("MainWorker", "state", "Stopped")
		wg.Done()
	}()

	c := configs.GetConfig()

	roomUpdateTimer := time.NewTimer(roomMaintenancePeriod)
	ansiAliasTimer := time.NewTimer(ansiAliasReloadPeriod)
	eventLoopTimer := time.NewTimer(time.Millisecond)
	turnTimer := time.NewTimer(time.Duration(c.Timing.TurnMs) * time.Millisecond)
	statsTimer := time.NewTimer(time.Duration(10) * time.Second)

	// Stage 38.5.1: World event recording system
	worldevents.InitWorldEvents()

	// Stage 30.1: Combat analytics flush timer (nil-channel pattern when disabled)
	var analyticsChan <-chan time.Time
	analyticsConfig := configs.GetAnalyticsConfig()
	if bool(analyticsConfig.Enabled) {
		combat.InitAnalytics()
		analyticsTimer := time.NewTicker(time.Duration(int(analyticsConfig.FlushIntervalSec)) * time.Second)
		analyticsChan = analyticsTimer.C
		defer analyticsTimer.Stop()
	}

loop:
	for {

		// The reason for
		// util.LockGame() / util.UnlockGame()
		// In each of these cases is to lock down the
		// logic for when other processes need to query data
		// such as the webserver

		select {
		case <-shutdown:

			mudlog.Warn(`MainWorker`, `action`, `shutdown received`)

			util.LockMud()
			// Finds still on their way need this lock to finish; finish them
			// before anything is saved (see triggerCopyover).
			actions.FlushBaubleDeliveries()
			actions.FlushPocketAttempts()
			// Guard G4 (chunk 3.6b-1). Autosave spreads its writes across ticks,
			// so a cycle may be mid-flight; those pending writes exist only in
			// memory and the process is about to exit.
			//
			// Unlike copyover this LOGS AND PROCEEDS. The operator asked the
			// process to stop and refusing is not useful, but the failure has to
			// be loud enough to find in the log afterwards.
			//
			// NPC knowledge is write-behind (dirty until an autosave commit
			// lands), so write what is still dirty first. Before FlushAll,
			// because SaveAll cancels any older queued copy of each file.
			if err := knowledge.SaveAll(); err != nil {
				mudlog.Error("shutdown", "action", "knowledge.SaveAll", "error", err.Error())
			}
			if err := hooks.AutosaveQueue().FlushAll(); err != nil {
				mudlog.Error("shutdown", "action", "FlushPendingWrites", "error", err.Error())
			}
			if err := rooms.SaveAllRooms(); err != nil {
				mudlog.Error("rooms.SaveAllRooms()", "error", err.Error())
			}
			// Last chance to persist before the process exits, so a failure
			// here is permanent data loss and must not be silent.
			if err := users.SaveAllUsers(); err != nil {
				mudlog.Error("users.SaveAllUsers()", "error", err.Error())
			}
			combat.FlushAnalytics() // Stage 30.1: Final flush on shutdown
			util.UnlockMud()

			break loop
		case <-statsTimer.C:

			// TODO: Move this to events
			util.LockMud()

			w.UpdateStats()
			// save the round counter.
			util.SaveRoundCount(c.FilePaths.DataFiles.String() + `/` + util.RoundCountFilename)

			util.UnlockMud()

			statsTimer.Reset(time.Duration(10) * time.Second)

		case <-roomUpdateTimer.C:

			// TODO: Move this to events
			util.LockMud()
			rooms.RoomMaintenance()
			rooms.EphemeralRoomMaintenance()
			rooms.GetInstanceRegistry().CheckPortalTimers()
			util.UnlockMud()

			roomUpdateTimer.Reset(roomMaintenancePeriod)

		case <-ansiAliasTimer.C:

			// TODO: Move this to events
			util.LockMud()
			templates.LoadAliases()
			util.UnlockMud()

			ansiAliasTimer.Reset(ansiAliasReloadPeriod)

		case <-eventLoopTimer.C:

			eventLoopTimer.Reset(time.Millisecond)

			util.LockMud()
			w.EventLoop()
			util.UnlockMud()

		case <-turnTimer.C:

			util.LockMud()
			turnTimer.Reset(time.Duration(c.Timing.TurnMs) * time.Millisecond)

			turnCt := util.IncrementTurnCount()

			// A new tick: no player has run a client command in it yet.
			clear(w.clientInputTurn)

			events.AddToQueue(events.NewTurn{TurnNumber: turnCt, TimeNow: time.Now()})

			// After a full round of turns, we can do a round tick.
			if turnCt%uint64(c.Timing.TurnsPerRound()) == 0 {

				roundNumber := util.IncrementRoundCount()

				events.AddToQueue(events.NewRound{RoundNumber: roundNumber, TimeNow: time.Now()})
			}

			util.UnlockMud()

		case <-analyticsChan:
			// Stage 30.1: Periodic combat analytics flush
			util.LockMud()
			combat.FlushAnalytics()
			util.UnlockMud()

		case enterWorldUserId := <-w.enterWorldUserId: // [2]int

			util.LockMud()
			w.enterWorld(enterWorldUserId[0], enterWorldUserId[1])
			util.UnlockMud()

		case leaveWorldUserId := <-w.leaveWorldUserId: // int

			util.LockMud()
			if userInfo := users.GetByUserId(leaveWorldUserId); userInfo != nil {
				events.AddToQueue(events.PlayerDespawn{
					UserId:        userInfo.UserId,
					RoomId:        userInfo.Character.RoomId,
					Username:      userInfo.Username,
					CharacterName: userInfo.Character.Name,
					TimeOnline:    userInfo.GetOnlineInfo().OnlineTimeStr,
				})
			}
			util.UnlockMud()

		case logoutConnectionId := <-w.logoutConnectionId: //  connections.ConnectionId

			util.LockMud()
			w.logOutUserByConnectionId(logoutConnectionId)
			util.UnlockMud()

		case zombieFlag := <-w.zombieFlag: //  [2]int
			if zombieFlag[1] == 1 {

				util.LockMud()
				users.SetZombieUser(zombieFlag[0])
				util.UnlockMud()

			}
		}
		c = configs.GetConfig()
	}

}

// Should be goroutine/threadsafe
// Only reads from world channel
func (w *World) InputWorker(shutdown chan bool, wg *sync.WaitGroup) {
	wg.Add(1)

	mudlog.Info("InputWorker", "state", "Started")
	defer func() {
		mudlog.Warn("InputWorker", "state", "Stopped")
		wg.Done()
	}()

loop:
	for {
		select {
		case <-shutdown:
			mudlog.Warn(`InputWorker`, `action`, `shutdown received`)
			break loop
		case wi := <-w.worldInput:

			events.AddToQueue(inputEventFor(wi))

		}
	}
}

// inputEventFor is the event a connection line becomes: typed, from the
// player's client (so it counts against their pending inputs and runs one
// per tick), ready now, and carrying the web client's line number for the
// done marker (plan 6). A line refused at the cap gets no done marker; the
// web client settles a wait whose marker never comes (hotinput.js).
func inputEventFor(wi WorldInput) events.Input {
	return events.Input{
		UserId:    wi.FromId,
		InputText: wi.InputText,
		ReadyTurn: util.GetTurnCount(),
		Flags:     events.CmdTyped | events.CmdFromClient,
		Seq:       wi.Seq,
	}
}

// sendPrompt draws the player's prompt over the one on screen, clearing
// every row it fills (#922). MainWorker holds the world lock.
func sendPrompt(user *users.UserRecord) {
	body := user.CommandPromptBody()
	users.SendCommandPrompt(user.ConnectionId(), body, templates.AnsiParse(body))
}

// queueInputDone queues the marker that the server has finished one typed line
// (web or telnet) (plan 6, R6). events.InputDonePriority puts it after every event
// that writes the command's text or opens a menu in the same pass, so the
// client reads the menu state the command left.
func queueInputDone(userId int, seq uint64) {
	events.AddToQueue(events.InputDone{UserId: userId, Seq: seq}, events.InputDonePriority)
}

// processInput handles one player's line: the owner check for a touch choice
// press, the pager, a game menu, a prompt question, then the command or
// macro. seq is the web client's line number
// (0 otherwise); owner is what a touch choice press answers (plan 3f, C8),
// nil for every other line.
func (w *World) processInput(userId int, inputText string, flags events.EventFlag, seq uint64, owner any) {

	user := users.GetByUserId(userId)
	if user == nil { // Something went wrong. User not found.
		mudlog.Error("User not found", "userId", userId)
		return
	}

	// The web client's command box follows whether the next line is a secret
	// answer (#868), whichever way this line is handled.
	defer user.SyncTextMask()

	typed := flags.Has(events.CmdTyped)
	// Plan 6 (R6, R7): mark this line done, after all its text, on every
	// return below; the web client gets its number, never its text. #842:
	// every typed line, telnet included (seq 0), so the pager knows where the
	// reply ends.
	if typed {
		defer queueInputDone(userId, seq)
	}

	// A touch press in a level that stays open (#779, P1): once its line has
	// been handled, the level is rebuilt from what the command left
	// (modules/gmcp). Only that press's line refreshes it; another button's
	// line queued ahead of it does not.
	if flags.Has(events.CmdButtonStay) {
		defer events.AddToQueue(events.ButtonLineDone{UserId: userId})
	}

	// Plan 3c K31: a fight dropped a masked question (a password) while the
	// player may have been typing its answer. The next line typed by hand
	// is set aside unsent before the pager, a menu, a prompt or a command
	// reads it (`.` is say), so that line is not run; DiscardSecretLine
	// says why. A button press runs and leaves the set-aside in place: the
	// half-typed secret is still in the player's box, so only a line typed
	// there may end it. Residual risk: a line a client trigger sends looks
	// typed to the server and does end it. The web client holds its ticks
	// and triggers while the box is masked and empties the box when it
	// unmasks; a third-party telnet client's triggers are not held.
	if typed && !flags.Has(events.CmdButton) && user.DiscardSecretLine() {
		sendPrompt(user)
		return
	}

	// A touch choice press (plan 3f, C8) answers only what it was issued
	// for: the open game menu, the prompt question's menu or question, or
	// the page stop it showed (users.AnswerOwner). A line queued ahead of it
	// may have answered, replaced or closed that, so it is checked here,
	// where the line is routed, before the pager: a late Next never pages a
	// later page, and a question-1 press never answers question 2. A refused
	// press is answered as stale (events.ButtonStale, modules/gmcp); its
	// InputDone above still fires.
	if owner != nil && owner != user.AnswerOwner() {
		events.AddToQueue(events.ButtonStale{UserId: userId})
		return
	}

	// A typed line at a page stop goes to the pager first (#842): Enter shows
	// the next page and q stops; both end here. Any other line has dropped the
	// rest of the reply and goes on to the menu or the command below.
	if typed {
		if out, consumed := user.RoutePagerInput(inputText); consumed {
			// q is a typed line that never reaches TryCommand; Enter is not.
			if strings.TrimSpace(inputText) != `` {
				user.NoteActivity()
			}
			if out != `` {
				connections.SendReplacingPrompt(user.ConnectionId(), []byte(out))
			}
			sendPrompt(user)
			return
		}
		// #842: everything queued for this player until the line's InputDone
		// pops is its reply. Opened only here, past the pager, so a line the
		// pager took holds nothing (another player's chat in the same pass
		// would otherwise be held and wipe the waiting pages). The queue
		// closes it when it pops InputDone.
		events.OpenReply(userId)
	}

	// A typed line goes to an open game menu first (#375). A line the menu
	// does not recognise has closed it and runs below as a command.
	if user.RouteMenuInput(inputText, typed) {
		// The line never reaches TryCommand, so record it as activity here
		// (a player in a menu must not idle out), and redraw the prompt line
		// so a telnet player gets one after a silent close.
		if strings.TrimSpace(inputText) != `` {
			user.NoteActivity()
		}
		sendPrompt(user)
		return
	}

	// Any other touch press's line reaches RouteMenuInput above as typing
	// does: if a line queued ahead of the press opened a game menu, the
	// line goes to that menu (a line the menu does not recognise closes it
	// and runs below as a command). Such a press never answers a prompt
	// question (#781, D13, narrowed by R5 to presses with no owner):
	// pressButton refuses one while a prompt is open, but a line queued ahead
	// of it may have opened one since, so it is dropped without a word. A
	// choice press whose owner matched above is the question's own answer and
	// goes on. The deferred InputDone above still fires, and the press's
	// place in the player's pending inputs was freed when the queue popped it
	// (events.CmdFromClient), so a dropped press holds no slot.
	if flags.Has(events.CmdButton) && owner == nil && user.GetPrompt() != nil {
		return
	}

	// Then to an open command prompt. Only a typed line answers it; the
	// rules live in RoutePromptInput, where they are unit tested.
	inputText, hadPrompt := user.RoutePromptInput(inputText, typed)

	command := ``
	remains := ``

	var err error
	handled := false

	inputText = strings.TrimSpace(inputText)

	if len(inputText) > 0 {

		// Update their last input
		// Must be actual text, blank space doesn't count.
		user.SetLastInputRound(util.GetRoundCount())

		// Check for macros. A piece of a macro never expands another
		// (CmdMacroPiece): set refuses one that names a macro, and this
		// also stops one saved before that check, which would otherwise
		// call itself and keep the player's queue full for good.
		if user.Macros != nil && len(inputText) == 2 && !flags.Has(events.CmdMacroPiece) {
			if macro, ok := user.Macros[inputText]; ok {
				handled = true
				readyTurn := util.GetTurnCount()
				// The line that named the macro already spent one command
				// of an AI-port connection's per-round budget, which pays
				// for the first piece. Every later piece spends one more,
				// and expansion stops at the first refusal.
				connDetails := connections.Get(user.ConnectionId())
				first := true
				for newCmd := range strings.SplitSeq(macro, `;`) {
					if newCmd == `` {
						continue
					}
					if !first && connDetails != nil && connDetails.AIRateLimited() {
						break
					}
					first = false

					// Each piece of a macro the client named counts
					// against the player's pending inputs; one past the
					// cap is refused there (events.TryAddToQueue).
					events.AddToQueue(events.Input{
						UserId:    userId,
						InputText: newCmd,
						ReadyTurn: readyTurn,
						Flags:     flags&(events.CmdTyped|events.CmdFromClient) | events.CmdMacroPiece,
					})

					readyTurn++
				}
			}
		}

		if !handled {

			// Lets users use gossip/say shortcuts without a space. Shared
			// with the stake prompt's command check (#375 R14).
			command, remains = usercommands.SplitInput(inputText)

			handled, err = usercommands.TryCommand(command, remains, userId, flags)
			if err != nil {
				mudlog.Warn("user-TryCommand", "command", command, "remains", remains, "error", err.Error())
			}
		}

	} else {
		sendPrompt(user)
	}

	if !handled {
		if len(command) > 0 {

			badinputtracker.TrackBadCommand(command, remains)

			user.SendText(messaging.CategoryError, fmt.Sprintf(`<ansi fg="command">%s</ansi> not recognized. Type <ansi fg="command">help</ansi> for commands.`, command))
			user.Command(`emote @looks a little confused`)
		}
	}

	// A prompt whose questions are all answered is finished; clear it now
	// rather than on the next input, so Char.Menu reports it closed (#375).
	user.ClearFinishedPrompt()

	// If they had an input prompt, but now they don't, lets make sure to resend a status prompt
	if hadPrompt || (!hadPrompt && user.GetPrompt() != nil) {
		sendPrompt(user)
	}
	// Removing this as possibly redundant.
	// Leaving in case I need to remember that I did it...
	//connId := user.ConnectionId()
	//connections.SendTo([]byte(templates.AnsiParse(user.GetCommandPrompt(true))), connId)

}

func (w *World) processMobInput(mobInstanceId int, inputText string) {
	// No need to select the channel this way

	mob := mobs.GetInstance(mobInstanceId)
	if mob == nil { // Something went wrong. User not found.
		if !mobs.RecentlyDied(mobInstanceId) {
			mudlog.Error("Mob not found", "mobId", mobInstanceId, "where", "processMobInput()")
		}
		return
	}

	command := ""
	remains := ""

	handled := false
	var err error

	if len(inputText) > 0 {

		if before, after, ok := strings.Cut(inputText, " "); ok {
			command, remains = strings.ToLower(before), after
		} else {
			command = inputText
		}

		//mudlog.Info("World received mob input", "InputText", (inputText))

		handled, err = mobcommands.TryCommand(command, remains, mobInstanceId)
		if err != nil {
			mudlog.Warn("mob-TryCommand", "command", command, "remains", remains, "error", err.Error())
		}

	}

	if !handled && len(command) > 0 {
		noteUnhandledMobCommand(int(mob.MobId), command, remains)
	}

}

// unhandledMobCommands remembers which mob and command pairs were already
// logged, so a mob stuck on a bad verb logs it once, not every tick.
var unhandledMobCommands sync.Map

// noteUnhandledMobCommand logs a mob command nothing handled. Players used to
// see "<mob> looks a little confused (east )." (#302); now only the log does.
// Returns whether this call logged.
func noteUnhandledMobCommand(mobId int, command, remains string) bool {
	key := fmt.Sprintf("%d:%s", mobId, command)
	if _, seen := unhandledMobCommands.LoadOrStore(key, true); seen {
		return false
	}
	mudlog.Warn("mob-UnhandledCommand", "mobId", mobId, "command", command, "remains", remains)
	return true
}

func (w *World) UpdateStats() {
	s := web.GetStats()
	s.Reset()

	c := configs.GetNetworkConfig()

	for _, u := range users.GetAllActiveUsers() {
		s.OnlineUsers = append(s.OnlineUsers, u.GetOnlineInfo())
	}

	sort.Slice(s.OnlineUsers, func(i, j int) bool {
		if s.OnlineUsers[i].Role == users.RoleAdmin {
			return true
		}
		if s.OnlineUsers[j].Role == users.RoleAdmin {
			return false
		}
		return s.OnlineUsers[i].OnlineTime > s.OnlineUsers[j].OnlineTime
	})

	for _, t := range c.TelnetPort {
		p, _ := strconv.Atoi(t)
		if p > 0 {
			s.TelnetPorts = append(s.TelnetPorts, p)
		}
	}

	s.WebSocketPort = int(c.HttpPort)

	web.UpdateStats(s)
}

// Force disconnect a user (Makes them a zombie)
func (w *World) Kick(userId int, reason string) {

	user := users.GetByUserId(userId)
	if user == nil {
		return
	}

	users.SetZombieUser(userId)
	user.EventLog.Add(`conn`, fmt.Sprintf(`Kicked (%s)`, reason))

	connections.Kick(user.ConnectionId(), reason)
}

// Should only handle sending messages out to users
func (w *World) EventLoop() {

	w.eventRequeue = w.eventRequeue[:0]

	events.ProcessEvents()

	for _, e := range w.eventRequeue {
		events.AddToQueue(e)
	}

	clear(w.userInputEventTracker)
	clear(w.mobInputEventTracker)
}
