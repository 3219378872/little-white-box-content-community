package logic

import (
	pb "esx/kitex_gen/assistant"
)

// ListMemory 列出记忆条目与容量占用。
func (l *Logic) ListMemory(in *pb.ListMemoryReq) (*pb.ListMemoryResp, error) {
	if in == nil {
		return nil, requireAgentUser(0)
	}
	if err := requireAgentUser(in.UserId); err != nil {
		return nil, err
	}
	if l.svcCtx == nil || l.svcCtx.Memory == nil {
		return nil, unavailableUntilStore()
	}
	items, caps, err := l.svcCtx.Memory.List(l.ctx, in.UserId, in.Target)
	if err != nil {
		return nil, err
	}
	out := make([]*pb.MemoryEntry, 0, len(items))
	for _, item := range items {
		out = append(out, toPBMemory(item))
	}
	return &pb.ListMemoryResp{Items: out, Capacities: toPBCapacities(caps)}, nil
}
