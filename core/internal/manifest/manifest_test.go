package manifest_test

import (
	"testing"

	"hostnow/core/internal/manifest"
)

func TestCollectionSchemaCannotFetchExternalResources(t *testing.T) {
	m, err := manifest.Parse([]byte(`{
		"id":"external-schema",
		"collections":{"responses":{"scope":"append_only","schema":{"$ref":"https://schemas.invalid/survey.json"}}}
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if err := m.CompileSchemas(); err == nil {
		t.Fatal("expected external schema references to be rejected")
	}
}

func TestManifest_EnforcesHardCaps(t *testing.T) {
	raw := []byte(`{
		"id": "over-limit-site",
		"name": "Over Limit",
		"version": "1.0.0",
		"type": "party_game",
		"realtime": {
			"enabled": true,
			"max_ws_message_kb": 999,
			"max_ws_msg_per_sec": 999
		},
		"limits": {
			"max_db_size_mb": 500,
			"max_payload_kb": 1024,
			"max_sessions": 9999,
			"rate_limit_per_sec": 999
		}
	}`)

	m, err := manifest.Parse(raw)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if m.Limits.MaxDBSizeMB != manifest.HardMaxDBSizeMB {
		t.Errorf("MaxDBSizeMB not clamped: got %d", m.Limits.MaxDBSizeMB)
	}
	if m.Limits.MaxPayloadKB != manifest.HardMaxPayloadKB {
		t.Errorf("MaxPayloadKB not clamped: got %d", m.Limits.MaxPayloadKB)
	}
	if m.Limits.MaxSessions != manifest.HardMaxSessions {
		t.Errorf("MaxSessions not clamped: got %d", m.Limits.MaxSessions)
	}
	if m.Limits.RateLimitPerSec != manifest.HardMaxRatePerSec {
		t.Errorf("RateLimitPerSec not clamped: got %d", m.Limits.RateLimitPerSec)
	}
	if m.Realtime.MaxWSMessageKB != manifest.HardMaxWSMsgKB {
		t.Errorf("MaxWSMessageKB not clamped: got %d", m.Realtime.MaxWSMessageKB)
	}
	if m.Realtime.MaxWSMsgPerSec != manifest.HardMaxWSMsgPerSec {
		t.Errorf("MaxWSMsgPerSec not clamped: got %d", m.Realtime.MaxWSMsgPerSec)
	}
}
