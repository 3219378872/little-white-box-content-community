package logic

import (
	pb "esx/kitex_gen/message"

	"esx/pkg/errx"
)

// 获取未读数
func (l *Logic) GetUnreadCount(in *pb.GetUnreadCountReq) (*pb.GetUnreadCountResp, error) {
	if in.UserId <= 0 {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	messageUnread, err := l.getMessageUnread(in.UserId)
	if err != nil {
		return nil, err
	}
	notificationUnread, err := l.getNotificationUnread(in.UserId)
	if err != nil {
		return nil, err
	}
	return &pb.GetUnreadCountResp{MessageUnread: int32(messageUnread), NotificationUnread: int32(notificationUnread)}, nil
}

// getMessageUnread 从数据库统计未读私信数。
func (l *Logic) getMessageUnread(userID int64) (int64, error) {
	count, err := l.svcCtx.MessageModel.CountUnreadByUser(l.ctx, userID)
	if err != nil {
		return 0, errx.Wrap(err, errx.SystemError)
	}
	return count, nil
}

// getNotificationUnread 从数据库统计未读通知数。
func (l *Logic) getNotificationUnread(userID int64) (int64, error) {
	count, err := l.svcCtx.NotificationModel.CountUnread(l.ctx, userID)
	if err != nil {
		return 0, errx.Wrap(err, errx.SystemError)
	}
	return count, nil
}
