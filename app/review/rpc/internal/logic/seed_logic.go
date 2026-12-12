package logic

import (
	"esx/app/review/internal/store"
	pb "esx/kitex_gen/review"
	"esx/pkg/errx"
)

// ListSeeds 按状态列出种子，默认列候选种子；仅政策管理员可用。
func (l *Logic) ListSeeds(in *pb.ListSeedsReq) (*pb.ListSeedsResp, error) {
	if _, err := l.reviewer(in.GetUserId(), store.RolePolicyAdmin); err != nil {
		return nil, err
	}
	status := in.GetStatus()
	if status == "" {
		status = store.SeedCandidate
	}
	if status != store.SeedCandidate && status != store.SeedActive && status != store.SeedRetired {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	seeds, err := l.svcCtx.Store.ListSeeds(l.ctx, status, int(in.GetLimit()))
	if err != nil {
		return nil, l.mapStoreError(err, "list seeds")
	}
	resp := &pb.ListSeedsResp{}
	for i := range seeds {
		resp.Seeds = append(resp.Seeds, seedView(&seeds[i]))
	}
	return resp, nil
}

// ConfirmSeed 需要政策管理权限且不同于提名人（RVW-030）。
func (l *Logic) ConfirmSeed(in *pb.SeedActionReq) (*pb.SeedResp, error) {
	return transitionSeed(l, in, store.SeedActive)
}

// RetireSeed 停用一条种子，使其不再参与路由检索。
func (l *Logic) RetireSeed(in *pb.SeedActionReq) (*pb.SeedResp, error) {
	return transitionSeed(l, in, store.SeedRetired)
}

// transitionSeed 以政策管理员身份变更种子状态。
func transitionSeed(b *Logic, in *pb.SeedActionReq, to string) (*pb.SeedResp, error) {
	r, err := b.reviewer(in.GetUserId(), store.RolePolicyAdmin)
	if err != nil {
		return nil, err
	}
	seed, err := b.svcCtx.Store.TransitionSeed(b.ctx, in.GetSeedId(), r.UserID, to, b.svcCtx.Now())
	if err != nil {
		return nil, b.mapStoreError(err, "transition seed")
	}
	return &pb.SeedResp{Seed: seedView(seed)}, nil
}

// seedView 组装种子视图。
func seedView(s *store.Seed) *pb.SeedView {
	return &pb.SeedView{
		SeedId: s.ID, IssueCode: s.IssueCode, Market: s.Market, Language: s.Language, Text: s.Text,
		Status: s.Status, NominatedBy: s.NominatedBy, ConfirmedBy: s.ConfirmedBy, SourceTaskId: s.SourceTaskID,
		UpdatedAtMs: s.UpdatedAtMs,
	}
}
