package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/combatphase"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

func corpseTriggerFixture(t *testing.T, uid int, deck connections.DeckReport, combat, sr bool, corpses int) (*users.UserRecord, *rooms.Room, *buttons.Context) {
	t.Helper()
	u := users.NewTestUser(uid, "corpseuser", "CorpseUser", uint64(uid))
	require.NoError(t, u.Character.Validate())
	t.Cleanup(rooms.SeedBiomesForTest(map[string]*rooms.BiomeInfo{"city": {BiomeId: "city"}}))
	r := &rooms.Room{RoomId: uid, Title: "Lit Arena", Biome: "city"}
	u.Character.RoomId = r.RoomId
	t.Cleanup(func() { buttons.Forget(uid) })
	for i := 0; i < corpses; i++ {
		c := characters.New()
		c.Name = "Goblin"
		r.AddCorpse(rooms.Corpse{
			MobId:     100 + i,
			Character: *c,
		})
	}
	st := buttons.StateFree
	if combat {
		st = buttons.StateCombat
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
	return u, r, ctx
}

func openInteract(t *testing.T, ctx *buttons.Context) buttons.Level {
	t.Helper()
	top := buttons.BuildTop(ctx)
	btn, ok := findButtonByLabel(top, "Interact")
	require.True(t, ok, "Interact button must be on top deck")
	res := buttons.Open(ctx, btn.Id, 1, false)
	require.False(t, res.Reset)
	return res.Level
}

func TestTouchCorpse_LongPressTrigger_NoRollup_AndAssessDim(t *testing.T) {
	upright := connections.DeckReport{Reported: true, Rows: 2, Cols: 6, Reserved: []int{}, Touch: true}

	// Single-corpse combat room: Corpse must NOT roll up to Assess because it carries LongTrigger.
	u, room, ctx := corpseTriggerFixture(t, 99650, upright, true, false, 1)
	lv := openInteract(t, ctx)

	var corpseBtn buttons.Button
	for _, it := range lv.Items {
		if it.Label == "Corpse" {
			corpseBtn = it
		}
	}
	require.NotEmpty(t, corpseBtn.Id, "Corpse must stay visible (not rolled up) when LongTrigger is active")
	require.True(t, corpseBtn.Opens)
	require.True(t, corpseBtn.Long)

	// Long press creates the server-owned corpse trigger (§10.2).
	lp := buttons.Press(ctx, corpseBtn.Id, true)
	require.True(t, lp.OK)
	require.NotNil(t, lp.Trigger)
	require.Equal(t, "corpse", lp.Trigger.Source)
	require.Equal(t, "", lp.Trigger.Key)
	require.Equal(t, "Look at and assess corpses", lp.Trigger.Name)
	require.Equal(t, "look $1;assess $1", lp.Trigger.ThenCmds)
	require.Equal(t, "back", lp.Trigger.QueueMode)

	// Tap opens Corpse actions; Assess is undimmed before assessment, dimmed after (P23).
	sub := buttons.Open(ctx, corpseBtn.Id, 2, false)
	require.False(t, sub.Reset)
	require.Len(t, sub.Level.Items, 1)
	require.Equal(t, "Assess", sub.Level.Items[0].Label)
	require.False(t, sub.Level.Items[0].Dim)

	room.Corpses[0].MarkAssessedBy(u.UserId)
	lvAfter := openInteract(t, ctx.Fresh())
	var corpseAfter string
	for _, it := range lvAfter.Items {
		if it.Label == "Corpse" {
			corpseAfter = it.Id
		}
	}
	subAfter := buttons.Open(ctx.Fresh(), corpseAfter, 4, false)
	require.False(t, subAfter.Reset)
	require.True(t, subAfter.Level.Items[0].Dim, "Assess must dim once WasAssessedBy is true (P23)")
}

func TestTouchCorpse_ScreenReaderD30_SingleCombatAndMultiCorpse(t *testing.T) {
	upright := connections.DeckReport{Reported: true, Rows: 2, Cols: 6, Reserved: []int{}, Touch: true}
	wide := connections.DeckReport{Reported: true, Rows: 2, Cols: 12, Reserved: []int{}, Touch: true}

	// 1. Single-corpse combat room on phone: Corpse has Long:false, opens to [Assess, Look at and assess every kill].
	_, _, ctxPhone := corpseTriggerFixture(t, 99651, upright, true, true, 1)
	lvPhone := openInteract(t, ctxPhone)
	var corpsePhone buttons.Button
	for _, it := range lvPhone.Items {
		if it.Label == "Corpse" {
			corpsePhone = it
		}
	}
	require.NotEmpty(t, corpsePhone.Id)
	require.False(t, corpsePhone.Long, "D30 suppresses Long on screen reader")
	subPhone := buttons.Open(ctxPhone, corpsePhone.Id, 2, false)
	require.False(t, subPhone.Reset)
	var foundTriggerBtn buttons.Button
	for _, it := range subPhone.Level.Items {
		if it.Aria == "Create trigger to look at and assess every kill" {
			foundTriggerBtn = it
		}
	}
	require.NotEmpty(t, foundTriggerBtn.Id, "D30 corpse trigger item must be in single-corpse combat actions")
	trRes := buttons.Press(ctxPhone, foundTriggerBtn.Id, false)
	require.True(t, trRes.OK)
	require.NotNil(t, trRes.Trigger)
	require.Equal(t, "corpse", trRes.Trigger.Source)

	// 2. Single-corpse combat room on wide deck: 2-item group flattens directly into Interact with both Assess and trigger item (A-011).
	_, _, ctxWide := corpseTriggerFixture(t, 99652, wide, true, true, 1)
	lvWide := openInteract(t, ctxWide)
	var wideTriggerBtn buttons.Button
	for _, it := range lvWide.Items {
		if it.Aria == "Create trigger to look at and assess every kill" {
			wideTriggerBtn = it
		}
	}
	require.NotEmpty(t, wideTriggerBtn.Id, "wide screen-reader Interact must expose the corpse trigger item")
	require.Equal(t, "corpse", buttons.Press(ctxWide, wideTriggerBtn.Id, false).Trigger.Source)

	// 3. Multi-corpse room on phone: Corpse pick level includes the D30 trigger item alongside corpses.
	_, _, ctxMulti := corpseTriggerFixture(t, 99653, upright, false, true, 2)
	lvMulti := openInteract(t, ctxMulti)
	var corpseMulti buttons.Button
	for _, it := range lvMulti.Items {
		if it.Label == "Corpse" {
			corpseMulti = it
		}
	}
	require.NotEmpty(t, corpseMulti.Id)
	subMulti := buttons.Open(ctxMulti, corpseMulti.Id, 2, false)
	require.False(t, subMulti.Reset)
	var multiTriggerBtn buttons.Button
	for _, it := range subMulti.Level.Items {
		if it.Aria == "Create trigger to look at and assess every kill" {
			multiTriggerBtn = it
		}
	}
	require.NotEmpty(t, multiTriggerBtn.Id, "D30 corpse trigger item must appear in multi-corpse pick list")
	require.Equal(t, "corpse", buttons.Press(ctxMulti, multiTriggerBtn.Id, false).Trigger.Source)
}
