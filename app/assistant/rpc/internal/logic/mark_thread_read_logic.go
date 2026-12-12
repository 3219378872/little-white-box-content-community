package logic

import (
	pb "esx/kitex_gen/assistant"
)

// MarkThreadRead 把助手会话标记为已读。
func (l *Logic) MarkThreadRead(in *pb.MarkThreadReadReq) (*pb.MarkThreadReadResp, error) {
	if in == nil {
		return nil, requireAgentUser(0)
	}
	if err := requireAgentUser(in.UserId); err != nil {
		return nil, err
	}
	if l.svcCtx == nil || l.svcCtx.Acceptor == nil || l.svcCtx.Store == nil {
		return nil, unavailableUntilStore()
	}
	unread, err := l.svcCtx.Acceptor.MarkRead(l.ctx, in.UserId)
	if err != nil {
		return nil, err
	}
	return &pb.MarkThreadReadResp{UnreadCount: unread}, nil
}
