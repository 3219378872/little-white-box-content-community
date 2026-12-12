package logic

import (
	pb "esx/kitex_gen/interaction"

	"esx/pkg/errx"

	"esx/pkg/logging"
)

// Favorite 只允许收藏已发布的帖子。
func (l *Logic) Favorite(in *pb.FavoriteReq) (*pb.FavoriteResp, error) {
	if err := l.setFavorite(in.UserId, in.PostId, true); err != nil {
		return nil, err
	}
	return &pb.FavoriteResp{}, nil
}

// Unfavorite 允许在帖子不可见后取消收藏。
func (l *Logic) Unfavorite(in *pb.UnfavoriteReq) (*pb.UnfavoriteResp, error) {
	if err := l.setFavorite(in.UserId, in.PostId, false); err != nil {
		return nil, err
	}
	return &pb.UnfavoriteResp{}, nil
}

func (l *Logic) setFavorite(userID, postID int64, active bool) error {
	if userID <= 0 || postID <= 0 {
		return errx.NewWithCode(errx.ParamError)
	}
	action := "unfavorite"
	if active {
		if err := requirePublishedPost(l.ctx, l.svcCtx.ContentService, postID); err != nil {
			return err
		}
		action = "favorite"
	}
	if l.svcCtx.InteractionCommands == nil {
		l.Errorw("favorite command dependency is not configured")
		return errx.NewWithCode(errx.SystemError)
	}
	id, err := l.svcCtx.InteractionCommands.SetFavorite(l.ctx, userID, postID, active,
		interactionEventBuilder(userID, postID, "post", action))
	if err != nil {
		return l.interactionError(action, userID, postID, err)
	}
	if cache := l.svcCtx.FavoriteModel; cache != nil {
		if err := cache.InvalidateFavoriteCache(l.ctx, id, userID, postID); err != nil {
			l.Errorw("InvalidateFavoriteCache failed", logging.Field("err", err.Error()))
		}
	}
	return nil
}
