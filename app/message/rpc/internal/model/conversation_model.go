package model

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	sqlx "esx/pkg/sqlstore"
)

const (
	conversationRows  = "`id`,`user_id`,`target_user_id`,`last_message`,`last_message_time`,`unread_count`,`created_at`,`updated_at`"
	conversationTable = "`conversation`"
)

type Conversation struct {
	Id              int64          `db:"id"`
	UserId          int64          `db:"user_id"`           // 用户ID
	TargetUserId    int64          `db:"target_user_id"`    // 目标用户ID
	LastMessage     sql.NullString `db:"last_message"`      // 最后一条消息
	LastMessageTime sql.NullTime   `db:"last_message_time"` // 最后消息时间
	UnreadCount     int64          `db:"unread_count"`      // 未读数
	CreatedAt       time.Time      `db:"created_at"`        // 创建时间
	UpdatedAt       time.Time      `db:"updated_at"`        // 更新时间
}

type ConversationModel struct {
	db sqlx.SqlConn
}

// NewConversationModel 创建会话模型。
func NewConversationModel(conn sqlx.SqlConn) *ConversationModel {
	return &ConversationModel{db: conn}
}

// FindByUser 分页列出用户的会话，按最后消息时间倒序，并返回总数；直查数据库，不经缓存。
func (m *ConversationModel) FindByUser(ctx context.Context, userID int64, page int64, pageSize int64) ([]*Conversation, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	offset := (page - 1) * pageSize
	var total int64
	countQuery := fmt.Sprintf("select count(*) from %s where `user_id` = ?", conversationTable)
	if err := m.db.QueryRowCtx(ctx, &total, countQuery, userID); err != nil {
		return nil, 0, err
	}
	query := fmt.Sprintf("select %s from %s where `user_id` = ? order by `last_message_time` desc, `id` desc limit ? offset ?", conversationRows, conversationTable)
	var rows []*Conversation
	if err := m.db.QueryRowsCtx(ctx, &rows, query, userID, pageSize, offset); err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

// FindOneForUser 读取属于该用户的会话；不属于该用户时返回未找到。
func (m *ConversationModel) FindOneForUser(ctx context.Context, userID int64, conversationID int64) (*Conversation, error) {
	query := fmt.Sprintf("select %s from %s where `id` = ? and `user_id` = ? limit 1", conversationRows, conversationTable)
	var row Conversation
	if err := m.db.QueryRowCtx(ctx, &row, query, conversationID, userID); err != nil {
		return nil, err
	}
	return &row, nil
}
