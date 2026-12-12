package logic

import (
	pb "esx/kitex_gen/user"

	"esx/pkg/errx"
)

// RefreshToken 校验并轮换刷新令牌：旧 refresh token 一次性失效，
// 返回全新的访问/刷新令牌对。重放已轮换的令牌会被拒绝。
func (l *Logic) RefreshToken(in *pb.RefreshTokenReq) (*pb.RefreshTokenResp, error) {
	if in.GetRefreshToken() == "" {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	access, refresh, err := rotateRefreshToken(l.ctx, l.svcCtx, in.GetRefreshToken())
	if err != nil {
		return nil, err
	}
	return &pb.RefreshTokenResp{
		Token:        access,
		RefreshToken: refresh,
	}, nil
}
