package logic

import (
	"context"

	"esx/app/content/visibility"
)

// filterPublished 召回和快照翻页都复核发布状态。按原顺序保留重复项，
// 不改写已缓存的候选或快照，也不需要内容标签。
func filterPublished[T interface{ ContentID() int64 }](ctx context.Context, content visibility.PostsByIDs, posts []T) ([]T, error) {
	ids := make([]int64, len(posts))
	for i, post := range posts {
		ids[i] = post.ContentID()
	}
	live, err := visibility.PublishedByIDsWithoutTags(ctx, content, ids)
	if err != nil {
		return nil, err
	}
	filtered := make([]T, 0, len(posts))
	for i, id := range ids {
		if _, ok := live[id]; ok {
			filtered = append(filtered, posts[i])
		}
	}
	return filtered, nil
}
