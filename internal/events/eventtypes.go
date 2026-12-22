package events

import (
	"slices"
	"strconv"
	"time"

	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/state"
)

// EVENT DEFINITIONS FOLLOW
// NOTE: If you give an event the following receiver function: `UniqueID() string`
//
//	      It will become a "unique event", meaning only one can be in the event queue
//			 at a time matching the string return value.
//		 Example: See `RedrawPrompt`
//
// Used to apply or remove conditions
type Condition struct {
	UserId        int
	MobInstanceId int
	ConditionId   int
	Source        string // optional source such as spell,
	SpellId       string // canonical spell id when applied by a spell door (touch plan 3g-2, D5)
	// DurationMult scales how long the condition lasts. 0 or 1 means the authored
	// duration; anything else scales TriggersLeft, as Character.AddConditionScaled
	// does. Carried on the event so scaled applications still travel the one
	// door that narrates the start.
	DurationMult float64
	// Magnitude is the per-instance strength for a record whose effects read
	// it, and Triggers the exact trigger count (for a one-round record, the
	// rounds); either non-zero routes the event
	// through AddConditionMagnitude. Zero both means the DurationMult path.
	Magnitude float64
	Triggers  int
	// TickScale scales a tick_pool condition's per-round amount, computed
	// where the condition lands (Condition_ApplyConditions). 0 means 1.0.
	// Spells pass the caster's spellTickScale; potions and hazards pass none.
	TickScale float64
	// LifeEpoch is the holder's Character.LifeEpoch when the condition was queued.
	// The producers stamp it; ApplyConditions refuses the event if the holder has
	// died since, because the condition was aimed at a life that has ended.
	LifeEpoch uint64
	// Caster is who cast the condition (messaging M6 slice 1). ApplyConditions
	// stamps it on the record, a damage-over-time tick credits it with the
	// harm, and the start lines name it. An on-hit mutation condition names
	// the attacker who landed the hit. Zero for a potion, hazard or anything
	// else nobody cast.
	Caster state.ActorRef
	// CasterCrit puts the critical marker on the caster's start line, which
	// replaces the spell's own "takes effect" line (owner ruling R11).
	CasterCrit bool
	// CastStart marks a spell that sent no lines of its own because this
	// condition's start lines tell every audience (owner ruling R11). Those
	// lines are the cast's only lines, so ApplyConditions tells them even when
	// the record is already held: two casts in one round both judge the
	// holder unaffected before either event lands. A refresh without it stays
	// silent.
	CastStart bool
}

func (b Condition) Type() string { return `Condition` }

type ConditionsTriggered struct {
	UserId        int
	MobInstanceId int
	ConditionIds  []int
}

func (b ConditionsTriggered) Type() string { return `ConditionsTriggered` }

// EndedCondition describes one condition record that ended in the player prune
// pass without NoRenew (natural expiry or external dispel; touch plan 3g-2, D4).
type EndedCondition struct {
	ConditionId int
	SpellId     string
	Source      string
	Renewable   bool // precomputed in NewTurn_PruneConditions before emitting
}

// ConditionsEnded fires after the player prune pass for every ended condition
// eligible for auto-renew / Char.Event (D4, D5).
type ConditionsEnded struct {
	UserId int
	Round  uint64
	Ended  []EndedCondition
}

// Type returns the event bus type name for ConditionsEnded.
func (c ConditionsEnded) Type() string { return `ConditionsEnded` }

// CorpseCreated fires when a creature corpse is laid in a room (touch plan
// 3g-2, D2, P23). Player corpses never emit it.
type CorpseCreated struct {
	RoomId        int
	Serial        uint64
	MobId         int
	CorpseName    string
	CharacterName string
	KillerUserIds []int
}

// Type returns the event bus type name for CorpseCreated.
func (c CorpseCreated) Type() string { return `CorpseCreated` }

// AutomationChanged fires when a user's macros/aliases/ticks/triggers change,
// so the Char.Automation GMCP payload can be re-pushed.
type AutomationChanged struct {
	UserId int
}

func (a AutomationChanged) Type() string { return `AutomationChanged` }

// MenuChanged fires when a player's first game menu or prompt opens (Open
// true) or the last one closes (Open false). gmcp pushes it as Char.Menu so
// the web client pauses ticks and triggers while a menu is open (#375).
type MenuChanged struct {
	UserId int
	Open   bool
}

func (m MenuChanged) Type() string { return `MenuChanged` }

// CombatStateChanged fires when a player goes into a fight (InCombat true)
// or out of one (InCombat false): their CombatPhase crossed Idle, as
// Character.IsInCombat reads it. Moves inside a fight (a retarget, a flee
// attempt) do not fire it. internal/characters queues it from the combat
// observer (WireBusyObservers); gmcp pushes Char.Buttons and Commands.State
// at once, since a re-commit by a mob's swing lands after the round's own
// check of both (#779, plan 3c).
type CombatStateChanged struct {
	UserId   int
	InCombat bool
}

// Type names the event for the listener registry.
func (c CombatStateChanged) Type() string { return `CombatStateChanged` }

// InputDone is queued after the server has handled one typed web client line
// (plan 6, spec 2026-11-14 R6). gmcp pushes it as Char.Input.Done {seq, menu}
// so the phone keyboard can wait for its own line. It carries the line's
// number, never its text (R7). It is queued at InputDonePriority.
type InputDone struct {
	UserId int
	Seq    uint64
}

func (i InputDone) Type() string { return `InputDone` }

// InputDonePriority is the queue priority of InputDone: after every event that
// writes a command's text or opens a menu (the highest is 50 today), before
// the prompt redraw at 100. A guard test in the root package fails if any
// other call queues at or above it.
const InputDonePriority = 99

// Used for giving/taking quest progress
type Quest struct {
	UserId     int
	QuestToken string
	// MarkerOnly signals that this event exists solely to refresh the
	// Char.Quests GMCP minimap marker after a mid-quest step advance. The grant,
	// banner, and rewards were already applied synchronously by questengine
	// GrantQuest, so HandleQuestUpdate skips it (avoiding a double banner) while
	// the GMCP quest-progress handler still refreshes the marker.
	MarkerOnly bool
	// PreGranted says the producer already set this token on the player (a
	// behaviour tree's grant_quest, the quest engine's end step), so
	// HandleQuestUpdate runs the banner and rewards although the token is
	// held. Without it a held token is a repeat grant and changes nothing
	// (#660: the new-quest banner printed twice).
	PreGranted bool
}

func (q Quest) Type() string { return `Quest` }

// TalkNextOffer brings the talk back after a hand-in that granted FinalToken
// (#375 phase 2): the handler pitches the one next offer that token opened on
// the NPC, or re-shows the talk menu. It is queued at TalkNextOfferPriority, so
// it runs after the token has landed with its completion banner and reward
// lines (priority 0) and before a menu shown last (priority 50).
type TalkNextOffer struct {
	UserId        int
	MobInstanceId int
	FinalToken    string
}

func (t TalkNextOffer) Type() string { return `TalkNextOffer` }

// TalkNextOfferPriority is the queue priority of TalkNextOffer.
const TalkNextOfferPriority = 45

// TalkMenuAgain re-shows an NPC's talk menu after a choice that granted a quest
// token other than a hand-in, such as an accepted offer (it first served an
// offer for an item the player already holds, #375 phase 7 tier 1).
// It is queued at TalkNextOfferPriority so the grant and the step start have run
// first: the hand-in they opened is on the menu, and a quest_granted trigger
// that moves the step (a trainer's own offer skips the arrival talk, #940) has
// run before the menu is drawn.
type TalkMenuAgain struct {
	UserId        int
	MobInstanceId int
}

func (t TalkMenuAgain) Type() string { return `TalkMenuAgain` }

// For special room-targetting actions
type RoomAction struct {
	RoomId       int
	SourceUserId int
	SourceMobId  int
	Action       string
	Details      any
	ReadyTurn    uint64
}

func (r RoomAction) Type() string { return `RoomAction` }

// Used for Input from players/mobs
type Input struct {
	UserId        int
	MobInstanceId int
	InputText     string
	ReadyTurn     uint64
	Flags         EventFlag
	// Seq numbers a web client's line: the count of text frames its
	// connection has sent, the same count the client keeps (plan 6, R7).
	// 0 for telnet and for lines the game queues itself.
	Seq uint64
	// Owner is what a touch choice press answers (plan 3f, C8): the open
	// game menu, a prompt question's menu or the question, or a page stop,
	// as users.UserRecord.AnswerOwner returned it when the press's id was
	// issued. world.processInput refuses the press when that is no longer
	// what the player's next line would answer. nil for every other line.
	Owner any
}

func (i Input) Type() string { return `Input` }

// When a skill is used by a player
type SkillUsed struct {
	UserId  int
	Skill   skills.SkillTag
	Details string // usually the specific sub-command of the skill
}

func (i SkillUsed) Type() string { return `SkillUsed` }

// Messages that are intended to reach all users on the system
type Broadcast struct {
	Text             string
	TextScreenReader string // optional text for screenreader friendliness
	IsCommunication  bool
	SourceIsMod      bool
	SkipLineRefresh  bool
}

func (b Broadcast) Type() string { return `Broadcast` }

// ChannelMessage is a global chat-channel line for terminal fan-out. Recipients
// are filtered per-user by their channel toggle in ChannelMessage_SendToAll. The
// web/GMCP delivery goes through the separate Communication event.
type ChannelMessage struct {
	Channel      string // channel name, e.g. "newbie"
	SourceUserId int
	Name         string // sender display name
	Text         string // fully-formatted, ansi-tagged line (ends with CRLF)
}

func (c ChannelMessage) Type() string { return `ChannelMessage` }

type Message struct {
	UserId         int
	ExcludeUserIds []int
	// OnlyUserIds, when not empty, is the allow-list of a RoomId message:
	// only these players may read it, and only while they are in the room at
	// delivery (#781 D43). A player who walks in between queueing and
	// delivery is in no allow-list, so a line meant for a few (the name of a
	// secret exit, for those who found it) never reaches them. Empty: every
	// player in the room, as before. ExcludeUserIds still applies. Read it
	// through AddressedTo.
	OnlyUserIds     []int
	RoomId          int
	Text            string
	IsQuiet         bool // whether it can only be heard by superior "hearing"
	IsCommunication bool // If true, this is a communication such as "say" or "emote"
	// Reply is set by AddToQueue, never by a sender: the message was queued
	// for UserId while their typed line was being handled, so it is part of
	// that line's reply and may be paged (#842, OpenReply).
	Reply bool
	// Units is set only on a game menu's text (users.OpenMenu, plan 3f
	// option A): the line counts, in order, of the stretches the pager keeps
	// on one page (menu.RenderParts), adding up to the text's lines. nil for
	// every other message.
	Units []int
	// Card is set with Units when the menu is a card: it has an entry for
	// the touch deck's back slot (menu.Entry.Back; an offer's or a sale's
	// Accept, Topics and Leave, C55, C100). The pager's stop line then
	// says "q Choose", not "q Topics" (C71, C99, C101).
	Card bool
}

func (m Message) Type() string { return `Message` }

// HiddenFromDeafened reports whether a listener under the Deafened moderation
// flag must not receive m: it is player chatter (IsCommunication) and they
// are deafened. The one statement of the rule; hooks/Message_SendMessages.go
// applies it on both of its branches and tests read it rather than copy it.
func (m Message) HiddenFromDeafened(deafened bool) bool {
	return m.IsCommunication && deafened
}

// AddressedTo reports whether the player userId, found in the room at
// delivery, is one m is addressed to: not in ExcludeUserIds and, when
// OnlyUserIds is set, in it. The one statement of the RoomId addressing rule;
// hooks/Message_SendMessages.go applies it and tests read it rather than copy
// it. The room check, IsQuiet and the deafen filter stay with the deliverer.
func (m Message) AddressedTo(userId int) bool {
	if slices.Contains(m.ExcludeUserIds, userId) {
		return false
	}
	return len(m.OnlyUserIds) == 0 || slices.Contains(m.OnlyUserIds, userId)
}

type Communication struct {
	SourceUserId        int    // User that sent the message
	SourceMobInstanceId int    // Mob that sent the message
	TargetUserId        int    // Sent to only 1 person
	CommType            string // say, party, broadcast, whisper, shout
	Name                string
	Message             string
	SpeakerHidden       bool // a say spoken while still hidden: no listener but the speaker learns who (#252)
	// ExcludeUserIds lists players who did not receive the room line: the
	// listeners an ambient say was over budget for (#317). The GMCP say
	// lane and the AI companion leave them out too. Empty for every other
	// line.
	ExcludeUserIds []int
}

func (m Communication) Type() string { return `Communication` }

// Special commands that only the webclient is equipped to handle
type WebClientCommand struct {
	ConnectionId uint64
	Text         string
}

func (w WebClientCommand) Type() string { return `WebClientCommand` }

// Messages that are intended to reach all users on the system
type System struct {
	Command     string
	Data        any
	Description string
}

func (s System) Type() string { return `System` }

// Payloads describing sound/music to play
type MSP struct {
	UserId    int
	SoundType string // SOUND or MUSIC
	SoundFile string
	Volume    int    // 1-100
	Category  string // special category/type for MSP string
}

func (m MSP) Type() string { return `MSP` }

// MoveCause says why a RoomChange's mover moved (follow unification 1.3
// step 1). Followers step only after a walk. CauseOther is the zero value,
// so any move that names no cause pulls no follower.
type MoveCause int

const (
	CauseOther MoveCause = iota // recall, teleport, death, arrest, script, ferry, relocation
	CauseWalk                   // an exit taken by Go (player or mob)
	CauseFlee                   // a successful flee through an exit
)

// Fired whenever a mob or player changes rooms
type RoomChange struct {
	UserId        int
	MobInstanceId int
	FromRoomId    int
	ToRoomId      int
	Unseen        bool
	Cause         MoveCause
}

func (r RoomChange) Type() string { return `RoomChange` }

// Fired every new round
type NewRound struct {
	RoundNumber uint64
	TimeNow     time.Time
}

func (n NewRound) Type() string { return `NewRound` }

// Each new turn (TurnMs in config.yaml)
type NewTurn struct {
	TurnNumber uint64
	TimeNow    time.Time
}

func (n NewTurn) Type() string { return `NewTurn` }

// Anytime a mob is idle
type MobIdle struct {
	MobInstanceId int
}

func (i MobIdle) Type() string { return `MobIdle` }

// PatrolWaypointArrival fires once when a patrol-running mob reaches a
// waypoint room and enters the dwell phase. Consumers filter by
// ArrivalEvent name. Empty ArrivalEvent fires regardless — useful for
// debug subscribers but skipped by name-filtered consumers. Chunk 3.7.
type PatrolWaypointArrival struct {
	MobInstanceId int
	PatrolId      string
	WaypointIdx   int
	RoomId        int
	ArrivalEvent  string
}

func (e PatrolWaypointArrival) Type() string { return "PatrolWaypointArrival" }

// PatrolCompleted fires once when a oneshot patrol exhausts its last
// waypoint's dwell. Consumers (outer state machines) read this to
// advance their own state. The patrol executor clears the mob's
// PatrolId before emitting, so the mob is back in the "no patrol"
// state when the listener sees the event. Chunk 3.8.
type PatrolCompleted struct {
	MobInstanceId int
	PatrolId      string
	RoomId        int
}

func (e PatrolCompleted) Type() string { return "PatrolCompleted" }

// Gained or lost an item
type EquipmentChange struct {
	UserId        int
	MobInstanceId int
	GoldChange    int
	BankChange    int
	ItemsWorn     []items.Item
	ItemsRemoved  []items.Item
	// StateOnly marks an in-place worn-item state change (such as hooding or
	// unhooding a lantern) that needs a Char.Inventory GMCP refresh without
	// firing equip/unequip lifecycle hooks (touch plan 3g-3, §10.4).
	StateOnly bool
}

func (i EquipmentChange) Type() string { return `EquipmentChange` }

// Gained or lost an item
type ItemOwnership struct {
	UserId        int
	MobInstanceId int
	Item          items.Item
	Gained        bool
	Reason        string // #375 3a: how the item arrived (acquire.AcquireReason); "" for losses
}

func (i ItemOwnership) Type() string { return `ItemOwnership` }

// StorageItemSeized is emitted by the storage-fee hook when a stored slot is
// seized from a player who can't pay their bank-storage rent AND the slot's
// aggregate value (spec.Value * Count) clears the StorageSeizureMinValue floor.
// The auctions module listens and enqueues it onto the auction block. Sub-floor
// slots are disposed by the hook and never emit this event.
type StorageItemSeized struct {
	UserId int        // ex-owner; surplus after the lien returns here
	Item   items.Item // the seized item (a single representative of the stack)
	Count  int        // stack count seized (>=1); the winner receives all Count units
	Owed   int        // this lot's lien — unpaid rent to recoup from the sale before surplus
}

func (s StorageItemSeized) Type() string { return `StorageItemSeized` }

// Triggered by a script
type ScriptedEvent struct {
	Name string
	Data map[string]any
}

func (s ScriptedEvent) Type() string { return `ScriptedEvent` }

// Entered the world
type PlayerSpawn struct {
	UserId        int
	ConnectionId  uint64
	RoomId        int
	Username      string
	CharacterName string
}

func (p PlayerSpawn) Type() string { return `PlayerSpawn` }

// Left the world
type PlayerDespawn struct {
	UserId        int
	RoomId        int
	Username      string
	CharacterName string
	TimeOnline    string
}

func (p PlayerDespawn) Type() string { return `PlayerDespawn` }

type Log struct {
	FollowAdd    connections.ConnectionId
	FollowRemove connections.ConnectionId
	Level        string
	Data         []any
}

func (l Log) Type() string { return `Log` }

type PlayerDeath struct {
	UserId        int
	RoomId        int
	Username      string
	CharacterName string
	Permanent     bool
	KilledByUsers []int
}

func (l PlayerDeath) Type() string { return `PlayerDeath` }

type MobDeath struct {
	MobId         int
	InstanceId    int
	RoomId        int
	CharacterName string
	PlayerDamage  map[int]int
	// KillerMobInstanceId is the InstanceId of the mob that dealt the
	// killing blow, or 0 if the killer was a player (or attribution is
	// unclear). Populated from the dead mob's Aggro.MobInstanceId at
	// the moment of death — imperfect (last-aggro-target, not last-hit),
	// but workable for 4.5 seeder rules. Chunk 4.5.
	KillerMobInstanceId int
}

func (l MobDeath) Type() string { return `MobDeath` }

// CharacterDied fires when harm drives a character's health below 1. The death
// itself is resolved by the CharacterDied listener, NOT at the harm site,
// because Die despawns mobs synchronously (Death_MobInstanceCleanup) and would
// remove instances from under any loop damaging several targets — the AoE loop
// in usercommands.Throw is a live example.
//
// Killer is carried as plain ids rather than a state.ActorRef to match every
// other event in this file and to keep the events package free of a state
// import. The listener rebuilds the ActorRef.
//
// A zero killer is meaningful: environmental harm with no source is anonymous
// by truth, which is a different thing from the anonymity-by-accident U5c
// removes.
type CharacterDied struct {
	UserId        int // victim, if a player
	MobInstanceId int // victim, if a mob

	KillerUserId        int
	KillerMobInstanceId int

	Overkill int    // how far below zero the LETHAL blow drove health
	Trigger  string // life.TriggerHealthZero
}

func (c CharacterDied) Type() string { return `CharacterDied` }

type DayNightCycle struct {
	IsSunrise bool
	Day       int
	Month     int
	Year      int
	Time      string
}

func (l DayNightCycle) Type() string { return `DayNightCycle` }

// MoonPhase is fired when a Witness crosses a new-moon or full-moon boundary.
type MoonPhase struct {
	MoonName  string // "Swiftmoon" | "The Wanderer" | "The Eye"
	PhaseName string // "new" | "full"
	IsFull    bool
	IsNew     bool
}

func (m MoonPhase) Type() string { return `MoonPhase` }

type Looking struct {
	UserId int
	RoomId int
	Target string
	Hidden bool
}

func (l Looking) Type() string { return `Looking` }

// Fired after creating a new character and giving the character a name.
type CharacterCreated struct {
	UserId        int
	CharacterName string
}

func (p CharacterCreated) Type() string { return `CharacterCreated` }

// Fired when a character alt change has occured.
type CharacterChanged struct {
	UserId            int
	LastCharacterName string
	CharacterName     string
}

func (p CharacterChanged) Type() string { return `CharacterChanged` }

type UserSettingChanged struct {
	UserId int
	Name   string
}

func (i UserSettingChanged) Type() string { return `UserSettingChanged` }

// ScreenReaderReported asks MainWorker to turn on a logged-in user's screen
// reader setting because their new connection reported a screen reader. Login
// queues it when it continues a link-dead session already in the world, which
// the connection goroutine must not write (inputhandlers.loginWithScreenReader).
type ScreenReaderReported struct {
	UserId int
}

// Type names the event.
func (s ScreenReaderReported) Type() string { return `ScreenReaderReported` }

// Health, mana, etc.
type CharacterVitalsChanged struct {
	UserId int
}

func (p CharacterVitalsChanged) Type() string { return `CharacterVitalsChanged` }

// SightBandChanged says a player's light band (messaging.LightBand: dark,
// shapes, faces or dazzled) differs from the one last reported. Queued by
// lightnotice.Check; the GMCP module answers it with Char.Sight, the web
// client's Game-window border (lighting plan 5d, ruling D7).
type SightBandChanged struct {
	UserId int
}

func (p SightBandChanged) Type() string { return `SightBandChanged` }

// Health, mana, etc.
type CharacterTrained struct {
	UserId int
}

func (p CharacterTrained) Type() string { return `CharacterTrained` }

// any stats or healthmax etc. have changed
type CharacterStatsChanged struct {
	UserId int
}

func (p CharacterStatsChanged) Type() string { return `CharacterStatsChanged` }

// any stats or healthmax etc. have changed
type PartyUpdated struct {
	Action  string // create, disband, membership
	UserIds []int
}

func (p PartyUpdated) Type() string { return `PartyUpdated` }

type Party struct {
	LeaderUserId  int
	UserIds       []int
	InviteUserIds []int
	AutoAttackers []int
	Position      map[int]string
}

func (p Party) Type() string { return `Party` }

// Rebuilds mapper for a given RoomId
// NOTE: RoomId should USUALLY be the Room's Zone.RootRoomId
type RebuildMap struct {
	MapRootRoomId int
	SkipIfExists  bool
}

func (r RebuildMap) Type() string { return `RebuildMap` }
func (r RebuildMap) UniqueID() string {
	return `RebuildMap-` + strconv.Itoa(r.MapRootRoomId) + `-` + strconv.FormatBool(r.SkipIfExists)
}

type RedrawPrompt struct {
	UserId        int
	OnlyIfChanged bool
}

func (l RedrawPrompt) Type() string     { return `RedrawPrompt` }
func (l RedrawPrompt) UniqueID() string { return `RedrawPrompt-` + strconv.Itoa(l.UserId) }

// MobAISignal is fired when a combat-relevant event occurs for a mob's AI system.
type MobAISignal struct {
	MobInstanceId int
	SignalType    string // "damage_taken", "combat_start", "target_fled", "action_complete", "player_entered"
	Detail        string
	RoomId        int
}

func (m MobAISignal) Type() string { return "MobAISignal" }

// PartyHelpRequested is fired when a party member calls for help via
// the party_call_help behavior tree action. Other party members'
// behavior trees can listen for this event to navigate to the
// rally room.
type PartyHelpRequested struct {
	PartyId        int // internal numeric ID; see parties.Party.PartyIdInternal()
	CallerActorId  int // user or mob instance ID; interpret via CallerIsPlayer
	CallerIsPlayer bool
	RallyRoomId    int
}

func (p PartyHelpRequested) Type() string { return "PartyHelpRequested" }

// PartyDissolved is fired when a party's leader dies or the party is
// explicitly disbanded. Member behavior trees can listen for this to
// react ("morale break" emote, panic flee, etc.) before reverting to
// solo behavior.
type PartyDissolved struct {
	PartyId        int
	Reason         string // "leader_died" | "disbanded" | "all_dead"
	MemberActorIds []int
}

func (p PartyDissolved) Type() string { return "PartyDissolved" }

// PlayerAttackedMob fires when a player initiates a combat action
// (attack, taunt, etc.) against a mob. Consumed by chunk-4.5 seeders:
//   - aggressive_action_to_revenge (rule 6) — seeds revenge-mob into
//     the attacked mob + non-hostile witnesses.
//   - combat_assist_to_opinion_boost (rule 9) — if the attacked mob
//     was already engaged with another non-player mob, bumps the
//     beneficiary's opinion of the attacking player.
//
// Chunk 4.5.
type PlayerAttackedMob struct {
	UserId        int // player initiating the attack
	MobInstanceId int // mob being attacked
}

func (p PlayerAttackedMob) Type() string { return "PlayerAttackedMob" }

// GiftOffered fires when a player runs `give <item> <mob>`. Fires
// unconditionally on every item give to a mob. No consumers in chunk
// 4.5 — reserved slot for future rules (analytics, tutorial hints)
// that want to react to the offer regardless of whether the mob keeps
// it.
//
// For opinion-boost purposes, use GiftAccepted instead — GiftOffered
// fires even on worthless-rock spam.
//
// Chunk 4.5.
type GiftOffered struct {
	UserId        int
	MobInstanceId int
	ItemId        int
}

func (g GiftOffered) Type() string { return "GiftOffered" }

// GiftAccepted fires when a mob receives (and does not return) an item
// offered by a player via the `give` command. Fired by the give-action
// handler immediately after a successful item-transfer to a mob. Mobs
// that run the equip-if-better btree path may subsequently return the
// item; the per-pair cooldown (100 rounds) in rule 7 absorbs any
// double-fire noise.
//
// Consumed by chunk-4.5 seeders:
//   - gift_to_opinion_boost (rule 7) — value-tiered opinion bump.
//
// Note: the "clean" approach would be to fire GiftAccepted only from
// the btree keep-branch, but that wiring is complex (no direct
// keep-or-return hook exists). Firing from give.go is pragmatic; rule
// 7's cooldown prevents spam-bumping. Chunk 4.5.
type GiftAccepted struct {
	UserId        int
	MobInstanceId int
	ItemId        int
}

func (g GiftAccepted) Type() string { return "GiftAccepted" }

// GoldGiven fires when a player gives gold to a mob with the `give`
// command, after the gold has changed hands. GiftAccepted is items only.
// Consumed by modules/aicompanion, so a bonded companion knows who handed
// her coin rather than guessing from whoever was standing nearby.
type GoldGiven struct {
	UserId        int
	MobInstanceId int
	Amount        int
}

func (g GoldGiven) Type() string { return "GoldGiven" }

// Emote fires after a player's emote has been shown to the room. Text is the
// emote as the room read it, without the actor's name (for an emote alias,
// the alias text). Consumed by modules/aicompanion so bonded companions can
// notice and react to emotes aimed at them.
type Emote struct {
	UserId int
	RoomId int
	Text   string
}

func (e Emote) Type() string { return "Emote" }

// Healed fires when a player casts a healing spell at a mob: at the cast,
// not on the result. The mob-target branch of the vital school applies a
// regeneration condition rather than restoring health directly, and its
// error is discarded, so this can fire when nothing took hold. Consumed by
// modules/aicompanion, where it means "somebody tried to tend me".
type Healed struct {
	HealerUserId  int
	MobInstanceId int
}

func (h Healed) Type() string { return "Healed" }

// CastInterrupted fires when a player's in-progress spellcast is cancelled by
// an outside force (active interrupt, damage-broken concentration). Consumed by
// the GMCP layer so the web-client action queue can re-arm the cast.
type CastInterrupted struct {
	UserId  int
	SpellId string
}

func (c CastInterrupted) Type() string { return `CastInterrupted` }
