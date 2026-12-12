package model

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	sqlc "esx/pkg/cachedstore"
	cache "esx/pkg/modelcache"
	"esx/pkg/pageutil"
	sqlx "esx/pkg/sqlstore"
)

const (
	favoriteRows                    = "`id`,`user_id`,`post_id`,`folder_id`,`status`,`created_at`,`updated_at`"
	cacheFavoriteIdPrefix           = "cache:favorite:id:"
	cacheFavoriteUserIdPostIdPrefix = "cache:favorite:userId:postId:"
	favoriteTable                   = "`favorite`"
)

type Favorite struct {
	Id        int64         `db:"id"`
	UserId    int64         `db:"user_id"`    // 用户ID
	PostId    int64         `db:"post_id"`    // 帖子ID
	FolderId  sql.NullInt64 `db:"folder_id"`  // 收藏夹ID
	Status    int64         `db:"status"`     // 状态 0:取消 1:收藏
	CreatedAt time.Time     `db:"created_at"` // 创建时间
	UpdatedAt time.Time     `db:"updated_at"` // 更新时间
}

type FavoriteModel interface {
	FindOneByUserIdPostId(ctx context.Context, userId int64, postId int64) (*Favorite, error)
	FindActivePostIds(ctx context.Context, userID int64, page, pageSize int32) ([]int64, int64, error)
	UpsertFavoriteStatus(ctx context.Context, userId, postId, status int64) (sql.Result, error)
	FindFavoriteStatusByUserAndPosts(ctx context.Context, userId int64, postIds []int64) (map[int64]bool, error)
	UpdateStatusById(ctx context.Context, id, expectedStatus, newStatus int64) (sql.Result, error)
	InvalidateFavoriteCache(ctx context.Context, id, userId, postId int64) error
}

type favoriteModel struct {
	sqlc.CachedConn
}

// NewFavoriteModel returns a model for the database table.
func NewFavoriteModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) FavoriteModel {
	return &favoriteModel{CachedConn: sqlc.NewConn(conn, c, opts...)}
}

// Read authority before deciding whether an unfavorite command is a no-op;
// asynchronous cache cleanup must not suppress a committed relation's removal.
func (m *favoriteModel) FindOneByUserIdPostId(ctx context.Context, userID, postID int64) (*Favorite, error) {
	var record Favorite
	err := m.QueryRowNoCacheCtx(ctx, &record,
		"SELECT "+favoriteRows+" FROM "+favoriteTable+" WHERE user_id=? AND post_id=? LIMIT 1", userID, postID)
	if err != nil {
		return nil, err
	}
	return &record, nil
}

// FindActivePostIds pages a user's active favorites, newest first, and returns
// the total; pages past the window return pageutil.ErrPageWindow.
func (m *favoriteModel) FindActivePostIds(ctx context.Context, userID int64, page, pageSize int32) ([]int64, int64, error) {
	offset, err := pageutil.PageOffset(page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	var rows []struct {
		PostID int64 `db:"post_id"`
	}
	query := fmt.Sprintf("select `post_id` from %s where `user_id` = ? and `status` = 1 order by `created_at` desc limit ?, ?", favoriteTable)
	if err := m.QueryRowsNoCacheCtx(ctx, &rows, query, userID, offset, pageSize); err != nil {
		return nil, 0, err
	}
	postIDs := make([]int64, 0, len(rows))
	for _, row := range rows {
		postIDs = append(postIDs, row.PostID)
	}

	var total int64
	countQuery := fmt.Sprintf("select count(*) from %s where `user_id` = ? and `status` = 1", favoriteTable)
	if err := m.QueryRowNoCacheCtx(ctx, &total, countQuery, userID); err != nil {
		return nil, 0, err
	}

	return postIDs, total, nil
}

// UpsertFavoriteStatus creates the favorite or overwrites its status.
func (m *favoriteModel) UpsertFavoriteStatus(ctx context.Context, userId, postId, status int64) (sql.Result, error) {
	query := fmt.Sprintf(
		"insert into %s (`user_id`,`post_id`,`status`) values (?,?,?) on duplicate key update `status`=values(`status`)",
		favoriteTable,
	)
	return m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (sql.Result, error) {
		return conn.ExecCtx(ctx, query, userId, postId, status)
	})
}

// FindFavoriteStatusByUserAndPosts returns which of the posts the user has an
// active favorite on; missing posts are false.
func (m *favoriteModel) FindFavoriteStatusByUserAndPosts(ctx context.Context, userId int64, postIds []int64) (map[int64]bool, error) {
	if len(postIds) == 0 {
		return map[int64]bool{}, nil
	}
	placeholders := strings.Repeat("?,", len(postIds))
	placeholders = placeholders[:len(placeholders)-1]
	args := make([]any, 0, len(postIds)+1)
	args = append(args, userId)
	for _, id := range postIds {
		args = append(args, id)
	}

	var rows []struct {
		PostId int64 `db:"post_id"`
		Status int64 `db:"status"`
	}
	query := fmt.Sprintf("select `post_id`,`status` from %s where `user_id`=? and `post_id` in (%s)", favoriteTable, placeholders)
	if err := m.QueryRowsNoCacheCtx(ctx, &rows, query, args...); err != nil {
		return nil, err
	}

	results := make(map[int64]bool, len(rows))
	for _, r := range rows {
		results[r.PostId] = r.Status == StatusActive
	}
	return results, nil
}

// InvalidateFavoriteCache evicts the (user, post) key and, when known, the id key.
func (m *favoriteModel) InvalidateFavoriteCache(ctx context.Context, id, userId, postId int64) error {
	keys := []string{fmt.Sprintf("%s%v:%v", cacheFavoriteUserIdPostIdPrefix, userId, postId)}
	if id > 0 {
		keys = append(keys, fmt.Sprintf("%s%v", cacheFavoriteIdPrefix, id))
	}
	return m.DelCacheCtx(ctx, keys...)
}

// UpdateStatusById changes status only from expectedStatus, so concurrent
// toggles cannot both apply.
func (m *favoriteModel) UpdateStatusById(ctx context.Context, id, expectedStatus, newStatus int64) (sql.Result, error) {
	query := fmt.Sprintf("update %s set `status`=? where `id`=? and `status`=?", favoriteTable)
	return m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (sql.Result, error) {
		return conn.ExecCtx(ctx, query, newStatus, id, expectedStatus)
	})
}
