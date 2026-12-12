package logic

import (
	pb "esx/kitex_gen/assistant"
)

// MarkThreadRead 把助手会话标记为已读。
func (l *Logic) MarkThreadRead(in *pb.MarkThreadReadReq) (*pb.MarkThreadReadResp, error) {
	if err := l.requireAcceptor(in.GetUserId()); err != nil {
		return nil, err
	}
	unread, err := l.svcCtx.Acceptor.MarkRead(l.ctx, in.UserId)
	if err != nil {
		return nil, err
	}
	return &pb.MarkThreadReadResp{UnreadCount: unread}, nil
}
