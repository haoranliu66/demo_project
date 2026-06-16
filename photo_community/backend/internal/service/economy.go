package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	domainabac "photo-community-backend/internal/domain/abac"
	"photo-community-backend/internal/domain/economy"
	domainpost "photo-community-backend/internal/domain/post"
	kafkaadapter "photo-community-backend/internal/kafka"
)

type EconomyService struct {
	producer kafkaadapter.EconomyProducer
	users    UserPointsStore
	now      func() time.Time
}

type UserPointsStore interface {
	GetUserPoints(ctx context.Context, userID int64) (int64, error)
}

const PublishFee int64 = 1000

var ErrEconomyPublishFailed = errors.New("economy event publish failed")

func NewEconomyService(producer kafkaadapter.EconomyProducer, userStores ...UserPointsStore) *EconomyService {
	service := &EconomyService{producer: producer, now: time.Now}
	if len(userStores) > 0 {
		service.users = userStores[0]
	}
	return service
}

func (s *EconomyService) PublishPostView(ctx context.Context, userID int64, post *domainpost.PostResource, traceID string) error {
	if post == nil || userID <= 0 {
		return economy.ErrInvalidEvent
	}
	if post.OwnerID == userID || post.ReqPoints <= 0 {
		return nil
	}
	now := s.now()
	event := economy.EconomyEvent{
		EventID: ViewDeductEventID(userID, post.ID, now), UserID: userID, ResourceID: post.ID,
		ActionType: economy.ActionViewDeduct, PointsDelta: -post.ReqPoints,
		Timestamp: now.Unix(), TraceID: traceID,
	}
	if err := s.producer.PublishEconomyEvent(ctx, event); err != nil {
		return fmt.Errorf("%w: %v", ErrEconomyPublishFailed, err)
	}
	return nil
}

func (s *EconomyService) PublishPostPublish(ctx context.Context, userID, postID int64, traceID string) error {
	if userID <= 0 || postID <= 0 || s.users == nil {
		return economy.ErrInvalidEvent
	}
	points, err := s.users.GetUserPoints(ctx, userID)
	if err != nil {
		return err
	}
	if points < PublishFee {
		return domainabac.ErrInsufficientFunds
	}
	event := economy.EconomyEvent{
		EventID: fmt.Sprintf("publish:%d", postID), UserID: userID, ResourceID: postID,
		ActionType: economy.ActionPublishDeduct, PointsDelta: -PublishFee,
		Timestamp: s.now().Unix(), TraceID: traceID,
	}
	if err := s.producer.PublishEconomyEvent(ctx, event); err != nil {
		return fmt.Errorf("%w: %v", ErrEconomyPublishFailed, err)
	}
	return nil
}

func ViewDeductEventID(userID, postID int64, at time.Time) string {
	return fmt.Sprintf("view:%d:%d:%s", userID, postID, at.Format("20060102"))
}
