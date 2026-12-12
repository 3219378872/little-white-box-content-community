package message

import (
	"esx/app/gateway/internal/types"
	"esx/app/message/rpc/messageservice"
	"esx/pkg/errx"
	"esx/pkg/jwtx"

	"esx/pkg/logging"
)

// GetUnreadSummary 返回当前用户的私信与通知未读数。
func (l *Logic) GetUnreadSummary() (resp *types.GetUnreadSummaryResp, err error) {
	userID, err := jwtx.GetUserIdFromContext(l.ctx)
	if err != nil {
		return nil, err
	}

	result, err := l.svcCtx.MessageService.GetUnreadCount(l.ctx, &messageservice.GetUnreadCountReq{UserId: userID})
	if err != nil {
		l.Errorw("MessageService.GetUnreadCount RPC failed", logging.Field("err", err.Error()))
		return nil, errx.FromRPCError(err)
	}
	if result == nil {
		l.Error("MessageService.GetUnreadCount returned a nil response")
		return nil, errx.NewWithCode(errx.SystemError)
	}

	return &types.GetUnreadSummaryResp{
		MessageUnread:      result.MessageUnread,
		NotificationUnread: result.NotificationUnread,
	}, nil
}
