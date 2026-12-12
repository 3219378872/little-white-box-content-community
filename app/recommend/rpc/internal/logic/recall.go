package logic

import (
	"context"
	"errors"
	"esx/app/recommend/rpc/internal/model"
	"fmt"
	"sort"
	"sync"
)

// recallPosts 在来源未明确指定候选出处时补上来源名。
func recallPosts(ctx context.Context, sources []model.PostRecallSource, req model.RecallRequest) ([][]model.PostCandidate, bool, error) {
	return recallAll(ctx, "post", sources, req, func(candidate *model.PostCandidate, source model.PostRecallSource) {
		if candidate.RecallSource == "" {
			candidate.RecallSource = source.Name()
		}
	})
}

func recallUsers(ctx context.Context, sources []model.UserRecallSource, req model.RecallRequest) ([][]model.UserCandidate, bool, error) {
	return recallAll(ctx, "user", sources, req, func(candidate *model.UserCandidate, source model.UserRecallSource) {
		if candidate.RecallSource == "" {
			candidate.RecallSource = source.Name()
		}
	})
}

// recallAll 并行召回，每个来源只写自己的位置，按配置顺序交给融合阶段。
// 不适用的来源不触发降级。部分失败保留成功结果，全部失败才返回错误。
func recallAll[T any](
	ctx context.Context, kind string, sources []model.RecallSource[T], req model.RecallRequest,
	fillSource func(*T, model.RecallSource[T]),
) ([][]T, bool, error) {
	if len(sources) == 0 {
		return nil, false, fmt.Errorf("no %s recall sources configured", kind)
	}
	batches := make([][]T, len(sources))
	errs := make([]error, len(sources))
	var group sync.WaitGroup
	for i, source := range sources {
		if source == nil {
			continue
		}
		group.Go(func() {
			items, err := source.Recall(ctx, req)
			if err != nil {
				errs[i] = err
				return
			}
			for j := range items {
				fillSource(&items[j], source)
			}
			batches[i] = items
		})
	}
	group.Wait()
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}

	var failures []error
	succeeded := false
	for i, err := range errs {
		if sources[i] == nil || errors.Is(err, model.ErrNotApplicable) {
			continue
		}
		if err == nil {
			succeeded = true
		} else {
			failures = append(failures, err)
		}
	}
	if succeeded {
		return batches, len(failures) > 0, nil
	}
	if len(failures) == 0 {
		return nil, false, fmt.Errorf("no applicable %s recall sources", kind)
	}
	return nil, false, errors.Join(failures...)
}

// mergePostCandidates 用 RRF 融合多路召回：按各路排名累加贡献分，同一帖子合并来源，取前 limit 个。
func mergePostCandidates(batches [][]model.PostCandidate, limit int) []model.PostCandidate {
	merged := make(map[int64]model.PostCandidate)
	for _, batch := range batches {
		for rank, candidate := range batch {
			if candidate.PostID <= 0 {
				continue
			}
			contribution := 1 / (rrfConstant + float64(rank+1))
			current, exists := merged[candidate.PostID]
			if !exists {
				candidate.RecallScore = contribution
				merged[candidate.PostID] = candidate
				continue
			}
			current.RecallScore += contribution
			current.RecallSource = appendSource(current.RecallSource, candidate.RecallSource)
			if !current.Features.Known && candidate.Features.Known {
				current.Features = candidate.Features
				current.AuthorID = candidate.AuthorID
				current.Category = candidate.Category
			}
			merged[candidate.PostID] = current
		}
	}
	result := make([]model.PostCandidate, 0, len(merged))
	for _, candidate := range merged {
		result = append(result, candidate)
	}
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].RecallScore == result[j].RecallScore {
			return result[i].PostID < result[j].PostID
		}
		return result[i].RecallScore > result[j].RecallScore
	})
	if limit > 0 && len(result) > limit {
		result = result[:limit]
	}
	return result
}

// mergeUserCandidates 用 RRF 融合多路用户召回，同一用户合并来源，取前 limit 个。
func mergeUserCandidates(batches [][]model.UserCandidate, limit int) []model.UserCandidate {
	merged := make(map[int64]model.UserCandidate)
	for _, batch := range batches {
		for rank, candidate := range batch {
			if candidate.UserID <= 0 {
				continue
			}
			contribution := 1 / (rrfConstant + float64(rank+1))
			current, exists := merged[candidate.UserID]
			if !exists {
				candidate.RecallScore = contribution
				merged[candidate.UserID] = candidate
				continue
			}
			current.RecallScore += contribution
			current.RecallSource = appendSource(current.RecallSource, candidate.RecallSource)
			if !current.Features.Known && candidate.Features.Known {
				current.Features = candidate.Features
				current.Category = candidate.Category
			}
			merged[candidate.UserID] = current
		}
	}
	result := make([]model.UserCandidate, 0, len(merged))
	for _, candidate := range merged {
		result = append(result, candidate)
	}
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].RecallScore == result[j].RecallScore {
			return result[i].UserID < result[j].UserID
		}
		return result[i].RecallScore > result[j].RecallScore
	})
	if limit > 0 && len(result) > limit {
		result = result[:limit]
	}
	return result
}
