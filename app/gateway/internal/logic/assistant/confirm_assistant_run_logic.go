package assistant

import (
	"strings"

	"esx/app/assistant/rpc/assistantservice"
	"esx/app/gateway/internal/types"
	"esx/pkg/errx"
	"esx/pkg/jwtx"
)

// ConfirmAssistantRun 回应运行中等待用户确认的工具调用（批准或拒绝）。
func (l *Logic) ConfirmAssistantRun(req *types.ConfirmAssistantRunReq) (*types.ConfirmAssistantRunResp, error) {
	userID, err := jwtx.GetUserIdFromContext(l.ctx)
	if err != nil {
		return nil, err
	}
	if req == nil || req.Id <= 0 || strings.TrimSpace(req.CallId) == "" {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	if _, err := l.svcCtx.AssistantService.ConfirmRunTool(l.ctx, &assistantservice.ConfirmRunToolReq{
		UserId: userID, RunId: req.Id, CallId: req.CallId, Approved: req.Approved,
	}); err != nil {
		return nil, errx.FromRPCError(err)
	}
	return &types.ConfirmAssistantRunResp{}, nil
}
