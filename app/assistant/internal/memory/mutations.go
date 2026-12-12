package memory

import (
	"context"

	"esx/pkg/errx"
)

// Add 对规范化后相同的内容返回已有条目，此时没有新的变更 ID。
func Add(ctx context.Context, s Store, userID int64, target, content, requestID string, nowMs int64) (Entry, int64, error) {
	op := Op{Op: OpAdd, Target: target, Content: content}
	return applySingle(ctx, s, userID, requestID, op, nowMs)
}

// Replace 按版本号改写一条记忆。
func Replace(ctx context.Context, s Store, userID, id int64, content string, version int32, requestID string, nowMs int64) (Entry, int64, error) {
	op := Op{Op: OpReplace, ID: id, Content: content, Version: version}
	return applySingle(ctx, s, userID, requestID, op, nowMs)
}

// Remove 软删除只返回用于撤销的变更 ID。
func Remove(ctx context.Context, s Store, userID, id int64, version int32, requestID string, nowMs int64) (int64, error) {
	op := Op{Op: OpRemove, ID: id, Version: version}
	_, changeID, err := applySingle(ctx, s, userID, requestID, op, nowMs)
	return changeID, err
}

func applySingle(ctx context.Context, s Store, userID int64, requestID string, op Op, nowMs int64) (Entry, int64, error) {
	entries, ids, err := s.Batch(ctx, userID, requestID, []Op{op}, nowMs)
	if err != nil {
		return Entry{}, 0, err
	}
	var changeID int64
	if len(ids) > 0 {
		changeID = ids[0]
	}
	if len(entries) > 0 {
		return entries[0], changeID, nil
	}
	if op.Op == OpAdd {
		return Entry{}, 0, errx.NewWithCode(errx.SystemError)
	}
	return Entry{}, changeID, nil
}

// 每条操作的幂等键和结果排列与存储介质无关。调用方负责提交或回滚整个批次。
func applyOps(requestID string, ops []Op, apply func(string, Op) (*Entry, int64, error)) ([]Entry, []int64, error) {
	if requestID == "" {
		requestID = "anon"
	}
	entries := make([]Entry, 0, len(ops))
	changeIDs := make([]int64, 0, len(ops))
	for i, op := range ops {
		entry, changeID, err := apply(opRequestID(requestID, i, len(ops)), op)
		if err != nil {
			return nil, nil, err
		}
		if entry != nil {
			entries = append(entries, *entry)
		}
		if changeID > 0 {
			changeIDs = append(changeIDs, changeID)
		}
	}
	return entries, changeIDs, nil
}
