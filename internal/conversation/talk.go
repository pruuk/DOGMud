package conversation

import (
	"fmt"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/behaviortree"
	"github.com/GoMudEngine/GoMud/internal/dialogue"
	"github.com/GoMudEngine/GoMud/internal/menu"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/questengine"
	"github.com/GoMudEngine/GoMud/internal/quests"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/GoMudEngine/GoMud/internal/uuid"
)

// Talk opens a conversation with mob: the approach line and the NPC's
// opener and breadcrumbs as speech the room hears, then the private menu.
// The caller has already resolved mob by sight and refused a sleeping one.
// When the menu could not open, or the player cannot see the NPC by name (a
// figure at shapes sight; spec 4 item 1), the player gets one private line
// and nobody speaks.
func Talk(user *users.UserRecord, room *rooms.Room, mob *mobs.Mob) {
	if line := blockedLine(user); line != "" {
		user.SendText(messaging.CategoryRefusal, line)
		return
	}
	if !seesByName(user, room, mob) {
		user.SendText(messaging.CategoryRefusal, SightRefusal(user, room))
		return
	}
	room.SendTextVisual(messaging.CategoryMobEmote, fmt.Sprintf(
		`<ansi fg="username">%s</ansi> approaches <ansi fg="mobname">%s</ansi> for a conversation.`,
		user.Character.Name, mob.Character.Name), user.UserId)

	df := TopicsFor(mob)
	// No file, or charmed: no topics (the marker and the deck agree).
	if df == nil {
		mob.Command(`emote nods.`)
		return
	}
	ps := PlayerState(user)
	text, hints := df.OpenerFor(ps)
	if text != "" {
		npcSay(mob, room, text)
	}
	for _, b := range df.Breadcrumbs(ps) {
		npcSay(mob, room, b)
	}
	sendHints(user, hints)
	openMenu(user, mob.InstanceId)
}

// blockedLines name why a conversation cannot start, one per menu gate rule.
var blockedLines = map[menu.CloseReason]string{
	menu.CloseCombat:     "You can't start a conversation in the middle of a fight.",
	menu.CloseBusy:       "You are too busy to start a conversation.",
	menu.CloseAsleep:     "You can't start a conversation while you are asleep.",
	menu.CloseControlled: "You can't start a conversation while you are held.",
	menu.CloseQuitting:   "You can't start a conversation while you meditate.",
	menu.CloseDead:       "You can't start a conversation while you are dead.",
}

const promptOpenLine = "Finish what you have open before you start a conversation."

// TalkSightLine refuses a conversation with an NPC the player cannot see by
// name (spec 4 item 1): one aimed at as a figure, or one the light no longer
// shows. It names no one, so a figure's name never leaks, and follows the
// shop verbs' "You can't make out ... well enough to ..." wording.
const TalkSightLine = "You can't make out who that is well enough to start a conversation."

// TalkShapesLine refuses every talk aim from a player who makes out shapes
// only. It says what the player needs, more light, rather than the shared aim
// hint's "Try talk figure", which only reaches TalkSightLine (playtest seat
// C, #375). Two lines: what the player sees, then what they need.
const TalkShapesLine = "You can only make out shapes here.\n" +
	"You need more light to see who someone is before you can talk to them."

// SightRefusal is the line for a talk the player's sight refuses:
// TalkShapesLine at shapes, TalkSightLine otherwise.
func SightRefusal(user *users.UserRecord, room *rooms.Room) string {
	if room != nil && messaging.ParticipantSight(user.Character, room) == messaging.SightShapes {
		return TalkShapesLine
	}
	return TalkSightLine
}

// RefusedAtShapes sends TalkShapesLine and reports true when the player
// makes out shapes only, so no talk aim there is resolved or hinted at.
func RefusedAtShapes(user *users.UserRecord, room *rooms.Room) bool {
	if room == nil || messaging.ParticipantSight(user.Character, room) != messaging.SightShapes {
		return false
	}
	user.SendText(messaging.CategoryRefusal, TalkShapesLine)
	return true
}

// blockedLine is the refusal when the talk menu could not open now, or "".
func blockedLine(user *users.UserRecord) string {
	reason, promptOpen := user.MenuBlockedReason()
	if reason != menu.CloseNone {
		if line, ok := blockedLines[reason]; ok {
			return line
		}
		return "You can't start a conversation right now."
	}
	if promptOpen {
		return promptOpenLine
	}
	return ""
}

// lineBuffer holds the private lines the PlayerState callbacks send during a
// choice (a delivery, gold received or paid, a refusal), so they land after
// the handover line and before the NPC's reply. It also carries the choice's
// item: prefer is the instance a give named (zero from the menu), and taken
// is the display name of the item the choice's effects took, for the
// handover line.
type lineBuffer struct {
	user   *users.UserRecord
	lines  []bufferedLine
	prefer uuid.UUID
	taken  string
}

type bufferedLine struct {
	cat  messaging.Category
	text string
}

func (b *lineBuffer) add(cat messaging.Category, text string) {
	b.lines = append(b.lines, bufferedLine{cat, text})
}

func (b *lineBuffer) flush() {
	for _, l := range b.lines {
		b.user.SendText(l.cat, l.text)
	}
	b.lines = nil
}

// talkState is PlayerState for a choice: its private lines go to buf, a
// price the player cannot pay says so (the shared callback is silent), and
// a taken item is buf.prefer's instance when it names one, recorded in
// buf.taken.
func talkState(user *users.UserRecord, buf *lineBuffer) *dialogue.PlayerState {
	ps := playerState(user, buf.add)
	ps.RemoveItem = func(itemId int) bool {
		itm, ok := removeBackpackItem(user, itemId, buf.prefer)
		if ok {
			buf.taken = itm.DisplayName()
		}
		return ok
	}
	charge := ps.ChargeGold
	ps.ChargeGold = func(amount int) bool {
		if charge(amount) {
			return true
		}
		buf.add(messaging.CategoryRefusal, "You don't have enough gold for that.")
		return false
	}
	return ps
}

// present returns the mob and room while the player can still talk to it:
// same room, full sight, and the mob perceived. It backs StillValid.
func present(user *users.UserRecord, mobInstanceId int) (*mobs.Mob, *rooms.Room, bool) {
	mob := mobs.GetInstance(mobInstanceId)
	if mob == nil || mob.Character.RoomId != user.Character.RoomId {
		return nil, nil, false
	}
	room := rooms.LoadRoom(user.Character.RoomId)
	if !seesByName(user, room, mob) {
		return nil, nil, false
	}
	return mob, room, true
}

// seesByName reports whether the player can see mob by name in room: full
// sight there, and the mob perceived (spec 4 item 1).
func seesByName(user *users.UserRecord, room *rooms.Room, mob *mobs.Mob) bool {
	return room != nil && messaging.ParticipantSight(user.Character, room) == messaging.SightFull &&
		user.Character.Perceives(&mob.Character)
}

func session(user *users.UserRecord, mob *mobs.Mob, onChoose func(menu.Entry)) menu.Session {
	inst := mob.InstanceId
	return menu.Session{
		Topic:      "talk with " + mob.Character.Name,
		TopicNames: []string{mob.Character.Name},
		StillValid: func() bool { _, _, ok := present(user, inst); return ok },
		OnChoose:   onChoose,
		// The talk menu and the Accept / Topics / Leave card come after the lines of
		// the choice that opened them, quest banners and rewards included.
		ShowLast:      true,
		MobInstanceId: inst,
	}
}

// openMenu shows (or re-shows) the talk menu, recomputed for this moment.
// Nothing opens when the NPC is gone or has nothing to talk about. A choice
// that granted a quest token never calls it directly: queueRedraw puts the
// menu behind the grant, so the menu reads the token as held.
func openMenu(user *users.UserRecord, mobInstanceId int) {
	mob, _, ok := present(user, mobInstanceId)
	if !ok {
		return
	}
	df := dialogue.Load(int(mob.MobId), mob.Zone)
	m := df.Menu(mob.Character.Name, PlayerState(user))
	if len(m.Entries) == 0 {
		return
	}
	user.OpenMenu(m, session(user, mob, func(e menu.Entry) { choose(user, mobInstanceId, e.Id) }))
}

func choose(user *users.UserRecord, mobInstanceId int, key string) {
	mob, room, ok := present(user, mobInstanceId)
	if !ok {
		return
	}
	df := dialogue.Load(int(mob.MobId), mob.Zone)
	buf := &lineBuffer{user: user}
	ps := talkState(user, buf)
	t := df.FindTopic(key)
	if t == nil || !df.Eligible(t, ps) {
		openMenu(user, mobInstanceId)
		return
	}
	resolve(user, room, mob, df, t, ps, buf)
}

// resolve runs an eligible topic, the one path for a menu choice and for a
// give (R8): an offer pitches and shows its Accept / Topics / Leave card (R6), and
// takes nothing until Accept; any other topic plays and the menu is
// re-shown, except a behavior topic whose effects landed, which closes it.
func resolve(user *users.UserRecord, room *rooms.Room, mob *mobs.Mob, df *dialogue.DialogueFile, t *dialogue.Topic, ps *dialogue.PlayerState, buf *lineBuffer) {
	if t.Kind == dialogue.KindSale {
		playerSay(user, room, t.PlayerLine)
		if !dialogue.SaleReady(t, ps) {
			// No card and no price: the NPC names the trades to practice.
			npcSay(mob, room, t.NotReadyText)
			openMenu(user, mob.InstanceId)
			return
		}
		npcSay(mob, room, t.Text)
		sendHints(user, t.Hints)
		saleCard(user, mob, t)
		return
	}
	if t.Kind == dialogue.KindOffer {
		playerSay(user, room, t.PlayerLine)
		npcSay(mob, room, t.Text)
		sendHints(user, t.Hints)
		offerCard(user, mob, t, buf.prefer)
		return
	}
	granted, applied := play(user, room, mob, df, t, ps, buf)
	if applied && t.Behavior {
		return // a timed scene is under way: the menu closes (R18)
	}
	if granted != "" {
		// The menu, or a hand-in's next offer, follows the grant's lines.
		queueRedraw(user, mob.InstanceId, granted, t.Kind == dialogue.KindHandIn)
		return
	}
	openMenu(user, mob.InstanceId)
}

// play speaks and applies an info or hand-in topic: the player's line, the
// handover when it takes an item, the callbacks' private lines, the NPC's
// reply, then mood and any behavior. When Apply refuses (a price or a
// delivery failed) the player reads the refusal and the NPC says nothing
// more. It returns the quest token the topic granted, or "", and whether the
// topic's effects landed.
func play(user *users.UserRecord, room *rooms.Room, mob *mobs.Mob, df *dialogue.DialogueFile, t *dialogue.Topic, ps *dialogue.PlayerState, buf *lineBuffer) (string, bool) {
	line := t.Label
	if t.Kind == dialogue.KindHandIn {
		line = t.PlayerLine
	}
	playerSay(user, room, line)
	if !applyWithHandover(user, room, mob, df, t, ps, buf) {
		return "", false
	}
	npcSay(mob, room, t.Text)
	sendHints(user, t.Hints)
	after(user, room, mob, df, t)
	return t.GrantsQuest, true
}

// applyWithHandover applies t and, when it took an item, prints the handover
// lines; then it flushes the callbacks' private lines, refused or not. It is
// the one place a topic plays (a menu choice, an accepted offer, a sale, a
// companion's ask for its owner). It returns whether t's effects landed; a
// landed topic is followed by its caller's NPC lines and then after, which
// raises topic_heard.
func applyWithHandover(user *users.UserRecord, room *rooms.Room, mob *mobs.Mob, df *dialogue.DialogueFile, t *dialogue.Topic, ps *dialogue.PlayerState, buf *lineBuffer) bool {
	buf.taken = ""
	ok := df.Apply(t, ps)
	if ok && buf.taken != "" {
		handoverLines(user, room, mob, buf.taken)
	}
	buf.flush()
	return ok
}

// after runs once per choice whose effects landed, after the NPC's reply and
// hint. It raises the quest engine's topic_heard for user (#375 phase 3b
// slice 1), so the quest lines a topic starts follow what the NPC said (owner
// ruling 2026-12-09: a step that counts actions done early then ends the beat
// on the live instruction). It then refreshes the player's NPC markers (the
// heard set or a grant may have changed them), shifts the NPC's mood and
// fires a behavior topic's tree. A refused apply (a price or a delivery
// failed) never reaches here, so it raises nothing.
func after(user *users.UserRecord, room *rooms.Room, mob *mobs.Mob, df *dialogue.DialogueFile, t *dialogue.Topic) {
	questengine.NotifyTopicHeard(user, room.RoomId, int(mob.MobId), t.Key)
	RefreshMarkers(user.UserId)
	dialogue.ShiftMood(mob.InstanceId, t.MoodChange, df.DefaultMood)
	if t.Behavior {
		behaviortree.TryMobBehavior(mob.InstanceId, behaviortree.EventContext{
			EventType: "player_topic",
			UserId:    user.UserId,
			Text:      t.Key,
			RoomId:    room.RoomId,
		})
	}
}

// cardMenu is the card an offer or a sale shows under its label: 1 Accept,
// 2 Topics (back to the talk list), 3 Leave (the menu's own Leave, which
// ends the talk). Every client reads the same three entries with the same
// words, and the touch deck draws them as they are, Topics in its back slot
// (Entry.Back), so there is one set of words to keep (plan 3f C100, owner
// 2026-12-01). Enter answers nothing (NoEnter, owner ruling 2026-11-30), so
// a stray Enter never declines an offer, and the footer says "Type a
// number."; Confirm's Default stays as it is, and NoEnter is read first, so
// it is never used.
func cardMenu(label string) menu.Menu {
	card := menu.Confirm(label, "Accept", "Topics")
	card.NoEnter = true
	card.Leave = "Leave"
	for i := range card.Entries {
		if card.Entries[i].Id == "no" {
			card.Entries[i].Back = true
		}
	}
	return card
}

// offerCard is the private Accept / Topics / Leave after an offer's pitch
// (R6). Enter answers nothing (cardMenu). Accept re-checks eligibility
// before granting; Accept or Topics brings the talk menu back, and Leave
// ends the talk (it closes the menu without a choice). prefer is the item
// instance a give named, which Accept takes in place of the first match
// (zero from the menu).
func offerCard(user *users.UserRecord, mob *mobs.Mob, t *dialogue.Topic, prefer uuid.UUID) {
	inst, key := mob.InstanceId, t.Key
	card := cardMenu(t.Label)
	if q := quests.GetQuestById(t.Quest); q != nil {
		card.Body = offerCardBody(t, q, cardNames(user.Character), user.Character.LastRepeat(q))
	}
	user.OpenMenu(card, session(user, mob, func(e menu.Entry) {
		granted, closes := "", false
		if e.Id == "yes" {
			granted, closes = accept(user, inst, key, prefer)
		}
		if closes {
			return
		}
		// A granted offer redraws the menu from the event queue, after the
		// grant and its step-start chain: a quest_granted trigger may move the
		// step (a trainer's own offer skips the arrival talk, #940).
		if granted != "" {
			queueRedraw(user, inst, granted, false)
			return
		}
		openMenu(user, inst)
	}))
}

// saleCard is the private Accept / Topics / Leave after a sale's pitch, with
// its price. Accept or Topics brings the talk menu back; Leave ends the
// talk; Enter answers nothing (cardMenu).
func saleCard(user *users.UserRecord, mob *mobs.Mob, t *dialogue.Topic) {
	inst, key := mob.InstanceId, t.Key
	card := cardMenu(t.Label)
	card.Body = []string{fmt.Sprintf("Price: %s gold.", util.FormatNumber(t.ChargesGold))}
	user.OpenMenu(card, session(user, mob, func(e menu.Entry) {
		if e.Id == "yes" {
			acceptSale(user, inst, key)
		}
		openMenu(user, inst)
	}))
}

// acceptSale takes the price and teaches, after re-checking the sale: the
// player may have dropped gold or lost skill since the pitch. A price the
// player cannot pay prints its refusal and teaches nothing.
func acceptSale(user *users.UserRecord, mobInstanceId int, key string) {
	mob, room, ok := present(user, mobInstanceId)
	if !ok {
		return
	}
	df := dialogue.Load(int(mob.MobId), mob.Zone)
	buf := &lineBuffer{user: user}
	ps := talkState(user, buf)
	t := df.FindTopic(key)
	if t == nil || t.Kind != dialogue.KindSale || !df.Eligible(t, ps) || !dialogue.SaleReady(t, ps) {
		user.SendText(messaging.CategoryRefusal, `That offer is no longer open.`)
		return
	}
	if !applyWithHandover(user, room, mob, df, t, ps, buf) {
		return
	}
	npcSay(mob, room, t.PaidText)
	after(user, room, mob, df, t)
}

// accept grants an offer after re-checking it, and returns the token it
// granted, or "", and whether the accepted offer was a behavior topic (R18),
// which closes the menu.
func accept(user *users.UserRecord, mobInstanceId int, key string, prefer uuid.UUID) (string, bool) {
	mob, room, ok := present(user, mobInstanceId)
	if !ok {
		return "", false
	}
	df := dialogue.Load(int(mob.MobId), mob.Zone)
	buf := &lineBuffer{user: user, prefer: prefer}
	ps := talkState(user, buf)
	t := df.FindTopic(key)
	if t == nil || !df.Eligible(t, ps) {
		user.SendText(messaging.CategoryRefusal, `That offer is no longer open.`)
		return "", false
	}
	if !applyWithHandover(user, room, mob, df, t, ps, buf) {
		return "", false
	}
	after(user, room, mob, df, t)
	return t.GrantsQuest, t.Behavior
}

// playerSay speaks a topic line as the player: the room hears it through
// actions.Say (sight-aware names, deafen filter), the player reads their
// own line. A muted player's line stays private.
func playerSay(user *users.UserRecord, room *rooms.Room, text string) {
	if text == "" {
		return
	}
	if !user.Muted {
		actions.Say(&actions.UserActor{User: user, Room: room}, text)
	}
	user.SendText(messaging.CategorySpeech,
		fmt.Sprintf(`You say, "<ansi fg="saytext">%s</ansi>"`, text))
}

func npcSay(mob *mobs.Mob, room *rooms.Room, text string) {
	if text = unbreakLines(text); text != "" {
		actions.Say(&actions.MobActor{Mob: mob, Room: room}, text)
	}
}

// unbreakLines joins the authored lines of a dialogue line, so the wrapper is
// the only thing that breaks it for the screen. A `|` block keeps its line
// breaks and its last newline; the wrapper wrapped around them, breaking a
// sentence mid-way and stranding the closing quote on its own line. A blank
// line stays a paragraph break.
func unbreakLines(text string) string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	var out []string
	var para []string
	flush := func() {
		if len(para) > 0 {
			out = append(out, strings.Join(para, " "))
			para = nil
		}
	}
	for _, line := range lines {
		if line = strings.TrimSpace(line); line == "" {
			flush()
			continue
		}
		para = append(para, line)
	}
	flush()
	return strings.Join(out, "\n\n")
}

func sendHints(user *users.UserRecord, hints string) {
	if hints != "" {
		user.SendText(messaging.CategoryDialogueHint, fmt.Sprintf(`<ansi fg="181">  [%s]</ansi>`, hints))
	}
}

// handoverLines are give.go's own lines for an item handed to a mob.
func handoverLines(user *users.UserRecord, room *rooms.Room, mob *mobs.Mob, itemName string) {
	sight := messaging.ParticipantSight(user.Character, room)
	user.SendText(messaging.CategorySystem, messaging.HideNames(
		fmt.Sprintf(`You give the <ansi fg="item">%s</ansi> to <ansi fg="mobname">%s</ansi>.`, itemName, mob.Character.Name),
		[]string{mob.Character.Name}, sight))
	room.SendTextVisual(messaging.CategoryLoot, fmt.Sprintf(
		`<ansi fg="username">%s</ansi> gave their <ansi fg="item">%s</ansi> to <ansi fg="mobname">%s</ansi>.`,
		user.Character.Name, itemName, mob.Character.Name), user.UserId)
}
