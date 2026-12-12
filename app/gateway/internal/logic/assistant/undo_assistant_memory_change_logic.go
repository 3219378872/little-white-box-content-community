package assistant

import (
	"esx/app/assistant/rpc/assistantservice"
	"esx/app/gateway/internal/types"
	"esx/pkg/errx"
	"esx/pkg/jwtx"
)

// UndoAssistantMemoryChange 按 ChangeId 撤销一次记忆变更，返回恢复后的条目。
func (l *Logic) UndoAssistantMemoryChange(req *types.UndoAssistantMemoryChangeReq) (*types.UndoAssistantMemoryChangeResp, error) {
	userID, err := jwtx.GetUserIdFromContext(l.ctx)
	if err != nil {
		return nil, err
	}
	if req == nil || req.Id <= 0 {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	result, err := l.svcCtx.AssistantService.UndoMemoryChange(l.ctx, &assistantservice.UndoMemoryChangeReq{UserId: userID, ChangeId: req.Id})
	if err != nil {
		return nil, errx.FromRPCError(err)
	}
	return &types.UndoAssistantMemoryChangeResp{Entry: mapMemory(result.GetEntry())}, nil
}
