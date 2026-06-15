package service

import (
	"context"
	"errors"
	"strings"
	"time"

	domainabac "photo-community-backend/internal/domain/abac"
	"photo-community-backend/internal/repository"
)

type UserAttributeStore interface {
	GetUserPoints(ctx context.Context, userID int64) (int64, error)
	GetUserGroupIDs(ctx context.Context, userID int64) ([]int64, error)
}

type ABACResourceStore interface {
	GetABACResourceByID(ctx context.Context, postID int64) (domainabac.Resource, error)
}

type ResourceAllowlistStore interface {
	IsUserAllowed(ctx context.Context, resourceID, userID int64) (bool, error)
}

type RequestMeta struct {
	CurrentGeo string
	ReqIP      string
	ReqTime    time.Time
	DeviceID   string
}

type ABACService struct {
	engine    domainabac.Engine
	users     UserAttributeStore
	resources ABACResourceStore
	allowlist ResourceAllowlistStore
}

func NewABACService(engine domainabac.Engine, users UserAttributeStore, resources ABACResourceStore, allowlist ResourceAllowlistStore) *ABACService {
	return &ABACService{engine: engine, users: users, resources: resources, allowlist: allowlist}
}

func (s *ABACService) CheckPostViewPermission(ctx context.Context, userID, postID int64, meta RequestMeta) error {
	if userID <= 0 || postID <= 0 {
		return ErrPostInvalidInput
	}
	points, err := s.users.GetUserPoints(ctx, userID)
	if err != nil {
		return err
	}
	groupIDs, err := s.users.GetUserGroupIDs(ctx, userID)
	if err != nil {
		return err
	}
	resource, err := s.resources.GetABACResourceByID(ctx, postID)
	if errors.Is(err, repository.ErrPostNotFound) {
		return ErrPostNotFound
	}
	if err != nil {
		return err
	}
	resource.ExplicitAllow, err = s.allowlist.IsUserAllowed(ctx, resource.ResourceID, userID)
	if err != nil {
		return err
	}

	subject := domainabac.Subject{
		UserID: userID, Points: points, GroupIDs: groupIDs,
		CurrentGeo: strings.TrimSpace(meta.CurrentGeo),
	}
	environment := domainabac.Environment{ReqIP: meta.ReqIP, ReqTime: meta.ReqTime, DeviceID: meta.DeviceID}
	return s.engine.CheckPermission(subject, resource, domainabac.ActionView, environment)
}
