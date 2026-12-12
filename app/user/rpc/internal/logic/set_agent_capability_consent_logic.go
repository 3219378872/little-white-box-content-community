package logic

import (
	"database/sql"
	"time"

	"esx/app/user/rpc/internal/model"
	pb "esx/kitex_gen/user"
	"esx/pkg/errx"

	"esx/pkg/logging"
)

// 记录或撤销 Agent 能力授权（AGNT-004/006）
func (l *Logic) SetAgentCapabilityConsent(in *pb.SetAgentCapabilityConsentReq) (*pb.SetAgentCapabilityConsentResp, error) {
	if in == nil || in.UserId <= 0 {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	if l.svcCtx.AgentConsent == nil {
		return nil, errx.NewWithCode(errx.SystemError)
	}
	nowMilli := time.Now().UnixMilli()
	consent := &model.AgentCapabilityConsent{
		UserID:  in.UserId,
		Granted: in.Granted,
	}
	if in.Granted {
		consent.GrantedAt = sql.NullInt64{Int64: nowMilli, Valid: true}
		consent.ConsentVersion = model.CurrentAgentConsentVersion
	} else {
		consent.RevokedAt = sql.NullInt64{Int64: nowMilli, Valid: true}
		consent.ConsentVersion = 0
	}
	if err := l.svcCtx.AgentConsent.Upsert(l.ctx, consent); err != nil {
		l.Errorw("AgentConsent.Upsert failed", logging.Field("user_id", in.UserId), logging.Field("granted", in.Granted), logging.Field("err", err.Error()))
		return nil, errx.Wrap(err, errx.SystemError)
	}
	return &pb.SetAgentCapabilityConsentResp{}, nil
}
