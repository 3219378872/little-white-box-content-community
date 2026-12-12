package logic

import (
	"esx/app/gateway/internal/types"
)

// Health 只表示网关进程存活；依赖就绪状态由 readiness 接口单独探测。
func (l *Logic) Health(req *types.HealthReq) (resp *types.HealthResp, err error) {
	return &types.HealthResp{Status: "ok"}, nil
}
