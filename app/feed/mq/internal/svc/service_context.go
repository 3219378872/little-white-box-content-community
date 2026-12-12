package svc

import (
	"esx/app/feed/internal/fanout"
	"esx/app/feed/internal/model"
	"esx/app/feed/mq/internal/config"
	"esx/app/user/rpc/userservice"

	"esx/pkg/rpcx"
	sqlx "esx/pkg/sqlstore"
)

// ServiceContext 持有 fanout 消费者的数据库模型、用户服务与推送阈值。
type ServiceContext struct {
	Config          config.Config
	OutboxModel     fanout.Outbox
	InboxModel      fanout.Inbox
	UserService     fanout.UserGetter
	BigVThreshold   int64
	FanoutBatchSize int64
}

// NewServiceContext 装配 MySQL 模型与带内部鉴权的用户服务客户端。
func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.DataSource)
	userRpcClient := rpcx.MustNewClient(c.UserRpc,
		rpcx.WithInternalAuth(c.InternalSecret))
	return &ServiceContext{
		Config:          c,
		OutboxModel:     model.NewFeedOutboxModel(conn),
		InboxModel:      model.NewFeedInboxModel(conn),
		UserService:     userservice.NewUserService(userRpcClient),
		BigVThreshold:   c.BigVThreshold,
		FanoutBatchSize: c.FanoutBatchSize,
	}
}
