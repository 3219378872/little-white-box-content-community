package comment

import (
	"esx/app/content/rpc/contentservice"
	"esx/pkg/errx"
	"esx/pkg/jwtx"

	"esx/app/gateway/internal/types"

	"esx/pkg/logging"
)

// DeleteComment 删除评论；是否有权删除由内容服务判断。
func (l *Logic) DeleteComment(req *types.DeleteCommentReq) (resp *types.DeleteCommentResp, err error) {
	userId, err := jwtx.GetUserIdFromContext(l.ctx)
	if err != nil {
		return nil, err
	}

	_, err = l.svcCtx.ContentService.DeleteComment(l.ctx, &contentservice.DeleteCommentReq{
		CommentId: req.CommentId,
		UserId:    userId,
	})
	if err != nil {
		l.Errorw("ContentService.DeleteComment RPC failed",
			logging.Field("commentId", req.CommentId),
			logging.Field("err", err.Error()),
		)
		return nil, errx.FromRPCError(err)
	}

	return &types.DeleteCommentResp{}, nil
}
