package logic

import (
	"esx/app/assistant/internal/store"
	pb "esx/kitex_gen/assistant"
)

// AddMemory 新增一条记忆并返回变更 ID。
func (l *Logic) AddMemory(in *pb.AddMemoryReq) (*pb.AddMemoryResp, error) {
	if in == nil {
		return nil, requireAgentUser(0)
	}
	if err := requireAgentUser(in.UserId); err != nil {
		return nil, err
	}
	if l.svcCtx == nil || l.svcCtx.Memory == nil {
		return nil, unavailableUntilStore()
	}
	entry, changeID, err := l.svcCtx.Memory.Add(l.ctx, in.UserId, in.Target, in.Content, in.RequestId, store.NowMs())
	if err != nil {
		return nil, err
	}
	return &pb.AddMemoryResp{Entry: toPBMemory(entry), ChangeId: changeID}, nil
}
