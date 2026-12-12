package user

import (
	"esx/app/content/rpc/contentservice"
	"esx/app/gateway/internal/logic/authorx"
	"esx/app/gateway/internal/logic/postmap"
	"esx/app/gateway/internal/logic/rpcx"
	"esx/app/gateway/internal/logic/viewerstate"
	"esx/app/gateway/internal/types"
	"esx/pkg/jwtx"
	"esx/pkg/pageutil"

	"esx/pkg/logging"
)

// GetUserPosts 返回指定用户的帖子，并为查看者补充互动状态与作者信息。
func (l *Logic) GetUserPosts(req *types.GetUserPostsReq) (*types.GetPostListResp, error) {
	pageSize := pageutil.ClampPageSize(req.PageSize)
	result, err := l.svcCtx.ContentService.GetUserPosts(l.ctx, &contentservice.GetUserPostsReq{
		UserId:   req.UserId,
		PageSize: pageSize,
		SortBy:   req.SortBy,
		Cursor:   req.Cursor,
	})
	if err != nil {
		return nil, rpcx.Error(l.Logger, "ContentService.GetUserPosts", err, logging.Field("userId", req.UserId))
	}

	postIDs := make([]int64, 0, len(result.Posts))
	for _, post := range result.Posts {
		if post != nil && post.Id > 0 {
			postIDs = append(postIDs, post.Id)
		}
	}
	viewerID, _ := jwtx.GetOptionalUserIdFromContext(l.ctx)
	liked, favorited, err := viewerstate.Enrich(l.ctx, l.svcCtx, viewerID, postIDs)
	if err != nil {
		l.Errorw("viewerstate.Enrich failed", logging.Field("err", err.Error()))
		return nil, err
	}
	authors := authorx.LoadSoft(l.ctx, l.svcCtx, authorx.PostAuthorIDs(result.Posts))

	return &types.GetPostListResp{
		List:       postmap.Items(result.Posts, liked, favorited, authors),
		NextCursor: result.NextCursor,
	}, nil
}
