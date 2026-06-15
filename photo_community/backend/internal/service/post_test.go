package service

import (
	"context"
	"errors"
	"testing"

	domainpost "photo-community-backend/internal/domain/post"
)

type fakePostStore struct {
	post       *domainpost.PostResource
	public     []*domainpost.PostResource
	createCall domainpost.CreateInput
	updateCall *domainpost.PostResource
}

func (f *fakePostStore) Create(_ context.Context, input domainpost.CreateInput) (*domainpost.PostResource, error) {
	f.createCall = input
	return &domainpost.PostResource{
		ID: 1, OwnerID: input.OwnerID, Title: input.Title, ContentURL: input.ContentURL,
		ReqPoints: input.ReqPoints, ReqGroupID: input.ReqGroupID, Status: domainpost.StatusDraft,
	}, nil
}

func (f *fakePostStore) FindByID(context.Context, int64) (*domainpost.PostResource, error) {
	if f.post == nil {
		return nil, errors.New("unexpected missing post")
	}
	copy := *f.post
	return &copy, nil
}

func (f *fakePostStore) Update(_ context.Context, post *domainpost.PostResource) error {
	f.updateCall = post
	return nil
}

func (f *fakePostStore) Publish(context.Context, int64, int64) error { return nil }

func (f *fakePostStore) ListByOwner(context.Context, int64, string, int, int) ([]*domainpost.PostResource, error) {
	return nil, nil
}

func (f *fakePostStore) ListPublic(context.Context, int, int) ([]*domainpost.PostResource, error) {
	return f.public, nil
}

func TestCreateDraftValidation(t *testing.T) {
	tests := []struct {
		name  string
		input domainpost.CreateInput
	}{
		{name: "missing title", input: domainpost.CreateInput{OwnerID: 1, ContentURL: "https://example.com/image.jpg"}},
		{name: "missing content URL", input: domainpost.CreateInput{OwnerID: 1, Title: "Night"}},
		{name: "invalid content URL", input: domainpost.CreateInput{OwnerID: 1, Title: "Night", ContentURL: "not-a-url"}},
		{name: "negative points", input: domainpost.CreateInput{OwnerID: 1, Title: "Night", ContentURL: "https://example.com/image.jpg", ReqPoints: -1}},
		{name: "negative group", input: domainpost.CreateInput{OwnerID: 1, Title: "Night", ContentURL: "https://example.com/image.jpg", ReqGroupID: -1}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := NewPostService(&fakePostStore{})
			if _, err := service.Create(context.Background(), test.input); !errors.Is(err, ErrPostInvalidInput) {
				t.Fatalf("expected invalid input, got %v", err)
			}
		})
	}

	store := &fakePostStore{}
	service := NewPostService(store)
	post, err := service.Create(context.Background(), domainpost.CreateInput{
		OwnerID: 1, Title: " Night ", ContentURL: " https://example.com/image.jpg ",
	})
	if err != nil {
		t.Fatal(err)
	}
	if post.Status != domainpost.StatusDraft || store.createCall.Title != "Night" {
		t.Fatalf("unexpected created post: %+v", post)
	}
}

func TestNonOwnerCannotEdit(t *testing.T) {
	service := NewPostService(&fakePostStore{post: draftPost(1)})
	title := "Updated"
	_, err := service.Update(context.Background(), 2, 10, domainpost.UpdateInput{Title: &title})
	if !errors.Is(err, ErrPostForbidden) {
		t.Fatalf("expected forbidden, got %v", err)
	}
}

func TestPublishedPostCannotBeEdited(t *testing.T) {
	post := draftPost(1)
	post.Status = domainpost.StatusPublished
	service := NewPostService(&fakePostStore{post: post})
	title := "Updated"
	_, err := service.Update(context.Background(), 1, 10, domainpost.UpdateInput{Title: &title})
	if !errors.Is(err, ErrPostStateConflict) {
		t.Fatalf("expected state conflict, got %v", err)
	}
}

func TestDraftIsHiddenFromNonOwner(t *testing.T) {
	service := NewPostService(&fakePostStore{post: draftPost(1)})
	_, err := service.Get(context.Background(), 2, 10)
	if !errors.Is(err, ErrPostNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
}

func TestPublicListOnlyReturnsPublished(t *testing.T) {
	store := &fakePostStore{public: []*domainpost.PostResource{
		{ID: 1, Status: domainpost.StatusPublished},
		{ID: 2, Status: domainpost.StatusDraft},
	}}
	result, err := NewPostService(store).ListPublic(context.Background(), 1, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Items) != 1 || result.Items[0].Status != domainpost.StatusPublished {
		t.Fatalf("unexpected public posts: %+v", result.Items)
	}
}

func draftPost(ownerID int64) *domainpost.PostResource {
	return &domainpost.PostResource{
		ID: 10, OwnerID: ownerID, Title: "Night", ContentURL: "https://example.com/image.jpg",
		Status: domainpost.StatusDraft,
	}
}
