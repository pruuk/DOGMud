package users

import (
	"github.com/GoMudEngine/GoMud/internal/state/combatphase"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func TestMain(m *testing.M) {
	// Initialize logger to avoid nil pointer panics in functions that log
	mudlog.SetupLogger(nil, "", "", false)
	os.Exit(m.Run())
}

// seedRegistry replaces the global userManager singleton with test data.
// Call the returned cleanup function (or use defer) to restore the original.
func seedRegistry() func() {
	origManager := userManager

	mgr := newUserManager()

	// User 1: normal active user
	u1 := &UserRecord{
		UserId:   1,
		Username: "alice",
		Role:     RoleUser,
		Character: &characters.Character{
			Name: "Aliceia",
		},
		connectionId: 1001,
	}

	// User 2: another active user
	u2 := &UserRecord{
		UserId:   2,
		Username: "bob",
		Role:     RoleUser,
		Character: &characters.Character{
			Name: "Bobrick",
		},
		connectionId: 1002,
	}

	// User 3: zombie user
	u3 := &UserRecord{
		UserId:   3,
		Username: "charlie",
		Role:     RoleUser,
		Character: &characters.Character{
			Name: "Charlton",
		},
		connectionId: 1003,
		isZombie:     true,
	}

	// Populate all maps
	mgr.Users[1] = u1
	mgr.Users[2] = u2
	mgr.Users[3] = u3

	mgr.Usernames["alice"] = 1
	mgr.Usernames["bob"] = 2
	mgr.Usernames["charlie"] = 3

	mgr.Connections[1001] = 1
	mgr.Connections[1002] = 2
	mgr.Connections[1003] = 3

	mgr.UserConnections[1] = 1001
	mgr.UserConnections[2] = 1002
	mgr.UserConnections[3] = 1003

	mgr.ZombieConnections[1003] = 100 // zombie since turn 100

	userManager = mgr

	return func() {
		userManager = origManager
	}
}

// ─── GetByUserId ────────────────────────────────────────────────────────────

func TestGetByUserId(t *testing.T) {
	cleanup := seedRegistry()
	defer cleanup()

	t.Run("found", func(t *testing.T) {
		u := GetByUserId(1)
		assert.NotNil(t, u)
		assert.Equal(t, "alice", u.Username)
	})

	t.Run("not found", func(t *testing.T) {
		u := GetByUserId(999)
		assert.Nil(t, u)
	})
}

// ─── GetByCharacterName ────────────────────────────────────────────────────

func TestGetByCharacterName(t *testing.T) {
	cleanup := seedRegistry()
	defer cleanup()

	t.Run("exact match", func(t *testing.T) {
		u := GetByCharacterName("Aliceia")
		assert.NotNil(t, u)
		assert.Equal(t, 1, u.UserId)
	})

	t.Run("case insensitive", func(t *testing.T) {
		u := GetByCharacterName("aliceia")
		assert.NotNil(t, u)
		assert.Equal(t, 1, u.UserId)
	})

	t.Run("prefix match", func(t *testing.T) {
		u := GetByCharacterName("Bob")
		assert.NotNil(t, u)
		assert.Equal(t, 2, u.UserId)
	})

	t.Run("no match", func(t *testing.T) {
		u := GetByCharacterName("Zzzzz")
		assert.Nil(t, u)
	})
}

// ─── GetByConnectionId ─────────────────────────────────────────────────────

func TestGetByConnectionId(t *testing.T) {
	cleanup := seedRegistry()
	defer cleanup()

	t.Run("found", func(t *testing.T) {
		u := GetByConnectionId(1001)
		assert.NotNil(t, u)
		assert.Equal(t, "alice", u.Username)
	})

	t.Run("not found", func(t *testing.T) {
		u := GetByConnectionId(9999)
		assert.Nil(t, u)
	})
}

// ─── GetAllActiveUsers ─────────────────────────────────────────────────────

func TestGetAllActiveUsers(t *testing.T) {
	cleanup := seedRegistry()
	defer cleanup()

	active := GetAllActiveUsers()
	// Should return 2 (alice and bob), not charlie (zombie)
	assert.Len(t, active, 2)

	names := []string{}
	for _, u := range active {
		names = append(names, u.Username)
	}
	assert.Contains(t, names, "alice")
	assert.Contains(t, names, "bob")
	assert.NotContains(t, names, "charlie")
}

// ─── GetOnlineUserIds ──────────────────────────────────────────────────────

func TestGetOnlineUserIds(t *testing.T) {
	cleanup := seedRegistry()
	defer cleanup()

	ids := GetOnlineUserIds()
	assert.Len(t, ids, 3) // all users including zombies
	assert.Contains(t, ids, 1)
	assert.Contains(t, ids, 2)
	assert.Contains(t, ids, 3)
}

// ─── GetConnectionId / GetConnectionIds ────────────────────────────────────

func TestGetConnectionId(t *testing.T) {
	cleanup := seedRegistry()
	defer cleanup()

	t.Run("found", func(t *testing.T) {
		connId := GetConnectionId(1)
		assert.Equal(t, connections.ConnectionId(1001), connId)
	})

	t.Run("not found returns 0", func(t *testing.T) {
		connId := GetConnectionId(999)
		assert.Equal(t, connections.ConnectionId(0), connId)
	})
}

func TestGetConnectionIds(t *testing.T) {
	cleanup := seedRegistry()
	defer cleanup()

	t.Run("multiple users", func(t *testing.T) {
		ids := GetConnectionIds([]int{1, 2})
		assert.Len(t, ids, 2)
		assert.Contains(t, ids, connections.ConnectionId(1001))
		assert.Contains(t, ids, connections.ConnectionId(1002))
	})

	t.Run("includes unknown user", func(t *testing.T) {
		ids := GetConnectionIds([]int{1, 999})
		assert.Len(t, ids, 1) // only user 1 found
	})

	t.Run("empty input", func(t *testing.T) {
		ids := GetConnectionIds([]int{})
		assert.Len(t, ids, 0)
	})
}

// ─── Zombie Management ────────────────────────────────────────────────────

func TestIsZombieConnection(t *testing.T) {
	cleanup := seedRegistry()
	defer cleanup()

	t.Run("zombie connection", func(t *testing.T) {
		assert.True(t, IsZombieConnection(1003))
	})

	t.Run("non-zombie connection", func(t *testing.T) {
		assert.False(t, IsZombieConnection(1001))
	})

	t.Run("unknown connection", func(t *testing.T) {
		assert.False(t, IsZombieConnection(9999))
	})
}

func TestRemoveZombieConnection(t *testing.T) {
	cleanup := seedRegistry()
	defer cleanup()

	assert.True(t, IsZombieConnection(1003))
	RemoveZombieConnection(1003)
	assert.False(t, IsZombieConnection(1003))

	// Removing nonexistent is safe
	RemoveZombieConnection(9999)
}

func TestGetExpiredZombies(t *testing.T) {
	cleanup := seedRegistry()
	defer cleanup()

	t.Run("no expired before turn", func(t *testing.T) {
		expired := GetExpiredZombies(50) // zombie at turn 100 > 50
		assert.Len(t, expired, 0)
	})

	t.Run("expired after turn", func(t *testing.T) {
		expired := GetExpiredZombies(200) // zombie at turn 100 < 200
		assert.Len(t, expired, 1)
		assert.Contains(t, expired, 3) // charlie
	})

	t.Run("exact turn not expired", func(t *testing.T) {
		expired := GetExpiredZombies(100) // zombie at turn 100 == 100, not < 100
		assert.Len(t, expired, 0)
	})
}

func TestSetZombieUser(t *testing.T) {
	cleanup := seedRegistry()
	defer cleanup()

	// User 1 is not a zombie
	assert.False(t, IsZombieConnection(1001))

	SetZombieUser(1)

	// Now user 1's connection should be in zombie connections
	assert.True(t, IsZombieConnection(1001))
}

func TestRemoveZombieUser(t *testing.T) {
	cleanup := seedRegistry()
	defer cleanup()

	// Charlie is zombie
	assert.True(t, IsZombieConnection(1003))

	RemoveZombieUser(3)

	assert.False(t, IsZombieConnection(1003))
}

// ─── LogOutUserByConnectionId ──────────────────────────────────────────────

func TestLogOutUserByConnectionId(t *testing.T) {
	cleanup := seedRegistry()
	defer cleanup()

	t.Run("successful logout", func(t *testing.T) {
		// Verify alice exists first
		assert.NotNil(t, GetByConnectionId(1001))

		err := LogOutUserByConnectionId(1001)
		assert.NoError(t, err)

		// Should be removed from all maps
		assert.Nil(t, GetByUserId(1))
		assert.Nil(t, GetByConnectionId(1001))
	})

	t.Run("unknown connection returns error", func(t *testing.T) {
		err := LogOutUserByConnectionId(9999)
		assert.Error(t, err)
	})
}

// ─── LoginUser ─────────────────────────────────────────────────────────────

func TestLoginUser(t *testing.T) {
	cleanup := seedRegistry()
	defer cleanup()

	t.Run("fresh login", func(t *testing.T) {
		newUser := &UserRecord{
			UserId:   10,
			Username: "dave",
			Role:     RoleUser,
			Character: &characters.Character{
				Name: "Daveth",
			},
		}

		result, msg, err := LoginUser(newUser, 2000)
		assert.NoError(t, err)
		assert.Equal(t, "", msg)
		assert.NotNil(t, result)
		assert.Equal(t, "dave", result.Username)

		// Should be in all maps now
		assert.NotNil(t, GetByUserId(10))
		assert.NotNil(t, GetByConnectionId(2000))
	})

	t.Run("double login returns error", func(t *testing.T) {
		// alice is already logged in
		dupeUser := &UserRecord{
			UserId:   1,
			Username: "alice",
			Role:     RoleUser,
			Character: &characters.Character{
				Name: "Aliceia",
			},
		}

		result, msg, err := LoginUser(dupeUser, 3000)
		assert.Error(t, err)
		assert.Nil(t, result)
		assert.Contains(t, msg, "already logged in")
	})

	t.Run("zombie reconnect", func(t *testing.T) {
		// Charlie is a zombie
		reconnectUser := &UserRecord{
			UserId:   3,
			Username: "charlie",
			Role:     RoleUser,
			Character: &characters.Character{
				Name: "Charlton",
			},
		}

		result, msg, err := LoginUser(reconnectUser, 4000)
		assert.NoError(t, err)
		assert.Contains(t, msg, "Reconnecting")
		assert.NotNil(t, result)
		assert.Equal(t, "charlie", result.Username)

		// Old zombie connection should be cleaned up
		assert.False(t, IsZombieConnection(1003))

		// New connection should be active
		assert.NotNil(t, GetByConnectionId(4000))
	})
}

// TestLoginUser_WaitsForWorldLock pins the #911 fix. LoginUser runs on the
// connection goroutine and, on a reconnect, writes the live user MainWorker
// reads every round (connection id, idle round, event log, charm list). It
// must hold util.LockMud for those writes, so while MainWorker holds the
// lock a reconnect waits and the live user is untouched.
func TestLoginUser_WaitsForWorldLock(t *testing.T) {
	cleanup := seedRegistry()
	defer cleanup()

	live := GetByUserId(3) // charlie, link-dead on connection 1003
	require.NotNil(t, live)
	eventsBefore := len(live.EventLog)

	util.LockMud() // stands in for MainWorker's round
	locked := true
	defer func() {
		if locked {
			util.UnlockMud()
		}
	}()

	done := make(chan *UserRecord, 1)
	go func() {
		u, _, _ := LoginUser(&UserRecord{
			UserId:    3,
			Username:  "charlie",
			Role:      RoleUser,
			Character: &characters.Character{Name: "Charlton"},
		}, 4000)
		done <- u
	}()

	select {
	case <-done:
		t.Fatal("LoginUser finished a reconnect while the world lock was held: it writes the live user without util.LockMud")
	case <-time.After(200 * time.Millisecond):
	}
	assert.Equal(t, uint64(1003), live.ConnectionId(),
		"the live user's connection id changed while the world lock was held")
	assert.Equal(t, eventsBefore, len(live.EventLog),
		"the live user's event log grew while the world lock was held")

	util.UnlockMud()
	locked = false

	select {
	case u := <-done:
		require.Same(t, live, u, "a reconnect continues the live user")
		assert.Equal(t, uint64(4000), u.ConnectionId())
		assert.Len(t, live.EventLog, eventsBefore+1, "the reconnect logs once, after the lock is released")
	case <-time.After(5 * time.Second):
		t.Fatal("LoginUser did not finish after the world lock was released")
	}
}

// ─── UserRecord Methods ────────────────────────────────────────────────────

func TestUserRecord_TempData(t *testing.T) {
	u := &UserRecord{}

	t.Run("get from nil store returns nil", func(t *testing.T) {
		assert.Nil(t, u.GetTempData("key"))
	})

	t.Run("set and get", func(t *testing.T) {
		u.SetTempData("key", "value")
		assert.Equal(t, "value", u.GetTempData("key"))
	})

	t.Run("missing key returns nil", func(t *testing.T) {
		assert.Nil(t, u.GetTempData("missing"))
	})

	t.Run("delete by nil", func(t *testing.T) {
		u.SetTempData("key", nil)
		assert.Nil(t, u.GetTempData("key"))
	})

	t.Run("multiple keys", func(t *testing.T) {
		u.SetTempData("a", 1)
		u.SetTempData("b", "two")
		assert.Equal(t, 1, u.GetTempData("a"))
		assert.Equal(t, "two", u.GetTempData("b"))
	})
}

// Catches implementing take as GetTempData followed by SetTempData(nil): two
// concurrent/reentrant consumers could both observe the same admission.
func TestUserRecord_TakeTempDataConsumesAtomically(t *testing.T) {
	u := &UserRecord{}
	u.SetTempData("single-use", "admission")

	const consumers = 32
	start := make(chan struct{})
	results := make(chan any, consumers)
	var wg sync.WaitGroup
	for range consumers {
		wg.Go(func() {
			<-start
			results <- u.TakeTempData("single-use")
		})
	}
	close(start)
	wg.Wait()
	close(results)

	consumed := 0
	missing := 0
	for result := range results {
		switch result {
		case "admission":
			consumed++
		case nil:
			missing++
		default:
			t.Fatalf("unexpected take result %#v", result)
		}
	}
	if consumed != 1 || missing != consumers-1 {
		t.Fatalf("atomic takes returned consumed=%d missing=%d, want 1 and %d", consumed, missing, consumers-1)
	}
	if got := u.GetTempData("single-use"); got != nil {
		t.Fatalf("value remained after atomic take: %#v", got)
	}
}

func TestUserRecord_ConfigOption(t *testing.T) {
	u := &UserRecord{}

	t.Run("get from nil store returns nil", func(t *testing.T) {
		assert.Nil(t, u.GetConfigOption("key"))
	})

	t.Run("set and get", func(t *testing.T) {
		u.SetConfigOption("color", "red")
		assert.Equal(t, "red", u.GetConfigOption("color"))
	})

	t.Run("delete by nil", func(t *testing.T) {
		u.SetConfigOption("color", nil)
		assert.Nil(t, u.GetConfigOption("color"))
	})
}

func TestUserRecord_ShorthandId(t *testing.T) {
	u := &UserRecord{UserId: 42}
	assert.Equal(t, "@42", u.ShorthandId())
}

func TestUserRecord_LastInputRound(t *testing.T) {
	u := &UserRecord{}
	u.SetLastInputRound(100)
	assert.Equal(t, uint64(100), u.GetLastInputRound())
}

func TestUserRecord_HasShop(t *testing.T) {
	t.Run("no shop", func(t *testing.T) {
		u := &UserRecord{Character: &characters.Character{}}
		assert.False(t, u.HasShop())
	})

	t.Run("has shop", func(t *testing.T) {
		u := &UserRecord{Character: &characters.Character{
			Shop: characters.Shop{{ItemId: 1, Price: 10, Quantity: 5}},
		}}
		assert.True(t, u.HasShop())
	})
}

func TestUserRecord_InputBlocking(t *testing.T) {
	u := &UserRecord{}
	assert.False(t, u.InputBlocked())

	u.BlockInput()
	assert.True(t, u.InputBlocked())

	u.UnblockInput()
	assert.False(t, u.InputBlocked())
}

func TestUserRecord_UnsentText(t *testing.T) {
	u := &UserRecord{}

	u.SetUnsentText("hello", "world")
	unsent, suggest := u.GetUnsentText()
	assert.Equal(t, "hello", unsent)
	assert.Equal(t, "world", suggest)

	u.SetUnsentText("", "")
	unsent, suggest = u.GetUnsentText()
	assert.Equal(t, "", unsent)
	assert.Equal(t, "", suggest)
}

func TestUserRecord_ConnectionId(t *testing.T) {
	u := &UserRecord{connectionId: 12345}
	assert.Equal(t, uint64(12345), u.ConnectionId())
}

func TestUserRecord_GetConnectTime(t *testing.T) {
	u := &UserRecord{}
	// Default zero time
	assert.True(t, u.GetConnectTime().IsZero())
}

func TestUserRecord_RoundTick(t *testing.T) {
	u := &UserRecord{}
	// Should not panic (empty implementation)
	u.RoundTick()
}

func TestUserRecord_ReplaceCharacter(t *testing.T) {
	u := &UserRecord{Character: &characters.Character{Name: "Old"}}
	newChar := &characters.Character{Name: "New"}
	u.ReplaceCharacter(newChar)
	assert.Equal(t, "New", u.Character.Name)
}

func TestUserRecord_DidTip(t *testing.T) {
	u := &UserRecord{}

	t.Run("nil tips returns false", func(t *testing.T) {
		assert.False(t, u.DidTip("welcome"))
	})

	t.Run("set tip complete", func(t *testing.T) {
		u.DidTip("welcome", true)
		assert.True(t, u.DidTip("welcome"))
	})

	t.Run("unset tip", func(t *testing.T) {
		u.DidTip("welcome", false)
		assert.False(t, u.DidTip("welcome"))
	})
}

func TestUserRecord_HasRolePermission(t *testing.T) {
	t.Run("admin has all permissions", func(t *testing.T) {
		u := &UserRecord{
			Role:      RoleAdmin,
			Character: &characters.Character{},
		}
		assert.True(t, u.HasRolePermission("anything"))
	})

	t.Run("user has no custom permissions", func(t *testing.T) {
		u := &UserRecord{
			Role:      RoleUser,
			Character: &characters.Character{},
		}
		assert.False(t, u.HasRolePermission("room.info"))
	})
}

func TestUserRecord_TempName(t *testing.T) {
	u := &UserRecord{Username: "testuser"}
	name := u.TempName()
	assert.Contains(t, name, "nameless-")
	// Should be deterministic
	assert.Equal(t, name, u.TempName())
}

func TestUserRecord_PasswordMatches(t *testing.T) {
	// Set bcrypt hash directly (bypasses config-dependent SetPassword validation)
	bcryptHash, _ := bcrypt.GenerateFromPassword([]byte("testpass123"), bcrypt.DefaultCost)
	u := &UserRecord{Password: string(bcryptHash)}

	t.Run("bcrypt match", func(t *testing.T) {
		assert.True(t, u.PasswordMatches("testpass123"))
	})

	t.Run("wrong password", func(t *testing.T) {
		assert.False(t, u.PasswordMatches("wrong"))
	})

	t.Run("plaintext password matches (so user can be forced to change it)", func(t *testing.T) {
		u2 := &UserRecord{Password: "plaintext123"}
		assert.True(t, u2.PasswordMatches("plaintext123"))
	})

	t.Run("sha256 migration", func(t *testing.T) {
		// Simulate old SHA256-hashed password
		u3 := &UserRecord{Password: util.Hash("oldpass")}
		assert.True(t, u3.PasswordMatches("oldpass"))
		// After migration, password should be bcrypt
		assert.True(t, strings.HasPrefix(u3.Password, "$2a$"))
	})
}

func TestUserRecord_AddCommandAlias(t *testing.T) {
	u := &UserRecord{}

	t.Run("add alias", func(t *testing.T) {
		added, deleted := u.AddCommandAlias("n", "north")
		assert.Equal(t, "n", added)
		assert.Equal(t, "", deleted)
	})

	t.Run("alias keyword rejected", func(t *testing.T) {
		added, deleted := u.AddCommandAlias("alias", "something")
		assert.Equal(t, "", added)
		assert.Equal(t, "", deleted)
	})

	t.Run("delete alias with empty output", func(t *testing.T) {
		added, deleted := u.AddCommandAlias("n", "")
		assert.Equal(t, "", added)
		assert.Equal(t, "n", deleted)
	})

	t.Run("long input truncated", func(t *testing.T) {
		longInput := "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyz"
		added, _ := u.AddCommandAlias(longInput, "short")
		assert.Len(t, added, 64)
	})
}

func TestUserRecord_TryCommandAlias(t *testing.T) {
	t.Run("nil aliases returns input", func(t *testing.T) {
		u := &UserRecord{}
		assert.Equal(t, "north", u.TryCommandAlias("north"))
	})

	t.Run("alias found", func(t *testing.T) {
		u := &UserRecord{Aliases: map[string]string{"n": "north"}}
		assert.Equal(t, "north", u.TryCommandAlias("n"))
	})

	t.Run("no match returns input", func(t *testing.T) {
		u := &UserRecord{Aliases: map[string]string{"n": "north"}}
		assert.Equal(t, "south", u.TryCommandAlias("south"))
	})
}

// ─── Storage ───────────────────────────────────────────────────────────────

// registerTestSpec is a test helper that installs a minimal ItemSpec into the
// global items registry so that GetSpec() calls resolve correctly.
func registerTestSpec(id int, typ items.ItemType, isComponent bool) {
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:      id,
		Name:        strconv.Itoa(id),
		Type:        typ,
		IsComponent: isComponent,
		Value:       10,
	})
}

func TestStorage_GetItems(t *testing.T) {
	// New shape: items live in Slots.
	s := &Storage{
		Slots: []StorageSlot{
			{Item: items.Item{ItemId: 1}, Count: 1},
			{Item: items.Item{ItemId: 2}, Count: 1},
		},
	}
	got := s.GetItems()
	assert.Len(t, got, 2)
}

func TestStorage_GetItems_ExpandsCount(t *testing.T) {
	registerTestSpec(10, items.Object, true) // component — stackable
	s := &Storage{}
	s.AddItem(items.Item{ItemId: 10})
	s.AddItem(items.Item{ItemId: 10})
	s.AddItem(items.Item{ItemId: 10})
	assert.Equal(t, 1, s.SlotCount(), "three identical components should fold into one slot")
	got := s.GetItems()
	assert.Len(t, got, 3, "GetItems should expand the stack to 3 individual items")
}

func TestStorage_AddItem(t *testing.T) {
	registerTestSpec(1, items.Weapon, false) // non-stackable
	registerTestSpec(2, items.Object, true)  // component — stackable

	t.Run("add valid non-stackable item", func(t *testing.T) {
		s := &Storage{}
		ok := s.AddItem(items.Item{ItemId: 1})
		assert.True(t, ok)
		assert.Equal(t, 1, s.SlotCount())
	})

	t.Run("reject zero item", func(t *testing.T) {
		s := &Storage{}
		ok := s.AddItem(items.Item{ItemId: 0})
		assert.False(t, ok)
	})

	t.Run("reject negative item", func(t *testing.T) {
		s := &Storage{}
		ok := s.AddItem(items.Item{ItemId: -1})
		assert.False(t, ok)
	})

	t.Run("stackable components fold into one slot", func(t *testing.T) {
		s := &Storage{}
		s.AddItem(items.Item{ItemId: 2})
		s.AddItem(items.Item{ItemId: 2})
		assert.Equal(t, 1, s.SlotCount())
		assert.Equal(t, 2, s.Slots[0].Count)
	})

	t.Run("non-stackable weapon never folds", func(t *testing.T) {
		s := &Storage{}
		s.AddItem(items.Item{ItemId: 1})
		s.AddItem(items.Item{ItemId: 1})
		assert.Equal(t, 2, s.SlotCount())
	})
}

func TestStorage_TakeOne(t *testing.T) {
	registerTestSpec(1, items.Weapon, false) // non-stackable
	registerTestSpec(3, items.Object, true)  // stackable component

	uuid1 := [16]byte{1}

	t.Run("remove existing non-stackable by UUID", func(t *testing.T) {
		s := &Storage{
			Slots: []StorageSlot{{Item: items.Item{ItemId: 1, UUID: uuid1}, Count: 1}},
		}
		_, _, ok := s.TakeOne(items.Item{ItemId: 1, UUID: uuid1})
		assert.True(t, ok)
		assert.Equal(t, 0, s.SlotCount())
	})

	t.Run("remove nonexistent", func(t *testing.T) {
		s := &Storage{}
		_, _, ok := s.TakeOne(items.Item{ItemId: 999})
		assert.False(t, ok)
	})

	t.Run("remove one from stack decrements count", func(t *testing.T) {
		s := &Storage{}
		s.AddItem(items.Item{ItemId: 3})
		s.AddItem(items.Item{ItemId: 3})
		s.AddItem(items.Item{ItemId: 3})
		assert.Equal(t, 3, s.Slots[0].Count)
		_, _, ok := s.TakeOne(items.Item{ItemId: 3})
		assert.True(t, ok)
		assert.Equal(t, 2, s.Slots[0].Count)
	})

	t.Run("remove last item in stack drops slot", func(t *testing.T) {
		s := &Storage{}
		s.AddItem(items.Item{ItemId: 3})
		_, _, ok := s.TakeOne(items.Item{ItemId: 3})
		assert.True(t, ok)
		assert.Equal(t, 0, s.SlotCount())
	})
}

func TestStorage_MigrateSlots(t *testing.T) {
	registerTestSpec(5, items.Object, true)  // stackable component (iron ore analogue)
	registerTestSpec(6, items.Weapon, false) // non-stackable sword

	s := &Storage{
		Items: []items.Item{
			{ItemId: 5},
			{ItemId: 5},
			{ItemId: 5},
			{ItemId: 6},
		},
	}

	changed := s.MigrateStorageSlots()
	assert.True(t, changed, "migration should report it ran")
	assert.Nil(t, s.Items, "legacy Items should be cleared after migration")

	// 3 iron-ore + 1 sword → 2 slots
	assert.Equal(t, 2, s.SlotCount())

	// Iron ore slot has Count 3
	found := false
	for _, slot := range s.Slots {
		if slot.Item.ItemId == 5 {
			assert.Equal(t, 3, slot.Count)
			found = true
		}
	}
	assert.True(t, found, "should have a slot for the stackable component")

	// Sword slot has Count 1
	foundSword := false
	for _, slot := range s.Slots {
		if slot.Item.ItemId == 6 {
			assert.Equal(t, 1, slot.Count)
			foundSword = true
		}
	}
	assert.True(t, foundSword, "should have a slot for the sword")
}

func TestStorage_MigrateSlots_Idempotent(t *testing.T) {
	s := &Storage{Slots: []StorageSlot{{Item: items.Item{ItemId: 1}, Count: 1}}}
	changed := s.MigrateStorageSlots()
	assert.False(t, changed, "migration should be no-op when Items is nil")
	assert.Equal(t, 1, s.SlotCount())
}

func TestStorage_FindItem(t *testing.T) {
	s := &Storage{}

	t.Run("empty name returns not found", func(t *testing.T) {
		_, found := s.FindItem("")
		assert.False(t, found)
	})

	t.Run("no items returns not found", func(t *testing.T) {
		_, found := s.FindItem("sword")
		assert.False(t, found)
	})
}

// ─── Inbox ─────────────────────────────────────────────────────────────────

func TestInbox_Add(t *testing.T) {
	inbox := Inbox{}

	inbox.Add(Message{FromName: "Alice", Message: "Hello"})
	assert.Len(t, inbox, 1)
	assert.Equal(t, "Alice", inbox[0].FromName)

	// Add another — should prepend
	inbox.Add(Message{FromName: "Bob", Message: "Hi"})
	assert.Len(t, inbox, 2)
	assert.Equal(t, "Bob", inbox[0].FromName)
	assert.Equal(t, "Alice", inbox[1].FromName)
}

func TestInbox_CountReadUnread(t *testing.T) {
	inbox := Inbox{
		{FromName: "A", Read: true},
		{FromName: "B", Read: false},
		{FromName: "C", Read: true},
	}

	assert.Equal(t, 2, inbox.CountRead())
	assert.Equal(t, 1, inbox.CountUnread())
}

func TestInbox_Empty(t *testing.T) {
	inbox := Inbox{
		{FromName: "A"},
		{FromName: "B"},
	}
	inbox.Empty()
	assert.Len(t, inbox, 0)
}

// ─── UserLog ───────────────────────────────────────────────────────────────

func TestUserLog_Add(t *testing.T) {
	log := UserLog{}
	log.Add("combat", "Hit the goblin")
	assert.Len(t, log, 1)
	assert.Equal(t, "combat", log[0].Category)
	assert.Equal(t, "Hit the goblin", log[0].What)
}

func TestUserLog_Items(t *testing.T) {
	log := UserLog{}
	log.Add("a", "first")
	log.Add("b", "second")

	var collected []string
	log.Items(func(e UserLogEntry) bool {
		collected = append(collected, e.What)
		return true
	})
	assert.Len(t, collected, 2)
}

func TestUserLog_ItemsEarlyExit(t *testing.T) {
	log := UserLog{}
	log.Add("a", "first")
	log.Add("b", "second")
	log.Add("c", "third")

	var collected []string
	log.Items(func(e UserLogEntry) bool {
		collected = append(collected, e.What)
		return len(collected) < 2 // stop after 2
	})
	assert.Len(t, collected, 2)
}

func TestUserLog_Growth(t *testing.T) {
	log := UserLog{}
	// Add enough entries to trigger capacity growth
	for range LogMinAllocation + 5 {
		log.Add("test", "entry")
	}
	assert.Equal(t, LogMinAllocation+5, len(log))
}

// ─── GetMemoryUsage ────────────────────────────────────────────────────────

func TestGetMemoryUsage(t *testing.T) {
	cleanup := seedRegistry()
	defer cleanup()

	mem := GetMemoryUsage()
	assert.Contains(t, mem, "Users")
	assert.Contains(t, mem, "Usernames")
	assert.Contains(t, mem, "Connections")
	assert.Contains(t, mem, "UserConnections")
	assert.Equal(t, 3, mem["Users"].Count)
}

// ─── Prompt ────────────────────────────────────────────────────────────────

func TestUserRecord_Prompt(t *testing.T) {
	u := &UserRecord{}

	t.Run("no active prompt", func(t *testing.T) {
		assert.Nil(t, u.GetPrompt())
	})

	t.Run("start prompt", func(t *testing.T) {
		p, isNew := u.StartPrompt("say", "hello")
		assert.True(t, isNew)
		assert.NotNil(t, p)
	})

	t.Run("same prompt returns existing", func(t *testing.T) {
		p, isNew := u.StartPrompt("say", "hello")
		assert.False(t, isNew)
		assert.NotNil(t, p)
	})

	t.Run("different prompt creates new", func(t *testing.T) {
		p, isNew := u.StartPrompt("tell", "world")
		assert.True(t, isNew)
		assert.NotNil(t, p)
	})

	t.Run("get prompt returns active", func(t *testing.T) {
		p := u.GetPrompt()
		assert.NotNil(t, p)
	})

	t.Run("clear prompt", func(t *testing.T) {
		u.ClearPrompt()
		assert.Nil(t, u.GetPrompt())
	})
}

// ─── SendText / AddCondition / SendWebClientCommand ────────────────────────────

func TestUserRecord_SendText(t *testing.T) {
	u := &UserRecord{UserId: 1}
	// Should not panic — adds event to queue
	u.SendText(messaging.CategorySystem, "Hello, world!")
}

// TestUserRecord_SendBlankLine pins #610's two halves. A deliberate blank
// line delivers exactly one empty line; an empty SendText (a message that
// came out empty at runtime) still delivers nothing; and a blank line on a
// category that is not a screen is refused.
func TestUserRecord_SendBlankLine(t *testing.T) {
	const userId = 9932
	u := &UserRecord{UserId: userId}
	events.DrainQueuedMessagesForTest(userId)

	u.SendBlankLine(messaging.CategorySystem)
	assert.Equal(t, []string{"\n"}, events.DrainQueuedMessagesForTest(userId),
		"a blank-line send must deliver exactly one empty line")

	u.SendText(messaging.CategorySystem, "")
	assert.Empty(t, events.DrainQueuedMessagesForTest(userId),
		"an empty SendText must still deliver nothing")

	u.SendBlankLine(messaging.CategoryHitMelee)
	u.SendBlankLine(messaging.CategoryRefusal)
	assert.Empty(t, events.DrainQueuedMessagesForTest(userId),
		"a blank line on a non-screen category must be refused")
}

func TestUserRecord_AddCondition(t *testing.T) {
	u := &UserRecord{UserId: 1}
	// Should not panic
	u.AddCondition(1, "test")
}

// TestUserRecord_AddConditionScaled pins that a scaled condition still travels the condition
// event, carrying the multiplier. Character.AddConditionScaled applies in place and
// queues nothing, so a player condition added that way never reaches
// Condition_ApplyConditions and never narrates its start: that is how Purging Weakness
// landed in silence in play.
func TestUserRecord_AddConditionScaled(t *testing.T) {
	const userId = 9931
	events.DrainQueuedConditionsForTest(userId) // start from a clean queue

	u := &UserRecord{UserId: userId}
	u.AddConditionScaled(76, 0.5, "drink")

	queued := events.DrainQueuedConditionsForTest(userId)
	require.Len(t, queued, 1, "exactly one condition event must be queued")
	assert.Equal(t, userId, queued[0].UserId)
	assert.Equal(t, 76, queued[0].ConditionId)
	assert.Equal(t, "drink", queued[0].Source)
	assert.Equal(t, 0.5, queued[0].DurationMult, "the multiplier must ride on the event")
}

func TestUserRecord_SendWebClientCommand(t *testing.T) {
	u := &UserRecord{connectionId: 1001}
	// Should not panic
	u.SendWebClientCommand("refresh")
}

// ─── WimpyCheck ────────────────────────────────────────────────────────────

func TestUserRecord_WimpyCheck(t *testing.T) {
	t.Run("no wimpy set", func(t *testing.T) {
		u := &UserRecord{Character: &characters.Character{}}
		// Should not panic
		u.WimpyCheck()
	})

	// #951: a flee may be started once every round, so wimpy does not queue
	// a second one in the round a flee was started; the next round it does.
	t.Run("waits a round after a flee attempt", func(t *testing.T) {
		util.SetRoundCountForTest(2_000_000)
		t.Cleanup(util.ResetRoundCountForTest)
		const userId = 9951
		c := characters.New()
		c.Validate()
		c.HealthMax.Base = 100
		c.HealthMax.Recalculate()
		c.Health = 10
		u := &UserRecord{UserId: userId, Character: c}
		u.SetConfigOption(`wimpy`, 50)
		events.DrainQueuedUserInputsForTest(userId)

		c.MarkFleeTriedThisRound()
		u.WimpyCheck()
		assert.Empty(t, events.DrainQueuedUserInputsForTest(userId),
			"wimpy queued a flee in a round that already had one")

		util.SetRoundCountForTest(2_000_001)
		u.WimpyCheck()
		assert.Equal(t, []string{"flee"}, events.DrainQueuedUserInputsForTest(userId),
			"wimpy should flee in the next round")
	})
}

// ─── UserLog overflow ─────────────────────────────────────────────────────

func TestUserLog_Overflow(t *testing.T) {
	log := UserLog{}
	// Fill to max capacity
	for range LogMaxAllocation + 10 {
		log.Add("test", "entry")
	}
	// Should be capped at LogMaxAllocation
	assert.True(t, len(log) <= LogMaxAllocation)
}

// ─── SetZombieUser duplicate ──────────────────────────────────────────────

func TestSetZombieUserDuplicate(t *testing.T) {
	cleanup := seedRegistry()
	defer cleanup()

	// Charlie is already zombie
	SetZombieUser(3) // should be a no-op (already in zombie connections)
	assert.True(t, IsZombieConnection(1003))
}

// ─── SetZombieUser nonexistent user ───────────────────────────────────────

func TestSetZombieUserNonexistent(t *testing.T) {
	cleanup := seedRegistry()
	defer cleanup()

	// Should not panic for unknown userId
	SetZombieUser(999)
}

// ─── HasPlaintextPassword ─────────────────────────────────────────────────

func TestHasPlaintextPassword(t *testing.T) {
	t.Run("plaintext returns true", func(t *testing.T) {
		u := &UserRecord{Password: "password"}
		assert.True(t, u.HasPlaintextPassword())
	})

	t.Run("bcrypt hash returns false", func(t *testing.T) {
		hash, _ := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
		u := &UserRecord{Password: string(hash)}
		assert.False(t, u.HasPlaintextPassword())
	})

	t.Run("sha256 hex returns false", func(t *testing.T) {
		// util.Hash returns a 64-char lowercase hex SHA-256 digest
		u := &UserRecord{Password: util.Hash("anything")}
		assert.False(t, u.HasPlaintextPassword())
	})
}

// ─── PasswordMatches additional paths ─────────────────────────────────────

func TestUserRecord_PasswordMatchesHashed(t *testing.T) {
	t.Run("hash-of-hash bypass blocked", func(t *testing.T) {
		// Old vulnerability: attacker with file access could compute
		// SHA256 of stored hash to log in. This must be blocked.
		u := &UserRecord{Password: util.Hash("somepassword")}
		hashOfHash := util.Hash(u.Password)
		assert.False(t, u.PasswordMatches(hashOfHash))
	})
}

// ─── OnlineInfo struct ────────────────────────────────────────────────────

func TestOnlineInfo(t *testing.T) {
	info := OnlineInfo{
		Username:      "alice",
		CharacterName: "Aliceia",
		Title:         "scrub warrior",
		OnlineTime:    3600,
		OnlineTimeStr: "1h0m",
		IsAFK:         false,
		IsAI:          true,
		Role:          "user",
	}
	assert.Equal(t, "alice", info.Username)
	assert.Equal(t, "Aliceia", info.CharacterName)
	assert.True(t, info.IsAI)
}

// ─── Roles ────────────────────────────────────────────────────────────────

func TestRoleConstants(t *testing.T) {
	assert.Equal(t, "guest", RoleGuest)
	assert.Equal(t, "user", RoleUser)
	assert.Equal(t, "admin", RoleAdmin)
}

// ─── renderVitalBar ───────────────────────────────────────────────────────

func TestRenderVitalBar(t *testing.T) {
	t.Run("full health", func(t *testing.T) {
		bar := renderVitalBar(100, 100, 0)
		assert.Contains(t, bar, "█")
		assert.Contains(t, bar, "71") // green (≈ vitals #4caf50)
	})

	t.Run("half health", func(t *testing.T) {
		bar := renderVitalBar(50, 100, 0)
		assert.Contains(t, bar, "█")
		assert.Contains(t, bar, "221") // gold/yellow (≈ vitals #ffeb3b)
	})

	t.Run("low health", func(t *testing.T) {
		bar := renderVitalBar(10, 100, 0)
		assert.Contains(t, bar, "█")
		assert.Contains(t, bar, "203") // red (≈ vitals #f44336)
	})

	t.Run("zero health", func(t *testing.T) {
		bar := renderVitalBar(0, 100, 0)
		assert.Contains(t, bar, "░") // empty blocks
	})

	t.Run("with reservation the band takes its slice and the gauge fills the rest", func(t *testing.T) {
		// A fifth of the pool is reserved, so two of the ten blocks are band.
		// The remaining eight blocks carry 50 of a reachable 80, which is five
		// eighths, so five filled and three empty.
		bar := renderVitalBar(50, 100, 20)
		assert.Equal(t, 5, strings.Count(bar, "█"))
		assert.Equal(t, 3, strings.Count(bar, "░"))
		assert.Equal(t, 2, strings.Count(bar, "▒"))
		// '▓' collapses onto '█' in the ASCII downgrade. It must never appear.
		assert.NotContains(t, bar, "▓")
	})

	t.Run("zero max defaults to 1", func(t *testing.T) {
		bar := renderVitalBar(0, 0, 0)
		assert.NotEmpty(t, bar)
	})

	t.Run("negative current clamped to 0", func(t *testing.T) {
		bar := renderVitalBar(-10, 100, 0)
		assert.NotEmpty(t, bar)
	})

	t.Run("negative reserved clamped to 0", func(t *testing.T) {
		bar := renderVitalBar(50, 100, -5)
		assert.NotEmpty(t, bar)
	})
}

// asciiBar renders a bar the way a player on an ASCII-only client actually
// sees it, by running the REAL downgrade (util.ConvertToAscii) rather than a
// local table that could drift away from it. That drift is the whole story
// here: the 2026-08-15 over-report shipped because the reserved band used '▓',
// and util's table maps '▓' and '█' both to '#', so the band read as filled.
// Everything but the three bar characters is stripped, which removes the ansi
// tag markup (it contains no '#', '.' or ':').
func asciiBar(bar string) string {
	out := strings.Builder{}
	for _, ch := range util.ConvertToAscii(bar) {
		if ch == '#' || ch == '.' || ch == ':' {
			out.WriteRune(ch)
		}
	}
	return out.String()
}

// The ASCII downgrade is load-bearing, so pin it directly rather than only
// through the bar. The three regions have to survive as three distinct
// characters; if any two collapse, the bar starts lying again and every
// expectation below would still pass while saying nothing.
func TestRenderVitalBar_AsciiDowngradeKeepsTheThreeRegionsDistinct(t *testing.T) {
	filled := util.ConvertToAscii("█")
	empty := util.ConvertToAscii("░")
	reservedGlyph := util.ConvertToAscii("▒")

	assert.Equal(t, "#", filled, "filled block must downgrade to '#'")
	assert.Equal(t, ".", empty, "empty block must downgrade to '.'")
	assert.Equal(t, ":", reservedGlyph, "reserved block must downgrade to ':'")

	assert.NotEqual(t, filled, reservedGlyph,
		"reserved collapsed onto filled in ASCII -- this is the exact shape of the "+
			"2026-08-15 bug, where the '▓' band read as more filled bar")
	assert.NotEqual(t, empty, reservedGlyph,
		"reserved collapsed onto empty in ASCII -- the band would be invisible as a band")
	assert.NotEqual(t, filled, empty)

	// '▓' is the trap glyph. It is fine that it maps to '#'; what matters is
	// that the bar never uses it.
	assert.Equal(t, "#", util.ConvertToAscii("▓"))

	// And the same three characters must be distinguishable in a real bar.
	ascii := asciiBar(renderVitalBar(101, 440, 176))
	assert.Contains(t, ascii, "#", "no filled region survived the downgrade")
	assert.Contains(t, ascii, ".", "no empty region survived the downgrade")
	assert.Contains(t, ascii, ":", "no reserved region survived the downgrade")
	assert.Len(t, ascii, 10)
}

// The reservation must be VISIBLE in the prompt. Dropping the band removed the
// 2026-08-15 lie but also removed the information: the owner, fielding two
// flesh golems, saw three solid full bars in the prompt while the web Vitals
// panel showed a clear dark band on each, and nothing on screen explained why
// companions were being refused.
func TestRenderVitalBar_ReservationIsVisible(t *testing.T) {
	t.Run("a reserved character shows a band even at full reachable health", func(t *testing.T) {
		bar := renderVitalBar(264, 440, 176)
		assert.Contains(t, bar, "▒",
			"a reserved character's bar has no reserved band, so the prompt is silent "+
				"about the reservation while the web Vitals panel shows it")
		assert.Equal(t, "######::::", asciiBar(bar))
	})

	t.Run("no reservation draws no band", func(t *testing.T) {
		assert.NotContains(t, renderVitalBar(440, 440, 0), "▒")
		assert.NotContains(t, renderVitalBar(101, 440, 0), "▒")
	})

	t.Run("a tiny reservation still gets a whole block rather than vanishing", func(t *testing.T) {
		// 1 of 440 rounds to zero blocks. It is clamped up to one instead: a
		// band a shade too wide costs nothing, a band that vanishes is the bug.
		bar := renderVitalBar(439, 440, 1)
		assert.Equal(t, 1, strings.Count(bar, "▒"))
		assert.Equal(t, "#########:", asciiBar(bar))
	})

	t.Run("a near-total reservation still leaves a working gauge", func(t *testing.T) {
		// The band caps at nine blocks so at least one block still empties as
		// the character takes damage.
		full := renderVitalBar(10, 440, 430)
		hurt := renderVitalBar(1, 440, 430)
		assert.Equal(t, "#:::::::::", asciiBar(full))
		assert.Equal(t, ".:::::::::", asciiBar(hurt))
	})

	t.Run("the band never steals the last filled block at full reachable health", func(t *testing.T) {
		// Filled is counted against the USABLE blocks, not against ten, so
		// however the band rounds, a character at their reachable ceiling has
		// every non-band block lit.
		for _, reserved := range []int{0, 1, 37, 40, 100, 176, 260, 400, 439} {
			reachable := 440 - reserved
			bar := renderVitalBar(reachable, 440, reserved)
			ascii := asciiBar(bar)
			assert.Equal(t, 10, len(ascii))
			assert.NotContains(t, ascii, ".",
				"reserved=%d at full reachable health %d left an EMPTY block: the band "+
					"rounding stole a filled block from a character who is as recovered "+
					"as they can be (bar %q)", reserved, reachable, ascii)
		}
	})
}

// The defect this exists to prevent, in the numbers a 2026-08-15 playtest
// measured on a live character.
//
// A player must never be able to bleed out reading a healthy-looking bar. The
// gauge is the fastest-read thing on the screen, so its one hard obligation is
// that a fraction of a pool never renders as a whole one.
func TestRenderVitalBar_NeverReadsFullBelowTheReachableCeiling(t *testing.T) {
	// Measured case one: 272 of 440 health with 176 reserved. The old renderer
	// drew six filled plus four reserved, and the ASCII downgrade turned that
	// into ten '#' -- a completely full bar on a character carrying real damage.
	t.Run("at the reachable ceiling the bar is full, and honestly so", func(t *testing.T) {
		// 272 clamps to the 264 reachable ceiling, which IS full. Full now means
		// every USABLE block lit, with the reserved four fenced off after them
		// as ':' -- distinct from '#', which is what the old '▓' band was not.
		assert.Equal(t, "######::::", asciiBar(renderVitalBar(272, 440, 176)))
	})

	// Measured case two: 101 of 440 with 176 reserved, which `status` correctly
	// called low. The old renderer put two filled and four reserved blocks in
	// the same bar, so seven of ten segments read as '#' at 23% health.
	t.Run("a fraction of the reachable pool never reads full", func(t *testing.T) {
		ascii := asciiBar(renderVitalBar(101, 440, 176))
		assert.NotEqual(t, "##########", ascii)
		// 101 of a 264 reachable ceiling is 38% of six usable blocks, floored to
		// two. Four of the six usable blocks stay visibly empty.
		assert.Equal(t, "##....::::", ascii)
		assert.Equal(t, 2, strings.Count(ascii, "#"))
	})

	// The general rule, swept. Anything short of the reachable ceiling must
	// leave at least one empty block behind, at every reservation level. Note
	// the assertion is on '#' count, not on the whole string: a bar of ten '#'
	// is not the only way to over-report once a band exists, so what is pinned
	// is that no usable block is lit that should not be.
	t.Run("swept across reservations", func(t *testing.T) {
		for _, reserved := range []int{0, 40, 100, 176, 260, 400, 440, 500} {
			reachable := max(440-reserved, 1)
			for _, cur := range []int{1, reachable / 4, reachable / 2, reachable - 1} {
				if cur < 1 || cur >= reachable {
					continue
				}
				ascii := asciiBar(renderVitalBar(cur, 440, reserved))
				assert.NotEqual(t, "##########", ascii,
					"current=%d max=440 reserved=%d rendered a FULL bar below the reachable ceiling %d",
					cur, reserved, reachable)
				assert.Contains(t, ascii, ".",
					"current=%d max=440 reserved=%d left NO empty block below the reachable "+
						"ceiling %d, so the gauge reads as recovered (bar %q)",
					cur, reserved, reachable, ascii)
			}
		}
	})
}

// ─── targetHealthDesc ─────────────────────────────────────────────────────

func TestTargetHealthDesc(t *testing.T) {
	tests := []struct {
		name      string
		health    int
		max       int
		wantDesc  string
		wantClass string
	}{
		{"healthy", 90, 100, "healthy", "health-100"},
		{"bruised", 65, 100, "bruised", "health-60"},
		{"wounded", 45, 100, "wounded", "health-40"},
		{"badly wounded", 25, 100, "badly wounded", "health-20"},
		{"near death", 5, 100, "near death", "health-10"},
		{"dead", 0, 100, "dead", "health-0"},
		{"negative health", -5, 100, "dead", "health-0"},
		{"zero max", 0, 0, "dead", "health-0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			desc, class := targetHealthDesc(tt.health, tt.max)
			assert.Equal(t, tt.wantDesc, desc)
			assert.Equal(t, tt.wantClass, class)
		})
	}
}

// ─── getPromptToggle ──────────────────────────────────────────────────────

func TestGetPromptToggle(t *testing.T) {
	t.Run("default returns true", func(t *testing.T) {
		u := &UserRecord{}
		assert.True(t, u.getPromptToggle("bars"))
	})

	t.Run("explicit true", func(t *testing.T) {
		u := &UserRecord{}
		u.SetConfigOption("fprompt-tog-bars", true)
		assert.True(t, u.getPromptToggle("bars"))
	})

	t.Run("explicit false", func(t *testing.T) {
		u := &UserRecord{}
		u.SetConfigOption("fprompt-tog-bars", false)
		assert.False(t, u.getPromptToggle("bars"))
	})

	t.Run("non-bool value returns true", func(t *testing.T) {
		u := &UserRecord{}
		u.SetConfigOption("fprompt-tog-bars", "yes")
		assert.True(t, u.getPromptToggle("bars"))
	})
}

// ─── BuildFightPromptTemplate ─────────────────────────────────────────────

func TestBuildFightPromptTemplate(t *testing.T) {
	u := &UserRecord{}

	t.Run("default template includes all toggles", func(t *testing.T) {
		tmpl := u.BuildFightPromptTemplate()
		assert.Contains(t, tmpl, "{t}")
		assert.Contains(t, tmpl, "{hpbar}")
		assert.Contains(t, tmpl, "{target}")
	})

	t.Run("disable bars", func(t *testing.T) {
		u.SetConfigOption("fprompt-tog-bars", false)
		tmpl := u.BuildFightPromptTemplate()
		assert.NotContains(t, tmpl, "{hpbar}")
		u.SetConfigOption("fprompt-tog-bars", nil) // reset
	})

	t.Run("disable target", func(t *testing.T) {
		u.SetConfigOption("fprompt-tog-target", false)
		tmpl := u.BuildFightPromptTemplate()
		assert.NotContains(t, tmpl, "» {target}")
		u.SetConfigOption("fprompt-tog-target", nil)
	})
}

// ─── SaveAllUsers ─────────────────────────────────────────────────────────

func TestSaveAllUsers(t *testing.T) {
	cleanup := seedRegistry()
	defer cleanup()

	// Should not panic even though file paths don't exist
	SaveAllUsers(true)
}

// ─── RenameUser ───────────────────────────────────────────────────────────

// seedActiveUser injects a single UserRecord into the global userManager and
// returns the record. The seeded entry is removed when the test ends via
// t.Cleanup. Username is stored lowercase in the Usernames map (matching the
// real engine convention).
func seedActiveUser(t *testing.T, userId int, name string) *UserRecord {
	t.Helper()

	usernameLower := strings.ToLower(name)

	u := &UserRecord{
		UserId:   userId,
		Username: name,
		Role:     RoleUser,
		Character: &characters.Character{
			Name: name,
		},
	}

	userManager.mu.Lock()
	origUser, hadUser := userManager.Users[userId]
	origId, hadUsername := userManager.Usernames[usernameLower]
	userManager.Users[userId] = u
	userManager.Usernames[usernameLower] = userId
	userManager.mu.Unlock()

	t.Cleanup(func() {
		userManager.mu.Lock()
		if hadUser {
			userManager.Users[userId] = origUser
		} else {
			delete(userManager.Users, userId)
		}
		if hadUsername {
			userManager.Usernames[usernameLower] = origId
		} else {
			delete(userManager.Usernames, usernameLower)
		}
		userManager.mu.Unlock()
	})

	return u
}

func TestRenameUser_Success(t *testing.T) {
	u := seedActiveUser(t, 100, "Alice")

	// seedActiveUser restores only the name it seeded. The rename claims
	// "bobbi" in the Usernames index too, and left there it made the next
	// pass of `go test -count=2` refuse this rename as already claimed.
	userManager.mu.RLock()
	prevBobbiId, hadBobbi := userManager.Usernames["bobbi"]
	userManager.mu.RUnlock()
	t.Cleanup(func() {
		userManager.mu.Lock()
		if hadBobbi {
			userManager.Usernames["bobbi"] = prevBobbiId
		} else {
			delete(userManager.Usernames, "bobbi")
		}
		userManager.mu.Unlock()
	})

	if err := RenameUser(u, "Bobbi"); err != nil {
		t.Fatalf("expected nil err, got %v", err)
	}
	if u.Username != "Bobbi" {
		t.Errorf("Username = %q, want Bobbi", u.Username)
	}
	if u.Character.Name != "Bobbi" {
		t.Errorf("Character.Name = %q, want Bobbi", u.Character.Name)
	}

	// Old name freed from index:
	userManager.mu.RLock()
	_, aliceExists := userManager.Usernames["alice"]
	bobbiId := userManager.Usernames["bobbi"]
	userManager.mu.RUnlock()

	if aliceExists {
		t.Error("expected alice to be freed from the Usernames index")
	}
	if bobbiId != 100 {
		t.Errorf("bobbi should resolve to userId 100, got %d", bobbiId)
	}
}

func TestRenameUser_NameAlreadyClaimed(t *testing.T) {
	seedActiveUser(t, 200, "Alice")
	other := seedActiveUser(t, 201, "Charlie")

	if err := RenameUser(other, "Alice"); err == nil {
		t.Fatal("expected error renaming to claimed name, got nil")
	}
	if other.Username != "Charlie" {
		t.Errorf("Username should be untouched, got %q", other.Username)
	}
}

// ─── RemoveUserAndDisconnect ──────────────────────────────────────────────────

func TestRemoveUserAndDisconnect_FreesName(t *testing.T) {
	u := seedActiveUser(t, 300, "Doomed")
	_ = u

	if err := RemoveUserAndDisconnect(300); err != nil {
		t.Fatalf("expected nil err, got %v", err)
	}

	// Username index must be freed
	userManager.mu.RLock()
	_, stillThere := userManager.Usernames["doomed"]
	userManager.mu.RUnlock()
	if stillThere {
		t.Error("expected 'doomed' to be removed from Usernames map")
	}

	// File deletion: T12's helper also tries to delete the on-disk file
	// (keyed by UserId). For tests, the file may not exist (we never
	// wrote it). The helper should treat ENOENT as non-fatal.
	path := filepath.Join(string(configs.GetFilePathsConfig().DataFiles), "users", strconv.Itoa(300)+".yaml")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		// If it exists, that's surprising for a test fixture. Allow either:
		// doesn't exist (expected) or got cleaned up by the helper.
		t.Errorf("user file unexpectedly present after delete: stat err=%v", err)
	}
}

func TestRemoveUserAndDisconnect_NotFound(t *testing.T) {
	cleanup := seedRegistry()
	defer cleanup()

	if err := RemoveUserAndDisconnect(99999); err == nil {
		t.Fatal("expected error for unknown userId, got nil")
	}
}

// TestPromptTargetVisibilityGating verifies the fight prompt hides the
// combat target's identity from a player who can't see (blind / dark
// room), and reveals it otherwise. Mirrors the combat-text darkness
// gating in NewRound_DoCombat.
func TestPromptTargetVisibilityGating(t *testing.T) {
	// Restore the global check after the test so we don't leak state.
	defer SetPromptSightCheck(nil)

	u := &UserRecord{
		UserId: 7001,
		Character: &characters.Character{
			Name:        "seer",
			CombatPhase: combatphase.NewMachine(),
		},
	}
	// U12c-2: the combat target lives on the machine, so the fixture commits
	// through the seam rather than assigning the field.
	u.Character.SetAggro(0, 999999, characters.DefaultAttack)
	at := func(d messaging.SightDecision) func(*characters.Character) messaging.SightDecision {
		return func(*characters.Character) messaging.SightDecision { return d }
	}

	// #455: the {target} token names an unseen foe as the combat lines do,
	// "a figure" at shapes and "something" with no sight, never a name.
	SetPromptSightCheck(at(messaging.SightNone))
	if out := u.ProcessPromptString(`{target}`); !strings.Contains(out, ">something<") {
		t.Errorf("a prompt that sees nothing should read %q, got %q", "something", out)
	}
	SetPromptSightCheck(at(messaging.SightShapes))
	if out := u.ProcessPromptString(`{target}`); !strings.Contains(out, ">a figure<") {
		t.Errorf("a shapes prompt should read %q, got %q", "a figure", out)
	}

	// Sighted: with no such mob instance registered, the lookup yields
	// nothing, but crucially no placeholder is used (the sighted branch was
	// taken). This proves the gate flips on visibility.
	SetPromptSightCheck(at(messaging.SightFull))
	seeOut := u.ProcessPromptString(`{target}`)
	if strings.Contains(seeOut, "something") || strings.Contains(seeOut, "a figure") {
		t.Errorf("sighted prompt must not use the unseen placeholder, got %q", seeOut)
	}

	// targethealth / targetpos must be suppressed entirely below full sight.
	for _, d := range []messaging.SightDecision{messaging.SightShapes, messaging.SightNone} {
		SetPromptSightCheck(at(d))
		if out := u.ProcessPromptString(`{targethealth}{targetpos}`); out != "" {
			t.Errorf("sight %v prompt should suppress targethealth/targetpos, got %q", d, out)
		}
	}

	// Default (no check registered) defaults to full sight.
	SetPromptSightCheck(nil)
	if got := u.promptTargetSight(); got != messaging.SightFull {
		t.Errorf("promptTargetSight should default to SightFull when no check is registered, got %v", got)
	}
}

func TestUserRecord_GetCombatVerbosity(t *testing.T) {
	u := &UserRecord{}
	if got := u.GetCombatVerbosity(); got != messaging.VerbosityFull {
		t.Errorf("empty setting should default to full, got %v", got)
	}
	u.CombatVerbosity = "light"
	if got := u.GetCombatVerbosity(); got != messaging.VerbosityLight {
		t.Errorf("light setting: got %v", got)
	}
	u.CombatVerbosity = "Medium"
	if got := u.GetCombatVerbosity(); got != messaging.VerbosityMedium {
		t.Errorf("case-insensitive medium: got %v", got)
	}
	var nilUser *UserRecord
	if got := nilUser.GetCombatVerbosity(); got != messaging.VerbosityFull {
		t.Errorf("nil receiver should default to full, got %v", got)
	}
}
