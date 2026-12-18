package mobs

// GoCommand is the command that walks a mob through exitName. The verb is
// needed: a mob command with the exit's name wins over the exit
// (mobcommands.TryCommand), and Thornwall has an exit named `portal`.
func GoCommand(exitName string) string {
	return `go ` + exitName
}
