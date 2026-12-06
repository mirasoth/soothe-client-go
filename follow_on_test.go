package soothe

import (
	"context"
	"testing"
	"time"
)

// TestClient_SendFollowOnConfirm verifies the loop_follow_on notification
// envelope: method, action=confirm, follow_on_id, and as_mode normalization
// (agent default, plan preserved, anything else coerced to agent).
func TestClient_SendFollowOnConfirm(t *testing.T) {
	cases := []struct {
		name   string
		asMode string
		want   string
	}{
		{"empty as_mode defaults to agent", "", "agent"},
		{"plan preserved", "plan", "plan"},
		{"invalid coerced to agent", "yolo", "agent"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ts := newTestServer(testEchoHandler)
			defer ts.Close()

			client := NewClient(wsURL(ts.URL), nil)
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			if err := client.Connect(ctx); err != nil {
				t.Fatalf("connect: %v", err)
			}
			defer func() { _ = client.Close() }()

			if err := client.SendFollowOnConfirm(ctx, "loop-1", "fol_abc123", tc.asMode); err != nil {
				t.Fatalf("SendFollowOnConfirm: %v", err)
			}

			ev, err := client.ReadEvent()
			if err != nil {
				t.Fatalf("read: %v", err)
			}
			if ev["type"] != "notification" {
				t.Fatalf("type: %v", ev["type"])
			}
			if ev["method"] != "loop_follow_on" {
				t.Fatalf("method: %v", ev["method"])
			}
			params, _ := ev["params"].(map[string]interface{})
			if params == nil {
				t.Fatalf("missing params: %v", ev)
			}
			if params["loop_id"] != "loop-1" {
				t.Errorf("loop_id: %v", params["loop_id"])
			}
			if params["follow_on_id"] != "fol_abc123" {
				t.Errorf("follow_on_id: %v", params["follow_on_id"])
			}
			if params["action"] != "confirm" {
				t.Errorf("action: %v", params["action"])
			}
			if params["as_mode"] != tc.want {
				t.Errorf("as_mode: %v, want %v", params["as_mode"], tc.want)
			}
		})
	}
}

// TestClient_SendFollowOnDismiss verifies the dismiss loop_follow_on
// notification carries action=dismiss and no as_mode field.
func TestClient_SendFollowOnDismiss(t *testing.T) {
	ts := newTestServer(testEchoHandler)
	defer ts.Close()

	client := NewClient(wsURL(ts.URL), nil)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Connect(ctx); err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer func() { _ = client.Close() }()

	if err := client.SendFollowOnDismiss(ctx, "loop-1", "fol_abc123"); err != nil {
		t.Fatalf("SendFollowOnDismiss: %v", err)
	}

	ev, err := client.ReadEvent()
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if ev["type"] != "notification" {
		t.Fatalf("type: %v", ev["type"])
	}
	if ev["method"] != "loop_follow_on" {
		t.Fatalf("method: %v", ev["method"])
	}
	params, _ := ev["params"].(map[string]interface{})
	if params == nil {
		t.Fatalf("missing params: %v", ev)
	}
	if params["loop_id"] != "loop-1" {
		t.Errorf("loop_id: %v", params["loop_id"])
	}
	if params["follow_on_id"] != "fol_abc123" {
		t.Errorf("follow_on_id: %v", params["follow_on_id"])
	}
	if params["action"] != "dismiss" {
		t.Errorf("action: %v", params["action"])
	}
	if _, exists := params["as_mode"]; exists {
		t.Errorf("dismiss must not carry as_mode, got %v", params["as_mode"])
	}
}
