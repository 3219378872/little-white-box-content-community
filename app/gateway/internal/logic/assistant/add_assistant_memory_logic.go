package assistant

import (
	"strings"

	"esx/app/assistant/rpc/assistantservice"
	"esx/app/gateway/internal/types"
	"esx/pkg/errx"
	"esx/pkg/jwtx"
)

// AddAssistantMemory 为当前用户新增一条助手记忆；返回的 ChangeId 供前端提供撤销入口。
func (l *Logic) AddAssistantMemory(req *types.AddAssistantMemoryReq) (*types.AddAssistantMemoryResp, error) {
	userID, err := jwtx.GetUserIdFromContext(l.ctx)
	if err != nil {
		return nil, err
	}
	if req == nil || strings.TrimSpace(req.Target) == "" || strings.TrimSpace(req.Content) == "" {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	result, err := l.svcCtx.AssistantService.AddMemory(l.ctx, &assistantservice.AddMemoryReq{
		UserId: userID, Target: req.Target, Content: req.Content, RequestId: req.RequestId,
	})
	if err != nil {
		return nil, errx.FromRPCError(err)
	}
	return &types.AddAssistantMemoryResp{Entry: mapMemory(result.GetEntry()), ChangeId: result.GetChangeId()}, nil
}
