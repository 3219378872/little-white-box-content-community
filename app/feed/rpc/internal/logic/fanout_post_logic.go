package logic

import (
	"esx/app/feed/internal/fanout"
	"esx/pkg/errx"

	pb "esx/kitex_gen/feed"

	"esx/pkg/logging"
)

// FanoutPost 手动触发一篇帖子的 fanout，返回新增的 inbox 行数；常规路径由 feed-consumer 消费 MQ 完成。
func (l *Logic) FanoutPost(in *pb.FanoutPostReq) (*pb.FanoutPostResp, error) {
	if in.AuthorId <= 0 || in.PostId <= 0 || in.CreatedAt <= 0 {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	svc := l.svcCtx
	pushed, err := fanout.HandlePostPublished(l.ctx, svc.OutboxModel, svc.InboxModel, svc.UserService,
		svc.BigVThreshold, svc.FanoutBatchSize, fanout.PostPublished{
			AuthorId:  in.AuthorId,
			PostId:    in.PostId,
			CreatedAt: in.CreatedAt,
		})
	if err != nil {
		l.Errorw("FanoutPost failed", logging.Field("err", err.Error()))
		return nil, errx.NewWithCode(errx.SystemError)
	}

	return &pb.FanoutPostResp{PushedCount: pushed}, nil
}
