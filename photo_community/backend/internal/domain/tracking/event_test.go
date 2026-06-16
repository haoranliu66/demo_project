package tracking

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestTrackingEventJSON(t *testing.T) {
	event := TrackingEvent{
		EventID: "uuid-1234", UserID: 9007199254740993,
		EventType: EventShare, ResourceID: 9007199254740994,
		Timestamp: 1718445817000, DeviceID: "device-1",
		IP: "127.0.0.1", TraceID: "trace-1",
		Payload: map[string]any{"source": "post_detail"},
	}
	value, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	body := string(value)
	for _, expected := range []string{
		`"user_id":"9007199254740993"`,
		`"resource_id":"9007199254740994"`,
		`"event_type":"SHARE"`,
		`"device_id":"device-1"`,
		`"source":"post_detail"`,
	} {
		if !strings.Contains(body, expected) {
			t.Fatalf("missing %s in %s", expected, body)
		}
	}
}
