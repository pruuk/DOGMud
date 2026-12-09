package questengine

// EvalGuard provides multiple layers of safety during trigger evaluation.
type EvalGuard struct {
	maxDepth     int
	currentDepth int
	exceeded     bool
	visited      map[string]bool // trigger IDs visited in this chain
	granted      map[string]bool // tokens granted in this chain
	trace        []string        // chain trace for debugging
	early        earlyPass       // the step-start loop for actions done early; see early.go
	skipActorOf  string          // trigger ID whose actor lines this fire leaves out (a look counted in its own turn; fireOneEarly)
}

func NewEvalGuard(maxDepth int) *EvalGuard {
	return &EvalGuard{
		maxDepth: maxDepth,
		visited:  make(map[string]bool),
		granted:  make(map[string]bool),
	}
}

// PushDepth enters one level, or refuses when that would pass the limit. A
// refused push takes no level, because its callers return without PopDepth:
// keeping the increment left the guard a level deep for the rest of the
// chain, refusing every later evaluation that would have fit.
func (g *EvalGuard) PushDepth() bool {
	if g.currentDepth+1 > g.maxDepth {
		g.exceeded = true
		return false
	}
	g.currentDepth++
	return true
}

func (g *EvalGuard) PopDepth() {
	if g.currentDepth > 0 {
		g.currentDepth--
	}
}

func (g *EvalGuard) Depth() int {
	return g.currentDepth
}

func (g *EvalGuard) DepthExceeded() bool {
	return g.exceeded
}

func (g *EvalGuard) MarkVisited(trigId string) bool {
	if g.visited[trigId] {
		return false
	}
	g.visited[trigId] = true
	return true
}

func (g *EvalGuard) MarkGranted(token string) bool {
	if g.granted[token] {
		return false
	}
	g.granted[token] = true
	return true
}

func (g *EvalGuard) AddToTrace(desc string) {
	g.trace = append(g.trace, desc)
}

func (g *EvalGuard) GetTrace() []string {
	return g.trace
}
