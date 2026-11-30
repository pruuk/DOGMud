package actions

import (
	"fmt"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// labelsFixture is visibleFixture (room 9740: viewer 9742, Keshv 9743, Gate
// Guard 741, one Gate Guard corpse) with a second Gate Guard 742, a Rat 743
// and a second Gate Guard corpse.
func labelsFixture(t *testing.T, lamp int) (*users.UserRecord, *rooms.Room) {
	t.Helper()
	viewer, room := visibleFixture(t, lamp)
	for id, name := range map[int]string{742: "Gate Guard", 743: "Rat"} {
		m := &mobs.Mob{MobId: 1, InstanceId: id, Zone: "VisibleZone"}
		m.Character.Name = name
		mobs.SetInstanceForTest(id, m)
	}
	room.AddMob(742)
	room.AddMob(743)
	room.AddCorpse(rooms.Corpse{MobId: 1, Character: characters.Character{Name: "Gate Guard"}})
	return viewer, room
}

// D19, B8: twins get look's "#N", a unique name none, two corpses of one
// name their serial order.
func TestVisibleLabels_NumberTwinsAsLookDoes(t *testing.T) {
	viewer, room := labelsFixture(t, 60)
	require.Equal(t, messaging.SightFull, messaging.ParticipantSight(viewer.Character, room), "premise: clear sight")
	v := VisibleHere(viewer, room)
	labels := VisibleLabels(viewer, room, v)
	require.Equal(t, "Gate Guard #1", labels["#741"])
	require.Equal(t, "Gate Guard #2", labels["#742"])
	require.Equal(t, "Rat", labels["#743"])
	require.Equal(t, "Keshv", labels["@9743"])
	c0, c1 := room.Corpses[0].ShorthandId(), room.Corpses[1].ShorthandId()
	require.Regexp(t, ` #1$`, labels[c0])
	require.Regexp(t, ` #2$`, labels[c1])
}

// D19: a creature's label is look's own form of its name, title-cased as
// FormattedName.String renders a mob, numbered or not.
func TestVisibleLabels_TitleCaseAsLookDoes(t *testing.T) {
	viewer, room := labelsFixture(t, 60)
	mobs.GetInstance(743).Character.Name = "rat"
	mobs.GetInstance(741).Character.Name = "gate guard"
	mobs.GetInstance(742).Character.Name = "gate guard"
	labels := VisibleLabels(viewer, room, VisibleHere(viewer, room))
	require.Equal(t, "Rat", labels["#743"])
	require.Equal(t, "Gate Guard #1", labels["#741"])
	require.Equal(t, "Gate Guard #2", labels["#742"])
}

// D19: a hidden twin is not counted, so the guard the viewer sees is not
// numbered and its label does not reveal that a second one is here.
func TestVisibleLabels_AHiddenTwinIsNotCounted(t *testing.T) {
	viewer, room := labelsFixture(t, 60)
	concealForVisible(t, &mobs.GetInstance(742).Character)
	labels := VisibleLabels(viewer, room, VisibleHere(viewer, room))
	require.Equal(t, "Gate Guard", labels["#741"])
	require.NotContains(t, labels, "#742")
}

// B8 and the sight rule: at shapes no label names a creature or a player;
// each figure is "Figure #N" in aimFigures' order, the order `N.figure`
// aims by.
func TestVisibleLabels_ShapesNameNoOne(t *testing.T) {
	viewer, room := labelsFixture(t, 30)
	require.Equal(t, messaging.SightShapes, messaging.ParticipantSight(viewer.Character, room), "premise: shapes")
	labels := VisibleLabels(viewer, room, VisibleHere(viewer, room))
	figures := aimFigures(viewer.Character, viewer.UserId, room)
	require.Len(t, figures, 4, "premise: Keshv and three creatures")
	for i, ref := range figures {
		require.Equal(t, fmt.Sprintf("%s #%d", figureLabel, i+1), labels[ref], ref)
	}
	for ref, label := range labels {
		for _, name := range []string{"Gate Guard", "Keshv", "Rat"} {
			require.False(t, strings.Contains(label, name), "%s label %q names %s at shapes", ref, label, name)
		}
	}
}

// B7: aimFigures, and so VisibleHere, skips a mob listed here whose
// Character.RoomId is another room, as look's roster does.
func TestVisibleHere_SkipsAStaleListing(t *testing.T) {
	viewer, room := labelsFixture(t, 60)
	mobs.GetInstance(743).Character.RoomId = 9999
	_, here := VisibleHere(viewer, room).Find("#743")
	require.False(t, here, "a stale listing is not here")
}

// Review M8: one parse of a figure's ref.
func TestFigureRef(t *testing.T) {
	for _, c := range []struct {
		ref        string
		id         int
		player, ok bool
	}{
		{"#811", 811, false, true}, {"@2", 2, true, true},
		{"#0", 0, false, false}, {"#", 0, false, false}, {"corpse!3", 0, false, false}, {"#x1", 0, false, false},
	} {
		id, player, ok := FigureRef(c.ref)
		require.Equal(t, []any{c.id, c.player, c.ok}, []any{id, player, ok}, c.ref)
	}
}
