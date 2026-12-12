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

// Follow inserts the relation and bumps both counters in one transaction;
// an existing relation changes nothing. Emits no event; the RPC path uses
// UserFollowCommandModel.
func (m *UserFollowModel) Follow(ctx context.Context, userID, targetUserID int64) error {
	return m.conn.TransactCtx(ctx, func(ctx context.Context, session sqlx.Session) error {
		result, err := session.ExecCtx(ctx,
			"INSERT IGNORE INTO user_follow (user_id, target_user_id) VALUES (?, ?)",
			userID, targetUserID,
		)
		if err != nil {
			return err
		}
		changed, err := result.RowsAffected()
		if err != nil || changed == 0 {
			return err
		}
		if _, err = session.ExecCtx(ctx,
			"UPDATE user_profile SET following_count = following_count + 1 WHERE id = ?", userID,
		); err != nil {
			return err
		}
		_, err = session.ExecCtx(ctx,
			"UPDATE user_profile SET follower_count = follower_count + 1 WHERE id = ?", targetUserID,
		)
		return err
	})
}

// Unfollow deletes the relation and lowers both counters (never below zero) in
// one transaction; a missing relation changes nothing.
func (m *UserFollowModel) Unfollow(ctx context.Context, userID, targetUserID int64) error {
	return m.conn.TransactCtx(ctx, func(ctx context.Context, session sqlx.Session) error {
		result, err := session.ExecCtx(ctx,
			"DELETE FROM user_follow WHERE user_id = ? AND target_user_id = ?", userID, targetUserID,
		)
		if err != nil {
			return err
		}
		changed, err := result.RowsAffected()
		if err != nil || changed == 0 {
			return err
		}
		if _, err = session.ExecCtx(ctx,
			"UPDATE user_profile SET following_count = GREATEST(following_count - 1, 0) WHERE id = ?", userID,
		); err != nil {
			return err
		}
		_, err = session.ExecCtx(ctx,
			"UPDATE user_profile SET follower_count = GREATEST(follower_count - 1, 0) WHERE id = ?", targetUserID,
		)
		return err
	})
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
