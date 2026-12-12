package logic

import (
	"errors"

	pb "esx/kitex_gen/interaction"

	"esx/pkg/errx"
	"esx/pkg/pageutil"
)

// GetFavoriteList 分页返回用户当前收藏的帖子 ID，按收藏时间倒序；超出分页窗口视为参数错误。
func (l *Logic) GetFavoriteList(in *pb.GetFavoriteListReq) (*pb.GetFavoriteListResp, error) {
	page := pageutil.ClampPage(in.Page)
	pageSize := pageutil.ClampPageSizeTo(in.PageSize, pageutil.DefaultPageSize, pageutil.InteractionMaxPageSize)

	postIDs, total, err := l.svcCtx.FavoriteModel.FindActivePostIds(l.ctx, in.UserId, page, pageSize)
	if err != nil {
		if errors.Is(err, pageutil.ErrPageWindow) {
			return nil, errx.NewWithCode(errx.ParamError)
		}
		l.Errorf("get favorite list failed: %v", err)
		return nil, errx.NewWithCode(errx.SystemError)
	}

	return &pb.GetFavoriteListResp{
		PostIds: postIDs,
		Total:   total,
	}, nil
}
