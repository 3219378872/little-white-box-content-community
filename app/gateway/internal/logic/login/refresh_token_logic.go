package login

import (
	"esx/app/user/rpc/userservice"
	"esx/pkg/errx"

	"esx/app/gateway/internal/types"
)

// RefreshToken 用刷新令牌换取新的令牌对；令牌校验与轮换由用户服务负责。
func (l *Logic) RefreshToken(req *types.RefreshTokenReq) (resp *types.RefreshTokenResp, err error) {
	if req.RefreshToken == "" {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	rpcResp, err := l.svcCtx.UserService.RefreshToken(l.ctx, &userservice.RefreshTokenReq{
		RefreshToken: req.RefreshToken,
	})
	if err != nil {
		return nil, errx.FromRPCError(err)
	}
	return &types.RefreshTokenResp{
		Token:        rpcResp.Token,
		RefreshToken: rpcResp.RefreshToken,
	}, nil
}
