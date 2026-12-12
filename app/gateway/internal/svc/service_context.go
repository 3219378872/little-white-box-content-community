package svc

import (
	"esx/app/ad/rpc/adservice"
	"esx/app/assistant/rpc/assistantservice"
	"esx/app/behavior/rpc/behaviorservice"
	"esx/app/content/rpc/contentservice"
	"esx/app/feed/rpc/feedservice"
	"esx/app/gateway/internal/config"
	gatewaymiddleware "esx/app/gateway/internal/middleware"
	"esx/app/interaction/rpc/interactionservice"
	"esx/app/media/rpc/mediaservice"
	"esx/app/message/rpc/messageservice"
	"esx/app/review/rpc/reviewservice"
	"esx/app/search/rpc/searchservice"
	"esx/app/user/rpc/userservice"
	"esx/pkg/jwtx"
	"esx/pkg/middleware"

	"context"
	"esx/pkg/rpcx"
	"sync"

	"github.com/cloudwego/hertz/pkg/app"
)

// Dependency 描述一个就绪检查依赖（REL-053）。
type Dependency struct {
	Name     string
	Probe    func(context.Context) error
	Optional bool // 可选能力（如发现）故障只降级，不使整个 Gateway 下线
}

// ServiceContext 聚合网关所需的下游 RPC 服务、就绪探针与鉴权中间件。
type ServiceContext struct {
	Config             config.Config
	Dependencies       []Dependency
	UserService        userservice.UserService
	ContentService     contentservice.ContentService
	MediaService       mediaservice.MediaService
	InteractionService interactionservice.InteractionService
	BehaviorService    behaviorservice.BehaviorService
	FeedService        feedservice.FeedService
	MessageService     messageservice.MessageService
	SearchService      searchservice.SearchService
	AssistantService   assistantservice.AssistantService
	AdService          adservice.AdService
	ReviewService      reviewservice.ReviewService
	OptionalAuth       app.HandlerFunc
	RequiredAuth       app.HandlerFunc
	BehaviorAccepted   app.HandlerFunc
}

// NewServiceContext 为每个下游建立带内部鉴权的 RPC 客户端，再装配探针与中间件。
func NewServiceContext(c config.Config) *ServiceContext {
	newClient := rpcx.AuthenticatedClients(c.InternalSecret)
	ctx := &ServiceContext{Config: c}
	connect := func(name string, conf rpcx.RpcClientConf, optional bool) rpcx.Client {
		client := newClient(conf)
		ctx.Dependencies = append(ctx.Dependencies, Dependency{Name: name, Probe: client.Probe, Optional: optional})
		return client
	}

	ctx.UserService = userservice.NewUserService(connect("user", c.UserRpc, false))
	ctx.ContentService = contentservice.NewContentService(connect("content", c.ContentRpc, false))
	ctx.MediaService = mediaservice.NewMediaService(connect("media", c.MediaRpc, false))
	ctx.InteractionService = interactionservice.NewInteractionService(connect("interaction", c.InteractionRpc, false))
	ctx.BehaviorService = behaviorservice.NewBehaviorService(connect("behavior", c.BehaviorRpc, false))
	ctx.FeedService = feedservice.NewFeedService(connect("feed", c.FeedRpc, false))
	ctx.MessageService = messageservice.NewMessageService(connect("message", c.MessageRpc, false))
	// 可选能力故障只降级。广告和审核不可用时推荐流仍返回普通帖子（ADS-022）。
	ctx.SearchService = searchservice.NewSearchService(connect("search", c.SearchRpc, true))
	ctx.AssistantService = assistantservice.NewAssistantService(connect("assistant", c.AssistantRpc, true))
	ctx.AdService = adservice.NewAdService(connect("ad", c.AdRpc, true))
	ctx.ReviewService = reviewservice.NewReviewService(connect("review", c.ReviewRpc, true))

	auth := jwtx.JwtConfig{AccessSecret: c.Auth.AccessSecret, AccessExpire: c.Auth.AccessExpire}
	ctx.OptionalAuth = middleware.NewOptionalAuthMiddleware(auth).Hertz
	ctx.RequiredAuth = middleware.NewRequiredAuthMiddleware(auth).Hertz
	ctx.BehaviorAccepted = gatewaymiddleware.NewBehaviorAcceptedMiddleware().Hertz
	return ctx
}

// DependencyStatus 是一次就绪检查的结果。
type DependencyStatus struct {
	Name    string `json:"name"`
	Status  string `json:"status"` // ok | down
	Healthy bool
}

// Readiness 检查所有依赖的连接状态。可选能力故障只标记 down；
// 必需能力故障返回 unavailable。整体状态 ready/degraded/unavailable。
func (s *ServiceContext) Readiness(ctx context.Context) (string, []DependencyStatus) {
	statuses := make([]DependencyStatus, len(s.Dependencies))
	var wg sync.WaitGroup
	for i, d := range s.Dependencies {
		wg.Go(func() {
			healthy := d.Probe != nil && d.Probe(ctx) == nil
			state := "down"
			if healthy {
				state = "ok"
			}
			statuses[i] = DependencyStatus{Name: d.Name, Status: state, Healthy: healthy}
		})
	}
	wg.Wait()
	state := "ready"
	for i, status := range statuses {
		if status.Healthy {
			continue
		}
		if !s.Dependencies[i].Optional {
			return "unavailable", statuses
		}
		state = "degraded"
	}
	return state, statuses
}
