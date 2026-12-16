# companionai Context

## Purpose

`internal/companionai` is the seam between the engine and
`modules/aicompanion`, the module that drives bonded AI companions.
`internal/` never imports `modules/`, so the engine calls the functions here
and the implementations are installed at boot.

## API

```go
type AskFunc func(userId int, mobInstanceId int, text string) bool
type RespawnFunc func(userId int, mobId int) int
type IdleFunc func(mobInstanceId int) bool
type RejoinFunc func(userId int) bool
type SnapshotFunc func(userId int) bool
type NpcAskFunc func(ownerUserId int, mobInstanceId int, topicKey string, authorized bool) bool
type BondedFunc func(mobInstanceId int) bool
type HoldFunc func(userId int, mobInstanceId int) bool

func SetAskHandler(f AskFunc)
func RouteAsk(userId int, mobInstanceId int, text string) bool

func SetRespawner(f RespawnFunc)
func RespawnBonded(userId int, mobId int) int

func SetIdleHandler(f IdleFunc)
func RouteIdle(mobInstanceId int) bool

func SetRejoiner(f RejoinFunc)
func Rejoin(userId int) bool

func SetSnapshotter(f SnapshotFunc)
func Snapshot(userId int) bool

func SetNpcAsker(f NpcAskFunc)
func AskNpc(ownerUserId int, mobInstanceId int, topicKey string, authorized bool) bool

func SetBondedCheck(f BondedFunc)
func IsBondedCompanion(mobInstanceId int) bool
func DrivesBonded(mobId int) bool
func SetDrivesCheck(f DrivesFunc)

func SetHolder(f HoldFunc)
func HoldPosition(userId int, mobInstanceId int) bool

// relay.go: the player's own-key relay (player keys, tier 2)
type RelaySendFunc func(userId int, module string, payload []byte) bool
type RelayInboundFunc func(userId int, command string, payload []byte)
type RelayPageFunc func(w http.ResponseWriter, r *http.Request) bool

func SetRelaySender(f RelaySendFunc)
func SendRelay(userId int, module string, payload []byte) bool

func SetRelayInbound(f RelayInboundFunc)
func RelayInbound(userId int, command string, payload []byte)

func SetRelayPage(f RelayPageFunc, origin ...func() string)
func ServeRelayPage(w http.ResponseWriter, r *http.Request) bool
func RelayOrigin() string
```

- `RouteAsk` is called by `internal/usercommands/ask.go` for the player's
  own charmed follower or a bonded companion (every other NPC gets the talk
  redirect, #375). The aicompanion module installs the handler and claims
  asks aimed at companions it drives.
- `AskNpc` is called by the aicompanion module when an owner-authorized
  `sayto` fires. `topicKey` is the info topic the owner's `companion-ask`
  resolved at command time (#375 R13), never the model's words.
  `internal/conversation` installs the handler (`AskForOwner`, from its
  `init`), which plays that topic as the owner choosing it.
- `RouteIdle` is called by `internal/hooks/MobIdle_HandleIdleMobs.go` right
  after the sleeping check. The aicompanion module claims the idle tick of
  every companion it drives, so floor-loot grabs, behaviour-tree idle and
  canned idle emotes never compete with it.
- `Snapshot` is called by the aicompanion module every few rounds and after
  any trade or pickup, so the bonded companion's gear, gold and progression
  are in the owner's user record when the engine autosaves or shuts down.
  (The engine itself snapshots companions only at logout, so a restart
  would otherwise lose a session's purchases and loot.) `internal/hooks`
  installs `SnapshotBondedCompanion`.
- `Rejoin` is called by the aicompanion module when a companion that went
  off on an errand has no known way back to its owner. `internal/hooks`
  installs `RejoinBondedCompanions`, which returns
  `follow.RejoinCompanions`, so the return uses the follow engine's rejoin.
- `RespawnBonded` is called by the aicompanion module when a fallen bonded
  companion has recovered. `internal/hooks` installs the implementation
  (`RespawnBondedCompanion`), because it owns `applyCompanionState`.
- `HoldPosition` is called by `internal/follow` with a companion's mob
  instance: once per companion per owner move (the walk's step,
  `trackAwayCompanions`, `carryCompanions`, `RejoinCompanions`), once per
  companion swept (`SweptAway`), and once per catch-up record every round
  (`sweepTracks`). It must be a pure question with no side effect.
  The aicompanion module installs `holdFollow`, which holds only the bonded
  companion it drives, and only while its owner sneaks; the hold has no
  side effect and queues nothing. Every other companion of the same owner
  follows as before.
- `DrivesBonded(mobId)` is called by `internal/usercommands/dismiss.go`
  with the companion's mob template id. It is true only while a drives
  check is installed (`SetDrivesCheck`, which the aicompanion module does
  only when switched on) and that check says it drives this companion (it
  has the companion's profile). `dismiss` refuses a bonded companion that
  is driven, and lets the owner part with one peacefully that is not. It
  asks by template rather than live instance so a fallen companion, or one
  not yet taken up at login, is still driven.
- `IsBondedCompanion` is also asked by `internal/hooks/mob_area_harm.go`:
  a bonded companion's area harm spell, when it resolves, spares whatever
  her owner (`GetCharmedUserId`) could not harm, by the engine's own
  `mobs.CheckPlayerHarm`, `(*rooms.Room).CanPvp` and party check.

- **The relay seams** carry a companion's model request to the owner's own
  browser and the provider's reply back, for a player running their
  companion on their own key (spec
  `docs/superpowers/specs/completed/2026-09-25-aicompanion-player-keys-design.md`).
  `modules/gmcp` installs the sender (`gmcp.Relay.go`), which returns false
  when the player has no GMCP-negotiated connection; it forwards inbound
  `Companion.Relay.Response`, `.Ready` and `.Gone` to `RelayInbound`. The
  aicompanion module installs the inbound handler and the page (player-keys
  plan Tasks 9 and 11; until then nothing installs them and both are inert).
  `internal/web` `serveTemplate` asks `ServeRelayPage` before anything else,
  so the module alone answers its relay host, and sets a
  `Content-Security-Policy` with `frame-src` = `RelayOrigin()` on the game
  page (`webclient-pure.html`) only. `SetRelayPage(nil)` removes the page
  and its origin together.

## Gotchas

- **Every entry point is nil-safe.** With nothing installed each returns
  "not handled", so the engine behaves as before when the module is absent.
- **Callers hold the mud lock, except for the relay seams.** The seams in
  `companionai.go` run on the game loop; the installed functions must never
  take `util.LockMud()` themselves. The relay seams do NOT: `RelayInbound`
  runs on the player's connection goroutine, `ServeRelayPage` and
  `RelayOrigin` on web request goroutines, and `SendRelay` wherever the
  module makes its model call. So they are stored atomically, and an
  installed inbound handler must touch no game state.
- **No engine imports.** This package imports only the standard library
  (`net/http`, `sync/atomic`) so anything can call it without creating an
  import cycle.

## Consumers

`internal/web` (the relay page and the game page CSP), `modules/gmcp`
(installs the relay sender, forwards relay messages),
`internal/usercommands` (ask, dismiss), `internal/hooks` (installs the
respawner, asks the follow hold), `internal/actions` and `internal/seeders`
(the bonded check), `internal/conversation` (installs the NPC asker),
`modules/aicompanion` (installs the ask handler, the holder and the bonded
check, calls the respawner and the NPC asker).
