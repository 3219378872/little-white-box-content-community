package main

import (
	"context"
	native "esx/kitex_gen/content/contentservice"
	"esx/pkg/lifecycle"
	"flag"

	"esx/app/content/rpc/internal/config"
	"esx/app/content/rpc/internal/server"
	"esx/app/content/rpc/internal/svc"

	"esx/pkg/outboxx"

	"esx/pkg/cleanupx"
	conf "esx/pkg/configx"
	"esx/pkg/logging"

	"esx/pkg/rpcx"
)

var configFile = flag.String("f", "etc/content.yaml", "the config file")

// main 启动内容 RPC 服务，并在后台运行 outbox relay 投递帖子生命周期与行为事件。
func main() {
	defer lifecycle.CloseResources()
	flag.Parse()
	defer rpcx.CloseAllClients()

	var c config.Config
	conf.MustLoad(*configFile, &c, conf.UseEnv())
	ctx := svc.NewServiceContext(c)
	relay := outboxx.StartRelay(context.Background(), ctx.OutboxRelay)
	defer cleanupx.Shutdown(logging.WithContext(context.Background()), "content outbox relay", relay.Stop)

	s := native.NewServer(server.NewContentServiceServer(ctx), rpcx.ServerOptions(c.RpcServerConf, c.InternalSecret)...)

	rpcx.RunServer(s, c.ListenOn)
}
