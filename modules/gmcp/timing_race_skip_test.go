package gmcp

import "testing"

// skipMeasureUnderRace skips a cost measure that a -race build moves (#779,
// guard 9), saying why in reason. The race detector instruments every
// memory access: it slows the two sides of a timing ratio by different
// factors, and it adds allocations of its own that vary between runs, so a
// timing bound or an exact allocation pin would flake. The measure still
// runs on every PR: the "Buttons cost timing" step in
// .github/actions/codegen-and-test/action.yml runs it without -race and
// without coverage. A test that calls this must be named in that step's
// -run pattern, or it runs nowhere in CI.
func skipMeasureUnderRace(t *testing.T, reason string) {
	t.Helper()
	if raceDetectorOn {
		t.Skip(reason + `; runs without -race in the CI "Buttons cost timing" step (#779)`)
	}
}
