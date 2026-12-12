package logic

import (
	"esx/app/assistant/internal/store"
	pb "esx/kitex_gen/assistant"
)

// RemoveMemory 按版本删除一条记忆并返回变更 ID。
func (l *Logic) RemoveMemory(in *pb.RemoveMemoryReq) (*pb.RemoveMemoryResp, error) {
	if in == nil {
		return nil, requireAgentUser(0)
	}
	if err := requireAgentUser(in.UserId); err != nil {
		return nil, err
	}
	if l.svcCtx == nil || l.svcCtx.Memory == nil {
		return nil, unavailableUntilStore()
	}
	changeID, err := l.svcCtx.Memory.Remove(l.ctx, in.UserId, in.Id, in.Version, in.RequestId, store.NowMs())
	if err != nil {
		return nil, err
	}
	return &pb.RemoveMemoryResp{ChangeId: changeID}, nil
}
