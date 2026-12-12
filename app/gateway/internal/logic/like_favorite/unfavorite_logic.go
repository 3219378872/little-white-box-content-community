package like_favorite

import (
	"esx/app/gateway/internal/logic/rpcx"
	"esx/app/gateway/internal/types"
	"esx/app/interaction/rpc/interactionservice"
	"esx/pkg/jwtx"

	"esx/pkg/logging"
)

// Unfavorite 取消收藏帖子。
func (l *Logic) Unfavorite(req *types.UnfavoriteReq) (resp *types.UnfavoriteResp, err error) {
	userId, err := jwtx.GetUserIdFromContext(l.ctx)
	if err != nil {
		return nil, err
	}

	_, err = l.svcCtx.InteractionService.Unfavorite(l.ctx, &interactionservice.UnfavoriteReq{
		UserId: userId,
		PostId: req.PostId,
	})
	if err != nil {
		return nil, rpcx.Error(l.Logger, "InteractionService.Unfavorite", err,
			logging.Field("userId", userId),
			logging.Field("postId", req.PostId),
		)
	}

	return &types.UnfavoriteResp{}, nil
}
