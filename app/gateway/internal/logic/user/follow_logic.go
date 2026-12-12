package user

import (
	"esx/app/gateway/internal/logic/rpcx"
	"esx/app/gateway/internal/types"
	"esx/app/user/rpc/userservice"
	"esx/pkg/jwtx"
)

// Follow 让当前用户关注目标用户。
func (l *Logic) Follow(req *types.FollowReq) (resp *types.FollowResp, err error) {
	userID, err := jwtx.GetUserIdFromContext(l.ctx)
	if err != nil {
		return nil, err
	}
	if _, err = l.svcCtx.UserService.Follow(l.ctx, &userservice.FollowReq{
		UserId:       userID,
		TargetUserId: req.TargetUserId,
	}); err != nil {
		return nil, rpcx.Error(l.Logger, "UserService.Follow", err)
	}

	return &types.FollowResp{}, nil
}
