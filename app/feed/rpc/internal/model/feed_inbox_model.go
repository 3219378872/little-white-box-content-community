package model

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	sqlx "esx/pkg/sqlstore"
)

const (
	feedInboxRows                = "`id`,`user_id`,`author_id`,`post_id`,`created_at`"
	feedInboxRowsExpectAutoSet   = "`user_id`,`author_id`,`post_id`,`created_at`"
	feedInboxRowsWithPlaceHolder = "`user_id`=?,`author_id`=?,`post_id`=?,`created_at`=?"
	feedInboxTable               = "`feed_inbox`"
)

type FeedInbox struct {
	Id        int64 `db:"id"`
	UserId    int64 `db:"user_id"`
	AuthorId  int64 `db:"author_id"`
	PostId    int64 `db:"post_id"`
	CreatedAt int64 `db:"created_at"`
}

type FeedInboxModel struct {
	conn sqlx.SqlConn
}

// NewFeedInboxModel 创建带关注流查询扩展的 inbox 模型。
func NewFeedInboxModel(conn sqlx.SqlConn) *FeedInboxModel {
	return &FeedInboxModel{conn: conn}
}

// BatchInsertIgnore 用一条多值 INSERT IGNORE 批量写入，(user_id, post_id) 唯一键使重复推送幂等；
// 返回实际新增的行数。
func (m *FeedInboxModel) BatchInsertIgnore(ctx context.Context, rows []*FeedInbox) (int64, error) {
	if len(rows) == 0 {
		return 0, nil
	}
	values := make([]string, 0, len(rows))
	args := make([]any, 0, len(rows)*4)
	for _, row := range rows {
		values = append(values, "(?, ?, ?, ?)")
		args = append(args, row.UserId, row.AuthorId, row.PostId, row.CreatedAt)
	}
	query := "INSERT IGNORE INTO feed_inbox (user_id, author_id, post_id, created_at) VALUES " + strings.Join(values, ",")
	ret, err := m.conn.ExecCtx(ctx, query, args...)
	if err != nil {
		return 0, err
	}
	return ret.RowsAffected()
}

// FindByUserBefore 按 (created_at, post_id) 降序读取游标之前的 inbox 行，与 outbox 查询使用同一排序键。
func (m *FeedInboxModel) FindByUserBefore(ctx context.Context, userID, cursorCreatedAt, cursorPostID int64, limit int64) ([]*FeedInbox, error) {
	query := `SELECT id, user_id, author_id, post_id, created_at
FROM feed_inbox
WHERE user_id = ? AND (created_at < ? OR (created_at = ? AND post_id < ?))
ORDER BY created_at DESC, post_id DESC
LIMIT ?`
	var rows []*FeedInbox
	if err := m.conn.QueryRowsCtx(ctx, &rows, query, userID, cursorCreatedAt, cursorCreatedAt, cursorPostID, limit); err != nil {
		return nil, err
	}
	return rows, nil
}

// FindOne 按主键查询，未找到返回 ErrNotFound。
func (m *FeedInboxModel) FindOne(ctx context.Context, id int64) (*FeedInbox, error) {
	query := fmt.Sprintf("select %s from %s where `id` = ? limit 1", feedInboxRows, feedInboxTable)
	var resp FeedInbox
	err := m.conn.QueryRowCtx(ctx, &resp, query, id)
	switch err {
	case nil:
		return &resp, nil
	case sqlx.ErrNotFound:
		return nil, ErrNotFound
	default:
		return nil, err
	}
}

// Insert 是基础 CRUD 写入，created_at 是无库默认值的业务毫秒时间，必须显式写入；关注流写入走 BatchInsertIgnore。
func (m *FeedInboxModel) Insert(ctx context.Context, data *FeedInbox) (sql.Result, error) {
	query := fmt.Sprintf("insert into %s (%s) values (?, ?, ?, ?)", feedInboxTable, feedInboxRowsExpectAutoSet)
	ret, err := m.conn.ExecCtx(ctx, query, data.UserId, data.AuthorId, data.PostId, data.CreatedAt)
	return ret, err
}

// Update 按主键更新全部业务列（含 created_at）。
func (m *FeedInboxModel) Update(ctx context.Context, newData *FeedInbox) error {
	query := fmt.Sprintf("update %s set %s where `id` = ?", feedInboxTable, feedInboxRowsWithPlaceHolder)
	_, err := m.conn.ExecCtx(ctx, query, newData.UserId, newData.AuthorId, newData.PostId, newData.CreatedAt, newData.Id)
	return err
}
