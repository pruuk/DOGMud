package gmcp

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// #1040: server-authored NPC speech delivered via GMCP Comm.Channel must
// resolve <touch>/<typed> per recipient before stripping ANSI tags (otherwise
// ansitags chews <touch>/<typed> into "ouch>"/"yped>"). Player-authored speech
// must never resolve touch/typed tags.
func TestComm_MobSpeechResolvesTouchCopyPerRecipient(t *testing.T) {
	const roomId = 9781
	r := &rooms.Room{RoomId: roomId, Zone: `TouchCommZone`, Title: `Antechamber`}
	t.Cleanup(rooms.SeedRoomsForTest(
		map[int]*rooms.Room{roomId: r},
		map[string]*rooms.ZoneConfig{`TouchCommZone`: {Name: `TouchCommZone`, RoomId: roomId, RoomIds: map[int]struct{}{roomId: {}}}},
	))

	touchCD := connections.Add(nil, nil)
	deskCD := connections.Add(nil, nil)
	t.Cleanup(func() {
		connections.Remove(touchCD.ConnectionId())
		connections.Remove(deskCD.ConnectionId())
	})
	connections.OverwriteClientSettings(touchCD.ConnectionId(), connections.ClientSettings{
		Deck: connections.DeckReport{Reported: true, Rows: 2, Cols: 6, Touch: true},
	})
	connections.OverwriteClientSettings(deskCD.ConnectionId(), connections.ClientSettings{
		Deck: connections.DeckReport{Reported: true, Touch: false},
	})

	touchUser := users.NewTestUser(9781, `touchy`, `Touchy`, touchCD.ConnectionId())
	deskUser := users.NewTestUser(9782, `desky`, `Desky`, deskCD.ConnectionId())
	touchUser.Character.RoomId = roomId
	deskUser.Character.RoomId = roomId
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{9781: touchUser, 9782: deskUser}))
	r.AddPlayer(9781)
	r.AddPlayer(9782)

	mob := &mobs.Mob{InstanceId: 97810}
	mob.Character.Name = `Dewey`
	mob.Character.RoomId = roomId
	mobs.SetInstanceForTest(mob.InstanceId, mob)
	t.Cleanup(func() { mobs.SetInstanceForTest(mob.InstanceId, nil) })

	events.DrainQueuedByTypeForTest(`GMCPOut`)
	t.Cleanup(func() { events.DrainQueuedByTypeForTest(`GMCPOut`) })

	g := &GMCPCommModule{}
	msg := `Looking is the first skill. <touch>Tap Interact > Look</touch><typed>Type <ansi fg="command">look</ansi></typed> in any room.`
	g.onComm(events.Communication{
		SourceMobInstanceId: mob.InstanceId,
		CommType:            `say`,
		Name:                `Dewey`,
		Message:             msg,
	})

	got := map[int]string{}
	for _, e := range events.DrainQueuedByTypeForTest(`GMCPOut`) {
		out := e.(GMCPOut)
		if out.Module == `Comm.Channel` {
			got[out.UserId] = out.Payload.(GMCPCommModule_Payload).Text
		}
	}
	require.Equal(t, `Looking is the first skill. Tap Interact > Look in any room.`, got[9781])
	require.Equal(t, `Looking is the first skill. Type look in any room.`, got[9782])
}
