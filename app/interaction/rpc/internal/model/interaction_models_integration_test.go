//go:build integration

package model

import (
	"context"
	"os"
	"testing"

	"esx/pkg/outboxx"
	"esx/pkg/testutil"
	"esx/pkg/util"

	cache "esx/pkg/modelcache"
	redis "esx/pkg/redisstore"
	sqlx "esx/pkg/sqlstore"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testEnv *testutil.TestEnv

func TestMain(m *testing.M) {
	testEnv = testutil.SetupTestEnvM("xbh_interaction", testutil.SchemaPath("xbh_interaction.sql"))
	_ = util.InitSnowflake(1, 1)
	code := m.Run()
	testEnv.Close()
	os.Exit(code)
}

func newTestConn() sqlx.SqlConn {
	return sqlx.NewSqlConnFromDB(testEnv.DB)
}

func testCacheConf() cache.CacheConf {
	return cache.CacheConf{
		cache.NodeConf{
			RedisConf: redis.RedisConf{Host: testEnv.RedisAddr, Type: "node"},
			Weight:    100,
		},
	}
}

func nextID(t *testing.T) int64 {
	t.Helper()
	id, err := util.NextID()
	require.NoError(t, err)
	return id
}

// snapshotBuilder 返回固定载荷的事件构造器，并记录事务传入的计数快照，供断言计数与序号。
func snapshotBuilder(t *testing.T, seen *[]CountSnapshot) EventBuilder {
	t.Helper()
	return func(snapshot CountSnapshot) (outboxx.Event, error) {
		*seen = append(*seen, snapshot)
		return outboxx.Event{
			ID:      nextID(t),
			Topic:   "interaction-behavior-v2",
			Tag:     "test",
			Key:     "integration-test",
			Payload: []byte(`{"probe":true}`),
		}, nil
	}
}

func countOutboxRows(t *testing.T) int64 {
	t.Helper()
	var n int64
	err := newTestConn().QueryRowCtx(context.Background(), &n,
		"SELECT COUNT(*) FROM `event_outbox`")
	require.NoError(t, err)
	return n
}

func likeCountOf(t *testing.T, targetID int64) int64 {
	t.Helper()
	var n int64
	err := newTestConn().QueryRowCtx(context.Background(), &n,
		"SELECT like_count FROM `action_count` WHERE `target_id` = ? AND `target_type` = 2", targetID)
	require.NoError(t, err)
	return n
}

func favoriteCountOf(t *testing.T, postID int64) int64 {
	t.Helper()
	var n int64
	err := newTestConn().QueryRowCtx(context.Background(), &n,
		"SELECT favorite_count FROM `action_count` WHERE `target_id` = ? AND `target_type` = 1", postID)
	require.NoError(t, err)
	return n
}

func TestInteractionCommandModelLikeUnlikeFlow(t *testing.T) {
	testEnv.TruncateAll(t, "like_record", "favorite", "action_count")
	testEnv.DB.ExecContext(context.Background(), "TRUNCATE TABLE `event_outbox`")
	ctx := context.Background()

	conn := newTestConn()
	commandModel := NewInteractionCommandModel(conn, outboxx.NewSQLStore(conn))
	targetID := nextID(t)

	before := countOutboxRows(t)
	var snapshots []CountSnapshot

	// 点赞：记录 + 计数 + outbox 同事务落库。
	recordID, err := commandModel.SetLike(ctx, 101, targetID, 2, true, snapshotBuilder(t, &snapshots))
	require.NoError(t, err)
	require.Greater(t, recordID, int64(0))
	assert.Equal(t, int64(1), likeCountOf(t, targetID))
	assert.Greater(t, countOutboxRows(t), before)

	var recordStatus int64
	require.NoError(t, conn.QueryRowCtx(ctx, &recordStatus,
		"SELECT status FROM `like_record` WHERE `id` = ?", recordID))
	assert.Equal(t, int64(StatusActive), recordStatus)

	// 重复点赞：无状态变化，计数不重复累加。
	_, err = commandModel.SetLike(ctx, 101, targetID, 2, true, snapshotBuilder(t, &snapshots))
	require.ErrorIs(t, err, ErrNoStateChange)
	assert.Equal(t, int64(1), likeCountOf(t, targetID))

	// 取消点赞：状态与计数同步回落。
	cancelledID, err := commandModel.SetLike(ctx, 101, targetID, 2, false, snapshotBuilder(t, &snapshots))
	require.NoError(t, err)
	assert.Equal(t, recordID, cancelledID)
	assert.Equal(t, int64(0), likeCountOf(t, targetID))
	require.NoError(t, conn.QueryRowCtx(ctx, &recordStatus,
		"SELECT status FROM `like_record` WHERE `id` = ?", recordID))
	assert.Equal(t, int64(StatusInactive), recordStatus)

	// 重复取消：无状态变化。
	_, err = commandModel.SetLike(ctx, 101, targetID, 2, false, snapshotBuilder(t, &snapshots))
	require.ErrorIs(t, err, ErrNoStateChange)

	// 只有状态变化才构造事件；快照是每次变化后的绝对计数，序号随变化单调递增。
	assert.Equal(t, []CountSnapshot{{LikeCount: 1, Seq: 1}, {LikeCount: 0, Seq: 2}}, snapshots)
}

func TestInteractionCommandModelFavoriteUnfavoriteFlow(t *testing.T) {
	testEnv.TruncateAll(t, "like_record", "favorite", "action_count")
	ctx := context.Background()

	conn := newTestConn()
	commandModel := NewInteractionCommandModel(conn, outboxx.NewSQLStore(conn))
	postID := nextID(t)
	var snapshots []CountSnapshot

	recordID, err := commandModel.SetFavorite(ctx, 201, postID, true, snapshotBuilder(t, &snapshots))
	require.NoError(t, err)
	require.Greater(t, recordID, int64(0))
	assert.Equal(t, int64(1), favoriteCountOf(t, postID))

	_, err = commandModel.SetFavorite(ctx, 201, postID, true, snapshotBuilder(t, &snapshots))
	require.ErrorIs(t, err, ErrNoStateChange)
	assert.Equal(t, int64(1), favoriteCountOf(t, postID))

	cancelledID, err := commandModel.SetFavorite(ctx, 201, postID, false, snapshotBuilder(t, &snapshots))
	require.NoError(t, err)
	assert.Equal(t, recordID, cancelledID)
	assert.Equal(t, int64(0), favoriteCountOf(t, postID))

	_, err = commandModel.SetFavorite(ctx, 201, postID, false, snapshotBuilder(t, &snapshots))
	require.ErrorIs(t, err, ErrNoStateChange)

	assert.Equal(t, []CountSnapshot{{FavoriteCount: 1, Seq: 1}, {FavoriteCount: 0, Seq: 2}}, snapshots)
}

func TestLikeStatusIsScopedToUserAndTargetType(t *testing.T) {
	testEnv.TruncateAll(t, "like_record", "action_count")
	ctx := context.Background()
	conn := newTestConn()
	likes := NewLikeRecordModel(conn, testCacheConf())
	commands := NewInteractionCommandModel(conn, outboxx.NewSQLStore(conn))
	target := nextID(t)
	var snapshots []CountSnapshot
	build := snapshotBuilder(t, &snapshots)
	id, err := commands.SetLike(ctx, 301, target, 2, true, build)
	require.NoError(t, err)
	for _, wrong := range []struct{ user, kind int64 }{{302, 2}, {301, 1}} {
		_, err = commands.SetLike(ctx, wrong.user, target, wrong.kind, false, build)
		require.ErrorIs(t, err, ErrNoStateChange)
	}
	statuses, err := likes.FindStatusByUserAndTargets(ctx, 301, []int64{target, 999}, 2)
	require.NoError(t, err)
	assert.Equal(t, map[int64]bool{target: true}, statuses)
	_, err = commands.SetLike(ctx, 301, target, 2, false, build)
	require.NoError(t, err)
	revived, err := commands.SetLike(ctx, 301, target, 2, true, build)
	require.NoError(t, err)
	assert.Equal(t, id, revived)
	record, err := likes.FindOneByUserIdTargetIdTargetType(ctx, 301, target, 2)
	require.NoError(t, err)
	assert.Equal(t, id, record.Id)
	require.NoError(t, likes.InvalidateLikeRecordCache(ctx, record.Id, 301, target, 2))
	assert.Equal(t, []CountSnapshot{{LikeCount: 1, Seq: 1}, {Seq: 2}, {LikeCount: 1, Seq: 3}}, snapshots)
}

func TestFavoriteModelQueriesAndConditionalUpdate(t *testing.T) {
	testEnv.TruncateAll(t, "favorite", "action_count")
	ctx := context.Background()

	conn := newTestConn()
	favoriteModel := NewFavoriteModel(conn, testCacheConf())

	postA, postB, postC := nextID(t), nextID(t), nextID(t)
	commands := NewInteractionCommandModel(conn, outboxx.NewSQLStore(conn))
	var snapshots []CountSnapshot
	build := snapshotBuilder(t, &snapshots)
	id, err := commands.SetFavorite(ctx, 401, postA, true, build)
	require.NoError(t, err)
	_, err = commands.SetFavorite(ctx, 401, postB, true, build)
	require.NoError(t, err)
	_, err = commands.SetFavorite(ctx, 402, postC, true, build)
	require.NoError(t, err)
	_, err = commands.SetFavorite(ctx, 402, postA, false, build)
	require.ErrorIs(t, err, ErrNoStateChange)

	ids, total, err := favoriteModel.FindActivePostIds(ctx, 401, 1, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.ElementsMatch(t, []int64{postA, postB}, ids)

	statuses, err := favoriteModel.FindFavoriteStatusByUserAndPosts(ctx, 401, []int64{postA, postC})
	require.NoError(t, err)
	// 无记录的目标不出现在结果里（缺失即未收藏），且不得串入其他用户的数据。
	assert.Equal(t, map[int64]bool{postA: true}, statuses)

	_, err = commands.SetFavorite(ctx, 401, postA, true, build)
	require.ErrorIs(t, err, ErrNoStateChange)
	record, err := favoriteModel.FindOneByUserIdPostId(ctx, 401, postA)
	require.NoError(t, err)
	assert.Equal(t, id, record.Id)
	_, err = commands.SetFavorite(ctx, 401, postA, false, build)
	require.NoError(t, err)
	revived, err := commands.SetFavorite(ctx, 401, postA, true, build)
	require.NoError(t, err)
	assert.Equal(t, id, revived)
	_, total, err = favoriteModel.FindActivePostIds(ctx, 401, 1, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Equal(t, CountSnapshot{FavoriteCount: 1, Seq: 3}, snapshots[len(snapshots)-1])
}

// 计数行缺失或已为 0 时取消互动：upsert 补建计数行且不减成负数，序号照常推进，
// 事务内总能读回快照并发出事件（历史数据不一致时也不会卡住取消操作）。
func TestInteractionCommandModelUnlikeClampsAndCreatesCountRow(t *testing.T) {
	testEnv.TruncateAll(t, "like_record", "action_count")
	ctx := context.Background()

	conn := newTestConn()
	commandModel := NewInteractionCommandModel(conn, outboxx.NewSQLStore(conn))
	targetID := nextID(t)
	recordID := nextID(t)
	_, err := testEnv.DB.ExecContext(ctx,
		"INSERT INTO `like_record` (`id`, `user_id`, `target_id`, `target_type`, `status`) VALUES (?, 401, ?, 2, ?)",
		recordID, targetID, StatusActive)
	require.NoError(t, err)

	var snapshots []CountSnapshot
	cancelledID, err := commandModel.SetLike(ctx, 401, targetID, 2, false, snapshotBuilder(t, &snapshots))
	require.NoError(t, err)
	assert.Equal(t, recordID, cancelledID)
	assert.Equal(t, []CountSnapshot{{LikeCount: 0, Seq: 1}}, snapshots)
	assert.Equal(t, int64(0), likeCountOf(t, targetID))
}

// 构造器失败时整个互动事务回滚：关系状态、计数与 outbox 都不落库。
func TestInteractionCommandModelBuilderFailureRollsBack(t *testing.T) {
	testEnv.TruncateAll(t, "like_record", "action_count")
	ctx := context.Background()

	conn := newTestConn()
	commandModel := NewInteractionCommandModel(conn, outboxx.NewSQLStore(conn))
	targetID := nextID(t)
	before := countOutboxRows(t)

	_, err := commandModel.SetLike(ctx, 501, targetID, 1, true, func(CountSnapshot) (outboxx.Event, error) {
		return outboxx.Event{}, assert.AnError
	})
	require.ErrorIs(t, err, assert.AnError)

	var records int64
	require.NoError(t, conn.QueryRowCtx(ctx, &records,
		"SELECT COUNT(*) FROM `like_record` WHERE `target_id` = ?", targetID))
	assert.Zero(t, records)
	var counts int64
	require.NoError(t, conn.QueryRowCtx(ctx, &counts,
		"SELECT COUNT(*) FROM `action_count` WHERE `target_id` = ?", targetID))
	assert.Zero(t, counts)
	assert.Equal(t, before, countOutboxRows(t))
}
