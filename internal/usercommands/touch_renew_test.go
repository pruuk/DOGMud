package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/combatphase"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/stretchr/testify/require"
)

func renewTestContext(t *testing.T, uid int, deck connections.DeckReport, st string, sr bool) (*users.UserRecord, *buttons.Context) {
	t.Helper()
	u := users.NewTestUser(uid, "renewuser", "RenewUser", uint64(uid))
	require.NoError(t, u.Character.Validate())
	r := &rooms.Room{RoomId: uid, Title: "Renew Room"}
	u.Character.RoomId = r.RoomId
	t.Cleanup(func() { buttons.Forget(uid) })
	if st == buttons.StateCombat {
		require.NoError(t, u.Character.CombatPhase.TransitionToEngaging(combatphase.EngagingData{
			Target: state.ActorRef{MobInstanceId: 777},
		}, state.TransitionReason{}))
	}
	ctx := &buttons.Context{
		User:         u,
		Room:         r,
		Deck:         deck,
		State:        st,
		ScreenReader: sr,
	}
	return u, ctx
}

func findButtonByLabel(top buttons.Top, label string) (buttons.Button, bool) {
	for _, b := range top.Top {
		if b.Label == label {
			return b, true
		}
	}
	return buttons.Button{}, false
}

func TestTouchRenew_OutOfCombatSidewaysAndWide_TapLongPressAndTargetIgnored(t *testing.T) {
	sideways := connections.DeckReport{Reported: true, Rows: 5, Cols: 3, Reserved: []int{}, Touch: true}
	wide := connections.DeckReport{Reported: true, Rows: 2, Cols: 12, Reserved: []int{}, Touch: true}

	now := util.GetRoundCount()
	u, ctx := renewTestContext(t, 99601, sideways, buttons.StateFree, false)
	buttons.RecordRenewOffer(u.UserId, buttons.RenewOffer{ConditionId: 119, Name: "Ward", SpellId: "conviction_ward", Line: "cast conviction_ward"}, now)
	buttons.RecordRenewOffer(u.UserId, buttons.RenewOffer{ConditionId: 80, Name: "Rally", Source: "rally", Line: "rally"}, now+1)

	// Sideways phone shows newest offer (Rally, round now+1).
	top := buttons.BuildTop(ctx)
	btn, ok := findButtonByLabel(top, "Rally")
	require.True(t, ok, "newest renew offer must appear on CellShortcut2 sideways")
	require.True(t, btn.Long)
	require.False(t, btn.Opens)

	// Tap returns bare ro.Line ignoring ctx.Target (#777) (A-003).
	tap := buttons.Press(ctx, btn.Id, false)
	require.True(t, tap.OK)
	require.Equal(t, "rally", tap.Line)

	// Long press returns condition-ended trigger spec.
	lp := buttons.Press(ctx, btn.Id, true)
	require.True(t, lp.OK)
	require.NotNil(t, lp.Trigger)
	require.Equal(t, "condition-ended", lp.Trigger.Source)
	require.Equal(t, "80", lp.Trigger.Key)
	require.Equal(t, "Renew Rally", lp.Trigger.Name)
	require.Equal(t, "rally", lp.Trigger.ThenCmds)
	require.Equal(t, "back", lp.Trigger.QueueMode)

	// Wide deck out of combat places CellShortcut2 in spare extra cell after GroupHint (A-005).
	wideCtx := ctx.Fresh()
	wideCtx.Deck = wide
	wideTop := buttons.BuildTop(wideCtx)
	wBtn, ok := findButtonByLabel(wideTop, "Rally")
	require.True(t, ok, "wide deck out of combat must place renew offer in spare cell")
	require.Equal(t, "rally", buttons.Press(wideCtx, wBtn.Id, false).Line)

	// A-010: CellShortcut2 provider does NOT render in StateCombat.
	combatCtx := ctx.Fresh()
	combatCtx.State = buttons.StateCombat
	_, ok = (renewShortcutProvider{}).Face(combatCtx)
	require.False(t, ok, "CellShortcut2 renew provider must be inactive in StateCombat")
}

func TestTouchRenew_CombatContextualOrderSwapAndPresses(t *testing.T) {
	upright := connections.DeckReport{Reported: true, Rows: 2, Cols: 6, Reserved: []int{}, Touch: true}
	now := util.GetRoundCount()
	u, ctx := renewTestContext(t, 99602, upright, buttons.StateCombat, false)
	buttons.RecordRenewOffer(u.UserId, buttons.RenewOffer{ConditionId: 119, Name: "Ward", SpellId: "conviction_ward", Line: "cast conviction_ward"}, now)
	buttons.RecordRenewOffer(u.UserId, buttons.RenewOffer{ConditionId: 80, Name: "Rally", Source: "rally", Line: "rally"}, now+1)

	// P27: combat contextual slots receive renew offers in chronological drop order
	// (oldest-first: Ward in Context1, Rally in Context2).
	top := buttons.BuildTop(ctx)
	wardBtn, ok := findButtonByLabel(top, "Ward")
	require.True(t, ok, "oldest dropped offer must take Context1")
	rallyBtn, ok := findButtonByLabel(top, "Rally")
	require.True(t, ok, "second dropped offer must take Context2")
	require.Less(t, wardBtn.Cell, rallyBtn.Cell)

	// Combat tap returns ro.Line verbatim (ignoring ctx.Target #777).
	tap := buttons.Press(ctx, wardBtn.Id, false)
	require.True(t, tap.OK)
	require.Equal(t, "cast conviction_ward", tap.Line)

	// Combat long press creates condition-ended trigger.
	lp := buttons.Press(ctx, wardBtn.Id, true)
	require.True(t, lp.OK)
	require.NotNil(t, lp.Trigger)
	require.Equal(t, "condition-ended", lp.Trigger.Source)
	require.Equal(t, "119", lp.Trigger.Key)
	require.Equal(t, "cast conviction_ward", lp.Trigger.ThenCmds)

	// Combat D30 screen-reader opens 2-item level.
	srCtx := ctx.Fresh()
	srCtx.ScreenReader = true
	srTop := buttons.BuildTop(srCtx)
	srWard, ok := findButtonByLabel(srTop, "Ward")
	require.True(t, ok)
	require.True(t, srWard.Opens)
	require.False(t, srWard.Long)
	lv := buttons.Open(srCtx, srWard.Id, 1, false)
	require.False(t, lv.Reset)
	require.Len(t, lv.Level.Items, 2)
	require.Equal(t, "Renew now", lv.Level.Items[0].Label)
	require.Equal(t, "cast conviction_ward", buttons.Press(srCtx, lv.Level.Items[0].Id, false).Line)
	trRes := buttons.Press(srCtx, lv.Level.Items[1].Id, false)
	require.True(t, trRes.OK)
	require.NotNil(t, trRes.Trigger)
	require.Equal(t, "119", trRes.Trigger.Key)
}

func TestTouchRenew_ScreenReaderD30_StaleOfferChangeRefused(t *testing.T) {
	sideways := connections.DeckReport{Reported: true, Rows: 5, Cols: 3, Reserved: []int{}, Touch: true}
	now := util.GetRoundCount()
	u, ctx := renewTestContext(t, 99603, sideways, buttons.StateFree, true)
	buttons.RecordRenewOffer(u.UserId, buttons.RenewOffer{ConditionId: 119, Name: "Ward", SpellId: "conviction_ward", Line: "cast conviction_ward"}, now)

	top := buttons.BuildTop(ctx)
	btn, ok := findButtonByLabel(top, "Ward")
	require.True(t, ok)
	require.True(t, btn.Opens)
	require.False(t, btn.Long)

	// Open D30 2-item level for Ward.
	lv := buttons.Open(ctx, btn.Id, 1, false)
	require.False(t, lv.Reset)
	require.Len(t, lv.Level.Items, 2)
	oldTriggerBtnId := lv.Level.Items[1].Id

	// Now Rally drops and becomes offers[0] (replacing Ward on CellShortcut2).
	// Pressing the old Ward level's item MUST be refused as stale (A-001).
	buttons.RecordRenewOffer(u.UserId, buttons.RenewOffer{ConditionId: 80, Name: "Rally", Source: "rally", Line: "rally"}, now+1)
	buttons.BuildTop(ctx)
	stale := buttons.Press(ctx.Fresh(), oldTriggerBtnId, false)
	require.False(t, stale.OK, "replacing the shortcut's renew offer must make open D30 level items stale")

	// Also verify clearing/expiring the offer makes an open D30 level stale.
	top2 := buttons.BuildTop(ctx.Fresh())
	rallyBtn, ok := findButtonByLabel(top2, "Rally")
	require.True(t, ok)
	lv2 := buttons.Open(ctx.Fresh(), rallyBtn.Id, 2, false)
	require.False(t, lv2.Reset)
	require.Len(t, lv2.Level.Items, 2)
	buttons.ClearRenewOffer(u.UserId, 80)
	require.False(t, buttons.Press(ctx.Fresh(), lv2.Level.Items[0].Id, false).OK, "clearing the renew offer must make open D30 Renew now stale")
	require.False(t, buttons.Press(ctx.Fresh(), lv2.Level.Items[1].Id, false).OK, "clearing the renew offer must make open D30 Renew trigger stale")
}
