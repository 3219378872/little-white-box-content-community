package posts

import (
	"esx/app/content/rpc/contentservice"
	"esx/app/gateway/internal/logic/rpcx"
	"esx/app/gateway/internal/types"
	"esx/pkg/jwtx"
)

// CreatePostV2 以当前登录用户为作者创建帖子；幂等键原样透传给内容服务去重重复提交。
func (l *Logic) CreatePostV2(req *types.CreatePostReq) (resp *types.CreatePostResp, err error) {
	userId, err := jwtx.GetUserIdFromContext(l.ctx)
	if err != nil {
		return nil, err
	}

	result, err := l.svcCtx.ContentService.CreatePost(l.ctx, &contentservice.CreatePostReq{
		AuthorId:       userId,
		Title:          req.Title,
		Content:        req.Content,
		Images:         req.Images,
		Tags:           req.Tags,
		Status:         req.Status,
		IdempotencyKey: req.IdempotencyKey,
		MediaIds:       req.MediaIds,
	})
	if err != nil {
		return nil, rpcx.Error(l.Logger, "ContentService.CreatePost", err)
	}

	return &types.CreatePostResp{
		PostId:   result.PostId,
		Status:   result.Status,
		Revision: result.Revision,
	}, nil
}
