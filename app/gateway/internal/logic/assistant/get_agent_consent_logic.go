package assistant

import (
	"esx/app/gateway/internal/types"
	"esx/app/user/rpc/userservice"
	"esx/pkg/errx"
	"esx/pkg/jwtx"

	"esx/pkg/logging"
)

// GetAgentConsent 返回用户对助手能力的授权状态及当前协议版本，供前端判断是否需要重新授权。
func (l *Logic) GetAgentConsent() (resp *types.GetAgentConsentResp, err error) {
	userID, err := jwtx.GetUserIdFromContext(l.ctx)
	if err != nil {
		return nil, err
	}
	result, err := l.svcCtx.UserService.GetAgentCapabilityConsent(l.ctx, &userservice.GetAgentCapabilityConsentReq{
		UserId: userID,
	})
	if err != nil {
		l.Errorw("UserService.GetAgentCapabilityConsent RPC failed",
			logging.Field("userId", userID),
			logging.Field("err", err.Error()),
		)
		return nil, errx.FromRPCError(err)
	}
	if result == nil {
		return nil, errx.NewWithCode(errx.SystemError)
	}
	return &types.GetAgentConsentResp{
		Granted:        result.Granted,
		GrantedAt:      result.GrantedAt,
		RevokedAt:      result.RevokedAt,
		ConsentVersion: result.ConsentVersion,
		CurrentVersion: result.CurrentVersion,
	}, nil
}
