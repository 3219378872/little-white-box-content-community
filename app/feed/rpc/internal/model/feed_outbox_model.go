package model

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	sqlx "esx/pkg/sqlstore"
)

const (
	feedOutboxRows                = "`id`,`author_id`,`post_id`,`created_at`"
	feedOutboxRowsExpectAutoSet   = "`author_id`,`post_id`,`created_at`"
	feedOutboxRowsWithPlaceHolder = "`author_id`=?,`post_id`=?,`created_at`=?"
	feedOutboxTable               = "`feed_outbox`"
)

type FeedOutbox struct {
	Id        int64 `db:"id"`
	AuthorId  int64 `db:"author_id"`
	PostId    int64 `db:"post_id"`
	CreatedAt int64 `db:"created_at"`
}

type FeedOutboxModel struct {
	conn sqlx.SqlConn
}

// NewFeedOutboxModel 创建带关注流查询扩展的 outbox 模型。
func NewFeedOutboxModel(conn sqlx.SqlConn) *FeedOutboxModel {
	return &FeedOutboxModel{conn: conn}
}

// InsertIgnore 写入一条 outbox 记录；(author_id, post_id) 唯一键使重复写入幂等。
func (m *FeedOutboxModel) InsertIgnore(ctx context.Context, row *FeedOutbox) error {
	query := `INSERT IGNORE INTO feed_outbox (author_id, post_id, created_at) VALUES (?, ?, ?)`
	_, err := m.conn.ExecCtx(ctx, query, row.AuthorId, row.PostId, row.CreatedAt)
	return err
}

// FindByAuthorsBefore 读取一批作者在游标之前的帖子，按 (created_at, post_id) 降序。
func (m *FeedOutboxModel) FindByAuthorsBefore(ctx context.Context, authorIDs []int64, cursorCreatedAt, cursorPostID int64, limit int64) ([]*FeedOutbox, error) {
	if len(authorIDs) == 0 {
		return []*FeedOutbox{}, nil
	}
	placeholders := make([]string, 0, len(authorIDs))
	args := make([]any, 0, len(authorIDs)+4)
	for _, authorID := range authorIDs {
		placeholders = append(placeholders, "?")
		args = append(args, authorID)
	}
	args = append(args, cursorCreatedAt, cursorCreatedAt, cursorPostID, limit)
	query := `SELECT id, author_id, post_id, created_at
FROM feed_outbox
WHERE author_id IN (` + strings.Join(placeholders, ",") + `)
  AND (created_at < ? OR (created_at = ? AND post_id < ?))
ORDER BY created_at DESC, post_id DESC
LIMIT ?`
	var rows []*FeedOutbox
	if err := m.conn.QueryRowsCtx(ctx, &rows, query, args...); err != nil {
		return nil, err
	}
	return rows, nil
}

// FindOne 按主键查询，未找到返回 ErrNotFound。
func (m *FeedOutboxModel) FindOne(ctx context.Context, id int64) (*FeedOutbox, error) {
	query := fmt.Sprintf("select %s from %s where `id` = ? limit 1", feedOutboxRows, feedOutboxTable)
	var resp FeedOutbox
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

// Insert 是基础 CRUD 写入，created_at 是无库默认值的业务毫秒时间，必须显式写入；关注流写入走 InsertIgnore。
func (m *FeedOutboxModel) Insert(ctx context.Context, data *FeedOutbox) (sql.Result, error) {
	query := fmt.Sprintf("insert into %s (%s) values (?, ?, ?)", feedOutboxTable, feedOutboxRowsExpectAutoSet)
	ret, err := m.conn.ExecCtx(ctx, query, data.AuthorId, data.PostId, data.CreatedAt)
	return ret, err
}

// Update 按主键更新全部业务列（含 created_at）。
func (m *FeedOutboxModel) Update(ctx context.Context, newData *FeedOutbox) error {
	query := fmt.Sprintf("update %s set %s where `id` = ?", feedOutboxTable, feedOutboxRowsWithPlaceHolder)
	_, err := m.conn.ExecCtx(ctx, query, newData.AuthorId, newData.PostId, newData.CreatedAt, newData.Id)
	return err
}
