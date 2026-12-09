package questengine

// atStepStart runs every check a step start makes, in order: the explore
// steps already explored (explore.go), the items already held or worn
// (held.go), and the actions already done (early.go). evaluate calls it on
// every quest_granted; it is the one place a step start is handled.
//
// The outermost step start of an evaluation owns the early loop: every step
// start nested inside it only queues its quest, and the outermost drains
// the queue last, once its own explore and held checks are done.
func (e *Engine) atStepStart(d EventDetails, player PlayerState, ctx ActionContext, guard *EvalGuard) NotifyResult {
	outer := guard.early.begin()
	defer guard.early.end(outer)

	result := e.exploreAtStepStart(d, player, ctx, guard)
	result.merge(e.heldAtStepStart(d, player, ctx, guard))
	e.queueEarly(d, guard)
	if outer {
		result.merge(e.drainEarly(d, player, ctx, guard))
	}
	return result
}
