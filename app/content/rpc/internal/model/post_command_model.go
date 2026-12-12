package model

import (
	"context"
	"esx/pkg/idempotencyx"
	"esx/pkg/util"
	"fmt"
	"sort"
	"strings"

	"esx/pkg/outboxx"

	sqlx "esx/pkg/sqlstore"
)

// OutboxEnqueuer 在业务事务内写入 outbox 事件。
type OutboxEnqueuer interface {
	Enqueue(ctx context.Context, session sqlx.Session, event outboxx.Event) error
}

// PostCommandModel 是帖子的事务写入：帖子、标签、幂等记录与 outbox 事件一起提交。
type PostCommandModel interface {
	CreatePost(ctx context.Context, post *Post, tags []string, tagIDs []int64, event outboxx.Event, idem idempotencyx.IdempotencyRecord) (postID int64, created bool, err error)
	ReplayPostCommand(ctx context.Context, idem idempotencyx.IdempotencyRecord) (result int64, found bool, err error)
	ApplyPostChange(ctx context.Context, change PostChange) error
}

// PostChange 是已有帖子的条件更新。软删除只修改状态，不替换标签。
// ReplaceTags 区分省略标签和显式清空；Result 是幂等重放返回的业务结果。
type PostChange struct {
	PostID           int64
	ExpectedRevision int64
	Fields           map[string]any
	ReplaceTags      bool
	Tags             []string
	TagIDs           []int64
	Event            outboxx.Event
	Idempotency      idempotencyx.IdempotencyRecord
	Result           int64
}

// postCommandModel 是基于 MySQL 事务的实现。
type postCommandModel struct {
	conn   sqlx.SqlConn
	outbox OutboxEnqueuer
}

// NewPostCommandModel 创建帖子写模型；outbox 必须与业务写入共用同一连接。
func NewPostCommandModel(conn sqlx.SqlConn, outbox OutboxEnqueuer) PostCommandModel {
	return &postCommandModel{conn: conn, outbox: outbox}
}

// CreatePost 在一个事务内解析幂等键、插入帖子与标签并写入事件；
// 幂等重放返回首次创建的帖子 ID，created=false。
func (m *postCommandModel) CreatePost(
	ctx context.Context,
	post *Post,
	tags []string,
	tagIDs []int64,
	event outboxx.Event,
	idem idempotencyx.IdempotencyRecord,
) (postID int64, created bool, err error) {
	if post == nil || m.conn == nil || m.outbox == nil {
		return 0, false, fmt.Errorf("content command model is not configured")
	}
	if len(tags) != len(tagIDs) {
		return 0, false, fmt.Errorf("tags and tag ids length mismatch")
	}
	err = m.conn.TransactCtx(ctx, func(ctx context.Context, session sqlx.Session) error {
		resourceID, shouldCreate, err := idempotencyx.ResolveIdempotencySession(ctx, session, idem, post.Id, post.Id)
		if err != nil {
			return err
		}
		if !shouldCreate {
			postID = resourceID
			return nil
		}
		if err := insertPostSession(ctx, session, post); err != nil {
			return err
		}
		if err := insertPostTagsSession(ctx, session, post.Id, tags, tagIDs); err != nil {
			return err
		}
		postID = post.Id
		created = true
		return m.outbox.Enqueue(ctx, session, event)
	})
	return postID, created, err
}

// ReplayPostCommand 在检查修订号前读取首次执行的结果。
func (m *postCommandModel) ReplayPostCommand(ctx context.Context, idem idempotencyx.IdempotencyRecord) (int64, bool, error) {
	return idempotencyx.Lookup(ctx, m.conn, idem)
}

// ApplyPostChange 在同一事务中登记可选幂等键、按预期修订号更新、写标签和事件。
func (m *postCommandModel) ApplyPostChange(ctx context.Context, change PostChange) error {
	if change.PostID <= 0 || m.conn == nil || m.outbox == nil || !change.Idempotency.Valid() {
		return fmt.Errorf("content command model is not configured")
	}
	if len(change.Tags) != len(change.TagIDs) {
		return fmt.Errorf("tags and tag ids length mismatch")
	}
	var recordID int64
	if change.Idempotency.Key != "" {
		var err error
		recordID, err = util.NextID()
		if err != nil {
			return err
		}
	}
	return m.conn.TransactCtx(ctx, func(ctx context.Context, session sqlx.Session) error {
		_, apply, err := idempotencyx.ResolveIdempotencySession(ctx, session, change.Idempotency, recordID, change.Result)
		if err != nil || !apply {
			return err
		}
		if err := updatePostFieldsSession(ctx, session, change.PostID, change.Fields, change.ExpectedRevision); err != nil {
			return err
		}
		if change.ReplaceTags {
			if _, err := session.ExecCtx(ctx, "DELETE FROM `post_tag` WHERE `post_id` = ?", change.PostID); err != nil {
				return err
			}
			if err := insertPostTagsSession(ctx, session, change.PostID, change.Tags, change.TagIDs); err != nil {
				return err
			}
		}
		return m.outbox.Enqueue(ctx, session, change.Event)
	})
}

// insertPostSession 在事务内插入帖子行。
func insertPostSession(ctx context.Context, session sqlx.Session, post *Post) error {
	_, err := session.ExecCtx(ctx,
		"INSERT INTO `post` (`id`, `author_id`, `title`, `content`, `images`, `media_ids`, `status`, `revision`) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		post.Id, post.AuthorId, post.Title, post.Content, post.Images, post.MediaIds, post.Status, post.Revision,
	)
	return err
}

// insertPostTagsSession 在事务内插入帖子的标签关联，tagIDs 与 tags 一一对应。
func insertPostTagsSession(
	ctx context.Context,
	session sqlx.Session,
	postID int64,
	tags []string,
	tagIDs []int64,
) error {
	for i, tag := range tags {
		if _, err := session.ExecCtx(ctx,
			"INSERT INTO `post_tag` (`id`, `post_id`, `tag_name`) VALUES (?, ?, ?)",
			tagIDs[i], postID, tag,
		); err != nil {
			return fmt.Errorf("insert post tag %q: %w", tag, err)
		}
	}
	return nil
}

// allowedUpdateCols 更新帖子时允许的列白名单，防止 SQL 注入
var allowedUpdateCols = map[string]struct{}{
	"title":     {},
	"content":   {},
	"images":    {},
	"media_ids": {},
	"status":    {},
}

// updatePostFieldsSession 只允许白名单列，按期望 revision 条件更新并推进 revision。
func updatePostFieldsSession(
	ctx context.Context,
	session sqlx.Session,
	postID int64,
	fields map[string]any,
	expectedRevision int64,
) error {
	columns := make([]string, 0, len(fields)+1)
	for column := range fields {
		if _, ok := allowedUpdateCols[column]; !ok {
			return fmt.Errorf("update post: disallowed column %q", column)
		}
		columns = append(columns, column)
	}
	sort.Strings(columns)
	clauses := make([]string, 0, len(columns)+1)
	args := make([]any, 0, len(columns)+1)
	for _, column := range columns {
		clauses = append(clauses, fmt.Sprintf("`%s` = ?", column))
		args = append(args, fields[column])
	}
	clauses = append(clauses, "`revision` = `revision` + 1")
	args = append(args, postID)
	if expectedRevision <= 0 {
		return fmt.Errorf("expected revision is required")
	}
	query := fmt.Sprintf("UPDATE `post` SET %s WHERE `id` = ? AND `revision` = ? AND `status` <> 2", strings.Join(clauses, ", "))
	args = append(args, expectedRevision)
	result, err := session.ExecCtx(ctx, query, args...)
	if err != nil {
		return err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if changed == 0 {
		return ErrVersionConflict
	}
	return nil
}
