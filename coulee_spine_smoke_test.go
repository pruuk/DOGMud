package main

import (
	"fmt"
	"maps"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/acquire"
	"github.com/GoMudEngine/GoMud/internal/behaviortree"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conversation"
	"github.com/GoMudEngine/GoMud/internal/dialogue"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/hooks"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/menu"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/questengine"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/life"
	"github.com/GoMudEngine/GoMud/internal/usercommands"
	"github.com/GoMudEngine/GoMud/internal/users"
)

const (
	spineDewey  = 9491
	spineHadwen = 9100
	spineToke   = 9106

	spineLanding = 6467
	spinePool    = 5200
	spineSquare  = 5203
)

var spineNextUserId = 9375

// spineWalk is one character walking the shipped opening through the game's
// own doors: conversation.Talk and the menu's input routing for every talk,
// the event queue with the game's listeners for every grant, the shipped
// behavior trees for Dewey's send-off and Hadwen's rite, and the shipped quest
// triggers for each lesson. The one thing not run is the command behind a
// lesson (a real attack needs rounds and a target): the walk raises the event
// that command raises, through the same call it makes.
type spineWalk struct {
	t     *testing.T
	user  *users.UserRecord
	byMob map[int]*dialogue.DialogueFile
	npcs  map[int]*mobs.Mob
}

func newSpineWalk(t *testing.T) *spineWalk {
	t.Helper()
	loadShippedQuestWorld(t)
	// The loader above swallows a boot refusal and leaves the world half wired,
	// which would fail this walk somewhere unrelated. Name the refusal here.
	if err := questDoor(true); err != nil {
		t.Fatalf("the quest door refuses shipped content: %v", err)
	}
	files, problems := dialogue.LoadAllFiles()
	if len(problems) > 0 {
		t.Fatalf("dialogue problems: %v", problems)
	}
	w := &spineWalk{t: t, byMob: map[int]*dialogue.DialogueFile{}, npcs: map[int]*mobs.Mob{}}
	for _, df := range files {
		w.byMob[df.MobId] = df
	}

	// The listeners these steps need, as internal/hooks/hooks.go registers them.
	events.DrainAllQueuedEventsForTest()
	t.Cleanup(events.SwapListenersForTest())
	t.Cleanup(func() { events.DrainAllQueuedEventsForTest() })
	events.RegisterListener(events.Quest{}, hooks.HandleQuestUpdate)
	events.RegisterListener(events.TalkNextOffer{}, conversation.HandleTalkNextOffer)
	events.RegisterListener(events.TalkMenuAgain{}, conversation.HandleTalkMenuAgain)
	events.RegisterListener(events.RoomChange{}, hooks.QuestRoomEnter)
	events.RegisterListener(events.RoomChange{}, hooks.MenuCloseOnRoomChange)
	events.RegisterListener(events.ItemOwnership{}, hooks.CheckItemQuests)
	behaviortree.DrainAllDelayedActionsForTest(t)

	// A fresh id per walk: Dewey's per-player `leaving` state is held on his mob
	// instance, and a reload of the world can hand a later walk the same one.
	spineNextUserId++
	id := spineNextUserId
	w.user = users.NewTestUser(id, "spinewalker", "Spinewalker", uint64(id)+90000)
	w.user.Muted = true
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{id: w.user}))
	w.user.Character.RoomId = 6258
	first := rooms.LoadRoom(6258)
	if first == nil {
		t.Fatal("room 6258 is not loaded")
	}
	first.AddPlayer(id)
	t.Cleanup(func() {
		if r := rooms.LoadRoom(w.user.Character.RoomId); r != nil {
			r.RemovePlayer(id)
		}
	})
	return w
}

// pump runs what the game loop would run next: the event queue, and every
// delayed tree action at once, until both have had time to feed each other.
func (w *spineWalk) pump() {
	w.t.Helper()
	for range 4 {
		events.ProcessEvents()
		behaviortree.DrainAllDelayedActionsForTest(w.t)
	}
	events.ProcessEvents()
}

func (w *spineWalk) df(mobId int) *dialogue.DialogueFile {
	w.t.Helper()
	df := w.byMob[mobId]
	if df == nil {
		w.t.Fatalf("no dialogue for mob %d", mobId)
	}
	return df
}

func (w *spineWalk) ps() *dialogue.PlayerState { return conversation.PlayerState(w.user) }

// npc stands mobId in the player's room, as the room's spawn list does in play.
func (w *spineWalk) npc(mobId int) (*rooms.Room, *mobs.Mob) {
	w.t.Helper()
	room := rooms.LoadRoom(w.user.Character.RoomId)
	if room == nil {
		w.t.Fatalf("room %d is not loaded", w.user.Character.RoomId)
	}
	for _, inst := range room.GetMobs() {
		if m := mobs.GetInstance(inst); m != nil && int(m.MobId) == mobId {
			return room, m
		}
	}
	m := mobs.NewMobById(mobs.MobId(mobId), room.RoomId)
	if m == nil {
		w.t.Fatalf("mob %d did not spawn", mobId)
	}
	room.AddMob(m.InstanceId)
	w.t.Cleanup(func() { room.RemoveMob(m.InstanceId); mobs.DestroyInstance(m.InstanceId) })
	return room, m
}

// onMenu reports whether the player sees the topic in the NPC's talk menu now.
func (w *spineWalk) onMenu(mobId int, key string) bool {
	w.t.Helper()
	for _, e := range w.df(mobId).Menu("npc", w.ps()).Entries {
		if e.Id == key {
			return true
		}
	}
	return false
}

func (w *spineWalk) marker(mobId int, want string) {
	w.t.Helper()
	if got := w.df(mobId).Marker(w.ps()); got != want {
		w.t.Fatalf("mob %d shows %q, want %q at %v", mobId, got, want, w.user.Character.QuestProgress)
	}
}

// talk opens the conversation as the talk command does and requires its menu.
func (w *spineWalk) talk(mobId int) {
	w.t.Helper()
	room, mob := w.npc(mobId)
	conversation.Talk(w.user, room, mob)
	if !w.user.HasOpenMenu() {
		w.t.Fatalf("talking to mob %d in room %d opened no menu", mobId, room.RoomId)
	}
}

// choose types a menu answer. A topic the menu does not list is refused by the
// menu itself, so a closed topic cannot be chosen here.
func (w *spineWalk) choose(answer string) {
	w.t.Helper()
	if !w.user.RouteMenuInput(answer, true) {
		w.t.Fatalf("the open menu has no %q at %v", answer, w.user.Character.QuestProgress)
	}
}

func (w *spineWalk) leave() {
	w.t.Helper()
	w.pump()
	w.user.CloseMenu(menu.CloseLeft)
}

func (w *spineWalk) requireHeld(token string) {
	w.t.Helper()
	if !w.user.Character.HasQuest(token) {
		w.t.Fatalf("want %s, progress %v", token, w.user.Character.QuestProgress)
	}
}

// offer takes an offer: the pitch and its card grant nothing, Accept grants.
func (w *spineWalk) offer(mobId int, key, want string) {
	w.t.Helper()
	w.talk(mobId)
	w.acceptOffer(key, want)
	w.leave()
}

func (w *spineWalk) acceptOffer(key, want string) {
	w.t.Helper()
	w.choose(key)
	w.pump()
	if w.user.Character.HasQuest(want) {
		w.t.Fatalf("topic %s granted %s before Accept", key, want)
	}
	w.choose("yes")
	w.pump()
	w.requireHeld(want)
}

// handIn takes a hand-in. The conversation stays open for what follows it.
func (w *spineWalk) handIn(mobId int, key, want string) {
	w.t.Helper()
	w.talk(mobId)
	w.choose(key)
	w.pump()
	w.requireHeld(want)
}

func (w *spineWalk) step(questId int, want, after string) {
	w.t.Helper()
	if got := w.user.Character.QuestProgress[questId]; got != want {
		w.t.Fatalf("after %s: quest %d is at %q, want %q", after, questId, got, want)
	}
}

// inCopy is roomId, or its copy when the player stands in an ephemeral copy
// that holds one (a route 1 player's tutorial copy), as an exit inside the
// copy leads to the copy's room.
func (w *spineWalk) inCopy(roomId int) int {
	if id, ok := rooms.CopyOfIn(roomId, w.user.Character.RoomId); ok {
		return id
	}
	return roomId
}

// walkTo moves the player as the game does. RoomChange reaches QuestRoomEnter.
func (w *spineWalk) walkTo(roomId int) {
	w.t.Helper()
	roomId = w.inCopy(roomId)
	if err := rooms.MoveToRoom(w.user.UserId, roomId); err != nil {
		w.t.Fatalf("move to %d: %v", roomId, err)
	}
	w.pump()
}

// issued is the command_issued event usercommands.TryCommand raises after a
// command dispatches.
func (w *spineWalk) issued(command, noun string) {
	w.t.Helper()
	roomId := w.user.Character.RoomId
	matchRoom, _ := rooms.OriginalRoomId(roomId)
	bridge := questengine.NewGameBridge(w.user, roomId)
	questengine.GetEngine().Notify("command_issued", questengine.EventDetails{
		UserId: w.user.UserId, RoomId: matchRoom, Command: command, Noun: noun,
	}, bridge, bridge)
	w.pump()
}

// succeeded is the command event a command raises once it has worked.
func (w *spineWalk) succeeded(command string, targets ...questengine.Target) {
	w.t.Helper()
	questengine.NotifyCommand(w.user, w.user.Character.RoomId, command, targets...)
	w.pump()
}

// typed runs a line the player typed, through the command dispatcher: the room
// tree's room_command, then the command itself.
func (w *spineWalk) typed(command, rest string) {
	w.t.Helper()
	if _, err := usercommands.TryCommand(command, rest, w.user.UserId, 0); err != nil {
		w.t.Fatalf("%s %s: %v", command, rest, err)
	}
	w.pump()
}

// fleeRefusedInTheRing asks The Proving's (6262) room tree about a flee, as a
// typed flee and the deck's Flee both do; true means refused.
func (w *spineWalk) fleeRefusedInTheRing() bool {
	return behaviortree.TryRoomBehavior(6262, behaviortree.EventContext{
		EventType: "room_command", UserId: w.user.UserId, RoomId: 6262, Command: "flee",
	})
}

// fleeToLanding is a flee that worked, in the order handlePlayerFlee runs it:
// the move, the flee's command event from the room fled into, then the room
// tree's room_enter. Dewey stands in The Landing, as its spawn list has him.
func (w *spineWalk) fleeToLanding() {
	w.t.Helper()
	// The attack lesson runs the real attack command (O14), so the player is
	// in a fight with the effigy; a flee that worked leaves it, and a talk
	// cannot open in a fight.
	w.user.Character.EndAggro()
	landing := w.inCopy(spineLanding)
	if err := rooms.MoveToRoom(w.user.UserId, landing); err != nil {
		w.t.Fatalf("flee to %d: %v", landing, err)
	}
	w.npc(spineDewey)
	questengine.NotifyCommand(w.user, landing, "flee")
	behaviortree.TryRoomBehavior(landing, behaviortree.EventContext{
		EventType: "room_enter", UserId: w.user.UserId, RoomId: landing,
	})
	w.pump()
}

// startFromTheVoid puts the player in the void and answers the start
// command's route question as a new character does (1 new to text MUDs, 2
// knows MUDs), through usercommands.Start and the prompt's input routing.
func (w *spineWalk) startFromTheVoid(answer string) {
	w.t.Helper()
	if r := rooms.LoadRoom(w.user.Character.RoomId); r != nil {
		r.RemovePlayer(w.user.UserId)
	}
	w.user.Character.RoomId = -1
	void := &rooms.Room{RoomId: -1}
	if _, err := usercommands.Start("", w.user, void, 0); err != nil {
		w.t.Fatalf("start: %v", err)
	}
	w.user.RoutePromptInput(answer, true)
	if _, err := usercommands.Start("", w.user, void, 0); err != nil {
		w.t.Fatalf("start %s: %v", answer, err)
	}
	if w.user.Character.RoomId == -1 {
		w.t.Fatalf("answering %s left the player in the void", answer)
	}
	w.pump()
}

// lessonWords is how the walk names what the four action lessons aim at
// (O14): the lines the touch buttons send, or the player's own words.
type lessonWords int

const (
	// byButtonLines: look #N, get !<itemId>:<uuid>, consider #N, attack #N.
	byButtonLines lessonWords = iota
	// byTypedWords: look dewey, get token, consider effigy, attack effigy.
	byTypedWords
	// byRoomWord: look hands (the room word, O19), then typed words.
	byRoomWord
)

// lessonsTo takes Waking to Gaius through its lessons, each by its own event,
// and stops once the quest stands on the step named last. The quest must have
// been taken. The four action lessons run as the buttons send them.
func (w *spineWalk) lessonsTo(last string) {
	w.t.Helper()
	w.lessonsToBy(last, byButtonLines)
}

// creatureRef is the ref a touch button sends for mobId standing here.
func (w *spineWalk) creatureRef(mobId int) string {
	w.t.Helper()
	_, m := w.npc(mobId)
	return fmt.Sprintf("#%d", m.InstanceId)
}

// floorItem puts item itemId on this room's floor if it is not there, as the
// room's items list does in a fresh copy (an earlier walk in this process may
// have picked it up from the shared template room), and returns it.
func (w *spineWalk) floorItem(itemId int) items.Item {
	w.t.Helper()
	room := rooms.LoadRoom(w.user.Character.RoomId)
	for _, it := range room.GetAllFloorItems(false) {
		if it.ItemId == itemId {
			return it
		}
	}
	it := items.New(itemId)
	if it.ItemId != itemId {
		w.t.Fatalf("item %d does not exist", itemId)
	}
	room.AddItem(it, false)
	return it
}

// floorRef is the ref Get's button sends for the item itemId on this floor.
func (w *spineWalk) floorRef(itemId int) string {
	w.t.Helper()
	it := w.floorItem(itemId)
	return it.ShorthandId()
}

// lessonsToBy is lessonsTo with the four action lessons (look at Dewey or
// your hands, get the token, consider and attack the effigy) run through the
// command dispatcher by the given words, so each counts only if the command
// itself raises the event its step keys on (O14).
func (w *spineWalk) lessonsToBy(last string, by lessonWords) {
	w.t.Helper()
	lookLesson := func() { w.typed("look", w.creatureRef(spineDewey)) }
	getToken := func() { w.typed("get", w.floorRef(2)) }
	considerEffigy := func() { w.typed("consider", w.creatureRef(9614)) }
	attackEffigy := func() { w.typed("attack", w.creatureRef(9614)) }
	switch by {
	case byTypedWords, byRoomWord:
		lookLesson = func() { w.npc(spineDewey); w.typed("look", "dewey") }
		if by == byRoomWord {
			lookLesson = func() { w.typed("look", "hands") }
		}
		getToken = func() { w.floorItem(2); w.typed("get", "token") }
		considerEffigy = func() { w.npc(9614); w.typed("consider", "effigy") }
		attackEffigy = func() { w.npc(9614); w.typed("attack", "effigy") }
	}
	lessons := []struct {
		do   func()
		want string
	}{
		{func() { w.issued("hint", "") }, "hinted"},
		{func() { w.issued("look", "") }, "looked"},
		{lookLesson, "examined"},
		{func() { w.walkTo(6259) }, "status_prompt"},
		{func() { w.issued("status", "") }, "statused"},
		{func() { w.issued("skills", "") }, "skilled"},
		{func() { w.issued("spells", "") }, "spelled"},
		{func() { w.succeeded("cast", questengine.Target{Noun: "chrysalis-glow"}) }, "glowed"},
		{func() { w.walkTo(6260) }, "carry_prompt"},
		{getToken, "got"},
		{func() { w.issued("inventory", "") }, "invd"},
		{func() { w.issued("help", "") }, "helped"},
		{func() { w.walkTo(6261) }, "speaks_prompt"},
		{func() { w.succeeded("say") }, "said"},
		{func() { w.talk(spineDewey); w.choose("asked_28"); w.leave() }, "asked"},
		{func() { w.walkTo(6262) }, "proving_prompt"},
		{func() { w.succeeded("warcry") }, "warcried"},
		{func() { w.issued("conditions", "") }, "saw_conditions"},
		{func() { w.issued("cooldowns", "") }, "checked_cooldowns"},
		{considerEffigy, "considered"},
		{attackEffigy, "attacked"},
		{func() { w.succeeded("cast", questengine.Target{Noun: "conviction-spike"}) }, "cast_spike"},
		{func() { w.succeeded("trip") }, "tripped"},
	}
	for _, l := range lessons {
		l.do()
		w.step(28, l.want, "lesson "+l.want)
		if l.want == last {
			return
		}
	}
	w.t.Fatalf("no lesson ends on %q", last)
}

// handInAtLanding types talk dewey, chooses the [?] line and follows Dewey's
// send-off up to the pool.
func (w *spineWalk) handInAtLanding() {
	w.t.Helper()
	w.typed("talk", "dewey")
	w.choose("ready")
	w.pump()
	w.requireHeld("28-end")
	if got := w.user.Character.RoomId; got != spinePool {
		w.t.Fatalf("Dewey's send-off left the player in room %d, want the pool %d", got, spinePool)
	}
}

// TestSmoke_Quest28LessonsByButtonLinesAndTypedWords (O14, O19): the four
// action lessons count however the player names what they aim at, the lines
// the touch buttons send (look #N, get !<itemId>:<uuid>, consider #N, attack
// #N), their own words (look dewey, get token, consider effigy, attack
// effigy), or the room word hands for the look lesson.
func TestSmoke_Quest28LessonsByButtonLinesAndTypedWords(t *testing.T) {
	for _, c := range []struct {
		name string
		by   lessonWords
	}{
		{"button lines", byButtonLines},
		{"typed words", byTypedWords},
		{"look hands", byRoomWord},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := newSpineWalk(t)
			w.npc(spineDewey)
			w.offer(spineDewey, "waking_offer", "28-start")
			w.lessonsToBy("attacked", c.by)
		})
	}
}

// TestSmoke_Quest28LookGuideTeachesNothing (skeptics A-007): with every
// Dewey noun gone, guide is no word of 6258, so look guide before the hands
// lesson reaches no room noun and leaves the look step unfinished. Both
// checks report on their own: a guide look_at trigger ends the command before
// any noun header, so only the step check catches that.
func TestSmoke_Quest28LookGuideTeachesNothing(t *testing.T) {
	w := newSpineWalk(t)
	w.npc(spineDewey)
	w.offer(spineDewey, "waking_offer", "28-start")
	w.lessonsTo("looked")

	var read []string
	w.pump() // drop anything queued before the look
	id := events.RegisterListener(events.Message{}, func(e events.Event) events.ListenerReturn {
		if m, ok := e.(events.Message); ok && m.UserId == w.user.UserId {
			read = append(read, m.Text)
		}
		return events.Continue
	})
	w.typed("look", "guide")
	events.UnregisterListener(events.Message{}, id)

	out := strings.Join(read, "")
	if len(read) == 0 {
		t.Fatal("look guide sent the player nothing, so the check below would prove nothing")
	}
	t.Logf("look guide in 6258 reads:\n%s", out)
	if strings.Contains(out, "You look at the") {
		t.Errorf("look guide in 6258 reached a room noun:\n%s", out)
	}
	if got := w.user.Character.QuestProgress[28]; got != "looked" {
		t.Errorf("look guide moved quest 28 to %q, want it still at looked", got)
	}
}

// TestSmoke_FleeInTheRingWaitsForTheLesson (O17, O22): in The Proving a flee
// is refused until quest 28 asks for it (the tripped step), by 6262's room
// tree, so a typed flee and the deck's and Map's Flee (a button line) get the
// same answer. A player who set the quest aside may still flee.
func TestSmoke_FleeInTheRingWaitsForTheLesson(t *testing.T) {
	const proving = 6262
	fleeProbe := (*spineWalk).fleeRefusedInTheRing
	for _, at := range []string{
		"proving_prompt", "warcried", "saw_conditions", "checked_cooldowns", "considered", "attacked", "cast_spike",
	} {
		t.Run(at, func(t *testing.T) {
			w := newSpineWalk(t)
			w.npc(spineDewey)
			w.offer(spineDewey, "waking_offer", "28-start")
			w.lessonsTo(at)
			w.npc(spineDewey)
			w.npc(9614)
			if !fleeProbe(w) {
				t.Fatalf("at %s the ring let a flee through before Dewey asked for it", at)
			}
			w.step(28, at, "a refused flee")
		})
	}

	// The refusal does not hang on Dewey's line: with him out of the room,
	// the flee and the walk north are still refused (his say fails, the
	// intercept stands).
	t.Run("Dewey away", func(t *testing.T) {
		w := newSpineWalk(t)
		w.npc(spineDewey)
		w.offer(spineDewey, "waking_offer", "28-start")
		w.lessonsTo("attacked")
		room, dewey := w.npc(spineDewey)
		if room.RoomId != proving {
			t.Fatalf("premise: the walk is in The Proving %d, not %d", proving, room.RoomId)
		}
		room.RemoveMob(dewey.InstanceId)
		for _, inst := range room.GetMobs() {
			if m := mobs.GetInstance(inst); m != nil && int(m.MobId) == spineDewey {
				t.Fatal("premise: Dewey is out of the room")
			}
		}
		if !fleeProbe(w) {
			t.Fatal("with Dewey away the ring let a flee through before the lesson")
		}
		if !behaviortree.TryRoomBehavior(proving, behaviortree.EventContext{
			EventType: "room_command", UserId: w.user.UserId, RoomId: proving, Command: "north",
		}) {
			t.Fatal("with Dewey away the ring let the player walk north before the lesson")
		}
	})

	// Every tutorial room's walk gate, likewise: with no Dewey in the room,
	// a walk before the room's lesson is still refused. A fresh character
	// holds none of quest 28's steps, so each gate's missing-step condition
	// holds; at The Landing (6467) the set-aside gate is the one that runs.
	// The Landing's other walk gate (the quest held, the hand-in pending)
	// runs for a player holding 28-start: the last row.
	for _, c := range []struct {
		roomId int
		start  bool
	}{{6258, false}, {6259, false}, {6260, false}, {6261, false}, {proving, false}, {6467, false}, {6467, true}} {
		roomId := c.roomId
		t.Run(fmt.Sprintf("Dewey away, walk out of %d, quest held %v", roomId, c.start), func(t *testing.T) {
			w := newSpineWalk(t)
			if c.start && !w.user.Character.GiveQuestToken("28-start") {
				t.Fatal("premise: the player holds 28-start")
			}
			room := rooms.LoadRoom(roomId)
			if room == nil {
				t.Fatalf("room %d is not loaded", roomId)
			}
			for _, inst := range room.GetMobs() {
				if m := mobs.GetInstance(inst); m != nil && int(m.MobId) == spineDewey {
					room.RemoveMob(inst)
					t.Cleanup(func() { room.AddMob(inst) })
				}
			}
			for _, inst := range room.GetMobs() {
				if m := mobs.GetInstance(inst); m != nil && int(m.MobId) == spineDewey {
					t.Fatal("premise: Dewey is out of the room")
				}
			}
			if !behaviortree.TryRoomBehavior(roomId, behaviortree.EventContext{
				EventType: "room_command", UserId: w.user.UserId, RoomId: roomId, Command: "north",
			}) {
				t.Fatalf("with Dewey away room %d let the player walk north before its lesson", roomId)
			}
		})
	}

	t.Run("tripped", func(t *testing.T) {
		w := newSpineWalk(t)
		w.npc(spineDewey)
		w.offer(spineDewey, "waking_offer", "28-start")
		w.lessonsTo("tripped")
		w.npc(spineDewey)
		if fleeProbe(w) {
			t.Fatal("at tripped Dewey has asked for the flee; the ring must let it through")
		}
	})

	t.Run("set aside", func(t *testing.T) {
		w := newSpineWalk(t)
		w.npc(spineDewey)
		w.offer(spineDewey, "waking_offer", "28-start")
		w.lessonsTo("attacked")
		if ok, line := usercommands.AbandonQuest(w.user, 28); !ok {
			t.Fatalf("quest 28 cannot be set aside: %s", line)
		}
		if fleeProbe(w) {
			t.Fatal("a player who set the quest aside may still flee")
		}
	})

	// Through the dispatcher, typed and as a button line: the lesson's
	// attack (the real attack command, O14) has the player fighting the
	// effigy, so a flee let through begins.
	for _, flags := range []events.EventFlag{0, events.CmdTyped | events.CmdFromClient | events.CmdButton} {
		t.Run(fmt.Sprintf("dispatcher flags %d", flags), func(t *testing.T) {
			for _, c := range []struct {
				at    string
				begin bool
			}{{"attacked", false}, {"tripped", true}} {
				w := newSpineWalk(t)
				w.npc(spineDewey)
				w.offer(spineDewey, "waking_offer", "28-start")
				w.lessonsTo(c.at)
				w.npc(spineDewey)
				if !w.user.Character.IsInCombat() {
					t.Fatalf("premise: at %s the player is fighting the effigy", c.at)
				}
				if _, err := usercommands.TryCommand("flee", "", w.user.UserId, flags); err != nil {
					t.Fatalf("flee at %s: %v", c.at, err)
				}
				if got := w.user.Character.IsDisengaging(); got != c.begin {
					t.Fatalf("at %s a flee began = %v, want %v", c.at, got, c.begin)
				}
				w.user.Character.EndAggro()
			}
		})
	}
}

// TestSmoke_DeathInTheTutorialWakesInTheProving (O23): a player who chose
// "New to text MUDs" and dies during Dewey's tutorial wakes in their own
// copy of The Proving, never the Mending Hut; once Dewey sends them on their
// home silently goes back to the Mending Hut. A home the player chose
// themselves is kept, and the other routes never get the tutorial home.
func TestSmoke_DeathInTheTutorialWakesInTheProving(t *testing.T) {
	const proving, mendingHut = 6262, 5209
	die := func(w *spineWalk) {
		t.Helper()
		w.user.Character.Die(state.ActorRef{}, life.TriggerHealthZero)
		w.pump()
		if !w.user.Character.IsAlive() {
			t.Fatal("the player did not come back from the death")
		}
	}
	routeOne := func(t *testing.T) *spineWalk {
		w := newSpineWalk(t)
		// In internal/hooks/hooks.go's order.
		events.RegisterListener(events.RoomChange{}, hooks.ResetTutorialHomeOnLeave)
		events.RegisterListener(events.RoomChange{}, hooks.CleanupEphemeralRooms)
		w.startFromTheVoid("1")
		if got := w.user.Character.GetSetting("home"); got != characters.TutorialHomeKey {
			t.Fatalf("route 1 home = %q, want the tutorial key %q", got, characters.TutorialHomeKey)
		}
		if !rooms.IsEphemeralRoomId(w.user.Character.RoomId) {
			t.Fatalf("route 1 put the player in room %d, not a tutorial copy", w.user.Character.RoomId)
		}
		return w
	}

	t.Run("a death in the tutorial wakes in the Proving", func(t *testing.T) {
		w := routeOne(t)
		start := w.user.Character.RoomId
		ring, ok := rooms.CopyOfIn(proving, start)
		if !ok {
			t.Fatal("the player's tutorial copy holds no Proving")
		}
		w.walkTo(proving)
		if w.user.Character.RoomId != ring {
			t.Fatalf("premise: walked to %d, want the copy's Proving %d", w.user.Character.RoomId, ring)
		}
		die(w)
		if got := w.user.Character.RoomId; got != ring {
			t.Fatalf("after the death the player is in room %d, want their own Proving %d (not %d)", got, ring, mendingHut)
		}
		if rooms.LoadRoom(start) == nil {
			t.Fatal("the player's tutorial copy was freed")
		}
	})

	// A death elsewhere in the copy also wakes in its Proving, so a respawn
	// that left the player where they fell would fail here.
	t.Run("a death in another tutorial room wakes in the Proving", func(t *testing.T) {
		w := routeOne(t)
		const elsewhere = 6261
		ring, ok := rooms.CopyOfIn(proving, w.user.Character.RoomId)
		if !ok {
			t.Fatal("the player's tutorial copy holds no Proving")
		}
		there, ok := rooms.CopyOfIn(elsewhere, w.user.Character.RoomId)
		if !ok {
			t.Fatalf("premise: the player's tutorial copy holds room %d", elsewhere)
		}
		w.walkTo(elsewhere)
		if w.user.Character.RoomId != there {
			t.Fatalf("premise: walked to %d, want the copy's %d", w.user.Character.RoomId, there)
		}
		die(w)
		if got := w.user.Character.RoomId; got != ring {
			t.Fatalf("after a death in %d the player is in room %d, want their own Proving %d", there, got, ring)
		}
	})

	// The game's own wiring (hooks.RegisterListeners): the reset is
	// registered, and runs before CleanupEphemeralRooms forgets the freed
	// copy's rooms.
	t.Run("the game's listeners reset the home on leaving", func(t *testing.T) {
		w := routeOne(t)
		w.pump()
		restore := events.SwapListenersForTest()
		defer restore()
		hooks.RegisterListeners()
		if err := rooms.MoveToRoom(w.user.UserId, spinePool); err != nil {
			t.Fatalf("move out of the copy: %v", err)
		}
		events.ProcessEvents()
		if got := w.user.Character.GetSetting("home"); got != "" {
			t.Fatalf("after leaving the copy home = %q, want none (the Mending Hut)", got)
		}
	})

	t.Run("route 2 never gets the tutorial home", func(t *testing.T) {
		w := newSpineWalk(t)
		w.startFromTheVoid("2")
		if got := w.user.Character.GetSetting("home"); got != "" {
			t.Fatalf("route 2 home = %q, want none", got)
		}
	})

	t.Run("Dewey's send-off puts the home back", func(t *testing.T) {
		w := routeOne(t)
		w.npc(spineDewey)
		w.offer(spineDewey, "waking_offer", "28-start")
		w.lessonsTo("tripped")
		w.fleeToLanding()
		w.handInAtLanding()
		if got := w.user.Character.GetSetting("home"); got != "" {
			t.Fatalf("after the send-off home = %q, want none (the Mending Hut)", got)
		}
		die(w)
		if got := w.user.Character.RoomId; got != mendingHut {
			t.Fatalf("a death after the send-off woke in room %d, want the Mending Hut %d", got, mendingHut)
		}
	})

	t.Run("a home the player chose is kept", func(t *testing.T) {
		w := routeOne(t)
		w.typed("sethome", "thornwall")
		if got := w.user.Character.GetSetting("home"); got != "thornwall" {
			t.Fatalf("premise: sethome thornwall set %q", got)
		}
		w.npc(spineDewey)
		w.offer(spineDewey, "waking_offer", "28-start")
		w.lessonsTo("tripped")
		w.fleeToLanding()
		w.handInAtLanding()
		if got := w.user.Character.GetSetting("home"); got != "thornwall" {
			t.Fatalf("after the send-off home = %q, want the player's own thornwall", got)
		}
	})
}

// The ring refuses a flee before the trip lesson while quest 28 is held
// (O17, TestSmoke_FleeInTheRingWaitsForTheLesson), but The Landing still
// counts an earlier arrival as a safety net: its only exit leads here, and
// this room has none, so an arrival from any lesson must still open Dewey's
// hand-in, or the player is stranded (#375 phase 7). The walk moves the
// player directly, never through the flee command.
func TestSmoke_FleeFromAnEarlyLessonOpensTheHandIn(t *testing.T) {
	for _, at := range []string{
		"proving_prompt", "warcried", "saw_conditions", "checked_cooldowns", "considered", "attacked", "cast_spike",
	} {
		t.Run(at, func(t *testing.T) {
			w := newSpineWalk(t)
			w.npc(spineDewey)
			w.offer(spineDewey, "waking_offer", "28-start")
			w.lessonsTo(at)

			w.fleeToLanding()

			w.step(28, "fled", "a flee from "+at)
			w.marker(spineDewey, menu.MarkerHandIn)
			w.handInAtLanding()
		})
	}
}

// Set the quest aside in the ring, flee, and take it back up from Dewey at The
// Landing: the quest comes back on the lesson it was left on, where nothing can
// finish it, so the first thing the player types there must count the flee.
func TestSmoke_AbandonFleeResumeAtTheLandingReachesTheHandIn(t *testing.T) {
	for _, first := range []struct{ command, rest string }{
		{"talk", "dewey"}, {"say", "hello"}, {"north", ""},
	} {
		t.Run(first.command, func(t *testing.T) {
			w := newSpineWalk(t)
			w.npc(spineDewey)
			w.offer(spineDewey, "waking_offer", "28-start")
			w.lessonsTo("attacked")

			if ok, line := usercommands.AbandonQuest(w.user, 28); !ok {
				t.Fatalf("quest 28 cannot be set aside: %s", line)
			}
			w.fleeToLanding()
			if _, held := w.user.Character.QuestProgress[28]; held {
				t.Fatalf("a flee took a shelved quest back up: %v", w.user.Character.QuestProgress)
			}
			w.marker(spineDewey, menu.MarkerQuest)

			w.typed("talk", "dewey")
			w.acceptOffer("waking_offer", "28-start")
			w.leave()
			w.step(28, "attacked", "the resume")

			w.typed(first.command, first.rest)
			w.user.CloseMenu(menu.CloseLeft)
			w.step(28, "fled", first.command+" after the resume")
			w.handInAtLanding()
		})
	}
}

// The Landing is the only room a flee counts in: the trigger is room-limited,
// and no room tree but The Landing's grants the step.
func TestSmoke_FleeElsewhereCountsForNothing(t *testing.T) {
	cases := []struct {
		at   string
		room int
	}{
		{"attacked", 6262},
		{"attacked", 6261},
		{"tripped", 6262},
		{"tripped", spinePool},
	}
	for _, c := range cases {
		t.Run(fmt.Sprintf("%s in %d", c.at, c.room), func(t *testing.T) {
			w := newSpineWalk(t)
			w.npc(spineDewey)
			w.offer(spineDewey, "waking_offer", "28-start")
			w.lessonsTo(c.at)

			if w.user.Character.RoomId != c.room {
				w.walkTo(c.room)
			}
			w.npc(spineDewey)
			w.succeeded("flee")
			w.step(28, c.at, fmt.Sprintf("a flee into room %d", c.room))
			if w.onMenu(spineDewey, "ready") {
				t.Fatal("Dewey's hand-in opened")
			}
		})
	}
}

// TestSmoke_NewCharacterSpine walks a brand-new character through the Pothole
// Coulee opening on shipped data (#375 phase 7, plan 2): every quest is offered
// by the NPC who took the previous hand-in, nothing is granted by itself, and
// Crier Toke and each trade's trainer start the seven trades. No token is written
// by the test: each one lands through the talk menu, a quest trigger or a
// behavior tree, and the newcomer flag is set the way the new-to-MUDs route sets it.
func TestSmoke_NewCharacterSpine(t *testing.T) {
	w := newSpineWalk(t)
	c := w.user.Character

	// The new-to-MUDs route (usercommands.grantNewcomerMarker).
	c.SetQuestFlag("30-newcomer", "new")
	w.pump()

	// Waking to Gaius: Dewey offers it, each lesson's own event moves it one
	// step, and Dewey takes it.
	if len(c.QuestProgress) != 0 {
		t.Fatalf("a new character holds no quest, not %v", c.QuestProgress)
	}
	w.npc(spineDewey)
	w.marker(spineDewey, menu.MarkerQuest)
	w.offer(spineDewey, "waking_offer", "28-start")

	w.lessonsTo("tripped")
	if w.onMenu(spineDewey, "ready") {
		t.Fatal("Dewey's hand-in is open before the flee lesson")
	}

	w.fleeToLanding()
	w.step(28, "fled", "the flee")
	w.marker(spineDewey, menu.MarkerHandIn)

	// Dewey's tree plays the send-off and moves the player to the pool.
	w.handIn(spineDewey, "ready", "28-end")
	if c.RoomId != spinePool {
		t.Fatalf("Dewey's send-off left the player in room %d, want the pool %d", c.RoomId, spinePool)
	}

	// A logout here, before Hadwen is taken up, must not Open the character.
	want := map[int]string{28: "end"}
	if !maps.Equal(c.QuestProgress, want) {
		t.Fatalf("at the pool after Dewey: %v, want %v", c.QuestProgress, want)
	}
	c.MigrateNewbieAwakening() // what users.LoadUser runs on a relog
	if !maps.Equal(c.QuestProgress, want) {
		t.Fatalf("a relog at the pool changed progress to %v: the rite was skipped", c.QuestProgress)
	}

	// The Awakening: Hadwen offers it, his tree runs the rite, and he takes it.
	w.npc(spineHadwen)
	if w.onMenu(spineHadwen, "road_toke") {
		t.Fatal("Toke's Road is offered before the rite")
	}
	w.marker(spineHadwen, menu.MarkerQuest)
	w.offer(spineHadwen, "rite_offer", "30-start")
	w.talk(spineHadwen)
	w.choose("begin")
	w.step(30, "rite", "choosing begin: the step lands as the rite starts")
	w.pump()
	w.step(30, "woken", "the rite's close")
	if w.onMenu(spineHadwen, "road_toke") {
		t.Fatal("Toke's Road is offered before the hand-in")
	}
	w.marker(spineHadwen, menu.MarkerHandIn)
	w.handIn(spineHadwen, "rite_report", "30-end")
	for _, key := range []string{"road_toke", "another_way"} {
		if !w.onMenu(spineHadwen, key) {
			t.Fatalf("Hadwen's %s is not open after the hand-in", key)
		}
	}
	if w.onMenu(spineHadwen, "road_esk") {
		t.Fatal("Hadwen still offers Esk's Road")
	}
	if crumbs := strings.Join(w.df(spineToke).Breadcrumbs(w.ps()), " "); !strings.Contains(crumbs, "Hadwen") {
		t.Fatalf("Toke's breadcrumbs do not point at Hadwen: %q", crumbs)
	}
	// Hadwen's hand-in opens one offer, so the game pitches it at once. Leave on
	// its card brings back the menu, which still holds the other way out.
	w.choose("no")
	w.pump()
	if w.user.Character.HasQuest("88-start") {
		t.Fatal("leaving the card granted Toke's Road")
	}
	w.choose("another_way")
	w.pump()
	w.acceptOffer("road_toke", "88-start")
	w.leave()

	// Toke's Road, then Find Your Footing, both at Toke.
	w.walkTo(spineSquare)
	w.npc(spineToke)
	if !w.onMenu(spineToke, "road_toke_end") {
		t.Fatal("Toke does not take Toke's Road")
	}
	if w.onMenu(spineToke, "footing_offer") {
		t.Fatal("Find Your Footing is offered before Toke's Road is handed in")
	}
	// Toke's hand-in opens one offer, so the game pitches it at once.
	w.handIn(spineToke, "road_toke_end", "88-end")
	w.choose("yes")
	w.leave()
	w.requireHeld("31-start")

	// The walk around the town: each stop's own event moves it one step.
	w.walkTo(5213)
	w.step(31, "school", "the school hall")
	w.walkTo(5207)
	w.succeeded("list")
	w.step(31, "list", "list at Onna's")
	if !acquire.AcquireItem(w.user, items.New(20008), acquire.AcquireBuy) {
		t.Fatal("the cotton shirt did not reach the pack")
	}
	w.pump()
	w.step(31, "shop", "the cotton shirt landing")
	w.succeeded("equip", questengine.TargetItem(20008))
	w.step(31, "equip", "equip cotton shirt")
	w.walkTo(5205)
	w.step(31, "lantern", "The Drowned Lantern")
	w.walkTo(spineSquare)

	// The seven trades: Toke offers each first quest and starts it. A trade's
	// first teacher either offers none and points back to Toke, or (door set)
	// is a second door that offers it too (owner ruling 2026-11-22, #940; all
	// seven trades have a door now).
	trades := []struct {
		offer   string
		quest   int
		teacher int
		door    string // the teacher's own offer topic
	}{
		{"send_drill", 32, 9108, "drill_start"}, {"send_forge", 35, 9116, "heat_start"},
		{"send_brew", 38, 9128, "brew_start"}, {"send_steppe", 41, 9136, "sign_start"},
		{"send_folding", 44, 9144, "cast_start"}, {"send_folk", 47, 9153, "words_start"},
		{"send_range", 50, 9161, "shoot_start"},
	}
	for _, tr := range trades {
		if w.onMenu(spineToke, tr.offer) {
			t.Fatalf("Toke's %s is offered before Find Your Footing is handed in", tr.offer)
		}
	}
	w.handIn(spineToke, "footing_turnin", "31-end")
	w.leave()
	w.marker(spineToke, menu.MarkerQuest)
	for _, tr := range trades {
		start := fmt.Sprintf("%d-start", tr.quest)
		for _, tp := range w.df(tr.teacher).Topics {
			if tp.GrantsQuest == start && tp.Key != tr.door {
				t.Errorf("mob %d topic %s grants %s: only Toke and the door %q may start it", tr.teacher, tp.Key, start, tr.door)
			}
		}
		if text, _ := w.df(tr.teacher).OpenerFor(w.ps()); !strings.Contains(text, "ask me") {
			t.Errorf("mob %d's opener for an Opened newcomer does not invite them to ask: %q", tr.teacher, text)
		}
		if !w.onMenu(tr.teacher, tr.door) {
			t.Errorf("mob %d's door %s is not on the menu after footing", tr.teacher, tr.door)
		}
		if !w.onMenu(spineToke, tr.offer) {
			t.Fatalf("Toke's %s is not open after footing", tr.offer)
		}
		w.offer(spineToke, tr.offer, start)
		// Toke's door is in Hub Square: it does not skip the arrival talk.
		w.step(tr.quest, "start", "Toke's "+tr.offer)
	}
}

// TestSmoke_TrainerDoorsSkipTheArrivalTalk takes each trade's first quest from
// its trainer in the trainer's room (owner ruling 2026-11-22, #940): the quest
// starts on its second step, and every item the offer carries is in the pack.
// The two earlier quests are marked done directly, because the offer reads
// only their end tokens. First Light (98) is not one of the seven trades Toke
// offers in the spine, so it is here only.
func TestSmoke_TrainerDoorsSkipTheArrivalTalk(t *testing.T) {
	doors := []struct {
		name    string
		quest   int
		trainer int
		room    int
		door    string
		arrive  string // the arrival topic the skip makes untrue
		second  string
		items   []int
	}{
		{"Vorn", 32, 9108, 5227, "drill_start", "drill_arrive", "met", []int{10043}},
		{"Rusk", 35, 9116, 5245, "heat_start", "heat_arrive", "met", nil},
		{"Birna", 38, 9128, 5265, "brew_start", "brew_arrive", "met", nil},
		{"Tarn", 41, 9136, 5283, "sign_start", "sign_arrive", "met", nil},
		{"Grieve", 44, 9144, 5303, "cast_start", "cast_lesson", "met", nil},
		{"Wenna", 47, 9153, 5324, "words_start", "words_lesson", "met", nil},
		{"Iden", 50, 9161, 5350, "shoot_start", "shoot_lesson", "met", []int{10038, 30064}},
		{"Gethin", 98, 9125, 5255, "light_start", "first_light_lantern", "lantern", []int{20097}},
	}
	for _, d := range doors {
		t.Run(d.name, func(t *testing.T) {
			w := newSpineWalk(t)
			for _, tok := range []string{"30-start", "30-end", "31-start", "31-end"} {
				if !w.user.Character.GiveQuestToken(tok) {
					t.Fatalf("could not hold %s", tok)
				}
			}
			w.walkTo(d.room)
			w.npc(d.trainer)
			if !w.onMenu(d.trainer, d.door) {
				t.Fatalf("%s is not on the menu after Find Your Footing", d.door)
			}
			arrive := w.df(d.trainer).FindTopic(d.arrive)
			if arrive == nil {
				t.Fatalf("mob %d has no arrival topic %s", d.trainer, d.arrive)
			}
			start := fmt.Sprintf("%d-start", d.quest)
			w.talk(d.trainer)
			w.choose(d.door)
			w.pump()
			if w.user.Character.HasQuest(start) {
				t.Fatalf("topic %s granted %s before Accept", d.door, start)
			}
			w.choose("yes")
			w.pump()
			w.requireHeld(start)
			// The talk menu is open again once the queue has drained. It is
			// drawn after the quest_granted trigger has moved the step, so it
			// must not offer the arrival talk. The menu has no reader, so the
			// test types the arrival topic's label: a label on the menu is
			// chosen (true), and one that is not closes the menu as another
			// command (false).
			if !w.user.HasOpenMenu() {
				t.Fatal("the talk menu was not redrawn after Accept")
			}
			if w.user.RouteMenuInput(arrive.Label, true) {
				t.Errorf("the menu after Accept still offers the arrival topic %s (%q)", d.arrive, arrive.Label)
			}
			w.step(d.quest, d.second, d.name+"'s "+d.door)
			for _, id := range d.items {
				if !w.user.Character.CarriesItem(id) {
					t.Errorf("%s did not hand over item %d", d.name, id)
				}
			}
		})
	}
}
