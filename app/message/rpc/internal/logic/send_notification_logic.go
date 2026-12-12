package logic

import (
	"database/sql"
	"strings"

	"esx/app/message/rpc/internal/model"
	pb "esx/kitex_gen/message"

	"esx/pkg/errx"

	"esx/pkg/logging"
)

// 发送系统通知
func (l *Logic) SendNotification(in *pb.SendNotificationReq) (*pb.SendNotificationResp, error) {
	title := strings.TrimSpace(in.Title)
	content := strings.TrimSpace(in.Content)
	if in.UserId <= 0 ||
		!validNotificationType(in.Type) ||
		content == "" ||
		runeLen(title) > maxNotificationTitleLength ||
		runeLen(content) > maxNotificationContentLength {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	row := &model.Notification{
		UserId:   in.UserId,
		Type:     int64(in.Type),
		Title:    nullableString(title),
		Content:  nullableString(content),
		TargetId: sql.NullInt64{Int64: in.TargetId, Valid: in.TargetId > 0},
		Status:   0,
	}
	result, err := l.svcCtx.NotificationModel.Insert(l.ctx, row)
	if err != nil {
		l.Errorw("NotificationModel.Insert failed", logging.Field("err", err.Error()))
		return nil, errx.Wrap(err, errx.SystemError)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, errx.Wrap(err, errx.SystemError)
	}
	return &pb.SendNotificationResp{NotificationId: id}, nil
}
