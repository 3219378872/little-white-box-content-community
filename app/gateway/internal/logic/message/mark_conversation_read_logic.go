package message

import (
	"esx/app/gateway/internal/types"
	"esx/app/message/rpc/messageservice"
	"esx/pkg/errx"
	"esx/pkg/jwtx"

	"esx/pkg/logging"
)

// MarkConversationRead 把当前用户在该会话中的消息标记为已读。
func (l *Logic) MarkConversationRead(req *types.MarkConversationReadReq) (resp *types.MarkConversationReadResp, err error) {
	if req == nil || req.ConversationId <= 0 {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	userID, err := jwtx.GetUserIdFromContext(l.ctx)
	if err != nil {
		return nil, err
	}

	result, err := l.svcCtx.MessageService.MarkRead(l.ctx, &messageservice.MarkReadReq{
		UserId:         userID,
		ConversationId: req.ConversationId,
	})
	if err != nil {
		l.Errorw("MessageService.MarkRead RPC failed",
			logging.Field("conversationId", req.ConversationId),
			logging.Field("err", err.Error()),
		)
		return nil, errx.FromRPCError(err)
	}
	if result == nil {
		l.Error("MessageService.MarkRead returned a nil response")
		return nil, errx.NewWithCode(errx.SystemError)
	}

	return &types.MarkConversationReadResp{}, nil
}
