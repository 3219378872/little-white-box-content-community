package user

import (
	"esx/app/gateway/internal/types"
	"esx/app/user/rpc/userservice"
	"esx/pkg/errx"
	"esx/pkg/jwtx"

	"esx/pkg/logging"
)

// SetPersonalizationPreference 开启或关闭当前用户的个性化推荐。
func (l *Logic) SetPersonalizationPreference(req *types.SetPersonalizationPreferenceReq) (resp *types.SetPersonalizationPreferenceResp, err error) {
	userID, err := jwtx.GetUserIdFromContext(l.ctx)
	if err != nil {
		return nil, err
	}
	_, err = l.svcCtx.UserService.SetPersonalizationPreference(l.ctx, &userservice.SetPersonalizationPreferenceReq{
		UserId:  userID,
		Enabled: req.Enabled,
	})
	if err != nil {
		l.Errorw("UserService.SetPersonalizationPreference RPC failed",
			logging.Field("userId", userID),
			logging.Field("err", err.Error()),
		)
		return nil, errx.FromRPCError(err)
	}
	return &types.SetPersonalizationPreferenceResp{}, nil
}
