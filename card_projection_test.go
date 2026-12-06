package soothe_test

import (
	"testing"

	soothe "github.com/mirasoth/soothe-client-go"
)

func contentOf(card map[string]interface{}) string {
	if card == nil {
		return ""
	}
	v, _ := card["content"].(string)
	return v
}

func idOf(card map[string]interface{}) string {
	if card == nil {
		return ""
	}
	v, _ := card["id"].(string)
	return v
}

func TestParseCardCustomPayloadRejectsLegacy(t *testing.T) {
	if got := soothe.ParseCardCustomPayload(map[string]interface{}{
		"type": "card.created",
		"data": map[string]interface{}{"id": "x", "type": "user", "content": "hi"},
	}); got != nil {
		t.Fatal("legacy bare card.* must be rejected")
	}
}

func TestCardProjectionCreateUpdate(t *testing.T) {
	proj := soothe.NewCardProjection()
	if !proj.Apply(map[string]interface{}{
		"type":    soothe.EventCardCreated,
		"card_id": "a1",
		"data": map[string]interface{}{
			"id":      "a1",
			"type":    "assistant",
			"content": "hel",
		},
	}) {
		t.Fatal("created should apply")
	}
	if got := contentOf(proj.Get("a1")); got != "hel" {
		t.Fatalf("content=%q", got)
	}
	if !proj.Apply(map[string]interface{}{
		"type":    soothe.EventCardUpdated,
		"card_id": "a1",
		"data":    map[string]interface{}{"content": "hello"},
	}) {
		t.Fatal("updated should apply")
	}
	if got := contentOf(proj.Get("a1")); got != "hello" {
		t.Fatalf("content=%q", got)
	}
	if !proj.Apply(map[string]interface{}{"type": soothe.EventCardFinalized, "card_id": "a1", "data": map[string]interface{}{}}) {
		t.Fatal("finalized should apply")
	}
}

func TestCardProjectionReplay(t *testing.T) {
	proj := soothe.NewCardProjection()
	_ = proj.Apply(map[string]interface{}{
		"type": soothe.EventCardCreated,
		"data": map[string]interface{}{"id": "old", "type": "user", "content": "x"},
	})
	if !proj.Apply(map[string]interface{}{"type": soothe.EventCardReplayBegin}) {
		t.Fatal("replay begin")
	}
	if !proj.Replaying() || len(proj.Snapshot()) != 0 {
		t.Fatal("replay should clear")
	}
	_ = proj.Apply(map[string]interface{}{
		"type": soothe.EventCardCreated,
		"data": map[string]interface{}{"id": "new", "type": "user", "content": "y"},
	})
	_ = proj.Apply(map[string]interface{}{"type": soothe.EventCardReplayEnd})
	snap := proj.Snapshot()
	if len(snap) != 1 || idOf(snap[0]) != "new" {
		t.Fatalf("snap=%v", snap)
	}
}

func TestIsTurnProgressChunk_CardFrames(t *testing.T) {
	if !soothe.IsTurnProgressChunk("custom", map[string]interface{}{"type": soothe.EventCardCreated}) {
		t.Fatal("soothe.card.created should count as progress")
	}
	if !soothe.IsTurnProgressChunk("custom", map[string]interface{}{"type": soothe.EventCardUpdated}) {
		t.Fatal("soothe.card.updated should count as progress")
	}
}

// TestUpdatableCardFields_StepParity pins the wire-parity fields from the
// Python client v1.2.6 surface: step_context_pct, step_reason, and
// cognition_plan_last_message must be patchable on STEP_PROGRESS /
// COGNITION_REASON cards.
func TestUpdatableCardFields_StepParity(t *testing.T) {
	for _, key := range []string{
		"step_context_pct",
		"step_reason",
		"cognition_plan_last_message",
		"step_retry_attempt",
		"step_retry_max",
		"step_recovered",
		"step_prior_tool_calls",
		"step_prior_duration_ms",
	} {
		if _, ok := soothe.UpdatableCardFields[key]; !ok {
			t.Errorf("UpdatableCardFields missing %q", key)
		}
	}
}

// TestCardProjectionApply_StepParityFields verifies step_context_pct /
// step_reason / cognition_plan_last_message patches land on the projected
// card and non-updatable identity fields (id/type/timestamp) are ignored.
func TestCardProjectionApply_StepParityFields(t *testing.T) {
	proj := soothe.NewCardProjection()
	if !proj.Apply(map[string]interface{}{
		"type": soothe.EventCardCreated,
		"data": map[string]interface{}{
			"id":      "s1",
			"type":    "step_progress",
			"content": "",
		},
	}) {
		t.Fatal("created should apply")
	}
	if !proj.Apply(map[string]interface{}{
		"type":    soothe.EventCardUpdated,
		"card_id": "s1",
		"data": map[string]interface{}{
			"step_progress_phase": "success",
			"step_context_pct":    0.42,
			"step_reason":         soothe.ToolBudgetExhausted,
			"id":                  "hijack",
			"type":                "user",
			"timestamp":           "evil",
			"not_a_real_field":    true,
		},
	}) {
		t.Fatal("updated should apply")
	}
	card := proj.Get("s1")
	if card == nil {
		t.Fatal("card s1 missing")
	}
	if got := card["step_context_pct"]; got != 0.42 {
		t.Errorf("step_context_pct = %v, want 0.42", got)
	}
	if got := card["step_reason"]; got != soothe.ToolBudgetExhausted {
		t.Errorf("step_reason = %v, want %v", got, soothe.ToolBudgetExhausted)
	}
	if got := card["step_progress_phase"]; got != "success" {
		t.Errorf("step_progress_phase = %v, want success", got)
	}
	if got := card["type"]; got != "step_progress" {
		t.Errorf("type = %v, want step_progress (identity must not be patched)", got)
	}
	if got := card["id"]; got != "s1" {
		t.Errorf("id = %v, want s1 (identity must not be patched)", got)
	}
	if _, exists := card["not_a_real_field"]; exists {
		t.Error("unknown field must be dropped from the patch")
	}
}
