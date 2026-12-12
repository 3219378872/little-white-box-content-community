package handler

import (
	"github.com/cloudwego/hertz/pkg/app"

	"esx/app/gateway/internal/logic"
	"esx/app/gateway/internal/svc"
)

func HealthHandler(s *svc.ServiceContext) app.HandlerFunc {
	return bindJSON(s, logic.New, (*logic.Logic).Health)
}

// Readiness deliberately skips request binding and always checks dependencies.
func HealthReadyHandler(s *svc.ServiceContext) app.HandlerFunc {
	return noParams(s, logic.New, (*logic.Logic).HealthReady)
}
