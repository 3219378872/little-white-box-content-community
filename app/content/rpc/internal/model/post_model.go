package model

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	sqlc "esx/pkg/cachedstore"
	cache "esx/pkg/modelcache"
	sqlx "esx/pkg/sqlstore"
	"esx/pkg/visibilityx"
)

const (
	postRows                = "`id`,`author_id`,`title`,`content`,`images`,`media_ids`,`video_url`,`cover_url`,`status`,`revision`,`view_count`,`like_count`,`comment_count`,`favorite_count`,`share_count`,`is_top`,`is_hot`,`is_essence`,`category_id`,`created_at`,`updated_at`,`published_at`"
	postRowsExpectAutoSet   = "`id`,`author_id`,`title`,`content`,`images`,`media_ids`,`video_url`,`cover_url`,`status`,`revision`,`view_count`,`like_count`,`comment_count`,`favorite_count`,`share_count`,`is_top`,`is_hot`,`is_essence`,`category_id`,`published_at`"
	postRowsWithPlaceHolder = "`author_id`=?,`title`=?,`content`=?,`images`=?,`media_ids`=?,`video_url`=?,`cover_url`=?,`status`=?,`revision`=?,`view_count`=?,`like_count`=?,`comment_count`=?,`favorite_count`=?,`share_count`=?,`is_top`=?,`is_hot`=?,`is_essence`=?,`category_id`=?,`published_at`=?"
	cachePostIdPrefix       = "cache:post:id:"
	postTable               = "`post`"
)

type Post struct {
	Id            int64          `db:"id"`             // 帖子ID
	AuthorId      int64          `db:"author_id"`      // 作者ID
	Title         string         `db:"title"`          // 标题
	Content       string         `db:"content"`        // 内容
	Images        sql.NullString `db:"images"`         // 图片列表
	MediaIds      sql.NullString `db:"media_ids"`      // 引用的已上传媒体ID列表
	VideoUrl      sql.NullString `db:"video_url"`      // 视频URL,未使用
	CoverUrl      sql.NullString `db:"cover_url"`      // 封面URL,未使用
	Status        int64          `db:"status"`         // 状态 0:草稿 1:已发布 2:已删除 3:审核中
	Revision      int64          `db:"revision"`       // 内容版本，每次成功变更单调递增
	ViewCount     int64          `db:"view_count"`     // 浏览数
	LikeCount     int64          `db:"like_count"`     // 点赞数
	CommentCount  int64          `db:"comment_count"`  // 评论数
	FavoriteCount int64          `db:"favorite_count"` // 收藏数
	ShareCount    int64          `db:"share_count"`    // 分享数
	IsTop         int64          `db:"is_top"`         // 是否置顶
	IsHot         int64          `db:"is_hot"`         // 是否热门
	IsEssence     int64          `db:"is_essence"`     // 是否精华
	CategoryId    sql.NullInt64  `db:"category_id"`    // 分类ID
	CreatedAt     time.Time      `db:"created_at"`     // 创建时间
	UpdatedAt     time.Time      `db:"updated_at"`     // 更新时间
	PublishedAt   sql.NullTime   `db:"published_at"`   // 发布时间
}

// allowedUpdateCols UpdateFields 允许的列白名单，防止 SQL 注入
var allowedUpdateCols = map[string]struct{}{
	"title":     {},
	"content":   {},
	"images":    {},
	"media_ids": {},
	"status":    {},
}

type PostModel interface {
	Insert(ctx context.Context, data *Post) (sql.Result, error)
	FindOne(ctx context.Context, id int64) (*Post, error)
	Update(ctx context.Context, data *Post) error
	FindPostById(ctx context.Context, id int64) (*Post, error)
	FindUserPostsByCursor(ctx context.Context, authorId int64, cur *PostListCursor, pageSize int) ([]*Post, bool, error)
	FindListByCursor(ctx context.Context, cur *PostListCursor, pageSize int) ([]*Post, bool, error)
	FindByIds(ctx context.Context, ids []int64) ([]*Post, error)
	UpdateStatus(ctx context.Context, id int64, status int64) error
	UpdateFields(ctx context.Context, id int64, fields map[string]any) error
	InvalidatePostCache(ctx context.Context, id int64) error
	IncrCommentCount(ctx context.Context, postId int64) error
	DecrCommentCount(ctx context.Context, postId int64) error
	IncrViewCount(ctx context.Context, postId int64) error
}

type postModel struct {
	sqlc.CachedConn
}

// PostListCursor keyset 游标：Vals 与当前排序模式的键列一一对应
// （末位恒为二级键 id），由 Logic 层从上一页边界行经 NewListCursor /
// NewUserPostsCursor 构造。nil 表示首页。
type PostListCursor struct {
	SortBy int
	Vals   []int64
}

// listKeysetColumns 全局帖子列表各排序模式的键列，与 ORDER BY 完全一致
// （CORE-060：确定性二级键 id 防跨页漂移）。
func listKeysetColumns(sortBy int) []string {
	switch sortBy {
	case SortByHot:
		return []string{"`like_count`", "`id`"}
	case SortByViewed:
		return []string{"`view_count`", "`id`"}
	default:
		return []string{"`created_at`", "`id`"}
	}
}

// userPostsKeysetColumns 用户主页列表的键列（热门带 created_at 中间键）。
func userPostsKeysetColumns(sortBy int) []string {
	if sortBy == SortByHot {
		return []string{"`like_count`", "`created_at`", "`id`"}
	}
	return []string{"`created_at`", "`id`"}
}

// keysetCondition 构造 (c1..cn) < (v1..vn) 的展开 OR 条件，
// 避免 MySQL 行构造符在旧版本下的索引利用问题。
func keysetCondition(cols []string) string {
	parts := make([]string, 0, len(cols))
	for i := range cols {
		var conds []string
		for j := range i {
			conds = append(conds, fmt.Sprintf("%s = ?", cols[j]))
		}
		conds = append(conds, fmt.Sprintf("%s < ?", cols[i]))
		parts = append(parts, "("+strings.Join(conds, " and ")+")")
	}
	return "(" + strings.Join(parts, " or ") + ")"
}

// ErrCursorArity 游标值个数与当前排序键列数不一致（解码层漏校验时兜底）。
var ErrCursorArity = errors.New("post list cursor arity mismatch")

// ErrInvalidCursorArity 判断错误是否为游标维度不匹配。
func ErrInvalidCursorArity(err error) bool { return errors.Is(err, ErrCursorArity) }

// findByKeyset 是两类列表共用的 keyset 查询：多取一行判定 hasMore 后截断。
func (m *postModel) findByKeyset(
	ctx context.Context,
	cur *PostListCursor,
	pageSize int,
	cols []string,
	where string,
	baseArgs []any,
) ([]*Post, bool, error) {
	if cur != nil && len(cur.Vals) > 0 && len(cur.Vals) != len(cols) {
		return nil, false, fmt.Errorf("%w: want %d got %d", ErrCursorArity, len(cols), len(cur.Vals))
	}

	orderBy := strings.Join(cols, " desc, ") + " desc"
	conds := []string{where}
	args := append([]any{}, baseArgs...)
	if cur != nil && len(cur.Vals) > 0 {
		conds = append(conds, keysetCondition(cols))
		// 与 keysetCondition 的部件顺序严格对应：第 i 个部件消耗 Vals[0..i]。
		for i := range cols {
			for j := 0; j <= i; j++ {
				args = append(args, keysetBindArg(cols[j], cur.Vals[j]))
			}
		}
	}

	query := fmt.Sprintf(
		"select %s from %s where %s order by %s limit ?",
		postRows, postTable, strings.Join(conds, " and "), orderBy,
	)
	var posts []*Post
	err := m.QueryRowsNoCacheCtx(ctx, &posts, query, append(args, pageSize+1)...)
	if err != nil {
		return nil, false, err
	}

	hasMore := len(posts) > pageSize
	if hasMore {
		posts = posts[:pageSize]
	}
	return posts, hasMore, nil
}

// keysetBindArg 把游标值转换为可与对应列直接比较的绑定参数。
// created_at 是 DATETIME 列，而游标负载携带 Unix 秒整数；MySQL 比较时间列与
// 数字时会把时间数值化为 YYYYMMDDHHMMSS，与 Unix 秒量级错位导致续页恒为空，
// 因此必须转回 time.Time 由驱动按原生时间绑定。
func keysetBindArg(col string, v int64) any {
	if col == "`created_at`" {
		return time.Unix(v, 0)
	}
	return v
}

// NewPostModel returns a model for the database table.
func NewPostModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) PostModel {
	return &postModel{CachedConn: sqlc.NewConn(conn, c, opts...)}
}

// FindPostById 按主键查询帖子（业务专用，显式 SQL）
func (m *postModel) FindPostById(ctx context.Context, id int64) (*Post, error) {
	var post Post
	query := fmt.Sprintf("select %s from %s where `id`=? limit 1", postRows, postTable)
	err := m.QueryRowNoCacheCtx(ctx, &post, query, id)
	switch {
	case err == nil:
		if post.Images.Valid {
			// 处理images的Json格式 []
			var images []string
			err = json.Unmarshal([]byte(post.Images.String), &images)
			if err != nil {
				return nil, err
			}
			post.Images.String = strings.Join(images, ",")
		}
		return &post, err
	case errors.Is(err, sqlx.ErrNotFound):
		return nil, ErrNotFound
	default:
		return nil, err
	}
}

// FindUserPostsByCursor keyset 游标分页获取用户已发布帖子。
// hasMore 表示是否还有下一页；返回行数至多 pageSize。
func (m *postModel) FindUserPostsByCursor(ctx context.Context, authorId int64, cur *PostListCursor, pageSize int) ([]*Post, bool, error) {
	return m.findByKeyset(
		ctx, cur, pageSize,
		userPostsKeysetColumns(curSortBy(cur)),
		"`author_id` = ? and `status` = "+fmt.Sprint(visibilityx.PublishedStatus),
		[]any{authorId},
	)
}

// FindListByCursor keyset 游标分页获取全局已发布帖子。
func (m *postModel) FindListByCursor(ctx context.Context, cur *PostListCursor, pageSize int) ([]*Post, bool, error) {
	return m.findByKeyset(
		ctx, cur, pageSize,
		listKeysetColumns(curSortBy(cur)),
		"`status` = "+fmt.Sprint(visibilityx.PublishedStatus),
		nil,
	)
}

// curSortBy 容忍 nil 首页游标，统一取排序模式。
func curSortBy(cur *PostListCursor) int {
	if cur == nil {
		return SortByLatest
	}
	return cur.SortBy
}

// UpdateStatus 修改帖子状态并清除其缓存。
func (m *postModel) UpdateStatus(ctx context.Context, id int64, status int64) error {
	postIdKey := fmt.Sprintf("%s%v", cachePostIdPrefix, id)
	_, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (sql.Result, error) {
		query := fmt.Sprintf("update %s set `status` = ? where `id` = ?", postTable)
		return conn.ExecCtx(ctx, query, status, id)
	}, postIdKey)
	return err
}

// UpdateFields 动态更新帖子字段（PATCH 语义），只更新 fields 中显式传入的字段，
// 避免覆盖计数等字段（防止 Lost Update），空 fields 直接返回。
func (m *postModel) UpdateFields(ctx context.Context, id int64, fields map[string]any) error {
	if len(fields) == 0 {
		return nil
	}
	setClauses := make([]string, 0, len(fields))
	args := make([]any, 0, len(fields)+1)
	for col, val := range fields {
		if _, ok := allowedUpdateCols[col]; !ok {
			return fmt.Errorf("UpdateFields: disallowed column %q", col)
		}
		setClauses = append(setClauses, fmt.Sprintf("`%s`=?", col))
		args = append(args, val)
	}
	args = append(args, id)
	postIdKey := fmt.Sprintf("%s%v", cachePostIdPrefix, id)
	_, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (sql.Result, error) {
		query := fmt.Sprintf("update %s set %s where `id`=?", postTable, strings.Join(setClauses, ", "))
		return conn.ExecCtx(ctx, query, args...)
	}, postIdKey)
	return err
}

// InvalidatePostCache 删除帖子的 ID 缓存。
func (m *postModel) InvalidatePostCache(ctx context.Context, id int64) error {
	return m.DelCacheCtx(ctx, fmt.Sprintf("%s%v", cachePostIdPrefix, id))
}

// IncrViewCount 原子递增浏览数。不删除帖子缓存，避免每次详情阅读打穿缓存。
func (m *postModel) IncrViewCount(ctx context.Context, postId int64) error {
	query := fmt.Sprintf("update %s set `view_count`=`view_count`+1 where `id`=? and `status`=1", postTable)
	_, err := m.ExecNoCacheCtx(ctx, query, postId)
	return err
}

// IncrCommentCount 原子递增评论数，避免并发写丢失
func (m *postModel) IncrCommentCount(ctx context.Context, postId int64) error {
	postIdKey := fmt.Sprintf("%s%v", cachePostIdPrefix, postId)
	_, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (sql.Result, error) {
		query := fmt.Sprintf("update %s set `comment_count`=`comment_count`+1 where `id`=?", postTable)
		return conn.ExecCtx(ctx, query, postId)
	}, postIdKey)
	return err
}

// DecrCommentCount 原子递减评论数，不低于 0
func (m *postModel) DecrCommentCount(ctx context.Context, postId int64) error {
	postIdKey := fmt.Sprintf("%s%v", cachePostIdPrefix, postId)
	_, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (sql.Result, error) {
		query := fmt.Sprintf("update %s set `comment_count`=GREATEST(`comment_count`-1,0) where `id`=?", postTable)
		return conn.ExecCtx(ctx, query, postId)
	}, postIdKey)
	return err
}

// FindByIds 批量查询帖子，避免 N+1 查询
func (m *postModel) FindByIds(ctx context.Context, ids []int64) ([]*Post, error) {
	if len(ids) == 0 {
		return []*Post{}, nil
	}
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	placeholders := strings.Repeat("?,", len(ids))
	placeholders = placeholders[:len(placeholders)-1]
	var posts []*Post
	query := fmt.Sprintf("select %s from %s where `id` IN (%s)", postRows, postTable, placeholders)
	if err := m.QueryRowsNoCacheCtx(ctx, &posts, query, args...); err != nil {
		return nil, err
	}
	return posts, nil
}

// FindOne loads a post by id through the cache.
func (m *postModel) FindOne(ctx context.Context, id int64) (*Post, error) {
	postIdKey := fmt.Sprintf("%s%v", cachePostIdPrefix, id)
	var resp Post
	err := m.QueryRowCtx(ctx, &resp, postIdKey, func(ctx context.Context, conn sqlx.SqlConn, v any) error {
		query := fmt.Sprintf("select %s from %s where `id` = ? limit 1", postRows, postTable)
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

// Insert creates a post with every non-timestamp column (including media_ids) and evicts its cache key.
func (m *postModel) Insert(ctx context.Context, data *Post) (sql.Result, error) {
	postIdKey := fmt.Sprintf("%s%v", cachePostIdPrefix, data.Id)
	ret, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (result sql.Result, err error) {
		query := fmt.Sprintf("insert into %s (%s) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)", postTable, postRowsExpectAutoSet)
		return conn.ExecCtx(ctx, query, data.Id, data.AuthorId, data.Title, data.Content, data.Images, data.MediaIds, data.VideoUrl, data.CoverUrl, data.Status, data.Revision, data.ViewCount, data.LikeCount, data.CommentCount, data.FavoriteCount, data.ShareCount, data.IsTop, data.IsHot, data.IsEssence, data.CategoryId, data.PublishedAt)
	}, postIdKey)
	return ret, err
}

// Update rewrites every non-timestamp column of a post (including media_ids) and evicts its cache key.
func (m *postModel) Update(ctx context.Context, data *Post) error {
	postIdKey := fmt.Sprintf("%s%v", cachePostIdPrefix, data.Id)
	_, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (result sql.Result, err error) {
		query := fmt.Sprintf("update %s set %s where `id` = ?", postTable, postRowsWithPlaceHolder)
		return conn.ExecCtx(ctx, query, data.AuthorId, data.Title, data.Content, data.Images, data.MediaIds, data.VideoUrl, data.CoverUrl, data.Status, data.Revision, data.ViewCount, data.LikeCount, data.CommentCount, data.FavoriteCount, data.ShareCount, data.IsTop, data.IsHot, data.IsEssence, data.CategoryId, data.PublishedAt, data.Id)
	}, postIdKey)
	return err
}
