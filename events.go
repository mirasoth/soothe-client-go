package soothe

// Client-facing event namespace constants for the Soothe daemon wire protocol.
// Internal catalog types (soothe.internal.*) are server-only and must not be
// referenced from client libraries.

// Plan events
const (
	EventPlanCreated   = "soothe.cognition.plan.created"
	EventPlanReflected = "soothe.cognition.plan.reflected"
)

// Goal events
const (
	EventGoalCreated           = "soothe.cognition.goal.created"
	EventGoalCompleted         = "soothe.cognition.goal.completed"
	EventGoalFailed            = "soothe.cognition.goal.failed"
	EventGoalDeferred          = "soothe.cognition.goal.deferred"
	EventGoalBatchStarted      = "soothe.cognition.goal.batch.started"
	EventGoalReported          = "soothe.cognition.goal.reported"
	EventGoalDirectivesApplied = "soothe.cognition.goal.directives.applied"
)

// Deep research subagent events (built-in wire types)
const (
	EventDeepResearchStarted       = "soothe.subagent.deep_research.started"
	EventDeepResearchProgress      = "soothe.subagent.deep_research.progress"
	EventDeepResearchStepCompleted = "soothe.subagent.deep_research.step.completed"
	EventDeepResearchGatherSummary = "soothe.subagent.deep_research.gather.summary"
	EventDeepResearchCrawlSummary  = "soothe.subagent.deep_research.crawl.summary"
	EventDeepResearchCompleted     = "soothe.subagent.deep_research.completed"
)

// Control-plane wire envelopes (not soothe.* catalog events)
const (
	EventReplayComplete     = "replay_complete"
	EventLoopReattachedWire = "loop_reattached"
)

// Display card ledger frames (UI source of truth)
const (
	EventCardCreated     = "soothe.card.created"
	EventCardUpdated     = "soothe.card.updated"
	EventCardFinalized   = "soothe.card.finalized"
	EventCardReplayBegin = "soothe.card.replay.begin"
	EventCardReplayEnd   = "soothe.card.replay.end"
)

// Tool events (host: soothe.ux.types ESSENTIAL_EVENT_TYPES)
const (
	EventToolStarted   = "soothe.tool.invocation.started"
	EventToolCompleted = "soothe.tool.invocation.completed"
)

// Stream tool call events
const (
	EventStreamToolCallUpdate = "soothe.stream.tool_call.update"
	EventToolCallUpdatesBatch = "tool_call_updates_batch"
)

// StrangeLoop events
const (
	EventStrangeLoopStarted          = "soothe.cognition.strange_loop.started"
	EventStrangeLoopCompleted        = "soothe.cognition.strange_loop.completed"
	EventStrangeLoopPlanDecision     = "soothe.cognition.strange_loop.plan.decision"
	EventStrangeLoopReasoned         = "soothe.cognition.strange_loop.reasoned"
	EventStrangeLoopStepStarted      = "soothe.cognition.strange_loop.step.started"
	EventStrangeLoopStepQueued       = "soothe.cognition.strange_loop.step.queued"
	EventStrangeLoopStepCompleted    = "soothe.cognition.strange_loop.step.completed"
	EventStrangeLoopContextCompacted = "soothe.cognition.strange_loop.context.compacted"
)

// Branch (retry) events — client UX only
const (
	EventBranchCreated      = "soothe.cognition.branch.created"
	EventBranchRetryStarted = "soothe.cognition.branch.retry.started"
)

// Wired specialist lifecycle (orphan SubAgent card)
const (
	EventWiredSubagentStarted   = "soothe.cognition.wired_subagent.started"
	EventWiredSubagentCompleted = "soothe.cognition.wired_subagent.completed"
	EventWiredSubagentFailed    = "soothe.cognition.wired_subagent.failed"
	EventWiredSubagentCancelled = "soothe.cognition.wired_subagent.cancelled"
)

// Intent classification event
const (
	EventIntentClassified = "soothe.cognition.intent.classified"
)

// Clarification relay events
const (
	EventLoopClarificationRequested = "soothe.loop.clarification.requested"
	EventLoopClarificationAnswered  = "soothe.loop.clarification.answered"
	EventLoopClarificationDeferred  = "soothe.loop.clarification.deferred"
)

// Step completion reason codes (wire contract, mirrors the host's
// StepCompletionReport reason vocabulary): ToolBudgetExhausted when the
// per-step tool call budget cut the stream short.
const (
	ToolBudgetExhausted = "tool_budget_exhausted"
)

// Error events
const (
	EventGeneralFailed = "soothe.error.general.failed"
)

// ParseNamespace splits a 4-segment event namespace into its components.
func ParseNamespace(ns string) (domain, component, action string, ok bool) {
	parts := splitNamespace(ns)
	if len(parts) < 4 || parts[0] != "soothe" {
		return "", "", "", false
	}
	if parts[1] == "internal" {
		return "", "", "", false
	}
	return parts[1], parts[2], parts[3], true
}

func splitNamespace(ns string) []string {
	var parts []string
	start := 0
	for i := 0; i < len(ns); i++ {
		if ns[i] == '.' {
			parts = append(parts, ns[start:i])
			start = i + 1
		}
	}
	parts = append(parts, ns[start:])
	return parts
}
