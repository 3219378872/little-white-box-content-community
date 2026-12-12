package svc

import (
	"fmt"
	"time"

	"esx/app/review/internal/intake"
	"esx/app/review/internal/policy"
	"esx/app/review/internal/store"
	"esx/app/review/rpc/internal/config"
	"esx/pkg/mqx"
	"esx/pkg/outboxx"
	sqlx "esx/pkg/sqlstore"
	"esx/pkg/util"
)

// ServiceContext 持有审核 RPC 的存储、生效政策与送审接入；Clock 可在测试中替换。
type ServiceContext struct {
	Config      config.Config
	Store       Store
	Policy      *policy.Policy
	Ingester    Ingester
	OutboxRelay *outboxx.Relay
	Clock       func() time.Time
}

// NewServiceContext 装配数据库、ID 生成器与政策；未配置 MQ 时不创建 relay。
func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.DataSource)
	if err := util.InitSnowflakeFromEnv(10, 1); err != nil {
		panic(fmt.Sprintf("review rpc snowflake initialization failed: %v", err))
	}
	// 政策加载失败时拒绝启动，不使用旧缓存猜测。
	active, err := policy.Load(c.PolicyVersion)
	if err != nil {
		panic(fmt.Sprintf("review rpc policy %q: %v", c.PolicyVersion, err))
	}
	reviewStore := store.New(conn)
	relay, err := mqx.NewOutboxRelay(c.MQ, reviewStore.Outbox(), c.Outbox.RelayConfig("review-rpc"))
	if err != nil {
		panic(err)
	}
	return &ServiceContext{
		Config:      c,
		Store:       reviewStore,
		Policy:      active,
		Ingester:    &intake.Ingester{Store: reviewStore, Policy: active},
		OutboxRelay: relay,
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
