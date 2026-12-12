package user

import (
	"esx/app/gateway/internal/types"
	"esx/app/user/rpc/userservice"
	"esx/pkg/errx"
	"esx/pkg/jwtx"

	"esx/pkg/logging"
)

// GetPersonalizationPreference 返回当前用户是否开启个性化推荐及退出时间。
func (l *Logic) GetPersonalizationPreference() (resp *types.GetPersonalizationPreferenceResp, err error) {
	userID, err := jwtx.GetUserIdFromContext(l.ctx)
	if err != nil {
		return nil, err
	}
	result, err := l.svcCtx.UserService.GetPersonalizationPreference(l.ctx, &userservice.GetPersonalizationPreferenceReq{
		UserId: userID,
	})
	if err != nil {
		l.Errorw("UserService.GetPersonalizationPreference RPC failed",
			logging.Field("userId", userID),
			logging.Field("err", err.Error()),
		)
		return nil, errx.FromRPCError(err)
	}
	if result == nil {
		return nil, errx.NewWithCode(errx.SystemError)
	}
	return &types.GetPersonalizationPreferenceResp{
		Enabled:    result.Enabled,
		OptedOutAt: result.OptedOutAt,
	}, nil
}
