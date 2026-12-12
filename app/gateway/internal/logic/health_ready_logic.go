package logic

import (
	"esx/app/gateway/internal/types"
)

// HealthReady 返回依赖状态（REL-053）。必需依赖故障 → unavailable；
// 可选发现能力故障 → degraded，但不使整个 Gateway 下线。
func (l *Logic) HealthReady(_ *types.HealthReq) (*types.HealthReadyResp, error) {
	if l.svcCtx == nil {
		return &types.HealthReadyResp{Status: "unavailable", Dependencies: map[string]string{}}, nil
	}
	status, dependencies := l.svcCtx.Readiness(l.ctx)
	byName := make(map[string]string, len(dependencies))
	for _, dependency := range dependencies {
		byName[dependency.Name] = dependency.Status
	}
	return &types.HealthReadyResp{Status: status, Dependencies: byName}, nil
}
