package users

import (
	"golang.org/x/crypto/bcrypt"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/state/awareness"
	"github.com/GoMudEngine/GoMud/internal/state/combatphase"
	"github.com/GoMudEngine/GoMud/internal/state/position"
	"github.com/GoMudEngine/GoMud/internal/stats"
)

// testPasswordHash is a bcrypt hash of "testpassword" at MinCost for speed.
// Pre-generated once at package init so NewTestUser doesn't pay bcrypt cost
// per call.
var testPasswordHash string

func init() {
	hash, err := bcrypt.GenerateFromPassword([]byte("testpassword"), bcrypt.MinCost)
	if err != nil {
		panic("test_helpers: failed to generate test password hash: " + err.Error())
	}
	testPasswordHash = string(hash)
}

// CaptureTextMaskForTest replaces the TEXTMASK send seams: every connection
// counts as a websocket (or none, when websocket is false) and the frames
// sent are appended to the returned slice. Call the returned func to restore.
func CaptureTextMaskForTest(websocket bool) (sent *[]string, restore func()) {
	frames := []string{}
	oldWS, oldSend := textMaskIsWebsocket, textMaskSend
	textMaskIsWebsocket = func(connections.ConnectionId) bool { return websocket }
	textMaskSend = func(b []byte, _ ...connections.ConnectionId) { frames = append(frames, string(b)) }
	return &frames, func() { textMaskIsWebsocket, textMaskSend = oldWS, oldSend }
}

// CountSpentPasswordChecksForTest counts SpendPasswordCheck calls until the
// returned restore func runs. Read the count after the code under test has
// returned; the counter is not synchronised.
func CountSpentPasswordChecksForTest() (count *int, restore func()) {
	n := 0
	prev := passwordCheckSpent
	passwordCheckSpent = func() { n++ }
	return &n, func() { passwordCheckSpent = prev }
}

// SeedUsersForTest replaces the global userManager with a fresh instance
// populated from the supplied map and returns a cleanup function.
// Intended for cross-package integration tests (hooks, commands).
func SeedUsersForTest(testUsers map[int]*UserRecord) func() {
	origManager := userManager

	mgr := newUserManager()

	for _, u := range testUsers {
		mgr.Users[u.UserId] = u
		mgr.Usernames[u.Username] = u.UserId
		connId := u.ConnectionId()
		if connId > 0 {
			mgr.Connections[connId] = u.UserId
			mgr.UserConnections[u.UserId] = connId
		}
		if u.isZombie {
			mgr.ZombieConnections[connId] = 100
		}
	}

	userManager = mgr

	return func() {
		userManager = origManager
	}
}

// NewTestUser creates a UserRecord suitable for testing. The character will
// have basic defaults (name, health, stamina, conviction pools set).
func NewTestUser(userId int, username string, charName string, connId uint64) *UserRecord {
	ch := &characters.Character{
		Name:       charName,
		RoomId:     1,
		Health:     100,
		Stamina:    100,
		Conditions: conditions.New(),
		Cooldowns:  map[string]int{},
		Awareness:  awareness.NewMachine(),
		Position:   position.NewMachine(),
		// U12c-2: the combat phase machine is no longer optional for a
		// fixture. It was already the source of truth for "am I fighting and
		// who"; it now also holds the actor's round budget, which used to live
		// on the Aggro struct and needed no machine. A fixture without one
		// silently drops every round-budget write and the test measures
		// nothing.
		CombatPhase: combatphase.NewMachine(),
	}
	ch.HealthMax.Value = 100
	ch.StaminaMax.Value = 100
	ch.ConvictionMax.Value = 50
	ch.Conviction = 50
	// Each stat is 100 from its base, as a real character's comes from its
	// base, so a rebuild (a stat gain's Validate -> RecalculateStats) leaves
	// it at 100. Setting only ValueAdj left the base at 0, and a lucky
	// use-based gain dropped every stat to 0 mid-test (#1014).
	for _, s := range []*stats.StatInfo{
		&ch.Stats.Strength, &ch.Stats.Dexterity, &ch.Stats.Perception,
		&ch.Stats.Vitality, &ch.Stats.Willpower, &ch.Stats.Charisma,
	} {
		s.Base = 100
		s.Recalculate()
	}

	// Mirror the production LoadUser path: seed the Character's
	// userId back-reference so Character.GetUserId() returns the
	// fixture's UserId. Without this, FSM partner-ref builders and
	// other call sites see a zero ActorRef for test players.
	ch.SetUserId(userId)

	return &UserRecord{
		UserId:       userId,
		Username:     username,
		Role:         RoleUser,
		Password:     testPasswordHash, // bcrypt hash — prevents HasPlaintextPassword gate
		Character:    ch,
		connectionId: connId,
	}
}
