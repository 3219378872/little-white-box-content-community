package logic

import (
	"errors"

	"esx/app/review/internal/store"
	pb "esx/kitex_gen/review"
	"esx/pkg/adpolicy"
	"esx/pkg/errx"

	"esx/pkg/logging"
)

// GetReviewer 返回当前用户的角色；非审核员返回 active=false，便于客户端隐藏入口（FX-112）。
func (l *Logic) GetReviewer(in *pb.GetReviewerReq) (*pb.GetReviewerResp, error) {
	if in.GetUserId() <= 0 {
		return nil, errx.NewWithCode(errx.LoginRequired)
	}
	r, err := l.svcCtx.Store.Reviewer(l.ctx, in.GetUserId())
	if errors.Is(err, store.ErrReviewerUnknown) {
		return &pb.GetReviewerResp{}, nil
	}
	if err != nil {
		l.Errorw("load reviewer failed", logging.Field("err", err.Error()))
		return nil, errx.NewWithCode(errx.SystemError)
	}
	if !r.Active {
		return &pb.GetReviewerResp{}, nil
	}
	return &pb.GetReviewerResp{Active: true, Roles: r.Roles(), Markets: r.Markets(), Languages: r.Languages()}, nil
}

// GetQueueSummary 按送审目的汇总审核员可领取的待审数量与最老等待时长。
func (l *Logic) GetQueueSummary(in *pb.GetQueueSummaryReq) (*pb.GetQueueSummaryResp, error) {
	r, err := l.reviewer(in.GetUserId(), store.RoleReviewer, store.RoleQA, store.RoleQualificationReviewer)
	if err != nil {
		return nil, err
	}
	buckets, err := l.svcCtx.Store.QueueSummary(l.ctx, r, l.svcCtx.Now())
	if err != nil {
		return nil, l.mapStoreError(err, "queue summary")
	}
	resp := &pb.GetQueueSummaryResp{PolicyVersion: l.svcCtx.Policy.Version}
	for _, bucket := range buckets {
		resp.Buckets = append(resp.Buckets, &pb.QueueBucket{Purpose: bucket.Purpose, Pending: bucket.Pending, OldestAgeMs: bucket.OldestAgeMs})
	}
	return resp, nil
}

// ListPolicies 返回政策码定义；本项目政策码与市场是演示配置。
func (l *Logic) ListPolicies(*pb.ListPoliciesReq) (*pb.ListPoliciesResp, error) {
	resp := &pb.ListPoliciesResp{PolicyVersion: l.svcCtx.Policy.Version}
	for _, code := range adpolicy.Codes {
		resp.Codes = append(resp.Codes, &pb.PolicyCode{Code: code.Code, Title: code.Title, Category: code.Category})
	}
	for _, market := range adpolicy.Markets {
		resp.Markets = append(resp.Markets, market.Code)
	}
	return resp, nil
}
