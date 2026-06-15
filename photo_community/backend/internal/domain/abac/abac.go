package abac

import (
	"errors"
	"time"
)

type Subject struct {
	UserID     int64
	Points     int64
	GroupIDs   []int64
	CurrentGeo string
}

type Resource struct {
	ResourceID    int64
	OwnerID       int64
	Status        string
	ReqPoints     int64
	ReqGroupID    int64
	GeoLimitCode  string
	ExplicitAllow bool
}

type Environment struct {
	ReqIP    string
	ReqTime  time.Time
	DeviceID string
}

type Action string

const (
	ActionView     Action = "VIEW"
	ActionEdit     Action = "EDIT"
	ActionShare    Action = "SHARE"
	ActionDownload Action = "DOWNLOAD"

	statusDraft = "DRAFT"
)

var (
	ErrGeoBlocked        = errors.New("geo blocked")
	ErrTimeLocked        = errors.New("time locked")
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrGroupDenied       = errors.New("group denied")
	ErrDraftMode         = errors.New("draft mode")
	ErrForbidden         = errors.New("forbidden")
)

type Engine interface {
	CheckPermission(sub Subject, res Resource, act Action, env Environment) error
}

type engine struct{}

func NewEngine() Engine {
	return &engine{}
}

func (e *engine) CheckPermission(sub Subject, res Resource, act Action, _ Environment) error {
	if sub.UserID > 0 && sub.UserID == res.OwnerID {
		return nil
	}
	if res.Status == statusDraft {
		return ErrDraftMode
	}
	if res.ExplicitAllow && act == ActionView {
		return nil
	}
	if res.GeoLimitCode != "" && sub.CurrentGeo != res.GeoLimitCode {
		return ErrGeoBlocked
	}
	if res.ReqGroupID != 0 && !containsGroup(sub.GroupIDs, res.ReqGroupID) {
		return ErrGroupDenied
	}
	if act == ActionView && res.ReqPoints > 0 && sub.Points < res.ReqPoints {
		return ErrInsufficientFunds
	}
	return nil
}

func containsGroup(groupIDs []int64, required int64) bool {
	for _, groupID := range groupIDs {
		if groupID == required {
			return true
		}
	}
	return false
}
