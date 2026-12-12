package comment

import (
	"esx/pkg/pageutil"

	"esx/app/content/rpc/contentservice"
	"esx/pkg/errx"

	"esx/app/gateway/internal/types"

	"esx/pkg/logging"
)

// GetCommentReplies 分页返回某条评论下的回复。
func (l *Logic) GetCommentReplies(req *types.GetCommentRepliesReq) (resp *types.GetCommentRepliesResp, err error) {
	// 与内容 RPC 的 clamp 语义保持一致：回传实际使用的 pageSize。
	pageSize := pageutil.ClampPageSize(req.PageSize)
	page := pageutil.ClampPage(req.Page)
	result, err := l.svcCtx.ContentService.GetCommentReplies(l.ctx, &contentservice.GetCommentRepliesReq{
		CommentId: req.CommentId,
		Page:      page,
		PageSize:  pageSize,
	})
	if err != nil {
		l.Errorw("ContentService.GetCommentReplies RPC failed",
			logging.Field("commentId", req.CommentId),
			logging.Field("err", err.Error()),
		)
		return nil, errx.FromRPCError(err)
	}

	list := make([]types.CommentItem, 0, len(result.Comments))
	for _, c := range result.Comments {
		list = append(list, toCommentItem(c))
	}

	return &types.GetCommentRepliesResp{
		List:     list,
		Total:    result.Total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}
