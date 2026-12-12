package assistant

import (
	"esx/app/assistant/rpc/assistantservice"
	"esx/app/gateway/internal/types"
	"esx/pkg/errx"
	"esx/pkg/jwtx"
)

// CancelAssistantRun 请求取消当前用户的一次运行。
func (l *Logic) CancelAssistantRun(req *types.CancelAssistantRunReq) (*types.CancelAssistantRunResp, error) {
	userID, err := jwtx.GetUserIdFromContext(l.ctx)
	if err != nil {
		return nil, err
	}
	if req == nil || req.Id <= 0 {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	if _, err := l.svcCtx.AssistantService.CancelRun(l.ctx, &assistantservice.CancelRunReq{UserId: userID, RunId: req.Id}); err != nil {
		return nil, errx.FromRPCError(err)
	}
	return &types.CancelAssistantRunResp{}, nil
}
