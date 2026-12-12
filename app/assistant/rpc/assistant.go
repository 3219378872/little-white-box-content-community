package main

import (
	native "esx/kitex_gen/assistant/assistantservice"
	"esx/pkg/lifecycle"
	"flag"

	"esx/app/assistant/rpc/internal/config"
	"esx/app/assistant/rpc/internal/server"
	"esx/app/assistant/rpc/internal/svc"

	conf "esx/pkg/configx"
	"esx/pkg/logging"

	"esx/pkg/rpcx"
)

var configFile = flag.String("f", "etc/assistant.yaml", "the config file")

// main 启动助手 RPC 服务；它只接收输入与查询，run 的执行在 worker 中进行。
func main() {
	defer lifecycle.CloseResources()
	flag.Parse()
	defer rpcx.CloseAllClients()

	var c config.Config
	conf.MustLoad(*configFile, &c, conf.UseEnv())
	ctx, err := svc.NewServiceContext(c)
	logging.Must(err)

	s := native.NewServer(server.NewAssistantServiceServer(ctx), rpcx.ServerOptions(c.RpcServerConf, c.InternalSecret)...)

	rpcx.RunServer(s, c.ListenOn)
}
