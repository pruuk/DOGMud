package usercommands

import (
	"slices"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

func wideTestDeck(cols int) connections.DeckReport {
	return connections.DeckReport{Reported: true, Rows: 2, Cols: cols, Reserved: []int{}, Touch: true}
}

func wideCtx(user *users.UserRecord, room *rooms.Room, cols int) *buttons.Context {
	return &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: wideTestDeck(cols)}
}

func topExtraLabels(top buttons.Top, cols int) []string {
	// Row 0 cols 6..cols-1, then Row 1 cols 6..cols-1.
	byCell := map[int]string{}
	for _, b := range top.Top {
		byCell[b.Cell] = b.Label
	}
	var out []string
	for row := 0; row < 2; row++ {
		for col := 6; col < cols; col++ {
			if lbl, ok := byCell[row*cols+col]; ok {
				out = append(out, lbl)
			}
		}
	}
	return out
}

func topHasMore(top buttons.Top, cols int) (buttons.Button, bool) {
	moreCell := cols + 5 // (1, 5)
	for _, b := range top.Top {
		if b.Cell == moreCell {
			return b, true
		}
	}
	return buttons.Button{}, false
}

func findWideButton(top buttons.Top, label string) (buttons.Button, bool) {
	for _, b := range top.Top {
		if b.Label == label {
			return b, true
		}
	}
	return buttons.Button{}, false
}

// TestTouchWide_LayoutsAcrossWidths verifies row-major promotion, More blanking,
// and Top ∩ More == ∅ across 7, 8, 9, 10, 12, and 14 columns in free, combat,
// and asleep (CellHint active & inactive) states.
func TestTouchWide_LayoutsAcrossWidths(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)

	// Give the player skills so Stealth has 1 item (Sneak) and Recover has Rest/Sleep.
	user.Character.SetSkill(string(skills.Skullduggery), 1)

	for _, cols := range []int{7, 8, 9, 10, 12, 14} {
		ctx := wideCtx(user, room, cols)
		top := buttons.BuildTop(ctx)
		extras := topExtraLabels(top, cols)
		require.NotEmpty(t, extras, "cols=%d must promote More groups", cols)
		require.Equal(t, `Character`, extras[0], "cols=%d starts with Character at (0, 6)", cols)

		moreBtn, hasMore := topHasMore(top, cols)
		if cols >= 12 {
			require.False(t, hasMore, "cols=%d: all groups + Hint fit so More must be blank", cols)
			require.Contains(t, extras, `Hint`)
			require.Contains(t, extras, `Help`)
		}
		if hasMore {
			lv := buttons.Open(ctx.Fresh(), moreBtn.Id, 1, false)
			require.False(t, lv.Reset)
			require.NotEmpty(t, lv.Level.Items)
			for _, it := range lv.Level.Items {
				require.NotContains(t, extras, it.Label, "cols=%d: Top and More must be disjoint (%q)", cols, it.Label)
			}
		}
	}

	// Asleep with CellHint active (no quest yet -> hintPlace == CellHint):
	// Hint sits at (0, 5) without duplicating in cols 6+, and More is blank on 8+ cols.
	putAsleep(t, user)
	for _, cols := range []int{7, 8, 10, 14} {
		ctx := wideCtx(user, room, cols)
		require.Equal(t, buttons.StateAsleep, ctx.State)
		top := buttons.BuildTop(ctx)
		extras := topExtraLabels(top, cols)
		require.NotContains(t, extras, `Hint`, "asleep CellHint active must not duplicate Hint into cols 6+ (cols=%d)", cols)
		hintBtn, hasHint := findWideButton(top, `Hint`)
		require.True(t, hasHint)
		require.Equal(t, 5, hintBtn.Cell, "asleep Hint sits at CellHint (0, 5)")
		if cols >= 8 {
			_, hasMore := topHasMore(top, cols)
			require.False(t, hasMore, "asleep cols=%d: Character, Recover, Help fit and CellHint covers Hint -> More blank", cols)
		}
	}

	// Asleep with CellHint inactive (past first quest, none active):
	// Hint promotes into cols 6+ when a cell is free, else stays in More.
	user.Character.QuestProgress = map[int]string{1: "end"}
	top8 := buttons.BuildTop(wideCtx(user, room, 8))
	extras8 := topExtraLabels(top8, 8)
	require.Contains(t, extras8, `Hint`, "asleep CellHint inactive must promote Hint into cols 6+")
	_, hasMore8 := topHasMore(top8, 8)
	require.False(t, hasMore8)
}

// TestTouchWide_AsleepR22SightGuard ensures room-based More groups never appear
// on a wide deck while asleep, and pre-BuildTop presses on previously promoted
// room groups are refused live.
func TestTouchWide_AsleepR22SightGuard(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	user.Character.SetSkill(string(skills.Skullduggery), 1)

	// Awake on 14 cols: Sneak (rolled up from 1-item Stealth) is on the top deck.
	ctxAwake := wideCtx(user, room, 14)
	topAwake := buttons.BuildTop(ctxAwake)
	sneakBtn, ok := findWideButton(topAwake, `Sneak`)
	require.True(t, ok, "premise: 1-item Stealth rolls up to Sneak on awake wide deck")
	require.Equal(t, `sneak`, buttons.Press(ctxAwake.Fresh(), sneakBtn.Id, false).Line)

	// Fall asleep before BuildTop runs: live wideResolve refuses Sneak!
	putAsleep(t, user)
	ctxAsleep := wideCtx(user, room, 14)
	require.False(t, buttons.Press(ctxAsleep.Fresh(), sneakBtn.Id, false).OK, "R22: asleep press on Stealth/Sneak must be refused")

	// Asleep BuildTop: only Character, Recover, Help (and CellHint at (0,5)); no room groups.
	topAsleep := buttons.BuildTop(ctxAsleep.Fresh())
	for _, b := range topAsleep.Top {
		for _, forbidden := range []string{`Companions`, `Party`, `People`, `Stealth`, `Sneak`, `Hood`} {
			require.NotEqual(t, forbidden, b.Label, "R22: asleep wide deck must not show %q", forbidden)
		}
	}
}

// TestTouchWide_Guard6OneHomeAcrossWidths verifies Guard 6 (each command has at
// most one fixed home) on 7, 10, and 14 columns in free, combat, and asleep states.
func TestTouchWide_Guard6OneHomeAcrossWidths(t *testing.T) {
	t.Run("free", func(t *testing.T) {
		t.Cleanup(seedAllRegistries())
		registerRation()
		registerTonic()
		user, room := getTestUserAndRoom(t)
		forgetDeck(t, user)
		user.Character.SetSkill(string(skills.Skullduggery), 1)
		carry(t, user, items.New(testRationId))
		carry(t, user, items.New(testTonicId))
		for _, cols := range []int{7, 10, 14} {
			require.Empty(t, oneHomeViolations(homeRoots(wideCtx(user, room, cols))), "Guard 6 free cols=%d", cols)
		}
	})

	t.Run("combat", func(t *testing.T) {
		t.Cleanup(seedAllRegistries())
		registerRation()
		registerTonic()
		user, room := getTestUserAndRoom(t)
		forgetDeck(t, user)
		fight(t, user)
		foeHeldBy(t, 100, state.ActorRef{UserId: 2})
		carry(t, user, items.New(testRationId))
		carry(t, user, items.New(testTonicId))
		carry(t, user, healingPotion(t, "Small Red Potion"))
		castSpell(t, user)
		for _, cols := range []int{7, 10, 14} {
			require.Empty(t, oneHomeViolations(homeRoots(wideCtx(user, room, cols))), "Guard 6 combat cols=%d", cols)
		}
	})

	t.Run("asleep", func(t *testing.T) {
		t.Cleanup(seedAllRegistries())
		user, room := getTestUserAndRoom(t)
		forgetDeck(t, user)
		putAsleep(t, user)
		for _, cols := range []int{7, 10, 14} {
			require.Empty(t, oneHomeViolations(homeRoots(wideCtx(user, room, cols))), "Guard 6 asleep (CellHint active) cols=%d", cols)
		}
		user.Character.QuestProgress = map[int]string{1: "end"}
		for _, cols := range []int{7, 10, 14} {
			require.Empty(t, oneHomeViolations(homeRoots(wideCtx(user, room, cols))), "Guard 6 asleep (CellHint inactive) cols=%d", cols)
		}
	})
}

// TestTouchWide_CombatRecoverSplitAndRefreshStayAndContext3 verifies:
//   - In combat with carried food + potion, Recover has 2 items (Eat, Quaff)
//     and splits onto 2 top-deck cells.
//   - Tapping Quaff opens directly with Back == nil, and emptying it via
//     RefreshStay resets to Top (not into Recover).
//   - CellContext3 (3rd contextual, Potion) lands in the first spare extra cell.
func TestTouchWide_CombatRecoverSplitAndRefreshStayAndContext3(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	registerRation()
	registerTonic()
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	fight(t, user)
	foeHeldBy(t, 100, state.ActorRef{UserId: 2})
	carry(t, user, items.New(testRationId))
	carry(t, user, items.New(testTonicId))
	carry(t, user, healingPotion(t, "Small Red Potion"))
	castSpell(t, user)

	ctx := wideCtx(user, room, 12)
	top := buttons.BuildTop(ctx)
	extras := topExtraLabels(top, 12)
	require.Contains(t, extras, `Eat or drink`, "combat 2-item Recover splits Eat or drink onto top deck")
	require.Contains(t, extras, `Quaff`, "combat 2-item Recover splits Quaff onto top deck")
	require.NotContains(t, extras, `Recover`, "split Recover must not also show as group")
	require.Contains(t, extras, `Potion`, "3rd combat contextual lands in spare extra cell")

	// Tap Quaff -> opens directly with Back == nil.
	quaffBtn, ok := findWideButton(top, `Quaff`)
	require.True(t, ok)
	require.True(t, quaffBtn.Opens)
	quaffLv := buttons.Open(ctx.Fresh(), quaffBtn.Id, 1, false)
	require.False(t, quaffLv.Reset)
	require.Nil(t, quaffLv.Level.Back, "flattened combat Quaff must have Back == nil")
	require.NotEmpty(t, quaffLv.Level.Items)

	// Empty all potions while Quaff stay level is open -> RefreshStay resets to Top.
	buttons.NoteStay(user.UserId)
	user.Character.Items = slices.DeleteFunc(user.Character.Items, func(it items.Item) bool {
		return it.GetSpec().Type == items.Potion
	})
	ref, ok := buttons.RefreshStay(ctx.Fresh())
	require.True(t, ok)
	require.True(t, ref.Reset, "emptied flattened top-deck Quaff must Reset to Top")
}

// TestTouchWide_EndToEndPressOpenAndHelp verifies pressing and opening promoted
// top-deck buttons (Character, Help tap + long-press, Hint) on a real wide deck.
func TestTouchWide_EndToEndPressOpenAndHelp(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	helpTopicsFixture(t)
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)

	ctx := wideCtx(user, room, 12)
	top := buttons.BuildTop(ctx)

	// Character opens directly with Back == nil.
	charBtn, ok := findWideButton(top, `Character`)
	require.True(t, ok)
	charLv := buttons.Open(ctx.Fresh(), charBtn.Id, 1, false)
	require.False(t, charLv.Reset)
	require.Nil(t, charLv.Level.Back)
	require.NotEmpty(t, charLv.Level.Items)

	// Help tap runs `help`; Help long-press opens categories with Back == nil.
	helpBtn, ok := findWideButton(top, `Help`)
	require.True(t, ok)
	require.Equal(t, `help`, buttons.Press(ctx.Fresh(), helpBtn.Id, false).Line)
	helpLv := buttons.Open(ctx.Fresh(), helpBtn.Id, 2, true)
	require.False(t, helpLv.Reset)
	require.Nil(t, helpLv.Level.Back)
	require.NotEmpty(t, helpLv.Level.Items)

	// Hint tap runs `hint`.
	hintBtn, ok := findWideButton(top, `Hint`)
	require.True(t, ok)
	require.Equal(t, `hint`, buttons.Press(ctx.Fresh(), hintBtn.Id, false).Line)
}

// TestTouchWide_StealthTwoItemSplitOnTopDeck verifies that a 2-item Stealth
// group (Sneak + Hood) splits onto 2 top-deck cells on a wide deck, both pressable.
func TestTouchWide_StealthTwoItemSplitOnTopDeck(t *testing.T) {
	user, room := hoodFixture(t)
	forgetDeck(t, user)
	user.Character.SetSkill(string(skills.Skullduggery), 1)
	_, worn, why := user.Character.Wear(items.New(hoodTestLanternItem))
	require.True(t, worn, why)

	ctx := wideCtx(user, room, 14)
	top := buttons.BuildTop(ctx)
	extras := topExtraLabels(top, 14)
	require.Contains(t, extras, `Sneak`)
	require.Contains(t, extras, `Hood`)
	require.NotContains(t, extras, `Stealth`)

	sneakBtn, ok := findWideButton(top, `Sneak`)
	require.True(t, ok)
	require.Equal(t, `sneak`, buttons.Press(ctx.Fresh(), sneakBtn.Id, false).Line)

	hoodBtn, ok := findWideButton(top, `Hood`)
	require.True(t, ok)
	require.Equal(t, `hood`, buttons.Press(ctx.Fresh(), hoodBtn.Id, false).Line)
}
