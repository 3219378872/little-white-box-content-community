package model

import (
	"context"
	"fmt"
	"time"

	sqlx "esx/pkg/sqlstore"
)

const (
	userTagRows  = "`id`,`user_id`,`tag_name`,`weight`,`created_at`,`updated_at`"
	userTagTable = "`user_tag`"
)

type UserTag struct {
	Id        int64     `db:"id"`
	UserId    int64     `db:"user_id"`    // 用户ID
	TagName   string    `db:"tag_name"`   // 标签名
	Weight    int64     `db:"weight"`     // 权重
	CreatedAt time.Time `db:"created_at"` // 创建时间
	UpdatedAt time.Time `db:"updated_at"` // 更新时间
}

type UserTagModel struct {
	conn sqlx.SqlConn
}

// NewUserTagModel returns a model for the database table.
func NewUserTagModel(conn sqlx.SqlConn) *UserTagModel {
	return &UserTagModel{conn: conn}
}

// FindByUserId 返回用户的标签（按权重降序），供 GetUserTags RPC 使用。
func (m *UserTagModel) FindByUserId(ctx context.Context, userID int64) ([]*UserTag, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("user tag query requires a valid user id")
	}
	var tags []*UserTag
	query := fmt.Sprintf("select %s from %s where `user_id` = ? order by `weight` desc, `id` asc", userTagRows, userTagTable)
	if err := m.conn.QueryRowsCtx(ctx, &tags, query, userID); err != nil {
		return nil, err
	}
	return tags, nil
}
