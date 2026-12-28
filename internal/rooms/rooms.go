package rooms

import (
	"errors"
	"fmt"
	"iter"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/GoMudEngine/GoMud/internal/audio"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/gametime"
	"github.com/GoMudEngine/GoMud/internal/itemlight"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/keywords"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/mutators"
	"github.com/GoMudEngine/GoMud/internal/sealedcrate"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/presence"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
)

const visitorTrackingTimeout = 180 // 180 seconds (3 minutes?)
const defaultMapSymbol = `•`

var (
	MapSymbolOverrides = map[string]string{
		"*": defaultMapSymbol,
		//"•": "*",
	}
)

type FindFlag uint16
type VisitorType string

const (
	AffectsNone   = ""
	AffectsPlayer = "player" // Does it affect only the player who triggered it?
	AffectsRoom   = "room"   // Does it affect everyone in the room?

	// Useful for finding mobs/players
	FindCharmed        FindFlag = 0b00000000001 // charmed
	FindNeutral        FindFlag = 0b00000000010 // Not aggro, not charmed, not Hostile
	FindFightingPlayer FindFlag = 0b00000000100 // aggro vs. a player
	FindFightingMob    FindFlag = 0b00000001000 // aggro vs. a mob
	FindHostile        FindFlag = 0b00000010000 // will auto-attack players
	FindMerchant       FindFlag = 0b00000100000 // is a merchant
	FindDowned         FindFlag = 0b00001000000 // hp < 1
	FindWithConditions FindFlag = 0b00010000000 // has a condition
	FindHasPet         FindFlag = 0b01000000000 // has a pet
	FindNative         FindFlag = 0b10000000000 // spawns in this room

	// Combinatorial flags
	FindFighting          = FindFightingPlayer | FindFightingMob // Currently in combat (aggro)
	FindIdle              = FindCharmed | FindNeutral            // Not aggro or hostile
	FindAll      FindFlag = 0b111111111
	// Visitor types
	VisitorUser = "user"
	VisitorMob  = "mob"
)

// HiddenNoun represents a discoverable noun in a room that is invisible
// until found via the search command (tier 3).
//
// On is the visible thing it is tucked into: a room noun, or another hidden
// noun for a chain (#375 phase 3a). `search <on>` finds it at the feature
// difficulty; plain `search` finds it at the room difficulty and names On in
// its thorough line. A hidden noun with no On is reachable only by plain
// search.
type HiddenNoun struct {
	Description       string `yaml:"description"`
	HiddenDescription string `yaml:"hidden_description"`
	On                string `yaml:"on,omitempty"`
}

type Room struct {
	//mutex
	RoomId          int    `yaml:"roomid" instance:"skip"`                    // a unique numeric index of the room. Also the filename.
	Zone            string `yaml:"zone" instance:"skip"`                      // zone is a way to partition rooms into groups. Also into folders.
	MusicFile       string `yaml:"musicfile,omitempty" instance:"skip"`       // background music to play when in this room
	IsBank          bool   `yaml:"isbank,omitempty" instance:"skip"`          // Is this a bank room? If so, players can deposit/withdraw gold here.
	IsStorage       bool   `yaml:"isstorage,omitempty" instance:"skip"`       // Is this a storage room? If so, players can add/remove objects here.
	StorageCapacity int    `yaml:"storagecapacity,omitempty" instance:"skip"` // Max items in storage (0 = default 20)
	IsCharacterRoom bool   `yaml:"ischaracterroom,omitempty" instance:"skip"` // Is this a room where characters can create new characters to swap between them?
	Title           string `yaml:"title" instance:"skip"`                     // Title shown to the user
	Description     string `yaml:"description" instance:"skip"`               // Description shown to the user
	MapSymbol       string `yaml:"mapsymbol,omitempty" instance:"skip"`       // The symbol to use when generating a map of the zone
	MapLegend       string `yaml:"maplegend,omitempty" instance:"skip"`       // The text to display in the legend for this room. Should be one word.
	Biome           string `yaml:"biome,omitempty" instance:"skip"`           // The biome of the room. Used for weather generation.
	// SkyLight and Lamp override this room's biome defaults. Both are
	// pointers, and nil means "use the biome", which is distinct from an
	// authored zero.
	//
	// 🔑 These exist because a biome is not always granular enough. `fort`
	// holds both the open Training Yard and the buried Tower Base, and
	// `new_plymouth_sewers` is a brick vault lit by one drain-cap. Splitting
	// a biome for every such room would multiply the weather prose classes
	// that key on biome name; an override does not.
	//
	// They carry instance:"skip" to match Biome: an ephemeral instance of a
	// room inherits its template's lighting rather than persisting its own.
	SkyLight          *float64                          `yaml:"skylight,omitempty" instance:"skip"`
	Lamp              *int                              `yaml:"lamp,omitempty" instance:"skip"`
	X                 int                               `yaml:"x,omitempty" instance:"skip"`            // authored grid coordinate within Plane
	Y                 int                               `yaml:"y,omitempty" instance:"skip"`            // authored grid coordinate within Plane (engine frame: north = y-1)
	Z                 int                               `yaml:"z,omitempty" instance:"skip"`            // vertical level (up = z+1, down = z-1)
	Plane             int                               `yaml:"plane,omitempty" instance:"skip"`        // coordinate-space id; 0 = overworld
	Containers        map[string]Container              `yaml:"containers,omitempty"`                   // If this room has a chest, what is in it?
	Exits             map[string]exit.RoomExit          `yaml:"exits" instance:"skip"`                  // Exits to other rooms
	DefusedExits      []string                          `yaml:"defusedexits,omitempty,flow"`            // Exit names whose lock traps a player has disarmed. Instance-persisted; see MarkExitTrapDefused.
	ExitsTemp         map[string]exit.TemporaryRoomExit `yaml:"-"`                                      // Temporary exits that will be removed after a certain time. Don't bother saving on sever shutting down.
	Nouns             map[string]string                 `yaml:"nouns,omitempty" instance:"skip"`        // Interesting nouns to highlight in the room or reveal on succesful searches.
	HiddenNouns       map[string]HiddenNoun             `yaml:"hidden_nouns,omitempty" instance:"skip"` // Nouns invisible until discovered via search.
	NounLabels        map[string]string                 `yaml:"noun_labels,omitempty" instance:"skip"`  // A noun's or hidden noun's deck button text when its key minus "the/a/an" does not fit a cell on whole words (3n). A space is the line break: "ban- ners".
	Items             []items.Item                      `yaml:"items,omitempty"`                        // Items on the floor
	Stash             []items.Item                      `yaml:"stash,omitempty"`                        // list of items in the room that are not visible to players
	Corpses           []Corpse                          `yaml:"-"`                                      // Any corpses laying around from recent deaths
	Gold              int                               `yaml:"gold,omitempty"`                         // How much gold is on the ground?
	SpawnInfo         []SpawnInfo                       `yaml:"spawninfo,omitempty" instance:"skip"`    // key is creature ID, value is spawn chance
	Signs             []Sign                            `yaml:"sign,omitempty"`                         // list of scribbles in the room
	IdleMessages      []string                          `yaml:"idlemessages,omitempty" instance:"skip"` // list of messages that can be displayed to players in the room
	LastIdleMessage   uint8                             `yaml:"-"`                                      // index of the last idle message displayed
	LongTermDataStore map[string]any                    `yaml:"longtermdatastore,omitempty"`            // Long term data store for the room
	Mutators          mutators.MutatorList              `yaml:"mutators,omitempty"`                     // mutators this room spawns with.
	Pvp               bool                              `yaml:"pvp,omitempty" instance:"skip"`          // if config pvp is set to `limited`, uses this value
	Station           string                            `yaml:"station,omitempty" instance:"skip"`      // Crafting station type present in this room (Stage 13.1)
	SealedCrate       *sealedcrate.Crate                `yaml:"-"`                                      // Player-untouchable delivery crate; populated at boot from _datafiles/world/dogmud/crates/<roomid>-*.yaml. Nil for rooms with no crate.
	// Unexported/private
	players       []int                          // list of user IDs currently in the room
	mobs          []int                          // list of mob instance IDs currently in the room. Does not get saved.
	visitors      map[VisitorType]map[int]uint64 // list of user IDs that have visited this room, and the last round they did
	lastVisited   uint64                         // last round a visitor was in the room
	tempDataStore map[string]any                 // Temporary data store for the room
}

func NewRoom(zone string) *Room {
	r := &Room{
		RoomId:        allocateRoomId(),
		Zone:          zone,
		Title:         "An empty room.",
		Description:   "This is an empty room that was never given a description.",
		MapSymbol:     ``,
		Exits:         make(map[string]exit.RoomExit),
		players:       []int{},
		visitors:      make(map[VisitorType]map[int]uint64),
		tempDataStore: make(map[string]any),
	}

	return r
}

func (r *Room) IsEphemeral() bool {
	return r.RoomId >= ephemeralRoomIdMinimum
}

// AddCorpse lays c in the room, gives it the next serial (D16), and returns
// the assigned serial.
func (r *Room) AddCorpse(c Corpse) uint64 {
	c.Serial = corpseSerials.Add(1)
	r.Corpses = append(r.Corpses, c)
	return c.Serial
}

// RemoveCorpse removes the corpse c names. A numbered c (Serial non-zero)
// names one corpse by its serial, which two same-round twins do not share
// (D16); an unnumbered c is matched by the older key below.
func (r *Room) RemoveCorpse(c Corpse) bool {
	if c.Serial != 0 {
		// Not corpseIndexBySerial: that skips prunable corpses, and removal
		// never did.
		for idx, corpse := range r.Corpses {
			if corpse.Serial == c.Serial {
				r.Corpses = append(r.Corpses[:idx], r.Corpses[idx+1:]...)
				return true
			}
		}
		return false
	}
	for idx, corpse := range r.Corpses {
		if corpse.MobId != c.MobId {
			continue
		}
		if corpse.UserId != c.UserId {
			continue
		}
		if corpse.Character.Name != c.Character.Name {
			continue
		}
		if corpse.RoundCreated != c.RoundCreated {
			continue
		}

		r.Corpses = append(r.Corpses[:idx], r.Corpses[idx+1:]...)

		return true
	}
	return false
}

func (r *Room) UpdateCorpses(roundNow uint64) {

	c := configs.GetGamePlayConfig()

	if !c.Death.CorpsesEnabled {
		return
	}

	removeIdx := []int{}
	for idx := range r.Corpses {
		corpse := &r.Corpses[idx] // in place: a Corpse holds a whole Character
		corpse.Update(roundNow, c.Death.CorpseDecayTime.String())
		if corpse.Prunable {
			removeIdx = append(removeIdx, idx)
			// Last-resort: drop any remaining loot to the floor so it
			// isn't destroyed along with the decaying corpse.
			if corpse.HasLoot() {
				for _, it := range corpse.Loot.Items {
					r.AddItem(it, false)
				}
				r.Gold += corpse.Loot.Gold
			}
			// Seen, not heard, and named per reader (#276), the shape of
			// every corpse line since #428: ObservedName with the dead one's
			// name hidden, so a shapes reader reads "The corpse of a figure
			// crumbles to dust." and a reader who sees nothing reads nothing.
			// A corpse tag is not an identity tag, so Anonymize alone would
			// leave the name.
			if corpse.MobId > 0 || corpse.UserId > 0 {
				corpseColor := `mob-corpse`
				if corpse.UserId > 0 {
					corpseColor = `user-corpse`
				}
				r.SendTextVisualHidingNames(messaging.CategoryRoomDescription,
					fmt.Sprintf(`The <ansi fg="%s">%s</ansi> crumbles to dust.`, corpseColor, corpse.ObservedName()),
					[]string{corpse.Character.Name})
			}
		}
	}

	for _, r0 := range slices.Backward(removeIdx) {
		r.Corpses = append(r.Corpses[:r0], r.Corpses[r0+1:]...)
	}
}

// SendTextCommunication delivers PLAYER-origin chat as ONE RoomId-keyed
// event, unrendered, so the legacy listener (hooks/Message_SendMessages.go,
// RoomId branch) applies the Deafened moderation filter. Two callers remain:
// a player's adjacent-room shout (actions.Shout) and the AI companion's `ask`
// line. Player speech in the speaker's own room goes through
// SendCommunicationHidingNames and a free-form emote through
// SendVisualCommunicationHidingNames, both per user and both still
// deafen-filtered. NPC speech must NOT use any of the three: it goes through
// SendTextHidingNames unfiltered, so moderated players still hear quest
// content (owner ruling 6, sight gates slice 5b).
func (r *Room) SendTextCommunication(txt string, excludeUserIds ...int) {
	r.SendTextCommunicationTo(txt, nil, excludeUserIds...)
}

// SendTextCommunicationTo is SendTextCommunication addressed to onlyUserIds
// alone when it is not empty (events.Message.OnlyUserIds, #781 D43): the
// shout next door that names a secret exit goes to the listeners who found
// it, and a player who walks in before delivery is not one of them.
func (r *Room) SendTextCommunicationTo(txt string, onlyUserIds []int, excludeUserIds ...int) {

	events.AddToQueue(events.Message{
		RoomId:          r.RoomId,
		Text:            txt + "\n",
		ExcludeUserIds:  excludeUserIds,
		OnlyUserIds:     onlyUserIds,
		IsQuiet:         false,
		IsCommunication: true,
	})

}

// SendText delivers an audio-channel (unfiltered) message to every
// recipient in the room. Bypasses sight gate + anonymize; runs
// normalize, color, and wrap. Blinded observers still receive it.
func (r *Room) SendText(cat messaging.Category, txt string, excludeUserIds ...int) {
	for _, uid := range r.GetPlayers() {
		if excluded(uid, excludeUserIds) {
			continue
		}
		u := users.GetByUserId(uid)
		if u == nil {
			continue
		}
		rendered := messaging.RenderForRecipient(messaging.RenderInput{
			Category:  cat,
			Text:      txt,
			Channel:   messaging.ChannelAudio,
			LineWidth: u.WrapWidth(),
			TouchDeck: u.HasTouchDeck(),
		})
		if rendered == "" {
			continue
		}
		events.AddToQueue(events.Message{
			UserId: u.UserId,
			Text:   rendered + "\n",
		})
	}
}

// SendTextVisual delivers a sight-gated message. Per-recipient sight
// is computed via messaging.CanSeeClearly / CanSeeShapes; infrared
// observers get an anonymized render.
func (r *Room) SendTextVisual(cat messaging.Category, txt string, excludeUserIds ...int) {
	r.sendTextVisualJudgedBy(cat, txt, nil, false, excludeUserIds...)
}

// SendTextVisualHidingNames is SendTextVisual for a line that names the
// parties to an event: an observer who makes out shapes only reads each of
// names as "a figure". It is the observer half of messaging.SendTrio.
func (r *Room) SendTextVisualHidingNames(cat messaging.Category, txt string, names []string, excludeUserIds ...int) {
	r.sendTextVisualJudgedBy(cat, txt, names, false, excludeUserIds...)
}

// SendVisualCommunicationHidingNames is SendTextVisualHidingNames for a
// player's free text that is seen rather than heard (a free-form emote): the
// same sight gate and name hiding, with every message marked IsCommunication
// so the Deafened moderation filter spares a deafened player. Only the shared
// bodies in internal/actions call it (internal/guards/speech_wrapper_guard_test.go).
func (r *Room) SendVisualCommunicationHidingNames(cat messaging.Category, txt string, names []string, excludeUserIds ...int) {
	r.sendTextVisualJudgedBy(cat, txt, names, true, excludeUserIds...)
}

// SendTextHidingNames is SendText for an authored line that names who made
// it (a rally, a howl, an NPC's speech): heard by everyone in the room
// whatever they can see, with each of names hidden per listener by hide at
// that listener's messaging.ParticipantSight. hide is messaging.HideNames
// for a sound ("Something lets out a roar!") and messaging.HideSpeakerNames
// for speech ("Someone says, ..."). There is no lit-room shortcut, which is
// how the deleted mobcommands.sendAudioRoomText named a speaker to a blinded
// listener. Never deafen-filtered: NPC lines are authored content (owner
// ruling 6, sight gates slice 5b).
func (r *Room) SendTextHidingNames(cat messaging.Category, txt string, names []string, hide messaging.NameHider, excludeUserIds ...int) {
	r.sendAudioHidingNames(cat, txt, names, hide, false, excludeUserIds...)
}

// SendCommunicationHidingNames is a player's speech to the room: every
// listener hears the words, the speaker's name hidden by
// messaging.HideSpeakerNames at that listener's sight, and every message is
// marked IsCommunication so the Deafened moderation filter still applies.
// Only the shared bodies in internal/actions call it
// (internal/guards/speech_wrapper_guard_test.go).
func (r *Room) SendCommunicationHidingNames(cat messaging.Category, txt string, names []string, excludeUserIds ...int) {
	r.sendAudioHidingNames(cat, txt, names, messaging.HideSpeakerNames, true, excludeUserIds...)
}

// sendAudioHidingNames is the one delivery path of the two audio senders
// above: per listener, hide the names at that listener's sight, render on the
// audio channel (category colour, normalize and wrap, no sight gate), and
// queue a per-user Message carrying the communication flag.
func (r *Room) sendAudioHidingNames(cat messaging.Category, txt string, names []string, hide messaging.NameHider, communication bool, excludeUserIds ...int) {
	for _, uid := range r.GetPlayers() {
		if excluded(uid, excludeUserIds) {
			continue
		}
		u := users.GetByUserId(uid)
		if u == nil {
			continue
		}
		rendered := messaging.RenderForRecipient(messaging.RenderInput{
			Category:       cat,
			Text:           hide(txt, names, messaging.ParticipantSight(u.Character, r)),
			Channel:        messaging.ChannelAudio,
			LineWidth:      u.WrapWidth(),
			TouchDeck:      u.HasTouchDeck(),
			TrustTouchTags: !communication,
		})
		if rendered == "" {
			continue
		}
		events.AddToQueue(events.Message{
			UserId:          u.UserId,
			Text:            rendered + "\n",
			IsCommunication: communication,
		})
	}
}

// ParticipantSight is messaging.ParticipantSight for a user in this room. An
// unknown user sees fully: there is nobody to hide anything from.
func (r *Room) ParticipantSight(userId int) messaging.SightDecision {
	u := users.GetByUserId(userId)
	if u == nil {
		return messaging.SightFull
	}
	return messaging.ParticipantSight(u.Character, r)
}

// sendTextVisualJudgedBy is the one delivery body of the visual senders that
// judge each reader by the room as it is now. A line announcing a change to
// the room's light is judged by the moment before instead, through
// VisualSnapshot and SendTextVisualToSnapshot (#220 retired the as-lit
// senders that used to share this body). names, when given, are hidden from
// an observer who makes out shapes only, including bare names Anonymize
// cannot see. communication marks every message as player chatter for the
// Deafened filter; only SendVisualCommunicationHidingNames sets it.
func (r *Room) sendTextVisualJudgedBy(cat messaging.Category, txt string, names []string, communication bool, excludeUserIds ...int) {
	for _, uid := range r.GetPlayers() {
		if excluded(uid, excludeUserIds) {
			continue
		}
		u := users.GetByUserId(uid)
		if u == nil {
			continue
		}
		deliverVisual(u, visualDecision(u.Character, r), cat, txt, names, communication)
	}
}

// VisualSnapshot is what each player in a room could see at one moment: user
// id to the sight decision a visual line would have been judged at then.
// Room.VisualSnapshot takes it; Room.SendTextVisualToSnapshot delivers a line
// against it.
type VisualSnapshot map[int]messaging.SightDecision

// VisualSnapshot records, for every player in the room now, the sight decision
// SendTextVisual would judge them at now, with this room as the lighting.
//
// Owner rule (2026-10-05): a line announcing a change to the room's light
// lands with the state the room and everyone in it were in BEFORE the change;
// only after it resolves do they work from the new state. Take the snapshot
// before the change (a darkness worn or applied), make the change, then send
// with SendTextVisualToSnapshot. It replaced judging those lines as lit, which
// named the caster to an observer already blind in a pitch-dark room.
func (r *Room) VisualSnapshot() VisualSnapshot {
	snap := VisualSnapshot{}
	for _, uid := range r.GetPlayers() {
		u := users.GetByUserId(uid)
		if u == nil {
			continue
		}
		snap[uid] = visualDecision(u.Character, r)
	}
	return snap
}

// MobVisualSnapshot is VisualSnapshot for the NPCs in a room: instance id to
// the sight decision a visual line would have been judged at then, by the
// same visualDecision. The visual senders reach players only; this is for a
// caller that acts on what an NPC onlooker saw of a line sent to the room
// (actions.LearnSecretExitWatching, #781 ruling 14). Take it at the moment
// the room's VisualSnapshot is taken, or the line is sent.
type MobVisualSnapshot map[int]messaging.SightDecision

// MobVisualSnapshot records, for every NPC in the room now, the sight decision
// a visual line sent now would be judged at for it, with this room as the
// lighting.
func (r *Room) MobVisualSnapshot() MobVisualSnapshot {
	snap := MobVisualSnapshot{}
	for _, miid := range r.GetMobs() {
		m := mobs.GetInstance(miid)
		if m == nil {
			continue
		}
		snap[miid] = visualDecision(&m.Character, r)
	}
	return snap
}

// SnapshotReaders yields each player who is in the room now AND was in snap,
// with the decision snap recorded for them, skipping excludeUserIds. A
// player who has left since, or arrived since, was not there to see the
// moment snap records. It is the one reader filter of the ToSnapshot senders
// and of actions.LearnSecretExitWatching.
func (r *Room) SnapshotReaders(snap VisualSnapshot, excludeUserIds ...int) iter.Seq2[*users.UserRecord, messaging.SightDecision] {
	return func(yield func(*users.UserRecord, messaging.SightDecision) bool) {
		for _, uid := range r.GetPlayers() {
			if excluded(uid, excludeUserIds) {
				continue
			}
			decision, ok := snap[uid]
			if !ok {
				continue
			}
			u := users.GetByUserId(uid)
			if u == nil {
				continue
			}
			if !yield(u, decision) {
				return
			}
		}
	}
}

// MobSnapshotReaders is SnapshotReaders for the NPCs: each mob in the room
// now AND in snap, with the decision snap recorded for it.
func (r *Room) MobSnapshotReaders(snap MobVisualSnapshot) iter.Seq2[*mobs.Mob, messaging.SightDecision] {
	return func(yield func(*mobs.Mob, messaging.SightDecision) bool) {
		for _, miid := range r.GetMobs() {
			decision, ok := snap[miid]
			if !ok {
				continue
			}
			m := mobs.GetInstance(miid)
			if m == nil {
				continue
			}
			if !yield(m, decision) {
				return
			}
		}
	}
}

// SendTextVisualToSnapshot delivers a sight-gated line to exactly the players
// who are in the room now AND were in snap, each judged at the decision snap
// recorded for them rather than at the room as it is now (the owner rule on
// VisualSnapshot). A player who has left since gets nothing, and so does one
// who arrived since: they were not there to see the moment the line
// describes. names are hidden from a player recorded at SightShapes, as
// SendTextVisualHidingNames does.
func (r *Room) SendTextVisualToSnapshot(snap VisualSnapshot, cat messaging.Category, txt string, names []string, excludeUserIds ...int) {
	for u, decision := range r.SnapshotReaders(snap, excludeUserIds...) {
		deliverVisual(u, decision, cat, txt, names, false)
	}
}

// visualDecision is the sight decision a visual line is judged at for c under
// lighting: faces, shapes or nothing.
func visualDecision(c *characters.Character, lighting messaging.RoomVisibility) messaging.SightDecision {
	return messaging.ReaderSight(c, lighting)
}

// deliverVisual is the one per-recipient body of the visual senders: hide
// names at SightShapes, render on the visual channel at decision, and queue
// the message unless the render suppressed it.
func deliverVisual(u *users.UserRecord, decision messaging.SightDecision, cat messaging.Category, txt string, names []string, communication bool) {
	text := txt
	if decision == messaging.SightShapes && len(names) > 0 {
		// Anonymize first: it replaces whole name tags. Hiding first could
		// nest a combat-anon tag inside a name tag that holds more than the
		// name ("the goblin"), and the pipeline's Anonymize would then no
		// longer match that tag and leak the rest of it.
		text = messaging.HideNames(messaging.Anonymize(txt), names, messaging.SightShapes)
	}
	rendered := messaging.RenderForRecipient(messaging.RenderInput{
		Category:      cat,
		Text:          text,
		Channel:       messaging.ChannelVisual,
		SightDecision: decision,
		LineWidth:     u.WrapWidth(),
		TouchDeck:     u.HasTouchDeck(),
	})
	if rendered == "" {
		return
	}
	events.AddToQueue(events.Message{
		UserId:          u.UserId,
		Text:            rendered + "\n",
		IsCommunication: communication,
	})
}

// SendTextVisualWithAudio delivers visualTxt to everyone who can see and
// audioTxt to everyone who cannot.
//
// WHY THIS EXISTS. Some events are BOTH seen and heard, and gating them with
// SendTextVisual alone trades a leak for a silence. Someone walking into your
// room is the case that prompted it: the named line ("Kesh enters from the
// east") is pure sight and must not reach a blind player, but a blind player
// should still register that somebody arrived. Before this, that line went out
// on the audio channel, which is never sight-gated, so a player in a pitch
// dark cave was told a name and a compass direction.
//
// Pass an empty audioTxt to fall back to plain suppression, which is the right
// choice for an event that genuinely makes no sound.
func (r *Room) SendTextVisualWithAudio(cat messaging.Category, visualTxt string, audioTxt string, excludeUserIds ...int) {
	for _, uid := range r.GetPlayers() {
		if excluded(uid, excludeUserIds) {
			continue
		}
		u := users.GetByUserId(uid)
		if u == nil {
			continue
		}
		deliverVisualElseAudio(u, visualDecision(u.Character, r), cat, visualTxt, audioTxt)
	}
}

// SendTextVisualWithAudioToSnapshot is SendTextVisualWithAudio judged against
// snap, the sound twin of SendTextVisualToSnapshot: it reaches exactly the
// players who are in the room now AND were in snap, each at the decision snap
// recorded for them. A reader recorded at SightNone hears audioTxt.
//
// A departure is the case that prompted it (#456, owner ruling 2026-10-09): a
// mover is seen by the light they carry on their own way out, so the line is
// judged by the room before they left with it. Take the snapshot before the
// move, move, then send.
func (r *Room) SendTextVisualWithAudioToSnapshot(snap VisualSnapshot, cat messaging.Category, visualTxt string, audioTxt string, excludeUserIds ...int) {
	for u, decision := range r.SnapshotReaders(snap, excludeUserIds...) {
		deliverVisualElseAudio(u, decision, cat, visualTxt, audioTxt)
	}
}

// deliverVisualElseAudio is the one per-recipient body of the two
// visual-with-audio senders: visualTxt on the visual channel at decision, or
// audioTxt on the audio channel for a reader at SightNone (nothing at all when
// audioTxt is empty).
func deliverVisualElseAudio(u *users.UserRecord, decision messaging.SightDecision, cat messaging.Category, visualTxt string, audioTxt string) {
	in := messaging.RenderInput{
		Category:      cat,
		Text:          visualTxt,
		Channel:       messaging.ChannelVisual,
		SightDecision: decision,
		LineWidth:     u.WrapWidth(),
		TouchDeck:     u.HasTouchDeck(),
	}
	if decision == messaging.SightNone {
		if audioTxt == "" {
			return
		}
		// The audio channel deliberately skips the sight gate and the
		// anonymizer, which is correct here: audioTxt is already written
		// to name nobody.
		in = messaging.RenderInput{
			Category:  cat,
			Text:      audioTxt,
			Channel:   messaging.ChannelAudio,
			LineWidth: u.WrapWidth(),
			TouchDeck: u.HasTouchDeck(),
		}
	}

	rendered := messaging.RenderForRecipient(in)
	if rendered == "" {
		return
	}
	events.AddToQueue(events.Message{
		UserId: u.UserId,
		Text:   rendered + "\n",
	})
}

// SendTextUnsighted delivers txt on the audio channel to every player in the
// room who cannot make out even shapes: the sound half of an event that is
// both seen and heard, for a caller whose visual half travels on its own
// (messaging.SendTrio's ObserverSound, the spell-disruption senders in
// internal/hooks). txt must name nobody: the audio channel skips the sight
// gate and the anonymizer, as SendTextVisualWithAudio's audio half does.
func (r *Room) SendTextUnsighted(cat messaging.Category, txt string, excludeUserIds ...int) {
	if txt == "" {
		return
	}
	for _, uid := range r.GetPlayers() {
		if excluded(uid, excludeUserIds) {
			continue
		}
		u := users.GetByUserId(uid)
		if u == nil || visualDecision(u.Character, r) != messaging.SightNone {
			continue
		}
		rendered := messaging.RenderForRecipient(messaging.RenderInput{
			Category:  cat,
			Text:      txt,
			Channel:   messaging.ChannelAudio,
			LineWidth: u.WrapWidth(),
			TouchDeck: u.HasTouchDeck(),
		})
		if rendered == "" {
			continue
		}
		events.AddToQueue(events.Message{
			UserId: u.UserId,
			Text:   rendered + "\n",
		})
	}
}

// SendTextVisualToUser delivers a sight-gated message to a single
// user, gated by their character's vision in this room. Use this
// from sites that previously called user.SendText with visual
// content — the audit (T13) migrates those callers here. This lives
// on Room (not UserRecord) because rooms imports users; the inverse
// edge would create a cycle.
func (r *Room) SendTextVisualToUser(u *users.UserRecord, cat messaging.Category, txt string) {
	if u == nil {
		return
	}
	decision := messaging.SightNone
	switch {
	case messaging.CanSeeClearly(u.Character, r):
		decision = messaging.SightFull
	case messaging.CanSeeShapes(u.Character, r):
		decision = messaging.SightShapes
	}
	rendered := messaging.RenderForRecipient(messaging.RenderInput{
		Category:      cat,
		Text:          txt,
		Channel:       messaging.ChannelVisual,
		SightDecision: decision,
		LineWidth:     u.WrapWidth(),
		TouchDeck:     u.HasTouchDeck(),
	})
	if rendered == "" {
		return
	}
	events.AddToQueue(events.Message{
		UserId: u.UserId,
		Text:   rendered + "\n",
	})
}

// excluded is a tiny helper for the shared exclusion check.
func excluded(uid int, excludeIds []int) bool {
	return slices.Contains(excludeIds, uid)
}

func (r *Room) PlaySound(soundId string, category string, excludeUserIds ...int) {

	volume := 100
	if soundConfig := audio.GetFile(soundId); soundConfig.FilePath != `` {
		soundId = soundConfig.FilePath
		if soundConfig.Volume > 0 && soundConfig.Volume <= 100 {
			volume = soundConfig.Volume
		}
	}

	for _, userId := range r.players {

		skip := false

		exLen := len(excludeUserIds)
		if exLen > 0 {
			if slices.Contains(excludeUserIds, userId) {
				skip = true
			}
		}

		if skip {
			continue
		}

		events.AddToQueue(events.MSP{
			UserId:    userId,
			SoundType: `SOUND`,
			SoundFile: soundId,
			Volume:    volume,
			Category:  category,
		})
	}

}

func (r *Room) SendTextToExits(txt string, isQuiet bool, excludeUserIds ...int) {
	r.SendTextToExitsExcluding(txt, isQuiet, func(*Room) []int { return excludeUserIds })
}

// SendTextToExitsExcluding is SendTextToExits with the excludes named per
// neighbouring room: exclude is asked once for each neighbour that has an
// exit back, and its answer goes on that room's messages only. The
// neighbours are ForEachAdjacentRoom's (room, temporary and mutator exits,
// each room once), so a room with two exits back reads one line, naming the
// ranked exit back (FindExitTo). An ambient say's echo uses it to leave out the
// listeners over their ambient budget in each room (#317). Each line starts
// "(From <exit>)", the exit of the neighbour leading back here; when that exit
// is secret, a listener who has not found it reads "(From nearby)" instead
// (#781, owner ruling 16, HeardLines). Hearing teaches nothing. A quiet line
// skips a neighbour where no player hears quiet lines (Character.HearsQuiet).
func (r *Room) SendTextToExitsExcluding(txt string, isQuiet bool, exclude func(tgt *Room) []int) {

	// One line per neighbouring room, naming the ranked exit back
	// (ForEachAdjacentRoom, FindExitTo): two exits back used to send two
	// lines, and the map order could pick a secret one over a plain one.
	r.ForEachAdjacentRoom(func(tgtRoom *Room, back ExitTo) {
		// A quiet line reaches only a player who hears quiet lines (the
		// delivery hook's rule, Character.HearsQuiet): a room with none is
		// skipped before any split.
		if isQuiet && !tgtRoom.anyoneHearsQuiet() {
			return
		}

		// #781 ruling 16: through a secret exit, a listener who has not
		// found it reads "(From nearby)"; one who has reads the name, and a
		// walk-in can read only "nearby" (HeardLines, OnlyUserIds).
		for _, line := range tgtRoom.HeardLines(back,
			fmt.Sprintf(`(From <ansi fg="exit">%s</ansi>) `, back.Name)+txt+"\n",
			`(From `+HeardFromNearby+`) `+txt+"\n",
			exclude(tgtRoom)) {
			events.AddToQueue(events.Message{
				RoomId:         tgtRoom.RoomId,
				Text:           line.Text,
				IsQuiet:        isQuiet,
				ExcludeUserIds: line.Exclude,
				OnlyUserIds:    line.Only,
			})
		}
	})
}

// anyoneHearsQuiet reports whether a player in r would take in a quiet line
// (Character.HearsQuiet, the delivery hook's rule).
func (r *Room) anyoneHearsQuiet() bool {
	for _, uid := range r.GetPlayers() {
		if u := users.GetByUserId(uid); u != nil && u.Character.HearsQuiet() {
			return true
		}
	}
	return false
}

func (r *Room) SetLongTermData(key string, value any) {

	if r.LongTermDataStore == nil {
		r.LongTermDataStore = make(map[string]any)
	}

	if value == nil {
		delete(r.LongTermDataStore, key)
		return
	}
	r.LongTermDataStore[key] = value
}

func (r *Room) GetLongTermData(key string) any {

	if r.LongTermDataStore == nil {
		r.LongTermDataStore = make(map[string]any)
	}

	if value, ok := r.LongTermDataStore[key]; ok {
		return value
	}
	return nil
}

func (r *Room) SetTempData(key string, value any) {

	if r.tempDataStore == nil {
		r.tempDataStore = make(map[string]any)
	}

	if value == nil {
		delete(r.tempDataStore, key)
		return
	}
	r.tempDataStore[key] = value
}

func (r *Room) GetTempData(key string) any {

	if r.tempDataStore == nil {
		r.tempDataStore = make(map[string]any)
	}

	if value, ok := r.tempDataStore[key]; ok {
		return value
	}
	return nil
}

func (r *Room) FindTemporaryExitByUserId(userId int) (exit.TemporaryRoomExit, bool) {

	if r.ExitsTemp != nil {
		for _, v := range r.ExitsTemp {
			if v.UserId == userId {
				return v, true
			}
		}
	}

	return exit.TemporaryRoomExit{}, false
}

func (r *Room) RemoveTemporaryExit(t exit.TemporaryRoomExit) bool {

	if r.ExitsTemp == nil {
		return false
	}

	for k, v := range r.ExitsTemp {
		if v.UserId == t.UserId && v.Title == t.Title && t.RoomId == v.RoomId {
			delete(r.ExitsTemp, k)
			return true
		}
	}

	return false
}

// AddTemporaryExit adds a temporary exit by exitName. Returns true if
// the exit was stored, false if rejected.
//
// Three-path rule:
//   - No existing exit with this name → store, return true.
//   - Existing exit with this name AND both the existing and new
//     exits target ephemeral RoomIds (instance-portal upgrade case,
//     e.g. Sable opening a second portal of the same name to a new
//     ephemeral entry while the old portal is still in TTL) →
//     overwrite, return true.
//   - Existing exit with this name in any other case → leave the
//     existing exit alone, return false. Don't stomp a regular temp
//     exit with a portal, and don't stomp a portal with a non-portal.
func (r *Room) AddTemporaryExit(exitName string, t exit.TemporaryRoomExit) bool {

	t.SpawnedRound = util.GetRoundCount()

	if r.ExitsTemp == nil {
		r.ExitsTemp = make(map[string]exit.TemporaryRoomExit)
	}

	if len(t.Title) == 0 {
		t.Title = exitName
	}

	if existing, present := r.ExitsTemp[exitName]; present {
		if !(IsEphemeralRoomId(existing.RoomId) && IsEphemeralRoomId(t.RoomId)) {
			return false
		}
	}

	r.ExitsTemp[exitName] = t
	return true
}

// applies conditions to any players in the room, refreshing one a player already
// holds instead of letting it lapse and re-applying it. A room mutator's
// playerconditionids run every round, so a condition that merely skipped an existing
// holder would expire on its own schedule and get re-added the next round,
// narrating its end and start in a loop for as long as the player stayed.
// Character.AddCondition was tried here first, but it resets RoundCounter as well
// as TriggersLeft, which would starve any condition whose RoundInterval is above
// one (refreshed every round, it would never accumulate past round 1), and
// it runs a full Validate for no reason since a refresh changes no statmod
// or flag. RefreshCondition tops the triggers back up and nothing else, so the
// condition stays active for the whole visit: one start line on entry, one end
// line on leaving, none in between.
func (r *Room) ApplyConditionIdToPlayers(conditionIds []int, source string) {

	if len(conditionIds) == 0 {
		return
	}

	for _, uid := range r.GetPlayers() {

		if u := users.GetByUserId(uid); u != nil {

			for _, bId := range conditionIds {
				if u.Character.HasCondition(bId) {
					u.Character.RefreshCondition(bId)
					continue
				}
				u.AddCondition(bId, source)
			}
		}

	}

}

// applies conditions to any mobs in the room, refreshing one a mob already holds
// instead of letting it lapse and re-applying it. See ApplyConditionIdToPlayers:
// the same lapse-and-reapply loop applied here, narrating the condition's end
// room text every few rounds for as long as the mob stayed.
func (r *Room) ApplyConditionIdToMobs(conditionIds []int, source string) {

	if len(conditionIds) == 0 {
		return
	}

	for _, miid := range r.GetMobs() {

		if m := mobs.GetInstance(miid); m != nil {

			for _, bId := range conditionIds {
				if m.Character.HasCondition(bId) {
					m.Character.RefreshCondition(bId)
					continue
				}
				m.AddCondition(bId, source)
			}
		}

	}

}

// applies conditions to any native mobs in the room, refreshing one a mob already
// holds instead of letting it lapse and re-applying it. See
// ApplyConditionIdToPlayers for why AddCondition is the wrong tool for a refresh.
func (r *Room) ApplyConditionIdToNativeMobs(conditionIds []int, source string) {

	if len(conditionIds) == 0 {
		return
	}

	for _, miid := range r.GetMobs(FindNative) {

		if m := mobs.GetInstance(miid); m != nil {

			for _, bId := range conditionIds {
				if m.Character.HasCondition(bId) {
					m.Character.RefreshCondition(bId)
					continue
				}
				m.AddCondition(bId, source)
			}
		}

	}

}

func (r *Room) SpawnTempContainer(name string, duration string, lockDifficulty int, trapConditionIds ...int) string {

	c := Container{}

	gd := gametime.GetDate(util.GetRoundCount())
	c.DespawnRound = gd.AddPeriod(duration)

	c.Lock.Difficulty = uint8(lockDifficulty)

	if len(trapConditionIds) > 0 {
		c.Lock.TrapConditionIds = trapConditionIds
	}

	containerName := name

	// make sure name is unique
	i := 1
	_, ok := r.Containers[containerName]
	for ok {
		containerName = name + `-` + strconv.Itoa(i)
		i++
		_, ok = r.Containers[containerName]
	}

	if r.Containers == nil {
		r.Containers = make(map[string]Container)
	}
	r.Containers[containerName] = c

	return containerName
}

// placementDecision describes where a freshly-spawned SpawnInfo mob should be
// listed and whether its Character.RoomId needs correcting.
type placementDecision struct {
	// listRoomId is the room whose mobs list should receive the InstanceId.
	listRoomId int
	// resetRoomIdToSpawn is true when the override room could not be loaded
	// and we are falling back to the spawn room: the caller must reset
	// mob.Character.RoomId to the spawn room so the mob isn't stranded in a
	// non-existent room.
	resetRoomIdToSpawn bool
}

// placementRoomFor decides which room a SpawnInfo mob's InstanceId should be
// appended to after NewMobById returns.
//
// Normally a SpawnInfo mob is listed in the spawn room (spawnRoomId == the
// mob's Character.RoomId). But a schedule_id can drive applyScheduleSpawnOverride
// inside NewMobById to set the mob's Character.RoomId to a DIFFERENT room (the
// schedule segment target, patrol first waypoint, or sleep room). In that case
// the InstanceId must be listed in the OVERRIDE room — listing it in the spawn
// room produces a "ghost" (a stale entry in the spawn room while the real mob
// lives elsewhere).
//
// roomExists reports whether the override room is loadable; it's injected so
// this decision is unit-testable without disk I/O.
func placementRoomFor(spawnRoomId, mobRoomId int, roomExists func(int) bool) placementDecision {
	// No override (or override resolved back to the spawn room): list here.
	if mobRoomId == 0 || mobRoomId == spawnRoomId {
		return placementDecision{listRoomId: spawnRoomId}
	}
	// Override placed the mob elsewhere. Prefer listing it in that room.
	if roomExists(mobRoomId) {
		return placementDecision{listRoomId: mobRoomId}
	}
	// Override room can't be loaded — fall back to the spawn room AND reset
	// the mob's RoomId so it isn't stranded in a non-existent room. HomeRoomId
	// is left untouched (orphan-check + respawn accounting depend on it).
	return placementDecision{listRoomId: spawnRoomId, resetRoomIdToSpawn: true}
}

// listMobInRoom appends a mob InstanceId to the target room's mobs list,
// avoiding duplicate entries, and refreshes the roomsWithMobs counter. Unlike
// AddMob it does NOT emit a RoomChange event or rewrite the mob's RoomId/Zone —
// it is a quiet list-membership fixup used by Prepare when a mob's
// Character.RoomId is already authoritative.
func listMobInRoom(target *Room, mobInstanceId int) {
	if target == nil {
		return
	}
	if slices.Contains(target.mobs, mobInstanceId) {
		return
	}
	target.mobs = append(target.mobs, mobInstanceId)
	roomManager.roomsWithMobs[target.RoomId] = len(target.mobs)
}

// The purpose of Prepare() is to ensure a room is properly setup before anyone looks into it or enters it
// That way if there should be anything in the room prior, it will already be there.
// For example, mobs shouldn't ENTER the room right as the player arrives, they should already be there.
func (r *Room) Prepare(checkAdjacentRooms bool) {

	roundNow := util.GetRoundCount()

	r.Mutators.Update(roundNow)

	// Before anyone sees the floor: found baubles left untaken too long are
	// gone (baubles_untaken.go).
	r.removeUntakenBaubles(time.Now())

	if len(r.Containers) > 0 {
		for k, c := range r.Containers {
			if c.DespawnRound > 0 && c.DespawnRound <= roundNow {
				r.SendText(messaging.CategoryRoomDescription, fmt.Sprintf(`The <ansi fg="container">%s</ansi> crumbles to dust, and is gone.`, k))
				delete(r.Containers, k)
			}
		}
	}

	// Drop any mob ids whose instance no longer exists before doing anything
	// else. Stale ids rendered as phantom NPCs in "Also here:" that could not
	// be looked at, attacked, or talked to, and they made the spawn
	// bookkeeping below reason about mobs that are not there. GetMobs()
	// filters them for display; the list itself needs pruning or it grows
	// every time an instance is destroyed without its room entry cleaned up.
	if len(r.mobs) > 0 {
		liveMobs := make([]int, 0, len(r.mobs))
		for _, mobInstanceId := range r.mobs {
			if mobs.GetInstance(mobInstanceId) != nil {
				liveMobs = append(liveMobs, mobInstanceId)
			}
		}
		if len(liveMobs) != len(r.mobs) {
			mudlog.Debug("Room.Prepare", "roomId", r.RoomId,
				"msg", "pruned stale mob ids", "before", len(r.mobs), "after", len(liveMobs))
			r.mobs = liveMobs
		}
	}

	// First ensure any mobs that should be here are spawned
	for idx, spawnInfo := range r.SpawnInfo {

		// Make sure to clean up any instances that may be dead
		if spawnInfo.InstanceId > 0 {
			// Mob gone missing. Reset the spawn info.
			if mob := mobs.GetInstance(spawnInfo.InstanceId); mob == nil {
				spawnInfo.InstanceId = 0
				spawnInfo.DespawnedRound = roundNow
				r.SpawnInfo[idx] = spawnInfo
				continue
			}
			continue
		}

		// If a despawn was tracked, check whether the time has been reached, else skip
		if spawnInfo.DespawnedRound > 0 {

			if roundNow < gametime.GetDate(spawnInfo.DespawnedRound).AddPeriod(spawnInfo.RespawnRate) { // Not yet ready to respawn.
				continue
			}
		}

		//
		// At this point we are good to attempt respawns
		//

		// New instances needed? Spawn them
		if spawnInfo.MobId > 0 {

			// Orphan check: if a live mob already has this room as its home
			// and matches this MobId, reattach instead of duplicating. This
			// catches the case where SpawnInfo.InstanceId was reset (e.g.,
			// the room unloaded while a scheduled mob was visiting another
			// room and reloaded with a fresh template, since SpawnInfo has
			// the instance:"skip" tag). Without this check, scheduled NPCs
			// that systematically leave their home room (chunk 3.2) get
			// duplicated by every room reload.
			if existing := mobs.FindLiveInstanceByHomeAndId(r.RoomId, mobs.MobId(spawnInfo.MobId)); existing != nil {
				spawnInfo.InstanceId = existing.InstanceId
				spawnInfo.DespawnedRound = 0
				r.SpawnInfo[idx] = spawnInfo
				// If the existing mob is currently in this room (e.g., a
				// non-scheduled mob that never left), make sure r.mobs
				// reflects that. If she's away (scheduled and en-route),
				// her current room already lists her — don't dual-list.
				if existing.Character.RoomId == r.RoomId {
					alreadyListed := slices.Contains(r.mobs, existing.InstanceId)
					if !alreadyListed {
						r.mobs = append(r.mobs, existing.InstanceId)
					}
				}
				continue
			}

			forceStatPool := 0

			if spawnInfo.StatPool > 0 {
				forceStatPool = max(spawnInfo.StatPool+spawnInfo.StatPoolMod, 1)
			}

			if mob := mobs.NewMobById(mobs.MobId(spawnInfo.MobId), r.RoomId, forceStatPool); mob != nil {

				// If a merchant, fill up stocks on first time being loaded in
				if mob.HasShop() {
					mob.Character.Shop.Restock()
				}

				if len(spawnInfo.ConditionIds) > 0 {
					mob.Character.SetPermanentConditions(spawnInfo.ConditionIds)
					// NewMobById already ran its Validate(true) on the
					// template's ids. Reapply now so the entry's conditions
					// are live at spawn: a room entry carrying 9 spawns a
					// hidden mob, not one that hides at its next refresh.
					_ = mob.Character.Validate(true)
				}

				// If there are idle commands for this spawn, overwrite.
				if len(spawnInfo.IdleCommands) > 0 {
					mob.IdleCommands = append([]string{}, spawnInfo.IdleCommands...)
				}

				if len(spawnInfo.ScriptTag) > 0 {
					mob.ScriptTag = spawnInfo.ScriptTag
				}

				// Does this mob have a special name?
				if len(spawnInfo.Name) > 0 {
					mob.Character.Name = spawnInfo.Name
				}

				if spawnInfo.ForceHostile {
					mob.AutoAggro = true
				}

				if spawnInfo.MaxWander != 0 {
					mob.MaxWander = spawnInfo.MaxWander
				}

				mob.Character.Zone = r.Zone

				// Instance loot: generate and equip affixed items from loot pool
				if goldPaid, ok := r.GetTempData("gold_paid").(int); ok && goldPaid > 0 {
					// Paid-instance gold replaces the template's (and any
					// gold a stale mob instance save restored), scaled by
					// the entry and the spawn's tier, in zones that opt in
					// (zone-config instance_gold, stamped at instance
					// creation). Other zones keep template gold.
					if optIn, _ := r.GetTempData("instance_gold").(bool); optIn {
						mob.Character.Gold = InstanceMobGold(goldPaid, spawnInfo.InstanceTier)
					}

					if len(mob.LootPool) > 0 {
						scalar := float64(configs.GetBalanceConfig().LootBudgetScalar)
						goldPerPoint := float64(configs.GetBalanceConfig().GoldPerAffixPoint)
						for _, baseItemId := range mob.LootPool {
							affixedItem := items.GenerateAffixedItem(baseItemId, goldPaid, scalar, goldPerPoint)
							if affixedItem.ItemId > 0 {
								if _, worn, reason := mob.Character.Wear(affixedItem); !worn {
									mudlog.Warn("rooms.SpawnMob()",
										"mobName", mob.Character.Name,
										"mobId", mob.MobId,
										"itemId", affixedItem.ItemId,
										"reason", reason)
								}
							}
						}
					}
				}

				mob.Validate()

				// An archer on duty keeps its weapon nocked/chambered: load any
				// equipped ranged weapon (template gear or instance loot) so the
				// behavior tree opens with a shot instead of burning its first
				// round on a reload.
				mob.Character.Equipment.LoadEquippedRangedWeapons()

				// A schedule_id can have moved the mob to a different room
				// inside NewMobById (applyScheduleSpawnOverride). List the
				// instance in its ACTUAL room, not the spawn room, so the
				// spawn room doesn't render a ghost. See placementRoomFor.
				decision := placementRoomFor(r.RoomId, mob.Character.RoomId, func(roomId int) bool {
					return LoadRoom(roomId) != nil
				})
				if decision.resetRoomIdToSpawn {
					mob.Character.RoomId = r.RoomId
				}
				if decision.listRoomId == r.RoomId {
					listMobInRoom(r, mob.InstanceId)
				} else if target := LoadRoom(decision.listRoomId); target != nil {
					listMobInRoom(target, mob.InstanceId)
				} else {
					// Defensive: room vanished between the decision and now.
					// Strand-proof the mob in the spawn room.
					mob.Character.RoomId = r.RoomId
					listMobInRoom(r, mob.InstanceId)
				}

				// A respawn (the entry had a tracked despawn) narrates its
				// spawn entry's message to whoever is in the room, the way
				// the Drill Yard's "A fresh straw dummy is hauled out" was
				// written to read (#620: the field was parsed and never
				// sent). A first spawn (boot, room load) stays quiet, as
				// does one listed elsewhere by its schedule or spawned
				// hidden. Players walking in meet the mob already there:
				// MoveToRoom prepares the room before adding them. Only an
				// entry marked narraterespawn speaks (owner, #620): most
				// messages were written as scenery, not as arrivals.
				if spawnInfo.NarrateRespawn && spawnInfo.DespawnedRound > 0 && spawnInfo.Message != `` &&
					mob.Character.RoomId == r.RoomId && !mob.Character.IsHidden() {
					r.SendTextVisual(messaging.CategoryRoomEntry, spawnInfo.Message)
				}

				spawnInfo.InstanceId = mob.InstanceId
				spawnInfo.DespawnedRound = 0

				r.SpawnInfo[idx] = spawnInfo
			}

			roomManager.roomsWithMobs[r.RoomId] = len(r.mobs)

			// Since mob spanws cannot be combined with item/gold spawns, go next loop
			continue
		}

		if spawnInfo.ItemId > 0 || spawnInfo.Gold > 0 {

			// If no container specified, or the container specified exists, then spawn the item
			if spawnInfo.Container == `` {

				if _, alreadyExists := r.FindOnFloor(fmt.Sprintf(`!%d`, spawnInfo.ItemId), false); !alreadyExists {

					if item := items.New(spawnInfo.ItemId); item.ItemId != 0 {
						r.Items = append(r.Items, item) // just append to avoid a mutex double lock
						r.noteTreedFloorItem(item)
					}

				}

				if r.Gold < spawnInfo.Gold {
					r.Gold = spawnInfo.Gold
				}

				spawnInfo.DespawnedRound = roundNow

				r.SpawnInfo[idx] = spawnInfo

				continue
			}

			if containerName := r.FindContainerByName(spawnInfo.Container); containerName != `` {

				container := r.Containers[containerName]

				if _, alreadyExists := container.FindItem(fmt.Sprintf(`!%d`, spawnInfo.ItemId)); !alreadyExists {
					if item := items.New(spawnInfo.ItemId); item.ItemId != 0 {
						container.AddItem(item)
					}
				}

				if container.Gold < spawnInfo.Gold {
					container.Gold = spawnInfo.Gold
				}

				r.Containers[containerName] = container

				spawnInfo.DespawnedRound = roundNow

				r.SpawnInfo[idx] = spawnInfo

			}

		}

	}

	// Reach out one more room to prepare those exit rooms
	if !checkAdjacentRooms {
		return
	}

	prepRoomIds := []int{}
	for _, exit := range r.Exits {
		if exit.RoomId == r.RoomId {
			continue
		}
		prepRoomIds = append(prepRoomIds, exit.RoomId)
	}

	for _, exitRoomId := range prepRoomIds {

		if exitRoom := LoadRoom(exitRoomId); exitRoom != nil {

			if exitRoom.PlayerCt() < 1 { // Don't prepare rooms that players are already in
				exitRoom.Prepare(false) // Don't continue checking adjacent rooms or else gets in recursion trouble
			}
		}

	}

}

// CleanupMobSpawns clears the spawn slot of any instance that no longer exists.
// noCooldown is for a mob that left without dying (mob command `despawn`: a
// presence unload, an expired charm): the slot is ready at once and the mob's
// return is not narrated. Otherwise the slot waits out its RespawnRate and a
// marked entry narrates the return (a death, and `suicide vanish` for a mob
// that walks off in the story and must stay gone).
func (r *Room) CleanupMobSpawns(noCooldown bool) {

	roundNow := util.GetRoundCount()
	// First ensure any mobs that should be here are spawned
	for idx, spawnInfo := range r.SpawnInfo {

		// Make sure to clean up any instances that may be dead
		if spawnInfo.InstanceId > 0 {

			if mob := mobs.GetInstance(spawnInfo.InstanceId); mob == nil {

				spawnInfo.InstanceId = 0
				if noCooldown {
					spawnInfo.DespawnedRound = 0
				} else {
					spawnInfo.DespawnedRound = roundNow
				}

			}
		}

		r.SpawnInfo[idx] = spawnInfo
	}
}

// AddMob places a mob with cause other (follow unification 1.3 step 1).
func (r *Room) AddMob(mobInstanceId int) {
	r.AddMobBy(mobInstanceId, events.CauseOther)
}

// AddMobBy places a mob and names why. actions.RelocateMob calls it with its
// caller's cause; the fork guard pins where CauseWalk and CauseFlee are named,
// not who calls this.
func (r *Room) AddMobBy(mobInstanceId int, cause events.MoveCause) {

	mob := mobs.GetInstance(mobInstanceId)
	if mob == nil {
		return
	}

	r.MarkVisited(mobInstanceId, VisitorMob)

	events.AddToQueue(events.RoomChange{
		MobInstanceId: mobInstanceId,
		FromRoomId:    mob.Character.RoomId,
		ToRoomId:      r.RoomId,
		Unseen:        mob.Character.IsHidden(),
		Cause:         cause,
	})

	mob.Character.RoomId = r.RoomId
	mob.Character.Zone = r.Zone

	// #637: nobody arrives seated. Every mob room entry ends here (walking,
	// flee, recall, teleport, companion follow and summon, caravans, ferries,
	// admin and quest moves), so a sitter stands silently; MoveToRoom is the
	// player twin.
	mob.Character.StandForMove()

	// Chunk 4.3: record zone visits for the visit-zone goal type.
	// Lazily initialize the map; nil counts as "no zones visited".
	if r.Zone != "" {
		if mob.VisitedZones == nil {
			mob.VisitedZones = map[string]bool{}
		}
		mob.VisitedZones[r.Zone] = true
	}

	r.mobs = append(r.mobs, mobInstanceId)

	// Lighting plan 5a: see MoveToRoom.
	r.TrimLightFor(&mob.Character)

	roomManager.roomsWithMobs[r.RoomId] = len(r.mobs)
}

func (r *Room) RemoveMob(mobInstanceId int) {

	r.MarkVisited(mobInstanceId, VisitorMob, 1)

	mobLen := len(r.mobs)
	for i := range mobLen {
		if r.mobs[i] == mobInstanceId {
			r.mobs = append(r.mobs[:i], r.mobs[i+1:]...)
			break
		}
	}

	if len(r.mobs) < 1 {
		delete(roomManager.roomsWithMobs, r.RoomId)
	}

	// A player talking with this mob loses the conversation now, whatever
	// took the mob away: a move, a despawn or a death (#375).
	for _, userId := range r.players {
		if u := users.GetByUserId(userId); u != nil {
			u.CloseMenuWithMob(mobInstanceId)
		}
	}
}

func (r *Room) AddItem(item items.Item, stash bool) {

	item.Validate()

	if stash {
		r.Stash = append(r.Stash, item)
	} else {
		r.Items = append(r.Items, item)
		r.noteTreedFloorItem(item)
	}

}

func (r *Room) SetExitLock(exitName string, locked bool) {

	if exitInfo, ok := r.Exits[exitName]; ok {
		if !exitInfo.HasLock() {
			return
		}
		if locked {
			exitInfo.Lock.SetLocked()
		} else {
			exitInfo.Lock.SetUnlocked()
		}
		r.Exits[exitName] = exitInfo

	} else {
		for mut := range r.ActiveMutators {
			spec := mut.GetSpec()
			if exitInfo, ok = spec.Exits[exitName]; ok {
				if !exitInfo.HasLock() {
					continue
				}
				if locked {
					exitInfo.Lock.SetLocked()
				} else {
					exitInfo.Lock.SetUnlocked()
				}
				spec.Exits[exitName] = exitInfo
			}
		}
	}

}

// MarkExitTrapDefused clears the lock trap on the named exit and records the
// exit name so the disarm survives a restart or copyover.
//
// Why a separate name list instead of persisting the exit itself: Room.Exits
// is tagged `instance:"skip"`, so SaveRoomInstance never writes it and
// restoreSkipTaggedFields overwrites it from the template on every load. That
// tag is load-bearing — it is what stops a stale instance save from shadowing
// authored exit edits, a recurring source of "my change isn't taking effect"
// bugs — so it must not be removed. DefusedExits is the minimum state that has
// to outlive the process: a set of exit NAMES.
//
// This cannot reintroduce shadowing. Every property of every exit — the
// destination room, lock difficulty, exit message, oneway/secret flags — still
// comes wholly from the template on each load. The instance file cannot add,
// remove or redirect an exit; its only power is to clear TrapConditionIds on an exit
// the template already defines. A recorded name that no longer matches an
// authored exit is a silent no-op.
//
// One accepted consequence: if a builder later re-arms a trap on an exit a
// player already disarmed, the disarm keeps suppressing it. That is exactly how
// the container branch of the same command already behaves (Room.Containers is
// not skip-tagged and persists the cleared trap), and the standard
// instance-save wipe resets it.
func (r *Room) MarkExitTrapDefused(exitName string) {
	exitInfo, ok := r.Exits[exitName]
	if !ok {
		return
	}

	exitInfo.Lock.TrapConditionIds = nil
	r.Exits[exitName] = exitInfo

	if slices.Contains(r.DefusedExits, exitName) {
		return
	}
	r.DefusedExits = append(r.DefusedExits, exitName)
}

// applyDefusedExits re-clears the lock traps recorded in DefusedExits. Called
// after the instance overlay + restoreSkipTaggedFields have rebuilt Exits from
// the template, which would otherwise resurrect every disarmed trap.
func (r *Room) applyDefusedExits() {
	for _, exitName := range r.DefusedExits {
		exitInfo, ok := r.Exits[exitName]
		if !ok {
			// The authored exit was renamed or removed — nothing to clear.
			continue
		}
		if exitInfo.Lock.TrapConditionIds == nil {
			continue
		}
		exitInfo.Lock.TrapConditionIds = nil
		r.Exits[exitName] = exitInfo
	}
}

func (r *Room) GetExitInfo(exitName string) (exitInfo exit.RoomExit, ok bool) {

	// Do mutators first to allow for ephemeral/temporary "taking over" of exits.
	for mut := range r.ActiveMutators {
		spec := mut.GetSpec()
		if spec == nil {
			continue
		}
		if exitInfo, ok = spec.Exits[exitName]; ok {
			break
		}
	}

	if !ok {
		exitInfo, ok = r.Exits[exitName]
	}

	return exitInfo, ok
}

func (r *Room) GetRandomExit() (exitName string, roomId int) {
	return r.GetRandomExitWhere(nil)
}

// GetRandomExitWhere is GetRandomExit restricted to the exits keep accepts
// (nil keeps every one). Secret and locked exits are excluded before keep is
// asked. Flee passes the fleeing player's quest gate check (#588).
func (r *Room) GetRandomExitWhere(keep func(exitName string, roomId int) bool) (exitName string, roomId int) {
	return r.randomExit(func(_ string, ex exit.RoomExit) bool { return !ex.Secret }, keep)
}

// GetRandomKnownExit is GetRandomExit for a mover who may take the secret
// exits it has found (#781, owner ruling 13: an NPC's own wandering). Locked
// exits stay out, as in GetRandomExit.
func (r *Room) GetRandomKnownExit(char *characters.Character) (exitName string, roomId int) {
	return r.randomExit(func(name string, ex exit.RoomExit) bool {
		return r.exitKnown(char, name, ex)
	}, nil)
}

// randomExit picks uniformly among the unlocked room and mutator exits allowed
// accepts and keep (nil keeps every one) accepts. A name means the exit
// permanentExits settles on (an active mutator's takes the place of the
// room's), so allowed judges the exit a mover would actually take.
func (r *Room) randomExit(allowed func(exitName string, ex exit.RoomExit) bool, keep func(exitName string, roomId int) bool) (exitName string, roomId int) {

	allExits := map[string]int{}

	for exitName, ex := range r.permanentExits() {
		if !allowed(exitName, ex) {
			continue
		}
		if ex.Lock.IsLocked() {
			continue
		}

		allExits[exitName] = ex.RoomId
	}

	if keep != nil {
		for exitName, roomId := range allExits {
			if !keep(exitName, roomId) {
				delete(allExits, exitName)
			}
		}
	}

	roomSelection := util.Rand(len(allExits))

	for exitName, roomId := range allExits {
		if roomSelection == 0 {
			return exitName, roomId
		}
		roomSelection--
	}

	return ``, 0
}

func (r *Room) RemoveItem(i items.Item, stash bool) {

	if stash {
		for j := len(r.Stash) - 1; j >= 0; j-- {
			if r.Stash[j].Equals(i) {
				r.Stash = append(r.Stash[:j], r.Stash[j+1:]...)
				break
			}
		}
	} else {
		for j := len(r.Items) - 1; j >= 0; j-- {
			if r.Items[j].Equals(i) {
				r.Items = append(r.Items[:j], r.Items[j+1:]...)
				break
			}
		}
		// An item off the floor stops lighting the room (lighting 5e,
		// Rule 10): a no-op for anything that is not a lit fixture.
		itemlight.Clear(r.RoomId, i.UUID)
	}

}

func (r *Room) GetAllFloorItems(stash bool) []items.Item {

	found := []items.Item{}

	if stash {
		found = append(found, r.Stash...)
	}

	found = append(found, r.Items...)

	return found
}

// FindCorpse is FindCorpseIndex returning a value copy of the corpse. A caller
// that changes the corpse (loot, ownership) must use FindCorpseIndex and work
// on r.Corpses[idx], since a copy silently drops the mutation.
func (r *Room) FindCorpse(searchName string, viewer *characters.Character) (Corpse, bool) {
	idx := r.FindCorpseIndex(searchName, viewer)
	if idx < 0 {
		return Corpse{}, false
	}
	return r.Corpses[idx], true
}

// FindCorpseIndex returns the slice index of the non-prunable corpse
// searchName names (or -1), newest first. Callers mutate r.Corpses[idx] in
// place via a pointer.
//
// The match follows viewer's sight in this room (#435). Every corpse line
// hides the dead one's name below clear sight (Corpse.NameAt, #428), so a
// name that matched would confirm whose corpse it is: below SightFull each
// corpse, mob or player, answers only to the word "corpse", newest first and
// countable ("2.corpse"). A nil viewer (a system lookup, a test) matches by
// name as clear sight does. At every sight the word the corpse line shows,
// RemainsWord, stands for "corpse" (`look remains`, `2.remains`).
//
// The id form a touch button sends, "corpse!<serial>" (D16), is read first:
// it names one corpse in this room or none, at every sight, as the word
// "corpse" answers below clear sight (decision A12 of plan 3a-1).
func (r *Room) FindCorpseIndex(searchName string, viewer *characters.Character) int {

	if serial, isRef := parseCorpseRef(searchName); isRef {
		return r.corpseIndexBySerial(serial)
	}

	searchName = corpseSearchName(searchName)

	if viewer != nil && messaging.ParticipantSight(viewer, r) != messaging.SightFull {
		candidates := []string{}
		indexes := []int{}
		for idx, v := range slices.Backward(r.Corpses) {
			if v.Prunable {
				continue
			}
			candidates = append(candidates, `corpse`)
			indexes = append(indexes, idx)
		}
		match, closeMatch := util.FindMatchIndexIn(searchName, candidates...)
		if match < 0 {
			match = closeMatch
		}
		if match < 0 {
			return -1
		}
		return indexes[match]
	}

	playerCorpseLookup := map[string]int{}
	playerCorpses := []string{}

	mobCorpseLookup := map[string]int{}
	mobCorpses := []string{}

	// Iterate newest-first (corpses are appended on death) so a same-name
	// lookup keeps the most recent corpse and the generic-match candidate list
	// is newest-first — `look/loot corpse` inspects the last thing that died.
	for idx, c := range slices.Backward(r.Corpses) {

		if c.Prunable {
			continue
		}

		if c.UserId > 0 {
			name := corpseStem(c.Character.Name)
			if _, ok := playerCorpseLookup[name]; !ok {
				playerCorpseLookup[name] = idx
				playerCorpses = append(playerCorpses, name)
			}
		}

		if c.MobId > 0 {
			name := corpseStem(c.Character.Name)
			if _, ok := mobCorpseLookup[name]; !ok {
				mobCorpseLookup[name] = idx
				mobCorpses = append(mobCorpses, name)
			}
		}
	}

	userMatch, closeUserMatch := util.FindMatchIn(searchName, playerCorpses...)
	if userMatch != `` {
		return playerCorpseLookup[userMatch]
	}

	mobMatch, closeMobMatch := util.FindMatchIn(searchName, mobCorpses...)
	if mobMatch != `` {
		return mobCorpseLookup[mobMatch]
	}

	if closeUserMatch != `` {
		return playerCorpseLookup[closeUserMatch]
	} else if closeMobMatch != `` {
		return mobCorpseLookup[closeMobMatch]
	}

	return -1
}

// corpseIndexBySerial is the index of the non-prunable corpse numbered
// serial, or -1. Serial 0 numbers nothing.
func (r *Room) corpseIndexBySerial(serial uint64) int {
	if serial == 0 {
		return -1
	}
	for idx, c := range r.Corpses {
		if !c.Prunable && c.Serial == serial {
			return idx
		}
	}
	return -1
}

func (r *Room) FindOnFloor(itemName string, stash bool) (items.Item, bool) {

	if stash {
		// search the stash
		closeMatchItem, matchItem := items.FindMatchIn(itemName, r.Stash...)

		if matchItem.ItemId != 0 {
			return matchItem, true
		}

		if closeMatchItem.ItemId != 0 {
			return closeMatchItem, true
		}

		return items.Item{}, false
	}

	// Search floor
	closeMatchItem, matchItem := items.FindMatchIn(itemName, r.Items...)

	if matchItem.ItemId != 0 {
		return matchItem, true
	}

	if closeMatchItem.ItemId != 0 {
		return closeMatchItem, true
	}

	return items.Item{}, false
}

func (r *Room) MarkVisited(id int, vType VisitorType, subtrackTurns ...int) {

	if r.visitors == nil {
		r.visitors = make(map[VisitorType]map[int]uint64)
	}

	if _, ok := r.visitors[vType]; !ok {
		r.visitors[vType] = make(map[int]uint64)
	}

	lastSeen := util.GetTurnCount() + uint64(visitorTrackingTimeout*configs.GetTimingConfig().TurnsPerSecond())

	if len(subtrackTurns) > 0 {
		if uint64(subtrackTurns[0]) > lastSeen {
			lastSeen = 0
		} else {
			lastSeen -= uint64(subtrackTurns[0])
		}
	}

	r.visitors[vType][id] = lastSeen
	r.lastVisited = util.GetRoundCount()
}

func (r *Room) MobCt() int {

	return len(r.mobs)
}

func (r *Room) PlayerCt() int {

	return len(r.players)
}

func (r *Room) GetMobs(findTypes ...FindFlag) []int {

	mobMatches := []int{}
	if len(r.mobs) == 0 {
		return mobMatches
	}

	var typeFlag FindFlag = 0
	if len(findTypes) < 1 {
		typeFlag = FindAll
	} else {
		for _, ff := range findTypes {
			typeFlag |= ff
		}
	}

	// If no filtering, return every mob that still has a live instance.
	//
	// This used to return r.mobs verbatim. A stale id (an instance that was
	// destroyed while its id stayed in the list) therefore rendered as a
	// phantom in "Also here:" that could not be looked at, attacked, or
	// talked to. Filtering here means a stale id is invisible immediately,
	// even before Prepare() prunes it.
	if typeFlag == FindAll {
		liveMobs := make([]int, 0, len(r.mobs))
		for _, mobId := range r.mobs {
			if mobs.GetInstance(mobId) != nil {
				liveMobs = append(liveMobs, mobId)
			}
		}
		return liveMobs
	}

	var isCharmed bool = false

	for _, mobId := range r.mobs {

		mob := mobs.GetInstance(mobId)
		if mob == nil {
			continue
		}

		if typeFlag == FindAll {
			mobMatches = append(mobMatches, mobId)
			continue
		}

		if tgt := mob.Character.CurrentCombatTarget(); mob.Character.IsInCombat() {
			if typeFlag&FindFightingPlayer == FindFightingPlayer && tgt.UserId != 0 {
				mobMatches = append(mobMatches, mobId)
				continue
			}
			if typeFlag&FindFightingMob == FindFightingMob && tgt.MobInstanceId != 0 {
				mobMatches = append(mobMatches, mobId)
				continue
			}
		}

		if typeFlag&FindNative == FindNative {
			if mob.HomeRoomId == r.RoomId {
				mobMatches = append(mobMatches, mobId)
				continue
			}
			// If not native, and that was all we were looking for, abort further tests
			if typeFlag == FindNative {
				continue
			}
		}

		// Useful to find any mobs that will always attack players
		if mob.AutoAggro && typeFlag&FindHostile == FindHostile {
			mobMatches = append(mobMatches, mobId)
			continue
		}

		isCharmed = mob.Character.IsCharmed()

		if isCharmed && typeFlag&FindCharmed == FindCharmed {
			mobMatches = append(mobMatches, mobId)
			continue
		}

		// If not allied with players
		// and not current aggressive to anything
		// and won't automatically attack players
		if typeFlag&FindNeutral == FindNeutral && !isCharmed && !mob.Character.IsInCombat() && !mob.AutoAggro {
			mobMatches = append(mobMatches, mobId)
			continue
		}

		// An off-shift keeper (mobs.OffShift: Kerra at the tavern of an
		// evening) is not a merchant there: no list, buy, sell, offer or
		// appraise finds her, so her stock never mixes into another keeper's
		// shop. actions.RefuseIfShopClosed still finds her, to say so.
		if typeFlag&FindMerchant == FindMerchant && mob.HasShop() && !mob.OffShift() {
			mobMatches = append(mobMatches, mobId)
			continue
		}

		if typeFlag&FindDowned == FindDowned && mob.Character.Health < 1 {
			mobMatches = append(mobMatches, mobId)
			continue
		}

		if typeFlag&FindWithConditions == FindWithConditions && len(mob.Character.Conditions.List) > 0 {
			mobMatches = append(mobMatches, mobId)
			continue
		}

		if typeFlag&FindHasPet == FindHasPet && mob.Character.Pet.Exists() {
			mobMatches = append(mobMatches, mobId)
			continue
		}
	}

	return mobMatches
}

func (r *Room) GetPlayers(findTypes ...FindFlag) []int {

	playerMatches := []int{}
	if len(r.players) == 0 {
		return playerMatches
	}

	var typeFlag FindFlag = 0
	if len(findTypes) < 1 {
		typeFlag = FindAll
	} else {
		for _, ff := range findTypes {
			typeFlag |= ff
		}
	}

	// If no filtering, just copy all mobs in the room and return it
	if typeFlag == FindAll {
		return append([]int{}, r.players...)
	}

	var isCharmed bool = false

	for _, userId := range r.players {

		user := users.GetByUserId(userId)
		if user == nil {
			continue
		}

		if typeFlag == FindAll {
			playerMatches = append(playerMatches, userId)
			continue
		}

		if tgt := user.Character.CurrentCombatTarget(); user.Character.IsInCombat() {
			if typeFlag&FindFightingPlayer == FindFightingPlayer && tgt.UserId != 0 {
				playerMatches = append(playerMatches, userId)
				continue
			}
			if typeFlag&FindFightingMob == FindFightingMob && tgt.MobInstanceId != 0 {
				playerMatches = append(playerMatches, userId)
				continue
			}
		}

		isCharmed = user.Character.IsCharmed()

		if isCharmed && typeFlag&FindCharmed == FindCharmed {
			playerMatches = append(playerMatches, userId)
			continue
		}

		// If not allied with players
		// and not current aggressive to anything
		// and won't automatically attack players
		if typeFlag&FindNeutral == FindNeutral && !isCharmed && !user.Character.IsInCombat() {
			playerMatches = append(playerMatches, userId)
			continue
		}

		if typeFlag&FindMerchant == FindMerchant && user.HasShop() {
			playerMatches = append(playerMatches, userId)
			continue
		}

		if typeFlag&FindDowned == FindDowned && user.Character.Health < 1 {
			playerMatches = append(playerMatches, userId)
			continue
		}

		if typeFlag&FindWithConditions == FindWithConditions && len(user.Character.Conditions.List) > 0 {
			playerMatches = append(playerMatches, userId)
			continue
		}

		if typeFlag&FindHasPet == FindHasPet && user.Character.Pet.Exists() {
			playerMatches = append(playerMatches, userId)
			continue
		}
	}

	return playerMatches
}

func (r *Room) IsCalm() bool {
	return !r.ArePlayersAttacking(0) && !r.AreMobsAttacking(0)
}

func (r *Room) ArePlayersAttacking(userId int) bool {

	for _, playerId := range r.players {
		if playerId == userId {
			continue
		}
		if u := users.GetByUserId(playerId); u != nil {
			if u.Character.IsInCombat() && (userId == 0 || u.Character.CurrentCombatTarget().UserId == userId) {
				return true
			}
		}
	}

	return false
}

func (r *Room) AreMobsAttacking(userId int) bool {

	for _, mobId := range r.mobs {
		mob := mobs.GetInstance(mobId)
		if mob == nil {
			continue
		}
		if mob.Character.IsInCombat() && (userId == 0 || mob.Character.CurrentCombatTarget().UserId == userId) {
			return true
		}
	}
	return false
}

// Returns a list of recent visitors and how cold the trail is getting
func (r *Room) Visitors(vType VisitorType) map[int]float64 {

	ret := make(map[int]float64)

	tps := configs.GetTimingConfig().TurnsPerSecond()
	if _, ok := r.visitors[vType]; ok {
		for userId, expires := range r.visitors[vType] {
			ret[userId] = float64(expires-util.GetTurnCount()) / float64(visitorTrackingTimeout*tps)
		}

	}

	return ret
}

func (r *Room) HasVisited(id int, vType VisitorType) bool {
	//	r.PruneVisitors()

	if _, ok := r.visitors[vType]; !ok {
		return false
	}

	_, ok := r.visitors[vType][id]

	return ok
}

func (r *Room) GetDescription() string {
	return r.Description
}

func (r *Room) HasRecentVisitors() bool {

	return r.visitors != nil && len(r.visitors) > 0
}

func (r *Room) GetPublicSigns() []Sign {

	visibleSigns := []Sign{}
	for _, sign := range r.Signs {
		if sign.VisibleUserId == 0 {
			visibleSigns = append(visibleSigns, sign)
		}
	}

	return visibleSigns
}

func (r *Room) GetPrivateSigns() []Sign {

	privateSigns := []Sign{}
	for _, sign := range r.Signs {
		if sign.VisibleUserId != 0 {
			privateSigns = append(privateSigns, sign)
		}
	}

	return privateSigns
}

// Returns true if a sign was replaced
func (r *Room) AddSign(displayText string, visibleUserId int, daysBeforeDecay int) bool {

	s := Sign{
		VisibleUserId: visibleUserId,
		DisplayText:   displayText,
		Expires:       time.Now().Add(time.Hour * 24 * time.Duration(daysBeforeDecay)),
	}

	// If it's a public sign and one exists, replace it.
	// If it's a private rune and one exists for this player, replace it.
	for i, sign := range r.Signs {
		if sign.VisibleUserId == visibleUserId {
			r.Signs[i] = s
			return true
		}
	}

	r.Signs = append(r.Signs, s)
	return false
}

// FindByName resolves a player and a mob by name with no perception limit.
// Staff tools and mob callers use it; a player command that names a creature
// uses FindByNameSeenBy.
func (r *Room) FindByName(searchName string, findTypes ...FindFlag) (playerId int, mobInstanceId int) {
	return r.FindByNameSeenBy(nil, searchName, findTypes...)
}

// FindByNameSeenBy resolves a player and a mob by name as viewer would: a
// creature viewer does not perceive (characters.Character.Perceives) is skipped
// BEFORE matching, so it cannot be named and does not count toward `2.name` or
// `name#2`. The room listing reads the same rule. A nil viewer is FindByName.
func (r *Room) FindByNameSeenBy(viewer *characters.Character, searchName string, findTypes ...FindFlag) (playerId int, mobInstanceId int) {
	if len(findTypes) < 1 {
		findTypes = []FindFlag{FindAll}
	}
	mobInstanceId, _ = r.findMobByName(viewer, searchName, findTypes...)
	playerId, _ = r.findPlayerByName(viewer, searchName, findTypes...)
	return playerId, mobInstanceId
}

func (r *Room) FindByPetName(searchName string) (playerId int) {
	// Map name to display name
	petOwners := map[string]int{}
	petNames := []string{}

	for _, uId := range r.GetPlayers(FindHasPet) {
		if u := users.GetByUserId(uId); u != nil {
			petOwners[u.Character.Pet.Name] = u.UserId
			petNames = append(petNames, u.Character.Pet.Name)
		}
	}

	match, closeMatch := util.FindMatchIn(searchName, petNames...)
	if match == `` {
		if closeMatch == `` {
			return 0
		}
		return petOwners[closeMatch]
	}

	return petOwners[match]
}

func (r *Room) findPlayerByName(viewer *characters.Character, searchName string, findTypes ...FindFlag) (int, error) {

	if len(searchName) > 1 {
		if searchName[0] == '#' {
			return 0, errors.New("user not found")
		}
		if searchName[0] == '@' {
			userIdMatch, _ := strconv.Atoi(searchName[1:])

			for _, uId := range r.GetPlayers(findTypes...) {

				if userIdMatch > 0 {
					if uId != userIdMatch {
						continue
					}
					// A stale id (u == nil, no live record behind it) is not a
					// creature to perceive at all, so the perception check does
					// not apply: it resolves as it always has, and the caller's
					// own stale-id handling reports it (see
					// usercommands/attack_stale_target_test.go). The mob #id
					// branch needs no twin, because GetMobs prunes stale ids.
					if viewer != nil {
						if u := users.GetByUserId(uId); u != nil && !viewer.Perceives(u.Character) {
							return 0, errors.New("user not found")
						}
					}
					return uId, nil
				}
			}
			return 0, errors.New("user not found")
		}
	}

	namesInRoom := []string{}
	// are they looking at a player?
	playerLookup := map[string]int{}
	for _, uId := range r.GetPlayers(findTypes...) {
		u := users.GetByUserId(uId)

		// A stale id in r.players makes GetByUserId return nil. This is the
		// exact player-side twin of the findMobByName stale-id panic fixed
		// 2026-08-08: FindByName resolves the mob FIRST, then this loop
		// panicked on the stale user id, the panic threw away the already-
		// resolved mob id, and events.invokeListenerSafely swallowed the
		// whole command with zero output. Because look/GetRoomDetails never
		// calls this function, the room kept rendering normally — "look
		// lists it, nothing can target it", for every named command, until
		// the player list changed. See respawn_targeting_test.go.
		if u == nil {
			continue
		}

		if viewer != nil && !viewer.Perceives(u.Character) {
			continue
		}

		playerLookup[u.Character.Name] = u.UserId
		namesInRoom = append(namesInRoom, u.Character.Name)
	}

	closeMatch, fullMatch := util.FindMatchIn(searchName, namesInRoom...)

	if len(fullMatch) == 0 {
		fullMatch = closeMatch
	}

	if len(fullMatch) == 0 {
		return 0, errors.New("player not found")
	}

	return playerLookup[fullMatch], nil
}

func (r *Room) findMobByName(viewer *characters.Character, searchName string, findTypes ...FindFlag) (int, error) {

	if len(searchName) > 1 {
		if searchName[0] == '@' {
			return 0, errors.New("mob not found")
		}
		if searchName[0] == '#' {
			mobIdMatch, _ := strconv.Atoi(searchName[1:])

			for _, mId := range r.GetMobs(findTypes...) {

				if mobIdMatch > 0 {
					if mId != mobIdMatch {
						continue
					}
					if viewer != nil {
						if m := mobs.GetInstance(mId); m == nil || !viewer.Perceives(&m.Character) {
							return 0, errors.New("mob not found")
						}
					}
					return mId, nil
				}
			}
			return 0, errors.New("mob not found")
		}
	}

	namesInRoom := []string{}
	friendlyMobs := map[int]*mobs.Mob{}
	mobLookup := map[string]int{}
	for _, mId := range r.GetMobs(findTypes...) {

		m := mobs.GetInstance(mId)

		// A stale id in r.mobs makes GetInstance return nil. Without this
		// guard the deref below panicked, the recovery upstream swallowed it,
		// and the player saw "Look at what???" — for EVERY mob in the room,
		// not just the stale one, because the loop never completed. Every
		// other GetInstance call in this file already guards; this one did
		// not. See the prune in Prepare() that stops the ids going stale.
		if m == nil {
			continue
		}

		if viewer != nil && !viewer.Perceives(&m.Character) {
			continue
		}

		if m.Character.IsCharmed() {
			friendlyMobs[mId] = m // Put friendly mobs at the end of the list.
			continue
		}

		mobName := fmt.Sprintf(`%s#%d`, m.Character.Name, len(namesInRoom)+1) // skeleton#1, skeleton#2 etc
		mobLookup[mobName] = mId
		namesInRoom = append(namesInRoom, mobName)

	}

	// Now add the friendly mobs (at the end)
	for mId, m := range friendlyMobs {
		mobName := fmt.Sprintf(`%s#%d`, m.Character.Name, len(namesInRoom)+1)
		mobLookup[mobName] = mId
		namesInRoom = append(namesInRoom, mobName)
		delete(friendlyMobs, mId)
	}

	closeMatch, fullMatch := util.FindMatchIn(searchName, namesInRoom...)

	if len(fullMatch) == 0 {
		fullMatch = closeMatch
	}

	if len(fullMatch) == 0 {
		return 0, errors.New("mob not found")
	}

	return mobLookup[fullMatch], nil

}

// PerceivedMobOrdinals numbers the mobs viewer perceives in r whose name
// another perceived mob here shares, as look's roster numbers them (touch
// arc spec 3, D19): mob instance id to its 1-based place among the
// perceived mobs of its name, in room order. A mob listed here whose
// Character.RoomId is another room (a stale listing) is skipped, as is any
// mob viewer does not perceive, so a hidden twin is never counted, unlike
// GetMobDuplicateIndex. Unique names are absent from the map.
func (r *Room) PerceivedMobOrdinals(viewer *characters.Character) map[int]int {
	type perceived struct {
		id   int // the room's listing id, the key the roster reads
		name string
	}
	count := map[string]int{}
	seen := []perceived{}
	for _, id := range r.mobs {
		m := mobs.GetInstance(id)
		if m == nil || m.Character.RoomId != r.RoomId || !viewer.Perceives(&m.Character) {
			continue
		}
		count[m.Character.Name]++
		seen = append(seen, perceived{id, m.Character.Name})
	}
	out := map[int]int{}
	next := map[string]int{}
	for _, p := range seen {
		if count[p.name] > 1 {
			next[p.name]++
			out[p.id] = next[p.name]
		}
	}
	return out
}

// GetMobDuplicateIndex returns the 1-based duplicate index for a mob in this
// room, or 0 if no other mob shares the same name. The ordering matches
// findMobByName() so that the visual index corresponds to the #N targeting.
func (r *Room) GetMobDuplicateIndex(mobInstanceId int) int {
	nameCount := map[string]int{}
	type entry struct {
		instanceId int
		name       string
	}
	var ordered []entry

	// First collect all mobs in room order (non-charmed first, then charmed)
	for _, mId := range r.GetMobs() {
		if m := mobs.GetInstance(mId); m != nil {
			if m.Character.IsCharmed() {
				continue // handle below
			}
			ordered = append(ordered, entry{mId, m.Character.Name})
			nameCount[m.Character.Name]++
		}
	}
	for _, mId := range r.GetMobs() {
		if m := mobs.GetInstance(mId); m != nil {
			if m.Character.IsCharmed() {
				ordered = append(ordered, entry{mId, m.Character.Name})
				nameCount[m.Character.Name]++
			}
		}
	}

	// If the target mob's name is unique, return 0
	targetName := ""
	for _, e := range ordered {
		if e.instanceId == mobInstanceId {
			targetName = e.name
			break
		}
	}
	if targetName == "" || nameCount[targetName] <= 1 {
		return 0
	}

	// Assign sequential index among mobs with the same name
	idx := 0
	for _, e := range ordered {
		if e.name == targetName {
			idx++
			if e.instanceId == mobInstanceId {
				return idx
			}
		}
	}
	return 0
}

// FindExitTo is the exit of r leading to roomId as a line prints it, or ""
// when none does: the first of ExitsTo, so a plain exit beats a temporary one
// and both beat a secret one, A to Z within each (#781). A temporary exit
// answers its Title. Before the ranking it walked the maps in random order,
// so a line could name, and teach, a secret exit while a plain one also led
// back.
func (r *Room) FindExitTo(roomId int) string {
	way, _ := r.FirstExitTo(roomId)
	return way.Name
}

// plainExitTo is FindExitTo's fast path, for every mob step: when the only
// ways to roomId are plain room exits (no secret one among them, no
// temporary exit there, no active mutator with exits that could add one or
// take a room exit's place), the answer is the first of them A to Z, ExitsTo's
// own answer, found without building and sorting a list. ok is false when any
// of those is present; ExitsTo then decides.
func (r *Room) plainExitTo(roomId int) (name string, ok bool) {
	for key, ex := range r.Exits {
		if ex.RoomId != roomId {
			continue
		}
		if ex.Secret {
			return "", false
		}
		if name == "" || key < name {
			name = key
		}
	}
	for _, ex := range r.ExitsTemp {
		if ex.RoomId == roomId {
			return "", false
		}
	}
	for mut := range r.ActiveMutators {
		if spec := mut.GetSpec(); spec != nil && len(spec.Exits) > 0 {
			return "", false
		}
	}
	return name, true
}

func (r *Room) FindContainerByName(containerNameSearch string) string {

	if len(r.Containers) == 0 {
		return ``
	}

	containerNames := []string{}
	for containerName := range r.Containers {
		containerNames = append(containerNames, containerName)
	}

	exactMatch, closeMatch := util.FindMatchIn(containerNameSearch, containerNames...)

	if len(exactMatch) > 0 {
		return exactMatch
	}

	return closeMatch
}

// ContainerVisibleTo reports whether char can see the room's container
// named name: it exists, and it is not hidden or char has discovered it in
// this room (search records the find). A nil char sees no hidden container.
// The one statement of the rule: every command and the GMCP room view used
// to write it out by hand (#442).
func (r *Room) ContainerVisibleTo(char *characters.Character, name string) bool {
	c, ok := r.Containers[name]
	if !ok {
		return false
	}
	if !c.Hidden {
		return true
	}
	return char != nil && char.HasDiscovery(r.RoomId, name)
}

// FindVisibleContainerByName is FindContainerByName limited to the
// containers char can see (ContainerVisibleTo): "" when the match is a
// hidden container char has not discovered, as if it were not there.
func (r *Room) FindVisibleContainerByName(char *characters.Character, containerNameSearch string) string {
	name := r.FindContainerByName(containerNameSearch)
	if name == `` || !r.ContainerVisibleTo(char, name) {
		return ``
	}
	return name
}

// HiddenNounKnownTo reports whether char has found the room's hidden noun
// key: the room has it and char.HasDiscovery. A nil char has found none.
// The one statement of the rule, as ContainerVisibleTo is for containers:
// look, search, the nudge and the touch deck call it (3n).
func (r *Room) HiddenNounKnownTo(char *characters.Character, key string) bool {
	if char == nil {
		return false
	}
	if _, ok := r.HiddenNouns[key]; !ok {
		return false
	}
	return char.HasDiscovery(r.RoomId, key)
}

// HiddenNounKeys is the room's hidden noun keys, sorted: the one list look,
// search and hiddenNounKeysKnownTo walk, so rolls and output come in a fixed
// order.
func (r *Room) HiddenNounKeys() []string {
	return slices.Sorted(maps.Keys(r.HiddenNouns))
}

// hiddenNounKeysKnownTo is the room's hidden noun keys char has found
// (HiddenNounKnownTo), sorted (HiddenNounKeys).
func (r *Room) hiddenNounKeysKnownTo(char *characters.Character) []string {
	var known []string
	for _, key := range r.HiddenNounKeys() {
		if r.HiddenNounKnownTo(char, key) {
			known = append(known, key)
		}
	}
	return known
}

// findHiddenNounIn is the key of keys search names: the key itself, else
// util.FindMatchIn's exact then close match, then the same over the
// hyphen-folded keys (a hyphen matches a space on both sides, see FindNoun).
// "" when it names none. keys come sorted, so a tie resolves the same way
// every time.
func findHiddenNounIn(keys []string, search string) string {
	if slices.Contains(keys, search) {
		return search
	}
	exact, close := util.FindMatchIn(search, keys...)
	if exact != "" {
		return exact
	}
	if close != "" {
		return close
	}
	foldedKeys := make([]string, 0, len(keys))
	back := make(map[string]string, len(keys))
	for _, k := range keys {
		fk := util.NounHyphenFold(k)
		if prev, dup := back[fk]; dup && prev < k {
			continue
		}
		back[fk] = k
		foldedKeys = append(foldedKeys, fk)
	}
	exact, close = util.FindMatchIn(util.NounHyphenFold(search), foldedKeys...)
	if exact != "" {
		return back[exact]
	}
	if close != "" {
		return back[close]
	}
	return ""
}

// foldedNouns returns nouns with every key (and alias target) hyphen-folded
// (util.NounHyphenFold), and a map from each folded key back to the authored
// key. Two keys that fold alike keep the lexicographically smaller one.
func foldedNouns(nouns map[string]string) (folded map[string]string, back map[string]string) {
	folded = make(map[string]string, len(nouns))
	back = make(map[string]string, len(nouns))
	for k, v := range nouns {
		fk := util.NounHyphenFold(k)
		if prev, dup := back[fk]; dup && prev < k {
			continue
		}
		back[fk] = k
		if strings.HasPrefix(v, ":") {
			v = ":" + util.NounHyphenFold(v[1:])
		}
		folded[fk] = v
	}
	return folded, back
}

// FindNoun resolves what a player typed to a room noun key and its
// description. A hyphen matches a space on both sides (the room text shows
// `nave-lamps` for the noun `nave lamps`), but a key the player typed exactly
// is taken as authored.
func (r *Room) FindNoun(noun string) (foundNoun string, nounDescription string) {
	if len(r.Nouns) == 0 {
		return "", ""
	}
	if _, exact := r.Nouns[strings.ToLower(strings.TrimSpace(noun))]; exact {
		return findNounIn(r.Nouns, noun)
	}
	folded, back := foldedNouns(r.Nouns)
	key, desc := findNounIn(folded, util.NounHyphenFold(noun))
	if key == "" {
		return "", ""
	}
	return back[key], desc
}

// resolveNounName is name's entry in roomNouns: a direct match, or a
// single-level alias (":target") whose target is a direct entry. An alias
// whose target is itself an alias, or missing, names nothing, so a circular
// pair never loops.
func resolveNounName(roomNouns map[string]string, name string) (key, desc string, ok bool) {
	desc, ok = roomNouns[name]
	if !ok {
		return ``, ``, false
	}
	if target, isAlias := strings.CutPrefix(desc, ":"); isAlias {
		td, ok2 := roomNouns[target]
		if !ok2 || strings.HasPrefix(td, ":") {
			return ``, ``, false
		}
		return target, td, true
	}
	return name, desc, true
}

// namedInFull is the key of nouns that phrase names by the key's own words:
// a key equal to phrase as typed (lower-cased) first, so an exact
// "bench-vise" beats "bench vise"; then a key whose NameForm is phrase's
// (article optional, case and apostrophes ignored, hyphen or space); then a
// singular or plural spelling of a key (util.NounsDifferOnlyByNumber on the
// two NameForms), but only when phrase's NameForm is not a word of another
// key's (so "grave" reaches "Elgar's grave" by its word, as quest 20 sends
// players, not "graves" by spelling). An alias key names its target
// (resolveNounName). Keys are tried sorted, so a tie resolves the same way
// every time. Spec 3n section 1.1; #403 owns the wider rule.
func namedInFull(nouns map[string]string, phrase string) (key, desc string, ok bool) {
	phrase = strings.TrimSpace(phrase)
	if len(phrase) >= 2 && phrase[0] == '"' && phrase[len(phrase)-1] == '"' {
		phrase = strings.TrimSpace(phrase[1 : len(phrase)-1])
	}
	if phrase == `` || len(nouns) == 0 {
		return ``, ``, false
	}
	if key, desc, ok := resolveNounName(nouns, strings.ToLower(phrase)); ok {
		return key, desc, true
	}
	want := NameForm(phrase)
	if want == `` {
		return ``, ``, false
	}
	keys := slices.Sorted(maps.Keys(nouns))
	forms := make([]string, len(keys))
	for i, k := range keys {
		forms[i] = NameForm(k)
	}
	for i, k := range keys {
		if forms[i] != want {
			continue
		}
		if key, desc, ok := resolveNounName(nouns, k); ok {
			return key, desc, true
		}
	}
	for i, k := range keys {
		if !util.NounsDifferOnlyByNumber(forms[i], want) || wordOfAnotherForm(forms, i, want) {
			continue
		}
		if key, desc, ok := resolveNounName(nouns, k); ok {
			return key, desc, true
		}
	}
	return ``, ``, false
}

// wordOfAnotherForm reports whether word is one word of any of forms but
// forms[skip].
func wordOfAnotherForm(forms []string, skip int, word string) bool {
	for i, f := range forms {
		if i != skip && slices.Contains(strings.Fields(f), word) {
			return true
		}
	}
	return false
}

// NounNamedInFull is the room noun, or hidden noun char has found, that
// phrase names in full (namedInFull over the visible nouns, then over the
// found hidden keys). hidden reports a hidden noun. Owner 2026-12-07: a noun
// named in full beats an own item, creature or player not named in full
// ("Noun in full wins", "Same rule as items", "Noun wins") and, when found,
// a hidden noun named in full beats a word of a visible noun ("Both").
func (r *Room) NounNamedInFull(char *characters.Character, phrase string) (key, desc string, hidden, ok bool) {
	if key, desc, ok := namedInFull(r.Nouns, phrase); ok {
		return key, desc, false, true
	}
	known := r.hiddenNounKeysKnownTo(char)
	if len(known) == 0 {
		return ``, ``, false, false
	}
	// A hidden noun's text is never an alias: each key stands for itself.
	self := make(map[string]string, len(known))
	for _, k := range known {
		self[k] = k
	}
	if key, _, ok := namedInFull(self, phrase); ok {
		return key, r.HiddenNouns[key].Description, true, true
	}
	return ``, ``, false, false
}

// FindLookNoun is what `look <phrase>` reaches among the room's nouns and
// the hidden nouns char has found: NounNamedInFull, then FindNoun, then the
// fuzzy hidden match over the found keys only (findHiddenNounIn), so an
// unfound key never shadows a found one. hidden reports a hidden noun, whose
// desc is its Description. look, search (FindSearchFeature) and the touch
// deck's line check all resolve through it.
func (r *Room) FindLookNoun(char *characters.Character, phrase string) (key, desc string, hidden bool) {
	if key, desc, hidden, ok := r.NounNamedInFull(char, phrase); ok {
		return key, desc, hidden
	}
	if key, desc := r.FindNoun(phrase); key != `` {
		return key, desc, false
	}
	if key := findHiddenNounIn(r.hiddenNounKeysKnownTo(char), phrase); key != `` {
		return key, r.HiddenNouns[key].Description, true
	}
	return ``, ``, false
}

func findNounIn(nouns map[string]string, noun string) (foundNoun string, nounDescription string) {
	// The whole name first (3n): "hearth marks" is the hearth marks, never
	// the hearth by its first word.
	if key, desc, ok := namedInFull(nouns, noun); ok {
		return key, desc
	}

	// Flatten the room nouns and create single-word aliases for multi-word
	// nouns, over sorted keys so a shared word resolves the same way every
	// time: first to a key whose last word it is ("oak" to "old oak", not
	// "oak bark"), then to the key sorted first.
	keys := slices.Sorted(maps.Keys(nouns))
	roomNouns := maps.Clone(nouns)
	addWordAlias := func(part, originalNoun string) {
		if _, exists := roomNouns[part]; exists {
			return
		}
		roomNouns[part] = ":" + originalNoun
	}
	for _, originalNoun := range keys {
		if i := strings.LastIndex(originalNoun, " "); i >= 0 {
			addWordAlias(originalNoun[i+1:], originalNoun)
		}
	}
	for _, originalNoun := range keys {
		if strings.Contains(originalNoun, " ") {
			for part := range strings.SplitSeq(originalNoun, " ") {
				addWordAlias(part, originalNoun)
			}
		}
	}

	// Build candidate noun list
	testNouns := util.SplitButRespectQuotes(noun)
	for i := 0; i < len(testNouns); i++ {
		if strings.Contains(testNouns[i], " ") {
			for part := range strings.SplitSeq(testNouns[i], " ") {
				testNouns = append(testNouns, strings.ToLower(strings.TrimSpace(part)))
			}
		}
	}
	if len(testNouns) > 1 {
		testNouns = append(testNouns, strings.ToLower(strings.TrimSpace(noun)))
	}

	// Try each candidate: exact, singular/plural, alias-aware
	for _, cand := range testNouns {
		newNoun := strings.ToLower(strings.TrimSpace(cand))

		// Direct match or single-level alias (alias->alias or a missing
		// target is ignored).
		if key, desc, ok := resolveNounName(roomNouns, newNoun); ok {
			return key, desc
		}

		// Singular/plural spellings of the typed word, in precedence order.
		for _, tn := range util.NounNumberVariants(newNoun) {
			if key, desc, ok := resolveNounName(roomNouns, tn); ok {
				return key, desc
			}
		}
	}

	allNames := slices.Sorted(maps.Keys(roomNouns))

	// Multi-word noun match
	for _, full := range allNames {
		if strings.Contains(full, " ") {
			for _, part := range testNouns {
				if strings.Contains(full, part) {
					if key, desc, ok := resolveNounName(roomNouns, full); ok {
						return key, desc
					}
				}
			}
		}
	}

	// Single-word match for multi-word nouns
	for _, full := range allNames {
		if !strings.Contains(full, " ") {
			for _, part := range testNouns {
				if part == full {
					if key, desc, ok := resolveNounName(roomNouns, full); ok {
						return key, desc
					}
				}
			}
		}
	}

	return "", ""
}

// NounNamedBy returns the key of the room noun that phrase names, or "" when
// it names none. It resolves through FindNoun, so every name the room accepts
// for a noun (its key, a data alias, a word of a multi-word name, a
// singular/plural spelling) resolves to the noun's key. Unlike FindNoun, which
// is lenient for `look` and settles for any one word it recognises, the
// result counts only when every word of phrase is a word of one of that
// noun's names (or a singular/plural spelling of one): "floor board" names
// `floorboard` through its alias, "i found the board" names nothing. Words
// compare in NameForm, the one full-name comparison (a leading article
// optional, case and apostrophes ignored, hyphen or space), so it agrees with
// FindLookNoun: "potters wheel" and "potter's wheel" both name "the potter's
// wheel" (owner 2026-12-08, 3n). A contraction can name a noun whose letters
// it spells ("we'll" names "well", "she'll" names "shell"), as look does.
// Quest triggers match on it
// (questengine.EventDetails.RoomNoun), and every command's words reach them,
// so a sentence must not.
func (r *Room) NounNamedBy(phrase string) string {
	phrase = util.NounHyphenFold(strings.ToLower(strings.TrimSpace(phrase)))
	if phrase == "" || len(r.Nouns) == 0 {
		return ""
	}
	key, _ := r.FindNoun(phrase)
	if key == "" {
		return ""
	}
	if !WordsOfNames(phrase, r.NounNames(key)...) {
		return ""
	}
	return key
}

// NounNames is the room noun key and every alias key that points at it
// (`board: ":floorboard"`), in no fixed order; none when key is no noun
// here. NounNamedBy reads a noun's names from it, and so does the 3n label
// guard's ShortensName check.
func (r *Room) NounNames(key string) []string {
	var names []string
	for name, desc := range r.Nouns {
		if name == key || desc == ":"+key {
			names = append(names, name)
		}
	}
	return names
}

// ShortensName reports whether phrase is one of names shortened: that
// name's words in order with words left out, keeping its head noun (the
// name's last word). Each word may be a singular or plural spelling of the
// name's word (util.NounNumberVariants), and all compare in NameForm, as
// WordsOfNames does. Each name is judged alone, so a label reached through
// an alias is judged against that alias key ("pail" for `pail: ":old
// well"`), and words of two names never mix. It is the 3n label guard's
// rule beside WordsOfNames (Task 10d, owner 2026-12-08: a label says what
// the noun is called): an adjective alone ("old" for "old well"), words out
// of order or repeated, and a word the name lacks ("in well") all fail.
func ShortensName(phrase string, names ...string) bool {
	typed := strings.Fields(NameForm(phrase))
	if len(typed) == 0 {
		return false
	}
	sameWord := func(t, w string) bool {
		return t == w || slices.Contains(util.NounNumberVariants(t), w)
	}
	for _, name := range names {
		words := strings.Fields(NameForm(name))
		if len(words) == 0 || !sameWord(typed[len(typed)-1], words[len(words)-1]) {
			continue
		}
		// The words before the head: in order, each name word used at most
		// once (greedy earliest match decides whether a subsequence exists).
		i := 0
		for _, w := range words[:len(words)-1] {
			if i < len(typed)-1 && sameWord(typed[i], w) {
				i++
			}
		}
		if i == len(typed)-1 {
			return true
		}
	}
	return false
}

// WordsOfNames reports whether every word of phrase is a word of one of
// names, or a singular or plural spelling of one (util.NounNumberVariants),
// all compared in NameForm (a leading article dropped, case and apostrophes
// ignored, hyphen or space). A phrase with no words names nothing, and an
// article alone keeps its word ("the" is no word of "the market cross").
// It is NounNamedBy's word test over a noun's key and aliases, and the 3n
// label guard's over a hidden noun's key (Task 10c: a label is words of its
// noun's names, never a fragment look's lenient fallbacks reach).
func WordsOfNames(phrase string, names ...string) bool {
	words := map[string]bool{}
	for _, name := range names {
		for w := range strings.FieldsSeq(NameForm(name)) {
			words[w] = true
		}
	}
	typed := NameForm(phrase)
	if typed == "" {
		return false
	}
	for w := range strings.FieldsSeq(typed) {
		if words[w] {
			continue
		}
		named := false
		for _, v := range util.NounNumberVariants(w) {
			if words[v] {
				named = true
				break
			}
		}
		if !named {
			return false
		}
	}
	return true
}

func (r *Room) FindExitByName(exitNameSearch string) (exitName string, exitRoomId int) {
	return r.findExitByName(exitNameSearch, func(string, exit.RoomExit) bool { return true })
}

// FindKnownExitByName is FindExitByName limited to the exits char knows
// (ExitKnownTo): a secret exit char has not found matches no word, by name,
// alias or prefix, as if it were not there, so a guess at it answers exactly
// as no exit does (#781, owner ruling 1). Every player path that names an
// exit uses it (internal/guards/exit_lookup_guard_test.go). A nil char knows
// no secret exit.
func (r *Room) FindKnownExitByName(char *characters.Character, exitNameSearch string) (exitName string, exitRoomId int) {
	return r.findExitByName(exitNameSearch, func(name string, ex exit.RoomExit) bool {
		return r.exitKnown(char, name, ex)
	})
}

// findExitByName is FindExitByName over the room and mutator exits usable
// accepts. A name means the exit permanentExits settles on (an active
// mutator's takes the place of the room's, GetExitInfo's rule), and usable
// judges that exit. Temporary exits are never secret and are always searched.
func (r *Room) findExitByName(exitNameSearch string, usable func(name string, ex exit.RoomExit) bool) (exitName string, exitRoomId int) {

	permanent := r.permanentExits()

	// Check for direction aliases from keywords.yaml first
	fullDirection := keywords.TryDirectionAlias(exitNameSearch)
	if fullDirection != exitNameSearch {
		// A direction alias was found, check if this exact direction exists
		if exitInfo, ok := permanent[fullDirection]; ok && usable(fullDirection, exitInfo) {
			return fullDirection, exitInfo.RoomId
		}
		// Check temporary exits
		if tempExit, ok := r.ExitsTemp[fullDirection]; ok {
			return fullDirection, tempExit.RoomId
		}
		// Direction alias used but exit doesn't exist
		return ``, 0
	}

	// Build list of all exits for fuzzy matching
	exitNames := []string{}
	usableExits := map[string]exit.RoomExit{}
	for exitName, exitInfo := range permanent {
		if usable(exitName, exitInfo) {
			usableExits[exitName] = exitInfo
			exitNames = append(exitNames, exitName)
		}
	}

	for exitName := range r.ExitsTemp {
		exitNames = append(exitNames, exitName)
	}

	// Use fuzzy matching for all exits
	exactMatch, closeMatch := util.FindMatchIn(exitNameSearch, exitNames...)

	if len(exactMatch) == 0 {
		portalStr := `portal`
		if strings.HasPrefix(closeMatch, exitNameSearch) {
			exactMatch = closeMatch
		} else if strings.Contains(closeMatch, portalStr) { // If has portal in the word, lets consider a partial match on "portal"
			if exitNameSearch == portalStr {
				exactMatch = closeMatch
			} else { // partial starting match on "portal"?
				searchLen := len(exitNameSearch)
				if searchLen <= len(portalStr) {
					if portalStr[:searchLen] == exitNameSearch {
						exactMatch = closeMatch
					}
				}
			}
		}
	}
	if len(closeMatch) == 0 {
		return "", 0
	}

	if exitInfo, ok := usableExits[exactMatch]; ok {
		return exactMatch, exitInfo.RoomId
	}

	if exitInfo, ok := r.ExitsTemp[exactMatch]; ok {
		return exitInfo.Title, exitInfo.RoomId
	}

	return "", 0
}

func (r *Room) PruneTemporaryExits() []exit.TemporaryRoomExit {

	rNow := util.GetRoundCount()

	prunedExits := []exit.TemporaryRoomExit{}

	for k, v := range r.ExitsTemp {
		g := gametime.GetDate(v.SpawnedRound)
		if rNow >= g.AddPeriod(v.Expires) {
			delete(r.ExitsTemp, k)
			prunedExits = append(prunedExits, v)
		}
	}
	return prunedExits
}

func (r *Room) PruneSigns() []Sign {

	prunedSigned := []Sign{}

	signCt := len(r.Signs)
	if signCt == 0 {
		return prunedSigned
	}

	for i := signCt - 1; i >= 0; i-- {
		s := r.Signs[i]
		if s.Expires.Before(time.Now()) {
			r.Signs = append(r.Signs[:i], r.Signs[i+1:]...)
			prunedSigned = append(prunedSigned, s)
		}
	}

	return prunedSigned
}

func (r *Room) PruneVisitors() int {

	if len(r.visitors) == 0 {
		return 0
	}

	c := configs.GetTimingConfig()

	// Make sure whoever is here has the freshest mark.
	for _, userId := range r.players {
		if _, ok := r.visitors[VisitorUser]; ok {
			r.visitors[VisitorUser][userId] = util.GetTurnCount() + uint64(visitorTrackingTimeout*c.TurnsPerSecond())
		}
	}

	for _, mobId := range r.mobs {
		if _, ok := r.visitors[VisitorMob]; ok {
			r.visitors[VisitorMob][mobId] = util.GetTurnCount() + uint64(visitorTrackingTimeout*c.TurnsPerSecond())
		}
	}

	pruneCt := 0

	for vType := range r.visitors {

		for id, expires := range r.visitors[vType] {
			// Check whether expires is older than now
			if expires < util.GetTurnCount() {
				delete(r.visitors[vType], id)
				pruneCt++

				if len(r.visitors[vType]) < 1 {
					delete(r.visitors, vType)
				}
			}
		}

	}
	return pruneCt
}

func (r *Room) isInRoom(mobName string, userName string) bool {

	if mobName != `` {
		for _, mobInstId := range r.mobs {
			if mob := mobs.GetInstance(mobInstId); mob != nil {
				if strings.HasPrefix(mob.Character.Name, mobName) {
					return true
				}
			}
		}
	}

	if userName != `` {
		for _, userId := range r.players {
			if user := users.GetByUserId(userId); user != nil {
				if strings.HasPrefix(user.Character.Name, userName) {
					return true
				}
			}
		}
	}

	return false

}

// findMobExit is the exit of r a mob's trail leaves by, read for tracker:
// the freshest trail among the exits tracker knows (PermanentExitsKnownTo,
// #781 owner ruling 17). A secret exit tracker has found carries the trail;
// one it has not loses it, as every secret exit did before.
func (r *Room) findMobExit(tracker *characters.Character, mobId int, mobName string) string {

	freshestTime := float64(0)
	freshestExitName := ``

	for exitName, exitInfo := range r.PermanentExitsKnownTo(tracker) {

		exitRoom := LoadRoom(exitInfo.RoomId)
		if exitRoom == nil {
			continue
		}

		for mId, timeLeft := range exitRoom.Visitors(VisitorMob) {

			if mobId > 0 && mobId != mId {
				continue
			}

			if visitorMob := mobs.GetInstance(mId); visitorMob != nil {

				if len(mobName) > 0 && !strings.HasPrefix(visitorMob.Character.Name, mobName) {
					continue
				}

				if timeLeft > freshestTime {
					freshestTime = timeLeft
					freshestExitName = exitName
				}

			}

		}

	}

	return freshestExitName

}

// findUserExit is findMobExit for a player's trail, read for tracker.
func (r *Room) findUserExit(tracker *characters.Character, userId int, userName string) string {

	freshestTime := float64(0)
	freshestExitName := ``

	for exitName, exitInfo := range r.PermanentExitsKnownTo(tracker) {

		exitRoom := LoadRoom(exitInfo.RoomId)
		if exitRoom == nil {
			continue
		}

		// The player visitors: this read the mob visitors and looked their
		// instance ids up as user ids, so it tracked a player only when some
		// mob's instance id happened to match their user id.
		for uId, timeLeft := range exitRoom.Visitors(VisitorUser) {

			if userId > 0 && userId != uId {
				continue
			}

			if visitorUser := users.GetByUserId(uId); visitorUser != nil {

				if len(userName) > 0 && !strings.HasPrefix(visitorUser.Character.Name, userName) {
					continue
				}

				if timeLeft > freshestTime {
					freshestTime = timeLeft
					freshestExitName = exitName
				}

			}

		}

	}

	return freshestExitName

}

func (r *Room) RoundTick() {

	roundNow := util.GetRoundCount()

	//
	// Apply any mutators from the zone or room
	// This will only add mutators that the player
	// doesn't already have.
	//
	r.Mutators.Update(roundNow)

	for mut := range r.ActiveMutators {
		spec := mut.GetSpec()
		r.ApplyConditionIdToPlayers(spec.PlayerConditionIds, `area`)
		r.ApplyConditionIdToMobs(spec.MobConditionIds, `area`)
		r.ApplyConditionIdToNativeMobs(spec.NativeConditionIds, `area`)
	}
	//
	// Done adding mutator conditions
	//

	for idx, spawnInfo := range r.SpawnInfo {

		// Make sure to clean up any instances that may be dead
		if spawnInfo.InstanceId > 0 {
			if mob := mobs.GetInstance(spawnInfo.InstanceId); mob == nil {
				spawnInfo.InstanceId = 0
				spawnInfo.DespawnedRound = roundNow
				r.SpawnInfo[idx] = spawnInfo
			}
		}

	}

	// If any players are in the room, wake any Dormant mobs.
	// Chunk 5 (Presence): replaces the old BoredomCounter = 0 reset.
	if len(r.players) > 0 {
		for _, mobInstanceId := range r.mobs {
			if mob := mobs.GetInstance(mobInstanceId); mob != nil {
				if mob.Character.Presence != nil && mob.Character.Presence.State() == presence.Dormant {
					_ = mob.Character.Presence.TransitionTo(presence.Active,
						state.TransitionReason{Trigger: presence.TriggerPlayerEntry})
					mob.Character.LastDormantEntryRound = 0
				}
			}
		}
	}

	//
	// Decay any corpses
	//
	r.UpdateCorpses(roundNow)

	// Found baubles left untaken too long vanish (baubles_untaken.go).
	r.removeUntakenBaubles(time.Now())
}

func (r *Room) AddPlayer(userId int) int {

	if slices.Contains(r.players, userId) {
		return len(r.players)
	}

	r.players = append(r.players, userId)
	incrementZonePlayerCount(r.Zone)

	return len(r.players)
}

// true if found
func (r *Room) RemovePlayer(userId int) (int, bool) {

	for i, v := range r.players {
		if v == userId {
			r.players = append(r.players[:i], r.players[i+1:]...)
			decrementZonePlayerCount(r.Zone)
			return len(r.players), true
		}
	}
	return len(r.players), false
}

// Spawns an item in the room unless:
// 1. Item is already in the room
// 2. (optional) Item is currently held by someone in the room
// 3. item repeat-spawned too recently
// If containerName is provided, ony that container name will be considered
func (r *Room) RepeatSpawnItem(itemId int, roundFrequency int, containerName ...string) bool {

	roundNum := util.GetRoundCount()
	spawnKey := strconv.Itoa(itemId)

	cName := ``
	if len(containerName) > 0 {
		cName = containerName[0]
		spawnKey = cName + `-` + spawnKey
	}

	// Are we detailing with a container?
	if cName != `` {

		c, ok := r.Containers[cName]

		// Container doesn't exist? Abort.
		if !ok {

			return false
		}

		// Item in the container? Abort.
		for _, item := range c.Items {
			if item.ItemId == itemId {

				return false
			}
		}

	}

	// Check if item is already in the room
	for _, item := range r.Items {
		if item.ItemId == itemId {

			return false
		}
	}

	// Check hidden as well
	for _, item := range r.Stash {
		if item.ItemId == itemId {

			return false
		}
	}

	// unlock for further processing that will require locks

	// Check whether enough time has passed since last spawn
	if lastSpawn := r.GetTempData(spawnKey); lastSpawn != nil {
		if lastSpawn.(uint64)+uint64(roundFrequency) > roundNum {
			return false
		}
	}

	// If someone is carrying it, abort
	for _, userId := range r.GetPlayers() {

		if user := users.GetByUserId(userId); user != nil {

			for _, item := range user.Character.GetAllBackpackItems() {
				if item.ItemId == itemId {
					return false
				}
			}

			for _, item := range user.Character.GetAllWornItems() {
				if item.ItemId == itemId {
					return false
				}
			}
		}
	}

	r.SetTempData(spawnKey, roundNum)

	// Create item
	itm := items.New(itemId)

	// Add to container?
	if cName != `` {

		c := r.Containers[cName]
		c.AddItem(itm)
		r.Containers[cName] = c

	} else { // Add to room

		r.AddItem(itm, false)

	}

	return true

}

func (r *Room) Id() int {
	return r.RoomId
}

// checkExitNames refuses a named exit longer than exit.MaxNameLetters (owner
// ruling 18, 2026-11-26: every exit name fits a deck button). The room
// loader reads it through Validate, so a long name fails the boot, and
// SaveRoomTemplate reads it so no builder save writes one. Names are checked
// A to Z so the error is the same every run.
func checkExitNames(roomId int, exits map[string]exit.RoomExit) error {
	names := make([]string, 0, len(exits))
	for name := range exits {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		if err := exit.CheckName(name); err != nil {
			return fmt.Errorf("room %d: %w", roomId, err)
		}
	}
	return nil
}

func (r *Room) Validate() error {
	if r.Title == "" {
		return errors.New("title cannot be empty")
	}
	if r.GetDescription() == "" {
		return errors.New("description cannot be empty")
	}
	// The light overrides follow the biome's rules (BiomeInfo.Validate): a
	// sky fraction is 0 to 1, and a lamp is light, 0 to 100, because below 0
	// is magical darkness only (lighting plan 6, owner ruling O1) and a
	// negative light term would silently read as unlit.
	if r.SkyLight != nil && (*r.SkyLight < 0 || *r.SkyLight > 1) {
		return fmt.Errorf("room %d skylight %v is outside 0.0 to 1.0", r.RoomId, *r.SkyLight)
	}
	if r.Lamp != nil && (*r.Lamp < 0 || *r.Lamp > 100) {
		return fmt.Errorf("room %d lamp %d is outside 0 to 100 (a lamp is light; negative is magical darkness only)", r.RoomId, *r.Lamp)
	}
	if err := checkExitNames(r.RoomId, r.Exits); err != nil {
		return err
	}

	if len(r.SpawnInfo) > 0 {

		for idx, sInfo := range r.SpawnInfo {

			// Make sure that mob spawns remain separately defined from item/gold spawns.
			if sInfo.MobId > 0 {
				if sInfo.ItemId > 0 || sInfo.Gold > 0 {
					return errors.New(`a given spawn info cannot have a mobid if it has gold or an item as well. Theese must be separate spawn info entries.`)
				}
			}

			// Spawn periods if left empty default to 15 minutes
			if sInfo.RespawnRate == `` {
				sInfo.RespawnRate = `15 real minutes`
				r.SpawnInfo[idx] = sInfo
			}

		}
	}

	// Make sure all items are validated (and have uids)
	for i := range r.Items {
		r.Items[i].Validate()
	}

	for i := range r.Stash {
		r.Stash[i].Validate()
	}

	for cName, c := range r.Containers {
		for i := range c.Items {
			c.Items[i].Validate()
		}
		r.Containers[cName] = c
	}

	return nil
}

func (r *Room) GetMapSymbol() string {
	if newSymbol, ok := MapSymbolOverrides[r.MapSymbol]; ok {
		return newSymbol
	}
	return r.MapSymbol
}

// MapSymbolAndLegend resolves the room's map symbol and legend with the
// per-room mapsymbol/maplegend taking priority over the room's biome, falling
// back to the biome's glyph/name only when the room hasn't set its own. This
// is the single source of truth for room display (GetDetails) so it can't drift
// from the zone mapper's priority again (a city-biome room with mapsymbol:T was
// rendering as the city glyph because GetDetails overwrote it with the biome).
func (r *Room) MapSymbolAndLegend() (symbol string, legend string) {
	symbol = r.MapSymbol
	legend = r.MapLegend

	b := r.GetBiome()
	if b != nil {
		if symbol == `` && b.GetSymbol() != 0 {
			symbol = string(b.GetSymbol())
		}
		if legend == `` && b.Name != `` {
			legend = b.Name
		}
	}
	return symbol, legend
}

func (r *Room) Filename() string {
	return fmt.Sprintf("%d.yaml", GetOriginalRoom(r.RoomId))
}

func (r *Room) Filepath() string {
	zone := ZoneNameSanitize(r.Zone)
	return util.FilePath(zone, `/`, r.Filename())
}

func (r *Room) GetBiome() *BiomeInfo {

	if r.Biome == `` {
		if r.Zone != `` {
			r.Biome = GetZoneBiome(r.Zone)
		}
	}

	bInfo, ok := GetBiome(r.Biome)
	if !ok {
		// If biome not found, try to get the default biome
		bInfo, _ = GetBiome(``)
	}

	return bInfo
}

func (r *Room) ActiveMutators(yield func(mutators.Mutator) bool) {

	var activeMutators mutators.MutatorList
	if zoneConfig := GetZoneConfig(r.Zone); zoneConfig != nil {
		activeMutators = append(r.Mutators.GetActive(), zoneConfig.Mutators.GetActive()...)
	}

	indoor := false
	if len(activeMutators) > 0 {
		if b := r.GetBiome(); b != nil {
			indoor = b.Indoor
		}
	}

	for _, mut := range activeMutators {
		if indoor {
			if spec := mut.GetSpec(); spec != nil && spec.OutdoorOnly {
				continue
			}
		}
		if !yield(mut) {
			return
		}
	}
}

// Returns true if Pvp is allowed in this room
func (r *Room) IsPvp() bool {
	roomPvp := r.Pvp
	for mut := range r.ActiveMutators {
		spec := mut.GetSpec()
		if spec.Pvp.Enabled {
			roomPvp = true
		} else if spec.Pvp.Disabled {
			roomPvp = false
		}
	}
	return roomPvp
}

// Returns an error with a reason why they cannot PVP, or nil
func (r *Room) CanPvp(attUser *users.UserRecord, defUser *users.UserRecord) error {

	// The DeathRecoveryRoom clause that used to sit here was removed on
	// 2026-08-31 along with the rest of that retired mechanism. It read as
	// spawn-camp protection, but it only ever guarded the right room by
	// coincidence, and with DeathRecoveryRoom now 0 it would have made room 0
	// PvP-safe instead.
	//
	// Nothing replaces it because `GamePlay.PVP` ships `disabled`, so this whole
	// path is dormant. If PvP is ever enabled, make respawn destinations safe by
	// asking characters.HomeLocations rather than by reading a special-room
	// config value -- that is the question this check actually meant to ask.
	if attUser.Character.RoomId == -1 {
		return errors.New(`Fighting is not allowed here.`)
	}

	c := configs.GetGamePlayConfig()

	// Possible settings are `enabled`, `disabled`, `limited`
	pvpSetting := string(c.PVP)
	minRanks := int(c.PVPMinimumSkillRanks)

	if pvpSetting == configs.PVPDisabled {
		return errors.New(`PVP is disabled.`)
	}

	if attUser.Character.GetTotalSkillRanks() < minRanks || defUser.Character.GetTotalSkillRanks() < minRanks {
		return errors.New(`You need more experience before engaging in PVP.`)
	}

	if pvpSetting == configs.PVPLimited {
		if r.IsPvp() {
			return nil
		}
		return errors.New(`This is not a PVP area.`)
	}

	return nil
}

// AttachSealedCrate binds a sealed crate to this room. Used by the
// boot loader; subsequent reads come via Room.SealedCrate.
func (r *Room) AttachSealedCrate(c *sealedcrate.Crate) {
	r.SealedCrate = c
}

// MatchesSealedCrate returns true if the given user-typed noun
// matches the room's sealed crate (if any). Used by player command
// shims to short-circuit interaction.
func (r *Room) MatchesSealedCrate(noun string) bool {
	if r.SealedCrate == nil {
		return false
	}
	n := strings.ToLower(noun)
	return n == "crate" || n == "shipping crate" || n == "sealed crate"
}
