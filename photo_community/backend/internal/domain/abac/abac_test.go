package abac

import (
	"errors"
	"testing"
)

func TestEngineRuleOrder(t *testing.T) {
	engine := NewEngine()
	restricted := Resource{
		ResourceID: 1, OwnerID: 10, Status: "DRAFT", ReqPoints: 100,
		ReqGroupID: 7, GeoLimitCode: "CN-SH",
	}

	tests := []struct {
		name string
		sub  Subject
		res  Resource
		want error
	}{
		{name: "owner bypasses restrictions", sub: Subject{UserID: 10}, res: restricted, want: nil},
		{name: "draft hides before other checks", sub: Subject{UserID: 11}, res: restricted, want: ErrDraftMode},
		{name: "allowlist bypasses published restrictions", sub: Subject{UserID: 11}, res: Resource{Status: "PUBLISHED", ExplicitAllow: true, ReqPoints: 100}, want: nil},
		{name: "geo restriction", sub: Subject{UserID: 11, CurrentGeo: "CN-BJ"}, res: Resource{Status: "PUBLISHED", GeoLimitCode: "CN-SH"}, want: ErrGeoBlocked},
		{name: "group restriction", sub: Subject{UserID: 11, GroupIDs: []int64{8}}, res: Resource{Status: "PUBLISHED", ReqGroupID: 7}, want: ErrGroupDenied},
		{name: "points restriction", sub: Subject{UserID: 11, Points: 99}, res: Resource{Status: "PUBLISHED", ReqPoints: 100}, want: ErrInsufficientFunds},
		{name: "published public resource allowed", sub: Subject{UserID: 11}, res: Resource{Status: "PUBLISHED"}, want: nil},
		{name: "group matched allowed", sub: Subject{UserID: 11, GroupIDs: []int64{7}}, res: Resource{Status: "PUBLISHED", ReqGroupID: 7}, want: nil},
		{name: "geo matched allowed", sub: Subject{UserID: 11, CurrentGeo: "CN-SH"}, res: Resource{Status: "PUBLISHED", GeoLimitCode: "CN-SH"}, want: nil},
		{name: "enough points allowed", sub: Subject{UserID: 11, Points: 100}, res: Resource{Status: "PUBLISHED", ReqPoints: 100}, want: nil},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := engine.CheckPermission(test.sub, test.res, ActionView, Environment{})
			if !errors.Is(err, test.want) {
				t.Fatalf("expected %v, got %v", test.want, err)
			}
		})
	}
}
