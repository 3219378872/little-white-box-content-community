package logic

import (
	pb "esx/kitex_gen/interaction"

	"esx/pkg/errx"
	"esx/pkg/validator"

	"esx/pkg/logging"
)

// BatchCheckFavorited 批量查询用户是否收藏了各帖子；未收藏或从未收藏的帖子返回 false。
func (l *Logic) BatchCheckFavorited(in *pb.BatchCheckFavoritedReq) (*pb.BatchCheckFavoritedResp, error) {
	if in.UserId <= 0 {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	if len(in.PostIds) > validator.MaxBatchQueryIds {
		return nil, errx.NewWithCode(errx.ParamError)
	}

	results := make(map[int64]bool, len(in.PostIds))
	if len(in.PostIds) == 0 {
		return &pb.BatchCheckFavoritedResp{Results: results}, nil
	}

	statusMap, err := l.svcCtx.FavoriteModel.FindFavoriteStatusByUserAndPosts(l.ctx, in.UserId, in.PostIds)
	if err != nil {
		l.Errorw("FindFavoriteStatusByUserAndPosts failed", logging.Field("err", err.Error()))
		return nil, errx.NewWithCode(errx.SystemError)
	}

	for _, postID := range in.PostIds {
		results[postID] = statusMap[postID]
	}

	return &pb.BatchCheckFavoritedResp{Results: results}, nil
}
