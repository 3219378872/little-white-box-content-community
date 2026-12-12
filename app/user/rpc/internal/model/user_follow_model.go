package model

import (
	"context"
	"fmt"
	"strings"
	"time"

	sqlx "esx/pkg/sqlstore"
)

const (
	userFollowRows  = "`id`,`user_id`,`target_user_id`,`created_at`"
	userFollowTable = "`user_follow`"
)

type UserFollow struct {
	Id           int64     `db:"id"`
	UserId       int64     `db:"user_id"`        // 用户ID
	TargetUserId int64     `db:"target_user_id"` // 目标用户ID
	CreatedAt    time.Time `db:"created_at"`     // 创建时间
}

type UserFollowModel struct {
	conn sqlx.SqlConn
}

// NewUserFollowModel returns a model for the database table.
func NewUserFollowModel(conn sqlx.SqlConn) *UserFollowModel {
	return &UserFollowModel{conn: conn}
}

// FindFollowers pages the profiles following userID, most recent first.
func (m *UserFollowModel) FindFollowers(ctx context.Context, userID int64, offset, limit int64) ([]*UserProfile, error) {
	query := fmt.Sprintf(`SELECT %s
	FROM user_follow f
	JOIN user_profile p ON p.id = f.user_id
	WHERE f.target_user_id = ?
	ORDER BY f.id DESC
	LIMIT ?, ?`, prefixedProfileColumns("p."))
	var rows []*UserProfile
	err := m.conn.QueryRowsCtx(ctx, &rows, query, userID, offset, limit)
	return rows, err
}

// FindFollowing pages the profiles userID follows, most recent first.
func (m *UserFollowModel) FindFollowing(ctx context.Context, userID int64, offset, limit int64) ([]*UserProfile, error) {
	query := fmt.Sprintf(`SELECT %s
	FROM user_follow f
	JOIN user_profile p ON p.id = f.target_user_id
	WHERE f.user_id = ?
	ORDER BY f.id DESC
	LIMIT ?, ?`, prefixedProfileColumns("p."))
	var rows []*UserProfile
	err := m.conn.QueryRowsCtx(ctx, &rows, query, userID, offset, limit)
	return rows, err
}

// prefixedProfileColumns returns userProfileRows with each column prefixed.
func prefixedProfileColumns(prefix string) string {
	cols := strings.Split(userProfileRows, ",")
	for i, c := range cols {
		cols[i] = prefix + c
	}
	return strings.Join(cols, ",")
}

// CountFollowers counts relations targeting userID.
func (m *UserFollowModel) CountFollowers(ctx context.Context, userID int64) (int64, error) {
	var total int64
	err := m.conn.QueryRowCtx(ctx, &total, "SELECT COUNT(*) FROM user_follow WHERE target_user_id = ?", userID)
	return total, err
}

// CountFollowing counts relations created by userID.
func (m *UserFollowModel) CountFollowing(ctx context.Context, userID int64) (int64, error) {
	var total int64
	err := m.conn.QueryRowCtx(ctx, &total, "SELECT COUNT(*) FROM user_follow WHERE user_id = ?", userID)
	return total, err
}

// FindOneByUserIdTargetUserId loads a relation by its unique key; ErrNotFound when missing.
func (m *UserFollowModel) FindOneByUserIdTargetUserId(ctx context.Context, userId int64, targetUserId int64) (*UserFollow, error) {
	var resp UserFollow
	query := fmt.Sprintf("select %s from %s where `user_id` = ? and `target_user_id` = ? limit 1", userFollowRows, userFollowTable)
	err := m.conn.QueryRowCtx(ctx, &resp, query, userId, targetUserId)
	switch err {
	case nil:
		return &resp, nil
	case sqlx.ErrNotFound:
		return nil, ErrNotFound
	default:
		return nil, err
	}
}
