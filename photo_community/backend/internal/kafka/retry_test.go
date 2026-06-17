package kafka

import (
	"context"
	"errors"
	"io"
	"net"
	"testing"
	"time"
)

func TestIsRetriableKafkaError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil", err: nil, want: false},
		{name: "eof", err: io.EOF, want: true},
		{name: "net closed", err: net.ErrClosed, want: true},
		{name: "temporary", err: temporaryNetError{}, want: true},
		{name: "context canceled", err: context.Canceled, want: false},
		{name: "context deadline", err: context.DeadlineExceeded, want: false},
		{name: "other broker error", err: errors.New("leader not available"), want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isRetriableKafkaError(tt.err); got != tt.want {
				t.Fatalf("isRetriableKafkaError()=%v want %v", got, tt.want)
			}
		})
	}
}

func TestNextBackoffCapsAtMax(t *testing.T) {
	if got := nextBackoff(0); got != time.Second {
		t.Fatalf("initial backoff=%s", got)
	}
	if got := nextBackoff(8 * time.Second); got != 10*time.Second {
		t.Fatalf("capped backoff=%s", got)
	}
}

type temporaryNetError struct{}

func (temporaryNetError) Error() string   { return "temporary network error" }
func (temporaryNetError) Timeout() bool   { return false }
func (temporaryNetError) Temporary() bool { return true }
