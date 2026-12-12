package logic

import (
	pb "esx/kitex_gen/interaction"

	"esx/pkg/errx"

	"esx/pkg/logging"
)

// Like 只允许对已发布帖子及其有效评论点赞。
func (l *Logic) Like(in *pb.LikeReq) (*pb.LikeResp, error) {
	if err := l.setLike(in.UserId, in.TargetId, in.TargetType, true); err != nil {
		return nil, err
	}
	return &pb.LikeResp{}, nil
}

// Unlike 允许在目标不可见后取消点赞。
func (l *Logic) Unlike(in *pb.UnlikeReq) (*pb.UnlikeResp, error) {
	if err := l.setLike(in.UserId, in.TargetId, in.TargetType, false); err != nil {
		return nil, err
	}
	return &pb.UnlikeResp{}, nil
}

func (l *Logic) setLike(userID, targetID int64, targetType int32, active bool) error {
	if userID <= 0 || targetID <= 0 {
		return errx.NewWithCode(errx.ParamError)
	}
	action := "unlike"
	if active {
		if err := requirePublishedLikeTarget(l.ctx, l.svcCtx.ContentService, targetID, targetType); err != nil {
			return err
		}
		action = "like"
	}
	if l.svcCtx.InteractionCommands == nil || l.svcCtx.LikeRecordModel == nil {
		l.Errorw("like dependencies are not configured")
		return errx.NewWithCode(errx.SystemError)
	}
	id, err := l.svcCtx.InteractionCommands.SetLike(l.ctx, userID, targetID, int64(targetType), active,
		interactionEventBuilder(userID, targetID, targetTypeName(targetType), action))
	if err != nil {
		return l.interactionError(action, userID, targetID, err)
	}
	if err := l.svcCtx.LikeRecordModel.InvalidateLikeRecordCache(l.ctx, id, userID, targetID, int64(targetType)); err != nil {
		// CORE-053：权威写入已提交，缓存失效失败只告警。
		l.Errorw("InvalidateLikeRecordCache failed", logging.Field("err", err.Error()))
	}
	return nil
}
