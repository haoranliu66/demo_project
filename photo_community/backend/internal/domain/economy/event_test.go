package economy

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestEconomyEventJSON(t *testing.T) {
	event := EconomyEvent{
		EventID: "view:2:9:20260615", UserID: 9007199254740993,
		ResourceID: 9007199254740994, ActionType: ActionViewDeduct,
		PointsDelta: -5000, Timestamp: 1781532000, TraceID: "trace-1",
	}
	value, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	jsonValue := string(value)
	for _, expected := range []string{
		`"user_id":"9007199254740993"`,
		`"resource_id":"9007199254740994"`,
		`"points_delta":"-5000"`,
		`"action_type":"VIEW_DEDUCT"`,
		`"trace_id":"trace-1"`,
	} {
		if !strings.Contains(jsonValue, expected) {
			t.Fatalf("missing %s in %s", expected, jsonValue)
		}
	}
}
