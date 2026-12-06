package soothe

import "testing"

// TestEventConstants_WireParity pins the new event namespace constants
// against the Python client v1.2.6 surface (core/events.py).
func TestEventConstants_WireParity(t *testing.T) {
	cases := []struct {
		name string
		got  string
		want string
	}{
		{"ToolBudgetExhausted", ToolBudgetExhausted, "tool_budget_exhausted"},
		{"EventWiredSubagentStarted", EventWiredSubagentStarted, "soothe.cognition.wired_subagent.started"},
		{"EventWiredSubagentCompleted", EventWiredSubagentCompleted, "soothe.cognition.wired_subagent.completed"},
		{"EventWiredSubagentFailed", EventWiredSubagentFailed, "soothe.cognition.wired_subagent.failed"},
		{"EventWiredSubagentCancelled", EventWiredSubagentCancelled, "soothe.cognition.wired_subagent.cancelled"},
		{"EventIntentClassified", EventIntentClassified, "soothe.cognition.intent.classified"},
		{"EventLoopClarificationRequested", EventLoopClarificationRequested, "soothe.loop.clarification.requested"},
		{"EventLoopClarificationAnswered", EventLoopClarificationAnswered, "soothe.loop.clarification.answered"},
		{"EventLoopClarificationDeferred", EventLoopClarificationDeferred, "soothe.loop.clarification.deferred"},
	}
	for _, tc := range cases {
		if tc.got != tc.want {
			t.Errorf("%s = %q, want %q", tc.name, tc.got, tc.want)
		}
	}
}

// TestEventConstants_ParseNamespace smoke-checks that the new
// clarification relay namespaces parse into loop/clarification/<action>.
func TestEventConstants_ParseNamespace(t *testing.T) {
	domain, component, action, ok := ParseNamespace(EventLoopClarificationRequested)
	if !ok {
		t.Fatalf("ParseNamespace(%q) failed", EventLoopClarificationRequested)
	}
	if domain != "loop" || component != "clarification" || action != "requested" {
		t.Errorf("got %s/%s/%s, want loop/clarification/requested", domain, component, action)
	}
}
