package logic

import (
	"errors"

	"esx/app/interaction/rpc/internal/model"
	pb "esx/kitex_gen/interaction"

	"esx/pkg/errx"
)

// CheckLiked 查询用户当前是否点赞了该目标；取消点赞的记录视为未点赞。
func (l *Logic) CheckLiked(in *pb.CheckLikedReq) (*pb.CheckLikedResp, error) {
	record, err := l.svcCtx.LikeRecordModel.FindOneByUserIdTargetIdTargetType(l.ctx, in.UserId, in.TargetId, int64(in.TargetType))
	if errors.Is(err, model.ErrNotFound) {
		return &pb.CheckLikedResp{IsLiked: false}, nil
	}
	if err != nil {
		l.Errorf("check liked failed: %v", err)
		return nil, errx.NewWithCode(errx.SystemError)
	}

	return &pb.CheckLikedResp{IsLiked: record.Status == model.StatusActive}, nil
}
