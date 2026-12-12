package main

import (
	"context"
	"flag"

	"esx/app/review/rpc/internal/config"
	"esx/app/review/rpc/internal/server"
	"esx/app/review/rpc/internal/svc"
	native "esx/kitex_gen/review/reviewservice"
	"esx/pkg/lifecycle"
	"esx/pkg/outboxx"
	"esx/pkg/rpcx"

	conf "esx/pkg/configx"
	"esx/pkg/logging"
)

var configFile = flag.String("f", "etc/review.yaml", "the config file")

// main 启动审核 RPC 服务；配置了 MQ 时在后台运行 outbox relay 投递审核结论。
func main() {
	defer lifecycle.CloseResources()
	flag.Parse()
	defer rpcx.CloseAllClients()

	var c config.Config
	conf.MustLoad(*configFile, &c, conf.UseEnv())
	ctx := svc.NewServiceContext(c)
	defer func() {
		if err := ctx.Close(); err != nil {
			logging.Errorw("close review service dependencies", logging.Field("err", err.Error()))
		}
	}()
	if ctx.OutboxRelay != nil {
		relay := outboxx.StartRelay(context.Background(), ctx.OutboxRelay)
		defer func() {
			if err := relay.Stop(); err != nil {
				logging.Errorw("review outbox relay stopped", logging.Field("err", err.Error()))
			}
		}()
	}

	s := native.NewServer(server.NewReviewServiceServer(ctx), rpcx.ServerOptions(c.RpcServerConf, c.InternalSecret)...)

	rpcx.RunServer(s, c.ListenOn)
}
