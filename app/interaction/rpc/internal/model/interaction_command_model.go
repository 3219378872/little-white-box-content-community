package model

import (
	"context"
	"errors"
	"fmt"

	"esx/pkg/outboxx"

	sqlx "esx/pkg/sqlstore"
)

var ErrNoStateChange = errors.New("interaction state did not change")

// targetTypePost 是收藏唯一支持的目标类型（帖子）。
const targetTypePost int64 = 1

// OutboxEnqueuer 在业务事务内写入 outbox 事件。
type OutboxEnqueuer interface {
	Enqueue(ctx context.Context, session sqlx.Session, event outboxx.Event) error
}

// CountSnapshot 是本事务更新计数后目标在 action_count 中的绝对计数与序号。
// Seq 在计数行的行锁内递增，同一目标的快照因此可以按 Seq 全序比较。
type CountSnapshot struct {
	LikeCount     int64 `db:"like_count"`
	FavoriteCount int64 `db:"favorite_count"`
	Seq           int64 `db:"count_seq"`
}

// EventBuilder 在事务内根据最新计数快照构造 outbox 事件，使事件携带与状态同时提交的权威计数。
type EventBuilder func(CountSnapshot) (outboxx.Event, error)

// InteractionCommandModel 是点赞/收藏的事务写入：状态、计数与行为事件一起提交。
type InteractionCommandModel interface {
	SetLike(ctx context.Context, userID, targetID, targetType int64, active bool, build EventBuilder) (int64, error)
	SetFavorite(ctx context.Context, userID, postID int64, active bool, build EventBuilder) (int64, error)
}

// interactionCommandModel 是基于 MySQL 事务的实现。
type interactionCommandModel struct {
	conn   sqlx.SqlConn
	outbox OutboxEnqueuer
}

// NewInteractionCommandModel 创建互动写模型；outbox 必须与业务写入共用同一连接。
func NewInteractionCommandModel(conn sqlx.SqlConn, outbox OutboxEnqueuer) InteractionCommandModel {
	return &interactionCommandModel{conn: conn, outbox: outbox}
}

// 计数行的 upsert：行不存在时以本次变化后的值创建（序号从 1 开始），存在时调整计数并递增序号。
// 递减也走 upsert，保证事务内总能读回快照；GREATEST 防止历史数据异常时减成负数。
const (
	incrLikeCountSQL = `INSERT INTO action_count
            (target_id, target_type, like_count, favorite_count, comment_count, share_count, count_seq)
            VALUES (?, ?, 1, 0, 0, 0, 1)
            ON DUPLICATE KEY UPDATE like_count = like_count + 1, count_seq = count_seq + 1`
	decrLikeCountSQL = `INSERT INTO action_count
            (target_id, target_type, like_count, favorite_count, comment_count, share_count, count_seq)
            VALUES (?, ?, 0, 0, 0, 0, 1)
            ON DUPLICATE KEY UPDATE like_count = GREATEST(like_count - 1, 0), count_seq = count_seq + 1`
	incrFavoriteCountSQL = `INSERT INTO action_count
            (target_id, target_type, like_count, favorite_count, comment_count, share_count, count_seq)
            VALUES (?, ?, 0, 1, 0, 0, 1)
            ON DUPLICATE KEY UPDATE favorite_count = favorite_count + 1, count_seq = count_seq + 1`
	decrFavoriteCountSQL = `INSERT INTO action_count
            (target_id, target_type, like_count, favorite_count, comment_count, share_count, count_seq)
            VALUES (?, ?, 0, 0, 0, 0, 1)
            ON DUPLICATE KEY UPDATE favorite_count = GREATEST(favorite_count - 1, 0), count_seq = count_seq + 1`
	// 本事务刚写过该行并持有行锁，读到的就是本次变化后的计数与序号。
	countSnapshotSQL = `SELECT like_count, favorite_count, count_seq FROM action_count
            WHERE target_id = ? AND target_type = ? LIMIT 1`
)

// SetLike 只按用户和目标的唯一键写入。取消时直接做条件更新，不先读可能过期的关系。
func (m *interactionCommandModel) SetLike(ctx context.Context, userID, targetID, targetType int64, active bool, build EventBuilder) (int64, error) {
	if active {
		return m.change(ctx, targetID, targetType, build, incrLikeCountSQL,
			`INSERT INTO like_record (user_id, target_id, target_type, status) VALUES (?, ?, ?, 1)
			 ON DUPLICATE KEY UPDATE id = LAST_INSERT_ID(id), status = 1`, userID, targetID, targetType)
	}
	return m.change(ctx, targetID, targetType, build, decrLikeCountSQL,
		`UPDATE like_record SET id = LAST_INSERT_ID(id), status = 0
		 WHERE user_id = ? AND target_id = ? AND target_type = ? AND status = 1`, userID, targetID, targetType)
}

// SetFavorite 收藏只支持帖子。取消一个从未收藏的帖子不会创建记录。
func (m *interactionCommandModel) SetFavorite(ctx context.Context, userID, postID int64, active bool, build EventBuilder) (int64, error) {
	if active {
		return m.change(ctx, postID, targetTypePost, build, incrFavoriteCountSQL,
			`INSERT INTO favorite (user_id, post_id, status) VALUES (?, ?, 1)
			 ON DUPLICATE KEY UPDATE id = LAST_INSERT_ID(id), status = 1`, userID, postID)
	}
	return m.change(ctx, postID, targetTypePost, build, decrFavoriteCountSQL,
		`UPDATE favorite SET id = LAST_INSERT_ID(id), status = 0
		 WHERE user_id = ? AND post_id = ? AND status = 1`, userID, postID)
}

// change 在一个事务内提交关系、计数与事件。只有关系变化时才推进计数序号。
// 插入返回自增 ID，复活与取消用 LAST_INSERT_ID(id) 返回同一 ID，供提交后清缓存。
func (m *interactionCommandModel) change(ctx context.Context, targetID, targetType int64,
	build EventBuilder, countSQL, relationSQL string, args ...any,
) (int64, error) {
	if m == nil || m.conn == nil || m.outbox == nil || build == nil {
		return 0, fmt.Errorf("interaction command model is not configured")
	}
	var recordID int64
	err := m.conn.TransactCtx(ctx, func(ctx context.Context, session sqlx.Session) error {
		result, err := session.ExecCtx(ctx, relationSQL, args...)
		if err != nil {
			return err
		}
		changed, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if changed == 0 {
			return ErrNoStateChange
		}
		recordID, err = result.LastInsertId()
		if err != nil {
			return err
		}
		if _, err = session.ExecCtx(ctx, countSQL, targetID, targetType); err != nil {
			return err
		}
		return m.enqueueWithSnapshot(ctx, session, targetID, targetType, build)
	})
	return recordID, err
}

// enqueueWithSnapshot 读回本事务刚更新的计数行，据此构造事件并在同一事务入队，
// 下游拿到的计数与关系状态同时提交，不会出现事件与计数不一致。
func (m *interactionCommandModel) enqueueWithSnapshot(
	ctx context.Context,
	session sqlx.Session,
	targetID, targetType int64,
	build EventBuilder,
) error {
	var snapshot CountSnapshot
	if err := session.QueryRowCtx(ctx, &snapshot, countSnapshotSQL, targetID, targetType); err != nil {
		return fmt.Errorf("read action count snapshot: %w", err)
	}
	event, err := build(snapshot)
	if err != nil {
		return fmt.Errorf("build interaction event: %w", err)
	}
	return m.outbox.Enqueue(ctx, session, event)
}
