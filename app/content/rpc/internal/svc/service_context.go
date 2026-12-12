package svc

import (
	"database/sql"
	"esx/app/content/rpc/internal/config"
	model2 "esx/app/content/rpc/internal/model"
	"esx/app/media/rpc/mediaservice"
	"esx/pkg/lifecycle"
	"esx/pkg/mqx"
	"esx/pkg/outboxx"
	"esx/pkg/util"
	"fmt"

	cache "esx/pkg/modelcache"
	"esx/pkg/rpcx"
	sqlx "esx/pkg/sqlstore"

	_ "github.com/go-sql-driver/mysql"
)

// ServiceContext holds content storage, command models, the media client and
// the outbox relay.
type ServiceContext struct {
	Config              config.Config
	PostModel           model2.PostModel
	CommentModel        model2.CommentModel
	CommentCommandModel model2.CommentCommandModel
	TagModel            model2.TagModel
	PostTagModel        model2.PostTagModel
	PostCommandModel    model2.PostCommandModel
	MediaService        mediaservice.MediaService
	OutboxRelay         *outboxx.Relay
}

// NewServiceContext wires MySQL, the ID generator, cached models, the optional media
// client and the outbox relay (only when MQ is configured).
func NewServiceContext(c config.Config) *ServiceContext {
	// SQL arguments carry community text and outbox payloads; pkg/sqlstore never
	// logs statements or arguments (REL-022).
	db, err := sql.Open("mysql", c.DataSource)
	if err != nil {
		panic(fmt.Sprintf("数据库连接失败: %v", err))
	}
	lifecycle.TrackResource(db)
	conn := sqlx.NewSqlConnFromDB(db)

	if err = util.InitSnowflakeFromEnv(1, 1); err != nil {
		panic(fmt.Errorf("雪花算法初始化失败%w", err))
	}

	cacheConf := cache.CacheConf{
		cache.NodeConf{
			RedisConf: c.Redis.RedisConf,
			Weight:    100,
		},
	}

	outboxStore := outboxx.NewSQLStore(conn)
	outboxRelay, err := mqx.NewOutboxRelay(c.MQ, outboxStore, c.Outbox.RelayConfig("content"))
	if err != nil {
		panic(err)
	}
	postModel := model2.NewPostModel(conn, cacheConf)
	var mediaService mediaservice.MediaService
	if len(c.MediaRpc.Etcd.Hosts) > 0 || len(c.MediaRpc.Endpoints) > 0 || c.MediaRpc.Target != "" {
		mediaClient := rpcx.MustNewClient(c.MediaRpc, rpcx.WithInternalAuth(c.InternalSecret))
		mediaService = mediaservice.NewMediaService(mediaClient)
	}

	return &ServiceContext{
		Config:              c,
		PostModel:           postModel,
		CommentModel:        model2.NewCommentModel(conn, cacheConf),
		CommentCommandModel: model2.NewCommentCommandModel(conn, outboxStore),
		TagModel:            model2.NewTagModel(conn),
		PostTagModel:        model2.NewPostTagModel(conn),
		PostCommandModel:    model2.NewPostCommandModel(conn, outboxStore),
		MediaService:        mediaService,
		OutboxRelay:         outboxRelay,
	}
}
