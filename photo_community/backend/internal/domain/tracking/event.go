package tracking

type TrackingEvent struct {
	EventID    string         `json:"event_id"`
	UserID     int64          `json:"user_id,string"`
	EventType  string         `json:"event_type"`
	ResourceID int64          `json:"resource_id,string"`
	Timestamp  int64          `json:"timestamp"`
	DeviceID   string         `json:"device_id"`
	IP         string         `json:"ip"`
	TraceID    string         `json:"trace_id"`
	Payload    map[string]any `json:"payload,omitempty"`
}

const (
	EventClick      = "CLICK"
	EventScroll     = "SCROLL"
	EventShare      = "SHARE"
	EventInviteCopy = "INVITE_COPY"
	EventFormSubmit = "FORM_SUBMIT"
)

func ValidEventType(eventType string) bool {
	switch eventType {
	case EventClick, EventScroll, EventShare, EventInviteCopy, EventFormSubmit:
		return true
	default:
		return false
	}
}
