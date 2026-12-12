package logic

import (
	"strings"

	"esx/app/message/rpc/internal/model"
	pb "esx/kitex_gen/message"
	"esx/pkg/errx"

	"esx/pkg/logging"
)

// 发送私信
func (l *Logic) SendMessage(in *pb.SendMessageReq) (*pb.SendMessageResp, error) {
	if in == nil {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	content := strings.TrimSpace(in.Content)
	idempotencyKey := strings.TrimSpace(in.IdempotencyKey)
	if in.SenderId <= 0 ||
		in.ReceiverId <= 0 ||
		in.SenderId == in.ReceiverId ||
		content == "" ||
		!validMessageType(in.MsgType) ||
		runeLen(content) > maxMessageContentLength ||
		idempotencyKey == "" ||
		len(idempotencyKey) > maxMessageIdempotencyKeySize {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	// CORE-041：媒体消息必须引用已成功上传且属于发送者的媒体。
	if in.MsgType != messageTypeText {
		url, err := validateMessageMedia(l.ctx, l.Logger, l.svcCtx.MediaService, in.SenderId, in.MediaId, in.MsgType)
		if err != nil {
			return nil, err
		}
		content = url
	}
	result, err := l.svcCtx.MessageCommandModel.CreateMessageWithConversations(l.ctx, in.SenderId, in.ReceiverId, content, int64(in.MsgType), in.MediaId, idempotencyKey)
	if err != nil {
		if model.IsIdempotencyConflict(err) {
			return nil, errx.NewWithCode(errx.IdempotencyConflict)
		}
		l.Errorw("MessageCommandModel.CreateMessageWithConversations failed", logging.Field("err", err.Error()))
		return nil, errx.Wrap(err, errx.SystemError)
	}
	return &pb.SendMessageResp{MessageId: result.MessageID}, nil
}
