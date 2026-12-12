package logic

import (
	"esx/app/assistant/internal/runtime"
	"esx/app/assistant/internal/store"

	pb "esx/kitex_gen/assistant"
)

// CancelRun 标记取消；等待追问的 run 没有 worker 在跑，需要在这里直接结算。
func (l *Logic) CancelRun(in *pb.CancelRunReq) (*pb.CancelRunResp, error) {
	if in == nil {
		return nil, requireAgentUser(0)
	}
	if err := requireAgentUser(in.UserId); err != nil {
		return nil, err
	}
	if l.svcCtx == nil || l.svcCtx.Store == nil {
		return nil, unavailableUntilStore()
	}
	if err := l.svcCtx.Store.RequestCancel(l.ctx, in.UserId, in.RunId); err != nil {
		return nil, err
	}
	if err := runtime.ResolveWaiting(l.ctx, l.svcCtx.Store, in.RunId, store.NowMs()); err != nil {
		return nil, err
	}
	return &pb.CancelRunResp{}, nil
}
