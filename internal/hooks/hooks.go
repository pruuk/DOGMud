package hooks

import (
	"github.com/GoMudEngine/GoMud/internal/caravan"
	"github.com/GoMudEngine/GoMud/internal/companionai"
	"github.com/GoMudEngine/GoMud/internal/conversation"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/follow"
	"github.com/GoMudEngine/GoMud/internal/forager"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/justice"
	"github.com/GoMudEngine/GoMud/internal/mutations"
	"github.com/GoMudEngine/GoMud/internal/splash"
)

// Register hooks here...
func RegisterListeners() {

	// Bonded AI companions: the aicompanion module asks hooks to bring a
	// fallen companion back, because hooks owns the spawn-and-restore code.
	companionai.SetRespawner(RespawnBondedCompanion)
	companionai.SetRejoiner(RejoinBondedCompanions)
	companionai.SetSnapshotter(SnapshotBondedCompanion)

	// Conditions
	events.RegisterListener(events.Condition{}, ApplyConditions)

	// U5c: attributed death, queued by ApplyHarm at the harm site and resolved
	// here rather than inline, so no instance despawns mid-loop.
	events.RegisterListener(events.CharacterDied{}, RouteAttributedDeath)

	// Splash scenes (terminal + screen-reader delivery; web goes via gmcp module)
	events.RegisterListener(splash.Splash{}, Splash_Deliver)

	// Mutation reveal (terminal ceremony/flourish; web card via gmcp module)
	events.RegisterListener(mutations.Gained{}, MutationGained_Reveal)
	// #680: a gained rank of a reserving mutation may crowd out companions.
	events.RegisterListener(mutations.Gained{}, MutationGained_ReleaseCompanions)
	// Gear a closed slot pushed into the pack (#481); queued by the round
	// tick's endOfRoundValidate, after any reveal.
	events.RegisterListener(displacedGearNotice{}, DisplacedGear_Notify)

	// RoomChange Listeners
	events.RegisterListener(events.RoomChange{}, LocationMusicChange)
	// O23: before CleanupEphemeralRooms, which forgets a freed copy's rooms.
	events.RegisterListener(events.RoomChange{}, ResetTutorialHomeOnLeave)
	events.RegisterListener(events.RoomChange{}, CleanupEphemeralRooms)
	events.RegisterListener(events.RoomChange{}, MobRoomChangeKnowledgeObservers)
	events.RegisterListener(events.RoomChange{}, MobRoomChangeFactsAutoWithdraw)
	// The follow engine (internal/follow): RoomChange (steps, and the shadow
	// arrival check, in the slot the shadow hook held), PlayerDespawn,
	// MobDeath, MobIdle (first) and NewRound.
	follow.RegisterListeners()
	events.RegisterListener(events.RoomChange{}, PresencePlayerEntry)
	events.RegisterListener(events.RoomChange{}, QuestRoomEnter)
	events.RegisterListener(events.RoomChange{}, LightNoticeOnMove)
	events.RegisterListener(events.RoomChange{}, StolenBaubleRecognition)
	events.RegisterListener(events.RoomChange{}, justice.LapseArrestStampOnMove)
	events.RegisterListener(events.RoomChange{}, MenuCloseOnRoomChange)

	// NewRound Listeners
	events.RegisterListener(events.NewRound{}, InactivePlayers)
	events.RegisterListener(events.NewRound{}, UpdateZoneMutators)
	events.RegisterListener(events.NewRound{}, CheckNewDay)
	events.RegisterListener(events.NewRound{}, CheckMoonPhase)
	events.RegisterListener(events.NewRound{}, CheckStorageFees)
	events.RegisterListener(events.NewRound{}, CheckAchievements)
	events.RegisterListener(events.NewRound{}, SpawnLootGoblin)
	events.RegisterListener(events.NewRound{}, UserRoundTick)
	events.RegisterListener(events.NewRound{}, MobRoundTick)
	events.RegisterListener(events.NewRound{}, HandleRespawns)
	//
	// Combat goes here
	//
	events.RegisterListener(events.NewRound{}, DoCombat)
	//
	// Done with combat
	//
	events.RegisterListener(events.NewRound{}, PresenceTick)
	events.RegisterListener(events.NewRound{}, AutoHeal)
	events.RegisterListener(events.NewRound{}, BloomTick) // Bloom drug: Crash, Withdrawal, decay
	events.RegisterListener(events.NewRound{}, BroadcastTips)
	events.RegisterListener(events.NewRound{}, IdleMobs)
	// Lighting 5e: item behaviour trees (worn, carried, mob-held, floor), and
	// a room's fixtures lit the moment the room joins the item index.
	events.RegisterListener(events.NewRound{}, ItemRoundTick)
	items.OnRoomHolderIndexed = EvaluateRoomFixtures
	// Item behaviour slice 2: equip and remove fire on_equip / on_unequip.
	events.RegisterListener(events.EquipmentChange{}, ItemEquipEvents)
	events.RegisterListener(events.NewRound{}, LightNoticeAttention)
	events.RegisterListener(events.MobIdle{}, HandleIdleMobs)
	events.RegisterListener(events.NewRound{}, FerryTick)     // Ferry vessels: schedule reconcile
	events.RegisterListener(events.NewRound{}, WarehouseTick) // Warehouse pools: accrual + dirty save
	// #514: damage-ended craft and salvage lines are sent after every other
	// NewRound listener (events.Last), so they read after the round's hit lines.
	// A Last listener runs after every non-Last one regardless of when either
	// registered; registration order alone would not do.
	events.RegisterListener(events.NewRound{}, FlushWorkInterruptNarration, events.Last)

	// Turn Hooks
	events.RegisterListener(events.NewTurn{}, CleanupZombies)
	events.RegisterListener(events.NewTurn{}, AutoSave)
	events.RegisterListener(events.NewTurn{}, PruneConditions)
	events.RegisterListener(events.NewTurn{}, SweepDialogueMemory)

	// ItemOwnership
	events.RegisterListener(events.ItemOwnership{}, CheckItemQuests)

	// MSP Sound
	events.RegisterListener(events.MSP{}, PlaySound)
	// Quest Events
	events.RegisterListener(events.Quest{}, HandleQuestUpdate)
	// A hand-in pitches the one next offer it unlocked (#375 P1)
	events.RegisterListener(events.TalkNextOffer{}, conversation.HandleTalkNextOffer)
	// An accepted offer for a held item brings the menu back with the hand-in (#375 phase 7 tier 1)
	events.RegisterListener(events.TalkMenuAgain{}, conversation.HandleTalkMenuAgain)
	// Spawn events
	events.RegisterListener(events.PlayerSpawn{}, HandleJoin)
	events.RegisterListener(events.PlayerSpawn{}, LightNoticeOnSpawn)
	// Player despawn: clear tracking/shadow state pointing at the leaving player
	events.RegisterListener(events.PlayerDespawn{}, PlayerDespawnTrackingCleanup)
	// Player despawn: tear down ephemeral jail cell + preserve sentence record
	events.RegisterListener(events.PlayerDespawn{}, PlayerDespawnJailCleanup)
	// Player despawn: a declared arrest does not survive logout (#241)
	events.RegisterListener(events.PlayerDespawn{}, justice.LapseArrestStampOnDespawn)
	events.RegisterListener(events.PlayerDespawn{}, LightNoticeOnDespawn)
	events.RegisterListener(events.PlayerDespawn{}, HandleLeave, events.Last) // This is a final listener, has to happen last

	// Day/Night cycle
	events.RegisterListener(events.DayNightCycle{}, NotifySunriseSunset)

	// Moon phase cycle (the three Witnesses)
	events.RegisterListener(events.MoonPhase{}, BroadcastMoonPhase)

	// Looking
	events.RegisterListener(events.Looking{}, HandleLookTips)

	// Messages
	events.RegisterListener(events.Message{}, Message_SendMessage)
	// The end of a typed line's reply: send it whole or a page at a time (#842)
	events.RegisterListener(events.InputDone{}, Pager_ReplyEnd)
	// Prompt
	events.RegisterListener(events.RedrawPrompt{}, RedrawPrompt_SendRedraw)

	// User Settings change
	events.RegisterListener(events.UserSettingChanged{}, ClearSettingCaches)

	// A reconnect continued a link-dead session whose new connection reported
	// a screen reader: turn it on from here, not from the login goroutine.
	events.RegisterListener(events.ScreenReaderReported{}, TurnOnReportedScreenReader)
	// Telnet NAWS / ANSI screen resize: send one-time small-screen notice on MainWorker (#777).
	events.RegisterListener(events.ScreenSizeChanged{}, ScreenSizeChangedNotice)

	events.RegisterListener(events.WebClientCommand{}, WebClientCommand_SendWebClientCommand)

	events.RegisterListener(events.CharacterCreated{}, BroadcastNewChar)
	events.RegisterListener(events.CharacterChanged{}, BroadcastNewChar)

	events.RegisterListener(events.Broadcast{}, Broadcast_SendToAll)
	events.RegisterListener(events.ChannelMessage{}, ChannelMessage_SendToAll)

	events.RegisterListener(events.RebuildMap{}, HandleMapRebuild)

	// Mob death: pack flee behavior (Stage 42.7)
	events.RegisterListener(events.MobDeath{}, PackFlee)

	// Mob death: quest engine notifications
	events.RegisterListener(events.MobDeath{}, MobDeathQuestNotify)

	// Mob death: companion cleanup (remove from owner's list + notify)
	events.RegisterListener(events.MobDeath{}, CompanionCleanup)

	// Mob death: faction rep bump for damagers + same-room party members
	events.RegisterListener(events.MobDeath{}, MobDeathFactionRep)

	// Mob death: auto-claim open bounties targeting the dead mob
	events.RegisterListener(events.MobDeath{}, MobDeathBountyClaim)

	// Mob death: clear tracking/shadow state pointing at the dead mob
	events.RegisterListener(events.MobDeath{}, MobDeathTrackingCleanup)

	// Mob death: pinnacle on_kill procs + last-kill round (hunger anchor)
	events.RegisterListener(events.MobDeath{}, MobDeathItemProcs)

	// Caravan: patrol-waypoint arrival drives vendor restocks + Fernway pickup
	events.RegisterListener(events.PatrolWaypointArrival{}, caravan.CaravanArrivalListener)
	// Caravan: runner-circuit completion returns residual cargo from Lars to wagon
	events.RegisterListener(events.PatrolCompleted{}, caravan.CaravanRunnerCompletionListener)

	// Forager: patrol-waypoint arrival drives per-vendor sell handoff
	events.RegisterListener(events.PatrolWaypointArrival{}, forager.ForagerArrivalListener)
	// Forager: oneshot delivery patrol completion advances forager_state
	events.RegisterListener(events.PatrolCompleted{}, forager.ForagerCompletionListener)

	// Skill use: quest engine notifications
	events.RegisterListener(events.SkillUsed{}, SkillUseQuestNotify)

	// Log tee to users
	events.RegisterListener(events.Log{}, FollowLogs)

	// Listener for debugging some stuff (catches all events)
	/*
		events.RegisterListener(nil, func(e events.Event) events.ListenerReturn {
			t := e.Type()
			if t != `NewTurn` && t != `Message` && t != `NewRound` && t != `Broadcast` {
				mudlog.Info("Event", "e.Type", e.Type(), "e", e)
			}
			return events.Continue
		})
	*/

}
