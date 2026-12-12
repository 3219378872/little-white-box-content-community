package logic

import (
	"esx/app/assistant/internal/runtime"
	"esx/app/assistant/internal/store"

	pb "esx/kitex_gen/assistant"
)

// RevokeConsent 取消用户全部未结束的 run，并立即结算正在等待追问的 run。
func (l *Logic) RevokeConsent(in *pb.RevokeConsentReq) (*pb.RevokeConsentResp, error) {
	if in == nil {
		return nil, requireAgentUser(0)
	}
	if err := requireAgentUser(in.UserId); err != nil {
		return nil, err
	}
	if l.svcCtx == nil || l.svcCtx.Store == nil {
		return nil, unavailableUntilStore()
	}
	if err := l.svcCtx.Store.RequestCancelAll(l.ctx, in.UserId); err != nil {
		return nil, err
	}
	if thread, err := l.svcCtx.Store.GetThread(l.ctx, in.UserId); err != nil {
		return nil, err
	} else if thread.ActiveRunID > 0 {
		if err := runtime.ResolveWaiting(l.ctx, l.svcCtx.Store, thread.ActiveRunID, store.NowMs()); err != nil {
			return nil, err
		}
	}
	return &pb.RevokeConsentResp{}, nil
}
