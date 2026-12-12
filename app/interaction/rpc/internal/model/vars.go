package model

import sqlx "esx/pkg/sqlstore"

var ErrNotFound = sqlx.ErrNotFound

// 状态常量
const (
	StatusInactive = 0
	StatusActive   = 1
)
