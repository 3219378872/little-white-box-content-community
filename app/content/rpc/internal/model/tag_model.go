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
	tagRows              = "`id`,`name`,`description`,`icon`,`post_count`,`follow_count`,`status`,`created_at`,`updated_at`"
	tagRowsExpectAutoSet = "`id`,`name`,`description`,`icon`,`post_count`,`follow_count`,`status`"
	cacheTagIdPrefix     = "cache:tag:id:"
	cacheTagNamePrefix   = "cache:tag:name:"
	tagTable             = "`tag`"
)

type Tag struct {
	Id          int64          `db:"id"`
	Name        string         `db:"name"`         // 标签名
	Description sql.NullString `db:"description"`  // 标签描述
	Icon        sql.NullString `db:"icon"`         // 标签图标
	PostCount   int64          `db:"post_count"`   // 帖子数
	FollowCount int64          `db:"follow_count"` // 关注数
	Status      int64          `db:"status"`       // 状态 0:禁用 1:正常
	CreatedAt   time.Time      `db:"created_at"`   // 创建时间
	UpdatedAt   time.Time      `db:"updated_at"`   // 更新时间
}

type TagModel interface {
	Insert(ctx context.Context, data *Tag) (sql.Result, error)
	FindOneByName(ctx context.Context, name string) (*Tag, error)
	FindList(ctx context.Context, limit int) ([]*Tag, error)
}

type tagModel struct {
	sqlc.CachedConn
}

// NewTagModel returns a model for the database table.
func NewTagModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) TagModel {
	return &tagModel{CachedConn: sqlc.NewConn(conn, c, opts...)}
}

// FindList returns active tags ordered by post count, defaulting to 20.
func (m *tagModel) FindList(ctx context.Context, limit int) ([]*Tag, error) {
	if limit <= 0 {
		limit = 20
	}

	var tags []*Tag
	query := fmt.Sprintf("select %s from %s where `status` = 1 order by `post_count` desc limit ?", tagRows, tagTable)
	err := m.QueryRowsNoCacheCtx(ctx, &tags, query, limit)
	if err != nil {
		return nil, err
	}
	return tags, nil
}

// FindOneByName loads a tag by its unique name; the cache maps the name to the
// id, then to the row.
func (m *tagModel) FindOneByName(ctx context.Context, name string) (*Tag, error) {
	tagNameKey := fmt.Sprintf("%s%v", cacheTagNamePrefix, name)
	var resp Tag
	err := m.QueryRowIndexCtx(ctx, &resp, tagNameKey, m.formatPrimary, func(ctx context.Context, conn sqlx.SqlConn, v any) (i any, e error) {
		query := fmt.Sprintf("select %s from %s where `name` = ? limit 1", tagRows, tagTable)
		if err := conn.QueryRowCtx(ctx, &resp, query, name); err != nil {
			return nil, err
		}
		return resp.Id, nil
	}, m.queryPrimary)
	switch err {
	case nil:
		return &resp, nil
	case sqlc.ErrNotFound:
		return nil, ErrNotFound
	default:
		return nil, err
	}
}

// Insert creates a tag and evicts its cache keys.
func (m *tagModel) Insert(ctx context.Context, data *Tag) (sql.Result, error) {
	tagIdKey := fmt.Sprintf("%s%v", cacheTagIdPrefix, data.Id)
	tagNameKey := fmt.Sprintf("%s%v", cacheTagNamePrefix, data.Name)
	ret, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (result sql.Result, err error) {
		query := fmt.Sprintf("insert into %s (%s) values (?, ?, ?, ?, ?, ?, ?)", tagTable, tagRowsExpectAutoSet)
		return conn.ExecCtx(ctx, query, data.Id, data.Name, data.Description, data.Icon, data.PostCount, data.FollowCount, data.Status)
	}, tagIdKey, tagNameKey)
	return ret, err
}

// formatPrimary builds the id cache key used by the unique-key index cache.
func (m *tagModel) formatPrimary(primary any) string {
	return fmt.Sprintf("%s%v", cacheTagIdPrefix, primary)
}

// queryPrimary loads the row for an id resolved from the unique-key cache.
func (m *tagModel) queryPrimary(ctx context.Context, conn sqlx.SqlConn, v, primary any) error {
	query := fmt.Sprintf("select %s from %s where `id` = ? limit 1", tagRows, tagTable)
	return conn.QueryRowCtx(ctx, v, query, primary)
}
