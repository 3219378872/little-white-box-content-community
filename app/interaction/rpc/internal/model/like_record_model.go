package model

import (
	"context"
	"fmt"
	"strings"
	"time"

	sqlc "esx/pkg/cachedstore"
	cache "esx/pkg/modelcache"
	"esx/pkg/pageutil"
	sqlx "esx/pkg/sqlstore"
)

const (
	likeRecordRows                                = "`id`,`user_id`,`target_id`,`target_type`,`status`,`created_at`,`updated_at`"
	cacheLikeRecordIdPrefix                       = "cache:likeRecord:id:"
	cacheLikeRecordUserIdTargetIdTargetTypePrefix = "cache:likeRecord:userId:targetId:targetType:"
	likeRecordTable                               = "`like_record`"
)

type LikeRecord struct {
	Id         int64     `db:"id"`
	UserId     int64     `db:"user_id"`     // 用户ID
	TargetId   int64     `db:"target_id"`   // 目标ID
	TargetType int64     `db:"target_type"` // 目标类型 1:帖子 2:评论
	Status     int64     `db:"status"`      // 状态 0:取消 1:点赞
	CreatedAt  time.Time `db:"created_at"`  // 创建时间
	UpdatedAt  time.Time `db:"updated_at"`  // 更新时间
}

type LikeRecordModel interface {
	FindOneByUserIdTargetIdTargetType(ctx context.Context, userId int64, targetId int64, targetType int64) (*LikeRecord, error)
	FindActiveTargetIds(ctx context.Context, userID, targetType int64, page, pageSize int32) ([]int64, int64, error)
	InvalidateLikeRecordCache(ctx context.Context, id, userId, targetId, targetType int64) error
	FindStatusByUserAndTargets(ctx context.Context, userId int64, targetIds []int64, targetType int64) (map[int64]bool, error)
}

type likeRecordModel struct {
	sqlc.CachedConn
}

// NewLikeRecordModel returns a model for the database table.
func NewLikeRecordModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) LikeRecordModel {
	return &likeRecordModel{CachedConn: sqlc.NewConn(conn, c, opts...)}
}

// FindOneByUserIdTargetIdTargetType 读 MySQL 权威状态，避免缓存清理失败时返回旧状态。
func (m *likeRecordModel) FindOneByUserIdTargetIdTargetType(ctx context.Context, userID, targetID, targetType int64) (*LikeRecord, error) {
	var record LikeRecord
	err := m.QueryRowNoCacheCtx(ctx, &record,
		"SELECT "+likeRecordRows+" FROM "+likeRecordTable+" WHERE user_id=? AND target_id=? AND target_type=? LIMIT 1",
		userID, targetID, targetType)
	if err != nil {
		return nil, err
	}
	return &record, nil
}

// FindActiveTargetIds pages a user's active likes of one target type, newest
// first, and returns the total; pages past the window return pageutil.ErrPageWindow.
func (m *likeRecordModel) FindActiveTargetIds(ctx context.Context, userID, targetType int64, page, pageSize int32) ([]int64, int64, error) {
	offset, err := pageutil.PageOffset(page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	var rows []struct {
		TargetID int64 `db:"target_id"`
	}
	query := fmt.Sprintf("select `target_id` from %s where `user_id` = ? and `target_type` = ? and `status` = 1 order by `created_at` desc limit ?, ?", likeRecordTable)
	if err := m.QueryRowsNoCacheCtx(ctx, &rows, query, userID, targetType, offset, pageSize); err != nil {
		return nil, 0, err
	}
	targetIDs := make([]int64, 0, len(rows))
	for _, row := range rows {
		targetIDs = append(targetIDs, row.TargetID)
	}

	var total int64
	countQuery := fmt.Sprintf("select count(*) from %s where `user_id` = ? and `target_type` = ? and `status` = 1", likeRecordTable)
	if err := m.QueryRowNoCacheCtx(ctx, &total, countQuery, userID, targetType); err != nil {
		return nil, 0, err
	}

	return targetIDs, total, nil
}

// InvalidateLikeRecordCache evicts the (user, target, type) key and, when known, the id key.
func (m *likeRecordModel) InvalidateLikeRecordCache(ctx context.Context, id, userId, targetId, targetType int64) error {
	keys := []string{fmt.Sprintf("%s%v:%v:%v", cacheLikeRecordUserIdTargetIdTargetTypePrefix, userId, targetId, targetType)}
	if id > 0 {
		keys = append(keys, fmt.Sprintf("%s%v", cacheLikeRecordIdPrefix, id))
	}
	return m.DelCacheCtx(ctx, keys...)
}

// FindStatusByUserAndTargets returns which targets the user has an active like
// on; missing targets are false.
func (m *likeRecordModel) FindStatusByUserAndTargets(ctx context.Context, userId int64, targetIds []int64, targetType int64) (map[int64]bool, error) {
	if len(targetIds) == 0 {
		return map[int64]bool{}, nil
	}
	placeholders := strings.Repeat("?,", len(targetIds))
	placeholders = placeholders[:len(placeholders)-1]
	args := make([]any, 0, len(targetIds)+2)
	args = append(args, userId, targetType)
	for _, id := range targetIds {
		args = append(args, id)
	}

	var rows []struct {
		TargetId int64 `db:"target_id"`
		Status   int64 `db:"status"`
	}
	query := fmt.Sprintf("select `target_id`,`status` from %s where `user_id`=? and `target_type`=? and `target_id` in (%s)", likeRecordTable, placeholders)
	if err := m.QueryRowsNoCacheCtx(ctx, &rows, query, args...); err != nil {
		return nil, err
	}

	results := make(map[int64]bool, len(rows))
	for _, r := range rows {
		results[r.TargetId] = r.Status == StatusActive
	}
	return results, nil
}
