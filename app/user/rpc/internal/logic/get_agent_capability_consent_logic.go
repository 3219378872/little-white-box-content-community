package logic

import (
	"errors"

	"esx/app/user/rpc/internal/model"
	pb "esx/kitex_gen/user"
	"esx/pkg/errx"

	"esx/pkg/logging"
)

// 查询 Agent 能力授权状态（AGNT-004/006）
func (l *Logic) GetAgentCapabilityConsent(in *pb.GetAgentCapabilityConsentReq) (*pb.GetAgentCapabilityConsentResp, error) {
	if in == nil || in.UserId <= 0 {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	if l.svcCtx.AgentConsent == nil {
		return nil, errx.NewWithCode(errx.SystemError)
	}
	consent, err := l.svcCtx.AgentConsent.Get(l.ctx, in.UserId)
	if err != nil {
		if errors.Is(err, model.ErrAgentCapabilityConsentNotFound) {
			// 默认未授权
			return &pb.GetAgentCapabilityConsentResp{
				Granted:        false,
				CurrentVersion: model.CurrentAgentConsentVersion,
			}, nil
		}
		l.Errorw("AgentConsent.Get failed", logging.Field("user_id", in.UserId), logging.Field("err", err.Error()))
		return nil, errx.Wrap(err, errx.SystemError)
	}
	return &pb.GetAgentCapabilityConsentResp{
		Granted:        consent.Granted,
		GrantedAt:      consent.GrantedAt.Int64,
		RevokedAt:      consent.RevokedAt.Int64,
		ConsentVersion: consent.ConsentVersion,
		CurrentVersion: model.CurrentAgentConsentVersion,
	}, nil
}
