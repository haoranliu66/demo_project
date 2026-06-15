package service

import (
	"context"
	"errors"
	"testing"
	"time"

	domainabac "photo-community-backend/internal/domain/abac"
)

type fakeUserAttributes struct {
	points   int64
	groupIDs []int64
}

func (f fakeUserAttributes) GetUserPoints(context.Context, int64) (int64, error) {
	return f.points, nil
}

func (f fakeUserAttributes) GetUserGroupIDs(context.Context, int64) ([]int64, error) {
	return f.groupIDs, nil
}

type fakeABACResources struct {
	resource domainabac.Resource
}

func (f fakeABACResources) GetABACResourceByID(context.Context, int64) (domainabac.Resource, error) {
	return f.resource, nil
}

type fakeAllowlist struct {
	allowed bool
}

type capturingEngine struct {
	subject     domainabac.Subject
	resource    domainabac.Resource
	environment domainabac.Environment
}

func (e *capturingEngine) CheckPermission(subject domainabac.Subject, resource domainabac.Resource, _ domainabac.Action, environment domainabac.Environment) error {
	e.subject = subject
	e.resource = resource
	e.environment = environment
	return nil
}

func (f fakeAllowlist) IsUserAllowed(context.Context, int64, int64) (bool, error) {
	return f.allowed, nil
}

func TestABACServiceAssemblesPostViewAttributes(t *testing.T) {
	resource := domainabac.Resource{
		ResourceID: 10, OwnerID: 1, Status: "PUBLISHED",
		ReqPoints: 5000, ReqGroupID: 7, GeoLimitCode: "CN-SH",
	}
	tests := []struct {
		name      string
		users     fakeUserAttributes
		allowlist fakeAllowlist
		geo       string
		wantErr   error
	}{
		{name: "missing geo", users: fakeUserAttributes{points: 10000, groupIDs: []int64{7}}, geo: "", wantErr: domainabac.ErrGeoBlocked},
		{name: "wrong geo", users: fakeUserAttributes{points: 10000, groupIDs: []int64{7}}, geo: "CN-BJ", wantErr: domainabac.ErrGeoBlocked},
		{name: "wrong group", users: fakeUserAttributes{points: 10000}, geo: "CN-SH", wantErr: domainabac.ErrGroupDenied},
		{name: "insufficient points", users: fakeUserAttributes{points: 4999, groupIDs: []int64{7}}, geo: "CN-SH", wantErr: domainabac.ErrInsufficientFunds},
		{name: "allowlisted", users: fakeUserAttributes{}, allowlist: fakeAllowlist{allowed: true}, geo: "", wantErr: nil},
		{name: "all matched", users: fakeUserAttributes{points: 5000, groupIDs: []int64{7}}, geo: "CN-SH", wantErr: nil},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := NewABACService(domainabac.NewEngine(), test.users, fakeABACResources{resource: resource}, test.allowlist)
			err := service.CheckPostViewPermission(context.Background(), 2, 10, RequestMeta{
				CurrentGeo: test.geo, ReqIP: "127.0.0.1", ReqTime: time.Now(), DeviceID: "device-1",
			})
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("expected %v, got %v", test.wantErr, err)
			}
		})
	}
}

func TestABACServicePassesRequestEnvironment(t *testing.T) {
	engine := &capturingEngine{}
	requestTime := time.Date(2026, 6, 15, 13, 0, 0, 0, time.UTC)
	service := NewABACService(
		engine,
		fakeUserAttributes{points: 10000, groupIDs: []int64{7}},
		fakeABACResources{resource: domainabac.Resource{ResourceID: 10, Status: "PUBLISHED"}},
		fakeAllowlist{allowed: true},
	)
	err := service.CheckPostViewPermission(context.Background(), 2, 10, RequestMeta{
		CurrentGeo: " CN-SH ", ReqIP: "203.0.113.10", ReqTime: requestTime, DeviceID: "device-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if engine.subject.CurrentGeo != "CN-SH" || engine.subject.Points != 10000 || len(engine.subject.GroupIDs) != 1 {
		t.Fatalf("unexpected subject: %+v", engine.subject)
	}
	if !engine.resource.ExplicitAllow {
		t.Fatal("expected explicit allow flag")
	}
	if engine.environment.ReqIP != "203.0.113.10" || engine.environment.DeviceID != "device-1" || !engine.environment.ReqTime.Equal(requestTime) {
		t.Fatalf("unexpected environment: %+v", engine.environment)
	}
}
