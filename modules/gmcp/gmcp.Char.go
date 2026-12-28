package gmcp

import (
	"maps"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/casing"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/plugins"
	"github.com/GoMudEngine/GoMud/internal/questengine"
	"github.com/GoMudEngine/GoMud/internal/quests"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/usercommands"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// Status values for a finished repeatable in Char.Quests (#375 P6).
const (
	questStatusReady   = "ready"
	questStatusWaiting = "waiting"
	// a quest finished for good: the Completed tab (plan 7)
	questStatusDone = "done"
)

// completedQuestRows are the Char.Quests rows for quests c has finished for
// good, for the web client's Completed tab (plan 7, owner P4), in
// usercommands.CompletedQuestIds order.
func completedQuestRows(c *characters.Character, lookup func(int) *quests.Quest) []GMCPCharModule_Payload_Quest {
	var rows []GMCPCharModule_Payload_Quest
	for _, id := range usercommands.CompletedQuestIds(c, lookup) {
		if q := lookup(id); q != nil {
			rows = append(rows, GMCPCharModule_Payload_Quest{Id: id, Name: q.Name, Repeatable: q.Repeatable, Status: questStatusDone})
		}
	}
	return rows
}

// finishedRepeatQuests are the Char.Quests rows for repeatables c has
// finished and holds no progress on, not secret and not at their cap,
// sorted by id. Done-for-good ones are left to completedQuestRows.
func finishedRepeatQuests(c *characters.Character, lookup func(int) *quests.Quest) []GMCPCharModule_Payload_Quest {
	progress := c.GetQuestProgress()
	var ids []int
	for id, n := range c.QuestCompletions {
		// A shelved run is set aside, not finished (#375 phase 5).
		if _, inProgress := progress[id]; n > 0 && !inProgress && !c.IsShelved(id) {
			ids = append(ids, id)
		}
	}
	sort.Ints(ids)
	var rows []GMCPCharModule_Payload_Quest
	for _, id := range ids {
		q := lookup(id)
		if q == nil || !q.Repeatable || q.Secret || c.RepeatCapReached(q) {
			continue
		}
		status := questStatusReady
		if c.QuestCooldownActive(id) {
			status = questStatusWaiting
		}
		rows = append(rows, GMCPCharModule_Payload_Quest{Id: id, Name: q.Name, Repeatable: true, Status: status})
	}
	return rows
}

// pendingCharSpawnRefresh tracks userIds that spawned but may not have received
// their initial full Char push yet (e.g. a web client whose websocket GMCP frame
// raced the login burst, so isGMCPEnabled was still false at PlayerSpawn time).
// Without this, the Status panel header + conditions only recover when a
// later CharacterChanged fires (e.g. a condition add/refresh). The next NewRound
// re-pushes "Char" once for these users and clears them, guaranteeing delivery
// after the connection is GMCP-ready. Mirrors the pattern in gmcp.Automation.go.
// Steady-state cost is zero once drained.
var (
	pendingCharSpawnRefresh   = map[int]struct{}{}
	pendingCharSpawnRefreshMu sync.Mutex
)

// ////////////////////////////////////////////////////////////////////
// NOTE: The init function in Go is a special function that is
// automatically executed before the main function within a package.
// It is used to initialize variables, set up configurations, or
// perform any other setup tasks that need to be done before the
// program starts running.
// ////////////////////////////////////////////////////////////////////
func init() {

	//
	// We can use all functions only, but this demonstrates
	// how to use a struct
	//
	g := GMCPCharModule{
		plug: plugins.New(`gmcp.Char`, `1.0`),
	}

	events.RegisterListener(events.EquipmentChange{}, g.equipmentChangeHandler)
	events.RegisterListener(events.ItemOwnership{}, g.ownershipChangeHandler)

	events.RegisterListener(events.PlayerSpawn{}, g.playerSpawnHandler)
	events.RegisterListener(events.CharacterVitalsChanged{}, g.vitalsChangedHandler)
	events.RegisterListener(events.CharacterTrained{}, g.charTrainedHandler)
	events.RegisterListener(GMCPCharUpdate{}, g.buildAndSendGMCPPayload)
	events.RegisterListener(events.CharacterStatsChanged{}, g.statsChangeHandler)
	events.RegisterListener(events.CharacterChanged{}, g.charChangeHandler)
	events.RegisterListener(events.ConditionsTriggered{}, g.conditionTriggeredHandler)
	events.RegisterListener(events.ConditionsEnded{}, g.conditionsEndedHandler)
	// Char.Quests carries the quest marker's next_room / next_dir, and BOTH are
	// computed from where the player is standing at send time. Without this the
	// payload only ever refreshed when a quest changed, so the next-step arrow
	// froze the moment the player walked: after one step it still named the room
	// they had just entered, and the client drew a zero-length arrow on their own
	// node. Re-push on every room change so the arrow tracks them.
	events.RegisterListener(events.RoomChange{}, g.roomChangeHandler)
	// Re-push the full Char payload once on the round following spawn so the
	// initial login push lands reliably even if the first GMCP frame raced the
	// connection setup (otherwise the status panel header + conditions stay
	// blank until a later CharacterChanged event).
	events.RegisterListener(events.NewRound{}, g.newRoundHandler)
	// Char.Vitals on change, checked once a round: see gmcp.CharVitalsWatch.go.
	events.RegisterListener(events.NewRound{}, g.vitalsWatchHandler)
	events.RegisterListener(events.PlayerDespawn{}, g.vitalsWatchDespawnHandler)

	events.RegisterListener(events.Quest{}, g.questProgressHandler)

	// Char.Sight: the player's light band for the web client's Game-window
	// border (lighting plan 5d, ruling D7). lightnotice.Check queues the
	// event only when the band changes.
	events.RegisterListener(events.SightBandChanged{}, g.sightBandChangedHandler)

	// Char.Info carries the screen reader setting; re-push it when the
	// setting changes, so the web client switches its mode to match.
	events.RegisterListener(events.UserSettingChanged{}, g.userSettingChangedHandler)

}

type GMCPCharModule struct {
	// Keep a reference to the plugin when we create it so that we can call ReadBytes() and WriteBytes() on it.
	plug *plugins.Plugin
}

// Tell the system a wish to send specific GMCP Update data
type GMCPCharUpdate struct {
	UserId     int
	Identifier string
}

func (g GMCPCharUpdate) Type() string { return `GMCPCharUpdate` }

func (g *GMCPCharModule) questProgressHandler(e events.Event) events.ListenerReturn {

	evt, typeOk := e.(events.Quest)
	if !typeOk {
		return events.Continue // Return false to stop halt the event chain for this event
	}

	if evt.UserId == 0 {
		return events.Continue
	}

	events.AddToQueue(GMCPCharUpdate{
		UserId:     evt.UserId,
		Identifier: `Char.Quests`,
	})

	return events.Continue
}

// userSettingChangedHandler pushes Char.Info when a player's screen reader
// setting changes (set screenreader, or turned on at login or creation).
func (g *GMCPCharModule) userSettingChangedHandler(e events.Event) events.ListenerReturn {
	evt, typeOk := e.(events.UserSettingChanged)
	if !typeOk || evt.UserId == 0 || !strings.EqualFold(evt.Name, `screenreader`) {
		return events.Continue
	}
	events.AddToQueue(GMCPCharUpdate{
		UserId:     evt.UserId,
		Identifier: `Char.Info`,
	})
	return events.Continue
}

// sightBandChangedHandler pushes Char.Sight when a player's light band
// changes. Not on Char.Vitals: that rides every pool change and would
// recompute the room's light on each.
func (g *GMCPCharModule) sightBandChangedHandler(e events.Event) events.ListenerReturn {

	evt, typeOk := e.(events.SightBandChanged)
	if !typeOk {
		return events.Continue
	}

	if evt.UserId == 0 {
		return events.Continue
	}

	events.AddToQueue(GMCPCharUpdate{
		UserId:     evt.UserId,
		Identifier: `Char.Sight`,
	})

	return events.Continue
}

// roomChangeHandler re-pushes Char.Quests when a player moves.
//
// The quest marker's next_room and next_dir are derived from the player's
// CURRENT room (ResolveDestination in the Char.Quests build), so they are stale
// the instant the player takes a step. Only Char.Quests is re-sent — not the
// whole Char node — because movement already pushes Room.Info and Zone.Map, and
// a full Char push on every step would be pointless traffic.
func (g *GMCPCharModule) roomChangeHandler(e events.Event) events.ListenerReturn {

	evt, typeOk := e.(events.RoomChange)
	if !typeOk {
		mudlog.Error("Event", "Expected Type", "RoomChange", "Actual Type", e.Type())
		return events.Cancel
	}

	// Mobs moving are not our concern; only players carry a quest panel.
	if evt.MobInstanceId > 0 || evt.UserId == 0 {
		return events.Continue
	}

	events.AddToQueue(GMCPCharUpdate{
		UserId:     evt.UserId,
		Identifier: `Char.Quests`,
	})

	return events.Continue
}

func (g *GMCPCharModule) conditionTriggeredHandler(e events.Event) events.ListenerReturn {

	evt, typeOk := e.(events.ConditionsTriggered)
	if !typeOk {
		return events.Continue // Return false to stop halt the event chain for this event
	}

	if evt.UserId == 0 {
		return events.Continue
	}

	events.AddToQueue(GMCPCharUpdate{
		UserId:     evt.UserId,
		Identifier: `Char.Conditions, Char.RecentConditions`,
	})

	return events.Continue
}

// conditionsEndedHandler refreshes Char.RecentConditions when conditions end so
// the web client's Recent tab reflects newly expired renewable effects.
func (g *GMCPCharModule) conditionsEndedHandler(e events.Event) events.ListenerReturn {
	evt, typeOk := e.(events.ConditionsEnded)
	if !typeOk || evt.UserId == 0 {
		return events.Continue
	}
	events.AddToQueue(GMCPCharUpdate{
		UserId:     evt.UserId,
		Identifier: `Char.RecentConditions`,
	})
	return events.Continue
}

func (g *GMCPCharModule) charChangeHandler(e events.Event) events.ListenerReturn {

	evt, typeOk := e.(events.CharacterChanged)
	if !typeOk {
		return events.Continue // Return false to stop halt the event chain for this event
	}

	if evt.UserId == 0 {
		return events.Continue
	}

	events.AddToQueue(GMCPCharUpdate{
		UserId:     evt.UserId,
		Identifier: `Char`,
	})

	return events.Continue
}

func (g *GMCPCharModule) vitalsChangedHandler(e events.Event) events.ListenerReturn {

	evt, typeOk := e.(events.CharacterVitalsChanged)
	if !typeOk {
		return events.Continue // Return false to stop halt the event chain for this event
	}

	if evt.UserId == 0 {
		return events.Continue
	}

	// Changing equipment might affect stats, inventory, maxhp/maxmp etc
	events.AddToQueue(GMCPCharUpdate{
		UserId:     evt.UserId,
		Identifier: `Char.Vitals, Char.Conditions`,
	})

	return events.Continue
}

func (g *GMCPCharModule) ownershipChangeHandler(e events.Event) events.ListenerReturn {

	evt, typeOk := e.(events.ItemOwnership)
	if !typeOk {
		return events.Continue // Return false to stop halt the event chain for this event
	}

	// Refresh the whole inventory: get/drop/give can move items between the
	// backpack, the potion bandolier, and the component bag, so the worn
	// sub-containers need to refresh too.
	events.AddToQueue(GMCPCharUpdate{
		UserId:     evt.UserId,
		Identifier: `Char.Inventory`,
	})

	return events.Continue
}

func (g *GMCPCharModule) statsChangeHandler(e events.Event) events.ListenerReturn {

	evt, typeOk := e.(events.CharacterStatsChanged)
	if !typeOk {
		return events.Continue // Return false to stop halt the event chain for this event
	}

	if evt.UserId == 0 {
		return events.Continue
	}

	// Changing equipment might affect stats, inventory, maxhp/maxmp etc
	events.AddToQueue(GMCPCharUpdate{UserId: evt.UserId, Identifier: `Char.Stats, Char.Vitals, Char.Inventory.Backpack.Summary`})

	return events.Continue
}

func (g *GMCPCharModule) equipmentChangeHandler(e events.Event) events.ListenerReturn {

	evt, typeOk := e.(events.EquipmentChange)
	if !typeOk {
		return events.Continue // Return false to stop halt the event chain for this event
	}

	if evt.UserId == 0 {
		return events.Continue
	}

	statsToChange := ``

	if len(evt.ItemsRemoved) > 0 || len(evt.ItemsWorn) > 0 {
		statsToChange += `Char.Inventory, Char.Stats, Char.Vitals`
	} else if evt.StateOnly {
		statsToChange += `Char.Inventory`
	}

	// If only gold or bank changed
	if evt.BankChange != 0 || evt.GoldChange != 0 {
		if statsToChange != `` {
			statsToChange += `, `
		}
		statsToChange += `Char.Worth`
	}

	if statsToChange != `` {
		// Changing equipment might affect stats, inventory, maxhp/maxmp etc
		events.AddToQueue(GMCPCharUpdate{
			UserId:     evt.UserId,
			Identifier: statsToChange,
		})
	}

	return events.Continue
}

func (g *GMCPCharModule) charTrainedHandler(e events.Event) events.ListenerReturn {

	evt, typeOk := e.(events.CharacterTrained)
	if !typeOk {
		return events.Continue // Return false to stop halt the event chain for this event
	}

	if evt.UserId == 0 {
		return events.Continue
	}

	// Changing equipment might affect stats, inventory, maxhp/maxmp etc
	events.AddToQueue(GMCPCharUpdate{UserId: evt.UserId, Identifier: `Char.Stats, Char.Worth, Char.Vitals, Char.Inventory.Backpack.Summary`})

	return events.Continue
}
func (g *GMCPCharModule) playerSpawnHandler(e events.Event) events.ListenerReturn {

	evt, typeOk := e.(events.PlayerSpawn)
	if !typeOk {
		return events.Continue // Return false to stop halt the event chain for this event
	}

	if evt.UserId == 0 {
		return events.Continue
	}

	// Send full update now (covers telnet/Mudlet clients that have already
	// negotiated GMCP)...
	events.AddToQueue(GMCPCharUpdate{
		UserId:     evt.UserId,
		Identifier: `Char`,
	})

	// ...and queue a one-shot re-push for the next round, which guarantees
	// delivery for web clients once the connection is settled.
	pendingCharSpawnRefreshMu.Lock()
	pendingCharSpawnRefresh[evt.UserId] = struct{}{}
	pendingCharSpawnRefreshMu.Unlock()

	return events.Continue
}

func (g *GMCPCharModule) newRoundHandler(e events.Event) events.ListenerReturn {

	if _, typeOk := e.(events.NewRound); !typeOk {
		return events.Continue
	}

	pendingCharSpawnRefreshMu.Lock()
	if len(pendingCharSpawnRefresh) == 0 {
		pendingCharSpawnRefreshMu.Unlock()
		return events.Continue
	}
	userIds := make([]int, 0, len(pendingCharSpawnRefresh))
	for userId := range pendingCharSpawnRefresh {
		userIds = append(userIds, userId)
	}
	pendingCharSpawnRefresh = map[int]struct{}{}
	pendingCharSpawnRefreshMu.Unlock()

	for _, userId := range userIds {
		events.AddToQueue(GMCPCharUpdate{
			UserId:     userId,
			Identifier: `Char`,
		})
	}

	return events.Continue
}

func (g *GMCPCharModule) buildAndSendGMCPPayload(e events.Event) events.ListenerReturn {

	evt, typeOk := e.(GMCPCharUpdate)
	if !typeOk {
		mudlog.Error("Event", "Expected Type", "GMCPCharUpdate", "Actual Type", e.Type())
		return events.Cancel
	}

	if evt.UserId < 1 {
		return events.Continue
	}

	// Make sure they have this gmcp module enabled.
	user := users.GetByUserId(evt.UserId)
	if user == nil {
		return events.Continue
	}

	if !isGMCPEnabled(user.ConnectionId()) {
		return events.Cancel
	}

	if len(evt.Identifier) >= 4 {

		for identifier := range strings.SplitSeq(evt.Identifier, `,`) {

			identifier = strings.TrimSpace(identifier)
			if identifier == `` {
				continue
			}

			payload, moduleName := g.GetCharNode(user, identifier)

			// Note what Char.Vitals now says, so the round watcher
			// (vitalsWatchHandler) only pushes again when it changes.
			switch p := payload.(type) {
			case *GMCPCharModule_Payload_Vitals:
				recordSentVitals(evt.UserId, *p)
			case GMCPCharModule_Payload:
				if p.Vitals != nil {
					recordSentVitals(evt.UserId, *p.Vitals)
				}
			}

			events.AddToQueue(GMCPOut{
				UserId:  evt.UserId,
				Module:  moduleName,
				Payload: payload,
			})

		}

	}

	return events.Continue
}

func (g *GMCPCharModule) GetCharNode(user *users.UserRecord, gmcpModule string) (data any, moduleName string) {

	all := strings.EqualFold(gmcpModule, `Char`)

	payload := GMCPCharModule_Payload{}

	if all || g.wantsGMCPPayload(`Char.Info`, gmcpModule) {
		payload.Info = &GMCPCharModule_Payload_Info{
			Account: user.Username,
			Name:    user.Character.Name,
			Class:   skills.GetTitle(user.Character.Mutations, user.Character.GetAllSkillRanks(), user.Character.Stats),
			Race:    casing.Title(user.Character.Species()),

			ScreenReader: user.ScreenReader,
		}

		if !all {
			return payload.Info, `Char.Info`
		}
	}

	if all || g.wantsGMCPPayload(`Char.Pets`, gmcpModule) {

		payload.Pets = []GMCPCharModule_Payload_Pet{}

		if user.Character.Pet.Exists() {

			p := GMCPCharModule_Payload_Pet{
				Name:   user.Character.Pet.Name,
				Type:   user.Character.Pet.Type,
				Hunger: `full`,
			}

			payload.Pets = append(payload.Pets, p)
		}

		if !all {
			return payload.Pets, `Char.Pets`
		}
	}

	if all || g.wantsGMCPPayload(`Char.Enemies`, gmcpModule) {

		payload.Enemies = []GMCPCharModule_Enemy{}

		aggroMobInstanceId := user.Character.CurrentCombatTarget().MobInstanceId

		if roomInfo := rooms.LoadRoom(user.Character.RoomId); roomInfo != nil {

			// Owner ruling 4 (2026-09-20): Char.Enemies rides the same sight
			// gate as the fight prompt's {target} token
			// (userrecord.prompt.go promptTargetSight / messaging.ReaderSight).
			// Without this, GMCP undid the darkness work: room text read
			// "Something slashes you!" while a modern client's enemy panel
			// showed the mob by name with a live HP bar. Computed once per
			// call, not per mob -- it depends only on the viewer and room.
			sight := messaging.ReaderSight(user.Character, roomInfo)
			canSee := sight == messaging.SightFull

			for _, mobInstanceId := range roomInfo.GetMobs(rooms.FindFighting) {
				mob := mobs.GetInstance(mobInstanceId)
				if mob == nil {
					continue
				}
				// A hidden mob the viewer does not perceive has no row at
				// all, as the room lines name it to nobody: a hidden caster
				// is in combat for its whole fold (owner ruling R6, messaging
				// M6 slice 4), and a row would leak its name and health.
				if !user.Character.Perceives(&mob.Character) {
					continue
				}

				e := GMCPCharModule_Enemy{
					Id:      mob.ShorthandId(),
					Name:    mob.Character.Name,
					Hp:      mob.Character.DisplayHealth(),
					MaxHp:   mob.Character.HealthMax.Value,
					Engaged: mob.InstanceId == aggroMobInstanceId,
				}

				if !canSee {
					// Keep the row (a scripted client must still see the
					// fight is ongoing) but strip identity and health, the
					// same two things the prompt withholds. The name is
					// what the combat lines call it at this sight, "a
					// figure" at shapes and "something" with none (#455).
					//
					// Zeroed, not omitted. TestCharVitals_ZeroPoolsAreSentAsZero
					// (gmcp.Vitals_test.go) documents a real incident: a
					// client that merges each payload over the last one kept
					// rendering a stale prior HP reading when a field
					// dropped out of the JSON. Omitting Hp/MaxHp here would
					// reopen exactly that hole -- a caching client would
					// keep showing the last SIGHTED reading straight through
					// a blind stretch, which is a worse leak than a
					// misleading 0. A 0 is at least uniformly wrong, not a
					// stale truth.
					e.Name = messaging.UnseenNoun(sight)
					e.Hp = 0
					e.MaxHp = 0
				}

				payload.Enemies = append(payload.Enemies, e)
			}

		}

		if !all {
			return payload.Enemies, `Char.Enemies`
		}

	}

	// Allow specifically updating the Backpack Summary
	if strings.EqualFold(`Char.Inventory.Backpack.Summary`, gmcpModule) {

		payload.Inventory = &GMCPCharModule_Payload_Inventory{
			Backpack: &GMCPCharModule_Payload_Inventory_Backpack{
				Summary: GMCPCharModule_Payload_Inventory_Backpack_Summary{
					Count: len(user.Character.Items),
					Max:   int(user.Character.CarryCapacity()),
				},
			},
		}

		return payload.Inventory.Backpack.Summary, `Char.Inventory.Backpack.Summary`
	}

	if all || g.wantsGMCPPayload(`Char.Inventory`, gmcpModule) || g.wantsGMCPPayload(`Char.Inventory.Backpack`, gmcpModule) {

		payload.Inventory = &GMCPCharModule_Payload_Inventory{

			Backpack: &GMCPCharModule_Payload_Inventory_Backpack{
				Items:         []GMCPCharModule_Payload_Inventory_Item{},
				HasEquippable: hasEquippableItem(user.Character.Items),
				Summary: GMCPCharModule_Payload_Inventory_Backpack_Summary{
					Count: len(user.Character.Items),
					Max:   int(user.Character.CarryCapacity()),
				},
			},

			Worn:         buildWornSlots(user.Character),
			Bandolier:    buildBandolierContainer(user.Character, user.UserId),
			ComponentBag: buildComponentBagContainer(user.Character, user.UserId),
		}

		payload.Inventory.Backpack.Items = buildBackpackItems(user.Character, user.UserId)

		if !all {

			if strings.EqualFold(`Char.Inventory.Backpack`, gmcpModule) {
				return payload.Inventory.Backpack, `Char.Inventory.Backpack`
			}

			return payload.Inventory, `Char.Inventory`
		}
	}

	if all || g.wantsGMCPPayload(`Char.Stats`, gmcpModule) {

		payload.Stats = &GMCPCharModule_Payload_Stats{
			Strength:   user.Character.Stats.Strength.ValueAdj,
			Dexterity:  user.Character.Stats.Dexterity.ValueAdj,
			Perception: user.Character.Stats.Perception.ValueAdj,
			Vitality:   user.Character.Stats.Vitality.ValueAdj,
			Willpower:  user.Character.Stats.Willpower.ValueAdj,
			Charisma:   user.Character.Stats.Charisma.ValueAdj,
		}

		if !all {
			return payload.Stats, `Char.Stats`
		}
	}

	if all || g.wantsGMCPPayload(`Char.Vitals`, gmcpModule) {

		v := buildVitalsPayload(user.Character)
		payload.Vitals = &v

		if !all {
			return payload.Vitals, `Char.Vitals`
		}
	}

	if all || g.wantsGMCPPayload(`Char.Worth`, gmcpModule) {

		payload.Worth = &GMCPCharModule_Payload_Worth{
			Gold: user.Character.Gold,
			Bank: user.Character.Bank,
		}

		if !all {
			return payload.Worth, `Char.Worth`
		}
	}

	if all || g.wantsGMCPPayload(`Char.Quests`, gmcpModule) {

		payload.Quests = []GMCPCharModule_Payload_Quest{}

		engine := questengine.GetEngine()
		focusId := user.Character.GetFocusQuestId()

		for questId, questStep := range user.Character.GetQuestProgress() {

			// This loop is the active list, so it skips "end": finished
			// quests are sent as "done" rows by completedQuestRows below.
			if questStep == "end" {
				continue
			}

			qDef := engine.GetQuest(questId)
			if qDef == nil {
				continue
			}

			// Secret quests are not sent.
			if qDef.Secret {
				continue
			}

			// The player's own side only (#958), as the quest log counts.
			completedSteps, totalSteps := qDef.StepProgress(questStep, user.Character.GetQuestFlag)

			questPayload := GMCPCharModule_Payload_Quest{
				Id:          questId,
				Name:        qDef.Name,
				Repeatable:  qDef.Repeatable,
				Description: qDef.Description,
				Completion:  0,
				Focused:     questId == focusId,
				Abandonable: usercommands.Abandonable(user.Character, questId),
			}

			if step, ok := qDef.Step(questStep); ok {
				questPayload.Description = step.Description
				questPayload.Hint = messaging.SelectTouchVariant(step.Hint, user.HasTouchDeck())
			}
			questPayload.Progress = engine.UserStepProgress(user, questId, questStep)

			if totalSteps > 0 {
				// Scale THEN floor — the old `Floor(ratio) * 100` floored the 0..1
				// ratio to 0 for anything under 100%, so every in-progress quest
				// reported 0% (the panel's progress bars never filled).
				questPayload.Completion = int(math.Floor(float64(completedSteps) / float64(totalSteps) * 100))
			}

			// Destination data is computed for the focused quest only (#375 phase 4).
			if questPayload.Focused {
				if d := engine.ResolveDestination(user, questId, questStep); d.Kind != questengine.DestNone {
					questPayload.TargetKind = string(d.Kind)
					questPayload.TargetLabel = d.Label
					if questPayload.TargetLabel == "" {
						questPayload.TargetLabel = d.Npc
					}
					questPayload.TargetRooms = d.ZoneRooms
					questPayload.Inside = d.Inside
					questPayload.Guide = questengine.GuideLine(d)
					questPayload.TargetRoom = d.Pin
					questPayload.NextRoom = d.NextRoom
					questPayload.NextDir = d.NextDir
				}
			}

			// Add to the returned output
			payload.Quests = append(payload.Quests, questPayload)
		}

		// Finished repeatables, below the active list (#375 P6).
		payload.Quests = append(payload.Quests, finishedRepeatQuests(user.Character, quests.GetQuestById)...)
		payload.Quests = append(payload.Quests, completedQuestRows(user.Character, quests.GetQuestById)...)

		if !all {
			return payload.Quests, `Char.Quests`
		}
	}

	if all || g.wantsGMCPPayload(`Char.Skills`, gmcpModule) {

		payload.Skills = map[string]string{}
		for skillName, rank := range user.Character.Skills {
			payload.Skills[skillName] = skills.GetSkillRankDescription(rank)
		}

		if !all {
			return payload.Skills, `Char.Skills`
		}
	}

	if all || g.wantsGMCPPayload(`Char.Conditions`, gmcpModule) {

		payload.Conditions = buildConditionsPayload(user.Character, user)

		if !all {
			return payload.Conditions, `Char.Conditions`
		}
	}

	if all || g.wantsGMCPPayload(`Char.RecentConditions`, gmcpModule) {

		recent := buildRecentConditionsPayload(user)
		payload.RecentConditions = &recent

		if !all {
			return recent, `Char.RecentConditions`
		}
	}

	if all || g.wantsGMCPPayload(`Char.Sight`, gmcpModule) {

		payload.Sight = &GMCPCharModule_Payload_Sight{Band: sightBand(user.Character)}

		if !all {
			return payload.Sight, `Char.Sight`
		}
	}

	// If we reached this point and Char wasn't requested, we have a problem.
	if !all {
		mudlog.Error(`gmcp.Char`, `error`, `Bad module requested`, `module`, gmcpModule)
	}

	return payload, `Char`
}

// wantsGMCPPayload(`Char.Info`, `Char`) compares case-insensitively on full
// match or dot-delimited prefix so mixed-case sub-packages like
// `Char.RecentConditions` never lose their canonical casing (CAR A-001).
func (g *GMCPCharModule) wantsGMCPPayload(packageToConsider string, packageRequested string) bool {

	if strings.EqualFold(packageToConsider, packageRequested) {
		return true
	}

	if len(packageToConsider) <= len(packageRequested) {
		return false
	}

	return packageToConsider[len(packageRequested)] == '.' &&
		strings.EqualFold(packageToConsider[:len(packageRequested)], packageRequested)
}

type GMCPCharModule_Payload struct {
	Info             *GMCPCharModule_Payload_Info      `json:"Info,omitempty"`
	Enemies          []GMCPCharModule_Enemy            `json:"Enemies,omitempty"`
	Inventory        *GMCPCharModule_Payload_Inventory `json:"Inventory,omitempty"`
	Stats            *GMCPCharModule_Payload_Stats     `json:"Stats,omitempty"`
	Vitals           *GMCPCharModule_Payload_Vitals    `json:"Vitals,omitempty"`
	Worth            *GMCPCharModule_Payload_Worth     `json:"Worth,omitempty"`
	Quests           []GMCPCharModule_Payload_Quest    `json:"Quests,omitempty"`
	Pets             []GMCPCharModule_Payload_Pet      `json:"Pets,omitempty"`
	Skills           map[string]string                 `json:"Skills,omitempty"`
	Conditions       map[string]GMCPCondition          `json:"Conditions,omitempty"`
	RecentConditions *[]GMCPRecentCondition            `json:"RecentConditions,omitempty"`
	Sight            *GMCPCharModule_Payload_Sight     `json:"Sight,omitempty"`
}

// /////////////////
// Char.Conditions
// /////////////////
//
// One entry per held record, keyed by its visible name (a repeated name takes
// a `#n` suffix). This is the former Char.Affects shape plus Duration, the
// qualitative word the retired Char.Conditions list carried; a permanent condition
// reports DurationMax/DurationLeft -1 and Duration "sustained".
type GMCPCondition struct {
	Id           int            `json:"id,omitempty"`
	Name         string         `json:"name"`
	Description  string         `json:"description"`
	DurationMax  int            `json:"duration_max"`
	DurationLeft int            `json:"duration_cur"`
	Duration     string         `json:"duration"` // "sustained", "briefly", "for a while", "extended"
	Type         string         `json:"type"`
	Mods         map[string]int `json:"affects"`
	Renewable    bool           `json:"renewable,omitempty"`
	RenewCmd     string         `json:"renew_cmd,omitempty"`
}

// GMCPRecentCondition is one recently ended renewable effect for the Conditions
// panel's Recent tab (plan 4d, R4/R5).
type GMCPRecentCondition struct {
	Id          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	RenewCmd    string `json:"renew_cmd"`
}

// conditionDurationLabel converts a record's time left to a qualitative label:
// a permanent record (a worn item's, or a potion the Vitalis Bandolier holds)
// is "sustained"; a timed one is "briefly" at 3 rounds or fewer, its last
// round included, "for a while" at 4 to 10, and "extended" beyond. Permanence
// is the record's own flag, never 0 rounds left: a timed record in its last
// round has 0 left and used to read "sustained" just before it ended.
func conditionDurationLabel(permanent bool, rounds int) string {
	switch {
	case permanent:
		return "sustained"
	case rounds <= 3:
		return "briefly"
	case rounds <= 10:
		return "for a while"
	default:
		return "extended"
	}
}

// buildConditionsPayload builds Char.Conditions for one character. One
// payload, one source: condition records ARE the conditions, so this map is
// everything the client used to get as Char.Affects plus the qualitative
// duration word the old Char.Conditions list carried. ConditionSpec.Listed decides
// what appears, the same predicate the in-game `conditions` command uses, so
// the web client and the text list show the same records. The map is keyed by
// the plain spec name (a repeat takes a `#n` suffix); the entry's name is
// conditions.DisplayName, which appends a stacking record's live count.
func buildConditionsPayload(ch *characters.Character, user *users.UserRecord) map[string]GMCPCondition {
	held := make(map[string]GMCPCondition)
	if ch == nil {
		return held
	}
	c := configs.GetTimingConfig()

	nameIncrement := 0
	for _, condition := range ch.GetConditions() {

		conditionSpec := conditions.GetConditionSpec(condition.ConditionId)
		if conditionSpec == nil || !conditionSpec.Listed() {
			continue
		}

		timeLeft, timeMax := -1, -1
		roundsLeft := 0

		if !condition.Permanent {
			var totalRounds int
			roundsLeft, totalRounds = conditions.GetDurations(condition, conditionSpec)
			if roundsLeft < 0 {
				roundsLeft = 0
			}
			timeMax = c.RoundsToSeconds(totalRounds)
			timeLeft = c.RoundsToSeconds(roundsLeft)
		}

		conditionSource := condition.Source
		if conditionSource == `` {
			conditionSource = `unknown`
		}
		cond := GMCPCondition{
			Id:           condition.ConditionId,
			Name:         conditions.DisplayName(condition, conditionSpec),
			Description:  conditionSpec.Description,
			DurationMax:  timeMax,
			DurationLeft: timeLeft,
			// "sustained" for a permanent record, the same word the old
			// condition list used for a permanent entry.
			Duration: conditionDurationLabel(condition.Permanent, roundsLeft),
			Type:     conditionSource,
		}
		if user != nil {
			if ro, ok := buttons.QualifiesActiveRenewOffer(user, condition.ConditionId, condition.SpellId, condition.Source, condition.Permanent); ok {
				cond.Renewable = true
				cond.RenewCmd = ro.Line
			}
		}

		cond.Mods = make(map[string]int)
		maps.Copy(cond.Mods, conditionSpec.StatMods)

		key := conditionSpec.Name
		if _, ok := held[key]; ok {
			nameIncrement++
			key += `#` + strconv.Itoa(nameIncrement)
		}

		held[key] = cond
	}

	return held
}

// buildRecentConditionsPayload returns the session-scoped list of recently
// ended renewable effects for user, always returning a non-nil slice so JSON
// marshaling produces [] (never null) to clear stale client state (plan 4d).
func buildRecentConditionsPayload(user *users.UserRecord) []GMCPRecentCondition {
	out := make([]GMCPRecentCondition, 0)
	if user == nil {
		return out
	}
	for _, ro := range buttons.RecentRenewOffers(user.UserId) {
		desc := ``
		if spec := conditions.GetConditionSpec(ro.ConditionId); spec != nil {
			desc = spec.Description
		}
		out = append(out, GMCPRecentCondition{
			Id:          ro.ConditionId,
			Name:        ro.Name,
			Description: desc,
			RenewCmd:    ro.Line,
		})
	}
	return out
}

// /////////////////
// Char.Info
// /////////////////
type GMCPCharModule_Payload_Info struct {
	Account string `json:"account,omitempty"`
	Name    string `json:"name,omitempty"`
	Class   string `json:"class,omitempty"`
	Race    string `json:"race,omitempty"`
	// ScreenReader is the account's screen reader setting. Always sent,
	// false included, so the web client on every device follows it.
	ScreenReader bool `json:"screenreader"`
}

// /////////////////
// Char.Enemies
// /////////////////
type GMCPCharModule_Enemy struct {
	Id      string `json:"id"`
	Name    string `json:"name"`
	Hp      int    `json:"hp"`
	MaxHp   int    `json:"hp_max"`
	Engaged bool   `json:"engaged"`
}

// /////////////////
// Char.Inventory
// /////////////////
type GMCPCharModule_Payload_Inventory struct {
	Worn         []GMCPCharModule_Payload_Slot              `json:"Worn"`
	Bandolier    *GMCPCharModule_Payload_Container          `json:"Bandolier,omitempty"`
	ComponentBag *GMCPCharModule_Payload_Container          `json:"ComponentBag,omitempty"`
	Backpack     *GMCPCharModule_Payload_Inventory_Backpack `json:"Backpack,omitempty"`
}

// GMCPCharModule_Payload_Slot is one equipment slot in eq/worn order. Item is
// null when the slot is empty. Mutation-gated slots (extra arms/wrists, tail)
// are only emitted when the character actually has that slot.
type GMCPCharModule_Payload_Slot struct {
	Slot    string                                 `json:"slot"`    // display label e.g. "Weapon","Arm 3"
	SlotKey string                                 `json:"slotKey"` // "weapon","offhand","extraarm1",...
	Item    *GMCPCharModule_Payload_Inventory_Item `json:"item"`    // null when empty
}

// GMCPCharModule_Payload_Container is a sub-inventory carried by a worn item
// (potion bandolier, component bag).
type GMCPCharModule_Payload_Container struct {
	Items   []GMCPCharModule_Payload_Inventory_Item           `json:"items,omitempty"`
	Summary GMCPCharModule_Payload_Inventory_Backpack_Summary `json:"Summary,omitempty"`
}

type GMCPCharModule_Payload_Inventory_Backpack struct {
	Items         []GMCPCharModule_Payload_Inventory_Item           `json:"items,omitempty"`
	HasEquippable bool                                              `json:"hasEquippable"`
	Summary       GMCPCharModule_Payload_Inventory_Backpack_Summary `json:"Summary,omitempty"`
}

// hasEquippableItem reports whether list holds at least one equippable item.
func hasEquippableItem(list []items.Item) bool {
	for _, itm := range list {
		if itm.IsValid() && itm.GetSpec().IsEquippable() {
			return true
		}
	}
	return false
}

type GMCPCharModule_Payload_Inventory_Backpack_Summary struct {
	Count int `json:"count,omitempty"`
	Max   int `json:"max,omitempty"`
}

type GMCPCharModule_Payload_Inventory_Item struct {
	Id      string   `json:"id"`
	Handle  string   `json:"handle"` // opaque per-instance target token (item UUID)
	Name    string   `json:"name"`
	Type    string   `json:"type"`
	SubType string   `json:"subtype"`
	Uses    int      `json:"uses"`
	UsesMax int      `json:"usesMax"` // spec starting/max charges; 0 = not a charged item
	Details []string `json:"details"`
	// Stack is the stable key of this item's stack by items.Stacks, the one
	// stacking rule (items.Stack.Key; pack, bandolier and bag only; worn
	// slots leave it empty). The panel draws one tile per Stack; a touch
	// deck item button carries the same key.
	Stack string `json:"stack"`
	// Mark is the stack's items.Stack.Marks joined by ", ": inventory's own
	// words ("turned", "quest gear") that tell same-named tiles apart.
	Mark string `json:"mark,omitempty"`
	// Hoodable and Hooded report a worn hooded lantern's state for the
	// Equipment panel's Hood/Unhood action (touch plan 3g-3, §10.4).
	Hoodable bool `json:"hoodable,omitempty"`
	Hooded   bool `json:"hooded,omitempty"`
}

// stackItems builds the payload items for one container's list, giving each
// its stack's key and mark from items.Stacks (spoiled: the character's
// SpoiledNow for the pack and bandolier, nil for the bag). Names are the
// viewer's own (NameFor: a finder-only bauble).
func stackItems(list []items.Item, spoiled func(items.Item) bool, viewerUserId int) []GMCPCharModule_Payload_Inventory_Item {
	out := make([]GMCPCharModule_Payload_Inventory_Item, len(list))
	for i, itm := range list {
		out[i] = newInventory_Item(itm)
		out[i].Name = itm.NameFor(viewerUserId)
	}
	for _, s := range items.Stacks(list, spoiled) {
		key, mark := s.Key(), s.Mark()
		for _, idx := range s.Members {
			out[idx].Stack = key
			out[idx].Mark = mark
		}
	}
	return out
}

// buildBackpackItems returns the pack's payload items, stacked as inventory
// stacks them.
func buildBackpackItems(c *characters.Character, viewerUserId int) []GMCPCharModule_Payload_Inventory_Item {
	return stackItems(c.Items, c.SpoiledNow(), viewerUserId)
}

func newInventory_Item(itm items.Item) GMCPCharModule_Payload_Inventory_Item {

	itmSpec := itm.GetSpec()
	d := GMCPCharModule_Payload_Inventory_Item{
		Id:      itm.ShorthandId(),
		Handle:  itm.UUID.String(),
		Name:    itm.Name(),
		Type:    string(itmSpec.Type),
		SubType: string(itmSpec.Subtype),
		Uses:    itm.Uses,
		UsesMax: itmSpec.Uses, // spec's starting count = max charges
		Details: []string{},
	}

	if !itm.Uncursed && itmSpec.Cursed {
		d.Details = append(d.Details, `cursed`)
	}

	if itmSpec.QuestToken != `` {
		d.Details = append(d.Details, `quest`)
	}

	return d
}

// newInventory_ItemPtr returns a pointer to the item payload for an occupied
// slot, or nil when the slot is empty/disabled (ItemId < 1 covers both the
// empty zero-value and the negative ItemDisabledSlot sentinel).
func newInventory_ItemPtr(itm items.Item) *GMCPCharModule_Payload_Inventory_Item {
	if itm.ItemId < 1 {
		return nil
	}
	d := newInventory_Item(itm)
	return &d
}

// buildWornSlots emits the equipment slots in worn.go/eq order. Base slots are
// always present (Item nil when empty); mutation-gated slots (extra arms,
// extra wrists, tail) are only emitted when the character has them, so the
// list stays in eq order.
func buildWornSlots(c *characters.Character) []GMCPCharModule_Payload_Slot {

	slots := make([]GMCPCharModule_Payload_Slot, 0, 26)

	// Mutation-slot predicates: ExtraArms count is derived/capped in
	// validateMutationSlots; tail presence is the "tail" mutation key.
	_, hasTail := c.Mutations["tail"]

	// includeSlot decides whether a given slot key is emitted for this
	// character. Base slots are always present; mutation-gated slots
	// (extra arms/wrists) appear per ExtraArms count, and tail/legs are
	// XOR-gated on the tail mutation. The slot list + labels themselves
	// come from characters.Worn.AllSlots() (single source of truth).
	includeSlot := func(key string) bool {
		switch key {
		case `extraarm1`, `extrawrist1`:
			return c.ExtraArms >= 1
		case `extraarm2`, `extrawrist2`:
			return c.ExtraArms >= 2
		case `extraarm3`, `extrawrist3`:
			return c.ExtraArms >= 3
		case `extraarm4`, `extrawrist4`:
			return c.ExtraArms >= 4
		case `tail`:
			return hasTail
		case `legs`:
			return !hasTail
		default:
			return true
		}
	}

	for _, s := range c.Equipment.AllSlots() {
		if !includeSlot(s.Key) {
			continue
		}
		itemPtr := newInventory_ItemPtr(*s.Item)
		if itemPtr != nil && s.Key == `light` {
			itemPtr.Hoodable, itemPtr.Hooded = c.HoodedLanternState()
		}
		slots = append(slots, GMCPCharModule_Payload_Slot{
			Slot:    s.Label,
			SlotKey: s.Key,
			Item:    itemPtr,
		})
	}

	return slots
}

// buildBandolierContainer returns the potion bandolier sub-inventory when a
// bandolier belt is worn, or nil otherwise.
func buildBandolierContainer(c *characters.Character, viewerUserId int) *GMCPCharModule_Payload_Container {

	beltSpec := c.Equipment.Belt.GetSpec()
	if !beltSpec.IsBandolier {
		return nil
	}

	cont := &GMCPCharModule_Payload_Container{
		Items: []GMCPCharModule_Payload_Inventory_Item{},
		Summary: GMCPCharModule_Payload_Inventory_Backpack_Summary{
			Count: len(c.PotionItems),
			Max:   beltSpec.BandolierCapacity,
		},
	}
	cont.Items = stackItems(c.PotionItems, c.SpoiledNow(), viewerUserId)
	return cont
}

// buildComponentBagContainer returns the component-bag sub-inventory when a
// component bag is worn, or nil otherwise.
func buildComponentBagContainer(c *characters.Character, viewerUserId int) *GMCPCharModule_Payload_Container {

	if c.Equipment.ComponentBag.ItemId < 1 {
		return nil
	}

	contents := c.GetComponentBagContents()
	cont := &GMCPCharModule_Payload_Container{
		Items: []GMCPCharModule_Payload_Inventory_Item{},
		Summary: GMCPCharModule_Payload_Inventory_Backpack_Summary{
			Count: len(contents),
			Max:   c.Equipment.ComponentBag.GetSpec().BagCapacity,
		},
	}
	cont.Items = stackItems(contents, nil, viewerUserId) // nothing in the bag reads spoiled
	return cont
}

// /////////////////
// Char.Stats
// /////////////////
type GMCPCharModule_Payload_Stats struct {
	Strength   int `json:"strength,omitempty"`
	Dexterity  int `json:"dexterity,omitempty"`
	Perception int `json:"perception,omitempty"`
	Vitality   int `json:"vitality,omitempty"`
	Willpower  int `json:"willpower,omitempty"`
	Charisma   int `json:"charisma,omitempty"`
}

// /////////////////
// Char.Vitals
// /////////////////
// NOTHING in this struct carries `omitempty`, and that is deliberate.
//
// Char.Vitals is a full-state SNAPSHOT, not a delta: it is republished
// whenever a pool moves, and a GMCP client is expected to render whatever the
// latest payload says. Under `omitempty` a value of zero drops the key
// entirely, and a client that merges each payload over its previous state
// (which is the normal Mudlet/Mudslinger idiom) then keeps displaying the last
// non-zero reading. That inverts the meaning of the message at the exact
// moment it matters most: a playtest observed
// `{"hp":118,"hp_max":437,"stamina_max":429,...}` with no `stamina` key at all
// when stamina was genuinely exhausted, so the client's stamina bar stayed
// where it was while the character could not afford to act.
//
// The `*_reserved` fields are included in that rule even though a zero there
// arguably means "no reservation" rather than "an empty pool". The same latch
// applies: a reservation that ENDS must be observable, and under `omitempty`
// the transition from a live reservation to none is transmitted as silence,
// leaving a stale reserved band drawn on the client's bar. "No reservation" is
// represented faithfully and unambiguously by an explicit 0, and three extra
// integer keys per payload is not a bandwidth argument worth having.
//
// Toxicity already carried an "always present" comment; the rest of the struct
// now matches it, as does GMCPPartyModule_Payload_Vitals, which never had
// `omitempty` on its percentages. Do not add `omitempty` back to any field
// here.
type GMCPCharModule_Payload_Vitals struct {
	Hp            int `json:"hp"`
	HpMax         int `json:"hp_max"`
	Stamina       int `json:"stamina"`
	StaminaMax    int `json:"stamina_max"`
	Conviction    int `json:"conviction"`
	ConvictionMax int `json:"conviction_max"`

	HpReserved         int `json:"hp_reserved"`
	StaminaReserved    int `json:"stamina_reserved"`
	ConvictionReserved int `json:"conviction_reserved"`

	// Toxicity severity band: "clear", "queasy", "sick", or "critical".
	// Always present so the web client can track transitions.
	Toxicity string `json:"toxicity"`
}

// /////////////////
// Char.Worth
// /////////////////
type GMCPCharModule_Payload_Worth struct {
	Gold int `json:"gold_carry,omitempty"`
	Bank int `json:"gold_bank,omitempty"`
}

// /////////////////
// Char.Quests
// /////////////////
type GMCPCharModule_Payload_Quest struct {
	Id         int    `json:"id"`
	Name       string `json:"name"`
	Repeatable bool   `json:"repeatable,omitempty"` // the panel tags it "(repeatable)" (#375 P6)
	// Status is set only on a finished quest: "ready" (a repeatable that can
	// be taken again), "waiting" (a repeatable on cooldown) or "done"
	// (finished for good, plan 7). Such a row has no description, hint or
	// target and cannot be focused (#375 P6).
	Status      string `json:"status,omitempty"`
	Description string `json:"description"`
	Completion  int    `json:"completion"`
	Hint        string `json:"hint,omitempty"`
	// Progress is "Roots gathered: 2 of 5" on a step reached by a count or
	// explore trigger, else omitted (#375 phase 3b slice 4).
	Progress string `json:"progress,omitempty"`
	Focused  bool   `json:"focused,omitempty"`
	// Abandonable: the player may set this quest aside (#375 phase 5): active,
	// not secret, offered by some NPC.
	Abandonable bool `json:"abandonable,omitempty"`
	// Focused quest only; omitted/zero when there is no resolvable target.
	TargetRoom int    `json:"target_room,omitempty"`
	NextRoom   int    `json:"next_room,omitempty"`
	NextDir    string `json:"next_dir,omitempty"`
	// #375 phase 4 (focused quest only). TargetRoom is the nearest room of the
	// destination on the player's map (0 when it lies in another zone).
	TargetKind  string `json:"target_kind,omitempty"`  // anywhere, room, mob, area, zone, unknown
	TargetLabel string `json:"target_label,omitempty"` // area or zone name, else the NPC's name
	TargetRooms []int  `json:"target_rooms,omitempty"` // the destination's rooms in this zone (map wash)
	Inside      bool   `json:"inside,omitempty"`
	Guide       string `json:"guide,omitempty"` // questengine.GuideLine, the quest log's line
}

// /////////////////
// Char.Pets
// /////////////////
type GMCPCharModule_Payload_Pet struct {
	Name   string `json:"name"`
	Type   string `json:"type"`
	Hunger string `json:"hunger"`
}

// /////////////////
// Char.Sight
// /////////////////
//
// The player's own light band, one field (lighting plan 5d, ruling D7):
// "dark", "shapes", "faces" or "dazzled" (messaging.Band.String()). The web
// client tints the Game window's border by it. It carries nothing about the
// room's contents: the text already tells the player how well they see.
type GMCPCharModule_Payload_Sight struct {
	Band string `json:"band"`
}

// sightBand is messaging.LightBand for a character in its current room. A
// room that is not loaded reads as faces, LightBand's own nil-room default;
// the nil is passed as an untyped nil, never a typed nil *rooms.Room, which
// LightBand would dereference.
func sightBand(c *characters.Character) string {
	if room := rooms.LoadRoom(c.RoomId); room != nil {
		return messaging.LightBand(c, room).String()
	}
	return messaging.LightBand(c, nil).String()
}
