//go:build !race

package gmcp

// raceDetectorOn reports whether this test binary was built with -race.
// See skipMeasureUnderRace.
const raceDetectorOn = false
