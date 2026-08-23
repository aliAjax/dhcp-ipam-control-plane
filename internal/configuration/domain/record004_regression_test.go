package domain

import "testing"

func TestMinimalConfigPayloadInitializedD004(t *testing.T) {
	config := (Config{ID: "cfg-1", Version: 1}).EnsurePayload()
	config.Payload["mode"] = "active"
	if config.Payload["mode"] != "active" {
		t.Fatal("payload was not writable")
	}
}
