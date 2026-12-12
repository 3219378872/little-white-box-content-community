package model

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	sqlc "esx/pkg/cachedstore"
	cache "esx/pkg/modelcache"
	sqlx "esx/pkg/sqlstore"
)

const (
	notificationRows              = "`id`,`user_id`,`type`,`title`,`content`,`target_id`,`target_type`,`sender_id`,`status`,`created_at`"
	notificationRowsExpectAutoSet = "`user_id`,`type`,`title`,`content`,`target_id`,`target_type`,`sender_id`,`status`"
	cacheNotificationIdPrefix     = "cache:notification:id:"
	notificationTable             = "`notification`"
)

type Notification struct {
	Id         int64          `db:"id"`
	UserId     int64          `db:"user_id"`     // 用户ID
	Type       int64          `db:"type"`        // 通知类型 1:点赞 2:评论 3:关注 4:系统 5:at
	Title      sql.NullString `db:"title"`       // 标题
	Content    sql.NullString `db:"content"`     // 内容
	TargetId   sql.NullInt64  `db:"target_id"`   // 目标ID
	TargetType sql.NullInt64  `db:"target_type"` // 目标类型
	SenderId   sql.NullInt64  `db:"sender_id"`   // 发送者ID
	Status     int64          `db:"status"`      // 状态 0:未读 1:已读
	CreatedAt  time.Time      `db:"created_at"`  // 创建时间
}

type NotificationModel struct {
	db sqlc.CachedConn
}

// NewNotificationModel 创建带缓存的通知模型。
func NewNotificationModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) *NotificationModel {
	return &NotificationModel{db: sqlc.NewConn(conn, c, opts...)}
}

// FindByUser 分页列出用户的通知，可按类型过滤，并返回总数；直查数据库，不经缓存。
func (m *NotificationModel) FindByUser(ctx context.Context, userID int64, typ int64, page int64, pageSize int64) ([]*Notification, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	offset := (page - 1) * pageSize
	where := "where `user_id` = ?"
	args := []any{userID}
	if typ > 0 {
		where += " and `type` = ?"
		args = append(args, typ)
	}

	var total int64
	countQuery := fmt.Sprintf("select count(*) from %s %s", notificationTable, where)
	if err := m.db.QueryRowNoCacheCtx(ctx, &total, countQuery, args...); err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf("select %s from %s %s order by `id` desc limit ? offset ?", notificationRows, notificationTable, where)
	args = append(args, pageSize, offset)
	var rows []*Notification
	if err := m.db.QueryRowsNoCacheCtx(ctx, &rows, query, args...); err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

// CountUnread 统计用户的未读通知数。
func (m *NotificationModel) CountUnread(ctx context.Context, userID int64) (int64, error) {
	var count int64
	query := fmt.Sprintf("select count(*) from %s where `user_id` = ? and `status` = 0", notificationTable)
	if err := m.db.QueryRowNoCacheCtx(ctx, &count, query, userID); err != nil {
		return 0, err
	}
	return count, nil
}

// MarkAllRead 把用户的全部未读通知标为已读，返回更新条数。
func (m *NotificationModel) MarkAllRead(ctx context.Context, userID int64) (int64, error) {
	query := fmt.Sprintf("update %s set `status` = 1 where `user_id` = ? and `status` = 0", notificationTable)
	result, err := m.db.ExecNoCacheCtx(ctx, query, userID)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// Insert creates a notification and evicts its cache key.
func (m *NotificationModel) Insert(ctx context.Context, data *Notification) (sql.Result, error) {
	notificationIdKey := fmt.Sprintf("%s%v", cacheNotificationIdPrefix, data.Id)
	ret, err := m.db.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (result sql.Result, err error) {
		query := fmt.Sprintf("insert into %s (%s) values (?, ?, ?, ?, ?, ?, ?, ?)", notificationTable, notificationRowsExpectAutoSet)
		return conn.ExecCtx(ctx, query, data.UserId, data.Type, data.Title, data.Content, data.TargetId, data.TargetType, data.SenderId, data.Status)
	}, notificationIdKey)
	return ret, err
}
