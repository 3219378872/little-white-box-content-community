package assistant

import (
	"esx/app/assistant/rpc/assistantservice"
	"esx/app/gateway/internal/types"
	"esx/pkg/errx"
	"esx/pkg/jwtx"
)

// ListAssistantMessages 按 AfterId/BeforeId 游标分页读取助手消息。
func (l *Logic) ListAssistantMessages(req *types.ListAssistantMessagesReq) (*types.ListAssistantMessagesResp, error) {
	userID, err := jwtx.GetUserIdFromContext(l.ctx)
	if err != nil {
		return nil, err
	}
	in := &assistantservice.ListMessagesReq{UserId: userID}
	if req != nil {
		in.SessionId, in.AfterId, in.BeforeId, in.Limit = req.SessionId, req.AfterId, req.BeforeId, req.Limit
	}
	result, err := l.svcCtx.AssistantService.ListMessages(l.ctx, in)
	if err != nil {
		return nil, errx.FromRPCError(err)
	}
	msgs := make([]types.AssistantMessage, 0, len(result.GetMessages()))
	for _, item := range result.GetMessages() {
		msgs = append(msgs, mapMessage(item))
	}
	return &types.ListAssistantMessagesResp{Messages: msgs, HasMore: result.GetHasMore(), NextBeforeId: result.GetNextBeforeId()}, nil
}
