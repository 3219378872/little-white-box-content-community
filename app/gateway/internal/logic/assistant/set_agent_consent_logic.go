package assistant

import (
	"esx/app/assistant/rpc/assistantservice"
	"esx/app/gateway/internal/types"
	"esx/app/user/rpc/userservice"
	"esx/pkg/errx"
	"esx/pkg/jwtx"

	"esx/pkg/logging"
)

// SetAgentConsent 更新用户对助手能力的授权。
func (l *Logic) SetAgentConsent(req *types.SetAgentConsentReq) (resp *types.SetAgentConsentResp, err error) {
	userID, err := jwtx.GetUserIdFromContext(l.ctx)
	if err != nil {
		return nil, err
	}
	if _, err := l.svcCtx.UserService.SetAgentCapabilityConsent(l.ctx, &userservice.SetAgentCapabilityConsentReq{
		UserId:  userID,
		Granted: req.Granted,
	}); err != nil {
		l.Errorw("UserService.SetAgentCapabilityConsent RPC failed",
			logging.Field("userId", userID),
			logging.Field("granted", req.Granted),
			logging.Field("err", err.Error()),
		)
		return nil, errx.FromRPCError(err)
	}
	// 撤销授权后还要让助手服务取消该用户进行中的运行。
	if !req.Granted {
		if _, err := l.svcCtx.AssistantService.RevokeConsent(l.ctx, &assistantservice.RevokeConsentReq{UserId: userID}); err != nil {
			l.Errorw("AssistantService.RevokeConsent RPC failed", logging.Field("userId", userID), logging.Field("err", err.Error()))
			return nil, errx.FromRPCError(err)
		}
	}
	return &types.SetAgentConsentResp{}, nil
}
