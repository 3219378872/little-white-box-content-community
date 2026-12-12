package logic

import (
	"esx/app/assistant/internal/memory"
	"esx/app/assistant/internal/store"
	pb "esx/kitex_gen/assistant"
)

// ListMemory 列出记忆条目与容量占用。
func (l *Logic) ListMemory(in *pb.ListMemoryReq) (*pb.ListMemoryResp, error) {
	if err := l.requireMemory(in.GetUserId()); err != nil {
		return nil, err
	}
	items, caps, err := l.svcCtx.Memory.List(l.ctx, in.UserId, in.Target)
	if err != nil {
		return nil, err
	}
	return &pb.ListMemoryResp{Items: toPBMemories(items), Capacities: toPBCapacities(caps)}, nil
}

// AddMemory 新增一条记忆并返回变更 ID。
func (l *Logic) AddMemory(in *pb.AddMemoryReq) (*pb.AddMemoryResp, error) {
	if err := l.requireMemory(in.GetUserId()); err != nil {
		return nil, err
	}
	entry, changeID, err := memory.Add(l.ctx, l.svcCtx.Memory, in.UserId, in.Target, in.Content, in.RequestId, store.NowMs())
	if err != nil {
		return nil, err
	}
	return &pb.AddMemoryResp{Entry: toPBMemory(entry), ChangeId: changeID}, nil
}

// ReplaceMemory 按版本替换一条记忆并返回变更 ID。
func (l *Logic) ReplaceMemory(in *pb.ReplaceMemoryReq) (*pb.ReplaceMemoryResp, error) {
	if err := l.requireMemory(in.GetUserId()); err != nil {
		return nil, err
	}
	entry, changeID, err := memory.Replace(l.ctx, l.svcCtx.Memory, in.UserId, in.Id, in.Content, in.Version, in.RequestId, store.NowMs())
	if err != nil {
		return nil, err
	}
	return &pb.ReplaceMemoryResp{Entry: toPBMemory(entry), ChangeId: changeID}, nil
}

// RemoveMemory 按版本删除一条记忆并返回变更 ID。
func (l *Logic) RemoveMemory(in *pb.RemoveMemoryReq) (*pb.RemoveMemoryResp, error) {
	if err := l.requireMemory(in.GetUserId()); err != nil {
		return nil, err
	}
	changeID, err := memory.Remove(l.ctx, l.svcCtx.Memory, in.UserId, in.Id, in.Version, in.RequestId, store.NowMs())
	if err != nil {
		return nil, err
	}
	return &pb.RemoveMemoryResp{ChangeId: changeID}, nil
}

// BatchMemory 原子执行一组记忆增删改。
func (l *Logic) BatchMemory(in *pb.BatchMemoryReq) (*pb.BatchMemoryResp, error) {
	if err := l.requireMemory(in.GetUserId()); err != nil {
		return nil, err
	}
	ops := make([]memory.Op, 0, len(in.Ops))
	for _, op := range in.Ops {
		if op == nil {
			continue
		}
		ops = append(ops, memory.Op{Op: op.Op, ID: op.Id, Target: op.Target, Content: op.Content, Version: op.Version})
	}
	entries, ids, err := l.svcCtx.Memory.Batch(l.ctx, in.UserId, in.RequestId, ops, store.NowMs())
	if err != nil {
		return nil, err
	}
	return &pb.BatchMemoryResp{Entries: toPBMemories(entries), ChangeIds: ids}, nil
}

// UndoMemoryChange 撤销一次记忆变更。
func (l *Logic) UndoMemoryChange(in *pb.UndoMemoryChangeReq) (*pb.UndoMemoryChangeResp, error) {
	if err := l.requireMemory(in.GetUserId()); err != nil {
		return nil, err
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
