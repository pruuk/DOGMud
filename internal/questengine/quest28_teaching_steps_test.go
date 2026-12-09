package questengine

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/dialogue"
	"github.com/GoMudEngine/GoMud/internal/menu"
	"github.com/stretchr/testify/require"
	yaml "gopkg.in/yaml.v3"
)

// The 2026-10-17 owner ruling added lessons to Waking to Gaius: the skills
// and spells commands and a first cast of Chrysalis Glow in room 6259, and
// whispered lines from Dewey during the effigy fight. These tests walk the
// real quest 28 YAML with a player whose progress behaves the way
// characters.HasQuest does: one current step per quest, and every step
// before it counts as held. That is what lets a player saved mid-tutorial
// under the old step list carry on under the new one.

// repoPath is a path under the repository root.
func repoPath(t *testing.T, rel ...string) string {
	t.Helper()
	_, here, _, ok := runtime.Caller(0)
	require.True(t, ok)
	parts := append([]string{filepath.Dir(here), "..", ".."}, rel...)
	return filepath.Join(parts...)
}

// repoFile reads a file from the repository root.
func repoFile(t *testing.T, rel ...string) []byte {
	t.Helper()
	data, err := os.ReadFile(repoPath(t, rel...))
	require.NoError(t, err)
	return data
}

func loadQuest28(t *testing.T) QuestDef {
	t.Helper()
	return *loadShippedQuest(t, "28-waking_to_gaius.yaml", 28)
}

// orderedPlayer holds one current step for one quest, as a saved character
// does, and answers HasQuest by step order.
type orderedPlayer struct {
	questId int
	steps   []string
	current string
	roomId  int
	flags   map[string]string
}

// token is this quest's token for step.
func (p *orderedPlayer) token(step string) string {
	return strconv.Itoa(p.questId) + "-" + step
}

func (p *orderedPlayer) index(token string) int {
	parts := strings.SplitN(token, "-", 2)
	if len(parts) != 2 || parts[0] != strconv.Itoa(p.questId) {
		return -1
	}
	for i, s := range p.steps {
		if s == parts[1] {
			return i
		}
	}
	return -1
}

func (p *orderedPlayer) HasQuest(token string) bool {
	if p.current == "" {
		return false
	}
	want := p.index(token)
	return want >= 0 && want <= p.index(p.token(p.current))
}
func (p *orderedPlayer) HasItem(int) bool             { return false }
func (p *orderedPlayer) GetRoomId() int               { return p.roomId }
func (p *orderedPlayer) GetQuestFlag(k string) string { return p.flags[k] }
func (p *orderedPlayer) GetGold() int                 { return 0 }
func (p *orderedPlayer) HasOwnMasterwork(int) bool    { return false }
func (p *orderedPlayer) step() string                 { return p.current }

type orderedCtx struct {
	*mockActionContext
	player *orderedPlayer
}

// GrantQuest moves the player forward only, as GiveQuestToken does.
func (c *orderedCtx) GrantQuest(token string) {
	c.mockActionContext.GrantQuest(token)
	if c.player.current == "" || c.player.index(token) > c.player.index(c.player.token(c.player.current)) {
		c.player.current = strings.SplitN(token, "-", 2)[1]
	}
}

// SetQuestFlag records the flag on the player, so has_flag and missing_flag
// conditions see it on the next event.
func (c *orderedCtx) SetQuestFlag(key, value string) {
	if c.player.flags == nil {
		c.player.flags = map[string]string{}
	}
	c.player.flags[key] = value
}

// newShippedWalk registers one shipped quest file and a player saved at
// savedStep of it, standing in roomId. The file name's leading number is
// the quest id it must hold.
func newShippedWalk(t *testing.T, file, savedStep string, roomId int) (*Engine, *orderedPlayer, *orderedCtx) {
	t.Helper()
	wantId, err := strconv.Atoi(strings.SplitN(file, "-", 2)[0])
	require.NoError(t, err, "a quest file name starts with its id: %s", file)
	q := loadShippedQuest(t, file, wantId)
	e := NewEngine()
	e.RegisterQuest(q)
	steps := make([]string, 0, len(q.Steps))
	for _, s := range q.Steps {
		steps = append(steps, s.Id)
	}
	p := &orderedPlayer{questId: q.QuestId, steps: steps, current: savedStep, roomId: roomId}
	return e, p, &orderedCtx{mockActionContext: newMockActionContext(1), player: p}
}

func newQuest28Walk(t *testing.T, savedStep string, roomId int) (*Engine, *orderedPlayer, *orderedCtx) {
	t.Helper()
	return newShippedWalk(t, "28-waking_to_gaius.yaml", savedStep, roomId)
}

// TestQuest28_NewLessonsAdvanceOnSuccessOnly walks room 6259 from the status
// lesson to the north exit. Each new step must not move on a command that
// only looks like it (a typed cast that may yet be refused, or the previous
// lesson's command again) and must move on the real thing.
func TestQuest28_NewLessonsAdvanceOnSuccessOnly(t *testing.T) {
	e, p, ctx := newQuest28Walk(t, "status_prompt", 6259)

	notify := func(event string, d EventDetails) {
		d.UserId = 1
		e.Notify(event, d, p, ctx)
	}

	notify("command_issued", EventDetails{RoomId: 6259, Command: "status"})
	require.Equal(t, "statused", p.step())

	// skills
	notify("command_issued", EventDetails{RoomId: 6259, Command: "status"})
	notify("command_issued", EventDetails{RoomId: 6259, Command: "spells"})
	require.Equal(t, "statused", p.step(), "only skills teaches skills")
	notify("command_issued", EventDetails{RoomId: 6259, Command: "skills"})
	require.Equal(t, "skilled", p.step())

	// spells
	notify("command_issued", EventDetails{RoomId: 6259, Command: "skills"})
	require.Equal(t, "skilled", p.step(), "only spells teaches spells")
	notify("command_issued", EventDetails{RoomId: 6259, Command: "spells"})
	require.Equal(t, "spelled", p.step())

	// cast glow: typing it is not enough (a cast can be refused), and a
	// different spell does not count.
	notify("command_issued", EventDetails{RoomId: 6259, Command: "cast", Noun: "glow"})
	require.Equal(t, "spelled", p.step(), "a typed cast that may be refused must not count")
	notify("command", EventDetails{RoomId: 6259, Command: "cast", Noun: "conviction-spike"})
	require.Equal(t, "spelled", p.step(), "only Chrysalis Glow counts")
	notify("command", EventDetails{RoomId: 6259, Command: "cast", Noun: "chrysalis-glow"})
	require.Equal(t, "glowed", p.step())

	// The next room opens only now.
	notify("room_enter", EventDetails{RoomId: 6260})
	require.Equal(t, "carry_prompt", p.step())
}

// TestQuest28_NextRoomWaitsForTheGlow: arriving at 6260 before the 6259
// lessons are done must not start the 6260 lesson.
func TestQuest28_NextRoomWaitsForTheGlow(t *testing.T) {
	for _, saved := range []string{"statused", "skilled", "spelled"} {
		e, p, ctx := newQuest28Walk(t, saved, 6260)
		e.Notify("room_enter", EventDetails{UserId: 1, RoomId: 6260}, p, ctx)
		require.Equal(t, saved, p.step(), "saved at %s", saved)
	}
}

// TestQuest28_SavedPlayersResume: a player saved under the old step list
// resumes. One past room 6259 already counts the new lessons as done; one
// standing on statused is taught skills next.
func TestQuest28_SavedPlayersResume(t *testing.T) {
	e, p, ctx := newQuest28Walk(t, "carry_prompt", 6260)
	require.True(t, p.HasQuest("28-glowed"), "a player past 6259 holds the new 6259 steps")
	e.Notify("item_gain", EventDetails{UserId: 1, RoomId: 6260, ItemId: 2, Reason: "get"}, p, ctx)
	require.Equal(t, "got", p.step())

	e, p, ctx = newQuest28Walk(t, "statused", 6259)
	e.Notify("command_issued", EventDetails{UserId: 1, RoomId: 6259, Command: "skills"}, p, ctx)
	require.Equal(t, "skilled", p.step())
}

// TestQuest28_StepOrder pins where the new steps sit, so the 6259 exit gate
// and the 6260 arrival trigger agree on the last 6259 step.
func TestQuest28_StepOrder(t *testing.T) {
	q := loadQuest28(t)
	var ids []string
	for _, s := range q.Steps {
		ids = append(ids, s.Id)
	}
	joined := strings.Join(ids, ",")
	require.Contains(t, joined, "status_prompt,statused,skilled,spelled,glowed,carry_prompt")
}

// TestQuest28_6259GateWaitsForTheGlow: the room tree that holds the player in
// 6259 must name the last 6259 step, or the player can walk out mid-lesson.
func TestQuest28_6259GateWaitsForTheGlow(t *testing.T) {
	data := string(repoFile(t, "_datafiles", "world", "dogmud", "behaviors", "rooms", "newcomer_antechamber", "6259.yaml"))
	require.Contains(t, data, `quest: "28-glowed"`)
	require.NotContains(t, data, `quest: "28-statused"`)
}

// TestQuest28_FightLinesAreWhispered: Dewey's lines while the effigy fight
// runs are whispered to the player, so they stand out from the combat text
// (owner ruling 2026-10-17). Each one is sent once, as a whisper and not
// also as a say.
func TestQuest28_FightLinesAreWhispered(t *testing.T) {
	q := loadQuest28(t)
	fightSteps := map[string]bool{"28-attacked": true, "28-cast_spike": true, "28-tripped": true}
	seen := 0
	for _, tr := range q.Triggers {
		for _, a := range tr.Actions {
			if !fightSteps[a.Grant] {
				continue
			}
			for _, b := range tr.Actions {
				if b.NpcSay == nil {
					continue
				}
				for _, line := range b.NpcSay.Lines {
					seen++
					require.True(t, line.Whisper, "%s line %q must be whispered", a.Grant, line.Text)
				}
			}
		}
	}
	require.Equal(t, 8, seen, "attacked 2 + cast_spike 3 + tripped 3 lines")
}

// TestQuest28_LookLessonIsAHighlightedNoun: the room-noun lesson (owner
// ruling 2026-10-17, moved to hands 2026-12-07) asks for `look hands` and
// Dewey points at the words shown in a different color, so "hands" must be
// a noun of room 6258 that its description names (rooms.HighlightNouns
// colors only a noun the visible text spells in full, as whole words).
func TestQuest28_LookLessonIsAHighlightedNoun(t *testing.T) {
	var room struct {
		Description string            `yaml:"description"`
		Nouns       map[string]string `yaml:"nouns"`
	}
	require.NoError(t, yaml.Unmarshal(repoFile(t, "_datafiles", "world", "dogmud", "rooms", "newcomer_antechamber", "6258.yaml"), &room))
	require.Contains(t, room.Nouns, "hands")
	require.Regexp(t, `\bhands\b`, room.Description, "the description must show the noun it teaches")

	// O14 and O19: the lesson keys on the action. A look at Dewey (typed
	// name or a button's #N) raises command look aimed at mob 9491, and the
	// room word hands is a look_at on 6258. Both grant examined.
	q := loadQuest28(t)
	var lookAtDewey, lookAtHands int
	handsText := ""
	for _, tr := range q.Triggers {
		grantsExamined := false
		for _, a := range tr.Actions {
			if a.Grant == "28-examined" {
				grantsExamined = true
			}
		}
		if !grantsExamined {
			continue
		}
		switch {
		case tr.Event == "command" && tr.Command == "look" && tr.Mob == 9491:
			lookAtDewey++
		case tr.Event == "look_at" && tr.Room == 6258 && tr.Noun == "hands":
			lookAtHands++
			for _, a := range tr.Actions {
				if a.SendText != "" {
					handsText = a.SendText
				}
			}
		}
	}
	require.Equal(t, 1, lookAtDewey, "a look at Dewey finishes the lesson (O14)")
	require.Equal(t, 1, lookAtHands, "the room word hands finishes the lesson (O19)")

	// A look_at that fires ends the command, so its text stands in for the
	// look and must stay the hands noun's text (O19).
	fold := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	require.Equal(t, fold(room.Nouns["hands"]), fold(handsText),
		"the hands look_at's actor text must equal room 6258's hands noun text")
}

// TestQuest28_LookLessonRewardsACloseLook (#375 phase 3a, owner ruling 9):
// after the hands lesson Dewey shows one new command, look stone, and a
// look_at trigger on the threshold stone rewards it with the names
// cut into it. The stone is named in the description (so it shows
// highlighted) and its noun text hints at the find (ruling 7). Before the
// hands lesson a look at the stone stays an ordinary look, so the bare-look
// lesson still counts it; once the player has walked on, it fires no more.
func TestQuest28_LookLessonRewardsACloseLook(t *testing.T) {
	var room struct {
		Description string            `yaml:"description"`
		Nouns       map[string]string `yaml:"nouns"`
	}
	require.NoError(t, yaml.Unmarshal(repoFile(t, "_datafiles", "world", "dogmud", "rooms", "newcomer_antechamber", "6258.yaml"), &room))
	require.Contains(t, room.Nouns, "stone")
	require.Regexp(t, `\bstone\b`, room.Description, "the description must show the noun the lesson points at")
	require.Contains(t, room.Nouns["stone"], "lines", "the stone's look text hints at what a close look finds")

	const showLook = `Type look stone.`
	q := loadQuest28(t)
	handsLines := 0
	for _, tr := range q.Triggers {
		if tr.Event != "look_at" || tr.Noun != "hands" {
			continue
		}
		for _, a := range tr.Actions {
			if a.NpcSay == nil {
				continue
			}
			last := a.NpcSay.Lines[len(a.NpcSay.Lines)-1].Text
			handsLines++
			require.True(t, strings.HasSuffix(last, showLook), "the hands lesson ends on the one new command: %q", last)
			require.Equal(t, 1, strings.Count(strings.ToLower(last), "type "), "one command per line: %q", last)
		}
	}
	require.Equal(t, 1, handsLines, "one hands-lesson trigger carries the line (#375 phase 7: one action per step)")

	lookStone := EventDetails{UserId: 1, RoomId: 6258, Noun: "stone", RoomNoun: "stone"}

	t.Run("before the hands lesson it is an ordinary look", func(t *testing.T) {
		e, p, ctx := newQuest28Walk(t, "hinted", 6258)
		require.False(t, e.Notify("look_at", lookStone, p, ctx).Handled)
		e.Notify("command_issued", EventDetails{UserId: 1, RoomId: 6258, Command: "look", Noun: "stone", RoomNoun: "stone"}, p, ctx)
		require.Equal(t, "looked", p.step(), "the bare-look lesson still counts a look at the stone")
	})

	t.Run("after it the stone shows the names and Dewey sends the player on", func(t *testing.T) {
		e, p, ctx := newQuest28Walk(t, "examined", 6258)
		require.True(t, e.Notify("look_at", lookStone, p, ctx).Handled)
		require.Equal(t, "examined", p.step(), "the reward is not a step")
		require.Len(t, ctx.sentTexts, 1)
		require.Contains(t, ctx.sentTexts[0], "names")
		require.Contains(t, ctx.sentTexts[0], "Dewey")
		require.Len(t, ctx.npcSays, 1)
		lines := ctx.npcSays[0].Lines
		require.True(t, strings.HasSuffix(strings.ToLower(lines[len(lines)-1].Text), "type north."),
			"the walk north is still the step, so it comes last")

		require.False(t, e.Notify("search_at", lookStone, p, ctx).Handled, "a look, not a search, finds the names")

		// A second look shows the names again; Dewey does not repeat himself.
		require.True(t, e.Notify("look_at", lookStone, p, ctx).Handled)
		require.Len(t, ctx.sentTexts, 2)
		require.Equal(t, ctx.sentTexts[0], ctx.sentTexts[1])
		require.Len(t, ctx.npcSays, 1, "Dewey speaks on the first look only")
	})

	t.Run("once the player walked on it fires no more", func(t *testing.T) {
		e, p, ctx := newQuest28Walk(t, "status_prompt", 6259)
		require.False(t, e.Notify("look_at", lookStone, p, ctx).Handled)
	})
}

// TestNpcCommand_WhisperAddressesThePlayer: a whispered line becomes the mob
// whisper command aimed at the triggering player by id.
func TestNpcCommand_WhisperAddressesThePlayer(t *testing.T) {
	require.Equal(t, "whisper @7 hold steady", npcCommand(SayLineDef{Text: "hold steady", Whisper: true}, 7))
	require.Equal(t, "say hold steady", npcCommand(SayLineDef{Text: "hold steady"}, 7))
	require.Equal(t, "emote nods", npcCommand(SayLineDef{Text: "nods", Emote: true}, 7))
}

// TestQuest28_StartsAndEndsAtDewey (#375 phase 7): no trigger grants 28-start
// or 28-end. Dewey's offer starts the quest, his [!] and the marks question
// greet a brand-new character, and his hand-in, open only after the flee
// lesson, ends it and fires his tree for the send-off.
func TestQuest28_StartsAndEndsAtDewey(t *testing.T) {
	q := loadQuest28(t)
	for i, tr := range q.Triggers {
		for _, a := range tr.Actions {
			require.NotEqual(t, "28-start", a.Grant, "trigger %d grants 28-start: only Dewey's offer may", i)
			require.NotEqual(t, "28-end", a.Grant, "trigger %d grants 28-end: only Dewey's hand-in may", i)
		}
	}

	df := loadShippedDialogue(t, "newcomer_antechamber", "9491.yaml")
	held := map[string]bool{}
	ps := &dialogue.PlayerState{
		QuestOpen: func(int) bool { return true },
		HasQuest:  func(tok string) bool { return held[tok] },
		GiveQuest: func(tok string) { held[tok] = true },
		HasHeard:  func(string) bool { return false },
		MarkHeard: func(string) {},
	}

	offer := df.FindTopic("waking_offer")
	require.NotNil(t, offer, "Dewey's offer of quest 28")
	require.Equal(t, dialogue.KindOffer, offer.Kind)
	require.Equal(t, "28-start", offer.GrantsQuest)
	require.True(t, df.Eligible(offer, ps), "a brand-new character is offered quest 28")
	require.Equal(t, menu.MarkerQuest, df.Marker(ps), "Dewey shows [!] before the quest is taken")
	require.True(t, df.Eligible(df.FindTopic("marks"), ps), "the marks question is in the first menu")
	require.False(t, df.Eligible(df.FindTopic("quest"), ps), "'What should I be doing' waits until the quest is taken")
	text, _ := df.OpenerFor(ps)
	require.Contains(t, text, "[!]", "the first opener names the mark")

	ready := df.FindTopic("ready")
	require.NotNil(t, ready)
	require.Equal(t, dialogue.KindHandIn, ready.Kind)
	require.Equal(t, "28-end", ready.GrantsQuest)
	require.True(t, ready.Behavior, "Dewey's tree plays the send-off")
	require.NotContains(t, squash(ready.Text+" "+ready.Hints), "break away", "#690: no fight jargon in the farewell")
	held["28-start"], held["28-tripped"] = true, true
	require.False(t, df.Eligible(ready, ps), "no hand-in before the flee lesson")
	held["28-fled"] = true
	require.True(t, df.Eligible(ready, ps))
	require.Equal(t, menu.MarkerHandIn, df.Marker(ps), "Dewey shows [?] once the quest can be finished")
}

// TestQuest28_WalksFromTheOfferToTheLanding drives the real quest 28 YAML
// through every step (#375 phase 7): arriving greets a newcomer and grants
// nothing, Dewey's offer starts the quest (here, the quest_granted event its
// grant raises), and each lesson's own event moves it one step, to fled.
// Dewey's hand-in ends it (TestQuest28_StartsAndEndsAtDewey).
func TestQuest28_WalksFromTheOfferToTheLanding(t *testing.T) {
	e, p, ctx := newQuest28Walk(t, "", 6258)
	notify := func(event string, d EventDetails) {
		t.Helper()
		d.UserId = 1
		p.roomId = d.RoomId
		e.Notify(event, d, p, ctx)
	}

	notify("room_enter", EventDetails{RoomId: 6258})
	require.Equal(t, "", p.step(), "arriving grants nothing: only Dewey's offer starts the quest")
	require.Len(t, ctx.npcSays, 1, "Dewey greets the newcomer")
	greet := ctx.npcSays[0].Lines
	require.True(t, strings.HasSuffix(squash(greet[len(greet)-1].Text), "type talk dewey."), // squash lowercases
		"the greeting ends on talk: %q", greet[len(greet)-1].Text)

	p.current = "start" // Dewey's offer granted 28-start
	notify("quest_granted", EventDetails{RoomId: 6258, QuestToken: "28-start"})
	require.Equal(t, "start", p.step())
	require.Len(t, ctx.npcSays, 2, "Dewey names the first command once the quest is taken")
	first := ctx.npcSays[1].Lines
	require.True(t, strings.HasSuffix(squash(first[len(first)-1].Text), "type hint."), "%q", first[len(first)-1].Text)

	walk := []struct {
		event string
		d     EventDetails
		want  string
	}{
		{"command_issued", EventDetails{RoomId: 6258, Command: "hint"}, "hinted"},
		{"command_issued", EventDetails{RoomId: 6258, Command: "look"}, "looked"},
		{"command", EventDetails{RoomId: 6258, Command: "look", MobId: 9491, TargetKind: "mob"}, "examined"},
		{"room_enter", EventDetails{RoomId: 6259}, "status_prompt"},
		{"command_issued", EventDetails{RoomId: 6259, Command: "status"}, "statused"},
		{"command_issued", EventDetails{RoomId: 6259, Command: "skills"}, "skilled"},
		{"command_issued", EventDetails{RoomId: 6259, Command: "spells"}, "spelled"},
		{"command", EventDetails{RoomId: 6259, Command: "cast", Noun: "chrysalis-glow"}, "glowed"},
		{"room_enter", EventDetails{RoomId: 6260}, "carry_prompt"},
		{"item_gain", EventDetails{RoomId: 6260, ItemId: 2, Reason: "get"}, "got"},
		{"command_issued", EventDetails{RoomId: 6260, Command: "inventory"}, "invd"},
		{"command_issued", EventDetails{RoomId: 6260, Command: "help"}, "helped"},
		{"room_enter", EventDetails{RoomId: 6261}, "speaks_prompt"},
		{"command", EventDetails{RoomId: 6261, Command: "say"}, "said"},
		{"topic_heard", EventDetails{RoomId: 6261, MobId: 9491, Topic: "asked_28"}, "asked"},
		{"room_enter", EventDetails{RoomId: 6262}, "proving_prompt"},
		{"command", EventDetails{RoomId: 6262, Command: "warcry"}, "warcried"},
		{"command_issued", EventDetails{RoomId: 6262, Command: "conditions"}, "saw_conditions"},
		{"command_issued", EventDetails{RoomId: 6262, Command: "cooldowns"}, "checked_cooldowns"},
		{"command", EventDetails{RoomId: 6262, Command: "consider", MobId: 9614, TargetKind: "mob"}, "considered"},
		{"command", EventDetails{RoomId: 6262, Command: "attack", MobId: 9614, TargetKind: "mob"}, "attacked"},
		{"command", EventDetails{RoomId: 6262, Command: "cast", Noun: "conviction-spike"}, "cast_spike"},
		{"command", EventDetails{RoomId: 6262, Command: "trip"}, "tripped"},
		{"command", EventDetails{RoomId: 6467, Command: "flee"}, "fled"},
	}
	for _, s := range walk {
		notify(s.event, s.d)
		require.Equal(t, s.want, p.step(), "after %s %s %s", s.event, s.d.Command, s.d.Noun)
	}

	// O19: the room word `hands` finishes the look lesson as the look at
	// Dewey does, and the look_at that fires ends the command.
	e, p, ctx = newQuest28Walk(t, "looked", 6258)
	require.True(t, e.Notify("look_at", EventDetails{UserId: 1, RoomId: 6258, Noun: "hands", RoomNoun: "hands"}, p, ctx).Handled)
	require.Equal(t, "examined", p.step(), "look hands finishes the look lesson (O19)")
}

// TestQuest28_TypedWordsAloneMoveNothing (O14): the four lessons key on the
// character's action, so the old typed-words event (command_issued with a
// noun) moves none of them, and sizing up Dewey is not sizing up the effigy.
func TestQuest28_TypedWordsAloneMoveNothing(t *testing.T) {
	cases := []struct {
		at   string
		room int
		d    EventDetails
	}{
		{"looked", 6258, EventDetails{RoomId: 6258, Command: "look", Noun: "dewey"}},
		{"carry_prompt", 6260, EventDetails{RoomId: 6260, Command: "get", Noun: "token"}},
		{"checked_cooldowns", 6262, EventDetails{RoomId: 6262, Command: "consider", Noun: "effigy"}},
		{"considered", 6262, EventDetails{RoomId: 6262, Command: "attack", Noun: "effigy"}},
	}
	for _, c := range cases {
		e, p, ctx := newQuest28Walk(t, c.at, c.room)
		c.d.UserId = 1
		e.Notify("command_issued", c.d, p, ctx)
		require.Equal(t, c.at, p.step(), "typed %s %s alone must not move %s", c.d.Command, c.d.Noun, c.at)
	}

	e, p, ctx := newQuest28Walk(t, "checked_cooldowns", 6262)
	e.Notify("command", EventDetails{UserId: 1, RoomId: 6262, Command: "consider", MobId: 9491, TargetKind: "mob"}, p, ctx)
	require.Equal(t, "checked_cooldowns", p.step(), "considering Dewey is not considering the effigy")
}
