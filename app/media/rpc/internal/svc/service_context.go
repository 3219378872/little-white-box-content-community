package svc

import (
	"esx/app/media/rpc/internal/config"
	"esx/app/media/rpc/internal/model"
	"esx/app/media/rpc/internal/storage"
	"esx/pkg/outboxx"
	"fmt"

	"esx/pkg/mqx"
	"esx/pkg/util"

	cache "esx/pkg/modelcache"
	sqlx "esx/pkg/sqlstore"
)

// ServiceContext 持有媒体 RPC 的存储、对象存储与 outbox 投递依赖。
type ServiceContext struct {
	Config            config.Config
	MediaModel        model.MediaModel
	MediaCommandModel model.MediaCommandModel
	Storage           storage.ObjectStorage
	OutboxRelay       *outboxx.Relay
}

// NewServiceContext 初始化 ID 生成器、数据库、对象存储与 MQ；未配置 MQ 时不创建 relay。
func NewServiceContext(c config.Config) *ServiceContext {
	if err := util.InitSnowflakeFromEnv(4, 1); err != nil {
		panic(fmt.Sprintf("media snowflake initialization failed: %v", err))
	}
	conn := sqlx.NewMysql(c.DataSource)
	cacheConf := cache.CacheConf{
		cache.NodeConf{
			RedisConf: c.Redis.RedisConf,
			Weight:    100,
		},
	}

	s3Client, err := storage.NewS3Client(c.S3Storage)
	if err != nil {
		panic(fmt.Sprintf("media: 对象存储初始化失败: %v", err))
	}

	outboxStore := outboxx.NewSQLStore(conn)
	outboxRelay, err := mqx.NewOutboxRelay(c.MQ, outboxStore, c.Outbox.RelayConfig("media"))
	if err != nil {
		panic(err)
	}
	return &ServiceContext{
		Config:            c,
		MediaModel:        model.NewMediaModel(conn, cacheConf),
		MediaCommandModel: model.NewMediaCommandModel(conn, outboxStore),
		Storage:           s3Client,
		OutboxRelay:       outboxRelay,
	}
}
