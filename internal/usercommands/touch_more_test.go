package usercommands

import (
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/keywords"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v2"
)

// moreLevel is More's level at path on ctx, in order; nil when it does not
// apply.
func moreLevel(t *testing.T, ctx *buttons.Context, path ...string) []buttons.Item {
	t.Helper()
	lf, ok := moreProvider{}.Level(ctx, buttons.Descriptor{Slot: buttons.RoleMore, Path: path})
	if !ok {
		return nil
	}
	return lf.Items
}

// moreKeys is moreLevel's item keys, on the upright deck.
func moreKeys(t *testing.T, user *users.UserRecord, room *rooms.Room, path ...string) []string {
	t.Helper()
	keys := []string{}
	for _, it := range moreLevel(t, interactCtx(user, room), path...) {
		keys = append(keys, it.Key)
	}
	return keys
}

// Spec 3b section 2, plan 3b-1a M2: More's level is its groups with
// something in them, then Hint and Help, always; with no skill and no
// lantern, a standing player has Character, Recover (Rest, Sleep), Party (Bobrick
// can be invited), People, Hint and Help. Every item
// speaks.
func TestMore_HintAndHelpAlwaysStealthWhenItApplies(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	user.Character.QuestProgress = map[int]string{44: "start"}
	require.Equal(t, []string{buttons.GroupCharacter, buttons.GroupRecover, buttons.GroupParty, buttons.GroupPeople, buttons.GroupHint, buttons.GroupHelp}, moreKeys(t, user, room))
	user.Character.QuestProgress = map[int]string{44: "end"}
	require.Equal(t, []string{buttons.GroupCharacter, buttons.GroupRecover, buttons.GroupParty, buttons.GroupPeople, buttons.GroupHint, buttons.GroupHelp}, moreKeys(t, user, room), "Hint's fixed home stays with no quest")
	top := moreLevel(t, interactCtx(user, room))
	require.Equal(t, "hint", top[4].Line, "Hint runs hint")
	require.False(t, top[4].Opens)
	require.Equal(t, "help", top[5].Line, "a tap on Help runs help")
	require.Equal(t, buttons.GroupHelp, top[5].LongSub, "a long press on Help opens its categories")

	user.Character.SetSkill(string(skills.Skullduggery), 1)
	require.Equal(t, []string{buttons.GroupCharacter, buttons.GroupRecover, buttons.GroupParty, buttons.GroupPeople, buttons.GroupStealth, buttons.GroupHint, buttons.GroupHelp}, moreKeys(t, user, room))
	require.Equal(t, []string{"sneak"}, moreKeys(t, user, room, buttons.GroupStealth), "rank 1: no Shadow")

	user.Character.SetSkill(string(skills.Skullduggery), 3)
	require.Equal(t, []string{"sneak", "shadow"}, moreKeys(t, user, room, buttons.GroupStealth), "rank 3, the Skeleton and Bobrick seen")
	require.NotEmpty(t, moreKeys(t, user, room, buttons.GroupStealth, "shadow"), "Shadow opens the pick")

	ctx := interactCtx(user, room)
	for _, path := range [][]string{nil, {buttons.GroupStealth}} {
		for _, it := range moreLevel(t, ctx, path...) {
			require.NotEmpty(t, it.Aria, "%v %s speaks", path, it.Key)
		}
	}
}

// In a fight, More offers what the registry allows there (H14): Character, People, Hint and
// Help, Stealth without Sneak and Shadow, so with no lantern no Stealth at all,
// and with a worn hooded lantern Stealth holds the hood face alone (hood is
// allowed in a fight, not when downed, so the test tells the two flags apart).
func TestMore_AFightOffersWhatTheRegistryAllows(t *testing.T) {
	user, room := hoodFixture(t)
	user.Character.SetSkill(string(skills.Skullduggery), 3)
	fight := &buttons.Context{User: user, Room: room, State: buttons.StateCombat, Deck: uprightDeck}
	keys := func(path ...string) []string {
		out := []string{}
		for _, it := range moreLevel(t, fight, path...) {
			out = append(out, it.Key)
		}
		return out
	}
	require.Equal(t, []string{buttons.GroupCharacter, buttons.GroupPeople, buttons.GroupHint, buttons.GroupHelp}, keys())
	require.Nil(t, moreLevel(t, fight, buttons.GroupStealth, "shadow"), "Shadow's pick does not open in a fight")

	_, worn, why := user.Character.Wear(items.New(hoodTestLanternItem))
	require.True(t, worn, why)
	require.Equal(t, []string{buttons.GroupCharacter, buttons.GroupPeople, buttons.GroupStealth, buttons.GroupHint, buttons.GroupHelp}, keys())
	require.Equal(t, []string{"hood"}, keys(buttons.GroupStealth), "Sneak and Shadow are not allowed in a fight; Hood is")
}

// Every verb More runs is a registered command, so fightAllows reads a real
// flag, and every built item's line runs one of its entry's verbs.
func TestMore_EveryVerbIsACommand(t *testing.T) {
	withLeaderboardCommand(t)
	// leaves is every entry that is not a group, at any depth.
	var leaves []moreEntry
	var collect func(entries []moreEntry)
	collect = func(entries []moreEntry) {
		for _, e := range entries {
			if e.group != nil {
				collect(e.group)
				continue
			}
			leaves = append(leaves, e)
		}
	}
	collect(moreTop)
	for _, e := range leaves {
		require.NotEmpty(t, e.verbs, "%s names its verbs", e.key)
		for _, verb := range e.verbs {
			_, ok := userCommands[verb]
			require.True(t, ok, "%s is a command", verb)
		}
	}
	user, room := hoodFixture(t)
	user.Character.SetSkill(string(skills.Skullduggery), 3)
	_, worn, why := user.Character.Wear(items.New(hoodTestLanternItem))
	require.True(t, worn, why)
	s := interactScanOf(interactCtx(user, room))
	checked := 0
	for _, e := range leaves {
		it, ok := e.item(s)
		if !ok || it.Line == `` {
			continue
		}
		verb, _, _ := strings.Cut(it.Line, ` `)
		require.Contains(t, e.verbs, verb, "%s's line runs one of its verbs", e.key)
		checked++
	}
	require.Equal(t, 15, checked, "premise: Character's seven, rest, sleep, online, followers, sneak, hood, hint and help each built a line")
}

// helpTopicsFixture loads the shipped keywords.yaml and the dogmud help
// templates, so Help's long level lists what typed help lists.
func helpTopicsFixture(t *testing.T) {
	t.Helper()
	useDogmudTemplates(t)
	_, here, _, ok := runtime.Caller(0)
	require.True(t, ok)
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(here), "..", "..", "_datafiles", "world", "dogmud", "keywords.yaml"))
	require.NoError(t, err)
	var shipped keywords.Aliases
	require.NoError(t, yaml.Unmarshal(raw, &shipped))
	t.Cleanup(keywords.SeedKeywordsForTest(shipped))
}

// Plan 3b-1a M3 (owner 2026-12-12): Help's long press opens one button per
// category typed help lists, in the index's order (the template ranges a
// map, so sorted), then Skills; a category opens its topics, each running
// help <topic>; admin topics and topics with no page are left out. A tap on
// Help runs help, and a long press on it is no Press (it opens).
func TestMore_HelpLongPressOpensTheCategories(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	helpTopicsFixture(t)
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	t.Cleanup(func() { buttons.Forget(user.UserId) })

	idx := helpIndexFor(user)
	wantCats := []string{}
	for _, cat := range slices.Sorted(maps.Keys(idx.Commands)) {
		if cat != `` {
			wantCats = append(wantCats, titleCase(cat))
		}
	}
	wantCats = append(wantCats, `Skills`)
	require.Greater(t, len(wantCats), 5, "premise: the shipped index has categories")

	ctx := interactCtx(user, room)
	more := buttons.Open(ctx, buttons.RoleId(user.UserId, buttons.RoleMore), 1, false).Level
	var helpId string
	for _, b := range more.Items {
		if b.Label == "Help" {
			helpId = b.Id
			require.True(t, b.Long, "Help carries the short-and-long mark")
			require.True(t, b.LongOpens)
			require.False(t, b.Opens, "a tap does not open")
		}
	}
	require.NotEmpty(t, helpId)
	require.Equal(t, buttons.PressResult{Line: "help", OK: true}, buttons.Press(interactCtx(user, room), helpId, false), "a tap runs help")
	require.False(t, buttons.Press(interactCtx(user, room), helpId, true).OK, "a long press opens, it runs nothing")

	cats := buttons.Open(interactCtx(user, room), helpId, 2, true).Level
	labels := []string{}
	var combatId string
	for _, b := range cats.Items {
		labels = append(labels, b.Label)
		if b.Label == "Combat" {
			combatId = b.Id
		}
	}
	require.Equal(t, wantCats, labels)
	require.NotEmpty(t, combatId)

	// Combat has a help page of its own: a tap shows it, a long press opens
	// its topics (owner 2026-12-12), which leave out combat itself.
	require.Equal(t, buttons.PressResult{Line: "help combat", OK: true}, buttons.Press(interactCtx(user, room), combatId, false))
	topics := buttons.Open(interactCtx(user, room), combatId, 3, true).Level
	require.NotEmpty(t, topics.Items)
	lines := map[string]bool{}
	for _, b := range topics.Items {
		res := buttons.Press(interactCtx(user, room), b.Id, false)
		require.True(t, res.OK, b.Label)
		require.Equal(t, "help "+b.Label, res.Line)
		lines[b.Label] = true
	}
	for _, topic := range idx.Commands["combat"] {
		want := !topic.Missing && topic.Command != "combat"
		require.Equal(t, want, lines[topic.Command], "%s: listed exactly when it has a page and is not the category's own", topic.Command)
	}
	for _, topic := range idx.Admin[``] {
		require.False(t, lines[topic.Command], "no admin topic")
	}
}

// M3: a topic with no help page is left out, and so is an admin topic.
// Seeded keywords make both cases certain.
func TestMore_HelpLeavesOutMissingPagesAndAdminTopics(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	useDogmudTemplates(t)
	t.Cleanup(keywords.SeedKeywordsForTest(keywords.Aliases{Help: map[string]map[string][]string{
		"command": {"combat": {"attack", "nosuchtopicpage"}, "general": {"nosuchtopicpage2"}},
		"skill":   {"all": {"skullduggery"}},
		"admin":   {"all": {"teleport"}},
	}}))
	user, room := getTestUserAndRoom(t)
	s := interactScanOf(interactCtx(user, room))
	lf, ok := helpLevel(s, nil)
	require.True(t, ok)
	keys := []string{}
	for _, it := range lf.Items {
		keys = append(keys, it.Key)
	}
	require.Equal(t, []string{"combat", helpSkillsKey}, keys, "general holds only a missing page, so it is left out")
	lf, ok = helpLevel(s, []string{"combat"})
	require.True(t, ok)
	require.Len(t, lf.Items, 1)
	require.Equal(t, "help attack", lf.Items[0].Line)
	lf, ok = helpLevel(s, []string{helpSkillsKey})
	require.True(t, ok)
	require.Equal(t, "help skullduggery", lf.Items[0].Line)
}

// M3 (owner 2026-12-12): a category whose own name has a help page (combat,
// skills) runs help <category> on a tap and opens its topics on a long press,
// leaving its own name out; a category with no page (general) opens on a tap.
func TestMore_HelpCategoryWithItsOwnPage(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	useDogmudTemplates(t)
	t.Cleanup(keywords.SeedKeywordsForTest(keywords.Aliases{Help: map[string]map[string][]string{
		"command": {"combat": {"attack", "combat"}, "general": {"ambush"}},
		"skill":   {"all": {"skullduggery", "skills"}},
	}}))
	require.True(t, helpPageExists("combat"), "premise: combat has a page")
	require.True(t, helpPageExists("skills"), "premise: skills has a page")
	require.False(t, helpPageExists("general"), "premise: general has none")
	user, room := getTestUserAndRoom(t)
	s := interactScanOf(interactCtx(user, room))
	lf, ok := helpLevel(s, nil)
	require.True(t, ok)
	byKey := map[string]buttons.Item{}
	for _, it := range lf.Items {
		byKey[it.Key] = it
	}
	require.Len(t, byKey, 3)
	for _, key := range []string{"combat", helpSkillsKey} {
		it := byKey[key]
		require.Equal(t, "help "+key, it.Line, "a tap runs the category's own page")
		require.Equal(t, key, it.LongSub, "a long press opens its topics")
		require.False(t, it.Opens, "a tap does not open")
	}
	general := byKey["general"]
	require.True(t, general.Opens, "no page: a tap opens")
	require.Equal(t, "general", general.Sub)
	require.Empty(t, general.Line)
	require.Empty(t, general.LongSub)
	lf, ok = helpLevel(s, []string{"combat"})
	require.True(t, ok)
	require.Len(t, lf.Items, 1)
	require.Equal(t, "help attack", lf.Items[0].Line, "combat itself is left out of its topics")
	lf, ok = helpLevel(s, []string{helpSkillsKey})
	require.True(t, ok)
	require.Len(t, lf.Items, 1)
	require.Equal(t, "help skullduggery", lf.Items[0].Line)
}

// Owner 2026-12-12: the party category is named Party, matching its help
// page, so More > Help > Party taps to `help party` and holds for its other
// topics. Read from the shipped keywords.yaml and dogmud templates.
func TestMore_HelpPartyCategoryFromShippedKeywords(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	helpTopicsFixture(t)
	require.True(t, helpPageExists("party"), "premise: help party has a page")
	user, room := getTestUserAndRoom(t)
	s := interactScanOf(interactCtx(user, room))
	lf, ok := helpLevel(s, nil)
	require.True(t, ok)
	var party *buttons.Item
	for i, it := range lf.Items {
		require.NotEqual(t, "Parties", it.Label, "the category is Party, not Parties")
		if it.Key == "party" {
			party = &lf.Items[i]
		}
	}
	require.NotNil(t, party, "the shipped index has a party category")
	require.Equal(t, "Party", party.Label)
	require.Equal(t, "help party", party.Line, "a tap runs the category's own page")
	require.False(t, party.Opens)
	require.Equal(t, "party", party.LongSub, "a long press opens its other topics")
	topics, ok := helpLevel(s, []string{"party"})
	require.True(t, ok)
	lines := []string{}
	for _, it := range topics.Items {
		lines = append(lines, it.Line)
	}
	require.Contains(t, lines, "help share")
	require.NotContains(t, lines, "help party", "party itself is left out of its topics")
}

// Hood shows with a worn hooded lantern, as Hood or Unhood by its state; a
// press after the state changed is refused (Holds); a light with no hood
// shows none.
func TestMore_HoodFollowsTheLantern(t *testing.T) {
	user, room := hoodFixture(t)
	_, worn, why := user.Character.Wear(items.New(hoodTestLanternItem))
	require.True(t, worn, why)
	hoodNow := func() buttons.Item {
		for _, it := range moreLevel(t, interactCtx(user, room), buttons.GroupStealth) {
			if it.Key == "hood" || it.Key == "unhood" {
				return it
			}
		}
		return buttons.Item{}
	}
	forgetDeck(t, user)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	stealth := openStealth(t, user, room, 1)
	hoodId := stealthButton(stealth, "Hood your lantern")
	require.NotEmpty(t, hoodId, "premise: Hood is listed")
	hood := hoodNow()
	require.Equal(t, "Hood", hood.Label)
	require.Equal(t, "hood", hood.Line)
	require.Equal(t, buttons.PressResult{Line: "hood", OK: true}, buttons.Press(interactCtx(user, room), hoodId, false))
	_, err := Hood("", user, room, 0)
	require.NoError(t, err)
	require.False(t, buttons.Press(interactCtx(user, room), hoodId, false).OK, "hooded now: the old Hood is stale")
	unhood := hoodNow()
	require.Equal(t, "Unhood", unhood.Label)
	require.Equal(t, "unhood", unhood.Line)

	_, worn, why = user.Character.Wear(items.New(hoodTestTorchItem))
	require.True(t, worn, why)
	require.Empty(t, hoodNow().Key, "a light with no hood: no Hood")
}

// openStealth opens More, then Stealth, as the client does, and returns
// Stealth's level.
func openStealth(t *testing.T, user *users.UserRecord, room *rooms.Room, seq int) buttons.Level {
	t.Helper()
	more := buttons.Open(interactCtx(user, room), buttons.RoleId(user.UserId, buttons.RoleMore), seq, false).Level
	var group string
	for _, b := range more.Items {
		if strings.HasPrefix(b.Aria, "Stealth") {
			group = b.Id
		}
	}
	require.NotEmpty(t, group, "premise: More lists Stealth")
	return buttons.Open(interactCtx(user, room), group, seq+1, false).Level
}

// stealthButton is the id of the item of lv whose aria is aria, or "".
func stealthButton(lv buttons.Level, aria string) string {
	for _, b := range lv.Items {
		if b.Aria == aria {
			return b.Id
		}
	}
	return ""
}

// A-001: Hood and Unhood are two items, so a Hood tapped before a fight
// began, after the lantern was hooded, is stale in the fight too (itemNow
// finds no Hood there), never run as Unhood.
func TestMore_AStaleHoodIsNotRunAsUnhoodAfterAStateChange(t *testing.T) {
	user, room := hoodFixture(t)
	forgetDeck(t, user)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	_, worn, why := user.Character.Wear(items.New(hoodTestLanternItem))
	require.True(t, worn, why)
	hoodId := stealthButton(openStealth(t, user, room, 1), "Hood your lantern")
	require.NotEmpty(t, hoodId, "premise: Hood is listed")
	_, err := Hood("", user, room, 0)
	require.NoError(t, err)
	fight(t, user)
	require.True(t, buttons.ExpireLevel(user.UserId), "the state change expires the level")
	require.False(t, buttons.Press(interactCtx(user, room), hoodId, false).OK, "the Hood press is stale, not an Unhood")
}

// B31: a Shadow pick whose creature left is refused at the press.
func TestMore_StaleShadowPressIsRefused(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	user.Character.SetSkill(string(skills.Skullduggery), 3)
	ctx := interactCtx(user, room)
	var shadowId, shadowRef string
	buttons.Walk(ctx, func(v buttons.Visit) {
		if v.Root != buttons.RoleMore || v.Item == nil {
			return
		}
		if shadowId == `` && v.Item.Ref != `` && len(v.Path) > 0 && v.Path[len(v.Path)-1] == `shadow` {
			shadowId, shadowRef = v.Button.Id, v.Item.Ref
		}
	})
	require.NotEmpty(t, shadowId, "premise: a creature to shadow")
	hideRef(t, room)(shadowRef)
	require.False(t, buttons.Press(ctx.Fresh(), shadowId, false).OK, "the creature left")
}

// Spec 3b section 6: asleep, More's level and every group it allows are
// rendered and list nothing built from the room, on a phone held both ways
// and a wide deck. The premise shows the walk finds a room list awake.
func TestMore_AsleepListsNothingFromTheRoom(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	seedSleep(t)
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	user.Character.SetSkill(string(skills.Skullduggery), 3)
	wide := connections.DeckReport{Reported: true, Rows: 2, Cols: 9, Reserved: []int{}, Touch: true}
	walkMore := func(ctx *buttons.Context) (roomLines, lines []string) {
		buttons.Walk(ctx, func(v buttons.Visit) {
			if v.Root != buttons.RoleMore && v.Root != buttons.CellHint {
				return
			}
			if v.Item != nil {
				lines = append(lines, v.Item.Line)
				if v.Item.Ref != `` {
					roomLines = append(roomLines, v.Item.Line)
				}
				return
			}
			if res := v.Press(false); res.OK {
				lines = append(lines, res.Line)
			}
		})
		return roomLines, lines
	}
	withCompanions(t, user, characters.CompanionInfo{MobId: 9902, Name: "Gravelfist", SourceType: characters.CompanionConjured})
	awake, awakeLines := walkMore(interactCtx(user, room))
	require.NotEmpty(t, awake, "premise: awake, Shadow lists who is here")
	require.Contains(t, awakeLines, `companion Gravelfist`, "premise: awake, Companions lists the companion")
	fallAsleep(t, user)
	for _, deck := range []connections.DeckReport{uprightDeck, sidewaysTestDeck, wide} {
		ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: deck}
		require.Equal(t, buttons.StateAsleep, ctx.State)
		roomLines, lines := walkMore(ctx)
		require.Empty(t, roomLines, "asleep on %dx%d", deck.Rows, deck.Cols)
		require.Contains(t, lines, `hint`, "asleep on %dx%d: Help was rendered", deck.Rows, deck.Cols)
		require.Contains(t, lines, `help`)
		require.NotContains(t, lines, `sneak`, "Stealth hidden")
		require.Contains(t, lines, `wake`, "asleep on %dx%d: Recover was rendered", deck.Rows, deck.Cols)
		for _, l := range lines {
			require.NotContains(t, l, `companion `, "Companions hidden asleep")
		}
	}
}
