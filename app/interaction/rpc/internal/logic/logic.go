package logic

import (
	"context"
	"errors"
	"esx/app/interaction/rpc/internal/model"
	"esx/pkg/errx"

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

// interactionError 将重复请求作为成功处理；无法确认事务提交时返回系统错误。
func (l *Logic) interactionError(action string, userID, targetID int64, err error) error {
	if errors.Is(err, model.ErrNoStateChange) {
		return nil
	}
	l.Errorw(action+" transaction failed",
		logging.Field("userId", userID), logging.Field("targetId", targetID), logging.Field("err", err.Error()))
	return errx.NewWithCode(errx.SystemError)
}
