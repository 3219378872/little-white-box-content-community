package model

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	sqlx "esx/pkg/sqlstore"
)

const (
	tagRows  = "`id`,`name`,`description`,`icon`,`post_count`,`follow_count`,`status`,`created_at`,`updated_at`"
	tagTable = "`tag`"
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
	FindList(ctx context.Context, limit int) ([]*Tag, error)
}

type tagModel struct {
	conn sqlx.SqlConn
}

// NewTagModel 查询可用标签。
func NewTagModel(conn sqlx.SqlConn) TagModel {
	return &tagModel{conn: conn}
}

// FindList returns active tags ordered by post count, defaulting to 20.
func (m *tagModel) FindList(ctx context.Context, limit int) ([]*Tag, error) {
	if limit <= 0 {
		limit = 20
	}

	var tags []*Tag
	query := fmt.Sprintf("select %s from %s where `status` = 1 order by `post_count` desc limit ?", tagRows, tagTable)
	err := m.conn.QueryRowsCtx(ctx, &tags, query, limit)
	if err != nil {
		return nil, err
	}
	return tags, nil
}
