package cache

import (
	"fmt"
	"time"
)

const (
	UserPointsTTL  = 5 * time.Minute
	UserGroupsTTL  = 10 * time.Minute
	PostABACTTL    = 10 * time.Minute
	PostDetailTTL  = 5 * time.Minute
	PublicPostsTTL = 60 * time.Second
	AllowlistTTL   = 5 * time.Minute
)

func UserPointsKey(userID int64) string {
	return fmt.Sprintf("user:%d:points", userID)
}

func UserGroupsKey(userID int64) string {
	return fmt.Sprintf("user:%d:groups", userID)
}

func PostABACKey(postID int64) string {
	return fmt.Sprintf("post:%d:abac", postID)
}

func PostDetailKey(postID int64) string {
	return fmt.Sprintf("post:%d:detail", postID)
}

func PublicPostsKey(page, pageSize int) string {
	return fmt.Sprintf("posts:public:page:%d:size:%d", page, pageSize)
}

func AllowlistKey(resourceID, userID int64) string {
	return fmt.Sprintf("allowlist:%d:%d", resourceID, userID)
}

func CommonPublicPostsKeys() []string {
	pageSizes := []int{10, 20, 50, 100}
	keys := make([]string, 0, len(pageSizes)*5)
	for page := 1; page <= 5; page++ {
		for _, pageSize := range pageSizes {
			keys = append(keys, PublicPostsKey(page, pageSize))
		}
	}
	return keys
}
