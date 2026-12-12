package logic

import (
	"strings"

	pb "esx/kitex_gen/assistant"
	"esx/pkg/errx"
)

// SubmitRecommendFeedback 记录用户对助手推荐帖子的反馈原因。
func (l *Logic) SubmitRecommendFeedback(in *pb.SubmitRecommendFeedbackReq) (*pb.SubmitRecommendFeedbackResp, error) {
	if in == nil {
		return nil, requireAgentUser(0)
	}
	if err := requireAgentUser(in.UserId); err != nil {
		return nil, err
	}
	reason := strings.TrimSpace(in.Reason)
	if in.PostId <= 0 || reason == "" {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	if l.svcCtx == nil || l.svcCtx.Memory == nil {
		return nil, unavailableUntilStore()
	}
	if err := l.svcCtx.Memory.RecordFeedback(l.ctx, in.UserId, in.RequestId, in.PostId, reason); err != nil {
		return nil, err
	}
	return &pb.SubmitRecommendFeedbackResp{}, nil
}
