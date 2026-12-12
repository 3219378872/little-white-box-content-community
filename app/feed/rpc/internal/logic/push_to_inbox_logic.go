package logic

import (
	"esx/app/feed/rpc/internal/model"
	pb "esx/kitex_gen/feed"
	"esx/pkg/errx"

	"esx/pkg/logging"
)

// PushToInbox 把帖子写入调用方指定粉丝的 inbox，忽略非法 ID，返回新增行数。
func (l *Logic) PushToInbox(in *pb.PushToInboxReq) (*pb.PushToInboxResp, error) {
	if in.AuthorId <= 0 || in.PostId <= 0 || in.CreatedAt <= 0 {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	if len(in.FollowerIds) == 0 {
		return &pb.PushToInboxResp{PushedCount: 0}, nil
	}
	rows := make([]*model.FeedInbox, 0, len(in.FollowerIds))
	for _, followerID := range in.FollowerIds {
		if followerID <= 0 {
			continue
		}
		rows = append(rows, &model.FeedInbox{UserId: followerID, AuthorId: in.AuthorId, PostId: in.PostId, CreatedAt: in.CreatedAt})
	}
	if len(rows) == 0 {
		return &pb.PushToInboxResp{PushedCount: 0}, nil
	}
	affected, err := l.svcCtx.InboxModel.BatchInsertIgnore(l.ctx, rows)
	if err != nil {
		l.Errorw("InboxModel.BatchInsertIgnore failed", logging.Field("err", err.Error()))
		return nil, errx.NewWithCode(errx.SystemError)
	}
	return &pb.PushToInboxResp{PushedCount: affected}, nil
}
