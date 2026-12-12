package model

import (
	"context"
	"strings"

	sqlx "esx/pkg/sqlstore"
)

// FeedOutbox 是作者发件箱中的一条帖子引用，拉模式读关注流时使用。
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
