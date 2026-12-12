package logic

import (
	pb "esx/kitex_gen/assistant"
)

// DeleteHistory 删除用户全部助手历史。
func (l *Logic) DeleteHistory(in *pb.DeleteHistoryReq) (*pb.DeleteHistoryResp, error) {
	if in == nil {
		return nil, requireAgentUser(0)
	}
	if err := requireAgentUser(in.UserId); err != nil {
		return nil, err
	}
	if l.svcCtx == nil || l.svcCtx.Acceptor == nil || l.svcCtx.Store == nil {
		return nil, unavailableUntilStore()
	}
	if err := l.svcCtx.Acceptor.DeleteHistory(l.ctx, in.UserId); err != nil {
		return nil, err
	}
	return &pb.DeleteHistoryResp{}, nil
}
