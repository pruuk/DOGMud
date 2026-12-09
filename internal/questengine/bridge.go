package questengine

import (
	"fmt"
	"github.com/GoMudEngine/GoMud/internal/util"
	"runtime/debug"
	"time"

	"github.com/GoMudEngine/GoMud/internal/acquire"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/crafting"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/factions"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/mutations"
	"github.com/GoMudEngine/GoMud/internal/narration"
	"github.com/GoMudEngine/GoMud/internal/quests"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/species"
	"github.com/GoMudEngine/GoMud/internal/spells"
	"github.com/GoMudEngine/GoMud/internal/templates"
	"github.com/GoMudEngine/GoMud/internal/textutil"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// GameBridge wraps a UserRecord and a room ID to satisfy both PlayerState
// and ActionContext. The roomId is passed explicitly because some events
// fire after room changes.
type GameBridge struct {
	user   *users.UserRecord
	roomId int
	// resumed marks a chain that takes a shelved quest back up (#375 phase
	// 5). A bridge lives for one event's Notify, so the mark covers the
	// rest of that event: the resuming trigger's own later actions and its
	// quest_granted chain.
	resumed bool
}

// NewGameBridge creates a GameBridge for the given user positioned in roomId.
func NewGameBridge(user *users.UserRecord, roomId int) *GameBridge {
	return &GameBridge{user: user, roomId: roomId}
}

// SetResumed marks the bridge's chain as a resume: GiveItem and GiveGold then
// follow owner ruling 2 (nothing of value is handed over). The hook sets it
// for a dialogue grant; GrantQuest sets it for an engine grant.
func (b *GameBridge) SetResumed(v bool) { b.resumed = v }

// Resumed reports whether the bridge's chain is a resume.
func (b *GameBridge) Resumed() bool { return b.resumed }

// resumeMayGive is owner ruling 2 for trigger handouts: only an item worth
// nothing that the player does not carry or wear (the same "anywhere on the
// player" the dialogue CarriesItem callback checks, conversation/playerstate.go).
func resumeMayGive(user *users.UserRecord, itemId int) bool {
	spec := items.GetItemSpec(itemId)
	if spec == nil || spec.Value > 0 {
		return false
	}
	for _, itm := range user.Character.GetAllCarriedItems() {
		if itm.ItemId == itemId {
			return false
		}
	}
	for _, itm := range user.Character.GetAllWornItems() {
		if itm.ItemId == itemId {
			return false
		}
	}
	return true
}

// --- PlayerState ---

// HasQuest delegates to the character's quest progress.
func (b *GameBridge) HasQuest(token string) bool {
	return b.user.Character.HasQuest(token)
}

// HasItem returns true if the player has at least one item with the given ID.
func (b *GameBridge) HasItem(itemId int) bool {
	for _, itm := range b.user.Character.Items {
		if itm.ItemId == itemId {
			return true
		}
	}
	return false
}

// CarriesItem returns true if the player has the item anywhere on them
// (ItemCarrier): backpack, component bag, bandolier or worn. HasItem stays
// backpack only, which has_item and consume_item rely on.
func (b *GameBridge) CarriesItem(itemId int) bool {
	return b.user.Character.CarriesItem(itemId)
}

// WearsItem returns true if the player has the item on the body, in hand or
// in a worn slot (ItemWearer).
func (b *GameBridge) WearsItem(itemId int) bool {
	return b.user.Character.WearsItem(itemId)
}

// RememberEarly keeps the step of an action done early on the character, so
// it survives logout (early.go).
func (b *GameBridge) RememberEarly(token string) { b.user.Character.RememberEarly(token) }

// RemembersEarly reports whether the character remembers that step.
func (b *GameBridge) RemembersEarly(token string) bool {
	return b.user.Character.RemembersEarly(token)
}

// ForgetEarly drops a remembered step from the character.
func (b *GameBridge) ForgetEarly(token string) { b.user.Character.ForgetEarly(token) }

// RememberedEarlyAt is the game turn the character remembered that step in,
// 0 when unknown (the turn is not saved, so a step remembered before a
// login reads 0).
func (b *GameBridge) RememberedEarlyAt(token string) uint64 {
	return b.user.Character.RememberedEarlyAt(token)
}

var _ EarlyRecorder = (*GameBridge)(nil)

// GetRoomId returns the room ID this bridge was constructed with.
func (b *GameBridge) GetRoomId() int {
	return b.roomId
}

// GetQuestFlag returns the value of a quest flag from the player's character.
func (b *GameBridge) GetQuestFlag(key string) string {
	return b.user.Character.GetQuestFlag(key)
}

// GetGold returns the player's current gold total.
func (b *GameBridge) GetGold() int {
	return b.user.Character.Gold
}

// HasOwnMasterwork delegates to the character's own-crafted-item check.
func (b *GameBridge) HasOwnMasterwork(skillMin int) bool {
	return b.user.Character.HasOwnMasterwork(skillMin)
}

// MappedCount counts how many of these template rooms are on the player's
// map (MapReader). The map is kept per zone, so one set is built from the
// zones the rooms lie in, once per call.
func (b *GameBridge) MappedCount(roomIds []int) int {
	seen := map[int]bool{}
	zones := map[string]bool{}
	for _, id := range roomIds {
		z := roomZoneOf(id)
		if zones[z] {
			continue
		}
		zones[z] = true
		for _, v := range b.user.Character.GetVisitedRooms(z) {
			seen[v] = true
		}
	}
	n := 0
	for _, id := range roomIds {
		if seen[id] {
			n++
		}
	}
	return n
}

// --- ActionContext ---

// BumpStepCount bumps the count: N progress saved under key (StepCounter)
// and returns the new count, but only while the player's current step of
// questId is step: a count trigger counts on its own step alone. The count
// is saved on the character and cleared when the quest's progress moves.
func (b *GameBridge) BumpStepCount(questId int, step, key string) (int, bool) {
	cur, held := b.user.Character.QuestProgress[questId]
	if !held || cur != step {
		return 0, false
	}
	n := b.user.Character.BumpQuestStepCount(key)
	b.QuestProgressChanged(questId)
	return n, true
}

// QuestProgressChanged refreshes the web tracker (Char.Quests) after a
// step's progress line moved without the step changing: a count bump or a
// newly mapped room of an explore step (ProgressWatcher). It queues the same
// marker-only Quest event a mid-quest step advance does (GrantQuest), which
// the GMCP quest handler turns into a Char.Quests push and HandleQuestUpdate
// skips, so no banner repeats.
func (b *GameBridge) QuestProgressChanged(questId int) {
	step, held := b.user.Character.QuestProgress[questId]
	if !held {
		return
	}
	events.AddToQueue(events.Quest{
		UserId:     b.user.UserId,
		QuestToken: quests.PartsToToken(questId, step),
		MarkerOnly: true,
	})
}

// GetUserId returns the user's ID.
func (b *GameBridge) GetUserId() int {
	return b.user.UserId
}

// GrantQuest advances the player's quest progress to the given token.
// Sets the token immediately (for synchronous chain evaluation) and
// sends a quest progress banner to the player.
func (b *GameBridge) GrantQuest(token string) {
	if !b.user.Character.GiveQuestToken(token) {
		return
	}

	// Look up quest name for the banner
	questId, stepName := quests.TokenToParts(token)

	// A start grant may have taken a shelved quest back up (GiveQuestToken
	// resumes it). This grant queues only a MarkerOnly event for a start
	// step, which HandleQuestUpdate skips, so the mark is read here, once,
	// and this banner is the only one. The whole chain on this bridge is
	// then a resume (owner ruling 2).
	resumed := stepName == "start" && b.user.Character.TakeResumed(questId)
	if resumed {
		b.resumed = true
	}
	questInfo := quests.GetQuest(token)
	questName := ""
	if questInfo != nil {
		questName = questInfo.Name
	}

	// Completion is handled entirely by HandleQuestUpdate via the events.Quest
	// event below: it sends the completion banner, writes the event log, and
	// applies all rewards. Emitting a banner here too would double it (the
	// "First Heat completed" duplicate seen in the 2026-06-29 newbie smoke and
	// the prior quest-60 report). So for "end" we ONLY queue the event and
	// return — do not also send a banner. "start"/"progress" do not queue an
	// event, so they emit their banner directly here (single, no duplicate).
	if stepName == "end" {
		events.AddToQueue(events.Quest{
			UserId:     b.user.UserId,
			QuestToken: token,
			PreGranted: true, // set above; HandleQuestUpdate pays the rewards
		})
		return
	}

	var bannerMsg string
	if resumed {
		bannerMsg = fmt.Sprintf("You take up <ansi fg=\"questname\">%s</ansi> again.", questName)
	} else if stepName == "start" {
		bannerMsg = fmt.Sprintf("You have been given a new quest: <ansi fg=\"questname\">%s</ansi>!", questName)
	} else {
		bannerMsg = fmt.Sprintf("You've made progress on the quest: <ansi fg=\"questname\">%s</ansi>!", questName)
	}

	if questInfo != nil && !questInfo.Secret {
		questUpTxt, _ := templates.Process("character/questup", bannerMsg, b.user.UserId)
		b.user.SendText(messaging.CategorySystem, questUpTxt)
		b.user.EventLog.Add("quest", bannerMsg)
	}

	// Refresh the Char.Quests minimap marker on start/progress steps too. The
	// marker is driven by the GMCP quest-progress handler listening on
	// events.Quest; the "end" path above already queues one, but without this a
	// mid-quest step advance leaves the marker frozen on whatever step the
	// player loaded on. MarkerOnly so HandleQuestUpdate skips it — the banner
	// above is the single authoritative one (a plain events.Quest would double it).
	events.AddToQueue(events.Quest{
		UserId:     b.user.UserId,
		QuestToken: token,
		MarkerOnly: true,
	})
}

// ConsumeItem removes the first matching item from the player's inventory:
// the backpack first, then the bandolier, where StoreItem routes a potion by
// itself. A potion the Vitalis Bandolier holds sours as it leaves, and the
// player is told (#794).
func (b *GameBridge) ConsumeItem(itemId int) {
	c := b.user.Character
	for _, itm := range c.Items {
		if itm.ItemId == itemId {
			c.RemoveItem(itm)
			return
		}
	}
	for _, itm := range c.PotionItems {
		if itm.ItemId == itemId {
			if c.RotsOnRemoval(itm) {
				b.user.SendText(messaging.CategoryWarning, characters.BandolierRotLine(c.Equipment.Belt.DisplayName(), itm.DisplayName()))
			}
			c.RemoveItem(itm)
			return
		}
	}
	mudlog.Error("GameBridge.ConsumeItem", "error", fmt.Sprintf("item %d not in inventory", itemId))
}

// GiveItem creates a new item and places it in the player's inventory.
//
// It acquires through the seam (internal/acquire), which raises
// ItemOwnership{Gained} only when the item lands. StoreItem underneath
// refuses when carried weight would exceed twice carry capacity —
// the game's own "crushed" encumbrance tier, which players do reach. Ignoring
// that boolean told the player they had received a quest item that does not
// exist, and let the rest of the trigger (typically the quest-advance grant)
// run anyway. Returning an error makes ExecuteAction abandon the remaining
// actions of this trigger, so the quest does not tick forward on an
// undelivered item and the player can retry after making room.
func (b *GameBridge) GiveItem(itemId int) error {
	if b.resumed && !resumeMayGive(b.user, itemId) {
		return nil // a resume hands over nothing of value; the first accept did
	}
	newItem := items.New(itemId)
	if newItem.ItemId < 1 {
		mudlog.Error("GameBridge.GiveItem", "error", fmt.Sprintf("item %d not found", itemId))
		return fmt.Errorf("give_item: item %d not found", itemId)
	}
	if !acquire.AcquireItem(b.user, newItem, acquire.AcquireQuestGive) {
		b.user.SendText(messaging.CategoryRefusal, fmt.Sprintf(
			"You are carrying too much to take the <ansi fg=\"item\">%s</ansi>. "+
				"Put something down, then try again.", newItem.DisplayName()))
		mudlog.Warn("GameBridge.GiveItem", "msg", "player could not carry quest item",
			"userId", b.user.UserId, "itemId", itemId)
		return fmt.Errorf("give_item: player %d cannot carry item %d", b.user.UserId, itemId)
	}
	b.user.SendText(messaging.CategoryLoot, fmt.Sprintf("You receive %s<ansi fg=\"item\">%s</ansi>.", items.ArticleFor(newItem.ItemId, newItem.DisplayName()), newItem.DisplayName()))
	return nil
}

// GiveGold adds gold to the player's character and notifies the client. A
// resumed chain gives none (owner ruling 2).
func (b *GameBridge) GiveGold(amount int) {
	if b.resumed {
		return
	}
	b.user.Character.Gold += amount
	b.user.SendText(messaging.CategoryLoot, fmt.Sprintf("You receive <ansi fg=\"gold\">%s gold</ansi>.", util.FormatNumber(amount)))
	events.AddToQueue(events.EquipmentChange{
		UserId:     b.user.UserId,
		GoldChange: amount,
	})
}

// ChargeGold deducts gold from the player's character and notifies the
// client. A charge larger than the player's gold takes nothing and fails the
// action: nothing is said to the player, a warning is logged, and the
// returned error makes the engine abandon the trigger's remaining actions.
// Content that charges gold must gate the grant on the price first (a
// has_gold condition); a dialogue purchase charges in the dialogue itself
// with chargesGold.
func (b *GameBridge) ChargeGold(amount int) error {
	if amount > b.user.Character.Gold {
		mudlog.Warn("GameBridge.ChargeGold", "msg", "charge_gold refused: player cannot cover the charge (content should gate on the price first)",
			"userId", b.user.UserId, "amount", amount, "gold", b.user.Character.Gold)
		return fmt.Errorf("charge_gold: player %d holds %d gold, cannot cover %d", b.user.UserId, b.user.Character.Gold, amount)
	}
	b.user.Character.Gold -= amount
	b.user.SendText(messaging.CategoryLoot, fmt.Sprintf("You pay <ansi fg=\"gold\">%s gold</ansi>.", util.FormatNumber(amount)))
	events.AddToQueue(events.EquipmentChange{
		UserId:     b.user.UserId,
		GoldChange: -amount,
	})
	return nil
}

// Narrate delivers a text action to its audiences.
//
// Both lines are rendered with the triggering player's TAGGED name as
// {actor}; the room line goes out through messaging.SendTrio, which
// sight-gates AND hides names for a shapes-only reader (messaging.HideNames),
// unlike the raw Room.SendTextVisual this used to call, which only ever
// applies tag-based messaging.Anonymize and never touches a bare (untagged)
// name. quests.Quest.Validate keeps every `observer` line naming {actor}, but
// nothing enforces that convention -- or its tag-wrapping -- on this Go API
// itself, so the seam carries the plain ActorName through to SendTrio rather
// than relying on the authored text happening to be tagged.
//
// There is no actee: a quest trigger has one party, the triggering player.
// ActeeName is messaging.NoName so SendTrio hides nothing spurious.
//
// The `actor` line is substituted too since M3 item 5b. No shipped one carries
// a token, so nothing changed on the day; a future line naming {actor} now
// renders the name instead of the literal, the defect quest 77 showed.
func (b *GameBridge) Narrate(v narration.Variants) {
	roles := textutil.Narrate(v, textutil.TokenContext{
		ActorName:      b.user.Character.GetCharacterName(true),
		ActorPlainName: b.user.Character.GetCharacterName(false),
	})

	var room messaging.Broadcaster
	if roles.Observer != "" {
		if r := rooms.LoadRoom(b.roomId); r != nil {
			room = r
		} else {
			mudlog.Error("GameBridge.Narrate", "error", fmt.Sprintf("room %d not found", b.roomId))
		}
	}

	messaging.SendTrio(messaging.Trio{
		Actor:    messaging.Say(messaging.CategoryNPCDialogue, roles.Actor),
		Actee:    messaging.NoLine,
		Observer: messaging.Say(messaging.CategoryNPCDialogue, roles.Observer),
	}, messaging.Audience{
		Actor:     b.user,
		ActorId:   b.user.UserId,
		ActorName: b.user.Character.GetCharacterName(false),
		ActeeName: messaging.NoName,
		Room:      room,
	})
}

// SpawnMob creates a new mob instance and places it in the target room.
func (b *GameBridge) SpawnMob(s SpawnDef) {
	mob := mobs.NewMobById(mobs.MobId(s.Id), s.Room)
	if mob == nil {
		mudlog.Error("GameBridge.SpawnMob", "error", fmt.Sprintf("mob %d not found", s.Id))
		return
	}
	room := rooms.LoadRoom(s.Room)
	if room == nil {
		mudlog.Error("GameBridge.SpawnMob", "error", fmt.Sprintf("room %d not found", s.Room))
		return
	}
	room.AddMob(mob.InstanceId)
}

// SpawnItem creates a new item and places it on the floor of the target room.
func (b *GameBridge) SpawnItem(s SpawnDef) {
	newItem := items.New(s.Id)
	if newItem.ItemId < 1 {
		mudlog.Error("GameBridge.SpawnItem", "error", fmt.Sprintf("item %d not found", s.Id))
		return
	}
	room := rooms.LoadRoom(s.Room)
	if room == nil {
		mudlog.Error("GameBridge.SpawnItem", "error", fmt.Sprintf("room %d not found", s.Room))
		return
	}
	room.AddItem(newItem, false)
}

// TeachSpell grants the player a new spell, notifying them if it was learned.
func (b *GameBridge) TeachSpell(spellId string) {
	if b.user.Character.LearnSpell(spellId) {
		name := spellId
		if sp := spells.GetSpell(spellId); sp != nil {
			name = sp.Name
		}
		b.user.SendText(messaging.CategorySystem, fmt.Sprintf("You have learned the <ansi fg=\"spellname\">%s</ansi> spell.", name))
	}
}

// TrainSkill sets the player's skill to the specified level.
func (b *GameBridge) TrainSkill(skill string, level int) {
	b.user.Character.SetSkill(skill, level)
}

// statGainMessages maps lowercase stat names to a flavourful gain phrase
// shown when a quest permanently increases that stat. No hard numbers.
var statGainMessages = map[string]string{
	"strength":   "You feel notably stronger — your muscles carry a new permanence.",
	"dexterity":  "Your movements sharpen; a new quickness settles into your limbs.",
	"perception": "The world comes into slightly sharper focus, details you once missed now clear.",
	"vitality":   "A deep resilience takes root — your body feels more enduring than before.",
	"willpower":  "Your mind firms, a quiet resolve that wasn't there before now anchoring you.",
	"charisma":   "Something in your bearing shifts; others may find you more compelling.",
}

// IncreaseStat permanently adds the given amount to the named stat's Training
// and notifies the player with a descriptive message.
func (b *GameBridge) IncreaseStat(stat string, amount int) {
	if amount <= 0 {
		return
	}
	if !b.user.Character.IncreaseStat(stat, amount) {
		mudlog.Error("GameBridge.IncreaseStat",
			"stat", stat, "amount", amount,
			"error", "unknown stat name — no change applied")
		return
	}
	msg, ok := statGainMessages[stat]
	if !ok {
		msg = "You feel a subtle but permanent improvement wash over you."
	}
	b.user.SendText(messaging.CategorySkillProgress,
		fmt.Sprintf("<ansi fg=\"yellow-bold\">%s</ansi>", msg))
}

// LearnRecipe grants the player a new crafting recipe, notifying them if it
// was newly learned. Silently skips recipes already in KnownRecipes, and must
// stay that way: a player buying one of Veyra's secrets may have discovered
// some of its sub-recipes already, and a failure here would abandon the rest
// of the trigger after they paid (TestSecretPurchase_WithAKnownSubRecipe).
// The line names the recipe by its display name, as `craft list` does,
// falling back to the slug for a recipe the registry does not know.
func (b *GameBridge) LearnRecipe(recipe string) {
	LearnRecipeWithNotice(b.user.Character, recipe, b.user.SendText)
}

// LearnRecipeWithNotice teaches c a recipe and, when it was new, tells the
// player through send. A quest's learn_recipe and a talk sale's teachesRecipes
// both come through here, so both print the same line.
func LearnRecipeWithNotice(c *characters.Character, recipe string, send func(messaging.Category, string)) {
	if !c.LearnRecipe(recipe) {
		return
	}
	name := recipe
	if spec := crafting.GetRecipe(recipe); spec != nil && spec.Name != "" {
		name = spec.Name
	}
	send(messaging.CategorySkillProgress, fmt.Sprintf(
		"<ansi fg=\"cyan\">You have learned the recipe for </ansi><ansi fg=\"itemname\">%s</ansi><ansi fg=\"cyan\">.</ansi>",
		name))
}

// ApplyStatusCondition adds the given condition to the player.
//
// Through the user record, not the character: a quest reward condition applied with
// Character.AddCondition queues nothing, so Condition_ApplyConditions never runs and the
// player reads no line for the condition their quest just earned them.
func (b *GameBridge) ApplyStatusCondition(bf StatusConditionDef) {
	// The hook drops an unknown spec without a word, so an authoring typo in a
	// quest reward would otherwise vanish. The old direct add surfaced it
	// through the error it returned; this keeps that signal.
	if conditions.GetConditionSpec(bf.Condition) == nil {
		mudlog.Error("GameBridge.ApplyStatusCondition", "condition", bf.Condition, "error", "no such condition spec")
		return
	}
	b.user.AddCondition(bf.Condition, "quest")
}

// Teleport moves the player to the specified room.
func (b *GameBridge) Teleport(roomId int) {
	if err := rooms.MoveToRoom(b.user.UserId, roomId); err != nil {
		mudlog.Error("GameBridge.Teleport", "room", roomId, "error", err)
	}
}

// DiscoverHiddenNoun records key as discovered in the bridge's room, the
// real room the player stands in (room.RoomId), which is the id look and
// search check and record with.
func (b *GameBridge) DiscoverHiddenNoun(key string) {
	b.user.Character.AddDiscovery(b.roomId, key)
}

// SetQuestFlag sets a quest flag on the player's character.
func (b *GameBridge) SetQuestFlag(key, value string) {
	b.user.Character.SetQuestFlag(key, value)
}

// BumpRep delegates to the factions package using this bridge's
// user as the rep target. No-op if the faction is unknown
// (factions.BumpRep handles that internally with a Warn log).
func (b *GameBridge) BumpRep(factionId string, delta int) {
	factions.BumpRep(factionId, b.user.UserId, delta)
}

// QueueNpcSay finds the mob in the room and makes it say each line.
func (b *GameBridge) GiveMutation() {
	if b.user.Character.Mutations == nil {
		b.user.Character.Mutations = make(map[string]int)
	}
	sp := species.GetSpecies(b.user.Character.SpeciesId)
	pool := mutations.GetWeightedPool(b.user.Character.Mutations, sp)
	if len(pool) == 0 {
		return
	}
	mutId := mutations.RollAcquisition(pool)
	if mutId == "" {
		return
	}
	if _, exists := b.user.Character.Mutations[mutId]; !exists {
		b.user.Character.Mutations[mutId] = 1
		events.AddToQueue(mutations.Gained{
			UserId:     b.user.UserId,
			MutationId: mutId,
			Rank:       1,
			IsNew:      true,
		})
	}
}

// npcCommand builds a "say", "emote" or "whisper" command string from a
// SayLineDef. A whispered line is aimed at toUserId, the triggering player,
// by id ("@<userId>"), so it reaches that player alone and no name lookup
// can miss.
func npcCommand(line SayLineDef, toUserId int) string {
	if line.Emote {
		return fmt.Sprintf("emote %s", line.Text)
	}
	if line.Whisper && toUserId > 0 {
		return fmt.Sprintf("whisper @%d %s", toUserId, line.Text)
	}
	return fmt.Sprintf("say %s", line.Text)
}

// QueueNpcSay finds the mob in the room and schedules each line with delays.
func (b *GameBridge) QueueNpcSay(n NpcSayDef) {
	for _, line := range n.Lines {
		speakerMobId := n.Mob
		if line.Speaker != 0 {
			speakerMobId = line.Speaker
		}
		mob := findMobInRoom(speakerMobId, b.roomId)
		if mob == nil {
			mudlog.Error("GameBridge.QueueNpcSay", "error",
				fmt.Sprintf("mob spec %d not found in room %d", speakerMobId, b.roomId))
			continue
		}
		if line.Delay > 0 {
			mob.Command(npcCommand(line, b.user.UserId), float64(line.Delay))
		} else {
			mob.Command(npcCommand(line, b.user.UserId))
		}
	}
}

// QueueSequence schedules lines with per-line delays or a default
// delay_between interval. Speaker lines become mob commands; non-speaker
// lines are sent as delayed user messages. On-complete actions fire
// after the longest delay plus a buffer.
// recoverQuestSequence contains a panic in one of QueueSequence's timer
// goroutines.
//
// These fire on bare timers rather than the tick loop, and their work is driven
// by content — quest YAML — not code, so a malformed sequence is a far more
// likely trigger than a code bug. Go cannot recover a child goroutine's panic
// from its parent, so without this a bad quest definition killed the server.
//
// Known residual gap: neither goroutine checks for server shutdown, so a
// sequence queued shortly before shutdown can still fire after users have been
// saved, silently losing the mutation. Closing that needs a shutdown signal
// reachable from this package (serverAlive lives in package main), or moving
// sequence delivery onto the event queue with a ReadyTurn so it participates in
// the tick loop.
func recoverQuestSequence(what string) {
	if r := recover(); r != nil {
		mudlog.Error("GameBridge.QueueSequence",
			"error", "panic in quest sequence goroutine",
			"stage", what,
			"panic", r,
			"stack", string(debug.Stack()))
	}
}

func (b *GameBridge) QueueSequence(s SequenceDef) {
	// Lock player movement during the sequence if configured
	if s.LockMessage != "" {
		b.user.SetTempData(`questSequenceLock`, s.LockMessage)
	}

	maxDelay := 0
	for _, line := range s.Lines {
		delay := line.Delay
		if delay == 0 {
			delay = s.DelayBetween
		}
		if delay > maxDelay {
			maxDelay = delay
		}

		if line.Speaker != 0 {
			mob := findMobInRoom(line.Speaker, b.roomId)
			if mob == nil {
				mudlog.Error("GameBridge.QueueSequence", "error",
					fmt.Sprintf("mob spec %d not found in room %d", line.Speaker, b.roomId))
				continue
			}
			if delay > 0 {
				mob.Command(npcCommand(line, b.user.UserId), float64(delay))
			} else {
				mob.Command(npcCommand(line, b.user.UserId))
			}
		} else {
			if delay > 0 {
				text := line.Text
				userId := b.user.UserId
				go func() {
					defer recoverQuestSequence("delayed dialogue line")

					<-time.After(time.Duration(delay) * time.Second)

					// Touching live user state from a timer goroutine, which
					// never holds the world lock otherwise.
					util.LockMud()
					defer util.UnlockMud()

					if u := users.GetByUserId(userId); u != nil {
						u.SendText(messaging.CategoryNPCDialogue, text)
					}
				}()
			} else {
				b.user.SendText(messaging.CategoryNPCDialogue, line.Text)
			}
		}
	}

	// Schedule on_complete after the longest delay + buffer.
	if len(s.OnComplete) > 0 || s.LockMessage != "" {
		waitSeconds := maxDelay + 3
		userId := b.user.UserId
		roomId := b.roomId
		onComplete := s.OnComplete
		lockMsg := s.LockMessage
		go func() {
			defer recoverQuestSequence("on_complete actions")

			time.Sleep(time.Duration(waitSeconds) * time.Second)

			// ExecuteAction runs arbitrary content-authored quest actions —
			// granting items, mutating the character, moving the player. Doing
			// that from an unlocked timer goroutine raced the tick loop over
			// the same objects.
			util.LockMud()
			defer util.UnlockMud()

			u := users.GetByUserId(userId)
			if u == nil {
				return
			}
			// Clear movement lock
			if lockMsg != "" {
				u.SetTempData(`questSequenceLock`, "")
			}
			bridge := NewGameBridge(u, roomId)
			for _, action := range onComplete {
				if err := ExecuteAction(action, bridge); err != nil {
					mudlog.Error("GameBridge.QueueSequence.OnComplete", "error", err)
				}
			}
		}()
	}
}

// findMobInRoom searches the room's mob instances for one whose spec ID matches.
func findMobInRoom(mobSpecId int, roomId int) *mobs.Mob {
	room := rooms.LoadRoom(roomId)
	if room == nil {
		return nil
	}
	for _, instanceId := range room.GetMobs() {
		mob := mobs.GetInstance(instanceId)
		if mob == nil {
			continue
		}
		if int(mob.MobId) == mobSpecId {
			return mob
		}
	}
	return nil
}
