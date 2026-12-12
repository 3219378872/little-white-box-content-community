package model

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	sqlx "esx/pkg/sqlstore"
)

const (
	messageRows  = "`id`,`conversation_id`,`sender_id`,`receiver_id`,`content`,`msg_type`,`status`,`media_id`,`created_at`"
	messageTable = "`message`"
)

type Message struct {
	Id             int64         `db:"id"`
	ConversationId int64         `db:"conversation_id"` // 会话ID
	SenderId       int64         `db:"sender_id"`       // 发送者ID
	ReceiverId     int64         `db:"receiver_id"`     // 接收者ID
	Content        string        `db:"content"`         // 消息内容
	MsgType        int64         `db:"msg_type"`        // 消息类型 1:文本 2:图片 3:视频 4:语音
	Status         int64         `db:"status"`          // 状态 0:未读 1:已读
	MediaId        sql.NullInt64 `db:"media_id"`        // 媒体消息引用
	CreatedAt      time.Time     `db:"created_at"`      // 创建时间
}

type MessageModel struct {
	db sqlx.SqlConn
}

// NewMessageModel 创建私信模型。
func NewMessageModel(conn sqlx.SqlConn) *MessageModel {
	return &MessageModel{db: conn}
}

// FindByUserConversation 按 ID 倒序读取两人之间早于 lastID 的私信，多取一条判断是否还有更多。
func (m *MessageModel) FindByUserConversation(ctx context.Context, userID int64, targetUserID int64, lastID int64, limit int64) ([]*Message, bool, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	queryLimit := limit + 1
	where := "where ((`sender_id` = ? and `receiver_id` = ?) or (`sender_id` = ? and `receiver_id` = ?))"
	args := []any{userID, targetUserID, targetUserID, userID}
	if lastID > 0 {
		where += " and `id` < ?"
		args = append(args, lastID)
	}
	query := fmt.Sprintf("select %s from %s %s order by `id` desc limit ?", messageRows, messageTable, where)
	args = append(args, queryLimit)
	var rows []*Message
	if err := m.db.QueryRowsCtx(ctx, &rows, query, args...); err != nil {
		return nil, false, err
	}
	hasMore := int64(len(rows)) > limit
	if hasMore {
		rows = rows[:limit]
	}
	return rows, hasMore, nil
}

// CountUnreadByUser 统计用户收到的未读私信数。
func (m *MessageModel) CountUnreadByUser(ctx context.Context, userID int64) (int64, error) {
	var count int64
	query := fmt.Sprintf("select count(*) from %s where `receiver_id` = ? and `status` = 0", messageTable)
	if err := m.db.QueryRowCtx(ctx, &count, query, userID); err != nil {
		return 0, err
	}
	return count, nil
}
