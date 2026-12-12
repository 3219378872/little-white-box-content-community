package model

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	sqlc "esx/pkg/cachedstore"
	cache "esx/pkg/modelcache"
	sqlx "esx/pkg/sqlstore"
)

const (
	commentRows          = "`id`,`post_id`,`user_id`,`parent_id`,`reply_user_id`,`content`,`images`,`like_count`,`reply_count`,`status`,`created_at`,`updated_at`"
	cacheCommentIdPrefix = "cache:comment:id:"
	commentTable         = "`comment`"
)

type Comment struct {
	Id          int64          `db:"id"`            // 评论ID
	PostId      int64          `db:"post_id"`       // 帖子ID
	UserId      int64          `db:"user_id"`       // 用户ID
	ParentId    sql.NullInt64  `db:"parent_id"`     // 父评论ID NULL:一级评论
	ReplyUserId sql.NullInt64  `db:"reply_user_id"` // 回复用户ID
	Content     string         `db:"content"`       // 评论内容
	Images      sql.NullString `db:"images"`        // 图片列表
	LikeCount   int64          `db:"like_count"`    // 点赞数
	ReplyCount  int64          `db:"reply_count"`   // 回复数
	Status      int64          `db:"status"`        // 状态 0:删除 1:正常 2:审核中
	CreatedAt   time.Time      `db:"created_at"`    // 创建时间
	UpdatedAt   time.Time      `db:"updated_at"`    // 更新时间
}

type CommentModel interface {
	FindOne(ctx context.Context, id int64) (*Comment, error)
	FindCommentById(ctx context.Context, id int64) (*Comment, error)
	InsertComment(ctx context.Context, comment *Comment) error
	FindByPostId(ctx context.Context, postId int64, page, pageSize int, sortBy int) ([]*Comment, int64, error)
	FindByParentId(ctx context.Context, parentId int64, page, pageSize int) ([]*Comment, int64, error)
	FindByParentIds(ctx context.Context, postId int64, parentIds []int64, perParent int) ([]*Comment, error)
	FindActiveByIds(ctx context.Context, postID int64, ids []int64) ([]*Comment, error)
	UpdateStatus(ctx context.Context, id int64, status int64) error
	InvalidateCommentCache(ctx context.Context, id int64) error
}

type commentModel struct {
	sqlc.CachedConn
}

// NewCommentModel returns a model for the database table.
func NewCommentModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) CommentModel {
	return &commentModel{CachedConn: sqlc.NewConn(conn, c, opts...)}
}

// FindCommentById 按主键读取评论，不走缓存，避免删除后仍读到旧 status。
func (m *commentModel) FindCommentById(ctx context.Context, id int64) (*Comment, error) {
	var comment Comment
	query := fmt.Sprintf("select %s from %s where `id`=? limit 1", commentRows, commentTable)
	err := m.QueryRowNoCacheCtx(ctx, &comment, query, id)
	switch {
	case err == nil:
		return &comment, nil
	case errors.Is(err, sqlx.ErrNotFound):
		return nil, ErrNotFound
	default:
		return nil, err
	}
}

// FindActiveByIds 返回某帖子下指定 ID 中仍有效的评论，按 ID 升序。
func (m *commentModel) FindActiveByIds(ctx context.Context, postID int64, ids []int64) ([]*Comment, error) {
	out := []*Comment{}
	if len(ids) == 0 {
		return out, nil
	}
	args := make([]any, 0, len(ids)+1)
	args = append(args, postID)
	for _, id := range ids {
		args = append(args, id)
	}
	query := fmt.Sprintf("SELECT %s FROM %s WHERE post_id=? AND status=1 AND id IN (%s) ORDER BY id", commentRows, commentTable, strings.TrimSuffix(strings.Repeat("?,", len(ids)), ","))
	err := m.QueryRowsNoCacheCtx(ctx, &out, query, args...)
	return out, err
}

// InsertComment 插入评论（显式字段列，避免依赖 gen 生成的通用 Insert）
func (m *commentModel) InsertComment(ctx context.Context, comment *Comment) error {
	commentIdKey := fmt.Sprintf("%s%v", cacheCommentIdPrefix, comment.Id)
	_, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (sql.Result, error) {
		query := fmt.Sprintf("insert into %s (`id`,`post_id`,`user_id`,`parent_id`,`reply_user_id`,`content`,`status`) values (?,?,?,?,?,?,?)", commentTable)
		return conn.ExecCtx(ctx, query, comment.Id, comment.PostId, comment.UserId, comment.ParentId, comment.ReplyUserId, comment.Content, comment.Status)
	}, commentIdKey)
	return err
}

// FindByPostId 分页返回帖子的有效顶层评论（不含回复）及总数；sortBy=2 按点赞数，否则按时间倒序。
func (m *commentModel) FindByPostId(ctx context.Context, postId int64, page, pageSize int, sortBy int) ([]*Comment, int64, error) {
	offset := (page - 1) * pageSize

	// CORE-060：评论分页同样需要确定性二级键。
	orderBy := "`created_at` desc, `id` desc"
	if sortBy == 2 {
		orderBy = "`like_count` desc, `id` desc"
	}

	var comments []*Comment
	query := fmt.Sprintf("select %s from %s where `post_id` = ? and `status` = 1 and `parent_id` is null order by %s limit ?,?", commentRows, commentTable, orderBy)
	err := m.QueryRowsNoCacheCtx(ctx, &comments, query, postId, offset, pageSize)
	if err != nil {
		return nil, 0, err
	}

	var total int64
	countQuery := fmt.Sprintf("select count(*) from %s where `post_id` = ? and `status` = 1 and `parent_id` is null", commentTable)
	err = m.QueryRowNoCacheCtx(ctx, &total, countQuery, postId)
	if err != nil {
		return nil, 0, err
	}

	return comments, total, nil
}

// FindByParentId 分页读取某条评论的楼中楼回复（时间正序，CORE-060 确定性二级键）。
func (m *commentModel) FindByParentId(ctx context.Context, parentId int64, page, pageSize int) ([]*Comment, int64, error) {
	offset := (page - 1) * pageSize

	var comments []*Comment
	query := fmt.Sprintf("select %s from %s where `parent_id` = ? and `status` = 1 order by `created_at` asc, `id` asc limit ?,?", commentRows, commentTable)
	err := m.QueryRowsNoCacheCtx(ctx, &comments, query, parentId, offset, pageSize)
	if err != nil {
		return nil, 0, err
	}

	var total int64
	countQuery := fmt.Sprintf("select count(*) from %s where `parent_id` = ? and `status` = 1", commentTable)
	err = m.QueryRowNoCacheCtx(ctx, &total, countQuery, parentId)
	if err != nil {
		return nil, 0, err
	}

	return comments, total, nil
}

// FindByParentIds 批量读取多条一级评论的可见回复（时间正序），每条父评论最多 perParent 行。
func (m *commentModel) FindByParentIds(ctx context.Context, postId int64, parentIds []int64, perParent int) ([]*Comment, error) {
	if len(parentIds) == 0 {
		return nil, nil
	}
	if perParent <= 0 {
		perParent = 3
	}
	placeholders := make([]string, 0, len(parentIds))
	args := make([]any, 0, len(parentIds)+2)
	args = append(args, postId)
	for _, id := range parentIds {
		placeholders = append(placeholders, "?")
		args = append(args, id)
	}
	args = append(args, perParent)
	var comments []*Comment
	query := fmt.Sprintf(
		"select %s from (select %s, row_number() over (partition by `parent_id` order by `created_at` asc, `id` asc) as preview_rn from %s where `post_id` = ? and `status` = 1 and `parent_id` in (%s)) preview where preview_rn <= ? order by `created_at` asc, `id` asc",
		commentRows, commentRows, commentTable, strings.Join(placeholders, ","),
	)
	err := m.QueryRowsNoCacheCtx(ctx, &comments, query, args...)
	if err != nil {
		return nil, err
	}
	return comments, nil
}

// UpdateStatus 修改评论状态并清除其缓存。
func (m *commentModel) UpdateStatus(ctx context.Context, id int64, status int64) error {
	commentIdKey := fmt.Sprintf("%s%v", cacheCommentIdPrefix, id)
	_, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (sql.Result, error) {
		query := fmt.Sprintf("update %s set `status` = ? where `id` = ?", commentTable)
		return conn.ExecCtx(ctx, query, status, id)
	}, commentIdKey)
	return err
}

// InvalidateCommentCache 删除评论的 ID 缓存。
func (m *commentModel) InvalidateCommentCache(ctx context.Context, id int64) error {
	return m.DelCacheCtx(ctx, fmt.Sprintf("%s%v", cacheCommentIdPrefix, id))
}

// FindOne loads a comment by id through the cache.
func (m *commentModel) FindOne(ctx context.Context, id int64) (*Comment, error) {
	commentIdKey := fmt.Sprintf("%s%v", cacheCommentIdPrefix, id)
	var resp Comment
	err := m.QueryRowCtx(ctx, &resp, commentIdKey, func(ctx context.Context, conn sqlx.SqlConn, v any) error {
		query := fmt.Sprintf("select %s from %s where `id` = ? limit 1", commentRows, commentTable)
		return conn.QueryRowCtx(ctx, v, query, id)
	})
	switch err {
	case nil:
		return &resp, nil
	case sqlc.ErrNotFound:
		return nil, ErrNotFound
	default:
		return nil, err
	}
}
