//go:build integration

package model

import (
	"context"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFeedDeliveryDeduplicatesAndPreservesPublicationTime(t *testing.T) {
	conn, cleanup := newFeedTestDB(t)
	defer cleanup()
	ctx := context.Background()
	inbox, outbox := NewFeedInboxModel(conn), NewFeedOutboxModel(conn)
	const published int64 = 1710000000000
	for _, ts := range []int64{published, published + 500} {
		require.NoError(t, outbox.InsertIgnore(ctx, &FeedOutbox{AuthorId: 9, PostId: 1001, CreatedAt: ts}))
	}
	posts, err := outbox.FindByAuthorsBefore(ctx, []int64{9}, math.MaxInt64, math.MaxInt64, 3)
	require.NoError(t, err)
	require.Len(t, posts, 1)
	assert.Equal(t, published, posts[0].CreatedAt)

	affected, err := inbox.BatchInsertIgnore(ctx, []*FeedInbox{
		{UserId: 1, AuthorId: 9, PostId: 1001, CreatedAt: published},
		{UserId: 1, AuthorId: 9, PostId: 1001, CreatedAt: published + 500},
		{UserId: 1, AuthorId: 9, PostId: 1002, CreatedAt: published},
		{UserId: 1, AuthorId: 9, PostId: 1003, CreatedAt: published - 1},
	})
	require.NoError(t, err)
	assert.Equal(t, int64(3), affected)
	rows, err := inbox.FindByUserBefore(ctx, 1, math.MaxInt64, math.MaxInt64, 3)
	require.NoError(t, err)
	require.Len(t, rows, 3)
	assert.Equal(t, []int64{1002, 1001, 1003}, []int64{rows[0].PostId, rows[1].PostId, rows[2].PostId})
	assert.Equal(t, published, rows[1].CreatedAt)
	next, err := inbox.FindByUserBefore(ctx, 1, published, 1002, 1)
	require.NoError(t, err)
	require.Len(t, next, 1)
	assert.Equal(t, int64(1001), next[0].PostId)
}
