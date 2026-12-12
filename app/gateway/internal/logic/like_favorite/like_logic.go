package like_favorite

import (
	"esx/app/gateway/internal/logic/rpcx"
	"esx/app/gateway/internal/types"
	"esx/app/interaction/rpc/interactionservice"
	"esx/pkg/jwtx"

	"esx/pkg/logging"
)

// Like 点赞帖子或评论；TargetType 2 为评论，其余按帖子处理。
func (l *Logic) Like(req *types.LikeReq) (resp *types.LikeResp, err error) {
	userId, err := jwtx.GetUserIdFromContext(l.ctx)
	if err != nil {
		return nil, err
	}

	_, err = l.svcCtx.InteractionService.Like(l.ctx, &interactionservice.LikeReq{
		UserId:     userId,
		TargetId:   req.TargetId,
		TargetType: req.TargetType,
	})
	if err != nil {
		return nil, rpcx.Error(l.Logger, "InteractionService.Like", err,
			logging.Field("userId", userId),
			logging.Field("targetId", req.TargetId),
			logging.Field("targetType", req.TargetType),
		)
	}

	return &types.LikeResp{}, nil
}
