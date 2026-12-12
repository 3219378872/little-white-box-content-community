package logic

import (
	"esx/app/assistant/internal/store"
	pb "esx/kitex_gen/assistant"
)

// ReplaceMemory 按版本替换一条记忆并返回变更 ID。
func (l *Logic) ReplaceMemory(in *pb.ReplaceMemoryReq) (*pb.ReplaceMemoryResp, error) {
	if in == nil {
		return nil, requireAgentUser(0)
	}
	if err := requireAgentUser(in.UserId); err != nil {
		return nil, err
	}
	if l.svcCtx == nil || l.svcCtx.Memory == nil {
		return nil, unavailableUntilStore()
	}
	entry, changeID, err := l.svcCtx.Memory.Replace(l.ctx, in.UserId, in.Id, in.Content, in.Version, in.RequestId, store.NowMs())
	if err != nil {
		return nil, err
	}
	return &pb.ReplaceMemoryResp{Entry: toPBMemory(entry), ChangeId: changeID}, nil
}
