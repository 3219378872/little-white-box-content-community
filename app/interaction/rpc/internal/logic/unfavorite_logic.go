package logic

import (
	"errors"

	"esx/app/interaction/rpc/internal/model"
	pb "esx/kitex_gen/interaction"

	"esx/pkg/errx"

	"esx/pkg/logging"
)

// Unfavorite 取消收藏；不要求帖子仍可见，帖子下线后用户仍能取消。未收藏时直接成功。
func (l *Logic) Unfavorite(in *pb.UnfavoriteReq) (*pb.UnfavoriteResp, error) {
	if in.UserId <= 0 || in.PostId <= 0 {
		return nil, errx.NewWithCode(errx.ParamError)
	}

	record, err := l.svcCtx.FavoriteModel.FindOneByUserIdPostId(l.ctx, in.UserId, in.PostId)
	if errors.Is(err, model.ErrNotFound) {
		return &pb.UnfavoriteResp{}, nil
	}
	if err != nil {
		l.Errorw("FindOneByUserIdPostId failed", logging.Field("err", err.Error()))
		return nil, errx.NewWithCode(errx.SystemError)
	}
	if record.Status == model.StatusInactive {
		return &pb.UnfavoriteResp{}, nil
	}

	if l.svcCtx.InteractionCommands == nil {
		l.Errorw("unfavorite command dependency is not configured")
		return nil, errx.NewWithCode(errx.SystemError)
	}
	// 事件在事务内按提交后的计数快照构造，下游据此按序号覆盖公开计数。
	if err = l.svcCtx.InteractionCommands.Unfavorite(l.ctx, record.Id, in.PostId,
		interactionEventBuilder(in.UserId, in.PostId, "post", "unfavorite")); err != nil {
		if errors.Is(err, model.ErrNoStateChange) {
			return &pb.UnfavoriteResp{}, nil
		}
		l.Errorw("unfavorite transaction failed", logging.Field("err", err.Error()))
		return nil, errx.NewWithCode(errx.SystemError)
	}
	if err := l.svcCtx.FavoriteModel.InvalidateFavoriteCache(l.ctx, record.Id, in.UserId, in.PostId); err != nil {
		l.Errorw("InvalidateFavoriteCache failed", logging.Field("err", err.Error()))
	}

	return &pb.UnfavoriteResp{}, nil
}
