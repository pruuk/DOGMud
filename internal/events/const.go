package events

type EventFlag uint64

func (f EventFlag) Has(flag EventFlag) bool {
	return f&flag == flag
}

func (f *EventFlag) Add(flag EventFlag) {
	*f = (*f) &^ flag
}

func (f *EventFlag) Remove(flag EventFlag) {
	*f = (*f) &^ flag
}

const (

	// Not using iota here to avoid accidentally renumbering if they get moved around.
	CmdNone                    EventFlag = 0
	CmdSkipScripts             EventFlag = 0b00000001                      // Skip any scripts that would normally process this command
	CmdSecretly                EventFlag = 0b00000010                      // User beahvior should not be alerted to the room
	CmdIsRequeue               EventFlag = 0b00000100                      // This command was a requeue. The flag is intended to help avoid a infinite requeue loop.
	CmdBlockInput              EventFlag = 0b00001000                      // This command when started sets user input to blocking all commands that don't AllowWhenDowned.
	CmdUnBlockInput            EventFlag = 0b00010000                      // When this command finishes, it will make sure user input is not blocked.
	CmdBlockInputUntilComplete EventFlag = CmdBlockInput | CmdUnBlockInput // SHortcut to include both in one command
	// A follower's step after their leader (any kind internal/follow steps).
	// The follower saw by the leader's light (owner ruling 2026-10-17), and
	// that light left only because the leader stepped first, so TryCommand
	// skips the light-notice check before this step (#620).
	CmdFollowStep EventFlag = 0b00100000

	// A line the player typed (telnet or web client), set only by the world
	// input worker and kept on the player's own macro expansions. Only a
	// typed line may answer a menu or a prompt; an engine-queued command
	// (follow steps, scripts, user.Command) always runs as a command (#375).
	CmdTyped EventFlag = 0b01000000

	// A command a player's client sent: a typed line (telnet or web client),
	// a GMCP Char.Action.Try or Char.Button.Press, or a piece of a macro one
	// of those named. Each counts against the player's pending inputs
	// (Network.MaxPendingInputs, TryAddToQueue) and runs at most one per tick
	// (World.HandleInputEvents). An engine-queued command never carries it.
	CmdFromClient EventFlag = 0b10000000

	// A piece of a macro (world.processInput). It never expands a macro
	// itself, so a macro cannot call itself or another.
	CmdMacroPiece EventFlag = 0b1_00000000

	// A touch button press (#781), set only by modules/gmcp pressButton,
	// always with CmdTyped and CmdFromClient: it runs as typing does and
	// counts and waits as any client command does, but a button is never an
	// answer, so world.processInput drops it while a prompt is open (D13).
	CmdButton EventFlag = 0b10_00000000

	// A touch press in a level that stays open (#779, P1), set only by
	// modules/gmcp pressButtonAs, always with CmdButton. world.processInput
	// queues ButtonLineDone once such a line has run, so the level is
	// rebuilt after its own press and never after another button's line.
	CmdButtonStay EventFlag = 0b100_00000000

	// A party member's step after their leader (follow unification 1.3 step
	// 6). Go prints "You follow the party leader." only for this flag, once
	// its checks pass, so a member who cannot move reads only the refusal.
	// Always sent with CmdFollowStep by internal/follow's dispatchStep.
	CmdPartyStep EventFlag = 0b1000_00000000
)
