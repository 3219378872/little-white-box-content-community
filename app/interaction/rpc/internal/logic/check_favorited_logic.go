package logic

import (
	"errors"

	"esx/app/interaction/rpc/internal/model"
	pb "esx/kitex_gen/interaction"

	"esx/pkg/errx"
)

// CheckFavorited 查询用户当前是否收藏了该帖子；取消收藏的记录视为未收藏。
func (l *Logic) CheckFavorited(in *pb.CheckFavoritedReq) (*pb.CheckFavoritedResp, error) {
	record, err := l.svcCtx.FavoriteModel.FindOneByUserIdPostId(l.ctx, in.UserId, in.PostId)
	if errors.Is(err, model.ErrNotFound) {
		return &pb.CheckFavoritedResp{IsFavorited: false}, nil
	}
	if err != nil {
		l.Errorf("check favorited failed: %v", err)
		return nil, errx.NewWithCode(errx.SystemError)
	}

	return &pb.CheckFavoritedResp{IsFavorited: record.Status == model.StatusActive}, nil
}
