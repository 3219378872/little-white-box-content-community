package assistant

import (
	"esx/app/assistant/rpc/assistantservice"
	"esx/app/gateway/internal/types"
	"esx/pkg/errx"
	"esx/pkg/jwtx"
)

// RemoveAssistantMemory 删除一条记忆；携带版本号做乐观并发控制。
func (l *Logic) RemoveAssistantMemory(req *types.RemoveAssistantMemoryReq) (*types.RemoveAssistantMemoryResp, error) {
	userID, err := jwtx.GetUserIdFromContext(l.ctx)
	if err != nil {
		return nil, err
	}
	if req == nil || req.Id <= 0 {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	result, err := l.svcCtx.AssistantService.RemoveMemory(l.ctx, &assistantservice.RemoveMemoryReq{
		UserId: userID, Id: req.Id, Version: req.Version, RequestId: req.RequestId,
	})
	if err != nil {
		return nil, errx.FromRPCError(err)
	}
	return &types.RemoveAssistantMemoryResp{ChangeId: result.GetChangeId()}, nil
}
