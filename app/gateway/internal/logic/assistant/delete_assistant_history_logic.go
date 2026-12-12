package assistant

import (
	"esx/app/assistant/rpc/assistantservice"
	"esx/app/gateway/internal/types"
	"esx/pkg/errx"
	"esx/pkg/jwtx"
)

// DeleteAssistantHistory 清空当前用户的助手对话历史。
func (l *Logic) DeleteAssistantHistory() (*types.DeleteAssistantHistoryResp, error) {
	userID, err := jwtx.GetUserIdFromContext(l.ctx)
	if err != nil {
		return nil, err
	}
	if _, err := l.svcCtx.AssistantService.DeleteHistory(l.ctx, &assistantservice.DeleteHistoryReq{UserId: userID}); err != nil {
		return nil, errx.FromRPCError(err)
	}
	return &types.DeleteAssistantHistoryResp{}, nil
}
