package logic

import (
	"errors"

	"esx/app/interaction/rpc/internal/model"
	pb "esx/kitex_gen/interaction"

	"esx/pkg/errx"

	"esx/pkg/logging"
)

// Favorite 收藏已发布的帖子：收藏记录、计数与行为事件同事务写入；已收藏时直接成功，不重复计数。
func (l *Logic) Favorite(in *pb.FavoriteReq) (*pb.FavoriteResp, error) {
	if in.UserId <= 0 || in.PostId <= 0 {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	if err := requirePublishedPost(l.ctx, l.svcCtx.ContentService, in.PostId); err != nil {
		return nil, err
	}

	if l.svcCtx.InteractionCommands == nil {
		l.Errorw("favorite command dependency is not configured")
		return nil, errx.NewWithCode(errx.SystemError)
	}
	// 事件在事务内按提交后的计数快照构造，下游据此按序号覆盖公开计数。
	recordID, err := l.svcCtx.InteractionCommands.Favorite(l.ctx, in.UserId, in.PostId,
		interactionEventBuilder(in.UserId, in.PostId, "post", "favorite"))
	if err != nil {
		if errors.Is(err, model.ErrNoStateChange) {
			return &pb.FavoriteResp{}, nil
		}
		l.Errorw("favorite transaction failed",
			logging.Field("userId", in.UserId),
			logging.Field("postId", in.PostId),
			logging.Field("err", err.Error()),
		)
		return nil, errx.NewWithCode(errx.SystemError)
	}
	if l.svcCtx.FavoriteModel != nil {
		if err := l.svcCtx.FavoriteModel.InvalidateFavoriteCache(l.ctx, recordID, in.UserId, in.PostId); err != nil {
			l.Errorw("InvalidateFavoriteCache failed", logging.Field("err", err.Error()))
		}
	}

	return &pb.FavoriteResp{}, nil
}
