package logic

import (
	"esx/app/assistant/internal/runtime"
	pb "esx/kitex_gen/assistant"
)

// ConfirmRunTool 提交用户对待确认工具调用的决定。
func (l *Logic) ConfirmRunTool(in *pb.ConfirmRunToolReq) (*pb.ConfirmRunToolResp, error) {
	if err := l.requireStore(in.GetUserId()); err != nil {
		return nil, err
	}
	if err := runtime.Confirm(l.ctx, l.svcCtx.Store, in.UserId, in.RunId, in.CallId, in.Approved); err != nil {
		return nil, err
	}
	return &pb.ConfirmRunToolResp{}, nil
}
