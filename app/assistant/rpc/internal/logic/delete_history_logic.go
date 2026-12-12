package logic

import (
	pb "esx/kitex_gen/assistant"
)

// DeleteHistory 删除用户全部助手历史。
func (l *Logic) DeleteHistory(in *pb.DeleteHistoryReq) (*pb.DeleteHistoryResp, error) {
	if err := l.requireAcceptor(in.GetUserId()); err != nil {
		return nil, err
	}
	if err := l.svcCtx.Acceptor.DeleteHistory(l.ctx, in.UserId); err != nil {
		return nil, err
	}
	return &pb.DeleteHistoryResp{}, nil
}
