package posts

import (
	"esx/app/content/rpc/contentservice"
	"esx/app/gateway/internal/logic/rpcx"
	"esx/app/gateway/internal/types"
	"esx/pkg/errx"
	"esx/pkg/jwtx"

	"esx/pkg/logging"
)

// UpdatePostV2 更新当前用户自己的帖子。
func (l *Logic) UpdatePostV2(req *types.UpdatePostV2Req) (resp *types.UpdatePostResp, err error) {
	// CORE-013：v2 写接口强制乐观锁，缺失或为 0 一律按参数错误拒绝，
	// 不允许通过 0 绕过版本冲突检测。
	if req.ExpectedRevision <= 0 {
		return nil, errx.NewWithCode(errx.ParamError)
	}

	userId, err := jwtx.GetUserIdFromContext(l.ctx)
	if err != nil {
		return nil, err
	}

	// Provided 标志用 nil 与空切片区分“未提交该字段”和“清空该字段”。
	result, err := l.svcCtx.ContentService.UpdatePost(l.ctx, &contentservice.UpdatePostReq{
		PostId:           req.PostId,
		AuthorId:         userId,
		Title:            req.Title,
		Content:          req.Content,
		Images:           req.Images,
		Tags:             req.Tags,
		Status:           req.Status,
		ExpectedRevision: req.ExpectedRevision,
		MediaIds:         req.MediaIds,
		ImagesProvided:   req.Images != nil,
		MediaIdsProvided: req.MediaIds != nil,
	})
	if err != nil {
		return nil, rpcx.Error(l.Logger, "ContentService.UpdatePost", err, logging.Field("postId", req.PostId))
	}

	return &types.UpdatePostResp{
		Status:   result.Status,
		Revision: result.Revision,
	}, nil
}
