package like_favorite

import (
	"esx/app/gateway/internal/logic/rpcx"
	"esx/app/gateway/internal/types"
	"esx/app/interaction/rpc/interactionservice"
	"esx/pkg/jwtx"

	"esx/pkg/logging"
)

// Favorite 收藏帖子。
func (l *Logic) Favorite(req *types.FavoriteReq) (resp *types.FavoriteResp, err error) {
	userId, err := jwtx.GetUserIdFromContext(l.ctx)
	if err != nil {
		return nil, err
	}

	_, err = l.svcCtx.InteractionService.Favorite(l.ctx, &interactionservice.FavoriteReq{
		UserId: userId,
		PostId: req.PostId,
	})
	if err != nil {
		return nil, rpcx.Error(l.Logger, "InteractionService.Favorite", err,
			logging.Field("userId", userId),
			logging.Field("postId", req.PostId),
		)
	}

	return &types.FavoriteResp{}, nil
}
