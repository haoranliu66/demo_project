package kafka

import (
	"context"
	"errors"
	"io"
	"net"
	"time"
)

const (
	initialConsumerBackoff = time.Second
	maxConsumerBackoff     = 10 * time.Second
	producerRetryBackoff   = 300 * time.Millisecond
	producerMaxAttempts    = 3
)

func isContextDone(ctx context.Context, err error) bool {
	return ctx.Err() != nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

func isRetriableKafkaError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	if errors.Is(err, io.EOF) || errors.Is(err, net.ErrClosed) {
		return true
	}

	var netError net.Error
	if errors.As(err, &netError) {
		return true
	}
	return true
}

func nextBackoff(current time.Duration) time.Duration {
	if current <= 0 {
		return initialConsumerBackoff
	}
	current *= 2
	if current > maxConsumerBackoff {
		return maxConsumerBackoff
	}
	return current
}

func sleepBackoff(ctx context.Context, duration time.Duration) bool {
	timer := time.NewTimer(duration)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
