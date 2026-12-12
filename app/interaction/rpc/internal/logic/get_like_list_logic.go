package logic

import (
	"errors"

	pb "esx/kitex_gen/interaction"
	"esx/pkg/errx"
	"esx/pkg/pageutil"
)

const likeListTargetTypePost int64 = 1

// GetLikeList 分页返回用户当前点赞的帖子 ID，按点赞时间倒序；超出分页窗口视为参数错误。
func (l *Logic) GetLikeList(in *pb.GetLikeListReq) (*pb.GetLikeListResp, error) {
	page := pageutil.ClampPage(in.Page)
	pageSize := pageutil.ClampPageSizeTo(in.PageSize, pageutil.DefaultPageSize, pageutil.InteractionMaxPageSize)

	postIDs, total, err := l.svcCtx.LikeRecordModel.FindActiveTargetIds(l.ctx, in.UserId, likeListTargetTypePost, page, pageSize)
	if err != nil {
		if errors.Is(err, pageutil.ErrPageWindow) {
			return nil, errx.NewWithCode(errx.ParamError)
		}
		l.Errorf("get like list failed: %v", err)
		return nil, errx.NewWithCode(errx.SystemError)
	}

	return &pb.GetLikeListResp{
		PostIds: postIDs,
		Total:   total,
	}, nil
}
