package svc

import (
	"context"
	"fmt"
	"time"

	"esx/app/ad/internal/assets"
	"esx/app/ad/internal/serving"
	"esx/app/ad/internal/store"
	"esx/app/ad/rpc/internal/config"
	"esx/pkg/mqx"
	"esx/pkg/outboxx"
	redis "esx/pkg/redisstore"
	sqlx "esx/pkg/sqlstore"
	"esx/pkg/util"
)

// ServiceContext 持有广告 RPC 的存储、素材、投放索引与短期缓存；Clock 可在测试中替换。
type ServiceContext struct {
	Config      config.Config
	Store       Store
	Assets      AssetStorage
	Redis       serving.KV
	Index       serving.Index
	Cache       *Cache
	OutboxRelay *outboxx.Relay
	Clock       func() time.Time
}

// NewServiceContext 装配数据库、ID 生成器、素材存储与 Redis；缓存 TTL 限制在 1～30 秒（ADS-032）。
func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.DataSource)
	if err := util.InitSnowflakeFromEnv(12, 1); err != nil {
		panic(fmt.Sprintf("ad rpc snowflake initialization failed: %v", err))
	}
	storage, err := assets.New(context.Background(), assets.Config{
		Endpoint: c.Assets.Endpoint, AccessKey: c.Assets.AccessKey, SecretKey: c.Assets.SecretKey,
		UseSSL: c.Assets.UseSSL, Region: c.Assets.Region, PrivateBucket: c.Assets.PrivateBucket,
		PublicBucket: c.Assets.PublicBucket, PublicBaseURL: c.Assets.PublicBaseURL,
	})
	if err != nil {
		panic(fmt.Sprintf("ad rpc asset storage initialization failed: %v", err))
	}
	kv := redis.MustNewRedis(c.Redis.RedisConf)
	adStore := store.New(conn)
	relay, err := mqx.NewOutboxRelay(c.MQ, adStore.Outbox(), c.Outbox.RelayConfig("ad-rpc"))
	if err != nil {
		panic(err)
	}
	return &ServiceContext{
		OutboxRelay: relay,
		Config:      c,
		Store:       adStore,
		Assets:      storage,
		Redis:       kv,
		Index:       serving.Index{KV: kv},
		Cache:       NewCache(time.Duration(min(max(c.EligibilityCacheMs, 1000), 30000)) * time.Millisecond),
		Clock:       time.Now,
	}
}

// Now 返回当前时间，优先使用注入的时钟。
func (s *ServiceContext) Now() time.Time {
	if s.Clock != nil {
		return s.Clock()
	}
	return time.Now()
}
