package logic

import (
	"errors"

	"esx/app/user/rpc/internal/model"
	pb "esx/kitex_gen/user"
	"esx/pkg/errx"

	"esx/pkg/logging"
)

// 获取用户信息
func (l *Logic) GetUser(in *pb.GetUserReq) (*pb.GetUserResp, error) {
	one, err := l.svcCtx.UserProfileModel.FindOne(l.ctx, in.UserId)
	if err != nil {
		l.Errorw("UserProfileModel.FindOne failed",
			logging.Field("userId", in.UserId),
			logging.Field("err", err.Error()),
		)
		if errors.Is(err, model.ErrNotFound) {
			return nil, errx.NewWithCode(errx.UserNotFound)
		}
		return nil, errx.NewWithCode(errx.SystemError)
	}
	isFollowing := false
	if in.ViewerId > 0 && in.ViewerId != in.UserId {
		if l.svcCtx.UserFollowModel == nil {
			return nil, errx.NewWithCode(errx.ServiceUnavailable)
		}
		_, followErr := l.svcCtx.UserFollowModel.FindOneByUserIdTargetUserId(l.ctx, in.ViewerId, in.UserId)
		switch {
		case followErr == nil:
			isFollowing = true
		case errors.Is(followErr, model.ErrNotFound):
		default:
			l.Errorw("UserFollowModel relation lookup failed", logging.Field("err", followErr.Error()))
			return nil, errx.NewWithCode(errx.SystemError)
		}
	}
	return &pb.GetUserResp{
		User:        UserProfileToUserInfo(one),
		IsFollowing: isFollowing,
	}, nil
}
