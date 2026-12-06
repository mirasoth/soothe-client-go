package soothe

import "strings"

// ParsedCardFrame is one soothe.card.* custom payload after peel.
type ParsedCardFrame struct {
	WireType string
	// CardID is the envelope-level card_id the mutation targets. The daemon
	// sets it on every mutation frame; it wins over any id inside the patch
	// data (patch id is a non-updatable identity field, never a router).
	CardID string
	Card   map[string]interface{}
	Patch  map[string]interface{}
}

var cardMutationTypes = map[string]struct{}{
	EventCardCreated:     {},
	EventCardUpdated:     {},
	EventCardFinalized:   {},
	EventCardReplayBegin: {},
	EventCardReplayEnd:   {},
}

// UpdatableCardFields is the set of card fields callers may mutate via
// soothe.card.updated / soothe.card.finalized patches (parity with the Python
// client's UPDATABLE_FIELDS). Identity fields (id/type/timestamp) are not
// updatable; CardProjection.Apply filters patch keys against this set.
var UpdatableCardFields = map[string]struct{}{
	"content":                      {},
	"tool_status":                  {},
	"tool_output":                  {},
	"tool_expanded":                {},
	"tool_rows_json":               {},
	"skill_expanded":               {},
	"is_streaming":                 {},
	"height_hint":                  {},
	"step_tool_calls_json":         {},
	"step_progress_description":    {},
	"step_progress_phase":          {},
	"step_success":                 {},
	"step_duration_ms":             {},
	"step_tool_call_count":         {},
	"step_summary":                 {},
	"step_retry_attempt":           {},
	"step_retry_max":               {},
	"step_recovered":               {},
	"step_prior_tool_calls":        {},
	"step_prior_duration_ms":       {},
	"step_context_pct":             {},
	"step_reason":                  {},
	"cognition_plan_status":        {},
	"cognition_plan_iteration":     {},
	"cognition_plan_action":        {},
	"cognition_plan_assessment":    {},
	"cognition_plan_strategy":      {},
	"cognition_plan_last_message":  {},
	"cognition_goal_snapshot_json": {},
	"loop_output_phase":            {},
	"diff_file_path":               {},
	"skill_description":            {},
	"skill_body":                   {},
	"skill_args":                   {},
	"plan_review_action":           {},
	"plan_review_comments":         {},
	"plan_markdown":                {},
	"plan_path":                    {},
	"plan_origin_node":             {},
}

// ParseCardCustomPayload parses a custom-mode card frame, or nil if not a card frame.
func ParseCardCustomPayload(data interface{}) *ParsedCardFrame {
	m, ok := data.(map[string]interface{})
	if !ok || m == nil {
		return nil
	}
	wireType := strings.TrimSpace(asString(m["type"]))
	if _, ok := cardMutationTypes[wireType]; !ok {
		return nil
	}
	if wireType == EventCardReplayBegin || wireType == EventCardReplayEnd {
		return &ParsedCardFrame{WireType: wireType, Patch: map[string]interface{}{}}
	}
	payload := map[string]interface{}{}
	if raw, ok := m["data"].(map[string]interface{}); ok && raw != nil {
		for k, v := range raw {
			payload[k] = v
		}
	}
	cardID := strings.TrimSpace(asString(m["card_id"]))
	if cardID == "" {
		cardID = strings.TrimSpace(asString(payload["id"]))
	}
	if wireType == EventCardCreated {
		if payload["type"] == nil || payload["content"] == nil {
			return nil
		}
		if strings.TrimSpace(asString(payload["id"])) == "" && cardID != "" {
			payload["id"] = cardID
		}
		return &ParsedCardFrame{WireType: wireType, CardID: cardID, Card: payload, Patch: map[string]interface{}{}}
	}
	if strings.TrimSpace(asString(payload["id"])) == "" && cardID != "" {
		payload["id"] = cardID
	}
	return &ParsedCardFrame{WireType: wireType, CardID: cardID, Patch: payload}
}

// CardProjection is an in-memory card_id → wire dict map driven by soothe.card.* frames.
type CardProjection struct {
	cards     map[string]map[string]interface{}
	order     []string
	replaying bool
}

// NewCardProjection constructs an empty projection.
func NewCardProjection() *CardProjection {
	return &CardProjection{cards: map[string]map[string]interface{}{}}
}

// Replaying reports whether the projection is between replay.begin and replay.end.
func (p *CardProjection) Replaying() bool {
	return p.replaying
}

// Snapshot returns cards in insertion order.
func (p *CardProjection) Snapshot() []map[string]interface{} {
	out := make([]map[string]interface{}, 0, len(p.order))
	for _, id := range p.order {
		if c, ok := p.cards[id]; ok {
			out = append(out, c)
		}
	}
	return out
}

// Get returns one card by id.
func (p *CardProjection) Get(cardID string) map[string]interface{} {
	return p.cards[cardID]
}

// Apply one custom-mode card payload. Returns true when handled.
func (p *CardProjection) Apply(data interface{}) bool {
	parsed := ParseCardCustomPayload(data)
	if parsed == nil {
		return false
	}
	switch parsed.WireType {
	case EventCardReplayBegin:
		p.replaying = true
		p.cards = map[string]map[string]interface{}{}
		p.order = nil
		return true
	case EventCardReplayEnd:
		p.replaying = false
		return true
	case EventCardCreated:
		if parsed.Card == nil {
			return true
		}
		id := strings.TrimSpace(asString(parsed.Card["id"]))
		if id == "" {
			return true
		}
		if _, exists := p.cards[id]; !exists {
			p.order = append(p.order, id)
		}
		cp := map[string]interface{}{}
		for k, v := range parsed.Card {
			cp[k] = v
		}
		p.cards[id] = cp
		return true
	case EventCardUpdated, EventCardFinalized:
		// Route by the envelope-level card_id; fall back to the patch's id
		// for frames that only carry data.id (Python parse injects the
		// envelope card_id into the patch, so both resolve identically
		// for well-formed daemon frames).
		id := parsed.CardID
		if id == "" {
			id = strings.TrimSpace(asString(parsed.Patch["id"]))
		}
		if id == "" {
			return true
		}
		existing, ok := p.cards[id]
		if !ok {
			return true
		}
		next := map[string]interface{}{}
		for k, v := range existing {
			next[k] = v
		}
		for k, v := range parsed.Patch {
			if _, updatable := UpdatableCardFields[k]; !updatable {
				// Silently ignore non-updatable fields; preserves identity
				// invariants on id/type/timestamp (Python ledger parity).
				continue
			}
			next[k] = v
		}
		p.cards[id] = next
		return true
	}
	return true
}
