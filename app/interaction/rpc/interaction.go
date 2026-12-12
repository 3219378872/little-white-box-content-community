package main

import (
	"context"
	native "esx/kitex_gen/interaction/interactionservice"
	"esx/pkg/lifecycle"
	"flag"

	"esx/app/interaction/rpc/internal/config"
	"esx/app/interaction/rpc/internal/server"
	"esx/app/interaction/rpc/internal/svc"

	"esx/pkg/outboxx"

	"esx/pkg/cleanupx"
	conf "esx/pkg/configx"
	"esx/pkg/logging"

	"esx/pkg/rpcx"
)

var configFile = flag.String("f", "etc/interaction.yaml", "the config file")

// main 启动互动 RPC 服务，并在后台运行 outbox relay 投递点赞/收藏行为事件。
func main() {
	defer lifecycle.CloseResources()
	flag.Parse()
	defer rpcx.CloseAllClients()

	var c config.Config
	conf.MustLoad(*configFile, &c, conf.UseEnv())
	ctx := svc.NewServiceContext(c)
	relay := outboxx.StartRelay(context.Background(), ctx.OutboxRelay)
	defer cleanupx.Shutdown(logging.WithContext(context.Background()), "interaction outbox relay", relay.Stop)

	s := native.NewServer(server.NewInteractionServiceServer(ctx), rpcx.ServerOptions(c.RpcServerConf, c.InternalSecret)...)

	rpcx.RunServer(s, c.ListenOn)
}
