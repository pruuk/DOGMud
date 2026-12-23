package gmcp

import (
	"encoding/json"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

func TestWhisperDeliveries_ReplyPrefixAndMute(t *testing.T) {
	whisperFixture(t)

	// Incoming whisper to Ana -> "whisper Kesh "; echo to Kesh -> "whisper Ana ".
	evt := events.Communication{SourceUserId: 9751, TargetUserId: 9752, CommType: `whisper`, Name: `Kesh`, Message: `hi`}
	got := map[int]string{}
	for _, d := range whisperDeliveries(evt, GMCPCommModule_Payload{Channel: `whisper`, Sender: `Kesh`, Source: `player`, Text: `hi`}) {
		got[d.UserId] = d.Payload.Reply
	}
	require.Equal(t, map[int]string{
		9752: `whisper Kesh `,
		9751: `whisper Ana `,
	}, got)

	// Muted Ana cannot reply to regular player Kesh, but CAN reply to staff.
	ana := users.GetByUserId(9752)
	kesh := users.GetByUserId(9751)
	ana.Muted = true
	gotMuted := map[int]string{}
	for _, d := range whisperDeliveries(evt, GMCPCommModule_Payload{Channel: `whisper`, Sender: `Kesh`, Source: `player`, Text: `hi`}) {
		gotMuted[d.UserId] = d.Payload.Reply
	}
	require.Equal(t, ``, gotMuted[9752], "muted player whispering non-staff gets no reply prefix")
	require.Equal(t, `whisper Ana `, gotMuted[9751], "unmuted sender echo still gets reply prefix")

	kesh.Role = users.RoleAdmin
	gotStaff := map[int]string{}
	for _, d := range whisperDeliveries(evt, GMCPCommModule_Payload{Channel: `whisper`, Sender: `Kesh`, Source: `player`, Text: `hi`}) {
		gotStaff[d.UserId] = d.Payload.Reply
	}
	require.Equal(t, `whisper Kesh `, gotStaff[9752], "muted player whispering staff gets reply prefix")

	// Mob whisper gets no reply prefix.
	mobEvt := events.Communication{SourceMobInstanceId: 741, TargetUserId: 9752, CommType: `whisper`, Name: `Crier`, Message: `psst`}
	for _, d := range whisperDeliveries(mobEvt, GMCPCommModule_Payload{Channel: `whisper`, Sender: `Crier`, Source: `mob`, Text: `psst`}) {
		require.Empty(t, d.Payload.Reply)
	}
}

func TestSayAndShoutDeliveries_ReplyPrefixSightSecrecyAndSelfEcho(t *testing.T) {
	// Clear sight (lamp=60): listener gets "say @Kesh ", speaker self-echo gets "say ".
	sayFixture(t, 60)
	gotSay := map[int]string{}
	for _, d := range sayDeliveries(keshSays(), GMCPCommModule_Payload{Channel: `say`, Sender: `Kesh`, Source: `player`}) {
		gotSay[d.UserId] = d.Payload.Reply
	}
	require.Equal(t, map[int]string{9741: `say `, 9742: `say @Kesh `}, gotSay)

	// Hidden speaker in lit room: listener gets no Reply (sight secrecy), speaker self-echo keeps "say ".
	hiddenEvt := keshSays()
	hiddenEvt.SpeakerHidden = true
	gotHidden := map[int]string{}
	for _, d := range sayDeliveries(hiddenEvt, GMCPCommModule_Payload{Channel: `say`, Sender: `Kesh`, Source: `player`}) {
		gotHidden[d.UserId] = d.Payload.Reply
	}
	require.Equal(t, map[int]string{9741: `say `, 9742: ``}, gotHidden)

	// Muted listener gets no Reply on say.
	ana := users.GetByUserId(9742)
	ana.Muted = true
	gotMuted := map[int]string{}
	for _, d := range sayDeliveries(keshSays(), GMCPCommModule_Payload{Channel: `say`, Sender: `Kesh`, Source: `player`}) {
		gotMuted[d.UserId] = d.Payload.Reply
	}
	require.Equal(t, map[int]string{9741: `say `, 9742: ``}, gotMuted)
	ana.Muted = false

	// Mob speaker gets no Reply.
	mobSay := events.Communication{SourceMobInstanceId: 741, CommType: `say`, Name: `Crier`, Message: `hear ye`}
	for _, d := range sayDeliveries(mobSay, GMCPCommModule_Payload{Channel: `say`, Sender: `Crier`, Source: `mob`}) {
		require.Empty(t, d.Payload.Reply)
	}

	// Dark room (lamp=0) and dim shapes (lamp=30): listener gets "", speaker keeps "say ".
	for _, lamp := range []int{0, 30} {
		sayFixture(t, lamp)
		gotDim := map[int]string{}
		for _, d := range sayDeliveries(keshSays(), GMCPCommModule_Payload{Channel: `say`, Sender: `Kesh`, Source: `player`}) {
			gotDim[d.UserId] = d.Payload.Reply
		}
		require.Equal(t, map[int]string{9741: `say `, 9742: ``}, gotDim, "lamp=%d", lamp)
	}

	// Shout delivery: same-room gets "shout @Kesh " / "shout " (never "say"), adjacent room gets "".
	zero := 0.0
	r1 := &rooms.Room{
		RoomId: 9760, Zone: "ShoutZone", SkyLight: &zero, Lamp: rooms.LampPtr(60),
		Exits: map[string]exit.RoomExit{"east": {RoomId: 9761}},
	}
	r2 := &rooms.Room{
		RoomId: 9761, Zone: "ShoutZone", SkyLight: &zero, Lamp: rooms.LampPtr(60),
		Exits: map[string]exit.RoomExit{"west": {RoomId: 9760}},
	}
	t.Cleanup(rooms.SeedRoomsForTest(
		map[int]*rooms.Room{9760: r1, 9761: r2},
		map[string]*rooms.ZoneConfig{"ShoutZone": {Name: "ShoutZone", RoomId: 9760, RoomIds: map[int]struct{}{9760: {}, 9761: {}}}},
	))
	s1 := users.NewTestUser(9761, "kesh", "Kesh", 97761)
	s2 := users.NewTestUser(9762, "ana", "Ana", 97762)
	s3 := users.NewTestUser(9763, "corin", "Corin", 97763)
	s1.Character.RoomId = 9760
	s2.Character.RoomId = 9760
	s3.Character.RoomId = 9761
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{9761: s1, 9762: s2, 9763: s3}))
	r1.AddPlayer(9761)
	r1.AddPlayer(9762)
	r2.AddPlayer(9763)

	shoutEvt := events.Communication{SourceUserId: 9761, CommType: `shout`, Name: `Kesh`, Message: `hello`}
	gotShout := map[int]string{}
	for _, d := range shoutDeliveries(shoutEvt, GMCPCommModule_Payload{Channel: `shout`, Sender: `Kesh`, Source: `player`}) {
		gotShout[d.UserId] = d.Payload.Reply
	}
	require.Equal(t, map[int]string{
		9761: `shout `,
		9762: `shout @Kesh `,
		9763: ``,
	}, gotShout)
}

func TestPublicDeliveries_PartyGlobalBroadcastAndJSON(t *testing.T) {
	kesh := users.NewTestUser(9771, "kesh", "Kesh", 97771)
	ana := users.NewTestUser(9772, "ana", "Ana", 97772)
	muted := users.NewTestUser(9773, "mira", "Mira", 97773)
	muted.Muted = true
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{9771: kesh, 9772: ana, 9773: muted}))
	ids := []int{9771, 9772, 9773}

	// Party allows muted players (matching internal/usercommands/party.go).
	partyEvt := events.Communication{SourceUserId: 9771, CommType: `party`, Name: `Kesh`, Message: `pull`}
	gotParty := map[int]string{}
	for _, d := range publicDeliveries(partyEvt, GMCPCommModule_Payload{Channel: `party`, Sender: `Kesh`, Source: `player`}, ids) {
		gotParty[d.UserId] = d.Payload.Reply
	}
	require.Equal(t, map[int]string{
		9771: `party say `,
		9772: `party say @Kesh `,
		9773: `party say @Kesh `,
	}, gotParty)

	// Global channels (chat, newbie, trade) mute-gate muted listeners.
	for _, ch := range []string{`chat`, `newbie`, `trade`} {
		ev := events.Communication{SourceUserId: 9771, CommType: ch, Name: `Kesh`, Message: `hi`}
		got := map[int]string{}
		for _, d := range publicDeliveries(ev, GMCPCommModule_Payload{Channel: ch, Sender: `Kesh`, Source: `player`}, ids) {
			got[d.UserId] = d.Payload.Reply
		}
		require.Equal(t, map[int]string{
			9771: ch + ` `,
			9772: ch + ` @Kesh `,
			9773: ``,
		}, got, "channel=%s", ch)
	}

	// Broadcast and non-player speakers never get Reply.
	bcEvt := events.Communication{SourceUserId: 9771, CommType: `broadcast`, Name: `Kesh`, Message: `tip`}
	for _, d := range publicDeliveries(bcEvt, GMCPCommModule_Payload{Channel: `broadcast`, Sender: `Kesh`}, ids) {
		require.Empty(t, d.Payload.Reply)
	}

	// JSON wire contract (BAR A-005): lowercase "reply" when set, omitted when empty.
	withReply, err := json.Marshal(GMCPCommModule_Payload{Channel: `whisper`, Sender: `Kesh`, Text: `hi`, Reply: `whisper Kesh `})
	require.NoError(t, err)
	require.Contains(t, string(withReply), `"reply":"whisper Kesh "`)

	withoutReply, err := json.Marshal(GMCPCommModule_Payload{Channel: `broadcast`, Sender: `System`, Text: `tip`})
	require.NoError(t, err)
	require.NotContains(t, string(withoutReply), `"reply"`)
}
