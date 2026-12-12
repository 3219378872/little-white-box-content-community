package message

import (
	"esx/app/gateway/internal/types"
	"esx/app/message/rpc/messageservice"
	"esx/pkg/errx"
	"esx/pkg/jwtx"

	"esx/pkg/logging"
)

// GetMessages 以 LastId 为游标向前翻页读取会话消息；会话归属由消息服务校验。
func (l *Logic) GetMessages(req *types.GetMessagesReq) (resp *types.GetMessagesResp, err error) {
	if req == nil || req.ConversationId <= 0 || req.LastId < 0 || req.PageSize <= 0 || req.PageSize > maxMessagePageSize {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	userID, err := jwtx.GetUserIdFromContext(l.ctx)
	if err != nil {
		return nil, err
	}

	result, err := l.svcCtx.MessageService.GetMessages(l.ctx, &messageservice.GetMessagesReq{
		ConversationId: req.ConversationId,
		LastId:         req.LastId,
		PageSize:       req.PageSize,
		UserId:         userID,
	})
	if err != nil {
		l.Errorw("MessageService.GetMessages RPC failed",
			logging.Field("conversationId", req.ConversationId),
			logging.Field("err", err.Error()),
		)
		return nil, errx.FromRPCError(err)
	}
	if result == nil {
		l.Error("MessageService.GetMessages returned a nil response")
		return nil, errx.NewWithCode(errx.SystemError)
	}

	return &types.GetMessagesResp{
		Messages: messageItems(result.Messages),
		HasMore:  result.HasMore,
	}, nil
}
