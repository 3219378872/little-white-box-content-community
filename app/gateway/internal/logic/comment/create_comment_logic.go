package comment

import (
	"esx/app/content/rpc/contentservice"
	"esx/pkg/errx"
	"esx/pkg/jwtx"

	"esx/app/gateway/internal/types"

	"esx/pkg/logging"
)

// CreateComment 以当前用户身份发表评论或回复；幂等键透传给内容服务去重。
func (l *Logic) CreateComment(req *types.CreateCommentReq) (resp *types.CreateCommentResp, err error) {
	userId, err := jwtx.GetUserIdFromContext(l.ctx)
	if err != nil {
		return nil, err
	}

	result, err := l.svcCtx.ContentService.CreateComment(l.ctx, &contentservice.CreateCommentReq{
		PostId:         req.PostId,
		UserId:         userId,
		ParentId:       req.ParentId,
		ReplyUserId:    req.ReplyUserId,
		Content:        req.Content,
		IdempotencyKey: req.IdempotencyKey,
	})
	if err != nil {
		l.Errorw("ContentService.CreateComment RPC failed", logging.Field("err", err.Error()))
		return nil, errx.FromRPCError(err)
	}

	return &types.CreateCommentResp{
		CommentId: result.CommentId,
	}, nil
}
