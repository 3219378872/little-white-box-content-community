package assistant

import (
	"strings"

	"esx/app/assistant/rpc/assistantservice"
	"esx/app/gateway/internal/types"
	"esx/pkg/errx"
	"esx/pkg/jwtx"
)

// SubmitAssistantRecommendFeedback 记录用户对助手推荐帖子的反馈原因。
func (l *Logic) SubmitAssistantRecommendFeedback(req *types.AssistantRecommendFeedbackReq) (*types.AssistantRecommendFeedbackResp, error) {
	userID, err := jwtx.GetUserIdFromContext(l.ctx)
	if err != nil {
		return nil, err
	}
	if req == nil || req.PostId <= 0 || strings.TrimSpace(req.Reason) == "" {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	if _, err := l.svcCtx.AssistantService.SubmitRecommendFeedback(l.ctx, &assistantservice.SubmitRecommendFeedbackReq{
		UserId:    userID,
		RequestId: req.RequestId,
		PostId:    req.PostId,
		Reason:    req.Reason,
	}); err != nil {
		return nil, errx.FromRPCError(err)
	}
	return &types.AssistantRecommendFeedbackResp{}, nil
}
