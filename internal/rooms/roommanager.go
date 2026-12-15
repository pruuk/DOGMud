package rooms

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/fileloader"
	"github.com/GoMudEngine/GoMud/internal/itemlight"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// companionTransport is set at startup by main.go to wire the
// hooks.TransportCompanions helper into MoveToRoom without creating
// an import cycle (rooms → hooks would cycle).
var companionTransport func(userId, oldRoomId, newRoomId int)

// SetCompanionTransport registers the companion-follow hook that fires
// after every user move. Called from main.go at startup.
func SetCompanionTransport(fn func(userId, oldRoomId, newRoomId int)) {
	companionTransport = fn
}

var (
	roomManager = &RoomManager{
		rooms:             make(map[int]*Room),
		zones:             make(map[string]*ZoneConfig),
		roomsWithUsers:    make(map[int]int),
		roomsWithMobs:     make(map[int]int),
		roomIdToFileCache: make(map[int]string),
	}
)

const (
	StartRoomIdAlias = 0
)

type RoomManager struct {
	rooms          map[int]*Room
	zones          map[string]*ZoneConfig // a map of zone name to room id
	roomsWithUsers map[int]int            // key is roomId to # players
	roomsWithMobs  map[int]int            // key is roomId to # mobs

	// fileCacheMu guards roomIdToFileCache ONLY.
	//
	// Review finding 8. The global MUD lock does not serialize these writes:
	// GetAutoComplete (world.go) holds only util.RLockMud() and calls
	// rooms.LoadRoom three times, so several connection goroutines can be in
	// an uncached room load at once. Two of them writing this map produces
	// `fatal error: concurrent map writes`, which Go does NOT allow a
	// recover() to catch — it takes the whole server down for every player.
	//
	// Every read, write, delete, and range over roomIdToFileCache must go
	// through the accessors below. Do not touch the map directly.
	fileCacheMu       sync.RWMutex
	roomIdToFileCache map[int]string // key is room id, value is the file path
}

// cachedFilePath returns the cached path for roomId, if present.
func (r *RoomManager) cachedFilePath(roomId int) (string, bool) {
	r.fileCacheMu.RLock()
	defer r.fileCacheMu.RUnlock()
	path, ok := r.roomIdToFileCache[roomId]
	return path, ok
}

// setCachedFilePath stores the path for roomId unconditionally.
func (r *RoomManager) setCachedFilePath(roomId int, path string) {
	r.fileCacheMu.Lock()
	defer r.fileCacheMu.Unlock()
	r.roomIdToFileCache[roomId] = path
}

// setCachedFilePathIfAbsent stores path only when roomId has no entry yet.
// The check and the store happen under one lock, so two goroutines racing on
// a first load cannot both decide the entry is missing.
func (r *RoomManager) setCachedFilePathIfAbsent(roomId int, path string) {
	r.fileCacheMu.Lock()
	defer r.fileCacheMu.Unlock()
	if _, ok := r.roomIdToFileCache[roomId]; !ok {
		r.roomIdToFileCache[roomId] = path
	}
}

// deleteCachedFilePath removes roomId's entry if present.
func (r *RoomManager) deleteCachedFilePath(roomId int) {
	r.fileCacheMu.Lock()
	defer r.fileCacheMu.Unlock()
	delete(r.roomIdToFileCache, roomId)
}

// cachedFilePathIds snapshots the cached room ids. Returning a copy keeps
// callers from ranging over the live map without the lock.
func (r *RoomManager) cachedFilePathIds() []int {
	r.fileCacheMu.RLock()
	defer r.fileCacheMu.RUnlock()
	ids := make([]int, 0, len(r.roomIdToFileCache))
	for roomId := range r.roomIdToFileCache {
		ids = append(ids, roomId)
	}
	return ids
}

// rewriteCachedFilePaths applies fn to every cached path, keeping the whole
// pass atomic. Used by zone rename, where a stale folder segment would
// otherwise point at the old location.
func (r *RoomManager) rewriteCachedFilePaths(roomIds []int, fn func(string) string) {
	r.fileCacheMu.Lock()
	defer r.fileCacheMu.Unlock()
	for _, id := range roomIds {
		if p, ok := r.roomIdToFileCache[id]; ok {
			r.roomIdToFileCache[id] = fn(p)
		}
	}
}

// cachedFilePathStats returns the map and its length for memory reporting.
// The caller must not retain or mutate the returned map.
func (r *RoomManager) cachedFilePathStats() (map[int]string, int) {
	r.fileCacheMu.RLock()
	defer r.fileCacheMu.RUnlock()
	snapshot := make(map[int]string, len(r.roomIdToFileCache))
	maps.Copy(snapshot, r.roomIdToFileCache)
	return snapshot, len(snapshot)
}

// Deletes any knowledge of a room in memory.
// Loading this room after the fact will trigger full re-loading and caching of room data.
func ClearRoomCache(roomId int) error {

	room := roomManager.rooms[roomId]
	if room == nil {
		return fmt.Errorf(`room %d not found in cache`, roomId)
	}

	// Guard G2 (chunk 3.6b-1). Autosave may hold a prepared write for this room
	// that has not committed yet. Once the room leaves the cache nothing owns
	// that state any more, and the pending bytes are a snapshot of a room the
	// game has forgotten. Dropping it here is the only chance to stop it.
	CancelPendingInstanceWrite(*room)
	rememberLocks(room)

	if zoneData, ok := roomManager.zones[room.Zone]; ok {
		delete(zoneData.RoomIds, roomId)
		roomManager.zones[room.Zone] = zoneData
	}

	delete(roomManager.rooms, roomId)
	delete(roomManager.roomsWithUsers, roomId)
	delete(roomManager.roomsWithMobs, roomId)
	roomManager.deleteCachedFilePath(roomId)

	return nil
}

func (r *RoomManager) GetFilePath(roomId int) string {

	// Use the receiver, not the package global. This method had a
	// *RoomManager receiver but ignored it, so it was impossible to exercise
	// against an isolated manager in a test.
	if cachedPath, ok := r.cachedFilePath(roomId); ok {
		return cachedPath
	}

	// searchForRoomFile walks the filesystem, so it runs OUTSIDE the lock.
	// Two goroutines racing here both do the search and then agree on the
	// same result, which is wasteful once but never wrong.
	filename := searchForRoomFile(roomId)

	if filename == `` {
		return filename
	}

	r.setCachedFilePath(roomId, filename)

	return filename
}

// Find a file for a roomId and cache the file location.
func searchForRoomFile(roomId int) string {

	searchFileName := filepath.FromSlash(fmt.Sprintf(`/%d.yaml`, roomId))

	walkPath := filepath.FromSlash(configs.GetFilePathsConfig().DataFiles.String() + `/rooms`)

	foundFilePath := ``
	filepath.Walk(walkPath, func(path string, info os.FileInfo, err error) error {

		if err != nil {
			return err
		}

		if strings.HasSuffix(path, searchFileName) {
			foundFilePath = path
			return errors.New(`found`)
		}

		return nil
	})

	return strings.TrimPrefix(foundFilePath, walkPath)
}

type ZoneInfo struct {
	RootRoomId      int
	DefaultBiome    string // city, swamp etc. see biomes.go
	HasZoneMutators bool   // does it have any zone mutators assigned?
	RoomIds         map[int]struct{}
}

func GetNextRoomId() int {
	return int(configs.GetServerConfig().NextRoomId)
}

// roomIdInUse reports whether roomId already names a room: a template on disk
// (the file-path cache is filled from every zone at boot) or a room held in
// memory.
func roomIdInUse(roomId int) bool {
	if _, ok := roomManager.cachedFilePath(roomId); ok {
		return true
	}
	_, ok := roomManager.rooms[roomId]
	return ok
}

// allocateRoomId returns the next free room id and leaves the counter just
// past it. Server.NextRoomId is only a hint: when it points at an id that
// already exists (a lost override file, a stale counter), the allocator skips
// forward rather than hand out an id that would clobber that room.
func allocateRoomId() int {
	roomId := GetNextRoomId()
	for roomIdInUse(roomId) {
		roomId++
	}
	SetNextRoomId(roomId + 1)
	return roomId
}

// SetNextRoomId persists the next room id. It uses configs.SetEngineVal
// because the shipped Server.Locked names Server.NextRoomId, and SetVal
// honours that list.
func SetNextRoomId(nextRoomId int) {
	if err := configs.SetEngineVal(`Server.NextRoomId`, strconv.Itoa(nextRoomId)); err != nil {
		mudlog.Error(`SetNextRoomId`, `nextRoomId`, nextRoomId, `error`, err)
	}
}

func GetAllRoomIds() []int {

	return roomManager.cachedFilePathIds()
}

func GetZonesWithMutators() ([]string, []int) {

	zNames := []string{}
	rootRoomIds := []int{}

	for zName, zInfo := range roomManager.zones {
		if len(zInfo.Mutators) > 0 {
			zNames = append(zNames, zName)
			rootRoomIds = append(rootRoomIds, zInfo.RoomId)
		}
	}
	return zNames, rootRoomIds
}

func RoomMaintenance() []int {
	start := time.Now()
	defer func() {
		util.TrackTime(`RoomMaintenance()`, time.Since(start).Seconds())
	}()

	c := configs.GetMemoryConfig()

	roundCount := util.GetRoundCount()
	// Get the current round count
	unloadRoundThreshold := roundCount - uint64(c.RoomUnloadRounds)
	unloadRooms := make([]*Room, 0)

	allowedUnloadCt := max(len(roomManager.rooms)-int(c.RoomUnloadThreshold), 0)

	for _, room := range roomManager.rooms {

		room.PruneVisitors()

		// Notify that room that something happened to the sign?
		if prunedSigns := room.PruneSigns(); len(prunedSigns) > 0 {

			if roomPlayers := room.GetPlayers(); len(roomPlayers) > 0 {
				for _, userId := range roomPlayers {
					for _, sign := range prunedSigns {
						if sign.VisibleUserId == 0 {
							if u := users.GetByUserId(userId); u != nil {
								u.SendText(messaging.CategoryRoomDescription, "A sign crumbles to dust.\n")
							}
						} else if sign.VisibleUserId == userId {
							if u := users.GetByUserId(userId); u != nil {
								u.SendText(messaging.CategoryRoomDescription, "The rune you had inscribed here has faded away.\n")
							}
						}
					}
				}
			}
		}

		// Notify the room that the temp exits disappeared?
		if prunedExits := room.PruneTemporaryExits(); len(prunedExits) > 0 {

			if roomPlayers := room.GetPlayers(); len(roomPlayers) > 0 {
				for _, exit := range prunedExits {
					for _, userId := range roomPlayers {
						if u := users.GetByUserId(userId); u != nil {
							u.SendText(messaging.CategoryRoomExit, fmt.Sprintf("The %s vanishes.\n", exit.Title))
						}
					}
				}
			}
		}

		// Consider unloading rooms from memory?
		if allowedUnloadCt > 0 && !room.IsEphemeral() {
			if room.lastVisited < unloadRoundThreshold && !roomHasEssentialMob(room) {
				unloadRooms = append(unloadRooms, room)
				allowedUnloadCt--
			}
		}

	}

	removedRoomIds := make([]int, len(unloadRooms))
	if len(unloadRooms) > 0 {
		for i, room := range unloadRooms {
			removeRoomFromMemory(room)
			removedRoomIds[i] = room.RoomId
		}
	}

	return removedRoomIds
}

func GetAllZoneNames() []string {

	var zoneNames []string = make([]string, len(roomManager.zones))
	i := 0
	for zoneName := range roomManager.zones {
		zoneNames[i] = zoneName
		i++
	}

	return zoneNames
}

func GetAllZoneRoomsIds(zoneName string) []int {

	if zoneInfo, ok := roomManager.zones[zoneName]; ok {
		result := make([]int, len(zoneInfo.RoomIds))
		idx := 0
		for roomId := range zoneInfo.RoomIds {
			result[idx] = roomId
			idx++
		}
		return result
	}

	return []int{}
}

// ErrInstanceAccessDenied is MoveToRoom's refusal of a player whose instance
// was not opened for them. MoveToRoom has already told the player why, so a
// caller treats it as an ordinary refusal and does not report a fault.
var ErrInstanceAccessDenied = errors.New("instance access denied")

// MayEnterInstance reports whether userId may enter roomId: any room outside
// an instance, an ephemeral room no instance holds, or a room of an instance
// that authorized them (the opener and their party when it opened).
// MoveToRoom refuses on it, and the touch deck offers an instance portal only
// when it holds (rooms.ForDeck, owner ruling 18).
func MayEnterInstance(userId int, roomId int) bool {
	if !IsEphemeralRoomId(roomId) {
		return true
	}
	inst := instanceRegistry.FindByRoomId(roomId)
	return inst == nil || inst.IsAuthorized(userId)
}

// MoveToRoom moves a player with cause other: nobody follows a move that is
// not a walk (follow unification 1.3 step 1).
func MoveToRoom(userId int, toRoomId int, isSpawn ...bool) error {
	return moveToRoom(userId, toRoomId, events.CauseOther, isSpawn...)
}

// MoveToRoomBy moves a player and names why. Only Go (CauseWalk) and the
// player's flee (CauseFlee) should name those causes; the fork guard pins
// where CauseWalk and CauseFlee are named, not who calls this function.
func MoveToRoomBy(userId int, toRoomId int, cause events.MoveCause) error {
	return moveToRoom(userId, toRoomId, cause)
}

// moveToRoom is MoveToRoom's body; cause goes on the RoomChange it raises.
func moveToRoom(userId int, toRoomId int, cause events.MoveCause, isSpawn ...bool) error {

	user := users.GetByUserId(userId)
	if user == nil {
		return fmt.Errorf("user %d not found", userId)
	}

	currentRoom := LoadRoom(user.Character.RoomId)

	cfg := configs.GetSpecialRoomsConfig()

	// REMOVED 2026-08-31: the per-player ephemeral instance of the death
	// recovery room.
	//
	// Death no longer uses a recovery room at all -- it teleports the player to
	// their home (characters.ResolveRespawnRoom, via Respawn_PlayerTeleport).
	// But `HomeLocations["default"]` was re-pointed to room 5209 during the
	// newbie rework, and config.yaml still carried `DeathRecoveryRoom: 5209`,
	// so the two mechanisms collided on a room NUMBER. Every death of every
	// player without a custom home therefore minted a fresh ephemeral copy of
	// The Mending Hut on its own coordinate plane.
	//
	// Symptoms, all reported from play and all from this one block: Sala the
	// Mender double-spawned (the copy inherits the room's spawn list and spawns
	// her again), the minimap drew stray connectors from off the grid (the copy
	// is on another plane with an id above a billion), and quest directional
	// guidance died (the player's room id matches no quest destination).
	//
	// Nothing in the room data was ever wrong, which is why cartcheck reported
	// zero collisions and a panic-mode boot passed: the duplicate was
	// manufactured at runtime, once per death.

	// Entering the world into a room that no longer exists (its file was
	// deleted, as the Shadow Realm's unreachable room 75 was on 2026-11-07)
	// lands the player at the start room instead of nowhere: the login path
	// (world.enterWorld) does not look at this function's error.
	if len(isSpawn) > 0 && isSpawn[0] && toRoomId != StartRoomIdAlias && LoadRoom(toRoomId) == nil {
		mudlog.Warn("MoveToRoom", "msg", "saved room no longer exists; entering at the start room", "userId", userId, "roomId", toRoomId)
		toRoomId = StartRoomIdAlias
	}

	if toRoomId == StartRoomIdAlias {

		// If "StartRoom" is set for MiscData on the char, use that.
		if charStartRoomId := user.Character.GetMiscData(`StartRoom`); charStartRoomId != nil {
			if rId, ok := charStartRoomId.(int); ok {
				toRoomId = rId
			}
		}

		// If still StartRoomIdAlias, use config value
		if toRoomId == StartRoomIdAlias && cfg.StartRoom != 0 {
			toRoomId = int(cfg.StartRoom)
		}

		// If toRomoId is zero after all this, default to 1
		if toRoomId == 0 {
			toRoomId = 1
		}
	}

	newRoom := LoadRoom(toRoomId)
	if newRoom == nil {
		return fmt.Errorf(`room %d not found`, toRoomId)
	}

	// Instance access control: block unauthorized entry to instanced zones
	if !MayEnterInstance(userId, toRoomId) {
		if user != nil {
			user.SendText(messaging.CategoryError, `<ansi fg="red">The portal's energy pushes you back. It wasn't opened for you.</ansi>`)
		}
		return ErrInstanceAccessDenied
	}

	// r.prepare locks, so do it before the upcoming lock
	if len(newRoom.players) == 0 {
		newRoom.Prepare(true)
	}

	fromRoomId := user.Character.RoomId
	if currentRoom != nil {
		currentRoom.MarkVisited(userId, VisitorUser, 1)
		if len, _ := currentRoom.RemovePlayer(userId); len < 1 {
			delete(roomManager.roomsWithUsers, currentRoom.RoomId)
		}
	}

	newRoom.MarkVisited(userId, VisitorUser)

	//
	// Apply any mutators from the zone or room
	// This will only add mutators that the player
	// doesn't already have.
	//
	for mut := range newRoom.ActiveMutators {
		spec := mut.GetSpec()
		if len(spec.PlayerConditionIds) == 0 {
			continue
		}
		for _, conditionId := range spec.PlayerConditionIds {
			if !user.Character.HasCondition(conditionId) {
				user.AddCondition(conditionId, `area`)
			}
		}
	}
	//
	// Done adding mutator conditions
	//

	user.Character.RoomId = newRoom.RoomId
	user.Character.Zone = newRoom.Zone
	user.Character.RememberRoom(newRoom.RoomId) // Mark this room as remembered.

	// #637: nobody arrives seated. Every player move ends here (walking,
	// flee, recall, teleport, summon, quest and script moves, respawn), so
	// a sitter stands silently once the move is committed; Room.AddMob is
	// the mob twin.
	user.Character.StandForMove()

	playerCt := newRoom.AddPlayer(userId)
	roomManager.roomsWithUsers[newRoom.RoomId] = playerCt

	// Lighting plan 5a: the arrival's adjustable lights trim to their eyes
	// now, before anything reads the room, so arrivals trim in entry order.
	newRoom.TrimLightFor(user.Character)

	events.AddToQueue(events.RoomChange{
		UserId:     userId,
		FromRoomId: fromRoomId,
		ToRoomId:   newRoom.RoomId,
		Unseen:     user.Character.IsHidden(),
		Cause:      cause,
	})

	// Companion follow: move every live companion of this user into the
	// new room. Aborts in-progress casts. Registered callback — may be
	// nil during early startup or in tests that don't wire it.
	if companionTransport != nil && fromRoomId != newRoom.RoomId {
		companionTransport(userId, fromRoomId, newRoom.RoomId)
	}

	return nil
}

// skipRecentlyVisited means ignore rooms with recent visitors
// minimumItemCt is the minimum items in the room to care about it
func GetRoomWithMostItems(skipRecentlyVisited bool, minimumItemCt int, minimumGoldCt int) (roomId int, itemCt int) {

	lgConfig := configs.GetLootGoblinConfig()
	goblinZone := ``
	if goblinRoomId := int(lgConfig.RoomId); goblinRoomId != 0 {
		if goblinRoom := LoadRoom(int(lgConfig.RoomId)); goblinRoom != nil {
			goblinZone = goblinRoom.Zone
		}
	}

	topItemRoomId, topItemCt := 0, 0
	topGoldRoomId, topGoldCt := 0, 0

	for cRoomId, cRoom := range roomManager.rooms {
		// Don't include goblin trash zone items
		if cRoom.Zone == goblinZone {
			continue
		}

		iCt := len(cRoom.Items)

		if iCt < minimumItemCt && cRoom.Gold < minimumGoldCt {
			continue
		}

		if iCt > topItemCt {
			if skipRecentlyVisited && cRoom.HasRecentVisitors() {
				continue
			}
			topItemRoomId = cRoomId
			topItemCt = iCt
		}

		if cRoom.Gold > topGoldCt {
			if skipRecentlyVisited && cRoom.HasRecentVisitors() {
				continue
			}
			topGoldRoomId = cRoomId
			topGoldCt = cRoom.Gold
		}
	}

	if topItemRoomId == 0 && topGoldCt > 0 {
		return topGoldRoomId, topGoldCt
	}

	return topItemRoomId, topItemCt
}

func GetRoomsWithPlayers() []int {

	deleteKeys := []int{}
	roomsWithPlayers := []int{}

	for roomId := range roomManager.roomsWithUsers {
		roomsWithPlayers = append(roomsWithPlayers, roomId)
	}

	for i, roomId := range slices.Backward(roomsWithPlayers) {
		if r := LoadRoom(roomId); r != nil {
			if len(r.players) < 1 {
				roomsWithPlayers = append(roomsWithPlayers[:i], roomsWithPlayers[i+1:]...)
				deleteKeys = append(deleteKeys, roomId)
				continue
			}
		}
	}

	if len(deleteKeys) > 0 {

		for _, roomId := range deleteKeys {
			delete(roomManager.roomsWithUsers, roomId)
		}

	}

	return roomsWithPlayers
}

func GetRoomsWithMobs() []int {

	var roomsWithMobs []int = make([]int, len(roomManager.roomsWithMobs))
	i := 0
	for roomId := range roomManager.roomsWithMobs {
		roomsWithMobs[i] = roomId
		i++
	}

	return roomsWithMobs
}

// Saves a room to disk and unloads it from memory
func removeRoomFromMemory(r *Room) {

	room, ok := roomManager.rooms[r.RoomId]

	if !ok {
		return
	}

	if len(room.players) > 0 {
		return
	}

	// Don't unload rooms that contain essential living-economy mobs (foragers,
	// caravan crew). Their BTree state lives in the in-memory mob instance —
	// destroying them resets the state machine and breaks the cycle they're
	// supposed to be running. Memory cost is small: typically <20 rooms pinned
	// across the world at any moment.
	if roomHasEssentialMob(room) {
		return
	}

	keptMobs := room.mobs[:0:0]
	for _, mobInstanceId := range room.mobs {
		m := mobs.GetInstance(mobInstanceId)
		// Ghost-guards: a scheduled/patrolling mob may be listed here but have
		// already moved on (its Character.RoomId points elsewhere); its
		// schedule/patrol executor owns it in its current room, so destroying
		// it here would orphan-kill it. Drop the stale listing without
		// destroying the instance.
		if m != nil && m.Character.RoomId != room.RoomId {
			continue
		}
		// Persistence: save goal progress (gold/equipment/plan-state) before
		// destroying, so a purchase made since the last periodic save survives
		// the perf despawn. Gated internally (no-op for unchanged mobs). A save
		// failure must not block room unload.
		if m != nil {
			if err := mobs.SaveMobInstance(m); err != nil {
				mudlog.Error("removeRoomFromMemory", "save_instance", mobInstanceId, "error", err)
			}
		}
		mobs.DestroyInstance(mobInstanceId)
		keptMobs = append(keptMobs, mobInstanceId)
	}
	room.mobs = keptMobs

	for _, spawnDetails := range room.SpawnInfo {
		if spawnDetails.InstanceId > 0 {

			if m := mobs.GetInstance(spawnDetails.InstanceId); m != nil {
				if m.Character.RoomId == room.RoomId {
					if err := mobs.SaveMobInstance(m); err != nil {
						mudlog.Error("removeRoomFromMemory", "save_spawn_instance", spawnDetails.InstanceId, "error", err)
					}
					mobs.DestroyInstance(spawnDetails.InstanceId)
				}
			}

		}
	}

	SaveRoomInstance(*room)
	rememberLocks(room)

	// Its fixtures stop lighting it and the item tick stops visiting it
	// (lighting 5e); a reload mints fresh item UUIDs and re-indexes.
	itemlight.ClearRoom(r.RoomId)
	items.DropRoomHolder(r.RoomId)

	delete(roomManager.rooms, r.RoomId)
}

func getRoomFromMemory(roomId int) *Room {
	return roomManager.rooms[roomId]
}

// Loads a room from disk and stores in memory
func addRoomToMemory(room *Room, forceOverWrite ...bool) error {

	if len(forceOverWrite) > 0 && forceOverWrite[0] {
		ClearRoomCache(room.RoomId)
	}

	if _, ok := roomManager.rooms[room.RoomId]; ok {
		return fmt.Errorf(`room %d is already stored in memory`, room.RoomId)
	}

	// Its locks pick up the rotation and open state they had when the room
	// last left memory this boot (lock_memory.go).
	restoreLocks(room)

	// Automatically set the last visitor to now (reset the unload timer)
	room.lastVisited = util.GetRoundCount()

	// Save to room cache lookup
	roomManager.rooms[room.RoomId] = room

	// Save filepath to cache
	roomManager.setCachedFilePathIfAbsent(room.RoomId, room.Filepath())
	setTemplateZone(room.RoomId, room.Zone)

	// Track whatever the last room id created is so we know what to number the next one.
	if room.RoomId < ephemeralRoomIdMinimum && room.RoomId >= GetNextRoomId() {
		SetNextRoomId(room.RoomId + 1)
	}

	//
	zoneInfo, ok := roomManager.zones[room.Zone]
	if !ok {
		zoneInfo = &ZoneConfig{
			Name:    room.Zone,
			RoomId:  room.RoomId,
			RoomIds: make(map[int]struct{}),
		}
	}

	// Populate the room present lookup in the zone info
	zoneInfo.RoomIds[room.RoomId] = struct{}{}

	roomManager.zones[room.Zone] = zoneInfo

	// A room loading with a treed item on its floor (a fixture kept by its
	// instance file) joins the item tick, and its fixtures are evaluated at
	// once (lighting 5e). Last, so the room is already findable.
	room.indexTreedFloor()

	return nil
}

func GetZoneRoot(zone string) (int, error) {

	if zoneInfo, ok := roomManager.zones[zone]; ok {
		// An instanced zone names its first room as entry_room and leaves
		// roomid unset; without this the root read as room 0 and the boot
		// map check crawled another zone's map instead.
		if zoneInfo.RoomId == 0 && zoneInfo.EntryRoom != 0 {
			return zoneInfo.EntryRoom, nil
		}
		return zoneInfo.RoomId, nil
	}

	return 0, fmt.Errorf("zone %s does not exist.", zone)
}

func GetZoneConfig(zone string) *ZoneConfig {
	return roomManager.zones[zone]
}

// LoadedRoomCount reports how many rooms are currently held in memory.
//
// This is the input to autosave cost: SaveAllRooms iterates this set, so the
// loaded-set size IS the write count. Exported for the autosave instrumentation
// added in roadmap chunk 3.6a (finding 36).
func LoadedRoomCount() int {
	return len(roomManager.rooms)
}

func IsRoomLoaded(roomId int) bool {
	_, ok := roomManager.rooms[roomId]
	return ok
}

func ZoneStats(zone string) (rootRoomId int, totalRooms int, err error) {

	if zoneInfo, ok := roomManager.zones[zone]; ok {
		return zoneInfo.RoomId, len(zoneInfo.RoomIds), nil
	}

	return 0, 0, fmt.Errorf("zone %s does not exist.", zone)
}

func ZoneNameSanitize(zone string) string {
	if zone == "" {
		return ""
	}
	// Convert spaces to underscores
	zone = strings.ReplaceAll(zone, " ", "_")
	// Lowercase it all, and add a slash at the end
	return strings.ToLower(zone)
}

func ZoneToFolder(zone string) string {
	zone = ZoneNameSanitize(zone)
	// Lowercase it all, and add a slash at the end
	return zone + "/"
}

func ValidateZoneName(zone string) error {
	if zone == "" {
		return nil
	}

	if !regexp.MustCompile(`^[a-zA-Z0-9_ ]+$`).MatchString(zone) {
		return errors.New("allowable characters in zone name are letters, numbers, spaces, and underscores")
	}

	return nil
}

func FindZoneName(zone string) string {

	if _, ok := roomManager.zones[zone]; ok {
		return zone
	}

	for zoneName := range roomManager.zones {
		if strings.Contains(strings.ToLower(zoneName), strings.ToLower(zone)) {
			return zoneName
		}
	}

	return ""
}

func GetZoneBiome(zone string) string {

	if z, ok := roomManager.zones[zone]; ok {
		return z.DefaultBiome
	}

	return ``
}

// IsZoneNonCartesian reports the non_cartesian flag for a zone (false if unknown).
func IsZoneNonCartesian(zoneName string) bool {
	if z, ok := roomManager.zones[zoneName]; ok {
		return z.NonCartesian
	}
	return false
}

func MoveToZone(roomId int, newZoneName string) error {

	tplRoom := LoadRoomTemplate(roomId)

	if tplRoom == nil {
		return errors.New("room doesn't exist")
	}

	oldZoneName := tplRoom.Zone
	oldZoneInfo, ok := roomManager.zones[oldZoneName]
	if !ok {
		return errors.New("old zone doesn't exist")
	}
	oldFilePath := fmt.Sprintf("%s/rooms/%s", configs.GetFilePathsConfig().DataFiles.String(), tplRoom.Filepath())
	oldInstanceFilePath := fmt.Sprintf("%s/rooms.instances/%s", configs.GetFilePathsConfig().DataFiles.String(), tplRoom.Filepath())

	newZoneInfo, ok := roomManager.zones[newZoneName]
	if !ok {
		return errors.New("new zone doesn't exist")
	}

	if oldZoneInfo.RoomId == roomId {
		return errors.New("can't move the root room of a zone")
	}

	tplRoom.Zone = newZoneName
	newFilePath := fmt.Sprintf("%s/rooms/%s", configs.GetFilePathsConfig().DataFiles.String(), tplRoom.Filepath())
	newInstanceFilePath := fmt.Sprintf("%s/rooms.instances/%s", configs.GetFilePathsConfig().DataFiles.String(), tplRoom.Filepath())

	if err := os.Rename(oldFilePath, newFilePath); err != nil {
		return err
	}

	os.Rename(oldInstanceFilePath, newInstanceFilePath)

	delete(oldZoneInfo.RoomIds, roomId)
	roomManager.zones[oldZoneName] = oldZoneInfo

	newZoneInfo.RoomIds[roomId] = struct{}{}
	roomManager.zones[newZoneName] = newZoneInfo
	// The file has moved, so the index moves with it here, not only when
	// SaveRoomTemplate reaches addRoomToMemory (it returns early on a
	// failed write).
	setTemplateZone(roomId, newZoneName)

	SaveRoomTemplate(*tplRoom)

	return nil
}

// CreateZone builds a zone (`build zone The Arctic`, GMCP Build.Zone.Create)
// and populates it with one empty room. The name must pass ValidateZoneName,
// because the zone's folders are named after it.
func CreateZone(zoneName string) (roomId int, err error) {

	zoneName = strings.TrimSpace(zoneName)

	if len(zoneName) < 2 {
		return 0, errors.New("zone name must be at least 2 characters")
	}

	if err := ValidateZoneName(zoneName); err != nil {
		return 0, err
	}

	if zoneInfo, ok := roomManager.zones[zoneName]; ok {
		return zoneInfo.RoomId, errors.New("zone already exists")
	}

	// Two display names can sanitize onto one folder; without this the
	// os.Mkdir below lands on a live zone's directory.
	if clash := ZoneFolderCollision(zoneName, GetAllZoneNames()); clash != "" {
		return 0, fmt.Errorf("zone folder %q is already used by zone %q", ZoneNameSanitize(zoneName), clash)
	}

	zoneInfo := NewZoneConfig(zoneName)

	roomsRoot := util.FilePath(configs.GetFilePathsConfig().DataFiles.String(), "/", "rooms")
	zoneFolder := util.FilePath(roomsRoot, "/", ZoneToFolder(zoneName))
	if err := os.Mkdir(zoneFolder, 0755); err != nil {
		return 0, err
	}

	// SaveFlatFile joins basePath with zoneInfo.Filepath() (which already
	// includes the zone subfolder), so the base must be the rooms ROOT — passing
	// zoneFolder here double-nests to rooms/<zone>/<zone>/zone-config.yaml, which
	// then boots as a duplicate zone id. Matches SaveZoneConfig's base.
	if err := fileloader.SaveFlatFile[*ZoneConfig](roomsRoot, zoneInfo); err != nil {
		return 0, err
	}

	roomManager.zones[zoneName] = zoneInfo

	instanceZoneFolder := util.FilePath(configs.GetFilePathsConfig().DataFiles.String(), "/", "rooms.instances", "/", ZoneToFolder(zoneName))
	if err := os.Mkdir(instanceZoneFolder, 0755); err != nil {
		return 0, err
	}

	newRoom := NewRoom(zoneName)

	if err := newRoom.Validate(); err != nil {
		return 0, err
	}

	addRoomToMemory(newRoom)

	// save to the flat file
	SaveRoomTemplate(*newRoom)

	// Point the zone-config at its entrance room. Without this the zone's root
	// RoomId stays 0, so GetZoneRoot returns 0 and nothing in the zone is ever
	// recognised as its root — which makes the starter room look like ordinary
	// content and leaves the zone permanently undeletable. The web zone-create
	// path patched this up after the fact; the in-game `build zone` command did
	// not, so it belongs here.
	zoneInfo.RoomId = newRoom.RoomId
	if err := fileloader.SaveFlatFile[*ZoneConfig](roomsRoot, zoneInfo); err != nil {
		return 0, err
	}
	roomManager.zones[zoneName] = zoneInfo

	// write room to the folder under the new ID
	return newRoom.RoomId, nil
}

// #build room north
// Build a room to a specific direction, and connect it by exit name
// You still need to visit that room and connect it the opposite way
func BuildRoom(fromRoomId int, exitName string, mapDirection ...string) (room *Room, err error) {

	exitName = strings.TrimSpace(exitName)
	exitMapDirection := exitName

	if len(mapDirection) > 0 {
		exitMapDirection = mapDirection[0]
	}

	fromRoom := LoadRoomTemplate(fromRoomId)
	if fromRoom == nil {
		return nil, fmt.Errorf(`room %d not found`, fromRoomId)
	}

	if _, ok := fromRoom.Exits[exitName]; ok {
		return nil, fmt.Errorf(`this room already has a %s exit`, exitName)
	}

	newRoom := NewRoom(fromRoom.Zone)
	if err := newRoom.Validate(); err != nil {
		return nil, fmt.Errorf("BuildRoom(%d, %s, %s): %w", fromRoomId, exitName, exitMapDirection, err)
	}

	newRoom.Title = fromRoom.Title
	newRoom.Description = fromRoom.Description
	newRoom.MapSymbol = fromRoom.MapSymbol
	newRoom.MapLegend = fromRoom.MapLegend
	newRoom.Biome = fromRoom.Biome

	if len(fromRoom.IdleMessages) > 0 {
		//newRoom.IdleMessages = fromRoom.IdleMessages
	}

	mudlog.Info("Connecting room", "fromRoom", fromRoom.RoomId, "newRoom", newRoom.RoomId, "exitName", exitName)

	// connect the old room to the new room
	newExit := exit.RoomExit{RoomId: newRoom.RoomId, Secret: false}
	if exitMapDirection != exitName {
		newExit.MapDirection = exitMapDirection
	}
	fromRoom.Exits[exitName] = newExit

	// Add the new room to memory.
	addRoomToMemory(newRoom)

	// Update the memory for the source room
	addRoomToMemory(fromRoom, true)

	SaveRoomTemplate(*fromRoom)
	SaveRoomTemplate(*newRoom)

	return newRoom, nil
}

// #build exit north 1337
// Build an exit in the current room that links to room by id
// You still need to visit that room and connect it the opposite way
func ConnectRoom(fromRoomId int, toRoomId int, exitName string, mapDirection ...string) error {

	// exitname will be "north"
	exitName = strings.TrimSpace(exitName)
	exitMapDirection := exitName
	// Return direction will be "north" or "north-x2"
	if len(mapDirection) > 0 {
		exitMapDirection = mapDirection[0]
	}

	fromRoom := LoadRoomTemplate(fromRoomId)
	if fromRoom == nil {
		return fmt.Errorf(`room %d not found`, fromRoomId)
	}

	toRoom := LoadRoomTemplate(toRoomId)
	if toRoom == nil {
		return fmt.Errorf(`room %d not found`, toRoomId)
	}

	// connect the old room to the new room
	newExit := exit.RoomExit{RoomId: toRoom.RoomId, Secret: false}
	if exitMapDirection != exitName {
		newExit.MapDirection = exitMapDirection
	}
	fromRoom.Exits[exitName] = newExit

	SaveRoomTemplate(*fromRoom)
	// Through addRoomToMemory, as BuildRoom does, so the room it replaces
	// hands its lock state on (ClearRoomCache remembers, restoreLocks puts
	// it back; lock_memory.go).
	return addRoomToMemory(fromRoom, true)
}

func GetRoomCount(zoneName string) int {

	zoneInfo, ok := roomManager.zones[zoneName]
	if !ok {
		return 0
	}

	return len(zoneInfo.RoomIds)
}

func LoadDataFiles() {

	if len(roomManager.zones) > 0 {
		mudlog.Info("rooms.LoadDataFiles()", "msg", "skipping reload of room files, rooms shouldn't be hot reloaded from flatfiles.")
		return
	}

	if err := loadAllRoomZones(); err != nil {
		panic(fmt.Errorf("filepath: rooms: %w", err))
	}

}

// roomHasEssentialMob returns true if any mob currently in the room is
// essential (drives a living-economy system such as foragers or caravan crew).
// Used by RoomMaintenance and removeRoomFromMemory to pin rooms containing
// these mobs so their in-memory BTree state is never destroyed by the
// idle-unload cycle.
func roomHasEssentialMob(r *Room) bool {
	for _, mobInstanceId := range r.mobs {
		if m := mobs.GetInstance(mobInstanceId); m != nil && m.IsEssential() {
			return true
		}
	}
	return false
}
