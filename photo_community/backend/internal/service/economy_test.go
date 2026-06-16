package service

import (
	"context"
	"errors"
	"testing"
	"time"

	domainabac "photo-community-backend/internal/domain/abac"
	"photo-community-backend/internal/domain/economy"
	domainpost "photo-community-backend/internal/domain/post"
)

type fakeEconomyProducer struct {
	events []economy.EconomyEvent
	err    error
}

func (p *fakeEconomyProducer) PublishEconomyEvent(_ context.Context, event economy.EconomyEvent) error {
	if p.err != nil {
		return p.err
	}
	p.events = append(p.events, event)
	return nil
}

func (p *fakeEconomyProducer) Close() error { return nil }

type fakePointsStore struct {
	points int64
}

func (f fakePointsStore) GetUserPoints(context.Context, int64) (int64, error) {
	return f.points, nil
}

func TestPublishPostView(t *testing.T) {
	producer := &fakeEconomyProducer{}
	service := NewEconomyService(producer)
	fixedTime := time.Date(2026, 6, 15, 14, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return fixedTime }
	post := &domainpost.PostResource{ID: 9, OwnerID: 1, ReqPoints: 5000}

	if err := service.PublishPostView(context.Background(), 2, post, "trace-1"); err != nil {
		t.Fatal(err)
	}
	if len(producer.events) != 1 {
		t.Fatalf("expected one event, got %d", len(producer.events))
	}
	event := producer.events[0]
	if event.EventID != "view:2:9:20260615" || event.UserID != 2 || event.ResourceID != 9 ||
		event.ActionType != economy.ActionViewDeduct || event.PointsDelta != -5000 ||
		event.Timestamp != fixedTime.Unix() || event.TraceID != "trace-1" {
		t.Fatalf("unexpected event: %+v", event)
	}
}

func TestViewDeductEventIDIsStablePerDay(t *testing.T) {
	first := ViewDeductEventID(2, 9, time.Date(2026, 6, 15, 1, 0, 0, 0, time.UTC))
	second := ViewDeductEventID(2, 9, time.Date(2026, 6, 15, 23, 59, 0, 0, time.UTC))
	if first != second || first != "view:2:9:20260615" {
		t.Fatalf("unexpected IDs: %q %q", first, second)
	}
}

func TestPublishPostPublish(t *testing.T) {
	producer := &fakeEconomyProducer{}
	service := NewEconomyService(producer, fakePointsStore{points: PublishFee})
	fixedTime := time.Date(2026, 6, 15, 14, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return fixedTime }
	if err := service.PublishPostPublish(context.Background(), 2, 9, "trace-publish"); err != nil {
		t.Fatal(err)
	}
	if len(producer.events) != 1 {
		t.Fatalf("expected one event, got %d", len(producer.events))
	}
	event := producer.events[0]
	if event.EventID != "publish:9" || event.ActionType != economy.ActionPublishDeduct ||
		event.PointsDelta != -PublishFee || event.UserID != 2 || event.ResourceID != 9 {
		t.Fatalf("unexpected publish event: %+v", event)
	}
}

func TestPublishPostPublishRejectsInsufficientPoints(t *testing.T) {
	producer := &fakeEconomyProducer{}
	service := NewEconomyService(producer, fakePointsStore{points: PublishFee - 1})
	err := service.PublishPostPublish(context.Background(), 2, 9, "trace")
	if !errors.Is(err, domainabac.ErrInsufficientFunds) {
		t.Fatalf("expected insufficient funds, got %v", err)
	}
	if len(producer.events) != 0 {
		t.Fatal("unexpected publish event")
	}
}

func TestEconomyProducerFailureIsWrapped(t *testing.T) {
	service := NewEconomyService(&fakeEconomyProducer{err: errors.New("kafka unavailable")})
	err := service.PublishPostView(context.Background(), 2, &domainpost.PostResource{ID: 9, OwnerID: 1, ReqPoints: 500}, "trace")
	if !errors.Is(err, ErrEconomyPublishFailed) {
		t.Fatalf("expected publish failure, got %v", err)
	}
}

func TestPublishPostViewSkipsOwnerAndFreeResource(t *testing.T) {
	producer := &fakeEconomyProducer{}
	service := NewEconomyService(producer)
	post := &domainpost.PostResource{ID: 9, OwnerID: 1, ReqPoints: 5000}
	if err := service.PublishPostView(context.Background(), 1, post, "trace"); err != nil {
		t.Fatal(err)
	}
	post.ReqPoints = 0
	if err := service.PublishPostView(context.Background(), 2, post, "trace"); err != nil {
		t.Fatal(err)
	}
	if len(producer.events) != 0 {
		t.Fatalf("expected no events, got %d", len(producer.events))
	}
}
