package logic

import (
	"errors"

	"esx/app/user/rpc/internal/model"
	pb "esx/kitex_gen/user"
	"esx/pkg/errx"
	"esx/pkg/event"
	"esx/pkg/logging"
)

func (l *Logic) Follow(in *pb.FollowReq) (*pb.FollowResp, error) {
	if err := l.setFollowing(in.UserId, in.TargetUserId, true); err != nil {
		return nil, err
	}
	return &pb.FollowResp{}, nil
}

func (l *Logic) Unfollow(in *pb.UnfollowReq) (*pb.UnfollowResp, error) {
	if err := l.setFollowing(in.UserId, in.TargetUserId, false); err != nil {
		return nil, err
	}
	return &pb.UnfollowResp{}, nil
}

// setFollowing 在两个入口应用相同的用户校验，并让事件动作与目标关系保持一致。
func (l *Logic) setFollowing(userID, targetID int64, following bool) error {
	if userID <= 0 || targetID <= 0 {
		return errx.NewWithCode(errx.ParamError)
	}
	if userID == targetID {
		return errx.NewWithCode(errx.CannotFollowSelf)
	}
	if _, err := l.svcCtx.UserProfileModel.FindOne(l.ctx, targetID); err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return errx.NewWithCode(errx.UserNotFound)
		}
		return errx.Wrap(err, errx.SystemError)
	}
	if l.svcCtx.UserFollowCommands == nil {
		l.Error("UserFollowCommands is not configured")
		return errx.NewWithCode(errx.SystemError)
	}
	action := event.BehaviorActionUnfollow
	if following {
		action = event.BehaviorActionFollow
	}
	outboxEvent, err := followOutboxEvent(userID, targetID, action)
	if err != nil {
		l.Errorw("build "+action+" behavior event failed", logging.Field("err", err.Error()))
		return errx.NewWithCode(errx.SystemError)
	}
	err = l.svcCtx.UserFollowCommands.SetFollowing(l.ctx, userID, targetID, following, outboxEvent)
	return errx.Wrap(err, errx.SystemError)
}
