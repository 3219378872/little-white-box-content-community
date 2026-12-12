package logic

import (
	"esx/app/assistant/internal/store"
	pb "esx/kitex_gen/assistant"
)

// UndoMemoryChange 撤销一次记忆变更。
func (l *Logic) UndoMemoryChange(in *pb.UndoMemoryChangeReq) (*pb.UndoMemoryChangeResp, error) {
	if in == nil {
		return nil, requireAgentUser(0)
	}
	if err := requireAgentUser(in.UserId); err != nil {
		return nil, err
	}
	if l.svcCtx == nil || l.svcCtx.Memory == nil {
		return nil, unavailableUntilStore()
	}
	entry, err := l.svcCtx.Memory.Undo(l.ctx, in.UserId, in.ChangeId, store.NowMs())
	if err != nil {
		return nil, err
	}
	resp := &pb.UndoMemoryChangeResp{}
	if entry != nil {
		resp.Entry = toPBMemory(*entry)
	}
	return resp, nil
}
