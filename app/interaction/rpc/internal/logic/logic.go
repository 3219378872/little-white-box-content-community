package logic

import (
	"context"

	"esx/app/interaction/rpc/internal/svc"
	"esx/pkg/logging"
)

// Logic holds the dependencies for a single request.
type Logic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logging.Logger
}

func New(ctx context.Context, svcCtx *svc.ServiceContext) *Logic {
	return &Logic{ctx: ctx, svcCtx: svcCtx, Logger: logging.WithContext(ctx)}
}
