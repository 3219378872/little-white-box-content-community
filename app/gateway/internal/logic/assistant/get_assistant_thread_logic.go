package assistant

import (
	"esx/app/assistant/rpc/assistantservice"
	"esx/app/gateway/internal/types"
	"esx/pkg/errx"
	"esx/pkg/jwtx"
)

// GetAssistantThread 返回当前用户的助手会话摘要（未读数、最近消息与进行中的运行）。
func (l *Logic) GetAssistantThread() (*types.GetAssistantThreadResp, error) {
	userID, err := jwtx.GetUserIdFromContext(l.ctx)
	if err != nil {
		return nil, err
	}
	result, err := l.svcCtx.AssistantService.GetThread(l.ctx, &assistantservice.GetThreadReq{UserId: userID})
	if err != nil {
		return nil, errx.FromRPCError(err)
	}
	return &types.GetAssistantThreadResp{Thread: mapThread(result.GetThread())}, nil
}
