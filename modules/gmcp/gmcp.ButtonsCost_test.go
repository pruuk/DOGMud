package gmcp

import (
	"fmt"
	"math"
	"runtime"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/menu"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/species"
	"github.com/GoMudEngine/GoMud/internal/spells"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// fightSends counts the Char.Buttons frames over ten fight rounds while dimAt
// says whether Attack is dimmed in each round.
func fightSends(t *testing.T, dimAt func(round int) bool) int {
	t.Helper()
	viewer, _ := deckViewer(t, 60)
	round := 0
	t.Cleanup(buttons.RegisterForTest(buttons.FuncProvider{SlotName: buttons.RoleAttack,
		FaceFunc: func(*buttons.Context) (buttons.Face, bool) {
			return buttons.Face{Label: "Attack", Dim: dimAt(round)}, true
		}}))
	startDeckFight(t, viewer)
	sends := 0
	for round = 1; round <= 10; round++ {
		buttonsWatchHandler(events.NewRound{RoundNumber: uint64(round)})
		sends += len(drainFrames(viewer.UserId)[`Char.Buttons`])
	}
	return sends
}

// Guard 9 and P19: in a fixture fight at most three sends per ten rounds:
// the first round, the shared cooldown starting, the cooldown ending.
func TestButtonsWatch_AFightSendsAtMostThreeTimesInTenRounds(t *testing.T) {
	cooling := func(round int) bool { return round >= 3 && round < 7 }
	sends := fightSends(t, cooling)
	require.LessOrEqual(t, sends, 3)
	require.Equal(t, 3, sends, "premise: each change of dim is one send")
}

// Guard 9 can fail: a dim that follows per-round busy state (what P19 leaves
// out) sends nearly every round.
func TestButtonsWatch_TheSendBoundCanFail(t *testing.T) {
	busy := func(round int) bool { return round%2 == 0 }
	require.Greater(t, fightSends(t, busy), 3)
}

// armForFight gives u what guard 9's fight reads into the combat cells
// (plan 3c), and what its free top reads into Top.Side: a loaded bow, so
// fire is a move (K5, K8; the fixture seeds no species, so no melee move is
// available), and a healing potion, so a contextual slot is filled (K10),
// its condition seeded as actions.IsHealingPotion reads it. It also seeds
// the viewer's species, with no body parts (so still no melee move), as
// every real player has one: with none, actions.HostileTo logs an error for
// each creature on every build, and the cost guard would time the log.
// (usercommands' fightKit is the same fixture; a test helper cannot cross
// packages.)
func armForFight(t *testing.T, u *users.UserRecord) {
	t.Helper()
	t.Cleanup(species.SeedSpeciesForTest(map[int]*species.Species{
		u.Character.SpeciesId: {SpeciesId: u.Character.SpeciesId, Name: "Human", Size: species.Medium}}))
	t.Cleanup(conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		9301: {ConditionId: 9301, Name: "Test Mending", RoundInterval: 1, TriggerCount: 3, TickPool: "health", TickPercent: 5}}))
	orig := u.Character.Equipment.Weapon
	u.Character.Equipment.Weapon = items.Item{ItemId: 999983, UUID: items.NewItemUUID(), Loaded: true,
		Spec: &items.ItemSpec{ItemId: 999983, Name: "Short Bow", Type: items.Weapon, Subtype: items.Shooting, Hands: 2, AmmoTag: "arrow"}}
	t.Cleanup(func() { u.Character.Equipment.Weapon = orig })
	potion := items.Item{ItemId: 999984, UUID: items.NewItemUUID(),
		Spec: &items.ItemSpec{ItemId: 999984, Name: "Mending Draught", Type: items.Potion, Subtype: items.Drinkable, ConditionIds: []int{9301}}}
	require.True(t, u.Character.StoreItem(potion), "premise: the potion is carried")
	t.Cleanup(func() { u.Character.RemoveItem(potion) })
}

// realFightSends counts the Char.Buttons frames over ten rounds of a fight
// with the real providers (plan 3c). In round usedAt (0 for never) a move
// is used: the shared cooldown is written as ClaimSpecialMove writes it, for
// Balance.SpecialMoveCooldown rounds, and runs down one a round, as the
// round tick does (Cooldowns.RoundTick).
func realFightSends(t *testing.T, usedAt int) int {
	t.Helper()
	viewer, _ := deckViewer(t, 60)
	armForFight(t, viewer)
	startDeckFight(t, viewer)
	cooldown := int(configs.GetBalanceConfig().SpecialMoveCooldown)
	require.LessOrEqual(t, cooldown, 6, "premise: the cooldown ends inside ten rounds")
	sends := 0
	for round := 1; round <= 10; round++ {
		if round == usedAt {
			viewer.Character.Cooldowns = characters.Cooldowns{actions.SpecialMoveCooldownTag: cooldown}
		}
		buttonsWatchHandler(events.NewRound{RoundNumber: uint64(round)})
		sends += len(drainFrames(viewer.UserId)[`Char.Buttons`])
		viewer.Character.Cooldowns.RoundTick()
	}
	return sends
}

// Guard 9 and P19 with the real providers: a fight in which a move is used
// once sends three times in ten rounds: the first round, the moves dimming
// as the shared cooldown starts, the moves coming back (K7).
func TestButtonsWatch_ARealFightSendsAtMostThreeTimesInTenRounds(t *testing.T) {
	sends := realFightSends(t, 3)
	require.LessOrEqual(t, sends, 3)
	require.Equal(t, 3, sends, "premise: each change of dim is one send")
}

// Guard 9: idle fight rounds send nothing after the first.
func TestButtonsWatch_IdleFightRoundsSendNothing(t *testing.T) {
	require.Equal(t, 1, realFightSends(t, 0))
}

// fightCostSides is guard 9's fixture in the combat state (plan 3c): a
// fight with the real Attack, Flee, a move (fire), the contextual slots and
// the real Interact, on a deck reporting six characters a cell line. The
// check is costSides's.
func fightCostSides(t *testing.T) (check, build func()) {
	t.Helper()
	viewer, room := deckViewer(t, 60)
	connections.UpdateClientSettings(viewer.ConnectionId(), func(cs *connections.ClientSettings) { cs.Deck.CellChars = 6 })
	armForFight(t, viewer)
	startDeckFight(t, viewer)
	top := buttons.BuildTop(buttons.NewContext(viewer, room))
	require.Equal(t, buttons.StateCombat, top.State, "premise")
	cells := map[int]bool{}
	for _, b := range top.Top {
		cells[b.Cell] = true
	}
	for _, slot := range []string{buttons.CellFlee, buttons.CellMove1, buttons.CellContext1, buttons.RoleAttack} {
		idx, ok := buttons.CellIndex(testDeck, slot)
		require.True(t, ok && cells[idx], "premise: %s shows", slot)
	}
	check = func() { roomExitsDue(viewer) }
	build = func() {
		_ = buttons.Signature(buttons.BuildTop(buttons.NewContext(viewer, room)))
	}
	return check, build
}

// choiceStates opens each choice state on a deck viewer (plan 3f): a talk
// list, a yes or no question, a question that wants typing, a page stop,
// and a talk's answer paging before its list (Next and Topics, ruling 4).
var choiceStates = map[string]func(t *testing.T, u *users.UserRecord){
	"a talk list of 14": func(t *testing.T, u *users.UserRecord) { openTestTalk(t, u, 14) },
	"a yes or no question": func(t *testing.T, u *users.UserRecord) {
		p, ok := u.StartPrompt("guild", "")
		require.True(t, ok)
		t.Cleanup(u.ClearPrompt)
		p.AskConfirm("Leave the guild?", "Yes", "No")
	},
	"a question to type": func(t *testing.T, u *users.UserRecord) {
		p, ok := u.StartPrompt("rename", "")
		require.True(t, ok)
		t.Cleanup(u.ClearPrompt)
		p.Ask("What will you call it?", nil)
	},
	"a page stop": func(t *testing.T, u *users.UserRecord) {
		u.PageSize = 10
		for i := 1; i <= 25; i++ {
			u.HoldReply(fmt.Sprintf("line %d\n", i), nil, false)
		}
		u.EndReply()
		require.True(t, u.PagesWaiting(), "premise: the reply pages")
	},
	"a talk's answer paging": func(t *testing.T, u *users.UserRecord) {
		openTestTalk(t, u, 3)
		u.PageSize = 10
		for i := 1; i <= 25; i++ {
			u.HoldReply(fmt.Sprintf("line %d\n", i), nil, false)
		}
		list := menu.Menu{Heading: "Talking with the Grave Wight", Leave: "Leave", NoEnter: true,
			Entries: []menu.Entry{{Id: "t1", Label: "Topic number 1"}}}
		text, units := menu.RenderParts(list, u.WrapWidth())
		u.HoldReply(text, units, false)
		u.EndReply()
		require.True(t, u.PagesWaiting(), "premise: the answer pages")
	},
}

// Guard 9 in the choice states (C10): the first round sends the choices,
// then idle rounds send nothing.
func TestButtonsWatch_AChoiceStateSendsOnceThenNothingWhileIdle(t *testing.T) {
	for name, open := range choiceStates {
		t.Run(name, func(t *testing.T) {
			viewer, _ := deckViewer(t, 60)
			open(t, viewer)
			watchRounds(1)
			require.Len(t, drainFrames(viewer.UserId)[`Char.Buttons`], 1, "the choices go out")
			watchRounds(10)
			require.Empty(t, drainFrames(viewer.UserId)[`Char.Buttons`], "no Char.Buttons across idle rounds")
		})
	}
}

// Guard 9 can fail in a choice state: a talk shown again every round is a
// new object with new ids (C10), so each round sends.
func TestButtonsWatch_TheChoiceIdleBoundCanFail(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	openTestTalk(t, viewer, 14)
	watchRounds(1)
	drainFrames(viewer.UserId)
	sends := 0
	for range 10 {
		openTestTalk(t, viewer, 14)
		watchRounds(1)
		sends += len(drainFrames(viewer.UserId)[`Char.Buttons`])
	}
	require.Equal(t, 10, sends)
}

// talkCostSides is guard 9's fixture in a choice state (plan 3f): a talk
// list of 14 topics on a deck reporting six characters a cell line; each
// topic shows its number (ruling 1). The check is costSides's; the build is
// the round's build in that state, which reuses the top held for the talk
// (C25).
func talkCostSides(t *testing.T) (check, build func()) {
	t.Helper()
	viewer, room := deckViewer(t, 60)
	connections.UpdateClientSettings(viewer.ConnectionId(), func(cs *connections.ClientSettings) { cs.Deck.CellChars = 6 })
	openTestTalk(t, viewer, 14)
	top := buttons.BuildTop(buttons.NewContext(viewer, room))
	require.Equal(t, buttons.StateDialogue, top.State, "premise")
	require.Len(t, top.Top, 15, "premise: 14 topics and Leave")
	check = func() { roomExitsDue(viewer) }
	build = func() {
		_ = buttons.Signature(buttons.BuildTop(buttons.NewContext(viewer, room)))
	}
	return check, build
}

// talkHeldTopAllocs is the most an idle round's build in a talk may
// allocate (guard 9, deterministic; C10, C25): the top held for the talk is
// returned as it is, so the build reads state under two locks and makes
// nothing. A rebuild (ChoiceView, 15 choices laid out, labels, ids) makes
// tens of allocations, so the bound fails at once if the held top is not
// reused.
const talkHeldTopAllocs = 4

// Guard 9 in a talk, deterministic: an idle round's build reuses the top
// held for the talk. The ratio subtests below measure the same build
// against the Room.Info check for timing; this bound is the one that fails
// when the held top is lost.
func TestButtonsWatch_ATalkListsIdleBuildReusesItsHeldTop(t *testing.T) {
	viewer, room := deckViewer(t, 60)
	connections.UpdateClientSettings(viewer.ConnectionId(), func(cs *connections.ClientSettings) { cs.Deck.CellChars = 6 })
	openTestTalk(t, viewer, 14)
	ctx := buttons.NewContext(viewer, room)
	require.Equal(t, buttons.StateDialogue, ctx.State, "premise")
	require.Len(t, buttons.BuildTop(ctx).Top, 15, "premise: the talk's top is built and held")
	allocs := testing.AllocsPerRun(100, func() { buttons.BuildTop(ctx) })
	t.Logf("a talk list's idle build: %.0f allocs/op (bound %d)", allocs, talkHeldTopAllocs)
	require.LessOrEqual(t, allocs, float64(talkHeldTopAllocs))
}

// costCases are guard 9's round builds measured against the Room.Info
// check: the free top with the real Interact and Attack, a talk list (plan
// 3f), and a fight with the real combat cells (plan 3c). The two cost tests
// keep their names, so CI's "Buttons cost timing" step (its -run pattern
// names the timing test) runs every case.
var costCases = map[string]func(t *testing.T) (check, build func()){
	"the free top":      costSides,
	"a talk list of 14": talkCostSides,
	"a fight":           fightCostSides,
	// Plan 3e: the real Cast for a caster knowing eleven shipped spells, with
	// three raisable corpses here, its last cast a harmful single spell, a
	// raise or identify, in a fight and out of one (review of tasks 10 and
	// 11: a raise or identify repeat once read the room every round).
	"a caster, last cast a harmful spell":            casterCostSides(false, `conviction-spike`),
	"a caster, last cast a raise":                    casterCostSides(false, `raise-skeleton`),
	"a caster, last cast identify":                   casterCostSides(false, `identify`),
	"a caster in a fight, last cast a harmful spell": casterCostSides(true, `conviction-spike`),
	"a caster in a fight, last cast a raise":         casterCostSides(true, `raise-skeleton`),
	"a caster in a fight, last cast identify":        casterCostSides(true, `identify`),
	// Review of the 3e follow-up: a repeat that is a harmful area spell asks
	// actions.AreaHarmHasTarget every round; a screen reader's face has no
	// repeat, and with the special-move timer running every spell and
	// Rhetoric move is dim, so the face reads every spell's readiness.
	"a caster in a fight, last cast an area spell": casterCostSides(true, `sparks`),
	"a screen-reader caster in a fight, the special-move timer running": casterCostSidesWith(casterCase{
		fight: true, last: `conviction-spike`, screenReader: true, cooling: true}),
}

// casterCase is one of guard 9's caster fixtures: in a fight or not, the
// last cast's spell, a screen reader's connection (its face never repeats),
// and the special-move timer running (every spell and Rhetoric move dim).
type casterCase struct {
	fight, screenReader, cooling bool
	last                         string
}

// casterSpells are the shipped spells guard 9's caster knows: every way a
// spell takes a target (none, foe, ally, corpse, item) and both summons.
var casterSpells = []string{`heal`, `conviction-spike`, `sparks`, `mind-spike`, `identify`, `raise-skeleton`,
	`fold-anchor`, `fold-recall`, `purge-affliction`, `summon-hive-swarm`, `summon-steppe-spirit`}

// casterCostSides is guard 9's fixture for the real Cast: costSides's
// viewer (armed, on a six-character deck), knowing casterSpells from the
// shipped data with the skills and conviction to cast them, three raisable
// creature corpses in the room, and last a cast of last (at the fight's foe
// for a harmful spell); in a fight when fight is set.
func casterCostSides(fight bool, last string) func(t *testing.T) (check, build func()) {
	return casterCostSidesWith(casterCase{fight: fight, last: last})
}

// casterCostSidesWith is casterCostSides for cc: a screen reader's
// connection when cc.screenReader, the special-move timer held when
// cc.cooling (Cast then shows dim).
func casterCostSidesWith(cc casterCase) func(t *testing.T) (check, build func()) {
	fight, last := cc.fight, cc.last
	return func(t *testing.T) (check, build func()) {
		t.Helper()
		viewer, room := deckViewer(t, 60)
		connections.UpdateClientSettings(viewer.ConnectionId(), func(cs *connections.ClientSettings) { cs.Deck.CellChars = 6 })
		armForFight(t, viewer)
		t.Cleanup(spells.SeedSpellsForTest(nil))
		cfg := configs.GetConfig()
		cfg.FilePaths.DataFiles = configs.ConfigString(`../../_datafiles/world/dogmud`)
		configs.SetConfigForTest(t, cfg)
		spells.LoadSpellFiles()
		c := viewer.Character
		book, sk, conv := c.SpellBook, c.Skills, c.Conviction
		t.Cleanup(func() { c.SpellBook, c.Skills, c.Conviction = book, sk, conv })
		c.SpellBook = map[string]int{}
		for _, id := range casterSpells {
			require.NotNil(t, spells.GetSpell(id), "premise: %s ships", id)
			c.SpellBook[id] = 1
		}
		c.Skills = map[string]int{string(skills.Spellcasting): 5, string(skills.Manifestation): 5}
		c.Conviction = 10000
		corpses := room.Corpses
		t.Cleanup(func() { room.Corpses = corpses })
		for range 3 {
			body := rooms.Corpse{MobId: 1, Character: characters.Character{Name: "Skeleton"}}
			body.Character.Stats.Strength.Training = 1000
			room.AddCorpse(body)
		}
		rec := buttons.LastCast{SpellId: last}
		if last == `conviction-spike` {
			rec.Target = `#721` // startDeckFight's foe
		}
		buttons.SetLastCast(viewer.UserId, rec)
		want := buttons.StateFree
		if fight {
			startDeckFight(t, viewer)
			want = buttons.StateCombat
		}
		if cc.screenReader {
			sr := viewer.ScreenReader
			viewer.ScreenReader = true
			t.Cleanup(func() { viewer.ScreenReader = sr })
		}
		if cc.cooling {
			require.True(t, actions.ClaimSpecialMove(c), "premise: the timer was free")
			t.Cleanup(func() { actions.ReleaseSpecialMove(c) })
		}
		top := buttons.BuildTop(buttons.NewContext(viewer, room))
		require.Equal(t, want, top.State, "premise")
		// Cast is dim only while the timer runs. An identify repeat's own
		// item is dim (the viewer's bow and potion carry inline specs no
		// registry holds, so holdsAnItem counts nothing), but the face stays
		// lit while another spell under Cast can go (owner 2026-12-08: "If
		// you can cast at all ... you should have a lit up cast button"),
		// so that case builds the full spell scan, the dearer path.
		wantDim := cc.cooling
		cast := false
		for _, b := range top.Top {
			cast = cast || (b.Label == `Cast` && b.Dim == wantDim)
		}
		require.True(t, cast, "premise: Cast shows, dim exactly while the timer runs or identify has nothing to read")
		check = func() { roomExitsDue(viewer) }
		build = func() {
			_ = buttons.Signature(buttons.BuildTop(buttons.NewContext(viewer, room)))
		}
		return check, build
	}
}

// costSides sets up guard 9's fixture: the real Interact and Attack (Attack
// reads VisibleHere and HostileTo for its tap and dim, D20) and, armed as
// the fight is (armForFight: a loaded bow, so fire is a move), the special
// attacks out of a fight in Top.Side with the Attack scan they read (K29,
// K30). It returns the Room.Info watcher's check and the per-round
// Char.Buttons build as one-op closures. roomExitsDue only reads the last
// sent record, so each call of the check is the same work.
func costSides(t *testing.T) (check, build func()) {
	t.Helper()
	viewer, room := deckViewer(t, 60)
	// A deck that reports six characters a cell line, so every face label is
	// shortened each round as the client's would be (owner 2026-11-28:
	// allocations at 2x, time at 4x).
	connections.UpdateClientSettings(viewer.ConnectionId(), func(cs *connections.ClientSettings) { cs.Deck.CellChars = 6 })
	armForFight(t, viewer)
	top := buttons.BuildTop(buttons.NewContext(viewer, room))
	require.Equal(t, buttons.StateFree, top.State, "premise")
	require.NotEmpty(t, top.Side, "premise: the free top carries the special attacks in Side")
	check = func() { roomExitsDue(viewer) }
	build = func() {
		_ = buttons.Signature(buttons.BuildTop(buttons.NewContext(viewer, room)))
	}
	return check, build
}

// benchOp runs op under testing.Benchmark with allocations reported.
func benchOp(op func()) testing.BenchmarkResult {
	return testing.Benchmark(func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			op()
		}
	})
}

// Guard 9 (section 6 "Cost", decision A21): the per-round build allocates
// at most twice what the Room.Info watcher's check does, in count and in
// bytes. Owner ruling 2026-11-28: the cost guard fails at the spec's 2x
// bound on allocations because they are deterministic; time on a shared
// runner is not, so time has its own wider check below. Run for each of
// costCases. Its logged bytes (plan 3d's cost record) come from benchOp and
// drift by up to 24 bytes between runs, so a record compared against them
// reads a change of that size as noise; the per-creature slope below
// measures with bytesPerRun instead for that reason.
func TestButtonsWatch_TheRoundBuildAllocatesAtMostTwiceTheRoomInfoCheck(t *testing.T) {
	for name, sides := range costCases {
		t.Run(name, func(t *testing.T) {
			check, build := sides(t)
			checkAllocs := testing.AllocsPerRun(100, check)
			buildAllocs := testing.AllocsPerRun(100, build)
			checkBytes := benchOp(check).AllocedBytesPerOp()
			buildBytes := benchOp(build).AllocedBytesPerOp()
			t.Logf("allocs/op: check %.0f, build %.0f, ratio %.2f", checkAllocs, buildAllocs,
				buildAllocs/math.Max(checkAllocs, 1))
			t.Logf("bytes/op: check %d, build %d, ratio %.2f", checkBytes, buildBytes,
				float64(buildBytes)/float64(max(checkBytes, 1)))
			require.LessOrEqual(t, buildAllocs, 2*math.Max(checkAllocs, 1), "allocations per op")
			require.LessOrEqual(t, buildBytes, 2*max(checkBytes, 1), "bytes per op")
		})
	}
}

// addWights puts n more Grave Wights in room beside costSides's one (721),
// as instances 722 on, each gone when t ends.
func addWights(t *testing.T, room *rooms.Room, n int) {
	t.Helper()
	for i := range n {
		id := 722 + i
		m := &mobs.Mob{MobId: 1, InstanceId: id, Zone: "SightZone"}
		m.Character.Name = "Grave Wight"
		m.Character.RoomId = room.RoomId
		mobs.SetInstanceForTest(id, m)
		room.AddMob(id)
		t.Cleanup(func() { room.RemoveMob(id); mobs.SetInstanceForTest(id, nil) })
	}
}

// bytesPerRun is the bytes op allocates per run over runs runs after one
// warm-up, as testing.AllocsPerRun counts allocations: a fixed number of
// runs, so a pin at an exact number holds. benchOp's bytes drift by up to
// 24 bytes between runs with testing.Benchmark's own choice of b.N (the
// caster's 11032 and 11008 on 2026-12-06), which the 2x ratio above absorbs
// and an exact pin cannot; that is why the slope uses bytesPerRun.
func bytesPerRun(runs int, op func()) int64 {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	op()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for range runs {
		op()
	}
	runtime.ReadMemStats(&after)
	return int64(after.TotalAlloc-before.TotalAlloc) / int64(runs)
}

// slopeCases are the round builds whose growth per creature is pinned (#779
// plan 3d, P8): the free top and the worst cost case. Each pin is the most
// the build's allocations and bytes per op may rise from one creature in
// room 9720 to four, measured 2026-12-06 on the code before plan 3d moved
// any target list. Room.Info's check does not grow with creatures, so this
// is the one place the build's per-creature cost is held; whether the 2x
// bound itself should scale with figures is #1005.
//
// Measured 2026-12-06 (six runs each, every one the same): the free top
// rose 16 allocations and 1567 bytes (49 and 10425 to 65 and 11992); the
// caster 16 allocations and 2144 bytes (58 and 10992 to 74 and 13136).
// Allocations are pinned exactly. Bytes carry slopeBytesNoise over the
// measure: one allocation the runs make once reads as a byte or two over a
// thousand runs (seen at a hundred runs), while one more allocation per
// creature adds at least 24.
var slopeCases = map[string]struct {
	sides         func(t *testing.T) (check, build func())
	allocs, bytes int64
}{
	"the free top":                        {costSides, 16, 1567 + slopeBytesNoise},
	"a caster, last cast a harmful spell": {casterCostSides(false, `conviction-spike`), 16, 2144 + slopeBytesNoise},
}

// slopeBytesNoise is the measurement allowance on a bytes pin (see
// slopeCases): under one 8-byte allocation per creature across three.
const slopeBytesNoise = 8

// Guard 9's slope (#779 plan 3d, P8): from one creature to four, the round
// build's allocations and bytes per op rise no more than they did when
// pinned. A rise is reduced or taken to the owner; a pin is never raised.
// A -race build skips it (skipMeasureUnderRace): the race detector adds
// allocations of its own that vary between runs (a 2026-12-06 review saw a
// rise of 18 or 19 against 16 in five of five -race runs). CI runs it
// without -race, in the "Buttons cost timing" step.
func TestButtonsWatch_TheRoundBuildGrowsNoFasterPerCreature(t *testing.T) {
	skipMeasureUnderRace(t, `exact allocation pins`)
	for name, sc := range slopeCases {
		t.Run(name, func(t *testing.T) {
			_, build := sc.sides(t)
			oneAllocs, oneBytes := testing.AllocsPerRun(100, build), bytesPerRun(1000, build)
			addWights(t, rooms.LoadRoom(9720), 3)
			require.Len(t, rooms.LoadRoom(9720).GetMobs(), 4, "premise: four creatures")
			fourAllocs, fourBytes := testing.AllocsPerRun(100, build), bytesPerRun(1000, build)
			dAllocs, dBytes := int64(fourAllocs-oneAllocs), fourBytes-oneBytes
			t.Logf("one creature: %.0f allocs, %d bytes; four: %.0f allocs, %d bytes; rise %d allocs (pin %d), %d bytes (pin %d)",
				oneAllocs, oneBytes, fourAllocs, fourBytes, dAllocs, sc.allocs, dBytes, sc.bytes)
			require.LessOrEqual(t, dAllocs, sc.allocs, "allocations per op from one creature to four")
			require.LessOrEqual(t, dBytes, sc.bytes, "bytes per op from one creature to four")
		})
	}
}

// Guard 9 (section 6 "Cost", decision A26): the per-round build takes at
// most four times the Room.Info watcher's check, best of three runs. Owner
// ruling 2026-11-28: allocations carry the spec's 2x bound (above) because
// they are deterministic; time on a shared runner is not (five samples on
// one loaded box ran 1.47 to 3.15), so time fails only at 4x, which still
// catches a gross slowdown. A -race build skips it (skipMeasureUnderRace);
// CI runs it without, in the "Buttons cost timing" step. Run for each of
// costCases.
func TestButtonsWatch_TheRoundBuildTakesAtMostFourTimesTheRoomInfoCheck(t *testing.T) {
	skipMeasureUnderRace(t, `timing ratio check`)
	for name, sides := range costCases {
		t.Run(name, func(t *testing.T) {
			check, build := sides(t)
			best := math.Inf(1)
			for range 3 {
				c, b := benchOp(check), benchOp(build)
				ratio := float64(b.NsPerOp()) / float64(max(c.NsPerOp(), 1))
				t.Logf("check %d ns/op, build %d ns/op, ratio %.2f", c.NsPerOp(), b.NsPerOp(), ratio)
				best = math.Min(best, ratio)
			}
			t.Logf("Char.Buttons build / Room.Info check: %.2f", best)
			require.LessOrEqual(t, best, 4.0)
		})
	}
}
