package buttons

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

type triggerProbeProvider struct {
	slot        string
	kind        string
	face        Face
	line        string
	longTrigger *users.UserTrigger
	level       func(*Context, Descriptor) (LevelFace, bool)
}

func (p triggerProbeProvider) Slot() string { return p.slot }
func (p triggerProbeProvider) Kind() string { return p.kind }
func (p triggerProbeProvider) Face(*Context) (Face, bool) {
	return p.face, true
}
func (p triggerProbeProvider) Line(*Context, bool) (string, bool) {
	return p.line, p.line != ``
}
func (p triggerProbeProvider) LongTrigger(*Context) (*users.UserTrigger, bool) {
	if p.longTrigger == nil {
		return nil, false
	}
	return p.longTrigger, true
}
func (p triggerProbeProvider) Level(ctx *Context, d Descriptor) (LevelFace, bool) {
	if p.level == nil {
		return LevelFace{}, false
	}
	return p.level(ctx, d)
}

func triggerTestFixture(t *testing.T, uid int, screenReader bool) (*users.UserRecord, *rooms.Room, *Context) {
	t.Helper()
	u := users.NewTestUser(uid, "triguser", "TrigUser", uint64(uid))
	r := &rooms.Room{RoomId: uid, Title: "Test Room"}
	t.Cleanup(func() { Forget(uid) })
	deck := connections.DeckReport{Reported: true, Rows: 5, Cols: 3, Reserved: []int{}, Touch: true}
	ctx := &Context{
		User:         u,
		Room:         r,
		Deck:         deck,
		State:        StateFree,
		ScreenReader: screenReader,
	}
	return u, r, ctx
}

func TestTriggerPress_LongTriggerProviderAndNoFallthrough(t *testing.T) {
	want := &users.UserTrigger{Source: "condition-ended", Key: "119", Name: "Renew Ward", ThenCmds: "cast ward", QueueMode: "back", Enabled: true}
	probe := triggerProbeProvider{
		slot:        CellShortcut2,
		kind:        `dropped-condition`,
		face:        Face{Key: "renew:119", Label: "Ward", Long: true, LongTrigger: true},
		line:        "cast ward",
		longTrigger: want,
	}
	t.Cleanup(RegisterForTest(probe))

	_, _, ctx := triggerTestFixture(t, 99501, false)
	top := BuildTop(ctx)
	var btn Button
	for _, b := range top.Top {
		if b.Label == "Ward" {
			btn = b
			break
		}
	}
	require.NotEmpty(t, btn.Id)
	require.True(t, btn.Long)

	// Tap runs Line.
	tap := Press(ctx, btn.Id, false)
	require.True(t, tap.OK)
	require.Equal(t, "cast ward", tap.Line)
	require.Nil(t, tap.Trigger)

	// Long press creates Trigger.
	lp := Press(ctx, btn.Id, true)
	require.True(t, lp.OK)
	require.Empty(t, lp.Line)
	require.Equal(t, want, lp.Trigger)

	// A-002: When LongTrigger returns (nil, false), Press MUST return OK:false
	// and NEVER fall through to p.Line.
	probeMiss := probe
	probeMiss.longTrigger = nil
	t.Cleanup(RegisterForTest(probeMiss))
	miss := Press(ctx, btn.Id, true)
	require.False(t, miss.OK, "failed LongTrigger must never fall through to Line")
	require.Empty(t, miss.Line)
	require.Nil(t, miss.Trigger)

	// A-006: Central D30 guard rejects long press when ctx.ScreenReader is true.
	_, _, srCtx := triggerTestFixture(t, 99502, true)
	srTop := BuildTop(srCtx)
	var srBtn Button
	for _, b := range srTop.Top {
		if b.Label == "Ward" {
			srBtn = b
			break
		}
	}
	require.NotEmpty(t, srBtn.Id)
	require.False(t, srBtn.Long, "wire Long suppressed when ScreenReader is true")
	srLong := Press(srCtx, srBtn.Id, true)
	require.False(t, srLong.OK, "central D30 guard must reject LongTrigger press on screen reader")
}

func TestTriggerPress_ItemLongTrigger_DirectTrigger_AndNoRollup(t *testing.T) {
	corpseTr := &users.UserTrigger{Source: "corpse", Name: "Look at and assess corpses", ThenCmds: "look $1;assess $1", QueueMode: "back", Enabled: true}
	probe := triggerProbeProvider{
		slot: RoleInteract,
		face: Face{Label: "Interact", Opens: true},
		level: func(_ *Context, d Descriptor) (LevelFace, bool) {
			if len(d.Path) == 0 {
				return LevelFace{Items: []Item{
					{Key: "corpse", Label: "Corpse", Opens: true, Sub: "corpse", Group: true, LongTrigger: corpseTr},
					{Key: "direct", Label: "Direct Trigger", Trigger: corpseTr},
				}}, true
			}
			if d.Path[0] == "corpse" {
				return LevelFace{Items: []Item{
					{Key: "assess", Label: "Assess", Line: "assess corpse!1"},
				}}, true
			}
			return LevelFace{}, false
		},
	}
	t.Cleanup(RegisterForTest(probe))

	_, _, ctx := triggerTestFixture(t, 99503, false)
	top := BuildTop(ctx)
	var interactId string
	for _, b := range top.Top {
		if b.Label == "Interact" {
			interactId = b.Id
		}
	}
	require.NotEmpty(t, interactId)

	// Non-screen-reader: Group with LongTrigger does NOT roll up to "Assess".
	res := Open(ctx, interactId, 1, false)
	require.False(t, res.Reset)
	var corpseBtn, directBtn Button
	for _, it := range res.Level.Items {
		if it.Label == "Corpse" {
			corpseBtn = it
		}
		if it.Label == "Direct Trigger" {
			directBtn = it
		}
	}
	require.NotEmpty(t, corpseBtn.Id, "Group item with LongTrigger must not roll up")
	require.True(t, corpseBtn.Opens)
	require.True(t, corpseBtn.Long)
	require.False(t, corpseBtn.LongOpens)

	// Long press on Corpse returns corpseTr; tap opens corpse level.
	lp := Press(ctx, corpseBtn.Id, true)
	require.True(t, lp.OK)
	require.Equal(t, corpseTr, lp.Trigger)

	opened := Open(ctx, corpseBtn.Id, 2, false)
	require.False(t, opened.Reset)
	require.Len(t, opened.Level.Items, 1)
	require.Equal(t, "Assess", opened.Level.Items[0].Label)

	// Tap on direct Trigger item returns corpseTr.
	res2 := Open(ctx, interactId, 3, false)
	for _, it := range res2.Level.Items {
		if it.Label == "Direct Trigger" {
			directBtn = it
		}
	}
	tapDirect := Press(ctx, directBtn.Id, false)
	require.True(t, tapDirect.OK)
	require.Equal(t, corpseTr, tapDirect.Trigger)
}

func TestCheckItem_TriggerGuards(t *testing.T) {
	tr := &users.UserTrigger{Source: "corpse", Name: "Corpse", ThenCmds: "look $1"}
	require.Error(t, checkItem(RoleInteract, Item{Label: "Bad", LongSub: "sub", LongTrigger: tr}))
	require.Error(t, checkItem(RoleInteract, Item{Label: "Bad2", Opens: true, Trigger: tr}))
	require.Error(t, checkItem(RoleInteract, Item{Label: "Bad3", Line: "look", Trigger: tr}))
	require.NoError(t, checkItem(RoleInteract, Item{Label: "Good", Opens: true, Sub: "corpse", LongTrigger: tr}))
	require.NoError(t, checkItem(RoleInteract, Item{Label: "Good2", Trigger: tr}))
}

func TestTriggerPress_WalkPreservesOpensLongTrigger(t *testing.T) {
	corpseTr := &users.UserTrigger{Source: "corpse", Name: "Look at and assess corpses", ThenCmds: "look $1;assess $1", QueueMode: "back", Enabled: true}
	probe := triggerProbeProvider{
		slot: RoleInteract,
		face: Face{Label: "Interact", Opens: true},
		level: func(_ *Context, d Descriptor) (LevelFace, bool) {
			if len(d.Path) == 0 {
				return LevelFace{Items: []Item{
					{Key: "corpse", Label: "Corpse", Opens: true, Sub: "corpse", Group: true, LongTrigger: corpseTr},
				}}, true
			}
			if d.Path[0] == "corpse" {
				return LevelFace{Items: []Item{
					{Key: "assess", Label: "Assess", Line: "assess corpse!1"},
				}}, true
			}
			return LevelFace{}, false
		},
	}
	t.Cleanup(RegisterForTest(probe))

	_, _, ctx := triggerTestFixture(t, 99504, false)
	var found bool
	Walk(ctx, func(v Visit) {
		if v.Level != nil && v.Button.Label == "Corpse" {
			found = true
			require.True(t, v.Button.Opens)
			require.True(t, v.Button.Long)
			require.False(t, v.Press(false).OK, "tap on an Opens item must remain empty")
			lp := v.Press(true)
			require.True(t, lp.OK, "Walk Visit.Press(true) must preserve Item.LongTrigger")
			require.Equal(t, corpseTr, lp.Trigger)
		}
	})
	require.True(t, found, "Walk must visit the Opens+LongTrigger Corpse item")
}

func TestTriggerPress_LoneGroupWithLongTrigger_SettleAndBack(t *testing.T) {
	corpseTr := &users.UserTrigger{Source: "corpse", Name: "Look at and assess corpses", ThenCmds: "look $1;assess $1", QueueMode: "back", Enabled: true}
	probe := triggerProbeProvider{
		slot: RoleInteract,
		face: Face{Label: "Interact", Opens: true},
		level: func(_ *Context, d Descriptor) (LevelFace, bool) {
			if len(d.Path) == 0 {
				return LevelFace{Items: []Item{
					{Key: "corpse", Label: "Corpse", Opens: true, Sub: "corpse", Group: true, LongTrigger: corpseTr},
				}}, true
			}
			if d.Path[0] == "corpse" {
				return LevelFace{Items: []Item{
					{Key: "assess", Label: "Assess", Line: "assess corpse!1"},
				}}, true
			}
			return LevelFace{}, false
		},
	}
	t.Cleanup(RegisterForTest(probe))

	_, _, ctx := triggerTestFixture(t, 99505, false)
	top := BuildTop(ctx)
	var interactId string
	for _, b := range top.Top {
		if b.Label == "Interact" {
			interactId = b.Id
		}
	}
	require.NotEmpty(t, interactId)

	// Open stops at the lone Group+LongTrigger button rather than settle-skipping it.
	l1 := Open(ctx, interactId, 1, false)
	require.False(t, l1.Reset)
	require.Len(t, l1.Level.Items, 1)
	require.Equal(t, "Corpse", l1.Level.Items[0].Label)
	require.True(t, l1.Level.Items[0].Long)

	// Tapping the Group button opens its child level with a non-nil Back button.
	l2 := Open(ctx.Fresh(), l1.Level.Items[0].Id, 2, false)
	require.False(t, l2.Reset)
	require.Len(t, l2.Level.Items, 1)
	require.Equal(t, "Assess", l2.Level.Items[0].Label)
	require.NotNil(t, l2.Level.Back, "Back must return to the visible lone Group+LongTrigger parent")

	// Back returns to the lone Group+LongTrigger level, and shapeViolations passes.
	back := Open(ctx.Fresh(), l2.Level.Back.Id, 3, false)
	require.False(t, back.Reset)
	require.Len(t, back.Level.Items, 1)
	require.Equal(t, "Corpse", back.Level.Items[0].Label)
	require.Empty(t, shapeViolations(ctx.Fresh()), "lone Group+LongTrigger must satisfy Guard 4 shapeViolations")
}
