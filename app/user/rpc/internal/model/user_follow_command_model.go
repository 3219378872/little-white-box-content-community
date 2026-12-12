package model

import (
	"context"
	"fmt"

	"esx/pkg/outboxx"

	sqlx "esx/pkg/sqlstore"
)

// OutboxEnqueuer 在业务事务内写入 outbox 事件。
type OutboxEnqueuer interface {
	Enqueue(ctx context.Context, session sqlx.Session, event outboxx.Event) error
}

// UserFollowCommandModel 是关注关系的事务写入。
type UserFollowCommandModel interface {
	SetFollowing(ctx context.Context, userID, targetUserID int64, following bool, event outboxx.Event) error
}

// userFollowCommandModel 是基于 MySQL 事务的实现。
type userFollowCommandModel struct {
	conn   sqlx.SqlConn
	outbox OutboxEnqueuer
}

// NewUserFollowCommandModel 创建关注写模型；outbox 必须与业务写入共用同一连接。
func NewUserFollowCommandModel(conn sqlx.SqlConn, outbox OutboxEnqueuer) UserFollowCommandModel {
	return &userFollowCommandModel{conn: conn, outbox: outbox}
}

// SetFollowing 只在关系发生变化时更新双方计数并写入事件。三者共同提交或回滚。
func (m *userFollowCommandModel) SetFollowing(
	ctx context.Context, userID, targetUserID int64, following bool, event outboxx.Event,
) error {
	if m == nil || m.conn == nil || m.outbox == nil {
		return fmt.Errorf("user follow command model is not configured")
	}
	var relation, updateViewer, updateTarget string
	if following {
		relation = "INSERT IGNORE INTO user_follow (user_id, target_user_id) VALUES (?, ?)"
		updateViewer = "UPDATE user_profile SET following_count = following_count + 1 WHERE id = ?"
		updateTarget = "UPDATE user_profile SET follower_count = follower_count + 1 WHERE id = ?"
	} else {
		relation = "DELETE FROM user_follow WHERE user_id = ? AND target_user_id = ?"
		updateViewer = "UPDATE user_profile SET following_count = GREATEST(following_count - 1, 0) WHERE id = ?"
		updateTarget = "UPDATE user_profile SET follower_count = GREATEST(follower_count - 1, 0) WHERE id = ?"
	}
	return m.conn.TransactCtx(ctx, func(ctx context.Context, session sqlx.Session) error {
		result, err := session.ExecCtx(ctx, relation, userID, targetUserID)
		if err != nil {
			return err
		}
		changed, err := result.RowsAffected()
		if err != nil || changed == 0 {
			return err
		}
		if _, err = session.ExecCtx(ctx, updateViewer, userID); err != nil {
			return err
		}
		if _, err = session.ExecCtx(ctx, updateTarget, targetUserID); err != nil {
			return err
		}
		return m.outbox.Enqueue(ctx, session, event)
	})
}
