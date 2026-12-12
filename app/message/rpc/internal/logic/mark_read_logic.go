package logic

import (
	"errors"

	"esx/app/message/rpc/internal/model"
	pb "esx/kitex_gen/message"

	"esx/pkg/errx"

	"esx/pkg/logging"
)

// 标记已读
func (l *Logic) MarkRead(in *pb.MarkReadReq) (*pb.MarkReadResp, error) {
	if in.UserId <= 0 {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	if in.ConversationId > 0 {
		conversation, err := l.svcCtx.ConversationModel.FindOneForUser(l.ctx, in.UserId, in.ConversationId)
		if err != nil {
			l.Errorw("ConversationModel.FindOneForUser failed", logging.Field("err", err.Error()))
			if errors.Is(err, model.ErrNotFound) {
				return nil, errx.NewWithCode(errx.PermissionDenied)
			}
			return nil, errx.Wrap(err, errx.SystemError)
		}
		if _, err := l.svcCtx.MessageCommandModel.MarkConversationRead(l.ctx, in.UserId, conversation.TargetUserId); err != nil {
			l.Errorw("MessageCommandModel.MarkConversationRead failed", logging.Field("err", err.Error()))
			return nil, errx.Wrap(err, errx.SystemError)
		}
	} else {
		if _, err := l.svcCtx.NotificationModel.MarkAllRead(l.ctx, in.UserId); err != nil {
			l.Errorw("NotificationModel.MarkAllRead failed", logging.Field("err", err.Error()))
			return nil, errx.Wrap(err, errx.SystemError)
		}
	}
	return &pb.MarkReadResp{}, nil
}
