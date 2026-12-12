package main

import (
	"context"
	native "esx/kitex_gen/user/userservice"
	"esx/pkg/lifecycle"
	"flag"

	"esx/app/user/rpc/internal/config"
	"esx/app/user/rpc/internal/server"
	"esx/app/user/rpc/internal/svc"

	"esx/pkg/outboxx"

	"esx/pkg/cleanupx"
	conf "esx/pkg/configx"
	"esx/pkg/logging"

	"esx/pkg/rpcx"
)

var configFile = flag.String("f", "etc/user.yaml", "the config file")

// main 启动用户 RPC 服务，并在后台运行 outbox relay 投递关注行为事件。
func main() {
	defer lifecycle.CloseResources()
	flag.Parse()
	defer rpcx.CloseAllClients()

	var c config.Config
	conf.MustLoad(*configFile, &c, conf.UseEnv())
	ctx := svc.NewServiceContext(c)
	relay := outboxx.StartRelay(context.Background(), ctx.OutboxRelay)
	defer cleanupx.Shutdown(logging.WithContext(context.Background()), "user outbox relay", relay.Stop)

	s := native.NewServer(server.NewUserServiceServer(ctx), rpcx.ServerOptions(c.RpcServerConf, c.InternalSecret)...)

	rpcx.RunServer(s, c.ListenOn)
}
