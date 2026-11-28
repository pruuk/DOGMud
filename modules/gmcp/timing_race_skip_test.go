package gmcp

import "testing"

// skipTimingUnderRace skips a timing ratio check in a -race build (#779,
// guard 9). The race detector instruments every memory access and slows the
// two sides of a ratio by different factors, so it moves the ratio and a
// fixed bound would flake. The
// check still runs on every PR: the "Buttons cost timing" step in
// .github/actions/codegen-and-test/action.yml runs it without -race. A test
// that calls this must be named in that step's -run pattern, or it runs
// nowhere in CI.
func skipTimingUnderRace(t *testing.T) {
	t.Helper()
	if raceDetectorOn {
		t.Skip("timing ratio check; runs without -race in the CI \"Buttons cost timing\" step (#779)")
	}
}
