package economy

import "errors"

type EconomyEvent struct {
	EventID     string `json:"event_id"`
	UserID      int64  `json:"user_id,string"`
	ResourceID  int64  `json:"resource_id,string"`
	ActionType  string `json:"action_type"`
	PointsDelta int64  `json:"points_delta,string"`
	Timestamp   int64  `json:"timestamp"`
	TraceID     string `json:"trace_id"`
}

const (
	ActionViewDeduct    = "VIEW_DEDUCT"
	ActionPublishDeduct = "PUBLISH_DEDUCT"
	ActionShareReward   = "SHARE_REWARD"
)

var (
	ErrInvalidEvent        = errors.New("invalid economy event")
	ErrInsufficientBalance = errors.New("insufficient balance")
)
