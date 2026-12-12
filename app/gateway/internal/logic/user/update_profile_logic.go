package user

import (
	"esx/app/gateway/internal/logic/rpcx"
	"esx/app/gateway/internal/types"
	pb "esx/kitex_gen/user"
	"esx/pkg/jwtx"
)

// UpdateProfile 更新当前用户的昵称、头像与简介。
func (l *Logic) UpdateProfile(req *types.UpdateProfileReq) (resp *types.UpdateProfileResp, err error) {
	userId, err := jwtx.GetUserIdFromContext(l.ctx)
	if err != nil {
		return nil, err
	}
	_, err = l.svcCtx.UserService.UpdateProfile(l.ctx, &pb.UpdateProfileReq{
		UserId:    userId,
		Nickname:  req.Nickname,
		AvatarUrl: req.AvatarUrl,
		Bio:       req.Bio,
	})
	if err != nil {
		return nil, rpcx.Error(l.Logger, "UserService.UpdateProfile", err)
	}
	return &types.UpdateProfileResp{}, nil
}
