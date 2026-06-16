package repository

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"photo-community-backend/internal/cache"
	domainabac "photo-community-backend/internal/domain/abac"
	domaineconomy "photo-community-backend/internal/domain/economy"
	domainpost "photo-community-backend/internal/domain/post"

	"github.com/DATA-DOG/go-sqlmock"
	redismock "github.com/go-redis/redismock/v9"
)

func TestUserPointsCacheHitDoesNotQueryMySQL(t *testing.T) {
	db, sqlMock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	redisClient, redisMock := redismock.NewClientMock()
	store := cache.NewStore(redisClient)
	redisMock.ExpectGet(cache.UserPointsKey(7)).SetVal("10000")

	points, err := NewCachedUserAttributeRepository(NewUserAttributeRepository(db), store).GetUserPoints(context.Background(), 7)
	if err != nil {
		t.Fatal(err)
	}
	if points != 10000 {
		t.Fatalf("unexpected points: %d", points)
	}
	if err := redisMock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
	if err := sqlMock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestUserPointsCacheMissQueriesMySQLAndWritesRedis(t *testing.T) {
	db, sqlMock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	redisClient, redisMock := redismock.NewClientMock()
	store := cache.NewStore(redisClient)
	redisMock.ExpectGet(cache.UserPointsKey(7)).RedisNil()
	sqlMock.ExpectQuery("SELECT points_balance FROM user_account").WithArgs(int64(7)).
		WillReturnRows(sqlmock.NewRows([]string{"points_balance"}).AddRow(int64(9000)))
	redisMock.ExpectSet(cache.UserPointsKey(7), "9000", cache.UserPointsTTL).SetVal("OK")

	points, err := NewCachedUserAttributeRepository(NewUserAttributeRepository(db), store).GetUserPoints(context.Background(), 7)
	if err != nil {
		t.Fatal(err)
	}
	if points != 9000 {
		t.Fatalf("unexpected points: %d", points)
	}
	if err := redisMock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
	if err := sqlMock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestUserPointsCacheRedisFailureFallsBackToMySQL(t *testing.T) {
	db, sqlMock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	redisClient, redisMock := redismock.NewClientMock()
	store := cache.NewStore(redisClient)
	redisMock.ExpectGet(cache.UserPointsKey(7)).SetErr(errors.New("redis down"))
	sqlMock.ExpectQuery("SELECT points_balance FROM user_account").WithArgs(int64(7)).
		WillReturnRows(sqlmock.NewRows([]string{"points_balance"}).AddRow(int64(9000)))
	redisMock.ExpectSet(cache.UserPointsKey(7), "9000", cache.UserPointsTTL).SetErr(errors.New("redis down"))

	points, err := NewCachedUserAttributeRepository(NewUserAttributeRepository(db), store).GetUserPoints(context.Background(), 7)
	if err != nil {
		t.Fatal(err)
	}
	if points != 9000 {
		t.Fatalf("unexpected points: %d", points)
	}
	if err := redisMock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
	if err := sqlMock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestUserGroupsCacheHitAndMiss(t *testing.T) {
	ctx := context.Background()
	t.Run("hit", func(t *testing.T) {
		db, sqlMock, err := sqlmock.New()
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		redisClient, redisMock := redismock.NewClientMock()
		store := cache.NewStore(redisClient)
		redisMock.ExpectGet(cache.UserGroupsKey(7)).SetVal(`[3,5]`)

		groups, err := NewCachedUserAttributeRepository(NewUserAttributeRepository(db), store).GetUserGroupIDs(ctx, 7)
		if err != nil {
			t.Fatal(err)
		}
		if len(groups) != 2 || groups[0] != 3 || groups[1] != 5 {
			t.Fatalf("unexpected groups: %+v", groups)
		}
		if err := redisMock.ExpectationsWereMet(); err != nil {
			t.Fatal(err)
		}
		if err := sqlMock.ExpectationsWereMet(); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("miss", func(t *testing.T) {
		db, sqlMock, err := sqlmock.New()
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		redisClient, redisMock := redismock.NewClientMock()
		store := cache.NewStore(redisClient)
		redisMock.ExpectGet(cache.UserGroupsKey(7)).RedisNil()
		sqlMock.ExpectQuery("SELECT group_id FROM user_groups").WithArgs(int64(7)).
			WillReturnRows(sqlmock.NewRows([]string{"group_id"}).AddRow(int64(3)).AddRow(int64(5)))
		redisMock.ExpectSet(cache.UserGroupsKey(7), []byte(`[3,5]`), cache.UserGroupsTTL).SetVal("OK")

		groups, err := NewCachedUserAttributeRepository(NewUserAttributeRepository(db), store).GetUserGroupIDs(ctx, 7)
		if err != nil {
			t.Fatal(err)
		}
		if len(groups) != 2 || groups[0] != 3 || groups[1] != 5 {
			t.Fatalf("unexpected groups: %+v", groups)
		}
		if err := redisMock.ExpectationsWereMet(); err != nil {
			t.Fatal(err)
		}
		if err := sqlMock.ExpectationsWereMet(); err != nil {
			t.Fatal(err)
		}
	})
}

func TestPostABACCacheHitAndMiss(t *testing.T) {
	ctx := context.Background()
	resource := domainabac.Resource{ResourceID: 9, OwnerID: 1, Status: domainpost.StatusPublished, ReqPoints: 500}
	encoded, err := json.Marshal(resource)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("hit", func(t *testing.T) {
		db, sqlMock, err := sqlmock.New()
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		redisClient, redisMock := redismock.NewClientMock()
		store := cache.NewStore(redisClient)
		redisMock.ExpectGet(cache.PostABACKey(9)).SetVal(string(encoded))

		got, err := NewCachedPostRepository(NewPostRepository(db), store).GetABACResourceByID(ctx, 9)
		if err != nil {
			t.Fatal(err)
		}
		if got.ResourceID != 9 || got.ReqPoints != 500 {
			t.Fatalf("unexpected resource: %+v", got)
		}
		if err := redisMock.ExpectationsWereMet(); err != nil {
			t.Fatal(err)
		}
		if err := sqlMock.ExpectationsWereMet(); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("miss", func(t *testing.T) {
		db, sqlMock, err := sqlmock.New()
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		redisClient, redisMock := redismock.NewClientMock()
		store := cache.NewStore(redisClient)
		redisMock.ExpectGet(cache.PostABACKey(9)).RedisNil()
		sqlMock.ExpectQuery("SELECT id, user_id, status, req_points, req_group_id, geo_limit_code").
			WithArgs(int64(9)).
			WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "status", "req_points", "req_group_id", "geo_limit_code"}).
				AddRow(int64(9), int64(1), domainpost.StatusPublished, int64(500), int64(0), ""))
		redisMock.ExpectSet(cache.PostABACKey(9), encoded, cache.PostABACTTL).SetVal("OK")

		got, err := NewCachedPostRepository(NewPostRepository(db), store).GetABACResourceByID(ctx, 9)
		if err != nil {
			t.Fatal(err)
		}
		if got.ResourceID != 9 || got.ReqPoints != 500 {
			t.Fatalf("unexpected resource: %+v", got)
		}
		if err := redisMock.ExpectationsWereMet(); err != nil {
			t.Fatal(err)
		}
		if err := sqlMock.ExpectationsWereMet(); err != nil {
			t.Fatal(err)
		}
	})
}

func TestAllowlistCachesTrueAndFalse(t *testing.T) {
	ctx := context.Background()
	for _, test := range []struct {
		name    string
		allowed bool
	}{
		{name: "true", allowed: true},
		{name: "false", allowed: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			db, sqlMock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			redisClient, redisMock := redismock.NewClientMock()
			store := cache.NewStore(redisClient)
			redisMock.ExpectGet(cache.AllowlistKey(9, 2)).RedisNil()
			sqlMock.ExpectQuery("SELECT EXISTS").WithArgs(int64(9), int64(2)).
				WillReturnRows(sqlmock.NewRows([]string{"allowed"}).AddRow(test.allowed))
			redisMock.ExpectSet(cache.AllowlistKey(9, 2), []byte(boolJSON(test.allowed)), cache.AllowlistTTL).SetVal("OK")

			allowed, err := NewCachedResourceAllowlistRepository(NewResourceAllowlistRepository(db), store).IsUserAllowed(ctx, 9, 2)
			if err != nil {
				t.Fatal(err)
			}
			if allowed != test.allowed {
				t.Fatalf("unexpected allowed: %v", allowed)
			}
			if err := redisMock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
			if err := sqlMock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestPostPublishDeletesPostCaches(t *testing.T) {
	db, sqlMock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	redisClient, redisMock := redismock.NewClientMock()
	store := cache.NewStore(redisClient)
	sqlMock.ExpectExec("UPDATE posts_resource SET status").WithArgs(domainpost.StatusPublished, int64(9), int64(1), domainpost.StatusDraft).
		WillReturnResult(sqlmock.NewResult(0, 1))
	keys := append([]string{cache.PostABACKey(9), cache.PostDetailKey(9)}, cache.CommonPublicPostsKeys()...)
	redisMock.ExpectDel(keys...).SetVal(int64(len(keys)))

	if err := NewCachedPostRepository(NewPostRepository(db), store).Publish(context.Background(), 9, 1); err != nil {
		t.Fatal(err)
	}
	if err := redisMock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
	if err := sqlMock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestPostDetailCacheMissThenHitForPublishedPost(t *testing.T) {
	post := &domainpost.PostResource{ID: 9, OwnerID: 1, Status: domainpost.StatusPublished, Title: "Night"}
	encoded, err := json.Marshal(post)
	if err != nil {
		t.Fatal(err)
	}
	inner := &fakeCachedPostStore{post: post}
	redisClient, redisMock := redismock.NewClientMock()
	store := cache.NewStore(redisClient)
	key := cache.PostDetailKey(9)
	redisMock.ExpectGet(key).RedisNil()
	redisMock.ExpectSet(key, encoded, cache.PostDetailTTL).SetVal("OK")
	redisMock.ExpectGet(key).SetVal(string(encoded))

	repository := NewCachedPostRepository(inner, store)
	first, err := repository.FindByID(context.Background(), 9)
	if err != nil {
		t.Fatal(err)
	}
	second, err := repository.FindByID(context.Background(), 9)
	if err != nil {
		t.Fatal(err)
	}
	if inner.findCalls != 1 || first.ID != 9 || second.ID != 9 {
		t.Fatalf("unexpected cache behavior calls=%d first=%+v second=%+v", inner.findCalls, first, second)
	}
	if err := redisMock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestPublicPostsCacheMissThenHit(t *testing.T) {
	posts := []*domainpost.PostResource{{ID: 9, OwnerID: 1, Status: domainpost.StatusPublished, Title: "Night"}}
	encoded, err := json.Marshal(posts)
	if err != nil {
		t.Fatal(err)
	}
	inner := &fakeCachedPostStore{public: posts}
	redisClient, redisMock := redismock.NewClientMock()
	store := cache.NewStore(redisClient)
	key := cache.PublicPostsKey(1, 20)
	redisMock.ExpectGet(key).RedisNil()
	redisMock.ExpectSet(key, encoded, cache.PublicPostsTTL).SetVal("OK")
	redisMock.ExpectGet(key).SetVal(string(encoded))

	repository := NewCachedPostRepository(inner, store)
	first, err := repository.ListPublic(context.Background(), 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	second, err := repository.ListPublic(context.Background(), 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	if inner.publicCalls != 1 || len(first) != 1 || len(second) != 1 || second[0].ID != 9 {
		t.Fatalf("unexpected cache behavior calls=%d first=%+v second=%+v", inner.publicCalls, first, second)
	}
	if err := redisMock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestProcessLedgerEventDeletesUserPointsCacheAfterCommit(t *testing.T) {
	db, sqlMock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	redisClient, redisMock := redismock.NewClientMock()
	store := cache.NewStore(redisClient)
	event := domaineconomy.EconomyEvent{
		EventID: "view:2:9:20260616", UserID: 2, ResourceID: 9,
		ActionType: domaineconomy.ActionViewDeduct, PointsDelta: -500, TraceID: "trace-1",
	}

	sqlMock.ExpectBegin()
	sqlMock.ExpectQuery("SELECT EXISTS").WithArgs(event.EventID).WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	sqlMock.ExpectQuery("SELECT points_balance FROM user_account").WithArgs(event.UserID).WillReturnRows(sqlmock.NewRows([]string{"points_balance"}).AddRow(int64(10000)))
	sqlMock.ExpectExec("UPDATE user_account SET points_balance").WithArgs(int64(9500), event.UserID).WillReturnResult(sqlmock.NewResult(0, 1))
	sqlMock.ExpectExec("INSERT INTO points_ledger").WithArgs(
		event.UserID, event.ResourceID, event.ActionType, event.PointsDelta,
		int64(9500), event.EventID, event.TraceID,
	).WillReturnResult(sqlmock.NewResult(1, 1))
	sqlMock.ExpectCommit()
	redisMock.ExpectDel(cache.UserPointsKey(event.UserID)).SetVal(1)

	if err := NewEconomyRepository(db, store).ProcessLedgerEvent(context.Background(), event); err != nil {
		t.Fatal(err)
	}
	if err := redisMock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
	if err := sqlMock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

type fakeCachedPostStore struct {
	post        *domainpost.PostResource
	public      []*domainpost.PostResource
	findCalls   int
	publicCalls int
}

func (f *fakeCachedPostStore) Create(context.Context, domainpost.CreateInput) (*domainpost.PostResource, error) {
	return nil, nil
}

func (f *fakeCachedPostStore) FindByID(context.Context, int64) (*domainpost.PostResource, error) {
	f.findCalls++
	if f.post == nil {
		return nil, ErrPostNotFound
	}
	return f.post, nil
}

func (f *fakeCachedPostStore) Update(context.Context, *domainpost.PostResource) error {
	return nil
}

func (f *fakeCachedPostStore) Publish(context.Context, int64, int64) error {
	return nil
}

func (f *fakeCachedPostStore) ListByOwner(context.Context, int64, string, int, int) ([]*domainpost.PostResource, error) {
	return nil, nil
}

func (f *fakeCachedPostStore) ListPublic(context.Context, int, int) ([]*domainpost.PostResource, error) {
	f.publicCalls++
	return f.public, nil
}

func (f *fakeCachedPostStore) GetABACResourceByID(context.Context, int64) (domainabac.Resource, error) {
	return domainabac.Resource{}, nil
}

func boolJSON(value bool) string {
	if value {
		return "true"
	}
	return "false"
}
