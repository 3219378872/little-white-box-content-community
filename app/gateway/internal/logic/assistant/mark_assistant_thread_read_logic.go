package assistant

import (
	"esx/app/assistant/rpc/assistantservice"
	"esx/app/gateway/internal/types"
	"esx/pkg/errx"
	"esx/pkg/jwtx"
)

// MarkAssistantThreadRead 将助手会话标记为已读并返回剩余未读数。
func (l *Logic) MarkAssistantThreadRead() (*types.MarkAssistantThreadReadResp, error) {
	userID, err := jwtx.GetUserIdFromContext(l.ctx)
	if err != nil {
		return nil, err
	}
	result, err := l.svcCtx.AssistantService.MarkThreadRead(l.ctx, &assistantservice.MarkThreadReadReq{UserId: userID})
	if err != nil {
		return nil, errx.FromRPCError(err)
	}
	return &types.MarkAssistantThreadReadResp{UnreadCount: result.GetUnreadCount()}, nil
}
