package svc

import (
	"context"
	"esx/app/content/rpc/contentservice"
	"esx/app/interaction/rpc/internal/config"
	model2 "esx/app/interaction/rpc/internal/model"
	"esx/pkg/mqx"
	"esx/pkg/outboxx"
	"esx/pkg/util"
	"fmt"

	"github.com/cloudwego/kitex/client/callopt"

	cache "esx/pkg/modelcache"
	"esx/pkg/rpcx"
	sqlx "esx/pkg/sqlstore"
)

// ServiceContext holds interaction storage, the outbox relay and the content
// client used to check that targets are interactable.
type ServiceContext struct {
	Config              config.Config
	FavoriteModel       model2.FavoriteModel
	LikeRecordModel     model2.LikeRecordModel
	InteractionCommands model2.InteractionCommandModel
	OutboxRelay         *outboxx.Relay
	ContentService      ContentService
}

// ContentService is the subset Interaction uses to enforce CORE-034.
type ContentService interface {
	AssertInteractable(ctx context.Context, in *contentservice.AssertInteractableReq, opts ...callopt.Option) (*contentservice.AssertInteractableResp, error)
}

// NewServiceContext wires MySQL models, Redis, the outbox relay and the optional
// content client.
func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.DataSource)
	conf := cache.CacheConf{
		cache.NodeConf{
			RedisConf: c.Redis.RedisConf,
			Weight:    100,
		},
	}

	if err := util.InitSnowflakeFromEnv(3, 1); err != nil {
		panic(fmt.Sprintf("interaction snowflake initialization failed: %v", err))
	}

	outboxStore := outboxx.NewSQLStore(conn)
	outboxRelay, err := mqx.NewOutboxRelay(c.MQ, outboxStore, c.Outbox.RelayConfig("interaction"))
	if err != nil {
		panic(err)
	}
	var contentService ContentService
	if len(c.ContentRpc.Etcd.Hosts) > 0 || len(c.ContentRpc.Endpoints) > 0 || c.ContentRpc.Target != "" {
		contentClient := rpcx.MustNewClient(c.ContentRpc, rpcx.WithInternalAuth(c.InternalSecret))
		contentService = contentservice.NewContentService(contentClient)
	}

	return &ServiceContext{
		Config:              c,
		FavoriteModel:       model2.NewFavoriteModel(conn, conf),
		LikeRecordModel:     model2.NewLikeRecordModel(conn, conf),
		InteractionCommands: model2.NewInteractionCommandModel(conn, outboxStore),
		OutboxRelay:         outboxRelay,
		ContentService:      contentService,
	}
}
